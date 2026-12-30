//go:build !arm64 && !amd64

package p70

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p69"
	"unsafe"
)

func Fn285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = m.G23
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
func Fn469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, fa, b, j, R, fb, as, aT, aU, bC, fc, fd, bD, fe, bE, ff int32
	var bF, aV, bG, fg, bH, fh, bI, aW, bJ, fi, bK, fj, bL, aX, bM, fk int32
	var bN, fl, bO, aY, bP, fm, bQ, fn, bR, aZ, bS, fo, bT, fp, bU, a0 int32
	var bV, fq, bW, fr, bX, a1, bY, fs, bZ, ft, b0, a2, b1, fu, b2, fv int32
	var b3, a3, fw, at, fx, fy, fz, a4, b4, fA, au, fB, b5, fC, fD, fE int32
	var b6, fF, fG, fH, b7, fI, fJ, fK, S, fL, b8, fM, b9, fN, fO, fP int32
	var ca, fQ, fR, fS, cb, fT, cc, av, aw, e, c, T, a5, a6, a7, a8 int32
	var a9, ba, d, cd, ce, fU, cf, fV, bb, fW, ac, cg, ax, fX, fY, fZ int32
	var ay, bc, az, ch, ci, cj, ck, f0, f1, f2, cl, bd, cm, cn, co, F int32
	var f3, cp, f4, cq, f5, f6, k, aA, cr, cs, f7, ct, f8, cu, f9, ga int32
	var q, cv, gb, cw, gc, cx, gd, ge, g, cy, cz, be, gf, cA, gg, gh int32
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, aB, cB, cC, cD, gs, gt, ad int32
	var bf, cE, cF, gu, gv, bg, bh, cG, cH, cI, cJ, ae, U, cK, cL, gw int32
	var gx, cM, aC, cN, cO, cP, cQ, cR, cS, aD, cT, cU, cV, cW, cX, f int32
	var cY, gy, bi, gz, af, cZ, c0, gA, gB, gC, c1, h, c2, gD, bj, gE int32
	var ag, c3, c4, gF, gG, gH, c5, i, c6, gI, bk, gJ, aE, c7, c8, gK int32
	var gL, gM, c9, V, gN, gO, da, db, gP, bl, gQ, aF, dc, dd, de, gR int32
	var gS, gT, df, dg, dh, o, gU, di, dj, dk, dl, dm, gV, gW, gX, gY int32
	var aG, dn, do, dp, dq, gZ, g0, g1, g2, dr, ds, dt, du, g3, dv, g4 int32
	var dw, g5, g6, p, ah, r, g7, g8, bm, bn, dx, dy, dz, dA, W, ai int32
	var dB, dC, g9, dD, x, dE, dF, bo, dG, dH, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, ha, G, dQ, hb, hc, aj, aH, dR, dS, dT, dU, H, hd, I int32
	var dV, dW, he, dX, hf, dY, hg, hh, l, hi, hj, hk, hl, dZ, d0, d1 int32
	var d2, d3, hm, bp, hn, ak, d4, d5, ho, hp, hq, d6, J, aI, d7, d8 int32
	var d9, ea, y, hr, eb, hs, ec, ht, hu, s, bq, hv, ed, hw, ee, hx int32
	var hy, n, ef, eg, br, eh, hz, hA, hB, K, bs, hC, hD, hE, hF, hG int32
	var hH, ei, ej, hI, hJ, bt, bu, ek, el, em, en, al, X, eo, ep, eq int32
	var er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, aJ, aK, eE int32
	var eF, am, bv, eG, eH, aL, L, N, bw, bx, eI, eJ, eK, eL, eM, by int32
	var eN, an, ao, ap, bz, z, A, B, C, D, E, O, t, u, v, w int32
	var P, Y, Q, aM, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, bA int32
	var aN, aO, aP, aQ, eZ, e0, Z, aa, ab, e1, e2, e3, e4, bB, aR, e5 int32
	var e6, e7, e8, e9, aq int32
	var ar, hK, hL, hM, hN, hO int64
	_, _ = fz, fZ
	aS = 0
	fa = m.G0
	b = fa - 160
	m.G0 = b
	ar = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == aS {
		aq = aS
		goto c
	}
	R = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fb
	hK = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hN
	hO = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hO
	if l3 == 0 {
		goto y
	}
	as = 0
	aT = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aT < as {
		ay = as
		goto i
	}
	if aT == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 37518
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax + 104833
	fX = m.G12
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_Format(m, fY, ax+104287, b)
	a = m.M
	ay = 0
i:
	bc = ay
aB:
	az = *(*int32)(unsafe.Add(a, uint32(b+112+bc)))
	if az == 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ch {
		goto j
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ci
	if ci != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
j:
	cj = bc + 4
	if cj == 40 {
		goto aC
	}
	bc = cj
	goto aB
c:
	m.G0 = b + 160
	return aq
f:
	e1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e1 {
		goto A
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e2
	if e2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	e3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < e3 {
		goto B
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = e4
	if e4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
B:
	bB = 0
aD:
	aR = *(*int32)(unsafe.Add(a, uint32(b+112+bB)))
	if aR == 0 {
		goto k
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e5 {
		goto k
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e6
	if e6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
k:
	e7 = bB + 4
	if e7 != 40 {
		bB = e7
		goto aD
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e8 {
		aq = aa
		goto c
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e9
	if e9 != 0 {
		aq = aa
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aq = aa
	goto c
C:
	eZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eZ {
		Z = aN
		aa = aO
		ab = aQ
		goto f
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = e0
	if e0 != 0 {
		Z = aN
		aa = aO
		ab = aQ
		goto f
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	Z = aN
	aa = aO
	ab = aQ
	goto f
b:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aM == 0 {
		goto l
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eO {
		goto l
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eP
	if eP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
l:
	if t == 0 {
		goto m
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eQ {
		goto m
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eR
	if eR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	if v == 0 {
		goto n
	}
	eS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eS {
		goto n
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eT
	if eT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	if u == 0 {
		goto o
	}
	eU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eU {
		goto o
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eV
	if eV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	if w == 0 {
		goto p
	}
	eW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eW {
		goto p
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eX
	if eX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	eY = m.G1
	Fn269(m, eY+37491, Y, eY+2151)
	a = m.M
	bA = 0
	if P == bA {
		Z = O
		aa = bA
		ab = Q
		goto f
	}
	aN = O
	aO = bA
	aP = P
	aQ = Q
	goto C
a:
	O = z
	t = A
	u = B
	v = C
	w = D
	P = 0
	Y = E
	Q = c
	goto b
d:
	bz = 0
	z = an
	A = bz
	B = ao
	C = bz
	D = bz
	E = ap
	goto a
q:
	eN = 0
	z = e
	A = k
	B = by
	C = eN
	D = eN
	E = cv
	goto a
D:
	cY = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[6])))
	bi = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[7])))
	gz = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gy, bi, gz)
	a = m.M
	if af == 0 {
		goto aE
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cZ {
		h = af
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cZ + 1
	h = af
E:
	c2 = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[6])))
	bj = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[8])))
	gE = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gD, bj, gE)
	a = m.M
	if ag == 0 {
		goto aF
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c3 {
		i = ag
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = c3 + 1
	i = ag
F:
	c6 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[6])))
	bk = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[9])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bk, gJ)
	a = m.M
	if aE == 0 {
		goto aG
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c7 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = c7 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aE
aI:
	V = m.Env.PyList_New(m, int32(1))
	a = m.M
	if V == 0 {
		goto G
	}
	gN = *(*int32)(unsafe.Add(a, uint32(V)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gO
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = da
	db = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[6])))
	bl = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[9])))
	gQ = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, gP, bl, gQ)
	a = m.M
	if aF == da {
		goto aJ
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dc {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dc + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aF
aL:
	o = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if o != 0 {
		goto aM
	}
	L = V
	N = 0
g:
	bw = 0
	bx = 509
	eI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eI {
		z = f
		A = bw
		B = L
		C = h
		D = N
		E = bx
		goto a
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eJ
	if eJ != 0 {
		z = f
		A = bw
		B = L
		C = h
		D = N
		E = bx
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	z = f
	A = bw
	B = L
	C = h
	D = N
	E = bx
	goto a
H:
	f3 = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[10])))
	f4 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if cq == 0 {
		goto aN
	}
	f5 = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, F, cp)
	a = m.M
	k = f5
aO:
	aA = 0
	if k == aA {
		an = e
		ao = aA
		ap = 504
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cr {
		goto I
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cs
	if cs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	f7 = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[11])))
	f8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if cu == 0 {
		goto aP
	}
	f9 = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, d, ct)
	a = m.M
	q = f9
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	cv = 505
	if q == 0 {
		by = aA
		goto q
	}
	gb = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[12])))
	gc = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cx == 0 {
		goto aR
	}
	gd = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, q, cw)
	a = m.M
	g = gd
aS:
	if g == 0 {
		by = aA
		goto q
	}
	cy = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cy {
		goto J
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cz
	if cz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gf = m.G27
	if be != gf {
		goto aT
	}
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cA {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cA + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
aV:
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
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[13])))
	ad = Fn402(m, b+156, gt)
	a = m.M
	if ad != 0 {
		goto aW
	}
	by = 0
	goto q
aC:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto L
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	co = m.G1
	Fn269(m, co+37491, 484, co+2151)
	a = m.M
	aq = aS
	goto c
aX:
	ck = m.Env.PyErr_Occurred(m)
	a = m.M
	if ck == 0 {
		goto M
	}
	f0 = m.G16
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	f2 = m.Env.PyErr_GivenExceptionMatches(m, ck, f1)
	a = m.M
	if f2 != 0 {
		goto aY
	}
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cl
	an = e
	ao = cl
	ap = 504
	goto d
r:
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cd {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cd + 1
aZ:
	ce = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ce {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ce + 1
a0:
	fU = m.G5
	if T == fU {
		f = e
		goto D
	}
	cf = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[6])))
	bb = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[14])))
	fW = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fV, bb, fW)
	a = m.M
	if ac == 0 {
		goto aX
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cg {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cg + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ac
	F = ac
	goto H
y:
	if l2 != 1 {
		goto aA
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b4 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b4 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a4
	fA = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(fA)))
	if au < 1073741824 {
		goto a3
	}
	fB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fB
N:
	fD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fD
	fE = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < b6 {
		goto a4
	}
	fF = m.G10
	*(*int32)(unsafe.Add(a, uint32(fF))) = b6 + 1
a4:
	fG = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fG
	fH = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < b7 {
		goto a5
	}
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(fI))) = b7 + 1
a5:
	fJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fJ
	fK = m.G10
	S = *(*int32)(unsafe.Add(a, uint32(fK)))
	if S < 1073741824 {
		goto a6
	}
	fL = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fL
a7:
	fM = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fM
O:
	fO = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fO
	fP = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < ca {
		goto a8
	}
	fQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fQ))) = ca + 1
a8:
	fR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fR
	fS = m.G9
	cb = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < cb {
		goto a9
	}
	fT = m.G9
	*(*int32)(unsafe.Add(a, uint32(fT))) = cb + 1
a9:
	cc = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cc
	av = m.G10
	aw = m.G5
	e = av
	c = aw
	T = aw
	a5 = aw
	a6 = aw
	a7 = av
	a8 = av
	a9 = av
	ba = cc
	goto r
z:
	fc = m.G1
	fd = Fn401(m, l3, l1+l2<<2, b+64, j, b+112, l2, aT, fc+37518, 1)
	a = m.M
	if fd < 0 {
		ay = as
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bD != 0 {
		aV = bD
		goto ba
	}
	fe = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < bE {
		goto bb
	}
	ff = m.G5
	*(*int32)(unsafe.Add(a, uint32(ff))) = bE + 1
bb:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bF
	aV = bF
ba:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bG != 0 {
		aW = bG
		goto bc
	}
	fg = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < bH {
		goto bd
	}
	fh = m.G5
	*(*int32)(unsafe.Add(a, uint32(fh))) = bH + 1
bd:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bI
	aW = bI
bc:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bJ != 0 {
		aX = bJ
		goto be
	}
	fi = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < bK {
		goto bf
	}
	fj = m.G10
	*(*int32)(unsafe.Add(a, uint32(fj))) = bK + 1
bf:
	bL = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bL
	aX = bL
be:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bM != 0 {
		aY = bM
		goto bg
	}
	fk = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < bN {
		goto bh
	}
	fl = m.G5
	*(*int32)(unsafe.Add(a, uint32(fl))) = bN + 1
bh:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bO
	aY = bO
bg:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bP != 0 {
		aZ = bP
		goto bi
	}
	fm = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < bQ {
		goto bj
	}
	fn = m.G10
	*(*int32)(unsafe.Add(a, uint32(fn))) = bQ + 1
bj:
	bR = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	aZ = bR
bi:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bS != 0 {
		a0 = bS
		goto bk
	}
	fo = m.G10
	bT = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < bT {
		goto bl
	}
	fp = m.G10
	*(*int32)(unsafe.Add(a, uint32(fp))) = bT + 1
bl:
	bU = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bU
	a0 = bU
bk:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bV != 0 {
		a1 = bV
		goto bm
	}
	fq = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < bW {
		goto bn
	}
	fr = m.G10
	*(*int32)(unsafe.Add(a, uint32(fr))) = bW + 1
bn:
	bX = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bX
	a1 = bX
bm:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bY != 0 {
		a2 = bY
		goto bo
	}
	fs = m.G5
	bZ = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < bZ {
		goto bp
	}
	ft = m.G5
	*(*int32)(unsafe.Add(a, uint32(ft))) = bZ + 1
bp:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b0
	a2 = b0
bo:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b1 != 0 {
		a3 = b1
		goto bq
	}
	fu = m.G9
	b2 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < b2 {
		goto br
	}
	fv = m.G9
	*(*int32)(unsafe.Add(a, uint32(fv))) = b2 + 1
br:
	b3 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b3
	a3 = b3
bq:
	if l2 != 0 {
		e = aZ
		c = a2
		T = aY
		a5 = aV
		a6 = aW
		a7 = aX
		a8 = a0
		a9 = a1
		ba = a3
		goto r
	}
	fw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fw != 0 {
		e = aZ
		c = a2
		T = aY
		a5 = aV
		a6 = aW
		a7 = aX
		a8 = a0
		a9 = a1
		ba = a3
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 37518
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 104833
	fx = m.G12
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, at+104287, b+32)
	a = m.M
	ay = as
	goto i
az:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bC {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bC + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aU
	goto z
a3:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = au + 1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	if au == 1073741823 {
		goto N
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(fC))) = au + 2
	goto N
bt:
	b9 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b9))) = S + 2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b9
	if 1073741821 < S {
		goto O
	}
	fN = m.G10
	*(*int32)(unsafe.Add(a, uint32(fN))) = S + 3
	goto O
a6:
	b8 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b8))) = S + 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b8
	if S != 1073741823 {
		goto bt
	}
	goto a7
M:
	bd = Fn272(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bd
	if bd != 0 {
		F = bd
		goto H
	}
	an = e
	ao = 0
	ap = 504
	goto d
aY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aN:
	f6 = m.Env.PyObject_GetAttr(m, F, cp)
	a = m.M
	k = f6
	goto aO
aP:
	ga = m.Env.PyObject_GetAttr(m, d, ct)
	a = m.M
	q = ga
	goto aQ
aR:
	ge = m.Env.PyObject_GetAttr(m, q, cw)
	a = m.M
	g = ge
	goto aS
aT:
	gg = m.G28
	if be != gg {
		goto bu
	}
	gh = m.G28
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+44))
	gj = m.T0[gi].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	aB = gj
P:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aB
	if aB != 0 {
		goto aV
	}
	cB = 0
	z = e
	A = k
	B = cB
	C = g
	D = cB
	E = cv
	goto a
bu:
	gk = m.G29
	if be == gk {
		gl = m.G29
		gm = *(*int32)(unsafe.Add(a, uint32(gl)+44))
		gn = m.T0[gm].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		aB = gn
		goto P
	}
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[15])))
	gr = m.Env.PyObject_Format(m, g, gq)
	a = m.M
	aB = gr
	goto P
aW:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cE = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cE {
		goto Q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = cF
	if cF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gv = m.G21
	if gu == gv {
		goto bv
	}
	ae = k
	U = 0
	cK = b + 68
	cL = -2147483646
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	gw = m.G42
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gx
	cM = 0
	aC = Fn255(m, ae, cK, cL, cM)
	a = m.M
	if U == cM {
		goto s
	}
	cN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cN {
		goto s
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cO
	if cO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
s:
	cP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cP {
		goto R
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cQ
	if cQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
R:
	cR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cR {
		goto S
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cS
	if cS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	if aC != 0 {
		goto bx
	}
	aD = 0
	z = e
	A = aD
	B = aD
	C = aD
	D = aD
	E = 504
	goto a
bv:
	bg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cG {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cG + 1
by:
	cH = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cH {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cH + 1
bz:
	cI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cI {
		goto T
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cJ
	if cJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	ae = bg
	U = bh
	cK = b + 64
	cL = 3
	goto bw
bx:
	cT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cT {
		goto U
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cU
	if cU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
U:
	cV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cV {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cV + 1
bA:
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cW {
		goto V
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cX
	if cX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	f = T
	goto D
W:
	an = f
	ao = 0
	ap = 509
	goto d
aE:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto bB
	}
	gA = m.G16
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, c0, gB)
	a = m.M
	if gC == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	c1 = Fn272(m, bi)
	a = m.M
	if c1 == 0 {
		goto W
	}
	h = c1
	goto E
X:
	eM = 0
	z = f
	A = eM
	B = eK
	C = h
	D = eM
	E = eL
	goto a
t:
	eK = 0
	eL = 509
	goto X
aF:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto bC
	}
	gF = m.G16
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_GivenExceptionMatches(m, c4, gG)
	a = m.M
	if gH == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	c5 = Fn272(m, bj)
	a = m.M
	if c5 == 0 {
		goto t
	}
	i = c5
	goto F
Y:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dh
	L = dg
	N = dh
	goto g
aJ:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto bD
	}
	gR = m.G16
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_GivenExceptionMatches(m, de, gS)
	a = m.M
	if gT == 0 {
		dg = V
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	df = Fn272(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = df
	if df != 0 {
		goto aL
	}
	L = V
	N = 0
	goto g
G:
	dd = 0
	L = dd
	N = dd
	goto g
aG:
	c8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c8 == 0 {
		goto Z
	}
	gK = m.G16
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, c8, gL)
	a = m.M
	if gM != 0 {
		goto bE
	}
	dg = 0
	goto Y
Z:
	c9 = Fn272(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c9
	if c9 == 0 {
		goto G
	}
	goto aI
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aM:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = V
	gU = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = gU
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+52))
	dl = *(*int32)(unsafe.Add(a, uint32(dj)+56))
	if dl == di {
		goto aa
	}
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	if dm == 0 {
		goto aa
	}
	gV = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, i, o)
	a = m.M
	aG = gV
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aG
	if aG != 0 {
		goto bF
	}
	L = 0
	N = o
	goto g
aa:
	if dk == 0 {
		goto bG
	}
	gW = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	if gW != 0 {
		gX = Fn459(m, i, o)
		a = m.M
		aG = gX
		goto ab
	}
bG:
	gY = Fn460(m, i, o)
	a = m.M
	aG = gY
	goto ab
bF:
	dn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dn {
		goto ac
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = do
	if do != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ac:
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		goto ad
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dq
	if dq != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	gZ = m.G9
	if c == gZ {
		goto ae
	}
	g0 = m.G10
	if c == g0 {
		goto ae
	}
	g1 = m.G5
	if c != g1 {
		goto bH
	}
ae:
	g2 = m.G9
	dt = base.B2i32(c == g2)
bI:
	if dt == 0 {
		goto bJ
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		r = c
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = du + 1
	r = c
e:
	g7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g8 = m.G21
	if g7 == g8 {
		goto bK
	}
	W = 0
	ai = h
	dB = b + 68
	dC = -2147483646
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g9
	dD = 0
	x = Fn255(m, ai, dB, dC, dD)
	a = m.M
	if W == dD {
		goto u
	}
	dE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dE {
		goto u
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dF
	if dF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dG {
		goto af
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = dH
	if dH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dI {
		goto ag
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dJ
	if dJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	dK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dK {
		goto ah
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dL
	if dL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ah:
	dM = 0
	if x != 0 {
		goto bM
	}
	an = f
	ao = dM
	ap = 509
	goto d
bH:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dr <= ds {
		dt = ds
		goto bI
	}
	eK = dr
	eL = 509
	goto X
bJ:
	g3 = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[16])))
	g4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if dw == 0 {
		goto bN
	}
	g5 = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, d, dv)
	a = m.M
	p = g5
bO:
	if p == 0 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		r = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ah + 1
	if ah == 1073741823 {
		r = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		r = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	r = p
	goto e
bN:
	g6 = m.Env.PyObject_GetAttr(m, d, dv)
	a = m.M
	p = g6
	goto bO
bK:
	bm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dx {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dx + 1
bP:
	dy = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dy {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dy + 1
bQ:
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dz {
		goto ai
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dA
	if dA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ai:
	W = bn
	ai = bm
	dB = b + 64
	dC = 3
	goto bL
bM:
	dN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dN {
		goto aj
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dO
	if dO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	dP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dP {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dP + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ha = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[17])))
	if G == 0 {
		goto bS
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dQ {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dQ + 1
bT:
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[18])))
	aj = m.Env.PyObject_VectorcallMethod(m, hc, b+64, int32(-2147483647), G)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aH == 0 {
		goto v
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dR {
		goto v
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dS
	if dS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dT {
		goto ak
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dU
	if dU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ak:
	if aj != 0 {
		goto bU
	}
bS:
	eG = dM
	eH = 515
bV:
	aL = 0
	O = f
	t = aL
	u = eG
	v = aL
	w = aL
	P = aL
	Y = eH
	Q = x
	goto b
bU:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	hd = m.G11
	I = Fn255(m, hd, b+68, -2147483647, H)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dV {
		goto al
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dW
	if dW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
al:
	if I == 0 {
		eG = H
		eH = 514
		goto bV
	}
	he = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[19])))
	hf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(hf)+72))
	if dY == 0 {
		goto bW
	}
	hg = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, d, dX)
	a = m.M
	l = hg
bX:
	if l != 0 {
		goto bY
	}
	am = 525
h:
	bv = 0
	O = f
	t = bv
	u = H
	v = bv
	w = bv
	P = I
	Y = am
	Q = x
	goto b
bW:
	hh = m.Env.PyObject_GetAttr(m, d, dX)
	a = m.M
	l = hh
	goto bX
bY:
	hi = m.G9
	if l == hi {
		goto am
	}
	hj = m.G10
	if l == hj {
		goto am
	}
	hk = m.G5
	if l != hk {
		goto bZ
	}
am:
	hl = m.G9
	d0 = base.B2i32(l == hl)
b0:
	d1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d1 {
		goto an
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d2
	if d2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
an:
	if d0 != 0 {
		goto b1
	}
	y = I
w:
	hr = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[20])))
	hs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if ec == 0 {
		goto b2
	}
	ht = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, d, eb)
	a = m.M
	s = ht
b3:
	bq = 527
	if s == 0 {
		ez = H
		goto ao
	}
	hv = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[21])))
	hw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if ee == 0 {
		goto b4
	}
	hx = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, s, ed)
	a = m.M
	n = hx
b5:
	if n != 0 {
		goto b6
	}
	eB = H
	eC = s
	eD = 0
b7:
	O = f
	t = 0
	u = eB
	v = eC
	w = eD
	P = y
	Y = bq
	Q = x
	goto b
ap:
	eE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eE {
		am = aK
		goto h
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eF
	if eF != 0 {
		am = aK
		goto h
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	am = aK
	goto h
bZ:
	dZ = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= dZ {
		d0 = dZ
		goto b0
	}
	aJ = l
	aK = 525
	goto ap
aq:
	am = 526
	goto h
b1:
	d3 = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[6])))
	bp = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[22])))
	hn = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, hm, bp, hn)
	a = m.M
	if ak == 0 {
		goto b8
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d4 {
		J = ak
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = d4 + 1
	J = ak
ar:
	aI = Fn415(m, I, J)
	a = m.M
	if aI != 0 {
		goto b9
	}
	aJ = J
	aK = 526
	goto ap
b8:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto ca
	}
	ho = m.G16
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_GivenExceptionMatches(m, d5, hp)
	a = m.M
	if hq == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	d6 = Fn272(m, bp)
	a = m.M
	if d6 == 0 {
		goto aq
	}
	J = d6
	goto ar
b9:
	d7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d7 {
		goto as
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d8
	if d8 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	d9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d9 {
		y = aI
		goto w
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ea
	if ea != 0 {
		y = aI
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	y = aI
	goto w
b2:
	hu = m.Env.PyObject_GetAttr(m, d, eb)
	a = m.M
	s = hu
	goto b3
ao:
	eA = 0
	eB = ez
	eC = eA
	eD = eA
	goto b7
b4:
	hy = m.Env.PyObject_GetAttr(m, s, ed)
	a = m.M
	n = hy
	goto b5
b6:
	ef = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ef {
		goto at
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eg
	if eg != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
at:
	br = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = br
	if br == 0 {
		ex = H
		goto au
	}
	eh = 0
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[23])))
	hB = m.Env.PyDict_SetItem(m, br, hA, x)
	a = m.M
	if hB < eh {
		ex = eh
		goto au
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(bs)+84))
	hD = m.G33
	if bs == hD {
		goto av
	}
	if hC&536870912 != 0 {
		goto av
	}
	hE = m.G33
	hF = m.Env.PyType_IsSubtype(m, bs, hE)
	a = m.M
	if hF == 0 {
		goto cb
	}
av:
	hG = Fn470(m, K, j)
	a = m.M
	ei = hG
cc:
	ej = 0
	if ej <= ei {
		goto cd
	}
	O = f
	t = n
	u = ej
	v = K
	w = 0
	P = y
	Y = bq
	Q = x
	goto b
au:
	ey = 0
	O = f
	t = n
	u = ex
	v = ey
	w = ey
	P = y
	Y = bq
	Q = x
	goto b
cb:
	hH = Fn471(m, K, j)
	a = m.M
	ei = hH
	goto cc
cd:
	hI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hJ = m.G21
	if hI == hJ {
		goto ce
	}
	al = n
	X = 0
	eo = b + 68
	ep = -2147483647
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	eq = Fn255(m, al, eo, ep, K)
	a = m.M
	if X == 0 {
		goto x
	}
	er = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < er {
		goto x
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = es
	if es != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	et = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < et {
		goto aw
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eu
	if eu != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aw:
	ev = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ev {
		goto ax
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ew
	if ew != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ax:
	if eq == 0 {
		goto cg
	}
	aN = f
	aO = eq
	aP = y
	aQ = x
	goto C
ce:
	bt = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ek {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ek + 1
ch:
	el = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < el {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = el + 1
ci:
	em = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < em {
		goto ay
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = en
	if en != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ay:
	al = bt
	X = bu
	eo = b + 64
	ep = 2
	goto cf
cg:
	ez = 0
	goto ao
}
func Fn701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gd, b, by, ge, aX, cL, bz, cM, bA, cN, bB, cO, bC, cP, bD, gf int32
	var gg, bE, cQ, bF, cR, bG, cS, bH, cT, aY, gh, gi, gj, bI, gk, gl int32
	var cU, cV, bJ, cW, bK, gm, cX, cY, bL, I, J, gn, gp, gq, gr, cZ int32
	var c0, gs, gt, d, f, c1, gu, c2, gv, c3, gw, gx, x, c4, c5, aZ int32
	var c6, c7, c8, c9, da, gy, bM, gz, ae, db, dc, gA, gB, gC, bN, r int32
	var gD, gE, a0, bO, dd, de, df, dg, dh, af, K, di, dj, h, dk, dl int32
	var dm, dn, do, dp, dq, gF, dr, gG, ds, gH, gI, k, gJ, gK, gL, gM int32
	var dt, du, ag, dv, dw, dx, dy, dz, gN, gO, a1, dA, dB, dC, dD, e int32
	var dE, dF, gP, bP, gQ, ah, dG, dH, gR, gS, gT, dI, n, dJ, gU, bQ int32
	var gV, ai, dK, dL, gW, gX, gY, dM, p, gZ, g0, bR, bS, dN, dO, dP int32
	var dQ, L, aj, dR, dS, dT, ak, dU, dV, dW, dX, g1, g2, a2, bT, dY int32
	var dZ, d0, d1, d2, N, d3, al, g3, d4, i, d5, d6, d7, d8, d9, ea int32
	var eb, g4, g5, a3, c, ec, ed, g6, g7, g8, g9, ha, hb, ee, ef, eg int32
	var hc, hd, bU, he, hf, eh, hg, bV, hh, am, ei, ej, hi, hj, hk, ek int32
	var o, el, bW, hl, hm, O, em, en, eo, hn, ho, bX, bY, ep, eq, er int32
	var es, P, an, et, eu, hp, hq, ev, g, ew, ex, ey, ez, eA, eB, eC int32
	var eD, hr, hs, eE, Q, eF, eG, eH, ht, hu, j, eI, eJ, eK, eL, eM int32
	var eN, hv, hw, s, eO, eP, bZ, eQ, eR, R, eS, eT, eU, eV, eW, eX int32
	var hx, hy, q, hz, eY, hA, eZ, hB, hC, l, e0, e1, e2, e3, b0, hD int32
	var hE, S, e4, e5, e6, e7, ao, T, e8, e9, hF, hG, b1, b2, fa, fb int32
	var fc, fd, fe, a4, ff, U, hH, t, fg, ap, fh, fi, fj, fk, fl, fm int32
	var fn, fo, fp, fq, fr, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var fs, ft, fu, hI, hJ, fv, fw, fx, ce, cf, cg, ch, ci, cj, ck, cl int32
	var fy, aq, ar, as, at, au, av, aw, ax, ay, az, fz, fA, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, u, v, w, fB, y, cz, cA, cB, cC, cD, cE, cF, cG int32
	var a5, cH, fC, fD, a6, a7, a8, a9, ba, bb, bc, bd, be, fE, fF, V int32
	var W, X, Y, Z, aa, ab, ac, bf, bg, bh, bi, bj, bk, bl, bm, fG int32
	var fH, aJ, aK, aL, aM, bn, aN, z, fI, fJ, fK, cI, aO, aP, aQ, aR int32
	var aS, aT, fL, fM, A, B, C, D, E, fN, fO, fP, fQ, fR, fS, F int32
	var G, fT, ad, aU, hK, cJ, cK, bo, fU, H, bp, fV, fW, bq, fX, fY int32
	var br, fZ, f0, bs, f1, f2, aV, bt, hL, hM, hN, bu, f3, f4, bv, f5 int32
	var f6, bw, f7, f8, bx, f9, ga, gb, aW int32
	var gc, hO, hP int64
	_, _ = gj, hN
	gd = m.G0
	b = gd - 128
	m.G0 = b
	gc = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gc
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gc
	by = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ge
	hO = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hP
	if l3 == 0 {
		goto G
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto d
	}
	if aX == 0 {
		goto G
	}
	cL = l1 + l2<<2
	switch l2 {
	case 0:
		goto aE
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	case 4:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aY + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY + 21920
	gh = m.G12
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, aY+104287, b)
	a = m.M
e:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bv == 0 {
		goto j
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f5 {
		goto j
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f6
	if f6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
j:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bw == 0 {
		goto k
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f7 {
		goto k
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f8
	if f8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
k:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bx == 0 {
		goto l
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f9 {
		goto l
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ga
	if ga != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
l:
	gb = m.G1
	Fn543(m, gb+52517, 266, gb+1637)
	a = m.M
	aW = 0
f:
	m.G0 = b + 128
	return aW
d:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bu == 0 {
		goto e
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f3 {
		goto e
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f4
	if f4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bt + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bt + 21920
	hL = m.G12
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, bt+104287, b+32)
	a = m.M
	goto d
aH:
	aV = J + 2
	goto c
aI:
	aV = J + 3
	goto c
g:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c1 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c1 + 1
aJ:
	gu = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[27])))
	gv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if c3 == 0 {
		goto aK
	}
	gw = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, f, c2)
	a = m.M
	x = gw
aL:
	if x != 0 {
		goto aM
	}
	F = f
	G = 268
b:
	fT = m.G1
	Fn543(m, fT+52517, G, fT+1637)
	a = m.M
	ad = F
	aU = 0
h:
	hK = *(*int32)(unsafe.Add(a, uint32(ad)))
	cJ = ad
	cK = hK
	bo = aU
aN:
	if 1073741823 < cK {
		H = bo
		goto m
	}
	fU = cK + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fU
	if fU != 0 {
		H = bo
		goto m
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	H = bo
m:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bp == 0 {
		goto n
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fV {
		goto n
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fW
	if fW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
n:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bq == 0 {
		goto o
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fX {
		goto o
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fY
	if fY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
o:
	br = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if br == 0 {
		goto p
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fZ {
		goto p
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f0
	if f0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
p:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bs == 0 {
		aW = H
		goto f
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < f1 {
		aW = H
		goto f
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = f2
	if f2 != 0 {
		aW = H
		goto f
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	aW = H
	goto f
K:
	cU = 0
	cV = (cU - l2) & 3
	if cV == cU {
		bL = l2
		goto aO
	}
	bJ = b + 96 + l2<<2
	cW = cV
	bK = l2
aP:
	gm = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if gm == 0 {
		aV = bK
		goto c
	}
	cX = bK + 1
	cY = cW + -1
	if cY != 0 {
		bJ = bJ + 4
		cW = cY
		bK = cX
		goto aP
	}
	bL = cX
aO:
	if uint32(l2+-1) < 3 {
		goto g
	}
	I = b + 96 + bL<<2
	J = bL
aQ:
	gn = *(*int32)(unsafe.Add(a, uint32(I)))
	if gn == 0 {
		aV = J
		goto c
	}
	gp = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if gp != 0 {
		goto aR
	}
	aV = J + 1
	goto c
aE:
	bI = 0
	gk = m.G1
	gl = Fn672(m, l3, cL, b+64, bI, b+96, l2, aX, gk+52982, bI)
	a = m.M
	if gl < bI {
		goto d
	}
	goto K
G:
	if l2 != 4 {
		goto aG
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cQ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cQ + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cR {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cR + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cS {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cS + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cT {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cT + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bH
	goto g
H:
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cP = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cP {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cP + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bC
	bD = 0
	gf = m.G1
	gg = Fn672(m, l3, cL, b+64, bD, b+96, l2, aX, gf+52982, bD)
	a = m.M
	if gg < bD {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto K
I:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cO {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cO + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	goto H
J:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cN {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cN + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	goto I
aF:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cM {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cM + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
	goto J
aR:
	gq = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if gq == 0 {
		goto aH
	}
	gr = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if gr == 0 {
		goto aI
	}
	cZ = 4
	c0 = J + cZ
	if c0 != cZ {
		I = I + 16
		J = c0
		goto aQ
	}
	goto g
aK:
	gx = m.Env.PyObject_GetAttr(m, f, c2)
	a = m.M
	x = gx
	goto aL
aM:
	c4 = 0
	c5 = Fn702(m, x, d)
	a = m.M
	if c4 <= c5 {
		goto a0
	}
	aZ = 0
	ce = f
	cf = x
	cg = c4
	ch = aZ
	ci = 268
	cj = aZ
	ck = aZ
	cl = aZ
L:
	fy = 0
	aq = ce
	ar = cf
	as = cg
	at = ch
	au = fy
	av = ci
	aw = cj
	ax = ck
	ay = cl
	az = fy
M:
	fz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fz {
		aA = aq
		aB = as
		aC = at
		aD = au
		aE = av
		aF = aw
		aG = ax
		aH = ay
		aI = az
		goto q
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fA
	if fA != 0 {
		aA = aq
		aB = as
		aC = at
		aD = au
		aE = av
		aF = aw
		aG = ax
		aH = ay
		aI = az
		goto q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	aA = aq
	aB = as
	aC = at
	aD = au
	aE = av
	aF = aw
	aG = ax
	aH = ay
	aI = az
q:
	if aH != 0 {
		goto a1
	}
	V = aA
	W = aF
	X = aB
	Y = aC
	Z = aD
	aa = aE
	ab = aG
	ac = aI
i:
	if Z == 0 {
		aJ = V
		aK = W
		aL = X
		aM = Y
		bn = aa
		aN = ab
		z = ac
		goto r
	}
	bf = V
	bg = W
	bh = X
	bi = Y
	bj = Z
	bk = aa
	bl = ab
	bm = ac
a2:
	fG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fG {
		aJ = bf
		aK = bg
		aL = bh
		aM = bi
		bn = bk
		aN = bl
		z = bm
		goto r
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fH
	if fH != 0 {
		aJ = bf
		aK = bg
		aL = bh
		aM = bi
		bn = bk
		aN = bl
		z = bm
		goto r
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aJ = bf
	aK = bg
	aL = bh
	aM = bi
	bn = bk
	aN = bl
	z = bm
r:
	if z == 0 {
		goto s
	}
	fI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fI {
		goto s
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fJ
	if fJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	fK = m.G1
	Fn543(m, fK+52517, bn, fK+1637)
	a = m.M
	cI = 0
	if aL == cI {
		A = aJ
		B = aK
		C = cI
		D = aM
		E = aN
		goto t
	}
	aO = aJ
	aP = aK
	aQ = cI
	aR = aL
	aS = aM
	aT = aN
N:
	fL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fL {
		A = aO
		B = aP
		C = aQ
		D = aS
		E = aT
		goto t
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fM
	if fM != 0 {
		A = aO
		B = aP
		C = aQ
		D = aS
		E = aT
		goto t
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	A = aO
	B = aP
	C = aQ
	D = aS
	E = aT
t:
	if D == 0 {
		goto u
	}
	fN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fN {
		goto u
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fO
	if fO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	if B == 0 {
		goto v
	}
	fP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fP {
		goto v
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fQ
	if fQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	if E == 0 {
		ad = A
		aU = C
		goto h
	}
	fR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fR {
		ad = A
		aU = C
		goto h
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fS
	if fS != 0 {
		ad = A
		aU = C
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	ad = A
	aU = C
	goto h
w:
	F = f
	G = 270
	goto b
O:
	fE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fE {
		V = a6
		W = a7
		X = a9
		Y = ba
		Z = bb
		aa = bc
		ab = bd
		ac = be
		goto i
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fF
	if fF != 0 {
		V = a6
		W = a7
		X = a9
		Y = ba
		Z = bb
		aa = bc
		ab = bd
		ac = be
		goto i
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	V = a6
	W = a7
	X = a9
	Y = ba
	Z = bb
	aa = bc
	ab = bd
	ac = be
	goto i
P:
	fC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fC {
		goto Q
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fD
	if fD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
Q:
	if cB == 0 {
		V = cz
		W = cA
		X = cC
		Y = cD
		Z = cE
		aa = cF
		ab = cG
		ac = cH
		goto i
	}
	a6 = cz
	a7 = cA
	a8 = cB
	a9 = cC
	ba = cD
	bb = cE
	bc = cF
	bd = cG
	be = cH
	goto O
x:
	y = 0
	cz = e
	cA = y
	cB = y
	cC = y
	cD = y
	cE = y
	cF = 273
	cG = y
	a5 = n
	cH = y
	goto P
a:
	fB = m.G1
	Fn543(m, fB+52517, v, fB+1637)
	a = m.M
	aO = e
	aP = u
	aQ = 0
	aR = i
	aS = c
	aT = w
	goto N
y:
	u = cx
	v = cy
	w = 0
	goto a
z:
	cx = cw
	cy = 279
	goto y
A:
	cz = cm
	cA = cs
	cB = cn
	cC = co
	cD = cp
	cE = cq
	cF = cr
	cG = ct
	a5 = cu
	cH = cv
	goto P
a0:
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto R
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	if c5 == 0 {
		goto a3
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if c8 <= 1073741823 {
		goto a4
	}
	H = f
	goto m
a3:
	da = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[28])))
	bM = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[29])))
	gz = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, gy, bM, gz)
	a = m.M
	if ae == 0 {
		goto a5
	}
	db = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < db {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = db + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	r = ae
a7:
	gD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gE = m.G21
	if gD == gE {
		goto a8
	}
	dh = b + 68
	af = r
	K = 0
	di = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	dj = 0
	h = Fn539(m, af, dh, di, dj)
	a = m.M
	if K == dj {
		goto B
	}
	dk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dk {
		goto B
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dl
	if dl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	dm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dm {
		goto S
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dn
	if dn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
S:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = do
	if h == do {
		goto w
	}
	dp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dp {
		goto T
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dq
	if dq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	gF = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[30])))
	gG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if ds == 0 {
		goto ba
	}
	gH = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, d, dr)
	a = m.M
	k = gH
bb:
	if k != 0 {
		goto bc
	}
	F = h
	G = 271
	goto b
a4:
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = c9
	cJ = f
	cK = c9
	bo = f
	goto aN
a5:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto U
	}
	gA = m.G16
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, dc, gB)
	a = m.M
	if gC != 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto w
U:
	bN = Fn546(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bN
	if bN == 0 {
		goto w
	}
	r = bN
	goto a7
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
a8:
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dd {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = dd + 1
be:
	de = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < de {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = de + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a0
	df = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < df {
		goto V
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dg
	if dg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	dh = b + 64
	af = a0
	K = bO
	di = 2
	goto a9
ba:
	gI = m.Env.PyObject_GetAttr(m, d, dr)
	a = m.M
	k = gI
	goto bb
bc:
	gJ = m.G9
	if k == gJ {
		goto W
	}
	gK = m.G10
	if k == gK {
		goto W
	}
	gL = m.G5
	if k != gL {
		goto bg
	}
W:
	gM = m.G9
	dv = base.B2i32(k == gM)
bh:
	dw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dw {
		goto X
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dx
	if dx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	if dv != 0 {
		goto bi
	}
	e = h
C:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dE
	dF = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[28])))
	bP = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[31])))
	gQ = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gP, bP, gQ)
	a = m.M
	if ah == dE {
		goto bj
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dG {
		n = ah
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dG + 1
	n = ah
Y:
	dJ = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[28])))
	bQ = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[32])))
	gV = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bQ, gV)
	a = m.M
	if ai == 0 {
		goto bk
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dK {
		p = ai
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dK + 1
	p = ai
Z:
	gZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g0 = m.G21
	if gZ == g0 {
		goto bl
	}
	L = 0
	aj = p
	dR = b + 64 | 4
	dS = -2147483645
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gs
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gt
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	dT = 0
	ak = Fn539(m, aj, dR, dS, dT)
	a = m.M
	if L == dT {
		goto D
	}
	dU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dU {
		goto D
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dV
	if dV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	dW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dW {
		goto aa
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dX
	if dX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aa:
	if ak == 0 {
		goto x
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g2 = m.G21
	if g1 == g2 {
		goto bn
	}
	d2 = b + 68
	N = 0
	d3 = -2147483646
	al = n
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	g3 = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	d4 = 0
	i = Fn539(m, al, d2, d3, d4)
	a = m.M
	if N == d4 {
		goto E
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d5 {
		goto E
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d6
	if d6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d7 {
		goto ab
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d8
	if d8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ab:
	d9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d9 {
		goto ac
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ea
	if ea != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ac:
	if i != 0 {
		goto bp
	}
	F = e
	G = 273
	goto b
bq:
	fu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fu {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fu + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	fv = m.Env.PyObject_VectorcallMethod(m, hJ, b+64, int32(-2147483644), int32(0))
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fw {
		goto ad
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fx
	if fx != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	if fv == 0 {
		goto bs
	}
	aO = e
	aP = g
	aQ = fv
	aR = i
	aS = c
	aT = j
	goto N
bt:
	cd = 0
	Fn578(m, ap, cd, cd, cd)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fs {
		goto ae
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ft
	if ft != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ae:
	u = g
	v = 284
	w = j
	goto a
af:
	cc = 0
	if b4 == cc {
		aA = b3
		aB = b5
		aC = b6
		aD = cc
		aE = b7
		aF = b8
		aG = b9
		aH = ca
		aI = cb
		goto q
	}
	aq = b3
	ar = b4
	as = b5
	at = b6
	au = cc
	av = b7
	aw = b8
	ax = b9
	ay = ca
	az = cb
	goto M
bg:
	dt = 0
	du = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if dt <= du {
		dv = du
		goto bh
	}
	ag = 0
	b3 = h
	b4 = k
	b5 = ag
	b6 = ag
	b7 = 271
	b8 = ag
	b9 = ag
	ca = ag
	cb = dt
	goto af
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = h
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dy {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dy + 1
bu:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dz
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	a1 = m.Env.PyObject_VectorcallMethod(m, gO, b+64, int32(-2147483647), dz)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dA {
		goto ag
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dB
	if dB != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if a1 == 0 {
		F = h
		G = 272
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dC {
		e = a1
		goto C
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dD
	if dD != 0 {
		e = a1
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = a1
	goto C
bj:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto ah
	}
	gR = m.G16
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_GivenExceptionMatches(m, dH, gS)
	a = m.M
	if gT != 0 {
		goto bv
	}
	F = e
	G = 273
	goto b
ah:
	dI = Fn546(m, bP)
	a = m.M
	if dI != 0 {
		n = dI
		goto Y
	}
	F = e
	G = 273
	goto b
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bk:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto bw
	}
	gW = m.G16
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, dL, gX)
	a = m.M
	if gY == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	dM = Fn546(m, bQ)
	a = m.M
	if dM == 0 {
		goto x
	}
	p = dM
	goto Z
bl:
	bR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < dN {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = dN + 1
bx:
	dO = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < dO {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = dO + 1
by:
	dP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dP {
		goto ai
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dQ
	if dQ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ai:
	L = bS
	aj = bR
	dR = b + 64
	dS = 4
	goto bm
bn:
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2
	bT = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dY {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dY + 1
bz:
	dZ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dZ {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dZ + 1
bA:
	d0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d0 {
		goto aj
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d1
	if d1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aj:
	d2 = b + 64
	N = a2
	d3 = 3
	al = bT
	goto bo
bp:
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eb {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eb + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	a3 = 0
	c = m.Env.PyObject_VectorcallMethod(m, g5, b+64, int32(-2147483646), a3)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ec {
		goto ak
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ed
	if ed != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ak:
	if c == 0 {
		cx = a3
		cy = 275
		goto y
	}
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[36])))
	if g7 == 0 {
		goto bC
	}
	g8 = m.G9
	if c == g8 {
		goto al
	}
	g9 = m.G10
	if c == g9 {
		goto al
	}
	ha = m.G5
	if c != ha {
		goto bD
	}
al:
	hb = m.G9
	eg = base.B2i32(c == hb)
bE:
	if eg == 0 {
		hc = m.G1
		hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[37])))
		bU = 0
		he = m.G40
		hf = *(*int32)(unsafe.Add(a, uint32(he)))
		Fn578(m, hf, hd, bU, bU)
		a = m.M
		cx = bU
		cy = 277
		goto y
	}
bC:
	eh = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[28])))
	bV = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[31])))
	hh = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, hg, bV, hh)
	a = m.M
	if am == 0 {
		goto bF
	}
	ei = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ei {
		o = am
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ei + 1
	o = am
am:
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = el + 1
bG:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	O = m.Env.PyObject_VectorcallMethod(m, hm, b+64, int32(-2147483647), bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = O
	em = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < em {
		goto an
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = en
	if en != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
an:
	if O != 0 {
		goto bH
	}
	eo = 0
	bf = e
	bg = eo
	bh = i
	bi = c
	bj = o
	bk = 279
	bl = eo
	bm = bW
	goto a2
bD:
	ee = 0
	ef = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ee <= ef {
		eg = ef
		goto bE
	}
	u = 0
	v = 277
	w = ee
	goto a
bF:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto bI
	}
	hi = m.G16
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_GivenExceptionMatches(m, ej, hj)
	a = m.M
	if hk == 0 {
		cw = a3
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	ek = Fn546(m, bV)
	a = m.M
	if ek == 0 {
		cw = a3
		goto z
	}
	o = ek
	goto am
bH:
	hn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ho = m.G21
	if hn == ho {
		goto bJ
	}
	P = 0
	an = o
	et = -2147483646
	eu = b + 68
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	hp = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hq
	ev = 0
	g = Fn539(m, an, eu, et, ev)
	a = m.M
	if P == ev {
		goto F
	}
	ew = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ew {
		goto F
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ex
	if ex != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
F:
	ey = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ey {
		goto ao
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ez
	if ez != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ao:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eB {
		goto ap
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eC
	if eC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ap:
	if g == 0 {
		cw = eA
		goto z
	}
	eD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eD {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eD + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	eE = 0
	Q = m.Env.PyObject_VectorcallMethod(m, hs, b+64, int32(-2147483646), eE)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		goto aq
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eG
	if eG != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	if Q != 0 {
		goto bM
	}
	u = g
	v = 280
	w = eE
	goto a
bJ:
	bX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ep {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = ep + 1
bN:
	eq = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eq {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eq + 1
bO:
	er = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < er {
		goto ar
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = es
	if es != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ar:
	P = bY
	an = bX
	et = 3
	eu = b + 64
	goto bK
bM:
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eH {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eH + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	ht = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	j = m.Env.PyObject_VectorcallMethod(m, hu, b+64, int32(-2147483646), int32(0))
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eI {
		goto as
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eJ
	if eJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	if j == 0 {
		u = g
		v = 281
		w = Q
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eK {
		goto at
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eL
	if eL != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
at:
	eM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eM {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eM + 1
bQ:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eN
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, hw, b+64, int32(-2147483647), eN)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto au
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	if eP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
au:
	if s == 0 {
		u = g
		v = 283
		w = j
		goto a
	}
	bZ = 283
	eQ = 0
	eR = m.Env.PyObject_Size(m, i)
	a = m.M
	if eR == -1 {
		ce = e
		cf = s
		cg = i
		ch = c
		ci = bZ
		cj = g
		ck = j
		cl = eQ
		goto L
	}
	R = m.Env.PyLong_FromSsize_t(m, eR)
	a = m.M
	if R == 0 {
		ce = e
		cf = s
		cg = i
		ch = c
		ci = bZ
		cj = g
		ck = j
		cl = eQ
		goto L
	}
	eS = 0
	eT = Fn703(m, s, R)
	a = m.M
	if !(eS <= eT) {
		aq = e
		ar = s
		as = i
		at = c
		au = R
		av = bZ
		aw = g
		ax = j
		ay = eS
		az = 0
		goto M
	}
	eU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eU {
		goto av
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eV
	if eV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	eW = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eW {
		goto aw
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eX
	if eX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aw:
	if eT == 0 {
		goto bq
	}
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[43])))
	q = Fn530(m, hy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	if q == 0 {
		u = g
		v = 284
		w = j
		goto a
	}
	hz = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[44])))
	hA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if eZ == 0 {
		goto bR
	}
	hB = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, q, eY)
	a = m.M
	l = hB
bS:
	if l != 0 {
		goto bT
	}
	e0 = 0
	a6 = e
	a7 = g
	a8 = q
	a9 = i
	ba = c
	bb = e0
	bc = 284
	bd = j
	be = e0
	goto O
bR:
	hC = m.Env.PyObject_GetAttr(m, q, eY)
	a = m.M
	l = hC
	goto bS
bT:
	e1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e1 {
		goto ax
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e2
	if e2 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ax:
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e3 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e3 + 1
bU:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	S = m.Env.PyObject_VectorcallMethod(m, hE, b+64, int32(-2147483647), b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e4 {
		goto ay
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e5
	if e5 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	e6 = 284
	if S == 0 {
		e7 = 0
		cm = e
		cn = e7
		co = i
		cp = c
		cq = b0
		cr = e6
		cs = g
		ct = j
		cu = l
		cv = e7
		goto A
	}
	ao = 0
	T = Fn704(m, i, ao, b+124, ao, ao, ao)
	a = m.M
	if T == 0 {
		cm = e
		cn = S
		co = i
		cp = c
		cq = ao
		cr = e6
		cs = g
		ct = j
		cu = l
		cv = 0
		goto A
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e8 {
		goto az
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e9
	if e9 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
az:
	hF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hG = m.G21
	if hF == hG {
		goto bV
	}
	fe = b + 68
	a4 = 0
	ff = -2147483648
	U = l
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	hH = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	if t == 0 {
		fp = a4
		fq = U
		fr = T
		goto bX
	}
	fg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fg {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fg + 1
bY:
	ap = m.Env.PyObject_Vectorcall(m, U, fe, ff, t)
	a = m.M
	Fn513(m, a4)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fh {
		goto aA
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fi
	if fi != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aA:
	fj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fj {
		goto aB
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fk
	if fk != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aB:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fm {
		goto aC
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fn
	if fn != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aC:
	fo = 0
	if ap != 0 {
		goto bt
	}
	fp = fo
	fq = fo
	fr = fl
bX:
	b3 = e
	b4 = fp
	b5 = i
	b6 = c
	b7 = 284
	b8 = g
	b9 = j
	ca = fq
	cb = fr
	goto af
bV:
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fa {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fa + 1
bZ:
	fb = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fb {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = fb + 1
b0:
	fc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fc {
		goto aD
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fd
	if fd != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aD:
	fe = b + 64
	a4 = b2
	ff = 1
	U = b1
	goto bW
bs:
	u = g
	v = 286
	w = j
	goto a
a1:
	cm = aA
	cn = 0
	co = aB
	cp = aC
	cq = aD
	cr = aE
	cs = aF
	ct = aG
	cu = aH
	cv = aI
	goto A
}
func Fn5476(m *base.Module, l0 int32) int32 {
	a := m.M
	var eV, c, eW, br, eX, eY, eZ, bs, bt, ax, aT, bu, bv, bw, bx, by int32
	var bz, aU, e0, e1, e2, e3, aV, bA, aW, bB, e4, bC, aX, e5, bD, e6 int32
	var bE, bF, bG, bH, bI, bJ, bK, aY, s, aj, bL, bM, aZ, e7, e8, Y int32
	var ay, K, e9, fa, bN, bO, fb, bP, bQ, a0, ak, fc, fd, a1, az, a2 int32
	var a3, aA, aB, a4, aC, a5, a6, fe, ff, bR, bS, aD, fg, aE, bT, bU int32
	var fh, bV, bW, fi, aF, bX, fj, bY, fk, bZ, fl, b0, b1, b2, a7, fm int32
	var fn, fo, b3, fp, fq, b4, al, b5, b6, b7, b8, fr, fs, a8, ft, fu int32
	var fv, b9, ca, cb, cc, cd, ce, cf, fw, fx, fy, fz, fA, a9, fB, fC int32
	var fD, fE, ba, fF, fG, cg, fH, fI, t, bb, fJ, ch, ci, fK, fL, fM int32
	var fN, bc, fO, fP, Z, fQ, u, cj, ck, aG, cl, aa, cm, fR, fS, fT int32
	var cn, co, ab, cp, fU, fV, fW, cq, cr, cs, ct, bd, fX, fY, fZ, v int32
	var cu, cv, aH, cw, ac, cx, f0, f1, f2, cy, cz, ad, cA, f3, f4, f5 int32
	var cB, cC, cD, cE, cF, f6, f7, L, cG, f8, cH, ae, cI, f9, ga, gb int32
	var cJ, cK, cL, cM, cN, gc, gd, N, cO, ge, cP, af, cQ, gf, gg, gh int32
	var cR, cS, cT, cU, cV, gi, gj, am, gk, gl, ag, cW, cX, cY, cZ, gm int32
	var gn, gp, c0, c1, c2, be, gq, c3, gr, o, O, q, c4, c5, gs, gt int32
	var gu, c6, c7, gv, gw, gx, c8, c9, gy, gz, gA, da, db, gB, gC, gD int32
	var bf, an, gE, gF, gG, gH, x, gI, ao, gJ, gK, gL, dc, gM, gN, dd int32
	var de, df, dg, aI, y, bg, dh, gO, gP, gQ, ap, gR, gS, gT, gU, z int32
	var gV, aq, gW, gX, gY, di, gZ, g0, dj, dk, dl, dm, dn, g1, g2, do int32
	var g3, P, g4, dp, dq, g5, g6, g7, dr, ds, dt, du, g8, g9, ah, bh int32
	var dv, p, dw, dx, dy, f, dz, dA, dB, g, aJ, dC, dD, ha, b, dE int32
	var dF, hb, hc, dG, dH, A, dI, dJ, dK, hd, he, hf, dL, ar, hg, hh int32
	var hi, hj, w, hk, hl, bi, dM, as, hm, hn, ho, dN, hp, hq, dO, dP int32
	var dQ, dR, r, dS, dT, dU, hr, hs, ht, dV, dW, hu, hv, hw, dX, dY int32
	var hx, hy, hz, dZ, d0, hA, hB, hC, d1, at, hD, hE, hF, hG, B, hH int32
	var au, hI, hJ, hK, d2, hL, hM, d3, d4, d5, d6, C, d7, bj, d8, hN int32
	var hO, hP, av, hQ, hR, hS, hT, D, hU, aw, hV, hW, hX, d9, hY, hZ int32
	var ea, eb, ec, ed, h0, h1, Q, ee, h2, ef, eg, h3, h4, h5, eh, ei int32
	var ej, ek, el, em, en, eo, ai, ep, eq, h6, h7, h8, er, es, et, eu int32
	var ev, ew, R, S, T, ex, E, F, G, H, ey, I, J, aK, aL, aM int32
	var bk, i, j, k, h, l, n, ez, eA, aN, aO, aP, aQ, aR, eB, eC int32
	var U, V, W, X, eD, eE, eF, eG, eH, eI, eJ, bl, bm, eK, eL, h9 int32
	var ia, ib, bn, bo, eM, eN, eO, eP, d, e, ic, eQ, id, ie, bp, eR int32
	var aS, ig, eS, eT, ih, ii, ij, ik, il, im, eU, bq int32
	_, _, _, _, _, _, _, _ = e4, gI, gV, g4, hk, hH, hU, h2
	eV = m.G0
	c = eV - 256
	m.G0 = c
	eW = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[46])))
	if br == 0 {
		goto aa
	}
	if br != l0 {
		goto ab
	}
	bq = 0
s:
	m.G0 = c + 256
	return bq
aa:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bs {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bs + 1
ac:
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[46]))) = l0
	ax = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[47]))) = ax
	aT = 0
	if ax != 0 {
		goto ad
	}
	d = aT
	e = 1
a:
	ic = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[46])))
	if eQ == 0 {
		goto ae
	}
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[47])))
	if d^1|base.B2i32(ie == 0) != 0 {
		aS = eQ
		goto af
	}
	bp = m.G1
	Fn5491(m, bp+64192, e, bp+2520)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[46])))
	if eR == 0 {
		goto e
	}
	aS = eR
af:
	ig = m.G1
	*(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[46]))) = 0
	eS = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eS {
		goto e
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eT
	if eT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
e:
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[46])))
	if im != 0 {
		goto ag
	}
	eU = -1
ah:
	bq = eU
	goto s
ab:
	eX = m.G1
	eY = m.G6
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	m.Env.PyErr_SetString(m, eZ, eX+103719)
	a = m.M
	bq = -1
	goto s
ad:
	bu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bu {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bu + 1
ai:
	bv = m.G1
	bw = m.Env.PyImport_AddModuleRef(m, bv+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[48]))) = bw
	if bw == 0 {
		d = aT
		e = 1
		goto a
	}
	bx = m.G1
	by = m.Env.PyImport_AddModuleRef(m, bx+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[49]))) = by
	if by == 0 {
		d = aT
		e = 1
		goto a
	}
	bz = 0
	aU = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[46])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[48])))
	e2 = m.Env.PyObject_SetAttrString(m, e0, aU+84169, e1)
	a = m.M
	if !(bz <= e2) {
		d = bz
		e = 1
		goto a
	}
	e3 = m.G7
	aV = *(*int32)(unsafe.Add(a, uint32(e3)))
	if aV&-65536 == 51314688 {
		goto aj
	}
	bA = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(aV) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(aV)>>(uint(bA)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aW + 64197
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aW + 46433
	bB = c + 48
	e4 = m.Env.PyOS_snprintf(m, bB, int32(200), aW+68343, c+bA)
	a = m.M
	bC = 1
	aX = 0
	e5 = m.Env.PyErr_WarnEx(m, aX, bB, bC)
	a = m.M
	if e5 < aX {
		d = aX
		e = bC
		goto a
	}
aj:
	bD = 0
	e6 = m.G1
	bE = m.Env.PyTuple_New(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[50]))) = bE
	if bE == 0 {
		d = bD
		e = 1
		goto a
	}
	bF = 0
	bG = m.G1
	bH = m.Env.PyBytes_FromStringAndSize(m, bG+104833, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[51]))) = bH
	if bH == 0 {
		d = bF
		e = 1
		goto a
	}
	bI = 0
	bJ = m.G1
	bK = m.Env.PyUnicode_FromStringAndSize(m, bJ+104833, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[52]))) = bK
	if bK == 0 {
		d = bI
		e = 1
		goto a
	}
	aY = 0
	s = m.Env.PyBytes_FromStringAndSize(m, aY, int32(819))
	a = m.M
	if s == aY {
		d = aY
		e = 1
		goto a
	}
	aj = s + 16
	bL = 0
	bM = bL
	aZ = bL
ak:
	e7 = m.G1
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(e7+424640+aZ))))
	Y = bM
	ay = e8 | 65280
	K = aZ + 1
al:
	if ay&1 == 0 {
		goto am
	}
	e9 = m.G1
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9+424640+K))))
	*(*uint8)(unsafe.Add(a, uint32(aj+Y))) = uint8(fa)
	bN = 1
	aA = Y + bN
	aB = K + bN
an:
	if 819 <= uint32(aA) {
		goto ao
	}
	if ay&512 == 0 {
		bM = aA
		aZ = aB
		goto ak
	}
	Y = aA
	ay = int32(uint32(ay) >> 1)
	K = aB
	goto al
ao:
	if aB != 585 {
		goto ap
	}
	a4 = 0
	aC = a4
	a5 = a4
	a6 = a4
aq:
	fe = m.G1
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(fe+424368+aC))))
	bR = ff & 31
	bS = 0
	aD = m.Env.PyUnicode_DecodeUTF8(m, aj+a5, bR, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aD
	if aD == bS {
		aE = aD
		goto t
	}
	if uint32(a6) < 11 {
		aE = aD
		goto t
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aE = fg
t:
	if aE != 0 {
		goto ar
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bT {
		goto k
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bU
	if bU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	d = 0
	e = 1
	goto a
am:
	bO = K + 2
	fb = m.G1
	bP = fb + 424640 + K
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(bP))))
	a0 = bQ & 255
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(bP+1))))
	if bQ <= -1 {
		goto as
	}
	a1 = bO
	az = ak
	a2 = a0
u:
	a3 = az + 3
	if a3 == 0 {
		goto at
	}
	base.MemoryCopy(m, aj+Y, aj+(Y-(a2+az))+-3, a3)
at:
	aA = a3 + Y
	aB = a1
	goto an
as:
	if !(base.I32_extend8_s(ak) < 0) {
		a1 = bO
		az = ak & 31
		a2 = ak<<2&384 + a0
		goto u
	}
	fc = m.G1
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(fc+424640+K+2))))
	a1 = K + 3
	az = fd
	a2 = ak<<7&16256 + a0
	goto u
v:
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = eO
	e = eP
	goto a
ap:
	h9 = m.G1
	ia = m.G6
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	m.Env.PyErr_SetString(m, ib, h9+67512)
	a = m.M
	bn = 1
	bo = 0
	eM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eM {
		d = bo
		e = bn
		goto a
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eN
	if eN != 0 {
		d = bo
		e = bn
		goto a
	}
	eO = bo
	eP = bn
	goto v
au:
	fi = m.G1
	aF = aj + bV
	bX = m.Env.PyBytes_FromStringAndSize(m, aF, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[53]))) = bX
	if bX == 0 {
		goto h
	}
	fj = m.G1
	bY = m.Env.PyBytes_FromStringAndSize(m, aF+22, int32(42))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[54]))) = bY
	if bY == 0 {
		goto h
	}
	fk = m.G1
	bZ = m.Env.PyBytes_FromStringAndSize(m, aF+64, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[55]))) = bZ
	if bZ == 0 {
		goto h
	}
	fl = m.G1
	b0 = m.Env.PyBytes_FromStringAndSize(m, aF+97, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[56]))) = b0
	if b0 == 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto w
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	a7 = 124
av:
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm+923412+a7)))
	fo = m.Env.PyObject_Hash(m, fn)
	a = m.M
	if fo == -1 {
		goto k
	}
	b3 = a7 + 4
	if b3 != 412 {
		a7 = b3
		goto av
	}
	fp = m.Env.PyErr_Occurred(m)
	a = m.M
	if fp != 0 {
		goto c
	}
	fq = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = fq
	b4 = 1
	al = m.Env.PyTuple_Pack(m, b4, c)
	a = m.M
	if al == 0 {
		goto aw
	}
	b5 = m.G1
	b6 = Fn5477(m, 0, b5+757088, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[57]))) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b7 {
		a8 = b6
		goto ax
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = b8
	if b8 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ay:
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[57])))
	a8 = fs
ax:
	if a8 != 0 {
		b9 = a8
		goto x
	}
aw:
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto az
	}
	d = b4
	e = 1
	goto a
ar:
	fh = m.G1
	*(*int32)(unsafe.Add(a, uint32(fh+923412+aC+124))) = aE
	bV = a5 + bR
	bW = a6 + 1
	if bW != 68 {
		aC = aC + 4
		a5 = bV
		a6 = bW
		goto aq
	}
	goto au
h:
	bl = 1
	bm = 0
	eK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eK {
		d = bm
		e = bl
		goto a
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eL
	if eL == 0 {
		eO = bm
		eP = bl
		goto v
	}
	d = bm
	e = bl
	goto a
c:
	eJ = 1
	d = eJ
	e = eJ
	goto a
x:
	ca = m.G1
	cb = 0
	cc = Fn5477(m, b9, ca+757176, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[58]))) = cc
	if cc == cb {
		goto aA
	}
	cd = m.G1
	ce = 0
	cf = Fn5477(m, ce, cd+757196, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[59]))) = cf
	if cf != 0 {
		goto aB
	}
aA:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw != 0 {
		goto c
	}
aB:
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx != 0 {
		goto c
	}
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy != 0 {
		goto c
	}
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[60])))
	if fA == 0 {
		goto aC
	}
	a9 = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[46])))
	fC = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[61])))
	fD = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[62])))
	fE = m.Env.PyObject_SetAttr(m, fB, fC, fD)
	a = m.M
	if fE < 0 {
		goto c
	}
aC:
	ba = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ba == 0 {
		goto c
	}
	fF = m.G1
	fG = m.Env.PyDict_GetItemString(m, ba, fF+64197)
	a = m.M
	if fG != 0 {
		goto aD
	}
	cg = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[46])))
	fI = m.Env.PyDict_SetItemString(m, ba, cg+64197, fH)
	a = m.M
	if fI < 0 {
		goto c
	}
aD:
	t = m.G1
	bb = m.G11
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[63]))) = bb
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[64]))) = bb
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[65]))) = bb
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[66]))) = t + 923804
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[67]))) = t + 923748
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[68]))) = t + 923736
	fJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fJ
	ch = 1
	ci = m.Env.PyTuple_FromArray(m, c+48, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[69]))) = ci
	if ci != 0 {
		goto aE
	}
	d = ch
	e = 1
	goto a
az:
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[57])))
	b9 = fv
	goto x
aE:
	fK = Fn5478(m)
	a = m.M
	if fK < 0 {
		goto c
	}
	fL = Fn5479(m)
	a = m.M
	if fL < 0 {
		goto c
	}
	fM = Fn5480(m)
	a = m.M
	if fM < 0 {
		goto c
	}
	fN = Fn5481(m)
	a = m.M
	if fN < 0 {
		goto c
	}
	bc = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fP
	Z = 1
	fQ = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[72])))
	u = Fn5482(m, fQ, c+48, 2)
	a = m.M
	if u == 0 {
		d = Z
		e = 3
		goto a
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[71])))
	aG = 3
	cl = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[70])))
	aa = Fn5483(m, u, cl)
	a = m.M
	if aa == 0 {
		I = aG
		J = u
		goto f
	}
	cm = 0
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[47])))
	fT = m.Env.PyDict_SetItem(m, fS, cl, aa)
	a = m.M
	if fT < cm {
		E = aa
		F = aG
		G = cm
		H = u
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cn {
		goto y
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = co
	if co != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
y:
	ab = Fn5483(m, u, ck)
	a = m.M
	if ab == 0 {
		I = aG
		J = u
		goto f
	}
	cp = 0
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[47])))
	fW = m.Env.PyDict_SetItem(m, fV, ck, ab)
	a = m.M
	if fW < cp {
		E = ab
		F = aG
		G = cp
		H = u
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cq {
		goto z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cr
	if cr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
z:
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cs {
		goto A
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ct
	if ct != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	bd = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[75])))
	v = Fn5482(m, fZ, c+48, 2)
	a = m.M
	if v != 0 {
		goto aF
	}
	d = Z
	e = 4
	goto a
i:
	if W == 0 {
		goto l
	}
	eD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eD {
		goto l
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eE
	if eE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
l:
	if X == 0 {
		goto m
	}
	eF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eF {
		goto m
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eG
	if eG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
m:
	if V == 0 {
		d = Z
		e = U
		goto a
	}
	eH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eH {
		d = Z
		e = U
		goto a
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eI
	if eI != 0 {
		d = Z
		e = U
		goto a
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	d = Z
	e = U
	goto a
B:
	eB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eB {
		U = aO
		V = aP
		W = aQ
		X = aR
		goto i
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eC
	if eC != 0 {
		U = aO
		V = aP
		W = aQ
		X = aR
		goto i
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	U = aO
	V = aP
	W = aQ
	X = aR
	goto i
b:
	ez = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ez {
		goto C
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eA
	if eA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	if i == 0 {
		U = j
		V = k
		W = l
		X = n
		goto i
	}
	aN = i
	aO = j
	aP = k
	aQ = l
	aR = n
	goto B
j:
	bk = 0
	i = bk
	j = aK
	k = aL
	h = aM
	l = bk
	n = bk
	goto b
f:
	aK = I
	aL = 0
	aM = J
	goto j
d:
	ey = 0
	i = E
	j = F
	k = G
	h = H
	l = ey
	n = ey
	goto b
aF:
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[74])))
	aH = 4
	cw = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[73])))
	ac = Fn5483(m, v, cw)
	a = m.M
	if ac == 0 {
		I = aH
		J = v
		goto f
	}
	cx = 0
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[47])))
	f2 = m.Env.PyDict_SetItem(m, f1, cw, ac)
	a = m.M
	if f2 < cx {
		E = ac
		F = aH
		G = cx
		H = v
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cy {
		goto D
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cz
	if cz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
D:
	ad = Fn5483(m, v, cv)
	a = m.M
	if ad == 0 {
		I = aH
		J = v
		goto f
	}
	cA = 0
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[47])))
	f5 = m.Env.PyDict_SetItem(m, f4, cv, ad)
	a = m.M
	if f5 < cA {
		E = ad
		F = aH
		G = cA
		H = v
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cB {
		goto E
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC
	if cC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
E:
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cD {
		goto F
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cE
	if cE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	cF = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[77])))
	L = Fn5482(m, f7, c+48, 1)
	a = m.M
	if L == 0 {
		d = 1
		e = 6
		goto a
	}
	cG = 6
	f8 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[76])))
	ae = Fn5483(m, L, cH)
	a = m.M
	if ae == 0 {
		I = cG
		J = L
		goto f
	}
	cI = 0
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[47])))
	gb = m.Env.PyDict_SetItem(m, ga, cH, ae)
	a = m.M
	if gb < cI {
		E = ae
		F = cG
		G = cI
		H = L
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cJ {
		goto G
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cK
	if cK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	cL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cL {
		goto H
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cM
	if cM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	cN = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[79])))
	N = Fn5482(m, gd, c+48, 1)
	a = m.M
	if N == 0 {
		d = 1
		e = 7
		goto a
	}
	cO = 7
	ge = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[78])))
	af = Fn5483(m, N, cP)
	a = m.M
	if af == 0 {
		I = cO
		J = N
		goto f
	}
	cQ = 0
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[47])))
	gh = m.Env.PyDict_SetItem(m, gg, cP, af)
	a = m.M
	if gh < cQ {
		E = af
		F = cO
		G = cQ
		H = N
		goto d
	}
	cR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cR {
		goto I
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cS
	if cS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
I:
	cT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cT {
		goto J
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cU
	if cU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	cV = 9
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[74])))
	am = Fn5484(m, gj)
	a = m.M
	if am == 0 {
		d = 1
		e = cV
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gl
	ag = Fn5485(m, am, c+52, -2147483647)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cW {
		goto K
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cX
	if cX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
K:
	if ag == 0 {
		d = 1
		e = cV
		goto a
	}
	cY = 0
	cZ = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[47])))
	gn = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[80])))
	gp = m.Env.PyDict_SetItem(m, gm, gn, ag)
	a = m.M
	if !(cY <= gp) {
		aK = 9
		aL = cY
		aM = ag
		goto j
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c0 {
		goto L
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c1
	if c1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
L:
	c2 = 0
	be = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[50])))
	c3 = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[81])))
	gr = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[82])))
	o = Fn5486(m, c2, gq, c3, c3, gr)
	a = m.M
	if o == 0 {
		d = 1
		e = 12
		goto a
	}
	O = 13
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		aK = O
		aL = c2
		aM = o
		goto j
	}
	c4 = 0
	c5 = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[83])))
	gt = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[84])))
	gu = m.Env.PyDict_SetItem(m, q, gs, gt)
	a = m.M
	if gu < c4 {
		R = O
		S = c4
		T = q
		goto g
	}
	c6 = 0
	c7 = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[85])))
	gw = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[86])))
	gx = m.Env.PyDict_SetItem(m, q, gv, gw)
	a = m.M
	if gx < c6 {
		R = O
		S = c6
		T = q
		goto g
	}
	c8 = 0
	c9 = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[87])))
	gz = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[88])))
	gA = m.Env.PyDict_SetItem(m, q, gy, gz)
	a = m.M
	if gA < c8 {
		R = O
		S = c8
		T = q
		goto g
	}
	da = 0
	db = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[89])))
	gC = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[90])))
	gD = m.Env.PyDict_SetItem(m, q, gB, gC)
	a = m.M
	if gD < da {
		R = O
		S = da
		T = q
		goto g
	}
	bf = 0
	an = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[91])))
	gF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[82])))
	gG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[47])))
	gH = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[92])))
	x = Fn5487(m, an+757008, bf, gE, gF, gG, gH)
	a = m.M
	if x == bf {
		R = O
		S = bf
		T = q
		goto g
	}
	gI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = q
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
	if ao == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	gJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gK = m.G11
	gL = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[93])))
	if gJ != gK {
		goto aG
	}
	gM = m.Env.PyDict_SetItem(m, o, dc, x)
	a = m.M
	dd = gM
aH:
	de = 0
	if dd < de {
		E = x
		F = O
		G = de
		H = o
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < df {
		goto M
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dg
	if dg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	aI = 19
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		I = aI
		J = o
		goto f
	}
	bg = 0
	dh = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[89])))
	gP = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[90])))
	gQ = m.Env.PyDict_SetItem(m, y, gO, gP)
	a = m.M
	if gQ < bg {
		E = y
		F = aI
		G = bg
		H = o
		goto d
	}
	ap = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[94])))
	gS = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[82])))
	gT = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[47])))
	gU = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[95])))
	z = Fn5487(m, ap+757024, 8, gR, gS, gT, gU)
	a = m.M
	if z == 0 {
		E = y
		F = aI
		G = bg
		H = o
		goto d
	}
	gV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = y
	aq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aq {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aq + 1
	if aq == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	gW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gX = m.G11
	gY = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[96])))
	if gW != gX {
		goto aI
	}
	gZ = m.Env.PyDict_SetItem(m, o, di, z)
	a = m.M
	dj = gZ
aJ:
	dk = 0
	if dj < dk {
		R = aI
		S = dk
		T = z
		goto g
	}
	dl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dl {
		goto N
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dm
	if dm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	dn = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[50])))
	g2 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[81])))
	do = 12
	g3 = m.G8
	P = Fn5488(m, g3, g2, g1, o)
	a = m.M
	if P == 0 {
		I = do
		J = o
		goto f
	}
	g4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	dp = 0
	dq = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[47])))
	g6 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[81])))
	g7 = m.Env.PyDict_SetItem(m, g5, g6, P)
	a = m.M
	if g7 < dp {
		R = do
		S = dp
		T = P
		goto g
	}
	dr = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dr {
		goto O
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ds
	if ds != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
O:
	dt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dt {
		goto P
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = du
	if du != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[81])))
	ah = Fn5484(m, g9)
	a = m.M
	if ah != 0 {
		goto aK
	}
	d = 1
	e = 26
	goto a
g:
	ex = 0
	i = ex
	j = R
	k = S
	h = o
	l = T
	n = ex
	goto b
aG:
	gN = m.Env.PyObject_SetItem(m, o, dc, x)
	a = m.M
	dd = gN
	goto aH
aI:
	g0 = m.Env.PyObject_SetItem(m, o, di, z)
	a = m.M
	dj = g0
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ah
	bh = 0
	dv = 26
	p = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if p == bh {
		aK = dv
		aL = bh
		aM = ah
		goto j
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dw {
		goto Q
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dx
	if dx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Q:
	dy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dy {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = dy + 1
aL:
	f = Fn5489(m, p)
	a = m.M
	if f == 0 {
		dz = 0
		i = dz
		j = dv
		k = bh
		h = p
		l = p
		n = dz
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dA {
		goto R
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dB
	if dB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
R:
	g = Fn5490(m, f)
	a = m.M
	if g != 0 {
		goto aM
	}
	et = f
	eu = 26
	ev = p
aN:
	ew = 0
	aN = et
	aO = eu
	aP = ew
	aQ = ev
	aR = ew
	goto B
aM:
	aJ = 26
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[97])))
	ha = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[82])))
	b = Fn5486(m, g, f, dD, dD, ha)
	a = m.M
	if b == 0 {
		dE = 0
		i = f
		j = aJ
		k = dE
		h = g
		l = p
		n = dE
		goto b
	}
	if f == p {
		goto aO
	}
	dF = 0
	hb = m.G1
	hc = m.Env.PyDict_SetItemString(m, b, hb+84701, p)
	a = m.M
	if hc < dF {
		i = f
		j = aJ
		k = dF
		h = g
		l = p
		n = b
		goto b
	}
aO:
	dG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dG {
		goto S
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dH
	if dH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		dI = 0
		i = f
		j = 27
		k = dI
		h = g
		l = dI
		n = b
		goto b
	}
	dJ = 0
	dK = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[98])))
	he = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[99])))
	hf = m.Env.PyDict_SetItem(m, A, hd, he)
	a = m.M
	if !(dJ <= hf) {
		i = f
		j = 27
		k = dJ
		h = g
		l = A
		n = b
		goto b
	}
	dL = 0
	ar = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[100])))
	hh = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[82])))
	hi = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[47])))
	hj = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[101])))
	w = Fn5487(m, ar+757040, dL, hg, hh, hi, hj)
	a = m.M
	if w == 0 {
		i = f
		j = 27
		k = dL
		h = g
		l = A
		n = b
		goto b
	}
	hk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	hl = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(w)+64)) = bi
	dM = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dM {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dM + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(w)+76)) = A
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < as {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = as + 1
	if as == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hn = m.G11
	ho = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[93])))
	if hm != hn {
		goto aQ
	}
	hp = m.Env.PyDict_SetItem(m, b, dN, w)
	a = m.M
	dO = hp
aR:
	dP = 0
	if dP <= dO {
		goto aS
	}
	i = f
	j = 27
	k = w
	h = g
	l = dP
	n = b
	goto b
aQ:
	hq = m.Env.PyObject_SetItem(m, b, dN, w)
	a = m.M
	dO = hq
	goto aR
aS:
	dQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dQ {
		goto T
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dR
	if dR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
T:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		dS = 0
		i = f
		j = 30
		k = dS
		h = g
		l = dS
		n = b
		goto b
	}
	dT = 0
	dU = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[83])))
	hs = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[84])))
	ht = m.Env.PyDict_SetItem(m, r, hr, hs)
	a = m.M
	if !(dT <= ht) {
		i = f
		j = 30
		k = r
		h = g
		l = dT
		n = b
		goto b
	}
	dV = 0
	dW = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[85])))
	hv = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[86])))
	hw = m.Env.PyDict_SetItem(m, r, hu, hv)
	a = m.M
	if !(dV <= hw) {
		i = f
		j = 30
		k = r
		h = g
		l = dV
		n = b
		goto b
	}
	dX = 0
	dY = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[87])))
	hy = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[88])))
	hz = m.Env.PyDict_SetItem(m, r, hx, hy)
	a = m.M
	if !(dX <= hz) {
		i = f
		j = 30
		k = r
		h = g
		l = dX
		n = b
		goto b
	}
	dZ = 0
	d0 = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[89])))
	hB = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[90])))
	hC = m.Env.PyDict_SetItem(m, r, hA, hB)
	a = m.M
	if !(dZ <= hC) {
		i = f
		j = 30
		k = r
		h = g
		l = dZ
		n = b
		goto b
	}
	d1 = 0
	at = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[102])))
	hE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[82])))
	hF = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[47])))
	hG = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[103])))
	B = Fn5487(m, at+757056, d1, hD, hE, hF, hG)
	a = m.M
	if B == 0 {
		i = f
		j = 30
		k = r
		h = g
		l = d1
		n = b
		goto b
	}
	hH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = r
	au = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < au {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = au + 1
	if au == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hJ = m.G11
	hK = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[104])))
	if hI != hJ {
		goto aT
	}
	hL = m.Env.PyDict_SetItem(m, b, d2, B)
	a = m.M
	d3 = hL
aU:
	d4 = 0
	if d4 <= d3 {
		goto aV
	}
	i = f
	j = 30
	k = d4
	h = g
	l = B
	n = b
	goto b
aT:
	hM = m.Env.PyObject_SetItem(m, b, d2, B)
	a = m.M
	d3 = hM
	goto aU
aV:
	d5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d5 {
		goto U
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d6
	if d6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
U:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		d7 = 0
		i = f
		j = 34
		k = d7
		h = g
		l = d7
		n = b
		goto b
	}
	bj = 0
	d8 = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[89])))
	hO = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[90])))
	hP = m.Env.PyDict_SetItem(m, C, hN, hO)
	a = m.M
	if !(bj <= hP) {
		i = f
		j = 34
		k = bj
		h = g
		l = C
		n = b
		goto b
	}
	av = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[105])))
	hR = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[82])))
	hS = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[47])))
	hT = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[106])))
	D = Fn5487(m, av+757072, 8, hQ, hR, hS, hT)
	a = m.M
	if D == 0 {
		i = f
		j = 34
		k = bj
		h = g
		l = C
		n = b
		goto b
	}
	hU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = C
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
	if aw == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hW = m.G11
	hX = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[96])))
	if hV != hW {
		goto aW
	}
	hY = m.Env.PyDict_SetItem(m, b, d9, D)
	a = m.M
	ea = hY
aX:
	eb = 0
	if eb <= ea {
		goto aY
	}
	i = f
	j = 34
	k = D
	h = g
	l = eb
	n = b
	goto b
aW:
	hZ = m.Env.PyObject_SetItem(m, b, d9, D)
	a = m.M
	ea = hZ
	goto aX
aY:
	ec = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ec {
		goto V
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ed
	if ed != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
V:
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[97])))
	Q = Fn5488(m, g, h1, f, b)
	a = m.M
	if Q == 0 {
		ee = 0
		i = f
		j = aJ
		k = ee
		h = g
		l = ee
		n = b
		goto b
	}
	h2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	ef = 0
	eg = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[47])))
	h4 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[97])))
	h5 = m.Env.PyDict_SetItem(m, h3, h4, Q)
	a = m.M
	if h5 < ef {
		i = f
		j = aJ
		k = Q
		h = g
		l = ef
		n = b
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eh {
		goto W
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ei
	if ei != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
W:
	ej = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ej {
		goto X
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ek
	if ek != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
X:
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < el {
		goto Y
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = em
	if em != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	en = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < en {
		goto Z
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eo
	if eo != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		goto c
	}
	ep = 0
	eq = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[47])))
	h7 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[107])))
	h8 = m.Env.PyDict_SetItem(m, h6, h7, ai)
	a = m.M
	if !(ep <= h8) {
		et = ai
		eu = 1
		ev = ep
		goto aN
	}
	er = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < er {
		goto e
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = es
	if es != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto e
ae:
	ih = m.Env.PyErr_Occurred(m)
	a = m.M
	if ih != 0 {
		goto e
	}
	ii = m.G1
	ij = m.G3
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	m.Env.PyErr_SetString(m, ik, ii+64192)
	a = m.M
	goto e
ag:
	eU = 0
	goto ah
}
func Fn6179(m *base.Module, l0 int32) int32 {
	a := m.M
	var eB, p, eC, bt, eD, eE, eF, bu, bv, aC, aV, bw, bx, by, bz, bA int32
	var bB, aW, eG, eH, eI, eJ, aX, bC, aY, bD, eK, bE, aZ, eL, bF, eM int32
	var bG, bH, bI, bJ, bK, bL, bM, a0, A, ab, bN, bO, a1, eN, eO, W int32
	var aD, R, eP, eQ, bP, bQ, eR, bR, bS, a2, ac, eS, eT, a3, aE, a4 int32
	var a5, aF, aG, a6, aH, a7, a8, eU, eV, bT, bU, aI, eW, aJ, bV, bW int32
	var eX, bX, bY, eY, X, bZ, eZ, b0, b1, e0, b2, e1, b3, e2, b4, e3 int32
	var b5, b6, b7, a9, e4, e5, e6, b8, e7, b9, ad, ca, cb, cc, cd, e8 int32
	var e9, ce, fa, fb, fc, fd, ba, fe, ff, fg, fh, bb, fi, fj, cf, fk int32
	var fl, G, bc, fm, fn, fo, ae, fp, fq, cg, Y, bd, ch, fr, fs, ft int32
	var ci, cj, ck, fu, fv, S, cl, fw, cm, Z, cn, fx, fy, fz, co, cp int32
	var cq, cr, fA, fB, w, cs, aK, d, ct, cu, n, be, bf, bg, bh, cv int32
	var cw, cx, cy, fC, b, cz, fD, fE, cA, cB, z, cC, af, cD, fF, fG int32
	var fH, cE, cF, fI, fJ, fK, cG, cH, fL, fM, fN, cI, fO, fP, fQ, ag int32
	var fR, fS, fT, fU, D, fV, fW, bi, cJ, ah, fX, fY, fZ, cK, f0, f1 int32
	var cL, cM, cN, bj, H, cO, f2, f3, f4, ai, f5, f6, f7, f8, I, f9 int32
	var aj, ga, gb, gc, cP, gd, ge, cQ, cR, cS, cT, J, cU, cV, gf, gg int32
	var gh, ak, gi, gj, gk, gl, K, gm, al, gn, gp, gq, cW, gr, gs, cX int32
	var cY, cZ, c0, gt, gu, T, gv, c1, gw, gx, gy, c2, c3, c4, c5, c6 int32
	var c7, c8, c9, gz, gA, x, da, j, db, dc, dd, o, de, df, dg, gB int32
	var c, gC, gD, dh, di, am, B, dj, gE, gF, gG, dk, gH, gI, gJ, dl int32
	var gK, gL, gM, an, gN, gO, gP, gQ, E, gR, gS, bk, dm, ao, gT, gU int32
	var gV, dn, gW, gX, do, dp, dq, dr, L, ds, dt, gY, gZ, g0, ap, g1 int32
	var g2, g3, g4, N, g5, aq, g6, g7, g8, du, g9, ha, dv, dw, dx, bl int32
	var O, dy, hb, hc, hd, ar, he, hf, hg, hh, P, hi, as, hj, hk, hl int32
	var dz, hm, hn, dA, dB, dC, dD, ho, hp, U, hq, dE, dF, hr, hs, ht int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, hu, hv, y, dO, dP, C, dQ, dR int32
	var F, bm, dS, hw, hx, Q, dT, hy, hz, dU, dV, dW, hA, hB, V, dX int32
	var hC, dY, dZ, hD, hE, hF, d0, d1, d2, d3, d4, d5, d6, d7, aa, d8 int32
	var hG, hH, hI, d9, ea, eb, ec, ed, ee, q, r, s, t, u, v, ef int32
	var eg, e, f, g, h, i, eh, ei, at, au, av, aw, aL, aM, aN, aO int32
	var ej, ek, ax, ay, az, aP, aQ, aR, el, em, aA, aB, aS, aT, en, eo int32
	var ep, bn, bo, eq, er, hJ, hK, hL, bp, bq, es, et, eu, ev, k, l int32
	var hM, ew, hN, hO, br, ex, aU, hP, ey, ez, hQ, hR, hS, hT, hU, hV int32
	var eA, bs int32
	_, _, _, _, _, _, _, _, _, _ = eK, fV, f9, gm, gv, gR, g5, hi, hq, hC
	eB = m.G0
	p = eB - 256
	m.G0 = p
	eC = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[108])))
	if bt == 0 {
		goto aa
	}
	if bt != l0 {
		goto ab
	}
	bs = 0
q:
	m.G0 = p + 256
	return bs
aa:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bu {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bu + 1
ac:
	bv = m.G1
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[108]))) = l0
	aC = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[109]))) = aC
	aV = 0
	if aC != 0 {
		goto ad
	}
	k = aV
	l = 1
a:
	hM = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[108])))
	if ew == 0 {
		goto ae
	}
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[109])))
	if k^1|base.B2i32(hO == 0) != 0 {
		aU = ew
		goto af
	}
	br = m.G1
	Fn6191(m, br+15773, l, br+1413)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[108])))
	if ex == 0 {
		goto d
	}
	aU = ex
af:
	hP = m.G1
	*(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[108]))) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ey {
		goto d
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ez
	if ez != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
d:
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[108])))
	if hV != 0 {
		goto ag
	}
	eA = -1
ah:
	bs = eA
	goto q
ab:
	eD = m.G1
	eE = m.G6
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	m.Env.PyErr_SetString(m, eF, eD+100251)
	a = m.M
	bs = -1
	goto q
ad:
	bw = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bw {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bw + 1
ai:
	bx = m.G1
	by = m.Env.PyImport_AddModuleRef(m, bx+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[110]))) = by
	if by == 0 {
		k = aV
		l = 1
		goto a
	}
	bz = m.G1
	bA = m.Env.PyImport_AddModuleRef(m, bz+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[111]))) = bA
	if bA == 0 {
		k = aV
		l = 1
		goto a
	}
	bB = 0
	aW = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[108])))
	eH = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[110])))
	eI = m.Env.PyObject_SetAttrString(m, eG, aW+84169, eH)
	a = m.M
	if !(bB <= eI) {
		k = bB
		l = 1
		goto a
	}
	eJ = m.G7
	aX = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if aX&-65536 == 51314688 {
		goto aj
	}
	bC = 16
	*(*int32)(unsafe.Add(a, uint32(p+32))) = int32(uint32(aX) >> 24)
	*(*int32)(unsafe.Add(a, uint32(p+36))) = int32(uint32(aX)>>(uint(bC)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 64424509443
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aY + 15778
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = aY + 46433
	bD = p + 48
	eK = m.Env.PyOS_snprintf(m, bD, int32(200), aY+68343, p+bC)
	a = m.M
	bE = 1
	aZ = 0
	eL = m.Env.PyErr_WarnEx(m, aZ, bD, bE)
	a = m.M
	if eL < aZ {
		k = aZ
		l = bE
		goto a
	}
aj:
	bF = 0
	eM = m.G1
	bG = m.Env.PyTuple_New(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[112]))) = bG
	if bG == 0 {
		k = bF
		l = 1
		goto a
	}
	bH = 0
	bI = m.G1
	bJ = m.Env.PyBytes_FromStringAndSize(m, bI+104833, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[113]))) = bJ
	if bJ == 0 {
		k = bH
		l = 1
		goto a
	}
	bK = 0
	bL = m.G1
	bM = m.Env.PyUnicode_FromStringAndSize(m, bL+104833, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[114]))) = bM
	if bM == 0 {
		k = bK
		l = 1
		goto a
	}
	a0 = 0
	A = m.Env.PyBytes_FromStringAndSize(m, a0, int32(1249))
	a = m.M
	if A == a0 {
		k = a0
		l = 1
		goto a
	}
	ab = A + 16
	bN = 0
	bO = bN
	a1 = bN
ak:
	eN = m.G1
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(eN+437920+a1))))
	W = bO
	aD = eO | 65280
	R = a1 + 1
al:
	if aD&1 == 0 {
		goto am
	}
	eP = m.G1
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(eP+437920+R))))
	*(*uint8)(unsafe.Add(a, uint32(ab+W))) = uint8(eQ)
	bP = 1
	aF = W + bP
	aG = R + bP
an:
	if 1249 <= uint32(aF) {
		goto ao
	}
	if aD&512 == 0 {
		bO = aF
		a1 = aG
		goto ak
	}
	W = aF
	aD = int32(uint32(aD) >> 1)
	R = aG
	goto al
ao:
	if aG != 927 {
		goto ap
	}
	a6 = 0
	aH = a6
	a7 = a6
	a8 = a6
aq:
	eU = m.G1
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(eU+437664+aH))))
	bT = eV & 511
	bU = 0
	aI = m.Env.PyUnicode_DecodeUTF8(m, ab+a7, bT, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = aI
	if aI == bU {
		aJ = aI
		goto r
	}
	if uint32(a8) < 13 {
		aJ = aI
		goto r
	}
	m.Env.PyUnicode_InternInPlace(m, p+48)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(p)+48))
	aJ = eW
r:
	if aJ != 0 {
		goto ar
	}
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bV {
		goto g
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bW
	if bW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	k = 0
	l = 1
	goto a
am:
	bQ = R + 2
	eR = m.G1
	bR = eR + 437920 + R
	bS = int32(*(*int8)(unsafe.Add(a, uint32(bR))))
	a2 = bS & 255
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(bR+1))))
	if bS <= -1 {
		goto as
	}
	a3 = bQ
	aE = ac
	a4 = a2
s:
	a5 = aE + 3
	if a5 == 0 {
		goto at
	}
	base.MemoryCopy(m, ab+W, ab+(W-(a4+aE))+-3, a5)
at:
	aF = a5 + W
	aG = a3
	goto an
as:
	if !(base.I32_extend8_s(ac) < 0) {
		a3 = bQ
		aE = ac & 31
		a4 = ac<<2&384 + a2
		goto s
	}
	eS = m.G1
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(eS+437920+R+2))))
	a3 = R + 3
	aE = eT
	a4 = ac<<7&16256 + a2
	goto s
t:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	k = eu
	l = ev
	goto a
ap:
	hJ = m.G1
	hK = m.G6
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	m.Env.PyErr_SetString(m, hL, hJ+67512)
	a = m.M
	bp = 1
	bq = 0
	es = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < es {
		k = bq
		l = bp
		goto a
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = et
	if et != 0 {
		k = bq
		l = bp
		goto a
	}
	eu = bq
	ev = bp
	goto t
au:
	eY = m.G1
	X = ab + bX
	bZ = m.Env.PyBytes_FromStringAndSize(m, X, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[115]))) = bZ
	if bZ == 0 {
		goto f
	}
	eZ = m.G1
	b0 = 22
	b1 = m.Env.PyBytes_FromStringAndSize(m, X+b0, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[116]))) = b1
	if b1 == 0 {
		goto f
	}
	e0 = m.G1
	b2 = m.Env.PyBytes_FromStringAndSize(m, X+44, int32(37))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[117]))) = b2
	if b2 == 0 {
		goto f
	}
	e1 = m.G1
	b3 = m.Env.PyBytes_FromStringAndSize(m, X+81, int32(37))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[118]))) = b3
	if b3 == 0 {
		goto f
	}
	e2 = m.G1
	b4 = m.Env.PyBytes_FromStringAndSize(m, X+118, int32(30))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[119]))) = b4
	if b4 == 0 {
		goto f
	}
	e3 = m.G1
	b5 = m.Env.PyBytes_FromStringAndSize(m, X+148, int32(65))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[120]))) = b5
	if b5 == 0 {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b6 {
		goto u
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b7
	if b7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	a9 = 116
av:
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4+928916+a9)))
	e6 = m.Env.PyObject_Hash(m, e5)
	a = m.M
	if e6 == -1 {
		goto g
	}
	b8 = a9 + 4
	if b8 != 396 {
		a9 = b8
		goto av
	}
	e7 = m.G8
	*(*int32)(unsafe.Add(a, uint32(p))) = e7
	b9 = 1
	ad = m.Env.PyTuple_Pack(m, b9, p)
	a = m.M
	if ad == 0 {
		goto aw
	}
	ca = m.G1
	cb = Fn6180(m, 0, ca+768256, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[121]))) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cc {
		ce = cb
		goto ax
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cd
	if cd != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ay:
	e8 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[121])))
	ce = e9
ax:
	if ce != 0 {
		goto v
	}
aw:
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa == 0 {
		goto v
	}
	k = b9
	l = 1
	goto a
ar:
	eX = m.G1
	*(*int32)(unsafe.Add(a, uint32(eX+928916+aH+116))) = aJ
	bX = a7 + bT
	bY = a8 + 1
	if bY != 64 {
		aH = aH + 4
		a7 = bX
		a8 = bY
		goto aq
	}
	goto au
f:
	bn = 1
	bo = 0
	eq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eq {
		k = bo
		l = bn
		goto a
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = er
	if er == 0 {
		eu = bo
		ev = bn
		goto t
	}
	k = bo
	l = bn
	goto a
v:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb != 0 {
		goto e
	}
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[122])))
	if fd == 0 {
		goto az
	}
	ba = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[108])))
	ff = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[123])))
	fg = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[124])))
	fh = m.Env.PyObject_SetAttr(m, fe, ff, fg)
	a = m.M
	if fh < 0 {
		goto e
	}
az:
	bb = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bb == 0 {
		goto e
	}
	fi = m.G1
	fj = m.Env.PyDict_GetItemString(m, bb, fi+15778)
	a = m.M
	if fj != 0 {
		goto aA
	}
	cf = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[108])))
	fl = m.Env.PyDict_SetItemString(m, bb, cf+15778, fk)
	a = m.M
	if fl < 0 {
		goto e
	}
aA:
	G = m.G1
	bc = m.G11
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[125]))) = bc
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[126]))) = bc
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[127]))) = bc
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[128]))) = G + 929284
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[129]))) = G + 929248
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[130]))) = G + 929244
	fm = Fn6181(m)
	a = m.M
	if fm < 0 {
		goto e
	}
	fn = Fn6182(m)
	a = m.M
	if fn < 0 {
		goto e
	}
	fo = Fn6183(m)
	a = m.M
	if fo < 0 {
		goto e
	}
	ae = 1
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[131])))
	cg = 0
	Y = Fn6184(m, fq, cg, cg)
	a = m.M
	if Y != 0 {
		goto aB
	}
	k = ae
	l = 3
	goto a
e:
	ep = 1
	k = ep
	l = ep
	goto a
aB:
	bd = 0
	ch = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[109])))
	fs = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[132])))
	ft = m.Env.PyDict_SetItem(m, fr, fs, Y)
	a = m.M
	if bd <= ft {
		goto aC
	}
	be = Y
	bf = 3
	bg = bd
	bh = 0
w:
	cv = 0
	q = be
	r = bf
	s = cv
	t = bg
	u = bh
	v = cv
c:
	ef = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ef {
		goto x
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eg
	if eg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if t == 0 {
		at = r
		au = s
		av = u
		aw = v
		goto h
	}
	e = r
	f = s
	g = t
	h = u
	i = v
b:
	eh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eh {
		at = e
		au = f
		av = h
		aw = i
		goto h
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ei
	if ei != 0 {
		at = e
		au = f
		av = h
		aw = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	at = e
	au = f
	av = h
	aw = i
h:
	if av == 0 {
		ax = at
		ay = au
		az = aw
		goto i
	}
	aL = at
	aM = au
	aN = av
	aO = aw
aD:
	ej = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ej {
		ax = aL
		ay = aM
		az = aO
		goto i
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ek
	if ek != 0 {
		ax = aL
		ay = aM
		az = aO
		goto i
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ax = aL
	ay = aM
	az = aO
i:
	if az == 0 {
		aA = ax
		aB = ay
		goto j
	}
	aP = ax
	aQ = ay
	aR = az
aE:
	el = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < el {
		aA = aP
		aB = aQ
		goto j
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = em
	if em != 0 {
		aA = aP
		aB = aQ
		goto j
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	aA = aP
	aB = aQ
j:
	if aB == 0 {
		k = ae
		l = aA
		goto a
	}
	aS = aA
	aT = aB
aF:
	en = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < en {
		k = ae
		l = aS
		goto a
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eo
	if eo != 0 {
		k = ae
		l = aS
		goto a
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	k = ae
	l = aS
	goto a
y:
	ee = 0
	q = eb
	r = ec
	s = ee
	t = ed
	u = ee
	v = cn
	goto c
aG:
	cw = 0
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[133])))
	fC = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[134])))
	b = Fn6188(m, n, d, cy, cy, fC, cw)
	a = m.M
	if b != 0 {
		goto aH
	}
	q = w
	r = aK
	s = cw
	t = n
	u = d
	v = 0
	goto c
aC:
	ci = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ci {
		goto z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cj
	if cj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	ck = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[136])))
	S = Fn6184(m, fv, p+48, 1)
	a = m.M
	if S == 0 {
		k = 1
		l = 4
		goto a
	}
	cl = 4
	fw = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[135])))
	Z = Fn6185(m, S, cm)
	a = m.M
	if Z == 0 {
		be = S
		bf = cl
		bg = bd
		bh = 0
		goto w
	}
	cn = 0
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[109])))
	fz = m.Env.PyDict_SetItem(m, fy, cm, Z)
	a = m.M
	if !(cn <= fz) {
		eb = S
		ec = cl
		ed = Z
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < co {
		goto A
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cp
	if cp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
A:
	cq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cq {
		goto B
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cr
	if cr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
B:
	fA = m.G16
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = fB
	w = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if w == 0 {
		k = 1
		l = 7
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cs {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cs + 1
aI:
	aK = 7
	d = Fn6186(m, w)
	a = m.M
	if d == 0 {
		eb = w
		ec = aK
		ed = w
		goto y
	}
	ct = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ct {
		goto C
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cu
	if cu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	n = Fn6187(m, d)
	a = m.M
	if n != 0 {
		goto aG
	}
	be = w
	bf = aK
	bg = 0
	bh = d
	goto w
aH:
	if d == w {
		goto aJ
	}
	cz = 0
	fD = m.G1
	fE = m.Env.PyDict_SetItemString(m, b, fD+84701, w)
	a = m.M
	if fE < cz {
		q = w
		r = aK
		s = cz
		t = n
		u = d
		v = b
		goto c
	}
aJ:
	cA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cA {
		goto D
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cB
	if cB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		e = 8
		f = 0
		g = n
		h = d
		i = b
		goto b
	}
	cC = 0
	af = 8
	cD = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[137])))
	fG = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[138])))
	fH = m.Env.PyDict_SetItem(m, z, fF, fG)
	a = m.M
	if fH < cC {
		q = z
		r = af
		s = cC
		t = n
		u = d
		v = b
		goto c
	}
	cE = 0
	cF = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[139])))
	fJ = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[140])))
	fK = m.Env.PyDict_SetItem(m, z, fI, fJ)
	a = m.M
	if fK < cE {
		q = z
		r = af
		s = cE
		t = n
		u = d
		v = b
		goto c
	}
	cG = 0
	cH = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[141])))
	fM = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[142])))
	fN = m.Env.PyDict_SetItem(m, z, fL, fM)
	a = m.M
	if fN < cG {
		q = z
		r = af
		s = cG
		t = n
		u = d
		v = b
		goto c
	}
	cI = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[143])))
	fP = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[144])))
	fQ = m.Env.PyDict_SetItem(m, z, fO, fP)
	a = m.M
	if !(0 <= fQ) {
		q = z
		r = af
		s = 0
		t = n
		u = d
		v = b
		goto c
	}
	ag = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[145])))
	fS = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[134])))
	fT = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[109])))
	fU = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[146])))
	D = Fn6189(m, ag+768160, fR, fS, fT, fU)
	a = m.M
	if D == 0 {
		q = z
		r = af
		s = 0
		t = n
		u = d
		v = b
		goto c
	}
	fV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	fW = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = bi
	cJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cJ {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cJ + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = z
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ah {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ah + 1
	if ah == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ah
	if ah != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	fX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fY = m.G11
	fZ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[148])))
	if fX != fY {
		goto aL
	}
	f0 = m.Env.PyDict_SetItem(m, b, cK, D)
	a = m.M
	cL = f0
aM:
	if 0 <= cL {
		goto aN
	}
	e = 8
	f = D
	g = n
	h = d
	i = b
	goto b
aL:
	f1 = m.Env.PyObject_SetItem(m, b, cK, D)
	a = m.M
	cL = f1
	goto aM
aN:
	cM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cM {
		goto E
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cN
	if cN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	bj = 15
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		e = bj
		f = 0
		g = n
		h = d
		i = b
		goto b
	}
	cO = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[143])))
	f3 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[149])))
	f4 = m.Env.PyDict_SetItem(m, H, f2, f3)
	a = m.M
	if f4 < 0 {
		e = bj
		f = H
		g = n
		h = d
		i = b
		goto b
	}
	ai = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[150])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[134])))
	f7 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[109])))
	f8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[151])))
	I = Fn6189(m, ai+768176, f5, f6, f7, f8)
	a = m.M
	if I == 0 {
		e = bj
		f = H
		g = n
		h = d
		i = b
		goto b
	}
	f9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = H
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aj {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
	if aj == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aj
	if aj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gb = m.G11
	gc = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[152])))
	if ga != gb {
		goto aO
	}
	gd = m.Env.PyDict_SetItem(m, b, cP, I)
	a = m.M
	cQ = gd
aP:
	cR = 0
	if cR <= cQ {
		goto aQ
	}
	q = I
	r = 15
	s = cR
	t = n
	u = d
	v = b
	goto c
aO:
	ge = m.Env.PyObject_SetItem(m, b, cP, I)
	a = m.M
	cQ = ge
	goto aP
aQ:
	cS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cS {
		goto F
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cT
	if cT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
F:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		e = 18
		f = 0
		g = n
		h = d
		i = b
		goto b
	}
	cU = 18
	cV = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[143])))
	gg = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[149])))
	gh = m.Env.PyDict_SetItem(m, J, gf, gg)
	a = m.M
	if !(0 <= gh) {
		q = J
		r = cU
		s = 0
		t = n
		u = d
		v = b
		goto c
	}
	ak = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[153])))
	gj = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[134])))
	gk = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[109])))
	gl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[154])))
	K = Fn6189(m, ak+768192, gi, gj, gk, gl)
	a = m.M
	if K == 0 {
		q = J
		r = cU
		s = 0
		t = n
		u = d
		v = b
		goto c
	}
	gm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = J
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al + 1
	if al == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gp = m.G11
	gq = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[155])))
	if gn != gp {
		goto aR
	}
	gr = m.Env.PyDict_SetItem(m, b, cW, K)
	a = m.M
	cX = gr
aS:
	if 0 <= cX {
		goto aT
	}
	e = 18
	f = K
	g = n
	h = d
	i = b
	goto b
aR:
	gs = m.Env.PyObject_SetItem(m, b, cW, K)
	a = m.M
	cX = gs
	goto aS
aT:
	cY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cY {
		goto G
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cZ
	if cZ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	c0 = 7
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[133])))
	T = Fn6190(m, n, gu, d, b)
	a = m.M
	if T == 0 {
		e = c0
		f = 0
		g = n
		h = d
		i = b
		goto b
	}
	gv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	c1 = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[109])))
	gx = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[133])))
	gy = m.Env.PyDict_SetItem(m, gw, gx, T)
	a = m.M
	if gy < 0 {
		e = c0
		f = T
		g = n
		h = d
		i = b
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c2 {
		goto H
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c3
	if c3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
H:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c4 {
		goto I
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c5
	if c5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
I:
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c6 {
		goto J
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c7
	if c7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c8 {
		goto K
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c9
	if c9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	gz = m.G16
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = gA
	x = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if x == 0 {
		k = 1
		l = 23
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < da {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = da + 1
aU:
	j = Fn6186(m, x)
	a = m.M
	if j == 0 {
		db = 0
		e = 23
		f = db
		g = x
		h = x
		i = db
		goto b
	}
	dc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dc {
		goto L
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dd
	if dd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
L:
	o = Fn6187(m, j)
	a = m.M
	if o == 0 {
		aL = 23
		aM = 0
		aN = x
		aO = j
		goto aD
	}
	de = 23
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[156])))
	gB = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[134])))
	c = Fn6188(m, o, j, dg, dg, gB, 0)
	a = m.M
	if c == 0 {
		e = de
		f = 0
		g = o
		h = x
		i = j
		goto b
	}
	if j == x {
		goto aV
	}
	gC = m.G1
	gD = m.Env.PyDict_SetItemString(m, c, gC+84701, x)
	a = m.M
	if gD < 0 {
		e = de
		f = c
		g = o
		h = x
		i = j
		goto b
	}
aV:
	dh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dh {
		goto M
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = di
	if di != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	am = 24
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		e = am
		f = c
		g = o
		h = 0
		i = j
		goto b
	}
	dj = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[157])))
	gF = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[138])))
	gG = m.Env.PyDict_SetItem(m, B, gE, gF)
	a = m.M
	if gG < 0 {
		e = am
		f = c
		g = o
		h = B
		i = j
		goto b
	}
	dk = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[158])))
	gI = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[140])))
	gJ = m.Env.PyDict_SetItem(m, B, gH, gI)
	a = m.M
	if gJ < 0 {
		e = am
		f = c
		g = o
		h = B
		i = j
		goto b
	}
	dl = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[143])))
	gL = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[144])))
	gM = m.Env.PyDict_SetItem(m, B, gK, gL)
	a = m.M
	if gM < 0 {
		e = am
		f = c
		g = o
		h = B
		i = j
		goto b
	}
	an = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[159])))
	gO = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[134])))
	gP = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[109])))
	gQ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[160])))
	E = Fn6189(m, an+768208, gN, gO, gP, gQ)
	a = m.M
	if E == 0 {
		e = am
		f = c
		g = o
		h = B
		i = j
		goto b
	}
	gR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	gS = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = bk
	dm = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dm {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dm + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(E)+76)) = B
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ao + 1
	if ao == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ao
	if ao != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	gT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gU = m.G11
	gV = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[148])))
	if gT != gU {
		goto aX
	}
	gW = m.Env.PyDict_SetItem(m, c, dn, E)
	a = m.M
	do = gW
aY:
	dp = 0
	if dp <= do {
		goto aZ
	}
	q = E
	r = 24
	s = c
	t = o
	u = dp
	v = j
	goto c
aX:
	gX = m.Env.PyObject_SetItem(m, c, dn, E)
	a = m.M
	do = gX
	goto aY
aZ:
	dq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dq {
		goto N
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dr
	if dr != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		e = 28
		f = c
		g = o
		h = 0
		i = j
		goto b
	}
	ds = 28
	dt = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[143])))
	gZ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[149])))
	g0 = m.Env.PyDict_SetItem(m, L, gY, gZ)
	a = m.M
	if !(0 <= g0) {
		q = L
		r = ds
		s = c
		t = o
		u = 0
		v = j
		goto c
	}
	ap = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[162])))
	g2 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[134])))
	g3 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[109])))
	g4 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[163])))
	N = Fn6189(m, ap+768224, g1, g2, g3, g4)
	a = m.M
	if N == 0 {
		q = L
		r = ds
		s = c
		t = o
		u = 0
		v = j
		goto c
	}
	g5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = L
	aq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aq {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aq + 1
	if aq == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aq
	if aq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g7 = m.G11
	g8 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[152])))
	if g6 != g7 {
		goto a0
	}
	g9 = m.Env.PyDict_SetItem(m, c, du, N)
	a = m.M
	dv = g9
a1:
	if 0 <= dv {
		goto a2
	}
	e = 28
	f = c
	g = o
	h = N
	i = j
	goto b
a0:
	ha = m.Env.PyObject_SetItem(m, c, du, N)
	a = m.M
	dv = ha
	goto a1
a2:
	dw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dw {
		goto O
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dx
	if dx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	bl = 31
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		e = bl
		f = c
		g = o
		h = 0
		i = j
		goto b
	}
	dy = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[143])))
	hc = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[149])))
	hd = m.Env.PyDict_SetItem(m, O, hb, hc)
	a = m.M
	if hd < 0 {
		e = bl
		f = c
		g = o
		h = O
		i = j
		goto b
	}
	ar = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[164])))
	hf = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[134])))
	hg = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[109])))
	hh = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[165])))
	P = Fn6189(m, ar+768240, he, hf, hg, hh)
	a = m.M
	if P == 0 {
		e = bl
		f = c
		g = o
		h = O
		i = j
		goto b
	}
	hi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = O
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < as {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = as + 1
	if as == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	hj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hk = m.G11
	hl = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[155])))
	if hj != hk {
		goto a3
	}
	hm = m.Env.PyDict_SetItem(m, c, dz, P)
	a = m.M
	dA = hm
a4:
	dB = 0
	if dB <= dA {
		goto a5
	}
	q = P
	r = 31
	s = c
	t = o
	u = dB
	v = j
	goto c
a3:
	hn = m.Env.PyObject_SetItem(m, c, dz, P)
	a = m.M
	dA = hn
	goto a4
a5:
	dC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dC {
		goto P
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dD
	if dD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
P:
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[156])))
	U = Fn6190(m, o, hp, j, c)
	a = m.M
	if U == 0 {
		e = 23
		f = c
		g = o
		h = 0
		i = j
		goto b
	}
	hq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	dE = 0
	dF = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[109])))
	hs = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[156])))
	ht = m.Env.PyDict_SetItem(m, hr, hs, U)
	a = m.M
	if !(dE <= ht) {
		q = U
		r = 23
		s = c
		t = o
		u = dE
		v = j
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dG {
		goto Q
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dH
	if dH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
Q:
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dI {
		goto R
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dJ
	if dJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	dK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dK {
		goto S
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dL
	if dL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	dM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dM {
		goto T
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dN
	if dN != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	hu = m.G48
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = hv
	y = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if y == 0 {
		k = 1
		l = 36
		goto a
	}
	dO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dO {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dO + 1
a6:
	dP = 0
	C = Fn6186(m, y)
	a = m.M
	if C == 0 {
		e = 36
		f = 0
		g = y
		h = dP
		i = y
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dQ {
		goto U
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dR
	if dR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	F = Fn6187(m, C)
	a = m.M
	if F == 0 {
		aP = 36
		aQ = C
		aR = y
		goto aE
	}
	bm = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[166])))
	hw = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[134])))
	hx = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[167])))
	Q = Fn6188(m, F, C, dS, dS, hw, hx)
	a = m.M
	if Q == 0 {
		e = 36
		f = C
		g = F
		h = dP
		i = y
		goto b
	}
	if C == y {
		goto a7
	}
	dT = 0
	hy = m.G1
	hz = m.Env.PyDict_SetItemString(m, Q, hy+84701, y)
	a = m.M
	if !(dT <= hz) {
		q = Q
		r = 36
		s = C
		t = F
		u = dT
		v = y
		goto c
	}
a7:
	dU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dU {
		goto V
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dV
	if dV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	dW = 36
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[166])))
	V = Fn6190(m, F, hB, C, Q)
	a = m.M
	if V == 0 {
		dX = 0
		q = Q
		r = dW
		s = C
		t = F
		u = dX
		v = dX
		goto c
	}
	hC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	dY = 0
	dZ = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[109])))
	hE = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[166])))
	hF = m.Env.PyDict_SetItem(m, hD, hE, V)
	a = m.M
	if hF < dY {
		q = Q
		r = dW
		s = C
		t = F
		u = dY
		v = V
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d0 {
		goto W
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d1
	if d1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
W:
	d2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d2 {
		goto X
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d3
	if d3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
X:
	d4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d4 {
		goto Y
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d5
	if d5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Y:
	d6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d6 {
		goto Z
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d7
	if d7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Z:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		goto e
	}
	d8 = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[109])))
	hH = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[168])))
	hI = m.Env.PyDict_SetItem(m, hG, hH, aa)
	a = m.M
	if !(0 <= hI) {
		aS = 1
		aT = aa
		goto aF
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d9 {
		goto d
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ea
	if ea != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto d
ae:
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ != 0 {
		goto d
	}
	hR = m.G1
	hS = m.G3
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	m.Env.PyErr_SetString(m, hT, hR+15773)
	a = m.M
	goto d
ag:
	eA = 0
	goto ah
}
func Fn7038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f8, b, ci, f9, aX, cj, bE, ck, bF, cl, ga, gb, bG, cm, bH, cn int32
	var aY, gc, gd, ge, gf, gg, co, bI, bJ, cp, gh, cq, cr, bK, aa, ab int32
	var gi, gj, gk, gl, cs, h, y, ct, gm, gn, cu, gp, gq, gr, e, j int32
	var cv, gs, gt, cw, gu, gv, gw, f, cx, cy, gx, gy, cz, d, cA, cB int32
	var aC, cC, cD, gz, gA, bL, i, cE, cF, aZ, gB, cG, gC, cH, gD, gE int32
	var ac, cI, gF, g, cJ, cK, cL, c, cM, cN, gG, L, cO, gH, gI, F int32
	var cP, cQ, cR, cS, cT, bM, gJ, gK, gL, gM, cU, cV, cW, cX, cY, gN int32
	var cZ, gO, c0, gP, gQ, C, c1, gR, gS, gT, gU, c2, c3, c4, a0, gV int32
	var a1, c5, gW, gX, c6, c7, c8, c9, da, gY, gZ, g0, g1, db, g2, dc int32
	var g3, g4, N, dd, de, df, dg, dh, di, a2, g5, a3, dj, g6, g7, dk int32
	var g8, dl, g9, dm, ha, hb, D, ad, hc, hd, he, hf, dn, do, dp, dq int32
	var dr, hg, bN, hh, hi, hj, hk, ae, k, ds, dt, hl, hm, a4, B, du int32
	var dv, dw, hn, ho, dx, dy, dz, a5, hp, dA, hq, bO, a6, a7, a8, dB int32
	var a9, A, aD, O, P, hr, hs, dC, ht, bP, dD, bQ, dE, bR, dF, bS int32
	var dG, dH, hu, hv, hw, dI, dJ, aE, dK, J, dL, bT, dM, hx, hy, z int32
	var dN, dO, dP, dQ, dR, hz, hA, Q, dS, dT, hB, dU, hC, dV, hD, hE int32
	var R, dW, bU, dX, dY, dZ, d0, d1, d2, hF, hG, hH, d3, d4, d5, d6 int32
	var d7, d8, d9, G, ea, eb, ec, ed, ee, hI, hJ, S, ef, eg, hK, bV int32
	var hL, bW, eh, ei, ba, x, hM, hN, ej, hO, ek, hP, hQ, E, hR, hS int32
	var hT, hU, el, em, en, eo, ep, eq, hV, hW, hX, hY, hZ, h0, h1, h2 int32
	var h3, af, h4, h5, ag, er, es, et, eu, h6, bX, h7, aF, ev, ew, h8 int32
	var h9, ia, ex, ey, ib, bY, ic, aG, ez, eA, id, ie, ig, eB, H, ih int32
	var ii, bZ, b0, eC, eD, eE, eF, T, eG, eH, ah, b1, ij, ik, U, eI int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, b2, I, il, im, b3, b4 int32
	var eT, eU, eV, eW, ai, eX, V, eY, eZ, in, W, e0, e1, e2, e3, e4 int32
	var e5, e6, e7, e8, e9, fa, fb, fc, fd, aj, ak, al, fe, ff, fg, fh int32
	var fi, fj, fk, fl, fm, fn, bb, bc, bd, be, bf, bg, bh, fo, fp, fq int32
	var bi, am, an, ao, ap, aq, ar, as, fr, fs, bj, bk, bl, bm, bn, X int32
	var ft, fu, fv, fw, fx, fy, fz, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, fA, fB, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, Y, by, fC int32
	var fD, fE, fF, fG, fH, Z, l, n, o, p, q, r, s, t, u, v int32
	var w, fI, at, K, au, av, aw, ax, ay, az, aA, aB, fJ, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, bz, fZ, f0, bA int32
	var f1, f2, aU, bB, io, ip, iq, bC, f3, f4, bD, f5, f6, f7, aV, aW int32
	var ir int64
	_, _ = ge, iq
	f8 = m.G0
	b = f8 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ci = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f9
	ir = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ir
	if l3 == 0 {
		goto J
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto e
	}
	if aX == 0 {
		goto J
	}
	cj = l1 + l2<<2
	switch l2 {
	case 0:
		goto aG
	case 1:
		goto K
	case 2:
		goto aH
	default:
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aY + 54747
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY + 21920
	gc = m.G12
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, aY+104287, b)
	a = m.M
f:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bD == 0 {
		goto m
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < f5 {
		goto m
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = f6
	if f6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
m:
	f7 = m.G1
	Fn6920(m, f7+54706, 102, f7+1271)
	a = m.M
	aV = b
	aW = 0
g:
	m.G0 = aV + 80
	return aW
e:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bC == 0 {
		goto f
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < f3 {
		goto f
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = f4
	if f4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bB + 54747
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bB + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bB + 21920
	io = m.G12
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = m.Env.PyErr_Format(m, ip, bB+104287, b+32)
	a = m.M
	goto e
aJ:
	aU = aa + 2
	goto d
aK:
	aU = aa + 3
	goto d
h:
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ct = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gm = m.G11
	gn = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[171])))
	if ct == gm {
		goto aL
	}
	gp = m.G33
	if ct != gp {
		goto aM
	}
aL:
	gq = Fn7031(m, y, cu)
	a = m.M
	e = gq
aN:
	j = 0
	if e != 0 {
		goto aO
	}
	fH = 103
aP:
	Z = 0
	l = Z
	n = b
	o = Z
	p = Z
	q = e
	r = Z
	s = j
	t = fH
	u = Z
	v = Z
	w = Z
a:
	fI = m.G1
	Fn6920(m, fI+54706, t, fI+1271)
	a = m.M
	at = l
	K = n
	au = o
	av = p
	aw = q
	ax = r
	ay = s
	az = u
	aA = v
	aB = w
L:
	if aw == 0 {
		goto n
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fJ {
		goto n
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fK
	if fK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	if ax == 0 {
		goto o
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fL {
		goto o
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fM
	if fM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
o:
	if at == 0 {
		goto p
	}
	fN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fN {
		goto p
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fO
	if fO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
p:
	if aB == 0 {
		goto q
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fP {
		goto q
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fQ
	if fQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
q:
	if aA == 0 {
		goto r
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fR {
		goto r
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fS
	if fS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
r:
	if az == 0 {
		goto s
	}
	fT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fT {
		goto s
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fU
	if fU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
s:
	if au == 0 {
		goto t
	}
	fV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fV {
		goto t
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fW
	if fW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
t:
	if av == 0 {
		goto u
	}
	fX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fX {
		goto u
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fY
	if fY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	bz = *(*int32)(unsafe.Add(a, uint32(K)+56))
	if bz == 0 {
		goto v
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fZ {
		goto v
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f0
	if f0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
v:
	bA = *(*int32)(unsafe.Add(a, uint32(K)+60))
	if bA == 0 {
		aV = K
		aW = ay
		goto g
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < f1 {
		aV = K
		aW = ay
		goto g
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = f2
	if f2 != 0 {
		aV = K
		aW = ay
		goto g
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	aV = K
	aW = ay
	goto g
M:
	co = (2 - l2) & 3
	if co == 0 {
		bK = l2
		goto aQ
	}
	bI = l2
	bJ = b + 56 + l2<<2
	cp = co
aR:
	gh = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if gh == 0 {
		aU = bI
		goto d
	}
	cq = bI + 1
	cr = cp + -1
	if cr != 0 {
		bI = cq
		bJ = bJ + 4
		cp = cr
		goto aR
	}
	bK = cq
aQ:
	if uint32(l2+1) < 3 {
		goto h
	}
	aa = bK
	ab = b + 56 + bK<<2
aS:
	gi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if gi == 0 {
		aU = aa
		goto d
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if gj != 0 {
		goto aT
	}
	aU = aa + 1
	goto d
aG:
	gf = m.G1
	gg = Fn7021(m, l3, cj, b+64, b+56, l2, aX, gf+54747)
	a = m.M
	if gg < 0 {
		goto e
	}
	goto M
J:
	if l2 != 2 {
		goto aI
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cm {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cm + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cn {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cn + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bH
	goto h
K:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cl {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cl + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bF
	ga = m.G1
	gb = Fn7021(m, l3, cj, b+64, b+56, l2, aX, ga+54747)
	a = m.M
	if gb < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto M
aH:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ck {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ck + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bE
	goto K
aT:
	gk = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if gk == 0 {
		goto aJ
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if gl == 0 {
		goto aK
	}
	cs = aa + 4
	if cs != 2 {
		aa = cs
		ab = ab + 16
		goto aS
	}
	goto h
aM:
	gr = m.Env.PyObject_GetItem(m, y, cu)
	a = m.M
	e = gr
	goto aN
aO:
	cv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gs = m.G11
	gt = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[172])))
	if cv == gs {
		goto aY
	}
	gu = m.G33
	if cv != gu {
		goto aZ
	}
aY:
	gv = Fn7031(m, y, cw)
	a = m.M
	f = gv
a0:
	if f != 0 {
		goto a1
	}
	fH = 104
	goto aP
aZ:
	gw = m.Env.PyObject_GetItem(m, y, cw)
	a = m.M
	f = gw
	goto a0
a1:
	cx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cx {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cx + 1
a2:
	cy = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	cz = 0
	d = m.Env.PyObject_VectorcallMethod(m, gy, b+64, int32(-2147483646), cz)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cA {
		goto N
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cB
	if cB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
N:
	if d == 0 {
		aC = 0
		l = aC
		n = b
		o = aC
		p = cz
		q = e
		r = f
		s = j
		t = 105
		u = aC
		v = aC
		w = aC
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cC {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cC + 1
a3:
	cD = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	bL = 0
	i = m.Env.PyObject_VectorcallMethod(m, gA, b+64, int32(-2147483646), bL)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cE {
		goto O
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cF
	if cF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if i == 0 {
		aZ = 0
		l = d
		n = b
		o = aZ
		p = bL
		q = e
		r = f
		s = j
		t = 106
		u = aZ
		v = aZ
		w = aZ
		goto a
	}
	gB = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[176])))
	gC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gC)+72))
	if cH == 0 {
		goto a4
	}
	gD = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, h, cG)
	a = m.M
	ac = gD
a5:
	if ac != 0 {
		goto a6
	}
	fE = 0
	fF = bL
a7:
	fG = 0
	l = d
	n = b
	o = fE
	p = fF
	q = e
	r = f
	s = j
	t = 108
	u = fG
	v = fG
	w = i
	goto a
a4:
	gE = m.Env.PyObject_GetAttr(m, h, cG)
	a = m.M
	ac = gE
	goto a5
a6:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	gF = m.G11
	g = Fn6918(m, gF, b+68, -2147483647)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cJ {
		goto P
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cK
	if cK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
P:
	if g == 0 {
		fE = cI
		fF = 0
		goto a7
	}
	cL = 0
	c = m.Env.PyList_New(m, cL)
	a = m.M
	if c == 0 {
		cM = 0
		l = d
		n = b
		o = cM
		p = cL
		q = e
		r = f
		s = j
		t = 109
		u = cM
		v = g
		w = i
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cN {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cN + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	gG = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[177])))
	if L != 0 {
		goto a9
	}
	cT = h
ba:
	bM = 0
	b5 = d
	b6 = cT
	b7 = b
	b8 = bM
	b9 = e
	ca = f
	cb = j
	cc = 111
	cd = c
	ce = g
	cf = i
	cg = bM
	ch = bM
bb:
	if b6 == 0 {
		bo = b5
		bp = b7
		bq = b8
		br = b9
		bs = ca
		bt = cb
		bu = cc
		bv = cd
		bw = ce
		bx = cf
		Y = cg
		by = ch
		goto w
	}
	aH = b5
	aI = b6
	aJ = b7
	aK = b8
	aL = b9
	aM = ca
	aN = cb
	aO = cc
	aP = cd
	aQ = ce
	aR = cf
	aS = cg
	aT = ch
Q:
	fA = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fA {
		bo = aH
		bp = aJ
		bq = aK
		br = aL
		bs = aM
		bt = aN
		bu = aO
		bv = aP
		bw = aQ
		bx = aR
		Y = aS
		by = aT
		goto w
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fB
	if fB != 0 {
		bo = aH
		bp = aJ
		bq = aK
		br = aL
		bs = aM
		bt = aN
		bu = aO
		bv = aP
		bw = aQ
		bx = aR
		Y = aS
		by = aT
		goto w
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	bo = aH
	bp = aJ
	bq = aK
	br = aL
	bs = aM
	bt = aN
	bu = aO
	bv = aP
	bw = aQ
	bx = aR
	Y = aS
	by = aT
w:
	if Y == 0 {
		goto x
	}
	fC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fC {
		goto x
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fD
	if fD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
x:
	l = bo
	n = bp
	o = by
	p = bq
	q = br
	r = bs
	s = bt
	t = bu
	u = bv
	v = bw
	w = bx
	goto a
bc:
	gJ = m.G9
	if F == gJ {
		goto R
	}
	gK = m.G10
	if F == gK {
		goto R
	}
	gL = m.G5
	if F != gL {
		goto bd
	}
R:
	gM = m.G9
	cW = base.B2i32(F == gM)
be:
	cX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cX {
		goto S
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cY
	if cY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	if cW == 0 {
		goto bf
	}
	gN = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[178])))
	gO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if c0 == 0 {
		goto bg
	}
	gP = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, h, cZ)
	a = m.M
	C = gP
bh:
	if C != 0 {
		goto bi
	}
	c1 = 0
	l = d
	n = b
	o = c1
	p = c1
	q = e
	r = f
	s = j
	t = 112
	u = c
	v = g
	w = i
	goto a
a9:
	cO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cO {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cO + 1
bj:
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[179])))
	F = m.Env.PyObject_VectorcallMethod(m, gI, b+64, int32(-2147483647), L)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cP {
		goto T
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	cR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cR {
		goto U
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cS
	if cS != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
U:
	if F != 0 {
		goto bc
	}
	cT = 0
	goto ba
V:
	b5 = d
	b6 = fv
	b7 = b
	b8 = fx
	b9 = e
	ca = f
	cb = j
	cc = fy
	cd = c
	ce = g
	cf = i
	cg = fz
	ch = fw
	goto bb
i:
	if X == 0 {
		goto y
	}
	ft = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ft {
		goto y
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fu
	if fu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	fv = bn
	fw = bj
	fx = bk
	fy = bl
	fz = bm
	goto V
j:
	fr = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fr {
		bj = am
		bk = an
		bl = ao
		bm = aq
		bn = ar
		X = as
		goto i
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fs
	if fs != 0 {
		bj = am
		bk = an
		bl = ao
		bm = aq
		bn = ar
		X = as
		goto i
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	bj = am
	bk = an
	bl = ao
	bm = aq
	bn = ar
	X = as
	goto i
W:
	bi = 0
	am = fo
	an = bi
	ao = fp
	ap = fq
	aq = bi
	ar = bi
	as = bi
	goto j
bd:
	cU = 0
	cV = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if cU <= cV {
		cW = cV
		goto be
	}
	fo = cU
	fp = 111
	fq = F
	goto W
z:
	if bb == 0 {
		bj = bc
		bk = bd
		bl = be
		bm = bf
		bn = bg
		X = bh
		goto i
	}
	am = bc
	an = bd
	ao = be
	ap = bb
	aq = bf
	ar = bg
	as = bh
	goto j
X:
	fn = 0
	bb = fi
	bc = fn
	bd = fn
	be = fj
	bf = fk
	bg = fl
	bh = fm
	goto z
Y:
	fh = 0
	fi = fe
	fj = ff
	fk = fh
	fl = fg
	fm = fh
	goto X
k:
	g1 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[180])))
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	if dc == 0 {
		goto bk
	}
	g3 = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, h, db)
	a = m.M
	N = g3
bl:
	if N != 0 {
		goto bm
	}
	dd = 0
	l = d
	n = b
	o = dd
	p = dd
	q = e
	r = f
	s = j
	t = 119
	u = c
	v = g
	w = i
	goto a
Z:
	c8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c8 {
		goto aa
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c9
	if c9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	if c7 == 0 {
		goto k
	}
	da = 0
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[181])))
	g0 = m.Env.PyDict_SetItem(m, g, gZ, e)
	a = m.M
	if da <= g0 {
		goto k
	}
	l = d
	n = b
	o = 0
	p = da
	q = e
	r = f
	s = j
	t = 115
	u = c
	v = g
	w = i
	goto a
bf:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gV = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[171])))
	if c4 <= a0 {
		goto ab
	}
	if a0 <= c4>>1 {
		goto ab
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < c5 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = c5 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a0 + 1
	gW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(gW+a0<<2))) = a1
	goto k
bg:
	gQ = m.Env.PyObject_GetAttr(m, h, cZ)
	a = m.M
	C = gQ
	goto bh
bi:
	gR = m.G9
	if C == gR {
		goto ac
	}
	gS = m.G10
	if C == gS {
		goto ac
	}
	gT = m.G5
	if C != gT {
		goto bo
	}
ac:
	gU = m.G9
	c7 = base.B2i32(C == gU)
	goto Z
bo:
	c2 = 0
	c3 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if c2 <= c3 {
		c7 = c3
		goto Z
	}
	fe = C
	ff = 112
	fg = c2
	goto Y
ab:
	gX = m.Env.PyList_Append(m, c, a1)
	a = m.M
	if gX != -1 {
		goto k
	}
	c6 = 0
	l = d
	n = b
	o = c6
	p = c6
	q = e
	r = f
	s = j
	t = 117
	u = c
	v = g
	w = i
	goto a
bk:
	g4 = m.Env.PyObject_GetAttr(m, h, db)
	a = m.M
	N = g4
	goto bl
bm:
	de = 0
	df = m.Env.PySequence_Contains(m, N, f)
	a = m.M
	if !(de <= df) {
		fo = de
		fp = 119
		fq = N
		goto W
	}
	dg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dg {
		goto ad
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dh
	if dh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ad:
	if df != 0 {
		goto ae
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g5 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[182])))
	if di <= a2 {
		goto af
	}
	if a2 <= di>>1 {
		goto af
	}
	dj = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dj {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dj + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a2 + 1
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(g6+a2<<2))) = a3
ae:
	g8 = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[183])))
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if dm == 0 {
		goto bq
	}
	ha = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, h, dl)
	a = m.M
	D = ha
br:
	ad = 0
	if D != 0 {
		goto bs
	}
	l = d
	n = b
	o = 0
	p = ad
	q = e
	r = f
	s = j
	t = 124
	u = c
	v = g
	w = i
	goto a
af:
	g7 = m.Env.PyList_Append(m, c, a3)
	a = m.M
	if g7 != -1 {
		goto ae
	}
	dk = 0
	l = d
	n = b
	o = dk
	p = dk
	q = e
	r = f
	s = j
	t = 120
	u = c
	v = g
	w = i
	goto a
bq:
	hb = m.Env.PyObject_GetAttr(m, h, dl)
	a = m.M
	D = hb
	goto br
bs:
	hc = m.G9
	if D == hc {
		goto ag
	}
	hd = m.G10
	if D == hd {
		goto ag
	}
	he = m.G5
	if D != he {
		goto bt
	}
ag:
	hf = m.G9
	dp = base.B2i32(D == hf)
bu:
	dq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dq {
		goto ah
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dr
	if dr != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ah:
	if dp == 0 {
		goto ai
	}
	hg = m.G5
	if d == hg {
		goto ai
	}
	bN = 0
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[184])))
	hj = m.Env.PyDict_SetItem(m, g, hi, d)
	a = m.M
	if bN <= hj {
		x = bN
		goto b
	}
	l = d
	n = b
	o = bN
	p = 0
	q = e
	r = f
	s = j
	t = 125
	u = c
	v = g
	w = i
	goto a
bt:
	dn = 0
	do = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if dn <= do {
		dp = do
		goto bu
	}
	fe = D
	ff = 124
	fg = dn
	goto Y
c:
	Fn6904(m, aj)
	a = m.M
	fi = k
	fj = 127
	fk = ae
	fl = ak
	fm = al
	goto X
aj:
	aj = fc
	ak = fd
	al = 0
	goto c
b:
	hM = m.G5
	if i == hM {
		goto A
	}
	hN = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[185])))
	hO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(hO)+72))
	if ek == 0 {
		goto bv
	}
	hP = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, h, ej)
	a = m.M
	E = hP
bw:
	if E != 0 {
		goto bx
	}
	l = d
	n = b
	o = x
	p = ad
	q = e
	r = f
	s = j
	t = 133
	u = c
	v = g
	w = i
	goto a
ai:
	hk = m.G5
	if d == hk {
		x = 0
		goto b
	}
	ae = 0
	k = m.Env.PyList_New(m, ae)
	a = m.M
	if k == ae {
		aj = ae
		ak = ae
		al = ae
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ds {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ds + 1
by:
	dt = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	a4 = 0
	B = m.Env.PyObject_VectorcallMethod(m, hm, b+64, int32(-2147483646), a4)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < du {
		goto ak
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dv
	if dv != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ak:
	if B == 0 {
		fc = a4
		fd = 0
		goto aj
	}
	dw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hn = m.G32
	if dw == hn {
		goto bz
	}
	ho = m.G31
	if dw != ho {
		goto bA
	}
bz:
	dx = *(*int32)(unsafe.Add(a, uint32(B)))
	if dx <= 1073741823 {
		goto bB
	}
	a9 = 0
	A = B
	aD = 0
B:
	O = 0
	P = a9
bC:
	if aD != 0 {
		goto bD
	}
	hr = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hs = m.G32
	dC = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if hr != hs {
		goto bE
	}
	if dC <= P {
		goto l
	}
	ht = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(ht+P<<2)))
	dD = *(*int32)(unsafe.Add(a, uint32(bP)))
	if dD < 1073741824 {
		bR = bP
		dF = dD
		goto al
	}
	bS = bP
am:
	G = bS
	ea = P + 1
bF:
	if O == 0 {
		goto C
	}
	eb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eb {
		goto C
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ec
	if ec != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
C:
	ed = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ed {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ed + 1
bG:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ee
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	S = m.Env.PyObject_VectorcallMethod(m, hJ, b+64, int32(-2147483647), ee)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ef {
		goto an
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eg
	if eg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
an:
	if S != 0 {
		goto bH
	}
	aj = G
	ak = A
	al = 0
	goto c
ao:
	if 1073741823 < bO {
		a9 = a6
		A = a7
		aD = a8
		goto B
	}
	dB = bO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dB
	if dB != 0 {
		a9 = a6
		A = a7
		aD = a8
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	a9 = a6
	A = a7
	aD = a8
	goto B
bA:
	a5 = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if a5 != 0 {
		goto bI
	}
	aj = a4
	ak = 0
	al = B
	goto c
bB:
	dy = dx + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = dy
	dz = 0
	bO = dy
	a6 = dz
	a7 = B
	a8 = dz
	goto ao
bI:
	hp = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(hp)+112))
	if dA == 0 {
		aj = a4
		ak = a5
		al = B
		goto c
	}
	hq = *(*int32)(unsafe.Add(a, uint32(B)))
	bO = hq
	a6 = -1
	a7 = a5
	a8 = dA
	goto ao
bJ:
	aj = G
	ak = A
	al = S
	goto c
l:
	dI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dI {
		goto ap
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dJ
	if dJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ap:
	Fn6904(m, O)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aE + 1
	if aE == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	dK = 0
	J = dK
	dL = -1
	bT = dK
bK:
	dM = dL + 1
	hx = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hx <= dM {
		goto bL
	}
	hy = *(*int32)(unsafe.Add(a, uint32(k)+12))
	z = *(*int32)(unsafe.Add(a, uint32(hy+bT)))
	dN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dN {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dN + 1
bM:
	if J == 0 {
		goto E
	}
	dO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dO {
		goto E
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dP
	if dP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	dQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dQ {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dQ + 1
bN:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dR
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	Q = m.Env.PyObject_VectorcallMethod(m, hA, b+64, int32(-2147483647), dR)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dS {
		goto aq
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dT
	if dT != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aq:
	if Q != 0 {
		goto bO
	}
	d8 = 128
bP:
	d9 = 0
	aH = d
	aI = k
	aJ = b
	aK = d9
	aL = e
	aM = f
	aN = j
	aO = d8
	aP = c
	aQ = g
	aR = i
	aS = d9
	aT = z
	goto Q
bD:
	dG = m.T0[aD].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if dG != 0 {
		G = dG
		ea = P
		goto bF
	}
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto l
	}
	hu = m.G23
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = Fn6952(m, dH, hv)
	a = m.M
	if hw == 0 {
		fc = O
		fd = A
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
al:
	*(*int32)(unsafe.Add(a, uint32(bR))) = dF + 1
	bS = bR
	goto am
bE:
	if dC <= P {
		goto l
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A+16+P<<2)))
	dE = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dE {
		bS = bQ
		goto am
	}
	bR = bQ
	dF = dE
	goto al
ar:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	x = d7
	goto b
bQ:
	d5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if d5 <= 1073741823 {
		goto bR
	}
	x = z
	goto b
bL:
	d3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d3 {
		x = J
		goto b
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d4
	if d4 == 0 {
		d7 = J
		goto ar
	}
	x = J
	goto b
bS:
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[190])))
	hH = Fn7039(m, c, hG)
	a = m.M
	if hH != -1 {
		goto bQ
	}
	d8 = 129
	goto bP
bO:
	hB = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[191])))
	hC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(hC)+72))
	if dV == 0 {
		goto bT
	}
	hD = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, h, dU)
	a = m.M
	R = hD
bU:
	dW = 128
	if R != 0 {
		goto bV
	}
	bU = 0
	am = z
	an = bU
	ao = dW
	ap = Q
	aq = bU
	ar = k
	as = bU
	goto j
bT:
	hE = m.Env.PyObject_GetAttr(m, h, dU)
	a = m.M
	R = hE
	goto bU
bV:
	dX = 0
	dY = m.Env.PySequence_Contains(m, R, Q)
	a = m.M
	if !(dX <= dY) {
		am = z
		an = 0
		ao = dW
		ap = Q
		aq = dX
		ar = k
		as = R
		goto j
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dZ {
		goto as
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d0
	if d0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
as:
	d1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d1 {
		goto at
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d2
	if d2 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
at:
	if dY != 0 {
		J = z
		dL = dM
		bT = bT + 4
		goto bK
	}
	goto bS
bR:
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d6
	if d6 != 0 {
		x = z
		goto b
	}
	d7 = z
	goto ar
bH:
	hK = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hK <= bV {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = bV + 1
	hL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(hL+bV<<2))) = S
	ba = 0
F:
	if ba == 0 {
		O = G
		P = ea
		goto bC
	}
	goto bJ
bW:
	bW = m.Env.PyList_Append(m, k, S)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eh {
		ba = bW
		goto F
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ei
	if ei != 0 {
		ba = bW
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	ba = bW
	goto F
A:
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h1 == 0 {
		goto bX
	}
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[192])))
	af = m.Env.PyUnicode_Join(m, h3, c)
	a = m.M
	if af != 0 {
		goto bY
	}
	l = d
	n = b
	o = x
	p = ad
	q = e
	r = f
	s = j
	t = 142
	u = c
	v = g
	w = i
	goto a
bv:
	hQ = m.Env.PyObject_GetAttr(m, h, ej)
	a = m.M
	E = hQ
	goto bw
bx:
	hR = m.G9
	if E == hR {
		goto au
	}
	hS = m.G10
	if E == hS {
		goto au
	}
	hT = m.G5
	if E != hT {
		goto bZ
	}
au:
	hU = m.G9
	en = base.B2i32(E == hU)
b0:
	eo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eo {
		goto av
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ep
	if ep != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
av:
	if en == 0 {
		goto b1
	}
	eq = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[193])))
	hW = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[194])))
	hX = m.Env.PyDict_SetItem(m, g, hV, hW)
	a = m.M
	if 0 <= hX {
		goto A
	}
	l = d
	n = b
	o = x
	p = 0
	q = e
	r = f
	s = j
	t = 134
	u = c
	v = g
	w = i
	goto a
bZ:
	el = 0
	em = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if el <= em {
		en = em
		goto b0
	}
	fv = E
	fw = x
	fx = 0
	fy = 133
	fz = el
	goto V
b1:
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[195])))
	h0 = Fn7039(m, c, hZ)
	a = m.M
	if h0 != -1 {
		goto A
	}
	l = d
	n = b
	o = x
	p = ad
	q = e
	r = f
	s = j
	t = 136
	u = c
	v = g
	w = i
	goto a
G:
	il = *(*int32)(unsafe.Add(a, uint32(I)+4))
	im = m.G21
	if il == im {
		goto b2
	}
	ai = I
	eX = b + 64 | 4
	V = 0
	eY = -2147483647
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	eZ = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = in
	W = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[197])))
	if W == 0 {
		e9 = ai
		fa = V
		goto b4
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = e0 + 1
b5:
	e1 = m.Env.PyObject_Vectorcall(m, ai, eX, eY, W)
	a = m.M
	if V == 0 {
		goto H
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e2 {
		goto H
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e3
	if e3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
H:
	e4 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e4 {
		goto aw
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e5
	if e5 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aw:
	e6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e6 {
		goto ax
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e7
	if e7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ax:
	if e1 != 0 {
		goto b6
	}
	e8 = 0
	e9 = e8
	fa = e8
b4:
	fb = 0
	bb = e9
	bc = x
	bd = ag
	be = 143
	bf = fb
	bg = fa
	bh = fb
	goto z
bX:
	ey = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[198])))
	bY = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[199])))
	ic = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, ib, bY, ic)
	a = m.M
	if aG == 0 {
		goto b7
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ez {
		H = aG
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ez + 1
	H = aG
ay:
	ih = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ii = m.G21
	if ih == ii {
		goto b8
	}
	T = 0
	eG = b + 64 | 4
	eH = -2147483647
	ah = H
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	b1 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ik
	U = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[197])))
	if U == 0 {
		eR = T
		eS = ah
		goto ca
	}
	eI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eI {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eI + 1
cb:
	eJ = m.Env.PyObject_Vectorcall(m, ah, eG, eH, U)
	a = m.M
	if T == 0 {
		goto I
	}
	eK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eK {
		goto I
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eL
	if eL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
I:
	eM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eM {
		goto az
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eN
	if eN != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
az:
	eO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eO {
		goto aA
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eP
	if eP != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aA:
	if eJ != 0 {
		goto cc
	}
	eQ = 0
	eR = eQ
	eS = eQ
ca:
	b2 = 0
	bb = eR
	bc = x
	bd = b2
	be = 145
	bf = eS
	bg = b2
	bh = b2
	goto z
bY:
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[202])))
	ag = m.Env.PyUnicode_Concat(m, h5, af)
	a = m.M
	if ag == 0 {
		er = 0
		aH = d
		aI = af
		aJ = b
		aK = er
		aL = e
		aM = f
		aN = j
		aO = 142
		aP = c
		aQ = g
		aR = i
		aS = er
		aT = x
		goto Q
	}
	es = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < es {
		goto aB
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = et
	if et != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aB:
	eu = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[198])))
	bX = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[199])))
	h7 = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, h6, bX, h7)
	a = m.M
	if aF == 0 {
		goto cd
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ev {
		I = aF
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ev + 1
	I = aF
	goto G
cd:
	ew = m.Env.PyErr_Occurred(m)
	a = m.M
	if ew == 0 {
		goto aC
	}
	h8 = m.G16
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_GivenExceptionMatches(m, ew, h9)
	a = m.M
	if ia != 0 {
		goto ce
	}
	l = d
	n = b
	o = x
	p = ag
	q = e
	r = f
	s = j
	t = 143
	u = c
	v = g
	w = i
	goto a
aC:
	ex = Fn6962(m, bX)
	a = m.M
	if ex != 0 {
		I = ex
		goto G
	}
	l = d
	n = b
	o = x
	p = ag
	q = e
	r = f
	s = j
	t = 143
	u = c
	v = g
	w = i
	goto a
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aC
b7:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto aD
	}
	id = m.G16
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_GivenExceptionMatches(m, eA, ie)
	a = m.M
	if ig != 0 {
		goto cf
	}
	l = d
	n = b
	o = x
	p = ad
	q = e
	r = f
	s = j
	t = 145
	u = c
	v = g
	w = i
	goto a
aD:
	eB = Fn6962(m, bY)
	a = m.M
	if eB != 0 {
		H = eB
		goto ay
	}
	l = d
	n = b
	o = x
	p = ad
	q = e
	r = f
	s = j
	t = 145
	u = c
	v = g
	w = i
	goto a
cf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
b8:
	bZ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eC {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eC + 1
cg:
	eD = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eD {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eD + 1
ch:
	eE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eE {
		goto aE
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eF
	if eF != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aE:
	T = b0
	eG = b + 64
	eH = 2
	ah = bZ
	goto b9
cc:
	at = d
	K = b
	au = x
	av = 0
	aw = e
	ax = f
	ay = eJ
	az = c
	aA = g
	aB = i
	goto L
b2:
	b3 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < eT {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eT + 1
ci:
	eU = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < eU {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = eU + 1
cj:
	eV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eV {
		goto aF
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eW
	if eW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aF:
	ai = b3
	eX = b + 64
	V = b4
	eY = 2
	goto b3
b6:
	at = d
	K = b
	au = x
	av = ag
	aw = e
	ax = f
	ay = e1
	az = c
	aA = g
	aB = i
	goto L
}
func Fn9584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e7, b, bQ, e8, aK, bR, a5, bS, a6, bT, e9, fa, a7, bU, a8, bV int32
	var aL, fb, fc, fd, fe, ff, bW, a9, ba, bX, fg, bY, bZ, bb, Z, aa int32
	var fh, fi, fj, fk, b0, bc, ak, al, b1, l, fl, fm, b2, fn, b3, fo int32
	var b4, fp, d, b5, fq, bd, fr, aM, b6, b7, fs, ft, fu, b8, b9, ca int32
	var fv, be, fw, am, cb, cc, fx, fy, fz, cd, y, fA, fB, bf, bg, ce int32
	var cf, cg, ch, an, ci, ab, cj, ck, fC, cl, cm, cn, co, ao, T, fD int32
	var fE, aN, bh, cp, cq, cr, cs, ap, ac, ct, cu, aO, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, fF, bi, fG, aq, cF, cG, fH, fI, fJ, cH int32
	var z, fK, cI, fL, cJ, fM, fN, h, aP, cK, cL, fO, ar, fP, fQ, bj int32
	var fR, fS, fT, cM, A, fU, fV, fW, fX, fY, bk, cN, cO, cP, fZ, as int32
	var cQ, cR, U, bl, cS, cT, f0, f1, f2, cU, cV, cW, cX, cY, f, cZ int32
	var c0, f3, bm, f4, at, c1, c2, f5, f6, f7, bn, I, c3, c4, c5, c6 int32
	var f8, f9, ga, gb, e, c7, c8, c9, gc, da, gd, ge, gf, db, gg, gh int32
	var dc, gi, dd, de, df, bo, V, dg, gj, gk, bp, bq, dh, di, gl, aQ int32
	var aR, au, br, bs, i, dj, dk, dl, dm, ad, n, o, dn, gm, B, do int32
	var dp, dq, C, dr, ds, dt, gn, bt, gp, av, du, dv, gq, gr, gs, bu int32
	var dw, dx, dy, dz, W, gt, dA, gu, dB, gv, gw, c, aS, dC, dD, gx int32
	var aw, gy, gz, bv, gA, gB, gC, gD, D, gE, gF, gG, gH, gI, bw, dE int32
	var dF, dG, dH, gJ, ax, gK, gL, bx, gM, gN, gO, E, gP, gQ, gR, gS int32
	var gT, by, dI, dJ, dK, gU, ay, dL, dM, dN, dO, dP, dQ, gV, bz, gW int32
	var az, dR, dS, gX, gY, gZ, dT, F, g0, dU, g1, dV, g2, g3, j, dW int32
	var dX, dY, dZ, g4, g5, bA, d0, bB, d1, d2, d3, d4, d5, k, d6, g6 int32
	var bC, g7, aA, d7, d8, g8, g9, ha, bD, X, hb, d9, hc, ea, hd, he int32
	var g, aT, eb, ec, ed, ee, hf, bE, hg, aB, ef, eg, hh, hi, hj, eh int32
	var G, hk, hl, bF, bG, ei, ej, ek, el, aC, ae, em, en, hm, eo, ep int32
	var eq, er, aD, hn, ho, af, es, et, eu, ev, ew, ex, bH, hp, ey, ez int32
	var ag, bI, bJ, eA, eB, eC, bK, bL, bM, p, q, r, s, t, H, u int32
	var eD, eE, eF, eG, eH, v, w, x, eI, J, K, L, N, O, aU, eJ int32
	var eK, bN, bO, aE, aF, aG, eL, ah, ai, aj, P, aH, aV, eM, eN, eO int32
	var eP, eQ, hq, aW, aX, aY, aZ, bP, eR, Q, R, Y, S, eS, eT, eU int32
	var eV, eW, eX, a0, eY, eZ, a1, e0, e1, aI, a2, hr, hs, ht, a3, e2 int32
	var e3, a4, e4, e5, e6, aJ int32
	var hu int64
	_, _, _ = fd, gf, ht
	e7 = m.G0
	b = e7 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bQ = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e8
	hu = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hu
	if l3 == 0 {
		goto K
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK < 0 {
		goto f
	}
	if aK == 0 {
		goto K
	}
	bR = l1 + l2<<2
	switch l2 {
	case 0:
		goto aR
	case 1:
		goto L
	case 2:
		goto aS
	default:
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL + 15312
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aL + 21920
	fb = m.G12
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, aL+104287, b+16)
	a = m.M
g:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a4 == 0 {
		goto r
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e4 {
		goto r
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = e5
	if e5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
r:
	e6 = m.G1
	Fn9503(m, e6+15302, 260, e6+2801)
	a = m.M
	aJ = 0
h:
	m.G0 = b + 112
	return aJ
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a3 == 0 {
		goto g
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e2 {
		goto g
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e3
	if e3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a2 + 15312
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2 + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2 + 21920
	hr = m.G12
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, a2+104287, b+48)
	a = m.M
	goto f
aU:
	aI = Z + 2
	goto d
aV:
	aI = Z + 3
	goto d
i:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+84))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	b1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b1 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = b1 + 1
aW:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto aX
	}
	v = ak
	w = al
	x = 261
a:
	eI = 0
	J = eI
	K = eI
	L = v
	N = w
	O = x
j:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aU == 0 {
		ah = J
		ai = K
		aj = L
		P = N
		aH = O
		goto k
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eJ {
		ah = J
		ai = K
		aj = L
		P = N
		aH = O
		goto k
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eK
	if eK != 0 {
		ah = J
		ai = K
		aj = L
		P = N
		aH = O
		goto k
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	ah = J
	ai = K
	aj = L
	P = N
	aH = O
k:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aV == 0 {
		goto s
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eM {
		goto s
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eN
	if eN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
s:
	if P == 0 {
		goto t
	}
	eO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eO {
		goto t
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eP
	if eP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
t:
	eQ = m.G1
	Fn9503(m, eQ+15302, aH, eQ+2801)
	a = m.M
	if l != 0 {
		goto aY
	}
	Q = ah
	R = ai
	Y = aj
	S = 0
l:
	if Q == 0 {
		goto u
	}
	eS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eS {
		goto u
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eT
	if eT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	if R == 0 {
		goto v
	}
	eU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eU {
		goto v
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eV
	if eV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	eW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eW {
		goto M
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eX
	if eX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a0 == 0 {
		goto w
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eY {
		goto w
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eZ
	if eZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a1 == 0 {
		aJ = S
		goto h
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e0 {
		aJ = S
		goto h
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e1
	if e1 != 0 {
		aJ = S
		goto h
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	aJ = S
	goto h
N:
	bW = (2 - l2) & 3
	if bW == 0 {
		bb = l2
		goto aZ
	}
	a9 = l2
	ba = b + 80 + l2<<2
	bX = bW
a0:
	fg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if fg == 0 {
		aI = a9
		goto d
	}
	bY = a9 + 1
	bZ = bX + -1
	if bZ != 0 {
		a9 = bY
		ba = ba + 4
		bX = bZ
		goto a0
	}
	bb = bY
aZ:
	if uint32(l2+1) < 3 {
		goto i
	}
	Z = bb
	aa = b + 80 + bb<<2
a1:
	fh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if fh == 0 {
		aI = Z
		goto d
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if fi != 0 {
		goto a2
	}
	aI = Z + 1
	goto d
aR:
	fe = m.G1
	ff = Fn9559(m, l3, bR, b+88, b+80, l2, aK, fe+15312)
	a = m.M
	if ff < 0 {
		goto f
	}
	goto N
K:
	if l2 != 2 {
		goto aT
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bU {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bU + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bV {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bV + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a8
	goto i
L:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bT {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bT + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a6
	e9 = m.G1
	fa = Fn9559(m, l3, bR, b+88, b+80, l2, aK, e9+15312)
	a = m.M
	if fa < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto N
aS:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bS {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bS + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	goto L
a2:
	fj = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if fj == 0 {
		goto aU
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if fk == 0 {
		goto aV
	}
	b0 = Z + 4
	if b0 != 2 {
		Z = b0
		aa = aa + 16
		goto a1
	}
	goto i
O:
	if 1073741823 < bP {
		Q = aW
		R = aX
		Y = aY
		S = aZ
		goto l
	}
	eR = bP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eR
	if eR != 0 {
		Q = aW
		R = aX
		Y = aY
		S = aZ
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	Q = aW
	R = aX
	Y = aY
	S = aZ
	goto l
e:
	eL = 0
	ah = aE
	ai = eL
	aj = aF
	P = eL
	aH = aG
	goto k
x:
	aE = 0
	aF = bN
	aG = bO
	goto e
aX:
	fl = m.G5
	if ak != fl {
		d = ak
		goto P
	}
	fm = m.G5
	b2 = m.Env.PyDict_New(m)
	a = m.M
	if b2 != 0 {
		goto a7
	}
	v = fm
	w = al
	x = 263
	goto a
P:
	b5 = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[205])))
	bd = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[206])))
	fr = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, fq, bd, fr)
	a = m.M
	if aM == 0 {
		goto a8
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b6 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b6 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
ba:
	ca = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[205])))
	be = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[207])))
	fw = *(*int32)(unsafe.Add(a, uint32(be)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, fv, be, fw)
	a = m.M
	if am == 0 {
		goto bb
	}
	cb = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cb {
		y = am
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cb + 1
	y = am
Q:
	fA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	fB = m.G21
	if fA == fB {
		goto bc
	}
	an = y
	ci = b + 92
	ab = 0
	cj = -2147483648
bd:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	fC = Fn9495(m, an, ci, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fC
	if ab == ck {
		goto y
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cl {
		goto y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cm
	if cm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
y:
	cn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cn {
		goto R
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = co
	if co != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
R:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ao != 0 {
		goto be
	}
	v = d
	w = 0
	x = 264
	goto a
a7:
	fn = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < b3 {
		goto S
	}
	fo = m.G5
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = b4
	if b4 != 0 {
		goto S
	}
	fp = m.G5
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
S:
	d = b2
	goto P
a8:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto T
	}
	fs = m.G16
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_GivenExceptionMatches(m, b7, ft)
	a = m.M
	if fu != 0 {
		goto bf
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b8
	aE = b8
	aF = d
	aG = 264
	goto e
T:
	b9 = Fn9505(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b9
	if b9 != 0 {
		goto ba
	}
	bN = d
	bO = 264
	goto x
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
U:
	v = d
	w = al
	x = 264
	goto a
bb:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto bg
	}
	fx = m.G16
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_GivenExceptionMatches(m, cc, fy)
	a = m.M
	if fz == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cd = Fn9505(m, be)
	a = m.M
	if cd == 0 {
		goto U
	}
	y = cd
	goto Q
bc:
	bf = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ce {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ce + 1
bh:
	cf = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cf {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cf + 1
bi:
	cg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cg {
		goto V
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ch
	if ch != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
V:
	an = bf
	ci = b + 88
	ab = bg
	cj = 1
	goto bd
be:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fE = m.G21
	if fD == fE {
		goto bj
	}
	ap = T
	ac = 0
	ct = b + 92
	cu = -2147483646
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ac
	aO = Fn9495(m, ap, ct, cu)
	a = m.M
	if ac == 0 {
		goto z
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cv {
		goto z
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cw
	if cw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	cx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cx {
		goto W
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cy
	if cy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
W:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cA {
		goto X
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cB
	if cB != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if aO != 0 {
		goto bl
	}
	aE = cz
	aF = d
	aG = 264
	goto e
bj:
	aN = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(T)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cp {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cp + 1
bm:
	cq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cq {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cq + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aN
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cr {
		goto Y
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cs
	if cs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Y:
	ap = aN
	ac = bh
	ct = b + 88
	cu = 3
	goto bk
bl:
	cC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cC {
		goto Z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cD
	if cD != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Z:
	cE = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[205])))
	bi = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[208])))
	fG = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, fF, bi, fG)
	a = m.M
	if aq == 0 {
		goto bo
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cF {
		z = aq
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cF + 1
	z = aq
aa:
	fK = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[209])))
	fL = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fL)+72))
	if cJ == 0 {
		goto bp
	}
	fM = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, z, cI)
	a = m.M
	h = fM
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = h
	if h != 0 {
		goto br
	}
	aP = 0
	p = aP
	q = aP
	r = d
	s = aP
	t = aP
	H = z
	u = 265
b:
	eD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eD {
		goto ab
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eE
	if eE != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	if s == 0 {
		J = p
		K = q
		L = r
		N = t
		O = u
		goto j
	}
	eF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eF {
		J = p
		K = q
		L = r
		N = t
		O = u
		goto j
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eG
	if eG != 0 {
		J = p
		K = q
		L = r
		N = t
		O = u
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	J = p
	K = q
	L = r
	N = t
	O = u
	goto j
ac:
	v = d
	w = 0
	x = 265
	goto a
bo:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto bs
	}
	fH = m.G16
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_GivenExceptionMatches(m, cG, fI)
	a = m.M
	if fJ == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cH = Fn9505(m, bi)
	a = m.M
	if cH == 0 {
		goto ac
	}
	z = cH
	goto aa
bp:
	fN = m.Env.PyObject_GetAttr(m, z, cI)
	a = m.M
	h = fN
	goto bq
ad:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eH
	aE = eH
	aF = f
	aG = 271
	goto e
ae:
	bN = f
	bO = 271
	goto x
br:
	cK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cK {
		goto af
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cL
	if cL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
af:
	fO = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[210])))
	fP = m.G5
	if ar != fP {
		goto bt
	}
	fQ = m.G5
	if h != fQ {
		goto m
	}
	as = 1
n:
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cQ {
		goto ag
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cR
	if cR != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	if as == 0 {
		f = d
		goto ah
	}
	U = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	if U != 0 {
		goto bu
	}
	bN = d
	bO = 269
	goto x
bv:
	fZ = m.Env.PyUnicode_Equal(m, h, ar)
	a = m.M
	as = base.B2i32(fZ != 0)
	goto n
m:
	cM = 265
	A = m.Env.PyObject_RichCompare(m, h, ar, int32(2))
	a = m.M
	if A != 0 {
		goto bw
	}
	v = d
	w = 0
	x = cM
	goto a
bt:
	bj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fR = m.G29
	if bj == fR {
		goto m
	}
	fS = m.G28
	if bj != fS {
		goto bx
	}
	if h != ar {
		goto m
	}
	as = 1
	goto n
bx:
	fT = m.G27
	if bj != fT {
		goto m
	}
	if h != ar {
		goto bv
	}
	as = 1
	goto n
bw:
	fU = m.G9
	if A == fU {
		goto ai
	}
	fV = m.G10
	if A == fV {
		goto ai
	}
	fW = m.G5
	if A != fW {
		goto by
	}
ai:
	fX = m.G9
	bk = base.B2i32(A == fX)
bz:
	cN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cN {
		goto aj
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cO
	if cO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aj:
	cP = 0
	if cP <= bk {
		as = bk
		goto n
	}
	v = d
	w = cP
	x = cM
	goto a
by:
	fY = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	bk = fY
	goto bz
ah:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cZ
	c0 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[205])))
	bm = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[211])))
	f4 = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, f3, bm, f4)
	a = m.M
	if at == cZ {
		goto bA
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c1 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = c1 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	I = at
bC:
	c3 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+52))
	c5 = *(*int32)(unsafe.Add(a, uint32(c3)+56))
	if c5 == 0 {
		goto ak
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	if c6 == 0 {
		goto ak
	}
	f8 = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, I, bc)
	a = m.M
	e = f8
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	if e != 0 {
		goto bD
	}
	v = f
	w = 0
	x = 271
	goto a
bu:
	bl = 0
	cS = 269
	cT = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[212])))
	f1 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[213])))
	f2 = m.Env.PyDict_SetItem(m, U, f0, f1)
	a = m.M
	if f2 < bl {
		v = d
		w = bl
		x = cS
		goto a
	}
	cU = m.Env.PyNumber_Or(m, d, U)
	a = m.M
	if cU == 0 {
		v = d
		w = bl
		x = cS
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cV {
		goto am
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cW
	if cW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cX {
		goto an
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cY
	if cY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
an:
	f = cU
	goto ah
bA:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bE
	}
	f5 = m.G16
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_GivenExceptionMatches(m, c2, f6)
	a = m.M
	if f7 == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	bn = Fn9505(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bn
	if bn == 0 {
		goto ae
	}
	I = bn
	goto bC
ak:
	if c4 == 0 {
		goto bF
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	if f9 != 0 {
		ga = Fn9513(m, I, bc)
		a = m.M
		e = ga
		goto al
	}
bF:
	gb = Fn9514(m, I, bc)
	a = m.M
	e = gb
	goto al
bD:
	c7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c7 {
		goto ao
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c8
	if c8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c9
	gc = m.G5
	if e == gc {
		da = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = da + 16426
		gd = m.G4
		ge = *(*int32)(unsafe.Add(a, uint32(gd)))
		gf = m.Env.PyErr_Format(m, ge, da+104538, b)
		a = m.M
		aE = c9
		aF = f
		aG = 271
		goto e
	}
	db = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gg = m.G11
	gh = m.G1
	if db == gg {
		goto bG
	}
	dc = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[214])))
	gi = m.G33
	if db != gi {
		goto bH
	}
bG:
	dd = m.Env.PyDict_Size(m, e)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(e)))
	if de <= 1073741823 {
		goto bI
	}
	au = e
	br = 1
	bs = dd
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	if au == 0 {
		goto ae
	}
	i = au
	dj = br
	dk = bs
bJ:
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dl {
		goto aq
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dm
	if dm != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	n = ad
	o = ad
A:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dn
	gm = Fn9579(m, i, dk, b+100, b+108, b+104, dj)
	a = m.M
	switch gm + 1 {
	case 0:
		p = n
		q = o
		r = f
		s = dn
		t = ad
		H = i
		u = 271
		goto b
	case 1:
		goto bK
	default:
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == 0 {
		goto B
	}
	do = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < do {
		goto B
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dp
	if dp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dq
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if o == dq {
		goto C
	}
	dr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dr {
		goto C
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ds
	if ds != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	dt = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[205])))
	bt = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[208])))
	gp = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gn, bt, gp)
	a = m.M
	if av == 0 {
		goto bL
	}
	du = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < du {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = du + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	W = av
bN:
	gt = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[209])))
	gu = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gu)+72))
	if dB == 0 {
		goto bO
	}
	gv = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, W, dA)
	a = m.M
	c = gv
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	aS = 272
	if c == 0 {
		ag = aS
		goto c
	}
	dC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dC {
		goto ar
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dD
	if dD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gx = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[215])))
	gy = m.G5
	if aw != gy {
		goto bQ
	}
	gz = m.G5
	if c != gz {
		goto o
	}
D:
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		goto as
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dP
	if dP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
bR:
	dQ = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[205])))
	bz = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[208])))
	gW = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bz, gW)
	a = m.M
	if az == 0 {
		goto bS
	}
	dR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dR {
		F = az
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dR + 1
	F = az
at:
	g0 = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[216])))
	g1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if dV == 0 {
		goto bT
	}
	g2 = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, F, dU)
	a = m.M
	j = g2
bU:
	dW = 273
	if j != 0 {
		goto bV
	}
	p = B
	q = C
	r = f
	s = F
	t = ad
	H = i
	u = dW
	goto b
au:
	i = V
	dj = bo
	dk = 0
	goto bJ
bH:
	if dc == 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	bo = 0
	V = m.Env.PyObject_VectorcallMethod(m, dc, b+88, int32(-2147483647), bo)
	a = m.M
	if V == bo {
		goto ad
	}
	dg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gj = m.G31
	if dg == gj {
		goto au
	}
	gk = m.G32
	if dg == gk {
		goto au
	}
	bp = m.Env.PyObject_GetIter(m, V)
	a = m.M
	bq = 0
	dh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dh {
		aQ = bp
		aR = bq
		goto E
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = di
	if di != 0 {
		aQ = bp
		aR = bq
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	aQ = bp
	aR = bq
E:
	au = aQ
	br = 0
	bs = aR
	goto ap
bI:
	df = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = de + df
	au = e
	br = df
	bs = dd
	goto ap
bW:
	gl = m.Env.PyObject_GetIter(m, e)
	a = m.M
	aQ = gl
	aR = 0
	goto E
F:
	p = B
	q = bK
	r = f
	s = bL
	t = 0
	H = i
	u = bM
	goto b
av:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eC
	bK = eA
	bL = eC
	bM = eB
	goto F
G:
	p = B
	q = bI
	r = f
	s = 0
	t = ad
	H = i
	u = bJ
	goto b
c:
	bI = C
	bJ = ag
	goto G
aw:
	ag = 273
	goto c
bX:
	p = B
	q = k
	r = f
	s = g
	t = g
	H = i
	u = aT
	goto b
bK:
	dw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dw {
		goto ax
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dx
	if dx != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	dy = *(*int32)(unsafe.Add(a, uint32(l)))
	if dy <= 1073741823 {
		goto bY
	}
	Q = n
	R = o
	Y = f
	S = l
	goto l
bL:
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv == 0 {
		goto ay
	}
	gq = m.G16
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_GivenExceptionMatches(m, dv, gr)
	a = m.M
	if gs != 0 {
		goto bZ
	}
	eA = C
	eB = 272
	goto av
ay:
	bu = Fn9505(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	if bu != 0 {
		W = bu
		goto bN
	}
	ag = 272
	goto c
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bY:
	dz = dy + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = dz
	aW = n
	aX = o
	aY = f
	aZ = l
	bP = dz
	goto O
bO:
	gw = m.Env.PyObject_GetAttr(m, W, dA)
	a = m.M
	c = gw
	goto bP
az:
	d6 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[205])))
	bC = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[208])))
	g7 = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, g6, bC, g7)
	a = m.M
	if aA == 0 {
		goto b0
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d7 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = d7 + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	X = aA
b2:
	hb = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[216])))
	hc = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if ea == 0 {
		goto b3
	}
	hd = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, X, d9)
	a = m.M
	g = hd
b4:
	aT = 274
	if g != 0 {
		goto b5
	}
	bI = k
	bJ = aT
	goto G
aA:
	p = B
	q = C
	r = f
	s = dN
	t = 0
	H = i
	u = aS
	goto b
aB:
	if dH != 0 {
		goto D
	}
	gJ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[210])))
	gK = m.G5
	if ax != gK {
		goto b6
	}
	gL = m.G5
	if c != gL {
		goto p
	}
	ay = 1
q:
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dL {
		goto aC
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dM
	if dM != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if ay != 0 {
		goto bR
	}
	k = C
	goto az
o:
	D = m.Env.PyObject_RichCompare(m, c, aw, int32(2))
	a = m.M
	if D == 0 {
		ag = aS
		goto c
	}
	gE = m.G9
	if D == gE {
		goto aD
	}
	gF = m.G10
	if D == gF {
		goto aD
	}
	gG = m.G5
	if D != gG {
		goto b7
	}
aD:
	gH = m.G9
	bw = base.B2i32(D == gH)
b8:
	dE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dE {
		goto aE
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dF
	if dF != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aE:
	dG = 0
	if bw < dG {
		dN = dG
		goto aA
	}
	dH = bw
	goto aB
bQ:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gA = m.G29
	if bv == gA {
		goto o
	}
	gB = m.G28
	if bv != gB {
		goto b9
	}
	if c == aw {
		goto D
	}
	goto o
b9:
	gC = m.G27
	if bv != gC {
		goto o
	}
	if c == aw {
		goto D
	}
	gD = m.Env.PyUnicode_Equal(m, c, aw)
	a = m.M
	dH = base.B2i32(gD != 0)
	goto aB
b7:
	gI = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	bw = gI
	goto b8
ca:
	gU = m.Env.PyUnicode_Equal(m, c, ax)
	a = m.M
	ay = base.B2i32(gU != 0)
	goto q
p:
	E = m.Env.PyObject_RichCompare(m, c, ax, int32(2))
	a = m.M
	if E == 0 {
		ag = aS
		goto c
	}
	gP = m.G9
	if E == gP {
		goto aF
	}
	gQ = m.G10
	if E == gQ {
		goto aF
	}
	gR = m.G5
	if E != gR {
		goto cb
	}
aF:
	gS = m.G9
	by = base.B2i32(E == gS)
cc:
	dI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dI {
		goto aG
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dJ
	if dJ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aG:
	dK = 0
	if by < dK {
		dN = dK
		goto aA
	}
	ay = by
	goto q
b6:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gM = m.G29
	if bx == gM {
		goto p
	}
	gN = m.G28
	if bx != gN {
		goto cd
	}
	if c != ax {
		goto p
	}
	ay = 1
	goto q
cd:
	gO = m.G27
	if bx != gO {
		goto p
	}
	if c != ax {
		goto ca
	}
	ay = 1
	goto q
cb:
	gT = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	by = gT
	goto cc
bS:
	dS = m.Env.PyErr_Occurred(m)
	a = m.M
	if dS == 0 {
		goto ce
	}
	gX = m.G16
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, dS, gY)
	a = m.M
	if gZ == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	dT = Fn9505(m, bz)
	a = m.M
	if dT == 0 {
		goto aw
	}
	F = dT
	goto at
bT:
	g3 = m.Env.PyObject_GetAttr(m, F, dU)
	a = m.M
	j = g3
	goto bU
bV:
	dX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dX {
		goto aH
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dY
	if dY != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aH:
	dZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dZ {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dZ + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	bA = m.Env.PyObject_VectorcallMethod(m, g5, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	d0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d0 < 1073741824 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
H:
	if bA == 0 {
		ag = dW
		goto c
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d4 {
		goto aI
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d5
	if d5 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	k = bA
	goto az
cg:
	bB = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB == 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d2 = bB
ci:
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d3
	if d3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto H
ch:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d1 {
		goto H
	}
	d2 = d1
	goto ci
b0:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto aJ
	}
	g8 = m.G16
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_GivenExceptionMatches(m, d8, g9)
	a = m.M
	if ha != 0 {
		goto cj
	}
	eA = k
	eB = 274
	goto av
aJ:
	bD = Fn9505(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bD
	if bD != 0 {
		X = bD
		goto b2
	}
	bI = k
	bJ = 274
	goto G
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
b3:
	he = m.Env.PyObject_GetAttr(m, X, d9)
	a = m.M
	g = he
	goto b4
b5:
	eb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eb {
		goto aK
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ec
	if ec != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ed {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ed + 1
ck:
	ee = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[205])))
	bE = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[218])))
	hg = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, hf, bE, hg)
	a = m.M
	if aB == 0 {
		goto cl
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ef {
		G = aB
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ef + 1
	G = aB
aL:
	hk = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hl = m.G21
	if hk == hl {
		goto cm
	}
	aC = G
	ae = 0
	em = -2147483646
	en = b + 92
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	hm = Fn9495(m, aC, en, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hm
	if ae == 0 {
		goto I
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eo {
		goto I
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ep
	if ep != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
I:
	eq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eq {
		goto aM
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = er
	if er != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aM:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	af = m.Env.PyObject_VectorcallMethod(m, ho, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	es = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < es {
		goto aN
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = et
	if et != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aN:
	eu = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eu {
		goto aO
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ev
	if ev != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	ew = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ew {
		goto aP
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ex
	if ex != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aP:
	bH = 0
	if af == bH {
		bK = k
		bL = bH
		bM = aT
		goto F
	}
	hp = m.Env.PyDict_SetItem(m, l, B, af)
	a = m.M
	if hp < 0 {
		bK = k
		bL = bH
		bM = aT
		goto F
	}
	ey = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ey {
		n = B
		o = k
		goto A
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ez
	if ez != 0 {
		n = B
		o = k
		goto A
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	n = B
	o = k
	goto A
J:
	goto bX
cl:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto co
	}
	hh = m.G16
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_GivenExceptionMatches(m, eg, hi)
	a = m.M
	if hj == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	eh = Fn9505(m, bE)
	a = m.M
	if eh == 0 {
		goto J
	}
	G = eh
	goto aL
cm:
	bF = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ei {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ei + 1
cp:
	ej = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ej {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ej + 1
cq:
	ek = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ek {
		goto aQ
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = el
	if el != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aQ:
	aC = bF
	ae = bG
	em = 3
	en = b + 88
	goto cn
aY:
	hq = *(*int32)(unsafe.Add(a, uint32(l)))
	aW = ah
	aX = ai
	aY = aj
	aZ = 0
	bP = hq
	goto O
}
func Fn10919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gi, b, cF, gj, cG, bZ, b0, cH, b1, gk, gl, cI, a9, cJ, b2, gm int32
	var ba, gn, gp, gq, bb, cK, cL, b3, cM, bc, cN, i, E, cO, cP, gr int32
	var b4, gs, am, cQ, bd, gt, gu, gv, be, cR, cS, cT, cU, gw, gx, gy int32
	var cV, z, gz, gA, cW, cX, ad, F, gB, cY, b5, gC, gD, b6, cZ, gE int32
	var gF, gG, gH, c0, c1, s, c2, c3, c4, c5, c6, gI, gJ, c7, c8, bf int32
	var c9, gK, b7, bg, da, gL, b8, bh, db, gM, b9, bi, dc, gN, ca, bj int32
	var dd, gO, de, cb, df, dg, an, gP, gQ, gR, gS, cc, dh, di, dj, gT int32
	var gU, gV, bk, dk, bl, dl, bm, dm, bn, dn, bo, do, cd, dp, dq, dr int32
	var ds, dt, ce, du, dv, ao, ap, aq, ar, as, at, dw, dx, v, dy, dz int32
	var gW, gX, O, P, au, gY, cf, A, gZ, G, dA, dB, dC, dD, g0, Q int32
	var g1, ae, g2, av, g3, g4, dE, dF, dG, dH, dI, dJ, dK, dL, dM, c int32
	var f, g, e, d, h, dN, g5, cg, g6, aw, dO, dP, dQ, g7, g8, g9 int32
	var ch, ha, ax, ci, dR, dS, hb, cj, hc, ay, dT, dU, hd, he, hf, dV int32
	var B, hg, hh, hi, dW, dX, dY, dZ, d0, d1, d2, hj, hk, hl, hm, d3 int32
	var d4, hn, ho, hp, hq, d5, hr, hs, y, d6, ck, ht, hu, d7, d8, R int32
	var az, d9, ea, eb, hv, hw, bp, hx, hy, aA, cl, ec, ed, t, hz, hA int32
	var hB, hC, ee, ef, hD, hE, hF, hG, eg, eh, hH, hI, hJ, hK, ei, ej int32
	var ek, hL, cm, hM, aB, el, em, hN, hO, hP, en, S, eo, ep, eq, er int32
	var hQ, hR, hS, hT, es, et, eu, ev, ew, hU, hV, hW, hX, hY, hZ, h0 int32
	var u, h1, ex, h2, h3, h4, h5, aC, cn, ey, ez, h6, eA, h7, h8, h9 int32
	var ia, ib, eB, ic, eC, id, aD, eD, eE, ie, eF, bq, eG, eH, ig, co int32
	var eI, ih, ii, br, eJ, eK, ij, eL, ik, eM, il, eN, eO, eP, x, im int32
	var in, io, ip, eQ, eR, iq, eS, ir, eT, is, eU, it, iu, C, iv, iw int32
	var ix, iy, eV, eW, iz, eX, iA, eY, iB, eZ, iC, iD, H, iE, iF, iG int32
	var iH, e0, e1, iI, e2, iJ, e3, iK, e4, iL, iM, I, J, K, L, e5 int32
	var e6, iN, cp, iO, aE, e7, e8, iP, iQ, iR, e9, D, iS, iT, cq, cr int32
	var fa, fb, fc, fd, fe, af, aF, ff, aG, fg, fh, fi, fj, iU, iV, aH int32
	var aI, fk, fl, cs, ct, fm, fn, N, bs, T, bt, fo, fp, fq, fr, fs int32
	var ft, fu, fv, cu, cv, cw, cx, cy, ag, ah, aJ, aK, ai, aj, fw, fx int32
	var iW, iX, iY, iZ, i0, fy, aL, cz, cA, aM, bu, bv, bw, bx, by, bz int32
	var bA, bB, fz, fA, bC, bD, bE, bF, ak, bG, bH, bI, bJ, bK, bL, fB int32
	var fC, aN, cB, aO, cC, cD, cE, aP, fD, fE, fF, fG, fH, fI, w, fJ int32
	var fK, fL, fM, fN, fO, bM, fP, fQ, fR, fS, fT, fU, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var fV, fW, U, V, W, X, Y, Z, aa, ab, ac, fX, fY, al, j, k int32
	var l, n, o, p, q, r, fZ, a0, a1, a2, a3, a4, a5, a6, a7, f0 int32
	var f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, bX, ge, gf int32
	var bY, gg, gh, a8 int32
	var i1 int64
	_, _, _, _, _, _ = gq, gv, gS, gV, hY, i0
	gi = m.G0
	b = gi - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	cF = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gj
	i1 = *(*int64)(unsafe.Add(a, uint32(cF)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i1
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto O
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bZ < 0 {
		goto j
	}
	if bZ == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd + 8965
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bd + 104833
	gt = m.G12
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, bd+104287, b+64)
	a = m.M
d:
	be = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if be == 0 {
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cR {
		goto k
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = cS
	if cS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
k:
	cT = m.G1
	Fn10711(m, cT+8952, 656, cT+2414)
	a = m.M
	a8 = 0
e:
	m.G0 = b + 160
	return a8
Q:
	if a0 == 0 {
		goto l
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < f0 {
		goto l
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = f1
	if f1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
l:
	if a2 == 0 {
		goto m
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f2 {
		goto m
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = f3
	if f3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
m:
	if a7 == 0 {
		goto n
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < f4 {
		goto n
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = f5
	if f5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
n:
	if a4 == 0 {
		goto o
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f6 {
		goto o
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f7
	if f7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
o:
	if a5 == 0 {
		goto p
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f8 {
		goto p
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f9
	if f9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
p:
	if a6 == 0 {
		goto q
	}
	ga = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ga {
		goto q
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gb
	if gb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
q:
	if a1 == 0 {
		goto r
	}
	gc = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gc {
		goto r
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gd
	if gd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
r:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bX == 0 {
		goto s
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ge {
		goto s
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gf
	if gf != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
s:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bY == 0 {
		a8 = a3
		goto e
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gg {
		a8 = a3
		goto e
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gh
	if gh != 0 {
		a8 = a3
		goto e
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	a8 = a3
	goto e
a:
	fZ = m.G1
	Fn10711(m, fZ+8952, q, fZ+2414)
	a = m.M
	a0 = j
	a1 = k
	a2 = l
	a3 = 0
	a4 = n
	a5 = o
	a6 = p
	a7 = r
	goto Q
R:
	al = 0
	j = al
	k = i
	l = al
	n = al
	o = al
	p = al
	q = 665
	r = al
	goto a
t:
	gz = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gA = m.G31
	if gz != gA {
		goto aL
	}
	cW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cW {
		F = E
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cW + 1
	F = E
S:
	gB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gB)+64))
	if cY == 0 {
		goto aM
	}
	b5 = 665
	gC = m.G1
	gD = m.Env.Py_EnterRecursiveCall(m, gC+11065)
	a = m.M
	if gD == 0 {
		goto aN
	}
	bC = b5
	bD = 0
u:
	bE = 0
	bF = F
	ak = z
	bG = bE
	bH = bE
	bI = bC
	bJ = bD
	bK = bE
	bL = bE
v:
	fB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fB {
		goto T
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fC
	if fC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
T:
	aN = bF
	cB = bH
	aO = bG
	cC = bI
	cD = bJ
	cE = bK
	aP = bL
aO:
	if aN == 0 {
		goto w
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fD {
		goto w
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fE
	if fE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
w:
	if aP == 0 {
		goto x
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fF {
		goto x
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fG
	if fG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
x:
	if aO == 0 {
		goto y
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fH {
		goto y
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fI
	if fI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	w = 0
	if cE == w {
		aQ = w
		aR = i
		aS = w
		aT = cB
		aU = w
		aV = w
		aW = w
		aX = cC
		aY = cD
		aZ = w
		goto z
	}
	fJ = i
	fK = cB
	fL = w
	fM = w
	fN = cC
	fO = cD
	bM = cE
	fP = w
	fQ = w
	fR = w
	fS = w
aP:
	fT = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fT {
		goto U
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = fU
	if fU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
U:
	aQ = fM
	aR = fJ
	aS = fR
	aT = fK
	aU = fP
	aV = fQ
	aW = fL
	aX = fN
	aY = fO
	aZ = fS
z:
	if aT == 0 {
		U = aQ
		V = aR
		W = aS
		X = aU
		Y = aV
		Z = aW
		aa = aX
		ab = aY
		ac = aZ
		goto A
	}
	bN = aQ
	bO = aR
	bP = aS
	bQ = aT
	bR = aU
	bS = aV
	bT = aW
	bU = aX
	bV = aY
	bW = aZ
aQ:
	fV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fV {
		U = bN
		V = bO
		W = bP
		X = bR
		Y = bS
		Z = bT
		aa = bU
		ab = bV
		ac = bW
		goto A
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fW
	if fW != 0 {
		U = bN
		V = bO
		W = bP
		X = bR
		Y = bS
		Z = bT
		aa = bU
		ab = bV
		ac = bW
		goto A
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	U = bN
	V = bO
	W = bP
	X = bR
	Y = bS
	Z = bT
	aa = bU
	ab = bV
	ac = bW
A:
	if ab == 0 {
		j = U
		k = V
		l = W
		n = X
		o = Y
		p = Z
		q = aa
		r = ac
		goto a
	}
	fX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fX {
		j = U
		k = V
		l = W
		n = X
		o = Y
		p = Z
		q = aa
		r = ac
		goto a
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fY
	if fY != 0 {
		j = U
		k = V
		l = W
		n = X
		o = Y
		p = Z
		q = aa
		r = ac
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	j = U
	k = V
	l = W
	n = X
	o = Y
	p = Z
	q = aa
	r = ac
	goto a
aR:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto aS
	}
	gw = m.G16
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_GivenExceptionMatches(m, cU, gx)
	a = m.M
	if gy == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	cV = Fn10718(m, b4)
	a = m.M
	if cV == 0 {
		goto R
	}
	z = cV
	goto t
B:
	E = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cO {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cO + 1
aT:
	cP = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[222])))
	b4 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[223])))
	gs = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gr, b4, gs)
	a = m.M
	if am == 0 {
		goto aR
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cQ {
		z = am
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cQ + 1
	z = am
	goto t
O:
	if l2 != 1 {
		goto aK
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cM = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < cM {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = cM + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b3
	bc = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cN {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cN + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bc
	i = bc
	goto B
j:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bb == 0 {
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cK {
		goto d
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = cL
	if cL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	goto d
P:
	b1 = 0
	gk = m.G1
	gl = Fn10842(m, l3, l1+l2<<2, b+128, b1, b+120, l2, bZ, gk+8965, b1)
	a = m.M
	if gl < b1 {
		goto j
	}
	cI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cI != 0 {
		b2 = cI
		goto aW
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cJ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cJ + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a9
	b2 = a9
aW:
	if l2 != 0 {
		i = b2
		goto B
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gm != 0 {
		i = b2
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+112))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ba + 8965
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ba + 104833
	gn = m.G12
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_Format(m, gp, ba+104287, b+96)
	a = m.M
	goto j
aJ:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cH = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < cH {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = cH + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b0
	goto P
aL:
	cX = m.Env.PySequence_Tuple(m, E)
	a = m.M
	if cX != 0 {
		F = cX
		goto S
	}
	ad = 0
	bF = ad
	ak = z
	bG = ad
	bH = ad
	bI = 665
	bJ = ad
	bK = ad
	bL = ad
	goto v
V:
	c2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c2 {
		goto W
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = c3
	if c3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
W:
	c4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c4 {
		goto X
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c5
	if c5 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gI = m.G31
	if c6 == gI {
		goto aZ
	}
	gJ = m.G32
	if c6 != gJ {
		goto a0
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if c7 != 6 {
		an = c7
		goto Y
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c9 {
		b7 = c8
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c9 + 1
	gK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b7 = gK
a1:
	bg = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	da = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < da {
		b8 = b7
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = da + 1
	gL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b8 = gL
a2:
	bh = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	db = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < db {
		b9 = b8
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = db + 1
	gM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b9 = gM
a3:
	bi = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < dc {
		ca = b9
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = dc + 1
	gN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ca = gN
a4:
	bj = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dd {
		de = ca
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dd + 1
	gO = *(*int32)(unsafe.Add(a, uint32(s)+12))
	de = gO
a5:
	cb = *(*int32)(unsafe.Add(a, uint32(de)+20))
	df = *(*int32)(unsafe.Add(a, uint32(cb)))
	if df <= 1073741823 {
		dq = bf
		dr = bg
		ds = bi
		dt = bj
		ce = cb
		du = bh
		dv = df
		goto Z
	}
	ao = bf
	ap = bg
	aq = bi
	ar = bj
	as = cb
	at = bh
aa:
	dw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dw {
		c = ao
		f = ap
		g = aq
		e = ar
		d = as
		h = at
		goto f
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dx
	if dx == 0 {
		dG = ao
		dH = ap
		dI = s
		dJ = aq
		dK = ar
		dL = as
		dM = at
		goto ab
	}
	c = ao
	f = ap
	g = aq
	e = ar
	d = as
	h = at
f:
	dN = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[222])))
	cg = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[224])))
	g6 = *(*int32)(unsafe.Add(a, uint32(cg)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, g5, cg, g6)
	a = m.M
	if aw == 0 {
		goto a6
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dO < 1073741824 {
		goto a7
	}
	if i == aw {
		goto C
	}
ac:
	hj = m.G9
	if i == hj {
		goto ad
	}
	hk = m.G10
	if i == hk {
		goto ad
	}
	hl = m.G5
	if i != hl {
		goto a8
	}
ad:
	hm = m.G9
	d4 = base.B2i32(i == hm)
a9:
	if d4 == 0 {
		t = i
		goto D
	}
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[226])))
	hp = m.Env.PyObject_GetOptionalAttr(m, E, ho, b+128)
	a = m.M
	if hp != 0 {
		goto ba
	}
	hq = m.G9
	d5 = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < d5 {
		goto bb
	}
	hr = m.G9
	*(*int32)(unsafe.Add(a, uint32(hr))) = d5 + 1
bb:
	hs = m.G9
	R = hs
	az = 1
g:
	d9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d9 {
		goto ae
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ea
	if ea != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ae:
	if az != 0 {
		t = i
		goto D
	}
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eb
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hw
	bp = 669
	hx = m.G22
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	aA = Fn10701(m, hy, b+132, -2147483647)
	a = m.M
	if aA == eb {
		j = c
		k = i
		l = f
		n = g
		o = e
		p = d
		q = bp
		r = h
		goto a
	}
	cl = 0
	Fn10744(m, aA, cl, cl, cl)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ec {
		j = c
		k = i
		l = f
		n = g
		o = e
		p = d
		q = bp
		r = h
		goto a
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ed
	if ed != 0 {
		j = c
		k = i
		l = f
		n = g
		o = e
		p = d
		q = bp
		r = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	j = c
	k = i
	l = f
	n = g
	o = e
	p = d
	q = bp
	r = h
	goto a
aM:
	c0 = 0
	c1 = m.Env.PyObject_Call(m, z, F, c0)
	a = m.M
	if c1 != 0 {
		s = c1
		goto V
	}
	bC = 665
	bD = c0
	goto u
aN:
	b6 = 0
	cZ = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, z, F, b6)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cZ != 0 {
		s = cZ
		goto V
	}
	gE = m.Env.PyErr_Occurred(m)
	a = m.M
	if gE != 0 {
		bC = b5
		bD = b6
		goto u
	}
	gF = m.G1
	gG = m.G19
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	m.Env.PyErr_SetString(m, gH, gF+43629)
	a = m.M
	bC = b5
	bD = b6
	goto u
af:
	fz = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fz {
		j = bu
		k = i
		l = bv
		n = bx
		o = by
		p = bz
		q = bA
		r = bB
		goto a
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fA
	if fA != 0 {
		j = bu
		k = i
		l = bv
		n = bx
		o = by
		p = bz
		q = bA
		r = bB
		goto a
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	j = bu
	k = i
	l = bv
	n = bx
	o = by
	p = bz
	q = bA
	r = bB
	goto a
E:
	aM = 0
	bu = aM
	bv = aM
	bw = s
	bx = aM
	by = aM
	bz = cz
	bA = cA
	bB = aM
	goto af
b:
	fw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fw {
		goto ag
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fx
	if fx != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ag:
	iW = Fn10874(m)
	a = m.M
	if iW != 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ
	iX = m.G1
	iY = m.G22
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_Format(m, iZ, iX+45284, b+48)
	a = m.M
bc:
	fy = 664
	aL = 0
	if ag == aL {
		aN = P
		cB = aL
		aO = ah
		cC = fy
		cD = aL
		cE = ai
		aP = aj
		goto aO
	}
	bF = P
	ak = ag
	bG = ah
	bH = aL
	bI = fy
	bJ = aL
	bK = ai
	bL = aj
	goto v
ab:
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
	c = dG
	f = dH
	g = dJ
	e = dK
	d = dL
	h = dM
	goto f
bd:
	dy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dy {
		goto ah
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dz
	if dz != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	O = *(*int32)(unsafe.Add(a, uint32(gX)+112))
	P = m.T0[O].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if P != 0 {
		goto be
	}
	au = 0
	ag = au
	ah = au
	aJ = gW + 21920
	aK = au
	ai = au
	aj = au
	goto b
ai:
	cz = 0
	cA = 664
	goto E
a0:
	v = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if v != 0 {
		goto bd
	}
	goto ai
Z:
	*(*int32)(unsafe.Add(a, uint32(ce))) = dv + 1
	ao = dq
	ap = dr
	aq = ds
	ar = dt
	as = ce
	at = du
	goto aa
bf:
	bk = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dk {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dk + 1
bg:
	bl = *(*int32)(unsafe.Add(a, uint32(s)+20))
	dl = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dl {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dl + 1
bh:
	bm = *(*int32)(unsafe.Add(a, uint32(s)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dm {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dm + 1
bi:
	bn = *(*int32)(unsafe.Add(a, uint32(s)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dn {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dn + 1
bj:
	bo = *(*int32)(unsafe.Add(a, uint32(s)+32))
	do = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < do {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = do + 1
bk:
	cd = *(*int32)(unsafe.Add(a, uint32(s)+36))
	dp = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741824 <= dp {
		ao = bk
		ap = bl
		aq = bn
		ar = bo
		as = cd
		at = bm
		goto aa
	}
	dq = bk
	dr = bl
	ds = bn
	dt = bo
	ce = cd
	du = bm
	dv = dp
	goto Z
Y:
	if an < 7 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 6
	gP = m.G1
	gQ = m.G22
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_Format(m, gR, gP+104371, b+16)
	a = m.M
	goto ai
aZ:
	dg = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if dg == 6 {
		goto bf
	}
	an = dg
	goto Y
bl:
	cc = 0
	dh = 664
	if an < cc {
		cz = cc
		cA = dh
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	di = m.G1
	if an == 1 {
		goto bm
	}
	dj = 21920
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = di + dj
	gT = m.G22
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_Format(m, gU, di+45284, b+32)
	a = m.M
	cz = cc
	cA = dh
	goto E
bm:
	dj = 104833
	goto bn
be:
	gY = m.G1
	cf = 0
	A = m.T0[O].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if A != 0 {
		goto bo
	}
	dA = 0
	dB = gY + 104833
	dC = 1
bp:
	dD = 0
	ag = dA
	ah = dD
	aJ = dB
	aK = dC
	ai = cf
	aj = dD
	goto b
bq:
	g0 = m.G1
	Q = m.T0[O].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if Q != 0 {
		goto br
	}
	ag = A
	ah = 0
	aJ = g0 + 21920
	aK = 3
	ai = cf
	aj = G
	goto b
bo:
	gZ = m.G1
	G = m.T0[O].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if G != 0 {
		goto bq
	}
	dA = A
	dB = gZ + 21920
	dC = 2
	goto bp
br:
	g1 = m.G1
	ae = m.T0[O].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ae == 0 {
		ag = A
		ah = Q
		aJ = g1 + 21920
		aK = 4
		ai = cf
		aj = G
		goto b
	}
	g2 = m.G1
	av = m.T0[O].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if av == 0 {
		ag = A
		ah = Q
		aJ = g2 + 21920
		aK = 5
		ai = ae
		aj = G
		goto b
	}
	g3 = m.T0[O].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	g4 = Fn10872(m, g3, 6)
	a = m.M
	if !(0 <= g4) {
		bF = P
		ak = A
		bG = Q
		bH = av
		bI = 664
		bJ = v
		bK = ae
		bL = G
		goto v
	}
	dE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dE {
		c = P
		f = A
		g = Q
		e = ae
		d = av
		h = G
		goto f
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dF
	if dF != 0 {
		c = P
		f = A
		g = Q
		e = ae
		d = av
		h = G
		goto f
	}
	dG = P
	dH = A
	dI = v
	dJ = Q
	dK = ae
	dL = av
	dM = G
	goto ab
D:
	hz = m.G9
	if t == hz {
		goto aj
	}
	hA = m.G10
	if t == hA {
		goto aj
	}
	hB = m.G5
	if t != hB {
		goto bs
	}
aj:
	hC = m.G9
	ef = base.B2i32(t == hC)
bt:
	if ef == 0 {
		goto bu
	}
	I = c
	J = g
	K = e
	L = f
h:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e5 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e5 + 1
bv:
	e6 = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[222])))
	cp = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[225])))
	iO = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, iN, cp, iO)
	a = m.M
	if aE == 0 {
		goto bw
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e7 {
		D = aE
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = e7 + 1
	D = aE
ak:
	iS = *(*int32)(unsafe.Add(a, uint32(D)+4))
	iT = m.G21
	if iS == iT {
		goto bx
	}
	fe = b + 128 | 4
	af = 0
	aF = D
	ff = -2147483643
by:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = af
	aG = Fn10701(m, aF, fe, ff)
	a = m.M
	if af == 0 {
		goto F
	}
	fg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fg {
		goto F
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fh
	if fh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
F:
	fi = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fi {
		goto al
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fj
	if fj != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
al:
	if aG == 0 {
		goto G
	}
	iU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iV = m.G21
	if iU == iV {
		goto bz
	}
	N = 0
	bs = b + 132
	T = d
	bt = -2147483647
H:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	fo = Fn10701(m, T, bs, bt)
	a = m.M
	if N == 0 {
		goto I
	}
	fp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fp {
		goto I
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fq
	if fq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	fr = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fr {
		goto am
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fs
	if fs != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
am:
	ft = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ft {
		goto an
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fu
	if fu != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	if fo == 0 {
		goto bA
	}
	a0 = I
	a1 = t
	a2 = L
	a3 = fo
	a4 = J
	a5 = K
	a6 = d
	a7 = h
	goto Q
C:
	dS = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[222])))
	cj = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[228])))
	hc = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hb, cj, hc)
	a = m.M
	if ay == 0 {
		goto bB
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dT {
		B = ay
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dT + 1
	B = ay
ao:
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[226])))
	hi = m.Env.PyObject_GetOptionalAttr(m, E, hh, b+128)
	a = m.M
	if hi != 0 {
		goto bC
	}
	dW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dW {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dW + 1
bD:
	dY = B
bE:
	dZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dZ {
		goto ap
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d0
	if d0 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	d1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d1 {
		goto aq
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d2
	if d2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aq:
	t = dY
	goto D
ar:
	if 1073741823 < ci {
		goto as
	}
	dR = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dR
	if dR != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	if i != ax {
		goto ac
	}
	goto C
a6:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto at
	}
	g7 = m.G16
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_GivenExceptionMatches(m, dQ, g8)
	a = m.M
	if g9 != 0 {
		goto bF
	}
	j = c
	k = i
	l = f
	n = g
	o = e
	p = d
	q = 666
	r = h
	goto a
a7:
	dP = dO + 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dP
	ax = aw
	ci = dP
	goto ar
at:
	ch = Fn10718(m, cg)
	a = m.M
	if ch != 0 {
		goto bG
	}
	j = c
	k = i
	l = f
	n = g
	o = e
	p = d
	q = 666
	r = h
	goto a
bF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bG:
	ha = *(*int32)(unsafe.Add(a, uint32(ch)))
	ax = ch
	ci = ha
	goto ar
as:
	if i != ax {
		goto ac
	}
	goto C
bB:
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto au
	}
	hd = m.G16
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_GivenExceptionMatches(m, dU, he)
	a = m.M
	if hf != 0 {
		goto bH
	}
	j = c
	k = i
	l = f
	n = g
	o = e
	p = d
	q = 667
	r = h
	goto a
au:
	dV = Fn10718(m, cj)
	a = m.M
	if dV != 0 {
		B = dV
		goto ao
	}
	j = c
	k = i
	l = f
	n = g
	o = e
	p = d
	q = 667
	r = h
	goto a
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bC:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if dX != 0 {
		dY = dX
		goto bE
	}
	bu = c
	bv = f
	bw = B
	bx = g
	by = e
	bz = d
	bA = 667
	bB = h
	goto af
av:
	j = c
	k = i
	l = f
	n = g
	o = e
	p = d
	q = 668
	r = h
	goto a
a8:
	d3 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if d3 < 0 {
		goto av
	}
	d4 = d3
	goto a9
ba:
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if y == 0 {
		goto av
	}
	d6 = m.G9
	ck = base.B2i32(y == d6)
	if y == d6 {
		R = y
		az = ck
		goto g
	}
	ht = m.G10
	if y == ht {
		R = y
		az = ck
		goto g
	}
	hu = m.G5
	if y == hu {
		R = y
		az = ck
		goto g
	}
	d7 = 0
	d8 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if d7 <= d8 {
		R = y
		az = d8
		goto g
	}
	aQ = c
	aR = i
	aS = f
	aT = y
	aU = g
	aV = e
	aW = d
	aX = 668
	aY = d7
	aZ = h
	goto z
bs:
	ee = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= ee {
		ef = ee
		goto bt
	}
	j = c
	k = t
	l = f
	n = g
	o = e
	p = d
	q = 672
	r = h
	goto a
J:
	j = cw
	k = t
	l = cy
	n = cu
	o = cv
	p = d
	q = cx
	r = h
	goto a
bu:
	hD = m.G9
	if f == hD {
		goto aw
	}
	hE = m.G10
	if f == hE {
		goto aw
	}
	hF = m.G5
	if f != hF {
		goto bI
	}
aw:
	hG = m.G9
	eh = base.B2i32(f == hG)
bJ:
	if eh == 0 {
		goto bK
	}
	x = f
c:
	im = m.G9
	if c == im {
		goto ax
	}
	in = m.G10
	if c == in {
		goto ax
	}
	io = m.G5
	if c != io {
		goto bL
	}
ax:
	ip = m.G9
	eR = base.B2i32(c == ip)
bM:
	if eR == 0 {
		goto bN
	}
	C = c
K:
	iv = m.G9
	if g == iv {
		goto ay
	}
	iw = m.G10
	if g == iw {
		goto ay
	}
	ix = m.G5
	if g != ix {
		goto bO
	}
ay:
	iy = m.G9
	eW = base.B2i32(g == iy)
bP:
	if eW == 0 {
		goto bQ
	}
	H = g
L:
	iE = m.G9
	if e == iE {
		goto az
	}
	iF = m.G10
	if e == iF {
		goto az
	}
	iG = m.G5
	if e != iG {
		goto bR
	}
az:
	iH = m.G9
	e1 = base.B2i32(e == iH)
bS:
	if e1 == 0 {
		goto bT
	}
	I = C
	J = H
	K = e
	L = x
	goto h
bI:
	eg = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= eg {
		eh = eg
		goto bJ
	}
	j = c
	k = t
	l = f
	n = g
	o = e
	p = d
	q = 673
	r = h
	goto a
bK:
	hH = m.G9
	if c == hH {
		goto aA
	}
	hI = m.G10
	if c == hI {
		goto aA
	}
	hJ = m.G5
	if c != hJ {
		goto bU
	}
aA:
	hK = m.G9
	ej = base.B2i32(c == hK)
bV:
	if ej == 0 {
		goto M
	}
	ek = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[222])))
	cm = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[229])))
	hM = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, hL, cm, hM)
	a = m.M
	if aB == 0 {
		goto bW
	}
	el = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < el {
		S = aB
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = el + 1
	S = aB
aB:
	eo = 0
	ep = m.Env.PySequence_Contains(m, S, c)
	a = m.M
	if eo <= ep {
		goto bX
	}
	bN = c
	bO = t
	bP = f
	bQ = S
	bR = g
	bS = e
	bT = d
	bU = 674
	bV = eo
	bW = h
	goto aQ
bU:
	ei = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ei {
		ej = ei
		goto bV
	}
	j = c
	k = t
	l = f
	n = g
	o = e
	p = d
	q = 674
	r = h
	goto a
aC:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	x = eP
	goto c
M:
	ij = m.G5
	eL = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < eL {
		goto bY
	}
	ik = m.G5
	*(*int32)(unsafe.Add(a, uint32(ik))) = eL + 1
bY:
	eM = *(*int32)(unsafe.Add(a, uint32(f)))
	il = m.G5
	if 1073741823 < eM {
		x = il
		goto c
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eN
	eO = m.G5
	if eN != 0 {
		x = eO
		goto c
	}
	eP = eO
	goto aC
bW:
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em == 0 {
		goto aD
	}
	hN = m.G16
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = m.Env.PyErr_GivenExceptionMatches(m, em, hO)
	a = m.M
	if hP != 0 {
		goto bZ
	}
	j = c
	k = t
	l = f
	n = g
	o = e
	p = d
	q = 674
	r = h
	goto a
aD:
	en = Fn10718(m, cm)
	a = m.M
	if en != 0 {
		S = en
		goto aB
	}
	j = c
	k = t
	l = f
	n = g
	o = e
	p = d
	q = 674
	r = h
	goto a
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
bX:
	eq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eq {
		goto aE
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = er
	if er != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aE:
	if ep != 1 {
		goto M
	}
	hQ = m.G9
	if h == hQ {
		goto aF
	}
	hR = m.G10
	if h == hR {
		goto aF
	}
	hS = m.G5
	if h != hS {
		goto b0
	}
aF:
	hT = m.G9
	et = base.B2i32(h == hT)
b1:
	if et == 0 {
		goto aG
	}
	eu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+56))
	if ev == 0 {
		goto b2
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	if ew != 0 {
		goto b3
	}
b2:
	hU = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = hU
	hV = m.G1
	hW = m.G12
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_Format(m, hX, hV+61493, b)
	a = m.M
	j = c
	k = t
	l = f
	n = g
	o = e
	p = d
	q = 674
	r = h
	goto a
b0:
	es = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= es {
		et = es
		goto b1
	}
	j = c
	k = t
	l = f
	n = g
	o = e
	p = d
	q = 674
	r = h
	goto a
aG:
	ig = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[230])))
	eI = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < eI {
		br = co
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = eI + 1
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[230])))
	br = ii
b4:
	eJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eJ {
		x = br
		goto c
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eK
	if eK != 0 {
		x = br
		goto c
	}
	eP = br
	goto aC
b3:
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[231])))
	u = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, h, h0)
	a = m.M
	if u == 0 {
		j = c
		k = t
		l = f
		n = g
		o = e
		p = d
		q = 674
		r = h
		goto a
	}
	h1 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[232])))
	if u != ex {
		goto b5
	}
	bq = 1
N:
	eG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eG {
		goto aH
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eH
	if eH != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aH:
	if bq == 0 {
		goto M
	}
	goto aG
b5:
	h2 = m.G5
	if u == h2 {
		bq = 0
		goto N
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	h4 = m.G27
	if h3 != h4 {
		goto b6
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if h5 != 1 {
		goto b7
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cn = aC & 32
	ey = int32(uint32(aC)>>2) & 7
	if ey == 1 {
		goto b8
	}
	if ey != 2 {
		goto b9
	}
	if cn == 0 {
		goto ca
	}
	if aC&64 != 0 {
		goto cb
	}
	ez = 28
cc:
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(u+ez))))
	aD = h6
i:
	if aD == 47 {
		eD = 2
		goto cd
	}
b7:
	eD = 3
cd:
	bq = base.B2i32(2 == eD)
	goto N
b6:
	eE = 0
	ie = m.Env.PyObject_RichCompare(m, u, ex, int32(2))
	a = m.M
	eF = Fn10856(m, ie)
	a = m.M
	if eE <= eF {
		bq = eF
		goto N
	}
	aQ = c
	aR = t
	aS = f
	aT = u
	aU = g
	aV = e
	aW = d
	aX = 674
	aY = eE
	aZ = h
	goto z
b9:
	if cn == 0 {
		goto ce
	}
	if aC&64 != 0 {
		goto cf
	}
	eB = 28
cg:
	eC = u + eB
ch:
	id = *(*int32)(unsafe.Add(a, uint32(eC)))
	aD = id
	goto i
ca:
	ia = *(*int32)(unsafe.Add(a, uint32(u)+28))
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(ia))))
	aD = ib
	goto i
b8:
	if cn == 0 {
		goto ci
	}
	if aC&64 != 0 {
		goto cj
	}
	eA = 28
ck:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(u+eA))))
	aD = h7
	goto i
cb:
	ez = 20
	goto cc
ci:
	h8 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(h8))))
	aD = h9
	goto i
cj:
	eA = 20
	goto ck
ce:
	ic = *(*int32)(unsafe.Add(a, uint32(u)+28))
	eC = ic
	goto ch
cf:
	eB = 20
	goto cg
bL:
	eQ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= eQ {
		eR = eQ
		goto bM
	}
	j = c
	k = t
	l = x
	n = g
	o = e
	p = d
	q = 678
	r = h
	goto a
bN:
	iq = m.G5
	eS = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < eS {
		goto cl
	}
	ir = m.G5
	*(*int32)(unsafe.Add(a, uint32(ir))) = eS + 1
cl:
	eT = *(*int32)(unsafe.Add(a, uint32(c)))
	is = m.G5
	if 1073741823 < eT {
		C = is
		goto K
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eU
	it = m.G5
	if eU != 0 {
		C = it
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	iu = m.G5
	C = iu
	goto K
bO:
	eV = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= eV {
		eW = eV
		goto bP
	}
	cu = g
	cv = e
	cw = C
	cx = 679
	cy = x
	goto J
bQ:
	iz = m.G5
	eX = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < eX {
		goto cm
	}
	iA = m.G5
	*(*int32)(unsafe.Add(a, uint32(iA))) = eX + 1
cm:
	eY = *(*int32)(unsafe.Add(a, uint32(g)))
	iB = m.G5
	if 1073741823 < eY {
		H = iB
		goto L
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eZ
	iC = m.G5
	if eZ != 0 {
		H = iC
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	iD = m.G5
	H = iD
	goto L
bR:
	e0 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= e0 {
		e1 = e0
		goto bS
	}
	cu = H
	cv = e
	cw = C
	cx = 680
	cy = x
	goto J
bT:
	iI = m.G5
	e2 = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < e2 {
		goto cn
	}
	iJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(iJ))) = e2 + 1
cn:
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	iK = m.G5
	if 1073741823 < e3 {
		I = C
		J = H
		K = iK
		L = x
		goto h
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e4
	iL = m.G5
	if e4 != 0 {
		I = C
		J = H
		K = iL
		L = x
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	iM = m.G5
	I = C
	J = H
	K = iM
	L = x
	goto h
G:
	fv = 0
	fJ = t
	fK = fv
	fL = d
	fM = I
	fN = 681
	fO = fv
	bM = d
	fP = J
	fQ = K
	fR = L
	fS = h
	goto aP
bw:
	e8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e8 == 0 {
		goto co
	}
	iP = m.G16
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_GivenExceptionMatches(m, e8, iQ)
	a = m.M
	if iR == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	e9 = Fn10718(m, cp)
	a = m.M
	if e9 == 0 {
		goto G
	}
	D = e9
	goto ak
bx:
	cq = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fa {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = fa + 1
cp:
	fb = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fb {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fb + 1
cq:
	fc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fc {
		goto aI
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fd
	if fd != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aI:
	fe = b + 128
	af = cr
	aF = cq
	ff = 6
	goto by
bz:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fk {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fk + 1
cr:
	fl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fl {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = fl + 1
cs:
	cs = 2
	ct = b + 128
	fm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fm {
		N = aI
		bs = ct
		T = aH
		bt = cs
		goto H
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fn
	if fn != 0 {
		N = aI
		bs = ct
		T = aH
		bt = cs
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	N = aI
	bs = ct
	T = aH
	bt = cs
	goto H
bA:
	cu = J
	cv = K
	cw = I
	cx = 681
	cy = L
	goto J
}
func Fn11214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gv, b, bC, gw, aQ, cE, bD, cF, bE, cG, bF, cH, bG, cI, gx, gy int32
	var bH, cJ, bI, cK, bJ, cL, bK, cM, aR, gz, gA, gB, gC, gD, cN, cO int32
	var bL, cP, bM, gE, cQ, cR, bN, ah, ai, gF, gG, gH, gI, cS, cT, cU int32
	var q, gJ, gK, gL, gM, bO, gN, ao, cV, cW, gO, gP, gQ, cX, A, gR int32
	var gS, bP, bQ, cY, cZ, c0, c1, ap, aj, c2, c3, r, c4, c5, c6, c7 int32
	var bR, c8, aS, gT, bS, c9, aq, gU, da, gV, gW, db, dc, dd, gX, aT int32
	var bT, gY, de, gZ, ar, bU, e, aU, aV, g0, aW, B, E, v, I, h int32
	var J, g1, g2, df, g3, bV, dg, bW, dh, bX, di, bY, dj, dk, g4, g5 int32
	var g6, dl, dm, g7, g8, g9, ha, dn, do, dp, dq, dr, ds, aX, j, bZ int32
	var dt, du, dv, dw, hb, hc, w, dx, dy, b0, dz, dA, hd, he, x, dB int32
	var b1, dC, dD, dE, dF, dG, hf, hg, n, dH, b2, dI, dJ, dK, dL, dM int32
	var b3, dN, aY, p, d, k, dO, ak, dP, dQ, dR, dS, K, hh, b4, L int32
	var hi, dT, b5, dU, b6, dV, hj, F, g, i, dW, as, hk, hl, at, au int32
	var dX, dY, b7, b8, dZ, d0, G, N, aZ, a0, C, d1, d2, d3, d4, d5 int32
	var d6, d7, d8, d9, ea, eb, hm, hn, ho, hp, c, a1, ec, ed, ee, ef int32
	var eg, hq, b9, hr, av, eh, ei, hs, ht, hu, ej, al, ek, hv, hw, aw int32
	var el, em, en, eo, ep, eq, hx, hy, hz, ca, hA, hB, er, hC, es, hD int32
	var hE, hF, hG, f, et, eu, ev, ew, ex, hH, cb, hI, ax, ey, ez, hJ int32
	var hK, hL, eA, D, hM, hN, cc, cd, eB, eC, eD, eE, ay, am, eF, eG int32
	var y, eH, eI, eJ, eK, eL, hO, hP, hQ, hR, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, a2, eU, eV, eW, eX, eY, eZ, hS, hT, hU, hV, e0, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, ce, cf, cg, z, o, fa, hW, l, hX int32
	var O, hY, u, hZ, h0, h1, az, ch, ci, fb, fc, cj, ck, fd, cl, h2 int32
	var cm, fe, h3, ff, cn, fg, co, cp, fh, fi, cq, fj, h4, s, a3, h5 int32
	var h6, fk, a4, fl, fm, fn, fo, a5, fp, fq, fr, fs, ft, fu, fv, fw int32
	var fx, fy, h7, cr, fz, fA, aA, fB, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var cs, ct, cu, P, Q, R, fK, aB, aC, aD, aE, fL, a6, fM, fN, fO int32
	var fP, fQ, fR, fS, a7, a8, a9, ba, bb, bc, bd, be, S, an, T, U int32
	var V, W, X, Y, Z, fT, fU, fV, fW, fX, fY, aF, aG, aH, aI, aJ int32
	var aK, fZ, aL, cv, cw, cx, cy, cz, cA, cB, f0, bf, bg, bh, aM, bi int32
	var bj, bk, bl, h8, cC, bm, bn, bo, cD, bp, bq, br, bs, f1, aa, ab int32
	var ac, ad, ae, af, ag, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, t int32
	var H, bt, gc, gd, bu, ge, gf, bv, gg, gh, bw, gi, gj, aN, bx, h9 int32
	var ia, ib, by, gk, gl, bz, gm, gn, bA, gp, gq, bB, gr, gs, gt, aO int32
	var aP int32
	var gu, ic, id int64
	_, _ = gB, ib
	gv = m.G0
	b = gv - 112
	m.G0 = b
	gu = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gu
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gu
	bC = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gw
	ic = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = id
	if l3 == 0 {
		goto ad
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aQ < 0 {
		goto f
	}
	if aQ == 0 {
		goto ad
	}
	cE = l1 + l2<<2
	switch l2 {
	case 0:
		goto aT
	case 1:
		goto ae
	case 2:
		goto af
	case 3:
		goto ag
	case 4:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aR + 63882
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aR + 21920
	gz = m.G12
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, aR+104287, b)
	a = m.M
g:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bz == 0 {
		goto n
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gm {
		goto n
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gn
	if gn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
n:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bA == 0 {
		goto o
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gp {
		goto o
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gq
	if gq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
o:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bB == 0 {
		goto p
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gr {
		goto p
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gs
	if gs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
p:
	gt = m.G1
	Fn11017(m, gt+63877, 474, gt+2551)
	a = m.M
	aO = b
	aP = 0
h:
	m.G0 = aO + 112
	return aP
f:
	by = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if by == 0 {
		goto g
	}
	gk = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gk {
		goto g
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gl
	if gl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	bx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bx + 63882
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bx + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bx + 21920
	h9 = m.G12
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_Format(m, ia, bx+104287, b+32)
	a = m.M
	goto f
aW:
	aN = ai + 2
	goto d
aX:
	aN = ai + 3
	goto d
i:
	cU = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gL = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gM = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[236])))
	bO = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[237])))
	gN = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gM, bO, gN)
	a = m.M
	if ao == 0 {
		goto aY
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cV {
		A = ao
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cV + 1
	A = ao
ah:
	gR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gS = m.G21
	if gR == gS {
		goto aZ
	}
	ap = A
	aj = 0
	c2 = b + 68
	c3 = -2147483646
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gL
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	r = Fn11007(m, ap, c2, c3)
	a = m.M
	if aj == 0 {
		goto q
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c4 {
		goto q
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c5
	if c5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	c6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c6 {
		goto ai
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c7
	if c7 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ai:
	bR = 0
	if r == bR {
		fZ = bR
		goto aj
	}
	c8 = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(c8)))
	if r != c8 {
		goto a1
	}
	gT = m.G5
	if 1073741823 < aS {
		t = b
		H = gT
		goto j
	}
	bS = m.G5
	c9 = aS + 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = c9
	aq = 0
	cC = c9
	bm = aq
	bn = aq
	bo = b
	cD = bS
	bp = aq
	bq = bS
	br = aq
	bs = aq
a2:
	if 1073741823 < cC {
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = bq
		af = br
		ag = bs
		goto r
	}
	f1 = cC + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = f1
	if f1 != 0 {
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = bq
		af = br
		ag = bs
		goto r
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	aa = bm
	ab = bn
	ac = bo
	ad = bp
	ae = bq
	af = br
	ag = bs
r:
	if af == 0 {
		goto s
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f2 {
		goto s
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = f3
	if f3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
s:
	if ab == 0 {
		goto t
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f4 {
		goto t
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f5
	if f5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
t:
	if aa == 0 {
		goto u
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f6 {
		goto u
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f7
	if f7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
u:
	if ag == 0 {
		goto v
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < f8 {
		goto v
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = f9
	if f9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
v:
	if ad == 0 {
		t = ac
		H = ae
		goto j
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ga {
		t = ac
		H = ae
		goto j
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gb
	if gb != 0 {
		t = ac
		H = ae
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	t = ac
	H = ae
j:
	bt = *(*int32)(unsafe.Add(a, uint32(t)+96))
	if bt == 0 {
		goto w
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gc {
		goto w
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gd
	if gd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
w:
	bu = *(*int32)(unsafe.Add(a, uint32(t)+100))
	if bu == 0 {
		goto x
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ge {
		goto x
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gf
	if gf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
x:
	bv = *(*int32)(unsafe.Add(a, uint32(t)+104))
	if bv == 0 {
		goto y
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < gg {
		goto y
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = gh
	if gh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
y:
	bw = *(*int32)(unsafe.Add(a, uint32(t)+108))
	if bw == 0 {
		aO = t
		aP = H
		goto h
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gi {
		aO = t
		aP = H
		goto h
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gj
	if gj != 0 {
		aO = t
		aP = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	aO = t
	aP = H
	goto h
ak:
	cN = 0
	cO = (cN - l2) & 3
	if cO == cN {
		bN = l2
		goto a3
	}
	bL = b + 96 + l2<<2
	cP = cO
	bM = l2
a4:
	gE = *(*int32)(unsafe.Add(a, uint32(bL)))
	if gE == 0 {
		aN = bM
		goto d
	}
	cQ = bM + 1
	cR = cP + -1
	if cR != 0 {
		bL = bL + 4
		cP = cR
		bM = cQ
		goto a4
	}
	bN = cQ
a3:
	if uint32(l2+-1) < 3 {
		goto i
	}
	ah = b + 96 + bN<<2
	ai = bN
a5:
	gF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if gF == 0 {
		aN = ai
		goto d
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if gG != 0 {
		goto a6
	}
	aN = ai + 1
	goto d
aT:
	gC = m.G1
	gD = Fn11118(m, l3, cE, b+64, b+96, l2, aQ, gC+63882)
	a = m.M
	if gD < 0 {
		goto f
	}
	goto ak
ad:
	if l2 != 4 {
		goto aV
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cJ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cJ + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cK {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cK + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cL {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cL + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cM {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cM + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK
	goto i
ae:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)))
	cI = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cI {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cI + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bG
	gx = m.G1
	gy = Fn11118(m, l3, cE, b+64, b+96, l2, aQ, gx+63882)
	a = m.M
	if gy < 0 {
		goto f
	}
	if 3 < uint32(l2) {
		goto i
	}
	goto ak
af:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cH {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cH + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bF
	goto ae
ag:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < cG {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = cG + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bE
	goto af
aU:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cF {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cF + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bD
	goto ag
a6:
	gH = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	if gH == 0 {
		goto aW
	}
	gI = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	if gI == 0 {
		goto aX
	}
	cS = 4
	cT = ai + cS
	if cT != cS {
		ah = ah + 16
		ai = cT
		goto a5
	}
	goto i
z:
	if aM == 0 {
		aa = bf
		ab = bg
		ac = bh
		ad = bi
		ae = bj
		af = bk
		ag = bl
		goto r
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	cC = h8
	bm = bf
	bn = bg
	bo = bh
	cD = aM
	bp = bi
	bq = bj
	br = bk
	bs = bl
	goto a2
A:
	f0 = m.G1
	Fn11017(m, f0+63877, cx, f0+2551)
	a = m.M
	bf = cv
	bg = cw
	bh = b
	aM = cy
	bi = cz
	bj = 0
	bk = cA
	bl = cB
	goto z
aj:
	aL = 0
	cv = aL
	cw = aL
	cx = 483
	cy = aL
	cz = fZ
	cA = aL
	cB = aL
	goto A
al:
	fZ = 0
	goto aj
aY:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bf
	}
	gO = m.G16
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_GivenExceptionMatches(m, cW, gP)
	a = m.M
	if gQ == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cX = Fn11023(m, bO)
	a = m.M
	if cX == 0 {
		goto al
	}
	A = cX
	goto ah
aZ:
	bP = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cY {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cY + 1
bg:
	cZ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cZ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cZ + 1
bh:
	c0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c0 {
		goto am
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c1
	if c1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
am:
	ap = bP
	aj = bQ
	c2 = b + 64
	c3 = 3
	goto a0
a1:
	if 1073741823 < aS {
		goto bi
	}
	gU = m.G5
	*(*int32)(unsafe.Add(a, uint32(gU))) = aS + 1
bi:
	da = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gV = m.G32
	if da == gV {
		goto bj
	}
	gW = m.G31
	if da != gW {
		goto bk
	}
bj:
	db = 0
	dc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dc {
		bU = db
		e = r
		aU = db
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dc + 1
	dd = 0
	bU = dd
	e = r
	aU = dd
an:
	aV = b + 68
	g0 = m.G5
	aW = 0
	B = aW
	E = bU
	v = aW
	I = aW
	h = g0
	J = aW
ao:
	if aU != 0 {
		goto bl
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g2 = m.G32
	df = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if g1 != g2 {
		goto bm
	}
	if df <= E {
		goto k
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(g3+E<<2)))
	dg = *(*int32)(unsafe.Add(a, uint32(bV)))
	if dg < 1073741824 {
		bX = bV
		di = dg
		goto ap
	}
	bY = bV
aq:
	j = bY
	bZ = E + 1
bn:
	if B == 0 {
		goto B
	}
	dt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dt {
		goto B
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = du
	if du != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	dv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dv {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dv + 1
bo:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	w = m.Env.PyObject_VectorcallMethod(m, hc, b+64, int32(-2147483647), dw)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dx {
		goto ar
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dy
	if dy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ar:
	b0 = 0
	if w == b0 {
		goto C
	}
	dz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dz {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dz + 1
bp:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dA
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	x = m.Env.PyObject_VectorcallMethod(m, he, b+64, int32(-2147483647), dA)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dB {
		goto D
	}
	b1 = dB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b1
	if b1 != 0 {
		dD = b1
		goto bq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dC {
		goto D
	}
	dD = dC
bq:
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dE
	if dE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if x == 0 {
		goto C
	}
	dF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dF {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dF + 1
br:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dG
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	n = m.Env.PyObject_VectorcallMethod(m, hg, b+64, int32(-2147483647), dG)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dH {
		goto E
	}
	b2 = dH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b2
	if b2 != 0 {
		dJ = b2
		goto bs
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dI {
		goto E
	}
	dJ = dI
bs:
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dK
	if dK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	if n == 0 {
		goto C
	}
	if v == 0 {
		goto F
	}
	dL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dL {
		goto F
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dM
	if dM != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	b3 = m.Env.PyObject_Size(m, n)
	a = m.M
	if b3 != -1 {
		goto bt
	}
	a7 = j
	a8 = e
	a9 = n
	ba = 490
	bb = I
	bc = h
	bd = J
	be = b0
G:
	S = a7
	an = a8
	T = a9
	U = ba
	V = bb
	W = bc
	X = bd
	Y = be
	Z = 0
H:
	fT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fT {
		goto as
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fU
	if fU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
as:
	if Y == 0 {
		goto I
	}
	fV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fV {
		goto I
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fW
	if fW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
I:
	if Z == 0 {
		aF = S
		aG = T
		aH = U
		aI = V
		aJ = W
		aK = X
		goto l
	}
	fX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fX {
		aF = S
		aG = T
		aH = U
		aI = V
		aJ = W
		aK = X
		goto l
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fY
	if fY != 0 {
		aF = S
		aG = T
		aH = U
		aI = V
		aJ = W
		aK = X
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	aF = S
	aG = T
	aH = U
	aI = V
	aJ = W
	aK = X
l:
	cv = aG
	cw = aF
	cx = aH
	cy = r
	cz = aI
	cA = aJ
	cB = aK
	goto A
bk:
	gX = m.G5
	aT = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if aT == 0 {
		bT = 0
		cv = bT
		cw = bT
		cx = 488
		cy = r
		cz = bR
		cA = gX
		cB = bT
		goto A
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	de = *(*int32)(unsafe.Add(a, uint32(gY)+112))
	gZ = m.G5
	if de != 0 {
		bU = -1
		e = aT
		aU = de
		goto an
	}
	ar = 0
	a7 = ar
	a8 = aT
	a9 = ar
	ba = 488
	bb = ar
	bc = gZ
	bd = ar
	be = ar
	goto G
C:
	a7 = j
	a8 = e
	a9 = v
	ba = 489
	bb = I
	bc = h
	bd = J
	be = b0
	goto G
e:
	fL = *(*int32)(unsafe.Add(a, uint32(K)+92))
	a6 = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = F
	if a6 == 0 {
		goto J
	}
	fM = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fM {
		goto J
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fN
	if fN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
J:
	if g == 0 {
		goto K
	}
	fO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fO {
		goto K
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fP
	if fP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	fQ = 0
	if i == fQ {
		goto L
	}
	fR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fR {
		goto L
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fS
	if fS != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	S = j
	an = e
	T = n
	U = aB
	V = aC
	W = d
	X = aD
	Y = aE
	Z = fQ
	goto H
bu:
	aB = 503
	aC = f
	aD = c
	aE = 0
	goto e
k:
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dl {
		goto at
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dm
	if dm != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
at:
	g7 = m.G9
	if h == g7 {
		goto au
	}
	g8 = m.G10
	if h == g8 {
		goto au
	}
	g9 = m.G5
	if h != g9 {
		goto bv
	}
au:
	ha = m.G9
	do = base.B2i32(h == ha)
bw:
	if do == 0 {
		goto bx
	}
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	if dp <= 1073741823 {
		goto by
	}
	aX = h
M:
	bf = v
	bg = B
	bh = b
	aM = r
	bi = I
	bj = aX
	bk = h
	bl = J
	goto z
bl:
	dj = m.T0[aU].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if dj != 0 {
		j = dj
		bZ = E
		goto bn
	}
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto k
	}
	g4 = m.G23
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = Fn11044(m, dk, g5)
	a = m.M
	if g6 != 0 {
		goto bz
	}
	a7 = B
	a8 = e
	a9 = v
	ba = 488
	bb = I
	bc = h
	bd = J
	be = 0
	goto G
ap:
	*(*int32)(unsafe.Add(a, uint32(bX))) = di + 1
	bY = bX
	goto aq
bm:
	if df <= E {
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e+16+E<<2)))
	dh = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dh {
		bY = bW
		goto aq
	}
	bX = bW
	di = dh
	goto ap
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bv:
	dn = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= dn {
		do = dn
		goto bw
	}
	aF = B
	aG = v
	aH = 506
	aI = I
	aJ = h
	aK = J
	goto l
bx:
	dq = m.G5
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < dr {
		aX = dq
		goto M
	}
	ds = m.G5
	*(*int32)(unsafe.Add(a, uint32(ds))) = dr + 1
	aX = ds
	goto M
by:
	*(*int32)(unsafe.Add(a, uint32(h))) = dp + 1
	aX = h
	goto M
bt:
	if b3 < 1 {
		B = j
		E = bZ
		v = n
		goto ao
	}
	dN = 0
	aY = dN
	p = I
	d = h
	k = J
bA:
	dO = 491
	ak = Fn11148(m, n, aY)
	a = m.M
	if ak != 0 {
		goto bB
	}
	S = j
	an = e
	T = n
	U = dO
	V = p
	W = d
	X = k
	Y = 0
	Z = dN
	goto H
av:
	goto bu
bC:
	B = j
	E = bZ
	v = n
	I = P
	h = Q
	J = R
	goto ao
bB:
	dP = 0
	dQ = m.Env.PySequence_Contains(m, gJ, ak)
	a = m.M
	if !(dP <= dQ) {
		S = j
		an = e
		T = n
		U = dO
		V = p
		W = d
		X = k
		Y = dP
		Z = ak
		goto H
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dR {
		goto aw
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dS
	if dS != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aw:
	if dQ != 1 {
		P = p
		Q = d
		R = k
		goto c
	}
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(K)+92))
	b4 = hh
bD:
	L = *(*int32)(unsafe.Add(a, uint32(b4)))
	if L == 0 {
		goto bE
	}
	hi = m.G5
	if L != hi {
		goto bF
	}
bE:
	dT = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if dT != 0 {
		b4 = dT
		goto bD
	}
	b5 = 0
	F = b5
	g = b5
	i = b5
bG:
	dW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dW {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dW + 1
bH:
	as = m.Env.PyLong_FromSsize_t(m, aY)
	a = m.M
	if as == 0 {
		goto bI
	}
	hk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hl = m.G21
	if hk == hl {
		goto bJ
	}
	G = 0
	N = q
	aZ = aV
	a0 = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	C = Fn11007(m, N, aZ, a0)
	a = m.M
	if G == 0 {
		goto O
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d1 {
		goto O
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d2
	if d2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	d3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d3 {
		goto ax
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = d4
	if d4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ax:
	d5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d5 {
		goto ay
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d6
	if d6 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ay:
	d7 = 493
	if C == 0 {
		z = d7
		o = k
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+52))
	ea = *(*int32)(unsafe.Add(a, uint32(d8)+56))
	if ea == 0 {
		goto az
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	if eb == 0 {
		goto az
	}
	hm = m.T0[eb].(func(*base.Module, int32, int32) int32)(m, n, C)
	a = m.M
	c = hm
aA:
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if c == 0 {
		goto bK
	}
	if 1073741823 < a1 {
		goto aB
	}
	ec = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ec
	if ec != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aB:
	if k == 0 {
		goto P
	}
	ed = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ed {
		goto P
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ee
	if ee != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	ef = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ef {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ef + 1
bL:
	eg = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[236])))
	b9 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[241])))
	hr = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hq, b9, hr)
	a = m.M
	if av == 0 {
		goto bM
	}
	eh = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eh {
		al = av
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = eh + 1
	al = av
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	ek = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aw = m.Env.PyObject_VectorcallMethod(m, hw, b+64, int32(-2147483645), int32(0))
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		goto aD
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = em
	if em != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	en = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < en {
		goto aE
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eo
	if eo != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aE:
	ep = 494
	if aw != 0 {
		goto bN
	}
	z = ep
	o = c
b:
	fa = *(*int32)(unsafe.Add(a, uint32(K)+88))
	if fa != 0 {
		goto bO
	}
	l = 0
bP:
	hX = m.G22
	O = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = m.G41
	if l == O {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(hY)))
	if l == u {
		goto m
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+84))
	if -1 < h0 {
		goto aF
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if h1&64 == 0 {
		goto aF
	}
	if O == 0 {
		goto bQ
	}
	az = 1
	if l == O {
		s = az
		goto a
	}
	if l == u {
		s = az
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if ch != 0 {
		goto bR
	}
	ci = l
bS:
	if ci == 0 {
		goto bT
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ci)+128))
	if fb != O {
		ci = fb
		goto bS
	}
	s = az
a:
	a3 = s
Q:
	fk = a3
bU:
	if fk != 0 {
		goto m
	}
	aB = z
	aC = p
	aD = o
	aE = 0
	goto e
c:
	fK = aY + 1
	if fK != b3 {
		aY = fK
		p = P
		d = Q
		k = R
		goto bA
	}
	goto bC
bF:
	dU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dU {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dU + 1
bV:
	b6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dV {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dV + 1
bW:
	hj = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	F = L
	g = b6
	i = hj
	goto bG
R:
	P = cs
	Q = ct
	R = cu
	goto c
aG:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	cs = fH
	ct = fI
	cu = fJ
	goto R
aH:
	if fv == 0 {
		goto bX
	}
	fw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fw {
		aA = d
		goto bY
	}
	fx = fw + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = fx
	cr = fx
	fz = d
bZ:
	if 1073741823 < cr {
		goto aI
	}
	fA = cr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fA
	if fA != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aI:
	aA = fz
bY:
	if g == 0 {
		goto S
	}
	fB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fB {
		goto S
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fC
	if fC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	if F == 0 {
		goto T
	}
	fD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fD {
		goto T
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fE
	if fE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
T:
	if i == 0 {
		cs = f
		ct = aA
		cu = c
		goto R
	}
	fF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fF {
		cs = f
		ct = aA
		cu = c
		goto R
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fG
	if fG != 0 {
		P = f
		Q = aA
		R = c
		goto c
	}
	fH = f
	fI = aA
	fJ = c
	goto aG
U:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	z = ce
	o = cf
	goto b
aJ:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if e7 <= 1073741823 {
		goto b0
	}
	z = 494
	o = c
	goto b
bK:
	if 1073741823 < a1 {
		z = d7
		o = k
		goto b
	}
	e5 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e5
	e6 = 493
	if e5 == 0 {
		ce = e6
		cf = k
		cg = C
		goto U
	}
	z = e6
	o = k
	goto b
bI:
	e2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if e2 <= 1073741823 {
		goto b1
	}
	z = 493
	o = k
	goto b
bJ:
	at = *(*int32)(unsafe.Add(a, uint32(q)+8))
	au = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dX {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dX + 1
b2:
	dY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dY {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dY + 1
b3:
	b7 = 2
	b8 = b + 64
	dZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dZ {
		G = au
		N = at
		aZ = b8
		a0 = b7
		goto N
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d0
	if d0 != 0 {
		G = au
		N = at
		aZ = b8
		a0 = b7
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	G = au
	N = at
	aZ = b8
	a0 = b7
	goto N
az:
	if d9 == 0 {
		goto b4
	}
	hn = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	if hn != 0 {
		ho = Fn11123(m, n, C)
		a = m.M
		c = ho
		goto aA
	}
b4:
	hp = Fn11124(m, n, C)
	a = m.M
	c = hp
	goto aA
bM:
	ei = m.Env.PyErr_Occurred(m)
	a = m.M
	if ei == 0 {
		goto b5
	}
	hs = m.G16
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_GivenExceptionMatches(m, ei, ht)
	a = m.M
	if hu == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	ej = Fn11023(m, b9)
	a = m.M
	if ej == 0 {
		goto aJ
	}
	al = ej
	goto aC
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	eq = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[245])))
	hz = m.G28
	ca = *(*int32)(unsafe.Add(a, uint32(hz)+4))
	if hy != ca {
		goto b6
	}
	er = 24
b7:
	hC = m.G28
	es = *(*int32)(unsafe.Add(a, uint32(hC+er)))
	if es == 0 {
		goto aK
	}
	hD = m.G28
	hE = m.T0[es].(func(*base.Module, int32, int32, int32, int32) int32)(m, hD, aV, -2147483646, 0)
	a = m.M
	f = hE
b8:
	et = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < et {
		goto aL
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eu
	if eu != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aL:
	if f != 0 {
		goto b9
	}
	z = ep
	o = c
	goto b
aK:
	hF = m.G28
	hG = m.Env.PyObject_VectorcallDict(m, hF, aV, int32(-2147483646), int32(0))
	a = m.M
	f = hG
	goto b8
b6:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+85)))
	if hA&8 == 0 {
		goto aK
	}
	hB = *(*int32)(unsafe.Add(a, uint32(ca)+28))
	er = hB
	goto b7
b9:
	if p == 0 {
		goto V
	}
	ev = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ev {
		goto V
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ew
	if ew != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	ex = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[236])))
	cb = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[246])))
	hI = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, hH, cb, hI)
	a = m.M
	if ax == 0 {
		goto ca
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ey {
		D = ax
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ey + 1
	D = ax
aM:
	hM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hN = m.G21
	if hM == hN {
		goto cb
	}
	ay = D
	am = 0
	eF = aV
	eG = -2147483647
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	y = Fn11007(m, ay, eF, eG)
	a = m.M
	if am == 0 {
		goto W
	}
	eH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eH {
		goto W
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eI
	if eI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
W:
	eJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eJ {
		goto aN
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eK
	if eK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aN:
	eL = 503
	if y != 0 {
		goto cd
	}
	aB = eL
	aC = f
	aD = c
	aE = 0
	goto e
ca:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto ce
	}
	hJ = m.G16
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_GivenExceptionMatches(m, ez, hK)
	a = m.M
	if hL == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	eA = Fn11023(m, cb)
	a = m.M
	if eA == 0 {
		goto av
	}
	D = eA
	goto aM
cb:
	cc = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < eB {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = eB + 1
cf:
	eC = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eC {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = eC + 1
cg:
	eD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eD {
		goto aO
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eE
	if eE != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aO:
	ay = cc
	am = cd
	eF = b + 64
	eG = 2
	goto cc
cd:
	hO = m.G9
	if y == hO {
		goto aP
	}
	hP = m.G10
	if y == hP {
		goto aP
	}
	hQ = m.G5
	if y != hQ {
		goto ch
	}
aP:
	hR = m.G9
	eN = base.B2i32(y == hR)
ci:
	eO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eO {
		goto aQ
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eP
	if eP != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aQ:
	if eN == 0 {
		goto cj
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eQ {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eQ + 1
ck:
	eR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eR {
		goto aR
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eS
	if eS != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aR:
	eT = *(*int32)(unsafe.Add(a, uint32(K)+92))
	a2 = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = F
	if a2 == 0 {
		goto X
	}
	eU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eU {
		goto X
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eV
	if eV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
X:
	if g == 0 {
		goto Y
	}
	eW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eW {
		goto Y
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eX
	if eX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	if i == 0 {
		goto Z
	}
	eY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eY {
		goto Z
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eZ
	if eZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	bf = n
	bg = j
	bh = b
	aM = r
	bi = f
	bj = f
	bk = d
	bl = c
	goto z
ch:
	eM = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if eM < 0 {
		aB = eL
		aC = f
		aD = c
		aE = y
		goto e
	}
	eN = eM
	goto ci
cj:
	hS = m.G9
	if d == hS {
		goto aS
	}
	hT = m.G10
	if d == hT {
		goto aS
	}
	hU = m.G5
	if d != hU {
		goto cl
	}
aS:
	hV = m.G9
	fv = base.B2i32(d == hV)
	goto aH
cl:
	e0 = 0
	e1 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if e0 <= e1 {
		fv = e1
		goto aH
	}
	aB = 505
	aC = f
	aD = c
	aE = e0
	goto e
b1:
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e3
	e4 = 493
	if e3 == 0 {
		ce = e4
		cf = k
		cg = q
		goto U
	}
	z = e4
	o = k
	goto b
b0:
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e8
	e9 = 494
	if e8 != 0 {
		z = e9
		o = c
		goto b
	}
	ce = e9
	cf = c
	cg = c
	goto U
bO:
	hW = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	l = hW
	goto bP
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(K)+88))
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = fl
	if a4 == fl {
		goto aa
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fm {
		goto aa
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fn
	if fn != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aa:
	fo = *(*int32)(unsafe.Add(a, uint32(K)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = F
	if a5 == 0 {
		goto ab
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fp {
		goto ab
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fq
	if fq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ab:
	if g == 0 {
		goto ac
	}
	fr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fr {
		goto ac
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fs
	if fs != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	if i == 0 {
		P = p
		Q = d
		R = o
		goto c
	}
	ft = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ft {
		P = p
		Q = d
		R = o
		goto c
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fu
	if fu == 0 {
		fH = p
		fI = d
		fJ = o
		goto aG
	}
	P = p
	Q = d
	R = o
	goto c
aF:
	h5 = m.Env.PyErr_GivenExceptionMatches(m, l, O)
	a = m.M
	if h5 != 0 {
		goto m
	}
	h6 = m.Env.PyErr_GivenExceptionMatches(m, l, u)
	a = m.M
	fk = h6
	goto bU
bQ:
	ff = 1
	if l == u {
		s = ff
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if cn == 0 {
		goto cm
	}
	fg = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if 1 <= fg {
		goto cn
	}
	a3 = 0
	goto Q
bT:
	h2 = m.G18
	if O == h2 {
		s = az
		goto a
	}
	cm = l
co:
	if cm == 0 {
		goto cp
	}
	fe = *(*int32)(unsafe.Add(a, uint32(cm)+128))
	if fe != u {
		cm = fe
		goto co
	}
	s = az
	goto a
bR:
	fc = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	if !(1 <= fc) {
		a3 = 0
		goto Q
	}
	cj = ch + 16
	ck = fc + -1
cq:
	fd = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = base.B2i32(fd == O) | base.B2i32(fd == u)
	if cl != 0 {
		s = cl
		goto a
	}
	if ck != 0 {
		cj = cj + 4
		ck = ck + -1
		goto cq
	}
	s = cl
	goto a
cp:
	h3 = m.G18
	a3 = base.B2i32(u == h3)
	goto Q
cm:
	cq = l
cr:
	if cq == 0 {
		goto cs
	}
	fj = *(*int32)(unsafe.Add(a, uint32(cq)+128))
	if fj != u {
		cq = fj
		goto cr
	}
	s = ff
	goto a
cn:
	co = cn + 16
	cp = fg + -1
ct:
	fh = *(*int32)(unsafe.Add(a, uint32(co)))
	fi = base.B2i32(fh == u)
	if fh == u {
		s = fi
		goto a
	}
	if cp != 0 {
		co = co + 4
		cp = cp + -1
		goto ct
	}
	s = fi
	goto a
cs:
	h4 = m.G18
	s = base.B2i32(u == h4)
	goto a
bX:
	fy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fy {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fy + 1
cu:
	h7 = *(*int32)(unsafe.Add(a, uint32(d)))
	cr = h7
	fz = f
	goto bZ
}
func Fn11985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fA, b, bZ, fB, aV, b0, bh, b1, bi, b2, fC, fD, bj, b3, bk, b4 int32
	var aW, fE, fF, fG, fH, fI, b5, bl, bm, b6, fJ, b7, b8, bn, V, W int32
	var fK, fL, fM, fN, b9, fO, ca, n, o, fP, cb, fQ, fR, x, e, cc int32
	var fS, cd, fT, ce, fU, fV, A, cf, cg, ch, ci, cj, ck, cl, ak, fW int32
	var fX, k, cm, fY, cn, fZ, co, f0, f1, u, bo, bp, f2, bq, f3, cp int32
	var f4, f5, f6, f7, B, cq, cr, cs, ct, f8, C, cu, f9, ga, aX, cv int32
	var cw, cx, cy, cz, cA, cB, cC, d, gb, cD, gc, cE, gd, ge, c, aY int32
	var gf, cF, gg, gh, gi, gj, al, br, cG, cH, gk, cI, gl, gm, gn, gp int32
	var gq, cJ, gr, cK, gs, am, cL, gt, cM, gu, cN, gv, gw, gx, an, bs int32
	var cO, cP, gy, cQ, gz, gA, gB, gC, gD, cR, gE, cS, gF, ao, cT, gG int32
	var cU, cV, gH, cW, gI, gJ, gK, ap, bt, cX, cY, gL, cZ, gM, gN, gO int32
	var gP, gQ, c0, gR, c1, gS, aq, c2, gT, c3, gU, gV, gW, c4, c5, c6 int32
	var gX, gY, gZ, ar, c7, c8, bu, g0, g1, c9, g2, g3, as, aZ, da, db int32
	var bv, dc, g4, dd, g5, de, g6, g7, r, g8, g9, ha, hb, df, dg, dh int32
	var di, dj, bw, hc, hd, dk, he, hf, at, a0, dl, dm, bx, dn, do, hg int32
	var by, hh, au, dp, dq, hi, hj, hk, dr, t, hl, ds, hm, dt, hn, ho int32
	var X, hp, hq, bz, bA, du, dv, dw, dx, av, Y, dy, dz, a1, dA, dB int32
	var dC, dD, dE, dF, dG, dH, dI, hr, dJ, hs, dK, ht, hu, s, hv, hw int32
	var hx, hy, dL, dM, dN, dO, dP, dQ, hz, dR, hA, hB, dS, hC, dT, hD int32
	var hE, D, hF, dU, hG, dV, dW, hH, p, dX, hI, bB, hJ, aw, dY, dZ int32
	var hK, hL, hM, hN, hO, d0, q, hP, d1, d2, hQ, ax, bC, d3, bD, d4 int32
	var d5, d6, d7, ay, d8, bE, bF, bG, hR, hS, bH, d9, hT, hU, hV, hW int32
	var bI, ea, hX, hY, hZ, az, eb, a2, aA, ec, ed, ee, ef, h0, bJ, eg int32
	var h1, h2, a3, h3, eh, h4, ei, h5, ej, h6, ek, h7, h8, v, h9, el int32
	var ia, bK, ib, aB, em, en, ic, id, ie, ig, ih, eo, E, ep, eq, ii int32
	var er, es, et, eu, ij, bL, ev, ik, il, a4, im, ew, in, ex, io, ey int32
	var ip, ez, iq, ir, y, is, it, iu, iv, eA, Z, eB, eC, eD, iw, eE int32
	var eF, eG, eH, ix, iy, bM, eI, iz, iA, a5, iB, eJ, iC, eK, bN, iD int32
	var l, eL, iE, aC, eM, eN, iF, iG, w, iH, eO, iI, iJ, iK, iL, aa int32
	var bO, bP, bQ, bR, eP, eQ, eR, eS, eT, eU, iM, iN, bS, bT, eV, eW int32
	var eX, eY, eZ, bU, e0, aD, aE, e1, e2, e3, e4, e5, bV, e6, e7, e8 int32
	var e9, aF, aG, aH, aI, aJ, aK, aL, fa, fb, bW, bX, bY, fc, fd, fe int32
	var ff, F, G, H, I, J, K, L, N, O, P, Q, R, S, T, fg int32
	var fh, aM, aN, aO, aP, aQ, aR, U, fi, fj, ab, ac, ad, ae, af, ag int32
	var fk, fl, a6, a7, a8, a9, ba, bb, f, g, h, i, j, fm, ah, z int32
	var ai, aj, fn, fo, fp, fq, bc, fr, fs, bd, ft, fu, aS, be, iO, iP int32
	var iQ, bf, fv, fw, bg, fx, fy, fz, aT, aU int32
	var iR int64
	_, _ = fG, iQ
	fA = m.G0
	b = fA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bZ = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fB
	iR = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iR
	if l3 == 0 {
		goto H
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto g
	}
	if aV == 0 {
		goto H
	}
	b0 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto I
	case 2:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW + 45018
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aW + 21920
	fE = m.G12
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, aW+104287, b)
	a = m.M
h:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bg == 0 {
		goto t
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fx {
		goto t
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fy
	if fy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
t:
	fz = m.G1
	Fn11626(m, fz+45002, 1977, fz+2932)
	a = m.M
	aT = b
	aU = 0
i:
	m.G0 = aT + 80
	return aU
g:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bf == 0 {
		goto h
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fv {
		goto h
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fw
	if fw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be + 45018
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = be + 21920
	iO = m.G12
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	iQ = m.Env.PyErr_Format(m, iP, be+104287, b+32)
	a = m.M
	goto g
az:
	aS = V + 2
	goto d
aA:
	aS = V + 3
	goto d
j:
	fO = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[249])))
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if cb == 0 {
		goto aB
	}
	fQ = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, o, ca)
	a = m.M
	x = fQ
aC:
	e = 0
	if x != 0 {
		goto aD
	}
	cc = 0
	f = cc
	g = b
	h = cc
	i = e
	j = 1979
a:
	fm = m.G1
	Fn11626(m, fm+45002, j, fm+2932)
	a = m.M
	ah = f
	z = g
	ai = h
	aj = i
J:
	if ai == 0 {
		goto u
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fn {
		goto u
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fo
	if fo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
u:
	if ah == 0 {
		goto v
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fp {
		goto v
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fq
	if fq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	bc = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if bc == 0 {
		goto w
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fr {
		goto w
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fs
	if fs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
w:
	bd = *(*int32)(unsafe.Add(a, uint32(z)+60))
	if bd == 0 {
		aT = z
		aU = aj
		goto i
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ft {
		aT = z
		aU = aj
		goto i
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fu
	if fu != 0 {
		aT = z
		aU = aj
		goto i
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aT = z
	aU = aj
	goto i
K:
	b5 = (2 - l2) & 3
	if b5 == 0 {
		bn = l2
		goto aE
	}
	bl = l2
	bm = b + 56 + l2<<2
	b6 = b5
aF:
	fJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if fJ == 0 {
		aS = bl
		goto d
	}
	b7 = bl + 1
	b8 = b6 + -1
	if b8 != 0 {
		bl = b7
		bm = bm + 4
		b6 = b8
		goto aF
	}
	bn = b7
aE:
	if uint32(l2+1) < 3 {
		goto j
	}
	V = bn
	W = b + 56 + bn<<2
aG:
	fK = *(*int32)(unsafe.Add(a, uint32(W)))
	if fK == 0 {
		aS = V
		goto d
	}
	fL = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if fL != 0 {
		goto aH
	}
	aS = V + 1
	goto d
aw:
	fH = m.G1
	fI = Fn11780(m, l3, b0, b+64, b+56, l2, aV, fH+45018)
	a = m.M
	if fI < 0 {
		goto g
	}
	goto K
H:
	if l2 != 2 {
		goto ay
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b3 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < b4 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = b4 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bk
	goto j
I:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b2 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b2 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bi
	fC = m.G1
	fD = Fn11780(m, l3, b0, b+64, b+56, l2, aV, fC+45018)
	a = m.M
	if fD < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto K
ax:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b1 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b1 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	goto I
aH:
	fM = *(*int32)(unsafe.Add(a, uint32(W+8)))
	if fM == 0 {
		goto az
	}
	fN = *(*int32)(unsafe.Add(a, uint32(W+12)))
	if fN == 0 {
		goto aA
	}
	b9 = V + 4
	if b9 != 2 {
		V = b9
		W = W + 16
		goto aG
	}
	goto j
aB:
	fR = m.Env.PyObject_GetAttr(m, o, ca)
	a = m.M
	x = fR
	goto aC
aD:
	fS = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[250])))
	fT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(fT)+72))
	if ce == 0 {
		goto aM
	}
	fU = m.T0[ce].(func(*base.Module, int32, int32) int32)(m, n, cd)
	a = m.M
	A = fU
aN:
	cf = 1979
	cg = 0
	if A != 0 {
		goto aO
	}
	bO = 0
	bP = cg
	bQ = x
	bR = cf
L:
	eP = bO
	eQ = 0
	eR = bP
	eS = bQ
	eT = bR
aP:
	eU = 0
	aF = eU
	aG = eP
	aH = eQ
	aI = eR
	aJ = eS
	aK = eT
	aL = eU
M:
	fa = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fa {
		F = aF
		G = aG
		H = aH
		I = aI
		J = aK
		K = aL
		goto e
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fb
	if fb != 0 {
		F = aF
		G = aG
		H = aH
		I = aI
		J = aK
		K = aL
		goto e
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	F = aF
	G = aG
	H = aH
	I = aI
	J = aK
	K = aL
e:
	if H == 0 {
		aM = F
		aN = G
		aO = b
		aP = I
		aQ = e
		aR = J
		U = K
		goto x
	}
	L = F
	N = G
	O = H
	P = b
	Q = I
	R = e
	S = J
	T = K
k:
	fg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fg {
		aM = L
		aN = N
		aO = P
		aP = Q
		aQ = R
		aR = S
		U = T
		goto x
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fh
	if fh != 0 {
		aM = L
		aN = N
		aO = P
		aP = Q
		aQ = R
		aR = S
		U = T
		goto x
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	aM = L
	aN = N
	aO = P
	aP = Q
	aQ = R
	aR = S
	U = T
x:
	if U == 0 {
		goto y
	}
	fi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fi {
		goto y
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fj
	if fj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
y:
	if aM == 0 {
		f = aN
		g = aO
		h = aP
		i = aQ
		j = aR
		goto a
	}
	ab = aM
	ac = aN
	ad = aO
	ae = aP
	af = aQ
	ag = aR
z:
	fk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fk {
		f = ac
		g = ad
		h = ae
		i = af
		j = ag
		goto a
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fl
	if fl != 0 {
		f = ac
		g = ad
		h = ae
		i = af
		j = ag
		goto a
	}
	a6 = ab
	a7 = ac
	a8 = ad
	a9 = ae
	ba = af
	bb = ag
A:
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	f = a7
	g = a8
	h = a9
	i = ba
	j = bb
	goto a
aM:
	fV = m.Env.PyObject_GetAttr(m, n, cd)
	a = m.M
	A = fV
	goto aN
N:
	ff = 0
	F = ff
	G = ff
	H = fc
	I = d
	J = fd
	K = fe
	goto e
B:
	fc = c
	fd = 1982
	fe = bY
	goto N
C:
	L = 0
	N = bW
	O = bX
	P = b
	Q = d
	R = e
	S = 1990
	T = 0
	goto k
aQ:
	e9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e9))) = eN + 1
	ah = aC
	z = b
	ai = d
	aj = e9
	goto J
aR:
	iM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iN = m.G21
	if iM == iN {
		goto aS
	}
	eZ = b + 68
	bU = 0
	e0 = -2147483647
	aD = w
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	aE = Fn11635(m, aD, eZ, e0)
	a = m.M
	Fn11604(m, bU)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e1 {
		goto O
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e2
	if e2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
O:
	e3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e3 {
		goto P
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e4
	if e4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
P:
	e5 = 1997
	if aE == 0 {
		f = l
		g = b
		h = d
		i = e
		j = e5
		goto a
	}
	bV = 0
	Fn11676(m, aE, bV, bV, bV)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e6 {
		f = l
		g = b
		h = d
		i = e
		j = e5
		goto a
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e7
	e8 = 1997
	if e7 == 0 {
		a6 = aE
		a7 = l
		a8 = b
		a9 = d
		ba = e
		bb = e8
		goto A
	}
	f = l
	g = b
	h = d
	i = e
	j = e8
	goto a
aO:
	ch = m.Env.PySequence_Contains(m, A, x)
	a = m.M
	if !(0 <= ch) {
		eP = 0
		eQ = A
		eR = cg
		eS = x
		eT = cf
		goto aP
	}
	ci = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ci {
		goto Q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cj
	if cj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Q:
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ck {
		goto R
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cl
	if cl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	if ch != 1 {
		d = 0
		goto l
	}
	ak = 0
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[251])))
	k = Fn11622(m, fX, ak, ak, ak, ak)
	a = m.M
	if k != 0 {
		goto aU
	}
	f = ak
	g = b
	h = 0
	i = e
	j = 1980
	goto a
m:
	g4 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[252])))
	g5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	de = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if de == 0 {
		goto aV
	}
	g6 = m.T0[de].(func(*base.Module, int32, int32) int32)(m, n, dd)
	a = m.M
	r = g6
aW:
	if r != 0 {
		goto aX
	}
	f = aY
	g = b
	h = d
	i = e
	j = 1984
	goto a
f:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c7 {
		goto S
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c8
	if c8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if ar == 0 {
		goto m
	}
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bu
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g1
	c9 = 1983
	g2 = m.G22
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	as = Fn11635(m, g3, b+68, -2147483647)
	a = m.M
	if as == bu {
		f = bu
		g = b
		h = d
		i = e
		j = c9
		goto a
	}
	aZ = 0
	Fn11676(m, as, aZ, aZ, aZ)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < da {
		f = aZ
		g = b
		h = d
		i = e
		j = c9
		goto a
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = db
	bv = 0
	dc = 1983
	if db == bv {
		a6 = as
		a7 = bv
		a8 = b
		a9 = d
		ba = e
		bb = dc
		goto A
	}
	f = bv
	g = b
	h = d
	i = e
	j = dc
	goto a
aY:
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[254])))
	gZ = m.G5
	ar = base.B2i32(gY != gZ)
	goto f
aZ:
	c6 = 0
	aF = B
	aG = bp
	aH = c6
	aI = k
	aJ = k
	aK = bo
	aL = c6
	goto M
l:
	gb = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[255])))
	gc = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cE == 0 {
		goto a0
	}
	gd = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, n, cD)
	a = m.M
	c = gd
a1:
	aY = 0
	if c != 0 {
		goto a2
	}
	f = aY
	g = b
	h = d
	i = e
	j = 1982
	goto a
aU:
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cm + 1
a3:
	fY = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[249])))
	fZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if co == 0 {
		goto a4
	}
	f0 = m.T0[co].(func(*base.Module, int32, int32) int32)(m, o, cn)
	a = m.M
	u = f0
a5:
	bo = 1981
	bp = 0
	if u != 0 {
		goto a6
	}
	bO = bp
	bP = k
	bQ = k
	bR = bo
	goto L
a4:
	f1 = m.Env.PyObject_GetAttr(m, o, cn)
	a = m.M
	u = f1
	goto a5
a6:
	f2 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[256])))
	f3 = m.G5
	if bq == f3 {
		goto a7
	}
	cp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(cp)+84))
	f5 = m.G27
	if cp == f5 {
		goto T
	}
	if f4&268435456 == 0 {
		goto T
	}
a7:
	f6 = m.Env.PyNumber_Remainder(m, bq, u)
	a = m.M
	B = f6
a8:
	if B != 0 {
		goto a9
	}
	cq = 0
	aF = cq
	aG = bp
	aH = cq
	aI = k
	aJ = k
	aK = bo
	aL = u
	goto M
T:
	f7 = m.Env.PyUnicode_Format(m, bq, u)
	a = m.M
	B = f7
	goto a8
a9:
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cr {
		goto U
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cs
	if cs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	ct = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f8
	C = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[258])))
	if C == 0 {
		goto aZ
	}
	cu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cu {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cu + 1
ba:
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[259])))
	aX = m.Env.PyObject_VectorcallMethod(m, ga, b+64, int32(-2147483646), C)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto V
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	if cw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	cx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cx {
		goto W
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cy
	if cy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	cz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cz {
		goto X
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cA
	if cA != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
X:
	if aX == 0 {
		f = 0
		g = b
		h = k
		i = e
		j = 1981
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cB {
		d = k
		goto l
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = cC
	if cC != 0 {
		d = k
		goto l
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	d = k
	goto l
a0:
	ge = m.Env.PyObject_GetAttr(m, n, cD)
	a = m.M
	c = ge
	goto a1
a2:
	gf = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[260])))
	if c == cF {
		goto b
	}
	gg = m.G5
	if c == gg {
		goto bb
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gi = m.G27
	if gh != gi {
		goto bc
	}
	gj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gj != 1 {
		goto D
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	br = al & 32
	cG = int32(uint32(al)>>2) & 7
	if cG == 1 {
		goto bd
	}
	if cG != 2 {
		goto be
	}
	if br == 0 {
		goto bf
	}
	if al&64 != 0 {
		goto bg
	}
	cH = 28
bh:
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(c+cH))))
	am = gk
n:
	if am != 119 {
		goto D
	}
b:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto m
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c5
	if c5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto m
bb:
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[261])))
	gW = m.G5
	if gV != gW {
		goto aY
	}
	goto b
D:
	gu = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[261])))
	if c == cN {
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gw = m.G27
	if gv != gw {
		goto bi
	}
	gx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gx != 1 {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bs = an & 32
	cO = int32(uint32(an)>>2) & 7
	if cO == 1 {
		goto bj
	}
	if cO != 2 {
		goto bk
	}
	if bs == 0 {
		goto bl
	}
	if an&64 != 0 {
		goto bm
	}
	cP = 28
bn:
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(c+cP))))
	ao = gy
o:
	if ao != 120 {
		goto E
	}
	goto b
bc:
	cL = 0
	gt = m.Env.PyObject_RichCompare(m, c, cF, int32(3))
	a = m.M
	cM = Fn11800(m, gt)
	a = m.M
	if cM < cL {
		bY = cL
		goto B
	}
	if cM == 0 {
		goto b
	}
	goto D
be:
	if br == 0 {
		goto bo
	}
	if al&64 != 0 {
		goto bp
	}
	cJ = 28
bq:
	cK = c + cJ
br:
	gs = *(*int32)(unsafe.Add(a, uint32(cK)))
	am = gs
	goto n
bf:
	gp = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(gp))))
	am = gq
	goto n
bd:
	if br == 0 {
		goto bs
	}
	if al&64 != 0 {
		goto bt
	}
	cI = 28
bu:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(c+cI))))
	am = gl
	goto n
bg:
	cH = 20
	goto bh
bs:
	gm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(gm))))
	am = gn
	goto n
bt:
	cI = 20
	goto bu
bo:
	gr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cK = gr
	goto br
bp:
	cJ = 20
	goto bq
E:
	cV = 0
	gH = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[254])))
	if c == cW {
		ar = cV
		goto f
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gJ = m.G27
	if gI != gJ {
		goto bv
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gK != 1 {
		goto bw
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bt = ap & 32
	cX = int32(uint32(ap)>>2) & 7
	if cX == 1 {
		goto bx
	}
	if cX != 2 {
		goto by
	}
	if bt == 0 {
		goto bz
	}
	if ap&64 != 0 {
		goto bA
	}
	cY = 28
bB:
	gL = int32(*(*uint16)(unsafe.Add(a, uint32(c+cY))))
	aq = gL
p:
	if aq == 97 {
		ar = cV
		goto f
	}
bw:
	ar = 1
	goto f
bi:
	cT = 0
	gG = m.Env.PyObject_RichCompare(m, c, cN, int32(3))
	a = m.M
	cU = Fn11800(m, gG)
	a = m.M
	if cU < cT {
		bY = cT
		goto B
	}
	if cU == 0 {
		goto b
	}
	goto E
bk:
	if bs == 0 {
		goto bC
	}
	if an&64 != 0 {
		goto bD
	}
	cR = 28
bE:
	cS = c + cR
bF:
	gF = *(*int32)(unsafe.Add(a, uint32(cS)))
	ao = gF
	goto o
bl:
	gC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gD = int32(*(*uint16)(unsafe.Add(a, uint32(gC))))
	ao = gD
	goto o
bj:
	if bs == 0 {
		goto bG
	}
	if an&64 != 0 {
		goto bH
	}
	cQ = 28
bI:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(c+cQ))))
	ao = gz
	goto o
bm:
	cP = 20
	goto bn
bG:
	gA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	ao = gB
	goto o
bH:
	cQ = 20
	goto bI
bC:
	gE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cS = gE
	goto bF
bD:
	cR = 20
	goto bE
bv:
	c2 = 0
	gT = m.Env.PyObject_RichCompare(m, c, cW, int32(3))
	a = m.M
	c3 = Fn11800(m, gT)
	a = m.M
	if c3 < c2 {
		bY = c2
		goto B
	}
	ar = c3
	goto f
by:
	if bt == 0 {
		goto bJ
	}
	if ap&64 != 0 {
		goto bK
	}
	c0 = 28
bL:
	c1 = c + c0
bM:
	gS = *(*int32)(unsafe.Add(a, uint32(c1)))
	aq = gS
	goto p
bz:
	gP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(gP))))
	aq = gQ
	goto p
bx:
	if bt == 0 {
		goto bN
	}
	if ap&64 != 0 {
		goto bO
	}
	cZ = 28
bP:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(c+cZ))))
	aq = gM
	goto p
bA:
	cY = 20
	goto bB
bN:
	gN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(gN))))
	aq = gO
	goto p
bO:
	cZ = 20
	goto bP
bJ:
	gR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	c1 = gR
	goto bM
bK:
	c0 = 20
	goto bL
aV:
	g7 = m.Env.PyObject_GetAttr(m, n, dd)
	a = m.M
	r = g7
	goto aW
aX:
	g8 = m.G9
	if r == g8 {
		goto Y
	}
	g9 = m.G10
	if r == g9 {
		goto Y
	}
	ha = m.G5
	if r != ha {
		goto bQ
	}
Y:
	hb = m.G9
	dh = base.B2i32(r == hb)
bR:
	di = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < di {
		goto Z
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dj
	if dj != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	if dh != 0 {
		goto bS
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hd
	dk = 1985
	he = m.G22
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	at = Fn11635(m, hf, b+68, -2147483647)
	a = m.M
	if at == bw {
		f = bw
		g = b
		h = d
		i = e
		j = dk
		goto a
	}
	a0 = 0
	Fn11676(m, at, a0, a0, a0)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dl {
		f = a0
		g = b
		h = d
		i = e
		j = dk
		goto a
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dm
	bx = 0
	dn = 1985
	if dm == bx {
		a6 = at
		a7 = bx
		a8 = b
		a9 = d
		ba = e
		bb = dn
		goto A
	}
	f = bx
	g = b
	h = d
	i = e
	j = dn
	goto a
bQ:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if df <= dg {
		dh = dg
		goto bR
	}
	fc = r
	fd = 1984
	fe = df
	goto N
bS:
	do = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[263])))
	by = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[264])))
	hh = *(*int32)(unsafe.Add(a, uint32(by)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, hg, by, hh)
	a = m.M
	if au == 0 {
		goto bT
	}
	dp = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dp {
		t = au
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dp + 1
	t = au
aa:
	hl = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[265])))
	hm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if dt == 0 {
		goto bU
	}
	hn = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, o, ds)
	a = m.M
	X = hn
bV:
	if X != 0 {
		goto bW
	}
	ab = t
	ac = 0
	ad = b
	ae = d
	af = e
	ag = 1987
	goto z
bT:
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto ab
	}
	hi = m.G16
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	hk = m.Env.PyErr_GivenExceptionMatches(m, dq, hj)
	a = m.M
	if hk != 0 {
		goto bX
	}
	f = aY
	g = b
	h = d
	i = e
	j = 1987
	goto a
ab:
	dr = Fn11645(m, by)
	a = m.M
	if dr != 0 {
		t = dr
		goto aa
	}
	f = aY
	g = b
	h = d
	i = e
	j = 1987
	goto a
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
bU:
	ho = m.Env.PyObject_GetAttr(m, o, ds)
	a = m.M
	X = ho
	goto bV
bW:
	hp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hq = m.G21
	if hp == hq {
		goto bY
	}
	av = t
	Y = 0
	dy = b + 68
	dz = -2147483647
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	a1 = Fn11635(m, av, dy, dz)
	a = m.M
	if Y == 0 {
		goto F
	}
	dA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dA {
		goto F
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dB
	if dB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
F:
	dC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dC {
		goto ac
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dD
	if dD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ac:
	dE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dE {
		goto ad
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dF
	if dF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ad:
	dG = 0
	if a1 != 0 {
		goto b0
	}
	f = dG
	g = b
	h = d
	i = e
	j = 1987
	goto a
bY:
	bz = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < du {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = du + 1
b1:
	dv = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dv {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dv + 1
b2:
	dw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dw {
		goto ae
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dx
	if dx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	av = bz
	Y = bA
	dy = b + 64
	dz = 2
	goto bZ
b0:
	dH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dH {
		goto af
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dI
	if dI != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
af:
	hr = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[266])))
	hs = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if dK == 0 {
		goto b3
	}
	ht = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, n, dJ)
	a = m.M
	s = ht
b4:
	if s != 0 {
		goto b5
	}
	f = dG
	g = b
	h = d
	i = e
	j = 1988
	goto a
b3:
	hu = m.Env.PyObject_GetAttr(m, n, dJ)
	a = m.M
	s = hu
	goto b4
b5:
	hv = m.G9
	if s == hv {
		goto ag
	}
	hw = m.G10
	if s == hw {
		goto ag
	}
	hx = m.G5
	if s != hx {
		goto b6
	}
ag:
	hy = m.G9
	dO = base.B2i32(s == hy)
b7:
	dP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dP {
		goto ah
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dQ
	if dQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	if dO != 0 {
		aC = 0
		goto q
	}
	hz = m.G5
	dR = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < dR {
		goto b8
	}
	hA = m.G5
	*(*int32)(unsafe.Add(a, uint32(hA))) = dR + 1
b8:
	hB = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[267])))
	hC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hC)+72))
	if dT == 0 {
		goto b9
	}
	hD = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, n, dS)
	a = m.M
	D = hD
ca:
	hF = m.G5
	if D != 0 {
		goto cb
	}
	f = hF
	g = b
	h = d
	i = e
	j = 1990
	goto a
b6:
	dL = 0
	dM = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if dL <= dM {
		dO = dM
		goto b7
	}
	dN = 0
	F = dN
	G = dL
	H = s
	I = d
	J = 1988
	K = dN
	goto e
cc:
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[268])))
	w = Fn11624(m, iG)
	a = m.M
	if w != 0 {
		goto cd
	}
	f = l
	g = b
	h = d
	i = e
	j = 1997
	goto a
q:
	eM = m.G5
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	if eN <= 1073741823 {
		goto aQ
	}
	ah = aC
	z = b
	ai = d
	aj = eM
	goto J
b9:
	hE = m.Env.PyObject_GetAttr(m, n, dS)
	a = m.M
	D = hE
	goto ca
cb:
	dU = m.Env.PyObject_Size(m, D)
	a = m.M
	hG = m.G5
	if dU == -1 {
		bW = hG
		bX = D
		goto C
	}
	dV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dV {
		goto ai
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dW
	if dW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ai:
	hH = m.G5
	p = m.Env.PyLong_FromSsize_t(m, dU)
	a = m.M
	if p == 0 {
		f = hH
		g = b
		h = d
		i = e
		j = 1990
		goto a
	}
	dX = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[263])))
	bB = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[269])))
	hJ = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, hI, bB, hJ)
	a = m.M
	if aw == 0 {
		goto ce
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dY {
		q = aw
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dY + 1
	q = aw
aj:
	hP = m.G5
	if p == hP {
		goto ak
	}
	d1 = 1
	if p == q {
		aA = d1
		goto r
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hQ = m.G28
	if d2 != hQ {
		goto cf
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ax != bC {
		goto cg
	}
	ay = int32(uint32(ax) >> 3)
ch:
	if ay == 0 {
		aA = d1
		goto r
	}
	if ay == 1 {
		goto ci
	}
	d8 = ay<<2 + 8
	bE = ay
	bF = q + d8
	bG = p + d8
cj:
	hR = *(*int32)(unsafe.Add(a, uint32(bG)))
	hS = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = hR - hS
	if uint32(bE) < 2 {
		az = bH
		goto al
	}
	d9 = -4
	if bH == 0 {
		bE = bE + -1
		bF = bF + d9
		bG = bG + d9
		goto cj
	}
	az = bH
al:
	if az != 0 {
		goto ck
	}
	aA = 1
r:
	ec = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ec {
		goto am
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ed
	if ed != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	ee = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ee {
		goto an
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ef
	if ef != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	if aA == 0 {
		goto cl
	}
	h0 = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[270])))
	eg = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eg {
		a3 = bJ
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eg + 1
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[270])))
	a3 = h2
cm:
	h3 = m.G5
	eh = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < eh {
		l = a3
		goto c
	}
	h4 = m.G5
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = ei
	if ei == 0 {
		bN = a3
		goto G
	}
	l = a3
c:
	eL = m.G5
	if l == eL {
		aC = eL
		goto q
	}
	iE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if iE != 0 {
		goto cc
	}
	aC = l
	goto q
ce:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto cn
	}
	hK = m.G16
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.G5
	hN = m.Env.PyErr_GivenExceptionMatches(m, dZ, hL)
	a = m.M
	if hN == 0 {
		bW = hM
		bX = p
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	hO = m.G5
	d0 = Fn11645(m, bB)
	a = m.M
	if d0 == 0 {
		bW = hO
		bX = p
		goto C
	}
	q = d0
	goto aj
s:
	aA = int32(uint32(a2^-1) >> 31)
	goto r
ci:
	hY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	hZ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	az = hY - hZ
	goto al
ao:
	ea = 0
	hX = m.G5
	if ea <= bI {
		aA = bI
		goto r
	}
	F = q
	G = hX
	H = p
	I = d
	J = 1990
	K = ea
	goto e
ak:
	hV = m.Env.PyObject_RichCompare(m, p, q, int32(5))
	a = m.M
	hW = Fn11800(m, hV)
	a = m.M
	bI = hW
	goto ao
cf:
	hT = m.G29
	if d2 != hT {
		goto ak
	}
	hU = Fn11803(m, p, q)
	a = m.M
	bI = hU
	goto ao
cg:
	d3 = 3
	bD = ax & d3
	d4 = bC & d3
	if !(uint32(bD) <= uint32(d4)) {
		a2 = -1
		goto s
	}
	if !(uint32(d4) <= uint32(bD)) {
		a2 = 1
		goto s
	}
	d5 = 3
	d6 = int32(uint32(ax) >> (uint(d5) % 32))
	d7 = (d6 - int32(uint32(bC)>>(uint(d5)%32))) * (1 - bD)
	if d7 != 0 {
		a2 = d7
		goto s
	}
	ay = d6
	goto ch
ck:
	if ax&2 != 0 {
		goto co
	}
	eb = az
cp:
	a2 = eb
	goto s
co:
	eb = 0 - az
	goto cp
G:
	iD = m.G5
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
	l = bN
	goto c
cl:
	h5 = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[271])))
	h6 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(h6)+72))
	if ek == 0 {
		goto cq
	}
	h7 = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, o, ej)
	a = m.M
	v = h7
cr:
	h9 = m.G5
	if v != 0 {
		goto cs
	}
	f = h9
	g = b
	h = d
	i = e
	j = 1992
	goto a
cq:
	h8 = m.Env.PyObject_GetAttr(m, o, ej)
	a = m.M
	v = h8
	goto cr
cs:
	el = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[263])))
	bK = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[272])))
	ib = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, ia, bK, ib)
	a = m.M
	if aB == 0 {
		goto ct
	}
	em = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < em {
		E = aB
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = em + 1
	E = aB
ap:
	ep = 0
	eq = Fn11837(m, v, E)
	a = m.M
	ii = m.G5
	if ep <= eq {
		goto cu
	}
	L = v
	N = ii
	O = E
	P = b
	Q = d
	R = e
	S = 1992
	T = ep
	goto k
ct:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto aq
	}
	ic = m.G16
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.G5
	ig = m.Env.PyErr_GivenExceptionMatches(m, en, id)
	a = m.M
	if ig != 0 {
		goto cv
	}
	ab = v
	ac = ie
	ad = b
	ae = d
	af = e
	ag = 1992
	goto z
aq:
	ih = m.G5
	eo = Fn11645(m, bK)
	a = m.M
	if eo != 0 {
		E = eo
		goto ap
	}
	ab = v
	ac = ih
	ad = b
	ae = d
	af = e
	ag = 1992
	goto z
cv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
cu:
	er = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < er {
		goto ar
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = es
	if es != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	et = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < et {
		goto as
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eu
	if eu != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
as:
	if eq == 0 {
		goto cw
	}
	ij = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[273])))
	ev = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ev {
		a4 = bL
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ev + 1
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[273])))
	a4 = il
cx:
	im = m.G5
	ew = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < ew {
		l = a4
		goto c
	}
	in = m.G5
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = ex
	if ex == 0 {
		bN = a4
		goto G
	}
	l = a4
	goto c
cw:
	io = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[274])))
	ip = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ip)+72))
	if ez == 0 {
		goto cy
	}
	iq = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, o, ey)
	a = m.M
	y = iq
cz:
	is = m.G5
	if y != 0 {
		goto cA
	}
	f = is
	g = b
	h = d
	i = e
	j = 1994
	goto a
cy:
	ir = m.Env.PyObject_GetAttr(m, o, ey)
	a = m.M
	y = ir
	goto cz
cA:
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[272])))
	iv = m.G5
	eA = 1994
	Z = Fn11624(m, iu)
	a = m.M
	if Z == 0 {
		eB = 0
		L = eB
		N = iv
		O = y
		P = b
		Q = d
		R = e
		S = eA
		T = eB
		goto k
	}
	eC = 0
	eD = Fn11837(m, y, Z)
	a = m.M
	iw = m.G5
	if eD < eC {
		L = Z
		N = iw
		O = y
		P = b
		Q = d
		R = e
		S = eA
		T = eC
		goto k
	}
	eE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eE {
		goto at
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eF
	if eF != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
at:
	eG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eG {
		goto au
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eH
	if eH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
au:
	ix = m.G5
	if eD == 0 {
		aC = ix
		goto q
	}
	iy = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[275])))
	eI = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eI {
		a5 = bM
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eI + 1
	iz = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[275])))
	a5 = iA
cB:
	iB = m.G5
	eJ = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < eJ {
		l = a5
		goto c
	}
	iC = m.G5
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = eK
	if eK != 0 {
		l = a5
		goto c
	}
	bN = a5
	goto G
cd:
	iH = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[276])))
	iI = m.G5
	if eO != iI {
		goto cC
	}
	iJ = m.G5
	iK = m.Env.PyNumber_Add(m, l, iJ)
	a = m.M
	aa = iK
cD:
	if aa != 0 {
		goto aR
	}
	bO = l
	bP = d
	bQ = w
	bR = 1997
	goto L
cC:
	iL = m.Env.PyUnicode_Concat(m, l, eO)
	a = m.M
	aa = iL
	goto cD
aS:
	bS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eV {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eV + 1
cE:
	eW = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eW {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eW + 1
cF:
	eX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eX {
		goto av
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eY
	if eY != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
av:
	eZ = b + 64
	bU = bT
	e0 = 2
	aD = bS
	goto aT
}
