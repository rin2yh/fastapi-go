//go:build !arm64 && !amd64

package p66

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p65"
	"unsafe"
)

func Fn756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b9, fz, c, fA, bf, bg, ca, bh, fB, fC, J, aU, fD, fE, fF, aV int32
	var cb, u, fG, cc, fH, cd, fI, aW, fJ, fK, fL, ce, cf, fM, K, cg int32
	var fN, ch, fO, ci, fP, fQ, L, cj, ck, cl, cm, ac, i, cn, co, cp int32
	var cq, cr, fR, fS, cs, bi, fT, ct, cu, fU, fV, fW, fX, fY, fZ, f0 int32
	var f1, cv, cw, f2, b, cx, cy, cz, f3, f4, cA, cB, f5, f6, cC, aX int32
	var cD, f7, f8, cE, cF, f9, ga, gb, gc, gd, ge, gf, gg, v, gh, gi int32
	var gj, cG, gk, aY, j, cH, cI, cJ, cK, cL, gl, gm, gn, gp, gq, gr int32
	var aZ, gs, gt, cM, cN, gu, gv, ad, bj, cO, cP, cQ, gw, gx, gy, gz int32
	var gA, gB, gC, gD, cR, gE, bk, gF, ao, cS, cT, gG, gH, gI, cU, w int32
	var gJ, gK, bl, bm, cV, cW, cX, cY, ae, ap, cZ, c0, g, c1, c2, c3 int32
	var c4, c5, gL, c6, gM, c7, gN, gO, d, gP, c8, gQ, c9, gR, gS, k int32
	var a0, gT, da, db, gU, gV, gW, dc, gX, dd, de, bn, df, dg, gY, dh int32
	var di, gZ, bo, af, g0, g1, g2, ag, dj, dk, dl, s, dm, dn, g3, g4 int32
	var do, dp, dq, g5, bp, a1, dr, r, g6, g7, ds, dt, ah, g8, g9, ha int32
	var ai, du, dv, bq, t, dw, dx, hb, hc, dy, dz, dA, hd, br, a2, dB int32
	var y, dC, dD, dE, aj, l, dF, dG, dH, he, hf, dI, bs, hg, dJ, dK int32
	var hh, hi, hj, hk, hl, hm, hn, ho, dL, dM, hp, N, dN, dO, dP, bt int32
	var bu, n, bv, dQ, dR, e, hq, hr, hs, dS, ht, a3, a4, dT, dU, hu int32
	var hv, dV, o, hw, hx, hy, dW, dX, hz, dY, dZ, hA, hB, hC, d0, hD int32
	var d1, d2, hE, hF, hG, hH, x, d3, d4, d5, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, bw, bx, ak, h, em, hI int32
	var hJ, en, by, eo, ep, eq, er, hK, hL, hM, hN, hO, hP, hQ, hR, aq int32
	var hS, a5, bz, es, f, hT, hU, hV, et, bA, eu, ev, ew, ex, hW, hX int32
	var hY, hZ, h0, h1, ey, bB, ez, eA, h2, ar, h3, a6, bC, eB, p, h4 int32
	var h5, eC, eD, eE, h6, a7, bD, eF, z, eG, eH, eI, bE, eJ, a8, eK int32
	var eL, eM, as, al, h7, a9, bF, bG, eN, q, h8, h9, eO, eP, eQ, bH int32
	var bI, bJ, at, ia, ba, bK, eR, A, eS, eT, eU, bL, eV, bb, eW, eX int32
	var eY, am, eZ, au, av, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, e0 int32
	var bW, an, bX, bY, bZ, b0, bc, b1, b2, b3, b4, b5, e1, e2, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, e3, e4, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, O, P, Q, R, S, T, U, V, e5, e6, aN, aO, aP, bd, aQ int32
	var aR, aS, e7, b6, B, C, D, E, F, G, H, e8, e9, W, X, Y int32
	var Z, aa, ab, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, I, be, fk int32
	var fl, fm, aT int32
	var ib, ic, id, fn, fo, ie, ig, fp, b7, fq, fr, ih, ii, fs, ft, ij int64
	var ik, fu, fv, il, im, fw, b8, fx, fy int64
	var in, io, ip, iq, ir, is float64
	_, _ = fF, fL
	b9 = 0
	fz = m.G0
	c = fz - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b9
	fA = m.G1
	ib = *(*int64)(unsafe.Add(a, uint32(fA)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ib
	if l3 == b9 {
		goto Q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf < 0 {
		goto b
	}
	if bf == 0 {
		goto Q
	}
	switch l2 {
	case 0:
		goto R
	case 1:
		goto aO
	default:
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 70365
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aW + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW + 98896
	fJ = m.G10
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, aW+98279, c)
	a = m.M
b:
	fm = m.G1
	Fn393(m, fm+70346, 3232, fm+1936)
	a = m.M
	aT = 0
h:
	m.G0 = c + 64
	return aT
S:
	if K != 0 {
		goto aQ
	}
	cg = m.G1
	Fn393(m, cg+70346, 3239, cg+1936)
	a = m.M
	I = 0
i:
	be = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if be == 0 {
		aT = I
		goto h
	}
	fk = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fk {
		aT = I
		goto h
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fl
	if fl != 0 {
		aT = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aT = I
	goto h
aR:
	fM = m.Env.PyObject_GetAttr(m, u, cc)
	a = m.M
	K = fM
	goto S
aS:
	if J == 0 {
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ce {
		goto b
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cf
	if cf != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto b
r:
	fG = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[1])))
	fH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(fH)+72))
	if cd == 0 {
		goto aR
	}
	fI = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, u, cc)
	a = m.M
	K = fI
	goto S
Q:
	if l2 != 1 {
		goto aP
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cb {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cb + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aV
	u = aV
	goto r
R:
	bh = 0
	fB = m.G1
	fC = Fn529(m, l3, l1+l2<<2, c+56, bh, c+52, l2, bf, fB+70365, bh)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if fC < bh {
		goto aS
	}
	if l2 != 0 {
		u = J
		goto r
	}
	if J != 0 {
		u = J
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aU + 70365
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aU + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aU + 98896
	fD = m.G10
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_Format(m, fE, aU+98279, c+32)
	a = m.M
	goto b
aO:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ca {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ca + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bg
	goto R
aQ:
	fN = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[2])))
	fO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if ci == 0 {
		goto aV
	}
	fP = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, u, ch)
	a = m.M
	L = fP
aW:
	cj = 0
	if L == cj {
		goto T
	}
	ck = m.Env.PyObject_Size(m, L)
	a = m.M
	if ck == -1 {
		bW = L
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cl {
		goto U
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cm
	if cm != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
U:
	ac = m.Env.PyLong_FromSsize_t(m, ck)
	a = m.M
	if ac == 0 {
		goto T
	}
	i = Fn630(m, K, ac)
	a = m.M
	if i == 0 {
		bW = ac
		goto s
	}
	cn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cn {
		goto V
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = co
	if co != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
V:
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto W
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
W:
	cr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fR = m.G36
	fS = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[3])))
	if cr != fR {
		goto aX
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bi&1 == 0 {
		goto aY
	}
	fT = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	b = fT
c:
	if b != 0 {
		goto aZ
	}
	bH = 0
	bI = i
	bJ = 3239
X:
	at = 0
	O = bH
	P = bI
	Q = at
	R = at
	S = bJ
	T = at
	U = at
	V = at
j:
	e5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e5 {
		aN = O
		aO = Q
		aP = R
		bd = S
		aQ = T
		aR = U
		aS = V
		goto t
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e6
	if e6 != 0 {
		aN = O
		aO = Q
		aP = R
		bd = S
		aQ = T
		aR = U
		aS = V
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aN = O
	aO = Q
	aP = R
	bd = S
	aQ = T
	aR = U
	aS = V
t:
	e7 = m.G1
	Fn393(m, e7+70346, bd, e7+1936)
	a = m.M
	b6 = 0
	if aN == b6 {
		W = aO
		X = aP
		Y = b6
		Z = aQ
		aa = aR
		ab = aS
		goto u
	}
	B = aN
	C = aO
	D = aP
	E = b6
	F = aQ
	G = aR
	H = aS
d:
	e8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e8 {
		W = C
		X = D
		Y = E
		Z = F
		aa = G
		ab = H
		goto u
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e9
	if e9 != 0 {
		W = C
		X = D
		Y = E
		Z = F
		aa = G
		ab = H
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	W = C
	X = D
	Y = E
	Z = F
	aa = G
	ab = H
u:
	if Z == 0 {
		goto v
	}
	fa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fa {
		goto v
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fb
	if fb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
v:
	if ab == 0 {
		goto w
	}
	fc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fc {
		goto w
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fd
	if fd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
w:
	if aa == 0 {
		goto x
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fe {
		goto x
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ff
	if ff != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
x:
	if W == 0 {
		goto y
	}
	fg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fg {
		goto y
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fh
	if fh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	if X == 0 {
		I = Y
		goto i
	}
	fi = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fi {
		I = Y
		goto i
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fj
	if fj != 0 {
		I = Y
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	I = Y
	goto i
aV:
	fQ = m.Env.PyObject_GetAttr(m, u, ch)
	a = m.M
	L = fQ
	goto aW
k:
	if aG == 0 {
		aN = aF
		aO = aH
		aP = aI
		bd = aJ
		aQ = aK
		aR = aL
		aS = aM
		goto t
	}
	O = aF
	P = aG
	Q = aH
	R = aI
	S = aJ
	T = aK
	U = aL
	V = aM
	goto j
z:
	e3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < e3 {
		aF = aw
		aG = ax
		aH = az
		aI = aA
		aJ = aB
		aK = aC
		aL = aD
		aM = aE
		goto k
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = e4
	if e4 != 0 {
		aF = aw
		aG = ax
		aH = az
		aI = aA
		aJ = aB
		aK = aC
		aL = aD
		aM = aE
		goto k
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	aF = aw
	aG = ax
	aH = az
	aI = aA
	aJ = aB
	aK = aC
	aL = aD
	aM = aE
	goto k
Y:
	e1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e1 {
		goto Z
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e2
	if e2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
Z:
	if bZ == 0 {
		aF = bX
		aG = bY
		aH = b0
		aI = b1
		aJ = b2
		aK = b3
		aL = b4
		aM = b5
		goto k
	}
	aw = bX
	ax = bY
	ay = bZ
	az = b0
	aA = b1
	aB = b2
	aC = b3
	aD = b4
	aE = b5
	goto z
s:
	an = 0
	bX = an
	bY = an
	bZ = bW
	b0 = an
	bc = K
	b1 = cj
	b2 = 3239
	b3 = an
	b4 = an
	b5 = an
	goto Y
T:
	bW = 0
	goto s
a0:
	cv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ct != 0 {
		goto a1
	}
	cw = cv
a2:
	f2 = m.Env.PyLong_FromLong(m, cw+-1)
	a = m.M
	b = f2
	goto c
aX:
	fZ = m.G35
	if cr != fZ {
		goto a3
	}
	in = *(*float64)(unsafe.Add(a, uint32(i)+8))
	f0 = m.Env.PyFloat_FromDouble(m, base.F64_add(in, float64(-1)))
	a = m.M
	b = f0
	goto c
aY:
	ct = bi & 2
	cu = int32(uint32(bi) >> 3)
	if cu == 1 {
		goto a0
	}
	if cu != 2 {
		goto a4
	}
	ic = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	id = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	fn = ic<<30 | id
	if ct != 0 {
		goto a5
	}
	fo = fn
a6:
	fU = m.Env.PyLong_FromLongLong(m, fo+-1)
	a = m.M
	b = fU
	goto c
a4:
	fV = m.G36
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+48))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	fY = m.T0[fX].(func(*base.Module, int32, int32) int32)(m, i, cs)
	a = m.M
	b = fY
	goto c
a5:
	fo = 0 - fn
	goto a6
a3:
	f1 = m.Env.PyNumber_Subtract(m, i, cs)
	a = m.M
	b = f1
	goto c
a1:
	cw = 0 - cv
	goto a2
A:
	e0 = m.G1
	Fn393(m, e0+70346, bQ, e0+1936)
	a = m.M
	B = b
	C = bR
	D = bS
	E = cz
	F = bT
	G = bU
	H = bV
	goto d
B:
	bP = 0
	bQ = bM
	bR = bP
	bS = bP
	bT = bN
	bU = bP
	bV = bO
	goto A
e:
	bM = au
	bN = av
	bO = 0
	goto B
aa:
	au = eZ
	av = 0
	goto e
ab:
	am = 0
	aw = b
	ax = am
	ay = eX
	az = am
	aA = am
	aB = eY
	aC = am
	aD = am
	aE = am
	goto z
ac:
	eX = eW
	eY = 3242
	goto ab
l:
	eS = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if eS == -1 {
		eW = A
		goto ac
	}
	eT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eT {
		goto ad
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eU
	if eU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ad:
	bL = 0
	eV = m.Env.PyLong_FromSsize_t(m, eS+-1)
	a = m.M
	if eV == bL {
		goto a7
	}
	bb = 0
	B = b
	C = bb
	D = bb
	E = eV
	F = bL
	G = bb
	H = bb
	goto d
ae:
	if 1073741823 < bK {
		A = ba
		goto l
	}
	eR = bK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eR
	if eR != 0 {
		A = ba
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	A = ba
	goto l
a8:
	ia = *(*int32)(unsafe.Add(a, uint32(q)))
	ba = eQ
	bK = ia
	goto ae
aZ:
	cx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cx {
		goto af
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cy
	if cy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
af:
	cz = 0
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[3])))
	cA = Fn600(m, b, f4)
	a = m.M
	if !(cz <= cA) {
		eZ = 3240
		goto aa
	}
	if cA == 0 {
		goto a9
	}
	cB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f5 = m.G36
	f6 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[4])))
	if cB != f5 {
		goto ba
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aX&1 == 0 {
		goto bb
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cD {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cD + 1
bc:
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[5])))
	aY = aX
	j = b
	cH = f8
bd:
	if aY&1 == 0 {
		goto be
	}
	cI = *(*int32)(unsafe.Add(a, uint32(j)))
	if cI <= 1073741823 {
		goto bf
	}
	q = j
C:
	h8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h9 = m.G17
	if h8 != h9 {
		goto bg
	}
	eO = *(*int32)(unsafe.Add(a, uint32(q)))
	if eO <= 1073741823 {
		goto bh
	}
	A = q
	goto l
ag:
	if 1073741823 < bG {
		q = a9
		goto C
	}
	eN = bG + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = eN
	if eN != 0 {
		q = a9
		goto C
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	q = a9
	goto C
m:
	if as == 0 {
		eW = al
		goto ac
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(al)))
	a9 = as
	bF = al
	bG = h7
	goto ag
ah:
	au = 3245
	av = eM
	goto e
D:
	em = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hI = m.G36
	hJ = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[4])))
	if em != hI {
		goto bi
	}
	by = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if by&1 == 0 {
		goto bj
	}
	eo = *(*int32)(unsafe.Add(a, uint32(h)))
	if eo <= 1073741823 {
		goto bk
	}
	f = h
E:
	hT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hU = m.G36
	hV = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[5])))
	if hT != hU {
		goto bl
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bA&1 == 0 {
		goto bm
	}
	eu = *(*int32)(unsafe.Add(a, uint32(f)))
	if eu <= 1073741823 {
		goto bn
	}
	p = f
F:
	h4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h5 = m.G17
	if h4 != h5 {
		goto bo
	}
	eC = *(*int32)(unsafe.Add(a, uint32(p)))
	if eC <= 1073741823 {
		goto bp
	}
	z = p
G:
	eG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if eG == -1 {
		eK = z
		goto ai
	}
	eH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eH {
		goto aj
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eI
	if eI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	bE = 0
	eJ = m.Env.PyLong_FromSsize_t(m, eG+-1)
	a = m.M
	if eJ == bE {
		eM = bE
		goto ah
	}
	a8 = 0
	B = b
	C = a8
	D = a8
	E = eJ
	F = bE
	G = a8
	H = a8
	goto d
f:
	if ak == 0 {
		eM = aZ
		goto ah
	}
	h = ak
	goto D
ak:
	au = 3246
	av = aZ
	goto e
H:
	bQ = bw
	bR = bx
	bS = 0
	bT = g
	bU = k
	bV = d
	goto A
al:
	bX = b
	bY = eg
	bZ = eh
	b0 = ei
	bc = ej
	b1 = ek
	b2 = el
	b3 = g
	b4 = k
	b5 = d
	goto Y
am:
	ef = 0
	eg = eb
	eh = ec
	ei = ef
	ej = ed
	ek = ef
	el = ee
	goto al
an:
	ea = 0
	eb = ea
	ec = ea
	ed = d8
	ee = d9
	goto am
ao:
	d8 = d7
	d9 = 3250
	goto an
ap:
	O = b
	P = e
	Q = r
	R = n
	S = 3252
	T = g
	U = k
	V = d
	goto j
I:
	hw = m.G5
	if e == hw {
		goto bq
	}
	hx = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hy = m.G36
	if hx != hy {
		goto J
	}
	dW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(dW) {
		goto br
	}
	dX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 15 < uint32(dX) {
		goto aq
	}
	hz = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dY = hz * (1 - dX&3)
	if dY != 0 {
		goto bs
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dZ {
		x = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dZ + 1
	x = e
a:
	if x != 0 {
		goto bt
	}
	eg = e
	eh = 0
	ei = r
	ej = o
	ek = n
	el = 3252
	goto al
ar:
	hu = m.G30
	hv = m.G31
	if dS < 0 {
		goto bu
	}
	dV = hu
bv:
	o = dV
	goto I
as:
	dT = 0
	dU = m.Env.PyObject_RichCompare(m, r, n, dT)
	a = m.M
	if dU == dT {
		goto ap
	}
	o = dU
	goto I
n:
	bQ = a3
	bR = r
	bS = a4
	bT = g
	bU = k
	bV = d
	goto A
K:
	bv = 3252
	dQ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dQ == -1 {
		a3 = bv
		a4 = n
		goto n
	}
	dR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dR == -1 {
		a3 = bv
		a4 = n
		goto n
	}
	e = m.Env.PyLong_FromSsize_t(m, dQ-dR)
	a = m.M
	if e == 0 {
		a3 = bv
		a4 = n
		goto n
	}
	hq = m.G5
	if r == hq {
		goto as
	}
	hr = m.G5
	if n == hr {
		goto as
	}
	hs = m.G30
	if r == n {
		o = hs
		goto I
	}
	dS = m.Env.PyUnicode_Compare(m, r, n)
	a = m.M
	if dS != -1 {
		goto ar
	}
	ht = m.Env.PyErr_Occurred(m)
	a = m.M
	if ht == 0 {
		goto ar
	}
	goto ap
bw:
	ah = m.Env.PyNumber_Negative(m, k)
	a = m.M
	if ah == 0 {
		goto at
	}
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[5])))
	ha = m.G5
	ai = m.Env.PyNumber_Power(m, g9, ah, ha)
	a = m.M
	if ai == 0 {
		bt = ah
		goto L
	}
	du = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < du {
		goto au
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dv
	if dv != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
au:
	bq = 0
	t = Fn399(m, ai, d, bq)
	a = m.M
	if t == bq {
		dP = ai
		goto av
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dw {
		goto aw
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dx
	if dx != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aw:
	hb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hc = m.G17
	if hb != hc {
		goto bx
	}
	dy = *(*int32)(unsafe.Add(a, uint32(t)))
	if dy <= 1073741823 {
		goto by
	}
	y = t
M:
	dC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if dC == -1 {
		dP = y
		goto av
	}
	dD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dD {
		goto ax
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dE
	if dE != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	aj = m.Env.PyLong_FromSsize_t(m, dC)
	a = m.M
	if aj == 0 {
		goto at
	}
	l = Fn630(m, k, aj)
	a = m.M
	if l != 0 {
		goto bz
	}
	d8 = aj
	d9 = 3254
	goto an
ay:
	af = m.Env.PyNumber_Negative(m, k)
	a = m.M
	if af != 0 {
		goto bA
	}
	bw = 3250
	bx = 0
	goto H
N:
	if bo == 0 {
		goto bw
	}
	goto ay
bB:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cP != 0 {
		goto bC
	}
	di = 0 - dh
bD:
	gZ = m.Env.PyLong_FromLong(m, di+-1)
	a = m.M
	ak = gZ
	goto f
bE:
	de = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if cK != 0 {
		goto bF
	}
	bn = de
bG:
	df = 10
	dg = base.I32_div_s(bn, df)
	gY = m.Env.PyLong_FromLong(m, dg-base.B2i32(bn < dg*df))
	a = m.M
	as = gY
	al = j
	goto m
a9:
	aZ = 0
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[6])))
	cM = Fn563(m, b, gt)
	a = m.M
	if aZ <= cM {
		goto bH
	}
	au = 3243
	av = aZ
	goto e
bI:
	gr = m.Env.PyNumber_FloorDivide(m, v, cG)
	a = m.M
	as = gr
	al = v
	goto m
o:
	if v != 0 {
		goto bJ
	}
	eZ = 3242
	goto aa
ba:
	ge = m.G35
	if cB != ge {
		goto bK
	}
	io = *(*float64)(unsafe.Add(a, uint32(b)+8))
	gf = m.Env.PyFloat_FromDouble(m, base.F64_mul(io, float64(23)))
	a = m.M
	v = gf
	goto o
bb:
	if aX&-8 != 8 {
		goto bL
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aX&2 != 0 {
		goto bM
	}
	cF = cE
bN:
	f9 = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cF)*23)
	a = m.M
	v = f9
	goto o
bL:
	ga = m.G36
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+48))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+8))
	gd = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, b, cC)
	a = m.M
	v = gd
	goto o
bM:
	cF = 0 - cE
	goto bN
bK:
	gg = m.Env.PyNumber_Multiply(m, b, cC)
	a = m.M
	v = gg
	goto o
bJ:
	gh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gi = m.G36
	gj = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[5])))
	if gh != gi {
		goto bI
	}
	gk = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aY = gk
	j = v
	cH = cG
	goto bd
be:
	cK = aY & 2
	cL = int32(uint32(aY) >> 3)
	if cL == 1 {
		goto bE
	}
	if cL != 2 {
		goto bO
	}
	ie = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	ig = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	fp = ie<<30 | ig
	if cK != 0 {
		goto bP
	}
	b7 = fp
bQ:
	fq = 10
	fr = base.I64_div_s(b7, fq)
	gl = m.Env.PyLong_FromLongLong(m, fr-base.I64_extend_i32_u(base.B2i32(b7 < fr*fq)))
	a = m.M
	as = gl
	al = j
	goto m
bf:
	cJ = cI + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cJ
	a9 = j
	bF = j
	bG = cJ
	goto ag
bO:
	gm = m.G36
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+48))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+116))
	gq = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, j, cH)
	a = m.M
	as = gq
	al = j
	goto m
bP:
	b7 = 0 - fp
	goto bQ
bH:
	if cM == 0 {
		goto bR
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gu = m.G36
	gv = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[7])))
	if cN != gu {
		goto bS
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bj&1 == 0 {
		goto bT
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cO {
		h = ad
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cO + 1
	h = ad
	goto D
bR:
	cR = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[8])))
	bk = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[9])))
	gF = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gE, bk, gF)
	a = m.M
	if ao == 0 {
		goto bU
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cS {
		w = ao
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cS + 1
	w = ao
az:
	gJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gK = m.G43
	if gJ == gK {
		goto bV
	}
	ae = 0
	ap = w
	cZ = c + 60
	c0 = -2147483647
bW:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ae
	g = Fn404(m, ap, cZ, c0)
	a = m.M
	if ae == 0 {
		goto O
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c1 {
		goto O
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c2
	if c2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
O:
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c3 {
		goto aA
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c4
	if c4 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aA:
	c5 = 0
	if g != 0 {
		goto bX
	}
	bM = 3246
	bN = 0
	bO = c5
	goto B
bS:
	gB = m.G35
	if cN != gB {
		goto bY
	}
	ip = *(*float64)(unsafe.Add(a, uint32(b)+8))
	gC = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(-1), ip))
	a = m.M
	ak = gC
	goto f
bT:
	cP = bj & 2
	cQ = int32(uint32(bj) >> 3)
	if cQ == 1 {
		goto bB
	}
	if cQ != 2 {
		goto bZ
	}
	ih = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	ii = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	fs = ih<<30 | ii
	if cP != 0 {
		goto b0
	}
	ft = 0 - fs
b1:
	gw = m.Env.PyLong_FromLongLong(m, ft+-1)
	a = m.M
	ak = gw
	goto f
bZ:
	gx = m.G36
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+48))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	gA = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, ad, b)
	a = m.M
	ak = gA
	goto f
b0:
	ft = fs
	goto b1
bY:
	gD = m.Env.PyNumber_Subtract(m, ad, b)
	a = m.M
	ak = gD
	goto f
bU:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto b2
	}
	gG = m.G11
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_GivenExceptionMatches(m, cT, gH)
	a = m.M
	if gI == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	cU = Fn415(m, bk)
	a = m.M
	if cU == 0 {
		goto ak
	}
	w = cU
	goto az
bV:
	bl = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cV {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cV + 1
b3:
	cW = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cW {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cW + 1
b4:
	cX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cX {
		goto aB
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cY
	if cY != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aB:
	ae = bm
	ap = bl
	cZ = c + 56
	c0 = 2
	goto bW
bX:
	gL = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[10])))
	gM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(gM)+72))
	if c7 == 0 {
		goto b5
	}
	gN = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, g, c6)
	a = m.M
	d = gN
b6:
	if d != 0 {
		goto b7
	}
	bM = 3247
	bN = g
	bO = c5
	goto B
b5:
	gO = m.Env.PyObject_GetAttr(m, g, c6)
	a = m.M
	d = gO
	goto b6
b7:
	gP = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[11])))
	gQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if c9 == 0 {
		goto b8
	}
	gR = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, g, c8)
	a = m.M
	k = gR
b9:
	if k != 0 {
		goto ca
	}
	a0 = 0
	O = b
	P = d
	Q = a0
	R = a0
	S = 3247
	T = g
	U = a0
	V = a0
	goto j
b8:
	gS = m.Env.PyObject_GetAttr(m, g, c8)
	a = m.M
	k = gS
	goto b9
ca:
	gT = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[12])))
	if b == da {
		goto ay
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gU = m.G36
	if db == gU {
		gV = *(*int32)(unsafe.Add(a, uint32(b)+8))
		bo = gV & 1
		goto N
	}
	gW = m.G35
	if db == gW {
		iq = *(*float64)(unsafe.Add(a, uint32(b)+8))
		bo = base.F64_eq(iq, float64(0))
		goto N
	}
	dc = 0
	gX = m.Env.PyObject_RichCompare(m, b, da, int32(2))
	a = m.M
	dd = Fn428(m, gX)
	a = m.M
	if dc <= dd {
		bo = dd
		goto N
	}
	bw = 3248
	bx = dc
	goto H
bF:
	bn = 0 - de
	goto bG
bC:
	di = dh
	goto bD
bA:
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[5])))
	g2 = m.G5
	ag = m.Env.PyNumber_Power(m, g1, af, g2)
	a = m.M
	if ag == 0 {
		d7 = af
		goto ao
	}
	dj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dj {
		goto aC
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dk
	if dk != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aC:
	dl = 0
	s = Fn399(m, d, ag, dl)
	a = m.M
	if s == 0 {
		O = b
		P = ag
		Q = dl
		R = 0
		S = 3250
		T = g
		U = k
		V = d
		goto j
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dm {
		goto aD
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dn
	if dn != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aD:
	g3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g4 = m.G17
	if g3 != g4 {
		goto cb
	}
	do = *(*int32)(unsafe.Add(a, uint32(s)))
	if do <= 1073741823 {
		goto cc
	}
	r = s
P:
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g7 = m.G17
	if g6 != g7 {
		goto cd
	}
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ds {
		n = d
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ds + 1
	n = d
	goto K
aE:
	if 1073741823 < bp {
		r = a1
		goto P
	}
	dr = bp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dr
	if dr != 0 {
		r = a1
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	r = a1
	goto P
cb:
	dq = m.Env.PyObject_Str(m, s)
	a = m.M
	if dq == 0 {
		d7 = s
		goto ao
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(s)))
	bp = g5
	a1 = dq
	goto aE
cc:
	dp = do + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = dp
	bp = dp
	a1 = s
	goto aE
cd:
	dt = m.Env.PyObject_Str(m, d)
	a = m.M
	if dt != 0 {
		n = dt
		goto K
	}
	a3 = 3251
	a4 = 0
	goto n
at:
	bw = 3254
	bx = 0
	goto H
L:
	bu = 0
	aw = b
	ax = bu
	ay = bt
	az = bu
	aA = bu
	aB = 3254
	aC = g
	aD = k
	aE = d
	goto z
av:
	eb = bq
	ec = 0
	ed = dP
	ee = 3254
	goto am
aF:
	if 1073741823 < br {
		y = a2
		goto M
	}
	dB = br + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dB
	if dB != 0 {
		y = a2
		goto M
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	y = a2
	goto M
bx:
	dA = m.Env.PyObject_Str(m, t)
	a = m.M
	if dA == 0 {
		bt = t
		goto L
	}
	hd = *(*int32)(unsafe.Add(a, uint32(t)))
	br = hd
	a2 = dA
	goto aF
by:
	dz = dy + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = dz
	br = dz
	a2 = t
	goto aF
bz:
	dF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dF {
		goto aG
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dG
	if dG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aG:
	dH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	he = m.G36
	hf = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[3])))
	if dH != he {
		goto ce
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bs&1 == 0 {
		goto cf
	}
	hg = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	N = hg
g:
	if N == 0 {
		bt = l
		goto L
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dN {
		goto aH
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dO
	if dO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aH:
	B = b
	C = 0
	D = 0
	E = N
	F = g
	G = k
	H = d
	goto d
cg:
	dL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if dJ != 0 {
		goto ch
	}
	dM = dL
ci:
	hp = m.Env.PyLong_FromLong(m, dM+-1)
	a = m.M
	N = hp
	goto g
ce:
	hm = m.G35
	if dH != hm {
		goto cj
	}
	ir = *(*float64)(unsafe.Add(a, uint32(l)+8))
	hn = m.Env.PyFloat_FromDouble(m, base.F64_add(ir, float64(-1)))
	a = m.M
	N = hn
	goto g
cf:
	dJ = bs & 2
	dK = int32(uint32(bs) >> 3)
	if dK == 1 {
		goto cg
	}
	if dK != 2 {
		goto ck
	}
	ij = int64(*(*uint32)(unsafe.Add(a, uint32(l)+16)))
	ik = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	fu = ij<<30 | ik
	if dJ != 0 {
		goto cl
	}
	fv = fu
cm:
	hh = m.Env.PyLong_FromLongLong(m, fv+-1)
	a = m.M
	N = hh
	goto g
ck:
	hi = m.G36
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+48))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+4))
	hl = m.T0[hk].(func(*base.Module, int32, int32) int32)(m, l, dI)
	a = m.M
	N = hl
	goto g
cl:
	fv = 0 - fu
	goto cm
cj:
	ho = m.Env.PyNumber_Subtract(m, l, dI)
	a = m.M
	N = ho
	goto g
ch:
	dM = 0 - dL
	goto ci
bu:
	dV = hv
	goto bv
bq:
	hG = m.G5
	hH = m.Env.PyNumber_Subtract(m, hG, o)
	a = m.M
	x = hH
	goto a
J:
	hF = Fn426(m, e, o, 0)
	a = m.M
	x = hF
	goto a
aq:
	hD = m.G36
	d1 = *(*int32)(unsafe.Add(a, uint32(hD)+48))
	if d1 == 0 {
		goto J
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+4))
	if d2 == 0 {
		goto J
	}
	hE = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, e, o)
	a = m.M
	x = hE
	goto a
br:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if hC&1 == 0 {
		goto aq
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d0 {
		x = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d0 + 1
	x = e
	goto a
bs:
	hA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	hB = m.Env.PyLong_FromSsize_t(m, hA*(1-dW&3)-dY)
	a = m.M
	x = hB
	goto a
bt:
	d3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d3 {
		goto aI
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d4
	if d4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aI:
	d5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d5 {
		goto aJ
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d6
	if d6 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aJ:
	B = b
	C = r
	D = n
	E = x
	F = g
	G = k
	H = d
	goto d
aK:
	eX = eL
	eY = 3245
	goto ab
aL:
	if 1073741823 < bz {
		f = a5
		goto E
	}
	es = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = es
	if es != 0 {
		f = a5
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	f = a5
	goto E
p:
	if aq == 0 {
		eL = h
		goto aK
	}
	hS = *(*int32)(unsafe.Add(a, uint32(h)))
	a5 = aq
	bz = hS
	goto aL
bi:
	hP = m.G35
	if em != hP {
		goto cn
	}
	is = *(*float64)(unsafe.Add(a, uint32(h)+8))
	hQ = m.Env.PyFloat_FromDouble(m, base.F64_mul(is, float64(23)))
	a = m.M
	aq = hQ
	goto p
bj:
	if by&-8 != 8 {
		goto co
	}
	eq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if by&2 != 0 {
		goto cp
	}
	er = eq
cq:
	hK = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(er)*23)
	a = m.M
	aq = hK
	goto p
bk:
	ep = eo + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = ep
	a5 = h
	bz = ep
	goto aL
co:
	hL = m.G36
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+48))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+8))
	hO = m.T0[hN].(func(*base.Module, int32, int32) int32)(m, h, en)
	a = m.M
	aq = hO
	goto p
cp:
	er = 0 - eq
	goto cq
cn:
	hR = m.Env.PyNumber_Multiply(m, h, en)
	a = m.M
	aq = hR
	goto p
ai:
	bH = b
	bI = eK
	bJ = 3245
	goto X
aM:
	if 1073741823 < bC {
		p = a6
		goto F
	}
	eB = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eB
	if eB != 0 {
		p = a6
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = a6
	goto F
q:
	if ar == 0 {
		eK = f
		goto ai
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(f)))
	a6 = ar
	bC = h3
	goto aM
cr:
	ey = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ew != 0 {
		goto cs
	}
	bB = ey
ct:
	ez = 10
	eA = base.I32_div_s(bB, ez)
	h2 = m.Env.PyLong_FromLong(m, eA-base.B2i32(bB < eA*ez))
	a = m.M
	ar = h2
	goto q
bl:
	h1 = m.Env.PyNumber_FloorDivide(m, f, et)
	a = m.M
	ar = h1
	goto q
bm:
	ew = bA & 2
	ex = int32(uint32(bA) >> 3)
	if ex == 1 {
		goto cr
	}
	if ex != 2 {
		goto cu
	}
	il = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	im = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	fw = il<<30 | im
	if ew != 0 {
		goto cv
	}
	b8 = fw
cw:
	fx = 10
	fy = base.I64_div_s(b8, fx)
	hW = m.Env.PyLong_FromLongLong(m, fy-base.I64_extend_i32_u(base.B2i32(b8 < fy*fx)))
	a = m.M
	ar = hW
	goto q
bn:
	ev = eu + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ev
	a6 = f
	bC = ev
	goto aM
cu:
	hX = m.G36
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+48))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+116))
	h0 = m.T0[hZ].(func(*base.Module, int32, int32) int32)(m, f, et)
	a = m.M
	ar = h0
	goto q
cv:
	b8 = 0 - fw
	goto cw
cs:
	bB = 0 - ey
	goto ct
aN:
	if 1073741823 < bD {
		z = a7
		goto G
	}
	eF = bD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eF
	if eF != 0 {
		z = a7
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	z = a7
	goto G
bo:
	eE = m.Env.PyObject_Str(m, p)
	a = m.M
	if eE == 0 {
		eL = p
		goto aK
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(p)))
	a7 = eE
	bD = h6
	goto aN
bp:
	eD = eC + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = eD
	a7 = p
	bD = eD
	goto aN
bg:
	eQ = m.Env.PyObject_Str(m, q)
	a = m.M
	if eQ != 0 {
		goto a8
	}
	bH = b
	bI = q
	bJ = 3242
	goto X
bh:
	eP = eO + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = eP
	ba = q
	bK = eP
	goto ae
a7:
	au = 3242
	av = bL
	goto e
}
func Fn900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eY, b, bN, eZ, aD, bO, a2, bP, a3, bQ, a4, e0, e1, a5, bR, a6 int32
	var bS, aE, e2, e3, e4, a7, e5, e6, bT, a8, a9, bU, e7, bV, bW, ba int32
	var S, T, e8, e9, fa, fb, bX, fc, z, bY, o, fd, bZ, bb, fe, ff int32
	var b0, fg, fh, am, an, b1, b2, b3, K, fi, b4, fj, b5, fk, fl, L int32
	var b6, b7, b8, U, b9, ca, cb, cc, cd, bc, ce, cf, bd, fm, be, cg int32
	var fn, fo, aF, bf, ch, ci, cj, j, c, A, p, ck, fp, fq, V, bg int32
	var cl, cm, cn, fr, fs, ft, fu, fv, fw, fx, fy, co, cp, fz, W, E int32
	var cq, cr, fA, fB, fC, d, aG, cs, ct, cu, cv, fD, bh, fE, ao, cw int32
	var cx, fF, fG, fH, cy, u, cz, fI, bi, fJ, ap, cA, cB, fK, fL, fM int32
	var cC, v, cD, fN, fO, cE, bj, cF, cG, cH, fP, fQ, fR, fS, fT, fU int32
	var fV, fW, aq, cI, cJ, X, fX, fY, bk, bl, cK, cL, cM, cN, ar, cO int32
	var Y, cP, as, cQ, cR, cS, cT, cU, cV, fZ, f0, bm, bn, cW, cX, cY int32
	var cZ, c0, at, Z, c1, f1, f2, r, c2, c3, c4, c5, c6, c7, f3, f4 int32
	var c8, c9, da, f5, bo, aH, db, e, dc, dd, s, f6, f7, f8, de, df int32
	var dg, dh, f9, au, bp, di, dj, aa, ga, ab, dk, dl, bq, dm, dn, do int32
	var av, gb, br, dp, dq, bs, dr, ds, gc, dt, du, dv, bt, w, gd, ge int32
	var dw, dx, dy, dz, gf, aw, bu, dA, dB, ac, gg, aI, gh, bv, gi, dC int32
	var dD, gj, gk, B, gl, gm, gn, gp, aJ, dE, dF, dG, dH, dI, gq, gr int32
	var ad, bw, dJ, dK, dL, gs, gt, gu, gv, gw, gx, gy, gz, dM, gA, x int32
	var dN, gB, dO, gC, gD, gE, gF, dP, gG, aK, dQ, bx, dR, gH, dS, dT int32
	var dU, dV, gI, F, dW, dX, gJ, dY, gK, dZ, gL, gM, d0, d1, d2, d3 int32
	var ae, ax, d4, d5, d6, k, l, n, gN, d7, gO, d8, gP, gQ, t, d9 int32
	var gR, gS, af, by, ea, eb, ec, gT, gU, gV, gW, gX, gY, gZ, g0, ed int32
	var ee, g1, ag, C, ef, bz, g2, eg, eh, ay, g3, q, ei, ej, ek, el int32
	var em, en, g4, g5, eo, ep, eq, bA, bB, aL, er, g6, g7, g8, g9, ha int32
	var D, N, O, P, Q, R, es, et, eu, ev, bC, bD, bE, bF, bG, aM int32
	var aN, aO, aP, bH, bI, bJ, bK, bL, bM, ew, ah, az, ai, aj, ak, al int32
	var ex, ey, ez, eA, aQ, aR, aS, aT, aU, aV, aW, eB, f, g, h, i int32
	var eC, G, y, H, I, J, eD, eE, eF, eG, eH, eI, aX, eJ, eK, aY int32
	var eL, eM, aA, aZ, hb, hc, hd, a0, eN, eO, a1, eP, eQ, eR, aB, aC int32
	var he, hf, hg, eS, eT, hh, hi, eU, eV, hj, hk, eW, eX int64
	var hl, hm, hn, ho float64
	_, _, _, _ = e4, gF, ha, hd
	eY = m.G0
	b = eY - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	bN = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eZ
	he = *(*int64)(unsafe.Add(a, uint32(bN)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = he
	if l3 == 0 {
		goto J
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto g
	}
	if aD == 0 {
		goto J
	}
	bO = l1 + l2<<2
	switch l2 {
	case 0:
		goto ax
	case 1:
		goto K
	case 2:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE + 18958
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE + 24710
	e2 = m.G10
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, aE+98279, b+32)
	a = m.M
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a1 == 0 {
		goto p
	}
	eP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eP {
		goto p
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eQ
	if eQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
p:
	eR = m.G1
	Fn393(m, eR+18933, 5940, eR+1936)
	a = m.M
	aB = b
	aC = 0
i:
	m.G0 = aB + 112
	return aC
g:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a0 == 0 {
		goto h
	}
	eN = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eN {
		goto h
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eO
	if eO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ + 18958
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ + 24710
	hb = m.G10
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, aZ+98279, b+64)
	a = m.M
	goto g
aA:
	aA = S + 2
	goto c
aB:
	aA = S + 3
	goto c
j:
	fc = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bY = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[12])))
	bZ = Fn405(m, o, fd)
	a = m.M
	if bY <= bZ {
		goto aC
	}
	aV = 0
	aW = 5949
q:
	eB = 0
	f = aV
	g = eB
	h = aW
	i = eB
a:
	eC = m.G1
	Fn393(m, eC+18933, h, eC+1936)
	a = m.M
	G = f
	y = b
	H = g
	I = bY
	J = i
k:
	if G == 0 {
		goto r
	}
	eD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eD {
		goto r
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eE
	if eE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	if H == 0 {
		goto s
	}
	eF = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eF {
		goto s
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eG
	if eG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	if J == 0 {
		goto t
	}
	eH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eH {
		goto t
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eI
	if eI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	aX = *(*int32)(unsafe.Add(a, uint32(y)+88))
	if aX == 0 {
		goto u
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eJ {
		goto u
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eK
	if eK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
u:
	aY = *(*int32)(unsafe.Add(a, uint32(y)+92))
	if aY == 0 {
		aB = y
		aC = I
		goto i
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eL {
		aB = y
		aC = I
		goto i
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eM
	if eM != 0 {
		aB = y
		aC = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	aB = y
	aC = I
	goto i
L:
	bT = (2 - l2) & 3
	if bT == 0 {
		ba = l2
		goto aD
	}
	a8 = l2
	a9 = b + 88 + l2<<2
	bU = bT
aE:
	e7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if e7 == 0 {
		aA = a8
		goto c
	}
	bV = a8 + 1
	bW = bU + -1
	if bW != 0 {
		a8 = bV
		a9 = a9 + 4
		bU = bW
		goto aE
	}
	ba = bV
aD:
	if uint32(l2+1) < 3 {
		goto j
	}
	S = ba
	T = b + 88 + ba<<2
aF:
	e8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if e8 == 0 {
		aA = S
		goto c
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if e9 != 0 {
		goto aG
	}
	aA = S + 1
	goto c
ax:
	a7 = 0
	e5 = m.G1
	e6 = Fn529(m, l3, bO, b+96, a7, b+88, l2, aD, e5+18958, a7)
	a = m.M
	if e6 < a7 {
		goto g
	}
	goto L
J:
	if l2 != 2 {
		goto az
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bR {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bR + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bS {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bS + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6
	goto j
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bQ {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bQ + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = 0
	e0 = m.G1
	e1 = Fn529(m, l3, bO, b+96, a4, b+88, l2, aD, e0+18958, a4)
	a = m.M
	if e1 < a4 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto L
ay:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bP {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bP + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a2
	goto K
aG:
	fa = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if fa == 0 {
		goto aA
	}
	fb = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if fb == 0 {
		goto aB
	}
	bX = S + 4
	if bX != 2 {
		S = bX
		T = T + 16
		goto aF
	}
	goto j
aC:
	if bZ == 0 {
		goto aL
	}
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ff
	b0 = 5950
	fg = m.G25
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	am = Fn404(m, fh, b+100, -2147483647)
	a = m.M
	if am == bb {
		aV = bb
		aW = b0
		goto q
	}
	an = 0
	Fn406(m, am, an, an)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b1 {
		f = an
		g = an
		h = b0
		i = an
		goto a
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b2
	b3 = 5950
	K = 0
	if b2 == K {
		aQ = K
		aR = am
		aS = K
		aT = b3
		aU = K
		goto l
	}
	f = K
	g = K
	h = b3
	i = K
	goto a
M:
	aV = 0
	aW = 5952
	goto q
v:
	f = c
	g = d
	h = 5959
	i = p
	goto a
l:
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	f = aQ
	g = aS
	h = aT
	i = aU
	goto a
aL:
	fi = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[16])))
	fj = *(*int32)(unsafe.Add(a, uint32(z)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if b5 == 0 {
		goto aM
	}
	fk = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, z, b4)
	a = m.M
	L = fk
aN:
	if L == 0 {
		goto M
	}
	b6 = m.Env.PyObject_Size(m, L)
	a = m.M
	if b6 != -1 {
		goto aO
	}
	cb = L
	cc = 0
	cd = 5952
aP:
	bc = 0
	D = cb
	N = bc
	O = cc
	P = bc
	Q = cd
	R = bc
b:
	es = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < es {
		goto N
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = et
	if et != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	bC = N
	bD = O
	bE = P
	bF = R
	bG = Q
aQ:
	if bD != 0 {
		goto aR
	}
	aM = bC
	aN = bE
	aO = bF
	aP = bG
w:
	f = aM
	g = aN
	h = aP
	i = aO
	goto a
aM:
	fl = m.Env.PyObject_GetAttr(m, z, b4)
	a = m.M
	L = fl
	goto aN
x:
	ex = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ex {
		goto O
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ey
	if ey != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
O:
	if ai == 0 {
		f = ah
		g = aj
		h = ak
		i = al
		goto a
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ez {
		f = ah
		g = aj
		h = ak
		i = al
		goto a
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eA
	if eA != 0 {
		f = ah
		g = aj
		h = ak
		i = al
		goto a
	}
	aQ = ah
	aR = ai
	aS = aj
	aT = ak
	aU = al
	goto l
P:
	ah = c
	az = u
	ai = ew
	aj = d
	ak = 5959
	al = p
	goto x
y:
	ew = 0
	goto P
Q:
	f = c
	g = d
	h = 5960
	i = e
	goto a
z:
	ah = bH
	az = bI
	ai = bJ
	aj = bK
	ak = bM
	al = bL
	goto x
aR:
	bH = bC
	bI = bD
	bJ = 0
	bK = bE
	bL = bF
	bM = bG
	goto z
R:
	bH = c
	bI = w
	bJ = 0
	bK = d
	bL = e
	bM = 5960
	goto z
aS:
	if bA <= 1073741823 {
		goto aT
	}
	f = k
	g = l
	h = 5966
	i = n
	goto a
aU:
	ce = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ce {
		goto S
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cf
	if cf != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	if ca != 0 {
		goto aV
	}
	bd = 0
	k = bd
	l = bd
	n = bd
aW:
	gN = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[16])))
	gO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if d8 == 0 {
		goto aX
	}
	gP = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, z, d7)
	a = m.M
	t = gP
aY:
	if t != 0 {
		goto aZ
	}
	f = k
	g = l
	h = 5966
	i = n
	goto a
aO:
	b7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	U = m.Env.PyLong_FromSsize_t(m, b6)
	a = m.M
	if U == 0 {
		goto M
	}
	b9 = 0
	ca = Fn600(m, o, U)
	a = m.M
	if b9 <= ca {
		goto aU
	}
	cb = U
	cc = b9
	cd = 5952
	goto aP
aV:
	fm = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[17])))
	cg = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cg {
		aF = be
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cg + 1
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[17])))
	aF = fo
a0:
	bf = 5958
	ch = Fn630(m, o, aF)
	a = m.M
	if ch == 0 {
		aV = aF
		aW = bf
		goto q
	}
	ci = b + 100
	cj = 0
	j = ch
	c = aF
	A = cj
	p = cj
a1:
	ck = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fp = m.G36
	fq = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[18])))
	if ck != fp {
		goto a2
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bg&1 == 0 {
		goto a3
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cl {
		E = V
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cl + 1
	E = V
U:
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		goto V
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[5])))
	fC = m.G5
	d = m.Env.PyNumber_Power(m, fB, E, fC)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if d == 0 {
		goto a4
	}
	if 1073741823 < aG {
		goto W
	}
	cs = aG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cs
	if cs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
W:
	if A == 0 {
		goto A
	}
	ct = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ct {
		goto A
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cu
	if cu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	cv = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[8])))
	bh = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[19])))
	fE = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, fD, bh, fE)
	a = m.M
	if ao == 0 {
		goto a5
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cw {
		u = ao
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cw + 1
	u = ao
X:
	cz = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[8])))
	bi = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[20])))
	fJ = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, fI, bi, fJ)
	a = m.M
	if ap == 0 {
		goto a6
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cA {
		v = ap
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cA + 1
	v = ap
Y:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fN = m.G36
	fO = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[5])))
	if cD != fN {
		goto a7
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bj&1 == 0 {
		goto a8
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cF {
		X = d
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cF + 1
	X = d
Z:
	fX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fY = m.G43
	if fX == fY {
		goto a9
	}
	ar = v
	cO = -2147483646
	Y = 0
	cP = ci
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	as = Fn404(m, ar, cP, cO)
	a = m.M
	if Y == 0 {
		goto B
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cQ {
		goto B
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cR
	if cR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
B:
	cS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cS {
		goto aa
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cT
	if cT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aa:
	cU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cU {
		goto ab
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cV
	if cV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ab:
	if as == 0 {
		goto y
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f0 = m.G43
	if fZ == f0 {
		goto bb
	}
	c0 = -2147483646
	at = u
	Z = 0
	c1 = ci
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f2
	r = Fn404(m, at, c1, c0)
	a = m.M
	if Z == 0 {
		goto C
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c2 {
		goto C
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c3
	if c3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	c4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c4 {
		goto ac
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c5
	if c5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ac:
	c6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c6 {
		goto ad
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c7
	if c7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ad:
	if r == 0 {
		goto v
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f4 = m.G17
	if f3 != f4 {
		goto bd
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c8 <= 1073741823 {
		goto be
	}
	e = r
D:
	if p == 0 {
		goto E
	}
	dc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dc {
		goto E
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dd
	if dd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	s = m.Env.PyNumber_Negative(m, c)
	a = m.M
	if s == 0 {
		goto Q
	}
	f6 = m.G5
	if s != f6 {
		goto bf
	}
	ab = 0
F:
	dk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dk {
		goto ae
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dl
	if dl != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dm = bq + ab
	dn = 0
	if dn < dm {
		goto bg
	}
	do = dn
bh:
	if ab < 0 {
		goto bi
	}
	av = ab
bj:
	if av < bq {
		goto bk
	}
	gb = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[22])))
	dp = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741824 <= dp {
		w = br
		goto G
	}
	dv = dp
	bt = br
bl:
	*(*int32)(unsafe.Add(a, uint32(bt))) = dv + 1
	w = bt
G:
	gd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd)+87)))
	if ge&1 == 0 {
		goto bm
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dx = int32(uint32(dw) >> 3)
	switch dx {
	case 0:
		aI = dx
		goto af
	case 1:
		goto bn
	default:
	}
	gf = m.Env.PyLong_AsSsize_t(m, c)
	a = m.M
	ac = gf
m:
	if ac != -1 {
		aI = ac
		goto af
	}
bo:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg != 0 {
		goto R
	}
	aI = -1
af:
	gh = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[23])))
	gi = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(gi)+52))
	if dC == 0 {
		goto ag
	}
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	if dD == 0 {
		goto ag
	}
	gj = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, bv, aI)
	a = m.M
	B = gj
bp:
	if B == 0 {
		goto R
	}
	gl = m.G5
	if w != gl {
		goto bq
	}
	gm = m.G5
	if B == gm {
		goto ah
	}
	aJ = 0
H:
	dE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dE {
		goto ai
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dF
	if dF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	dG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dG {
		goto aj
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dH
	if dH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aj:
	if aJ == 0 {
		goto br
	}
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gq = m.G36
	gr = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[17])))
	if dI != gq {
		goto bs
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bw&1 == 0 {
		goto bt
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dJ {
		ax = ad
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dJ + 1
	ax = ad
ak:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d4 {
		goto al
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d5
	if d5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	d6 = Fn630(m, o, ax)
	a = m.M
	if d6 != 0 {
		j = d6
		c = ax
		A = d
		p = e
		goto a1
	}
	aM = ax
	aN = d
	aO = e
	aP = bf
	goto w
d:
	if W != 0 {
		E = W
		goto U
	}
	D = j
	N = c
	O = 0
	P = A
	Q = 5958
	R = p
	goto b
bu:
	co = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if cm != 0 {
		goto bv
	}
	cp = co
bw:
	fz = m.Env.PyLong_FromLong(m, cp+2)
	a = m.M
	W = fz
	goto d
a2:
	fw = m.G35
	if ck != fw {
		goto bx
	}
	hl = *(*float64)(unsafe.Add(a, uint32(j)+8))
	fx = m.Env.PyFloat_FromDouble(m, base.F64_add(hl, float64(2)))
	a = m.M
	W = fx
	goto d
a3:
	cm = bg & 2
	cn = int32(uint32(bg) >> 3)
	if cn == 1 {
		goto bu
	}
	if cn != 2 {
		goto by
	}
	hf = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	hg = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	eS = hf<<30 | hg
	if cm != 0 {
		goto bz
	}
	eT = eS
bA:
	fr = m.Env.PyLong_FromLongLong(m, eT+2)
	a = m.M
	W = fr
	goto d
by:
	fs = m.G36
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+48))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, j, V)
	a = m.M
	W = fv
	goto d
bz:
	eT = 0 - eS
	goto bA
bx:
	fy = m.Env.PyNumber_Add(m, j, V)
	a = m.M
	W = fy
	goto d
bv:
	cp = 0 - co
	goto bw
a4:
	if 1073741823 < aG {
		f = c
		g = A
		h = bf
		i = p
		goto a
	}
	cI = aG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cI
	cJ = 5958
	if cI == 0 {
		aQ = c
		aR = E
		aS = A
		aT = cJ
		aU = p
		goto l
	}
	f = c
	g = A
	h = cJ
	i = p
	goto a
a5:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto bB
	}
	fF = m.G11
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cx, fG)
	a = m.M
	if fH == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	cy = Fn415(m, bh)
	a = m.M
	if cy == 0 {
		goto v
	}
	u = cy
	goto X
a6:
	cB = m.Env.PyErr_Occurred(m)
	a = m.M
	if cB == 0 {
		goto bC
	}
	fK = m.G11
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, cB, fL)
	a = m.M
	if fM == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	cC = Fn415(m, bi)
	a = m.M
	if cC == 0 {
		goto y
	}
	v = cC
	goto Y
n:
	if aq != 0 {
		X = aq
		goto Z
	}
	ew = v
	goto P
a7:
	fU = m.G35
	if cD != fU {
		goto bD
	}
	hm = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fV = m.Env.PyFloat_FromDouble(m, base.F64_mul(hm, float64(10)))
	a = m.M
	aq = fV
	goto n
a8:
	if bj&-8 != 8 {
		goto bE
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if bj&2 != 0 {
		goto bF
	}
	cH = cG
bG:
	fP = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cH)*10)
	a = m.M
	aq = fP
	goto n
bE:
	fQ = m.G36
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+48))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+8))
	fT = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, cE, d)
	a = m.M
	aq = fT
	goto n
bF:
	cH = 0 - cG
	goto bG
bD:
	fW = m.Env.PyNumber_Multiply(m, cE, d)
	a = m.M
	aq = fW
	goto n
a9:
	bk = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cK {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cK + 1
bH:
	cL = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cL {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cL + 1
bI:
	cM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cM {
		goto am
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cN
	if cN != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	ar = bk
	cO = 3
	Y = bl
	cP = b + 96
	goto ba
bb:
	bm = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cW {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cW + 1
bJ:
	cX = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cX {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cX + 1
bK:
	cY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cY {
		goto an
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cZ
	if cZ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
an:
	c0 = 3
	at = bm
	Z = bn
	c1 = b + 96
	goto bc
ao:
	if 1073741823 < bo {
		e = aH
		goto D
	}
	db = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = db
	if db != 0 {
		e = aH
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	e = aH
	goto D
bd:
	da = m.Env.PyObject_Str(m, r)
	a = m.M
	if da != 0 {
		goto bL
	}
	D = r
	N = c
	O = 0
	P = d
	Q = 5959
	R = p
	goto b
be:
	c9 = c8 + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = c9
	bo = c9
	aH = r
	goto ao
bL:
	f5 = *(*int32)(unsafe.Add(a, uint32(r)))
	bo = f5
	aH = da
	goto ao
bf:
	f7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+87)))
	if f8&1 == 0 {
		goto bM
	}
	de = *(*int32)(unsafe.Add(a, uint32(s)+8))
	df = int32(uint32(de) >> 3)
	switch df {
	case 0:
		ab = df
		goto F
	case 1:
		goto bN
	default:
	}
	f9 = m.Env.PyLong_AsSsize_t(m, s)
	a = m.M
	aa = f9
o:
	if aa != -1 {
		ab = aa
		goto F
	}
bO:
	ga = m.Env.PyErr_Occurred(m)
	a = m.M
	if ga == 0 {
		goto bP
	}
	bC = c
	bD = s
	bE = d
	bF = e
	bG = 5960
	goto aQ
bM:
	au = m.Env.PyNumber_Index(m, s)
	a = m.M
	if au == 0 {
		goto bO
	}
	bp = Fn542(m, au)
	a = m.M
	di = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < di {
		aa = bp
		goto o
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dj
	if dj != 0 {
		aa = bp
		goto o
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	aa = bp
	goto o
bN:
	dg = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if de&2 != 0 {
		goto bQ
	}
	dh = dg
bR:
	aa = dh
	goto o
bQ:
	dh = 0 - dg
	goto bR
bP:
	ab = -1
	goto F
bk:
	if av != 0 {
		goto bS
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if dq < 1073741824 {
		dv = dq
		bt = e
		goto bl
	}
	w = e
	goto G
bg:
	do = dm
	goto bh
bi:
	av = do
	goto bj
bS:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dr = int32(uint32(bs)>>2) & 7
	if bs&32 == 0 {
		goto bT
	}
	if bs&64 != 0 {
		goto bU
	}
	ds = 28
bV:
	dt = e + ds
bW:
	du = m.Env.PyUnicode_FromKindAndData(m, dr, dt+dr*av, bq-av)
	a = m.M
	if du == 0 {
		goto Q
	}
	w = du
	goto G
bT:
	gc = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dt = gc
	goto bW
bU:
	ds = 20
	goto bV
bm:
	aw = m.Env.PyNumber_Index(m, c)
	a = m.M
	if aw == 0 {
		goto bo
	}
	bu = Fn542(m, aw)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dA {
		ac = bu
		goto m
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dB
	if dB != 0 {
		ac = bu
		goto m
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ac = bu
	goto m
bn:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dw&2 != 0 {
		goto bX
	}
	dz = dy
bY:
	ac = dz
	goto m
bX:
	dz = 0 - dy
	goto bY
ag:
	gk = Fn729(m, bv, aI)
	a = m.M
	B = gk
	goto bp
ah:
	aJ = 1
	goto H
bq:
	gn = m.G5
	if B == gn {
		aJ = 0
		goto H
	}
	if w == B {
		goto ah
	}
	gp = m.Env.PyUnicode_Equal(m, w, B)
	a = m.M
	aJ = base.B2i32(gp != 0)
	goto H
e:
	if ae != 0 {
		ax = ae
		goto ak
	}
	aM = c
	aN = d
	aO = e
	aP = 5962
	goto w
I:
	dW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dW {
		goto ap
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dX
	if dX != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ap:
	gJ = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[16])))
	gK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(gK)+76))
	if dZ == 0 {
		goto bZ
	}
	gL = m.T0[dZ].(func(*base.Module, int32, int32, int32) int32)(m, z, dY, F)
	a = m.M
	d0 = gL
b0:
	d1 = 0
	if d1 <= d0 {
		goto b1
	}
	bH = c
	bI = F
	bJ = d1
	bK = d
	bL = e
	bM = 5965
	goto z
b2:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dK != 0 {
		goto b3
	}
	dV = dU
b4:
	gI = m.Env.PyLong_FromLong(m, dV+3)
	a = m.M
	ae = gI
	goto e
br:
	dM = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[23])))
	x = Fn765(m, dM+772540, e, gA)
	a = m.M
	if x != 0 {
		goto b5
	}
	aM = c
	aN = d
	aO = e
	aP = 5965
	goto w
bs:
	gx = m.G35
	if dI != gx {
		goto b6
	}
	hn = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gy = m.Env.PyFloat_FromDouble(m, base.F64_add(hn, float64(3)))
	a = m.M
	ae = gy
	goto e
bt:
	dK = bw & 2
	dL = int32(uint32(bw) >> 3)
	if dL == 1 {
		goto b2
	}
	if dL != 2 {
		goto b7
	}
	hh = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	hi = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	eU = hh<<30 | hi
	if dK != 0 {
		goto b8
	}
	eV = eU
b9:
	gs = m.Env.PyLong_FromLongLong(m, eV+3)
	a = m.M
	ae = gs
	goto e
b7:
	gt = m.G36
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+48))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, c, ad)
	a = m.M
	ae = gw
	goto e
b8:
	eV = 0 - eU
	goto b9
b6:
	gz = m.Env.PyNumber_InPlaceAdd(m, c, ad)
	a = m.M
	ae = gz
	goto e
b5:
	dN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gB = m.G17
	if dN == gB {
		goto ca
	}
	dO = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dO + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gC
	gD = m.G10
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_Format(m, gE, dO+24481, b+16)
	a = m.M
cb:
	D = x
	N = c
	O = 0
	P = d
	Q = 5965
	R = e
	goto b
ca:
	dP = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if 1 < dP {
		goto cc
	}
	gG = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[22])))
	dQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dQ {
		F = aK
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dQ + 1
	F = aK
	goto I
cc:
	bx = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bx&32 == 0 {
		goto cd
	}
	if bx&64 != 0 {
		goto ce
	}
	dR = 28
cf:
	dS = x + dR
cg:
	dT = m.Env.PyUnicode_FromKindAndData(m, int32(uint32(bx)>>2)&7, dS, dP+-1)
	a = m.M
	if dT != 0 {
		F = dT
		goto I
	}
	goto cb
cd:
	gH = *(*int32)(unsafe.Add(a, uint32(x)+28))
	dS = gH
	goto cg
ce:
	dR = 20
	goto cf
b3:
	dV = 0 - dU
	goto b4
bZ:
	gM = m.Env.PyObject_SetAttr(m, z, dY, F)
	a = m.M
	d0 = gM
	goto b0
b1:
	d2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d2 {
		goto aq
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d3
	if d3 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aq:
	k = c
	l = d
	n = e
	goto aW
aX:
	gQ = m.Env.PyObject_GetAttr(m, z, d7)
	a = m.M
	t = gQ
	goto aY
aZ:
	d9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gR = m.G36
	gS = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[3])))
	if d9 != gR {
		goto ch
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if by&1 == 0 {
		goto ci
	}
	ea = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ea {
		C = af
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ea + 1
	C = af
ar:
	ef = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(ef)+56))
	if bz == 0 {
		goto as
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if g2 == 0 {
		goto as
	}
	eg = 5966
	eh = m.G5
	ay = m.Env.PySlice_New(m, eh, C, eh)
	a = m.M
	if ay == 0 {
		D = C
		N = k
		O = t
		P = l
		Q = eg
		R = n
		goto b
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	q = m.T0[g3].(func(*base.Module, int32, int32) int32)(m, t, ay)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ei {
		goto at
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ej
	if ej != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
at:
	if q == 0 {
		D = C
		N = k
		O = t
		P = l
		Q = eg
		R = n
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ek {
		goto au
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = el
	if el != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
au:
	em = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < em {
		goto av
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = en
	if en != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
av:
	g4 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g5 = m.G36
	if g4 != g5 {
		goto cj
	}
	eo = *(*int32)(unsafe.Add(a, uint32(q)))
	if eo <= 1073741823 {
		goto ck
	}
	G = k
	y = b
	H = l
	I = q
	J = n
	goto k
f:
	if ag != 0 {
		C = ag
		goto ar
	}
	ah = k
	az = t
	ai = 0
	aj = l
	ak = 5966
	al = n
	goto x
cl:
	ed = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if eb != 0 {
		goto cm
	}
	ee = ed
cn:
	g1 = m.Env.PyLong_FromLong(m, ee+1)
	a = m.M
	ag = g1
	goto f
ch:
	gY = m.G35
	if d9 != gY {
		goto co
	}
	ho = *(*float64)(unsafe.Add(a, uint32(o)+8))
	gZ = m.Env.PyFloat_FromDouble(m, base.F64_add(ho, float64(1)))
	a = m.M
	ag = gZ
	goto f
ci:
	eb = by & 2
	ec = int32(uint32(by) >> 3)
	if ec == 1 {
		goto cl
	}
	if ec != 2 {
		goto cp
	}
	hj = int64(*(*uint32)(unsafe.Add(a, uint32(o)+16)))
	hk = int64(*(*uint32)(unsafe.Add(a, uint32(o)+12)))
	eW = hj<<30 | hk
	if eb != 0 {
		goto cq
	}
	eX = eW
cr:
	gT = m.Env.PyLong_FromLongLong(m, eX+1)
	a = m.M
	ag = gT
	goto f
cp:
	gU = m.G36
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+48))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, o, af)
	a = m.M
	ag = gX
	goto f
cq:
	eX = 0 - eW
	goto cr
co:
	g0 = m.Env.PyNumber_Add(m, o, af)
	a = m.M
	ag = g0
	goto f
cm:
	ee = 0 - ed
	goto cn
as:
	g6 = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = g6
	g7 = m.G1
	g8 = m.G10
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_Format(m, g9, g7+67404, b)
	a = m.M
	D = C
	N = k
	O = t
	P = l
	Q = 5966
	R = n
	goto b
aw:
	if 1073741823 < bB {
		G = k
		y = b
		H = l
		I = aL
		J = n
		goto k
	}
	er = bB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = er
	if er != 0 {
		G = k
		y = b
		H = l
		I = aL
		J = n
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	G = k
	y = b
	H = l
	I = aL
	J = n
	goto k
cj:
	eq = m.Env.PyNumber_Long(m, q)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if eq == 0 {
		goto aS
	}
	bB = bA
	aL = eq
	goto aw
ck:
	ep = eo + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ep
	bB = ep
	aL = q
	goto aw
aT:
	eu = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eu
	ev = 5966
	if eu != 0 {
		f = k
		g = l
		h = ev
		i = n
		goto a
	}
	aQ = k
	aR = q
	aS = l
	aT = ev
	aU = n
	goto l
}
func Fn1098(m *base.Module) int32 {
	a := m.M
	var k, C, l, f, D, n, E, F, b, o, d, G, g, h, p, H int32
	var q, i, r, I, J, s, t, u, K, L, N, O, P, Q, R, v int32
	var S, T, j, w, x, y, c, U, V, z, A, B, W, e int32
	k = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[24])))
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(D)+72))
	if n == 0 {
		goto f
	}
	E = m.T0[n].(func(*base.Module, int32, int32) int32)(m, f, l)
	a = m.M
	b = E
g:
	o = -1
	if b == 0 {
		e = o
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = m.G42
	if d == G {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if g != 0 {
		goto h
	}
	h = d
i:
	if h == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+128))
	H = m.G42
	if p != H {
		h = p
		goto i
	}
d:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[26]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[27]))) = L & -113
	c = b
b:
	U = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[28])))
	if V == 0 {
		goto j
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		e = z
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		e = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return 0
f:
	F = m.Env.PyObject_GetAttr(m, f, l)
	a = m.M
	b = F
	goto g
a:
	return e
c:
	N = m.G13
	if d == N {
		goto k
	}
	O = m.G13
	P = m.Env.PyType_IsSubtype(m, d, O)
	a = m.M
	if P == 0 {
		c = b
		goto b
	}
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+8)))
	if R&32 != 0 {
		c = b
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == 0 {
		c = b
		goto b
	}
	S = m.G5
	if v == S {
		c = b
		goto b
	}
	T = m.G1
	j = 0
	w = m.Env.PyCMethod_New(m, T+626868, b, j, j)
	a = m.M
	if w == j {
		e = o
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	c = w
	goto b
h:
	q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q < 1 {
		goto c
	}
	i = g + 16
	r = q
l:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	J = m.G42
	if I == J {
		goto d
	}
	s = r + -1
	if s == 0 {
		goto c
	}
	i = i + 4
	r = s
	goto l
j:
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[28]))) = c
	e = 0
	goto a
}
func Fn1565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var J, gO, b, c, cX, cY, e, cZ, c0, gP, cd, ce, c1, c2, c3, gQ int32
	var gR, z, c4, c5, c6, c7, c8, c9, da, db, aX, dc, d, K, j, aY int32
	var gS, gT, gU, dd, de, df, i, dg, dh, L, cf, di, dj, aZ, gV, a0 int32
	var aa, cg, k, l, G, dk, gW, dl, dm, dn, do, gX, gY, f, dp, dq int32
	var N, a1, dr, gZ, g0, ds, dt, a2, du, g1, dv, ch, dw, dx, ab, g2 int32
	var g3, g4, g5, ci, dy, dz, g6, g7, g8, a3, dA, cj, dB, ck, dC, dD int32
	var ac, ad, dE, dF, n, dG, dH, g9, cl, O, ae, dI, ha, hb, a4, dJ int32
	var dK, dL, dM, dN, A, r, dO, dP, dQ, dR, hc, a5, dS, dT, dU, a6 int32
	var dV, hd, he, dW, hf, hg, cm, a7, t, u, dX, dY, h, cn, dZ, d0 int32
	var d1, hh, d2, co, o, B, C, p, hi, cp, d3, hj, v, cq, d4, hk int32
	var w, d5, d6, d7, d8, d9, hl, hm, g, ea, eb, cr, ec, ed, ee, hn int32
	var ho, ef, eg, a8, eh, hp, ei, cs, ej, ek, af, hq, hr, hs, ht, ct int32
	var el, em, hu, hv, hw, a9, en, cu, eo, ep, cv, eq, ag, ah, er, es int32
	var q, et, eu, ev, ew, hx, cw, H, ai, ex, hy, hz, ey, ez, eA, eB int32
	var eC, s, x, eD, eE, eF, eG, hA, ba, eH, eI, eJ, hB, cx, hC, aj int32
	var eK, eL, hD, hE, hF, eM, D, hG, eN, hH, eO, hI, hJ, E, cy, eP int32
	var eQ, hK, hL, cz, cA, eR, eS, eT, eU, eV, U, ak, eW, F, eX, eY int32
	var eZ, e0, e1, e2, bb, e3, hM, hN, e4, e5, e6, hO, hP, I, hQ, e7 int32
	var hR, e8, hS, hT, y, e9, fa, fb, fc, cB, hU, hV, al, fd, fe, ff int32
	var hW, hX, cC, cD, fg, fh, fi, fj, am, fk, cE, fl, an, fm, fn, fo int32
	var fp, fq, fr, hY, hZ, fs, ft, fu, fv, fw, fx, fy, fz, h0, fA, fB int32
	var fC, fD, h1, h2, h3, fE, cF, cG, fF, fG, fH, cH, h4, fI, fJ, h5 int32
	var h6, h7, bc, bd, be, bf, bg, bh, bi, bj, bk, fK, fL, fM, fN, h8 int32
	var fO, fP, h9, ia, ib, ao, V, W, X, Y, Z, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, bl, bm, aC, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, fQ, fR, bx, by, bz, bA, bB, bC, bD, bE, bF int32
	var bG, bH, bI, fS, fT, aD, aE, P, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var fU, fV, cI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, fW, fX int32
	var bU, bV, bW, bX, Q, bY, bZ, b0, b1, b2, b3, b4, b5, b6, R, b7 int32
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd int32
	var ge, gf, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var gg, aN, aO, b8, b9, ca, aP, aQ, aR, aS, aT, aU, aV, aW, gh, gi int32
	var gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz int32
	var cb, gA, gB, gC, gD, gE, gF, gG, gH, gI, cc, ic, id, ie, gJ, gK int32
	var gL, gM, gN, S, T int32
	var ig int64
	_, _, _, _, _, _, _, _ = gU, g5, g8, ht, hw, h7, ib, ie
	J = 0
	gO = m.G0
	b = gO - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = J
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == J {
		S = b
		T = J
		goto b
	}
	cX = 1
	if cX < l2 {
		goto aC
	}
	cY = cX
aD:
	e = m.Env.PyTuple_FromArray(m, l1+4, cY+-1)
	a = m.M
	if e != 0 {
		goto aE
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cZ {
		S = b
		T = J
		goto b
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c0
	if c0 == 0 {
		gG = b
		gH = J
		gI = c
		goto J
	}
	S = b
	T = J
b:
	m.G0 = S + 192
	return T
a:
	gJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gJ {
		goto K
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gK
	if gK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	gL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gL {
		goto L
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gM
	if gM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	gN = m.G1
	Fn1375(m, gN+88572, 510, gN+2201)
	a = m.M
	S = b
	T = J
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cc + 88623
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cc + 98896
	ic = m.G10
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, cc+98279, b+128)
	a = m.M
	goto a
J:
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
	S = gG
	T = gH
	goto b
aE:
	gP = m.G1
	ig = *(*int64)(unsafe.Add(a, uint32(gP)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ig
	if l3 == 0 {
		goto N
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cd < 0 {
		goto a
	}
	if cd == 0 {
		goto N
	}
	if l2 == 0 {
		goto aF
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < c1 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = c1 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ce
aF:
	c2 = 1
	if l2 < c2 {
		goto aH
	}
	c3 = c2
aI:
	gQ = m.G1
	gR = Fn1500(m, l3, l1+l2<<2, b+160, c, b+156, c3, cd, gQ+88623, 1)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if gR < 0 {
		goto aJ
	}
	if 0 < l2 {
		d = z
		goto j
	}
	c4 = (1 - l2) & 7
	if c4 == 0 {
		c9 = l2
		goto aK
	}
	c5 = l2
	c6 = c4
aL:
	if z == 0 {
		goto M
	}
	c7 = c5 + 1
	c8 = c6 + -1
	if c8 != 0 {
		c5 = c7
		c6 = c8
		goto aL
	}
	c9 = c7
aK:
	if uint32(l2+6) < 7 {
		d = z
		goto j
	}
	da = c9 + -1
aM:
	if z == 0 {
		goto M
	}
	db = da + 8
	if db != 0 {
		da = db
		goto aM
	}
	d = z
j:
	K = 0
	j = m.Env.PyDict_New(m)
	a = m.M
	if j != 0 {
		goto aN
	}
	dg = 511
	dh = 0
aO:
	L = 0
	cJ = L
	cK = b
	cL = K
	cM = c
	cN = e
	cO = L
	cP = j
	cQ = dg
	cR = dh
	cS = L
	cT = L
	cU = L
	cV = L
	cW = L
O:
	gg = m.G1
	Fn1375(m, gg+88572, cQ, gg+2201)
	a = m.M
	aN = cJ
	aO = cK
	b8 = cL
	b9 = cM
	ca = cN
	aP = cO
	aQ = cP
	aR = cR
	aS = cS
	aT = cT
	aU = cU
	aV = cV
	aW = cW
aP:
	if aQ == 0 {
		goto k
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gh {
		goto k
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gi
	if gi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
k:
	if aS == 0 {
		goto l
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gj {
		goto l
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gk
	if gk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
l:
	if aW == 0 {
		goto m
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gl {
		goto m
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = gm
	if gm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
m:
	if aV == 0 {
		goto n
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gn {
		goto n
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gp
	if gp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
n:
	if aP == 0 {
		goto o
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gq {
		goto o
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gr
	if gr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
o:
	if aU == 0 {
		goto p
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gs {
		goto p
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gt
	if gt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
p:
	if aT == 0 {
		goto q
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gu {
		goto q
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gv
	if gv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
q:
	if aN == 0 {
		goto r
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gw {
		goto r
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gx
	if gx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
r:
	if aR == 0 {
		goto s
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gy {
		goto s
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gz
	if gz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
s:
	cb = *(*int32)(unsafe.Add(a, uint32(aO)+156))
	if cb == 0 {
		goto t
	}
	gA = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gA {
		goto t
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = gB
	if gB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
t:
	gC = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gC {
		goto P
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = gD
	if gD != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
P:
	gE = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < gE {
		S = aO
		T = b8
		goto b
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = gF
	if gF != 0 {
		S = aO
		T = b8
		goto b
	}
	gG = aO
	gH = b8
	gI = b9
	goto J
aC:
	cY = l2
	goto aD
aQ:
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cf {
		dj = cf
		goto aR
	}
	di = cf + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	dj = di
aR:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aZ
	gV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gV < 1 {
		cm = dj
		a7 = aZ
		t = aZ
		u = aZ
		goto Q
	}
	a0 = 0
	aa = a0
	cg = a0
	k = a0
	l = a0
aS:
	G = *(*int32)(unsafe.Add(a, uint32(e+16+cg<<2)))
	dk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dk {
		dl = cg
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dk + 1
	gW = *(*int32)(unsafe.Add(a, uint32(b)+184))
	dl = gW
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dl + 1
	if aa == 0 {
		goto u
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dm {
		goto u
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dn
	if dn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
u:
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < do {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = do + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = G
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	f = m.Env.PyObject_VectorcallMethod(m, gY, b+160, int32(-2147483646), int32(0))
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dp {
		goto R
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dq
	if dq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	N = 514
	a1 = 0
	if f != 0 {
		goto aV
	}
	V = a1
	W = 0
	X = k
	Y = N
	Z = l
c:
	ap = 0
	aq = V
	ar = W
	as = e
	at = X
	au = ap
	av = Y
	aw = ap
	ax = Z
	ay = G
	az = ap
	aA = ap
	aB = ap
e:
	bl = aq
	bm = ar
	aC = as
	bn = at
	bo = au
	bp = av
	bq = aw
	br = ax
	bs = ay
	bt = az
	bu = aA
	bv = 0
	bw = aB
S:
	fQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fQ {
		goto T
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fR
	if fR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
T:
	if bm == 0 {
		aD = bl
		aE = bn
		P = bo
		aF = bp
		aG = bq
		aH = br
		aI = bs
		aJ = bt
		aK = bu
		aL = bv
		aM = bw
		goto v
	}
	bx = bl
	by = bm
	bz = bn
	bA = bo
	bB = bp
	bC = bq
	bD = br
	bE = bs
	bF = bt
	bG = bu
	bH = bv
	bI = bw
aW:
	fS = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fS {
		aD = bx
		aE = bz
		P = bA
		aF = bB
		aG = bC
		aH = bD
		aI = bE
		aJ = bF
		aK = bG
		aL = bH
		aM = bI
		goto v
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fT
	if fT != 0 {
		aD = bx
		aE = bz
		P = bA
		aF = bB
		aG = bC
		aH = bD
		aI = bE
		aJ = bF
		aK = bG
		aL = bH
		aM = bI
		goto v
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	aD = bx
	aE = bz
	P = bA
	aF = bB
	aG = bC
	aH = bD
	aI = bE
	aJ = bF
	aK = bG
	aL = bH
	aM = bI
v:
	if P == 0 {
		goto w
	}
	fU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fU {
		goto w
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fV
	if fV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
w:
	cI = 0
	if aD == cI {
		bU = b
		bV = K
		bW = c
		bX = e
		Q = cI
		bY = aE
		bZ = j
		b0 = aF
		b1 = i
		b2 = aG
		b3 = aH
		b4 = aI
		b5 = aJ
		b6 = aK
		R = aL
		b7 = aM
		goto x
	}
	bJ = aD
	bK = cI
	bL = aE
	bM = aF
	bN = aG
	bO = aH
	bP = aI
	bQ = aJ
	bR = aK
	bS = aL
	bT = aM
aX:
	fW = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fW {
		bU = b
		bV = K
		bW = c
		bX = e
		Q = bK
		bY = bL
		bZ = j
		b0 = bM
		b1 = i
		b2 = bN
		b3 = bO
		b4 = bP
		b5 = bQ
		b6 = bR
		R = bS
		b7 = bT
		goto x
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fX
	if fX != 0 {
		bU = b
		bV = K
		bW = c
		bX = e
		Q = bK
		bY = bL
		bZ = j
		b0 = bM
		b1 = i
		b2 = bN
		b3 = bO
		b4 = bP
		b5 = bQ
		b6 = bR
		R = bS
		b7 = bT
		goto x
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	bU = b
	bV = K
	bW = c
	bX = e
	Q = bK
	bY = bL
	bZ = j
	b0 = bM
	b1 = i
	b2 = bN
	b3 = bO
	b4 = bP
	b5 = bQ
	b6 = bR
	R = bS
	b7 = bT
x:
	if R == 0 {
		goto y
	}
	fY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fY {
		goto y
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fZ
	if fZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	if Q == 0 {
		goto z
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f0 {
		goto z
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f1
	if f1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	f2 = b6
	f3 = bU
	f4 = bV
	f5 = bW
	f6 = bX
	f7 = bY
	f8 = bZ
	f9 = b0
	ga = b7
	gb = b1
	gc = b5
	gd = b2
	ge = b3
	gf = b4
aY:
	cJ = f2
	cK = f3
	cL = f4
	cM = f5
	cN = f6
	cO = f7
	cP = f8
	cQ = f9
	cR = ga
	cS = gb
	cT = gc
	cU = gd
	cV = ge
	cW = gf
	goto O
aN:
	df = 0
	i = m.Env.PyList_New(m, df)
	a = m.M
	if i != 0 {
		goto aQ
	}
	dg = 512
	dh = df
	goto aO
aJ:
	if z == 0 {
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dd {
		goto a
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = de
	if de != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto a
aZ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aY + 88623
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY + 98896
	gS = m.G10
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, aY+98279, b)
	a = m.M
	goto a
N:
	if l2 < 1 {
		goto aZ
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dc {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dc + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aX
	d = aX
	goto j
aH:
	c3 = l2
	goto aI
U:
	fM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fM {
		goto V
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fN
	if fN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	h8 = Fn1525(m)
	a = m.M
	if h8 != 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fL
	fO = m.G1
	if O != 0 {
		goto a2
	}
	fP = 24710
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fO + fP
	h9 = m.G25
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_Format(m, ia, fO+49421, b+112)
	a = m.M
a1:
	ao = 0
	aq = ao
	ar = 0
	as = e
	at = k
	au = O
	av = N
	aw = ao
	ax = l
	ay = G
	az = ao
	aA = ao
	aB = ao
	goto e
W:
	V = a1
	W = 0
	X = A
	Y = fK
	Z = r
	goto c
Q:
	if 1073741823 < cm {
		goto X
	}
	dX = cm + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dX
	if dX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	dY = 0
	h = m.Env.PyList_New(m, dY)
	a = m.M
	if h != 0 {
		goto a4
	}
	cn = 0
	cJ = cn
	cK = b
	cL = K
	cM = c
	cN = e
	cO = a7
	cP = j
	cQ = 518
	cR = dY
	cS = i
	cT = cn
	cU = cn
	cV = t
	cW = u
	goto O
a5:
	hg = *(*int32)(unsafe.Add(a, uint32(e)))
	cm = hg
	a7 = A
	t = r
	u = G
	goto Q
aV:
	dr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gZ = m.G21
	if dr == gZ {
		goto a6
	}
	g0 = m.G20
	if dr != g0 {
		goto a7
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ds != 2 {
		ab = ds
		goto Y
	}
	dt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < du {
		dv = dt
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = du + 1
	g1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dv = g1
a8:
	ch = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(ch)))
	if dw <= 1073741823 {
		ck = ch
		dC = a2
		dD = dw
		goto Z
	}
	ac = ch
	ad = a2
aa:
	dE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dE {
		A = ac
		r = ad
		goto f
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dF
	if dF == 0 {
		dL = f
		dM = ac
		dN = ad
		goto ab
	}
	A = ac
	r = ad
f:
	if l == 0 {
		goto A
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dO {
		goto A
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dP
	if dP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	if k == 0 {
		goto B
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dQ {
		goto B
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dR
	if dR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	hc = m.G5
	if A == hc {
		goto g
	}
	a5 = Fn1554(m, j, A)
	a = m.M
	if a5 != 0 {
		goto a9
	}
	fK = 516
	goto W
ab:
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
	A = dM
	r = dN
	goto f
a7:
	n = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if n == 0 {
		V = a1
		W = f
		X = k
		Y = N
		Z = l
		goto c
	}
	dG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dG {
		goto ac
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dH
	if dH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	g9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(g9)+112))
	O = m.T0[cl].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if O != 0 {
		goto ba
	}
	fL = 0
	goto U
Z:
	*(*int32)(unsafe.Add(a, uint32(ck))) = dD + 1
	ac = ck
	ad = dC
	goto aa
bb:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dA {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = dA + 1
bc:
	cj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741824 <= dB {
		ac = cj
		ad = a3
		goto aa
	}
	ck = cj
	dC = a3
	dD = dB
	goto Z
Y:
	if ab < 3 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	g2 = m.G1
	g3 = m.G25
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, g2+98363, b+80)
	a = m.M
	V = a1
	W = f
	X = k
	Y = N
	Z = l
	goto c
a6:
	dx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dx == 2 {
		goto bb
	}
	ab = dx
	goto Y
bd:
	ci = 0
	if ab < ci {
		V = ci
		W = f
		X = k
		Y = N
		Z = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	dy = m.G1
	if ab == 1 {
		goto be
	}
	dz = 24710
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dy + dz
	g6 = m.G25
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_Format(m, g7, dy+49421, b+96)
	a = m.M
	V = ci
	W = f
	X = k
	Y = N
	Z = l
	goto c
be:
	dz = 98896
	goto bf
ba:
	ae = m.T0[cl].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ae == 0 {
		fL = 1
		goto U
	}
	dI = 0
	ha = m.T0[cl].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	hb = Fn1531(m, ha)
	a = m.M
	if !(dI <= hb) {
		a4 = 0
		bl = ae
		bm = dI
		aC = e
		bn = k
		bo = O
		bp = N
		bq = a4
		br = l
		bs = G
		bt = a4
		bu = a4
		bv = n
		bw = a4
		goto S
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dJ {
		A = ae
		r = O
		goto f
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dK
	if dK != 0 {
		A = ae
		r = O
		goto f
	}
	dL = n
	dM = ae
	dN = O
	goto ab
g:
	dU = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dU <= a6 {
		goto ad
	}
	if a6 <= dU>>1 {
		goto ad
	}
	dV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dV {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dV + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a6 + 1
	hd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(hd+a6<<2))) = r
bh:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+184))
	hf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dW < hf {
		aa = G
		cg = dW
		k = A
		l = r
		goto aS
	}
	goto a5
a9:
	dS = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dS {
		goto g
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dT
	if dT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	goto g
ad:
	he = m.Env.PyList_Append(m, i, r)
	a = m.M
	if he != -1 {
		goto bh
	}
	fK = 517
	goto W
a4:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dZ
	d0 = m.Env.PyDict_Size(m, c)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d1 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d1 + 1
bi:
	hh = m.Env.PyDict_Size(m, c)
	a = m.M
	if d0 == hh {
		goto bj
	}
	d2 = 0
	fA = a7
	fB = d2
	fC = d2
	fD = dZ
bk:
	h1 = m.G1
	h2 = m.G6
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	m.Env.PyErr_SetString(m, h3, h1+42035)
	a = m.M
	fE = 0
	be = fE
	bf = fE
	bg = fA
	bh = 519
	bi = fB
	bj = fC
	bk = fD
C:
	aq = be
	ar = bf
	as = c
	at = bg
	au = 0
	av = bh
	aw = h
	ax = t
	ay = u
	az = bi
	aA = bj
	aB = bk
	goto e
h:
	be = bc
	bf = bd
	bg = o
	bh = cr
	bi = v
	bj = w
	bk = p
	goto C
ae:
	fG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fG {
		goto af
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fH
	if fH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	cH = 0
	h4 = Fn1525(m)
	a = m.M
	if h4 == cH {
		goto bl
	}
	bc = cH
	bd = H
	goto h
D:
	aq = 0
	ar = cF
	as = c
	at = s
	au = ec
	av = cG
	aw = h
	ax = t
	ay = u
	az = v
	aA = w
	aB = x
	goto e
ag:
	cF = 0
	cG = 523
	goto D
bj:
	co = 0
	o = a7
	B = co
	C = co
	p = co
bm:
	hi = m.Env.PyDict_Next(m, c, b+184, b+160, b+188)
	a = m.M
	if hi == 0 {
		goto bn
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+160))
	d3 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < d3 {
		v = cp
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = d3 + 1
	hj = *(*int32)(unsafe.Add(a, uint32(b)+160))
	v = hj
bo:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+188))
	d4 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < d4 {
		w = cq
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = d4 + 1
	hk = *(*int32)(unsafe.Add(a, uint32(b)+188))
	w = hk
bp:
	if B == 0 {
		goto E
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d5 {
		goto E
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d6
	if d6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	if C == 0 {
		goto F
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d7 {
		goto F
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d8
	if d8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	d9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d9 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d9 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = w
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	g = m.Env.PyObject_VectorcallMethod(m, hm, b+160, int32(-2147483646), int32(0))
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ea {
		goto ah
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eb
	if eb != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ah:
	cr = 520
	ec = 0
	if g != 0 {
		goto br
	}
	ed = 0
	et = ed
	eu = ed
bs:
	aq = et
	ar = eu
	as = c
	at = o
	au = ec
	av = cr
	aw = h
	ax = t
	ay = u
	az = v
	aA = w
	aB = p
	goto e
bt:
	fA = s
	fB = v
	fC = w
	fD = x
	goto bk
ai:
	fy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fy {
		goto aj
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fz
	if fz != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aj:
	h0 = m.Env.PyDict_Size(m, c)
	a = m.M
	if d0 == h0 {
		o = s
		B = v
		C = w
		p = x
		goto bm
	}
	goto bt
bn:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e4 {
		goto ak
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e5
	if e5 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	e6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e6 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e6 + 1
bu:
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[31])))
	I = Fn1362(m, hP)
	a = m.M
	if I != 0 {
		goto bv
	}
	fq = 524
bw:
	fr = 0
	fv = fr
	fw = fq
	fx = fr
bx:
	bJ = d
	bK = fv
	bL = o
	bM = fw
	bN = h
	bO = t
	bP = u
	bQ = B
	bR = C
	bS = fx
	bT = p
	goto aX
d:
	if p == 0 {
		goto G
	}
	eD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eD {
		goto G
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eE
	if eE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	if o == 0 {
		goto H
	}
	eF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eF {
		goto H
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eG
	if eG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	hA = m.G5
	if s == hA {
		goto i
	}
	ba = Fn1554(m, j, s)
	a = m.M
	if ba != 0 {
		goto by
	}
	cF = 0
	cG = 522
	goto D
al:
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	s = eB
	x = eC
	goto d
bz:
	ev = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ev {
		goto am
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ew
	if ew != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
am:
	hx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(hx)+112))
	H = m.T0[cw].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if H != 0 {
		goto bA
	}
	fF = 0
	goto ae
br:
	ee = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hn = m.G21
	if ee == hn {
		goto bB
	}
	ho = m.G20
	if ee != ho {
		goto bC
	}
	ef = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ef != 2 {
		af = ef
		goto an
	}
	eg = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eh {
		ei = eg
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eh + 1
	hp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ei = hp
bD:
	cs = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(cs)))
	if ej <= 1073741823 {
		ep = ej
		cv = cs
		eq = a8
		goto ao
	}
	ag = cs
	ah = a8
ap:
	er = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < er {
		s = ag
		x = ah
		goto d
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = es
	if es == 0 {
		eA = g
		eB = ag
		eC = ah
		goto al
	}
	s = ag
	x = ah
	goto d
aq:
	et = g
	eu = 0
	goto bs
bC:
	q = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if q != 0 {
		goto bz
	}
	goto aq
ao:
	*(*int32)(unsafe.Add(a, uint32(cv))) = ep + 1
	ag = cv
	ah = eq
	goto ap
bE:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	en = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < en {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = en + 1
bF:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741824 <= eo {
		ag = cu
		ah = a9
		goto ap
	}
	ep = eo
	cv = cu
	eq = a9
	goto ao
an:
	if af < 3 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	hq = m.G1
	hr = m.G25
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, hq+98363, b+32)
	a = m.M
	goto aq
bB:
	ek = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ek == 2 {
		goto bE
	}
	af = ek
	goto an
bG:
	ct = 0
	if af < ct {
		bc = g
		bd = ct
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = af
	el = m.G1
	if af == 1 {
		goto bH
	}
	em = 24710
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = el + em
	hu = m.G25
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, el+49421, b+48)
	a = m.M
	bc = g
	bd = ct
	goto h
bH:
	em = 98896
	goto bI
bA:
	ai = m.T0[cw].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if ai == 0 {
		fF = 1
		goto ae
	}
	ex = 0
	hy = m.T0[cw].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	hz = Fn1531(m, hy)
	a = m.M
	if !(ex <= hz) {
		bl = ex
		bm = H
		aC = c
		bn = o
		bo = ai
		bp = cr
		bq = h
		br = t
		bs = u
		bt = v
		bu = w
		bv = q
		bw = p
		goto S
	}
	ey = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ey {
		s = ai
		x = H
		goto d
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ez
	if ez != 0 {
		s = ai
		x = H
		goto d
	}
	eA = q
	eB = ai
	eC = H
	goto al
i:
	eJ = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[32])))
	cx = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[31])))
	hC = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, hB, cx, hC)
	a = m.M
	if aj == 0 {
		goto bJ
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eK {
		D = aj
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eK + 1
	D = aj
ar:
	hG = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[33])))
	hH = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(hH)+72))
	if eO == 0 {
		goto bK
	}
	hI = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, D, eN)
	a = m.M
	E = hI
bL:
	cy = 523
	if E == 0 {
		cF = D
		cG = cy
		goto D
	}
	eP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eP {
		goto as
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eQ
	if eQ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
as:
	hK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hL = m.G43
	if hK == hL {
		goto bM
	}
	eV = -2147483646
	U = 0
	ak = E
	eW = b + 164
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = U
	F = Fn1367(m, ak, eW, eV)
	a = m.M
	if U == 0 {
		goto I
	}
	eX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eX {
		goto I
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eY
	if eY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
I:
	eZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eZ {
		goto at
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e0
	if e0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
at:
	e1 = 0
	if F != 0 {
		goto bO
	}
	be = 0
	bf = e1
	bg = s
	bh = cy
	bi = v
	bj = w
	bk = x
	goto C
by:
	eH = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eH {
		goto i
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eI
	if eI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	goto i
bJ:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto bP
	}
	hD = m.G11
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_GivenExceptionMatches(m, eL, hE)
	a = m.M
	if hF == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	eM = Fn1378(m, cx)
	a = m.M
	if eM == 0 {
		goto ag
	}
	D = eM
	goto ar
bK:
	hJ = m.Env.PyObject_GetAttr(m, D, eN)
	a = m.M
	E = hJ
	goto bL
bM:
	cz = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(E)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < eR {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = eR + 1
bQ:
	eS = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < eS {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = eS + 1
bR:
	eT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eT {
		goto au
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eU
	if eU != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
au:
	eV = 3
	U = cA
	ak = cz
	eW = b + 160
	goto bN
bO:
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if e2 <= bb {
		goto av
	}
	if bb <= e2>>1 {
		goto av
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e3 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = e3 + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bb + 1
	hM = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(hM+bb<<2))) = F
	goto ai
av:
	hN = m.Env.PyList_Append(m, h, F)
	a = m.M
	if hN != -1 {
		goto ai
	}
	be = F
	bf = e1
	bg = s
	bh = cy
	bi = v
	bj = w
	bk = x
	goto C
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = an
	fs = m.Env.PyObject_VectorcallMethod(m, hZ, b+160, int32(-2147483645), int32(0))
	a = m.M
	Fn1344(m, d)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ft {
		goto aw
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fu
	if fu != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aw:
	if fs == 0 {
		goto bU
	}
	aN = C
	aO = b
	b8 = fs
	b9 = c
	ca = e
	aP = o
	aQ = j
	aR = p
	aS = i
	aT = B
	aU = h
	aV = t
	aW = u
	goto aP
bv:
	hQ = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[35])))
	hR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(hR)+72))
	if e8 == 0 {
		goto bV
	}
	hS = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, I, e7)
	a = m.M
	y = hS
bW:
	if y != 0 {
		goto bX
	}
	e9 = 0
	bx = d
	by = I
	bz = o
	bA = e9
	bB = 524
	bC = h
	bD = t
	bE = u
	bF = B
	bG = C
	bH = e9
	bI = p
	goto aW
bV:
	hT = m.Env.PyObject_GetAttr(m, I, e7)
	a = m.M
	y = hT
	goto bW
bX:
	fa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fa {
		goto ax
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fb
	if fb != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ax:
	fc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fc {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fc + 1
bY:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cB
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	al = m.Env.PyObject_VectorcallMethod(m, hV, b+160, int32(-2147483647), cB)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fd {
		goto ay
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fe
	if fe != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ay:
	ff = 524
	if al == 0 {
		fv = y
		fw = ff
		fx = cB
		goto bx
	}
	hW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hX = m.G43
	if hW == hX {
		goto bZ
	}
	am = y
	fk = -2147483645
	cE = 0
	fl = b + 160 | 4
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = al
	an = Fn1367(m, am, fl, fk)
	a = m.M
	Fn1344(m, cE)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fm {
		goto az
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fn
	if fn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
az:
	fo = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fo {
		goto aA
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fp
	if fp != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aA:
	if an != 0 {
		goto bT
	}
	fq = ff
	goto bw
bZ:
	cC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fg {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = fg + 1
b1:
	fh = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < fh {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = fh + 1
b2:
	fi = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fi {
		goto aB
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fj
	if fj != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aB:
	am = cC
	fk = 4
	cE = cD
	fl = b + 160
	goto b0
bU:
	f2 = C
	f3 = b
	f4 = K
	f5 = c
	f6 = e
	f7 = o
	f8 = j
	f9 = 524
	ga = p
	gb = i
	gc = B
	gd = h
	ge = t
	gf = u
	goto aY
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fF
	fI = m.G1
	if H != 0 {
		goto b3
	}
	fJ = 24710
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fI + fJ
	h5 = m.G25
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_Format(m, h6, fI+49421, b+64)
	a = m.M
	bc = cH
	bd = H
	goto h
b3:
	fJ = 98896
	goto b4
a2:
	fP = 98896
	goto a3
}
func Fn2846(m *base.Module, l0 int32) int32 {
	a := m.M
	var eM, g, eN, bT, eO, eP, eQ, bU, bV, aA, aB, bW, bX, bY, bZ, b0 int32
	var b1, a0, eR, eS, eT, eU, a1, b2, a2, b3, eV, b4, a3, eW, a4, eX int32
	var b5, a5, b6, b7, a6, b8, b9, ao, ca, eY, cb, eZ, aC, a7, cc, e0 int32
	var cd, ce, cf, cg, e1, ch, a8, a9, l, e2, e3, e4, ci, e5, cj, e6 int32
	var ck, q, e7, cl, e8, cm, e9, cn, fa, co, fb, cp, fc, cq, fd, cr int32
	var fe, ff, ba, fg, fh, fi, fj, bb, fk, fl, cs, fm, fn, ct, fo, aD int32
	var r, cu, fp, cv, aE, cw, cx, ap, cy, cz, aF, fq, cA, aG, cB, cC int32
	var A, aq, bc, cD, bd, cE, fr, be, bf, W, cF, cG, fs, ft, fu, bg int32
	var cH, cI, cJ, cK, n, bh, fv, fw, fx, fy, bi, fz, fA, fB, fC, bj int32
	var fD, fE, fF, fG, bk, fH, fI, fJ, fK, bl, fL, fM, fN, fO, bm, fP int32
	var fQ, fR, fS, bn, fT, fU, fV, fW, bo, fX, fY, fZ, f0, bp, f1, f2 int32
	var f3, f4, f5, f6, s, f7, cL, f8, cM, f9, ga, B, cN, cO, cP, i int32
	var bq, cQ, cR, cS, aH, e, cT, cU, f, cV, cW, gb, d, gc, gd, cX int32
	var cY, br, aI, ge, gf, t, gg, cZ, gh, c0, gi, gj, X, c1, c2, C int32
	var c3, c4, gk, gl, gm, c5, gn, gp, c6, c7, c8, c9, bs, gq, gr, u int32
	var gs, da, gt, db, gu, gv, Y, dc, dd, D, de, df, gw, gx, gy, dg int32
	var gz, gA, dh, di, dj, bt, aJ, gB, gC, v, gD, dk, gE, dl, gF, gG int32
	var Z, dm, dn, E, do, dp, gH, gI, gJ, dq, gK, gL, dr, ds, dt, gM int32
	var gN, F, gO, du, gP, gQ, gR, dv, dw, dx, dy, dz, dA, dB, dC, aa int32
	var dD, dE, gS, gT, gU, bu, dF, dG, dH, ab, ac, ad, ae, af, dI, ar int32
	var as, at, au, G, w, H, I, J, dJ, dK, K, ag, x, ah, ai, aj int32
	var ak, al, dL, dM, bv, bw, bx, by, bz, bA, aK, aL, aM, aN, aO, aP int32
	var dN, dO, L, N, O, P, Q, dP, dQ, dR, dS, dT, dU, aQ, dV, dW int32
	var o, c, b, gV, gW, gX, gY, gZ, av, aw, g0, aR, dX, g1, aS, bB int32
	var ax, bC, bD, bE, g2, g3, g4, g5, g6, dY, dZ, bF, d0, g7, aT, d1 int32
	var p, bG, R, d2, k, d3, d4, bH, d5, d6, d7, d8, d9, ea, g8, g9 int32
	var eb, ec, ed, am, h, an, aU, ee, ef, eg, eh, ei, ej, ha, S, aV int32
	var ek, el, hb, y, em, hc, aW, bI, ay, bJ, bK, bL, hd, en, eo, az int32
	var bM, he, bN, ep, eq, er, T, hf, hg, es, bO, bP, hh, z, aX, bQ int32
	var aY, et, eu, bR, U, ev, ew, ex, ey, ez, hi, hj, eA, hk, eB, eC int32
	var j, hl, hm, eD, V, hn, eE, eF, eG, eH, eI, ho, aZ, hp, eJ, eK int32
	var hq, hr, eL, bS int32
	var hs, ht, hu, hv, hw int64
	_, _, _, _ = eV, gO, g9, hn
	eM = m.G0
	g = eM - 240
	m.G0 = g
	eN = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[37])))
	if bT == 0 {
		goto aa
	}
	if bT != l0 {
		goto ab
	}
	bS = 0
v:
	m.G0 = g + 240
	return bS
aa:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bU {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bU + 1
ac:
	bV = m.G1
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[37]))) = l0
	aA = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[38]))) = aA
	aB = 0
	if aA == aB {
		o = aB
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bW {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bW + 1
ad:
	bX = m.G1
	bY = m.Env.PyImport_AddModuleRef(m, bX+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[39]))) = bY
	if bY == 0 {
		o = aB
		goto b
	}
	bZ = m.G1
	b0 = m.Env.PyImport_AddModuleRef(m, bZ+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[40]))) = b0
	if b0 == 0 {
		o = aB
		goto b
	}
	b1 = 0
	a0 = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[37])))
	eS = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[39])))
	eT = m.Env.PyObject_SetAttrString(m, eR, a0+83040, eS)
	a = m.M
	if eT < b1 {
		o = b1
		goto b
	}
	eU = m.G7
	a1 = *(*int32)(unsafe.Add(a, uint32(eU)))
	if a1&-65536 == 51314688 {
		goto ae
	}
	b2 = 16
	*(*int32)(unsafe.Add(a, uint32(g+b2))) = int32(uint32(a1) >> 24)
	*(*int32)(unsafe.Add(a, uint32(g+20))) = int32(uint32(a1)>>(uint(b2)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(g))) = 64424509443
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a2 + 17477
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a2 + 50801
	b3 = g + 32
	eV = m.Env.PyOS_snprintf(m, b3, int32(200), a2+74492, g)
	a = m.M
	b4 = 1
	a3 = 0
	eW = m.Env.PyErr_WarnEx(m, a3, b3, b4)
	a = m.M
	if eW < a3 {
		c = a3
		b = b4
		goto a
	}
ae:
	a4 = 0
	eX = m.G1
	b5 = m.Env.PyTuple_New(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[41]))) = b5
	if b5 == a4 {
		o = a4
		goto b
	}
	a5 = 0
	b6 = m.G1
	b7 = m.Env.PyBytes_FromStringAndSize(m, b6+98896, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[42]))) = b7
	if b7 == a5 {
		o = a5
		goto b
	}
	a6 = 0
	b8 = m.G1
	b9 = m.Env.PyUnicode_FromStringAndSize(m, b8+98896, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[43]))) = b9
	if b9 == a6 {
		c = a6
		b = 1
		goto a
	}
	ao = 0
	ca = 1
	eY = m.G1
	cb = m.Env.PyUnicode_DecodeUTF8(m, eY+298736, ca, ao)
	a = m.M
	if cb == ao {
		o = ao
		goto b
	}
	eZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[44]))) = cb
	aC = 28
	a7 = ca
af:
	cc = m.G1
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(cc+298608+aC+-24))))
	cd = e0 & 63
	ce = 0
	cf = m.Env.PyUnicode_DecodeUTF8(m, cc+298736+a7, cd, ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = cf
	if cf == ce {
		o = ao
		goto b
	}
	m.Env.PyUnicode_InternInPlace(m, g+32)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if cg == 0 {
		o = ao
		goto b
	}
	e1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e1+796340+aC))) = cg
	ch = aC + 4
	if ch != 140 {
		aC = ch
		a7 = a7 + cd
		goto af
	}
	a8 = 24
ag:
	a9 = 1
	l = 0
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2+796340+a8)))
	e4 = m.Env.PyObject_Hash(m, e3)
	a = m.M
	if e4 == -1 {
		c = l
		b = a9
		goto a
	}
	ci = a8 + 4
	if ci != 140 {
		a8 = ci
		goto ag
	}
	e5 = m.G1
	cj = m.Env.PyFloat_FromDouble(m, float64(30))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[45]))) = cj
	if cj == 0 {
		c = l
		b = a9
		goto a
	}
	e6 = m.G1
	ck = m.Env.PyFloat_FromDouble(m, float64(60))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[46]))) = ck
	if ck == 0 {
		c = l
		b = a9
		goto a
	}
	q = 1
	e7 = m.G1
	cl = m.Env.PyLong_FromLong(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[47]))) = cl
	if cl == 0 {
		c = l
		b = q
		goto a
	}
	e8 = m.G1
	cm = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[48]))) = cm
	if cm == 0 {
		c = l
		b = q
		goto a
	}
	e9 = m.G1
	cn = m.Env.PyLong_FromLong(m, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[49]))) = cn
	if cn == 0 {
		c = l
		b = q
		goto a
	}
	fa = m.G1
	co = m.Env.PyLong_FromLong(m, int32(256))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[50]))) = co
	if co == 0 {
		c = l
		b = q
		goto a
	}
	fb = m.G1
	cp = m.Env.PyLong_FromLong(m, int32(300))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[51]))) = cp
	if cp == 0 {
		c = l
		b = q
		goto a
	}
	fc = m.G1
	cq = m.Env.PyLong_FromLong(m, int32(512))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[52]))) = cq
	if cq == 0 {
		c = l
		b = q
		goto a
	}
	fd = m.G1
	cr = m.Env.PyLong_FromLong(m, int32(262144))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[53]))) = cr
	if cr == 0 {
		c = l
		b = q
		goto a
	}
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[54])))
	if ff == 0 {
		goto ah
	}
	ba = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[37])))
	fh = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[55])))
	fi = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[56])))
	fj = m.Env.PyObject_SetAttr(m, fg, fh, fi)
	a = m.M
	if fj < 0 {
		goto i
	}
ah:
	bb = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bb == 0 {
		goto i
	}
	fk = m.G1
	fl = m.Env.PyDict_GetItemString(m, bb, fk+17477)
	a = m.M
	if fl != 0 {
		goto ai
	}
	cs = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[37])))
	fn = m.Env.PyDict_SetItemString(m, bb, cs+17477, fm)
	a = m.M
	if fn < 0 {
		goto i
	}
ai:
	ct = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[38])))
	aD = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[57])))
	r = m.Env.PyImport_GetModule(m, aD)
	a = m.M
	if r != 0 {
		goto aj
	}
	cu = 0
	fp = m.Env.PyErr_Occurred(m)
	a = m.M
	if fp != 0 {
		goto ak
	}
	cv = cu
al:
	A = cu
	aq = cv
l:
	bc = 1
	cD = 5
	if aq == bc {
		bf = A
		goto am
	}
	if aq == -1 {
		c = bc
		b = cD
		goto a
	}
	bd = m.Env.PyFrozenDict_New(m, int32(0))
	a = m.M
	if A != 0 {
		be = A
		goto w
	}
	if bd == 0 {
		be = A
		goto w
	}
	cE = 0
	fr = m.Env.PyImport_ImportModuleLevelObject(m, aD, fo, bd, cE, cE)
	a = m.M
	be = fr
w:
	Fn2845(m, bd)
	a = m.M
	bf = be
am:
	if bf == 0 {
		c = bc
		b = cD
		goto a
	}
	W = bf
an:
	cF = 0
	cG = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[38])))
	ft = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[57])))
	fu = m.Env.PyDict_SetItem(m, fs, ft, W)
	a = m.M
	if cF <= fu {
		goto ao
	}
	ar = 5
	as = W
	at = cF
	au = 0
j:
	G = ar
	w = as
	H = at
	I = au
	J = 0
f:
	dJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dJ {
		goto x
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dK
	if dK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	K = 0
	if H == K {
		bv = K
		bw = G
		bx = K
		by = I
		bz = J
		bA = K
		goto ap
	}
	ag = G
	x = H
	ah = I
	ai = J
	aj = K
	ak = K
	al = K
g:
	dL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dL {
		goto y
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dM
	if dM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	bv = ak
	bw = ag
	bx = al
	by = ah
	bz = ai
	bA = aj
ap:
	if by == 0 {
		L = bv
		N = bw
		O = bx
		P = bz
		Q = bA
		goto m
	}
	aK = bv
	aL = bw
	aM = bx
	aN = by
	aO = bz
	aP = bA
aq:
	dN = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dN {
		L = aK
		N = aL
		O = aM
		P = aO
		Q = aP
		goto m
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dO
	if dO != 0 {
		L = aK
		N = aL
		O = aM
		P = aO
		Q = aP
		goto m
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	L = aK
	N = aL
	O = aM
	P = aO
	Q = aP
m:
	if P == 0 {
		goto n
	}
	dP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dP {
		goto n
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dQ
	if dQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	if Q == 0 {
		goto o
	}
	dR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dR {
		goto o
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dS
	if dS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	if L == 0 {
		goto p
	}
	dT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dT {
		goto p
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dU
	if dU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	aQ = 1
	if O == 0 {
		c = aQ
		b = N
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dV {
		c = aQ
		b = N
		goto a
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dW
	if dW != 0 {
		c = aQ
		b = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	c = aQ
	b = N
a:
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[37])))
	if gW == 0 {
		goto ar
	}
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[38])))
	if c^1|base.B2i32(gY == 0) != 0 {
		goto d
	}
	gZ = m.G1
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[58])))
	if aw == 0 {
		goto k
	}
	g0 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[59])))
	if aR < 1 {
		goto z
	}
	dX = aR + -1
	g1 = *(*int32)(unsafe.Add(a, uint32(aw+dX<<3)+4))
	if g1 < b {
		goto k
	}
	if aR == 1 {
		goto z
	}
	aS = 0
	bB = dX
as:
	ax = int32(uint32(bB-aS)>>1) + aS
	bC = *(*int32)(unsafe.Add(a, uint32(aw+ax<<3)+4))
	if b < bC {
		bD = aS
		bE = ax
		goto at
	}
	if b <= bC {
		bF = ax
		goto au
	}
	bD = ax + 1
	bE = bB
at:
	if bD < bE {
		aS = bD
		bB = bE
		goto as
	}
	dY = ax
	dZ = bC
av:
	bF = dY + base.B2i32(dZ < b)
au:
	if aR <= bF {
		goto k
	}
	d0 = aw + bF<<3
	g7 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	if g7 != b {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d1 {
		j = aT
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = d1 + 1
	j = aT
c:
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[38])))
	eD = 0
	V = m.Env.PyFrame_New(m, av, j, hm, eD)
	a = m.M
	if V == eD {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = b
	hn = m.Env.PyTraceBack_Here(m, V)
	a = m.M
aw:
	eE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eE {
		goto A
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eF
	if eF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	if V == 0 {
		goto d
	}
	eG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eG {
		goto d
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eH
	if eH != 0 {
		goto d
	}
	eI = V
ax:
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
d:
	ho = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[37])))
	if aZ == 0 {
		goto e
	}
	hp = m.G1
	*(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[37]))) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eJ {
		goto e
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eK
	if eK != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
e:
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[37])))
	if hr != 0 {
		goto ay
	}
	eL = -1
az:
	bS = eL
	goto v
ab:
	eO = m.G1
	eP = m.G6
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	m.Env.PyErr_SetString(m, eQ, eO+93963)
	a = m.M
	bS = -1
	goto v
b:
	c = o
	b = 1
	goto a
i:
	o = 1
	goto b
ao:
	cJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cJ {
		goto B
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cK
	if cK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	n = 1
	bh = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[38])))
	fw = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[60])))
	fx = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[48])))
	fy = m.Env.PyDict_SetItem(m, fv, fw, fx)
	a = m.M
	if 0 <= fy {
		goto aA
	}
	c = n
	b = 8
	goto a
C:
	bg = 5
	cH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cH {
		c = aE
		b = bg
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cI
	if cI != 0 {
		c = aE
		b = bg
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = aE
	b = bg
	goto a
aj:
	aE = 1
	cw = m.Env.PyUnicode_FindChar(m, aD, int32(46), int32(0), int32(2147483647), aE)
	a = m.M
	switch cw + 2 {
	case 0:
		goto C
	case 1:
		W = r
		goto an
	default:
	}
	cx = 0
	ap = m.Env.PyUnicode_Substring(m, aD, cx, cw)
	a = m.M
	if ap == cx {
		goto C
	}
	cy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cy {
		goto D
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cz
	if cz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	aF = m.Env.PyImport_GetModule(m, ap)
	a = m.M
	if aF != 0 {
		aG = 1
		goto aB
	}
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq != 0 {
		goto aC
	}
	cA = 0
aD:
	aG = cA
aB:
	cB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cB {
		A = aF
		aq = aG
		goto l
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cC
	if cC != 0 {
		A = aF
		aq = aG
		goto l
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	A = aF
	aq = aG
	goto l
ak:
	cv = -1
	goto al
aC:
	cA = -1
	goto aD
aA:
	bi = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[38])))
	fA = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[61])))
	fB = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[47])))
	fC = m.Env.PyDict_SetItem(m, fz, fA, fB)
	a = m.M
	if !(0 <= fC) {
		c = n
		b = 11
		goto a
	}
	bj = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[38])))
	fE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[62])))
	fF = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[49])))
	fG = m.Env.PyDict_SetItem(m, fD, fE, fF)
	a = m.M
	if !(0 <= fG) {
		c = n
		b = 16
		goto a
	}
	bk = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[38])))
	fI = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[63])))
	fJ = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[46])))
	fK = m.Env.PyDict_SetItem(m, fH, fI, fJ)
	a = m.M
	if !(0 <= fK) {
		c = n
		b = 20
		goto a
	}
	bl = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[38])))
	fM = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[64])))
	fN = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[45])))
	fO = m.Env.PyDict_SetItem(m, fL, fM, fN)
	a = m.M
	if !(0 <= fO) {
		c = n
		b = 24
		goto a
	}
	bm = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[38])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[65])))
	fR = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[53])))
	fS = m.Env.PyDict_SetItem(m, fP, fQ, fR)
	a = m.M
	if !(0 <= fS) {
		c = n
		b = 28
		goto a
	}
	bn = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[38])))
	fU = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[66])))
	fV = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[50])))
	fW = m.Env.PyDict_SetItem(m, fT, fU, fV)
	a = m.M
	if !(0 <= fW) {
		c = n
		b = 30
		goto a
	}
	bo = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[38])))
	fY = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[67])))
	fZ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[52])))
	f0 = m.Env.PyDict_SetItem(m, fX, fY, fZ)
	a = m.M
	if !(0 <= f0) {
		c = n
		b = 31
		goto a
	}
	bp = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[38])))
	f2 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[68])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[51])))
	f4 = m.Env.PyDict_SetItem(m, f1, f2, f3)
	a = m.M
	if !(0 <= f4) {
		c = n
		b = 34
		goto a
	}
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[57])))
	s = Fn2847(m, f6)
	a = m.M
	if s == 0 {
		c = n
		b = 38
		goto a
	}
	f7 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[69])))
	f8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if cM == 0 {
		goto aE
	}
	f9 = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, s, cL)
	a = m.M
	B = f9
aF:
	if B != 0 {
		goto aG
	}
	cN = 0
	ar = 38
	as = s
	at = cN
	au = cN
	goto j
aE:
	ga = m.Env.PyObject_GetAttr(m, s, cL)
	a = m.M
	B = ga
	goto aF
aG:
	cO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cO {
		goto E
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cP
	if cP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = B
	i = m.Env.PyTuple_FromArray(m, g+32, int32(1))
	a = m.M
	if i != 0 {
		goto aH
	}
	bq = 0
	ab = 38
	ac = B
	ad = bq
	ae = bq
	af = bq
h:
	dI = 0
	ag = ab
	x = ac
	ah = ad
	ai = ae
	aj = af
	ak = dI
	al = dI
	goto g
aH:
	cQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cQ {
		goto F
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cR
	if cR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	cS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cS {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cS + 1
aI:
	aH = 38
	e = Fn2848(m, i)
	a = m.M
	if e == 0 {
		ar = aH
		as = i
		at = i
		au = 0
		goto j
	}
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto G
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cU
	if cU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	f = Fn2849(m, e)
	a = m.M
	if f == 0 {
		ar = aH
		as = i
		at = 0
		au = e
		goto j
	}
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[70])))
	gb = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[71])))
	d = Fn2850(m, f, e, cW, cW, gb)
	a = m.M
	if d == 0 {
		ar = aH
		as = i
		at = f
		au = e
		goto j
	}
	if e == i {
		goto aJ
	}
	gc = m.G1
	gd = m.Env.PyDict_SetItemString(m, d, gc+83216, i)
	a = m.M
	if gd < 0 {
		G = aH
		w = i
		H = f
		I = e
		J = d
		goto f
	}
aJ:
	cX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cX {
		goto H
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cY
	if cY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	br = 39
	aI = 0
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[57])))
	t = Fn2847(m, gf)
	a = m.M
	if t == aI {
		ab = br
		ac = f
		ad = e
		ae = d
		af = aI
		goto h
	}
	gg = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[72])))
	gh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(gh)+72))
	if c0 == 0 {
		goto aK
	}
	gi = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, t, cZ)
	a = m.M
	X = gi
aL:
	if X != 0 {
		goto aM
	}
	ag = br
	x = f
	ah = e
	ai = d
	aj = aI
	ak = t
	al = 0
	goto g
aK:
	gj = m.Env.PyObject_GetAttr(m, t, cZ)
	a = m.M
	X = gj
	goto aL
aM:
	c1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c1 {
		goto I
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c2
	if c2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 0
	C = Fn2851(m, X, g+36, -2147483648)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c3 {
		goto J
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = c4
	if c4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
J:
	if C == 0 {
		ab = br
		ac = f
		ad = e
		ae = d
		af = aI
		goto h
	}
	gk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gl = m.G9
	gm = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[73])))
	if gk != gl {
		goto aN
	}
	gn = m.Env.PyDict_SetItem(m, d, c5, C)
	a = m.M
	c6 = gn
aO:
	if 0 <= c6 {
		goto aP
	}
	G = 39
	w = C
	H = f
	I = e
	J = d
	goto f
aN:
	gp = m.Env.PyObject_SetItem(m, d, c5, C)
	a = m.M
	c6 = gp
	goto aO
aP:
	c7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c7 {
		goto K
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c8
	if c8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	c9 = 40
	bs = 0
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[57])))
	u = Fn2847(m, gr)
	a = m.M
	if u == bs {
		goto L
	}
	gs = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[72])))
	gt = *(*int32)(unsafe.Add(a, uint32(u)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	if db == 0 {
		goto aQ
	}
	gu = m.T0[db].(func(*base.Module, int32, int32) int32)(m, u, da)
	a = m.M
	Y = gu
aR:
	if Y != 0 {
		goto aS
	}
	ag = c9
	x = f
	ah = e
	ai = d
	aj = u
	ak = bs
	al = 0
	goto g
L:
	dH = 0
	ag = c9
	x = f
	ah = e
	ai = d
	aj = dH
	ak = bs
	al = dH
	goto g
aQ:
	gv = m.Env.PyObject_GetAttr(m, u, da)
	a = m.M
	Y = gv
	goto aR
aS:
	dc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dc {
		goto M
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dd
	if dd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 0
	D = Fn2851(m, Y, g+36, -2147483648)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < de {
		goto N
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = df
	if df != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
N:
	if D == 0 {
		goto L
	}
	gw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gx = m.G9
	gy = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[74])))
	if gw != gx {
		goto aT
	}
	gz = m.Env.PyDict_SetItem(m, d, dg, D)
	a = m.M
	dh = gz
aU:
	if 0 <= dh {
		goto aV
	}
	G = 40
	w = D
	H = f
	I = e
	J = d
	goto f
aT:
	gA = m.Env.PyObject_SetItem(m, d, dg, D)
	a = m.M
	dh = gA
	goto aU
aV:
	di = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < di {
		goto O
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dj
	if dj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	bt = 41
	aJ = 0
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[57])))
	v = Fn2847(m, gC)
	a = m.M
	if v == aJ {
		ab = bt
		ac = f
		ad = e
		ae = d
		af = aJ
		goto h
	}
	gD = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[72])))
	gE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if dl == 0 {
		goto aW
	}
	gF = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, v, dk)
	a = m.M
	Z = gF
aX:
	if Z != 0 {
		goto aY
	}
	ag = bt
	x = f
	ah = e
	ai = d
	aj = aJ
	ak = 0
	al = v
	goto g
aW:
	gG = m.Env.PyObject_GetAttr(m, v, dk)
	a = m.M
	Z = gG
	goto aX
aY:
	dm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dm {
		goto P
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dn
	if dn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = 0
	E = Fn2851(m, Z, g+36, -2147483648)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < do {
		goto Q
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dp
	if dp != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Q:
	if E == 0 {
		ab = bt
		ac = f
		ad = e
		ae = d
		af = aJ
		goto h
	}
	gH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gI = m.G9
	gJ = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[75])))
	if gH != gI {
		goto aZ
	}
	gK = m.Env.PyDict_SetItem(m, d, dq, E)
	a = m.M
	dr = gK
a0:
	if 0 <= dr {
		goto a1
	}
	G = 41
	w = E
	H = f
	I = e
	J = d
	goto f
aZ:
	gL = m.Env.PyObject_SetItem(m, d, dq, E)
	a = m.M
	dr = gL
	goto a0
a1:
	ds = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ds {
		goto R
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dt
	if dt != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[70])))
	F = Fn2852(m, f, gN, e, d)
	a = m.M
	if F == 0 {
		ab = 38
		ac = f
		ad = e
		ae = d
		af = 0
		goto h
	}
	gO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	du = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[38])))
	gQ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[70])))
	gR = m.Env.PyDict_SetItem(m, gP, gQ, F)
	a = m.M
	if !(0 <= gR) {
		G = 38
		w = F
		H = f
		I = e
		J = d
		goto f
	}
	dv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dv {
		goto S
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dw
	if dw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	dx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dx {
		goto T
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dy
	if dy != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dz {
		goto U
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dA
	if dA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dB {
		goto V
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dC
	if dC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		goto i
	}
	dD = 0
	dE = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[38])))
	gT = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[76])))
	gU = m.Env.PyDict_SetItem(m, gS, gT, aa)
	a = m.M
	if !(dD <= gU) {
		bu = 0
		aK = bu
		aL = 1
		aM = dD
		aN = aa
		aO = bu
		aP = bu
		goto aq
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dF {
		goto e
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dG
	if dG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto e
k:
	p = *(*int32)(unsafe.Add(a, uint32(av)+88))
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(av)+88)) = bG
	if p == bG {
		goto a2
	}
	R = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d2 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = d2 + 1
a3:
	k = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if k == 0 {
		goto W
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d3 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = d3 + 1
W:
	d4 = m.G1
	bH = m.Env.PyCode_NewEmpty(m, d4+1033, d4+17472, b)
	a = m.M
	if bH != 0 {
		goto a4
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d5 {
		goto X
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d6
	if d6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	d7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d7 {
		goto Y
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d8
	if d8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	if k == 0 {
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d9 {
		goto d
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ea
	if ea == 0 {
		eI = k
		goto ax
	}
	goto d
z:
	g6 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dY = 0
	dZ = g6
	goto av
ar:
	g2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g2 != 0 {
		goto e
	}
	g3 = m.G1
	g4 = m.G3
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	m.Env.PyErr_SetString(m, g5, g3+17472)
	a = m.M
	goto e
q:
	aU = *(*int32)(unsafe.Add(a, uint32(av)+88))
	*(*int32)(unsafe.Add(a, uint32(av)+88)) = p
	if aU == 0 {
		goto r
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ee {
		goto r
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ef
	if ef != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
r:
	if an == 0 {
		goto s
	}
	eg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eg {
		goto s
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eh
	if eh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
s:
	if am == 0 {
		goto t
	}
	ei = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ei {
		goto t
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ej
	if ej != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	ha = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[58])))
	if S != 0 {
		goto a5
	}
	aV = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if aV == 0 {
		j = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(aV))) = h
	ek = m.G1
	*(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[58]))) = aV
	*(*int64)(unsafe.Add(a, uint32(ek)+uint32(_consts[59]))) = 274877906945
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < el {
		j = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = el + 1
	j = h
	goto c
a2:
	eb = 0
	ec = m.G1
	ed = m.Env.PyCode_NewEmpty(m, ec+1033, ec+17472, b)
	a = m.M
	if ed == eb {
		goto d
	}
	am = eb
	h = ed
	an = bG
	goto q
a4:
	g8 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if g8 == k {
		am = k
		h = bH
		an = R
		goto q
	}
	g9 = m.Env.PyException_SetTraceback(m, p, k)
	a = m.M
	am = k
	h = bH
	an = R
	goto q
a5:
	hb = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[59])))
	if y < 1 {
		goto Z
	}
	em = y + -1
	hc = *(*int32)(unsafe.Add(a, uint32(S+em<<3)+4))
	if hc < b {
		T = y
		goto u
	}
	if y == 1 {
		goto Z
	}
	aW = 0
	bI = em
a6:
	ay = int32(uint32(bI-aW)>>1) + aW
	bJ = *(*int32)(unsafe.Add(a, uint32(S+ay<<3)+4))
	if b < bJ {
		bK = aW
		bL = ay
		goto a7
	}
	if b <= bJ {
		az = ay
		goto a8
	}
	bK = ay + 1
	bL = bI
a7:
	if bK < bL {
		aW = bK
		bI = bL
		goto a6
	}
	en = ay
	eo = bJ
a9:
	az = en + base.B2i32(eo < b)
a8:
	if y <= az {
		T = az
		goto u
	}
	bM = S + az<<3
	he = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if he != b {
		T = az
		goto u
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = h
	ep = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ep {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ep + 1
ba:
	eq = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eq {
		j = h
		goto c
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = er
	if er != 0 {
		j = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	j = h
	goto c
u:
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[77])))
	if y != hg {
		z = y
		aX = S
		goto bb
	}
	es = y + 64
	bO = m.Env.PyMem_Realloc(m, S, es<<3)
	a = m.M
	if bO == 0 {
		j = h
		goto c
	}
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[77]))) = es
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[58]))) = bO
	hh = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[59])))
	z = hh
	aX = bO
bb:
	if z <= T {
		eA = z
		goto bc
	}
	bQ = (z - T) & 3
	if bQ == 0 {
		bR = z
		goto bd
	}
	aY = z<<3 + aX + -8
	et = bQ
be:
	hs = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(aY+8))) = hs
	eu = et + -1
	if eu != 0 {
		aY = aY + -8
		et = eu
		goto be
	}
	bR = z - bQ
bd:
	if 4294967292 < uint32(T-z) {
		goto bf
	}
	U = bR<<3 + aX + -32
	ev = bR
bg:
	ew = U + 24
	ht = *(*int64)(unsafe.Add(a, uint32(ew)))
	*(*int64)(unsafe.Add(a, uint32(U+32))) = ht
	ex = U + 16
	hu = *(*int64)(unsafe.Add(a, uint32(ex)))
	ey = U + 8
	hv = *(*int64)(unsafe.Add(a, uint32(ey)))
	*(*int64)(unsafe.Add(a, uint32(ex))) = hv
	*(*int64)(unsafe.Add(a, uint32(ew))) = hu
	hw = *(*int64)(unsafe.Add(a, uint32(U)))
	*(*int64)(unsafe.Add(a, uint32(ey))) = hw
	ez = ev + -4
	if T < ez {
		U = U + -32
		ev = ez
		goto bg
	}
bf:
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[59])))
	eA = hj
bc:
	hk = m.G1
	*(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[59]))) = eA + 1
	eB = aX + T<<3
	*(*int32)(unsafe.Add(a, uint32(eB))) = h
	*(*int32)(unsafe.Add(a, uint32(eB)+4)) = b
	eC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eC {
		j = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eC + 1
	j = h
	goto c
Z:
	hd = *(*int32)(unsafe.Add(a, uint32(S)+4))
	en = 0
	eo = hd
	goto a9
ay:
	eL = 0
	goto az
}
func Fn4022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bV, e2, b, aX, aq, bW, aY, bX, aZ, bY, a0, bZ, a1, b0, a2, b1 int32
	var e3, e4, a3, b2, a4, b3, a5, b4, a6, b5, a7, b6, ar, e5, e6, e7 int32
	var e8, e9, b7, a8, b8, a9, fa, b9, ca, ba, Q, R, fb, fc, fd, fe int32
	var cb, z, bb, w, d, F, cc, cd, ff, fg, x, ce, cf, cg, ch, ci int32
	var fh, fi, fj, fk, as, cj, ck, cl, cm, cn, co, cp, e, bc, y, fl int32
	var bd, J, fm, cq, be, cr, bf, cs, fn, h, K, i, ct, cu, bg, fo int32
	var cv, U, fp, V, cw, cx, fq, fr, A, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, c, fs, ft, fu, fv, fw, cJ, cK, at, W, fx, f int32
	var fy, L, fz, s, fA, fB, fC, X, bh, bi, cL, cM, bj, bk, cN, bl int32
	var fD, bm, cO, fE, cP, bn, cQ, bo, bp, cR, cS, bq, cT, fF, k, au int32
	var fG, fH, fI, fJ, av, cU, N, cV, cW, cX, fK, cY, fL, fM, g, fN int32
	var O, fO, t, fP, fQ, fR, Y, br, bs, cZ, c0, bt, bu, c1, bv, fS int32
	var bw, c2, fT, c3, bx, c4, by, bz, c5, c6, bA, c7, fU, l, aw, fV int32
	var fW, c8, c9, da, S, ax, ay, fX, fY, az, db, dc, dd, de, aA, Z int32
	var aB, aC, aD, df, dg, fZ, f0, f1, dh, j, di, dj, f2, f3, aE, dk int32
	var dl, dm, dn, f4, do, f5, bB, dp, dq, bC, dr, ds, dt, bD, du, dv int32
	var dw, dx, aF, dy, dz, dA, dB, aa, f6, dC, f7, dD, f8, f9, aG, dE int32
	var dF, ga, gb, gc, gd, ge, gf, bE, ab, ac, ad, ae, af, bF, ag, ah int32
	var dG, aH, dH, dI, dJ, dK, ai, dL, dM, dN, dO, bG, dP, dQ, n, gg int32
	var gh, dR, gi, gj, gk, aI, bH, dS, dT, dU, dV, dW, aj, dX, bI, bJ int32
	var bK, gl, gm, bL, dY, gn, gp, bM, dZ, gq, gr, bN, P, d0, d1, d2 int32
	var d3, gs, gt, gu, d4, ak, d5, d6, d7, d8, T, gv, gw, d9, ea, bO int32
	var eb, ec, gx, gy, gz, gA, bP, al, bQ, ed, ee, gB, ef, eg, eh, bR int32
	var am, bS, ei, ej, ek, el, gC, em, en, gD, bT, an, bU, eo, ep, u int32
	var eq, er, es, et, eu, aJ, o, p, q, r, aK, ev, ew, G, H, v int32
	var I, aL, ex, ey, ez, eA, eB, B, C, D, eC, eD, eE, eF, E, aM int32
	var eG, eH, aN, eI, eJ, aO, eK, eL, aP, eM, eN, aQ, eO, eP, ao, aR int32
	var gE, gF, gG, aS, eQ, eR, aT, eS, eT, aU, eU, eV, aV, eW, eX, aW int32
	var eY, eZ, e0, ap int32
	var e1, gH, gI, gJ int64
	_, _, _, _ = e7, fw, fY, gG
	bV = 0
	e2 = m.G0
	b = e2 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bV
	e1 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e1
	aX = m.G1
	gH = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gJ
	if l3 == bV {
		goto V
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto l
	}
	if aq == 0 {
		goto V
	}
	bW = l1 + l2<<2
	switch l2 {
	case 0:
		goto ay
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto az
	default:
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar + 46420
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar + 24710
	e5 = m.G10
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, ar+98279, b+16)
	a = m.M
m:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aT == 0 {
		goto s
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eS {
		goto s
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eT
	if eT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
s:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aU == 0 {
		goto t
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eU {
		goto t
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eV
	if eV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
t:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aV == 0 {
		goto u
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eW {
		goto u
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eX
	if eX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
u:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aW == 0 {
		goto v
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eY {
		goto v
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eZ
	if eZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
v:
	e0 = m.G1
	Fn3792(m, e0+46374, 565, e0+969)
	a = m.M
	ap = 0
n:
	m.G0 = b + 176
	return ap
l:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aS == 0 {
		goto m
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eQ {
		goto m
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eR
	if eR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto m
g:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR + 46420
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR + 24710
	gE = m.G10
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = m.Env.PyErr_Format(m, gF, aR+98279, b+48)
	a = m.M
	goto l
aB:
	ao = R + 2
	goto g
aC:
	ao = R + 3
	goto g
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	d = *(*int32)(unsafe.Add(a, uint32(b)+116))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = F
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
aD:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	x = m.Env.PyObject_VectorcallMethod(m, fg, b+80, int32(-2147483647), cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = x
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		goto aa
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cg
	ch = 566
	if x != 0 {
		goto aE
	}
	ci = 0
	o = ci
	p = ci
	q = cg
	r = ch
d:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aK == 0 {
		G = o
		H = p
		v = q
		I = r
		goto e
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ev {
		G = o
		H = p
		v = q
		I = r
		goto e
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ew
	if ew != 0 {
		G = o
		H = p
		v = q
		I = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	G = o
	H = p
	v = q
	I = r
e:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aL == 0 {
		goto w
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ex {
		goto w
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ey
	if ey != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
w:
	if v == 0 {
		goto x
	}
	ez = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ez {
		goto x
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eA
	if eA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	eB = m.G1
	Fn3792(m, eB+46374, I, eB+969)
	a = m.M
	B = 0
	C = G
	D = H
h:
	if C == 0 {
		goto y
	}
	eC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eC {
		goto y
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eD
	if eD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	if D == 0 {
		E = B
		goto i
	}
	eE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eE {
		E = B
		goto i
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eF
	if eF != 0 {
		E = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	E = B
i:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aM == 0 {
		goto z
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eG {
		goto z
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eH
	if eH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
z:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aN == 0 {
		goto A
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eI {
		goto A
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eJ
	if eJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
A:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aO == 0 {
		goto B
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eK {
		goto B
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eL
	if eL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
B:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aP == 0 {
		goto C
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eM {
		goto C
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eN
	if eN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aQ == 0 {
		ap = E
		goto n
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eO {
		ap = E
		goto n
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eP
	if eP != 0 {
		ap = E
		goto n
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	ap = E
	goto n
ab:
	b7 = (1 - l2) & 3
	if b7 == 0 {
		ba = l2
		goto aF
	}
	a8 = b + 112 + l2<<2
	b8 = b7
	a9 = l2
aG:
	fa = *(*int32)(unsafe.Add(a, uint32(a8)))
	if fa == 0 {
		ao = a9
		goto g
	}
	b9 = a9 + 1
	ca = b8 + -1
	if ca != 0 {
		a8 = a8 + 4
		b8 = ca
		a9 = b9
		goto aG
	}
	ba = b9
aF:
	if uint32(l2+-2) < 3 {
		goto o
	}
	Q = b + 112 + ba<<2
	R = ba
aH:
	fb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if fb == 0 {
		ao = R
		goto g
	}
	fc = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if fc != 0 {
		goto aI
	}
	ao = R + 1
	goto g
ay:
	e8 = m.G1
	e9 = Fn3958(m, l3, bW, b+80, b+112, l2, aq, e8+46420)
	a = m.M
	if e9 < 0 {
		goto l
	}
	goto ab
V:
	if l2 != 5 {
		goto aA
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b2 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b2 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < b3 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = b3 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < b4 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = b4 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < b5 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = b5 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b6 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = b6 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a7
	goto o
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b1 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = b1 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
	e3 = m.G1
	e4 = Fn3958(m, l3, bW, b+80, b+112, l2, aq, e3+46420)
	a = m.M
	if e4 < 0 {
		goto l
	}
	if 4 < uint32(l2) {
		goto o
	}
	goto ab
X:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b0 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	goto W
Y:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bZ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bZ + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	goto X
Z:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bY {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bY + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aZ
	goto Y
az:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bX {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bX + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	goto Z
aI:
	fd = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if fd == 0 {
		goto aB
	}
	fe = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if fe == 0 {
		goto aC
	}
	cb = R + 4
	if cb != 5 {
		Q = Q + 16
		R = cb
		goto aH
	}
	goto o
aE:
	fh = m.G31
	if x == fh {
		goto ac
	}
	fi = m.G30
	if x == fi {
		goto ac
	}
	fj = m.G5
	if x != fj {
		goto aT
	}
ac:
	fk = m.G31
	ck = base.B2i32(x == fk)
aU:
	cl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cl {
		goto ad
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cm
	if cm != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	if ck == 0 {
		goto aV
	}
	cn = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < co {
		E = cn
		goto i
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = co + 1
	E = cp
	goto i
aT:
	as = 0
	cj = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if cj < as {
		o = as
		p = as
		q = as
		r = ch
		goto d
	}
	ck = cj
	goto aU
aV:
	e = Fn4023(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
	if e == 0 {
		bc = 0
		G = bc
		H = bc
		v = bc
		I = 569
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(y)+92))
	bd = fl
aW:
	J = *(*int32)(unsafe.Add(a, uint32(bd)))
	if J == 0 {
		goto aX
	}
	fm = m.G5
	if J != fm {
		goto aY
	}
aX:
	cq = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if cq != 0 {
		bd = cq
		goto aW
	}
	be = 0
	h = be
	K = be
	i = be
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = w
	ct = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ct {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ct + 1
a0:
	cu = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cu)+56))
	if bg == 0 {
		goto ae
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if fo == 0 {
		goto ae
	}
	cv = m.G5
	U = m.Env.PySlice_New(m, e, cv, cv)
	a = m.M
	if U == 0 {
		goto D
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	V = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, bb, U)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cw {
		goto af
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cx
	if cx != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
af:
	if V == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	A = m.Env.PyObject_VectorcallMethod(m, fr, b+80, int32(-2147483646), int32(0))
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cy {
		goto ag
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cz
	if cz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cA {
		goto ah
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cB
	if cB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cC
	if A == cC {
		goto a1
	}
	if h == 0 {
		goto E
	}
	cD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cD {
		goto E
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	if cE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	if K == 0 {
		goto F
	}
	cF = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cF {
		goto F
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cG
	if cG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	if i == 0 {
		goto G
	}
	cH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cH {
		goto G
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cI
	if cI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	c = Fn4024(m, e, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	if c != 0 {
		goto a2
	}
	G = e
	H = A
	v = 0
	I = 580
	goto e
aY:
	cr = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cr {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cr + 1
a3:
	bf = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cs {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cs + 1
a4:
	fn = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	h = bf
	K = J
	i = fn
	goto aZ
a2:
	dN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dN {
		goto ai
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dO
	if dO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bG
	dP = 582
	dQ = m.Env.PyObject_Size(m, bb)
	a = m.M
	if dQ != -1 {
		goto a5
	}
	G = c
	H = A
	v = bG
	I = dP
	goto e
p:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = at
	W = *(*int32)(unsafe.Add(a, uint32(y)+88))
	if W == at {
		f = at
		goto a6
	}
	fx = *(*int32)(unsafe.Add(a, uint32(W)+4))
	f = fx
a6:
	fy = m.G77
	L = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = m.G76
	if f == L {
		N = W
		goto H
	}
	s = *(*int32)(unsafe.Add(a, uint32(fz)))
	if f == s {
		N = W
		goto H
	}
	fA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+84))
	if -1 < fB {
		goto aj
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if fC&64 == 0 {
		goto aj
	}
	if L == 0 {
		goto a7
	}
	X = 1
	if f == L {
		k = X
		goto a
	}
	if f == s {
		k = X
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bh != 0 {
		goto a8
	}
	bi = f
a9:
	if bi == 0 {
		goto ba
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bi)+128))
	if cL != L {
		bi = cL
		goto a9
	}
	k = X
a:
	au = k
I:
	av = W
	cU = au
bb:
	if cU == 0 {
		goto bc
	}
	N = av
H:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = cV
	if N == cV {
		goto J
	}
	cW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cW {
		goto J
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cX
	if cX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
J:
	fK = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < cY {
		goto ak
	}
	fL = m.G5
	*(*int32)(unsafe.Add(a, uint32(fL))) = cY + 1
ak:
	dx = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = K
	if aF == 0 {
		goto K
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dy {
		goto K
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dz
	if dz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
K:
	if h == 0 {
		goto L
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dA {
		goto L
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dB
	if dB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	aa = 0
	f6 = m.G5
	if i == aa {
		B = f6
		C = e
		D = aa
		goto h
	}
	dC = *(*int32)(unsafe.Add(a, uint32(i)))
	f7 = m.G5
	if 1073741823 < dC {
		B = f7
		C = e
		D = aa
		goto h
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dD
	f8 = m.G5
	if dD != 0 {
		B = f8
		C = e
		D = aa
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f9 = m.G5
	B = f9
	C = e
	D = aa
	goto h
D:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cJ {
		goto p
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cK
	if cK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto p
ae:
	fs = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fs
	ft = m.G1
	fu = m.G10
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, ft+67404, b)
	a = m.M
	goto D
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto p
al:
	dG = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = K
	if aH == 0 {
		goto M
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dH {
		goto M
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dI
	if dI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
M:
	if h == 0 {
		goto N
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dJ {
		goto N
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dK
	if dK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	ai = 0
	if i == ai {
		o = e
		p = ai
		q = ag
		r = ah
		goto d
	}
	dL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dL {
		o = e
		p = ai
		q = ag
		r = ah
		goto d
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dM
	if dM != 0 {
		o = e
		p = ai
		q = ag
		r = ah
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	o = e
	p = ai
	q = ag
	r = ah
	goto d
j:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = bF
	*(*int32)(unsafe.Add(a, uint32(ae))) = bF
	*(*int32)(unsafe.Add(a, uint32(ab))) = bF
	ag = ac
	ah = af
	goto al
bd:
	aG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	Fn3987(m, aG, b+148, b+144, b+140)
	a = m.M
	Fn3793(m, aG, b+160, b+156, b+152)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dE {
		goto am
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dF
	if dF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
am:
	ga = *(*int32)(unsafe.Add(a, uint32(b)+148))
	gb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn3794(m, aG, ga, gb, gc)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gf = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn3838(m, aG, gd, ge, gf)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bE
	ab = b + 140
	ac = j
	ad = b + 144
	ae = b + 148
	af = 577
	goto j
bc:
	if av != 0 {
		goto be
	}
	g = 0
bf:
	fN = m.G64
	O = *(*int32)(unsafe.Add(a, uint32(fN)))
	fO = m.G65
	if g == O {
		goto O
	}
	t = *(*int32)(unsafe.Add(a, uint32(fO)))
	if g == t {
		goto O
	}
	fP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+84))
	if -1 < fQ {
		goto an
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if fR&64 == 0 {
		goto an
	}
	if O == 0 {
		goto bg
	}
	Y = 1
	if g == O {
		l = Y
		goto b
	}
	if g == t {
		l = Y
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if br != 0 {
		goto bh
	}
	bs = g
bi:
	if bs == 0 {
		goto bj
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bs)+128))
	if cZ != O {
		bs = cZ
		goto bi
	}
	l = Y
b:
	aw = l
P:
	c8 = aw
bk:
	if c8 == 0 {
		goto bl
	}
O:
	c9 = m.G1
	Fn3792(m, c9+46374, 571, c9+969)
	a = m.M
	Fn3793(m, y, b+172, b+164, b+168)
	a = m.M
	da = m.Env.PyThreadState_Get(m)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ay == 0 {
		goto ao
	}
	fX = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if fX == S {
		goto ao
	}
	fY = m.Env.PyException_SetTraceback(m, ay, S)
	a = m.M
ao:
	az = *(*int32)(unsafe.Add(a, uint32(da)+88))
	*(*int32)(unsafe.Add(a, uint32(da)+88)) = ay
	if az == 0 {
		goto Q
	}
	db = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < db {
		goto Q
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dc
	if dc != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
Q:
	if ax == 0 {
		goto R
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dd {
		goto R
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = de
	if de != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
R:
	aA = 575
	Z = 0
	aB = b + 168
	aC = b + 164
	aD = b + 172
	if S == Z {
		ab = aB
		ac = Z
		ad = aC
		ae = aD
		af = aA
		goto j
	}
	df = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < df {
		ab = aB
		ac = Z
		ad = aC
		ae = aD
		af = aA
		goto j
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dg
	if dg != 0 {
		ab = aB
		ac = Z
		ad = aC
		ae = aD
		af = aA
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	ab = aB
	ac = Z
	ad = aC
	ae = aD
	af = aA
	goto j
aj:
	fG = m.Env.PyErr_GivenExceptionMatches(m, f, L)
	a = m.M
	if fG == 0 {
		goto bm
	}
	fH = *(*int32)(unsafe.Add(a, uint32(y)+88))
	N = fH
	goto H
a7:
	cP = 1
	if f == s {
		k = cP
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bn == 0 {
		goto bn
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if 1 <= cQ {
		goto bo
	}
	au = 0
	goto I
ba:
	fD = m.G14
	if L == fD {
		k = X
		goto a
	}
	bm = f
bp:
	if bm == 0 {
		goto bq
	}
	cO = *(*int32)(unsafe.Add(a, uint32(bm)+128))
	if cO != s {
		bm = cO
		goto bp
	}
	k = X
	goto a
a8:
	cM = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	if !(1 <= cM) {
		au = 0
		goto I
	}
	bj = bh + 16
	bk = cM + -1
br:
	cN = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = base.B2i32(cN == L) | base.B2i32(cN == s)
	if bl != 0 {
		k = bl
		goto a
	}
	if bk != 0 {
		bj = bj + 4
		bk = bk + -1
		goto br
	}
	k = bl
	goto a
bq:
	fE = m.G14
	au = base.B2i32(s == fE)
	goto I
bn:
	bq = f
bs:
	if bq == 0 {
		goto bt
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bq)+128))
	if cT != s {
		bq = cT
		goto bs
	}
	k = cP
	goto a
bo:
	bo = bn + 16
	bp = cQ + -1
bu:
	cR = *(*int32)(unsafe.Add(a, uint32(bo)))
	cS = base.B2i32(cR == s)
	if cR == s {
		k = cS
		goto a
	}
	if bp != 0 {
		bo = bo + 4
		bp = bp + -1
		goto bu
	}
	k = cS
	goto a
bt:
	fF = m.G14
	k = base.B2i32(s == fF)
	goto a
bm:
	fI = m.Env.PyErr_GivenExceptionMatches(m, f, s)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(y)+88))
	av = fJ
	cU = fI
	goto bb
be:
	fM = *(*int32)(unsafe.Add(a, uint32(av)+4))
	g = fM
	goto bf
bl:
	fZ = m.G71
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = Fn3791(m, y, f0)
	a = m.M
	if f1 != 0 {
		goto bv
	}
	ag = 0
	ah = 571
	goto al
an:
	fV = m.Env.PyErr_GivenExceptionMatches(m, g, O)
	a = m.M
	if fV != 0 {
		goto O
	}
	fW = m.Env.PyErr_GivenExceptionMatches(m, g, t)
	a = m.M
	c8 = fW
	goto bk
bg:
	c3 = 1
	if g == t {
		l = c3
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bx == 0 {
		goto bw
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if 1 <= c4 {
		goto bx
	}
	aw = 0
	goto P
bj:
	fS = m.G14
	if O == fS {
		l = Y
		goto b
	}
	bw = g
by:
	if bw == 0 {
		goto bz
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bw)+128))
	if c2 != t {
		bw = c2
		goto by
	}
	l = Y
	goto b
bh:
	c0 = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if !(1 <= c0) {
		aw = 0
		goto P
	}
	bt = br + 16
	bu = c0 + -1
bA:
	c1 = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = base.B2i32(c1 == O) | base.B2i32(c1 == t)
	if bv != 0 {
		l = bv
		goto b
	}
	if bu != 0 {
		bt = bt + 4
		bu = bu + -1
		goto bA
	}
	l = bv
	goto b
bz:
	fT = m.G14
	aw = base.B2i32(t == fT)
	goto P
bw:
	bA = g
bB:
	if bA == 0 {
		goto bC
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if c7 != t {
		bA = c7
		goto bB
	}
	l = c3
	goto b
bx:
	by = bx + 16
	bz = c4 + -1
bD:
	c5 = *(*int32)(unsafe.Add(a, uint32(by)))
	c6 = base.B2i32(c5 == t)
	if c5 == t {
		l = c6
		goto b
	}
	if bz != 0 {
		by = by + 4
		bz = bz + -1
		goto bD
	}
	l = c6
	goto b
bC:
	fU = m.G14
	l = base.B2i32(t == fU)
	goto b
bv:
	dh = m.G1
	Fn3792(m, dh+46374, 571, dh+969)
	a = m.M
	Fn3793(m, y, b+168, b+164, b+172)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+164))
	di = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < di {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = di + 1
bE:
	dj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dj {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dj + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = j
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	aE = m.Env.PyObject_VectorcallMethod(m, f3, b+80, int32(-2147483646), int32(0))
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dk {
		goto ap
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dl
	if dl != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	if aE == 0 {
		goto bd
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dm {
		goto aq
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dn
	if dn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aq:
	f4 = m.G5
	do = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < do {
		goto bG
	}
	f5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f5))) = do + 1
bG:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	dp = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dp {
		goto ar
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = dq
	if dq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dr = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dr {
		goto as
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ds
	if ds != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	dt = *(*int32)(unsafe.Add(a, uint32(j)))
	if dt < 1073741824 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
S:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto ak
bH:
	bD = dt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD == 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	dv = bD
bJ:
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dw
	if dw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto S
bI:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	du = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < du {
		goto S
	}
	dv = du
	goto bJ
a5:
	n = m.Env.PyLong_FromSsize_t(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = n
	if n == 0 {
		G = c
		H = A
		v = bG
		I = dP
		goto e
	}
	gg = m.G5
	if n != gg {
		goto bK
	}
	gh = m.G5
	if c != gh {
		goto at
	}
	P = 1
f:
	d0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d0 {
		goto au
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d1
	if d1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d2
	if P == d2 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d
	d3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d3 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d3 + 1
bM:
	gs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gs
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	d4 = 0
	ak = m.Env.PyObject_VectorcallMethod(m, gu, b+80, int32(-2147483646), d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	d5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d5 {
		goto av
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d6
	if d6 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if ak != 0 {
		goto bN
	}
	o = c
	p = A
	q = d4
	r = 583
	goto d
T:
	P = base.B2i32(bN == 0)
	goto f
bO:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bN = gq - gr
	goto T
aw:
	dZ = 0
	if dZ <= bM {
		P = bM
		goto f
	}
	o = c
	p = A
	q = dZ
	r = 582
	goto d
at:
	gn = m.Env.PyObject_RichCompare(m, c, n, int32(2))
	a = m.M
	gp = Fn3988(m, gn)
	a = m.M
	bM = gp
	goto aw
bK:
	if c == n {
		P = 1
		goto f
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gi = m.G35
	if dR == gi {
		gj = Fn3982(m, c, n)
		a = m.M
		bM = gj
		goto aw
	}
	gk = m.G36
	if dR != gk {
		goto at
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aI != bH {
		goto bP
	}
	aj = int32(uint32(aI) >> 3)
bQ:
	if aj == 0 {
		P = 1
		goto f
	}
	if aj == 1 {
		goto bO
	}
	dX = aj<<2 + 8
	bI = aj
	bJ = n + dX
	bK = c + dX
bR:
	gl = *(*int32)(unsafe.Add(a, uint32(bK)))
	gm = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = gl - gm
	if uint32(bI) < 2 {
		bN = bL
		goto T
	}
	dY = -4
	if bL == 0 {
		bI = bI + -1
		bJ = bJ + dY
		bK = bK + dY
		goto bR
	}
	bN = bL
	goto T
bP:
	dS = 3
	dT = aI & dS
	if dT != bH&dS {
		P = 0
		goto f
	}
	dU = 0
	dV = 3
	dW = int32(uint32(aI) >> (uint(dV) % 32))
	if base.B2i32(dW-int32(uint32(bH)>>(uint(dV)%32)) != dU)&base.B2i32(dT != 1) != 0 {
		P = dU
		goto f
	}
	aj = dW
	goto bQ
q:
	o = c
	p = A
	q = aJ
	r = 585
	goto d
k:
	er = m.G5
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < es {
		eu = er
		goto bS
	}
	et = m.G5
	*(*int32)(unsafe.Add(a, uint32(et))) = es + 1
	eu = et
bS:
	B = eu
	C = c
	D = A
	goto h
bL:
	T = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gv = m.G20
	if T != gv {
		goto bT
	}
	gw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if gw == 0 {
		goto r
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d9 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d9 + 1
bU:
	ea = *(*int32)(unsafe.Add(a, uint32(z)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = c
	eb = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eb {
		goto k
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ec
	if ec != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	goto k
bN:
	d7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d7 {
		goto ax
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d8
	if d8 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto k
c:
	eq = 0
	if u < eq {
		aJ = eq
		goto q
	}
	goto k
r:
	bT = 0
	an = m.Env.PyLong_FromSsize_t(m, bT)
	a = m.M
	if an == bT {
		aJ = bT
		goto q
	}
	bU = m.Env.PyObject_SetItem(m, z, an, c)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eo {
		u = bU
		goto c
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ep
	if ep != 0 {
		u = bU
		goto c
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	u = bU
	goto c
bT:
	gx = m.G9
	if T != gx {
		goto bV
	}
	gy = m.G9
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+56))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+8))
	bP = 0
	al = m.Env.PyLong_FromSsize_t(m, bP)
	a = m.M
	if al == bP {
		aJ = bP
		goto q
	}
	bQ = m.T0[gA].(func(*base.Module, int32, int32, int32) int32)(m, z, al, c)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ed {
		u = bQ
		goto c
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ee
	if ee != 0 {
		u = bQ
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	u = bQ
	goto c
bV:
	gB = *(*int32)(unsafe.Add(a, uint32(T)+84))
	ef = gB & 96
	if ef == 32 {
		goto U
	}
	eg = *(*int32)(unsafe.Add(a, uint32(T)+56))
	if eg == 0 {
		goto U
	}
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	if eh == 0 {
		goto U
	}
	bR = 0
	am = m.Env.PyLong_FromSsize_t(m, bR)
	a = m.M
	if am == bR {
		aJ = bR
		goto q
	}
	bS = m.T0[eh].(func(*base.Module, int32, int32, int32) int32)(m, z, am, c)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ei {
		u = bS
		goto c
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ej
	if ej != 0 {
		u = bS
		goto c
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	u = bS
	goto c
U:
	ek = *(*int32)(unsafe.Add(a, uint32(T)+52))
	if ek == 0 {
		goto bW
	}
	el = *(*int32)(unsafe.Add(a, uint32(ek)+20))
	if el != 0 {
		gC = m.T0[el].(func(*base.Module, int32, int32, int32) int32)(m, z, 0, c)
		a = m.M
		u = gC
		goto c
	}
bW:
	if ef != 32 {
		goto r
	}
	em = *(*int32)(unsafe.Add(a, uint32(T)+56))
	if em == 0 {
		goto r
	}
	en = *(*int32)(unsafe.Add(a, uint32(em)+8))
	if en == 0 {
		goto r
	}
	gD = Fn4025(m, z, en, 0, c)
	a = m.M
	u = gD
	goto c
}
func Fn4042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fc, b, bv, fd, aH, bw, a4, bx, a5, by, fe, ff, a6, bz, a7, bA int32
	var aI, fg, fh, fi, fj, fk, bB, a8, a9, bC, fl, bD, bE, ba, ad, ae int32
	var fm, fn, fo, fp, bF, k, al, bG, fq, fr, bH, bI, aJ, am, fs, bJ int32
	var Y, c, bb, bK, an, C, n, o, i, e, f, ft, fu, bL, fv, bc int32
	var bM, bd, bN, be, bO, bf, bP, bQ, fw, fx, fy, bR, bS, bT, bU, bV int32
	var bW, p, L, bX, fz, fA, bY, bZ, aK, b0, fB, b1, bg, b2, b3, ao int32
	var fC, fD, fE, fF, bh, b4, b5, b6, fG, fH, fI, aL, b7, bi, b8, b9 int32
	var ca, bj, ap, aq, cb, cc, aM, D, cd, ce, fJ, bk, N, ar, cf, fK int32
	var fL, cg, ch, ci, cj, ck, d, j, cl, cm, cn, co, fM, cp, fN, cq int32
	var fO, fP, l, as, bl, fQ, cr, fR, cs, fS, fT, q, ct, cu, cv, fU int32
	var fV, cw, cx, aN, cy, fW, cz, bm, cA, cB, at, fX, fY, fZ, f0, bn int32
	var cC, cD, f1, f2, f3, aO, cE, bo, cF, cG, bp, cH, au, av, cI, cJ int32
	var E, cK, cL, f4, bq, O, aw, cM, f5, f6, cN, cO, cP, cQ, cR, g int32
	var h, cS, cT, cU, cV, cW, f7, br, f8, ax, cX, cY, f9, ga, gb, cZ int32
	var J, gc, c0, gd, c1, ge, gf, Z, bs, c2, c3, c4, H, c5, c6, c7 int32
	var gg, gh, gi, gj, c8, c9, da, db, dc, dd, gk, gl, de, gm, df, gn int32
	var gp, F, dg, aP, gq, gr, gs, gt, dh, di, dj, dk, dl, dm, aQ, gu int32
	var gv, aR, dn, do, dp, dq, gw, gx, aS, dr, ds, dt, du, dv, dw, gy int32
	var bt, gz, ay, dx, dy, gA, gB, gC, dz, K, gD, dA, gE, dB, gF, gG int32
	var aa, bu, dC, dD, dE, I, dF, dG, dH, gH, gI, gJ, gK, dI, dJ, dK int32
	var dL, dM, dN, gL, gM, dO, gN, dP, gO, gP, G, dQ, aT, gQ, gR, gS int32
	var gT, dR, dS, dT, dU, dV, dW, aU, gU, gV, aV, dX, dY, dZ, d0, gW int32
	var gX, aW, d1, d2, d3, d4, d5, ab, ac, d6, d7, d8, d9, ea, eb, ec int32
	var gY, ed, ee, gZ, g0, g1, aX, aY, ef, eg, eh, ei, ej, ek, el, em int32
	var en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC int32
	var eD, eE, g2, eF, eG, g3, g4, g5, P, Q, R, S, T, U, V, W int32
	var X, eH, r, s, t, B, u, v, w, x, y, z, A, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, az, aA, aB, aC, aD, aE, eS, af, ag int32
	var ah, ai, aj, ak, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, aZ, e3 int32
	var e4, a0, e5, e6, aF, a1, g6, g7, g8, a2, e7, e8, a3, e9, fa, fb int32
	var aG int32
	var g9 int64
	_, _, _, _, _, _, _, _ = fi, fF, fI, f0, f3, g1, g5, g8
	fc = m.G0
	b = fc - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 0
	bv = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fd
	g9 = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g9
	if l3 == 0 {
		goto E
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto g
	}
	if aH == 0 {
		goto E
	}
	bw = l1 + l2<<2
	switch l2 {
	case 0:
		goto aA
	case 1:
		goto F
	case 2:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI + 16942
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI + 24710
	fg = m.G10
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, aI+98279, b+96)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a3 == 0 {
		goto p
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < e9 {
		goto p
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fa
	if fa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
p:
	fb = m.G1
	Fn3792(m, fb+16846, 749, fb+969)
	a = m.M
	aG = 0
i:
	m.G0 = b + 176
	return aG
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a2 == 0 {
		goto h
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e7 {
		goto h
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = e8
	if e8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 2
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a1 + 16942
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a1 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1 + 24710
	g6 = m.G10
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_Format(m, g7, a1+98279, b+128)
	a = m.M
	goto g
aD:
	aF = ad + 2
	goto f
aE:
	aF = ad + 3
	goto f
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+168))
	al = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bG = *(*int32)(unsafe.Add(a, uint32(al)+4))
	fq = m.G20
	if bG == fq {
		goto aF
	}
	fr = m.G21
	if bG != fr {
		goto aG
	}
aF:
	bH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bH {
		bI = 0
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bH + 1
	bI = 0
aH:
	c = al
	bb = bI
	bK = 0
aI:
	an = 0
	C = bK
	n = an
	o = an
	i = an
	e = an
	f = an
c:
	if bb != 0 {
		goto aJ
	}
	ft = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fu = m.G20
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ft != fu {
		goto aK
	}
	if bL <= C {
		goto k
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(fv+C<<2)))
	bM = *(*int32)(unsafe.Add(a, uint32(bc)))
	if bM < 1073741824 {
		be = bc
		bO = bM
		goto G
	}
	bf = bc
H:
	p = bf
	L = C + 1
aL:
	bX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fz = m.G21
	if bX == fz {
		goto aM
	}
	fA = m.G20
	if bX != fA {
		goto aN
	}
	bY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if bY != 2 {
		ao = bY
		goto I
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b0 {
		b1 = bZ
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b0 + 1
	fB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b1 = fB
aO:
	bg = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if b2 <= 1073741823 {
		b9 = b2
		ca = aK
		bj = bg
		goto J
	}
	ap = aK
	aq = bg
K:
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cb {
		d = ap
		j = aq
		goto l
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cc
	if cc == 0 {
		ci = p
		cj = ap
		ck = aq
		goto L
	}
	d = ap
	j = aq
l:
	if n == 0 {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cl {
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cm
	if cm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if o == 0 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cn {
		goto r
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = co
	if co != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	fM = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[87])))
	fN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if cq == 0 {
		goto aP
	}
	fO = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, d, cp)
	a = m.M
	l = fO
aQ:
	as = 751
	bl = 0
	if l != 0 {
		goto aR
	}
	er = as
	es = i
	et = e
	eu = f
aS:
	ev = 0
	ew = er
	ex = es
	ey = et
	ez = eu
aT:
	eA = 0
	r = ev
	s = eA
	t = eA
	B = c
	u = ew
	v = d
	w = j
	x = ex
	y = ey
	z = ez
	A = bl
a:
	eI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eI {
		goto M
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eJ
	if eJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	if r == 0 {
		goto s
	}
	eK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eK {
		goto s
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eL
	if eL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if t == 0 {
		goto t
	}
	eM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eM {
		goto t
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eN
	if eN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if s == 0 {
		goto u
	}
	eO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eO {
		goto u
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eP
	if eP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if A == 0 {
		az = u
		aA = v
		aB = w
		aC = x
		aD = y
		aE = z
		goto m
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eQ {
		az = u
		aA = v
		aB = w
		aC = x
		aD = y
		aE = z
		goto m
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eR
	if eR != 0 {
		az = u
		aA = v
		aB = w
		aC = x
		aD = y
		aE = z
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	az = u
	aA = v
	aB = w
	aC = x
	aD = y
	aE = z
m:
	eS = m.G1
	Fn3792(m, eS+16846, az, eS+969)
	a = m.M
	af = 0
	ag = aA
	ah = aB
	ai = aC
	aj = aD
	ak = aE
N:
	if ag == 0 {
		goto v
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eT {
		goto v
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eU
	if eU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
v:
	if ah == 0 {
		goto w
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eV {
		goto w
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eW
	if eW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
w:
	if ai == 0 {
		goto x
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eX {
		goto x
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eY
	if eY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
x:
	if aj == 0 {
		goto y
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eZ {
		goto y
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e0
	if e0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
y:
	if ak == 0 {
		goto z
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e1 {
		goto z
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e2
	if e2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
z:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aZ == 0 {
		goto A
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e3 {
		goto A
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e4
	if e4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a0 == 0 {
		aG = af
		goto i
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e5 {
		aG = af
		goto i
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e6
	if e6 != 0 {
		aG = af
		goto i
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aG = af
	goto i
O:
	bB = (2 - l2) & 3
	if bB == 0 {
		ba = l2
		goto aU
	}
	a8 = l2
	a9 = b + 168 + l2<<2
	bC = bB
aV:
	fl = *(*int32)(unsafe.Add(a, uint32(a9)))
	if fl == 0 {
		aF = a8
		goto f
	}
	bD = a8 + 1
	bE = bC + -1
	if bE != 0 {
		a8 = bD
		a9 = a9 + 4
		bC = bE
		goto aV
	}
	ba = bD
aU:
	if uint32(l2+1) < 3 {
		goto j
	}
	ad = ba
	ae = b + 168 + ba<<2
aW:
	fm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if fm == 0 {
		aF = ad
		goto f
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if fn != 0 {
		goto aX
	}
	aF = ad + 1
	goto f
aA:
	fj = m.G1
	fk = Fn3958(m, l3, bw, b+152, b+168, l2, aH, fj+16942)
	a = m.M
	if fk < 0 {
		goto g
	}
	goto O
E:
	if l2 != 2 {
		goto aC
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bz {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bz + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bA {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bA + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a7
	goto j
F:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < by {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = by + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a5
	fe = m.G1
	ff = Fn3958(m, l3, bw, b+152, b+168, l2, aH, fe+16942)
	a = m.M
	if ff < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto O
aB:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bx {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bx + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a4
	goto F
aX:
	fo = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if fo == 0 {
		goto aD
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	if fp == 0 {
		goto aE
	}
	bF = ad + 4
	if bF != 2 {
		ad = bF
		ae = ae + 16
		goto aW
	}
	goto j
b:
	eH = 0
	r = P
	s = eH
	t = Q
	B = R
	u = S
	v = T
	w = U
	x = V
	y = W
	z = X
	A = eH
	goto a
aG:
	aJ = m.Env.PyObject_GetIter(m, al)
	a = m.M
	if aJ == 0 {
		am = 0
		az = 750
		aA = am
		aB = am
		aC = am
		aD = am
		aE = am
		goto m
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(fs)+112))
	if bJ != 0 {
		c = aJ
		bb = bJ
		bK = -1
		goto aI
	}
	Y = 0
	P = Y
	Q = Y
	R = aJ
	S = 750
	T = Y
	U = Y
	V = Y
	W = Y
	X = Y
	goto b
P:
	eC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eC {
		goto Q
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eD
	if eD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	eE = 0
	g2 = Fn3973(m)
	a = m.M
	if g2 != 0 {
		P = eE
		Q = N
		R = c
		S = aM
		T = n
		U = o
		V = i
		W = e
		X = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eB
	eF = m.G1
	if N != 0 {
		goto a2
	}
	eG = 24710
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eF + eG
	g3 = m.G25
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, eF+49421, b+80)
	a = m.M
	P = eE
	Q = N
	R = c
	S = aM
	T = n
	U = o
	V = i
	W = e
	X = f
	goto b
R:
	eq = 0
	r = eq
	s = el
	t = eq
	B = c
	u = em
	v = d
	w = j
	x = l
	y = en
	z = eo
	A = ep
	goto a
S:
	ek = 0
	r = ef
	s = eg
	t = ek
	B = c
	u = eh
	v = d
	w = j
	x = l
	y = ei
	z = ej
	A = ek
	goto a
n:
	ef = aX
	eg = aY
	eh = as
	ei = e
	ej = f
	goto S
T:
	ea = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ea {
		goto U
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eb
	if eb != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	ec = 0
	gY = Fn3973(m)
	a = m.M
	if gY != 0 {
		aX = O
		aY = ec
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d9
	ed = m.G1
	if O != 0 {
		goto a4
	}
	ee = 24710
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ed + ee
	gZ = m.G25
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, ed+49421, b+32)
	a = m.M
	aX = O
	aY = ec
	goto n
V:
	er = 752
	es = l
	et = g
	eu = h
	goto aS
W:
	el = d6
	em = d7
	en = g
	eo = h
	ep = d8
	goto R
d:
	ef = 0
	eg = ab
	eh = ac
	ei = g
	ej = h
	goto S
a6:
	ab = 0
	ac = 757
	goto d
k:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto X
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	if bT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		af = bU
		ag = n
		ah = o
		ai = i
		aj = e
		ak = f
		goto N
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	af = bW
	ag = n
	ah = o
	ai = i
	aj = e
	ak = f
	goto N
aJ:
	bP = m.T0[bb].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bP != 0 {
		p = bP
		L = C
		goto aL
	}
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto k
	}
	fw = m.G22
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = Fn3843(m, bQ, fx)
	a = m.M
	if fy != 0 {
		goto a7
	}
	bR = 0
	P = bR
	Q = bR
	R = c
	S = 750
	T = n
	U = o
	V = i
	W = e
	X = f
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(be))) = bO + 1
	bf = be
	goto H
aK:
	if bL <= C {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c+16+C<<2)))
	bN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bN {
		bf = bd
		goto H
	}
	be = bd
	bO = bN
	goto G
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
L:
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	d = cj
	j = ck
	goto l
aN:
	aM = 750
	D = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if D != 0 {
		goto a8
	}
	P = p
	Q = 0
	R = c
	S = aM
	T = n
	U = o
	V = i
	W = e
	X = f
	goto b
J:
	*(*int32)(unsafe.Add(a, uint32(bj))) = b9 + 1
	ap = ca
	aq = bj
	goto K
a9:
	aL = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < b7 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = b7 + 1
ba:
	bi = *(*int32)(unsafe.Add(a, uint32(p)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741824 <= b8 {
		ap = aL
		aq = bi
		goto K
	}
	b9 = b8
	ca = aL
	bj = bi
	goto J
I:
	if ao < 3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	fC = m.G1
	fD = m.G25
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_Format(m, fE, fC+98363, b+48)
	a = m.M
	P = p
	Q = 0
	R = c
	S = 750
	T = n
	U = o
	V = i
	W = e
	X = f
	goto b
aM:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if b3 == 2 {
		goto a9
	}
	ao = b3
	goto I
bb:
	bh = 0
	b4 = 750
	if ao < bh {
		P = p
		Q = bh
		R = c
		S = b4
		T = n
		U = o
		V = i
		W = e
		X = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	b5 = m.G1
	if ao == 1 {
		goto bc
	}
	b6 = 24710
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5 + b6
	fG = m.G25
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, b5+49421, b+64)
	a = m.M
	P = p
	Q = bh
	R = c
	S = b4
	T = n
	U = o
	V = i
	W = e
	X = f
	goto b
bc:
	b6 = 98896
	goto bd
a8:
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cd {
		goto Y
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ce
	if ce != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	fJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(fJ)+112))
	N = m.T0[bk].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if N == 0 {
		eB = 0
		goto P
	}
	ar = m.T0[bk].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if ar == 0 {
		eB = 1
		goto P
	}
	cf = 0
	fK = m.T0[bk].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	fL = Fn3972(m, fK, 2)
	a = m.M
	if !(cf <= fL) {
		r = cf
		s = ar
		t = N
		B = c
		u = aM
		v = n
		w = o
		x = i
		y = e
		z = f
		A = D
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cg {
		d = N
		j = ar
		goto l
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ch
	if ch != 0 {
		d = N
		j = ar
		goto l
	}
	ci = D
	cj = N
	ck = ar
	goto L
aP:
	fP = m.Env.PyObject_GetAttr(m, d, cp)
	a = m.M
	l = fP
	goto aQ
aR:
	fQ = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[88])))
	fR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if cs == 0 {
		goto be
	}
	fS = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, d, cr)
	a = m.M
	q = fS
bf:
	if q != 0 {
		goto bg
	}
	ev = l
	ew = as
	ex = i
	ey = e
	ez = f
	goto aT
be:
	fT = m.Env.PyObject_GetAttr(m, d, cr)
	a = m.M
	q = fT
	goto bf
bg:
	if i == 0 {
		goto B
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ct {
		goto B
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cu
	if cu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	cv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fU = m.G21
	if cv == fU {
		goto bh
	}
	fV = m.G20
	if cv != fV {
		goto bi
	}
	cw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cw != 2 {
		at = cw
		goto Z
	}
	cx = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cy {
		cz = cx
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cy + 1
	fW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cz = fW
bj:
	bm = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bm)))
	if cA <= 1073741823 {
		cG = aN
		bp = bm
		cH = cA
		goto aa
	}
	au = aN
	av = bm
ab:
	cI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cI {
		g = au
		h = av
		goto o
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cJ
	if cJ == 0 {
		cP = au
		cQ = av
		cR = q
		goto ac
	}
	g = au
	h = av
o:
	if e == 0 {
		goto C
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		goto C
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cU {
		goto D
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cV
	if cV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	cW = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[89])))
	br = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[90])))
	f8 = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, f7, br, f8)
	a = m.M
	if ax == 0 {
		goto bk
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cX {
		J = ax
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cX + 1
	J = ax
ad:
	gc = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[91])))
	gd = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(gd)+72))
	if c1 == 0 {
		goto bl
	}
	ge = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, J, c0)
	a = m.M
	Z = ge
bm:
	bs = 752
	if Z == 0 {
		d6 = J
		d7 = bs
		d8 = bl
		goto W
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c2 {
		goto ae
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c3
	if c3 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	c4 = 0
	H = Fn3959(m, j, Z, c4)
	a = m.M
	if H != 0 {
		goto bn
	}
	c5 = 0
	r = c5
	s = c4
	t = Z
	B = c
	u = bs
	v = d
	w = j
	x = l
	y = g
	z = h
	A = c5
	goto a
ac:
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	g = cP
	h = cQ
	goto o
bo:
	cK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cK {
		goto af
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cL
	if cL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	f4 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(f4)+112))
	O = m.T0[bq].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if O != 0 {
		goto bp
	}
	d9 = 0
	goto T
ag:
	el = q
	em = as
	en = e
	eo = f
	ep = bl
	goto R
bi:
	E = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if E != 0 {
		goto bo
	}
	goto ag
aa:
	*(*int32)(unsafe.Add(a, uint32(bp))) = cH + 1
	au = cG
	av = bp
	goto ab
bq:
	aO = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cE {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cE + 1
br:
	bo = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741824 <= cF {
		au = aO
		av = bo
		goto ab
	}
	cG = aO
	bp = bo
	cH = cF
	goto aa
Z:
	if at < 3 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fX = m.G1
	fY = m.G25
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_Format(m, fZ, fX+98363, b)
	a = m.M
	goto ag
bh:
	cB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if cB == 2 {
		goto bq
	}
	at = cB
	goto Z
bs:
	bn = 0
	if at < bn {
		aX = bn
		aY = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	cC = m.G1
	if at == 1 {
		goto bt
	}
	cD = 24710
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cC + cD
	f1 = m.G25
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, cC+49421, b+16)
	a = m.M
	aX = bn
	aY = q
	goto n
bt:
	cD = 98896
	goto bu
bp:
	aw = m.T0[bq].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if aw == 0 {
		d9 = 1
		goto T
	}
	cM = 0
	f5 = m.T0[bq].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	f6 = Fn3972(m, f5, 2)
	a = m.M
	if !(cM <= f6) {
		r = O
		s = cM
		t = aw
		B = c
		u = as
		v = d
		w = j
		x = l
		y = e
		z = f
		A = E
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cN {
		g = O
		h = aw
		goto o
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cO
	if cO != 0 {
		g = O
		h = aw
		goto o
	}
	cP = O
	cQ = aw
	cR = E
	goto ac
bk:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto bv
	}
	f9 = m.G11
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, cY, ga)
	a = m.M
	if gb == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	cZ = Fn3813(m, br)
	a = m.M
	if cZ == 0 {
		goto V
	}
	J = cZ
	goto ad
bl:
	gf = m.Env.PyObject_GetAttr(m, J, c0)
	a = m.M
	Z = gf
	goto bm
bn:
	c6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c6 {
		goto ah
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c7
	if c7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ah:
	gg = m.G31
	if H == gg {
		goto ai
	}
	gh = m.G30
	if H == gh {
		goto ai
	}
	gi = m.G5
	if H != gi {
		goto bw
	}
ai:
	gj = m.G31
	db = base.B2i32(H == gj)
bx:
	dc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dc {
		goto aj
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dd
	if dd != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aj:
	gk = m.G5
	if g == gk {
		goto e
	}
	if db == 0 {
		goto e
	}
	gl = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[92])))
	gm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	df = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if df == 0 {
		goto by
	}
	gn = m.T0[df].(func(*base.Module, int32, int32) int32)(m, g, de)
	a = m.M
	F = gn
bz:
	dg = 753
	aP = 0
	if F == aP {
		ab = aP
		ac = dg
		goto d
	}
	gq = m.G31
	if F == gq {
		goto ak
	}
	gr = m.G30
	if F == gr {
		goto ak
	}
	gs = m.G5
	if F != gs {
		goto bA
	}
ak:
	gt = m.G31
	dk = base.B2i32(F == gt)
bB:
	dl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dl {
		goto al
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dm
	if dm != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if dk == 0 {
		goto bC
	}
	if 1073741823 < aQ {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	aR = m.Env.PyObject_VectorcallMethod(m, gv, b+152, int32(-2147483646), int32(0))
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dn {
		goto am
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = do
	if do != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
am:
	if aR != 0 {
		goto bE
	}
	ab = aP
	ac = 754
	goto d
bw:
	c8 = 0
	c9 = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if c8 <= c9 {
		db = c9
		goto bx
	}
	da = 0
	r = da
	s = H
	t = da
	B = c
	u = bs
	v = d
	w = j
	x = l
	y = g
	z = h
	A = c8
	goto a
e:
	dw = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[89])))
	bt = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[90])))
	gz = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, gy, bt, gz)
	a = m.M
	if ay == 0 {
		goto bF
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dx {
		K = ay
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dx + 1
	K = ay
an:
	gD = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[94])))
	gE = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if dB == 0 {
		goto bG
	}
	gF = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, K, dA)
	a = m.M
	aa = gF
bH:
	bu = 757
	if aa != 0 {
		goto bI
	}
	d6 = K
	d7 = bu
	d8 = 0
	goto W
by:
	gp = m.Env.PyObject_GetAttr(m, g, de)
	a = m.M
	F = gp
	goto bz
bA:
	dh = 0
	di = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if dh <= di {
		dk = di
		goto bB
	}
	dj = 0
	r = dj
	s = F
	t = dj
	B = c
	u = dg
	v = d
	w = j
	x = l
	y = g
	z = h
	A = dh
	goto a
ao:
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	goto e
bC:
	if 1073741823 < aQ {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	aS = m.Env.PyObject_VectorcallMethod(m, gx, b+152, int32(-2147483646), int32(0))
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dr {
		goto ap
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ds
	if ds != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ap:
	if aS != 0 {
		goto bK
	}
	ab = aP
	ac = 756
	goto d
bE:
	dp = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dp {
		goto e
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dq
	if dq == 0 {
		dv = aR
		goto ao
	}
	goto e
bK:
	dt = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dt {
		goto e
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = du
	if du != 0 {
		goto e
	}
	dv = aS
	goto ao
aq:
	goto a6
bF:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto bL
	}
	gA = m.G11
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_GivenExceptionMatches(m, dy, gB)
	a = m.M
	if gC == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	dz = Fn3813(m, bt)
	a = m.M
	if dz == 0 {
		goto aq
	}
	K = dz
	goto an
bG:
	gG = m.Env.PyObject_GetAttr(m, K, dA)
	a = m.M
	aa = gG
	goto bH
bI:
	dC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dC {
		goto ar
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dD
	if dD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	dE = 0
	I = Fn3959(m, j, aa, dE)
	a = m.M
	if I == 0 {
		dF = 0
		r = dF
		s = dE
		t = aa
		B = c
		u = bu
		v = d
		w = j
		x = l
		y = g
		z = h
		A = dF
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dG {
		goto as
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dH
	if dH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
as:
	gH = m.G31
	if I == gH {
		goto at
	}
	gI = m.G30
	if I == gI {
		goto at
	}
	gJ = m.G5
	if I != gJ {
		goto bM
	}
at:
	gK = m.G31
	dL = base.B2i32(I == gK)
bN:
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dM {
		goto au
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dN
	if dN != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
au:
	gL = m.G5
	if h == gL {
		C = L
		n = d
		o = j
		i = l
		e = g
		f = h
		goto c
	}
	if dL == 0 {
		C = L
		n = d
		o = j
		i = l
		e = g
		f = h
		goto c
	}
	gM = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[92])))
	gN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(gN)+72))
	if dP == 0 {
		goto bO
	}
	gO = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, h, dO)
	a = m.M
	G = gO
bP:
	dQ = 758
	aT = 0
	if G == aT {
		ab = aT
		ac = dQ
		goto d
	}
	gQ = m.G31
	if G == gQ {
		goto av
	}
	gR = m.G30
	if G == gR {
		goto av
	}
	gS = m.G5
	if G != gS {
		goto bQ
	}
av:
	gT = m.G31
	dU = base.B2i32(G == gT)
bR:
	dV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dV {
		goto aw
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dW
	if dW != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aw:
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if dU == 0 {
		goto bS
	}
	if 1073741823 < aU {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aU + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	aV = m.Env.PyObject_VectorcallMethod(m, gV, b+152, int32(-2147483646), int32(0))
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dX {
		goto ax
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dY
	if dY != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ax:
	if aV != 0 {
		goto bU
	}
	ab = aT
	ac = 759
	goto d
bM:
	dI = 0
	dJ = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if dI <= dJ {
		dL = dJ
		goto bN
	}
	dK = 0
	r = dK
	s = I
	t = dK
	B = c
	u = bu
	v = d
	w = j
	x = l
	y = g
	z = h
	A = dI
	goto a
bO:
	gP = m.Env.PyObject_GetAttr(m, h, dO)
	a = m.M
	G = gP
	goto bP
bQ:
	dR = 0
	dS = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if dR <= dS {
		dU = dS
		goto bR
	}
	dT = 0
	r = dT
	s = G
	t = dT
	B = c
	u = dQ
	v = d
	w = j
	x = l
	y = g
	z = h
	A = dR
	goto a
ay:
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
	C = L
	n = d
	o = j
	i = l
	e = g
	f = h
	goto c
bS:
	if 1073741823 < aU {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aU + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	aW = m.Env.PyObject_VectorcallMethod(m, gX, b+152, int32(-2147483646), int32(0))
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d1 {
		goto az
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d2
	if d2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
az:
	if aW != 0 {
		goto bW
	}
	ab = aT
	ac = 761
	goto d
bU:
	dZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dZ {
		C = L
		n = d
		o = j
		i = l
		e = g
		f = h
		goto c
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = d0
	if d0 != 0 {
		C = L
		n = d
		o = j
		i = l
		e = g
		f = h
		goto c
	}
	d5 = aV
	goto ay
bW:
	d3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < d3 {
		C = L
		n = d
		o = j
		i = l
		e = g
		f = h
		goto c
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = d4
	if d4 != 0 {
		C = L
		n = d
		o = j
		i = l
		e = g
		f = h
		goto c
	}
	d5 = aW
	goto ay
a4:
	ee = 98896
	goto a5
a2:
	eG = 98896
	goto a3
}
func Fn5648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eA, b, bz, eB, as, bA, aW, bB, aX, bC, aY, eC, eD, aZ, bD, a0 int32
	var bE, at, eE, eF, eG, a1, eH, eI, bF, a2, a3, bG, eJ, bH, bI, a4 int32
	var U, V, eK, eL, eM, eN, bJ, e, l, n, eO, bK, eP, bL, eQ, eR int32
	var I, bM, bN, bO, bP, bQ, a5, eS, eT, bR, bS, bT, bU, bV, bW, c int32
	var A, eU, eV, eW, bX, bY, bZ, au, a6, eX, eY, eZ, b0, b1, e0, e1 int32
	var f, b2, b3, a7, b4, b5, e2, e3, av, b6, a8, b7, b8, b9, a9, ca int32
	var cb, e4, e5, cc, e6, cd, e7, e8, o, ce, cf, cg, ch, e9, fa, fb int32
	var fc, d, ci, cj, fd, ck, fe, cl, ff, fg, J, cm, fh, cn, co, cp int32
	var B, fi, ba, K, fj, cq, bb, cr, bc, cs, fk, L, p, u, ct, fl int32
	var bd, fm, ad, cu, cv, fn, fo, fp, be, N, fq, cw, fr, cx, fs, ft int32
	var q, aw, cy, cz, fu, fv, W, ae, cA, cB, bf, bg, cC, cD, C, ax int32
	var O, ay, cE, D, cF, cG, cH, cI, cJ, fw, cK, fx, cL, fy, fz, P int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, fA, bh, fB, af, cV, cW, fC int32
	var fD, fE, cX, r, fF, cY, fG, cZ, fH, fI, s, az, c0, fJ, fK, X int32
	var Y, c1, c2, bi, bj, c3, c4, Q, E, aA, aB, c5, ag, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, j, aC, dk, dl, k int32
	var dm, aD, dn, do, dp, aE, dq, dr, ds, Z, fL, F, G, fM, dt, fN int32
	var fO, fP, fQ, fR, bk, du, bl, dv, fS, dw, bm, dx, fT, fU, bn, dy int32
	var aF, dz, aG, dA, dB, bo, fV, v, fW, t, fX, dC, fY, fZ, f0, f1 int32
	var f2, dD, bp, dE, bq, br, dF, dG, bs, dH, f3, ah, dI, f4, bt, dJ int32
	var w, dK, dL, f5, f6, H, f7, dM, f8, dN, f9, ga, x, dO, dP, gb int32
	var gc, ai, aj, dQ, dR, bu, bv, dS, dT, R, ak, aH, aI, gd, ge, aJ int32
	var dU, dV, bw, aK, dW, dX, gf, gg, gh, gi, gj, gk, aa, aL, dY, dZ int32
	var d0, d1, gl, bx, gm, gn, d2, aM, d3, d4, d5, d6, d7, d8, y, d9 int32
	var ea, eb, aN, ec, ed, ee, ef, g, h, i, aO, eg, eh, ab, ac, al int32
	var aP, ei, ej, aQ, ek, el, em, by, am, an, ao, en, eo, S, T, z int32
	var ep, eq, aR, er, es, aS, et, eu, ap, aT, gp, gq, gr, aU, ev, ew int32
	var aV, ex, ey, ez, aq, ar int32
	var gs int64
	_, _ = eG, gr
	eA = m.G0
	b = eA - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bz = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eB
	gs = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gs
	if l3 == 0 {
		goto I
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto g
	}
	if as == 0 {
		goto I
	}
	bA = l1 + l2<<2
	switch l2 {
	case 0:
		goto as
	case 1:
		goto J
	case 2:
		goto at
	default:
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 51637
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 24710
	eE = m.G10
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, at+98279, b)
	a = m.M
h:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aV == 0 {
		goto p
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ex {
		goto p
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ey
	if ey != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
p:
	ez = m.G1
	Fn5456(m, ez+51534, 463, ez+939)
	a = m.M
	aq = 0
	ar = b
i:
	m.G0 = ar + 128
	return aq
g:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aU == 0 {
		goto h
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ev {
		goto h
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ew
	if ew != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT + 51637
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT + 24710
	gp = m.G10
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, aT+98279, b+32)
	a = m.M
	goto g
av:
	ap = U + 2
	goto e
aw:
	ap = U + 3
	goto e
j:
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	eO = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[99])))
	eP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if bL == n {
		goto ax
	}
	eQ = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, l, bK)
	a = m.M
	I = eQ
ay:
	if I != 0 {
		goto az
	}
	bM = 0
	g = bM
	h = bM
	i = 465
a:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aO == 0 {
		ab = g
		ac = h
		al = i
		goto k
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eg {
		ab = g
		ac = h
		al = i
		goto k
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eh
	if eh != 0 {
		ab = g
		ac = h
		al = i
		goto k
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	ab = g
	ac = h
	al = i
k:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aP == 0 {
		goto q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ei {
		goto q
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ej
	if ej != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
q:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aQ == 0 {
		goto r
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ek {
		goto r
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = el
	if el != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
r:
	em = m.G1
	Fn5456(m, em+51534, al, em+939)
	a = m.M
	by = 0
	if ac == by {
		S = ab
		T = by
		z = b
		goto s
	}
	am = ab
	an = by
	ao = ac
K:
	en = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < en {
		S = am
		T = an
		z = b
		goto s
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eo
	if eo != 0 {
		S = am
		T = an
		z = b
		goto s
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	S = am
	T = an
	z = b
s:
	if S == 0 {
		goto t
	}
	ep = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ep {
		goto t
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eq
	if eq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	aR = *(*int32)(unsafe.Add(a, uint32(z)+56))
	if aR == 0 {
		goto u
	}
	er = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < er {
		goto u
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = es
	if es != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
u:
	aS = *(*int32)(unsafe.Add(a, uint32(z)+60))
	if aS == 0 {
		aq = T
		ar = z
		goto i
	}
	et = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < et {
		aq = T
		ar = z
		goto i
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eu
	if eu != 0 {
		aq = T
		ar = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aq = T
	ar = z
	goto i
L:
	bF = (2 - l2) & 3
	if bF == 0 {
		a4 = l2
		goto aA
	}
	a2 = l2
	a3 = b + 56 + l2<<2
	bG = bF
aB:
	eJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if eJ == 0 {
		ap = a2
		goto e
	}
	bH = a2 + 1
	bI = bG + -1
	if bI != 0 {
		a2 = bH
		a3 = a3 + 4
		bG = bI
		goto aB
	}
	a4 = bH
aA:
	if uint32(l2+1) < 3 {
		goto j
	}
	U = a4
	V = b + 56 + a4<<2
aC:
	eK = *(*int32)(unsafe.Add(a, uint32(V)))
	if eK == 0 {
		ap = U
		goto e
	}
	eL = *(*int32)(unsafe.Add(a, uint32(V+4)))
	if eL != 0 {
		goto aD
	}
	ap = U + 1
	goto e
as:
	a1 = 0
	eH = m.G1
	eI = Fn5575(m, l3, bA, b+64, a1, b+56, l2, as, eH+51637, a1)
	a = m.M
	if eI < a1 {
		goto g
	}
	goto L
I:
	if l2 != 2 {
		goto au
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bD {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bD + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bE {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bE + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	goto j
J:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bC {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bC + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	aY = 0
	eC = m.G1
	eD = Fn5575(m, l3, bA, b+64, aY, b+56, l2, as, eC+51637, aY)
	a = m.M
	if eD < aY {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto L
at:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bB {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bB + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	goto J
aD:
	eM = *(*int32)(unsafe.Add(a, uint32(V+8)))
	if eM == 0 {
		goto av
	}
	eN = *(*int32)(unsafe.Add(a, uint32(V+12)))
	if eN == 0 {
		goto aw
	}
	bJ = U + 4
	if bJ != 2 {
		U = bJ
		V = V + 16
		goto aC
	}
	goto j
ax:
	eR = m.Env.PyObject_GetAttr(m, l, bK)
	a = m.M
	I = eR
	goto ay
az:
	bN = m.Env.PySequence_Contains(m, I, e)
	a = m.M
	if 0 <= bN {
		goto aI
	}
	aN = I
	ec = 0
	ed = 465
aJ:
	ee = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ee {
		goto M
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ef
	if ef != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
M:
	g = 0
	h = ec
	i = ed
	goto a
aI:
	bO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bO {
		goto N
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bP
	if bP != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	if bN != 1 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ + 1
aL:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bR = m.Env.PyObject_VectorcallMethod(m, eT, b+64, int32(-2147483647), a5)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto O
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if bR != 0 {
		c = bR
		goto v
	}
	ab = a5
	ac = 0
	al = 466
	goto k
v:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	if A != 0 {
		goto aM
	}
	eU = m.G1
	eV = m.G6
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	m.Env.PyErr_SetString(m, eW, eU+46286)
	a = m.M
	g = 0
	h = c
	i = 470
	goto a
aK:
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		c = bU
		goto v
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	c = bW
	goto v
aM:
	bX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bX {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bX + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bY = b + 68
	bZ = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[101])))
	a6 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[102])))
	if a6 != eX {
		goto aO
	}
	b0 = 24
aP:
	b1 = *(*int32)(unsafe.Add(a, uint32(au+b0)))
	if b1 == 0 {
		goto P
	}
	e0 = m.T0[b1].(func(*base.Module, int32, int32, int32, int32) int32)(m, au, bY, -2147483646, 0)
	a = m.M
	f = e0
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	b2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b2 {
		goto Q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b3
	if b3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	b4 = 470
	if f == a7 {
		g = a7
		h = c
		i = b4
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b5 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	av = m.Env.PyObject_VectorcallMethod(m, e3, b+64, int32(-2147483646), int32(0))
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b6 < 1073741824 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
w:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a9
	if av == a9 {
		g = a9
		h = c
		i = b4
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ca {
		goto R
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cb
	if cb != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
R:
	e4 = m.G5
	if c != e4 {
		goto aT
	}
	y = 0
c:
	d9 = m.G5
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < ea {
		am = y
		an = d9
		ao = c
		goto K
	}
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(eb))) = ea + 1
	am = y
	an = eb
	ao = c
	goto K
P:
	e1 = m.Env.PyObject_VectorcallDict(m, au, bY, int32(-2147483646), int32(0))
	a = m.M
	f = e1
	goto aQ
aO:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+85)))
	if eY&8 == 0 {
		goto P
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	b0 = eZ
	goto aP
aS:
	a8 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	if a8 == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	b8 = a8
aV:
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto w
aU:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto w
	}
	b8 = b7
	goto aV
aT:
	e5 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[99])))
	e6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if cd == 0 {
		goto aW
	}
	e7 = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, l, cc)
	a = m.M
	o = e7
aX:
	if o != 0 {
		goto aY
	}
	g = 0
	h = c
	i = 473
	goto a
aW:
	e8 = m.Env.PyObject_GetAttr(m, l, cc)
	a = m.M
	o = e8
	goto aX
aY:
	ce = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+52))
	cg = *(*int32)(unsafe.Add(a, uint32(ce)+56))
	if cg == 0 {
		goto S
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if ch == 0 {
		goto S
	}
	e9 = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, o, e)
	a = m.M
	d = e9
T:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	if d != 0 {
		goto aZ
	}
	aN = o
	ec = c
	ed = 473
	goto aJ
S:
	if cf == 0 {
		goto a0
	}
	fa = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	if fa != 0 {
		fb = Fn5649(m, o, e)
		a = m.M
		d = fb
		goto T
	}
a0:
	fc = Fn5650(m, o, e)
	a = m.M
	d = fc
	goto T
aZ:
	ci = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	fd = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[99])))
	fe = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fe)+72))
	if cl == 0 {
		goto a1
	}
	ff = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, l, ck)
	a = m.M
	J = ff
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	cm = 474
	if J == 0 {
		g = d
		h = c
		i = cm
		goto a
	}
	fh = m.Env.PyObject_DelItem(m, J, e)
	a = m.M
	if fh < 0 {
		g = d
		h = c
		i = cm
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cn {
		goto V
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = co
	if co != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
V:
	cp = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(B)+92))
	ba = fi
a3:
	K = *(*int32)(unsafe.Add(a, uint32(ba)))
	if K == 0 {
		goto a4
	}
	fj = m.G5
	if K != fj {
		goto a5
	}
a4:
	cq = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if cq != 0 {
		ba = cq
		goto a3
	}
	bb = 0
	L = bb
	p = bb
	u = bb
a6:
	ct = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[104])))
	bd = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[105])))
	fm = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fl, bd, fm)
	a = m.M
	if ad == 0 {
		goto a7
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cu {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cu + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	N = ad
a9:
	fq = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[106])))
	fr = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if cx == 0 {
		goto ba
	}
	fs = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, N, cw)
	a = m.M
	q = fs
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	aw = 476
	if q == 0 {
		j = aw
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cy {
		goto W
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cz
	if cz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fu = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fv = m.G43
	if fu == fv {
		goto bc
	}
	C = 0
	ax = -2147483647
	O = q
	ay = cp
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	cE = 0
	D = Fn5445(m, O, ay, ax, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	if C == cE {
		goto y
	}
	cF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cF {
		goto y
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cG
	if cG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	cH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cH {
		goto X
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cI
	if cI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
X:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cJ
	if D == cJ {
		j = aw
		goto b
	}
	fw = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[107])))
	fx = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fx)+72))
	if cL == 0 {
		goto bd
	}
	fy = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, D, cK)
	a = m.M
	P = fy
be:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	if P == 0 {
		j = aw
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cM {
		goto Y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cN
	if cN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cO
	cP = Fn5595(m, P, d)
	a = m.M
	if cP < cO {
		j = aw
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cQ {
		goto Z
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cR
	if cR != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Z:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cS
	if cP == cS {
		goto aa
	}
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cT
	cU = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[104])))
	bh = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[105])))
	fB = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fA, bh, fB)
	a = m.M
	if af == cT {
		goto bf
	}
	cV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cV {
		r = af
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cV + 1
	r = af
ab:
	fF = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[108])))
	fG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(fG)+72))
	if cZ == 0 {
		goto bg
	}
	fH = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, r, cY)
	a = m.M
	s = fH
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		goto bi
	}
	if 1073741823 < az {
		goto ac
	}
	c0 = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c0
	if c0 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	fJ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fK = m.G43
	if fJ == fK {
		goto bj
	}
	Q = s
	E = 0
	aA = -2147483647
	aB = cp
z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	c5 = 0
	ag = Fn5445(m, Q, aB, aA, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	if E == c5 {
		goto A
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c6 {
		goto A
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c7
	if c7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c8 {
		goto ad
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c9
	if c9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if ag != 0 {
		goto bk
	}
	k = 477
d:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dm
	aD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aD == dm {
		goto B
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dn {
		goto B
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = do
	if do != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
B:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dp
	aE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aE == dp {
		goto C
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dq {
		goto C
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dr
	if dr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
C:
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ds
	Z = *(*int32)(unsafe.Add(a, uint32(B)+88))
	fL = m.G72
	if Z == ds {
		aL = k
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	G = *(*int32)(unsafe.Add(a, uint32(fL)))
	if F != G {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(B)+88)) = 0
	aG = Z
bm:
	dA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dA {
		goto m
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dB
	if dB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
m:
	d2 = *(*int32)(unsafe.Add(a, uint32(B)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = L
	if aM == 0 {
		goto D
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d3 {
		goto D
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d4
	if d4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
D:
	if p == 0 {
		goto E
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d5 {
		goto E
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d6
	if d6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if u == 0 {
		y = d
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d7 {
		y = d
		goto c
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d8
	if d8 != 0 {
		y = d
		goto c
	}
bn:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	y = d
	goto c
a1:
	fg = m.Env.PyObject_GetAttr(m, l, ck)
	a = m.M
	J = fg
	goto a2
a5:
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cr {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cr + 1
bo:
	bc = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cs {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cs + 1
bp:
	fk = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	L = K
	p = bc
	u = fk
	goto a6
a7:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto ae
	}
	fn = m.G11
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, cv, fo)
	a = m.M
	if fp != 0 {
		goto bq
	}
	k = 476
	goto d
ae:
	be = Fn5459(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = be
	if be != 0 {
		N = be
		goto a9
	}
	k = 476
	goto d
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
ba:
	ft = m.Env.PyObject_GetAttr(m, N, cw)
	a = m.M
	q = ft
	goto bb
b:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aC == 0 {
		k = j
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dk {
		k = j
		goto d
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dl
	if dl != 0 {
		k = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	k = j
	goto d
bc:
	W = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cA {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA + 1
br:
	cB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cB {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cB + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	bf = 2
	bg = b + 64
	cC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cC {
		C = ae
		ax = bf
		O = W
		ay = bg
		goto x
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cD
	if cD != 0 {
		C = ae
		ax = bf
		O = W
		ay = bg
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	C = ae
	ax = bf
	O = W
	ay = bg
	goto x
bd:
	fz = m.Env.PyObject_GetAttr(m, D, cK)
	a = m.M
	P = fz
	goto be
bi:
	if az <= 1073741823 {
		goto bt
	}
	k = 477
	goto d
aa:
	if p == 0 {
		goto F
	}
	dc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dc {
		goto F
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dd
	if dd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if L == 0 {
		goto G
	}
	de = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < de {
		goto G
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = df
	if df != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	if u == 0 {
		y = d
		goto c
	}
	dg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dg {
		y = d
		goto c
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dh
	if dh == 0 {
		goto bn
	}
	y = d
	goto c
bf:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto af
	}
	fC = m.G11
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, cW, fD)
	a = m.M
	if fE != 0 {
		goto bu
	}
	j = 477
	goto b
af:
	cX = Fn5459(m, bh)
	a = m.M
	if cX != 0 {
		r = cX
		goto ab
	}
	j = 477
	goto b
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
bg:
	fI = m.Env.PyObject_GetAttr(m, r, cY)
	a = m.M
	s = fI
	goto bh
bj:
	X = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(s)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < c1 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = c1 + 1
bv:
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c2 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = c2 + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	bi = 2
	bj = b + 64
	c3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c3 {
		Q = Y
		E = X
		aA = bi
		aB = bj
		goto z
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c4
	if c4 != 0 {
		Q = Y
		E = X
		aA = bi
		aB = bj
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	Q = Y
	E = X
	aA = bi
	aB = bj
	goto z
bk:
	da = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < da {
		goto ag
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = db
	if db != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto aa
bt:
	di = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = di
	dj = 477
	if di != 0 {
		j = dj
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = dj
	goto b
bx:
	dY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dY {
		goto ah
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dZ
	if dZ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ah:
	d0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d0 {
		goto ai
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d1
	if d1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	gl = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn5428(m, gl)
	a = m.M
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx
	gm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn5428(m, gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bx
	gn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn5428(m, gn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bx
	goto m
l:
	Fn5585(m, B, p, L, u)
	a = m.M
	g = d
	h = c
	i = aL
	goto a
aj:
	fW = m.G63
	t = *(*int32)(unsafe.Add(a, uint32(fW)))
	if v == t {
		goto by
	}
	fX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(fX)+84))
	if dC&67108864 == 0 {
		goto bz
	}
	fY = Fn5582(m, v, t)
	a = m.M
	bt = fY
ak:
	if bt == 0 {
		aL = k
		goto l
	}
by:
	dJ = m.G1
	Fn5456(m, dJ+51534, k, dJ+939)
	a = m.M
	Fn5593(m, B, b+116, b+124, b+120)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+124))
	dK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dK {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dK + 1
bA:
	dL = 0
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[109])))
	H = Fn5443(m, f6)
	a = m.M
	if H == dL {
		bw = dL
		goto al
	}
	f7 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[110])))
	f8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if dN == 0 {
		goto bB
	}
	f9 = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, H, dM)
	a = m.M
	x = f9
bC:
	if x != 0 {
		goto bD
	}
	bw = H
al:
	aK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	Fn5428(m, bw)
	a = m.M
	Fn5594(m, aK, b+100, b+96, b+92)
	a = m.M
	Fn5593(m, aK, b+112, b+108, b+104)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dW {
		goto am
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dX
	if dX != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+100))
	gg = *(*int32)(unsafe.Add(a, uint32(b)+96))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn5585(m, aK, gf, gg, gh)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn5484(m, aK, gi, gj, gk)
	a = m.M
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	aL = 481
	goto l
an:
	if bo == 0 {
		aL = k
		goto l
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	v = fV
	goto aj
bl:
	fM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(fM)+84))
	if dt&67108864 == 0 {
		goto bE
	}
	fN = Fn5582(m, F, G)
	a = m.M
	bn = fN
ao:
	dy = *(*int32)(unsafe.Add(a, uint32(B)+88))
	if bn == 0 {
		bo = dy
		goto an
	}
	aF = dy
ap:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(B)+88)) = dz
	if aF == dz {
		goto m
	}
	aG = aF
	goto bm
bE:
	fO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+84))
	if -1 < fP {
		goto n
	}
	if -1 < dt {
		goto n
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(F)+84))
	if fQ&1073741824 == 0 {
		goto n
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if fR&64 == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(F)+172))
	if bk == 0 {
		goto bF
	}
	du = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if du < 1 {
		v = F
		goto aj
	}
	bl = bk + 16
	dv = du
bG:
	fS = *(*int32)(unsafe.Add(a, uint32(bl)))
	if fS == G {
		aF = Z
		goto ap
	}
	dw = dv + -1
	if dw == 0 {
		bo = Z
		goto an
	}
	bl = bl + 4
	dv = dw
	goto bG
n:
	fU = m.Env.PyErr_GivenExceptionMatches(m, F, G)
	a = m.M
	bn = fU
	goto ao
bF:
	bm = F
bH:
	if bm == 0 {
		goto bI
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bm)+128))
	if dx != G {
		bm = dx
		goto bH
	}
	aF = Z
	goto ap
bI:
	fT = m.G14
	bn = base.B2i32(G == fT)
	goto ao
bz:
	fZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+84))
	if -1 < f0 {
		goto o
	}
	if -1 < dC {
		goto o
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(v)+84))
	if f1&1073741824 == 0 {
		goto o
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if f2&64 == 0 {
		goto o
	}
	dD = 1
	if v == t {
		ah = dD
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if bp == 0 {
		goto bJ
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if 1 <= dE {
		goto bK
	}
	dI = 0
bL:
	bt = dI
	goto ak
o:
	f4 = m.Env.PyErr_GivenExceptionMatches(m, v, t)
	a = m.M
	bt = f4
	goto ak
f:
	dI = ah
	goto bL
bJ:
	bs = v
bM:
	if bs == 0 {
		goto bN
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bs)+128))
	if dH != t {
		bs = dH
		goto bM
	}
	ah = dD
	goto f
bK:
	bq = bp + 16
	br = dE + -1
bO:
	dF = *(*int32)(unsafe.Add(a, uint32(bq)))
	dG = base.B2i32(dF == t)
	if dF == t {
		ah = dG
		goto f
	}
	if br != 0 {
		bq = bq + 4
		br = br + -1
		goto bO
	}
	ah = dG
	goto f
bN:
	f3 = m.G14
	ah = base.B2i32(t == f3)
	goto f
bB:
	ga = m.Env.PyObject_GetAttr(m, H, dM)
	a = m.M
	x = ga
	goto bC
bD:
	dO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dO {
		goto aq
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dP
	if dP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aq:
	gb = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gc = m.G43
	if gb == gc {
		goto bP
	}
	R = x
	ak = 0
	aH = -2147483645
	aI = b + 64 | 4
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ge
	aJ = Fn5445(m, R, aI, aH, 0)
	a = m.M
	Fn5428(m, ak)
	a = m.M
	dU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dU {
		goto ar
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dV
	if dV != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ar:
	if aJ != 0 {
		goto bx
	}
	bw = 0
	goto al
bP:
	ai = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dQ {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dQ + 1
bQ:
	dR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dR {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dR + 1
bR:
	bu = 4
	bv = b + 64
	dS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dS {
		R = ai
		ak = aj
		aH = bu
		aI = bv
		goto H
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dT
	if dT != 0 {
		R = ai
		ak = aj
		aH = bu
		aI = bv
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	R = ai
	ak = aj
	aH = bu
	aI = bv
	goto H
}
func Fn8208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, d1, c, d2, aR, aS, bm, aT, d3, d4, R, aA, d5, d6, d7, aB int32
	var bn, e, d8, bo, d9, bp, ea, aC, eb, ec, ed, bq, br, ee, y, ef int32
	var eg, eh, ei, bs, bt, bu, bv, bw, aD, bx, ej, ek, by, bz, bA, aE int32
	var el, bB, s, aU, aF, bC, S, T, aV, em, en, bD, eo, aW, bE, aX int32
	var bF, aY, bG, aZ, bH, bI, ep, eq, er, bJ, bK, U, bL, bM, bN, es int32
	var bO, et, bP, eu, ev, w, bQ, bR, bS, ew, ak, ex, ey, a0, ez, eA int32
	var eB, F, eC, eD, eE, eF, eG, a1, bT, bU, bV, eH, al, bW, bX, bY int32
	var bZ, b, eI, eJ, aG, b0, eK, am, b1, eL, eM, f, d, b2, L, eN int32
	var b3, eO, b4, eP, eQ, t, aH, b5, b6, eR, an, eS, eT, a2, eU, eV int32
	var eW, b7, G, eX, eY, eZ, e0, e1, a3, b8, b9, e2, ao, ca, cb, cc int32
	var V, cd, e3, a4, e4, ap, ce, cf, e5, e6, e7, cg, W, ch, ci, cj int32
	var ck, cl, cm, aa, cn, N, co, cp, e8, cq, e9, cr, fa, fb, u, cs int32
	var ct, fc, aq, fd, fe, a5, ff, fg, fh, cu, H, fi, fj, fk, fl, fm int32
	var a6, cv, cw, fn, ar, cx, cy, fo, a7, cz, fp, fq, aI, cA, cB, g int32
	var O, fr, cC, fs, cD, ft, fu, x, cE, cF, fv, as, fw, fx, a8, fy int32
	var fz, fA, I, fB, fC, fD, fE, fF, a9, cG, cH, fG, at, cI, cJ, X int32
	var cK, fH, ba, fI, au, cL, cM, fJ, fK, fL, cN, Y, cO, cP, cQ, cR int32
	var cS, ab, P, cT, cU, fM, cV, fN, cW, fO, fP, v, cX, cY, fQ, av int32
	var fR, fS, bb, fT, fU, fV, cZ, J, fW, fX, fY, fZ, f0, bc, c0, c1 int32
	var c2, f1, aw, c3, c4, f2, bd, c5, f3, f4, aJ, c6, c7, Q, c8, f5 int32
	var be, f6, ax, c9, da, f7, f8, f9, db, z, ga, dc, gb, dd, gc, gd int32
	var ac, ge, gf, bf, bg, de, df, dg, dh, di, ay, ad, dj, ae, dk, dl int32
	var dm, dn, do, dp, af, dq, dr, ds, dt, du, Z, gg, gh, gi, dv, dw int32
	var dx, aK, bh, gj, gk, gl, dy, dz, gm, gn, K, dA, dB, gp, dC, gq int32
	var dD, gr, gs, bi, dE, dF, aL, bj, dG, dH, aM, dI, aN, aO, aP, bk int32
	var h, i, j, k, l, n, dJ, dK, A, B, C, D, E, dL, dM, dN int32
	var dO, dP, dQ, o, p, q, r, dR, ag, ah, ai, aj, dS, dT, dU, dV int32
	var dW, dX, aQ, dY, dZ, d0, az int32
	var gt int64
	_, _ = d7, ed
	bl = 0
	d1 = m.G0
	c = d1 - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bl
	d2 = m.G1
	gt = *(*int64)(unsafe.Add(a, uint32(d2)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = gt
	if l3 == bl {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto d
	}
	if aR == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto aG
	default:
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 58049
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aC + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aC + 98896
	eb = m.G10
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, aC+98279, c)
	a = m.M
d:
	d0 = m.G1
	Fn7966(m, d0+57919, 603, d0+1698)
	a = m.M
	az = 0
g:
	m.G0 = c + 80
	return az
F:
	if y != 0 {
		goto aI
	}
	dN = 606
aJ:
	dO = 0
	dP = dN
aK:
	dQ = 0
	o = dO
	p = dP
	q = dQ
	r = dQ
a:
	dR = m.G1
	Fn7966(m, dR+57919, p, dR+1698)
	a = m.M
	ag = o
	ah = 0
	ai = q
	aj = r
G:
	if ag == 0 {
		goto u
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dS {
		goto u
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dT
	if dT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
u:
	if ai == 0 {
		goto v
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dU {
		goto v
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dV
	if dV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
v:
	if aj == 0 {
		goto w
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dW {
		goto w
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dX
	if dX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
w:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aQ == 0 {
		az = ah
		goto g
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dY {
		az = ah
		goto g
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dZ
	if dZ != 0 {
		az = ah
		goto g
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	az = ah
	goto g
aL:
	ee = m.Env.PyObject_GetAttr(m, e, bo)
	a = m.M
	y = ee
	goto F
aM:
	if R == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
x:
	d8 = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[113])))
	d9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if bp == 0 {
		goto aL
	}
	ea = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, e, bo)
	a = m.M
	y = ea
	goto F
D:
	if l2 != 1 {
		goto aH
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bn {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bn + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aB
	e = aB
	goto x
E:
	aT = 0
	d3 = m.G1
	d4 = Fn8112(m, l3, l1+l2<<2, c+64, aT, c+60, l2, aR, d3+58049, aT)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if d4 < aT {
		goto aM
	}
	if l2 != 0 {
		e = R
		goto x
	}
	if R != 0 {
		e = R
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aA + 58049
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aA + 2478
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aA + 98896
	d5 = m.G10
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, aA+98279, c+32)
	a = m.M
	goto d
aG:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bm {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bm + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aS
	goto E
aI:
	ef = m.G31
	if y == ef {
		goto H
	}
	eg = m.G30
	if y == eg {
		goto H
	}
	eh = m.G5
	if y != eh {
		goto aP
	}
H:
	ei = m.G31
	bu = base.B2i32(y == ei)
aQ:
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		goto I
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	aD = 0
	if bu != 0 {
		bZ = aD
		b = aD
		goto J
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ej = m.G20
	if bx == ej {
		goto aR
	}
	ek = m.G21
	if bx != ek {
		goto aS
	}
aR:
	by = 0
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		s = e
		aU = by
		aF = by
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bz + 1
	bA = 0
	s = e
	aU = bA
	aF = bA
K:
	bC = 0
	S = aU
	T = bC
	aV = bC
aT:
	if aF != 0 {
		goto aU
	}
	em = *(*int32)(unsafe.Add(a, uint32(s)+4))
	en = m.G20
	bD = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if em != en {
		goto aV
	}
	if bD <= S {
		goto h
	}
	eo = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(eo+S<<2)))
	bE = *(*int32)(unsafe.Add(a, uint32(aW)))
	if bE < 1073741824 {
		aY = aW
		bG = bE
		goto L
	}
	aZ = aW
M:
	U = aZ
	bL = S + 1
aW:
	if T == 0 {
		goto y
	}
	bM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bM {
		goto y
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bN
	if bN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
y:
	es = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[114])))
	et = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if bP == 0 {
		goto aX
	}
	eu = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, U, bO)
	a = m.M
	w = eu
aY:
	bQ = 610
	bR = 0
	if w != 0 {
		goto aZ
	}
	bS = 0
	h = s
	i = bS
	j = U
	k = bQ
	l = bS
	n = bR
b:
	dJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dJ {
		goto N
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dK
	if dK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	if i == 0 {
		o = j
		p = k
		q = l
		r = n
		goto a
	}
	A = i
	B = j
	C = k
	D = l
	E = n
c:
	dL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dL {
		o = B
		p = C
		q = D
		r = E
		goto a
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dM
	if dM != 0 {
		o = B
		p = C
		q = D
		r = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	o = B
	p = C
	q = D
	r = E
	goto a
i:
	bk = 0
	h = aN
	i = bk
	j = aO
	k = aP
	l = bk
	n = bk
	goto b
aP:
	bs = 0
	bt = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if bs <= bt {
		bu = bt
		goto aQ
	}
	aN = y
	aO = bs
	aP = 606
	goto i
O:
	h = s
	i = w
	j = U
	k = bQ
	l = 0
	n = dI
	goto b
J:
	eI = m.Env.PyObject_Size(m, e)
	a = m.M
	switch eI + 1 {
	case 0:
		o = b
		p = 612
		q = aD
		r = 0
		goto a
	case 1:
		goto P
	default:
	}
	if bZ != 0 {
		goto P
	}
	eJ = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[115])))
	b0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if b0 <= 1073741823 {
		goto a0
	}
	f = aG
	d = aG
Q:
	b2 = 0
	L = Fn8133(m, e, b2, b2)
	a = m.M
	if L != 0 {
		goto a1
	}
	o = b
	p = 614
	q = f
	r = d
	goto a
aS:
	aE = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if aE == 0 {
		dN = 609
		goto aJ
	}
	el = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(el)+112))
	if bB != 0 {
		s = aE
		aU = -1
		aF = bB
		goto K
	}
	aN = aE
	aO = 0
	aP = 609
	goto i
h:
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bJ {
		goto R
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	if bK != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	bZ = base.B2i32(aV == 0)
	b = T
	goto J
aU:
	bH = m.T0[aF].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if bH != 0 {
		U = bH
		bL = S
		goto aW
	}
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto h
	}
	ep = m.G22
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = Fn7990(m, bI, eq)
	a = m.M
	if er != 0 {
		goto a2
	}
	aN = s
	aO = T
	aP = 609
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(aY))) = bG + 1
	aZ = aY
	goto M
aV:
	if bD <= S {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s+16+S<<2)))
	bF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bF {
		aZ = aX
		goto M
	}
	aY = aX
	bG = bF
	goto L
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aX:
	ev = m.Env.PyObject_GetAttr(m, U, bO)
	a = m.M
	w = ev
	goto aY
aZ:
	ew = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[116])))
	ex = m.G5
	if ak != ex {
		goto a3
	}
	ey = m.G5
	if w != ey {
		goto j
	}
	al = 1
k:
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bW {
		goto S
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	if bX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	if al != 0 {
		goto a4
	}
	bY = aV
a5:
	S = bL
	T = U
	aV = bY
	goto aT
a6:
	eH = m.Env.PyUnicode_Equal(m, w, ak)
	a = m.M
	al = base.B2i32(eH != 0)
	goto k
j:
	F = m.Env.PyObject_RichCompare(m, w, ak, int32(2))
	a = m.M
	if F == 0 {
		dI = bR
		goto O
	}
	eC = m.G31
	if F == eC {
		goto T
	}
	eD = m.G30
	if F == eD {
		goto T
	}
	eE = m.G5
	if F != eE {
		goto a7
	}
T:
	eF = m.G31
	a1 = base.B2i32(F == eF)
a8:
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bT {
		goto U
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bU
	if bU != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	bV = 0
	if a1 < bV {
		dI = bV
		goto O
	}
	al = a1
	goto k
a3:
	a0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ez = m.G35
	if a0 == ez {
		goto j
	}
	eA = m.G36
	if a0 != eA {
		goto a9
	}
	if w != ak {
		goto j
	}
	al = 1
	goto k
a9:
	eB = m.G17
	if a0 != eB {
		goto j
	}
	if w != ak {
		goto a6
	}
	al = 1
	goto k
a7:
	eG = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	a1 = eG
	goto a8
a4:
	bY = 1
	goto a5
V:
	A = V
	B = b
	C = 615
	D = f
	E = d
	goto c
W:
	A = x
	B = b
	C = 618
	D = g
	E = d
	goto c
X:
	A = X
	B = b
	C = 619
	D = g
	E = d
	goto c
l:
	o = b
	p = aM
	q = g
	r = Q
	goto a
z:
	aM = 622
	goto l
A:
	ag = b
	ah = ds
	ai = g
	aj = Q
	goto G
B:
	ag = b
	ah = bi
	ai = 0
	aj = 0
	goto G
Y:
	bj = 622
	dG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dG {
		aM = bj
		goto l
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dH
	if dH != 0 {
		aM = bj
		goto l
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	aM = bj
	goto l
P:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if Z != 0 {
		goto ba
	}
	gg = m.G1
	gh = m.G6
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	m.Env.PyErr_SetString(m, gi, gg+46286)
	a = m.M
	o = b
	p = 624
	q = aD
	r = 0
	goto a
a0:
	*(*int32)(unsafe.Add(a, uint32(aG))) = b0 + 1
	eK = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[115])))
	b1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if !(b1 <= 1073741823) {
		f = am
		d = am
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = b1 + 1
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[115])))
	f = am
	d = eM
	goto Q
a1:
	eN = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[114])))
	eO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if b4 == 0 {
		goto bb
	}
	eP = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, L, b3)
	a = m.M
	t = eP
bc:
	aH = 0
	if t != 0 {
		goto bd
	}
	h = L
	i = aH
	j = b
	k = 614
	l = f
	n = d
	goto b
bb:
	eQ = m.Env.PyObject_GetAttr(m, L, b3)
	a = m.M
	t = eQ
	goto bc
bd:
	b5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b5 {
		goto Z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b6
	if b6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Z:
	eR = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[117])))
	eS = m.G5
	if an != eS {
		goto be
	}
	eT = m.G5
	if t != eT {
		goto m
	}
	ao = 1
n:
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ca {
		goto aa
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cb
	if cb != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	if ao != 0 {
		goto ab
	}
	cc = 0
	V = Fn8133(m, e, cc, cc)
	a = m.M
	if V != 0 {
		goto bf
	}
	o = b
	p = 615
	q = f
	r = d
	goto a
bg:
	e2 = m.Env.PyUnicode_Equal(m, t, an)
	a = m.M
	ao = base.B2i32(e2 != 0)
	goto n
m:
	b7 = 614
	G = m.Env.PyObject_RichCompare(m, t, an, int32(2))
	a = m.M
	if G != 0 {
		goto bh
	}
	A = t
	B = b
	C = b7
	D = f
	E = d
	goto c
be:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eU = m.G35
	if a2 == eU {
		goto m
	}
	eV = m.G36
	if a2 != eV {
		goto bi
	}
	if t != an {
		goto m
	}
	ao = 1
	goto n
bi:
	eW = m.G17
	if a2 != eW {
		goto m
	}
	if t != an {
		goto bg
	}
	ao = 1
	goto n
bh:
	eX = m.G31
	if G == eX {
		goto ac
	}
	eY = m.G30
	if G == eY {
		goto ac
	}
	eZ = m.G5
	if G != eZ {
		goto bj
	}
ac:
	e0 = m.G31
	a3 = base.B2i32(G == e0)
bk:
	b8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b8 {
		goto ad
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b9
	if b9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	if 0 <= a3 {
		ao = a3
		goto n
	}
	A = t
	B = b
	C = b7
	D = f
	E = d
	goto c
bj:
	e1 = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	a3 = e1
	goto bk
e:
	O = Fn8133(m, e, -1, 1)
	a = m.M
	if O != 0 {
		goto bl
	}
	o = b
	p = 618
	q = g
	r = d
	goto a
ab:
	fo = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[118])))
	cz = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cz {
		aI = a7
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cz + 1
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[118])))
	aI = fq
bm:
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		g = aI
		goto e
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cB
	if cB != 0 {
		g = aI
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = aI
	goto e
bf:
	cd = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[119])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[120])))
	e4 = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, e3, a4, e4)
	a = m.M
	if ap == 0 {
		goto bn
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ce {
		W = ap
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ce + 1
	W = ap
ae:
	ch = m.Env.PyObject_IsInstance(m, V, W)
	a = m.M
	if ch != -1 {
		goto bo
	}
	h = W
	i = V
	j = b
	k = 615
	l = f
	n = d
	goto b
bn:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto bp
	}
	e5 = m.G11
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, cf, e6)
	a = m.M
	if e7 == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	cg = Fn7969(m, a4)
	a = m.M
	if cg == 0 {
		goto V
	}
	W = cg
	goto ae
bo:
	ci = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ci {
		goto af
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cj
	if cj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
af:
	ck = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ck {
		goto ag
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cl
	if cl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ag:
	if ch == 0 {
		g = f
		goto e
	}
	cm = 0
	aa = Fn8133(m, e, cm, cm)
	a = m.M
	if aa == 0 {
		o = b
		p = 616
		q = f
		r = d
		goto a
	}
	cn = 0
	N = Fn8133(m, aa, cn, cn)
	a = m.M
	if N == 0 {
		h = aa
		i = 0
		j = b
		k = 616
		l = f
		n = d
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < co {
		goto ah
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cp
	if cp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ah:
	e8 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[114])))
	e9 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if cr == 0 {
		goto bq
	}
	fa = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, N, cq)
	a = m.M
	u = fa
br:
	if u != 0 {
		goto bs
	}
	A = N
	B = b
	C = 616
	D = f
	E = d
	goto c
bq:
	fb = m.Env.PyObject_GetAttr(m, N, cq)
	a = m.M
	u = fb
	goto br
bs:
	cs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cs {
		goto ai
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ct
	if ct != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ai:
	fc = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[117])))
	fd = m.G5
	if aq != fd {
		goto bt
	}
	fe = m.G5
	if u != fe {
		goto o
	}
	ar = 1
p:
	cx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cx {
		goto aj
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cy
	if cy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aj:
	if ar != 0 {
		goto ab
	}
	g = f
	goto e
bu:
	fn = m.Env.PyUnicode_Equal(m, u, aq)
	a = m.M
	ar = base.B2i32(fn != 0)
	goto p
o:
	cu = 616
	H = m.Env.PyObject_RichCompare(m, u, aq, int32(2))
	a = m.M
	if H != 0 {
		goto bv
	}
	h = u
	i = 0
	j = b
	k = cu
	l = f
	n = d
	goto b
bt:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ff = m.G35
	if a5 == ff {
		goto o
	}
	fg = m.G36
	if a5 != fg {
		goto bw
	}
	if u != aq {
		goto o
	}
	ar = 1
	goto p
bw:
	fh = m.G17
	if a5 != fh {
		goto o
	}
	if u != aq {
		goto bu
	}
	ar = 1
	goto p
bv:
	fi = m.G31
	if H == fi {
		goto ak
	}
	fj = m.G30
	if H == fj {
		goto ak
	}
	fk = m.G5
	if H != fk {
		goto bx
	}
ak:
	fl = m.G31
	a6 = base.B2i32(H == fl)
by:
	cv = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cv {
		goto al
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cw
	if cw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
al:
	if 0 <= a6 {
		ar = a6
		goto p
	}
	h = u
	i = 0
	j = b
	k = cu
	l = f
	n = d
	goto b
bx:
	fm = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	a6 = fm
	goto by
bl:
	fr = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[114])))
	fs = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cD == 0 {
		goto bz
	}
	ft = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, O, cC)
	a = m.M
	x = ft
bA:
	if x != 0 {
		goto bB
	}
	h = O
	i = aH
	j = b
	k = 618
	l = g
	n = d
	goto b
bz:
	fu = m.Env.PyObject_GetAttr(m, O, cC)
	a = m.M
	x = fu
	goto bA
bB:
	cE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cE {
		goto am
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cF
	if cF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	fv = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[117])))
	fw = m.G5
	if as != fw {
		goto bC
	}
	fx = m.G5
	if x != fx {
		goto q
	}
	at = 1
r:
	cI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cI {
		goto an
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cJ
	if cJ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	if at != 0 {
		goto ao
	}
	X = Fn8133(m, e, -1, 1)
	a = m.M
	if X != 0 {
		goto bD
	}
	o = b
	p = 619
	q = g
	r = d
	goto a
bE:
	fG = m.Env.PyUnicode_Equal(m, x, as)
	a = m.M
	at = base.B2i32(fG != 0)
	goto r
q:
	I = m.Env.PyObject_RichCompare(m, x, as, int32(2))
	a = m.M
	if I == 0 {
		goto W
	}
	fB = m.G31
	if I == fB {
		goto ap
	}
	fC = m.G30
	if I == fC {
		goto ap
	}
	fD = m.G5
	if I != fD {
		goto bF
	}
ap:
	fE = m.G31
	a9 = base.B2i32(I == fE)
bG:
	cG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cG {
		goto aq
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cH
	if cH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aq:
	if a9 < 0 {
		goto W
	}
	at = a9
	goto r
bC:
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fy = m.G35
	if a8 == fy {
		goto q
	}
	fz = m.G36
	if a8 != fz {
		goto bH
	}
	if x != as {
		goto q
	}
	at = 1
	goto r
bH:
	fA = m.G17
	if a8 != fA {
		goto q
	}
	if x != as {
		goto bE
	}
	at = 1
	goto r
bF:
	fF = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	a9 = fF
	goto bG
f:
	c8 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[119])))
	be = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[121])))
	f6 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, f5, be, f6)
	a = m.M
	if ax == 0 {
		goto bI
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < c9 {
		z = ax
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = c9 + 1
	z = ax
ar:
	ga = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[122])))
	gb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if dd == 0 {
		goto bJ
	}
	gc = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, e, dc)
	a = m.M
	ac = gc
bK:
	if ac == 0 {
		aL = z
		goto Y
	}
	ge = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gf = m.G43
	if ge == gf {
		goto bL
	}
	di = c + 68
	ay = z
	ad = 0
	dj = -2147483647
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ad
	ae = Fn7958(m, ay, di, dj)
	a = m.M
	if ad == 0 {
		goto C
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dk {
		goto C
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dl
	if dl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
C:
	dm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dm {
		goto as
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dn
	if dn != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
as:
	do = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < do {
		goto at
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dp
	if dp != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
at:
	if ae == 0 {
		goto z
	}
	af = m.Env.PyNumber_Add(m, g, ae)
	a = m.M
	if af != 0 {
		goto bN
	}
	h = ae
	i = 0
	j = b
	k = 622
	l = g
	n = Q
	goto b
ao:
	f2 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[118])))
	c5 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c5 {
		aJ = bd
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = c5 + 1
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[118])))
	aJ = f4
bO:
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c6 {
		Q = aJ
		goto f
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c7
	if c7 != 0 {
		Q = aJ
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	Q = aJ
	goto f
bD:
	cK = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[119])))
	ba = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[120])))
	fI = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, fH, ba, fI)
	a = m.M
	if au == 0 {
		goto bP
	}
	cL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cL {
		Y = au
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cL + 1
	Y = au
au:
	cO = m.Env.PyObject_IsInstance(m, X, Y)
	a = m.M
	if cO != -1 {
		goto bQ
	}
	h = Y
	i = X
	j = b
	k = 619
	l = g
	n = d
	goto b
bP:
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM == 0 {
		goto bR
	}
	fJ = m.G11
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, cM, fK)
	a = m.M
	if fL == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	cN = Fn7969(m, ba)
	a = m.M
	if cN == 0 {
		goto X
	}
	Y = cN
	goto au
bQ:
	cP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cP {
		goto av
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cQ
	if cQ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
av:
	cR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cR {
		goto aw
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cS
	if cS != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aw:
	if cO == 0 {
		Q = d
		goto f
	}
	ab = Fn8133(m, e, -1, 1)
	a = m.M
	if ab == 0 {
		o = b
		p = 620
		q = g
		r = d
		goto a
	}
	P = Fn8133(m, ab, -1, 1)
	a = m.M
	if P == 0 {
		h = ab
		i = aH
		j = b
		k = 620
		l = g
		n = d
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cT {
		goto ax
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cU
	if cU != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ax:
	fM = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[114])))
	fN = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if cW == 0 {
		goto bS
	}
	fO = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, P, cV)
	a = m.M
	v = fO
bT:
	if v != 0 {
		goto bU
	}
	A = P
	B = b
	C = 620
	D = g
	E = d
	goto c
bS:
	fP = m.Env.PyObject_GetAttr(m, P, cV)
	a = m.M
	v = fP
	goto bT
bU:
	cX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cX {
		goto ay
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cY
	if cY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ay:
	fQ = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[117])))
	fR = m.G5
	if av != fR {
		goto bV
	}
	fS = m.G5
	if v != fS {
		goto s
	}
	aw = 1
t:
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto az
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c4
	if c4 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
az:
	if aw != 0 {
		goto ao
	}
	Q = d
	goto f
bW:
	f1 = m.Env.PyUnicode_Equal(m, v, av)
	a = m.M
	aw = base.B2i32(f1 != 0)
	goto t
s:
	cZ = 620
	J = m.Env.PyObject_RichCompare(m, v, av, int32(2))
	a = m.M
	if J != 0 {
		goto bX
	}
	h = v
	i = aH
	j = b
	k = cZ
	l = g
	n = d
	goto b
bV:
	bb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fT = m.G35
	if bb == fT {
		goto s
	}
	fU = m.G36
	if bb != fU {
		goto bY
	}
	if v != av {
		goto s
	}
	aw = 1
	goto t
bY:
	fV = m.G17
	if bb != fV {
		goto s
	}
	if v != av {
		goto bW
	}
	aw = 1
	goto t
bX:
	fW = m.G31
	if J == fW {
		goto aA
	}
	fX = m.G30
	if J == fX {
		goto aA
	}
	fY = m.G5
	if J != fY {
		goto bZ
	}
aA:
	fZ = m.G31
	bc = base.B2i32(J == fZ)
b0:
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto aB
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aB:
	c2 = 0
	if c2 <= bc {
		aw = bc
		goto t
	}
	h = v
	i = c2
	j = b
	k = cZ
	l = g
	n = d
	goto b
bZ:
	f0 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	bc = f0
	goto b0
bI:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto b1
	}
	f7 = m.G11
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_GivenExceptionMatches(m, da, f8)
	a = m.M
	if f9 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	db = Fn7969(m, be)
	a = m.M
	if db == 0 {
		goto z
	}
	z = db
	goto ar
bJ:
	gd = m.Env.PyObject_GetAttr(m, e, dc)
	a = m.M
	ac = gd
	goto bK
bL:
	bf = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(z)+12))
	de = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < de {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = de + 1
b2:
	df = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < df {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = df + 1
b3:
	dg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dg {
		goto aC
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dh
	if dh != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aC:
	di = c + 64
	ay = bf
	ad = bg
	dj = 2
	goto bM
bN:
	dq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dq {
		goto aD
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dr
	if dr != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aD:
	ds = m.Env.PyNumber_Add(m, af, Q)
	a = m.M
	if ds == 0 {
		aL = af
		goto Y
	}
	dt = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dt {
		goto A
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = du
	if du != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto A
ba:
	dv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dv {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dv + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	dw = c + 68
	dx = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[123])))
	bh = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[124])))
	if bh != gj {
		goto b5
	}
	dy = 24
b6:
	dz = *(*int32)(unsafe.Add(a, uint32(aK+dy)))
	if dz == 0 {
		goto aE
	}
	gm = m.T0[dz].(func(*base.Module, int32, int32, int32, int32) int32)(m, aK, dw, -2147483646, 0)
	a = m.M
	K = gm
b7:
	dA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dA {
		goto aF
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dB
	if dB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aF:
	if K != 0 {
		goto b8
	}
	dO = b
	dP = 624
	goto aK
aE:
	gn = m.Env.PyObject_VectorcallDict(m, aK, dw, int32(-2147483646), int32(0))
	a = m.M
	K = gn
	goto b7
b5:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+85)))
	if gk&8 == 0 {
		goto aE
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bh)+28))
	dy = gl
	goto b6
b8:
	gp = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[125])))
	gq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(gq)+72))
	if dD == 0 {
		goto b9
	}
	gr = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, K, dC)
	a = m.M
	bi = gr
ca:
	if bi != 0 {
		goto cb
	}
	aN = K
	aO = b
	aP = 624
	goto i
b9:
	gs = m.Env.PyObject_GetAttr(m, K, dC)
	a = m.M
	bi = gs
	goto ca
cb:
	dE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dE {
		goto B
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dF
	if dF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto B
}
func Fn8331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ey, b, bo, ez, am, bp, aK, bq, aL, br, aM, eA, eB, aN, bs, aO int32
	var bt, an, eC, eD, eE, aP, eF, eG, bu, aQ, aR, bv, eH, bw, bx, aS int32
	var H, I, eI, eJ, eK, eL, by, aT, bz, e, aU, c, d, eM, eN, eO int32
	var bA, eP, bB, bC, bD, j, bE, eQ, bF, eR, eS, eT, eU, P, aV, bG int32
	var bH, eV, bI, eW, eX, eY, eZ, e0, bJ, e1, bK, e2, Q, bL, e3, bM int32
	var ao, bN, bO, bP, F, bQ, e4, aW, e5, R, bR, bS, e6, e7, e8, bT int32
	var G, bU, bV, bW, bX, bY, bZ, e9, b0, fa, aX, fb, S, b1, b2, fc int32
	var fd, fe, b3, ff, aY, fg, T, b4, b5, fh, fi, fj, b6, fk, b7, b8 int32
	var b9, ca, cb, cc, fl, aZ, fm, U, cd, ce, fn, fo, fp, cf, l, fq int32
	var cg, fr, ch, a0, fs, ft, a1, ci, fu, fv, fw, fx, cj, ck, o, cl int32
	var cm, fy, fz, cn, ap, co, fA, cp, fB, fC, fD, cq, aq, cr, cs, ct int32
	var cu, cv, fE, a2, fF, V, cw, cx, fG, fH, fI, cy, q, cz, cA, cB int32
	var fJ, fK, fL, fM, fN, fO, fP, W, fQ, fR, a3, a4, cC, cD, cE, cF int32
	var cG, J, X, cH, p, cI, cJ, cK, cL, cM, cN, fS, fT, cO, ar, cP int32
	var fU, cQ, fV, fW, fX, cR, as, cS, cT, cU, cV, cW, cX, cY, u, fY int32
	var fZ, a5, a6, cZ, c0, c1, c2, K, c3, Y, c4, i, c5, c6, c7, c8 int32
	var c9, f0, f1, da, db, at, dc, f2, dd, a7, de, df, Z, f3, f4, f5 int32
	var f6, a8, dg, dh, di, f7, f8, f9, au, dj, a9, dk, ba, dl, dm, aa int32
	var ab, dn, do, n, dp, dq, ga, bb, x, ac, dr, gb, gc, ds, dt, du int32
	var dv, dw, r, k, dx, dy, dz, dA, gd, ge, dB, av, dC, gf, gg, gh int32
	var gi, dD, aw, dE, dF, dG, dH, dI, dJ, gj, dK, dL, gk, gl, gm, s int32
	var bc, ad, gn, gp, bd, be, dM, dN, dO, dP, ae, dQ, L, dR, gq, gr int32
	var t, dS, dT, dU, dV, dW, dX, gs, gt, dY, ax, dZ, gu, d0, gv, gw int32
	var gx, bf, ay, d1, d2, d3, d4, d5, d6, d7, gy, gz, gA, gB, gC, gD int32
	var gE, az, d8, d9, ea, y, z, A, eb, bg, bh, bi, bj, bk, bl, aA int32
	var bm, bn, ec, ed, aB, aC, aD, aE, ee, ef, af, ag, ah, B, v, w int32
	var eg, eh, N, O, ai, aj, ei, ej, f, g, h, ek, C, D, E, el int32
	var em, en, eo, aF, ep, eq, aG, er, es, ak, aH, gF, gG, gH, aI, et int32
	var eu, aJ, ev, ew, ex, al int32
	var gI int64
	_, _, _, _, _, _, _ = eE, fN, f6, f9, gm, gC, gH
	ey = m.G0
	b = ey - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	bo = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ez
	gI = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gI
	if l3 == 0 {
		goto E
	}
	am = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if am < 0 {
		goto g
	}
	if am == 0 {
		goto E
	}
	bp = l1 + l2<<2
	switch l2 {
	case 0:
		goto az
	case 1:
		goto F
	case 2:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an + 19772
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an + 24710
	eC = m.G10
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_Format(m, eD, an+98279, b+80)
	a = m.M
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aJ == 0 {
		goto r
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ev {
		goto r
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ew
	if ew != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
r:
	ex = m.G1
	Fn7966(m, ex+19745, 2687, ex+1698)
	a = m.M
	al = 0
i:
	m.G0 = b + 160
	return al
g:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aI == 0 {
		goto h
	}
	et = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < et {
		goto h
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eu
	if eu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH + 19772
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aH + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aH + 24710
	gF = m.G10
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, aH+98279, b+112)
	a = m.M
	goto g
aC:
	ak = H + 2
	goto e
aD:
	ak = H + 3
	goto e
j:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bz = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bz {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bz + 1
aE:
	e = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aU = b + 148
	c = aT
	d = 0
b:
	eM = m.G5
	eN = m.G30
	eO = m.G31
	bA = base.B2i32(c == eO) | (base.B2i32(c == eN) | base.B2i32(c == eM))
	if bA != 1 {
		goto aF
	}
	eP = m.G31
	bC = base.B2i32(c == eP)
aG:
	if bC == 0 {
		goto G
	}
	bD = 0
	j = Fn8133(m, c, bD, bD)
	a = m.M
	if j != 0 {
		goto aH
	}
	f = c
	g = 2691
	h = d
a:
	ek = m.G1
	Fn7966(m, ek+19745, g, ek+1698)
	a = m.M
	C = f
	D = 0
	E = h
k:
	if E == 0 {
		goto s
	}
	el = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < el {
		goto s
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = em
	if em != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	if C == 0 {
		goto t
	}
	en = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < en {
		goto t
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eo
	if eo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aF == 0 {
		goto u
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ep {
		goto u
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eq
	if eq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
u:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aG == 0 {
		al = D
		goto i
	}
	er = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < er {
		al = D
		goto i
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = es
	if es != 0 {
		al = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	al = D
	goto i
H:
	bu = (2 - l2) & 3
	if bu == 0 {
		aS = l2
		goto aI
	}
	aQ = l2
	aR = b + 136 + l2<<2
	bv = bu
aJ:
	eH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if eH == 0 {
		ak = aQ
		goto e
	}
	bw = aQ + 1
	bx = bv + -1
	if bx != 0 {
		aQ = bw
		aR = aR + 4
		bv = bx
		goto aJ
	}
	aS = bw
aI:
	if uint32(l2+1) < 3 {
		goto j
	}
	H = aS
	I = b + 136 + aS<<2
aK:
	eI = *(*int32)(unsafe.Add(a, uint32(I)))
	if eI == 0 {
		ak = H
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if eJ != 0 {
		goto aL
	}
	ak = H + 1
	goto e
az:
	aP = 0
	eF = m.G1
	eG = Fn8112(m, l3, bp, b+144, aP, b+136, l2, am, eF+19772, aP)
	a = m.M
	if eG < aP {
		goto g
	}
	goto H
E:
	if l2 != 2 {
		goto aB
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bs {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bs + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bt {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bt + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aO
	goto j
F:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < br {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = br + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aL
	aM = 0
	eA = m.G1
	eB = Fn8112(m, l3, bp, b+144, aM, b+136, l2, am, eA+19772, aM)
	a = m.M
	if eB < aM {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto H
aA:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bq {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bq + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aK
	goto F
aL:
	eK = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if eK == 0 {
		goto aC
	}
	eL = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if eL == 0 {
		goto aD
	}
	by = H + 4
	if by != 2 {
		H = by
		I = I + 16
		goto aK
	}
	goto j
v:
	ei = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ei {
		f = c
		g = aj
		h = d
		goto a
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ej
	if ej != 0 {
		f = c
		g = aj
		h = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	f = c
	g = aj
	h = d
	goto a
f:
	if N == 0 {
		f = c
		g = O
		h = d
		goto a
	}
	ai = N
	aj = O
	goto v
d:
	eg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eg {
		N = v
		O = w
		goto f
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eh
	if eh != 0 {
		N = v
		O = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	if v == 0 {
		f = c
		g = w
		h = d
		goto a
	}
	ai = v
	aj = w
	goto v
l:
	if af == 0 {
		N = ag
		O = ah
		goto f
	}
	B = af
	v = ag
	w = ah
	goto d
I:
	ee = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ee {
		af = aB
		ag = aD
		ah = aE
		goto l
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ef
	if ef != 0 {
		af = aB
		ag = aD
		ah = aE
		goto l
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	af = aB
	ag = aD
	ah = aE
	goto l
J:
	ec = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ec {
		goto K
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ed
	if ed != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
K:
	if bl == 0 {
		af = bk
		ag = bm
		ah = bn
		goto l
	}
	aB = bk
	aC = bl
	aD = bm
	aE = bn
	goto I
w:
	bk = bg
	bl = bh
	aA = bi
	bm = 0
	bn = bj
	goto J
L:
	eb = 0
	bg = eb
	bh = eb
	bi = F
	bj = 2692
	goto w
c:
	aB = 0
	aC = y
	aD = z
	aE = A
	goto I
M:
	y = t
	z = ea
	A = 2693
	goto c
aQ:
	f = c
	g = 2694
	h = d
	goto a
aF:
	bB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bB {
		bC = bB
		goto aG
	}
	f = c
	g = 2691
	h = d
	goto a
x:
	bc = 0
	ad = Fn8133(m, c, bc, bc)
	a = m.M
	if ad != 0 {
		goto aR
	}
	B = s
	v = bc
	w = 2693
	goto d
y:
	fY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fZ = m.G43
	if fY == fZ {
		goto aS
	}
	K = 0
	c3 = -2147483647
	Y = u
	c4 = aU
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	i = Fn7958(m, Y, c4, c3)
	a = m.M
	if K == 0 {
		goto z
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c5 {
		goto z
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c6
	if c6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	c7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c7 {
		goto N
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c8
	if c8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
N:
	if i != 0 {
		goto aU
	}
	f = c
	g = 2696
	h = d
	goto a
G:
	if bA == 0 {
		goto aV
	}
	fk = m.G31
	b8 = base.B2i32(c == fk)
aW:
	if b8 != 0 {
		goto aX
	}
	b9 = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ca {
		C = c
		D = b9
		E = d
		goto k
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = ca + 1
	C = c
	D = cb
	E = d
	goto k
aH:
	bE = 0
	eQ = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[128])))
	if j == bF {
		ao = bE
		goto A
	}
	eR = m.G5
	if j == eR {
		goto O
	}
	eS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eT = m.G17
	if eS != eT {
		goto aY
	}
	eU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eU != 1 {
		goto O
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aV = P & 32
	bG = int32(uint32(P)>>2) & 7
	if bG == 1 {
		goto aZ
	}
	if bG != 2 {
		goto a0
	}
	if aV == 0 {
		goto a1
	}
	if P&64 != 0 {
		goto a2
	}
	bH = 28
a3:
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(j+bH))))
	Q = eV
m:
	if Q == 59 {
		ao = bE
		goto A
	}
O:
	ao = 1
A:
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bN {
		goto P
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bO
	if bO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	if ao == 0 {
		goto G
	}
	bP = 0
	F = Fn8133(m, c, bP, bP)
	a = m.M
	if F != 0 {
		goto a4
	}
	f = c
	g = 2692
	h = d
	goto a
aY:
	bL = 0
	e3 = m.Env.PyObject_RichCompare(m, j, bF, int32(3))
	a = m.M
	bM = Fn8148(m, e3)
	a = m.M
	if bL <= bM {
		ao = bM
		goto A
	}
	bg = 0
	bh = bL
	bi = j
	bj = 2691
	goto w
a0:
	if aV == 0 {
		goto a5
	}
	if P&64 != 0 {
		goto a6
	}
	bJ = 28
a7:
	bK = j + bJ
a8:
	e2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	Q = e2
	goto m
a1:
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+28))
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(eZ))))
	Q = e0
	goto m
aZ:
	if aV == 0 {
		goto a9
	}
	if P&64 != 0 {
		goto ba
	}
	bI = 28
bb:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(j+bI))))
	Q = eW
	goto m
a2:
	bH = 20
	goto a3
a9:
	eX = *(*int32)(unsafe.Add(a, uint32(j)+28))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(eX))))
	Q = eY
	goto m
ba:
	bI = 20
	goto bb
a5:
	e1 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bK = e1
	goto a8
a6:
	bJ = 20
	goto a7
a4:
	bQ = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[119])))
	aW = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[129])))
	e5 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, e4, aW, e5)
	a = m.M
	if R == 0 {
		goto bc
	}
	bR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bR {
		G = R
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bR + 1
	G = R
Q:
	bU = 0
	bV = m.Env.PySequence_Contains(m, G, F)
	a = m.M
	if bU <= bV {
		goto bd
	}
	bg = bU
	bh = G
	bi = F
	bj = 2692
	goto w
bc:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto be
	}
	e6 = m.G11
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_GivenExceptionMatches(m, bS, e7)
	a = m.M
	if e8 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	bT = Fn7969(m, aW)
	a = m.M
	if bT == 0 {
		goto L
	}
	G = bT
	goto Q
bd:
	bW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	bY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bY {
		goto S
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bZ
	if bZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	e9 = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[119])))
	if bV != 1 {
		goto bf
	}
	fa = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[130])))
	fb = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, b0, aX, fb)
	a = m.M
	if S == 0 {
		goto bg
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b1 {
		s = S
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = b1 + 1
	s = S
	goto x
bf:
	ff = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[131])))
	fg = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, b0, aY, fg)
	a = m.M
	if T == 0 {
		goto bh
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b4 {
		u = T
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = b4 + 1
	u = T
	goto y
bg:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto T
	}
	fc = m.G11
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, b2, fd)
	a = m.M
	if fe != 0 {
		goto bi
	}
	f = c
	g = 2693
	h = d
	goto a
T:
	b3 = Fn7969(m, aX)
	a = m.M
	if b3 != 0 {
		s = b3
		goto x
	}
	f = c
	g = 2693
	h = d
	goto a
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
bh:
	b5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b5 == 0 {
		goto U
	}
	fh = m.G11
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_GivenExceptionMatches(m, b5, fi)
	a = m.M
	if fj != 0 {
		goto bj
	}
	f = c
	g = 2696
	h = d
	goto a
U:
	b6 = Fn7969(m, aY)
	a = m.M
	if b6 != 0 {
		u = b6
		goto y
	}
	f = c
	g = 2696
	h = d
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
aV:
	b7 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= b7 {
		b8 = b7
		goto aW
	}
	f = c
	g = 2698
	h = d
	goto a
aX:
	cc = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[119])))
	aZ = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[130])))
	fm = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fl, aZ, fm)
	a = m.M
	if U == 0 {
		goto bk
	}
	cd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cd {
		l = U
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cd + 1
	l = U
V:
	fq = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[132])))
	fr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fr)+64))
	if ch == 0 {
		goto bl
	}
	a0 = 2700
	fs = m.G1
	ft = m.Env.Py_EnterRecursiveCall(m, fs+15237)
	a = m.M
	if ft == 0 {
		goto bm
	}
	y = l
	z = 0
	A = a0
	goto c
bk:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto W
	}
	fn = m.G11
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, ce, fo)
	a = m.M
	if fp != 0 {
		goto bn
	}
	f = c
	g = 2700
	h = d
	goto a
W:
	cf = Fn7969(m, aZ)
	a = m.M
	if cf != 0 {
		l = cf
		goto V
	}
	f = c
	g = 2700
	h = d
	goto a
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
X:
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	fy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fz = m.G20
	if fy != fz {
		goto bo
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cn <= ap {
		goto Z
	}
	if ap <= cn>>1 {
		goto Z
	}
	co = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < co {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = co + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ap + 1
	fA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(fA+ap<<2))) = o
n:
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		goto aa
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	cv = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[119])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[133])))
	fF = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fE, a2, fF)
	a = m.M
	if V == 0 {
		goto bq
	}
	cw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cw {
		q = V
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = cw + 1
	q = V
ab:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+56))
	if cA == 0 {
		goto br
	}
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if cB != 0 {
		goto bs
	}
br:
	fJ = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fJ
	fK = m.G1
	fL = m.G10
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, fK+67404, b)
	a = m.M
bt:
	ai = q
	aj = 2701
	goto v
bl:
	cj = 0
	ck = m.Env.PyObject_Call(m, l, cg, cj)
	a = m.M
	if ck != 0 {
		o = ck
		goto X
	}
	y = l
	z = cj
	A = 2700
	goto c
bm:
	a1 = 0
	ci = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, l, cg, a1)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ci != 0 {
		o = ci
		goto X
	}
	fu = m.Env.PyErr_Occurred(m)
	a = m.M
	if fu != 0 {
		y = l
		z = a1
		A = a0
		goto c
	}
	fv = m.G1
	fw = m.G12
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	m.Env.PyErr_SetString(m, fx, fv+46857)
	a = m.M
	y = l
	z = a1
	A = a0
	goto c
bo:
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	cq = 0
	aq = m.Env.PyObject_VectorcallMethod(m, fD, b+144, int32(-2147483646), cq)
	a = m.M
	if aq != 0 {
		goto bu
	}
	B = o
	v = cq
	w = 2700
	goto d
Z:
	cp = 0
	fB = m.Env.PyList_Append(m, e, o)
	a = m.M
	if cp <= fB {
		goto n
	}
	B = o
	v = cp
	w = 2700
	goto d
bu:
	cr = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cr {
		goto n
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cs
	if cs != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto n
bq:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto ac
	}
	fG = m.G11
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_GivenExceptionMatches(m, cx, fH)
	a = m.M
	if fI != 0 {
		goto bv
	}
	f = c
	g = 2701
	h = d
	goto a
ac:
	cy = Fn7969(m, a2)
	a = m.M
	if cy != 0 {
		q = cy
		goto ab
	}
	f = c
	g = 2701
	h = d
	goto a
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bs:
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[135])))
	W = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, c, fP)
	a = m.M
	if W == 0 {
		goto bt
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fR = m.G43
	if fQ == fR {
		goto bw
	}
	cG = -2147483647
	J = 0
	X = q
	cH = aU
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = J
	p = Fn7958(m, X, cH, cG)
	a = m.M
	if J == 0 {
		goto B
	}
	cI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cI {
		goto B
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cJ
	if cJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
B:
	cK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cK {
		goto ad
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cL
	if cL != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cM {
		goto ae
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cN
	if cN != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ae:
	if p != 0 {
		goto by
	}
	f = c
	g = 2701
	h = d
	goto a
bw:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cC {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cC + 1
bz:
	cD = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cD {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cD + 1
bA:
	cE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cE {
		goto af
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cF
	if cF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	cG = 2
	J = a4
	X = a3
	cH = b + 144
	goto bx
by:
	fS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fT = m.G20
	if fS != fT {
		goto bB
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cO <= ar {
		goto ag
	}
	if ar <= cO>>1 {
		goto ag
	}
	cP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cP {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cP + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ar + 1
	fU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(fU+ar<<2))) = p
o:
	cU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cU {
		goto ah
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cV
	if cV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	cW = m.G5
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < cX {
		C = c
		D = cW
		E = d
		goto k
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = cX + 1
	C = c
	D = cY
	E = d
	goto k
bB:
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	cR = 0
	as = m.Env.PyObject_VectorcallMethod(m, fX, b+144, int32(-2147483646), cR)
	a = m.M
	if as != 0 {
		goto bD
	}
	B = p
	v = cR
	w = 2701
	goto d
ag:
	cQ = 0
	fV = m.Env.PyList_Append(m, e, p)
	a = m.M
	if cQ <= fV {
		goto o
	}
	B = p
	v = cQ
	w = 2701
	goto d
bD:
	cS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cS {
		goto o
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cT
	if cT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto o
aS:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cZ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cZ + 1
bE:
	c0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < c0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = c0 + 1
bF:
	c1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c1 {
		goto ai
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c2
	if c2 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	K = a6
	c3 = 2
	Y = a5
	c4 = b + 144
	goto aT
aU:
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f0 = m.G21
	if c9 == f0 {
		goto bG
	}
	f1 = m.G20
	if c9 != f1 {
		goto bH
	}
	da = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if da != 2 {
		Z = da
		goto aj
	}
	db = *(*int32)(unsafe.Add(a, uint32(i)+12))
	at = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dc {
		dd = db
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dc + 1
	f2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dd = f2
bI:
	a7 = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	de = *(*int32)(unsafe.Add(a, uint32(a7)))
	if de <= 1073741823 {
		ba = a7
		dl = de
		dm = at
		goto ak
	}
	aa = a7
	ab = at
al:
	dn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dn {
		r = aa
		k = ab
		goto p
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = do
	if do == 0 {
		du = aa
		dv = i
		dw = ab
		goto am
	}
	r = aa
	k = ab
p:
	if d == 0 {
		goto C
	}
	dx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dx {
		goto C
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dy
	if dy != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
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
	gd = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ge = m.G20
	if gd != ge {
		goto bJ
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dB <= av {
		goto ao
	}
	if av <= dB>>1 {
		goto ao
	}
	dC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dC {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dC + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = av + 1
	gf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(gf+av<<2))) = k
	c = r
	d = k
	goto b
ap:
	dH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dH {
		goto aq
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dI
	if dI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aq:
	dJ = 2696
	gj = Fn8220(m)
	a = m.M
	if gj != 0 {
		N = x
		O = dJ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dG
	dK = m.G1
	if x != 0 {
		goto bL
	}
	dL = 24710
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dK + dL
	gk = m.G25
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, dK+49421, b+64)
	a = m.M
	N = x
	O = dJ
	goto f
am:
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	r = du
	k = dw
	goto p
bN:
	dp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dp {
		goto ar
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dq
	if dq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ar:
	ga = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ga)+112))
	x = m.T0[bb].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if x != 0 {
		goto bO
	}
	dG = 0
	goto ap
as:
	y = i
	z = 0
	A = 2696
	goto c
bH:
	n = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if n != 0 {
		goto bN
	}
	goto as
ak:
	*(*int32)(unsafe.Add(a, uint32(ba))) = dl + 1
	aa = ba
	ab = dm
	goto al
bP:
	au = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dj {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dj + 1
bQ:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dk = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741824 <= dk {
		aa = a9
		ab = au
		goto al
	}
	ba = a9
	dl = dk
	dm = au
	goto ak
aj:
	if Z < 3 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	f3 = m.G1
	f4 = m.G25
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_Format(m, f5, f3+98363, b+32)
	a = m.M
	goto as
bG:
	df = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if df == 2 {
		goto bP
	}
	Z = df
	goto aj
bR:
	a8 = 0
	dg = 2696
	if Z < a8 {
		y = i
		z = a8
		A = dg
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	dh = m.G1
	if Z == 1 {
		goto bS
	}
	di = 24710
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dh + di
	f7 = m.G25
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = m.Env.PyErr_Format(m, f8, dh+49421, b+48)
	a = m.M
	y = i
	z = a8
	A = dg
	goto c
bS:
	di = 98896
	goto bT
bO:
	ac = m.T0[bb].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ac == 0 {
		dG = 1
		goto ap
	}
	dr = 0
	gb = m.T0[bb].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	gc = Fn8223(m, gb, 2)
	a = m.M
	if !(dr <= gc) {
		bk = ac
		bl = dr
		aA = n
		bm = x
		bn = 2696
		goto J
	}
	ds = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ds {
		r = ac
		k = x
		goto p
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dt
	if dt != 0 {
		r = ac
		k = x
		goto p
	}
	du = ac
	dv = n
	dw = x
	goto am
at:
	f = r
	g = 2697
	h = k
	goto a
bJ:
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	dD = 0
	aw = m.Env.PyObject_VectorcallMethod(m, gi, b+144, int32(-2147483646), dD)
	a = m.M
	if aw == dD {
		goto at
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dE {
		c = r
		d = k
		goto b
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dF
	if dF != 0 {
		c = r
		d = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	c = r
	d = k
	goto b
ao:
	gg = m.Env.PyList_Append(m, e, k)
	a = m.M
	if 0 <= gg {
		c = r
		d = k
		goto b
	}
	goto at
bL:
	dL = 98896
	goto bM
aR:
	gn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gp = m.G43
	if gn == gp {
		goto bU
	}
	ae = s
	dQ = -2147483646
	L = 0
	dR = aU
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = L
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gr
	t = Fn7958(m, ae, dR, dQ)
	a = m.M
	if L == 0 {
		goto D
	}
	dS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dS {
		goto D
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dT
	if dT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	dU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dU {
		goto au
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dV
	if dV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
au:
	dW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dW {
		goto av
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dX
	if dX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
av:
	if t != 0 {
		goto bW
	}
	f = c
	g = 2693
	h = d
	goto a
bU:
	bd = *(*int32)(unsafe.Add(a, uint32(s)+8))
	be = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dM {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dM + 1
bX:
	dN = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dN {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dN + 1
bY:
	dO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dO {
		goto aw
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dP
	if dP != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aw:
	ae = bd
	dQ = 3
	L = be
	dR = b + 144
	goto bV
bW:
	gs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gt = m.G20
	if gs != gt {
		goto bZ
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dY <= ax {
		goto ax
	}
	if ax <= dY>>1 {
		goto ax
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dZ {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dZ + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ax + 1
	gu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(gu+ax<<2))) = t
q:
	d3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d3 {
		goto ay
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d4
	if d4 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ay:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+56))
	if d6 == 0 {
		goto b1
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	if d7 != 0 {
		goto b2
	}
b1:
	gy = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gy
	gz = m.G1
	gA = m.G10
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_Format(m, gB, gz+67404, b+16)
	a = m.M
b3:
	goto aQ
bZ:
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e
	bf = 0
	ay = m.Env.PyObject_VectorcallMethod(m, gx, b+144, int32(-2147483646), bf)
	a = m.M
	if ay == bf {
		ea = bf
		goto M
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d1 {
		goto q
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d2
	if d2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto q
ax:
	d0 = 0
	gv = m.Env.PyList_Append(m, e, t)
	a = m.M
	if d0 <= gv {
		goto q
	}
	ea = d0
	goto M
b2:
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[135])))
	az = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, c, gE)
	a = m.M
	if az == 0 {
		goto b3
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d8 {
		c = az
		goto b
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d9
	if d9 != 0 {
		c = az
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = az
	goto b
}
func Fn9598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bP, fu, b, bQ, aq, bR, a4, bS, a5, bT, a6, bU, a7, fv, fw, a8 int32
	var bV, a9, bW, ba, bX, ar, fx, fy, fz, bb, fA, fB, bY, bZ, bc, bd int32
	var fC, be, bf, K, L, fD, fE, fF, fG, b0, fH, N, b1, z, fI, fJ int32
	var b2, c, b3, b4, b5, fK, fL, fM, T, fN, fO, b6, b7, A, b8, fP int32
	var fQ, fR, b9, ca, cb, fS, fT, cc, fU, fV, fW, f, cd, fX, ce, fY int32
	var cf, fZ, f0, O, U, f1, f2, as, cg, ch, ci, cj, ck, cl, cm, cn int32
	var f3, co, f4, cp, f5, f6, P, cq, cr, f7, e, cs, f8, f9, ga, ct int32
	var cu, gb, cv, gc, cw, gd, ge, g, bg, at, cx, gf, gg, cy, cz, cA int32
	var au, gh, cB, gi, bh, av, aw, ax, cC, ay, j, V, cD, cE, h, q int32
	var i, gj, gk, cF, gl, bi, cG, bj, cH, bk, cI, bl, cJ, cK, gm, gn int32
	var gp, bm, cL, cM, cN, cO, cP, cQ, cR, gq, gr, gs, cS, cT, d, az int32
	var cU, gt, gu, cV, cW, aA, cX, gv, cY, bn, cZ, c0, W, gw, gx, gy int32
	var gz, bo, c1, c2, gA, gB, gC, aB, c3, bp, c4, c5, c6, bq, X, Y int32
	var c7, c8, k, c9, da, db, gD, br, B, Z, dc, gE, gF, dd, de, df int32
	var dg, dh, r, s, di, dj, dk, dl, dm, gG, bs, gH, aa, dn, do, gI int32
	var gJ, gK, dp, t, gL, dq, gM, dr, gN, gO, u, bt, ds, dt, gP, gQ int32
	var bu, bv, du, dv, dw, dx, ab, dy, Q, dz, dA, l, dB, dC, dD, dE int32
	var aC, dF, dG, gR, gS, v, dH, bw, dI, dJ, dK, dL, gT, bx, gU, ac int32
	var dM, dN, gV, gW, gX, dO, w, gY, dP, gZ, dQ, g0, g1, x, dR, dS int32
	var g2, g3, by, bz, dT, dU, dV, dW, R, dX, ad, dY, dZ, S, d0, d1 int32
	var d2, d3, d4, d5, g4, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, aD, ae, af, ag, ah, ai, em, en, eo, ep, g5 int32
	var eq, er, g6, g7, g8, es, aE, aF, aG, aH, aI, aJ, aK, aj, et, eu int32
	var ev, ew, ex, ey, ez, eA, eB, aL, eC, eD, eE, eF, ak, eG, eH, eI int32
	var eJ, eK, eL, eM, bA, bB, bC, bD, bE, bF, eN, eO, eP, eQ, eR, eS int32
	var eT, eU, eV, eW, eX, aM, bG, bH, bI, aN, bJ, bK, bL, bM, bN, bO int32
	var eY, eZ, aO, aP, aQ, aR, aS, aT, aU, aV, aW, e0, e1, C, D, E int32
	var F, G, H, I, J, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc int32
	var fd, n, o, p, fe, al, am, y, ff, fg, aX, fh, fi, aY, fj, fk int32
	var aZ, fl, fm, an, a0, g9, ha, hb, a1, fn, fo, a2, fp, fq, a3, fr int32
	var fs, ft, ao, ap int32
	var hc, hd int64
	_, _, _, _, _ = fz, gz, gC, g8, hb
	bP = 0
	fu = m.G0
	b = fu - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	bQ = m.G1
	hc = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hd
	if l3 == bP {
		goto J
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto e
	}
	if aq == 0 {
		goto J
	}
	bR = l1 + l2<<2
	switch l2 {
	case 0:
		goto aC
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto aD
	default:
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar + 60525
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar + 24710
	fx = m.G10
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_Format(m, fy, ar+98279, b+48)
	a = m.M
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a2 == 0 {
		goto l
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fp {
		goto l
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fq
	if fq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a3 == 0 {
		goto m
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fr {
		goto m
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fs
	if fs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
m:
	ft = m.G1
	Fn9448(m, ft+60437, 444, ft+741)
	a = m.M
	ao = 0
	ap = b
g:
	m.G0 = ap + 144
	return ao
e:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a1 == 0 {
		goto f
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fn {
		goto f
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fo
	if fo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	a0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a0 + 60525
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0 + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a0 + 24710
	g9 = m.G10
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, a0+98279, b+80)
	a = m.M
	goto e
aF:
	an = L + 2
	goto b
aG:
	an = L + 3
	goto b
aH:
	an = l2 + bd
	goto b
h:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	N = *(*int32)(unsafe.Add(a, uint32(b)+128))
	b1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b1 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b1 + 1
aI:
	z = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fH
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	b2 = 0
	c = m.Env.PyObject_VectorcallMethod(m, fJ, b+112, int32(-2147483646), b2)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b3 {
		goto M
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b4
	if b4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
M:
	if c != 0 {
		goto aJ
	}
	n = b2
	o = b
	p = 446
a:
	fe = m.G1
	Fn9448(m, fe+60437, p, fe+741)
	a = m.M
	al = 0
	am = n
	y = o
aK:
	if am == 0 {
		goto n
	}
	ff = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ff {
		goto n
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fg
	if fg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
n:
	aX = *(*int32)(unsafe.Add(a, uint32(y)+128))
	if aX == 0 {
		goto o
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fh {
		goto o
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fi
	if fi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
o:
	aY = *(*int32)(unsafe.Add(a, uint32(y)+132))
	if aY == 0 {
		goto p
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fj {
		goto p
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fk
	if fk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
p:
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+136))
	if aZ == 0 {
		ao = al
		ap = y
		goto g
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fl {
		ao = al
		ap = y
		goto g
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fm
	if fm != 0 {
		ao = al
		ap = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	ao = al
	ap = y
	goto g
N:
	bY = 3
	bZ = l2 & bY
	if bZ == bY {
		bf = l2
		goto aL
	}
	bc = b + 128 + l2<<2
	bd = 0
aM:
	fC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if fC == 0 {
		goto aH
	}
	be = bd + 1
	if bZ^be != 3 {
		bc = bc + 4
		bd = be
		goto aM
	}
	bf = l2 + be
aL:
	if uint32(l2) < 3 {
		goto h
	}
	K = b + 128 + bf<<2
	L = bf
aN:
	fD = *(*int32)(unsafe.Add(a, uint32(K)))
	if fD == 0 {
		an = L
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if fE != 0 {
		goto aO
	}
	an = L + 1
	goto b
aC:
	bb = 0
	fA = m.G1
	fB = Fn9537(m, l3, bR, b+112, bb, b+128, l2, aq, fA+60525, bb)
	a = m.M
	if fB < bb {
		goto e
	}
	goto N
J:
	if l2 != 3 {
		goto aE
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bV {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bV + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bW {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bW + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bX {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bX + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ba
	goto h
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bU + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a6
	a7 = 0
	fv = m.G1
	fw = Fn9537(m, l3, bR, b+112, a7, b+128, l2, aq, fv+60525, a7)
	a = m.M
	if fw < a7 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto N
L:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bT {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bT + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a5
	goto K
aD:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bS {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bS + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a4
	goto L
aO:
	fF = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if fF == 0 {
		goto aF
	}
	fG = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if fG == 0 {
		goto aG
	}
	b0 = L + 4
	if b0 != 3 {
		K = K + 16
		L = b0
		goto aN
	}
	goto h
aJ:
	b5 = 0
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[140])))
	fM = m.Env.PyObject_SetItem(m, z, fL, c)
	a = m.M
	if b5 <= fM {
		goto aV
	}
	bC = b5
	bD = c
	bE = 0
	bF = 446
O:
	eN = 0
	eO = bC
	eP = bD
	eQ = bE
	eR = bF
aW:
	eS = eN
	eT = eO
	eU = eP
	eV = eQ
	eW = eR
	eX = 0
aX:
	aM = 0
	bG = eS
	bH = aM
	bI = eT
	aN = eU
	bJ = eV
	bK = aM
	bL = eW
	bM = aM
	bN = aM
	bO = eX
aY:
	eY = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eY {
		goto P
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eZ
	if eZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
P:
	if bJ == 0 {
		C = bG
		D = bH
		E = bI
		F = bK
		G = bL
		H = bM
		I = bN
		J = bO
		goto q
	}
	aO = bG
	aP = bH
	aQ = bI
	aR = bJ
	aS = bK
	aT = bL
	aU = bM
	aV = bN
	aW = bO
aZ:
	e0 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e0 {
		C = aO
		D = aP
		E = aQ
		F = aS
		G = aT
		H = aU
		I = aV
		J = aW
		goto q
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e1
	if e1 != 0 {
		C = aO
		D = aP
		E = aQ
		F = aS
		G = aT
		H = aU
		I = aV
		J = aW
		goto q
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	C = aO
	D = aP
	E = aQ
	F = aS
	G = aT
	H = aU
	I = aV
	J = aW
q:
	if C == 0 {
		goto r
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e2 {
		goto r
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e3
	if e3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	if J == 0 {
		goto s
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e4 {
		goto s
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e5
	if e5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	if F == 0 {
		goto t
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e6 {
		goto t
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e7
	if e7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
t:
	if H == 0 {
		goto u
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e8 {
		goto u
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e9
	if e9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	if I == 0 {
		goto v
	}
	fa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fa {
		goto v
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fb
	if fb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	if D == 0 {
		n = E
		o = b
		p = G
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fc {
		n = E
		o = b
		p = G
		goto a
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fd
	if fd != 0 {
		n = E
		o = b
		p = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = E
	o = b
	p = G
	goto a
aV:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T + 1
	if T == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	fN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fO = m.G17
	if fN != fO {
		goto a0
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		A = c
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b6 + 1
	A = c
Q:
	b8 = 0
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[141])))
	fR = m.Env.PyObject_SetItem(m, z, fQ, A)
	a = m.M
	if b8 <= fR {
		goto a1
	}
	bC = c
	bD = A
	bE = b8
	bF = 447
	goto O
a0:
	b7 = m.Env.PyObject_Str(m, c)
	a = m.M
	if b7 != 0 {
		A = b7
		goto Q
	}
	n = c
	o = b
	p = 447
	goto a
a1:
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b9 {
		goto R
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ca
	if ca != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	cb = *(*int32)(unsafe.Add(a, uint32(z)+4))
	fS = m.G9
	fT = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[142])))
	if cb == fS {
		goto a2
	}
	fU = m.G28
	if cb != fU {
		goto a3
	}
a2:
	fV = Fn9573(m, z, cc)
	a = m.M
	f = fV
a4:
	if f == 0 {
		goto S
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cd + 1
a5:
	fX = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[143])))
	fY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if cf == 0 {
		goto a6
	}
	fZ = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	O = fZ
a7:
	if O != 0 {
		goto a8
	}
	U = 0
	aO = f
	aP = U
	aQ = c
	aR = f
	aS = U
	aT = 448
	aU = U
	aV = U
	aW = U
	goto aZ
a3:
	fW = m.Env.PyObject_GetItem(m, z, cc)
	a = m.M
	f = fW
	goto a4
S:
	n = c
	o = b
	p = 448
	goto a
a6:
	f0 = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	O = f0
	goto a7
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	as = m.Env.PyObject_VectorcallMethod(m, f2, b+112, int32(-2147483646), int32(0))
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cg {
		goto T
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ch
	if ch != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	ci = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
U:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto V
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	if as == 0 {
		goto S
	}
	cm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cm {
		goto W
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cn
	if cn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
W:
	f3 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[145])))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if cp == 0 {
		goto a9
	}
	f5 = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, c, co)
	a = m.M
	P = f5
ba:
	if P != 0 {
		goto bb
	}
	n = c
	o = b
	p = 449
	goto a
a9:
	f6 = m.Env.PyObject_GetAttr(m, c, co)
	a = m.M
	P = f6
	goto ba
bb:
	cq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cq {
		goto X
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cr
	if cr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	f7 = m.G5
	e = m.Env.PyDict_New(m)
	a = m.M
	if P != f7 {
		goto bc
	}
	if e != 0 {
		goto bd
	}
	n = c
	o = b
	p = 450
	goto a
x:
	bC = c
	bD = e
	bE = bA
	bF = bB
	goto O
Y:
	if ak == 0 {
		goto y
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eL {
		goto y
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eM
	if eM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
y:
	bG = eE
	bH = eF
	bI = c
	aN = e
	bJ = eG
	bK = eH
	bL = eI
	bM = eJ
	bN = eK
	bO = j
	goto aY
Z:
	eC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eC {
		goto aa
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eD
	if eD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aa:
	eE = eu
	eF = ev
	ak = ex
	eG = ey
	eH = ez
	eI = eA
	eJ = eB
	eK = ew
	goto Y
z:
	aj = 0
	et = 455
	if i == aj {
		eE = aH
		eF = aj
		ak = h
		eG = aI
		eH = aJ
		eI = et
		eJ = aK
		eK = aj
		goto Y
	}
	eu = aH
	ev = aj
	ew = aj
	ex = h
	ey = aI
	ez = aJ
	eA = et
	eB = aK
	aL = i
	goto Z
i:
	aH = aE
	aI = 0
	aJ = aF
	aK = aG
	goto z
ab:
	eo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eo {
		goto ac
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ep
	if ep != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	g5 = Fn9540(m)
	a = m.M
	if g5 != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = en
	eq = m.G1
	if B != 0 {
		goto bf
	}
	er = 24710
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eq + er
	g6 = m.G25
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_Format(m, g7, eq+49421, b+32)
	a = m.M
be:
	es = 0
	aH = es
	aI = B
	aJ = 0
	aK = es
	goto z
c:
	em = 0
	eu = ae
	ev = af
	ew = ag
	ex = s
	ey = ah
	ez = em
	eA = ai
	eB = em
	aL = r
	goto Z
ad:
	aD = 0
	ae = aD
	af = aD
	ag = aD
	ah = aD
	ai = 453
	goto c
ae:
	ae = ei
	af = 0
	ag = ej
	ah = ek
	ai = el
	goto c
af:
	ei = ef
	ej = eg
	ek = 0
	el = eh
	goto ae
ag:
	ee = 0
	ei = ee
	ej = aC
	ek = ee
	el = bt
	goto ae
ah:
	ef = v
	eg = aC
	eh = 454
	goto af
d:
	ea = m.G5
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < eb {
		ed = ea
		goto bh
	}
	ec = m.G5
	*(*int32)(unsafe.Add(a, uint32(ec))) = eb + 1
	ed = ec
bh:
	al = ed
	am = c
	y = b
	goto aK
ai:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
bc:
	if e != 0 {
		goto bi
	}
	n = c
	o = b
	p = 453
	goto a
bd:
	cs = 0
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[145])))
	ga = m.Env.PyObject_SetItem(m, z, f9, e)
	a = m.M
	if !(cs <= ga) {
		bA = cs
		bB = 450
		goto x
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ct {
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cu
	if cu == 0 {
		goto ai
	}
	goto d
bi:
	gb = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[145])))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cw == 0 {
		goto bj
	}
	gd = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, c, cv)
	a = m.M
	g = gd
bk:
	bg = 455
	at = 0
	if g == at {
		bA = at
		bB = bg
		goto x
	}
	cx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gf = m.G20
	if cx == gf {
		goto bl
	}
	gg = m.G21
	if cx != gg {
		goto bm
	}
bl:
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	if cy <= 1073741823 {
		goto bn
	}
	ay = 0
	j = g
	V = 0
A:
	cD = b + 116
	cE = 0
	h = cE
	q = ay
	i = cE
B:
	if V != 0 {
		goto bo
	}
	gj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gk = m.G20
	cF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gj != gk {
		goto bp
	}
	if cF <= q {
		goto j
	}
	gl = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(gl+q<<2)))
	cG = *(*int32)(unsafe.Add(a, uint32(bi)))
	if cG < 1073741824 {
		bk = bi
		cI = cG
		goto aj
	}
	bl = bi
ak:
	d = bl
	az = q + 1
bq:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gt = m.G21
	if cU == gt {
		goto br
	}
	gu = m.G20
	if cU != gu {
		goto bs
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cV != 2 {
		W = cV
		goto al
	}
	cW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cX {
		cY = cW
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cX + 1
	gv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cY = gv
bt:
	bn = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if cZ <= 1073741823 {
		c5 = cZ
		c6 = aA
		bq = bn
		goto am
	}
	X = aA
	Y = bn
an:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c7 {
		r = X
		s = Y
		goto k
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c8
	if c8 == 0 {
		df = d
		dg = X
		dh = Y
		goto ao
	}
	r = X
	s = Y
k:
	if i == 0 {
		goto C
	}
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < di {
		goto C
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dj
	if dj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if h == 0 {
		goto D
	}
	dk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dk {
		goto D
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dl
	if dl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	dm = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[146])))
	bs = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[147])))
	gH = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, gG, bs, gH)
	a = m.M
	if aa == 0 {
		goto bu
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dn {
		t = aa
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dn + 1
	t = aa
ap:
	gL = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[148])))
	gM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(gM)+72))
	if dr == 0 {
		goto bv
	}
	gN = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, t, dq)
	a = m.M
	u = gN
bw:
	bt = 453
	if u != 0 {
		goto bx
	}
	ef = 0
	eg = t
	eh = bt
	goto af
bj:
	ge = m.Env.PyObject_GetAttr(m, c, cv)
	a = m.M
	g = ge
	goto bk
aq:
	if 1073741823 < bh {
		ay = av
		j = aw
		V = ax
		goto A
	}
	cC = bh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cC
	if cC != 0 {
		ay = av
		j = aw
		V = ax
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ay = av
	j = aw
	V = ax
	goto A
bm:
	au = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if au != 0 {
		goto by
	}
	eN = g
	eO = c
	eP = e
	eQ = at
	eR = bg
	goto aW
bn:
	cz = cy + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cz
	cA = 0
	bh = cz
	av = cA
	aw = g
	ax = cA
	goto aq
by:
	gh = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(gh)+112))
	if cB == 0 {
		eS = g
		eT = c
		eU = e
		eV = at
		eW = bg
		eX = au
		goto aX
	}
	gi = *(*int32)(unsafe.Add(a, uint32(g)))
	bh = gi
	av = -1
	aw = au
	ax = cB
	goto aq
j:
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cL {
		goto ar
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	if cM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ar:
	if i == 0 {
		goto E
	}
	cN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cN {
		goto E
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cO
	if cO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	if h == 0 {
		goto F
	}
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cP {
		goto F
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	cR = 0
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[145])))
	gs = m.Env.PyObject_SetItem(m, z, gr, e)
	a = m.M
	if cR <= gs {
		goto bz
	}
	bA = cR
	bB = 453
	goto x
bo:
	cJ = m.T0[V].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if cJ != 0 {
		d = cJ
		az = q
		goto bq
	}
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto j
	}
	gm = m.G22
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = Fn9470(m, cK, gn)
	a = m.M
	if gp != 0 {
		goto bA
	}
	bm = 0
	aE = bm
	aF = bm
	aG = bm
	goto i
aj:
	*(*int32)(unsafe.Add(a, uint32(bk))) = cI + 1
	bl = bk
	goto ak
bp:
	if cF <= q {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j+16+q<<2)))
	cH = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cH {
		bl = bj
		goto ak
	}
	bk = bj
	cI = cH
	goto aj
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
bz:
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		goto d
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT != 0 {
		goto d
	}
	goto ai
ao:
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	r = dg
	s = dh
	goto k
bB:
	da = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < da {
		goto as
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if db != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	gD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	br = *(*int32)(unsafe.Add(a, uint32(gD)+112))
	B = m.T0[br].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if B != 0 {
		goto bC
	}
	en = 0
	goto ab
at:
	c9 = 0
	aE = d
	aF = c9
	aG = c9
	goto i
bs:
	k = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if k != 0 {
		goto bB
	}
	goto at
am:
	*(*int32)(unsafe.Add(a, uint32(bq))) = c5 + 1
	X = c6
	Y = bq
	goto an
bD:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	c3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = c3 + 1
bE:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741824 <= c4 {
		X = aB
		Y = bp
		goto an
	}
	c5 = c4
	c6 = aB
	bq = bp
	goto am
al:
	if W < 3 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gw = m.G1
	gx = m.G25
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_Format(m, gy, gw+98363, b)
	a = m.M
	goto at
br:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c0 == 2 {
		goto bD
	}
	W = c0
	goto al
bF:
	bo = 0
	if !(bo <= W) {
		aE = d
		aF = bo
		aG = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	c1 = m.G1
	if W != 0 {
		goto bG
	}
	c2 = 24710
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c1 + c2
	gA = m.G25
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = m.Env.PyErr_Format(m, gB, c1+49421, b+16)
	a = m.M
	aE = d
	aF = bo
	aG = 0
	goto i
bG:
	c2 = 98896
	goto bH
bC:
	Z = m.T0[br].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if Z == 0 {
		en = 1
		goto ab
	}
	dc = 0
	gE = m.T0[br].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	gF = Fn9538(m, gE)
	a = m.M
	if gF < dc {
		aH = dc
		aI = B
		aJ = Z
		aK = k
		goto z
	}
	dd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dd {
		r = B
		s = Z
		goto k
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = de
	if de != 0 {
		r = B
		s = Z
		goto k
	}
	df = k
	dg = B
	dh = Z
	goto ao
bu:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto bI
	}
	gI = m.G11
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_GivenExceptionMatches(m, do, gJ)
	a = m.M
	if gK == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	dp = Fn9455(m, bs)
	a = m.M
	if dp == 0 {
		goto ad
	}
	t = dp
	goto ap
bv:
	gO = m.Env.PyObject_GetAttr(m, t, dq)
	a = m.M
	u = gO
	goto bw
bx:
	ds = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ds {
		goto au
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dt
	if dt != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
au:
	gP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gQ = m.G43
	if gP == gQ {
		goto bJ
	}
	ab = u
	dy = -2147483647
	Q = 0
	dz = cD
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	dA = 0
	l = Fn9439(m, ab, dz, dy, dA)
	a = m.M
	if Q == dA {
		goto G
	}
	dB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dB {
		goto G
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dC
	if dC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
G:
	dD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dD {
		goto av
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dE
	if dE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
av:
	aC = 0
	if l == aC {
		goto ag
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dF {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dF + 1
bL:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dG
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	v = m.Env.PyObject_VectorcallMethod(m, gS, b+112, int32(-2147483647), dG)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dH {
		goto H
	}
	bw = dH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	if bw != 0 {
		dJ = bw
		goto bM
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dI {
		goto H
	}
	dJ = dI
bM:
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dK
	if dK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	if v == 0 {
		goto ag
	}
	dL = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[146])))
	bx = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[147])))
	gU = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, gT, bx, gU)
	a = m.M
	if ac == 0 {
		goto bN
	}
	dM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dM {
		w = ac
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dM + 1
	w = ac
aw:
	gY = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[148])))
	gZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(gZ)+72))
	if dQ == 0 {
		goto bO
	}
	g0 = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, w, dP)
	a = m.M
	x = g0
bP:
	if x != 0 {
		goto bQ
	}
	ae = v
	af = w
	ag = aC
	ah = 0
	ai = 454
	goto c
bJ:
	bu = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(u)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < du {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = du + 1
bR:
	dv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dv {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dv + 1
bS:
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dw {
		goto ax
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dx
	if dx != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ax:
	ab = bu
	dy = 2
	Q = bv
	dz = b + 112
	goto bK
bN:
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto bT
	}
	gV = m.G11
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_GivenExceptionMatches(m, dN, gW)
	a = m.M
	if gX == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bT:
	dO = Fn9455(m, bx)
	a = m.M
	if dO == 0 {
		goto ah
	}
	w = dO
	goto aw
bO:
	g1 = m.Env.PyObject_GetAttr(m, w, dP)
	a = m.M
	x = g1
	goto bP
bQ:
	dR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dR {
		goto ay
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dS
	if dS != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ay:
	g2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	g3 = m.G43
	if g2 == g3 {
		goto bU
	}
	R = 0
	dX = -2147483647
	ad = x
	dY = cD
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	dZ = 0
	S = Fn9439(m, ad, dY, dX, dZ)
	a = m.M
	if R == dZ {
		goto I
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d0 {
		goto I
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d1
	if d1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
I:
	d2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d2 {
		goto az
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d3
	if d3 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
az:
	d4 = 0
	if S != 0 {
		goto bW
	}
	d5 = 0
	ae = v
	af = d4
	ag = d5
	ah = d5
	ai = 454
	goto c
bU:
	by = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dT {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dT + 1
bX:
	dU = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dU {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dU + 1
bY:
	dV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dV {
		goto aA
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dW
	if dW != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aA:
	R = bz
	dX = 2
	ad = by
	dY = b + 112
	goto bV
bW:
	g4 = m.Env.PyDict_SetItem(m, e, v, S)
	a = m.M
	if g4 != 0 {
		ae = v
		af = d4
		ag = 0
		ah = S
		ai = bt
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d6 {
		goto aB
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d7
	if d7 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aB:
	d8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d8 {
		h = s
		q = az
		i = r
		goto B
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d9
	if d9 != 0 {
		h = s
		q = az
		i = r
		goto B
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	h = s
	q = az
	i = r
	goto B
bf:
	er = 98896
	goto bg
}
