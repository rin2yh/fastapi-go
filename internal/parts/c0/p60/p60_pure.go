//go:build !arm64 && !amd64

package p60

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p59"
	"unsafe"
)

func Fn406(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, d, e, k, l, f, c, n, g, o, p, h, i int32
	b = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	n = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = g + 1
c:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	return c
a:
	Fn369(m, b)
	a = m.M
	h = 0
	Fn369(m, h)
	a = m.M
	i = m.G1
	Fn389(m, i+105666, 6085, i+2451)
	a = m.M
	return h
}
func Fn753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 86309
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aW + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW + 125401
	fJ = m.G10
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, aW+124823, c)
	a = m.M
b:
	fm = m.G1
	Fn389(m, fm+86290, 3232, fm+2451)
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
	Fn389(m, cg+86290, 3239, cg+2451)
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
	fC = Fn526(m, l3, l1+l2<<2, c+56, bh, c+52, l2, bf, fB+86309, bh)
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
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aU + 86309
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aU + 3254
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aU + 125401
	fD = m.G10
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_Format(m, fE, aU+124823, c+32)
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
	i = Fn627(m, K, ac)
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
	Fn389(m, e7+86290, bd, e7+2451)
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
	Fn389(m, e0+86290, bQ, e0+2451)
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
	cA = Fn597(m, b, f4)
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
	t = Fn395(m, ai, d, bq)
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
	l = Fn627(m, k, aj)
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
	cM = Fn560(m, b, gt)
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
	g = Fn400(m, ap, cZ, c0)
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
	cU = Fn411(m, bk)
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
	dd = Fn424(m, gX)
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
	s = Fn395(m, d, ag, dl)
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
	hF = Fn422(m, e, o, 0)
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
func Fn897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aE + 23205
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aE + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aE + 30796
	e2 = m.G10
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = m.Env.PyErr_Format(m, e3, aE+124823, b+32)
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
	Fn389(m, eR+23180, 5940, eR+2451)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ + 23205
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ + 30796
	hb = m.G10
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, aZ+124823, b+64)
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
	bZ = Fn401(m, o, fd)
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
	Fn389(m, eC+23180, h, eC+2451)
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
	e6 = Fn526(m, l3, bO, b+96, a7, b+88, l2, aD, e5+23205, a7)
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
	e1 = Fn526(m, l3, bO, b+96, a4, b+88, l2, aD, e0+23205, a4)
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
	am = Fn400(m, fh, b+100, -2147483647)
	a = m.M
	if am == bb {
		aV = bb
		aW = b0
		goto q
	}
	an = 0
	Fn402(m, am, an, an)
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
	ca = Fn597(m, o, U)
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
	ch = Fn627(m, o, aF)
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
	as = Fn400(m, ar, cP, cO)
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
	r = Fn400(m, at, c1, c0)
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
	d6 = Fn627(m, o, ax)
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
	cy = Fn411(m, bh)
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
	cC = Fn411(m, bi)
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
	bp = Fn539(m, au)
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
	bu = Fn539(m, aw)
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
	gk = Fn726(m, bv, aI)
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
	x = Fn762(m, dM+916652, e, gA)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dO + 30862
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gC
	gD = m.G10
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_Format(m, gE, dO+30561, b+16)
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
	ha = m.Env.PyErr_Format(m, g9, g7+82676, b)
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
	Fn1374(m, gN+112979, 510, gN+2848)
	a = m.M
	S = b
	T = J
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cc + 113061
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cc + 125401
	ic = m.G10
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, cc+124823, b+128)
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
	ig = *(*int64)(unsafe.Add(a, uint32(gP)+uint32(_consts[24])))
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
	gR = Fn1500(m, l3, l1+l2<<2, b+160, c, b+156, c3, cd, gQ+113061, 1)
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
	Fn1374(m, gg+112979, cQ, gg+2848)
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
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[25])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aY + 113061
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aY + 125401
	gS = m.G10
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, aY+124823, b)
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
	fP = 30796
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fO + fP
	h9 = m.G25
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_Format(m, ia, fO+60307, b+112)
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
	g5 = m.Env.PyErr_Format(m, g4, g2+124907, b+80)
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
	dz = 30796
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dy + dz
	g6 = m.G25
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_Format(m, g7, dy+60307, b+96)
	a = m.M
	V = ci
	W = f
	X = k
	Y = N
	Z = l
	goto c
be:
	dz = 125401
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
	m.Env.PyErr_SetString(m, h3, h1+51312)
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
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[25])))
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
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[26])))
	I = Fn1361(m, hP)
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
	ht = m.Env.PyErr_Format(m, hs, hq+124907, b+32)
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
	em = 30796
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = el + em
	hu = m.G25
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, el+60307, b+48)
	a = m.M
	bc = g
	bd = ct
	goto h
bH:
	em = 125401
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
	hB = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[27])))
	cx = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[26])))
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
	eN = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[28])))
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
	F = Fn1366(m, ak, eW, eV)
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
	eM = Fn1377(m, cx)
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
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = an
	fs = m.Env.PyObject_VectorcallMethod(m, hZ, b+160, int32(-2147483645), int32(0))
	a = m.M
	Fn1343(m, d)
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
	e7 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[30])))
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
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[31])))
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
	an = Fn1366(m, am, fl, fk)
	a = m.M
	Fn1343(m, cE)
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
	fJ = 30796
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fI + fJ
	h5 = m.G25
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = m.Env.PyErr_Format(m, h6, fI+60307, b+64)
	a = m.M
	bc = cH
	bd = H
	goto h
b3:
	fJ = 125401
	goto b4
a2:
	fP = 125401
	goto a3
}
func Fn6778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, dU, dV, dW, dX, aR, aS int64
	var dY, b, as, dZ, W, aT, at, aU, au, aV, av, aW, aw, aX, d0, d1 int32
	var ax, aY, ay, aZ, az, a0, aA, a1, X, d2, d3, d4, d5, d6, a2, a3 int32
	var aB, a4, aC, d7, a5, a6, aD, z, A, d8, d9, ea, eb, a7, a8, ec int32
	var ed, ee, c, a9, ef, ba, eg, eh, bb, ei, bc, ej, ek, r, el, em int32
	var bd, be, u, en, bf, bg, eo, bh, e, ep, bi, bj, v, bk, bl, bm int32
	var Y, eq, w, bn, er, Z, aE, bo, bp, bq, br, L, B, bs, bt, bu int32
	var N, bv, bw, bx, by, bz, bA, bB, bC, bD, aa, es, aF, x, et, bE int32
	var aG, bF, aH, bG, eu, y, g, h, ev, ew, ex, bH, ey, bI, ez, eA int32
	var i, bJ, eB, eC, eD, eE, eF, bK, eG, eH, bL, eI, aI, bM, eJ, eK int32
	var eL, eM, eN, bN, bO, bP, eO, eP, aJ, eQ, eR, eS, eT, bQ, eU, bR int32
	var eV, eW, t, eX, eY, eZ, bS, bT, bU, e0, e1, aK, e2, e3, bV, e4 int32
	var bW, e5, e6, f, e7, bX, e8, e9, bY, aL, fa, bZ, b0, fb, fc, fd int32
	var fe, ff, fg, fh, fi, b1, b2, fj, j, b3, b4, b5, fk, b6, fl, b7 int32
	var fm, fn, b8, fo, b9, ca, fp, cb, fq, cc, fr, fs, p, ft, fu, fv int32
	var fw, fx, cd, fy, ce, cf, cg, fz, fA, ch, fB, ci, fC, fD, O, fE int32
	var fF, cj, fG, ck, fH, cl, fI, cm, fJ, cn, fK, fL, fM, fN, co, fO int32
	var cp, fP, cq, fQ, fR, cr, P, cs, ct, cu, cv, cw, cx, fS, cy, fT int32
	var cz, fU, fV, fW, cA, fX, fY, fZ, f0, C, cB, cC, cD, cE, aM, Q int32
	var R, cF, f1, cG, f2, f3, k, l, ab, cH, cI, s, aN, ac, cJ, cK int32
	var cL, D, E, F, G, f4, cM, f5, f6, f7, cN, f8, f9, ga, gb, q int32
	var cO, cP, cQ, cR, gc, gd, ge, gf, gg, aO, cS, cT, gh, aP, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, ad, c3, c4, c5, c6, c7, c8, c9, da int32
	var db, d, gi, gj, gk, gl, dc, dd, de, gm, H, gn, gp, df, S, dg int32
	var dh, di, dj, dk, dl, dm, dn, ae, do, dp, dq, dr, af, ds, dt, n int32
	var o, ag, du, dv, I, J, ah, dw, dx, ai, dy, dz, dA, T, K, dB int32
	var dC, aj, dD, dE, ak, dF, dG, al, dH, dI, am, dJ, dK, U, an, gq int32
	var gr, gs, ao, dL, dM, ap, dN, dO, aq, dP, dQ, ar, dR, dS, dT, V int32
	var gt float64
	_, _ = d4, gs
	aQ = 0
	dY = m.G0
	b = dY - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aQ
	as = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dZ
	dU = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dV
	if l3 == 0 {
		goto L
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto g
	}
	if W == 0 {
		goto L
	}
	aT = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	case 4:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 99865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 30796
	d2 = m.G10
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_Format(m, d3, X+124823, b)
	a = m.M
h:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ap == 0 {
		goto k
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dN {
		goto k
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dO
	if dO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
k:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aq == 0 {
		goto l
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dP {
		goto l
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dQ
	if dQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar == 0 {
		goto m
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dR {
		goto m
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dS
	if dS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
m:
	dT = m.G1
	Fn6553(m, dT+99435, 586, dT+2799)
	a = m.M
	V = 0
i:
	m.G0 = b + 128
	return V
g:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ao == 0 {
		goto h
	}
	dL = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dL {
		goto h
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dM
	if dM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 99865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 30796
	gq = m.G10
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = m.Env.PyErr_Format(m, gr, an+124823, b+32)
	a = m.M
	goto g
ax:
	U = A + 2
	goto d
ay:
	U = A + 3
	goto d
j:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a9
	ef = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < ba {
		goto az
	}
	eg = m.G5
	*(*int32)(unsafe.Add(a, uint32(eg))) = ba + 1
az:
	eh = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[35])))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ei)+72))
	if bc == 0 {
		goto aA
	}
	ej = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, c, bb)
	a = m.M
	r = ej
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	el = m.G5
	if r != 0 {
		goto aC
	}
	I = el
	J = 593
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ah == 0 {
		goto n
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dw {
		goto n
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dx
	if dx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
n:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ai == 0 {
		goto o
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dy {
		goto o
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dz
	if dz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
o:
	dA = m.G1
	Fn6553(m, dA+99435, J, dA+2799)
	a = m.M
	T = I
	K = 0
P:
	dB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dB {
		goto Q
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dC
	if dC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aj == 0 {
		goto p
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dD {
		goto p
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dE
	if dE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
p:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ak == 0 {
		goto q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dF {
		goto q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dG
	if dG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	al = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if al == 0 {
		goto r
	}
	dH = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dH {
		goto r
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dI
	if dI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
r:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am == 0 {
		V = K
		goto i
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dJ {
		V = K
		goto i
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dK
	if dK != 0 {
		V = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	V = K
	goto i
R:
	a2 = 0
	a3 = (a2 - l2) & 3
	if a3 == a2 {
		aD = l2
		goto aD
	}
	aB = b + 96 + l2<<2
	a4 = a3
	aC = l2
aE:
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if d7 == 0 {
		U = aC
		goto d
	}
	a5 = aC + 1
	a6 = a4 + -1
	if a6 != 0 {
		aB = aB + 4
		a4 = a6
		aC = a5
		goto aE
	}
	aD = a5
aD:
	if uint32(l2+-1) < 3 {
		goto j
	}
	z = b + 96 + aD<<2
	A = aD
aF:
	d8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if d8 == 0 {
		U = A
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if d9 != 0 {
		goto aG
	}
	U = A + 1
	goto d
au:
	d5 = m.G1
	d6 = Fn6710(m, l3, aT, b+64, b+96, l2, W, d5+99865)
	a = m.M
	if d6 < 0 {
		goto g
	}
	goto R
L:
	if l2 != 4 {
		goto aw
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aY {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aY + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aZ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aZ + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a0 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a1 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a1 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	goto j
M:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aX {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aX + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
	d0 = m.G1
	d1 = Fn6710(m, l3, aT, b+64, b+96, l2, W, d0+99865)
	a = m.M
	if d1 < 0 {
		goto g
	}
	if 3 < uint32(l2) {
		goto j
	}
	goto R
N:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aW {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aW + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
	goto M
O:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aV {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aV + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	goto N
av:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aU {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aU + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	goto O
aG:
	ea = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if ea == 0 {
		goto ax
	}
	eb = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if eb == 0 {
		goto ay
	}
	a7 = 4
	a8 = A + a7
	if a8 != a7 {
		z = z + 16
		A = a8
		goto aF
	}
	goto j
aA:
	ek = m.Env.PyObject_GetAttr(m, c, bb)
	a = m.M
	r = ek
	goto aB
aC:
	em = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	be = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[36])))
	u = m.Env.X_PyType_Lookup(m, bd, be)
	a = m.M
	if u == 0 {
		goto aP
	}
	en = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(en)+136))
	if bf != 0 {
		goto aQ
	}
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		e = u
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bg + 1
	e = u
S:
	ep = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[37])))
	v = m.Env.X_PyType_Lookup(m, bi, bj)
	a = m.M
	if v == 0 {
		goto aR
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+136))
	if bl != 0 {
		goto aS
	}
	bm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bm {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bm + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	w = v
	bn = bk
aU:
	er = m.G43
	if bn == er {
		goto aV
	}
	L = w
	B = 0
	bs = b + 68
	bt = -2147483648
aW:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	N = Fn6546(m, L, bs, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N
	if B == bu {
		goto s
	}
	bv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bv {
		goto s
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bw
	if bw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	bx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bx {
		goto T
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = by
	if by != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bz
	if N == bz {
		goto t
	}
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		goto U
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bB
	if bB != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto V
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	aF = es
aX:
	x = *(*int32)(unsafe.Add(a, uint32(aF)))
	if x == 0 {
		goto aY
	}
	et = m.G5
	if x != et {
		goto aZ
	}
aY:
	bE = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if bE != 0 {
		aF = bE
		goto aX
	}
	aG = 0
	y = aG
	g = aG
	h = aG
a0:
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[38])))
	if ew == 0 {
		goto u
	}
	ex = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[39])))
	ey = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if bI == 0 {
		goto a1
	}
	ez = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, c, bH)
	a = m.M
	i = ez
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	bJ = 594
	eB = m.G5
	if i == 0 {
		k = bJ
		l = eB
		goto a
	}
	eC = m.G31
	if i == eC {
		goto W
	}
	eD = m.G30
	if i == eD {
		goto W
	}
	eE = m.G5
	if i != eE {
		goto a3
	}
W:
	eF = m.G31
	bN = base.B2i32(i == eF)
a4:
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bO {
		goto X
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bP
	if bP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if bN != 0 {
		goto a5
	}
	eO = m.G23
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	aJ = 0
	Fn6588(m, eP, aJ, aJ, aJ)
	a = m.M
	eQ = m.G5
	k = bJ
	l = eQ
a:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ab == 0 {
		goto v
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cH {
		goto v
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cI
	if cI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	s = l
	aN = k
Y:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ac == 0 {
		goto w
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cJ {
		goto w
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cK
	if cK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
w:
	cL = m.G1
	Fn6553(m, cL+99435, aN, cL+2799)
	a = m.M
	Fn6713(m, aa, b+120, b+124, b+116)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if G == 0 {
		goto x
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(f4)+64))
	if cM != 0 {
		goto a6
	}
	f5 = m.Env.PyObject_Call(m, e, G, int32(0))
	a = m.M
	q = f5
Z:
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cO {
		goto aa
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cP
	if cP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cQ {
		goto ab
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cR
	if cR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	if q == 0 {
		goto x
	}
	gc = m.G31
	if q == gc {
		goto ac
	}
	gd = m.G30
	if q == gd {
		goto ac
	}
	ge = m.G5
	if q != ge {
		goto a7
	}
ac:
	gf = m.G31
	aO = base.B2i32(q == gf)
a8:
	cS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cS {
		goto ad
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cT
	if cT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	if aO < 0 {
		goto x
	}
	if aO != 0 {
		goto a9
	}
	gh = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn6583(m, gh, D, E, F)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
x:
	dn = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = y
	if ae == 0 {
		goto y
	}
	do = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < do {
		goto y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dp
	if dp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	if h == 0 {
		goto z
	}
	dq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dq {
		goto z
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dr
	if dr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	af = 593
	if g == 0 {
		n = s
		o = af
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ds {
		n = s
		o = af
		goto b
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dt
	if dt != 0 {
		n = s
		o = af
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = s
	o = af
b:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ag == 0 {
		I = n
		J = o
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < du {
		I = n
		J = o
		goto e
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dv
	if dv != 0 {
		I = n
		J = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	I = n
	J = o
	goto e
c:
	gi = m.G31
	if d == gi {
		goto ae
	}
	gj = m.G30
	if d == gj {
		goto ae
	}
	gk = m.G5
	if d != gk {
		goto ba
	}
ae:
	gl = m.G31
	dd = base.B2i32(d == gl)
bb:
	if dd == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < de {
		H = d
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = de + 1
	gm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	H = gm
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[36])))
	df = 0
	S = m.Env.PyObject_VectorcallMethod(m, gp, b+64, int32(-2147483644), df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	if H == df {
		goto A
	}
	dg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dg {
		goto A
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dh
	if dh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if S != 0 {
		goto bd
	}
	I = d
	J = 603
	goto e
ag:
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
	d = da
	goto c
B:
	cF = *(*int32)(unsafe.Add(a, uint32(Q)))
	f1 = m.G5
	if 1073741823 < cF {
		k = R
		l = f1
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cG
	f2 = m.G5
	if cG != 0 {
		k = R
		l = f2
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	f3 = m.G5
	k = R
	l = f3
	goto a
be:
	k = 600
	l = O
	goto a
C:
	n = aM
	o = 593
	goto b
u:
	e3 = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[40])))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(e4)+72))
	if bW == 0 {
		goto bf
	}
	e5 = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, c, bV)
	a = m.M
	f = e5
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	e7 = m.G5
	if f != 0 {
		goto bh
	}
	k = 596
	l = e7
	goto a
aP:
	eL = m.G4
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	m.Env.PyErr_SetObject(m, eM, be)
	a = m.M
	eN = m.G5
	aM = eN
	goto C
aQ:
	eo = m.G5
	bh = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, u, r, bd)
	a = m.M
	if bh == 0 {
		aM = eo
		goto C
	}
	e = bh
	goto S
t:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	eI = m.G5
	aI = 593
	if 1073741823 < bL {
		n = eI
		o = aI
		goto b
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	eJ = m.G5
	if bM != 0 {
		n = eJ
		o = aI
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	eK = m.G5
	n = eK
	o = aI
	goto b
aR:
	eG = m.G4
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	m.Env.PyErr_SetObject(m, eH, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto t
aS:
	Y = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, v, r, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	if Y == 0 {
		goto t
	}
	eq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	w = Y
	bn = eq
	goto aU
aV:
	Z = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bo {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bo + 1
bi:
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bp {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bp + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bq {
		goto ah
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = br
	if br != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	L = Z
	B = aE
	bs = b + 64
	bt = 1
	goto aW
aZ:
	bF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bF {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bF + 1
bk:
	aH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bG {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bG + 1
bl:
	eu = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	y = x
	g = eu
	h = aH
	goto a0
a1:
	eA = m.Env.PyObject_GetAttr(m, c, bH)
	a = m.M
	i = eA
	goto a2
a3:
	bK = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bK {
		bN = bK
		goto a4
	}
	Q = i
	R = 594
	goto B
a5:
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[38])))
	if eS == 0 {
		goto u
	}
	eT = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[40])))
	eU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if bR == 0 {
		goto bm
	}
	eV = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	t = eV
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	eX = m.G5
	if t != 0 {
		goto bo
	}
	k = 595
	l = eX
	goto a
bm:
	eW = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	t = eW
	goto bn
bo:
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[41])))
	bS = Fn6779(m, t, eZ)
	a = m.M
	if !(0 <= bS) {
		Q = t
		R = 595
		goto B
	}
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bT {
		goto ai
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bU
	if bU != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if bS != 0 {
		goto u
	}
	e0 = m.G23
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	aK = 0
	Fn6588(m, e1, aK, aK, aK)
	a = m.M
	e2 = m.G5
	k = 595
	l = e2
	goto a
bf:
	e6 = m.Env.PyObject_GetAttr(m, c, bV)
	a = m.M
	f = e6
	goto bg
bh:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e8 = m.G36
	e9 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[42])))
	if bX != e8 {
		goto bp
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aL&1 == 0 {
		goto bq
	}
	fa = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	j = fa
f:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	if j != 0 {
		goto br
	}
	Q = f
	R = 596
	goto B
bs:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bZ != 0 {
		goto bt
	}
	b2 = b1
bu:
	fj = m.Env.PyLong_FromLong(m, b2+-1)
	a = m.M
	j = fj
	goto f
bp:
	fg = m.G35
	if bX != fg {
		goto bv
	}
	gt = *(*float64)(unsafe.Add(a, uint32(f)+8))
	fh = m.Env.PyFloat_FromDouble(m, base.F64_add(gt, float64(-1)))
	a = m.M
	j = fh
	goto f
bq:
	bZ = aL & 2
	b0 = int32(uint32(aL) >> 3)
	if b0 == 1 {
		goto bs
	}
	if b0 != 2 {
		goto bw
	}
	dW = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	dX = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	aR = dW<<30 | dX
	if bZ != 0 {
		goto bx
	}
	aS = aR
by:
	fb = m.Env.PyLong_FromLongLong(m, aS+-1)
	a = m.M
	j = fb
	goto f
bw:
	fc = m.G36
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+48))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	ff = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, f, bY)
	a = m.M
	j = ff
	goto f
bx:
	aS = 0 - aR
	goto by
bv:
	fi = m.Env.PyNumber_InPlaceSubtract(m, f, bY)
	a = m.M
	j = fi
	goto f
bt:
	b2 = 0 - b1
	goto bu
br:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b3 {
		goto aj
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	if b4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aj:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b5
	fk = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[40])))
	fl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fl)+76))
	if b7 == b5 {
		goto bz
	}
	fm = m.T0[b7].(func(*base.Module, int32, int32, int32) int32)(m, c, b6, j)
	a = m.M
	b8 = fm
bA:
	fo = m.G5
	if 0 <= b8 {
		goto bB
	}
	k = 596
	l = fo
	goto a
bz:
	fn = m.Env.PyObject_SetAttr(m, c, b6, j)
	a = m.M
	b8 = fn
	goto bA
bB:
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		goto ak
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	fp = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[40])))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if cc == 0 {
		goto bC
	}
	fr = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, c, cb)
	a = m.M
	p = fr
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	ft = m.G5
	if p != 0 {
		goto bE
	}
	s = ft
	aN = 597
	goto Y
bC:
	fs = m.Env.PyObject_GetAttr(m, c, cb)
	a = m.M
	p = fs
	goto bD
bE:
	fu = m.G31
	if p == fu {
		goto al
	}
	fv = m.G30
	if p == fv {
		goto al
	}
	fw = m.G5
	if p != fw {
		goto bF
	}
al:
	fx = m.G31
	ce = base.B2i32(p == fx)
bG:
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cf {
		goto am
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cg
	if cg != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fz = m.G5
	if ce != 0 {
		P = fz
		goto an
	}
	fA = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[39])))
	fB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if ci == 0 {
		goto bH
	}
	fC = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, c, ch)
	a = m.M
	O = fC
bI:
	fE = m.G5
	if O != 0 {
		goto bJ
	}
	s = fE
	aN = 598
	goto Y
bF:
	cd = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	fy = m.G5
	if 0 <= cd {
		ce = cd
		goto bG
	}
	k = 597
	l = fy
	goto a
an:
	if h == 0 {
		goto D
	}
	cs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cs {
		goto D
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ct
	if ct != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	if y == 0 {
		goto E
	}
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cu {
		goto E
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cv
	if cv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	if g == 0 {
		goto F
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		goto F
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cx
	if cx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	fS = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[43])))
	fT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(fT)+64))
	if cz != 0 {
		goto bK
	}
	fU = m.Env.PyObject_Call(m, e, cy, int32(0))
	a = m.M
	C = fU
ao:
	cB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cB {
		goto ap
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cC
	if cC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ap:
	if C == 0 {
		aM = P
		goto C
	}
	cD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cD {
		d = P
		goto c
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cE
	if cE != 0 {
		d = P
		goto c
	}
	da = P
	db = C
	goto ag
bH:
	fD = m.Env.PyObject_GetAttr(m, c, ch)
	a = m.M
	O = fD
	goto bI
bJ:
	fF = m.G5
	cj = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < cj {
		goto aq
	}
	fG = m.G5
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = ck
	if ck != 0 {
		goto aq
	}
	fH = m.G5
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
aq:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	fI = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[39])))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fJ)+76))
	if cn == cl {
		goto bL
	}
	fK = m.G5
	fL = m.T0[cn].(func(*base.Module, int32, int32, int32) int32)(m, c, cm, fK)
	a = m.M
	co = fL
bM:
	if 0 <= co {
		goto bN
	}
	k = 599
	l = O
	goto a
bL:
	fM = m.G5
	fN = m.Env.PyObject_SetAttr(m, c, cm, fM)
	a = m.M
	co = fN
	goto bM
bN:
	fO = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[44])))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fP)+76))
	if cq == 0 {
		goto bO
	}
	fQ = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, c, cp, 0)
	a = m.M
	cr = fQ
bP:
	if cr < 0 {
		goto be
	}
	P = O
	goto an
bO:
	fR = m.Env.PyObject_SetAttr(m, c, cp, int32(0))
	a = m.M
	cr = fR
	goto bP
bK:
	fV = m.G1
	fW = m.Env.Py_EnterRecursiveCall(m, fV+19531)
	a = m.M
	if fW != 0 {
		goto ar
	}
	cA = m.T0[cz].(func(*base.Module, int32, int32, int32) int32)(m, e, cy, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cA != 0 {
		C = cA
		goto ao
	}
	fX = m.Env.PyErr_Occurred(m)
	a = m.M
	if fX != 0 {
		goto ar
	}
	fY = m.G1
	fZ = m.G12
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	m.Env.PyErr_SetString(m, f0, fY+56327)
	a = m.M
ar:
	C = 0
	goto ao
a6:
	f6 = m.G1
	f7 = m.Env.Py_EnterRecursiveCall(m, f6+19531)
	a = m.M
	if f7 != 0 {
		goto as
	}
	cN = m.T0[cM].(func(*base.Module, int32, int32, int32) int32)(m, e, G, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cN != 0 {
		q = cN
		goto Z
	}
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 != 0 {
		goto as
	}
	f9 = m.G1
	ga = m.G12
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	m.Env.PyErr_SetString(m, gb, f9+56327)
	a = m.M
as:
	q = 0
	goto Z
a7:
	gg = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	aO = gg
	goto a8
a9:
	if D == 0 {
		goto G
	}
	cU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cU {
		goto G
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cV
	if cV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cW
	if E == cW {
		goto H
	}
	cX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cX {
		goto H
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cY
	if cY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cZ
	if F == cZ {
		goto I
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c0 {
		goto I
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c1
	if c1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	c2 = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	ad = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = y
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c3
	if ad == c3 {
		goto J
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c4 {
		goto J
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c5
	if c5 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
J:
	if h == 0 {
		goto K
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c6 {
		goto K
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c7
	if c7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	if g == 0 {
		d = s
		goto c
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c8 {
		d = s
		goto c
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c9
	if c9 != 0 {
		d = s
		goto c
	}
	da = s
	db = g
	goto ag
ba:
	dc = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= dc {
		dd = dc
		goto bb
	}
	n = d
	o = 602
	goto b
af:
	dk = m.G5
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < dl {
		T = d
		K = dk
		goto P
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = dl + 1
	T = d
	K = dm
	goto P
bd:
	di = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < di {
		goto at
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dj
	if dj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto af
}
func Fn7943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bM, e9, b, fa, bn, bo, bN, fb, fc, T, aN, fd, fe, ff, aO, bO int32
	var c, fg, bP, fh, bQ, fi, aP, fj, fk, fl, bR, bS, fm, n, o, fn int32
	var fo, fp, fq, bT, bU, bV, bW, bX, bp, fr, bY, fs, bZ, ft, fu, fv int32
	var fw, b0, bq, fx, b1, fy, b2, fz, fA, J, fB, b3, fC, b4, fD, fE int32
	var i, b5, b6, b7, fF, fG, b8, br, fH, b9, ca, fI, fJ, fK, fL, fM int32
	var fN, fO, fP, cb, cc, fQ, j, cd, ce, fR, cf, fS, cg, fT, fU, K int32
	var ch, fV, ci, fW, cj, fX, fY, ck, cl, cm, cn, co, cp, fZ, cq, f0 int32
	var cr, f1, f2, L, f3, cs, f4, ct, f5, f6, p, cu, cv, f7, cw, cx int32
	var f8, f9, ga, cy, gb, cz, aQ, cA, cB, cC, gc, cD, gd, cE, ge, gf int32
	var N, gg, cF, gh, cG, gi, gj, q, aR, cH, cI, cJ, aS, gk, gl, l int32
	var cK, bs, cL, cM, cN, gm, gn, gp, cO, cP, cQ, gq, bt, aT, cR, h int32
	var gr, cS, gs, cT, gt, gu, O, gv, cU, gw, cV, gx, gy, r, aU, cW int32
	var cX, cY, bu, gz, gA, aV, cZ, bv, c0, c1, c2, c3, c4, bw, c5, c6 int32
	var gB, bx, am, by, c7, gC, s, c8, c9, da, db, dc, gD, gE, aW, dd int32
	var de, df, dg, dh, gF, gG, aX, bz, di, t, e, gH, dj, gI, dk, gJ int32
	var gK, X, dl, dm, gL, dn, gM, bA, gN, an, do, dp, gO, gP, gQ, dq int32
	var P, gR, dr, ds, dt, du, gS, gT, gU, gV, gW, gX, gY, u, dv, dw int32
	var gZ, g0, bB, bC, dx, dy, dz, dA, Y, ao, dB, dC, dD, d, dE, dF int32
	var dG, dH, g1, dI, g2, dJ, g3, g4, k, dK, g5, g6, dL, dM, dN, aY int32
	var g7, dO, g8, bD, aZ, a0, a1, dP, g, a2, ap, v, Q, g9, ha, dQ int32
	var hb, bE, dR, bF, dS, bG, dT, bH, dU, dV, hc, hd, he, dW, dX, dY int32
	var hf, dZ, hg, d0, hh, hi, d1, f, a3, d2, d3, hj, d4, hk, d5, hl int32
	var hm, R, bI, d6, hn, d7, ho, d8, hp, hq, U, d9, ea, eb, ec, ed int32
	var ee, hr, ef, hs, eg, ht, hu, S, bJ, eh, hv, ei, hw, ej, hx, hy int32
	var V, ek, el, em, hz, en, eo, ep, hA, hB, a4, eq, er, es, et, eu int32
	var ev, hC, hD, a5, ew, ex, ey, ez, eA, eB, a6, a7, a8, eC, eD, eE int32
	var eF, bK, bL, eG, a9, ba, bb, bc, eH, bd, eI, eJ, eK, eL, eM, eN int32
	var Z, aa, ab, ac, ad, ae, af, eO, eP, aq, w, x, y, z, A, B int32
	var C, eQ, eR, ar, as, at, au, av, aw, be, bf, bg, bh, bi, bj, bk int32
	var bl, eS, eT, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, eU, eV, ag, ah, eW, D, E, F, G, H, I, eX, ai, W, aj int32
	var ak, al, eY, eZ, e0, e1, e2, e3, bm, e4, e5, e6, aL, aM int32
	var hE, hF, hG, e7, e8 int64
	var hH, hI float64
	_, _ = ff, fl
	bM = 0
	e9 = m.G0
	b = e9 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bM
	fa = m.G1
	hE = *(*int64)(unsafe.Add(a, uint32(fa)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hE
	if l3 == bM {
		goto D
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bn < 0 {
		goto c
	}
	if bn == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aP + 74971
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aP + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP + 125401
	fj = m.G10
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, aP+124823, b)
	a = m.M
c:
	e6 = m.G1
	Fn7794(m, e6+74900, 306, e6+729)
	a = m.M
	aL = b
	aM = 0
g:
	m.G0 = aL + 64
	return aM
F:
	o = 0
	if n != 0 {
		goto aw
	}
	ag = 0
	ah = 314
d:
	eW = 0
	D = eW
	E = b
	F = eW
	G = ag
	H = o
	I = ah
a:
	eX = m.G1
	Fn7794(m, eX+74900, I, eX+729)
	a = m.M
	ai = D
	W = E
	aj = F
	ak = G
	al = H
G:
	if aj == 0 {
		goto m
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eY {
		goto m
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eZ
	if eZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
m:
	if ai == 0 {
		goto n
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < e0 {
		goto n
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = e1
	if e1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	if ak == 0 {
		goto o
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e2 {
		goto o
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e3
	if e3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
o:
	bm = *(*int32)(unsafe.Add(a, uint32(W)+52))
	if bm == 0 {
		aL = W
		aM = al
		goto g
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < e4 {
		aL = W
		aM = al
		goto g
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = e5
	if e5 != 0 {
		aL = W
		aM = al
		goto g
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aL = W
	aM = al
	goto g
ax:
	fm = m.Env.PyObject_GetAttr(m, c, bP)
	a = m.M
	n = fm
	goto F
ay:
	if T == 0 {
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bR {
		goto c
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bS
	if bS != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto c
p:
	fg = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[46])))
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if bQ == 0 {
		goto ax
	}
	fi = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, c, bP)
	a = m.M
	n = fi
	goto F
D:
	if l2 != 1 {
		goto av
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bO = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bO {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bO + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	c = aO
	goto p
E:
	fb = m.G1
	fc = Fn7905(m, l3, l1+l2<<2, b+56, b+52, l2, bn, fb+74971)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if fc < 0 {
		goto ay
	}
	if l2 != 0 {
		c = T
		goto p
	}
	if T != 0 {
		c = T
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 74971
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aN + 125401
	fd = m.G10
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, aN+124823, b+32)
	a = m.M
	goto c
au:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bN {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = bN + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo
	goto E
aw:
	fn = m.G31
	if n == fn {
		goto H
	}
	fo = m.G30
	if n == fo {
		goto H
	}
	fp = m.G5
	if n != fp {
		goto aB
	}
H:
	fq = m.G31
	bV = base.B2i32(n == fq)
aC:
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bW {
		goto I
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bX
	if bX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	if bV == 0 {
		goto aD
	}
	bp = 0
	a6 = bp
	a7 = bp
	a8 = bp
J:
	eC = m.G5
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < eD {
		ai = a6
		W = b
		aj = a7
		ak = a8
		al = eC
		goto G
	}
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(eE))) = eD + 1
	ai = a6
	W = b
	aj = a7
	ak = a8
	al = eE
	goto G
q:
	eU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eU {
		D = aE
		E = aF
		F = aG
		G = aH
		H = aI
		I = aJ
		goto a
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eV
	if eV != 0 {
		D = aE
		E = aF
		F = aG
		G = aH
		H = aI
		I = aJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	D = aE
	E = aF
	F = aG
	G = aH
	H = aI
	I = aJ
	goto a
h:
	if aD == 0 {
		D = ax
		E = ay
		F = az
		G = aA
		H = aB
		I = aC
		goto a
	}
	aE = ax
	aF = ay
	aG = az
	aH = aA
	aI = aB
	aJ = aC
	aK = aD
	goto q
K:
	eS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eS {
		ax = be
		ay = bf
		az = bg
		aA = bh
		aB = bi
		aC = bj
		aD = bl
		goto h
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eT
	if eT != 0 {
		ax = be
		ay = bf
		az = bg
		aA = bh
		aB = bi
		aC = bj
		aD = bl
		goto h
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	ax = be
	ay = bf
	az = bg
	aA = bh
	aB = bi
	aC = bj
	aD = bl
	goto h
i:
	if av == 0 {
		ax = ar
		ay = b
		az = as
		aA = at
		aB = o
		aC = au
		aD = aw
		goto h
	}
	be = ar
	bf = b
	bg = as
	bh = at
	bi = o
	bj = au
	bk = av
	bl = aw
	goto K
b:
	eQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eQ {
		ar = w
		as = y
		at = z
		au = A
		av = B
		aw = C
		goto i
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eR
	if eR != 0 {
		ar = w
		as = y
		at = z
		au = A
		av = B
		aw = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	ar = w
	as = y
	at = z
	au = A
	av = B
	aw = C
	goto i
L:
	aq = 0
	w = aq
	x = eO
	y = aq
	z = aq
	A = eP
	B = aq
	C = aq
	goto b
e:
	if aa == 0 {
		ar = Z
		as = ab
		at = ac
		au = ad
		av = ae
		aw = af
		goto i
	}
	w = Z
	x = aa
	y = ab
	z = ac
	A = ad
	B = ae
	C = af
	goto b
M:
	eL = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eL {
		goto N
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eM
	if eM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
N:
	eN = 0
	Z = eH
	aa = eI
	ab = eJ
	ac = 0
	ad = eK
	ae = eN
	af = eN
	goto e
j:
	eH = a9
	bd = ba
	eI = 0
	eJ = bb
	eK = bc
	goto M
aB:
	bT = 0
	bU = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if bT <= bU {
		bV = bU
		goto aC
	}
	a9 = 0
	ba = n
	bb = bT
	bc = 314
	goto j
r:
	eG = 0
	a9 = eG
	ba = bK
	bb = eG
	bc = bL
	goto j
O:
	D = 0
	E = b
	F = h
	G = eF
	H = o
	I = 319
	goto a
aD:
	fr = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[46])))
	fs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(fs)+76))
	if bZ == 0 {
		goto aE
	}
	ft = m.G31
	fu = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, c, bY, ft)
	a = m.M
	b0 = fu
aF:
	bq = 0
	if bq <= b0 {
		goto aG
	}
	ag = bq
	ah = 315
	goto d
aE:
	fv = m.G31
	fw = m.Env.PyObject_SetAttr(m, c, bY, fv)
	a = m.M
	b0 = fw
	goto aF
aG:
	fx = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[47])))
	fy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if b2 == 0 {
		goto aH
	}
	fz = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, c, b1)
	a = m.M
	J = fz
aI:
	if J != 0 {
		goto aJ
	}
	ag = bq
	ah = 316
	goto d
aH:
	fA = m.Env.PyObject_GetAttr(m, c, b1)
	a = m.M
	J = fA
	goto aI
aJ:
	fB = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[48])))
	fC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fC)+72))
	if b4 == 0 {
		goto aK
	}
	fD = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, J, b3)
	a = m.M
	i = fD
aL:
	if i != 0 {
		goto aM
	}
	bK = J
	bL = 316
	goto r
aK:
	fE = m.Env.PyObject_GetAttr(m, J, b3)
	a = m.M
	i = fE
	goto aL
aM:
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		goto P
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b6
	if b6 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
P:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fF = m.G36
	fG = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[49])))
	if b7 != fF {
		goto aN
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if br&1 == 0 {
		goto aO
	}
	fH = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	j = fH
f:
	if j != 0 {
		goto aP
	}
	eO = i
	eP = 316
	goto L
aQ:
	cb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if b9 != 0 {
		goto aR
	}
	cc = cb
aS:
	fQ = m.Env.PyLong_FromLong(m, cc+-1)
	a = m.M
	j = fQ
	goto f
aN:
	fN = m.G35
	if b7 != fN {
		goto aT
	}
	hH = *(*float64)(unsafe.Add(a, uint32(i)+8))
	fO = m.Env.PyFloat_FromDouble(m, base.F64_add(hH, float64(-1)))
	a = m.M
	j = fO
	goto f
aO:
	b9 = br & 2
	ca = int32(uint32(br) >> 3)
	if ca == 1 {
		goto aQ
	}
	if ca != 2 {
		goto aU
	}
	hF = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	hG = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	e7 = hF<<30 | hG
	if b9 != 0 {
		goto aV
	}
	e8 = e7
aW:
	fI = m.Env.PyLong_FromLongLong(m, e8+-1)
	a = m.M
	j = fI
	goto f
aU:
	fJ = m.G36
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+48))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	fM = m.T0[fL].(func(*base.Module, int32, int32) int32)(m, i, b8)
	a = m.M
	j = fM
	goto f
aV:
	e8 = 0 - e7
	goto aW
aT:
	fP = m.Env.PyNumber_InPlaceSubtract(m, i, b8)
	a = m.M
	j = fP
	goto f
aR:
	cc = 0 - cb
	goto aS
aP:
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cd {
		goto Q
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ce
	if ce != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	fR = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[47])))
	fS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if cg == 0 {
		goto aX
	}
	fT = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, c, cf)
	a = m.M
	K = fT
aY:
	ch = 316
	if K == 0 {
		bK = j
		bL = ch
		goto r
	}
	fV = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[48])))
	fW = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(fW)+76))
	if cj == 0 {
		goto aZ
	}
	fX = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, K, ci, j)
	a = m.M
	ck = fX
a0:
	cl = 0
	if cl <= ck {
		goto a1
	}
	eH = 0
	bd = j
	eI = K
	eJ = cl
	eK = ch
	goto M
aX:
	fU = m.Env.PyObject_GetAttr(m, c, cf)
	a = m.M
	K = fU
	goto aY
aZ:
	fY = m.Env.PyObject_SetAttr(m, K, ci, j)
	a = m.M
	ck = fY
	goto a0
a1:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto R
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cn
	if cn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	co = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < co {
		goto S
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cp
	if cp != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
S:
	fZ = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[47])))
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if cr == 0 {
		goto a2
	}
	f1 = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, c, cq)
	a = m.M
	L = f1
a3:
	if L != 0 {
		goto a4
	}
	ag = 0
	ah = 317
	goto d
a2:
	f2 = m.Env.PyObject_GetAttr(m, c, cq)
	a = m.M
	L = f2
	goto a3
a4:
	f3 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[48])))
	f4 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if ct == 0 {
		goto a5
	}
	f5 = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, L, cs)
	a = m.M
	p = f5
a6:
	if p != 0 {
		goto a7
	}
	eO = L
	eP = 317
	goto L
a5:
	f6 = m.Env.PyObject_GetAttr(m, L, cs)
	a = m.M
	p = f6
	goto a6
a7:
	cu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cu {
		goto T
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cv
	if cv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
T:
	f7 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[50])))
	if p != cw {
		goto a8
	}
	aQ = 1
s:
	cA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cA {
		goto U
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cB
	if cB != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	if aQ != 0 {
		goto a9
	}
	cC = 0
	t = cC
	e = cC
t:
	gH = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[51])))
	gI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if dk == 0 {
		goto ba
	}
	gJ = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, c, dj)
	a = m.M
	X = gJ
bb:
	if X != 0 {
		goto bc
	}
	D = t
	E = b
	F = e
	G = 0
	H = o
	I = 323
	goto a
a8:
	cx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f8 = m.G36
	if cx == f8 {
		f9 = *(*int32)(unsafe.Add(a, uint32(p)+8))
		aQ = f9 & 1
		goto s
	}
	ga = m.G35
	if cx == ga {
		hI = *(*float64)(unsafe.Add(a, uint32(p)+8))
		aQ = base.F64_eq(hI, float64(0))
		goto s
	}
	cy = 0
	gb = m.Env.PyObject_RichCompare(m, p, cw, int32(2))
	a = m.M
	cz = Fn7930(m, gb)
	a = m.M
	if cy <= cz {
		aQ = cz
		goto s
	}
	a9 = 0
	ba = p
	bb = cy
	bc = 317
	goto j
a9:
	gc = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[47])))
	gd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gd)+72))
	if cE == 0 {
		goto bd
	}
	ge = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, c, cD)
	a = m.M
	N = ge
be:
	if N != 0 {
		goto bf
	}
	ag = 0
	ah = 318
	goto d
bd:
	gf = m.Env.PyObject_GetAttr(m, c, cD)
	a = m.M
	N = gf
	goto be
bf:
	gg = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[52])))
	gh = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(gh)+72))
	if cG == 0 {
		goto bg
	}
	gi = m.T0[cG].(func(*base.Module, int32, int32) int32)(m, N, cF)
	a = m.M
	q = gi
bh:
	if q != 0 {
		goto bi
	}
	aR = 0
	be = aR
	bf = b
	bg = aR
	bh = aR
	bi = o
	bj = 318
	bk = N
	bl = aR
	goto K
bg:
	gj = m.Env.PyObject_GetAttr(m, N, cF)
	a = m.M
	q = gj
	goto bh
bi:
	cH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cH {
		goto V
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cI
	if cI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
V:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cJ {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cJ + 1
bj:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	l = m.Env.PyObject_VectorcallMethod(m, gl, b+56, int32(-2147483647), aS)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cK {
		goto u
	}
	bs = cK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs != 0 {
		cM = bs
		goto bk
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cL {
		goto u
	}
	cM = cL
bk:
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	if l == 0 {
		ag = aS
		ah = 318
		goto d
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gn = m.G20
	if gm != gn {
		goto W
	}
	gp = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, l)
	a = m.M
	if gp == 0 {
		goto W
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l)))
	if cO <= 1073741823 {
		goto bl
	}
	h = l
v:
	gr = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[47])))
	gs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if cT == 0 {
		goto bm
	}
	gt = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, c, cS)
	a = m.M
	O = gt
bn:
	if O == 0 {
		eF = aS
		goto O
	}
	gv = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[52])))
	gw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(gw)+72))
	if cV == 0 {
		goto bo
	}
	gx = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, O, cU)
	a = m.M
	r = gx
bp:
	if r != 0 {
		goto bq
	}
	aU = 0
	w = aU
	x = O
	y = h
	z = aU
	A = 319
	B = aU
	C = aU
	goto b
X:
	if 1073741823 < bt {
		h = aT
		goto v
	}
	cR = bt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cR
	if cR != 0 {
		h = aT
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = aT
	goto v
W:
	cQ = m.Env.PySequence_List(m, l)
	a = m.M
	if cQ != 0 {
		goto br
	}
	bK = l
	bL = 318
	goto r
bl:
	cP = cO + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = cP
	bt = cP
	aT = l
	goto X
br:
	gq = *(*int32)(unsafe.Add(a, uint32(l)))
	bt = gq
	aT = cQ
	goto X
bm:
	gu = m.Env.PyObject_GetAttr(m, c, cS)
	a = m.M
	O = gu
	goto bn
bo:
	gy = m.Env.PyObject_GetAttr(m, O, cU)
	a = m.M
	r = gy
	goto bp
bq:
	cW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cW {
		goto Y
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cX
	if cX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	cY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cY {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cY + 1
bs:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bu
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	aV = m.Env.PyObject_VectorcallMethod(m, gA, b+56, int32(-2147483647), bu)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cZ {
		goto w
	}
	bv = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bv
	if bv != 0 {
		c1 = bv
		goto bt
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c0 {
		goto w
	}
	c1 = c0
bt:
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c2
	if c2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
w:
	if aV == 0 {
		eF = bu
		goto O
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < c3 {
		goto Z
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = c4
	if c4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
Z:
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		c6 = bw
		goto bu
	}
	c5 = bw + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = c5
	c6 = c5
bu:
	gB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= gB {
		goto bv
	}
	aX = 0
	bz = c6
bw:
	if 1073741823 < bz {
		t = aX
		e = h
		goto t
	}
	di = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = di
	if di != 0 {
		t = aX
		e = h
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = aX
	e = h
	goto t
bv:
	bx = 0
	am = bx
	by = bx
	c7 = bx
bx:
	gC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	s = *(*int32)(unsafe.Add(a, uint32(gC+by)))
	c8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c8 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c8 + 1
by:
	if am == 0 {
		goto x
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c9 {
		goto x
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = da
	if da != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
x:
	db = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < db {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = db + 1
bz:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dc
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	aW = m.Env.PyObject_VectorcallMethod(m, gE, b+56, int32(-2147483647), dc)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dd {
		goto aa
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = de
	if de != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	if aW != 0 {
		goto bA
	}
	aE = s
	aF = b
	aG = h
	aH = 0
	aI = o
	aJ = 321
	aK = h
	goto q
bB:
	gG = *(*int32)(unsafe.Add(a, uint32(h)))
	aX = s
	bz = gG
	goto bw
bA:
	df = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < df {
		goto ab
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dg
	if dg != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ab:
	dh = c7 + 1
	gF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dh < gF {
		am = s
		by = by + 4
		c7 = dh
		goto bx
	}
	goto bB
ba:
	gK = m.Env.PyObject_GetAttr(m, c, dj)
	a = m.M
	X = gK
	goto bb
bc:
	dl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dl {
		goto ac
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dm
	if dm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ac:
	gL = m.G5
	if X == gL {
		a6 = t
		a7 = e
		a8 = 0
		goto J
	}
	dn = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[56])))
	bA = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[57])))
	gN = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gM, bA, gN)
	a = m.M
	if an == 0 {
		goto bC
	}
	do = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < do {
		P = an
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = do + 1
	P = an
ad:
	gR = m.G56
	dr = *(*int32)(unsafe.Add(a, uint32(gR)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+52))
	dt = *(*int32)(unsafe.Add(a, uint32(dr)+56))
	if dt == 0 {
		goto ae
	}
	du = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	if du == 0 {
		goto ae
	}
	gS = m.G56
	gT = m.T0[du].(func(*base.Module, int32, int32) int32)(m, gS, P)
	a = m.M
	u = gT
af:
	if u != 0 {
		goto bD
	}
	a9 = t
	ba = P
	bb = e
	bc = 324
	goto j
y:
	D = t
	E = b
	F = e
	G = 0
	H = o
	I = 324
	goto a
bC:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto bE
	}
	gO = m.G11
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = m.Env.PyErr_GivenExceptionMatches(m, dp, gP)
	a = m.M
	if gQ == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	dq = Fn7797(m, bA)
	a = m.M
	if dq == 0 {
		goto y
	}
	P = dq
	goto ad
ae:
	if ds == 0 {
		goto bF
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	if gU != 0 {
		gV = m.G56
		gW = Fn7798(m, gV, P)
		a = m.M
		u = gW
		goto af
	}
bF:
	gX = m.G56
	gY = Fn7799(m, gX, P)
	a = m.M
	u = gY
	goto af
bD:
	dv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dv {
		goto ag
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dw
	if dw != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ag:
	gZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g0 = m.G43
	if gZ == g0 {
		goto bG
	}
	Y = 0
	ao = u
	dB = b + 60
	dC = -2147483648
bH:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	d = Fn7787(m, ao, dB, dC)
	a = m.M
	if Y == dD {
		goto z
	}
	dE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dE {
		goto z
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dF
	if dF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
z:
	dG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dG {
		goto ah
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dH
	if dH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ah:
	if d == 0 {
		goto y
	}
	g1 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[51])))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(g2)+72))
	if dJ == 0 {
		goto bI
	}
	g3 = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, c, dI)
	a = m.M
	k = g3
bJ:
	if k != 0 {
		goto bK
	}
	D = t
	E = b
	F = e
	G = d
	H = o
	I = 325
	goto a
bG:
	bB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dx {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dx + 1
bL:
	dy = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dy {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dy + 1
bM:
	dz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dz {
		goto ai
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dA
	if dA != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	Y = bC
	ao = bB
	dB = b + 56
	dC = 1
	goto bH
bI:
	g4 = m.Env.PyObject_GetAttr(m, c, dI)
	a = m.M
	k = g4
	goto bJ
bK:
	dK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g5 = m.G20
	if dK == g5 {
		goto bN
	}
	g6 = m.G21
	if dK != g6 {
		goto bO
	}
bN:
	dL = *(*int32)(unsafe.Add(a, uint32(k)))
	if dL <= 1073741823 {
		goto bP
	}
	g = k
	a2 = 0
	ap = 0
A:
	v = t
	Q = a2
B:
	if ap != 0 {
		goto bQ
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ha = m.G20
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if g9 != ha {
		goto bR
	}
	if dQ <= Q {
		goto k
	}
	hb = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(hb+Q<<2)))
	dR = *(*int32)(unsafe.Add(a, uint32(bE)))
	if dR < 1073741824 {
		bG = bE
		dT = dR
		goto aj
	}
	bH = bE
ak:
	f = bH
	a3 = Q + 1
bS:
	if v == 0 {
		goto C
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d2 {
		goto C
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d3
	if d3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	hj = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[47])))
	hk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if d5 == 0 {
		goto bT
	}
	hl = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, c, d4)
	a = m.M
	R = hl
bU:
	bI = 326
	d6 = 0
	if R != 0 {
		goto bV
	}
	w = f
	x = g
	y = e
	z = d
	A = bI
	B = d6
	C = 0
	goto b
al:
	if 1073741823 < bD {
		g = aZ
		a2 = a0
		ap = a1
		goto A
	}
	dP = bD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dP
	if dP != 0 {
		g = aZ
		a2 = a0
		ap = a1
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = aZ
	a2 = a0
	ap = a1
	goto A
bO:
	aY = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if aY != 0 {
		goto bW
	}
	aE = t
	aF = b
	aG = e
	aH = d
	aI = o
	aJ = 325
	aK = k
	goto q
bP:
	dM = dL + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = dM
	dN = 0
	bD = dM
	aZ = k
	a0 = dN
	a1 = dN
	goto al
bW:
	g7 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(g7)+112))
	if dO == 0 {
		w = t
		x = aY
		y = e
		z = d
		A = 325
		B = 0
		C = k
		goto b
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(k)))
	bD = g8
	aZ = aY
	a0 = -1
	a1 = dO
	goto al
bX:
	eB = 0
	Z = f
	aa = g
	ab = e
	ac = d
	ad = eA
	ae = eB
	af = eB
	goto e
k:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dX {
		goto am
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dY
	if dY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
am:
	hf = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[51])))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(hg)+76))
	if d0 == 0 {
		goto bY
	}
	hh = m.T0[d0].(func(*base.Module, int32, int32, int32) int32)(m, c, dZ, d)
	a = m.M
	d1 = hh
bZ:
	if 0 <= d1 {
		a6 = v
		a7 = e
		a8 = d
		goto J
	}
	D = v
	E = b
	F = e
	G = d
	H = o
	I = 334
	goto a
bQ:
	dU = m.T0[ap].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if dU != 0 {
		f = dU
		a3 = Q
		goto bS
	}
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto k
	}
	hc = m.G22
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = Fn7829(m, dV, hd)
	a = m.M
	if he != 0 {
		goto b0
	}
	dW = 0
	w = v
	x = g
	y = e
	z = d
	A = 325
	B = dW
	C = dW
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(bG))) = dT + 1
	bH = bG
	goto ak
bR:
	if dQ <= Q {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g+16+Q<<2)))
	dS = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dS {
		bH = bF
		goto ak
	}
	bG = bF
	dT = dS
	goto aj
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bY:
	hi = m.Env.PyObject_SetAttr(m, c, dZ, d)
	a = m.M
	d1 = hi
	goto bZ
bT:
	hm = m.Env.PyObject_GetAttr(m, c, d4)
	a = m.M
	R = hm
	goto bU
bV:
	hn = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[58])))
	ho = *(*int32)(unsafe.Add(a, uint32(R)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(ho)+72))
	if d8 == 0 {
		goto b1
	}
	hp = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, R, d7)
	a = m.M
	U = hp
b2:
	if U != 0 {
		goto b3
	}
	w = f
	x = g
	y = e
	z = d
	A = bI
	B = d6
	C = R
	goto b
b1:
	hq = m.Env.PyObject_GetAttr(m, R, d7)
	a = m.M
	U = hq
	goto b2
b3:
	d9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d9 {
		goto an
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ea
	if ea != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
an:
	eb = 0
	ec = m.Env.PySequence_Contains(m, U, f)
	a = m.M
	if !(eb <= ec) {
		w = f
		x = g
		y = e
		z = d
		A = bI
		B = U
		C = eb
		goto b
	}
	ed = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ed {
		goto ao
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ee
	if ee != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ao:
	if ec != 1 {
		goto l
	}
	hr = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[47])))
	hs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if eg == 0 {
		goto b4
	}
	ht = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, c, ef)
	a = m.M
	S = ht
b5:
	bJ = 327
	eh = 0
	if S != 0 {
		goto b6
	}
	Z = f
	aa = g
	ab = e
	ac = d
	ad = bJ
	ae = 0
	af = eh
	goto e
ap:
	goto bX
l:
	eu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eu {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eu + 1
b7:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ev
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	a5 = m.Env.PyObject_VectorcallMethod(m, hD, b+56, int32(-2147483647), ev)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ew {
		goto aq
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ex
	if ex != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	if a5 != 0 {
		goto b8
	}
	eA = 330
	goto ap
b4:
	hu = m.Env.PyObject_GetAttr(m, c, ef)
	a = m.M
	S = hu
	goto b5
b6:
	hv = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[58])))
	hw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(hw)+72))
	if ej == 0 {
		goto b9
	}
	hx = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, S, ei)
	a = m.M
	V = hx
ca:
	if V != 0 {
		goto cb
	}
	Z = f
	aa = g
	ab = e
	ac = d
	ad = bJ
	ae = S
	af = eh
	goto e
b9:
	hy = m.Env.PyObject_GetAttr(m, S, ei)
	a = m.M
	V = hy
	goto ca
cb:
	ek = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ek {
		goto ar
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = el
	if el != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ar:
	em = 0
	hz = m.Env.PyObject_DelItem(m, V, f)
	a = m.M
	if !(em <= hz) {
		Z = f
		aa = g
		ab = e
		ac = d
		ad = bJ
		ae = em
		af = V
		goto e
	}
	en = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < en {
		goto as
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eo
	if eo != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
as:
	ep = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ep {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ep + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	a4 = m.Env.PyObject_VectorcallMethod(m, hB, b+56, int32(-2147483646), int32(0))
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eq {
		goto at
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = er
	if er != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
at:
	if a4 == 0 {
		eA = 328
		goto ap
	}
	es = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < es {
		goto l
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = et
	if et != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto l
b8:
	ey = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ey {
		v = f
		Q = a3
		goto B
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ez
	if ez != 0 {
		v = f
		Q = a3
		goto B
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	v = f
	Q = a3
	goto B
}
func Fn10083(m *base.Module, l0 int32) int32 {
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
	bT = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[60])))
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
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[60]))) = l0
	aA = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[61]))) = aA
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
	bY = m.Env.PyImport_AddModuleRef(m, bX+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[62]))) = bY
	if bY == 0 {
		o = aB
		goto b
	}
	bZ = m.G1
	b0 = m.Env.PyImport_AddModuleRef(m, bZ+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[63]))) = b0
	if b0 == 0 {
		o = aB
		goto b
	}
	b1 = 0
	a0 = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[60])))
	eS = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[62])))
	eT = m.Env.PyObject_SetAttrString(m, eR, a0+106005, eS)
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
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a2 + 21499
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a2 + 61814
	b3 = g + 32
	eV = m.Env.PyOS_snprintf(m, b3, int32(200), a2+92658, g)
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
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[64]))) = b5
	if b5 == a4 {
		o = a4
		goto b
	}
	a5 = 0
	b6 = m.G1
	b7 = m.Env.PyBytes_FromStringAndSize(m, b6+125401, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[65]))) = b7
	if b7 == a5 {
		o = a5
		goto b
	}
	a6 = 0
	b8 = m.G1
	b9 = m.Env.PyUnicode_FromStringAndSize(m, b8+125401, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[66]))) = b9
	if b9 == a6 {
		c = a6
		b = 1
		goto a
	}
	ao = 0
	ca = 1
	eY = m.G1
	cb = m.Env.PyUnicode_DecodeUTF8(m, eY+487008, ca, ao)
	a = m.M
	if cb == ao {
		o = ao
		goto b
	}
	eZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[67]))) = cb
	aC = 28
	a7 = ca
af:
	cc = m.G1
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(cc+486880+aC+-24))))
	cd = e0 & 63
	ce = 0
	cf = m.Env.PyUnicode_DecodeUTF8(m, cc+487008+a7, cd, ce)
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
	*(*int32)(unsafe.Add(a, uint32(e1+989796+aC))) = cg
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
	e3 = *(*int32)(unsafe.Add(a, uint32(e2+989796+a8)))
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
	*(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[68]))) = cj
	if cj == 0 {
		c = l
		b = a9
		goto a
	}
	e6 = m.G1
	ck = m.Env.PyFloat_FromDouble(m, float64(60))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[69]))) = ck
	if ck == 0 {
		c = l
		b = a9
		goto a
	}
	q = 1
	e7 = m.G1
	cl = m.Env.PyLong_FromLong(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[70]))) = cl
	if cl == 0 {
		c = l
		b = q
		goto a
	}
	e8 = m.G1
	cm = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[71]))) = cm
	if cm == 0 {
		c = l
		b = q
		goto a
	}
	e9 = m.G1
	cn = m.Env.PyLong_FromLong(m, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[72]))) = cn
	if cn == 0 {
		c = l
		b = q
		goto a
	}
	fa = m.G1
	co = m.Env.PyLong_FromLong(m, int32(256))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[73]))) = co
	if co == 0 {
		c = l
		b = q
		goto a
	}
	fb = m.G1
	cp = m.Env.PyLong_FromLong(m, int32(300))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[74]))) = cp
	if cp == 0 {
		c = l
		b = q
		goto a
	}
	fc = m.G1
	cq = m.Env.PyLong_FromLong(m, int32(512))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[75]))) = cq
	if cq == 0 {
		c = l
		b = q
		goto a
	}
	fd = m.G1
	cr = m.Env.PyLong_FromLong(m, int32(262144))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[76]))) = cr
	if cr == 0 {
		c = l
		b = q
		goto a
	}
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[77])))
	if ff == 0 {
		goto ah
	}
	ba = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[60])))
	fh = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[78])))
	fi = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[79])))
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
	fl = m.Env.PyDict_GetItemString(m, bb, fk+21499)
	a = m.M
	if fl != 0 {
		goto ai
	}
	cs = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[60])))
	fn = m.Env.PyDict_SetItemString(m, bb, cs+21499, fm)
	a = m.M
	if fn < 0 {
		goto i
	}
ai:
	ct = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[61])))
	aD = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[80])))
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
	Fn10082(m, bd)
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
	fs = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[61])))
	ft = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[80])))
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
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[60])))
	if gW == 0 {
		goto ar
	}
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[61])))
	if c^1|base.B2i32(gY == 0) != 0 {
		goto d
	}
	gZ = m.G1
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[81])))
	if aw == 0 {
		goto k
	}
	g0 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[82])))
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
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[61])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[60])))
	if aZ == 0 {
		goto e
	}
	hp = m.G1
	*(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[60]))) = 0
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
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[60])))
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
	m.Env.PyErr_SetString(m, eQ, eO+119591)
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
	fv = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[61])))
	fw = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[83])))
	fx = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[71])))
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
	fz = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[61])))
	fA = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[84])))
	fB = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[70])))
	fC = m.Env.PyDict_SetItem(m, fz, fA, fB)
	a = m.M
	if !(0 <= fC) {
		c = n
		b = 11
		goto a
	}
	bj = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[61])))
	fE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[85])))
	fF = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[72])))
	fG = m.Env.PyDict_SetItem(m, fD, fE, fF)
	a = m.M
	if !(0 <= fG) {
		c = n
		b = 16
		goto a
	}
	bk = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[61])))
	fI = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[86])))
	fJ = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[69])))
	fK = m.Env.PyDict_SetItem(m, fH, fI, fJ)
	a = m.M
	if !(0 <= fK) {
		c = n
		b = 20
		goto a
	}
	bl = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[61])))
	fM = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[87])))
	fN = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[68])))
	fO = m.Env.PyDict_SetItem(m, fL, fM, fN)
	a = m.M
	if !(0 <= fO) {
		c = n
		b = 24
		goto a
	}
	bm = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[61])))
	fQ = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[88])))
	fR = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[76])))
	fS = m.Env.PyDict_SetItem(m, fP, fQ, fR)
	a = m.M
	if !(0 <= fS) {
		c = n
		b = 28
		goto a
	}
	bn = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[61])))
	fU = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[89])))
	fV = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[73])))
	fW = m.Env.PyDict_SetItem(m, fT, fU, fV)
	a = m.M
	if !(0 <= fW) {
		c = n
		b = 30
		goto a
	}
	bo = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[61])))
	fY = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[90])))
	fZ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[75])))
	f0 = m.Env.PyDict_SetItem(m, fX, fY, fZ)
	a = m.M
	if !(0 <= f0) {
		c = n
		b = 31
		goto a
	}
	bp = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[61])))
	f2 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[91])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[74])))
	f4 = m.Env.PyDict_SetItem(m, f1, f2, f3)
	a = m.M
	if !(0 <= f4) {
		c = n
		b = 34
		goto a
	}
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[80])))
	s = Fn10084(m, f6)
	a = m.M
	if s == 0 {
		c = n
		b = 38
		goto a
	}
	f7 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[92])))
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
	e = Fn10085(m, i)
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
	f = Fn10086(m, e)
	a = m.M
	if f == 0 {
		ar = aH
		as = i
		at = 0
		au = e
		goto j
	}
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[93])))
	gb = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[94])))
	d = Fn10087(m, f, e, cW, cW, gb)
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
	gd = m.Env.PyDict_SetItemString(m, d, gc+106098, i)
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
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[80])))
	t = Fn10084(m, gf)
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
	cZ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[95])))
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
	C = Fn10088(m, X, g+36, -2147483648)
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
	c5 = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[96])))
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
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[80])))
	u = Fn10084(m, gr)
	a = m.M
	if u == bs {
		goto L
	}
	gs = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[95])))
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
	D = Fn10088(m, Y, g+36, -2147483648)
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
	dg = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[97])))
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
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[80])))
	v = Fn10084(m, gC)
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
	dk = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[95])))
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
	E = Fn10088(m, Z, g+36, -2147483648)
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
	dq = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[98])))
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
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[93])))
	F = Fn10089(m, f, gN, e, d)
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
	gP = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[61])))
	gQ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[93])))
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
	gS = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[61])))
	gT = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[99])))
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
	bH = m.Env.PyCode_NewEmpty(m, d4+997, d4+21494, b)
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
	m.Env.PyErr_SetString(m, g5, g3+21494)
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
	S = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[81])))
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
	*(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[81]))) = aV
	*(*int64)(unsafe.Add(a, uint32(ek)+uint32(_consts[82]))) = 274877906945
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
	ed = m.Env.PyCode_NewEmpty(m, ec+997, ec+21494, b)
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
	y = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[82])))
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
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[100])))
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
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[100]))) = es
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[81]))) = bO
	hh = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[82])))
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
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[82])))
	eA = hj
bc:
	hk = m.G1
	*(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[82]))) = eA + 1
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
func Fn11231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, e4, b, c, e5, e6, bx, e7, e8, e9, fa, ah, fb, by, bz, fc int32
	var ai, fd, fe, aO, C, ff, bA, aP, bB, aQ, bC, fg, o, p, q, bD int32
	var aR, bE, fh, r, fi, fj, O, P, bF, bG, aS, bH, bI, D, aj, w int32
	var ak, bJ, aT, bK, bL, bM, bN, aU, bO, bP, E, bQ, bR, fk, fl, aV int32
	var bS, bT, X, fm, fn, fo, fp, bU, bV, bW, bX, aW, bY, bZ, b0, e int32
	var b1, fq, fr, fs, ft, fu, fv, fw, fx, fy, x, b2, fz, fA, aX, b3 int32
	var b4, b5, b6, aY, b7, b8, b9, fB, fC, fD, fE, fF, fG, y, fH, ca int32
	var fI, fJ, aZ, cb, cc, cd, ce, a0, cf, cg, ch, fK, a1, z, fL, ci int32
	var Y, cj, al, ck, fM, am, an, a2, fN, cl, a3, cm, cn, Z, aa, ab int32
	var ac, co, cp, cq, ao, cr, cs, ct, ap, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, aq, cD, cE, cF, cG, cH, cI, cJ, cK, Q, fO, fP, fQ, cL int32
	var ar, cM, cN, fR, fS, as, cO, cP, fT, cQ, fU, a4, fV, cR, cS, fW int32
	var fX, fY, fZ, a5, a6, i, F, f, g, at, cT, cU, cV, au, cW, cX int32
	var cY, av, cZ, c0, a7, c1, f0, d, f1, G, f2, j, f3, f4, f5, ad int32
	var a8, a9, c2, c3, ba, bb, c4, bc, f6, bd, c5, f7, c6, be, c7, bf int32
	var bg, c8, c9, bh, da, f8, h, aw, f9, ga, db, dc, dd, R, ax, ay int32
	var gb, gc, az, de, df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, gd, H, A, ge, dt, gf, gg, gh, gi, gj, bi, du, bj, dv int32
	var gk, dw, bk, dx, gl, gm, bl, dy, S, dz, gn, dA, bm, gp, dB, gq int32
	var gr, k, dC, gs, gt, gu, gv, dD, dE, dF, dG, bn, T, dH, gw, gx int32
	var gy, gz, gA, gB, gC, bo, dI, dJ, dK, gD, gE, dL, gF, gG, gH, dM int32
	var gI, gJ, dN, gK, gL, gM, aA, dO, gN, dP, gO, gP, aB, dQ, dR, bp int32
	var dS, dT, dU, aC, dV, dW, dX, dY, dZ, aD, d0, d1, d2, aE, d3, d4 int32
	var d5, d6, d7, d8, d9, l, n, s, aF, ea, eb, ec, t, bq, gQ, ed int32
	var ee, br, ef, ae, eg, bs, eh, af, ei, ag, bt, ej, ek, el, em, aG int32
	var en, eo, ep, eq, er, es, U, aH, aI, gR, gS, aJ, et, eu, ev, ew int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, I, J int32
	var K, L, N, bu, u, B, eL, aK, eM, eN, eO, eP, eQ, eR, V, W int32
	var aL, eS, eT, aM, eU, eV, aN, eW, eX, gT, eY, eZ, e0, e1, gU, bv int32
	var gV, e2, e3 int32
	var bw, gW int64
	_, _ = gc, gS
	v = 0
	e4 = m.G0
	b = e4 - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	e5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch e5 {
	case 0:
		goto aw
	case 1:
		goto ax
	default:
		e2 = b
		e3 = v
	}
ay:
	m.G0 = e2 + 80
	return e3
R:
	gV = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	e2 = bv
	e3 = gV
	goto ay
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11061(m, l0)
	a = m.M
	bv = b
	goto R
b:
	e0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < e1 {
		goto h
	}
	gU = m.G5
	*(*int32)(unsafe.Add(a, uint32(gU))) = e1 + 1
	goto h
S:
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
	goto b
d:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aL == 0 {
		goto l
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eS {
		goto l
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eT
	if eT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aM == 0 {
		goto m
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eU {
		goto m
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eV
	if eV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aN == 0 {
		goto n
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eW {
		goto n
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eX
	if eX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
n:
	gT = *(*int32)(unsafe.Add(a, uint32(V)+88))
	if gT == 0 {
		goto h
	}
	eY = m.G1
	Fn11234(m)
	a = m.M
	Fn11032(m, eY+116409, W, eY+933)
	a = m.M
	goto h
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at == 0 {
		goto o
	}
	cT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cT {
		goto o
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cU
	if cU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
o:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cV
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if au == cV {
		goto p
	}
	cW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cW {
		goto p
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cX
	if cX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
p:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cY
	av = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if av == cY {
		goto q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cZ {
		goto q
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c0
	if c0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
q:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if c1 == a7 {
		d = a7
		goto az
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	d = f0
az:
	f1 = m.G75
	G = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = m.G76
	if d == G {
		goto r
	}
	j = *(*int32)(unsafe.Add(a, uint32(f2)))
	if d == j {
		goto r
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+84))
	if -1 < f4 {
		goto T
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if f5&64 == 0 {
		goto T
	}
	if G == 0 {
		goto aA
	}
	ad = 1
	if d == G {
		h = ad
		goto a
	}
	if d == j {
		h = ad
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if a8 != 0 {
		goto aB
	}
	a9 = d
aC:
	if a9 == 0 {
		goto aD
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(a9)+128))
	if c2 != G {
		a9 = c2
		goto aC
	}
	h = ad
a:
	aw = h
s:
	db = aw
aE:
	if db == 0 {
		goto aF
	}
r:
	dc = m.G1
	Fn11032(m, dc+116363, i, dc+933)
	a = m.M
	Fn11033(m, l1, b+68, b+64, b+72)
	a = m.M
	dd = m.Env.PyThreadState_Get(m)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ay == 0 {
		goto U
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ay)+20))
	if gb == R {
		goto U
	}
	gc = m.Env.PyException_SetTraceback(m, ay, R)
	a = m.M
U:
	az = *(*int32)(unsafe.Add(a, uint32(dd)+88))
	*(*int32)(unsafe.Add(a, uint32(dd)+88)) = ay
	if az == 0 {
		goto t
	}
	de = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < de {
		goto t
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = df
	if df != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
t:
	if ax == 0 {
		goto u
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dg {
		goto u
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dh
	if dh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
u:
	di = 253
	dj = b + 72
	dk = b + 64
	dl = b + 68
	if R == 0 {
		I = l1
		J = dl
		K = dj
		L = di
		N = dk
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dm {
		I = l1
		J = dl
		K = dj
		L = di
		N = dk
		goto f
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dn
	do = b + 72
	dp = b + 64
	dq = b + 68
	dr = 253
	if dn == 0 {
		eF = l1
		eG = dq
		eH = do
		eI = R
		eJ = dr
		eK = dp
		goto V
	}
	I = l1
	J = dq
	K = do
	L = dr
	N = dp
f:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = bu
	*(*int32)(unsafe.Add(a, uint32(J))) = bu
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	u = I
	B = L
i:
	eL = *(*int32)(unsafe.Add(a, uint32(u)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = F
	if aK == 0 {
		goto v
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eM {
		goto v
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eN
	if eN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	eO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eO {
		goto w
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eP
	if eP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if g == 0 {
		V = u
		W = B
		goto d
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eQ {
		V = u
		W = B
		goto d
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eR
	if eR != 0 {
		V = u
		W = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	V = u
	W = B
	goto d
W:
	Q = 0
	Fn11010(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	Fn11010(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	Fn11010(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	fO = m.G70
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = Fn11031(m, l1, fP)
	a = m.M
	if fQ != 0 {
		goto aG
	}
	a6 = 242
X:
	Fn11034(m, l1, cF, cK, cG)
	a = m.M
	i = a6
	F = cH
	f = cI
	g = cJ
	goto e
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = an
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = am
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = p
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aq == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cD {
		goto x
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cE
	if cE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bv = b
	goto R
Y:
	if Z == 0 {
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < co {
		goto y
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cp
	if cp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cq
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ao == cq {
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cr {
		goto z
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cs
	if cs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
z:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ct
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ap == ct {
		goto A
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cu {
		goto A
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cv
	if cv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
A:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cw
	if ab == cw {
		goto B
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cx {
		goto B
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cy
	if cy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
B:
	if aa == 0 {
		goto C
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cz {
		goto C
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA
	if cA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
C:
	if ac == 0 {
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cB {
		goto b
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cC
	if cC != 0 {
		goto b
	}
	eZ = ac
	goto S
Z:
	e = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if b0 == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	b1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b1 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b1 + 1
aJ:
	fq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fr = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gW = *(*int64)(unsafe.Add(a, uint32(c)+36))
	fw = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fw
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fv
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fu
	fx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fx
	fy = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	if x == 0 {
		goto aK
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b2 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = b2 + 1
aL:
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[102])))
	aX = m.Env.PyObject_VectorcallMethod(m, fA, b, int32(-2147483644), x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto aa
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b5 {
		goto ab
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b6
	if b6 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if aX != 0 {
		goto aM
	}
aK:
	i = 230
	F = o
	f = p
	g = q
	goto e
ax:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bw
	bX = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = bw
	bY = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bY
	if l2 != 0 {
		Z = aW
		aa = bV
		ab = bW
		ac = bX
		goto Y
	}
	cF = aW
	cG = bY
	cH = bV
	cI = bW
	cJ = bX
	cK = bZ
	goto W
aw:
	e6 = m.G5
	if l2 == e6 {
		goto aN
	}
	bx = 219
	if l2 == 0 {
		V = l1
		W = bx
		goto d
	}
	e7 = m.G1
	e8 = m.G10
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	m.Env.PyErr_SetString(m, e9, e7+79133)
	a = m.M
	V = l1
	W = bx
	goto d
aN:
	fa = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(fa)))
	if ah < 1073741824 {
		goto aO
	}
	fb = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fb
	ai = c + 24
ac:
	fd = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aO = fe
aP:
	C = *(*int32)(unsafe.Add(a, uint32(aO)))
	if C == 0 {
		goto aQ
	}
	ff = m.G5
	if C != ff {
		goto aR
	}
aQ:
	bA = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if bA != 0 {
		aO = bA
		goto aP
	}
	aP = 0
	o = aP
	p = aP
	q = aP
aS:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	aR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bE {
		r = aR
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bE + 1
	fh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	r = fh
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	fi = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fj = m.G43
	if fi == fj {
		goto aU
	}
	D = r
	aj = b + 4
	w = bD
	ak = -2147483648
D:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	aT = Fn11037(m, D, aj, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	if w == bJ {
		goto E
	}
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bK {
		goto E
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bL
	if bL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	bM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bM {
		goto ad
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bN
	if bN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if aT != 0 {
		goto aV
	}
	i = 227
	F = o
	f = p
	g = q
	goto e
aO:
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = by
	*(*int32)(unsafe.Add(a, uint32(by))) = ah + 1
	bz = c + 24
	if ah == 1073741823 {
		ai = bz
		goto ac
	}
	fc = m.G5
	*(*int32)(unsafe.Add(a, uint32(fc))) = ah + 2
	ai = bz
	goto ac
aR:
	bB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bB {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bB + 1
aW:
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bC {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bC + 1
aX:
	fg = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	o = C
	p = aQ
	q = fg
	goto aS
aU:
	O = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	P = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bF + 1
aY:
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bG {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bG + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	aS = 1
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bH {
		D = P
		aj = b
		w = O
		ak = aS
		goto D
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	if bI != 0 {
		D = P
		aj = b
		w = O
		ak = aS
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	D = P
	aj = b
	w = O
	ak = aS
	goto D
aV:
	aU = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aT
	bO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bO {
		goto ae
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = bP
	if bP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ae:
	E = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bQ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bQ + 1
a0:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	aV = m.Env.PyObject_VectorcallMethod(m, fl, b, int32(-2147483647), bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aV
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bS {
		goto af
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bT
	if bT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if aV == 0 {
		i = 228
		F = o
		f = p
		g = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fm = m.G31
	if X == fm {
		goto ag
	}
	fn = m.G30
	if X == fn {
		goto ag
	}
	fo = m.G5
	if X != fo {
		goto a1
	}
ag:
	fp = m.G31
	b0 = base.B2i32(X == fp)
	goto Z
a1:
	bU = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if 0 <= bU {
		b0 = bU
		goto Z
	}
	i = 229
	F = o
	f = p
	g = q
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fK = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a1 = fK
a2:
	z = *(*int32)(unsafe.Add(a, uint32(a1)))
	if z == 0 {
		goto a3
	}
	fL = m.G5
	if z != fL {
		goto a4
	}
a3:
	ci = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if ci != 0 {
		a1 = ci
		goto a2
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	am = Y
	an = Y
	a2 = Y
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	fN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cl = Fn11233(m, l0, fN, b+76)
	a = m.M
	if cl == 1 {
		goto aH
	}
	if cl != 0 {
		cF = am
		cG = an
		cH = o
		cI = p
		cJ = q
		cK = a2
		goto W
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cm {
		goto ah
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = cn
	if cn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	Z = am
	aa = o
	ab = p
	ac = q
	goto Y
ai:
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	goto g
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b9 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b9 + 1
a6:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fE
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	fF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fB
	fG = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	fH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fH
	if y == 0 {
		goto a7
	}
	ca = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ca {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ca + 1
a8:
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[105])))
	aZ = m.Env.PyObject_VectorcallMethod(m, fJ, b, int32(-2147483645), y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto aj
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cd {
		goto ak
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ce
	if ce != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if aZ != 0 {
		goto a9
	}
a7:
	i = 237
	F = o
	f = p
	g = q
	goto e
aM:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aX
	b7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < b7 {
		goto g
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = b8
	if b8 == 0 {
		ch = aY
		goto ai
	}
	goto g
a9:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aZ
	cf = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cf {
		goto g
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = cg
	if cg != 0 {
		goto g
	}
	ch = a0
	goto ai
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cj {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cj + 1
ba:
	al = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	ck = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ck {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ck + 1
bb:
	fM = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	am = al
	an = fM
	a2 = z
	goto a5
aG:
	cL = m.G1
	Fn11032(m, cL+116363, 242, cL+933)
	a = m.M
	Fn11033(m, l1, b+72, b+64, b+68)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cM {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cM + 1
bc:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[106])))
	as = m.Env.PyObject_VectorcallMethod(m, fS, b, int32(-2147483647), cN)
	a = m.M
	Fn11010(m, ar)
	a = m.M
	if as == 0 {
		a6 = 244
		goto X
	}
	cO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cO {
		goto al
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cP
	if cP != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
al:
	fT = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < cQ {
		goto bd
	}
	fU = m.G5
	*(*int32)(unsafe.Add(a, uint32(fU))) = cQ + 1
bd:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fV = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fV
	cR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cR {
		goto am
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = cS
	if cS != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
am:
	fW = m.Env.PyThreadState_Get(m)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn11078(m, fW, fX, fY, fZ)
	a = m.M
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = 249
	goto X
V:
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
	I = eF
	J = eG
	K = eH
	L = eJ
	N = eK
	goto f
aF:
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gd = m.G70
	if ds == 0 {
		u = l1
		B = i
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	A = *(*int32)(unsafe.Add(a, uint32(gd)))
	if H == A {
		goto F
	}
	ge = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(ge)+84))
	if dt&67108864 == 0 {
		goto be
	}
	gf = Fn11051(m, H, A)
	a = m.M
	bl = gf
an:
	if bl == 0 {
		u = l1
		B = i
		goto i
	}
F:
	dy = m.G1
	Fn11032(m, dy+116363, i, dy+933)
	a = m.M
	Fn11033(m, l1, b+72, b+64, b+68)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dz {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = dz + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	gn = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[107])))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gp = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gp)+72))
	if dB == 0 {
		goto bg
	}
	gq = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, bm, dA)
	a = m.M
	k = gq
bh:
	dC = 255
	if k != 0 {
		goto bi
	}
	l = 0
	n = dC
c:
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	if l == aF {
		goto G
	}
	ea = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ea {
		goto G
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eb
	if eb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	ec = *(*int32)(unsafe.Add(a, uint32(s)+92))
	t = *(*int32)(unsafe.Add(a, uint32(ec)))
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(ec))) = bq
	if t == bq {
		goto bj
	}
	gQ = m.G5
	if t != gQ {
		goto bk
	}
bj:
	if t == 0 {
		goto H
	}
	ed = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ed {
		goto H
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ee
	if ee != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
H:
	eh = 0
	af = eh
	ei = bq
	ag = eh
bl:
	Fn11033(m, s, b+52, b+56, b+60)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ej {
		goto ao
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ek
	if ek != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ao:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = el
	em = *(*int32)(unsafe.Add(a, uint32(s)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = ei
	if aG == el {
		goto I
	}
	en = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < en {
		goto I
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eo
	if eo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
I:
	if af == 0 {
		goto J
	}
	ep = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ep {
		goto J
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eq
	if eq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
J:
	if ag == 0 {
		goto K
	}
	er = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < er {
		goto K
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = es
	if es != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
K:
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aI == 0 {
		goto ap
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aI)+20))
	if gR == U {
		goto ap
	}
	gS = m.Env.PyException_SetTraceback(m, aI, U)
	a = m.M
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+88))
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = aI
	if aJ == 0 {
		goto L
	}
	et = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < et {
		goto L
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eu
	if eu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
L:
	if aH == 0 {
		goto M
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ev {
		goto M
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ew
	if ew != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
M:
	ex = b + 60
	ey = b + 56
	ez = b + 52
	if U == 0 {
		I = s
		J = ez
		K = ex
		L = n
		N = ey
		goto f
	}
	eA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eA {
		I = s
		J = ez
		K = ex
		L = n
		N = ey
		goto f
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eB
	eC = b + 60
	eD = b + 56
	eE = b + 52
	if eB != 0 {
		I = s
		J = eE
		K = eC
		L = n
		N = eD
		goto f
	}
	eF = s
	eG = eE
	eH = eC
	eI = U
	eJ = n
	eK = eD
	goto V
T:
	f9 = m.Env.PyErr_GivenExceptionMatches(m, d, G)
	a = m.M
	if f9 != 0 {
		goto r
	}
	ga = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	db = ga
	goto aE
aA:
	c6 = 1
	if d == j {
		h = c6
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if be == 0 {
		goto bm
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if 1 <= c7 {
		goto bn
	}
	aw = 0
	goto s
aD:
	f6 = m.G14
	if G == f6 {
		h = ad
		goto a
	}
	bd = d
bo:
	if bd == 0 {
		goto bp
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bd)+128))
	if c5 != j {
		bd = c5
		goto bo
	}
	h = ad
	goto a
aB:
	c3 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if !(1 <= c3) {
		aw = 0
		goto s
	}
	ba = a8 + 16
	bb = c3 + -1
bq:
	c4 = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = base.B2i32(c4 == G) | base.B2i32(c4 == j)
	if bc != 0 {
		h = bc
		goto a
	}
	if bb != 0 {
		ba = ba + 4
		bb = bb + -1
		goto bq
	}
	h = bc
	goto a
bp:
	f7 = m.G14
	aw = base.B2i32(j == f7)
	goto s
bm:
	bh = d
br:
	if bh == 0 {
		goto bs
	}
	da = *(*int32)(unsafe.Add(a, uint32(bh)+128))
	if da != j {
		bh = da
		goto br
	}
	h = c6
	goto a
bn:
	bf = be + 16
	bg = c7 + -1
bt:
	c8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	c9 = base.B2i32(c8 == j)
	if c8 == j {
		h = c9
		goto a
	}
	if bg != 0 {
		bf = bf + 4
		bg = bg + -1
		goto bt
	}
	h = c9
	goto a
bs:
	f8 = m.G14
	h = base.B2i32(j == f8)
	goto a
be:
	gg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+84))
	if -1 < gh {
		goto j
	}
	if -1 < dt {
		goto j
	}
	gi = *(*int32)(unsafe.Add(a, uint32(H)+84))
	if gi&1073741824 == 0 {
		goto j
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(A)+87)))
	if gj&64 == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)+172))
	if bi == 0 {
		goto bu
	}
	du = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if du < 1 {
		u = l1
		B = i
		goto i
	}
	bj = bi + 16
	dv = du
bv:
	gk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if gk == A {
		goto F
	}
	dw = dv + -1
	if dw == 0 {
		u = l1
		B = i
		goto i
	}
	bj = bj + 4
	dv = dw
	goto bv
j:
	gm = m.Env.PyErr_GivenExceptionMatches(m, H, A)
	a = m.M
	bl = gm
	goto an
bu:
	bk = H
bw:
	if bk == 0 {
		goto bx
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bk)+128))
	if dx != A {
		bk = dx
		goto bw
	}
	goto F
bx:
	gl = m.G14
	bl = base.B2i32(A == gl)
	goto an
bg:
	gr = m.Env.PyObject_GetAttr(m, bm, dA)
	a = m.M
	k = gr
	goto bh
bi:
	gs = m.G31
	if k == gs {
		goto aq
	}
	gt = m.G30
	if k == gt {
		goto aq
	}
	gu = m.G5
	if k != gu {
		goto by
	}
aq:
	gv = m.G31
	dE = base.B2i32(k == gv)
bz:
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dF {
		goto ar
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dG
	if dG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	if dE == 0 {
		goto k
	}
	bn = 257
	T = m.Env.PyDict_New(m)
	a = m.M
	if T != 0 {
		goto bA
	}
	l = 0
	n = bn
	goto c
by:
	dD = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if dD < 0 {
		l = k
		n = dC
		goto c
	}
	dE = dD
	goto bz
k:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dS {
		goto as
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = dT
	if dT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
as:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dU
	aC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aC == dU {
		goto N
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dV {
		goto N
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dW
	if dW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dX {
		goto at
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dY
	if dY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
at:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dZ
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aD == dZ {
		goto O
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d0 {
		goto O
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d1
	if d1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
O:
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = F
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d3
	if aE == d3 {
		goto P
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d4 {
		goto P
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d5
	if d5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
P:
	if f == 0 {
		goto Q
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d6 {
		goto Q
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d7
	if d7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	if g == 0 {
		goto b
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d8 {
		goto b
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d9
	if d9 == 0 {
		eZ = g
		goto S
	}
	goto b
bA:
	dH = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[108])))
	gx = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[109])))
	gy = m.Env.PyDict_SetItem(m, T, gw, gx)
	a = m.M
	if gy < 0 {
		l = T
		n = bn
		goto c
	}
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[110])))
	gB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gC = m.Env.PyDict_SetItem(m, T, gA, gB)
	a = m.M
	if gC < 0 {
		l = T
		n = bn
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	dI = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dI {
		goto au
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = dJ
	if dJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
au:
	dK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gD = m.G5
	if dK == gD {
		goto bB
	}
	gE = m.G1
	dL = 0
	gF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[111])))
	gH = m.Env.PyObject_SetItem(m, gF, gG, dK)
	a = m.M
	if !(dL <= gH) {
		l = dL
		n = 262
		goto c
	}
bB:
	dM = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gI = m.G5
	if dM == gI {
		goto bC
	}
	gJ = m.G1
	dN = 0
	gK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[112])))
	gM = m.Env.PyObject_SetItem(m, gK, gL, dM)
	a = m.M
	if !(dN <= gM) {
		l = dN
		n = 264
		goto c
	}
bC:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dO {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dO + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	gN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gN
	dP = 0
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[113])))
	aB = m.Env.PyObject_VectorcallMethod(m, gP, b, int32(-2147483646), dP)
	a = m.M
	Fn11010(m, aA)
	a = m.M
	if aB == 0 {
		l = dP
		n = 265
		goto c
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dQ {
		goto k
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dR
	if dR != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	goto k
bk:
	br = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ef {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ef + 1
bE:
	ae = *(*int32)(unsafe.Add(a, uint32(t)+20))
	if ae != 0 {
		goto bF
	}
	bs = 0
av:
	af = br
	ei = t
	ag = bs
	goto bl
bF:
	eg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eg {
		bs = ae
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = eg + 1
	bs = ae
	goto av
}
func Fn11274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, fK, b, c, fL, fM, b9, fN, fO, fP, ca, fQ, bo, fR, R, cb int32
	var cc, fS, fT, fU, cd, ce, cf, l, fV, cg, fW, ch, fX, fY, n, aG int32
	var ci, cj, fZ, f0, bp, bq, ck, cl, cm, cn, S, J, co, cp, f1, aH int32
	var cq, cr, cs, ct, cu, cv, f2, cw, br, f3, cx, f4, f5, h, cy, f6 int32
	var f7, f8, f9, cz, cA, cB, cC, cD, K, cE, cF, ga, gb, j, cG, cH int32
	var gc, cI, cJ, gd, ge, gf, cK, gg, cL, aI, cM, cN, cO, gh, gi, aJ int32
	var gj, gk, T, bs, cP, cQ, gl, cR, bt, gm, cS, gn, gp, o, cT, gq int32
	var bu, gr, U, cU, cV, gs, gt, gu, cW, p, gv, cX, gw, cY, gx, gy int32
	var x, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, gz, bv, gA, V, c9 int32
	var da, gB, gC, gD, db, q, gE, dc, gF, dd, gG, gH, i, W, de, df int32
	var gI, gJ, gK, gL, dg, dh, di, dj, dk, gM, dl, bw, gN, dm, gO, gP int32
	var r, dn, gQ, bx, gR, X, do, dp, gS, gT, gU, dq, s, gV, dr, gW int32
	var ds, gX, gY, y, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, k, dD int32
	var gZ, dE, by, g0, dF, g1, g2, t, bz, aK, g3, dG, bA, g4, dH, g5 int32
	var g6, v, dI, dJ, dK, dL, g7, dM, bB, g8, dN, g9, ha, z, hb, hc int32
	var hd, A, dO, he, hf, Y, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var aL, dZ, d0, d1, d2, d3, d4, d5, aM, d6, d7, hg, aN, f, d8, hh int32
	var hi, d9, ea, aO, eb, hj, bC, aP, ec, hk, bD, aQ, ed, hl, bE, aR int32
	var ee, hm, ef, bF, eg, eh, Z, hn, ho, hp, hq, bG, ei, ej, ek, hr int32
	var hs, ht, aS, el, aT, em, aU, en, aV, eo, bH, ep, bI, eq, er, es int32
	var et, eu, aa, ab, ac, ad, ae, ev, ew, g, ex, ey, hu, hv, L, N int32
	var aW, hw, bJ, w, ez, hx, B, hy, O, hz, af, eA, hA, hB, eB, eC int32
	var eD, eE, eF, eG, eH, eI, ag, ah, ai, aj, C, eJ, eK, bK, eL, eM int32
	var bL, eN, eO, bM, eP, eQ, P, eR, eS, hC, hD, bN, eT, eU, Q, eV int32
	var hE, eW, hF, hG, hH, hI, aX, eX, eY, eZ, e0, hJ, e1, hK, aY, e2 int32
	var e3, e4, hL, e5, hM, bO, hN, e6, e7, ak, D, hO, e8, hP, bP, hQ int32
	var e9, fa, hR, hS, hT, hU, hV, hW, al, am, an, ao, ap, fb, fc, hX int32
	var hY, hZ, h0, h1, bQ, bR, fd, fe, ff, fg, fh, fi, aq, ar, as, at int32
	var bS, bT, bU, bV, bW, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft int32
	var bX, bY, bZ, b0, b1, E, au, b2, b3, b4, b5, b6, b7, b8, fu, fv int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, fw, fx int32
	var av, aw, ax, ay, az, aA, bd, be, bf, bg, bh, bi, fy, fz, aB, aC int32
	var aD, aE, aF, bj, bk, bl, bm, bn, fA, fB, F, G, H, I, fC, fD int32
	var fE, fF, fG, fH, d, e, h2, fI, h3, fJ int32
	var h4 float64
	_, _, _ = hq, ht, h1
	u = 0
	fK = m.G0
	b = fK - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fL {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	default:
		fJ = u
	}
aF:
	m.G0 = b + 112
	return fJ
i:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fJ = h3
	goto aF
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11061(m, l0)
	a = m.M
	goto i
a:
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if h2 == 0 {
		goto j
	}
	fI = m.G1
	Fn11234(m)
	a = m.M
	Fn11032(m, fI+18849, e, fI+933)
	a = m.M
	goto j
e:
	if H == 0 {
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fC {
		goto k
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fD
	if fD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	if F == 0 {
		goto l
	}
	fE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fE {
		goto l
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fF
	if fF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	if I == 0 {
		d = l1
		e = G
		goto a
	}
	fG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fG {
		d = l1
		e = G
		goto a
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fH
	if fH != 0 {
		d = l1
		e = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	d = l1
	e = G
	goto a
w:
	fA = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fA {
		F = bj
		G = bl
		H = bm
		I = bn
		goto e
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fB
	if fB != 0 {
		F = bj
		G = bl
		H = bm
		I = bn
		goto e
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	F = bj
	G = bl
	H = bm
	I = bn
	goto e
f:
	if aC == 0 {
		F = aB
		G = aD
		H = aE
		I = aF
		goto e
	}
	bj = aB
	bk = aC
	bl = aD
	bm = aE
	bn = aF
	goto w
x:
	fy = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fy {
		aB = bd
		aC = be
		aD = bf
		aE = bh
		aF = bi
		goto f
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fz
	if fz != 0 {
		aB = bd
		aC = be
		aD = bf
		aE = bh
		aF = bi
		goto f
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aB = bd
	aC = be
	aD = bf
	aE = bh
	aF = bi
	goto f
g:
	if ay == 0 {
		aB = av
		aC = aw
		aD = ax
		aE = az
		aF = aA
		goto f
	}
	bd = av
	be = aw
	bf = ax
	bg = ay
	bh = az
	bi = aA
	goto x
y:
	fw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fw {
		av = a6
		aw = a7
		ax = a8
		ay = a9
		az = ba
		aA = bb
		goto g
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fx
	if fx != 0 {
		av = a6
		aw = a7
		ax = a8
		ay = a9
		az = ba
		aA = bb
		goto g
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	av = a6
	aw = a7
	ax = a8
	ay = a9
	az = ba
	aA = bb
	goto g
m:
	if a5 == 0 {
		av = aZ
		aw = a0
		ax = a1
		ay = a2
		az = a3
		aA = a4
		goto g
	}
	a6 = aZ
	a7 = a0
	a8 = a1
	a9 = a2
	ba = a3
	bb = a4
	bc = a5
	goto y
n:
	fu = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fu {
		goto z
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fv
	if fv != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
z:
	aZ = b8
	a0 = b2
	a1 = b3
	a2 = b4
	a3 = b5
	a4 = b7
	a5 = b6
	goto m
A:
	E = 0
	if bX == E {
		aZ = E
		a0 = E
		a1 = bY
		a2 = bZ
		a3 = b0
		a4 = E
		a5 = b1
		goto m
	}
	au = bX
	b2 = E
	b3 = bY
	b4 = bZ
	b5 = b0
	b6 = b1
	b7 = E
	b8 = E
	goto n
B:
	ft = 0
	bX = fq
	bY = fr
	bZ = ft
	b0 = fs
	b1 = ft
	goto A
C:
	fp = 0
	au = fj
	b2 = fk
	b3 = fl
	b4 = fm
	b5 = fp
	b6 = fn
	b7 = fo
	b8 = fp
	goto n
o:
	fj = bS
	fk = bT
	fl = bU
	fm = 0
	fn = bV
	fo = bW
	goto C
b:
	bS = aq
	bT = ar
	bU = as
	bV = 0
	bW = at
	goto o
D:
	fi = 0
	aq = o
	ar = fi
	as = 635
	at = fi
	goto b
E:
	aq = ff
	ar = fg
	as = fh
	at = 0
	goto b
F:
	fe = 0
	aq = r
	ar = fe
	as = 636
	at = fe
	goto b
p:
	fd = 0
	bj = fd
	bk = f
	bl = bQ
	bm = fd
	bn = bR
	goto w
c:
	fb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fb {
		goto G
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fc
	if fc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	hX = Fn11214(m)
	a = m.M
	if hX != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	hY = m.G1
	hZ = m.G25
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_Format(m, h0, hY+60307, b+32)
	a = m.M
aG:
	aZ = N
	a0 = 0
	a1 = 641
	a2 = am
	a3 = an
	a4 = 0
	a5 = al
	goto m
H:
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	Fn11010(m, D)
	a = m.M
	Fn11010(m, D)
	a = m.M
	Fn11010(m, D)
	a = m.M
	Fn11010(m, D)
	a = m.M
	Fn11010(m, D)
	a = m.M
	Fn11010(m, D)
	a = m.M
	Fn11228(m, ak, b+92, b+88, b+84)
	a = m.M
	Fn11033(m, ak, b+104, b+100, b+96)
	a = m.M
	hO = m.G5
	e8 = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < e8 {
		goto aH
	}
	hP = m.G5
	*(*int32)(unsafe.Add(a, uint32(hP))) = e8 + 1
aH:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hQ
	e9 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < e9 {
		goto I
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = fa
	if fa != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
I:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	hT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn11034(m, ak, hR, hS, hT)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	hW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn11078(m, ak, hU, hV, hW)
	a = m.M
	d = ak
	e = 646
	goto a
J:
	hL = m.G5
	e5 = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < e5 {
		goto aI
	}
	hM = m.G5
	*(*int32)(unsafe.Add(a, uint32(hM))) = e5 + 1
aI:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hN = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hN
	e6 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < e6 {
		goto K
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = e7
	if e7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e4
	goto j
d:
	P = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eR {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eR + 1
aJ:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eS
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	bN = m.Env.PyObject_VectorcallMethod(m, hD, b+48, int32(-2147483647), eS)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eT {
		goto L
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eU
	if eU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
L:
	if bN != 0 {
		goto aK
	}
	d = l1
	e = 643
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aN
	f = Fn11264(m, aN)
	a = m.M
	if f != 0 {
		goto aL
	}
	d = l1
	e = 641
	goto a
r:
	fV = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[116])))
	fW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if ch == 0 {
		goto aM
	}
	fX = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, l, cg)
	a = m.M
	n = fX
aN:
	if n != 0 {
		goto aO
	}
	aG = 0
	bd = aG
	be = aG
	bf = 631
	bg = l
	bh = aG
	bi = aG
	goto x
aE:
	if l2 == 0 {
		goto H
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cf {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cf + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l2
	e4 = l2
	goto J
aD:
	if l2 != 0 {
		goto aQ
	}
	d = l1
	e = 637
	goto a
aC:
	fM = m.G5
	if l2 == fM {
		goto aR
	}
	b9 = 626
	if l2 == 0 {
		d = l1
		e = b9
		goto a
	}
	fN = m.G1
	fO = m.G10
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	m.Env.PyErr_SetString(m, fP, fN+79133)
	a = m.M
	d = l1
	e = b9
	goto a
aR:
	ca = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[114])))
	bo = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[115])))
	fR = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, bo, fR)
	a = m.M
	if R == 0 {
		goto aS
	}
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cb {
		l = R
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cb + 1
	l = R
	goto r
aS:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto M
	}
	fS = m.G11
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, cc, fT)
	a = m.M
	if fU != 0 {
		goto aT
	}
	d = l1
	e = 631
	goto a
M:
	cd = Fn11053(m, bo)
	a = m.M
	if cd != 0 {
		l = cd
		goto r
	}
	d = l1
	e = 631
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aQ:
	ce = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ce {
		aN = l2
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ce + 1
	aN = l2
	goto q
aM:
	fY = m.Env.PyObject_GetAttr(m, l, cg)
	a = m.M
	n = fY
	goto aN
aO:
	ci = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ci {
		goto N
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cj
	if cj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	fZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f0 = m.G43
	if fZ == f0 {
		goto aU
	}
	S = n
	J = 0
	co = b + 52
	cp = -2147483647
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f1
	aH = Fn11037(m, S, co, cp)
	a = m.M
	if J == 0 {
		goto s
	}
	cq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cq {
		goto s
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cr
	if cr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	cs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cs {
		goto O
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ct
	if ct != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
O:
	if aH != 0 {
		goto aW
	}
	d = l1
	e = 631
	goto a
aU:
	bp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ck {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ck + 1
aX:
	cl = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cl {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cl + 1
aY:
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cm {
		goto P
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cn
	if cn != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	S = bp
	J = bq
	co = b + 48
	cp = 2
	goto aV
aW:
	cu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cu {
		goto Q
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cv
	if cv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Q:
	f2 = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[107])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+24))
	f3 = *(*int32)(unsafe.Add(a, uint32(br)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cx == 0 {
		goto aZ
	}
	f4 = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, br, cw)
	a = m.M
	h = f4
a0:
	cy = 632
	if h == 0 {
		d = l1
		e = cy
		goto a
	}
	f6 = m.G31
	if h == f6 {
		goto R
	}
	f7 = m.G30
	if h == f7 {
		goto R
	}
	f8 = m.G5
	if h != f8 {
		goto a1
	}
R:
	f9 = m.G31
	cB = base.B2i32(h == f9)
a2:
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto S
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cD
	if cD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	if cB == 0 {
		goto T
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cE {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cE + 1
a3:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cF
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K
	j = m.Env.PyObject_VectorcallMethod(m, gb, b+48, int32(-2147483647), cF)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cG {
		goto U
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cH
	if cH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
U:
	if j == 0 {
		d = l1
		e = cy
		goto a
	}
	gc = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[120])))
	if j != cI {
		goto a4
	}
	aI = 0
t:
	cM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cM {
		goto V
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cN
	if cN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	if aI == 0 {
		goto T
	}
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cO
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gi
	aJ = 633
	gj = m.G25
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	T = Fn11037(m, gk, b+52, -2147483647)
	a = m.M
	if T == cO {
		d = l1
		e = aJ
		goto a
	}
	bs = 0
	Fn11082(m, T, bs, bs, bs)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cP {
		d = l1
		e = aJ
		goto a
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cQ
	if cQ != 0 {
		d = l1
		e = aJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	d = l1
	e = aJ
	goto a
aZ:
	f5 = m.Env.PyObject_GetAttr(m, br, cw)
	a = m.M
	h = f5
	goto a0
a1:
	cz = 0
	cA = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if cz <= cA {
		cB = cA
		goto a2
	}
	fq = h
	fr = 632
	fs = cz
	goto B
T:
	gl = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[117])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gm = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if cS == 0 {
		goto a5
	}
	gn = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, bt, cR)
	a = m.M
	o = gn
a6:
	if o != 0 {
		goto a7
	}
	d = l1
	e = 635
	goto a
a4:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gd = m.G36
	if cJ == gd {
		ge = *(*int32)(unsafe.Add(a, uint32(j)+8))
		aI = (ge ^ -1) & 1
		goto t
	}
	gf = m.G35
	if cJ == gf {
		h4 = *(*float64)(unsafe.Add(a, uint32(j)+8))
		aI = base.F64_ne(h4, float64(0))
		goto t
	}
	cK = 0
	gg = m.Env.PyObject_RichCompare(m, j, cI, int32(3))
	a = m.M
	cL = Fn11229(m, gg)
	a = m.M
	if cK <= cL {
		aI = cL
		goto t
	}
	aq = j
	ar = cK
	as = 632
	at = 0
	goto b
a5:
	gp = m.Env.PyObject_GetAttr(m, bt, cR)
	a = m.M
	o = gp
	goto a6
a7:
	cT = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[114])))
	bu = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[118])))
	gr = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, gq, bu, gr)
	a = m.M
	if U == 0 {
		goto a8
	}
	cU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cU {
		p = U
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cU + 1
	p = U
W:
	gv = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[122])))
	gw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(gw)+72))
	if cY == 0 {
		goto a9
	}
	gx = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, p, cX)
	a = m.M
	x = gx
ba:
	cZ = 635
	if x == 0 {
		ff = o
		fg = p
		fh = cZ
		goto E
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c0 {
		goto X
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c1
	if c1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	c2 = 0
	c3 = Fn11222(m, o, x)
	a = m.M
	if c3 < c2 {
		dI = o
		dJ = c2
		dK = cZ
		dL = x
		goto Y
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c4 {
		goto Z
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c5
	if c5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto aa
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	if c3 != 0 {
		goto ab
	}
	c8 = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[114])))
	bv = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[115])))
	gA = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, gz, bv, gA)
	a = m.M
	if V == 0 {
		goto bb
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c9 {
		q = V
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = c9 + 1
	q = V
ac:
	gE = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[123])))
	gF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if dd == 0 {
		goto bc
	}
	gG = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, q, dc)
	a = m.M
	i = gG
bd:
	if i != 0 {
		goto be
	}
	W = 0
	a6 = W
	a7 = W
	a8 = 636
	a9 = W
	ba = W
	bb = W
	bc = q
	goto y
a8:
	cV = m.Env.PyErr_Occurred(m)
	a = m.M
	if cV == 0 {
		goto bf
	}
	gs = m.G11
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_GivenExceptionMatches(m, cV, gt)
	a = m.M
	if gu == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cW = Fn11053(m, bu)
	a = m.M
	if cW == 0 {
		goto D
	}
	p = cW
	goto W
a9:
	gy = m.Env.PyObject_GetAttr(m, p, cX)
	a = m.M
	x = gy
	goto ba
bg:
	g7 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[124])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g8 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if dN == 0 {
		goto bh
	}
	g9 = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, bB, dM)
	a = m.M
	z = g9
bi:
	if z != 0 {
		goto bj
	}
	fj = k
	fk = aK
	fl = bz
	fm = v
	fn = t
	fo = 0
	goto C
Y:
	bS = dI
	bT = dJ
	bU = dK
	bV = dL
	bW = 0
	goto o
ab:
	k = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dD {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dD + 1
bk:
	gZ = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[117])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g0 = *(*int32)(unsafe.Add(a, uint32(by)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if dF == 0 {
		goto bl
	}
	g1 = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, by, dE)
	a = m.M
	t = g1
bm:
	bz = 638
	aK = 0
	if t == aK {
		ff = k
		fg = aK
		fh = bz
		goto E
	}
	g3 = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[125])))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+28))
	g4 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if dH == 0 {
		goto bn
	}
	g5 = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, bA, dG)
	a = m.M
	v = g5
bo:
	if v != 0 {
		goto bg
	}
	dI = k
	dJ = aK
	dK = bz
	dL = t
	goto Y
bb:
	da = m.Env.PyErr_Occurred(m)
	a = m.M
	if da == 0 {
		goto ad
	}
	gB = m.G11
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_GivenExceptionMatches(m, da, gC)
	a = m.M
	if gD != 0 {
		goto bp
	}
	d = l1
	e = 636
	goto a
ad:
	db = Fn11053(m, bv)
	a = m.M
	if db != 0 {
		q = db
		goto ac
	}
	d = l1
	e = 636
	goto a
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bc:
	gH = m.Env.PyObject_GetAttr(m, q, dc)
	a = m.M
	i = gH
	goto bd
be:
	de = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < de {
		goto ae
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = df
	if df != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	gI = m.G31
	if i == gI {
		goto af
	}
	gJ = m.G30
	if i == gJ {
		goto af
	}
	gK = m.G5
	if i != gK {
		goto bq
	}
af:
	gL = m.G31
	di = base.B2i32(i == gL)
br:
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dj {
		goto ag
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	if dk != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	if di == 0 {
		goto d
	}
	gM = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[117])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	gN = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gN)+72))
	if dm == 0 {
		goto bs
	}
	gO = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, bw, dl)
	a = m.M
	r = gO
bt:
	if r != 0 {
		goto bu
	}
	d = l1
	e = 636
	goto a
bq:
	dg = 0
	dh = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if dg <= dh {
		di = dh
		goto br
	}
	fq = i
	fr = 636
	fs = dg
	goto B
bs:
	gP = m.Env.PyObject_GetAttr(m, bw, dl)
	a = m.M
	r = gP
	goto bt
bu:
	dn = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[114])))
	bx = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[118])))
	gR = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, gQ, bx, gR)
	a = m.M
	if X == 0 {
		goto bv
	}
	do = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < do {
		s = X
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = do + 1
	s = X
ah:
	gV = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[126])))
	gW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if ds == 0 {
		goto bw
	}
	gX = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, s, dr)
	a = m.M
	y = gX
bx:
	dt = 636
	if y != 0 {
		goto by
	}
	du = 0
	bS = r
	bT = du
	bU = dt
	bV = s
	bW = du
	goto o
bv:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto bz
	}
	gS = m.G11
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_GivenExceptionMatches(m, dp, gT)
	a = m.M
	if gU == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	dq = Fn11053(m, bx)
	a = m.M
	if dq == 0 {
		goto F
	}
	s = dq
	goto ah
bw:
	gY = m.Env.PyObject_GetAttr(m, s, dr)
	a = m.M
	y = gY
	goto bx
by:
	dv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dv {
		goto ai
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dw
	if dw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ai:
	dx = 0
	dy = Fn11222(m, r, y)
	a = m.M
	if dy < dx {
		aq = r
		ar = y
		as = dt
		at = dx
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dz {
		goto aj
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dA
	if dA != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aj:
	dB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dB {
		goto ak
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dC
	if dC != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ak:
	if dy == 0 {
		goto d
	}
	goto ab
bl:
	g2 = m.Env.PyObject_GetAttr(m, by, dE)
	a = m.M
	t = g2
	goto bm
bn:
	g6 = m.Env.PyObject_GetAttr(m, bA, dG)
	a = m.M
	v = g6
	goto bo
bh:
	ha = m.Env.PyObject_GetAttr(m, bB, dM)
	a = m.M
	z = ha
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	hb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hc
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hb
	hd = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[127])))
	if A == 0 {
		dZ = k
		d0 = v
		d1 = z
		d2 = t
		goto bA
	}
	dO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dO {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dO + 1
bB:
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[128])))
	Y = m.Env.PyObject_VectorcallMethod(m, hf, b+48, int32(-2147483646), A)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dP {
		goto al
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dQ
	if dQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	dR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dR {
		goto am
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dS
	if dS != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
am:
	dT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dT {
		goto an
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dU
	if dU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	dV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dV {
		goto ao
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dW
	if dW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	dX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dX {
		goto ap
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dY
	if dY != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ap:
	if Y != 0 {
		goto bC
	}
	aL = 0
	dZ = aL
	d0 = aL
	d1 = aL
	d2 = aL
bA:
	bX = dZ
	bY = 637
	bZ = d0
	b0 = d1
	b1 = d2
	goto A
bC:
	d3 = Fn11233(m, l0, Y, b+108)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d4 {
		goto aq
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d5
	if d5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aq:
	if d3 == 1 {
		goto bD
	}
	if d3 != 0 {
		d = l1
		e = 637
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aN = hg
	goto q
bD:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aM == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d6 {
		goto u
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d7
	if d7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
aL:
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hh = m.G21
	if d8 == hh {
		goto bE
	}
	hi = m.G20
	if d8 != hi {
		goto bF
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d9 != 5 {
		Z = d9
		goto ar
	}
	ea = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eb {
		bC = ea
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = eb + 1
	hj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bC = hj
bG:
	aP = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ec {
		bD = bC
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ec + 1
	hk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bD = hk
bH:
	aQ = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ed {
		bE = bD
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ed + 1
	hl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bE = hl
bI:
	aR = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ee {
		ef = bE
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ee + 1
	hm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ef = hm
bJ:
	bF = *(*int32)(unsafe.Add(a, uint32(ef)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(bF)))
	if eg <= 1073741823 {
		bI = bF
		eq = eg
		er = aQ
		es = aP
		et = aR
		eu = aO
		goto as
	}
	aa = bF
	ab = aQ
	ac = aP
	ad = aR
	ae = aO
at:
	ev = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ev {
		ag = aa
		ah = ab
		ai = ac
		aj = ad
		C = ae
		goto h
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ew
	if ew == 0 {
		eD = aa
		eE = f
		eF = ab
		eG = ac
		eH = ad
		eI = ae
		goto au
	}
	ag = aa
	ah = ab
	ai = ac
	aj = ad
	C = ae
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	eJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eJ {
		goto av
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eK
	if eK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
av:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	eL = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eL {
		goto aw
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = eM
	if eM != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aw:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	eN = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eN {
		goto ax
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = eO
	if eO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ax:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	eP = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eP {
		goto d
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = eQ
	if eQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	goto d
au:
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
	ag = eD
	ah = eF
	ai = eG
	aj = eH
	C = eI
	goto h
bK:
	ex = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ex {
		goto ay
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ey
	if ey != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ay:
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(hv)+112))
	N = m.T0[L].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if N != 0 {
		goto bL
	}
	aW = 0
	al = aW
	am = aW
	an = aW
	ao = hu + 30796
	ap = aW
	goto c
az:
	bQ = 641
	bR = 0
	goto p
bF:
	g = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if g != 0 {
		goto bK
	}
	goto az
as:
	*(*int32)(unsafe.Add(a, uint32(bI))) = eq + 1
	aa = bI
	ab = er
	ac = es
	ad = et
	ae = eu
	goto at
bM:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	el = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < el {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = el + 1
bN:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	em = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < em {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = em + 1
bO:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+24))
	en = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < en {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = en + 1
bP:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+28))
	eo = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eo {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eo + 1
bQ:
	bH = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ep = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741824 <= ep {
		aa = bH
		ab = aU
		ac = aT
		ad = aV
		ae = aS
		goto at
	}
	bI = bH
	eq = ep
	er = aU
	es = aT
	et = aV
	eu = aS
	goto as
ar:
	if Z < 6 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	hn = m.G1
	ho = m.G25
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, hn+124907, b)
	a = m.M
	goto az
bE:
	eh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eh == 5 {
		goto bM
	}
	Z = eh
	goto ar
bR:
	bG = 0
	ei = 641
	if Z < bG {
		bQ = ei
		bR = bG
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	ej = m.G1
	if Z == 1 {
		goto bS
	}
	ek = 30796
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ej + ek
	hr = m.G25
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, ej+60307, b+16)
	a = m.M
	bQ = ei
	bR = bG
	goto p
bS:
	ek = 125401
	goto bT
bL:
	hw = m.G1
	bJ = 0
	w = m.T0[L].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if w == 0 {
		ez = 0
		al = bJ
		am = ez
		an = ez
		ao = hw + 125401
		ap = 1
		goto c
	}
	hx = m.G1
	B = m.T0[L].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if B == 0 {
		al = bJ
		am = 0
		an = w
		ao = hx + 30796
		ap = 2
		goto c
	}
	hy = m.G1
	O = m.T0[L].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if O == 0 {
		al = bJ
		am = B
		an = w
		ao = hy + 30796
		ap = 3
		goto c
	}
	hz = m.G1
	af = m.T0[L].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if af == 0 {
		al = O
		am = B
		an = w
		ao = hz + 30796
		ap = 4
		goto c
	}
	eA = 0
	hA = m.T0[L].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	hB = Fn11213(m, hA, 5)
	a = m.M
	if !(eA <= hB) {
		au = af
		b2 = eA
		b3 = 641
		b4 = B
		b5 = w
		b6 = O
		b7 = g
		b8 = N
		goto n
	}
	eB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eB {
		ag = af
		ah = B
		ai = w
		aj = O
		C = N
		goto h
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eC
	if eC != 0 {
		ag = af
		ah = B
		ai = w
		aj = O
		C = N
		goto h
	}
	eD = af
	eE = g
	eF = B
	eG = w
	eH = O
	eI = N
	goto au
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bN
	Q = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eV {
		eW = bN
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = eV + 1
	hE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eW = hE
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eW
	hF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hG
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	aX = m.Env.PyObject_VectorcallMethod(m, hI, b+48, int32(-2147483644), int32(0))
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eX {
		goto aA
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eY
	if eY != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aA:
	if aX == 0 {
		d = l1
		e = 644
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eZ {
		goto aB
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e0
	if e0 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aB:
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e1 = Fn11233(m, l0, hJ, b+108)
	a = m.M
	if e1 == 1 {
		goto bV
	}
	if e1 != 0 {
		goto H
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e4 = hK
	goto J
bV:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aY == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e2 {
		goto v
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e3
	if e3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto i
}
func Fn11283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fd = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fd
	g9 = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[131])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aI + 21109
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI + 30796
	fg = m.G10
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, aI+124823, b+96)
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
	Fn11032(m, fb+21013, 749, fb+933)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a1 + 21109
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a1 + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1 + 30796
	g6 = m.G10
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_Format(m, g7, a1+124823, b+128)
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
	cp = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[132])))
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
	Fn11032(m, eS+21013, az, eS+933)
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
	fk = Fn11199(m, l3, bw, b+152, b+168, l2, aH, fj+21109)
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
	ff = Fn11199(m, l3, bw, b+152, b+168, l2, aH, fe+21109)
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
	g2 = Fn11214(m)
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
	eG = 30796
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eF + eG
	g3 = m.G25
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, eF+60307, b+80)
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
	gY = Fn11214(m)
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
	ee = 30796
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ed + ee
	gZ = m.G25
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, ed+60307, b+32)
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
	fy = Fn11083(m, bQ, fx)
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
	fF = m.Env.PyErr_Format(m, fE, fC+124907, b+48)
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
	b6 = 30796
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5 + b6
	fG = m.G25
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, b5+60307, b+64)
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
	b6 = 125401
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
	fL = Fn11213(m, fK, 2)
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
	cr = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[133])))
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
	f7 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[114])))
	br = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[134])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[135])))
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
	H = Fn11200(m, j, Z, c4)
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
	f0 = m.Env.PyErr_Format(m, fZ, fX+124907, b)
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
	cD = 30796
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cC + cD
	f1 = m.G25
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, cC+60307, b+16)
	a = m.M
	aX = bn
	aY = q
	goto n
bt:
	cD = 125401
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
	f6 = Fn11213(m, f5, 2)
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
	cZ = Fn11053(m, br)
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
	de = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[136])))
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
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[137])))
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
	gy = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[114])))
	bt = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[134])))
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
	dA = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[138])))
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
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[139])))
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
	dz = Fn11053(m, bt)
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
	I = Fn11200(m, j, aa, dE)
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
	dO = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[136])))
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
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[140])))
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
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[139])))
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
	ee = 125401
	goto a5
a2:
	eG = 125401
	goto a3
}
func Fn12895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eB = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eB
	gs = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[142])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = at + 62565
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at + 30796
	eE = m.G10
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, at+124823, b)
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
	Fn12702(m, ez+62462, 463, ez+903)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aT + 62565
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT + 30796
	gp = m.G10
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, aT+124823, b+32)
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
	bK = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[143])))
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
	Fn12702(m, em+62462, al, em+903)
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
	eI = Fn12822(m, l3, bA, b+64, a1, b+56, l2, as, eH+62565, a1)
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
	eD = Fn12822(m, l3, bA, b+64, aY, b+56, l2, as, eC+62565, aY)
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
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[144])))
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
	m.Env.PyErr_SetString(m, eW, eU+55529)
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
	au = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[145])))
	a6 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[146])))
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
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[147])))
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
	cc = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[143])))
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
		fb = Fn12896(m, o, e)
		a = m.M
		d = fb
		goto T
	}
a0:
	fc = Fn12897(m, o, e)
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
	ck = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[143])))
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
	fl = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[148])))
	bd = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[149])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[150])))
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
	D = Fn12691(m, O, ay, ax, cE)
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
	cK = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[151])))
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
	cP = Fn12842(m, P, d)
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
	fA = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[148])))
	bh = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[149])))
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
	cY = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[152])))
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
	ag = Fn12691(m, Q, aB, aA, c5)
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
	fL = m.G68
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
	be = Fn12705(m, bd)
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
	cX = Fn12705(m, bh)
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
	Fn12674(m, gl)
	a = m.M
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bx
	gm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn12674(m, gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bx
	gn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn12674(m, gn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bx
	goto m
l:
	Fn12832(m, B, p, L, u)
	a = m.M
	g = d
	h = c
	i = aL
	goto a
aj:
	fW = m.G67
	t = *(*int32)(unsafe.Add(a, uint32(fW)))
	if v == t {
		goto by
	}
	fX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(fX)+84))
	if dC&67108864 == 0 {
		goto bz
	}
	fY = Fn12829(m, v, t)
	a = m.M
	bt = fY
ak:
	if bt == 0 {
		aL = k
		goto l
	}
by:
	dJ = m.G1
	Fn12702(m, dJ+62462, k, dJ+903)
	a = m.M
	Fn12840(m, B, b+116, b+124, b+120)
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
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[153])))
	H = Fn12689(m, f6)
	a = m.M
	if H == dL {
		bw = dL
		goto al
	}
	f7 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[154])))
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
	Fn12674(m, bw)
	a = m.M
	Fn12841(m, aK, b+100, b+96, b+92)
	a = m.M
	Fn12840(m, aK, b+112, b+108, b+104)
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
	Fn12832(m, aK, gf, gg, gh)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gk = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn12730(m, aK, gi, gj, gk)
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
	fN = Fn12829(m, F, G)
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
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ge
	aJ = Fn12691(m, R, aI, aH, 0)
	a = m.M
	Fn12674(m, ak)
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
