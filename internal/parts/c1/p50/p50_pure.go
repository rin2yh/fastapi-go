//go:build !arm64 && !amd64

package p50

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p49"
	"unsafe"
)

func Fn933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, fh, b, fi, aZ, a0, bN, fj, fk, G, aL, fl, fm, fn, aM, bO int32
	var H, bP, fo, a1, fp, ae, bQ, aN, fq, fr, fs, bR, bS, bT, ft, fu int32
	var fv, bU, v, fw, fx, a2, a3, bV, bW, bX, bY, bZ, R, af, b0, c int32
	var b1, b2, b3, b4, h, b5, fy, a4, fz, ag, b6, b7, b8, fA, fB, fC int32
	var a5, fD, a6, ah, b9, ca, fE, a7, fF, ai, cb, cc, fG, fH, fI, cd int32
	var o, ce, fJ, a8, fK, aj, cf, cg, fL, fM, fN, ch, w, fO, fP, a9 int32
	var ba, ci, cj, ck, cl, ak, S, cm, cn, T, co, cp, cq, cr, cs, al int32
	var ct, cu, fQ, fR, bb, bc, cv, cw, cx, cy, am, cz, U, cA, cB, cC int32
	var cD, cE, cF, cG, cH, cI, cJ, fS, bd, fT, an, cK, cL, cM, fU, fV int32
	var fW, be, fX, bf, ao, cN, cO, fY, bg, fZ, ap, cP, cQ, cR, f0, f1 int32
	var f2, bh, f3, bi, aq, cS, cT, f4, bj, f5, ar, cU, cV, f6, f7, f8 int32
	var cW, x, f9, ga, bk, bl, cX, cY, cZ, c0, as, V, c1, c2, p, c3 int32
	var c4, c5, c6, c7, gb, gc, c8, c9, da, db, bm, aO, gd, dc, ge, bn int32
	var aP, aQ, aR, dd, g, aS, at, de, gf, y, E, au, gg, gh, df, gi int32
	var bo, dg, bp, dh, bq, di, br, dj, dk, gj, gk, gl, dl, dm, dn, i int32
	var bs, do, dp, dq, gm, bt, gn, av, dr, ds, gp, gq, gr, dt, z, gs int32
	var gt, bu, bv, du, dv, dw, dx, aw, dy, W, dz, s, dA, dB, dC, dD int32
	var gu, gv, gw, gx, dE, dF, dG, dH, gy, dI, gz, bw, gA, ax, dJ, dK int32
	var gB, gC, gD, dL, A, gE, gF, bx, by, dM, dN, dO, dP, ay, dQ, X int32
	var dR, t, dS, dT, dU, dV, gG, gH, gI, gJ, dW, dX, dY, dZ, gK, d0 int32
	var gL, d1, d2, d3, d4, d5, d6, gM, bz, gN, az, d7, d8, gO, gP, gQ int32
	var d9, B, gR, gS, bA, bB, ea, eb, ec, ed, Y, aA, ee, ef, j, eg int32
	var eh, ei, ej, gT, gU, gV, gW, ek, el, em, I, en, eo, gX, bC, gY int32
	var aB, ep, eq, gZ, g0, g1, er, bD, C, g2, g3, bE, bF, es, et, eu int32
	var ev, aC, ew, Z, ex, u, ey, ez, eA, eB, eC, aT, eD, g4, eE, eF int32
	var aD, g5, g6, eG, eH, eI, eJ, J, eK, g7, aE, g8, g9, ha, hb, hc int32
	var D, eL, eM, eN, eO, hd, he, bG, hf, hg, hh, aF, aU, eP, bH, eQ int32
	var eR, aV, aW, aX, hi, hj, bI, F, eS, eT, bJ, aG, bK, eU, K, L int32
	var N, O, eV, eW, aa, ab, ac, aH, aI, aJ, eX, eY, ad, P, Q, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, d, e, f, e8, bL, k, l, n int32
	var e9, fa, q, r, fb, fc, aY, fd, fe, ff, aK int32
	var hk, fg int64
	_, _, _, _ = fn, fs, g5, hj
	bM = 0
	fh = m.G0
	b = fh - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bM
	fi = m.G1
	hk = *(*int64)(unsafe.Add(a, uint32(fi)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hk
	if l3 == bM {
		goto E
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aZ < 0 {
		goto d
	}
	if aZ == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto aQ
	default:
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aN + 60915
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN + 95378
	fq = m.G10
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, aN+94797, b)
	a = m.M
d:
	ff = m.G1
	Fn814(m, ff+60892, 113, ff+3294)
	a = m.M
	aK = 0
h:
	m.G0 = b + 64
	return aK
c:
	if q == 0 {
		goto l
	}
	fb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fb {
		goto l
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fc
	if fc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aY == 0 {
		aK = r
		goto h
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fd {
		aK = r
		goto h
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fe
	if fe != 0 {
		aK = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aK = r
	goto h
b:
	e9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e9 {
		q = k
		r = n
		goto c
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fa
	if fa != 0 {
		q = k
		r = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	q = k
	r = n
	goto c
a:
	e8 = m.G1
	Fn814(m, e8+60892, f, e8+3294)
	a = m.M
	bL = 0
	if e == bL {
		q = d
		r = bL
		goto c
	}
	k = d
	l = e
	n = bL
	goto b
G:
	d = e7
	e = 0
	f = 114
	goto a
H:
	e7 = 0
	goto G
m:
	fw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fx = m.G21
	if fw == fx {
		goto aS
	}
	bZ = b + 60
	R = 0
	af = v
	b0 = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	c = Fn811(m, af, bZ, b0)
	a = m.M
	if R == 0 {
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b1 {
		goto n
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b2
	if b2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	b3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b3 {
		goto I
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = b4
	if b4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
I:
	h = 0
	if c == h {
		e7 = h
		goto G
	}
	b5 = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[1])))
	a4 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[2])))
	fz = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, fy, a4, fz)
	a = m.M
	if ag == 0 {
		goto aU
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if b6 < 1073741824 {
		goto aV
	}
	if c == ag {
		goto o
	}
J:
	cJ = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[1])))
	bd = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[3])))
	fT = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, fS, bd, fT)
	a = m.M
	if an == 0 {
		goto aW
	}
	cK = *(*int32)(unsafe.Add(a, uint32(an)))
	if cK < 1073741824 {
		goto aX
	}
	if c != an {
		goto p
	}
e:
	cT = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[1])))
	bj = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[4])))
	f5 = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, f4, bj, f5)
	a = m.M
	if ar == 0 {
		goto aY
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cU {
		x = ar
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cU + 1
	x = ar
K:
	f9 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ga = m.G21
	if f9 == ga {
		goto aZ
	}
	as = x
	V = 0
	c1 = b + 60
	c2 = -2147483647
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	p = Fn811(m, as, c1, c2)
	a = m.M
	if V == 0 {
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c3 {
		goto q
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c4
	if c4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
q:
	c5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c5 {
		goto L
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c6
	if c6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
L:
	if p != 0 {
		goto a1
	}
	d = 0
	e = c
	f = 121
	goto a
a2:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto a3
	}
	ft = m.G15
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, bT, fu)
	a = m.M
	if fv == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bU = Fn817(m, a1)
	a = m.M
	if bU == 0 {
		goto H
	}
	v = bU
	goto m
a4:
	if G == 0 {
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bR {
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bS
	if bS != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
r:
	bP = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[1])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[5])))
	fp = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fo, a1, fp)
	a = m.M
	if ae == 0 {
		goto a2
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bQ {
		v = ae
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bQ + 1
	v = ae
	goto m
E:
	if l2 != 1 {
		goto aR
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bO {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bO + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	H = aM
	goto r
F:
	fj = m.G1
	fk = Fn915(m, l3, l1+l2<<2, b+56, b+52, l2, aZ, fj+60915)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fk < 0 {
		goto a4
	}
	if l2 != 0 {
		H = G
		goto r
	}
	if G != 0 {
		H = G
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL + 60915
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL + 95378
	fl = m.G10
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, aL+94797, b+32)
	a = m.M
	goto d
aQ:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bN {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bN + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	goto F
aS:
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bV {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bV + 1
a7:
	bW = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bW {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bW + 1
a8:
	bX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bX {
		goto M
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bY
	if bY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	bZ = b + 56
	R = a3
	af = a2
	b0 = 2
	goto aT
N:
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
	d = e4
	e = c
	f = e6
	goto a
i:
	eZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eZ {
		goto O
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e0
	if e0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
O:
	if P == 0 {
		d = h
		e = c
		f = Q
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e1 {
		d = h
		e = c
		f = Q
		goto a
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e2
	e3 = 0
	if e2 != 0 {
		d = e3
		e = c
		f = Q
		goto a
	}
	e4 = e3
	e5 = P
	e6 = Q
	goto N
o:
	ca = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[1])))
	a7 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[6])))
	fF = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fE, a7, fF)
	a = m.M
	if ai == 0 {
		goto a9
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cb {
		o = ai
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cb + 1
	o = ai
P:
	ce = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[1])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[4])))
	fK = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fJ, a8, fK)
	a = m.M
	if aj == 0 {
		goto ba
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cf {
		w = aj
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cf + 1
	w = aj
Q:
	fO = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fP = m.G21
	if fO == fP {
		goto bb
	}
	ak = w
	S = 0
	cm = b + 60
	cn = -2147483647
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = Fn811(m, ak, cm, cn)
	a = m.M
	if S == 0 {
		goto s
	}
	co = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < co {
		goto s
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cp
	if cp != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
s:
	cq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cq {
		goto R
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cr
	if cr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
R:
	cs = 117
	if T != 0 {
		goto bd
	}
	ad = o
	P = 0
	Q = cs
	goto i
S:
	if 1073741823 < a6 {
		goto T
	}
	b9 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = b9
	if b9 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	if c != ah {
		goto J
	}
	goto o
aU:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto U
	}
	fA = m.G15
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, b8, fB)
	a = m.M
	if fC != 0 {
		goto be
	}
	d = h
	e = c
	f = 116
	goto a
aV:
	b7 = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b7
	a6 = b7
	ah = ag
	goto S
U:
	a5 = Fn817(m, a4)
	a = m.M
	if a5 != 0 {
		goto bf
	}
	d = h
	e = c
	f = 116
	goto a
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
bf:
	fD = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = fD
	ah = a5
	goto S
T:
	if c != ah {
		goto J
	}
	goto o
a9:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto V
	}
	fG = m.G15
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_GivenExceptionMatches(m, cc, fH)
	a = m.M
	if fI != 0 {
		goto bg
	}
	d = h
	e = c
	f = 117
	goto a
V:
	cd = Fn817(m, a7)
	a = m.M
	if cd != 0 {
		o = cd
		goto P
	}
	d = h
	e = c
	f = 117
	goto a
bg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
W:
	ad = o
	P = 0
	Q = 117
	goto i
ba:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto bh
	}
	fL = m.G15
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_GivenExceptionMatches(m, cg, fM)
	a = m.M
	if fN == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	ch = Fn817(m, a8)
	a = m.M
	if ch == 0 {
		goto W
	}
	w = ch
	goto Q
bb:
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ci {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ci + 1
bi:
	cj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cj {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cj + 1
bj:
	ck = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ck {
		goto X
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cl
	if cl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	ak = a9
	S = ba
	cm = b + 56
	cn = 2
	goto bc
bd:
	al = Fn925(m, T)
	a = m.M
	if al == 0 {
		ad = o
		P = T
		Q = cs
		goto i
	}
	ct = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ct {
		goto Y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cu
	if cu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Y:
	fQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fR = m.G21
	if fQ == fR {
		goto bk
	}
	am = o
	cz = b + 60
	U = 0
	cA = -2147483647
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	cB = Fn811(m, am, cz, cA)
	a = m.M
	if U == 0 {
		goto t
	}
	cC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cC {
		goto t
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cD
	if cD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	cE = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cE {
		goto Z
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cF
	if cF != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Z:
	cG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cG {
		goto aa
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cH
	if cH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aa:
	cI = 0
	if cB != 0 {
		k = cI
		l = c
		n = cB
		goto b
	}
	d = cI
	e = c
	f = 117
	goto a
bk:
	bb = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cv {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cv + 1
bm:
	cw = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cw {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cw + 1
bn:
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cx {
		goto ab
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cy
	if cy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	am = bb
	cz = b + 56
	U = bc
	cA = 2
	goto bl
u:
	eX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eX {
		d = aH
		e = c
		f = aJ
		goto a
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eY
	if eY != 0 {
		d = aH
		e = c
		f = aJ
		goto a
	}
	e4 = aH
	e5 = aI
	e6 = aJ
	goto N
f:
	if ab == 0 {
		d = aa
		e = c
		f = ac
		goto a
	}
	aH = aa
	aI = ab
	aJ = ac
	goto u
g:
	eV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eV {
		aa = K
		ab = N
		ac = O
		goto f
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eW
	if eW != 0 {
		aa = K
		ab = N
		ac = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	aa = K
	ab = N
	ac = O
	goto f
ac:
	ad = D
	P = eU
	Q = 129
	goto i
ad:
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	k = 0
	l = c
	n = bK
	goto b
bo:
	hi = m.G5
	hj = Fn832(m, D, hi, b+56)
	a = m.M
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(D)+60)) = uint8(bI)
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == bI {
		eU = bI
		goto ac
	}
	eS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eS {
		goto ae
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eT
	if eT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	bJ = 0
	aG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aG {
		k = bJ
		l = c
		n = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aG + 1
	if aG == 1073741823 {
		k = bJ
		l = c
		n = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aG
	if aG != 0 {
		k = bJ
		l = c
		n = F
		goto b
	}
	bK = F
	goto ad
j:
	K = aV
	L = aW
	N = 0
	O = aX
	goto g
v:
	d6 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[1])))
	bz = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[7])))
	gN = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, gM, bz, gN)
	a = m.M
	if az == 0 {
		goto bp
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d7 {
		B = az
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = d7 + 1
	B = az
af:
	gR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gS = m.G21
	if gR == gS {
		goto bq
	}
	Y = 0
	aA = B
	ee = b + 60
	ef = -2147483647
br:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	j = Fn811(m, aA, ee, ef)
	a = m.M
	if Y == 0 {
		goto w
	}
	eg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eg {
		goto w
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eh
	if eh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
w:
	ei = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ei {
		goto ag
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ej
	if ej != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ag:
	if j != 0 {
		goto bs
	}
	d = 0
	e = c
	f = 128
	goto a
p:
	cO = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[1])))
	bg = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[8])))
	fZ = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, fY, bg, fZ)
	a = m.M
	if ap == 0 {
		goto bt
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cP < 1073741824 {
		goto bu
	}
	if c == ap {
		goto e
	}
	goto v
ah:
	if 1073741823 < bf {
		goto ai
	}
	cN = bf + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cN
	if cN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	if c != ao {
		goto p
	}
	goto e
aW:
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM == 0 {
		goto aj
	}
	fU = m.G15
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_GivenExceptionMatches(m, cM, fV)
	a = m.M
	if fW != 0 {
		goto bv
	}
	d = h
	e = c
	f = 119
	goto a
aX:
	cL = cK + 1
	*(*int32)(unsafe.Add(a, uint32(an))) = cL
	bf = cL
	ao = an
	goto ah
aj:
	be = Fn817(m, bd)
	a = m.M
	if be != 0 {
		goto bw
	}
	d = h
	e = c
	f = 119
	goto a
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bw:
	fX = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = fX
	ao = be
	goto ah
ai:
	if c == ao {
		goto e
	}
	goto p
ak:
	if 1073741823 < bi {
		goto al
	}
	cS = bi + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cS
	if cS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	if c != aq {
		goto v
	}
	goto e
bt:
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto am
	}
	f0 = m.G15
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_GivenExceptionMatches(m, cR, f1)
	a = m.M
	if f2 != 0 {
		goto bx
	}
	d = h
	e = c
	f = 119
	goto a
bu:
	cQ = cP + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cQ
	bi = cQ
	aq = ap
	goto ak
am:
	bh = Fn817(m, bg)
	a = m.M
	if bh != 0 {
		goto by
	}
	d = h
	e = c
	f = 119
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
by:
	f3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = f3
	aq = bh
	goto ak
al:
	if c != aq {
		goto v
	}
	goto e
aY:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto an
	}
	f6 = m.G15
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, cV, f7)
	a = m.M
	if f8 != 0 {
		goto bz
	}
	d = h
	e = c
	f = 121
	goto a
an:
	cW = Fn817(m, bj)
	a = m.M
	if cW != 0 {
		x = cW
		goto K
	}
	d = h
	e = c
	f = 121
	goto a
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
aZ:
	bk = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cX {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cX + 1
bA:
	cY = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cY {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cY + 1
bB:
	cZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cZ {
		goto ao
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c0
	if c0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ao:
	as = bk
	V = bl
	c1 = b + 56
	c2 = 2
	goto a0
a1:
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gb = m.G30
	if c7 == gb {
		goto bC
	}
	gc = m.G31
	if c7 != gc {
		goto bD
	}
bC:
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c8 <= 1073741823 {
		goto bE
	}
	g = p
	aS = 0
	at = 0
x:
	de = b + 60
	gf = m.G11
	y = 0
	E = aS
	au = gf
ap:
	if at != 0 {
		goto bF
	}
	gg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gh = m.G30
	df = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gg != gh {
		goto bG
	}
	if df <= E {
		goto k
	}
	gi = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(gi+E<<2)))
	dg = *(*int32)(unsafe.Add(a, uint32(bo)))
	if dg < 1073741824 {
		bq = bo
		di = dg
		goto aq
	}
	br = bo
ar:
	i = br
	bs = E + 1
bH:
	if y == 0 {
		goto y
	}
	do = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < do {
		goto y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dp
	if dp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	dq = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[1])))
	bt = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[6])))
	gn = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gm, bt, gn)
	a = m.M
	if av == 0 {
		goto bI
	}
	dr = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dr {
		z = av
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dr + 1
	z = av
as:
	gs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gt = m.G21
	if gs == gt {
		goto bJ
	}
	aw = z
	dy = -2147483647
	W = 0
	dz = de
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	s = Fn811(m, aw, dz, dy)
	a = m.M
	if W == 0 {
		goto z
	}
	dA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dA {
		goto z
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dB
	if dB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	dC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dC {
		goto at
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dD
	if dD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
at:
	if s != 0 {
		goto bL
	}
	aa = i
	ab = g
	ac = 122
	goto f
au:
	if 1073741823 < bn {
		g = aP
		aS = aQ
		at = aR
		goto x
	}
	dd = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dd
	if dd != 0 {
		g = aP
		aS = aQ
		at = aR
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = aP
	aS = aQ
	at = aR
	goto x
bD:
	db = 121
	bm = 0
	aO = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if aO == bm {
		aV = bm
		aW = p
		aX = db
		goto j
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gd)+112))
	if dc == 0 {
		K = bm
		L = p
		N = aO
		O = db
		goto g
	}
	ge = *(*int32)(unsafe.Add(a, uint32(p)))
	bn = ge
	aP = aO
	aQ = -1
	aR = dc
	goto au
bE:
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = c9
	da = 0
	bn = c9
	aP = p
	aQ = da
	aR = da
	goto au
av:
	aH = i
	aI = g
	aJ = 122
	goto u
A:
	aa = i
	ab = g
	ac = 125
	goto f
bM:
	gK = m.G11
	d0 = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < d0 {
		goto bN
	}
	gL = m.G11
	*(*int32)(unsafe.Add(a, uint32(gL))) = d0 + 1
bN:
	d1 = *(*int32)(unsafe.Add(a, uint32(g)))
	d2 = m.G11
	if d1 <= 1073741823 {
		goto bO
	}
	if c != 0 {
		k = i
		l = c
		n = d2
		goto b
	}
	q = i
	r = d2
	goto c
k:
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dl {
		goto aw
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dm
	if dm != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aw:
	dn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dn {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dn + 1
bP:
	if c != 0 {
		k = y
		l = c
		n = au
		goto b
	}
	q = y
	r = au
	goto c
bF:
	dj = m.T0[at].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if dj != 0 {
		i = dj
		bs = E
		goto bH
	}
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto k
	}
	gj = m.G25
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = Fn838(m, dk, gk)
	a = m.M
	if gl != 0 {
		goto bQ
	}
	aH = y
	aI = g
	aJ = 121
	goto u
aq:
	*(*int32)(unsafe.Add(a, uint32(bq))) = di + 1
	br = bq
	goto ar
bG:
	if df <= E {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(g+16+E<<2)))
	dh = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dh {
		br = bp
		goto ar
	}
	bq = bp
	di = dh
	goto aq
bQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bI:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto bR
	}
	gp = m.G15
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_GivenExceptionMatches(m, ds, gq)
	a = m.M
	if gr == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dt = Fn817(m, bt)
	a = m.M
	if dt == 0 {
		goto av
	}
	z = dt
	goto as
bJ:
	bu = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(z)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < du {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = du + 1
bS:
	dv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dv {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dv + 1
bT:
	dw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dw {
		goto ax
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dx
	if dx != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ax:
	aw = bu
	dy = 2
	W = bv
	dz = b + 56
	goto bK
bL:
	gu = m.G12
	if s == gu {
		goto ay
	}
	gv = m.G11
	if s == gv {
		goto ay
	}
	gw = m.G5
	if s != gw {
		goto bU
	}
ay:
	gx = m.G12
	dF = base.B2i32(s == gx)
bV:
	dG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dG {
		goto az
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dH
	if dH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	gy = m.G12
	if dF == 0 {
		goto bW
	}
	y = i
	E = bs
	au = gy
	goto ap
bU:
	dE = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= dE {
		dF = dE
		goto bV
	}
	K = i
	L = s
	N = g
	O = 122
	goto g
bW:
	dI = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[1])))
	bw = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[9])))
	gA = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, gz, bw, gA)
	a = m.M
	if ax == 0 {
		goto bX
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dJ {
		A = ax
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dJ + 1
	A = ax
aA:
	gE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gF = m.G21
	if gE == gF {
		goto bY
	}
	ay = A
	dQ = -2147483647
	X = 0
	dR = de
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	t = Fn811(m, ay, dR, dQ)
	a = m.M
	if X == 0 {
		goto B
	}
	dS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dS {
		goto B
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dT
	if dT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	dU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dU {
		goto aB
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dV
	if dV != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aB:
	if t == 0 {
		goto A
	}
	gG = m.G12
	if t == gG {
		goto aC
	}
	gH = m.G11
	if t == gH {
		goto aC
	}
	gI = m.G5
	if t != gI {
		goto b0
	}
aC:
	gJ = m.G12
	dX = base.B2i32(t == gJ)
b1:
	dY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dY {
		goto aD
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dZ
	if dZ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aD:
	if dX != 0 {
		y = i
		E = bs
		goto ap
	}
	goto bM
bX:
	dK = m.Env.PyErr_Occurred(m)
	a = m.M
	if dK == 0 {
		goto b2
	}
	gB = m.G15
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_GivenExceptionMatches(m, dK, gC)
	a = m.M
	if gD == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	dL = Fn817(m, bw)
	a = m.M
	if dL == 0 {
		goto A
	}
	A = dL
	goto aA
bY:
	bx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	by = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dM {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dM + 1
b3:
	dN = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dN {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dN + 1
b4:
	dO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dO {
		goto aE
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dP
	if dP != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aE:
	ay = bx
	dQ = 2
	X = by
	dR = b + 56
	goto bZ
b0:
	dW = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= dW {
		dX = dW
		goto b1
	}
	K = i
	L = t
	N = g
	O = 125
	goto g
bO:
	d3 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d3
	d4 = m.G11
	if d3 == 0 {
		goto b5
	}
	if c != 0 {
		k = i
		l = c
		n = d4
		goto b
	}
	q = i
	r = d4
	goto c
b5:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d5 = m.G11
	if c != 0 {
		k = i
		l = c
		n = d5
		goto b
	}
	q = i
	r = d5
	goto c
bp:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto aF
	}
	gO = m.G15
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_GivenExceptionMatches(m, d8, gP)
	a = m.M
	if gQ != 0 {
		goto b6
	}
	d = h
	e = c
	f = 128
	goto a
aF:
	d9 = Fn817(m, bz)
	a = m.M
	if d9 != 0 {
		B = d9
		goto af
	}
	d = h
	e = c
	f = 128
	goto a
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aF
bq:
	bA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ea {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ea + 1
b7:
	eb = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eb {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eb + 1
b8:
	ec = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ec {
		goto aG
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ed
	if ed != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aG:
	Y = bB
	aA = bA
	ee = b + 56
	ef = 2
	goto br
bs:
	gT = m.G12
	if j == gT {
		goto aH
	}
	gU = m.G11
	if j == gU {
		goto aH
	}
	gV = m.G5
	if j != gV {
		goto b9
	}
aH:
	gW = m.G12
	em = base.B2i32(j == gW)
ca:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if em == 0 {
		goto cb
	}
	if 1073741823 < I {
		goto aI
	}
	en = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = en
	if en != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aI:
	eo = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[1])))
	bC = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[4])))
	gY = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, gX, bC, gY)
	a = m.M
	if aB == 0 {
		goto cc
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ep {
		C = aB
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ep + 1
	C = aB
aJ:
	g2 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	g3 = m.G21
	if g2 == g3 {
		goto cd
	}
	aC = C
	ew = b + 60
	Z = 0
	ex = -2147483647
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	u = Fn811(m, aC, ew, ex)
	a = m.M
	if Z == 0 {
		goto C
	}
	ey = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ey {
		goto C
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ez
	if ez != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	eA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eA {
		goto aK
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eB
	if eB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aK:
	if u != 0 {
		goto cf
	}
	d = 0
	e = c
	f = 130
	goto a
b9:
	ek = 0
	el = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if ek <= el {
		em = el
		goto ca
	}
	K = ek
	L = j
	N = 0
	O = 128
	goto g
aL:
	d = 0
	e = c
	f = 130
	goto a
cb:
	bD = 0
	if 1073741823 < I {
		k = bD
		l = c
		n = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = I + 1
	if I == 1073741823 {
		k = bD
		l = c
		n = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	if I == 0 {
		bK = j
		goto ad
	}
	k = bD
	l = c
	n = j
	goto b
cc:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto cg
	}
	gZ = m.G15
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_GivenExceptionMatches(m, eq, g0)
	a = m.M
	if g1 == 0 {
		goto aL
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	er = Fn817(m, bC)
	a = m.M
	if er != 0 {
		C = er
		goto aJ
	}
	goto aL
cd:
	bE = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(C)+12))
	es = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < es {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = es + 1
ch:
	et = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < et {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = et + 1
ci:
	eu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eu {
		goto aM
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ev
	if ev != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	aC = bE
	ew = b + 56
	Z = bF
	ex = 2
	goto ce
cf:
	eC = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[10])))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[11])))
	if eD < 1 {
		goto aN
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if g4 != 16 {
		goto aN
	}
	eE = m.G1
	eF = eD + -1
	*(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[11]))) = eF
	aD = *(*int32)(unsafe.Add(a, uint32(eE+818932+eF<<2)+796))
	fg = 0
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = fg
	*(*int64)(unsafe.Add(a, uint32(aD))) = fg
	g5 = m.Env.PyObject_Init(m, aD, aT)
	a = m.M
	m.Env.PyObject_GC_Track(m, aD)
	a = m.M
	J = aD
cj:
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = u
	eK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eK {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eK + 1
ck:
	g7 = m.G2
	aE = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[12])))
	g9 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[13])))
	ha = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[14])))
	hb = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[15])))
	hc = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[16])))
	D = Fn819(m, g8, g7+314, g9, J, ha, hb, hc)
	a = m.M
	if D == 0 {
		aF = J
		goto D
	}
	eL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eL {
		goto aO
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eM
	if eM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aO:
	eN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eN {
		goto aP
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eO
	if eO != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aP:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(D)+60)))
	he = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+60)) = uint8(he)
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG
	if hd == bG {
		goto bo
	}
	hf = m.G1
	hg = m.G24
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	m.Env.PyErr_SetString(m, hh, hf+49784)
	a = m.M
	eU = bG
	goto ac
D:
	aU = 129
	eP = m.G1
	Fn814(m, eP+31246, aU, eP+3294)
	a = m.M
	bH = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eQ {
		aV = bH
		aW = u
		aX = aU
		goto j
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eR
	if eR != 0 {
		aV = bH
		aW = u
		aX = aU
		goto j
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aV = bH
	aW = u
	aX = aU
	goto j
aN:
	g6 = *(*int32)(unsafe.Add(a, uint32(aT)+152))
	eG = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, aT, 0)
	a = m.M
	if eG != 0 {
		J = eG
		goto cj
	}
	eH = m.G5
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < eI {
		aF = eH
		goto D
	}
	eJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eI + 1
	aF = eJ
	goto D
}
func Fn1110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bS, fO, b, bT, bf, fP, fQ, fR, bU, fS, bV, fT, bW, bX, O, bY int32
	var bZ, b0, fU, fV, fW, fX, fY, ak, b1, b2, bg, fZ, f0, f1, f2, b3 int32
	var f3, f4, ad, f5, f6, v, b4, al, b5, b6, c, b7, f7, f8, b8, aU int32
	var f9, b9, ca, cb, cc, cd, am, aV, ga, gb, gc, ce, d, bh, cf, an int32
	var bi, t, E, s, w, gd, ge, cg, gf, bj, ch, bk, ci, bl, cj, bm int32
	var ck, cl, gg, gh, gi, bn, cm, cn, co, gj, bo, gk, ao, cp, cq, gl int32
	var gm, gn, cr, x, cs, z, ct, cu, gp, gq, gr, cv, bp, gs, gt, gu int32
	var gv, gw, gx, cw, cx, cy, cz, cA, gy, gz, bq, br, cB, cC, cD, cE int32
	var cF, ae, ap, cG, aW, cH, cI, cJ, cK, cL, cM, cN, e, aX, cO, cP int32
	var gA, cQ, gB, cR, gC, gD, g, L, cS, cT, cU, gE, cV, gF, cW, gG int32
	var gH, f, cX, cY, cZ, gI, c0, gJ, c1, gK, gL, P, c2, c3, c4, c5 int32
	var c6, c7, gM, bs, gN, aq, c8, c9, gO, gP, gQ, da, F, gR, db, gS int32
	var dc, gT, gU, G, bt, dd, de, gV, gW, bu, bv, df, dg, dh, di, af int32
	var ar, dj, dk, dl, A, dm, dn, do, dp, as, dq, gX, gY, gZ, g0, dr int32
	var ds, dt, du, dv, dw, g1, bw, g2, at, dx, dy, g3, g4, g5, dz, H int32
	var g6, dA, g7, dB, g8, g9, I, bx, dC, dD, ha, hb, by, bz, dE, dF int32
	var dG, dH, ag, au, dI, dJ, dK, B, dL, dM, dN, dO, bA, hc, hd, he int32
	var hf, dP, dQ, dR, dS, dT, dU, hg, bB, hh, av, dV, dW, hi, hj, hk int32
	var dX, J, hl, hm, bC, bD, dY, dZ, d0, d1, aw, ah, d2, d3, d4, r int32
	var d5, d6, d7, d8, aY, d9, ea, eb, hn, bE, ho, ax, ec, ed, hp, hq int32
	var hr, ee, C, ef, hs, bF, ht, ay, eg, eh, hu, hv, hw, ei, Q, hx int32
	var hy, bG, bH, ej, ek, el, em, R, en, ai, eo, hz, S, ep, bI, eq int32
	var er, es, et, eu, ev, ew, ex, bJ, ey, ez, eA, eB, y, aZ, hA, hB int32
	var eC, hC, eD, hD, hE, T, eE, eF, eG, hF, eH, eI, hG, eJ, hH, eK int32
	var hI, hJ, eL, eM, bK, bL, bM, bN, eN, eO, u, bO, K, eP, eQ, eR int32
	var hK, eS, hL, eT, hM, hN, U, eU, hO, eV, eW, eX, eY, eZ, bP, e0 int32
	var e1, e2, h, i, j, k, l, n, o, p, q, e3, a0, a1, aj, a2 int32
	var az, a3, a4, a5, a6, a7, a8, e4, e5, e6, e7, bQ, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, e8, e9, aK, V, W, aL, a9, aM, aN, X int32
	var Y, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, bR, fl, fm, fn int32
	var fo, fp, aO, aP, aQ, aR, aS, fq, fr, Z, aa, ab, D, ac, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, N, ba, fD, fE, bb, fF, fG int32
	var bc, fH, fI, bd, fJ, fK, be, fL, fM, fN, aT int32
	var hP, hQ int64
	_, _, _ = fY, f2, gc
	bS = 0
	fO = m.G0
	b = fO - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bT = m.G1
	hP = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(bT)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hQ
	if l3 == bS {
		goto L
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf < 0 {
		goto b
	}
	if bf == 0 {
		goto L
	}
	if l2 != 0 {
		goto M
	}
	fP = m.G1
	fQ = Fn1066(m, l3, l1+l2<<2, b+64, b+80, 0, bf, fP+46054)
	a = m.M
	if -1 < fQ {
		goto aF
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = fR
aG:
	if ak == 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b1 {
		goto b
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b2
	if b2 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
b:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bd == 0 {
		goto i
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fJ {
		goto i
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fK
	if fK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
i:
	be = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if be == 0 {
		goto j
	}
	fL = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fL {
		goto j
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fM
	if fM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
j:
	fN = m.G1
	Fn969(m, fN+46035, 433, fN+4316)
	a = m.M
	aT = 0
d:
	m.G0 = b + 96
	return aT
c:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ba == 0 {
		goto k
	}
	fD = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fD {
		goto k
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fE
	if fE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
k:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bb == 0 {
		goto l
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fF {
		goto l
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fG
	if fG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
l:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bc == 0 {
		aT = N
		goto d
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fH {
		aT = N
		goto d
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fI
	if fI != 0 {
		aT = N
		goto d
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aT = N
	goto d
aH:
	fC = m.G1
	Fn969(m, fC+46035, 436, fC+4316)
	a = m.M
	N = 0
	goto c
e:
	if ab == 0 {
		goto m
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fs {
		goto m
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ft
	if ft != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
m:
	if Z == 0 {
		goto n
	}
	fu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fu {
		goto n
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fv
	if fv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
n:
	if aa == 0 {
		goto o
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fw {
		goto o
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fx
	if fx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	if ac == 0 {
		goto p
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fy {
		goto p
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fz
	if fz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	if D != 0 {
		goto aI
	}
	N = 0
	goto c
q:
	fq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fq {
		Z = aO
		aa = aP
		ab = aQ
		D = aR
		ac = aS
		goto e
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fr
	if fr != 0 {
		Z = aO
		aa = aP
		ab = aQ
		D = aR
		ac = aS
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	Z = aO
	aa = aP
	ab = aQ
	D = aR
	ac = aS
	goto e
N:
	fp = m.G1
	Fn969(m, fp+46035, fm, fp+4316)
	a = m.M
	aO = fl
	aP = fn
	aQ = c
	aR = 0
	aS = fo
	goto q
O:
	bR = 0
	fl = bR
	fm = fk
	fn = bR
	fo = bR
	goto N
f:
	if V == 0 {
		goto r
	}
	fa = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fa {
		goto r
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fb
	if fb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
r:
	if Y == 0 {
		goto s
	}
	fc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fc {
		goto s
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fd
	if fd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	if X == 0 {
		goto t
	}
	fe = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fe {
		goto t
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ff
	if ff != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
t:
	if W == 0 {
		goto u
	}
	fg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fg {
		goto u
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fh
	if fh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	fi = m.G1
	Fn969(m, fi+46035, a9, fi+4316)
	a = m.M
	fj = 0
	if v != 0 {
		aO = aK
		aP = aL
		aQ = aM
		aR = fj
		aS = aN
		goto q
	}
	Z = aK
	aa = aL
	ab = aM
	D = fj
	ac = aN
	goto e
v:
	e8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e8 {
		aK = aA
		V = aB
		W = aC
		aL = aD
		a9 = aE
		aM = aF
		aN = aG
		X = aI
		Y = aJ
		goto f
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e9
	if e9 != 0 {
		aK = aA
		V = aB
		W = aC
		aL = aD
		a9 = aE
		aM = aF
		aN = aG
		X = aI
		Y = aJ
		goto f
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	aK = aA
	V = aB
	W = aC
	aL = aD
	a9 = aE
	aM = aF
	aN = aG
	X = aI
	Y = aJ
	goto f
w:
	e4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e4 {
		goto P
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e5
	if e5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
P:
	if aj == 0 {
		goto x
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e6 {
		goto x
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e7
	if e7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	bQ = 0
	if a6 == bQ {
		aK = a0
		V = a1
		W = bQ
		aL = a2
		a9 = a3
		aM = a4
		aN = a5
		X = a7
		Y = a8
		goto f
	}
	aA = a0
	aB = a1
	aC = bQ
	aD = a2
	aE = a3
	aF = a4
	aG = a5
	aH = a6
	aI = a7
	aJ = a8
	goto v
a:
	e3 = 0
	a0 = h
	a1 = i
	aj = j
	a2 = k
	az = l
	a3 = n
	a4 = o
	a5 = p
	a6 = q
	a7 = e3
	a8 = e3
	goto w
Q:
	an = b + 68
	bi = 0
	t = bi
	E = cf
	s = bi
	w = bi
y:
	if bh != 0 {
		goto aJ
	}
	gd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ge = m.G30
	cg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gd != ge {
		goto aK
	}
	if cg <= E {
		goto g
	}
	gf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(gf+E<<2)))
	ch = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ch < 1073741824 {
		bl = bj
		cj = ch
		goto R
	}
	bm = bj
S:
	e = bm
	aX = E + 1
aL:
	if w == 0 {
		goto z
	}
	cO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cO {
		goto z
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cP
	if cP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	gA = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[19])))
	gB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if cR == 0 {
		goto aM
	}
	gC = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, e, cQ)
	a = m.M
	g = gC
aN:
	L = 0
	if g != 0 {
		goto aO
	}
	cS = 0
	h = e
	i = cS
	j = cS
	k = t
	l = d
	n = 440
	o = c
	p = s
	q = L
	goto a
T:
	d = O
	bh = ce
	cf = 0
	goto Q
M:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV + 46054
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV + 24961
	ga = m.G10
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = m.Env.PyErr_Format(m, gb, aV+94797, b+16)
	a = m.M
	goto b
aP:
	b3 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[21])))
	ad = Fn957(m, f4, b+64, 1)
	a = m.M
	if ad == 0 {
		goto aH
	}
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[20])))
	v = Fn958(m, ad, f6)
	a = m.M
	if v != 0 {
		goto aQ
	}
	b4 = 0
	ca = b4
	cb = ad
	cc = 436
	cd = b4
aR:
	am = 0
	h = ca
	i = am
	j = am
	k = am
	l = cb
	n = cc
	o = cd
	p = am
	q = am
	goto a
L:
	if l2 != 0 {
		goto M
	}
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bg + 46054
	fZ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fZ
	f0 = m.G10
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_Format(m, f1, bg+84514, b)
	a = m.M
	goto b
aF:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bU != 0 {
		bX = bU
		goto aS
	}
	fS = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < bV {
		goto aT
	}
	fT = m.G5
	*(*int32)(unsafe.Add(a, uint32(fT))) = bV + 1
aT:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	bX = bW
aS:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O != 0 {
		goto aU
	}
	bZ = b + 64
aV:
	b0 = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b0 + 46054
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fV
	fW = m.G10
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, b0+84514, b+48)
	a = m.M
	ak = O
	goto aG
aU:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bY != 0 {
		goto aP
	}
	bZ = b + 64 | 4
	goto aV
aQ:
	al = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < al {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = al + 1
	if al == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	b5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b5 {
		goto U
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = b6
	if b6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
U:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		fk = 438
		goto O
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	f7 = m.G30
	if b7 == f7 {
		goto aW
	}
	f8 = m.G31
	if b7 != f8 {
		goto aX
	}
aW:
	b8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b8 {
		ce = 0
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b8 + 1
	ce = 0
	goto T
aX:
	aU = m.Env.PyObject_GetIter(m, O)
	a = m.M
	if aU == 0 {
		fk = 439
		goto O
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(f9)+112))
	if b9 != 0 {
		d = aU
		bh = b9
		cf = -1
		goto Q
	}
	ca = 0
	cb = aU
	cc = 439
	cd = c
	goto aR
V:
	e2 = 0
	h = e
	i = e2
	j = e2
	k = g
	l = d
	n = 443
	o = c
	p = f
	q = L
	goto a
W:
	e1 = 0
	h = e
	i = e1
	j = as
	k = g
	l = d
	n = 444
	o = c
	p = f
	q = e1
	goto a
B:
	e0 = 0
	h = e
	i = e0
	j = bP
	k = g
	l = d
	n = 446
	o = c
	p = f
	q = e0
	goto a
X:
	eZ = 0
	h = e
	i = eZ
	j = aY
	k = r
	l = d
	n = 448
	o = c
	p = f
	q = eZ
	goto a
aY:
	h = e
	i = 0
	j = aY
	k = r
	l = d
	n = 448
	o = c
	p = f
	q = C
	goto a
g:
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cm {
		goto Y
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cn
	if cn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	co = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[23])))
	bo = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[24])))
	gk = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gj, bo, gk)
	a = m.M
	if ao == 0 {
		goto aZ
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cp {
		x = ao
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cp + 1
	x = ao
Z:
	cs = 453
	z = m.Env.PyDict_New(m)
	a = m.M
	if z != 0 {
		goto a0
	}
	ct = 0
	cy = ct
	cz = ct
a1:
	cA = 0
	aA = w
	aB = cy
	aC = cA
	aD = t
	aE = cs
	aF = c
	aG = s
	aH = x
	aI = cA
	aJ = cz
	goto v
aJ:
	ck = m.T0[bh].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ck != 0 {
		e = ck
		aX = E
		goto aL
	}
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto g
	}
	gg = m.G25
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = Fn993(m, cl, gh)
	a = m.M
	if gi != 0 {
		goto a2
	}
	bn = 0
	h = w
	i = bn
	j = bn
	k = t
	l = d
	n = 439
	o = c
	p = s
	q = bn
	goto a
R:
	*(*int32)(unsafe.Add(a, uint32(bl))) = cj + 1
	bm = bl
	goto S
aK:
	if cg <= E {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d+16+E<<2)))
	ci = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ci {
		bm = bk
		goto S
	}
	bl = bk
	cj = ci
	goto R
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
C:
	fl = w
	fm = 452
	fn = t
	fo = s
	goto N
aZ:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto a3
	}
	gl = m.G15
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_GivenExceptionMatches(m, cq, gm)
	a = m.M
	if gn == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	cr = Fn972(m, bo)
	a = m.M
	if cr == 0 {
		goto C
	}
	x = cr
	goto Z
a4:
	gy = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gz = m.G21
	if gy == gz {
		goto a5
	}
	cF = -2147483647
	ae = 0
	ap = x
	cG = an
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	aW = m.Env.PyObject_VectorcallDict(m, ap, cG, cF, z)
	a = m.M
	if ae == 0 {
		goto D
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cH {
		goto D
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cI
	if cI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
D:
	cJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cJ {
		goto aa
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cK
	if cK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	cL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cL {
		goto ab
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cM
	if cM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ab:
	if aW == 0 {
		goto C
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cN {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cN + 1
a7:
	aO = w
	aP = t
	aQ = c
	aR = aW
	aS = s
	goto q
a0:
	cu = 0
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[25])))
	gr = m.Env.PyDict_SetItem(m, z, gq, bX)
	a = m.M
	if !(cu <= gr) {
		cv = 0
		aA = w
		aB = cu
		aC = z
		aD = t
		aE = cs
		aF = c
		aG = s
		aH = x
		aI = cv
		aJ = cv
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(bp)+84))
	gt = m.G32
	if bp == gt {
		goto ac
	}
	if gs&536870912 != 0 {
		goto ac
	}
	gu = m.G32
	gv = m.Env.PyType_IsSubtype(m, bp, gu)
	a = m.M
	if gv == 0 {
		goto a8
	}
ac:
	gw = Fn1111(m, z, c)
	a = m.M
	cw = gw
a9:
	cx = 0
	if cx <= cw {
		goto a4
	}
	cy = cx
	cz = z
	goto a1
a8:
	gx = Fn1112(m, z, c)
	a = m.M
	cw = gx
	goto a9
a5:
	bq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	br = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cB {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cB + 1
ba:
	cC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cC {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cC + 1
bb:
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto ad
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	if cE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	cF = 2
	ae = br
	ap = bq
	cG = b + 64
	goto a6
aM:
	gD = m.Env.PyObject_GetAttr(m, e, cQ)
	a = m.M
	g = gD
	goto aN
aO:
	if t == 0 {
		goto E
	}
	cT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cT {
		goto E
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cU
	if cU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	gE = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[26])))
	gF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if cW == 0 {
		goto bc
	}
	gG = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, g, cV)
	a = m.M
	f = gG
bd:
	if f != 0 {
		goto be
	}
	cX = 0
	h = e
	i = cX
	j = cX
	k = g
	l = d
	n = 441
	o = c
	p = s
	q = L
	goto a
bc:
	gH = m.Env.PyObject_GetAttr(m, g, cV)
	a = m.M
	f = gH
	goto bd
be:
	if s == 0 {
		goto F
	}
	cY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cY {
		goto F
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cZ
	if cZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	gI = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[27])))
	gJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if c1 == 0 {
		goto bf
	}
	gK = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, v, c0)
	a = m.M
	P = gK
bg:
	c2 = 442
	if P != 0 {
		goto bh
	}
	c3 = 0
	h = e
	i = c3
	j = c3
	k = g
	l = d
	n = c2
	o = c
	p = f
	q = L
	goto a
bf:
	gL = m.Env.PyObject_GetAttr(m, v, c0)
	a = m.M
	P = gL
	goto bg
bh:
	c4 = m.Env.PyObject_IsInstance(m, g, P)
	a = m.M
	if c4 == -1 {
		h = e
		i = 0
		j = P
		k = g
		l = d
		n = c2
		o = c
		p = f
		q = L
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c5 {
		goto ae
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c6
	if c6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ae:
	if c4 != 0 {
		goto bi
	}
	u = g
h:
	bO = 451
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K != 0 {
		goto bj
	}
	eP = 0
	h = e
	i = eP
	j = eP
	k = u
	l = d
	n = bO
	o = c
	p = f
	q = L
	goto a
af:
	goto aY
bi:
	c7 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[23])))
	bs = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[28])))
	gN = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gM, bs, gN)
	a = m.M
	if aq == 0 {
		goto bk
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c8 {
		F = aq
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = c8 + 1
	F = aq
ag:
	gR = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[29])))
	gS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dc == 0 {
		goto bl
	}
	gT = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, F, db)
	a = m.M
	G = gT
bm:
	bt = 443
	if G != 0 {
		goto bn
	}
	h = e
	i = F
	j = 0
	k = g
	l = d
	n = bt
	o = c
	p = f
	q = L
	goto a
bk:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto bo
	}
	gO = m.G15
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_GivenExceptionMatches(m, c9, gP)
	a = m.M
	if gQ == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	da = Fn972(m, bs)
	a = m.M
	if da == 0 {
		goto V
	}
	F = da
	goto ag
bl:
	gU = m.Env.PyObject_GetAttr(m, F, db)
	a = m.M
	G = gU
	goto bm
bn:
	dd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dd {
		goto ah
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = de
	if de != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ah:
	gV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	gW = m.G21
	if gV == gW {
		goto bp
	}
	af = 0
	ar = G
	dj = -2147483647
	dk = an
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	dl = 0
	A = Fn965(m, ar, dk, dj, dl)
	a = m.M
	if af == dl {
		goto G
	}
	dm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dm {
		goto G
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dn
	if dn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
G:
	do = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < do {
		goto ai
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dp
	if dp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ai:
	as = 0
	if A != 0 {
		goto br
	}
	dq = 0
	h = e
	i = dq
	j = as
	k = g
	l = d
	n = bt
	o = c
	p = f
	q = dq
	goto a
bp:
	bu = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(G)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < df {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = df + 1
bs:
	dg = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dg {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dg + 1
bt:
	dh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dh {
		goto aj
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = di
	if di != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aj:
	af = bv
	ar = bu
	dj = 2
	dk = b + 64
	goto bq
br:
	gX = m.G12
	if A == gX {
		goto ak
	}
	gY = m.G11
	if A == gY {
		goto ak
	}
	gZ = m.G5
	if A != gZ {
		goto bu
	}
ak:
	g0 = m.G12
	dt = base.B2i32(A == g0)
bv:
	du = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < du {
		goto al
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dv
	if dv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	if dt != 0 {
		goto am
	}
	dw = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[23])))
	bw = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[28])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, g1, bw, g2)
	a = m.M
	if at == 0 {
		goto bw
	}
	dx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dx {
		H = at
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dx + 1
	H = at
an:
	g6 = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[30])))
	g7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(g7)+72))
	if dB == 0 {
		goto bx
	}
	g8 = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, H, dA)
	a = m.M
	I = g8
by:
	bx = 444
	if I != 0 {
		goto bz
	}
	h = e
	i = 0
	j = as
	k = g
	l = d
	n = bx
	o = c
	p = f
	q = H
	goto a
bA:
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eN {
		u = r
		goto h
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eO
	if eO != 0 {
		u = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	u = r
	goto h
H:
	h = e
	i = bK
	j = bL
	k = bM
	l = d
	n = bN
	o = c
	p = f
	q = 0
	goto a
bu:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if dr <= ds {
		dt = ds
		goto bv
	}
	bK = dr
	bL = A
	bM = g
	bN = bt
	goto H
am:
	dU = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[23])))
	bB = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[31])))
	hh = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hg, bB, hh)
	a = m.M
	if av == 0 {
		goto bB
	}
	dV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dV {
		J = av
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dV + 1
	J = av
ao:
	hl = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hm = m.G21
	if hl == hm {
		goto bC
	}
	aw = J
	ah = 0
	d2 = -2147483647
	d3 = an
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	d4 = 0
	r = Fn965(m, aw, d3, d2, d4)
	a = m.M
	if ah == d4 {
		goto I
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d5 {
		goto I
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d6
	if d6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
I:
	d7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d7 {
		goto ap
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d8
	if d8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ap:
	aY = 0
	if r == aY {
		bP = aY
		goto B
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d9 {
		goto aq
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ea
	if ea != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	eb = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[23])))
	bE = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[32])))
	ho = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hn, bE, ho)
	a = m.M
	if ax == 0 {
		goto bE
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ec {
		C = ax
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ec + 1
	C = ax
ar:
	ef = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[23])))
	bF = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[33])))
	ht = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hs, bF, ht)
	a = m.M
	if ay == 0 {
		goto bF
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eg {
		Q = ay
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eg + 1
	Q = ay
as:
	hx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hy = m.G21
	if hx == hy {
		goto bG
	}
	R = 0
	en = -2147483648
	ai = C
	eo = an
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	hz = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[34])))
	if S != 0 {
		goto bI
	}
	ey = R
	ez = ai
	eA = Q
bJ:
	eB = 0
	a0 = e
	a1 = ey
	aj = eB
	a2 = r
	az = d
	a3 = 448
	a4 = c
	a5 = f
	a6 = ez
	a7 = eA
	a8 = eB
	goto w
bw:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto bK
	}
	g3 = m.G15
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, dy, g4)
	a = m.M
	if g5 == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	dz = Fn972(m, bw)
	a = m.M
	if dz == 0 {
		goto W
	}
	H = dz
	goto an
bx:
	g9 = m.Env.PyObject_GetAttr(m, H, dA)
	a = m.M
	I = g9
	goto by
bz:
	dC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dC {
		goto at
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dD
	if dD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	ha = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hb = m.G21
	if ha == hb {
		goto bL
	}
	ag = 0
	au = I
	dI = -2147483647
	dJ = an
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	dK = 0
	B = Fn965(m, au, dJ, dI, dK)
	a = m.M
	if ag == dK {
		goto J
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dL {
		goto J
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dM
	if dM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
J:
	dN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dN {
		goto au
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dO
	if dO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
au:
	if B != 0 {
		goto bN
	}
	bA = 0
	h = e
	i = bA
	j = bA
	k = g
	l = d
	n = bx
	o = c
	p = f
	q = bA
	goto a
bL:
	by = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dE {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dE + 1
bO:
	dF = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dF {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dF + 1
bP:
	dG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dG {
		goto av
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dH
	if dH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
av:
	ag = bz
	au = by
	dI = 2
	dJ = b + 64
	goto bM
bN:
	hc = m.G12
	if B == hc {
		goto aw
	}
	hd = m.G11
	if B == hd {
		goto aw
	}
	he = m.G5
	if B != he {
		goto bQ
	}
aw:
	hf = m.G12
	dR = base.B2i32(B == hf)
bR:
	dS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dS {
		goto ax
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dT
	if dT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ax:
	if dR != 0 {
		goto am
	}
	u = g
	goto h
bQ:
	dP = 0
	dQ = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if dP <= dQ {
		dR = dQ
		goto bR
	}
	bK = dP
	bL = B
	bM = g
	bN = bx
	goto H
bB:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto bS
	}
	hi = m.G15
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_GivenExceptionMatches(m, dW, hj)
	a = m.M
	if hk == 0 {
		bP = as
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	dX = Fn972(m, bB)
	a = m.M
	if dX == 0 {
		bP = as
		goto B
	}
	J = dX
	goto ao
bC:
	bC = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dY {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dY + 1
bT:
	dZ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dZ {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dZ + 1
bU:
	d0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d0 {
		goto ay
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d1
	if d1 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ay:
	aw = bC
	ah = bD
	d2 = 2
	d3 = b + 64
	goto bD
bE:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto bV
	}
	hp = m.G15
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_GivenExceptionMatches(m, ed, hq)
	a = m.M
	if hr == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	ee = Fn972(m, bE)
	a = m.M
	if ee == 0 {
		goto X
	}
	C = ee
	goto ar
bF:
	eh = m.Env.PyErr_Occurred(m)
	a = m.M
	if eh == 0 {
		goto bW
	}
	hu = m.G15
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_GivenExceptionMatches(m, eh, hv)
	a = m.M
	if hw == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	ei = Fn972(m, bF)
	a = m.M
	if ei == 0 {
		goto af
	}
	Q = ei
	goto as
bG:
	bG = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ej {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ej + 1
bX:
	ek = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ek {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ek + 1
bY:
	el = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < el {
		goto az
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = em
	if em != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
az:
	R = bH
	en = 1
	ai = bG
	eo = b + 64
	goto bH
bZ:
	y = m.Env.PyList_New(m, int32(1))
	a = m.M
	if y != 0 {
		goto b0
	}
	aZ = 0
	a0 = e
	a1 = aZ
	aj = aZ
	a2 = r
	az = d
	a3 = 448
	a4 = c
	a5 = f
	a6 = aZ
	a7 = aZ
	a8 = bI
	goto w
bI:
	ep = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ep {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ep + 1
b1:
	bI = m.Env.PyObject_Vectorcall(m, ai, eo, en, S)
	a = m.M
	if R == 0 {
		goto K
	}
	eq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eq {
		goto K
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = er
	if er != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
K:
	es = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < es {
		goto aA
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = et
	if et != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aA:
	eu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eu {
		goto aB
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ev
	if ev != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aB:
	ew = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ew {
		goto aC
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ex
	if ex != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aC:
	if bI != 0 {
		goto bZ
	}
	bJ = 0
	ey = bJ
	ez = bJ
	eA = bJ
	goto bJ
b0:
	hA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(hA))) = bI
	hB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[35])))
	hC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(hC)+72))
	if eD == 0 {
		goto b2
	}
	hD = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, r, eC)
	a = m.M
	T = hD
b3:
	eE = 449
	if T != 0 {
		goto b4
	}
	eF = 0
	h = e
	i = eF
	j = y
	k = r
	l = d
	n = eE
	o = c
	p = f
	q = eF
	goto a
b2:
	hE = m.Env.PyObject_GetAttr(m, r, eC)
	a = m.M
	T = hE
	goto b3
b4:
	eG = 0
	hF = m.Env.PyList_Extend(m, y, T)
	a = m.M
	if !(eG <= hF) {
		h = e
		i = eG
		j = y
		k = r
		l = d
		n = eE
		o = c
		p = f
		q = T
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eH {
		goto aD
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eI
	if eI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aD:
	hG = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[35])))
	hH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(hH)+76))
	if eK == 0 {
		goto b5
	}
	hI = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, r, eJ, y)
	a = m.M
	eL = hI
b6:
	eM = 0
	if eM <= eL {
		goto bA
	}
	bK = eM
	bL = y
	bM = r
	bN = 447
	goto H
b5:
	hJ = m.Env.PyObject_SetAttr(m, r, eJ, y)
	a = m.M
	eL = hJ
	goto b6
bj:
	eQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eQ {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eQ + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = f
	eR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eR {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eR + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = u
	hK = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[36])))
	hL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(hL)+72))
	if eT == 0 {
		goto b9
	}
	hM = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, e, eS)
	a = m.M
	U = hM
ca:
	if U != 0 {
		goto cb
	}
	h = e
	i = 0
	j = K
	k = u
	l = d
	n = bO
	o = c
	p = f
	q = L
	goto a
b9:
	hN = m.Env.PyObject_GetAttr(m, e, eS)
	a = m.M
	U = hN
	goto ca
cb:
	eU = 0
	hO = m.Env.PyDict_SetItem(m, c, U, K)
	a = m.M
	if !(eU <= hO) {
		h = e
		i = eU
		j = K
		k = u
		l = d
		n = bO
		o = c
		p = f
		q = U
		goto a
	}
	eV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eV {
		goto aE
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eW
	if eW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aE:
	eX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eX {
		t = u
		E = aX
		s = f
		w = e
		goto y
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eY
	if eY != 0 {
		t = u
		E = aX
		s = f
		w = e
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	t = u
	E = aX
	s = f
	w = e
	goto y
aI:
	fA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fA {
		N = D
		goto c
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fB
	if fB != 0 {
		N = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	N = D
	goto c
}
func Fn2169(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fy, b, co, fz, aI, cp, bu, cq, fA, fB, bv, fC, fD, fE, fF, aJ int32
	var fG, fH, fI, fJ, fK, fL, aK, fM, fN, fO, cr, cs, fP, fQ, fR, fS int32
	var fT, aL, ct, cu, aM, cv, cw, cx, d, bw, fU, fV, cy, cz, fW, bx int32
	var fX, aN, cA, cB, fY, fZ, f0, cC, cD, cE, cF, e, cG, f1, cH, f2 int32
	var f3, f4, by, f5, f6, cI, cJ, f7, bz, B, cK, cL, f8, cM, cN, cO int32
	var f9, ga, bA, bB, cP, cQ, gb, T, t, cR, l, bC, bD, C, D, E int32
	var cS, gc, gd, U, cT, cU, h, cV, cW, cX, cY, ge, cZ, V, c0, gf int32
	var gg, bE, u, gh, gi, c1, c2, c3, c4, bF, c5, gj, c6, gk, aO, bG int32
	var aP, c7, aQ, af, F, G, v, gl, gm, c8, gn, bH, c9, bI, da, bJ int32
	var db, aR, bK, dc, gp, gq, gr, dd, de, gs, df, W, dg, dh, n, di int32
	var dj, gt, bL, gu, bM, dk, dl, aS, dm, dn, H, gv, gw, gx, aT, bN int32
	var do, dp, dq, dr, ds, ag, bO, dt, du, X, dv, dw, dx, dy, dz, g int32
	var gy, gz, o, bP, gA, gB, p, dA, gC, gD, Y, ah, dB, dC, bQ, bR int32
	var dD, dE, I, ai, aU, aV, dF, aj, dG, dH, J, gE, gF, Z, ak, dI int32
	var dJ, bS, bT, dK, dL, aW, K, al, aX, k, dM, dN, dO, dP, bU, dQ int32
	var gG, gH, dR, dS, bV, gI, dT, bW, dU, dV, aY, w, x, y, z, gJ int32
	var gK, dW, aa, gL, bX, dX, bY, dY, bZ, dZ, gM, aZ, b0, b1, d0, gN int32
	var gO, gP, d1, d2, a0, gQ, gR, A, a1, gS, q, r, gT, gU, am, d3 int32
	var d4, d5, i, d6, d7, gV, gW, gX, gY, gZ, g0, d8, d9, ea, eb, ec int32
	var ed, ee, g1, ef, eg, c, eh, g2, g3, ei, ej, b2, ek, g4, b3, b4 int32
	var el, g5, em, b5, en, eo, an, g6, g7, g8, g9, b6, ep, eq, ha, hb int32
	var hc, a2, er, a3, es, b7, et, ao, ap, eu, f, ev, ew, ex, hd, he int32
	var a4, aq, hf, ab, ey, hg, hh, hi, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, L, N, ar, eI, eJ, eK, eL, eM, eN, eO, eP, b8, hj, a5, b9 int32
	var ca, eQ, eR, hk, hl, hm, hn, ho, cb, a6, a7, a8, a9, ac, as, at int32
	var ad, au, ae, eS, cc, av, cd, ce, cf, cg, ch, eT, eU, eV, ba, bb int32
	var ci, cj, ck, cl, bc, bd, be, bf, eW, eX, O, P, Q, eY, eZ, aw int32
	var e0, e1, ax, ay, az, aA, cm, e2, e3, bg, bh, bi, e4, e5, e6, e7 int32
	var e8, cn, bj, bk, bl, R, bm, S, bn, bo, e9, fa, bp, fb, fc, fd int32
	var fe, ff, fg, bq, fh, fi, br, fj, fk, fl, aB, aC, aD, aE, aF, fm int32
	var fn, fo, fp, fq, fr, fs, ft, j, s, bs, fu, fv, bt, fw, fx, aG int32
	var aH int32
	var hp int64
	_, _, _, _, _, _, _, _ = fF, fI, fO, fT, f4, g9, hc, ho
	fy = m.G0
	b = fy - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	co = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fz
	hp = *(*int64)(unsafe.Add(a, uint32(co)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hp
	if l3 == 0 {
		goto T
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto a
	}
	if aI == 0 {
		goto T
	}
	cp = l1 + l2<<2
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ + 46258
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ + 95378
	fG = m.G10
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, aJ+94797, b+16)
	a = m.M
d:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aM == 0 {
		goto m
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cv {
		goto m
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cw
	if cw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	cx = m.G1
	Fn1806(m, cx+46231, 1143, cx+2056)
	a = m.M
	aG = b
	aH = 0
e:
	m.G0 = aG + 208
	return aH
az:
	d = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bw
	fU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU)+87)))
	if fV&32 == bw {
		goto aA
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cy
	cz = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[39])))
	bx = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[40])))
	fX = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, fW, bx, fX)
	a = m.M
	if aN == cy {
		goto aB
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cA {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cA + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aN
aD:
	cF = 0
	e = m.Env.PyList_New(m, cF)
	a = m.M
	if e != 0 {
		goto aE
	}
	bh = cF
	bi = 1147
n:
	e4 = 0
	e5 = bh
	e6 = e4
	e7 = bi
	e8 = e4
aF:
	cn = 0
	bj = cn
	bk = e5
	bl = e6
	R = cn
	bm = e7
	S = cn
	bn = e8
o:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bo == 0 {
		goto p
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < e9 {
		goto p
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fa
	if fa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
p:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bp == 0 {
		goto q
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fb {
		goto q
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fc
	if fc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
q:
	if R == 0 {
		goto r
	}
	fd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fd {
		goto r
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fe
	if fe != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	if S == 0 {
		goto s
	}
	ff = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ff {
		goto s
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fg
	if fg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
s:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bq == 0 {
		goto t
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fh {
		goto t
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fi
	if fi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
t:
	br = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if br == 0 {
		goto u
	}
	fj = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fj {
		goto u
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fk
	if fk != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
u:
	fl = m.G1
	Fn1806(m, fl+46231, bm, fl+2056)
	a = m.M
	aB = bj
	aC = bk
	aD = bl
	aE = 0
	aF = bn
aG:
	if aC == 0 {
		goto v
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fm {
		goto v
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fn
	if fn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
v:
	if aF == 0 {
		goto w
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fo {
		goto w
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fp
	if fp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
w:
	if aD == 0 {
		goto x
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fq {
		goto x
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fr
	if fr != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
x:
	if aB == 0 {
		j = b
		s = aE
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fs {
		j = b
		s = aE
		goto c
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ft
	if ft != 0 {
		j = b
		s = aE
		goto c
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	j = b
	s = aE
c:
	bs = *(*int32)(unsafe.Add(a, uint32(j)+160))
	if bs == 0 {
		goto y
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fu {
		goto y
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fv
	if fv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
y:
	bt = *(*int32)(unsafe.Add(a, uint32(j)+164))
	if bt == 0 {
		aG = j
		aH = s
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fw {
		aG = j
		aH = s
		goto e
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fx
	if fx != 0 {
		aG = j
		aH = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aG = j
	aH = s
	goto e
a:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aL == 0 {
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ct {
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cu
	if cu != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto d
U:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cr != 0 {
		goto az
	}
	cs = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cs + 46258
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fQ
	fR = m.G10
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, cs+84514, b+48)
	a = m.M
	goto a
aw:
	fJ = m.G1
	fK = Fn2072(m, l3, cp, b+168, b+160, l2, aI, fJ+46258)
	a = m.M
	if fK < 0 {
		goto a
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if fL != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aK + 46258
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aK + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aK + 95378
	fM = m.G10
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_Format(m, fN, aK+94797, b+128)
	a = m.M
	goto a
T:
	if l2 != 1 {
		goto ay
	}
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bv + 46258
	fC = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fC
	fD = m.G10
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_Format(m, fE, bv+84514, b)
	a = m.M
	goto a
ax:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cq {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cq + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bu
	fA = m.G1
	fB = Fn2072(m, l3, cp, b+168, b+160, l2, aI, fA+46258)
	a = m.M
	if fB < 0 {
		goto a
	}
	goto U
aA:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		j = b
		s = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cE + 1
	j = b
	s = d
	goto c
aB:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto V
	}
	fY = m.G15
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, cB, fZ)
	a = m.M
	if f0 != 0 {
		goto aI
	}
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cC
	bh = cC
	bi = 1146
	goto n
V:
	cD = Fn1813(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cD
	if cD != 0 {
		goto aD
	}
	bh = 0
	bi = 1146
	goto n
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
aE:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cG
	f1 = m.G5
	if d != f1 {
		goto aJ
	}
	cH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cH + 18391
	f2 = m.G4
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, cH+95018, b+64)
	a = m.M
	cL = cG
aK:
	e2 = cL
	e3 = 1149
aL:
	bg = 0
	bj = bg
	bk = e2
	bl = bg
	R = e
	bm = e3
	S = bg
	bn = bg
	goto o
W:
	bC = b + 172
	bD = 0
	C = bD
	D = bD
	E = bD
	cS = cR
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	gc = *(*int32)(unsafe.Add(a, uint32(b)+192))
	gd = Fn2103(m, l, gc, b+196, b+184, b+180, cS)
	a = m.M
	switch gd + 1 {
	case 0:
		ci = C
		cj = D
		ck = E
		cl = 1149
		goto X
	case 1:
		goto aN
	default:
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if E == 0 {
		goto z
	}
	cT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cT {
		goto z
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cU
	if cU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	h = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if C == 0 {
		goto A
	}
	cV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cV {
		goto A
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cW
	if cW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+87)))
	if ge&2 == cX {
		goto aO
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cZ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cZ + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h
	bE = cY
	u = h
aQ:
	gh = m.G30
	if bE == gh {
		goto aR
	}
	gi = m.G31
	if bE != gi {
		goto aS
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = u
	c1 = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c2 {
		aQ = c1
		af = c1
		goto B
	}
	c3 = c2 + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = c3
	c4 = 0
	aO = c4
	bG = c3
	aP = c4
aT:
	if 1073741823 < bG {
		aQ = aO
		af = aP
		goto B
	}
	c7 = bG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c7
	if c7 != 0 {
		aQ = aO
		af = aP
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	aQ = aO
	af = aP
B:
	F = aQ
	G = D
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if af != 0 {
		goto aV
	}
	gl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gm = m.G30
	c8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if gl != gm {
		goto aW
	}
	if c8 <= F {
		goto f
	}
	gn = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(gn+F<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if c9 < 1073741824 {
		bJ = bH
		db = c9
		goto Y
	}
	aR = bH
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aR
	df = F + 1
	W = aR
aX:
	if G == 0 {
		goto C
	}
	dg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dg {
		goto C
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dh
	if dh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n
	if n != 0 {
		goto aY
	}
	eV = 1148
aZ:
	bc = h
	bd = W
	be = U
	bf = eV
a0:
	eW = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eW {
		O = bc
		P = be
		Q = bf
		goto D
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eX
	if eX != 0 {
		O = bc
		P = be
		Q = bf
		goto D
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	O = bc
	P = be
	Q = bf
D:
	if O == 0 {
		goto E
	}
	eY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eY {
		goto E
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eZ
	if eZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
E:
	aw = 0
	if P == aw {
		ax = aw
		ay = e
		az = Q
		aA = l
		goto g
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e0 {
		ax = aw
		ay = e
		az = Q
		aA = l
		goto g
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e1
	if e1 != 0 {
		ax = aw
		ay = e
		az = Q
		aA = l
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ax = aw
	ay = e
	az = Q
	aA = l
g:
	cm = 0
	bj = cm
	bk = ax
	bl = cm
	R = ay
	bm = az
	S = aA
	bn = cm
	goto o
aa:
	cR = 0
	l = B
	goto W
b:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = t
	if t != 0 {
		cR = T
		l = t
		goto W
	}
	e2 = 0
	e3 = 1149
	goto aL
a1:
	gb = m.Env.PyObject_GetIter(m, d)
	a = m.M
	T = bz
	t = gb
	goto b
a2:
	cO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	f9 = m.G31
	if cO == f9 {
		goto aa
	}
	ga = m.G30
	if cO == ga {
		goto aa
	}
	bA = m.Env.PyObject_GetIter(m, B)
	a = m.M
	bB = 0
	cP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cP {
		T = bB
		t = bA
		goto b
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cQ
	if cQ != 0 {
		T = bB
		t = bA
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	T = bB
	t = bA
	goto b
ab:
	f8 = m.Env.PyDict_Size(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f8
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		T = 1
		t = d
		goto b
	}
	cN = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cM + cN
	T = cN
	t = d
	goto b
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 1
	goto ab
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f5 = m.G9
	f6 = m.G1
	if by == f5 {
		goto a3
	}
	cI = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[42])))
	cJ = m.G32
	f7 = base.B2i32(by == cJ)
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f7
	if by == cJ {
		goto ab
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bz
	if cI == bz {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d
	B = m.Env.PyObject_VectorcallMethod(m, cI, b+168, int32(-2147483647), int32(0))
	a = m.M
	if B != 0 {
		goto a2
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cK
	cL = cK
	goto aK
X:
	if cj == 0 {
		O = ci
		P = ck
		Q = cl
		goto D
	}
	bc = ci
	bd = cj
	be = ck
	bf = cl
	goto a0
h:
	ci = h
	cj = ba
	ck = U
	cl = bb
	goto X
aN:
	dm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dm {
		goto ac
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dn
	if dn != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ac:
	Fn1763(m, D)
	a = m.M
	Fn1763(m, C)
	a = m.M
	Fn1763(m, E)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+200))
	gv = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gw = m.G21
	if gv == gw {
		goto a4
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b)+204))
	ds = -2147483647
	ag = H
	bO = gx
	dt = bC
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	du = 0
	X = Fn1802(m, ag, dt, ds, du)
	a = m.M
	Fn1763(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dv {
		goto ad
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dw
	if dw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	dx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dx {
		goto ae
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dy
	if dy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ae:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dz
	if X != 0 {
		goto a6
	}
	bh = dz
	bi = 1146
	goto n
a7:
	eV = 1147
	goto aZ
aO:
	V = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = V
	if V == 0 {
		ba = D
		bb = 1150
		goto h
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c0 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = V
	gf = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(gf))) = h
	gg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bE = gg
	u = V
	goto aQ
aS:
	bF = m.Env.PyObject_GetIter(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bF
	c5 = 1150
	if bF == 0 {
		ba = D
		bb = c5
		goto h
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(gj)+112))
	if c6 == 0 {
		ba = D
		bb = c5
		goto h
	}
	gk = *(*int32)(unsafe.Add(a, uint32(u)))
	aO = -1
	bG = gk
	aP = c6
	goto aT
f:
	dd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dd {
		goto af
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = de
	if de != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
af:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+188))
	C = h
	D = G
	E = U
	cS = gs
	goto aM
aV:
	bK = m.T0[af].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bK
	if bK != 0 {
		df = F
		W = bK
		goto aX
	}
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto f
	}
	gp = m.G25
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = Fn1841(m, dc, gq)
	a = m.M
	if gr != 0 {
		goto a9
	}
	ba = G
	bb = 1150
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = db + 1
	aR = bJ
	goto Z
aW:
	if c8 <= F {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(v+F<<2+16)))
	da = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < da {
		aR = bI
		goto Z
	}
	bJ = bI
	db = da
	goto Y
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
aY:
	di = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < di {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = di + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = U
	dj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dj {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dj + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = W
	gt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gt <= bL {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bL + 1
	gu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(gu+bL<<2))) = n
	aS = 0
F:
	if aS == 0 {
		F = df
		G = W
		goto aU
	}
	goto a7
bc:
	bM = m.Env.PyList_Append(m, e, n)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dk {
		aS = bM
		goto F
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dl
	if dl != 0 {
		aS = bM
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aS = bM
	goto F
a4:
	aT = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(H)+12))
	do = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < do {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = do + 1
bd:
	dp = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dp {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = dp + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aT
	dq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dq {
		goto ag
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dr
	if dr != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ag:
	ds = 2
	ag = aT
	bO = bN
	dt = b + 168
	goto a5
a6:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto bf
	}
	a7 = 1153
	a8 = 0
G:
	a9 = 0
	ac = a9
	as = a9
	at = a9
	ad = a7
	au = a9
	ae = a8
i:
	Fn1763(m, as)
	a = m.M
	Fn1763(m, au)
	a = m.M
	Fn1763(m, at)
	a = m.M
	eS = 0
	if g != 0 {
		cc = eS
		av = g
		cd = eS
		ce = ac
		cf = ad
		cg = ae
		ch = 0
		goto H
	}
	ax = X
	ay = ac
	az = ad
	aA = ae
	goto g
H:
	eT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eT {
		goto ah
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eU
	if eU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ah:
	bj = cc
	bk = X
	bl = cd
	R = ce
	bm = cf
	S = cg
	bn = ch
	goto o
bf:
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[43])))
	o = Fn1801(m, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o
	if o == 0 {
		a7 = 1155
		a8 = 0
		goto G
	}
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bP
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[44])))
	p = Fn1801(m, gB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = p
	dA = 1156
	if p == bP {
		a7 = dA
		a8 = bP
		goto G
	}
	gC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gD = m.G21
	if gC == gD {
		goto bg
	}
	I = p
	ai = 0
	aU = -2147483647
	aV = bC
I:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ai
	dF = 0
	aj = Fn1802(m, I, aV, aU, dF)
	a = m.M
	Fn1763(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dG {
		goto ai
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dH
	if dH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = J
	if aj == J {
		ac = J
		as = J
		at = J
		ad = dA
		au = J
		ae = J
		goto i
	}
	gE = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gF = m.G21
	if gE == gF {
		goto bh
	}
	aW = -2147483646
	K = o
	al = 0
	aX = bC
J:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aj
	k = Fn1802(m, K, aX, aW, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = k
	Fn1763(m, al)
	a = m.M
	dM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dM {
		goto aj
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dN
	if dN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aj:
	dO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dO {
		goto ak
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dP
	if dP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ak:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bU
	if k == bU {
		goto K
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gG = m.G30
	if dQ == gG {
		goto bi
	}
	gH = m.G31
	if dQ != gH {
		goto bj
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = k
	dR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dR {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dR + 1
bk:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dS
	bW = dS
bl:
	dU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dU {
		goto al
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dV
	if dV != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aY
	w = aY
	x = aY
	y = aY
bm:
	z = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bW != 0 {
		goto bn
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gK = m.G30
	dW = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if gJ != gK {
		goto bo
	}
	if dW <= aa {
		goto j
	}
	gL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(gL+aa<<2)))
	dX = *(*int32)(unsafe.Add(a, uint32(bX)))
	if dX < 1073741824 {
		bZ = bX
		dZ = dX
		goto am
	}
	aZ = bX
	b0 = aa
an:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b0 + 1
	c = aZ
bp:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g2 = m.G31
	if eh == g2 {
		goto bq
	}
	g3 = m.G30
	if eh != g3 {
		goto br
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ei != 3 {
		an = ei
		goto ao
	}
	ej = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < ek {
		b3 = ej
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = ek + 1
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b3 = g4
bs:
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	el = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < el {
		em = b3
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = el + 1
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	em = g5
bt:
	b5 = *(*int32)(unsafe.Add(a, uint32(em)+8))
	en = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < en {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = en + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b5
	ao = b2
	ap = b4
ap:
	eu = *(*int32)(unsafe.Add(a, uint32(c)))
	if eu <= 1073741823 {
		goto bv
	}
	L = ao
	N = ap
	ar = b + 200
k:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = eI
	if w == eI {
		goto L
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eJ {
		goto L
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eK
	if eK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	if y == 0 {
		goto M
	}
	eL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eL {
		goto M
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eM
	if eM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if x == 0 {
		goto N
	}
	eO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eO {
		goto N
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eP
	if eP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b8
	hj = m.Env.PyDict_SetItem(m, g, L, N)
	a = m.M
	if hj == b8 {
		w = L
		x = eN
		y = N
		goto bm
	}
	ac = 0
	as = eN
	at = N
	ad = 1154
	au = L
	ae = b8
	goto i
bg:
	Y = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dB {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dB + 1
bw:
	dC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dC {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dC + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Y
	bQ = 2
	bR = b + 168
	dD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dD {
		I = Y
		ai = ah
		aU = bQ
		aV = bR
		goto I
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dE
	if dE != 0 {
		I = Y
		ai = ah
		aU = bQ
		aV = bR
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	I = Y
	ai = ah
	aU = bQ
	aV = bR
	goto I
bh:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dI {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dI + 1
by:
	dJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dJ {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dJ + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Z
	bS = 3
	bT = b + 168
	dK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dK {
		aW = bS
		K = Z
		al = ak
		aX = bT
		goto J
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dL
	if dL != 0 {
		aW = bS
		K = Z
		al = ak
		aX = bT
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	aW = bS
	K = Z
	al = ak
	aX = bT
	goto J
K:
	a7 = 1155
	a8 = bU
	goto G
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = -1
	bV = m.Env.PyObject_GetIter(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bV
	if bV == 0 {
		goto K
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(gI)+112))
	if dT == 0 {
		goto K
	}
	bW = dT
	goto bl
l:
	ac = 0
	as = x
	at = y
	ad = 1155
	au = w
	ae = a6
	goto i
aq:
	a6 = 0
	goto l
O:
	ac = cb
	as = x
	at = y
	ad = 1155
	au = w
	ae = aq
	goto i
P:
	eQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eQ {
		goto ar
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eR
	if eR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	hk = Fn2077(m)
	a = m.M
	if hk != 0 {
		cb = a5
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	hl = m.G1
	hm = m.G24
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_Format(m, hn, hl+48057, b+112)
	a = m.M
	cb = a5
	goto O
j:
	d1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d1 {
		goto as
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d2
	if d2 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
as:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a0
	Fn1763(m, x)
	a = m.M
	Fn1763(m, w)
	a = m.M
	Fn1763(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a0
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[42])))
	A = Fn2105(m, d, a0, gR, b+196, b+188)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = A
	if A != 0 {
		goto bA
	}
	e5 = X
	e6 = a0
	e7 = 1160
	e8 = g
	goto aF
bn:
	b1 = m.T0[bW].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b1
	if b1 != 0 {
		c = b1
		goto bp
	}
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto j
	}
	gN = m.G25
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = Fn1841(m, d0, gO)
	a = m.M
	if gP == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
am:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dZ + 1
	gM = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aZ = bZ
	b0 = gM
	goto an
bo:
	if dW <= aa {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(z+aa<<2+16)))
	dY = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dY {
		aZ = bY
		b0 = aa
		goto an
	}
	bZ = bY
	dZ = dY
	goto am
bA:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a1
	gS = *(*int32)(unsafe.Add(a, uint32(b)+188))
	q = a1
	r = a1
Q:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+196))
	gU = Fn2103(m, A, gT, b+192, b+204, b+200, gS)
	a = m.M
	switch gU + 1 {
	case 0:
		cc = q
		av = A
		cd = r
		ce = a1
		cf = 1160
		cg = 0
		ch = g
		goto H
	case 1:
		goto bB
	default:
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if r == 0 {
		goto R
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d3 {
		goto R
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d4
	if d4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d5
	i = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if q == d5 {
		goto S
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d6 {
		goto S
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d7
	if d7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	gV = m.G5
	if i == gV {
		goto bC
	}
	gW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+87)))
	if gX&2 == 0 {
		q = i
		r = am
		goto Q
	}
	gY = m.G12
	if i == gY {
		goto bD
	}
	gZ = m.G11
	if i != gZ {
		goto bE
	}
bD:
	g0 = m.G12
	ed = base.B2i32(i == g0)
bF:
	if ed != 0 {
		q = i
		r = am
		goto Q
	}
bC:
	ee = 0
	g1 = m.Env.PyDict_SetItem(m, g, am, i)
	a = m.M
	if ee <= g1 {
		q = i
		r = am
		goto Q
	}
	ef = 1162
	eg = ee
bG:
	cc = i
	av = A
	cd = am
	ce = 0
	cf = ef
	cg = eg
	ch = g
	goto H
bB:
	ea = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ea {
		goto at
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eb
	if eb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
at:
	ec = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ec {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ec + 1
bH:
	aB = q
	aC = X
	aD = r
	aE = g
	aF = g
	goto aG
bE:
	d8 = 0
	d9 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if d8 <= d9 {
		ed = d9
		goto bF
	}
	ef = 1161
	eg = d8
	goto bG
au:
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
	L = eE
	N = eG
	ar = eH
	goto k
bv:
	eC = eu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eC
	eD = b + 200
	if eC != 0 {
		L = ao
		N = ap
		ar = eD
		goto k
	}
	eE = ao
	eF = c
	eG = ap
	eH = eD
	goto au
br:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f
	if f == 0 {
		goto aq
	}
	ev = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ev {
		goto av
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ew
	if ew != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ex
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(he)+112))
	aq = m.T0[a4].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if aq != 0 {
		goto bI
	}
	a5 = ex
	b9 = hd + 24961
	ca = 0
	goto P
bJ:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	er = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < er {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = er + 1
bK:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	es = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < es {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = es + 1
bL:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b7
	et = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < et {
		ao = a2
		ap = a3
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = et + 1
	ao = a2
	ap = a3
	goto ap
ao:
	if an < 4 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	g6 = m.G1
	g7 = m.G24
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, g6+94881, b+80)
	a = m.M
	a6 = 0
	goto l
bq:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if eo == 3 {
		goto bJ
	}
	an = eo
	goto ao
bM:
	b6 = 0
	if an < b6 {
		a6 = b6
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	ep = m.G1
	if an == 1 {
		goto bN
	}
	eq = 24961
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ep + eq
	ha = m.G24
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_Format(m, hb, ep+48057, b+96)
	a = m.M
	a6 = b6
	goto l
bN:
	eq = 95378
	goto bO
bI:
	hf = m.G1
	ab = m.T0[a4].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if ab == 0 {
		a5 = 0
		b9 = hf + 95378
		ca = 1
		goto P
	}
	ey = m.T0[a4].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ey
	hg = m.G1
	if ey == 0 {
		a5 = ab
		b9 = hg + 24961
		ca = 2
		goto P
	}
	hh = m.T0[a4].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	hi = Fn2080(m, hh, 3)
	a = m.M
	if hi < 0 {
		cb = ab
		goto O
	}
	ez = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(ez <= 1073741823) {
		L = aq
		N = ab
		ar = b + 184
		goto k
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eA
	eB = b + 184
	if eA == 0 {
		eE = aq
		eF = f
		eG = ab
		eH = eB
		goto au
	}
	L = aq
	N = ab
	ar = eB
	goto k
}
func Fn4328(m *base.Module, l0 int32) int32 {
	a := m.M
	var fg, b, fh, bF, fi, fj, fk, bG, bH, aP, a3, bI, bJ, bK, bL, bM int32
	var bN, a4, fl, fm, fn, fo, a5, bO, a6, bP, fp, bQ, a7, fq, bR, fr int32
	var bS, bT, bU, bV, a8, bW, bX, a9, aQ, ba, bb, bY, fs, bZ, b0, aR int32
	var ft, aS, fu, b1, b2, bc, fv, fw, fx, b3, fy, fz, fA, bd, fB, fC int32
	var fD, fE, be, fF, fG, b4, fH, fI, b5, fJ, b6, b7, aI, fK, fL, U int32
	var b8, fM, fN, fO, b9, ca, cb, fP, cc, fQ, H, cd, fR, ce, V, cf int32
	var fS, fT, fU, cg, ch, ci, cj, ck, fV, bf, fW, I, cl, fX, cm, W int32
	var cn, fY, fZ, f0, co, cp, cq, cr, bg, f1, f2, g, bh, cs, ct, X int32
	var cu, Y, cv, f3, f4, f5, cw, cx, Z, cy, f6, f7, f8, cz, cA, aa int32
	var cB, f9, ga, gb, cC, cD, cE, cF, cG, gc, cH, gd, J, cI, ge, cJ int32
	var ab, cK, gf, gg, gh, cL, cM, cN, cO, cP, gi, ac, gj, K, cQ, gk int32
	var cR, ad, cS, gl, gm, gn, cT, cU, cV, cW, gp, gq, z, bi, gr, gs int32
	var L, cX, gt, gu, ae, gv, af, cY, cZ, ag, c0, c1, c2, c3, c4, bj int32
	var c5, gw, N, c6, ah, c7, c8, c9, da, db, dc, dd, de, df, aT, dg int32
	var gx, gy, gz, dh, di, gA, gB, O, dj, gC, gD, ai, gE, gF, aj, dk int32
	var dl, dm, dn, do, gG, gH, gI, dp, dq, gJ, gK, ak, gL, B, dr, ds int32
	var dt, du, gM, gN, al, dv, gO, am, dw, dx, an, dy, dz, dA, dB, gP int32
	var ao, dC, dD, gQ, ap, dE, dF, dG, dH, gR, gS, gT, dI, dJ, gU, gV int32
	var C, gW, gX, aq, gY, ar, dK, dL, as, dM, dN, dO, dP, gZ, D, dQ int32
	var dR, g0, at, bk, g1, au, dS, dT, g2, av, dU, dV, dW, dX, g3, aw int32
	var dY, dZ, d0, g4, g5, g6, d1, d2, ax, d3, g7, g8, g9, d4, d5, d6 int32
	var d7, d8, d9, ea, ay, az, eb, ec, ed, ee, r, s, t, u, h, v int32
	var i, j, k, ef, eg, aJ, eh, ei, aA, aB, aC, aD, l, n, o, w int32
	var p, ej, ek, el, em, aE, aF, E, en, eo, x, y, bl, ep, eq, bm int32
	var d, c, ha, hb, hc, hd, he, aK, aL, hf, aU, er, hg, aV, bn, aM int32
	var bo, bp, bq, hh, hi, hj, hk, hl, es, et, br, eu, hm, aW, ev, A int32
	var bs, P, ew, q, ex, ey, bt, ez, eA, eB, eC, eD, eE, hn, ho, eF int32
	var eG, eH, aG, e, aH, aX, eI, eJ, eK, eL, eM, eN, hp, Q, aY, eO int32
	var eP, hq, F, eQ, hr, aZ, bu, aN, bv, bw, bx, hs, eR, eS, aO, by int32
	var ht, bz, eT, eU, eV, R, hu, hv, eW, bA, bB, hw, G, a0, bC, a1 int32
	var eX, eY, bD, S, eZ, e0, e1, e2, e3, hx, hy, e4, hz, e5, e6, f int32
	var hA, hB, e7, T, hC, e8, e9, fa, fb, fc, hD, a2, hE, fd, fe, hF int32
	var hG, ff, bE int32
	var hH, hI, hJ, hK, hL, hM, hN int64
	_, _, _ = fp, ho, hC
	fg = m.G0
	b = fg - 240
	m.G0 = b
	fh = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[45])))
	if bF == 0 {
		goto av
	}
	if bF != l0 {
		goto aw
	}
	bE = 0
u:
	m.G0 = b + 240
	return bE
av:
	bG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bG {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bG + 1
ax:
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[45]))) = l0
	aP = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[46]))) = aP
	a3 = 0
	if aP != 0 {
		goto ay
	}
	d = a3
	c = 1
a:
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[45])))
	if hb == 0 {
		goto az
	}
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[46])))
	if d^1|base.B2i32(hd == 0) != 0 {
		goto d
	}
	he = m.G1
	aK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[47])))
	if aL == 0 {
		goto k
	}
	hf = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[48])))
	if aU < 1 {
		goto v
	}
	er = aU + -1
	hg = *(*int32)(unsafe.Add(a, uint32(aL+er<<3)+4))
	if hg < c {
		goto k
	}
	if aU == 1 {
		goto v
	}
	aV = 0
	bn = er
aA:
	aM = int32(uint32(bn-aV)>>1) + aV
	bo = *(*int32)(unsafe.Add(a, uint32(aL+aM<<3)+4))
	if c < bo {
		bp = aV
		bq = aM
		goto aB
	}
	if c <= bo {
		br = aM
		goto aC
	}
	bp = aM + 1
	bq = bn
aB:
	if bp < bq {
		aV = bp
		bn = bq
		goto aA
	}
	es = aM
	et = bo
aD:
	br = es + base.B2i32(et < c)
aC:
	if aU <= br {
		goto k
	}
	eu = aL + br<<3
	hm = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	if hm != c {
		goto k
	}
	aW = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ev {
		f = aW
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ev + 1
	f = aW
b:
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[46])))
	e7 = 0
	T = m.Env.PyFrame_New(m, aK, f, hB, e7)
	a = m.M
	if T == e7 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = c
	hC = m.Env.PyTraceBack_Here(m, T)
	a = m.M
aE:
	e8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e8 {
		goto w
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e9
	if e9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if T == 0 {
		goto d
	}
	fa = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fa {
		goto d
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fb
	if fb != 0 {
		goto d
	}
	fc = T
aF:
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
d:
	hD = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[45])))
	if a2 == 0 {
		goto e
	}
	hE = m.G1
	*(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[45]))) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fd {
		goto e
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fe
	if fe != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
e:
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[45])))
	if hG != 0 {
		goto aG
	}
	ff = -1
aH:
	bE = ff
	goto u
aw:
	fi = m.G1
	fj = m.G6
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	m.Env.PyErr_SetString(m, fk, fi+90552)
	a = m.M
	bE = -1
	goto u
ay:
	bI = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bI {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bI + 1
aI:
	bJ = m.G1
	bK = m.Env.PyImport_AddModuleRef(m, bJ+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[49]))) = bK
	if bK == 0 {
		d = a3
		c = 1
		goto a
	}
	bL = m.G1
	bM = m.Env.PyImport_AddModuleRef(m, bL+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[50]))) = bM
	if bM == 0 {
		d = a3
		c = 1
		goto a
	}
	bN = 0
	a4 = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[45])))
	fm = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[49])))
	fn = m.Env.PyObject_SetAttrString(m, fl, a4+76223, fm)
	a = m.M
	if !(bN <= fn) {
		d = bN
		c = 1
		goto a
	}
	fo = m.G7
	a5 = *(*int32)(unsafe.Add(a, uint32(fo)))
	if a5&-65536 == 51314688 {
		goto aJ
	}
	bO = 16
	*(*int32)(unsafe.Add(a, uint32(b+bO))) = int32(uint32(a5) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(a5)>>(uint(bO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6 + 21876
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6 + 49329
	bP = b + 32
	fp = m.Env.PyOS_snprintf(m, bP, int32(200), a6+66380, b)
	a = m.M
	bQ = 1
	a7 = 0
	fq = m.Env.PyErr_WarnEx(m, a7, bP, bQ)
	a = m.M
	if fq < a7 {
		d = a7
		c = bQ
		goto a
	}
aJ:
	bR = 0
	fr = m.G1
	bS = m.Env.PyTuple_New(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[51]))) = bS
	if bS == 0 {
		d = bR
		c = 1
		goto a
	}
	bT = 0
	bU = m.G1
	bV = m.Env.PyBytes_FromStringAndSize(m, bU+95378, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[52]))) = bV
	if bV == 0 {
		d = bT
		c = 1
		goto a
	}
	a8 = 0
	bW = m.G1
	bX = m.Env.PyUnicode_FromStringAndSize(m, bW+95378, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[53]))) = bX
	if bX == a8 {
		d = a8
		c = 1
		goto a
	}
	a9 = 0
	aQ = a9
	ba = a9
	bb = a9
aK:
	bY = m.G1
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(bY+223472+aQ))))
	bZ = fs & 31
	b0 = 0
	aR = m.Env.PyUnicode_DecodeUTF8(m, bY+223584+ba, bZ, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR
	if aR == b0 {
		aS = aR
		goto x
	}
	if uint32(bb) < 2 {
		aS = aR
		goto x
	}
	m.Env.PyUnicode_InternInPlace(m, b+32)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aS = ft
x:
	if aS == 0 {
		goto y
	}
	fu = m.G1
	b1 = 28
	*(*int32)(unsafe.Add(a, uint32(fu+849460+aQ+b1))) = aS
	b2 = bb + 1
	if b2 != b1 {
		aQ = aQ + 4
		ba = ba + bZ
		bb = b2
		goto aK
	}
	bc = 28
aL:
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv+849460+bc)))
	fx = m.Env.PyObject_Hash(m, fw)
	a = m.M
	if fx == -1 {
		goto y
	}
	b3 = bc + 4
	if b3 != 140 {
		bc = b3
		goto aL
	}
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy != 0 {
		goto i
	}
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[54])))
	if fA == 0 {
		goto aM
	}
	bd = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[45])))
	fC = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[55])))
	fD = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[56])))
	fE = m.Env.PyObject_SetAttr(m, fB, fC, fD)
	a = m.M
	if fE < 0 {
		goto i
	}
aM:
	be = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if be == 0 {
		goto i
	}
	fF = m.G1
	fG = m.Env.PyDict_GetItemString(m, be, fF+21876)
	a = m.M
	if fG != 0 {
		goto aN
	}
	b4 = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[45])))
	fI = m.Env.PyDict_SetItemString(m, be, b4+21876, fH)
	a = m.M
	if fI < 0 {
		goto i
	}
aN:
	b5 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fJ
	b6 = 1
	b7 = m.Env.PyTuple_FromArray(m, b+32, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[58]))) = b7
	if b7 == 0 {
		bm = b6
		goto n
	}
	aI = 0
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[59])))
	U = Fn4329(m, fL, aI, aI)
	a = m.M
	if U == aI {
		goto i
	}
	b8 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[46])))
	fN = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[59])))
	fO = m.Env.PyDict_SetItem(m, fM, fN, U)
	a = m.M
	if 0 <= fO {
		goto aO
	}
	r = 1
	s = U
	t = aI
	u = 0
c:
	h = r
	v = s
	i = 0
	j = t
	k = u
g:
	ef = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ef {
		goto z
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eg
	if eg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	aJ = 0
	if i == aJ {
		aA = h
		aB = j
		aC = k
		aD = aJ
		goto l
	}
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eh {
		aA = h
		aB = j
		aC = k
		aD = aJ
		goto l
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ei
	if ei != 0 {
		aA = h
		aB = j
		aC = k
		aD = aJ
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aA = h
	aB = j
	aC = k
	aD = aJ
l:
	if aC != 0 {
		goto aP
	}
	aE = aA
	aF = aB
	E = aD
m:
	if E == 0 {
		goto o
	}
	en = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < en {
		goto o
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eo
	if eo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	if aF == 0 {
		bm = aE
		goto n
	}
	x = aE
	y = aF
h:
	bl = 1
	ep = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ep {
		d = bl
		c = x
		goto a
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eq
	if eq != 0 {
		d = bl
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = bl
	c = x
	goto a
y:
	d = 0
	c = 1
	goto a
n:
	d = 1
	c = bm
	goto a
i:
	bm = 1
	goto n
f:
	ej = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ej {
		goto A
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ek
	if ek != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	if n == 0 {
		aE = l
		aF = o
		E = p
		goto m
	}
	el = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < el {
		aE = l
		aF = o
		E = p
		goto m
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = em
	if em != 0 {
		aE = l
		aF = o
		E = p
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	aE = l
	aF = o
	E = p
	goto m
aO:
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b9 {
		goto B
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ca
	if ca != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
B:
	cb = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fP
	cc = 1
	fQ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[61])))
	H = Fn4329(m, fQ, b+32, cc)
	a = m.M
	if H == 0 {
		d = cc
		c = 2
		goto a
	}
	cd = 2
	fR = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[60])))
	V = Fn4330(m, H, ce)
	a = m.M
	if V == 0 {
		ec = cd
		ed = H
		ee = aI
		goto C
	}
	cf = 0
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[46])))
	fU = m.Env.PyDict_SetItem(m, fT, ce, V)
	a = m.M
	if cf <= fU {
		goto aQ
	}
	h = cd
	v = H
	i = V
	j = cf
	k = 0
	goto g
C:
	r = ec
	s = ed
	t = ee
	u = 0
	goto c
aQ:
	cg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cg {
		goto D
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ch
	if ch != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	ci = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ci {
		goto E
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cj
	if cj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	ck = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fV
	bf = 1
	fW = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[63])))
	I = Fn4329(m, fW, b+32, bf)
	a = m.M
	if I == 0 {
		d = bf
		c = 3
		goto a
	}
	cl = 3
	fX = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[62])))
	W = Fn4330(m, I, cm)
	a = m.M
	if W == 0 {
		ay = cl
		az = I
		goto j
	}
	cn = 0
	fY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[46])))
	f0 = m.Env.PyDict_SetItem(m, fZ, cm, W)
	a = m.M
	if cn <= f0 {
		goto aR
	}
	h = cl
	v = I
	i = W
	j = cn
	k = 0
	goto g
j:
	eb = 0
	r = ay
	s = az
	t = eb
	u = eb
	goto c
aR:
	co = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < co {
		goto F
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cp
	if cp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	cq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cq {
		goto G
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cr
	if cr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	bg = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f1
	hH = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = hH
	f2 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[66])))
	g = Fn4329(m, f2, b+32, 3)
	a = m.M
	if g == 0 {
		d = bf
		c = 4
		goto a
	}
	bh = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[67])))
	ct = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[65])))
	X = 4
	cu = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[64])))
	Y = Fn4330(m, g, cu)
	a = m.M
	if Y == 0 {
		ay = X
		az = g
		goto j
	}
	cv = 0
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[46])))
	f5 = m.Env.PyDict_SetItem(m, f4, cu, Y)
	a = m.M
	if !(cv <= f5) {
		h = X
		v = g
		i = Y
		j = cv
		k = 0
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cw {
		goto H
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cx
	if cx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
H:
	Z = Fn4330(m, g, ct)
	a = m.M
	if Z == 0 {
		ay = X
		az = g
		goto j
	}
	cy = 0
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[46])))
	f8 = m.Env.PyDict_SetItem(m, f7, ct, Z)
	a = m.M
	if !(cy <= f8) {
		h = X
		v = g
		i = Z
		j = cy
		k = 0
		goto g
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cz {
		goto I
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cA
	if cA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
I:
	aa = Fn4330(m, g, cs)
	a = m.M
	if aa == 0 {
		ay = X
		az = g
		goto j
	}
	cB = 0
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[46])))
	gb = m.Env.PyDict_SetItem(m, ga, cs, aa)
	a = m.M
	if !(cB <= gb) {
		h = X
		v = g
		i = aa
		j = cB
		k = 0
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cC {
		goto J
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cD
	if cD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
J:
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto K
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	cG = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gc
	cH = 1
	gd = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[69])))
	J = Fn4329(m, gd, b+32, cH)
	a = m.M
	if J == 0 {
		d = cH
		c = 6
		goto a
	}
	cI = 6
	ge = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[68])))
	ab = Fn4330(m, J, cJ)
	a = m.M
	if ab == 0 {
		ay = cI
		az = J
		goto j
	}
	cK = 0
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[46])))
	gh = m.Env.PyDict_SetItem(m, gg, cJ, ab)
	a = m.M
	if !(cK <= gh) {
		h = cI
		v = J
		i = ab
		j = cK
		k = 0
		goto g
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cL {
		goto L
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cM
	if cM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
L:
	cN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cN {
		goto M
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cO
	if cO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
M:
	cP = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gi
	ac = 1
	gj = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[71])))
	K = Fn4329(m, gj, b+32, ac)
	a = m.M
	if K == 0 {
		d = ac
		c = 7
		goto a
	}
	cQ = 7
	gk = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[70])))
	ad = Fn4330(m, K, cR)
	a = m.M
	if ad == 0 {
		ay = cQ
		az = K
		goto j
	}
	cS = 0
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[46])))
	gn = m.Env.PyDict_SetItem(m, gm, cR, ad)
	a = m.M
	if !(cS <= gn) {
		h = cQ
		v = K
		i = ad
		j = cS
		k = 0
		goto g
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cT {
		goto N
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cU
	if cU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
N:
	cV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cV {
		goto O
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cW
	if cW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
O:
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[65])))
	z = Fn4331(m, gq)
	a = m.M
	if z == 0 {
		d = ac
		c = 9
		goto a
	}
	bi = 9
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[60])))
	L = Fn4331(m, gs)
	a = m.M
	if L == 0 {
		cX = 0
		l = bi
		n = 0
		o = cX
		w = z
		p = cX
		goto f
	}
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[64])))
	ae = Fn4331(m, gu)
	a = m.M
	if ae != 0 {
		goto aS
	}
	c0 = 0
aT:
	l = bi
	n = L
	o = c0
	w = z
	p = 0
	goto f
aU:
	c1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c1 {
		goto P
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c2
	if c2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
P:
	c3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c3 {
		goto Q
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = c4
	if c4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Q:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag
	c5 = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gw
	N = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[58])))
	if N == bj {
		de = z
		df = ag
		goto aV
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c6 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = c6 + 1
aW:
	ah = m.Env.PyObject_Vectorcall(m, z, b+36, int32(-2147483647), N)
	a = m.M
	c7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c7 {
		goto R
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c8
	if c8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
R:
	c9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c9 {
		goto S
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = da
	if da != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	db = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < db {
		goto T
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dc
	if dc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	if ah != 0 {
		goto aX
	}
	dd = 0
	de = dd
	df = dd
aV:
	aA = 9
	aB = bj
	aC = de
	aD = df
	goto l
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae
	gv = m.G50
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gv
	af = m.Env.PyTuple_FromArray(m, b+32, int32(2))
	a = m.M
	if af == 0 {
		l = bi
		n = L
		o = 0
		w = z
		p = ae
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cY {
		goto U
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cZ
	if cZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
U:
	ag = Fn4332(m, L, af)
	a = m.M
	if ag != 0 {
		goto aU
	}
	c0 = af
	goto aT
aX:
	aT = 0
	dg = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[46])))
	gy = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[72])))
	gz = m.Env.PyDict_SetItem(m, gx, gy, ah)
	a = m.M
	if !(aT <= gz) {
		r = 9
		s = ah
		t = aT
		u = 0
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dh {
		goto V
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = di
	if di != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[59])))
	O = Fn4331(m, gB)
	a = m.M
	if O == 0 {
		d = ac
		c = 10
		goto a
	}
	dj = 10
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[67])))
	ai = Fn4331(m, gD)
	a = m.M
	if ai == 0 {
		ec = dj
		ed = O
		ee = aT
		goto C
	}
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[73])))
	aj = Fn4333(m, O, gF, ai)
	a = m.M
	if aj == 0 {
		r = dj
		s = O
		t = aT
		u = ai
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dk {
		goto W
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dl
	if dl != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	dm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dm {
		goto X
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dn
	if dn != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
X:
	do = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[46])))
	gH = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[73])))
	gI = m.Env.PyDict_SetItem(m, gG, gH, aj)
	a = m.M
	if !(0 <= gI) {
		x = 10
		y = aj
		goto h
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dp {
		goto Y
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dq
	if dq != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Y:
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[68])))
	ak = Fn4331(m, gK)
	a = m.M
	if ak == 0 {
		d = ac
		c = 11
		goto a
	}
	gL = m.G8
	B = Fn4332(m, gL, ak)
	a = m.M
	if B == 0 {
		x = 11
		y = ak
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dr {
		goto Z
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ds
	if ds != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Z:
	dt = 0
	du = 11
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[62])))
	al = Fn4331(m, gN)
	a = m.M
	if al == 0 {
		dv = 0
		l = du
		n = dv
		o = dv
		w = B
		p = dt
		goto f
	}
	gO = m.G8
	am = Fn4332(m, gO, al)
	a = m.M
	if am == 0 {
		l = du
		n = 0
		o = al
		w = B
		p = dt
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dw {
		goto aa
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dx
	if dx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aa:
	an = Fn4334(m, B, am)
	a = m.M
	if an == 0 {
		r = 11
		s = am
		t = 0
		u = B
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dy {
		goto ab
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dz
	if dz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	dA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dA {
		goto ac
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dB
	if dB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ac:
	gP = m.G20
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gP
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	ao = m.Env.PyTuple_FromArray(m, b+32, int32(2))
	a = m.M
	if ao == 0 {
		x = 11
		y = an
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dC {
		goto ad
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dD
	if dD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ad:
	gQ = m.G9
	ap = Fn4332(m, gQ, ao)
	a = m.M
	if ap == 0 {
		dE = 0
		r = 11
		s = ao
		t = dE
		u = dE
		goto c
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dF {
		goto ae
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dG
	if dG != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ae:
	dH = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[46])))
	gS = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[74])))
	gT = m.Env.PyDict_SetItem(m, gR, gS, ap)
	a = m.M
	if !(0 <= gT) {
		x = 11
		y = ap
		goto h
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dI {
		goto af
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dJ
	if dJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
af:
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[60])))
	C = Fn4331(m, gV)
	a = m.M
	if C == 0 {
		d = ac
		c = 12
		goto a
	}
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[64])))
	aq = Fn4331(m, gX)
	a = m.M
	if aq == 0 {
		x = 12
		y = C
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aq
	gY = m.G50
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gY
	ar = m.Env.PyTuple_FromArray(m, b+32, int32(2))
	a = m.M
	if ar == 0 {
		r = 12
		s = aq
		t = C
		u = 0
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dK {
		goto ag
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dL
	if dL != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ag:
	as = Fn4332(m, C, ar)
	a = m.M
	if as == 0 {
		d8 = C
		d9 = ar
		goto ah
	}
	dM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dM {
		goto ai
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dN
	if dN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ai:
	dO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dO {
		goto aj
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dP
	if dP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aj:
	gZ = m.G5
	D = Fn4334(m, as, gZ)
	a = m.M
	if D == 0 {
		d6 = as
		goto ak
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dQ {
		goto al
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dR
	if dR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
al:
	g0 = m.G1
	hI = *(*int64)(unsafe.Add(a, uint32(g0)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hI
	at = m.Env.PyTuple_FromArray(m, b+32, int32(2))
	a = m.M
	if at != 0 {
		goto aY
	}
	bk = 0
	l = 12
	n = bk
	o = bk
	w = D
	p = bk
	goto f
ah:
	ea = 0
	l = 12
	n = ea
	o = d8
	w = d9
	p = ea
	goto f
ak:
	d7 = 0
	r = 12
	s = d6
	t = d7
	u = d7
	goto c
aY:
	g1 = m.G31
	au = Fn4332(m, g1, at)
	a = m.M
	if au == 0 {
		r = 12
		s = at
		t = 0
		u = D
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dS {
		goto am
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dT
	if dT != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
am:
	g2 = m.G20
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	av = m.Env.PyTuple_FromArray(m, b+32, int32(3))
	a = m.M
	if av == 0 {
		d8 = au
		d9 = D
		goto ah
	}
	dU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dU {
		goto an
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dV
	if dV != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	dW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dW {
		goto ao
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dX
	if dX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ao:
	g3 = m.G31
	aw = Fn4332(m, g3, av)
	a = m.M
	if aw == 0 {
		d6 = av
		goto ak
	}
	dY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dY {
		goto ap
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dZ
	if dZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ap:
	d0 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[46])))
	g5 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[76])))
	g6 = m.Env.PyDict_SetItem(m, g4, g5, aw)
	a = m.M
	if !(0 <= g6) {
		x = 12
		y = aw
		goto h
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d1 {
		goto aq
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d2
	if d2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aq:
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		goto i
	}
	d3 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[46])))
	g8 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[77])))
	g9 = m.Env.PyDict_SetItem(m, g7, g8, ax)
	a = m.M
	if !(0 <= g9) {
		x = 1
		y = ax
		goto h
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d4 {
		goto e
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d5
	if d5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	goto e
aP:
	l = aA
	n = 0
	o = aB
	w = aC
	p = aD
	goto f
k:
	A = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(aK)+88)) = bs
	if A == bs {
		goto aZ
	}
	P = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ew {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ew + 1
a0:
	q = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if q == 0 {
		goto ar
	}
	ex = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ex {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ex + 1
ar:
	ey = m.G1
	bt = m.Env.PyCode_NewEmpty(m, ey+2395, ey+21871, c)
	a = m.M
	if bt != 0 {
		goto a1
	}
	ez = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ez {
		goto as
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eA
	if eA != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
as:
	eB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eB {
		goto at
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eC
	if eC != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
at:
	if q == 0 {
		goto d
	}
	eD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eD {
		goto d
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eE
	if eE == 0 {
		fc = q
		goto aF
	}
	goto d
v:
	hl = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	es = 0
	et = hl
	goto aD
az:
	hh = m.Env.PyErr_Occurred(m)
	a = m.M
	if hh != 0 {
		goto e
	}
	hi = m.G1
	hj = m.G3
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	m.Env.PyErr_SetString(m, hk, hi+21871)
	a = m.M
	goto e
p:
	aX = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	*(*int32)(unsafe.Add(a, uint32(aK)+88)) = A
	if aX == 0 {
		goto q
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eI {
		goto q
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eJ
	if eJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
q:
	if aH == 0 {
		goto r
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eK {
		goto r
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eL
	if eL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
r:
	if aG == 0 {
		goto s
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eM {
		goto s
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eN
	if eN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
s:
	hp = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[47])))
	if Q != 0 {
		goto a2
	}
	aY = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if aY == 0 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aY))) = e
	eO = m.G1
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[47]))) = aY
	*(*int64)(unsafe.Add(a, uint32(eO)+uint32(_consts[48]))) = 274877906945
	eP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eP {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eP + 1
	f = e
	goto b
aZ:
	eF = 0
	eG = m.G1
	eH = m.Env.PyCode_NewEmpty(m, eG+2395, eG+21871, c)
	a = m.M
	if eH == eF {
		goto d
	}
	aG = eF
	e = eH
	aH = bs
	goto p
a1:
	hn = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if hn == q {
		aG = q
		e = bt
		aH = P
		goto p
	}
	ho = m.Env.PyException_SetTraceback(m, A, q)
	a = m.M
	aG = q
	e = bt
	aH = P
	goto p
a2:
	hq = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[48])))
	if F < 1 {
		goto au
	}
	eQ = F + -1
	hr = *(*int32)(unsafe.Add(a, uint32(Q+eQ<<3)+4))
	if hr < c {
		R = F
		goto t
	}
	if F == 1 {
		goto au
	}
	aZ = 0
	bu = eQ
a3:
	aN = int32(uint32(bu-aZ)>>1) + aZ
	bv = *(*int32)(unsafe.Add(a, uint32(Q+aN<<3)+4))
	if c < bv {
		bw = aZ
		bx = aN
		goto a4
	}
	if c <= bv {
		aO = aN
		goto a5
	}
	bw = aN + 1
	bx = bu
a4:
	if bw < bx {
		aZ = bw
		bu = bx
		goto a3
	}
	eR = aN
	eS = bv
a6:
	aO = eR + base.B2i32(eS < c)
a5:
	if F <= aO {
		R = aO
		goto t
	}
	by = Q + aO<<3
	ht = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if ht != c {
		R = aO
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(by))) = e
	eT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eT {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eT + 1
a7:
	eU = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eU {
		f = e
		goto b
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eV
	if eV != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	f = e
	goto b
t:
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[78])))
	if F != hv {
		G = F
		a0 = Q
		goto a8
	}
	eW = F + 64
	bA = m.Env.PyMem_Realloc(m, Q, eW<<3)
	a = m.M
	if bA == 0 {
		f = e
		goto b
	}
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[78]))) = eW
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[47]))) = bA
	hw = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[48])))
	G = hw
	a0 = bA
a8:
	if G <= R {
		e4 = G
		goto a9
	}
	bC = (G - R) & 3
	if bC == 0 {
		bD = G
		goto ba
	}
	a1 = G<<3 + a0 + -8
	eX = bC
bb:
	hJ = *(*int64)(unsafe.Add(a, uint32(a1)))
	*(*int64)(unsafe.Add(a, uint32(a1+8))) = hJ
	eY = eX + -1
	if eY != 0 {
		a1 = a1 + -8
		eX = eY
		goto bb
	}
	bD = G - bC
ba:
	if 4294967292 < uint32(R-G) {
		goto bc
	}
	S = bD<<3 + a0 + -32
	eZ = bD
bd:
	e0 = S + 24
	hK = *(*int64)(unsafe.Add(a, uint32(e0)))
	*(*int64)(unsafe.Add(a, uint32(S+32))) = hK
	e1 = S + 16
	hL = *(*int64)(unsafe.Add(a, uint32(e1)))
	e2 = S + 8
	hM = *(*int64)(unsafe.Add(a, uint32(e2)))
	*(*int64)(unsafe.Add(a, uint32(e1))) = hM
	*(*int64)(unsafe.Add(a, uint32(e0))) = hL
	hN = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(e2))) = hN
	e3 = eZ + -4
	if R < e3 {
		S = S + -32
		eZ = e3
		goto bd
	}
bc:
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[48])))
	e4 = hy
a9:
	hz = m.G1
	*(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[48]))) = e4 + 1
	e5 = a0 + R<<3
	*(*int32)(unsafe.Add(a, uint32(e5))) = e
	*(*int32)(unsafe.Add(a, uint32(e5)+4)) = c
	e6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e6 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = e6 + 1
	f = e
	goto b
au:
	hs = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eR = 0
	eS = hs
	goto a6
aG:
	ff = 0
	goto aH
}
func Fn5002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gW, b, cS, gX, cc, cd, cT, ce, cU, gY, gZ, cV, g0, by, cW, cf int32
	var g1, bz, g2, g3, g4, bA, cX, cY, bB, cZ, cg, ch, c0, g5, bC, c1 int32
	var k, g6, n, g7, c2, av, g8, c3, c4, c5, g9, ha, hb, bD, c6, c7 int32
	var c8, c9, hc, hd, bE, he, hf, aV, da, db, dc, hg, dd, hh, de, hi int32
	var hj, J, df, dg, A, dh, di, dj, hk, ci, hl, aW, dk, dl, hm, hn int32
	var ho, dm, hp, aX, dn, hq, aw, do, hr, bF, dp, aY, hs, aZ, dq, ht int32
	var dr, hu, ds, hv, hw, ax, cj, hx, dt, hy, du, hz, hA, a0, ay, dv int32
	var dw, dx, dy, dz, dA, dB, dC, dD, e, ck, a1, cl, h, cm, c, cn int32
	var i, co, g, cp, d, cq, j, cr, K, cs, dE, dF, dG, az, f, bG int32
	var dH, dI, dJ, dK, a2, dL, dM, dN, dO, aA, a3, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, aB, bH, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, eb, hB, hC, ec, hD, ed, ee, hE, hF, hG, hH, ef, eg int32
	var hI, hJ, eh, hK, ei, hL, ej, hM, hN, ek, el, hO, hP, em, en, hQ int32
	var eo, ep, hR, hS, hT, eq, hU, er, es, hV, hW, et, eu, hX, ev, hY int32
	var ew, hZ, ex, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, L, ct, aC int32
	var l, bI, ey, ez, eA, ia, ib, eB, cu, eC, eD, eE, ic, id, ie, ig int32
	var ih, ii, ij, ik, a4, B, eF, aD, aE, eG, eH, eI, N, eJ, eK, eL int32
	var eM, il, eN, im, eO, in, io, O, cv, eP, eQ, eR, eS, eT, eU, eV int32
	var ip, bJ, iq, C, eW, eX, ir, is, it, eY, D, iu, eZ, iv, e0, iw int32
	var ix, E, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, iy, iz, cw, cx int32
	var fb, fc, fd, fe, a5, ff, aF, fg, fh, fi, fj, fk, fl, fm, fn, iA int32
	var iB, iC, fo, I, iD, fp, iE, fq, iF, iG, o, cy, fr, fs, ft, aG int32
	var P, fu, fv, fw, aH, a6, fx, fy, iH, iI, cz, cA, fz, fA, fB, fC int32
	var a7, aI, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, p, q, r int32
	var s, t, u, v, w, x, y, fO, fP, fQ, fR, fS, fT, fU, fV, fW int32
	var Q, R, S, T, U, V, W, F, iJ, iK, cB, cC, fX, fY, fZ, f0 int32
	var f1, a8, aJ, f2, f3, f4, f5, f6, f7, bK, bL, bM, a9, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, f8, f9, ba, ga, gb, gc, gd, ge, gf, gg int32
	var gh, bW, gi, gj, gk, gl, gm, gn, gp, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, ai, aj, gq, gr, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, gs, gt, bn int32
	var bo, bp, bq, br, ak, b9, bs, bt, bu, bv, gu, gv, gw, cQ, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, gx, gy, al, am, an, ao, ap int32
	var aq, ar, as, at, au, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, gN, gO, G, gP, z, H, ca, gQ, gR, cb, gS, gT, bw int32
	var bx int32
	var iL int64
	var gU, cR, iM, gV float64
	_, _, _, _ = g4, g8, hb, h8
	gW = m.G0
	b = gW - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	cS = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gX
	iL = *(*int64)(unsafe.Add(a, uint32(cS)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iL
	if l3 == 0 {
		goto L
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cc < 0 {
		goto m
	}
	if cc == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto N
	case 2:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 33188
	g8 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aH
	}
	c3 = av + 7248
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c3
	if l2 < 1 {
		goto aJ
	}
	c4 = 2
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c4
	if l2 < 1 {
		goto aL
	}
	c5 = av + 24961
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c5
	g9 = m.G10
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, av+94797, b)
	a = m.M
f:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bD == 0 {
		goto n
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < c6 {
		goto n
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = c7
	if c7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
n:
	c8 = m.G1
	Fn4859(m, c8+33169, 384, c8+1878)
	a = m.M
	bw = b
	bx = 0
g:
	m.G0 = bw + 96
	return bx
d:
	ca = *(*int32)(unsafe.Add(a, uint32(z)+72))
	if ca == 0 {
		goto o
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gQ {
		goto o
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = gR
	if gR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
o:
	cb = *(*int32)(unsafe.Add(a, uint32(z)+76))
	if cb == 0 {
		bw = z
		bx = H
		goto g
	}
	gS = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gS {
		bw = z
		bx = H
		goto g
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = gT
	if gT != 0 {
		bw = z
		bx = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	bw = z
	bx = H
	goto g
b:
	gP = m.G1
	Fn4859(m, gP+33169, G, gP+1878)
	a = m.M
	z = b
	H = 0
	goto d
aN:
	if c2 == 0 {
		goto aO
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c9
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hd
	bE = 417
	he = m.G24
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	aV = Fn4845(m, hf, b+84, -2147483647)
	a = m.M
	if aV == c9 {
		G = bE
		goto b
	}
	da = 0
	Fn4891(m, aV, da, da)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < db {
		G = bE
		goto b
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dc
	if dc != 0 {
		G = bE
		goto b
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	G = bE
	goto b
h:
	g6 = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[82])))
	c2 = Fn4989(m, k, g7)
	a = m.M
	if 0 <= c2 {
		goto aN
	}
	G = 416
	goto b
L:
	switch l2 + -1 {
	case 0:
		cg = 0
		goto O
	case 1:
		goto aP
	default:
		goto aG
	}
m:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bA == 0 {
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cX {
		goto f
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = cY
	if cY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto f
M:
	gY = m.G1
	gZ = Fn4959(m, l3, l1+l2<<2, b+80, b+72, l2, cc, gY+33188)
	a = m.M
	if gZ < 0 {
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cV != 0 {
		cf = cV
		goto aQ
	}
	g0 = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[83])))
	cW = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cW {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cW + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	cf = by
aQ:
	if l2 != 0 {
		k = cf
		goto h
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if g1 != 0 {
		k = cf
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bz + 33188
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bz + 95378
	g2 = m.G10
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, bz+94797, b+48)
	a = m.M
	goto m
N:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < cU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = cU + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ce
	goto M
aF:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < cT {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = cT + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cd
	goto N
O:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)))
	c0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < c0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = c0 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ch
	if cg != 0 {
		k = cg
		goto h
	}
	g5 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[83])))
	c1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < c1 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = c1 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bC
	k = bC
	goto h
aP:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cZ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cZ + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB
	cg = bB
	goto O
aH:
	c3 = av + 7675
	goto aI
aJ:
	c4 = 1
	goto aK
aL:
	c5 = av + 95378
	goto aM
aO:
	hg = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[84])))
	hh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	de = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if de == 0 {
		goto aX
	}
	hi = m.T0[de].(func(*base.Module, int32, int32) int32)(m, n, dd)
	a = m.M
	J = hi
aY:
	if J != 0 {
		goto aZ
	}
	G = 418
	goto b
aX:
	hj = m.Env.PyObject_GetAttr(m, n, dd)
	a = m.M
	J = hj
	goto aY
aZ:
	df = 0
	dg = Fn5003(m, J, k)
	a = m.M
	if df <= dg {
		goto a0
	}
	A = 0
	bK = A
	bL = A
	bM = A
	a9 = J
	bN = A
	bO = df
	bP = 418
	bQ = A
	bR = A
	bS = A
	bT = A
	bU = A
	bV = A
P:
	f8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f8 {
		goto Q
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = f9
	if f9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
Q:
	ba = 0
	if bQ == ba {
		cD = bT
		cE = bK
		cF = bN
		cG = bL
		cH = bM
		cI = ba
		cJ = bO
		cK = bP
		cL = bR
		cM = bS
		cN = bU
		cO = bV
		cP = ba
		goto a1
	}
	ga = bK
	gb = bL
	gc = bM
	gd = ba
	ge = bN
	gf = ba
	gg = bO
	gh = bP
	bW = bQ
	gi = bR
	gj = bS
	gk = bT
	gl = bU
	gm = bV
a2:
	gn = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gn {
		goto R
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gp
	if gp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
R:
	cD = gk
	cE = ga
	cF = ge
	cG = gb
	cH = gc
	cI = gd
	cJ = gg
	cK = gh
	cL = gi
	cM = gj
	cN = gl
	cO = gm
	cP = gf
a1:
	if cJ == 0 {
		bb = cD
		bc = cE
		bd = cF
		be = cG
		bf = cH
		bg = cI
		bh = cK
		bi = cL
		bj = cM
		bk = cN
		bl = cO
		bm = cP
		goto p
	}
	X = cD
	Y = cE
	Z = cF
	aa = cG
	ab = cH
	ac = cI
	ad = cJ
	ae = cK
	af = cL
	ag = cM
	ah = cN
	ai = cO
	aj = cP
i:
	gq = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gq {
		bb = X
		bc = Y
		bd = Z
		be = aa
		bf = ab
		bg = ac
		bh = ae
		bi = af
		bj = ag
		bk = ah
		bl = ai
		bm = aj
		goto p
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gr
	if gr != 0 {
		bb = X
		bc = Y
		bd = Z
		be = aa
		bf = ab
		bg = ac
		bh = ae
		bi = af
		bj = ag
		bk = ah
		bl = ai
		bm = aj
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	bb = X
	bc = Y
	bd = Z
	be = aa
	bf = ab
	bg = ac
	bh = ae
	bi = af
	bj = ag
	bk = ah
	bl = ai
	bm = aj
p:
	if bm == 0 {
		bn = bb
		bo = bc
		bp = bd
		bq = be
		br = bf
		ak = bg
		b9 = bh
		bs = bi
		bt = bj
		bu = bk
		bv = bl
		goto q
	}
	bX = bb
	bY = bc
	bZ = bd
	b0 = be
	b1 = bf
	b2 = bg
	b3 = bh
	b4 = bi
	b5 = bj
	b6 = bk
	b7 = bl
	b8 = bm
a3:
	gs = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < gs {
		bn = bX
		bo = bY
		bp = bZ
		bq = b0
		br = b1
		ak = b2
		b9 = b3
		bs = b4
		bt = b5
		bu = b6
		bv = b7
		goto q
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = gt
	if gt != 0 {
		bn = bX
		bo = bY
		bp = bZ
		bq = b0
		br = b1
		ak = b2
		b9 = b3
		bs = b4
		bt = b5
		bu = b6
		bv = b7
		goto q
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	bn = bX
	bo = bY
	bp = bZ
	bq = b0
	br = b1
	ak = b2
	b9 = b3
	bs = b4
	bt = b5
	bu = b6
	bv = b7
q:
	if ak == 0 {
		goto r
	}
	gu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gu {
		goto r
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gv
	if gv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
r:
	gw = m.G1
	Fn4859(m, gw+33169, b9, gw+1878)
	a = m.M
	cQ = 0
	if bv == cQ {
		al = bn
		am = bo
		an = bp
		ao = b
		ap = bq
		aq = br
		ar = cQ
		as = bs
		at = bt
		au = bu
		goto s
	}
	aK = bn
	aL = bo
	aM = bp
	aN = b
	aO = bq
	aP = br
	aQ = cQ
	aR = bs
	aS = bt
	aT = bu
	aU = bv
t:
	gx = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gx {
		al = aK
		am = aL
		an = aM
		ao = aN
		ap = aO
		aq = aP
		ar = aQ
		as = aR
		at = aS
		au = aT
		goto s
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gy
	if gy != 0 {
		al = aK
		am = aL
		an = aM
		ao = aN
		ap = aO
		aq = aP
		ar = aQ
		as = aR
		at = aS
		au = aT
		goto s
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	al = aK
	am = aL
	an = aM
	ao = aN
	ap = aO
	aq = aP
	ar = aQ
	as = aR
	at = aS
	au = aT
s:
	if au == 0 {
		goto u
	}
	gz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gz {
		goto u
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gA
	if gA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
u:
	if al == 0 {
		goto v
	}
	gB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gB {
		goto v
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gC
	if gC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
v:
	if an == 0 {
		goto w
	}
	gD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gD {
		goto w
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gE
	if gE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	if at == 0 {
		goto x
	}
	gF = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gF {
		goto x
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gG
	if gG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
x:
	if am == 0 {
		goto y
	}
	gH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gH {
		goto y
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gI
	if gI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
y:
	if aq == 0 {
		goto z
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gJ {
		goto z
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gK
	if gK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
z:
	if ap == 0 {
		goto A
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gL {
		goto A
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gM
	if gM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
A:
	if as == 0 {
		z = ao
		H = ar
		goto d
	}
	gN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gN {
		z = ao
		H = ar
		goto d
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gO
	if gO != 0 {
		z = ao
		H = ar
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	z = ao
	H = ar
	goto d
a0:
	dh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dh {
		goto S
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = di
	if di != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	if dg == 0 {
		goto a4
	}
	dj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[85])))
	ci = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[86])))
	hl = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, hk, ci, hl)
	a = m.M
	if aW == 0 {
		goto a5
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dk {
		F = aW
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dk + 1
	F = aW
T:
	iJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	iK = m.G21
	if iJ == iK {
		goto a6
	}
	f1 = b + 84
	a8 = F
	aJ = 0
	f2 = -2147483647
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	f3 = Fn4845(m, a8, f1, f2)
	a = m.M
	if aJ == 0 {
		goto B
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f4 {
		goto B
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f5
	if f5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
B:
	f6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f6 {
		goto U
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = f7
	if f7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
U:
	if f3 != 0 {
		z = b
		H = f3
		goto d
	}
	G = 419
	goto b
a4:
	hp = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[87])))
	dn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dn {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dn + 1
a8:
	hq = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[82])))
	do = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < do {
		aY = aw
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = do + 1
	hr = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[82])))
	dp = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dp {
		aY = bF
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dp + 1
	aY = bF
V:
	hs = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[87])))
	dq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dq {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dq + 1
a9:
	ht = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[88])))
	hu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(hu)+72))
	if ds == 0 {
		goto ba
	}
	hv = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, n, dr)
	a = m.M
	ax = hv
bb:
	if ax != 0 {
		goto bc
	}
	cj = 0
	dx = cj
	dy = cj
	dz = cj
	dA = 422
bd:
	dB = 0
	p = aY
	q = dx
	r = aZ
	s = dB
	t = dy
	u = dB
	v = dz
	w = aw
	x = aX
	y = dA
a:
	fO = m.G1
	Fn4859(m, fO+33169, y, fO+1878)
	a = m.M
	aK = p
	aL = q
	aM = r
	aN = b
	aO = s
	aP = t
	aQ = 0
	aR = u
	aS = v
	aT = w
	aU = x
	goto t
a5:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto W
	}
	hm = m.G15
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_GivenExceptionMatches(m, dl, hn)
	a = m.M
	if ho != 0 {
		goto be
	}
	G = 419
	goto b
W:
	dm = Fn4855(m, ci)
	a = m.M
	if dm != 0 {
		F = dm
		goto T
	}
	G = 419
	goto b
be:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
ba:
	hw = m.Env.PyObject_GetAttr(m, n, dr)
	a = m.M
	ax = hw
	goto bb
c:
	ga = c
	gb = Q
	gc = h
	gd = R
	ge = e
	gf = S
	gg = T
	gh = U
	bW = V
	gi = W
	gj = i
	gk = g
	gl = d
	gm = j
	goto a2
X:
	Q = f
	R = fT
	S = 0
	T = fU
	U = fV
	V = fW
	W = l
	goto c
Y:
	bK = c
	bL = f
	bM = h
	a9 = fP
	bN = e
	bO = fQ
	bP = fR
	bQ = fS
	bR = l
	bS = i
	bT = g
	bU = d
	bV = j
	goto P
bf:
	dC = b + 84
	dD = 0
	ck = aZ
	cl = dD
	cm = dw
	cn = a0
	co = ax
	cp = aY
	cq = aw
	cr = aX
	cs = dD
	e = ck
	a1 = cl
	h = cm
	c = cn
	i = co
	g = cp
	d = cq
	j = cr
	K = cs
bg:
	if a1 == 0 {
		goto C
	}
	dE = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dE {
		goto C
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dF
	if dF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
C:
	dG = 0
	az = Fn4975(m, h, e, dG)
	a = m.M
	if az != 0 {
		goto bh
	}
	p = g
	q = c
	r = e
	s = K
	t = h
	u = dG
	v = i
	w = d
	x = j
	y = 425
	goto a
bc:
	hx = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[84])))
	hy = *(*int32)(unsafe.Add(a, uint32(n)+4))
	du = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if du == 0 {
		goto bi
	}
	hz = m.T0[du].(func(*base.Module, int32, int32) int32)(m, n, dt)
	a = m.M
	a0 = hz
bj:
	if a0 != 0 {
		goto bk
	}
	ay = 0
	bX = aY
	bY = ay
	bZ = aZ
	b0 = ay
	b1 = ay
	b2 = ay
	b3 = 422
	b4 = ay
	b5 = ay
	b6 = aw
	b7 = aX
	b8 = ax
	goto a3
bi:
	hA = m.Env.PyObject_GetAttr(m, n, dt)
	a = m.M
	a0 = hA
	goto bj
bk:
	dv = 424
	dw = m.Env.PyNumber_FloorDivide(m, ax, a0)
	a = m.M
	if dw != 0 {
		goto bf
	}
	dx = a0
	dy = 0
	dz = ax
	dA = dv
	goto bd
Z:
	iD = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[89])))
	iE = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if fq == 0 {
		goto bl
	}
	iF = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, I, fp)
	a = m.M
	o = iF
bm:
	if o != 0 {
		goto bn
	}
	cy = 0
	Q = f
	R = cy
	S = cy
	T = cy
	U = 439
	V = I
	W = l
	goto c
D:
	p = g
	q = c
	r = e
	s = f
	t = h
	u = l
	v = i
	w = d
	x = j
	y = 437
	goto a
bo:
	if C == 0 {
		goto bp
	}
	fm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fm {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fm + 1
bq:
	I = C
	goto Z
br:
	e9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e9 {
		goto aa
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fa
	if fa != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	iy = *(*int32)(unsafe.Add(a, uint32(E)+4))
	iz = m.G21
	if iy == iz {
		goto bs
	}
	a5 = E
	ff = -2147483646
	aF = 0
	fg = dC
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	fh = Fn4845(m, a5, fg, ff)
	a = m.M
	if aF == 0 {
		goto E
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fi {
		goto E
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fj
	if fj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
E:
	fk = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fk {
		goto ab
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fl
	if fl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ab:
	if fh == 0 {
		goto D
	}
	aK = g
	aL = c
	aM = e
	aN = b
	aO = f
	aP = h
	aQ = fh
	aR = l
	aS = i
	aT = d
	aU = j
	goto t
ac:
	e8 = 0
	X = e1
	Y = c
	Z = e2
	aa = f
	ab = h
	ac = e8
	ad = e3
	ae = e4
	af = e5
	ag = i
	ah = e6
	ai = e7
	aj = e8
	goto i
bu:
	eb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hB = m.G33
	if eb != hB {
		goto bv
	}
	hC = m.G5
	if d == hC {
		goto bw
	}
	ec = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ec) {
		goto bx
	}
	hD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ed = hD * (1 - ec&3)
	if ed != 0 {
		goto by
	}
	ee = *(*int32)(unsafe.Add(a, uint32(k)))
	if ee < 1073741824 {
		ct = ee
		goto F
	}
G:
	aC = k
bz:
	l = m.Env.PyNumber_FloorDivide(m, aC, e)
	a = m.M
	if l != 0 {
		goto bA
	}
	bI = 0
	Q = f
	R = bI
	S = bI
	T = bI
	U = 430
	V = aC
	W = bI
	goto c
bB:
	p = a3
	q = bH
	r = f
	s = f
	t = h
	u = 0
	v = c
	w = e
	x = g
	y = dv
	goto a
bh:
	f = Fn4980(m, d, az)
	a = m.M
	if f == 0 {
		bG = 0
		Q = K
		R = bG
		S = bG
		T = bG
		U = 425
		V = az
		W = bG
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dH {
		goto ad
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dI
	if dI != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ad:
	if K == 0 {
		goto H
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dJ {
		goto H
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dK
	if dK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	a2 = 0
	dL = Fn5004(m, f, k)
	a = m.M
	if !(a2 <= dL) {
		p = g
		q = c
		r = e
		s = f
		t = h
		u = a2
		v = i
		w = d
		x = j
		y = 426
		goto a
	}
	if dL != 0 {
		goto bu
	}
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dM {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dM + 1
bC:
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dN {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dN + 1
bD:
	dO = 0
	aA = Fn4975(m, h, g, dO)
	a = m.M
	if aA != 0 {
		goto bE
	}
	dP = 0
bF:
	Q = f
	R = dO
	S = g
	T = dP
	U = 428
	V = e
	W = 0
	goto c
bG:
	dQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dQ {
		goto ae
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dR
	if dR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ae:
	dS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dS {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dS + 1
bH:
	dT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dT {
		goto af
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dU
	if dU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dV {
		goto ag
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dW
	if dW != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ag:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dX {
		goto ah
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dY
	if dY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	dZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dZ {
		goto ai
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d0
	if d0 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d1 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d1 + 1
bI:
	d2 = 0
	aB = Fn4975(m, h, c, d2)
	a = m.M
	if aB != 0 {
		goto bJ
	}
	e1 = a3
	e2 = f
	e3 = c
	e4 = 429
	e5 = d2
	e6 = e
	e7 = g
	goto ac
bE:
	a3 = Fn4976(m, j, aA)
	a = m.M
	if a3 != 0 {
		goto bG
	}
	dP = aA
	goto bF
bJ:
	bH = Fn4981(m, i, aB)
	a = m.M
	if bH == 0 {
		d3 = 0
		bK = c
		bL = f
		bM = h
		a9 = aB
		bN = f
		bO = c
		bP = 429
		bQ = d3
		bR = d3
		bS = i
		bT = a3
		bU = e
		bV = g
		goto P
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d4 {
		goto aj
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d5
	if d5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aj:
	d6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d6 {
		goto ak
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d7
	if d7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ak:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d8 {
		goto al
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d9
	if d9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	ea = m.Env.PyNumber_FloorDivide(m, c, bH)
	a = m.M
	if ea != 0 {
		ck = f
		cl = h
		cm = ea
		cn = bH
		co = c
		cp = a3
		cq = e
		cr = g
		cs = f
		e = ck
		a1 = cl
		h = cm
		c = cn
		i = co
		g = cp
		d = cq
		j = cr
		K = cs
		goto bg
	}
	goto bB
F:
	*(*int32)(unsafe.Add(a, uint32(k))) = ct + 1
	goto G
e:
	if L != 0 {
		aC = L
		goto bz
	}
	p = g
	q = c
	r = e
	s = f
	t = h
	u = a2
	v = i
	w = d
	x = j
	y = 430
	goto a
bv:
	hO = m.G34
	if eb != hO {
		goto bK
	}
	hP = m.G5
	if d == hP {
		goto I
	}
	em = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 15 < uint32(em) {
		goto bL
	}
	en = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(en) {
		goto am
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eo = hQ * (1 - en&3)
	if eo != 0 {
		goto bM
	}
	ep = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= ep {
		goto G
	}
	ct = ep
	goto F
bw:
	hG = m.G5
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(hH)+48))
	if ef == 0 {
		goto j
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	if eg == 0 {
		goto j
	}
	hI = m.G38
	hJ = m.G5
	eh = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, k, hJ)
	a = m.M
	if hI != eh {
		L = eh
		goto e
	}
	hK = m.G38
	ei = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < ei {
		goto j
	}
	hL = m.G38
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = ej
	if ej != 0 {
		goto j
	}
	hM = m.G38
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
j:
	hN = m.G1
	ek = 0
	el = m.G5
	Fn4973(m, k, el, hN+94709, ek)
	a = m.M
	p = g
	q = c
	r = e
	s = f
	t = h
	u = ek
	v = i
	w = el
	x = j
	y = 430
	goto a
J:
	iM = *(*float64)(unsafe.Add(a, uint32(k)+8))
	hF = m.Env.PyFloat_FromDouble(m, base.F64_sub(iM, cR))
	a = m.M
	L = hF
	goto e
by:
	cR = base.F64_convert_i32_s(ed)
	goto J
bx:
	gU = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(gU, float64(-1)) != 0 {
		cR = gU
		goto J
	}
	hE = m.Env.PyErr_Occurred(m)
	a = m.M
	if hE == 0 {
		cR = float64(-1)
		goto J
	}
	p = g
	q = c
	r = e
	s = f
	t = h
	u = a2
	v = i
	w = d
	x = j
	y = 430
	goto a
bK:
	h9 = m.Env.PyNumber_Subtract(m, k, d)
	a = m.M
	L = h9
	goto e
I:
	hW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	et = *(*int32)(unsafe.Add(a, uint32(hW)+48))
	if et == 0 {
		goto k
	}
	eu = *(*int32)(unsafe.Add(a, uint32(et)+4))
	if eu == 0 {
		goto k
	}
	hX = m.G38
	ev = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, k, d)
	a = m.M
	if hX != ev {
		L = ev
		goto e
	}
	hY = m.G38
	ew = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < ew {
		goto k
	}
	hZ = m.G38
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = ex
	if ex != 0 {
		goto k
	}
	h0 = m.G38
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 45
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h2
	h5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 80
	h6 = m.G10
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_Format(m, h7, h5+95158, b+32)
	a = m.M
	p = g
	q = c
	r = e
	s = f
	t = h
	u = a2
	v = i
	w = d
	x = j
	y = 430
	goto a
am:
	hU = m.G34
	er = *(*int32)(unsafe.Add(a, uint32(hU)+48))
	if er == 0 {
		goto I
	}
	es = *(*int32)(unsafe.Add(a, uint32(er)+4))
	if es == 0 {
		goto I
	}
	hV = m.T0[es].(func(*base.Module, int32, int32) int32)(m, k, d)
	a = m.M
	L = hV
	goto e
bL:
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if hT&1 == 0 {
		goto am
	}
	eq = *(*int32)(unsafe.Add(a, uint32(k)))
	if eq < 1073741824 {
		ct = eq
		goto F
	}
	goto G
bM:
	hR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hS = m.Env.PyLong_FromSsize_t(m, hR*(1-em&3)-eo)
	a = m.M
	L = hS
	goto e
bA:
	ey = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ey {
		goto an
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ez
	if ez != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
an:
	eA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ia = m.G34
	ib = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[90])))
	if eA != ia {
		goto bN
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cu&1 == 0 {
		goto bO
	}
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eC {
		B = c
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eC + 1
	B = c
ao:
	eF = 0
	aD = Fn4975(m, l, e, eF)
	a = m.M
	if aD != 0 {
		goto bP
	}
	X = g
	Y = c
	Z = e
	aa = f
	ab = h
	ac = 0
	ad = B
	ae = 436
	af = l
	ag = i
	ah = d
	ai = j
	aj = eF
	goto i
l:
	if a4 != 0 {
		B = a4
		goto ao
	}
	p = g
	q = c
	r = e
	s = f
	t = h
	u = l
	v = i
	w = d
	x = j
	y = 436
	goto a
bN:
	ii = m.G33
	if eA != ii {
		goto bQ
	}
	gV = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ij = m.Env.PyFloat_FromDouble(m, base.F64_add(gV, gV))
	a = m.M
	a4 = ij
	goto l
bO:
	if cu&-8 != 8 {
		goto bR
	}
	eD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cu&2 != 0 {
		goto bS
	}
	eE = eD
bT:
	ic = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(eE)<<1)
	a = m.M
	a4 = ic
	goto l
bR:
	id = m.G34
	ie = *(*int32)(unsafe.Add(a, uint32(id)+48))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+8))
	ih = m.T0[ig].(func(*base.Module, int32, int32) int32)(m, eB, c)
	a = m.M
	a4 = ih
	goto l
bS:
	eE = 0 - eD
	goto bT
bQ:
	ik = m.Env.PyNumber_Multiply(m, eB, c)
	a = m.M
	a4 = ik
	goto l
bP:
	aE = Fn4976(m, d, aD)
	a = m.M
	if aE == 0 {
		fT = 0
		fU = B
		fV = 436
		fW = aD
		goto X
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eG {
		goto ap
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eH
	if eH != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ap:
	eI = 0
	N = Fn4975(m, B, aE, eI)
	a = m.M
	if N == 0 {
		fP = aE
		fQ = B
		fR = 436
		fS = eI
		goto Y
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eJ {
		goto aq
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eK
	if eK != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	eL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eL {
		goto ar
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eM
	if eM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ar:
	il = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[84])))
	im = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(im)+72))
	if eO == 0 {
		goto bU
	}
	in = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, n, eN)
	a = m.M
	O = in
bV:
	if O != 0 {
		goto bW
	}
	cv = 0
	Q = f
	R = cv
	S = cv
	T = cv
	U = 436
	V = N
	W = l
	goto c
bU:
	io = m.Env.PyObject_GetAttr(m, n, eN)
	a = m.M
	O = io
	goto bV
bW:
	eP = 0
	eQ = Fn5003(m, N, O)
	a = m.M
	if !(eP <= eQ) {
		fP = O
		fQ = eP
		fR = 436
		fS = N
		goto Y
	}
	eR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eR {
		goto as
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eS
	if eS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
as:
	eT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eT {
		goto at
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eU
	if eU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
at:
	eV = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[85])))
	bJ = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[86])))
	iq = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ip, bJ, iq)
	a = m.M
	if eQ == 0 {
		goto bo
	}
	if C == 0 {
		goto bX
	}
	eW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eW {
		D = C
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eW + 1
	D = C
au:
	iu = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[89])))
	iv = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if e0 == 0 {
		goto bY
	}
	iw = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, D, eZ)
	a = m.M
	E = iw
bZ:
	if E != 0 {
		goto br
	}
	e1 = g
	e2 = e
	e3 = D
	e4 = 437
	e5 = l
	e6 = d
	e7 = j
	goto ac
bX:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto b0
	}
	ir = m.G15
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_GivenExceptionMatches(m, eX, is)
	a = m.M
	if it == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	eY = Fn4855(m, bJ)
	a = m.M
	if eY == 0 {
		goto D
	}
	D = eY
	goto au
bY:
	ix = m.Env.PyObject_GetAttr(m, D, eZ)
	a = m.M
	E = ix
	goto bZ
bs:
	cw = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fb {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fb + 1
b1:
	fc = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < fc {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = fc + 1
b2:
	fd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fd {
		goto av
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fe
	if fe != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
av:
	a5 = cw
	ff = 3
	aF = cx
	fg = b + 80
	goto bt
bp:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto aw
	}
	iA = m.G15
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.Env.PyErr_GivenExceptionMatches(m, fn, iB)
	a = m.M
	if iC != 0 {
		goto b3
	}
	p = g
	q = c
	r = e
	s = f
	t = h
	u = l
	v = i
	w = d
	x = j
	y = 439
	goto a
aw:
	fo = Fn4855(m, bJ)
	a = m.M
	if fo != 0 {
		I = fo
		goto Z
	}
	p = g
	q = c
	r = e
	s = f
	t = h
	u = l
	v = i
	w = d
	x = j
	y = 439
	goto a
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
bl:
	iG = m.Env.PyObject_GetAttr(m, I, fp)
	a = m.M
	o = iG
	goto bm
bn:
	fr = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fr {
		goto ax
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fs
	if fs != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ax:
	ft = 0
	aG = Fn4975(m, l, g, ft)
	a = m.M
	if aG == 0 {
		X = g
		Y = c
		Z = e
		aa = f
		ab = h
		ac = 0
		ad = o
		ae = 439
		af = l
		ag = i
		ah = d
		ai = j
		aj = ft
		goto i
	}
	P = Fn4976(m, j, aG)
	a = m.M
	if P == 0 {
		fT = 0
		fU = o
		fV = 439
		fW = aG
		goto X
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fu {
		goto ay
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fv
	if fv != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ay:
	fw = 0
	aH = Fn4975(m, l, e, fw)
	a = m.M
	if aH == 0 {
		X = g
		Y = c
		Z = e
		aa = f
		ab = h
		ac = P
		ad = o
		ae = 439
		af = l
		ag = i
		ah = d
		ai = j
		aj = fw
		goto i
	}
	a6 = Fn4976(m, d, aH)
	a = m.M
	if a6 == 0 {
		Q = f
		R = P
		S = 0
		T = o
		U = 439
		V = aH
		W = l
		goto c
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fx {
		goto az
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fy
	if fy != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
az:
	iH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iI = m.G21
	if iH == iI {
		goto b4
	}
	a7 = o
	aI = 0
	fD = -2147483646
	fE = dC
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	fF = Fn4845(m, a7, fE, fD)
	a = m.M
	if aI == 0 {
		goto K
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fG {
		goto K
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fH
	if fH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
K:
	fI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fI {
		goto aA
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fJ
	if fJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aA:
	fK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fK {
		goto aB
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fL
	if fL != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aB:
	fM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fM {
		goto aC
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fN
	if fN != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aC:
	if fF == 0 {
		goto b6
	}
	aK = g
	aL = c
	aM = e
	aN = b
	aO = f
	aP = h
	aQ = fF
	aR = l
	aS = i
	aT = d
	aU = j
	goto t
b4:
	cz = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < fz {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = fz + 1
b7:
	fA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fA {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fA + 1
b8:
	fB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fB {
		goto aD
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fC
	if fC != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aD:
	a7 = cz
	aI = cA
	fD = 3
	fE = b + 80
	goto b5
b6:
	p = g
	q = c
	r = e
	s = f
	t = h
	u = l
	v = i
	w = d
	x = j
	y = 439
	goto a
a6:
	cB = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fX {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fX + 1
b9:
	fY = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fY {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fY + 1
ca:
	fZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fZ {
		goto aE
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = f0
	if f0 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aE:
	f1 = b + 80
	a8 = cB
	aJ = cC
	f2 = 2
	goto a7
}
func Fn5632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, e6, b, aO, aP, aQ, bz, e7, e8, bA, e9, bB, fa, bC, aR, bD int32
	var fb, bE, fc, bF, aS, bG, fd, bH, fe, bI, aT, bJ, ff, bK, fg, bL int32
	var aU, fh, ag, fi, fj, fk, ah, bM, bN, aV, bO, fl, ai, fm, bP, fn int32
	var fo, fp, aj, fq, bQ, fr, aW, bR, c, i, ak, aX, f, bS, bT, fs int32
	var aY, ft, R, bU, al, fu, fv, fw, am, bV, bW, an, bX, bY, ao, bZ int32
	var b0, ap, b1, b2, b3, b4, fx, fy, fz, b5, l, fA, b6, fB, b7, fC int32
	var fD, n, b8, b9, fE, fF, aZ, a0, ca, cb, cc, cd, S, J, ce, cf int32
	var fG, fH, aq, cg, ch, ci, cj, ck, cl, cm, fI, a1, fJ, T, cn, co int32
	var fK, fL, fM, cp, o, fN, cq, fO, cr, fP, fQ, p, cs, ct, fR, fS int32
	var a2, a3, cu, cv, cw, cx, K, U, cy, cz, fT, fU, ar, cA, cB, cC int32
	var cD, cE, cF, fV, cG, fW, a4, fX, V, cH, cI, fY, fZ, f0, cJ, q int32
	var f1, cK, f2, cL, f3, f4, r, cM, cN, f5, f6, a5, a6, cO, cP, cQ int32
	var cR, W, L, cS, cT, as, cU, cV, cW, cX, cY, cZ, c0, c1, c2, f7 int32
	var f8, f9, ga, gb, gc, gd, ge, gf, at, gg, c3, gh, c4, c5, d, c6 int32
	var gi, a7, gj, X, c7, c8, gk, gl, gm, c9, s, gn, gp, a8, a9, da int32
	var db, dc, dd, u, z, de, df, gq, gr, A, dg, e, dh, di, dj, dk int32
	var dl, dm, gs, gt, gu, gv, dn, do, dp, ba, au, bb, bc, dq, dr, bd int32
	var Y, be, ds, dt, du, dv, gw, gx, gy, gz, dw, dx, dy, dz, gA, bf int32
	var gB, Z, dA, dB, gC, gD, gE, dC, j, dD, dE, dF, gF, gG, gH, gI int32
	var gJ, gK, gL, aa, gM, gN, bg, bh, dG, dH, dI, dJ, N, dK, ab, dL int32
	var g, dM, dN, dO, dP, dQ, dR, av, gO, gP, gQ, gR, aw, dS, dT, dU int32
	var dV, O, gS, bi, B, gT, dW, bj, dX, bk, dY, gU, C, D, E, dZ int32
	var d0, h, gV, gW, gX, gY, d1, d2, d3, d4, gZ, g0, g1, g2, g3, d5 int32
	var d6, g4, bl, g5, ac, d7, d8, g6, g7, g8, d9, t, g9, ea, ha, eb int32
	var hb, hc, k, bm, ec, ed, P, ee, hd, he, bn, bo, ef, eg, eh, ei int32
	var ad, Q, ej, ek, ax, el, em, en, eo, ep, eq, er, es, ay, et, eu int32
	var ev, ew, ex, ey, az, aA, bp, bq, br, aB, bs, hf, hg, hh, aC, ez int32
	var eA, eB, ae, v, eC, eD, eE, aD, bt, bu, eF, eG, eH, eI, w, x int32
	var eJ, eK, eL, bv, hi, bw, aE, aF, aG, bx, eM, aH, F, aI, eN, eO int32
	var eP, eQ, eR, G, H, eS, y, I, eT, eU, aJ, eV, eW, aK, eX, eY int32
	var aL, eZ, e0, aM, e1, e2, aN, e3, e4, af int32
	var e5, hj, hk, hl int64
	_, _, _, _, _ = fk, fw, gb, gJ, g3
	by = 0
	e6 = m.G0
	b = e6 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	e5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e5
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e5
	aO = m.G1
	hj = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hj
	hk = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hl
	if l3 == by {
		goto K
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aP < 0 {
		goto i
	}
	if aP == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al + 67005
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al + 95378
	fu = m.G10
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, al+94797, b+48)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if am == 0 {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bW
	if bW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
j:
	an = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if an == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bX {
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bY
	if bY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
k:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ao == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = b0
	if b0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
l:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ap == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
m:
	b3 = m.G1
	Fn5477(m, b3+67000, 46, b3+3391)
	a = m.M
	af = 0
f:
	m.G0 = b + 176
	return af
c:
	eT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eT {
		goto M
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eU
	if eU != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
M:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aJ == 0 {
		goto n
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eV {
		goto n
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eW
	if eW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
n:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aK == 0 {
		goto o
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eX {
		goto o
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eY
	if eY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
o:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aL == 0 {
		goto p
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eZ {
		goto p
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e0
	if e0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
p:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aM == 0 {
		goto q
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e1 {
		goto q
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e2
	if e2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
q:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aN == 0 {
		af = y
		goto f
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e3 {
		af = y
		goto f
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = e4
	if e4 != 0 {
		af = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	af = y
	goto f
b:
	eS = m.G1
	Fn5477(m, eS+67000, G, eS+3391)
	a = m.M
	y = 0
	I = H
	goto c
r:
	G = 73
	H = c
	goto b
s:
	fA = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[94])))
	fB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if b7 == 0 {
		goto aN
	}
	fC = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, l, b6)
	a = m.M
	n = fC
aO:
	if n != 0 {
		goto aP
	}
	bd = 73
	Y = l
	be = c
N:
	ds = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ds {
		goto O
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dt
	if dt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
O:
	du = m.G1
	Fn5477(m, du+67000, bd, du+3391)
	a = m.M
	y = 0
	I = be
	goto c
aQ:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto aR
	}
	fx = m.G15
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_GivenExceptionMatches(m, b4, fy)
	a = m.M
	if fz == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	b5 = Fn5484(m, aY)
	a = m.M
	if b5 == 0 {
		goto r
	}
	l = b5
	goto s
t:
	f = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bS + 1
aS:
	bT = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[95])))
	aY = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[96])))
	ft = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fs, aY, ft)
	a = m.M
	if R == 0 {
		goto aQ
	}
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bU {
		l = R
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bU + 1
	l = R
	goto s
K:
	if l2 != 1 {
		goto aM
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bO {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bO + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV
	fl = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(fl)))
	if ai < 1073741824 {
		goto aU
	}
	fm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fm
P:
	fo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fo
	fp = m.G11
	aj = *(*int32)(unsafe.Add(a, uint32(fp)))
	if aj < 1073741824 {
		goto aV
	}
	fq = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fq
Q:
	aW = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aW
	bR = m.G5
	c = bR
	i = aW
	ak = bR
	aX = aW
	goto t
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ah == 0 {
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bM {
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bN
	if bN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto e
L:
	e7 = m.G1
	e8 = Fn5627(m, l3, l1+l2<<2, b+144, b+112, l2, aP, e7+67005)
	a = m.M
	if e8 < 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bA != 0 {
		aR = bA
		goto aW
	}
	e9 = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < bB {
		goto aX
	}
	fa = m.G5
	*(*int32)(unsafe.Add(a, uint32(fa))) = bB + 1
aX:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bC
	aR = bC
aW:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bD != 0 {
		aS = bD
		goto aY
	}
	fb = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < bE {
		goto aZ
	}
	fc = m.G5
	*(*int32)(unsafe.Add(a, uint32(fc))) = bE + 1
aZ:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bF
	aS = bF
aY:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bG != 0 {
		aT = bG
		goto a0
	}
	fd = m.G11
	bH = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < bH {
		goto a1
	}
	fe = m.G11
	*(*int32)(unsafe.Add(a, uint32(fe))) = bH + 1
a1:
	bI = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bI
	aT = bI
a0:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bJ != 0 {
		aU = bJ
		goto a2
	}
	ff = m.G11
	bK = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < bK {
		goto a3
	}
	fg = m.G11
	*(*int32)(unsafe.Add(a, uint32(fg))) = bK + 1
a3:
	bL = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bL
	aU = bL
a2:
	if l2 != 0 {
		c = aR
		i = aT
		ak = aS
		aX = aU
		goto t
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fh != 0 {
		c = aR
		i = aT
		ak = aS
		aX = aU
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag + 67005
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag + 95378
	fi = m.G10
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = m.Env.PyErr_Format(m, fj, ag+94797, b+80)
	a = m.M
	goto i
aL:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bz {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bz + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aQ
	goto L
aU:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bP
	if ai == 1073741823 {
		goto P
	}
	fn = m.G5
	*(*int32)(unsafe.Add(a, uint32(fn))) = ai + 2
	goto P
aV:
	bQ = m.G11
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bQ
	if aj == 1073741823 {
		goto Q
	}
	fr = m.G11
	*(*int32)(unsafe.Add(a, uint32(fr))) = aj + 2
	goto Q
aN:
	fD = m.Env.PyObject_GetAttr(m, l, b6)
	a = m.M
	n = fD
	goto aO
u:
	G = 74
	H = c
	goto b
v:
	G = 76
	H = c
	goto b
R:
	eR = m.G1
	Fn5477(m, eR+67000, eP, eR+3391)
	a = m.M
	y = 0
	I = eQ
	goto c
g:
	if F == 0 {
		goto w
	}
	eN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eN {
		goto w
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eO
	if eO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	y = aH
	I = aI
	goto c
S:
	if 1073741823 < bw {
		aH = aE
		F = aF
		aI = aG
		goto g
	}
	eM = bw + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = eM
	if eM != 0 {
		aH = aE
		F = aF
		aI = aG
		goto g
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	aH = aE
	F = aF
	aI = aG
	goto g
T:
	hi = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = hi
	aE = 0
	aF = eK
	aG = eL
	bx = bv
	goto S
a:
	eJ = m.G1
	Fn5477(m, eJ+67000, x, eJ+3391)
	a = m.M
	eK = w
	eL = d
	bv = e
	goto T
U:
	w = 0
	x = 81
	goto a
V:
	eF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eF {
		goto W
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eG
	if eG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
W:
	eH = m.G1
	Fn5477(m, eH+67000, eE, eH+3391)
	a = m.M
	eI = 0
	if bu != 0 {
		eK = eI
		eL = bt
		bv = bu
		goto T
	}
	y = eI
	I = bt
	goto c
X:
	if dv == 0 {
		goto Y
	}
	gw = m.G12
	if i == gw {
		goto Z
	}
	gx = m.G11
	if i == gx {
		goto Z
	}
	gy = m.G5
	if i != gy {
		goto a5
	}
Z:
	gz = m.G12
	dy = base.B2i32(i == gz)
a6:
	if dy != 0 {
		goto a7
	}
	ae = 0
	v = e
x:
	eC = *(*int32)(unsafe.Add(a, uint32(v)))
	if eC <= 1073741823 {
		goto a8
	}
	aH = v
	F = ae
	aI = d
	goto g
aP:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto aa
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	fE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fF = m.G21
	if fE == fF {
		goto a9
	}
	S = n
	J = 0
	ce = b + 144 | 4
	cf = -2147483645
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fH
	aq = Fn5470(m, S, ce, cf)
	a = m.M
	if J == 0 {
		goto y
	}
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		goto y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ch
	if ch != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	ci = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ci {
		goto ab
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cj
	if cj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	if aq == 0 {
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ck {
		goto ac
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cl
	if cl != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ac:
	cm = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[95])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[96])))
	fJ = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, fI, a1, fJ)
	a = m.M
	if T == 0 {
		goto bb
	}
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cn {
		o = T
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cn + 1
	o = T
ad:
	fN = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[94])))
	fO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if cr == 0 {
		goto bc
	}
	fP = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, o, cq)
	a = m.M
	p = fP
bd:
	if p != 0 {
		goto be
	}
	ba = 74
	au = o
	bb = 0
	bc = c
bf:
	dq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dq {
		goto ae
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dr
	if dr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ae:
	if bb == 0 {
		eP = ba
		eQ = bc
		goto R
	}
	bd = ba
	Y = bb
	be = bc
	goto N
a9:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ca {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ca + 1
bg:
	cb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cb {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cb + 1
bh:
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		goto af
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	S = aZ
	J = a0
	ce = b + 144
	cf = 4
	goto ba
bb:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto bi
	}
	fK = m.G15
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, co, fL)
	a = m.M
	if fM == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bi:
	cp = Fn5484(m, a1)
	a = m.M
	if cp == 0 {
		goto u
	}
	o = cp
	goto ad
bc:
	fQ = m.Env.PyObject_GetAttr(m, o, cq)
	a = m.M
	p = fQ
	goto bd
be:
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cs {
		goto ag
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ct
	if ct != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	fR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fS = m.G21
	if fR == fS {
		goto bj
	}
	K = 0
	U = p
	cy = b + 144 | 4
	cz = -2147483643
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fU
	ar = Fn5470(m, U, cy, cz)
	a = m.M
	if K == 0 {
		goto z
	}
	cA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cA {
		goto z
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cB
	if cB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	cC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cC {
		goto ah
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cD
	if cD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ah:
	if ar == 0 {
		goto u
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cE {
		goto ai
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cF
	if cF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ai:
	fV = m.G5
	if c == fV {
		goto bl
	}
	cG = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[95])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[99])))
	fX = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fW, a4, fX)
	a = m.M
	if V == 0 {
		goto bm
	}
	cH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cH {
		q = V
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cH + 1
	q = V
aj:
	f1 = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[100])))
	f2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(f2)+72))
	if cL == 0 {
		goto bn
	}
	f3 = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, q, cK)
	a = m.M
	r = f3
bo:
	if r != 0 {
		goto bp
	}
	eE = 76
	aD = q
	bt = c
	bu = 0
	goto V
bj:
	a2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cu {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cu + 1
bq:
	cv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cv {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cv + 1
br:
	cw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cw {
		goto ak
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cx
	if cx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ak:
	K = a3
	U = a2
	cy = b + 144
	cz = 6
	goto bk
d:
	c6 = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[95])))
	a7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[101])))
	gj = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, gi, a7, gj)
	a = m.M
	if X == 0 {
		goto bs
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c7 {
		s = X
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = c7 + 1
	s = X
al:
	gn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gp = m.G21
	if gn == gp {
		goto bt
	}
	u = 0
	z = s
	de = b + 144 | 4
	df = -2147483643
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aX
	gq = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gq
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = u
	gr = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[102])))
	if A == 0 {
		goto bv
	}
	dg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dg {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dg + 1
bw:
	e = m.Env.PyObject_Vectorcall(m, z, de, df, A)
	a = m.M
	if u == 0 {
		goto A
	}
	dh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dh {
		goto A
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = di
	if di != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	dj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dj {
		goto am
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dk
	if dk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
am:
	dl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dl {
		goto an
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dm
	if dm != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
an:
	if e != 0 {
		goto bx
	}
	eP = 79
	eQ = d
	goto R
ao:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = c5
	goto d
bl:
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+56))
	if c1 == 0 {
		goto by
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if c2 != 0 {
		goto bz
	}
by:
	f7 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = f7
	f8 = m.G1
	f9 = m.G10
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, f8+58379, b)
	a = m.M
	gc = m.G5
	G = 78
	H = gc
	goto b
bm:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto bA
	}
	fY = m.G15
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, cI, fZ)
	a = m.M
	if f0 == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	cJ = Fn5484(m, a4)
	a = m.M
	if cJ == 0 {
		goto v
	}
	q = cJ
	goto aj
bn:
	f4 = m.Env.PyObject_GetAttr(m, q, cK)
	a = m.M
	r = f4
	goto bo
bp:
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		goto ap
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ap:
	f5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f6 = m.G21
	if f5 == f6 {
		goto bB
	}
	W = r
	L = 0
	cS = b + 148
	cT = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = L
	as = Fn5470(m, W, cS, cT)
	a = m.M
	if L == 0 {
		goto B
	}
	cU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cU {
		goto B
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cV
	if cV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
B:
	cW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cW {
		goto aq
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cX
	if cX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	if as == 0 {
		goto v
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		d = as
		goto d
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ
	if cZ == 0 {
		c5 = as
		goto ao
	}
	d = as
	goto d
bB:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cO {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cO + 1
bD:
	cP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cP {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cP + 1
bE:
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cQ {
		goto ar
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cR
	if cR != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ar:
	W = a5
	L = a6
	cS = b + 144
	cT = 2
	goto bC
bz:
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[103])))
	gf = m.G5
	at = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, f, ge)
	a = m.M
	if at == 0 {
		G = 78
		H = gf
		goto b
	}
	gg = m.G5
	c3 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < c3 {
		d = at
		goto d
	}
	gh = m.G5
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = c4
	if c4 != 0 {
		d = at
		goto d
	}
	c5 = at
	goto ao
bs:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto as
	}
	gk = m.G15
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_GivenExceptionMatches(m, c8, gl)
	a = m.M
	if gm != 0 {
		goto bF
	}
	G = 79
	H = d
	goto b
as:
	c9 = Fn5484(m, a7)
	a = m.M
	if c9 != 0 {
		s = c9
		goto al
	}
	G = 79
	H = d
	goto b
bF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bt:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	da = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < da {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = da + 1
bG:
	db = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < db {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = db + 1
bH:
	dc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dc {
		goto at
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dd
	if dd != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
at:
	u = a9
	z = a8
	de = b + 144
	df = 6
	goto bu
bv:
	dp = 79
	if u == 0 {
		bd = dp
		Y = z
		be = d
		goto N
	}
	ba = dp
	au = u
	bb = z
	bc = d
	goto bf
bx:
	gs = m.G12
	if f == gs {
		goto au
	}
	gt = m.G11
	if f == gt {
		goto au
	}
	gu = m.G5
	if f != gu {
		goto bI
	}
au:
	gv = m.G12
	dv = base.B2i32(f == gv)
	goto X
bI:
	dn = 0
	do = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if dn <= do {
		dv = do
		goto X
	}
	w = dn
	x = 81
	goto a
av:
	eE = 81
	aD = j
	bt = d
	bu = e
	goto V
bJ:
	Fn5635(m, O, D, C, E)
	a = m.M
	w = aB
	x = bs
	goto a
C:
	Fn5445(m, br)
	a = m.M
	Fn5445(m, bq)
	a = m.M
	hf = m.G25
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = Fn5634(m, O, hg)
	a = m.M
	if hh == 0 {
		goto bJ
	}
	aC = *(*int32)(unsafe.Add(a, uint32(O)+88))
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(O)+88)) = ez
	if aC == ez {
		goto D
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eA {
		goto D
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eB
	if eB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
D:
	Fn5635(m, O, D, C, E)
	a = m.M
	ae = aB
	v = e
	goto x
aw:
	bp = 0
	bq = bp
	br = bp
	aB = bp
	bs = 83
	goto C
h:
	bq = az
	br = 0
	aB = h
	bs = aA
	goto C
ax:
	if d5 != 0 {
		goto bK
	}
	ay = e
E:
	if D == 0 {
		goto F
	}
	et = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < et {
		goto F
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eu
	if eu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	if C == 0 {
		goto G
	}
	ev = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ev {
		goto G
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ew
	if ew != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	if E == 0 {
		goto H
	}
	ex = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ex {
		goto H
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ey
	if ey != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	ae = h
	v = ay
	goto x
bL:
	gZ = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gZ
	g0 = m.G1
	g1 = m.G10
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, g0+32630, b+16)
	a = m.M
	goto aw
bM:
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d3 {
		w = aw
		x = av
		goto a
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d4
	if d4 != 0 {
		w = aw
		x = av
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	w = aw
	x = av
	goto a
Y:
	O = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(O)+92))
	bi = gS
bN:
	B = *(*int32)(unsafe.Add(a, uint32(bi)))
	if B == 0 {
		goto bO
	}
	gT = m.G5
	if B != gT {
		goto bP
	}
bO:
	dW = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if dW != 0 {
		bi = dW
		goto bN
	}
	bj = 0
	C = bj
	D = bj
	E = bj
bQ:
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+112))
	if d0 == 0 {
		goto bL
	}
	h = m.T0[d0].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if h != 0 {
		goto bR
	}
	Fn5633(m)
	a = m.M
	goto aw
a5:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if dw <= dx {
		dy = dx
		goto a6
	}
	w = dw
	x = 81
	goto a
a7:
	dz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[95])))
	bf = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[104])))
	gB = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, gA, bf, gB)
	a = m.M
	if Z == 0 {
		goto bS
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dA {
		j = Z
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dA + 1
	j = Z
ay:
	dD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+56))
	if dE == 0 {
		goto bT
	}
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	if dF != 0 {
		goto bU
	}
bT:
	gF = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gF
	gG = m.G1
	gH = m.G10
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_Format(m, gI, gG+58379, b+32)
	a = m.M
	goto av
bS:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto bV
	}
	gC = m.G15
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, dB, gD)
	a = m.M
	if gE == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bV:
	dC = Fn5484(m, bf)
	a = m.M
	if dC == 0 {
		goto U
	}
	j = dC
	goto ay
bU:
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[105])))
	aa = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, f, gL)
	a = m.M
	if aa == 0 {
		goto av
	}
	gM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gN = m.G21
	if gM == gN {
		goto bW
	}
	N = 0
	dK = b + 148
	ab = j
	dL = -2147483647
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = N
	g = Fn5470(m, ab, dK, dL)
	a = m.M
	if N == 0 {
		goto I
	}
	dM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dM {
		goto I
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dN
	if dN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	dO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dO {
		goto az
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dP
	if dP != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
az:
	dQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dQ {
		goto aA
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dR
	if dR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aA:
	av = 81
	if g != 0 {
		goto bY
	}
	w = 0
	x = av
	goto a
bW:
	bg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dG {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dG + 1
bZ:
	dH = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dH {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dH + 1
b0:
	dI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dI {
		goto aB
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ
	if dJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aB:
	N = bh
	dK = b + 144
	ab = bg
	dL = 2
	goto bX
bY:
	gO = m.G12
	if g == gO {
		goto aC
	}
	gP = m.G11
	if g == gP {
		goto aC
	}
	gQ = m.G5
	if g != gQ {
		goto b1
	}
aC:
	gR = m.G12
	dT = base.B2i32(g == gR)
b2:
	dU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dU {
		goto aD
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dV
	if dV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aD:
	if dT != 0 {
		goto Y
	}
	ae = 0
	v = e
	goto x
b1:
	aw = 0
	dS = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if dS < aw {
		goto bM
	}
	dT = dS
	goto b2
bP:
	dX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dX {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dX + 1
b3:
	bk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dY {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dY + 1
b4:
	gU = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	D = bk
	E = gU
	goto bQ
bR:
	gV = m.G12
	if h == gV {
		goto aE
	}
	gW = m.G11
	if h == gW {
		goto aE
	}
	gX = m.G5
	if h != gX {
		goto b5
	}
aE:
	gY = m.G12
	d5 = base.B2i32(h == gY)
	goto ax
b5:
	d1 = 0
	d2 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if d1 <= d2 {
		d5 = d2
		goto ax
	}
	az = d1
	aA = 84
	goto h
aF:
	az = 0
	aA = 85
	goto h
bK:
	d6 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[95])))
	bl = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[106])))
	g5 = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, g4, bl, g5)
	a = m.M
	if ac == 0 {
		goto b6
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d7 {
		t = ac
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = d7 + 1
	t = ac
aG:
	g9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[107])))
	ha = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if eb == 0 {
		goto b7
	}
	hb = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, t, ea)
	a = m.M
	k = hb
b8:
	bm = 85
	if k != 0 {
		goto b9
	}
	bq = 0
	br = t
	aB = h
	bs = bm
	goto C
b6:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto ca
	}
	g6 = m.G15
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_GivenExceptionMatches(m, d8, g7)
	a = m.M
	if g8 == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	d9 = Fn5484(m, bl)
	a = m.M
	if d9 == 0 {
		goto aF
	}
	t = d9
	goto aG
b7:
	hc = m.Env.PyObject_GetAttr(m, t, ea)
	a = m.M
	k = hc
	goto b8
b9:
	ec = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ec {
		goto aH
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ed
	if ed != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aH:
	P = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if P == 0 {
		az = k
		aA = bm
		goto h
	}
	ee = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ee {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ee + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = h
	hd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	he = m.G21
	if hd == he {
		goto cc
	}
	ad = k
	Q = 0
	ej = b + 148
	ek = -2147483646
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Q
	ax = Fn5470(m, ad, ej, ek)
	a = m.M
	if Q == 0 {
		goto J
	}
	el = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < el {
		goto J
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = em
	if em != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
J:
	en = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < en {
		goto aI
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eo
	if eo != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aI:
	ep = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ep {
		goto aJ
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eq
	if eq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aJ:
	if ax != 0 {
		goto ce
	}
	az = 0
	aA = bm
	goto h
cc:
	bn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ef {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ef + 1
cf:
	eg = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eg {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eg + 1
cg:
	eh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eh {
		goto aK
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ei
	if ei != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aK:
	ad = bn
	Q = bo
	ej = b + 144
	ek = 3
	goto cd
ce:
	er = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < er {
		ay = ax
		goto E
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = es
	if es != 0 {
		ay = ax
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ay = ax
	goto E
a8:
	eD = eC + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = eD
	bw = eD
	aE = v
	aF = ae
	aG = d
	bx = v
	goto S
}
func Fn5699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, fo, b, c, fp, fq, bC, fr, fs, ft, fu, aP, J, fv, bD, aQ int32
	var bE, aR, bF, fw, K, t, u, fx, D, bG, fy, fz, fA, E, bH, bI int32
	var bJ, bK, fB, fC, bL, bM, aS, bN, ak, bO, fD, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, fE, fF, fG, V, aT, fH, al, L, F, fI int32
	var b0, fJ, fK, fL, fM, fN, aU, b1, aV, b2, fO, b3, aW, b4, fP, fQ int32
	var aX, b5, b6, am, b7, b8, b9, an, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, fR, fS, e, f, g, d, N, ao, ck, s, fT, fU, cl, fV int32
	var aY, cm, aZ, cn, a0, co, ap, a1, cp, fW, fX, fY, cq, cr, cs, ct int32
	var cu, cv, cw, cx, h, y, cy, fZ, f0, cz, cA, a2, cB, f1, a3, a4 int32
	var cC, f2, cD, a5, cE, cF, aa, f3, f4, f5, f6, a6, cG, cH, cI, f7 int32
	var f8, f9, aq, cJ, a7, cK, a8, cL, a9, cM, cN, ar, p, cO, cP, cQ int32
	var ga, gb, as, O, cR, gc, cS, gd, ge, gf, cT, cU, at, au, cV, cW int32
	var av, gg, cX, cY, aw, gh, cZ, c0, c1, c2, ab, c3, gi, gj, gk, c4 int32
	var gl, c5, gm, gn, z, gp, gq, ax, ay, c6, c7, c8, c9, W, ac, da int32
	var db, gr, v, dc, dd, de, df, ba, dg, gs, gt, gu, gv, dh, di, dj int32
	var dk, dl, dm, gw, dn, gx, gy, bb, P, gz, do, bc, dp, bd, dq, gA int32
	var Q, w, x, R, dr, ds, gB, gC, q, dt, du, dv, gD, gE, gF, gG int32
	var dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, gH, A, dH, gI, gJ int32
	var gK, dI, az, dJ, dK, dL, dM, dN, dO, dP, gL, S, G, gM, dQ, gN int32
	var gO, gP, gQ, gR, be, dR, dS, bf, gS, dT, bg, dU, gT, gU, bh, dV int32
	var bi, dW, dX, bj, dY, dZ, d0, aA, d1, d2, d3, aB, d4, d5, d6, d7 int32
	var d8, d9, ea, gV, eb, ec, gW, gX, gY, aC, gZ, ed, g0, ee, g1, g2 int32
	var T, ef, g3, g4, g5, bk, eg, eh, ei, ej, aD, bl, ek, el, em, g6 int32
	var aE, en, g7, g8, g9, eo, ha, hb, B, hc, hd, aF, aG, ep, eq, er int32
	var es, X, ad, et, eu, he, hf, hg, U, ev, ew, ex, ey, ez, eA, eB int32
	var eC, eD, aH, eE, eF, eG, eH, aI, eI, eJ, bm, eK, eL, bn, eM, hh int32
	var eN, aJ, eO, eP, eQ, eR, eS, eT, hi, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, eU, bx, by, eV, eW, eX, hj, hk, hl, hm, hn, eY, eZ, ae int32
	var af, e0, ag, ah, e1, i, j, k, r, l, n, o, e2, aK, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, Y, H, C, ai, I, aL, fb, fc, fd, fe int32
	var aM, ff, fg, aN, fh, fi, fj, fk, ho, fl, aj, aO, bz, hp, bA, bB int32
	var fm, fn int64
	_, _, _, _, _, _, _, _ = fG, f6, f9, gk, gK, gY, g9, hn
	Z = 0
	fo = m.G0
	b = fo - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Z
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fp {
	case 0:
		goto aH
	case 1:
		goto aI
	case 2:
		goto aJ
	default:
		bA = b
		bB = Z
	}
T:
	m.G0 = bA + 160
	return bB
U:
	hp = *(*int32)(unsafe.Add(a, uint32(bz)+156))
	bA = bz
	bB = hp
	goto T
g:
	*(*int32)(unsafe.Add(a, uint32(aj)+56)) = -1
	Fn5488(m, aj)
	a = m.M
	bz = aO
	goto U
d:
	aL = *(*int32)(unsafe.Add(a, uint32(C)+152))
	if aL == 0 {
		goto m
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fb {
		goto m
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fc
	if fc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
m:
	if I == 0 {
		goto n
	}
	fd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fd {
		goto n
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fe
	if fe != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	aM = *(*int32)(unsafe.Add(a, uint32(C)+148))
	if aM == 0 {
		goto o
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ff {
		goto o
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fg
	if fg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
o:
	aN = *(*int32)(unsafe.Add(a, uint32(C)+144))
	if aN == 0 {
		goto p
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fh {
		goto p
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fi
	if fi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
p:
	if H == 0 {
		goto q
	}
	fj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fj {
		goto q
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fk
	if fk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	ho = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ho == 0 {
		aj = Y
		aO = C
		goto g
	}
	fl = m.G1
	Fn5644(m)
	a = m.M
	Fn5477(m, fl+61542, ai, fl+3391)
	a = m.M
	aj = Y
	aO = C
	goto g
a:
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = r
	if aK == 0 {
		goto r
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e3 {
		goto r
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = e4
	if e4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
r:
	if l == 0 {
		goto s
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e5 {
		goto s
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e6
	if e6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if n == 0 {
		goto t
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e7 {
		goto t
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e8
	if e8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if o == 0 {
		Y = l0
		H = i
		C = b
		ai = j
		I = k
		goto d
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e9 {
		Y = l0
		H = i
		C = b
		ai = j
		I = k
		goto d
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fa
	if fa != 0 {
		Y = l0
		H = i
		C = b
		ai = j
		I = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	Y = l0
	H = i
	C = b
	ai = j
	I = k
	goto d
e:
	e1 = 0
	i = ag
	j = ah
	k = e1
	r = K
	l = t
	n = u
	o = e1
	goto a
V:
	e0 = 0
	i = e0
	j = 449
	k = e0
	r = e
	l = f
	n = g
	o = d
	goto a
f:
	i = ae
	j = af
	k = 0
	r = e
	l = f
	n = g
	o = d
	goto a
W:
	eZ = 0
	i = eZ
	j = eY
	k = eZ
	r = e
	l = f
	n = g
	o = d
	goto a
u:
	eV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eV {
		goto X
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eW
	if eW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	eX = 0
	hj = Fn5643(m)
	a = m.M
	if hj != 0 {
		i = eX
		j = ar
		k = O
		r = e
		l = f
		n = g
		o = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx
	hk = m.G1
	hl = m.G24
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, hk+48057, b+112)
	a = m.M
	i = eX
	j = ar
	k = O
	r = e
	l = f
	n = g
	o = d
	goto a
Y:
	eU = 0
	i = eU
	j = 457
	k = eU
	r = e
	l = f
	n = g
	o = d
	goto a
v:
	i = bs
	j = 458
	k = 0
	r = bt
	l = bu
	n = bv
	o = bw
	goto a
w:
	bs = 0
	bt = bo
	bu = bp
	bv = bq
	bw = br
	goto v
b:
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < eT {
		aj = l0
		aO = b
		goto g
	}
	hi = m.G5
	*(*int32)(unsafe.Add(a, uint32(hi))) = eT + 1
	aj = l0
	aO = b
	goto g
Z:
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
	goto b
h:
	ck = b + 136
	s = ao
c:
	if N != 0 {
		goto aK
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fU = m.G30
	cl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fT != fU {
		goto aL
	}
	if cl <= s {
		goto i
	}
	fV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(fV+s<<2)))
	cm = *(*int32)(unsafe.Add(a, uint32(aY)))
	if cm < 1073741824 {
		a0 = aY
		co = cm
		goto aa
	}
	ap = aY
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ap
	h = ap
	y = s + 1
aM:
	cy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fZ = m.G31
	if cy == fZ {
		goto aN
	}
	f0 = m.G30
	if cy != f0 {
		goto aO
	}
	cz = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cz != 3 {
		aa = cz
		goto ac
	}
	cA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cB {
		a3 = cA
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cB + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a3 = f1
aP:
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cC {
		cD = a3
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cC + 1
	f2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cD = f2
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cE {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cE + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5
	a9 = a2
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cM {
		goto ae
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cN
	if cN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	at = a9
x:
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = at
	if au == 0 {
		goto y
	}
	cV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cV {
		goto y
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cW
	if cW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
y:
	av = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gg
	if av == 0 {
		goto z
	}
	cX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cX {
		goto z
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cY
	if cY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
z:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gh
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cZ
	if aw == cZ {
		goto A
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c0 {
		goto A
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c1
	if c1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	if ab != 0 {
		goto aS
	}
	c3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c3 + 49338
	gi = m.G16
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, c3+55760, b+16)
	a = m.M
	c4 = 0
	i = c4
	j = 450
	k = c4
	r = e
	l = f
	n = g
	o = d
	goto a
af:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fS = *(*int32)(unsafe.Add(a, uint32(c)+52))
	e = cg
	f = ch
	g = ci
	d = cj
	N = fR
	ao = fS
	goto h
ag:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	fH = m.G67
	al = 445
	if aT == V {
		ag = V
		ah = al
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	F = *(*int32)(unsafe.Add(a, uint32(fH)))
	if L != F {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	am = aT
aU:
	b7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b7 {
		goto B
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b8
	if b8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
B:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	an = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = K
	if an == 0 {
		goto C
	}
	ca = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ca {
		goto C
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cb
	if cb != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
C:
	if t == 0 {
		goto D
	}
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cc {
		goto D
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cd
	if cd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if u == 0 {
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		goto b
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf == 0 {
		eR = u
		goto Z
	}
	goto b
aV:
	bZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ + 51033
	fE = m.G16
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, bZ+55760, b)
	a = m.M
	goto ag
aJ:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fn = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = fn
	bW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = fn
	if l2 != 0 {
		cg = bU
		ch = bV
		ci = bX
		cj = bW
		goto af
	}
	bY = 0
	i = bY
	j = 460
	k = bY
	r = bU
	l = bV
	n = bX
	o = bW
	goto a
aI:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = fm
	bS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = fm
	if l2 == 0 {
		bo = bQ
		bp = bR
		bq = bT
		br = bS
		goto w
	}
	cg = bQ
	ch = bR
	ci = bT
	cj = bS
	goto af
aH:
	fq = m.G5
	if l2 == fq {
		goto aW
	}
	bC = 0
	if l2 == bC {
		goto aX
	}
	fr = m.G1
	fs = m.G10
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	m.Env.PyErr_SetString(m, ft, fr+32934)
	a = m.M
aX:
	Y = l0
	H = 0
	C = b
	ai = 443
	I = bC
	goto d
aW:
	fu = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aP = fu
aY:
	J = *(*int32)(unsafe.Add(a, uint32(aP)))
	if J == 0 {
		goto aZ
	}
	fv = m.G5
	if J != fv {
		goto a0
	}
aZ:
	bD = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if bD != 0 {
		aP = bD
		goto aY
	}
	aQ = 0
	K = aQ
	t = aQ
	u = aQ
a1:
	fx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = *(*int32)(unsafe.Add(a, uint32(fx)+20))
	if D == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = D
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bG {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bG + 1
a2:
	fy = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fy
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	E = m.Env.PyObject_VectorcallMethod(m, fA, b+132, int32(-2147483646), int32(0))
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bH {
		goto ah
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bI
	if bI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ah:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bJ
	if E == bJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	bK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fB = m.G30
	if bK == fB {
		goto a3
	}
	fC = m.G31
	if bK != fC {
		goto a4
	}
a3:
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if bL <= 1073741823 {
		goto a5
	}
	e = K
	f = t
	g = u
	d = E
	N = 0
	ao = 0
	goto h
a0:
	bE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bE {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bE + 1
a6:
	aR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bF {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bF + 1
a7:
	fw = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	K = J
	t = aR
	u = fw
	goto a1
a4:
	aS = 0
	bN = 449
	ak = m.Env.PyObject_GetIter(m, E)
	a = m.M
	if ak == aS {
		ag = aS
		ah = bN
		goto e
	}
	bO = 0
	fD = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(fD)+112))
	if bP == bO {
		i = aS
		j = bN
		k = bO
		r = K
		l = t
		n = u
		o = ak
		goto a
	}
	e = K
	f = t
	g = u
	d = ak
	N = bP
	ao = -1
	goto h
a5:
	*(*int32)(unsafe.Add(a, uint32(E))) = bL + 1
	bM = 0
	e = K
	f = t
	g = u
	d = E
	N = bM
	ao = bM
	goto h
aT:
	fI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fI)+84))
	if b0&67108864 == 0 {
		goto a8
	}
	fJ = Fn5636(m, L, F)
	a = m.M
	aX = fJ
ai:
	if aX == 0 {
		ag = V
		ah = al
		goto e
	}
aj:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = b6
	if b5 == b6 {
		goto B
	}
	am = b5
	goto aU
a8:
	fK = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+84))
	if -1 < fL {
		goto j
	}
	if -1 < b0 {
		goto j
	}
	fM = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if fM&1073741824 == 0 {
		goto j
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if fN&64 == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if aU == 0 {
		goto a9
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if b1 < 1 {
		ag = V
		ah = al
		goto e
	}
	aV = aU + 16
	b2 = b1
ba:
	fO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if fO == F {
		goto aj
	}
	b3 = b2 + -1
	if b3 == 0 {
		ag = V
		ah = al
		goto e
	}
	aV = aV + 4
	b2 = b3
	goto ba
j:
	fQ = m.Env.PyErr_GivenExceptionMatches(m, L, F)
	a = m.M
	aX = fQ
	goto ai
a9:
	aW = L
bb:
	if aW == 0 {
		goto bc
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aW)+128))
	if b4 != F {
		aW = b4
		goto bb
	}
	goto aj
bc:
	fP = m.G18
	aX = base.B2i32(F == fP)
	goto ai
k:
	Fn5635(m, l1, w, Q, x)
	a = m.M
	eQ = 0
	i = eQ
	j = 453
	k = eQ
	r = e
	l = f
	n = g
	o = d
	goto a
bd:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eM {
		eN = bn
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eM + 1
	hh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eN = hh
be:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = y
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aJ == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eO {
		goto E
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eP
	if eP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bA = b
	bB = eN
	goto T
i:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto ak
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ak:
	if f == 0 {
		goto F
	}
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cs {
		goto F
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ct
	if ct != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if e == 0 {
		goto G
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cu {
		goto G
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cv
	if cv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	if g == 0 {
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		goto b
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cx
	if cx != 0 {
		goto b
	}
	eR = g
	goto Z
aK:
	a1 = m.T0[N].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a1
	if a1 != 0 {
		h = a1
		y = s
		goto aM
	}
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto i
	}
	fW = m.G25
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = Fn5501(m, cp, fX)
	a = m.M
	if fY == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aa:
	*(*int32)(unsafe.Add(a, uint32(a0))) = co + 1
	ap = a0
	goto ab
aL:
	if cl <= s {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d+16+s<<2)))
	cn = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cn {
		ap = aZ
		goto ab
	}
	a0 = aZ
	co = cn
	goto aa
aO:
	ar = 449
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if p == 0 {
		eY = ar
		goto W
	}
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cO {
		goto al
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cP
	if cP != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
al:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cQ
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	as = *(*int32)(unsafe.Add(a, uint32(gb)+112))
	O = m.T0[as].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if O != 0 {
		goto bf
	}
	bx = ga + 24961
	by = cQ
	goto u
bg:
	aq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cJ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cJ + 1
bh:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a7
	cK = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cK {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cK + 1
bi:
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a8
	cL = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cL {
		a9 = aq
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cL + 1
	a9 = aq
	goto ad
ac:
	if aa < 4 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 3
	f3 = m.G1
	f4 = m.G24
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_Format(m, f5, f3+94881, b+80)
	a = m.M
	goto V
aN:
	cF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cF == 3 {
		goto bg
	}
	aa = cF
	goto ac
bj:
	a6 = 0
	cG = 449
	if aa < a6 {
		ae = a6
		af = cG
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	cH = m.G1
	if aa == 1 {
		goto bk
	}
	cI = 24961
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cH + cI
	f7 = m.G24
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_Format(m, f8, cH+48057, b+96)
	a = m.M
	ae = a6
	af = cG
	goto f
bk:
	cI = 95378
	goto bl
bf:
	cR = m.T0[as].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cR
	gc = m.G1
	if cR == 0 {
		bx = gc + 95378
		by = 1
		goto u
	}
	cS = m.T0[as].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cS
	gd = m.G1
	if cS == 0 {
		bx = gd + 24961
		by = 2
		goto u
	}
	ge = m.T0[as].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	gf = Fn5640(m, ge, 3)
	a = m.M
	if gf < 0 {
		i = p
		j = ar
		k = O
		r = e
		l = f
		n = g
		o = d
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		at = O
		goto x
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cU
	if cU != 0 {
		at = O
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	at = O
	goto x
aS:
	gl = m.G5
	if ab == gl {
		dn = c2
		goto bm
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c5 {
		z = ab
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c5 + 1
	gm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+12))
	z = gn
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = z
	gp = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gq = m.G21
	if gp == gq {
		goto bo
	}
	W = 0
	ac = z
	da = ck
	db = -2147483647
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	gr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gr
	v = Fn5470(m, ac, da, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	if W == 0 {
		goto H
	}
	dc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dc {
		goto H
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dd
	if dd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	de = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < de {
		goto am
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = df
	if df != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
am:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ba
	dg = 450
	if v == ba {
		ae = ba
		af = dg
		goto f
	}
	gs = m.G12
	if v == gs {
		goto an
	}
	gt = m.G11
	if v == gt {
		goto an
	}
	gu = m.G5
	if v != gu {
		goto bq
	}
an:
	gv = m.G12
	dj = base.B2i32(v == gv)
br:
	dk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dk {
		goto ao
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dl
	if dl != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ao:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dm
	if dj == dm {
		s = y
		goto c
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dn = gw
bm:
	gx = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	if gx == 0 {
		goto bd
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bb = gy
bs:
	P = *(*int32)(unsafe.Add(a, uint32(bb)))
	if P == 0 {
		goto bt
	}
	gz = m.G5
	if P != gz {
		goto bu
	}
bt:
	do = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if do != 0 {
		bb = do
		goto bs
	}
	bc = 0
	Q = bc
	w = bc
	x = bc
bv:
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R
	dr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dr {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dr + 1
bw:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ds
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = R
	q = m.Env.PyObject_VectorcallMethod(m, gC, b+132, int32(-2147483647), ds)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dt {
		goto ap
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = du
	if du != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dv
	if q == dv {
		goto aq
	}
	gD = m.G12
	if q == gD {
		goto ar
	}
	gE = m.G11
	if q == gE {
		goto ar
	}
	gF = m.G5
	if q != gF {
		goto bx
	}
ar:
	gG = m.G12
	dx = base.B2i32(q == gG)
by:
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dy {
		goto as
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dz
	if dz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dA
	if dx == dA {
		goto at
	}
	if w == 0 {
		goto I
	}
	dB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dB {
		goto I
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dC
	if dC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if Q == 0 {
		goto J
	}
	dD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dD {
		goto J
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dE
	if dE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
J:
	if x == 0 {
		goto K
	}
	dF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dF {
		goto K
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dG
	if dG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	gH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(gH)+20))
	if A != 0 {
		goto bz
	}
	dH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dH + 51033
	gI = m.G16
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, dH+55760, b+32)
	a = m.M
	goto Y
bo:
	ax = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c6 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = c6 + 1
bA:
	c7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c7 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = c7 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ay
	c8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c8 {
		goto au
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c9
	if c9 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	W = ax
	ac = ay
	da = b + 132
	db = 2
	goto bp
bq:
	dh = 0
	di = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if di < dh {
		ae = dh
		af = dg
		goto f
	}
	dj = di
	goto br
bu:
	dp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dp {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dp + 1
bC:
	bd = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dq {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dq + 1
bD:
	gA = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	Q = P
	w = bd
	x = gA
	goto bv
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = A
	ea = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ea {
		aC = A
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ea + 1
	gV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(gV)+20))
	if eb != 0 {
		aC = eb
		goto av
	}
	ec = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ec + 51033
	gW = m.G16
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_Format(m, gX, ec+55760, b+48)
	a = m.M
	goto Y
at:
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = Q
	if aB == 0 {
		goto L
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d4 {
		goto L
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d5
	if d5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
L:
	if w == 0 {
		goto M
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d6 {
		goto M
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d7
	if d7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	if x == 0 {
		s = y
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d8 {
		s = y
		goto c
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d9
	if d9 != 0 {
		s = y
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = y
	goto c
aq:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dI
	az = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if az == dI {
		goto N
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dJ {
		goto N
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dK
	if dK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
N:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dL
	if q == dL {
		goto O
	}
	dM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dM {
		goto O
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dN
	if dN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gL = m.G67
	if dP == dO {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	G = *(*int32)(unsafe.Add(a, uint32(gL)))
	if S == G {
		goto P
	}
	gM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(gM)+84))
	if dQ&67108864 == 0 {
		goto bE
	}
	gN = Fn5636(m, S, G)
	a = m.M
	bh = gN
aw:
	if bh == 0 {
		goto k
	}
P:
	dV = m.G1
	Fn5477(m, dV+61506, 453, dV+3391)
	a = m.M
	Fn5650(m, l1, b+152, b+148, b+144)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dW = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dW {
		goto ax
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = dX
	if dX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	bj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	dY = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dY {
		goto ay
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = dZ
	if dZ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ay:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d0
	aA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aA == d0 {
		goto Q
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d1 {
		goto Q
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d2
	if d2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	goto at
bx:
	dw = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dw < 0 {
		goto aq
	}
	dx = dw
	goto by
bE:
	gO = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+84))
	if -1 < gP {
		goto l
	}
	if -1 < dQ {
		goto l
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if gQ&1073741824 == 0 {
		goto l
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if gR&64 == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(S)+172))
	if be == 0 {
		goto bF
	}
	dR = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if dR < 1 {
		goto k
	}
	dS = dR
	bf = be + 16
bG:
	gS = *(*int32)(unsafe.Add(a, uint32(bf)))
	if gS == G {
		goto P
	}
	dT = dS + -1
	if dT == 0 {
		goto k
	}
	dS = dT
	bf = bf + 4
	goto bG
l:
	gU = m.Env.PyErr_GivenExceptionMatches(m, S, G)
	a = m.M
	bh = gU
	goto aw
bF:
	bg = S
bH:
	if bg == 0 {
		goto bI
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bg)+128))
	if dU != G {
		bg = dU
		goto bH
	}
	goto P
bI:
	gT = m.G18
	bh = base.B2i32(G == gT)
	goto aw
av:
	gZ = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[110])))
	g0 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if ee == 0 {
		goto bJ
	}
	g1 = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, aC, ed)
	a = m.M
	T = g1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	ef = 457
	if T == 0 {
		eY = ef
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g3
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	bk = m.Env.PyObject_VectorcallMethod(m, g5, b+132, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bk
	eg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eg {
		goto az
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eh
	if eh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ei {
		goto aA
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ej
	if ej != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aA:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aD
	if bk == aD {
		ae = aD
		af = ef
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bk
	ek = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ek {
		goto aB
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = el
	if el != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aB:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = em
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(g6)+16))
	if aE != 0 {
		goto bL
	}
	en = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = en + 6932
	g7 = m.G16
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, en+55760, b+64)
	a = m.M
	bs = aD
	bt = e
	bu = f
	bv = g
	bw = d
	goto v
bJ:
	g2 = m.Env.PyObject_GetAttr(m, aC, ed)
	a = m.M
	T = g2
	goto bK
bL:
	eo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eo {
		B = aE
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = eo + 1
	ha = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+16))
	B = hb
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = B
	hc = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hd = m.G21
	if hc == hd {
		goto bN
	}
	X = 0
	ad = B
	et = -2147483647
	eu = ck
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	he = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hf
	hg = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[112])))
	if U == 0 {
		bo = e
		bp = f
		bq = g
		br = d
		goto w
	}
	ev = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ev {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ev + 1
bP:
	ew = m.Env.PyObject_Vectorcall(m, ad, eu, et, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ew
	if X == 0 {
		goto R
	}
	ex = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ex {
		goto R
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ey
	if ey != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ez {
		goto aC
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eA
	if eA != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aC:
	eB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eB {
		goto aD
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eC
	if eC != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aD:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eD
	if ew == eD {
		bo = e
		bp = f
		bq = g
		br = d
		goto w
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+144))
	eE = Fn5642(m, l0, aH, b+156)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eF {
		goto aE
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eG
	if eG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aE:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eH
	if eE == 1 {
		goto bQ
	}
	if eE == 0 {
		goto bR
	}
	bs = eH
	bt = e
	bu = f
	bv = g
	bw = d
	goto v
bN:
	aF = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ep {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ep + 1
bS:
	eq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eq {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = eq + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aG
	er = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < er {
		goto aF
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = es
	if es != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aF:
	X = aF
	ad = aG
	et = 2
	eu = b + 132
	goto bO
bR:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+156))
	eK = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eK {
		goto aG
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eL
	if eL != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	s = y
	goto c
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = y
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aI == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eI {
		goto S
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eJ
	if eJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bz = b
	goto U
}
func Fn8468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fQ, b, cq, fR, a6, cr, bE, cs, bF, ct, fS, fT, bG, cu, bH, cv int32
	var a7, fU, fV, fW, fX, fY, cw, bI, bJ, cx, fZ, cy, cz, bK, ag, ah int32
	var f0, f1, f2, f3, cA, j, cB, f4, bL, cC, f5, f6, a8, f7, bM, cD int32
	var cE, f8, f9, a9, ba, cF, cG, ga, gb, ay, bN, cH, gc, az, cI, gd int32
	var ge, bb, bc, cJ, gf, gg, cK, cL, cM, bd, gh, cN, cO, cP, be, bO int32
	var x, cQ, e, o, h, p, i, q, d, P, c, Q, f, r, g, s int32
	var v, t, gi, gj, cR, gk, bP, cS, bQ, cT, bR, cU, bS, cV, cW, gl int32
	var gm, gn, cX, cY, cZ, c0, gp, gq, ai, gr, bT, aA, bU, c1, bV, c2 int32
	var c3, c4, c5, aB, c6, bW, bX, bY, gs, gt, bZ, c7, c8, gu, c9, gv int32
	var gw, aC, da, bf, db, dc, gx, gy, dd, gz, de, df, gA, gB, gC, gD int32
	var dg, dh, gE, gF, di, gG, dj, gH, dk, gI, gJ, dl, dm, gK, gL, dn int32
	var gM, do, dp, dq, gN, dr, ds, gO, gP, dt, gQ, du, dv, gR, gS, dw int32
	var dx, gT, dy, gU, dz, gV, dA, gW, gX, gY, gZ, g0, g1, g2, g3, g4 int32
	var g5, L, b0, k, dB, dC, I, g6, g7, dD, g8, g9, ha, bg, b1, dE int32
	var dF, dG, dH, dI, aD, dJ, b2, b3, b4, hb, hc, b5, dK, hd, he, b6 int32
	var dL, hf, hg, b7, R, dM, dN, S, hh, b8, dO, hi, hj, dP, hk, dQ int32
	var dR, dS, dT, dU, w, N, hl, b9, dV, hm, hn, dW, ho, dX, ca, hp int32
	var dY, hq, aE, hr, hs, dZ, d0, d1, d2, ht, d3, d4, hu, hv, hw, hx int32
	var d5, hy, hz, hA, hB, hC, cb, T, hD, cc, d6, hE, hF, d7, hG, d8 int32
	var d9, ea, eb, ec, O, aj, ed, l, K, ee, ef, eg, eh, ei, ej, hH int32
	var hI, ak, cd, ek, el, em, hJ, hK, hL, hM, hN, hO, hP, hQ, en, eo int32
	var hR, al, J, ep, eq, hS, er, hT, hU, hV, hW, aF, ce, es, et, hX int32
	var eu, hY, hZ, h0, h1, h2, ev, h3, ew, h4, aG, ex, h5, ey, ez, h6 int32
	var h7, am, cf, eA, eB, eC, h8, h9, ia, ib, ic, id, ie, ig, eD, eE int32
	var ih, an, n, eF, eG, ii, eH, eI, ij, ik, il, im, eJ, in, eK, cg int32
	var eL, eM, eN, u, io, ip, aH, ch, eO, ci, eP, eQ, eR, eS, aI, eT int32
	var eU, cj, ck, cl, iq, ir, cm, eV, eW, is, eX, it, iu, aJ, eY, bh int32
	var eZ, e0, e1, e2, e3, e4, e5, bi, bj, bk, bl, iv, cn, e6, iw, ix int32
	var bm, e7, e8, iy, co, e9, iz, iA, bn, fa, fb, fc, fd, fe, ff, fg int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, fh, fi, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, fj, fk, y, z int32
	var A, B, C, D, E, F, G, H, fl, aV, aW, af, aX, aY, aZ, by int32
	var a0, a1, a2, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int32
	var fz, fA, fB, bz, fC, fD, bA, fE, fF, a3, bB, iB, iC, iD, bC, fG int32
	var fH, bD, fI, fJ, fK, a4, a5 int32
	var iE, iF, iG, fL, fM, iH, iI, fN, fO int64
	var fP, cp, iJ, iK, iL, iM, iN float64
	_, _, _, _ = fW, g4, hC, iD
	fQ = m.G0
	b = fQ - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cq = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fR
	iE = *(*int64)(unsafe.Add(a, uint32(cq)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iE
	if l3 == 0 {
		goto Q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a6 < 0 {
		goto j
	}
	if a6 == 0 {
		goto Q
	}
	cr = l1 + l2<<2
	switch l2 {
	case 0:
		goto aB
	case 1:
		goto R
	case 2:
		goto aC
	default:
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7 + 15674
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7 + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7 + 24961
	fU = m.G10
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, a7+94797, b+32)
	a = m.M
k:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bD == 0 {
		goto w
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fI {
		goto w
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fJ
	if fJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
w:
	fK = m.G1
	Fn8063(m, fK+15656, 1787, fK+1558)
	a = m.M
	a4 = 0
	a5 = b
l:
	m.G0 = a5 + 112
	return a4
j:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bC == 0 {
		goto k
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fG {
		goto k
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fH
	if fH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bB + 15674
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bB + 24961
	iB = m.G10
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, bB+94797, b+64)
	a = m.M
	goto j
aE:
	a3 = ag + 2
	goto e
aF:
	a3 = ag + 3
	goto e
m:
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cB {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cB + 1
aG:
	f4 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[115])))
	cC = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cC {
		a8 = bL
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cC + 1
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[115])))
	a8 = f6
aH:
	f7 = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[116])))
	cD = *(*int32)(unsafe.Add(a, uint32(bM)))
	if cD <= 1073741823 {
		goto aI
	}
	a9 = bM
	ba = a8
aJ:
	cF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if cF <= 1073741823 {
		goto aK
	}
	ay = a9
	bN = ba
aL:
	cH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cH <= 1073741823 {
		goto aM
	}
	bb = ay
	bc = ay
S:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gf = m.G30
	if cJ == gf {
		goto aN
	}
	gg = m.G31
	if cJ != gg {
		goto aO
	}
aN:
	cK = 0
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cL {
		be = cK
		bO = cK
		x = j
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cL + 1
	cM = 0
	be = cM
	bO = cM
	x = j
T:
	cQ = 0
	o = bb
	p = cQ
	q = cQ
	P = a8
	Q = a9
	r = bN
	s = bc
	t = bO
	e = o
	h = p
	i = q
	d = P
	c = Q
	f = r
	g = s
	v = t
b:
	if be != 0 {
		goto aP
	}
	gi = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gj = m.G30
	cR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if gi != gj {
		goto aQ
	}
	if cR <= v {
		goto n
	}
	gk = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(gk+v<<2)))
	cS = *(*int32)(unsafe.Add(a, uint32(bP)))
	if cS < 1073741824 {
		bR = bP
		cU = cS
		goto U
	}
	bS = bP
V:
	l = bS
	K = v + 1
aR:
	if h == 0 {
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ee {
		goto x
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ef
	if ef != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	eg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eg {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eg + 1
aS:
	if i == 0 {
		goto y
	}
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eh {
		goto y
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ei
	if ei != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	ej = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hH = m.G34
	hI = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[117])))
	if ej != hH {
		goto aT
	}
	cd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cd&1 == 0 {
		goto aU
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ek {
		J = ak
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = ek + 1
	J = ak
W:
	ep = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ep {
		goto X
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eq
	if eq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	hS = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[118])))
	if l == er {
		goto Y
	}
	hT = m.G5
	if l == hT {
		goto o
	}
	hU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hV = m.G20
	if hU != hV {
		goto aV
	}
	hW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hW != 1 {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ce = aF & 32
	es = int32(uint32(aF)>>2) & 7
	if es == 1 {
		goto aW
	}
	if es != 2 {
		goto aX
	}
	if ce == 0 {
		goto aY
	}
	if aF&64 != 0 {
		goto aZ
	}
	et = 28
a0:
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(l+et))))
	aG = hX
p:
	if aG != 48 {
		goto o
	}
Y:
	ez = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h6 = m.G34
	h7 = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[117])))
	if ez != h6 {
		goto a1
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cf&1 == 0 {
		goto a2
	}
	eA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eA {
		n = am
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = eA + 1
	n = am
Z:
	eF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eF {
		goto aa
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eG
	if eG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	ii = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[115])))
	if f == eH {
		goto ab
	}
	eI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ij = m.G34
	if eI != ij {
		goto a3
	}
	ik = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ik&-6 != 10 {
		goto a4
	}
	il = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cg = base.B2i32(il == 1)
ac:
	if cg != 0 {
		goto ab
	}
a4:
	u = f
z:
	io = m.G5
	if c == io {
		goto ad
	}
	ip = m.G5
	if n == ip {
		goto ad
	}
	if n == c {
		o = n
		p = l
		q = g
		r = u
		s = J
		t = K
		e = o
		h = p
		i = q
		f = r
		g = s
		v = t
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aH != ch {
		goto a5
	}
	aI = int32(uint32(aH) >> 3)
a6:
	if aI == 0 {
		o = n
		p = l
		q = g
		r = u
		s = J
		t = K
		e = o
		h = p
		i = q
		f = r
		g = s
		v = t
		goto b
	}
	if aI == 1 {
		goto a7
	}
	eT = aI << 2
	eU = 8
	cj = n + eT + eU
	ck = aI
	cl = c + eT + eU
a8:
	iq = *(*int32)(unsafe.Add(a, uint32(cj)))
	ir = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = iq - ir
	if uint32(ck) < 2 {
		aJ = cm
		goto ae
	}
	eV = -4
	if cm == 0 {
		cj = cj + eV
		ck = ck + -1
		cl = cl + eV
		goto a8
	}
	aJ = cm
ae:
	if aJ == 0 {
		o = n
		p = l
		q = g
		r = u
		s = J
		t = K
		e = o
		h = p
		i = q
		f = r
		g = s
		v = t
		goto b
	}
	if aH&2 != 0 {
		goto a9
	}
	eY = aJ
ba:
	bh = eY
A:
	eZ = base.B2i32(0 < bh)
bb:
	if eZ == 0 {
		o = n
		p = l
		q = g
		r = u
		s = J
		t = K
		e = o
		h = p
		i = q
		f = r
		g = s
		v = t
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = e0 + 1
bc:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e1 {
		goto af
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e2
	if e2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	e3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e3 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e3 + 1
bd:
	e4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e4 {
		o = n
		p = l
		q = g
		P = u
		Q = n
		r = u
		s = J
		t = K
		e = o
		h = p
		i = q
		d = P
		c = Q
		f = r
		g = s
		v = t
		goto b
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e5
	if e5 != 0 {
		o = n
		p = l
		q = g
		P = u
		Q = n
		r = u
		s = J
		t = K
		e = o
		h = p
		i = q
		d = P
		c = Q
		f = r
		g = s
		v = t
		goto b
	}
	fc = n
	fd = d
	fe = n
	ff = u
	fg = u
be:
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
	o = fc
	p = l
	q = g
	P = fg
	Q = fe
	r = ff
	s = J
	t = K
	e = o
	h = p
	i = q
	d = P
	c = Q
	f = r
	g = s
	v = t
	goto b
ag:
	cw = (2 - l2) & 3
	if cw == 0 {
		bK = l2
		goto bf
	}
	bI = l2
	bJ = b + 104 + l2<<2
	cx = cw
bg:
	fZ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if fZ == 0 {
		a3 = bI
		goto e
	}
	cy = bI + 1
	cz = cx + -1
	if cz != 0 {
		bI = cy
		bJ = bJ + 4
		cx = cz
		goto bg
	}
	bK = cy
bf:
	if uint32(l2+1) < 3 {
		goto m
	}
	ag = bK
	ah = b + 104 + bK<<2
bh:
	f0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if f0 == 0 {
		a3 = ag
		goto e
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if f1 != 0 {
		goto bi
	}
	a3 = ag + 1
	goto e
aB:
	fX = m.G1
	fY = Fn8248(m, l3, cr, b+88, b+104, l2, a6, fX+15674)
	a = m.M
	if fY < 0 {
		goto j
	}
	goto ag
Q:
	if l2 != 2 {
		goto aD
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cu {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cu + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cv {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cv + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bH
	goto m
R:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	ct = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ct {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ct + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bF
	fS = m.G1
	fT = Fn8248(m, l3, cr, b+88, b+104, l2, a6, fS+15674)
	a = m.M
	if fT < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto ag
aC:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cs {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cs + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE
	goto R
bi:
	f2 = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if f2 == 0 {
		goto aE
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if f3 == 0 {
		goto aF
	}
	cA = ag + 4
	if cA != 2 {
		ag = cA
		ah = ah + 16
		goto bh
	}
	goto m
aI:
	*(*int32)(unsafe.Add(a, uint32(bM))) = cD + 1
	cE = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[115])))
	f9 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[116])))
	a9 = f9
	ba = f8
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cF + 1
	cG = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[116])))
	gb = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[115])))
	ay = ga
	bN = gb
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(ay))) = cH + 1
	gc = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[116])))
	cI = *(*int32)(unsafe.Add(a, uint32(az)))
	if !(cI <= 1073741823) {
		bb = az
		bc = az
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cI + 1
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[116])))
	bb = az
	bc = ge
	goto S
ah:
	if a2 == 0 {
		goto B
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fm {
		goto B
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fn
	if fn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	if a0 == 0 {
		goto C
	}
	fo = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fo {
		goto C
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fp
	if fp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
C:
	if aX == 0 {
		goto D
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fq {
		goto D
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fr
	if fr != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
D:
	if aV == 0 {
		goto E
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fs {
		goto E
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ft
	if ft != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
E:
	if aZ == 0 {
		goto F
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fu {
		goto F
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fv
	if fv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
F:
	if aY == 0 {
		goto G
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fw {
		goto G
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fx
	if fx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
G:
	if a1 == 0 {
		goto H
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fy {
		goto H
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fz
	if fz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
H:
	fA = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fA {
		goto ai
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fB
	if fB != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ai:
	bz = *(*int32)(unsafe.Add(a, uint32(af)+104))
	if bz == 0 {
		goto I
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fC {
		goto I
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fD
	if fD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
I:
	bA = *(*int32)(unsafe.Add(a, uint32(af)+108))
	if bA == 0 {
		a4 = aW
		a5 = af
		goto l
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fE {
		a4 = aW
		a5 = af
		goto l
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fF
	if fF != 0 {
		a4 = aW
		a5 = af
		goto l
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	a4 = aW
	a5 = af
	goto l
a:
	fl = m.G1
	Fn8063(m, fl+15656, F, fl+1558)
	a = m.M
	aV = y
	aW = 0
	af = z
	aX = A
	aY = B
	aZ = C
	by = D
	a0 = E
	a1 = G
	a2 = H
	goto ah
f:
	fj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fj {
		y = U
		z = V
		A = W
		B = X
		C = Y
		D = Z
		E = aa
		F = ac
		G = ad
		H = ae
		goto a
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fk
	if fk != 0 {
		y = U
		z = V
		A = W
		B = X
		C = Y
		D = Z
		E = aa
		F = ac
		G = ad
		H = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	y = U
	z = V
	A = W
	B = X
	C = Y
	D = Z
	E = aa
	F = ac
	G = ad
	H = ae
	goto a
q:
	if aR == 0 {
		y = aK
		z = aL
		A = aM
		B = aN
		C = aO
		D = aP
		E = aQ
		F = aS
		G = aT
		H = aU
		goto a
	}
	U = aK
	V = aL
	W = aM
	X = aN
	Y = aO
	Z = aP
	aa = aQ
	ab = aR
	ac = aS
	ad = aT
	ae = aU
	goto f
r:
	fh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fh {
		aK = ao
		aL = b
		aM = aq
		aN = ar
		aO = as
		aP = j
		aQ = at
		aR = au
		aS = av
		aT = aw
		aU = ax
		goto q
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fi
	if fi != 0 {
		aK = ao
		aL = b
		aM = aq
		aN = ar
		aO = as
		aP = j
		aQ = at
		aR = au
		aS = av
		aT = aw
		aU = ax
		goto q
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	aK = ao
	aL = b
	aM = aq
	aN = ar
	aO = as
	aP = j
	aQ = at
	aR = au
	aS = av
	aT = aw
	aU = ax
	goto q
J:
	if bp == 0 {
		aK = bo
		aL = b
		aM = bq
		aN = br
		aO = bs
		aP = j
		aQ = bt
		aR = bu
		aS = bv
		aT = bw
		aU = bx
		goto q
	}
	ao = bo
	ap = bp
	aq = bq
	ar = br
	as = bs
	at = bt
	au = bu
	av = bv
	aw = bw
	ax = bx
	goto r
aO:
	bd = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if bd != 0 {
		goto bn
	}
	cO = 0
bo:
	cP = 0
	bo = bb
	bp = bc
	bq = bN
	br = cP
	bs = cP
	bt = a9
	bu = cO
	bv = 1808
	bw = 0
	bx = a8
	goto J
bn:
	gh = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(gh)+112))
	if cN != 0 {
		be = cN
		bO = -1
		x = bd
		goto T
	}
	cO = bd
	goto bo
n:
	cX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cX {
		goto aj
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cY
	if cY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aj:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cZ {
		goto ak
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c0
	if c0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ak:
	gp = m.G5
	gq = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[117])))
	if c == gp {
		goto al
	}
	gr = m.G5
	if ai == gr {
		goto al
	}
	bT = 0
	if c == ai {
		O = j
		aj = bT
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aA != bU {
		goto bp
	}
	aB = int32(uint32(aA) >> 3)
bq:
	if aB == 0 {
		O = j
		aj = bT
		goto g
	}
	if aB == 1 {
		goto br
	}
	c6 = aB<<2 + 8
	bW = c + c6
	bX = aB
	bY = ai + c6
bs:
	gs = *(*int32)(unsafe.Add(a, uint32(bW)))
	gt = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = gs - gt
	if uint32(bX) < 2 {
		aC = bZ
		goto am
	}
	c7 = -4
	if bZ == 0 {
		bW = bW + c7
		bX = bX + -1
		bY = bY + c7
		goto bs
	}
	aC = bZ
am:
	if aC == 0 {
		O = j
		aj = bT
		goto g
	}
	if aA&2 != 0 {
		goto bt
	}
	da = aC
bu:
	bf = da
K:
	db = base.B2i32(0 < bf)
bv:
	if db != 0 {
		goto bw
	}
	O = j
	aj = 0
g:
	ed = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ed {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ed + 1
bx:
	aV = e
	aW = O
	af = b
	aX = f
	aY = h
	aZ = i
	by = O
	a0 = c
	a1 = aj
	a2 = d
	goto ah
aP:
	cV = m.T0[be].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if cV != 0 {
		l = cV
		K = v
		goto aR
	}
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto n
	}
	gl = m.G25
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = Fn8086(m, cW, gm)
	a = m.M
	if gn != 0 {
		goto by
	}
	bo = e
	bp = g
	bq = f
	br = h
	bs = i
	bt = c
	bu = x
	bv = 1808
	bw = 0
	bx = d
	goto J
U:
	*(*int32)(unsafe.Add(a, uint32(bR))) = cU + 1
	bS = bR
	goto V
aQ:
	if cR <= v {
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(x+16+v<<2)))
	cT = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cT {
		bS = bQ
		goto V
	}
	bR = bQ
	cU = cT
	goto U
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
L:
	y = e
	z = b
	A = f
	B = h
	C = i
	D = j
	E = c
	F = 1823
	G = 0
	H = d
	goto a
br:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aC = gv - gw
	goto am
al:
	c8 = 0
	gu = m.Env.PyObject_RichCompare(m, c, ai, int32(4))
	a = m.M
	c9 = Fn8277(m, gu)
	a = m.M
	if c8 <= c9 {
		db = c9
		goto bv
	}
	y = e
	z = b
	A = f
	B = h
	C = i
	D = j
	E = c
	F = 1822
	G = c8
	H = d
	goto a
bp:
	c1 = 3
	bV = aA & c1
	c2 = bU & c1
	if !(uint32(bV) <= uint32(c2)) {
		bf = -1
		goto K
	}
	if !(uint32(c2) <= uint32(bV)) {
		bf = 1
		goto K
	}
	c3 = 3
	c4 = int32(uint32(aA) >> (uint(c3) % 32))
	c5 = (c4 - int32(uint32(bU)>>(uint(c3)%32))) * (1 - bV)
	if c5 != 0 {
		bf = c5
		goto K
	}
	aB = c4
	goto bq
bt:
	da = 0 - aC
	goto bu
bw:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gx = m.G33
	if dc != gx {
		goto bz
	}
	gy = m.G5
	if c == gy {
		goto bA
	}
	dd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(dd) {
		goto bB
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	de = gz * (1 - dd&3)
	if de != 0 {
		goto bC
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)))
	if df < 1073741824 {
		b0 = df
		goto M
	}
	k = d
s:
	dB = 1826
	dC = m.Env.PyObject_Size(m, j)
	a = m.M
	if dC == -1 {
		y = e
		z = b
		A = f
		B = h
		C = i
		D = j
		E = c
		F = dB
		G = k
		H = d
		goto a
	}
	I = m.Env.PyLong_FromSsize_t(m, dC)
	a = m.M
	if I == 0 {
		y = e
		z = b
		A = f
		B = h
		C = i
		D = j
		E = c
		F = dB
		G = k
		H = d
		goto a
	}
	g6 = m.G5
	if I != g6 {
		goto bD
	}
	g7 = m.G5
	if k != g7 {
		goto an
	}
	R = 1
d:
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dM {
		goto ao
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dN
	if dN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	if R == 0 {
		w = j
		goto ap
	}
	S = m.Env.PyList_New(m, int32(1))
	a = m.M
	if S != 0 {
		goto bE
	}
	y = e
	z = b
	A = f
	B = h
	C = i
	D = j
	E = c
	F = 1827
	G = k
	H = d
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(d))) = b0 + 1
	k = d
	goto s
c:
	if L == 0 {
		goto L
	}
	k = L
	goto s
bz:
	gK = m.G34
	if dc != gK {
		goto bF
	}
	gL = m.G5
	if c == gL {
		goto N
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(dn) {
		goto bG
	}
	gM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	do = gM * (1 - dn&3)
	if do != 0 {
		goto bH
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dp {
		L = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dp + 1
	L = c
	goto c
bA:
	gC = m.G5
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gD)+48))
	if dg == 0 {
		goto t
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	if dh == 0 {
		goto t
	}
	gE = m.G38
	gF = m.G5
	di = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, d, gF)
	a = m.M
	if gE != di {
		L = di
		goto c
	}
	gG = m.G38
	dj = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < dj {
		goto t
	}
	gH = m.G38
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = dk
	if dk != 0 {
		goto t
	}
	gI = m.G38
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
t:
	gJ = m.G1
	dl = 0
	dm = m.G5
	Fn8287(m, d, dm, gJ+94711, dl)
	a = m.M
	y = e
	z = b
	A = f
	B = h
	C = i
	D = j
	E = dm
	F = 1823
	G = dl
	H = d
	goto a
O:
	iJ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	gB = m.Env.PyFloat_FromDouble(m, base.F64_add(cp, iJ))
	a = m.M
	L = gB
	goto c
bC:
	cp = base.F64_convert_i32_s(de)
	goto O
bB:
	fP = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(fP, float64(-1)) != 0 {
		cp = fP
		goto O
	}
	gA = m.Env.PyErr_Occurred(m)
	a = m.M
	if gA == 0 {
		cp = float64(-1)
		goto O
	}
	goto L
bF:
	g5 = m.Env.PyNumber_Add(m, d, c)
	a = m.M
	L = g5
	goto c
N:
	gS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(gS)+48))
	if dw == 0 {
		goto u
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if dx == 0 {
		goto u
	}
	gT = m.G38
	dy = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	if gT != dy {
		L = dy
		goto c
	}
	gU = m.G38
	dz = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < dz {
		goto u
	}
	gV = m.G38
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = dA
	if dA != 0 {
		goto u
	}
	gW = m.G38
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 43
	gX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gY
	g1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 88
	g2 = m.G10
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, g1+95158, b+16)
	a = m.M
	goto L
aq:
	gQ = m.G34
	du = *(*int32)(unsafe.Add(a, uint32(gQ)+48))
	if du == 0 {
		goto N
	}
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if dv == 0 {
		goto N
	}
	gR = m.T0[dv].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	L = gR
	goto c
bG:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if gP&1 == 0 {
		goto aq
	}
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if dt < 1073741824 {
		b0 = dt
		goto M
	}
	k = d
	goto s
bH:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(dq) {
		goto aq
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dr = gN * (1 - dq&3)
	if dr != 0 {
		goto bI
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= ds {
		k = d
		goto s
	}
	b0 = ds
	goto M
bI:
	gO = m.Env.PyLong_FromSsize_t(m, dr+do)
	a = m.M
	L = gO
	goto c
P:
	R = base.B2i32(b7 == 0)
	goto d
bJ:
	hf = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(I)+12))
	b7 = hf - hg
	goto P
ar:
	dL = 0
	if dL <= b6 {
		R = b6
		goto d
	}
	bo = e
	bp = I
	bq = f
	br = h
	bs = i
	bt = c
	bu = dL
	bv = 1826
	bw = k
	bx = d
	goto J
an:
	hd = m.Env.PyObject_RichCompare(m, k, I, int32(2))
	a = m.M
	he = Fn8277(m, hd)
	a = m.M
	b6 = he
	goto ar
bD:
	if k == I {
		R = 1
		goto d
	}
	dD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g8 = m.G33
	if dD == g8 {
		g9 = Fn8309(m, k, I)
		a = m.M
		b6 = g9
		goto ar
	}
	ha = m.G34
	if dD != ha {
		goto an
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if bg != b1 {
		goto bK
	}
	aD = int32(uint32(bg) >> 3)
bL:
	if aD == 0 {
		R = 1
		goto d
	}
	if aD == 1 {
		goto bJ
	}
	dJ = aD<<2 + 8
	b2 = aD
	b3 = k + dJ
	b4 = I + dJ
bM:
	hb = *(*int32)(unsafe.Add(a, uint32(b3)))
	hc = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = hb - hc
	if uint32(b2) < 2 {
		b7 = b5
		goto P
	}
	dK = -4
	if b5 == 0 {
		b2 = b2 + -1
		b3 = b3 + dK
		b4 = b4 + dK
		goto bM
	}
	b7 = b5
	goto P
bK:
	dE = 3
	dF = bg & dE
	if dF != b1&dE {
		R = 0
		goto d
	}
	dG = 0
	dH = 3
	dI = int32(uint32(bg) >> (uint(dH) % 32))
	if base.B2i32(dI-int32(uint32(b1)>>(uint(dH)%32)) != dG)&base.B2i32(dF != 1) != 0 {
		R = dG
		goto d
	}
	aD = dI
	goto bL
ap:
	N = m.Env.PyList_New(m, int32(1))
	a = m.M
	if N != 0 {
		goto bN
	}
	y = e
	z = b
	A = f
	B = h
	C = i
	D = w
	E = c
	F = 1828
	G = k
	H = d
	goto a
bE:
	hh = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[119])))
	dO = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dO {
		dP = b8
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dO + 1
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[119])))
	dP = hj
bO:
	hk = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(hk))) = dP
	dQ = m.Env.PyNumber_InPlaceAdd(m, j, S)
	a = m.M
	if dQ == 0 {
		ao = e
		ap = S
		aq = f
		ar = h
		as = i
		at = c
		au = 0
		av = 1827
		aw = k
		ax = d
		goto r
	}
	dR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dR {
		goto as
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dS
	if dS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
as:
	dT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dT {
		goto at
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dU
	if dU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
at:
	w = dQ
	goto ap
bN:
	hl = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[119])))
	dV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dV {
		dW = b9
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dV + 1
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[119])))
	dW = hn
bP:
	ho = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(ho))) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(dX)+56))
	if ca == 0 {
		goto au
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	if hp == 0 {
		goto au
	}
	dY = 1828
	hq = m.G5
	aE = m.Env.PySlice_New(m, d, k, hq)
	a = m.M
	if aE == 0 {
		U = e
		V = b
		W = f
		X = h
		Y = i
		Z = w
		aa = c
		ab = N
		ac = dY
		ad = k
		ae = d
		goto f
	}
	hr = *(*int32)(unsafe.Add(a, uint32(ca)+8))
	hs = m.T0[hr].(func(*base.Module, int32, int32, int32) int32)(m, w, aE, N)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dZ {
		goto av
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d0
	if d0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
av:
	if hs < 0 {
		U = e
		V = b
		W = f
		X = h
		Y = i
		Z = w
		aa = c
		ab = N
		ac = dY
		ad = k
		ae = d
		goto f
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d1 {
		goto aw
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d2
	if d2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aw:
	ht = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[116])))
	if d == d3 {
		goto bQ
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hu = m.G34
	if d4 != hu {
		goto bR
	}
	hv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cb = hv & 1
ax:
	if cb == 0 {
		O = w
		aj = k
		goto g
	}
bQ:
	T = m.Env.PyList_New(m, int32(1))
	a = m.M
	if T != 0 {
		goto bS
	}
	y = e
	z = b
	A = f
	B = h
	C = i
	D = w
	E = c
	F = 1831
	G = k
	H = d
	goto a
au:
	hy = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hy
	hz = m.G1
	hA = m.G10
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, hz+9506, b)
	a = m.M
	U = e
	V = b
	W = f
	X = h
	Y = i
	Z = w
	aa = c
	ab = N
	ac = 1828
	ad = k
	ae = d
	goto f
bR:
	hw = m.G33
	if d4 == hw {
		iK = *(*float64)(unsafe.Add(a, uint32(d)+8))
		cb = base.F64_eq(iK, float64(0))
		goto ax
	}
	hx = m.Env.PyObject_RichCompare(m, d, d3, int32(2))
	a = m.M
	d5 = Fn8277(m, hx)
	a = m.M
	if 0 <= d5 {
		cb = d5
		goto ax
	}
	y = e
	z = b
	A = f
	B = h
	C = i
	D = w
	E = c
	F = 1830
	G = k
	H = d
	goto a
bS:
	hD = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[119])))
	d6 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < d6 {
		d7 = cc
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = d6 + 1
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[119])))
	d7 = hF
bT:
	hG = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(hG))) = d7
	d8 = m.Env.PyNumber_Add(m, T, w)
	a = m.M
	if d8 == 0 {
		U = e
		V = b
		W = f
		X = h
		Y = i
		Z = w
		aa = c
		ab = T
		ac = 1831
		ad = k
		ae = d
		goto f
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d9 {
		goto ay
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ea
	if ea != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ay:
	eb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eb {
		goto az
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ec
	if ec != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
az:
	O = d8
	aj = k
	goto g
h:
	if al != 0 {
		J = al
		goto W
	}
	ao = e
	ap = g
	aq = f
	ar = l
	as = g
	at = c
	au = x
	av = 1808
	aw = 0
	ax = d
	goto r
bU:
	en = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if el != 0 {
		goto bV
	}
	eo = en
bW:
	hR = m.Env.PyLong_FromLong(m, eo+1)
	a = m.M
	al = hR
	goto h
aT:
	hO = m.G33
	if ej != hO {
		goto bX
	}
	iL = *(*float64)(unsafe.Add(a, uint32(g)+8))
	hP = m.Env.PyFloat_FromDouble(m, base.F64_add(iL, float64(1)))
	a = m.M
	al = hP
	goto h
aU:
	el = cd & 2
	em = int32(uint32(cd) >> 3)
	if em == 1 {
		goto bU
	}
	if em != 2 {
		goto bY
	}
	iF = int64(*(*uint32)(unsafe.Add(a, uint32(g)+16)))
	iG = int64(*(*uint32)(unsafe.Add(a, uint32(g)+12)))
	fL = iF<<30 | iG
	if el != 0 {
		goto bZ
	}
	fM = fL
b0:
	hJ = m.Env.PyLong_FromLongLong(m, fM+1)
	a = m.M
	al = hJ
	goto h
bY:
	hK = m.G34
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+48))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, g, ak)
	a = m.M
	al = hN
	goto h
bZ:
	fM = 0 - fL
	goto b0
bX:
	hQ = m.Env.PyNumber_Add(m, g, ak)
	a = m.M
	al = hQ
	goto h
bV:
	eo = 0 - en
	goto bW
o:
	iv = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[116])))
	e6 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < e6 {
		bm = cn
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = e6 + 1
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[116])))
	bm = ix
b1:
	e7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e7 {
		goto aA
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e8
	if e8 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aA:
	iy = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[115])))
	e9 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < e9 {
		bn = co
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = e9 + 1
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[115])))
	bn = iA
b2:
	fa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fa {
		o = bm
		p = l
		q = g
		r = bn
		s = J
		t = K
		e = o
		h = p
		i = q
		f = r
		g = s
		v = t
		goto b
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fb
	if fb != 0 {
		o = bm
		p = l
		q = g
		r = bn
		s = J
		t = K
		e = o
		h = p
		i = q
		f = r
		g = s
		v = t
		goto b
	}
	fc = bm
	fd = f
	fe = c
	ff = bn
	fg = d
	goto be
v:
	ao = bi
	ap = J
	aq = bj
	ar = l
	as = g
	at = c
	au = x
	av = bk
	aw = bl
	ax = d
	goto r
aV:
	ex = 0
	h5 = m.Env.PyObject_RichCompare(m, l, er, int32(2))
	a = m.M
	ey = Fn8277(m, h5)
	a = m.M
	if ex <= ey {
		goto b3
	}
	bi = e
	bj = f
	bk = 1809
	bl = ex
	goto v
aX:
	if ce == 0 {
		goto b4
	}
	if aF&64 != 0 {
		goto b5
	}
	ev = 28
b6:
	ew = l + ev
b7:
	h4 = *(*int32)(unsafe.Add(a, uint32(ew)))
	aG = h4
	goto p
aY:
	h1 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(h1))))
	aG = h2
	goto p
aW:
	if ce == 0 {
		goto b8
	}
	if aF&64 != 0 {
		goto b9
	}
	eu = 28
ca:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(l+eu))))
	aG = hY
	goto p
aZ:
	et = 20
	goto a0
b8:
	hZ = *(*int32)(unsafe.Add(a, uint32(l)+28))
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(hZ))))
	aG = h0
	goto p
b9:
	eu = 20
	goto ca
b4:
	h3 = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ew = h3
	goto b7
b5:
	ev = 20
	goto b6
b3:
	if ey == 0 {
		goto o
	}
	goto Y
i:
	if an != 0 {
		n = an
		goto Z
	}
	bi = e
	bj = f
	bk = 1810
	bl = 0
	goto v
cb:
	eD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if eB != 0 {
		goto cc
	}
	eE = eD
cd:
	ih = m.Env.PyLong_FromLong(m, eE+1)
	a = m.M
	an = ih
	goto i
a1:
	id = m.G33
	if ez != id {
		goto ce
	}
	iM = *(*float64)(unsafe.Add(a, uint32(e)+8))
	ie = m.Env.PyFloat_FromDouble(m, base.F64_add(iM, float64(1)))
	a = m.M
	an = ie
	goto i
a2:
	eB = cf & 2
	eC = int32(uint32(cf) >> 3)
	if eC == 1 {
		goto cb
	}
	if eC != 2 {
		goto cf
	}
	iH = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	iI = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	fN = iH<<30 | iI
	if eB != 0 {
		goto cg
	}
	fO = fN
ch:
	h8 = m.Env.PyLong_FromLongLong(m, fO+1)
	a = m.M
	an = h8
	goto i
cf:
	h9 = m.G34
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+48))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.T0[ib].(func(*base.Module, int32, int32) int32)(m, e, am)
	a = m.M
	an = ic
	goto i
cg:
	fO = 0 - fN
	goto ch
ce:
	ig = m.Env.PyNumber_InPlaceAdd(m, e, am)
	a = m.M
	an = ig
	goto i
cc:
	eE = 0 - eD
	goto cd
ab:
	eL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eL {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eL + 1
ci:
	eM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eM {
		u = g
		goto z
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eN
	if eN != 0 {
		u = g
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	u = g
	goto z
a3:
	im = m.G33
	if eI == im {
		iN = *(*float64)(unsafe.Add(a, uint32(f)+8))
		cg = base.F64_eq(iN, float64(-1))
		goto ac
	}
	eJ = 0
	in = m.Env.PyObject_RichCompare(m, f, eH, int32(2))
	a = m.M
	eK = Fn8277(m, in)
	a = m.M
	if eJ <= eK {
		cg = eK
		goto ac
	}
	bi = n
	bj = f
	bk = 1811
	bl = eJ
	goto v
a7:
	it = *(*int32)(unsafe.Add(a, uint32(n)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = it - iu
	goto ae
ad:
	eW = 0
	is = m.Env.PyObject_RichCompare(m, n, c, int32(4))
	a = m.M
	eX = Fn8277(m, is)
	a = m.M
	if eW <= eX {
		eZ = eX
		goto bb
	}
	bi = n
	bj = u
	bk = 1814
	bl = eW
	goto v
a5:
	eO = 3
	ci = aH & eO
	eP = ch & eO
	if !(uint32(ci) <= uint32(eP)) {
		bh = -1
		goto A
	}
	if !(uint32(eP) <= uint32(ci)) {
		bh = 1
		goto A
	}
	eQ = 3
	eR = int32(uint32(aH) >> (uint(eQ) % 32))
	eS = (eR - int32(uint32(ch)>>(uint(eQ)%32))) * (1 - ci)
	if eS != 0 {
		bh = eS
		goto A
	}
	aI = eR
	goto a6
a9:
	eY = 0 - aJ
	goto ba
}
func Fn8752(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, p, q, aq, r, s, c, t, u, ar, v, w, d, x, y, as int32
	var z, A, e, B, C, at, D, E, f, F, G, au, H, I, g, J int32
	var K, av, L, N, h, O, P, aw, Q, R, i, S, T, ax, U, V int32
	var j, W, X, ay, Y, Z, k, aa, ab, az, ac, ad, l, ae, af, aA int32
	var ag, ah, n, ai, aj, aB, ak, al, o, am, an, aC, ao, ap int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q {
	} else {
		aq = m.G5
		*(*int32)(unsafe.Add(a, uint32(aq))) = q + 1
	}
	if b == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = s
			if s != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < u {
	} else {
		ar = m.G5
		*(*int32)(unsafe.Add(a, uint32(ar))) = u + 1
	}
	if c == 0 {
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = w
			if w != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
	} else {
		as = m.G5
		*(*int32)(unsafe.Add(a, uint32(as))) = y + 1
	}
	if d == 0 {
	} else {
		z = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = A
			if A != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < C {
	} else {
		at = m.G5
		*(*int32)(unsafe.Add(a, uint32(at))) = C + 1
	}
	if e == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = E
			if E != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = F
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
	} else {
		au = m.G5
		*(*int32)(unsafe.Add(a, uint32(au))) = G + 1
	}
	if f == 0 {
	} else {
		H = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < H {
		} else {
			I = H + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = I
			if I != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = J
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
	} else {
		av = m.G5
		*(*int32)(unsafe.Add(a, uint32(av))) = K + 1
	}
	if g == 0 {
	} else {
		L = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < L {
		} else {
			N = L + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = N
			if N != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = O
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
	} else {
		aw = m.G5
		*(*int32)(unsafe.Add(a, uint32(aw))) = P + 1
	}
	if h == 0 {
	} else {
		Q = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < Q {
		} else {
			R = Q + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = R
			if R != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = S
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
	} else {
		ax = m.G5
		*(*int32)(unsafe.Add(a, uint32(ax))) = T + 1
	}
	if i == 0 {
	} else {
		U = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < U {
		} else {
			V = U + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = V
			if V != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = W
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
	} else {
		ay = m.G5
		*(*int32)(unsafe.Add(a, uint32(ay))) = X + 1
	}
	if j == 0 {
	} else {
		Y = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < Y {
		} else {
			Z = Y + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = Z
			if Z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
	} else {
		az = m.G5
		*(*int32)(unsafe.Add(a, uint32(az))) = ab + 1
	}
	if k == 0 {
	} else {
		ac = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < ac {
		} else {
			ad = ac + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = ad
			if ad != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < af {
	} else {
		aA = m.G5
		*(*int32)(unsafe.Add(a, uint32(aA))) = af + 1
	}
	if l == 0 {
	} else {
		ag = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < ag {
		} else {
			ah = ag + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = ah
			if ah != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
	} else {
		aB = m.G5
		*(*int32)(unsafe.Add(a, uint32(aB))) = aj + 1
	}
	if n == 0 {
	} else {
		ak = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < ak {
		} else {
			al = ak + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = al
			if al != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = am
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
	} else {
		aC = m.G5
		*(*int32)(unsafe.Add(a, uint32(aC))) = an + 1
	}
	if o == 0 {
	} else {
		ao = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < ao {
		} else {
			ap = ao + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = ap
			if ap != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, o)
				a = m.M
			}
		}
	}
	return 0
}
func Fn11211(m *base.Module, l0 int32) int32 {
	a := m.M
	var eD, c, eE, bs, eF, eG, eH, bt, bu, aB, aU, bv, bw, bx, by, bz int32
	var bA, aV, eI, eJ, eK, eL, aW, bB, aX, bC, eM, bD, aY, eN, bE, eO int32
	var bF, bG, bH, bI, bJ, bK, bL, aZ, t, ad, bM, bN, a0, eP, eQ, Y int32
	var aC, I, eR, eS, bO, bP, eT, bQ, bR, a1, ae, eU, eV, a2, aD, a3 int32
	var a4, aE, aF, a5, aG, a6, a7, eW, bS, bT, aH, eX, aI, bU, bV, eY int32
	var bW, bX, eZ, aJ, bY, e0, bZ, e1, b0, e2, b1, b2, b3, a8, b4, e3 int32
	var e4, e5, b5, af, e6, b6, a9, e7, b7, e8, b8, e9, b9, ag, ca, cb int32
	var cc, cd, fa, fb, ce, fc, fd, fe, ff, ba, fg, fh, fi, fj, bb, fk int32
	var fl, cf, fm, fn, fo, fp, fq, fr, A, fs, ft, Z, cg, ch, fu, fv int32
	var fw, ci, cj, fx, fy, aa, ck, cl, fz, fA, fB, cm, cn, fC, fD, F int32
	var fE, co, fF, cp, fG, fH, J, cq, cr, cs, fI, fJ, ah, ab, ct, cu int32
	var cv, cw, bc, cx, fK, fL, fM, cy, cz, fN, fO, G, fP, cA, fQ, cB int32
	var fR, fS, K, cC, cD, k, cE, cF, cG, aK, l, cH, cI, cJ, u, cK int32
	var bd, cL, fT, fU, f, fV, fW, cM, cN, fX, fY, cO, cP, cQ, fZ, f0 int32
	var cR, f1, f2, cS, cT, cU, f3, f4, cV, f5, f6, cW, cX, cY, f7, f8 int32
	var cZ, f9, ga, L, gb, c0, gc, gd, ge, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, aL, gf, da, gg, gh, b, aM, s, db, dc, gi, gj, gk, be int32
	var dd, gl, gm, gn, ai, gp, gq, gr, gs, n, gt, gu, gv, de, df, dg int32
	var gw, gx, H, gy, dh, gz, di, gA, gB, bf, dj, dk, gC, gD, aj, gE int32
	var gF, gG, dl, gH, gI, dm, dn, do, dp, aN, B, bg, dq, gJ, gK, gL int32
	var ak, gM, gN, gO, gP, N, gQ, al, dr, gR, gS, O, ds, dt, gT, gU int32
	var gV, du, gW, gX, dv, dw, dx, dy, aO, C, bh, dz, gY, gZ, g0, am int32
	var g1, g2, g3, g4, P, g5, an, dA, g6, g7, Q, dB, dC, g8, g9, ha int32
	var dD, hb, hc, dE, dF, dG, dH, D, bi, dI, dJ, hd, he, hf, ao, hg int32
	var hh, hi, hj, R, hk, ap, dK, hl, hm, S, dL, dM, dN, hn, ho, hp int32
	var dO, hq, hr, dP, dQ, dR, dS, aP, E, bj, dT, hs, ht, hu, aq, hv int32
	var hw, hx, hy, T, hz, ar, dU, hA, hB, U, dV, dW, hC, hD, hE, dX int32
	var hF, hG, dY, dZ, d0, d1, d2, hH, hI, hJ, V, d3, hK, d4, d5, hL int32
	var hM, hN, d6, d7, d8, d9, ac, ea, eb, hO, hP, hQ, ec, ed, bk, ee int32
	var aQ, aR, aS, ef, w, v, x, y, z, eg, eh, o, p, q, r, ei int32
	var ej, as, at, au, bl, g, h, i, j, ek, el, av, aw, ax, ay, az int32
	var aA, em, en, W, X, eo, ep, eq, bm, bn, er, es, hR, hS, hT, bo int32
	var bp, et, eu, ev, ew, ex, d, e, hU, ey, hV, hW, bq, ez, aT, hX int32
	var eA, eB, hY, hZ, h0, h1, h2, h3, eC, br int32
	_, _, _, _, _, _, _, _ = eM, gb, gt, gQ, g5, hk, hz, hK
	eD = m.G0
	c = eD - 256
	m.G0 = c
	eE = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[120])))
	if bs == 0 {
		goto aa
	}
	if bs != l0 {
		goto ab
	}
	br = 0
r:
	m.G0 = c + 256
	return br
aa:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bt {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bt + 1
ac:
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[120]))) = l0
	aB = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[121]))) = aB
	aU = 0
	if aB != 0 {
		goto ad
	}
	d = aU
	e = 1
a:
	hU = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[120])))
	if ey == 0 {
		goto ae
	}
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[121])))
	if d^1|base.B2i32(hW == 0) != 0 {
		aT = ey
		goto af
	}
	bq = m.G1
	Fn11226(m, bq+13807, e, bq+1398)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[120])))
	if ez == 0 {
		goto e
	}
	aT = ez
af:
	hX = m.G1
	*(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[120]))) = 0
	eA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eA {
		goto e
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eB
	if eB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
e:
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[120])))
	if h3 != 0 {
		goto ag
	}
	eC = -1
ah:
	br = eC
	goto r
ab:
	eF = m.G1
	eG = m.G6
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	m.Env.PyErr_SetString(m, eH, eF+88253)
	a = m.M
	br = -1
	goto r
ad:
	bv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bv {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bv + 1
ai:
	bw = m.G1
	bx = m.Env.PyImport_AddModuleRef(m, bw+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[122]))) = bx
	if bx == 0 {
		d = aU
		e = 1
		goto a
	}
	by = m.G1
	bz = m.Env.PyImport_AddModuleRef(m, by+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[123]))) = bz
	if bz == 0 {
		d = aU
		e = 1
		goto a
	}
	bA = 0
	aV = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[120])))
	eJ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[122])))
	eK = m.Env.PyObject_SetAttrString(m, eI, aV+76223, eJ)
	a = m.M
	if !(bA <= eK) {
		d = bA
		e = 1
		goto a
	}
	eL = m.G7
	aW = *(*int32)(unsafe.Add(a, uint32(eL)))
	if aW&-65536 == 51314688 {
		goto aj
	}
	bB = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(aW) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(aW)>>(uint(bB)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	aX = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aX + 13812
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aX + 49329
	bC = c + 48
	eM = m.Env.PyOS_snprintf(m, bC, int32(200), aX+66380, c+bB)
	a = m.M
	bD = 1
	aY = 0
	eN = m.Env.PyErr_WarnEx(m, aY, bC, bD)
	a = m.M
	if eN < aY {
		d = aY
		e = bD
		goto a
	}
aj:
	bE = 0
	eO = m.G1
	bF = m.Env.PyTuple_New(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[124]))) = bF
	if bF == 0 {
		d = bE
		e = 1
		goto a
	}
	bG = 0
	bH = m.G1
	bI = m.Env.PyBytes_FromStringAndSize(m, bH+95378, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[125]))) = bI
	if bI == 0 {
		d = bG
		e = 1
		goto a
	}
	bJ = 0
	bK = m.G1
	bL = m.Env.PyUnicode_FromStringAndSize(m, bK+95378, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[126]))) = bL
	if bL == 0 {
		d = bJ
		e = 1
		goto a
	}
	aZ = 0
	t = m.Env.PyBytes_FromStringAndSize(m, aZ, int32(1089))
	a = m.M
	if t == aZ {
		d = aZ
		e = 1
		goto a
	}
	ad = t + 16
	bM = 0
	bN = bM
	a0 = bM
ak:
	eP = m.G1
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP+618176+a0))))
	Y = bN
	aC = eQ | 65280
	I = a0 + 1
al:
	if aC&1 == 0 {
		goto am
	}
	eR = m.G1
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR+618176+I))))
	*(*uint8)(unsafe.Add(a, uint32(ad+Y))) = uint8(eS)
	bO = 1
	aE = Y + bO
	aF = I + bO
an:
	if 1089 <= uint32(aE) {
		goto ao
	}
	if aC&512 == 0 {
		bN = aE
		a0 = aF
		goto ak
	}
	Y = aE
	aC = int32(uint32(aC) >> 1)
	I = aF
	goto al
ao:
	if aF != 754 {
		goto ap
	}
	a5 = 0
	aG = a5
	a6 = a5
	a7 = a5
aq:
	eW = m.G1
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(eW+617936+aG))))
	bT = 0
	aH = m.Env.PyUnicode_DecodeUTF8(m, ad+a6, bS, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aH
	if aH == bT {
		aI = aH
		goto s
	}
	if uint32(a7) < 11 {
		aI = aH
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aI = eX
s:
	if aI != 0 {
		goto ar
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto t
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	ex = 1
as:
	d = 0
	e = ex
	goto a
am:
	bP = I + 2
	eT = m.G1
	bQ = eT + 618176 + I
	bR = int32(*(*int8)(unsafe.Add(a, uint32(bQ))))
	a1 = bR & 255
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+1))))
	if bR <= -1 {
		goto at
	}
	a2 = bP
	aD = ae
	a3 = a1
u:
	a4 = aD + 3
	if a4 == 0 {
		goto au
	}
	base.MemoryCopy(m, ad+Y, ad+(Y-(a3+aD))+-3, a4)
au:
	aE = a4 + Y
	aF = a2
	goto an
at:
	if !(base.I32_extend8_s(ae) < 0) {
		a2 = bP
		aD = ae & 31
		a3 = ae<<2&384 + a1
		goto u
	}
	eU = m.G1
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(eU+618176+I+2))))
	a2 = I + 3
	aD = eV
	a3 = ae<<7&16256 + a1
	goto u
v:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = ev
	e = ew
	goto a
ap:
	hR = m.G1
	hS = m.G6
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	m.Env.PyErr_SetString(m, hT, hR+64509)
	a = m.M
	bo = 1
	bp = 0
	et = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < et {
		d = bp
		e = bo
		goto a
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eu
	if eu != 0 {
		d = bp
		e = bo
		goto a
	}
	ev = bp
	ew = bo
	goto v
av:
	eZ = m.G1
	aJ = ad + bW
	bY = m.Env.PyBytes_FromStringAndSize(m, aJ, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[127]))) = bY
	if bY == 0 {
		goto g
	}
	e0 = m.G1
	bZ = m.Env.PyBytes_FromStringAndSize(m, aJ+24, int32(18))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[128]))) = bZ
	if bZ == 0 {
		goto g
	}
	e1 = m.G1
	b0 = m.Env.PyBytes_FromStringAndSize(m, aJ+42, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[129]))) = b0
	if b0 == 0 {
		goto g
	}
	e2 = m.G1
	b1 = m.Env.PyBytes_FromStringAndSize(m, aJ+54, int32(91))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[130]))) = b1
	if b1 == 0 {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b2 {
		goto w
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b3
	if b3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	a8 = 112
aw:
	b4 = 1
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3+932436+a8)))
	e5 = m.Env.PyObject_Hash(m, e4)
	a = m.M
	if e5 == -1 {
		ex = b4
		goto as
	}
	b5 = a8 + 4
	if b5 != 360 {
		a8 = b5
		goto aw
	}
	af = 0
	e6 = m.G1
	b6 = m.Env.PyLong_FromLong(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[131]))) = b6
	if b6 == af {
		d = af
		e = b4
		goto a
	}
	a9 = 1
	e7 = m.G1
	b7 = m.Env.PyLong_FromLong(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[132]))) = b7
	if b7 == 0 {
		d = af
		e = a9
		goto a
	}
	e8 = m.G1
	b8 = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[133]))) = b8
	if b8 == 0 {
		d = af
		e = a9
		goto a
	}
	e9 = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = e9
	b9 = 1
	ag = m.Env.PyTuple_Pack(m, b9, c)
	a = m.M
	if ag == 0 {
		goto ax
	}
	ca = m.G1
	cb = Fn11212(m, 0, ca+803216, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[134]))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cc {
		ce = cb
		goto ay
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cd
	if cd != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
az:
	fa = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[134])))
	ce = fb
ay:
	if ce != 0 {
		goto x
	}
ax:
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc == 0 {
		goto x
	}
	d = b9
	e = 1
	goto a
ar:
	eY = m.G1
	*(*int32)(unsafe.Add(a, uint32(eY+932436+aG+112))) = aI
	bW = a6 + bS
	bX = a7 + 1
	if bX != 58 {
		aG = aG + 4
		a6 = bW
		a7 = bX
		goto aq
	}
	goto av
g:
	bm = 1
	bn = 0
	er = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < er {
		d = bn
		e = bm
		goto a
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = es
	if es == 0 {
		ev = bn
		ew = bm
		goto v
	}
	d = bn
	e = bm
	goto a
x:
	fd = m.Env.PyErr_Occurred(m)
	a = m.M
	if fd != 0 {
		goto d
	}
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[135])))
	if ff == 0 {
		goto aA
	}
	ba = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[120])))
	fh = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[136])))
	fi = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[137])))
	fj = m.Env.PyObject_SetAttr(m, fg, fh, fi)
	a = m.M
	if fj < 0 {
		goto d
	}
aA:
	bb = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bb == 0 {
		goto d
	}
	fk = m.G1
	fl = m.Env.PyDict_GetItemString(m, bb, fk+13812)
	a = m.M
	if fl != 0 {
		goto aB
	}
	cf = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[120])))
	fn = m.Env.PyDict_SetItemString(m, bb, cf+13812, fm)
	a = m.M
	if fn < 0 {
		goto d
	}
aB:
	fo = Fn11213(m)
	a = m.M
	if fo < 0 {
		goto d
	}
	fp = Fn11214(m)
	a = m.M
	if fp < 0 {
		goto d
	}
	fq = Fn11215(m)
	a = m.M
	if fq < 0 {
		goto d
	}
	fr = Fn11216(m)
	a = m.M
	if fr < 0 {
		goto d
	}
	A = 1
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[138])))
	Z = Fn11217(m, ft)
	a = m.M
	if Z != 0 {
		goto aC
	}
	d = A
	e = 4
	goto a
d:
	eq = 1
	d = eq
	e = eq
	goto a
aC:
	cg = 0
	ch = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[121])))
	fv = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[138])))
	fw = m.Env.PyDict_SetItem(m, fu, fv, Z)
	a = m.M
	if cg <= fw {
		goto aD
	}
	aQ = 4
	aR = Z
	aS = cg
h:
	ef = 0
	w = aQ
	v = aR
	x = ef
	y = ef
	z = aS
f:
	eg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eg {
		goto y
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eh
	if eh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	if z == 0 {
		as = w
		at = x
		au = y
		goto i
	}
	o = w
	p = x
	q = y
	r = z
c:
	ei = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ei {
		as = o
		at = p
		au = q
		goto i
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ej
	if ej != 0 {
		as = o
		at = p
		au = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	as = o
	at = p
	au = q
i:
	bl = 0
	if at == bl {
		av = as
		aw = bl
		ax = au
		goto j
	}
	g = as
	h = bl
	i = at
	j = au
b:
	ek = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ek {
		av = g
		aw = h
		ax = j
		goto j
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = el
	if el != 0 {
		av = g
		aw = h
		ax = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	av = g
	aw = h
	ax = j
j:
	if ax == 0 {
		W = av
		X = aw
		goto k
	}
	ay = av
	az = aw
	aA = ax
z:
	em = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < em {
		W = ay
		X = az
		goto k
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = en
	if en != 0 {
		W = ay
		X = az
		goto k
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	W = ay
	X = az
k:
	if X == 0 {
		d = A
		e = W
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eo {
		d = A
		e = W
		goto a
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ep
	if ep != 0 {
		d = A
		e = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	d = A
	e = W
	goto a
aD:
	ci = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ci {
		goto A
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cj
	if cj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[139])))
	aa = Fn11217(m, fy)
	a = m.M
	if aa == 0 {
		d = A
		e = 5
		goto a
	}
	ck = 0
	cl = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[121])))
	fA = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[139])))
	fB = m.Env.PyDict_SetItem(m, fz, fA, aa)
	a = m.M
	if !(ck <= fB) {
		aQ = 5
		aR = aa
		aS = ck
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cm {
		goto B
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cn
	if cn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
B:
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[139])))
	F = Fn11218(m, fD)
	a = m.M
	if F == 0 {
		d = A
		e = 7
		goto a
	}
	fE = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[140])))
	fF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if cp == 0 {
		goto aE
	}
	fG = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, F, co)
	a = m.M
	J = fG
aF:
	if J != 0 {
		goto aG
	}
	cq = 0
	g = 7
	h = cq
	i = F
	j = cq
	goto b
aE:
	fH = m.Env.PyObject_GetAttr(m, F, co)
	a = m.M
	J = fH
	goto aF
aG:
	cr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cr {
		goto C
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cs
	if cs != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
C:
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[136])))
	ah = Fn11218(m, fJ)
	a = m.M
	if ah == 0 {
		ay = 7
		az = 0
		aA = J
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ah
	ab = Fn11219(m, J, c+52, -2147483647)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ct {
		goto D
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cu
	if cu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
D:
	cv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cv {
		goto E
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cw
	if cw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	if ab == 0 {
		d = A
		e = 7
		goto a
	}
	bc = 0
	cx = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[121])))
	fL = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[141])))
	fM = m.Env.PyDict_SetItem(m, fK, fL, ab)
	a = m.M
	if !(bc <= fM) {
		aQ = 7
		aR = ab
		aS = bc
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cy {
		goto F
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cz
	if cz != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
F:
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[138])))
	G = Fn11218(m, fO)
	a = m.M
	if G == 0 {
		d = A
		e = 10
		goto a
	}
	fP = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[142])))
	fQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if cB == 0 {
		goto aH
	}
	fR = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, G, cA)
	a = m.M
	K = fR
aI:
	if K != 0 {
		goto aJ
	}
	aQ = 10
	aR = G
	aS = bc
	goto h
aH:
	fS = m.Env.PyObject_GetAttr(m, G, cA)
	a = m.M
	K = fS
	goto aI
aJ:
	cC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cC {
		goto G
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cD
	if cD != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = K
	k = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if k == 0 {
		ay = 10
		az = 0
		aA = K
		goto z
	}
	cE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cE {
		goto H
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cF
	if cF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	cG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cG {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cG + 1
aK:
	aK = 10
	l = Fn11220(m, k)
	a = m.M
	if l == 0 {
		cH = 0
		w = aK
		v = k
		x = cH
		y = k
		z = cH
		goto f
	}
	cI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cI {
		goto I
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cJ
	if cJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	u = Fn11221(m, l)
	a = m.M
	if u == 0 {
		cK = 0
		w = aK
		v = k
		x = l
		y = cK
		z = cK
		goto f
	}
	bd = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[143])))
	fT = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[144])))
	fU = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[145])))
	f = Fn11222(m, u, l, cL, cL, fT, fU)
	a = m.M
	if f == 0 {
		w = aK
		v = k
		x = l
		y = u
		z = 0
		goto f
	}
	if l == k {
		goto aL
	}
	fV = m.G1
	fW = m.Env.PyDict_SetItemString(m, f, fV+76538, k)
	a = m.M
	if fW < 0 {
		w = aK
		v = k
		x = l
		y = u
		z = f
		goto f
	}
aL:
	cM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cM {
		goto J
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cN
	if cN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	fX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fY = m.G9
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[131])))
	cQ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[146])))
	if fX != fY {
		goto aM
	}
	fZ = m.Env.PyDict_SetItem(m, f, cQ, cP)
	a = m.M
	cR = fZ
aN:
	if 0 <= cR {
		goto aO
	}
	o = 13
	p = l
	q = u
	r = f
	goto c
aM:
	f0 = m.Env.PyObject_SetItem(m, f, cQ, cP)
	a = m.M
	cR = f0
	goto aN
aO:
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f2 = m.G9
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[132])))
	cU = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[147])))
	if f1 != f2 {
		goto aP
	}
	f3 = m.Env.PyDict_SetItem(m, f, cU, cT)
	a = m.M
	cV = f3
aQ:
	if 0 <= cV {
		goto aR
	}
	o = 16
	p = l
	q = u
	r = f
	goto c
aP:
	f4 = m.Env.PyObject_SetItem(m, f, cU, cT)
	a = m.M
	cV = f4
	goto aQ
aR:
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f6 = m.G9
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[133])))
	cY = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[148])))
	if f5 != f6 {
		goto aS
	}
	f7 = m.Env.PyDict_SetItem(m, f, cY, cX)
	a = m.M
	cZ = f7
aT:
	if 0 <= cZ {
		goto aU
	}
	o = 19
	p = l
	q = u
	r = f
	goto c
aS:
	f8 = m.Env.PyObject_SetItem(m, f, cY, cX)
	a = m.M
	cZ = f8
	goto aT
aU:
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[143])))
	L = Fn11223(m, u, ga, l, f)
	a = m.M
	if L == 0 {
		o = 10
		p = l
		q = u
		r = f
		goto c
	}
	gb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	c0 = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[121])))
	gd = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[143])))
	ge = m.Env.PyDict_SetItem(m, gc, gd, L)
	a = m.M
	if !(0 <= ge) {
		w = 10
		v = L
		x = l
		y = u
		z = f
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c1 {
		goto K
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c2
	if c2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	c3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c3 {
		goto L
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c4
	if c4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	c5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c5 {
		goto M
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c6
	if c6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	c7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c7 {
		goto N
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c8
	if c8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	c9 = 0
	aL = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[124])))
	da = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[149])))
	gg = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[144])))
	gh = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[150])))
	b = Fn11222(m, c9, gf, da, da, gg, gh)
	a = m.M
	if b == 0 {
		d = 1
		e = 23
		goto a
	}
	aM = 32
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		g = aM
		h = c9
		i = b
		j = 0
		goto b
	}
	db = 0
	dc = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[151])))
	gj = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[143])))
	gk = m.Env.PyDict_SetItem(m, s, gi, gj)
	a = m.M
	if gk < db {
		g = aM
		h = db
		i = b
		j = s
		goto b
	}
	be = 0
	dd = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[152])))
	gm = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[153])))
	gn = m.Env.PyDict_SetItem(m, s, gl, gm)
	a = m.M
	if gn < be {
		g = aM
		h = be
		i = b
		j = s
		goto b
	}
	ai = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[154])))
	gq = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[144])))
	gr = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[121])))
	gs = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[155])))
	n = Fn11224(m, ai+803136, gp, gq, gr, gs)
	a = m.M
	if n == 0 {
		g = aM
		h = be
		i = b
		j = s
		goto b
	}
	gt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[156])))
	de = 0
	df = m.Env.PyObject_CallObject(m, gv, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = df
	dg = 32
	if df == de {
		o = dg
		p = b
		q = s
		r = n
		goto c
	}
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[143])))
	H = Fn11218(m, gx)
	a = m.M
	if H == 0 {
		o = 34
		p = b
		q = s
		r = n
		goto c
	}
	gy = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[146])))
	gz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if di == 0 {
		goto aV
	}
	gA = m.T0[di].(func(*base.Module, int32, int32) int32)(m, H, dh)
	a = m.M
	bf = gA
aW:
	if bf != 0 {
		goto aX
	}
	w = 34
	v = H
	x = b
	y = s
	z = n
	goto f
aV:
	gB = m.Env.PyObject_GetAttr(m, H, dh)
	a = m.M
	bf = gB
	goto aW
aX:
	dj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dj {
		goto O
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dk
	if dk != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(n)+76)) = s
	gC = *(*int32)(unsafe.Add(a, uint32(n)+56))
	*(*int32)(unsafe.Add(a, uint32(gC)+8)) = bf
	gD = m.G2
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = gD + 6187
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
	if aj == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gF = m.G9
	gG = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[157])))
	if gE != gF {
		goto aY
	}
	gH = m.Env.PyDict_SetItem(m, b, dl, n)
	a = m.M
	dm = gH
aZ:
	dn = 0
	if dm < dn {
		o = dg
		p = b
		q = dn
		r = n
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < do {
		goto P
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dp
	if dp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	aN = 50
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		bk = aN
		goto m
	}
	bg = 0
	dq = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[158])))
	gK = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[143])))
	gL = m.Env.PyDict_SetItem(m, B, gJ, gK)
	a = m.M
	if gL < bg {
		g = aN
		h = B
		i = b
		j = bg
		goto b
	}
	ak = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[159])))
	gN = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[144])))
	gO = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[121])))
	gP = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[160])))
	N = Fn11224(m, ak+803152, gM, gN, gO, gP)
	a = m.M
	if N == 0 {
		g = aN
		h = B
		i = b
		j = bg
		goto b
	}
	gQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = B
	al = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < al {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = al + 1
	if al == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = al
	if al != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dr
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = N
	O = Fn11219(m, gS, c+52, -2147483647)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ds {
		goto Q
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dt
	if dt != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Q:
	if O != 0 {
		goto a0
	}
	g = aN
	h = dr
	i = b
	j = 0
	goto b
aY:
	gI = m.Env.PyObject_SetItem(m, b, dl, n)
	a = m.M
	dm = gI
	goto aZ
m:
	ee = 0
	g = bk
	h = ee
	i = b
	j = ee
	goto b
a0:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gU = m.G9
	gV = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[151])))
	if gT != gU {
		goto a1
	}
	gW = m.Env.PyDict_SetItem(m, b, du, O)
	a = m.M
	dv = gW
a2:
	dw = 0
	if dw <= dv {
		goto a3
	}
	o = 50
	p = b
	q = dw
	r = O
	goto c
a1:
	gX = m.Env.PyObject_SetItem(m, b, du, O)
	a = m.M
	dv = gX
	goto a2
a3:
	dx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dx {
		goto R
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dy
	if dy != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	aO = 55
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		bk = aO
		goto m
	}
	bh = 0
	dz = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[158])))
	gZ = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[153])))
	g0 = m.Env.PyDict_SetItem(m, C, gY, gZ)
	a = m.M
	if g0 < bh {
		g = aO
		h = bh
		i = b
		j = C
		goto b
	}
	am = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[162])))
	g2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[144])))
	g3 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[121])))
	g4 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[163])))
	P = Fn11224(m, am+803168, g1, g2, g3, g4)
	a = m.M
	if P == 0 {
		g = aO
		h = bh
		i = b
		j = C
		goto b
	}
	g5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = C
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < an {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = an + 1
	if an == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dA
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = P
	Q = Fn11219(m, g7, c+52, -2147483647)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dB {
		goto S
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dC
	if dC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	if Q == 0 {
		g = aO
		h = dA
		i = b
		j = 0
		goto b
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g9 = m.G9
	ha = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[152])))
	if g8 != g9 {
		goto a4
	}
	hb = m.Env.PyDict_SetItem(m, b, dD, Q)
	a = m.M
	dE = hb
a5:
	dF = 0
	if dF <= dE {
		goto a6
	}
	o = 55
	p = b
	q = dF
	r = Q
	goto c
a4:
	hc = m.Env.PyObject_SetItem(m, b, dD, Q)
	a = m.M
	dE = hc
	goto a5
a6:
	dG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dG {
		goto T
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dH
	if dH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D != 0 {
		goto a7
	}
	dN = 0
a8:
	g = 60
	h = dN
	i = b
	j = 0
	goto b
a9:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ho = m.G9
	hp = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[164])))
	if hn != ho {
		goto ba
	}
	hq = m.Env.PyDict_SetItem(m, b, dO, S)
	a = m.M
	dP = hq
bb:
	dQ = 0
	if dQ <= dP {
		goto bc
	}
	o = 60
	p = b
	q = dQ
	r = S
	goto c
a7:
	bi = 0
	dI = 60
	dJ = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[158])))
	he = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[165])))
	hf = m.Env.PyDict_SetItem(m, D, hd, he)
	a = m.M
	if !(bi <= hf) {
		w = dI
		v = D
		x = b
		y = 0
		z = bi
		goto f
	}
	ao = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[166])))
	hh = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[144])))
	hi = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[121])))
	hj = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[167])))
	R = Fn11224(m, ao+803184, hg, hh, hi, hj)
	a = m.M
	if R == 0 {
		w = dI
		v = D
		x = b
		y = 0
		z = bi
		goto f
	}
	hk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = D
	ap = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ap {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ap + 1
	if ap == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dK
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = R
	S = Fn11219(m, hm, c+52, -2147483647)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dL {
		goto U
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dM
	if dM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
U:
	if S != 0 {
		goto a9
	}
	dN = dK
	goto a8
ba:
	hr = m.Env.PyObject_SetItem(m, b, dO, S)
	a = m.M
	dP = hr
	goto bb
bc:
	dR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dR {
		goto V
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dS
	if dS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
V:
	aP = 65
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		bk = aP
		goto m
	}
	bj = 0
	dT = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[158])))
	ht = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[165])))
	hu = m.Env.PyDict_SetItem(m, E, hs, ht)
	a = m.M
	if hu < bj {
		g = aP
		h = E
		i = b
		j = bj
		goto b
	}
	aq = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[168])))
	hw = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[144])))
	hx = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[121])))
	hy = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[169])))
	T = Fn11224(m, aq+803200, hv, hw, hx, hy)
	a = m.M
	if T == 0 {
		g = aP
		h = E
		i = b
		j = bj
		goto b
	}
	hz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = E
	ar = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ar {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ar + 1
	if ar == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dU
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = T
	U = Fn11219(m, hB, c+52, -2147483647)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dV {
		goto W
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dW
	if dW != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
W:
	if U == 0 {
		g = aP
		h = 0
		i = b
		j = dU
		goto b
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hD = m.G9
	hE = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[170])))
	if hC != hD {
		goto bd
	}
	hF = m.Env.PyDict_SetItem(m, b, dX, U)
	a = m.M
	dY = hF
be:
	dZ = 0
	if dZ <= dY {
		goto bf
	}
	o = 65
	p = b
	q = dZ
	r = U
	goto c
bd:
	hG = m.Env.PyObject_SetItem(m, b, dX, U)
	a = m.M
	dY = hG
	goto be
bf:
	d0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d0 {
		goto X
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d1
	if d1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
X:
	d2 = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[124])))
	hI = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[149])))
	hJ = m.G8
	V = Fn11223(m, hJ, hI, hH, b)
	a = m.M
	if V == 0 {
		d3 = 0
		g = 23
		h = d3
		i = b
		j = d3
		goto b
	}
	hK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	d4 = 0
	d5 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[121])))
	hM = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[149])))
	hN = m.Env.PyDict_SetItem(m, hL, hM, V)
	a = m.M
	if !(d4 <= hN) {
		o = 23
		p = b
		q = d4
		r = V
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d6 {
		goto Y
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d7
	if d7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Y:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d8 {
		goto Z
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d9
	if d9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
Z:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		goto d
	}
	ea = 0
	eb = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[121])))
	hP = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[171])))
	hQ = m.Env.PyDict_SetItem(m, hO, hP, ac)
	a = m.M
	if !(ea <= hQ) {
		g = 1
		h = ea
		i = ac
		j = 0
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ec {
		goto e
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ed
	if ed != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto e
ae:
	hY = m.Env.PyErr_Occurred(m)
	a = m.M
	if hY != 0 {
		goto e
	}
	hZ = m.G1
	h0 = m.G3
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	m.Env.PyErr_SetString(m, h1, hZ+13807)
	a = m.M
	goto e
ag:
	eC = 0
	goto ah
}
