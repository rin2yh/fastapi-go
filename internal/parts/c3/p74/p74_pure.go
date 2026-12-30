//go:build !arm64 && !amd64

package p74

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p73"
	"unsafe"
)

func Fn1021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fj, b, a2, fk, bS, a3, a4, bT, a5, bU, a6, bV, a7, bW, fl, fm int32
	var bX, fn, bY, fo, bZ, a8, b0, fp, b1, fq, b2, a9, b3, ao, b4, ba int32
	var fr, ap, fs, ft, fu, aq, b5, b6, I, ar, b7, b8, as, b9, ca, cb int32
	var at, cc, bb, bc, bd, be, cd, fv, ce, fw, cf, bf, fx, cg, fy, ch int32
	var bg, au, ci, av, S, T, x, cj, ck, fz, bh, fA, U, cl, J, fB int32
	var cm, cn, co, fC, fD, fE, aw, cp, cq, ax, cr, cs, ay, ct, cu, cv int32
	var cw, fF, fG, fH, cx, k, fI, fJ, bi, bj, cy, cz, cA, cB, cC, V int32
	var K, cD, q, cE, cF, cG, cH, cI, cJ, cK, fK, bk, fL, W, cL, cM int32
	var fM, fN, fO, cN, l, fP, fQ, bl, bm, cO, cP, cQ, cR, X, L, cS int32
	var cT, Y, cU, cV, cW, cX, cY, fR, bn, fS, Z, cZ, c0, fT, fU, fV int32
	var c1, n, fW, fX, bo, bp, c2, c3, c4, c5, aa, c6, N, c7, f, c8 int32
	var c9, da, db, dc, dd, de, df, dg, fY, fZ, f0, f1, g, dh, di, dj int32
	var f2, bq, f3, ab, dk, dl, f4, f5, f6, dm, o, f7, f8, br, bs, dn int32
	var do, dp, dq, dr, O, ds, y, f9, z, dt, d, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD, ga, gb, dE, dF, az, dG, gc, bt, aA, dH, gd int32
	var dI, bu, dJ, dK, ac, ge, gf, gg, gh, dL, dM, gi, gj, gk, aB, dN int32
	var aC, dO, bv, dP, bw, dQ, dR, dS, ad, ae, af, dT, dU, j, dV, dW int32
	var gl, gm, aD, P, dX, gn, Q, gp, ag, gq, gr, dY, dZ, d0, d1, d2 int32
	var d3, h, c, i, d4, gs, d5, gt, bx, gu, ah, d6, d7, gv, gw, gx int32
	var d8, p, gy, gz, by, bz, d9, ea, eb, ec, ed, ai, R, ee, gA, aE int32
	var ef, eg, eh, ei, ej, ek, e, gB, gC, gD, gE, el, em, en, A, eo int32
	var gF, gG, gH, gI, gJ, aF, ep, eq, er, es, et, eu, ev, bA, bB, bC int32
	var ew, ex, gK, gL, gM, gN, gO, ey, ez, eA, aG, bD, bE, bF, bG, aH int32
	var aI, aJ, aK, eB, eC, aj, ak, al, eD, B, eE, eF, eG, eH, aL, eI int32
	var eJ, eK, eL, bH, bI, bJ, bK, bL, bM, aM, aN, aO, aP, aQ, aR, eM int32
	var eN, aS, aT, aU, aV, C, eO, eP, eQ, bN, bO, bP, bQ, bR, eR, r int32
	var s, t, u, v, w, eS, aW, D, E, F, G, H, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, am, aX, e8, e9, aY int32
	var fa, fb, aZ, fc, fd, a0, fe, ff, a1, fg, fh, an int32
	var fi, gP, gQ int64
	_, _, _, _, _, _ = fu, fB, fE, gh, gk, gO
	fj = m.G0
	b = fj - 160
	m.G0 = b
	fi = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = fi
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = fi
	a2 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fk
	gP = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gQ
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto H
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a3 < 0 {
		goto h
	}
	if a3 == 0 {
		goto H
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	case 4:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 72059
	fB = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aC
	}
	cm = J + 5130
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm
	if l2 < 1 {
		goto aE
	}
	cn = 4
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cn
	if l2 < 1 {
		goto aG
	}
	co = J + 21920
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = co
	fC = m.G12
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, J+104287, b)
	a = m.M
b:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aw == 0 {
		goto i
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cp {
		goto i
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cq
	if cq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
i:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ax == 0 {
		goto j
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cr {
		goto j
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cs
	if cs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
j:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ay == 0 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ct {
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cu
	if cu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
k:
	cv = m.G1
	Fn868(m, cv+72040, 162, cv+2649)
	a = m.M
	an = 0
c:
	m.G0 = b + 160
	return an
M:
	e8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e8 {
		goto N
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e9
	if e9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
N:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aY == 0 {
		goto l
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fa {
		goto l
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fb
	if fb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aZ == 0 {
		goto m
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fc {
		goto m
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fd
	if fd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a0 == 0 {
		goto n
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fe {
		goto n
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ff
	if ff != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a1 == 0 {
		an = am
		goto c
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fg {
		an = am
		goto c
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fh
	if fh != 0 {
		an = am
		goto c
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	an = am
	goto c
O:
	e7 = m.G1
	Fn868(m, e7+72040, e5, e7+2649)
	a = m.M
	am = 0
	aX = e6
	goto M
o:
	e5 = 184
	e6 = x
	goto O
p:
	fI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fJ = m.G21
	if fI == fJ {
		goto aI
	}
	cC = b + 132
	V = k
	K = 0
	cD = -2147483647
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	q = Fn878(m, V, cC, cD)
	a = m.M
	if K == 0 {
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cE {
		goto q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cF
	if cF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	cG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cG {
		goto P
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cH
	if cH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
P:
	if q == 0 {
		goto o
	}
	cI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cI {
		goto Q
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cJ
	if cJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Q:
	cK = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[3])))
	bk = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[5])))
	fL = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, fK, bk, fL)
	a = m.M
	if W == 0 {
		goto aK
	}
	cL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cL {
		l = W
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cL + 1
	l = W
R:
	fP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fQ = m.G21
	if fP == fQ {
		goto aL
	}
	X = l
	L = 0
	cS = b + 132
	cT = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = L
	Y = Fn878(m, X, cS, cT)
	a = m.M
	if L == 0 {
		goto r
	}
	cU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cU {
		goto r
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cV
	if cV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	cW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cW {
		goto S
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cX
	if cX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
S:
	if Y == 0 {
		goto s
	}
	cY = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[3])))
	bn = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[6])))
	fS = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fR, bn, fS)
	a = m.M
	if Z == 0 {
		goto aN
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cZ {
		n = Z
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cZ + 1
	n = Z
T:
	fW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fX = m.G21
	if fW == fX {
		goto aO
	}
	aa = n
	c6 = b + 132
	N = 0
	c7 = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	f = Fn878(m, aa, c6, c7)
	a = m.M
	if N == 0 {
		goto t
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c8 {
		goto t
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c9
	if c9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
t:
	da = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < da {
		goto U
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = db
	if db != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
U:
	dc = 0
	if f != 0 {
		goto aQ
	}
	dh = 0
	di = 186
aR:
	bO = dh
	bP = di
	bQ = dc
	bR = 0
V:
	eR = 0
	r = bO
	s = eR
	t = eR
	u = bP
	v = bQ
	w = bR
a:
	eS = m.G1
	Fn868(m, eS+72040, u, eS+2649)
	a = m.M
	aW = 0
	D = r
	E = s
	F = t
	G = v
	H = w
u:
	eT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eT {
		goto W
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eU
	if eU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
W:
	if D == 0 {
		goto v
	}
	eV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eV {
		goto v
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eW
	if eW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	if H == 0 {
		goto w
	}
	eX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eX {
		goto w
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eY
	if eY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	if G == 0 {
		goto x
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eZ {
		goto x
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e0
	if e0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
x:
	if F == 0 {
		goto y
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e1 {
		goto y
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e2
	if e2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	if E == 0 {
		goto z
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e3 {
		goto z
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e4
	if e4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	am = aW
	aX = q
	goto M
aS:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto aT
	}
	fF = m.G16
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cw, fG)
	a = m.M
	if fH == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aT:
	cx = Fn871(m, bh)
	a = m.M
	if cx == 0 {
		goto o
	}
	k = cx
	goto p
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cj {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cj + 1
aU:
	ck = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[3])))
	bh = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[4])))
	fA = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fz, bh, fA)
	a = m.M
	if U == 0 {
		goto aS
	}
	cl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cl {
		k = U
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cl + 1
	k = U
	goto p
H:
	I = 0
	switch l2 + -1 {
	case 0:
		bb = I
		bc = I
		bd = I
		goto X
	case 1:
		ca = I
		cb = I
		goto Y
	case 2:
		b8 = I
		goto Z
	case 3:
		goto aV
	default:
		goto aB
	}
h:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aq == 0 {
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b5 {
		goto b
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = b6
	if b6 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto b
I:
	fl = m.G1
	fm = Fn1009(m, l3, l1+l2<<2, b+128, b+112, l2, a3, fl+72059)
	a = m.M
	if fm < 0 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bX != 0 {
		a8 = bX
		goto aW
	}
	fn = m.G9
	bY = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < bY {
		goto aX
	}
	fo = m.G9
	*(*int32)(unsafe.Add(a, uint32(fo))) = bY + 1
aX:
	bZ = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bZ
	a8 = bZ
aW:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b0 != 0 {
		a9 = b0
		goto aY
	}
	fp = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < b1 {
		goto aZ
	}
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(fq))) = b1 + 1
aZ:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b2
	a9 = b2
aY:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b3 != 0 {
		ba = b3
		goto a0
	}
	ao = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b4 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = b4 + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	ba = ao
a0:
	if l2 != 0 {
		av = a8
		S = ba
		T = a9
		goto d
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fr != 0 {
		av = a8
		S = ba
		T = a9
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap + 72059
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap + 104833
	fs = m.G12
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_Format(m, ft, ap+104287, b+80)
	a = m.M
	goto h
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bW {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bW + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	goto I
K:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bV {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bV + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a6
	goto J
L:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bU {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bU + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	goto K
aA:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bT {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bT + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a4
	goto L
X:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cd {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cd + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = be
	if bb != 0 {
		bf = bb
		goto a7
	}
	fv = m.G9
	ce = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < ce {
		goto a8
	}
	fw = m.G9
	*(*int32)(unsafe.Add(a, uint32(fw))) = ce + 1
a8:
	cf = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cf
	bf = cf
a7:
	if bd != 0 {
		bg = bd
		goto a9
	}
	fx = m.G5
	cg = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < cg {
		goto ba
	}
	fy = m.G5
	*(*int32)(unsafe.Add(a, uint32(fy))) = cg + 1
ba:
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ch
	bg = ch
a9:
	if bc != 0 {
		av = bf
		S = bc
		T = bg
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ci {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ci + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	av = bf
	S = au
	T = bg
	goto d
Y:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cc {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cc + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	bb = at
	bc = cb
	bd = ca
	goto X
Z:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b9 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = b9 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	ca = as
	cb = b8
	goto Y
aV:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b7 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b7 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	b8 = ar
	goto Z
aC:
	cm = J + 5883
	goto aD
aE:
	cn = 1
	goto aF
aG:
	co = J + 104833
	goto aH
aI:
	bi = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cy {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cy + 1
bf:
	cz = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < cz {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = cz + 1
bg:
	cA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cA {
		goto aa
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cB
	if cB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	cC = b + 128
	V = bi
	K = bj
	cD = 2
	goto aJ
s:
	e5 = 185
	e6 = q
	goto O
aK:
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM == 0 {
		goto bh
	}
	fM = m.G16
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = m.Env.PyErr_GivenExceptionMatches(m, cM, fN)
	a = m.M
	if fO == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cN = Fn871(m, bk)
	a = m.M
	if cN == 0 {
		goto s
	}
	l = cN
	goto R
aL:
	bl = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cO {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cO + 1
bi:
	cP = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cP {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cP + 1
bj:
	cQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cQ {
		goto ab
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cR
	if cR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	X = bl
	L = bm
	cS = b + 128
	cT = 2
	goto aM
ac:
	bN = 0
	bO = bN
	bP = 186
	bQ = bN
	bR = bN
	goto V
aN:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto bk
	}
	fT = m.G16
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, c0, fU)
	a = m.M
	if fV == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	c1 = Fn871(m, bn)
	a = m.M
	if c1 == 0 {
		goto ac
	}
	n = c1
	goto T
aO:
	bo = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < c2 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = c2 + 1
bl:
	c3 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < c3 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = c3 + 1
bm:
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c4 {
		goto ad
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c5
	if c5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	aa = bo
	c6 = b + 128
	N = bp
	c7 = 2
	goto aP
bn:
	dj = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[3])))
	bq = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[7])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bq, f3)
	a = m.M
	if ab == 0 {
		goto bo
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dk {
		o = ab
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dk + 1
	o = ab
ae:
	f7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f8 = m.G21
	if f7 == f8 {
		goto bp
	}
	dr = b + 128 | 4
	O = o
	ds = -2147483647
	y = 0
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = y
	f9 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[8])))
	if z != 0 {
		goto br
	}
	dB = O
	dC = y
bs:
	bD = 0
	bE = dB
	bF = dC
bt:
	bG = 0
	if bE == bG {
		aj = bD
		ak = bF
		al = bG
		goto A
	}
	aH = bD
	aI = bE
	aJ = bF
	aK = bG
bu:
	eB = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eB {
		aj = aH
		ak = aJ
		al = aK
		goto A
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eC
	if eC != 0 {
		aj = aH
		ak = aJ
		al = aK
		goto A
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	aj = aH
	ak = aJ
	al = aK
A:
	eD = 188
	B = 0
	if ak == B {
		bH = aj
		bI = B
		bJ = B
		bK = eD
		bL = B
		bM = al
		goto bv
	}
	eE = aj
	eF = eD
	eG = B
	eH = B
	aL = ak
	eI = al
	eJ = B
bw:
	eK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eK {
		goto af
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eL
	if eL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
af:
	bH = eE
	bI = eJ
	bJ = eG
	bK = eF
	bL = eH
	bM = eI
bv:
	if bH == 0 {
		aS = bI
		aT = bJ
		aU = bK
		aV = bL
		C = bM
		goto B
	}
	aM = bH
	aN = bI
	aO = bJ
	aP = bK
	aQ = bL
	aR = bM
bx:
	eM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eM {
		aS = aN
		aT = aO
		aU = aP
		aV = aQ
		C = aR
		goto B
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eN
	if eN != 0 {
		aS = aN
		aT = aO
		aU = aP
		aV = aQ
		C = aR
		goto B
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	aS = aN
	aT = aO
	aU = aP
	aV = aQ
	C = aR
B:
	if C == 0 {
		goto C
	}
	eO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eO {
		goto C
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eP
	if eP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	eQ = m.G1
	Fn868(m, eQ+72040, aU, eQ+2649)
	a = m.M
	aW = 0
	D = f
	E = aS
	F = aT
	G = aV
	H = g
	goto u
aQ:
	dd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	de = *(*int32)(unsafe.Add(a, uint32(dd)+52))
	df = *(*int32)(unsafe.Add(a, uint32(dd)+56))
	if df == 0 {
		goto ag
	}
	dg = *(*int32)(unsafe.Add(a, uint32(df)+4))
	if dg == 0 {
		goto ag
	}
	fY = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, f, q)
	a = m.M
	g = fY
ah:
	if g != 0 {
		goto bn
	}
	dh = f
	di = 187
	goto aR
ag:
	if de == 0 {
		goto by
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(de)+12))
	if fZ != 0 {
		f0 = Fn872(m, f, q)
		a = m.M
		g = f0
		goto ah
	}
by:
	f1 = Fn873(m, f, q)
	a = m.M
	g = f1
	goto ah
ai:
	bO = f
	bP = 188
	bQ = dc
	bR = g
	goto V
bo:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bz
	}
	f4 = m.G16
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, dl, f5)
	a = m.M
	if f6 == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	dm = Fn871(m, bq)
	a = m.M
	if dm == 0 {
		goto ai
	}
	o = dm
	goto ae
bp:
	br = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dn {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dn + 1
bA:
	do = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < do {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = do + 1
bB:
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		goto aj
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dq
	if dq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	dr = b + 128
	O = br
	ds = 2
	y = bs
	goto bq
bC:
	dD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ga = m.G31
	if dD == ga {
		goto bD
	}
	gb = m.G32
	if dD != gb {
		goto bE
	}
	dE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dE != 3 {
		ac = dE
		goto ak
	}
	dF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dG {
		bt = dF
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dG + 1
	gc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bt = gc
bF:
	aA = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dH {
		dI = bt
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dH + 1
	gd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dI = gd
bG:
	bu = *(*int32)(unsafe.Add(a, uint32(dI)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if dJ <= 1073741823 {
		bw = bu
		dQ = aA
		dR = az
		dS = dJ
		goto al
	}
	ad = bu
	ae = aA
	af = az
am:
	dT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dT {
		h = ad
		c = ae
		i = af
		goto e
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dU
	if dU == 0 {
		d0 = d
		d1 = ad
		d2 = ae
		d3 = af
		goto an
	}
	h = ad
	c = ae
	i = af
e:
	d4 = m.Env.PySequence_Contains(m, h, g)
	a = m.M
	if 0 <= d4 {
		goto bH
	}
	r = f
	s = h
	t = c
	u = 191
	v = i
	w = g
	goto a
br:
	dt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dt {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dt + 1
bI:
	d = m.Env.PyObject_Vectorcall(m, O, dr, ds, z)
	a = m.M
	if y == 0 {
		goto D
	}
	du = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < du {
		goto D
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dv
	if dv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	dw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dw {
		goto ao
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dx
	if dx != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	dy = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dy {
		goto ap
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dz
	if dz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	if d != 0 {
		goto bC
	}
	dA = 0
	dB = dA
	dC = dA
	goto bs
f:
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		goto aq
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ez
	if ez != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aq:
	eA = m.G1
	Fn868(m, eA+72040, 188, eA+2649)
	a = m.M
	aG = 0
	aW = aG
	D = f
	E = aG
	F = aG
	G = aG
	H = g
	goto u
E:
	ew = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ew {
		goto ar
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ex
	if ex != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ar:
	gK = Fn1018(m)
	a = m.M
	if gK != 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	gL = m.G1
	gM = m.G22
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_Format(m, gN, gL+45284, b+64)
	a = m.M
bJ:
	bD = bB
	bE = P
	bF = 0
	goto bt
an:
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
	h = d1
	c = d2
	i = d3
	goto e
bE:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j == 0 {
		goto f
	}
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dV {
		goto as
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dW
	if dW != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(gm)+112))
	P = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if P != 0 {
		goto bK
	}
	dX = 0
	bA = gl + 21920
	bB = dX
	bC = dX
	goto E
al:
	*(*int32)(unsafe.Add(a, uint32(bw))) = dS + 1
	ad = bw
	ae = dQ
	af = dR
	goto am
bL:
	aB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dN {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = dN + 1
bM:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dO {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dO + 1
bN:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dP = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741824 <= dP {
		ad = bv
		ae = aC
		af = aB
		goto am
	}
	bw = bv
	dQ = aC
	dR = aB
	dS = dP
	goto al
ak:
	if ac < 4 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	ge = m.G1
	gf = m.G22
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, ge+104371, b+32)
	a = m.M
	goto f
bD:
	dK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dK == 3 {
		goto bL
	}
	ac = dK
	goto ak
bO:
	if ac < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	dL = m.G1
	if ac == 1 {
		goto bP
	}
	dM = 21920
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dL + dM
	gi = m.G22
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, dL+45284, b+48)
	a = m.M
	goto f
bP:
	dM = 104833
	goto bQ
bK:
	gn = m.G1
	Q = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if Q == 0 {
		bA = gn + 104833
		bB = 0
		bC = 1
		goto E
	}
	gp = m.G1
	ag = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ag == 0 {
		bA = gp + 21920
		bB = Q
		bC = 2
		goto E
	}
	gq = m.T0[aD].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	gr = Fn1016(m, gq, 3)
	a = m.M
	if !(0 <= gr) {
		aH = Q
		aI = P
		aJ = ag
		aK = j
		goto bu
	}
	dY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dY {
		h = ag
		c = Q
		i = P
		goto e
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dZ
	if dZ != 0 {
		h = ag
		c = Q
		i = P
		goto e
	}
	d0 = j
	d1 = ag
	d2 = Q
	d3 = P
	goto an
bH:
	if d4 == 1 {
		goto bR
	}
	e = i
F:
	gB = m.G9
	if c == gB {
		goto at
	}
	gC = m.G10
	if c == gC {
		goto at
	}
	gD = m.G5
	if c != gD {
		goto bS
	}
at:
	gE = m.G9
	em = base.B2i32(c == gE)
bT:
	if em == 0 {
		goto g
	}
	en = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < en {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = en + 1
bU:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A != 0 {
		goto bV
	}
	aM = e
	aN = h
	aO = c
	aP = 196
	aQ = e
	aR = 0
	goto bx
bR:
	gs = m.Env.PyObject_SetItem(m, c, g, i)
	a = m.M
	if !(0 <= gs) {
		r = f
		s = h
		t = c
		u = 193
		v = i
		w = g
		goto a
	}
	d5 = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[3])))
	bx = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[9])))
	gu = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gt, bx, gu)
	a = m.M
	if ah == 0 {
		goto bW
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d6 {
		p = ah
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = d6 + 1
	p = ah
au:
	gy = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gz = m.G21
	if gy == gz {
		goto bX
	}
	ed = b + 128 | 4
	ai = p
	R = 0
	ee = -2147483644
bY:
	gA = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = R
	aE = Fn878(m, ai, ed, ee)
	a = m.M
	if R == 0 {
		goto G
	}
	ef = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ef {
		goto G
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eg
	if eg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
G:
	eh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eh {
		goto av
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ei
	if ei != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
av:
	if aE != 0 {
		goto bZ
	}
	r = f
	s = h
	t = c
	u = 194
	v = i
	w = g
	goto a
bW:
	d7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d7 == 0 {
		goto aw
	}
	gv = m.G16
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_GivenExceptionMatches(m, d7, gw)
	a = m.M
	if gx != 0 {
		goto b0
	}
	r = f
	s = h
	t = c
	u = 194
	v = i
	w = g
	goto a
aw:
	d8 = Fn871(m, bx)
	a = m.M
	if d8 != 0 {
		p = d8
		goto au
	}
	r = f
	s = h
	t = c
	u = 194
	v = i
	w = g
	goto a
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
bX:
	by = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < d9 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = d9 + 1
b1:
	ea = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ea {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ea + 1
b2:
	eb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eb {
		goto ax
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ec
	if ec != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ax:
	ed = b + 128
	ai = by
	R = bz
	ee = 5
	goto bY
bZ:
	ej = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ej {
		e = aE
		goto F
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ek
	if ek != 0 {
		e = aE
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = aE
	goto F
bS:
	el = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= el {
		em = el
		goto bT
	}
	r = f
	s = h
	t = c
	u = 195
	v = e
	w = g
	goto a
g:
	ev = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ev {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ev + 1
b3:
	aW = e
	D = f
	E = h
	F = c
	G = e
	H = g
	goto u
bV:
	eo = 0
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[10])))
	gH = m.Env.PyDict_SetItem(m, A, gG, c)
	a = m.M
	if !(eo <= gH) {
		eE = e
		eF = 196
		eG = c
		eH = e
		aL = A
		eI = eo
		eJ = h
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	aF = m.Env.PyObject_VectorcallMethod(m, gJ, b+128, int32(-2147483646), int32(0))
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ep {
		goto ay
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eq
	if eq != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ay:
	er = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < er {
		goto az
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = es
	if es != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
az:
	if aF == 0 {
		r = f
		s = h
		t = c
		u = 196
		v = e
		w = g
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < et {
		goto g
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eu
	if eu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto g
}
func Fn1032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eC, b, bp, eD, aC, bq, aV, br, aW, bs, eE, eF, aX, bt, aY, bu int32
	var aD, eG, eH, eI, eJ, eK, bv, aZ, a0, bw, eL, bx, by, a1, J, K int32
	var eM, eN, eO, eP, bz, bA, a2, s, eQ, eR, L, bB, eS, eT, i, a3 int32
	var ae, bC, bD, bE, d, eU, bF, eV, bG, eW, eX, g, bH, eY, a4, eZ int32
	var af, bI, bJ, e0, e1, e2, bK, k, e3, e4, e5, e6, bL, e7, e8, bM int32
	var ag, e9, fa, a5, a6, bN, bO, bP, bQ, ah, bR, N, bS, l, bT, bU int32
	var bV, bW, bX, bY, fb, fc, fd, fe, bZ, b0, b1, b2, b3, ff, b4, fg int32
	var b5, fh, fi, a7, b6, b7, c, fj, b8, fk, b9, fl, fm, j, aE, fn int32
	var fo, fp, fq, ca, cb, cc, cd, ce, cf, fr, a8, fs, ai, cg, ch, ft int32
	var fu, fv, ci, t, fw, fx, a9, ba, cj, ck, cl, cm, aj, cn, O, co int32
	var n, cp, cq, cr, cs, fy, fz, fA, fB, ct, cu, cv, cw, cx, cy, fC int32
	var bb, fD, ak, cz, cA, fE, fF, fG, cB, cC, fH, bc, fI, al, cD, cE int32
	var fJ, fK, fL, cF, u, fM, fN, bd, be, cG, cH, cI, cJ, cK, am, P int32
	var cL, o, cM, cN, cO, cP, cQ, fO, fP, fQ, fR, cR, cS, cT, cU, cV int32
	var cW, fS, fT, v, fU, fV, bf, bg, cX, cY, cZ, c0, c1, Q, c2, aF int32
	var fW, x, c3, R, c4, c5, c6, c7, c8, c9, da, aG, db, dc, dd, de int32
	var df, fX, bh, fY, an, dg, dh, fZ, f0, f1, di, p, dj, f2, bi, f3 int32
	var ao, dk, dl, f4, f5, f6, dm, S, f7, f8, bj, bk, dn, do, dp, dq int32
	var dr, ap, ds, T, q, dt, du, dv, dw, dx, dy, f9, ga, gb, gc, dz int32
	var dA, dB, dC, dD, dE, gd, ge, aH, dF, dG, dH, dI, dJ, U, V, W int32
	var X, r, gf, dK, gg, dL, gh, gi, y, gj, gk, bl, bm, dM, dN, dO int32
	var dP, Y, dQ, z, dR, gl, A, dS, Z, dT, dU, dV, dW, dX, dY, dZ int32
	var d0, d1, aI, d2, d3, d4, d5, aq, ar, as, at, au, d6, d7, aJ, av int32
	var aw, B, d8, d9, ea, eb, bn, bo, h, ec, aK, aL, aM, aN, ed, ee int32
	var ax, ay, az, aa, ab, ac, ad, ef, eg, aO, aP, C, eh, ei, ej, ek int32
	var el, e, f, em, D, E, F, en, eo, G, H, I, ep, eq, er, es int32
	var w, aQ, et, eu, aR, ev, ew, aA, aS, gm, gn, gp, aT, ex, ey, aU int32
	var ez, eA, eB, aB int32
	var gq int64
	_, _ = eI, gp
	eC = m.G0
	b = eC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bp = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eD
	gq = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gq
	if l3 == 0 {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto f
	}
	if aC == 0 {
		goto C
	}
	bq = l1 + l2<<2
	switch l2 {
	case 0:
		goto aC
	case 1:
		goto D
	case 2:
		goto aD
	default:
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 66349
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD + 21920
	eG = m.G12
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, aD+104287, b)
	a = m.M
g:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aU == 0 {
		goto n
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ez {
		goto n
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eA
	if eA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
n:
	eB = m.G1
	Fn868(m, eB+66330, 369, eB+2649)
	a = m.M
	aB = 0
h:
	m.G0 = b + 80
	return aB
f:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aT == 0 {
		goto g
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ex {
		goto g
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ey
	if ey != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS + 66349
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS + 21920
	gm = m.G12
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, aS+104287, b+32)
	a = m.M
	goto f
aF:
	aA = J + 2
	goto c
aG:
	aA = J + 3
	goto c
i:
	bA = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eQ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[15])))
	L = Fn854(m, eR, b+64, 1)
	a = m.M
	if L != 0 {
		goto aH
	}
	bB = m.G1
	Fn868(m, bB+66330, 381, bB+2649)
	a = m.M
	w = 0
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == 0 {
		goto o
	}
	et = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < et {
		goto o
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eu
	if eu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
o:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR == 0 {
		aB = w
		goto h
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ev {
		aB = w
		goto h
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ew
	if ew != 0 {
		aB = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	aB = w
	goto h
E:
	bv = (2 - l2) & 3
	if bv == 0 {
		a1 = l2
		goto aI
	}
	aZ = l2
	a0 = b + 56 + l2<<2
	bw = bv
aJ:
	eL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if eL == 0 {
		aA = aZ
		goto c
	}
	bx = aZ + 1
	by = bw + -1
	if by != 0 {
		aZ = bx
		a0 = a0 + 4
		bw = by
		goto aJ
	}
	a1 = bx
aI:
	if uint32(l2+1) < 3 {
		goto i
	}
	J = a1
	K = b + 56 + a1<<2
aK:
	eM = *(*int32)(unsafe.Add(a, uint32(K)))
	if eM == 0 {
		aA = J
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if eN != 0 {
		goto aL
	}
	aA = J + 1
	goto c
aC:
	eJ = m.G1
	eK = Fn1009(m, l3, bq, b+64, b+56, l2, aC, eJ+66349)
	a = m.M
	if eK < 0 {
		goto f
	}
	goto E
C:
	if l2 != 2 {
		goto aE
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bt {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bt + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bu + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	goto i
D:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bs {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bs + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	eE = m.G1
	eF = Fn1009(m, l3, bq, b+64, b+56, l2, aC, eE+66349)
	a = m.M
	if eF < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto E
aD:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < br {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = br + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	goto D
aL:
	eO = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if eO == 0 {
		goto aF
	}
	eP = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if eP == 0 {
		goto aG
	}
	bz = J + 4
	if bz != 2 {
		J = bz
		K = K + 16
		goto aK
	}
	goto i
aH:
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[14])))
	i = Fn855(m, L, eT)
	a = m.M
	if i != 0 {
		goto aQ
	}
	a3 = 0
	aq = 381
	ar = L
	as = a3
	at = a3
	au = a3
F:
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d6 {
		aJ = aq
		av = as
		aw = at
		B = au
		goto p
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d7
	if d7 != 0 {
		aJ = aq
		av = as
		aw = at
		B = au
		goto p
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	aJ = aq
	av = as
	aw = at
	B = au
p:
	if B == 0 {
		goto q
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d8 {
		goto q
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d9
	if d9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	ea = m.G1
	Fn868(m, ea+66330, aJ, ea+2649)
	a = m.M
	eb = 0
	if i != 0 {
		D = av
		E = eb
		F = aw
		goto d
	}
	G = av
	H = eb
	I = aw
r:
	if I == 0 {
		goto s
	}
	ep = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ep {
		goto s
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eq
	if eq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	if G == 0 {
		w = H
		goto j
	}
	er = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < er {
		w = H
		goto j
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = es
	if es != 0 {
		w = H
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	w = H
	goto j
d:
	en = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < en {
		G = D
		H = E
		I = F
		goto r
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eo
	if eo != 0 {
		G = D
		H = E
		I = F
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	G = D
	H = E
	I = F
	goto r
a:
	em = m.G1
	Fn868(m, em+66330, f, em+2649)
	a = m.M
	D = e
	E = bE
	F = d
	goto d
G:
	e = 0
	f = el
	goto a
H:
	D = ek
	E = 0
	F = d
	goto d
k:
	if C == 0 {
		goto t
	}
	eh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eh {
		goto t
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ei
	if ei != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	ej = m.G1
	Fn868(m, ej+66330, aO, ej+2649)
	a = m.M
	ek = aP
	goto H
l:
	ef = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ef {
		aO = ab
		aP = ac
		C = ad
		goto k
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eg
	if eg != 0 {
		aO = ab
		aP = ac
		C = ad
		goto k
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	aO = ab
	aP = ac
	C = ad
	goto k
m:
	if ax == 0 {
		aO = ay
		aP = c
		C = az
		goto k
	}
	aa = ax
	ab = ay
	ac = c
	ad = az
	goto l
I:
	ed = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ed {
		ax = aK
		ay = aL
		az = aN
		goto m
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ee
	if ee != 0 {
		ax = aK
		ay = aL
		az = aN
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	ax = aK
	ay = aL
	az = aN
	goto m
aR:
	aK = Y
	aL = 390
	aM = y
	aN = z
	goto I
b:
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	if ec <= 1073741823 {
		goto aS
	}
	D = c
	E = h
	F = h
	goto d
u:
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	h = bo
	goto b
aQ:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
	if ae == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	bE = 0
	d = m.Env.PySet_New(m, bE)
	a = m.M
	if d == 0 {
		el = 383
		goto G
	}
	eU = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[16])))
	eV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if bG == 0 {
		goto aT
	}
	eW = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, s, bF)
	a = m.M
	g = eW
aU:
	if g != 0 {
		goto aV
	}
	el = 385
	goto G
aT:
	eX = m.Env.PyObject_GetAttr(m, s, bF)
	a = m.M
	g = eX
	goto aU
aV:
	bH = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[3])))
	a4 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[17])))
	eZ = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eY, a4, eZ)
	a = m.M
	if af == 0 {
		goto aW
	}
	bI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bI {
		k = af
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bI + 1
	k = af
K:
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[18])))
	e5 = m.Env.PyObject_GetOptionalAttr(m, g, e4, b+64)
	a = m.M
	if e5 != 0 {
		goto aX
	}
	e6 = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < bL {
		goto aY
	}
	e7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e7))) = bL + 1
aY:
	e8 = m.G5
	ag = e8
aZ:
	e9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fa = m.G21
	if e9 == fa {
		goto a0
	}
	ah = k
	bR = b + 68
	N = 0
	bS = -2147483646
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	l = Fn878(m, ah, bR, bS)
	a = m.M
	if N == 0 {
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	bV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bV {
		goto L
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bW
	if bW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
L:
	bX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bX {
		goto M
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bY
	if bY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
M:
	if l != 0 {
		goto a2
	}
	e = g
	f = 386
	goto a
aW:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto N
	}
	e0 = m.G16
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, bJ, e1)
	a = m.M
	if e2 != 0 {
		goto a3
	}
	e = g
	f = 386
	goto a
N:
	bK = Fn871(m, a4)
	a = m.M
	if bK != 0 {
		k = bK
		goto K
	}
	e = g
	f = 386
	goto a
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aX:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bM != 0 {
		ag = bM
		goto aZ
	}
	aa = k
	ab = 386
	ac = g
	ad = 0
	goto l
a0:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bN {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bN + 1
a4:
	bO = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bO {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bO + 1
a5:
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto O
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	ah = a5
	bR = b + 64
	N = a6
	bS = 3
	goto a1
a2:
	fb = m.G9
	if l == fb {
		goto P
	}
	fc = m.G10
	if l == fc {
		goto P
	}
	fd = m.G5
	if l != fd {
		goto a6
	}
P:
	fe = m.G9
	b1 = base.B2i32(l == fe)
a7:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		goto Q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	if b1 == 0 {
		c = g
		goto R
	}
	ff = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[18])))
	fg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if b5 == 0 {
		goto a8
	}
	fh = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, g, b4)
	a = m.M
	a7 = fh
a9:
	if a7 != 0 {
		goto ba
	}
	e = g
	f = 387
	goto a
x:
	gf = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[19])))
	gg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if dL == 0 {
		goto bb
	}
	gh = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, s, dK)
	a = m.M
	y = gh
bc:
	if y != 0 {
		goto bd
	}
	aa = r
	ab = 390
	ac = c
	ad = 0
	goto l
e:
	if V == 0 {
		aJ = U
		av = W
		aw = d
		B = X
		goto p
	}
	aq = U
	ar = V
	as = W
	at = d
	au = X
	goto F
a6:
	bZ = 0
	b0 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bZ <= b0 {
		b1 = b0
		goto a7
	}
	U = 386
	V = l
	W = g
	X = bZ
	goto e
R:
	fj = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[19])))
	fk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if b9 == 0 {
		goto be
	}
	fl = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, s, b8)
	a = m.M
	j = fl
bf:
	aE = 389
	if j == 0 {
		e = c
		f = aE
		goto a
	}
	fn = m.G9
	if j == fn {
		goto S
	}
	fo = m.G10
	if j == fo {
		goto S
	}
	fp = m.G5
	if j != fp {
		goto bg
	}
S:
	fq = m.G9
	cc = base.B2i32(j == fq)
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cd {
		goto T
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ce
	if ce != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	if cc == 0 {
		goto U
	}
	cf = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[3])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[17])))
	fs = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fr, a8, fs)
	a = m.M
	if ai == 0 {
		goto bi
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cg {
		t = ai
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cg + 1
	t = ai
V:
	fw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fx = m.G21
	if fw == fx {
		goto bj
	}
	aj = t
	cn = b + 68
	O = 0
	co = -2147483646
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	n = Fn878(m, aj, cn, co)
	a = m.M
	if O == 0 {
		goto y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cp {
		goto y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cq
	if cq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	cr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cr {
		goto W
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cs
	if cs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
W:
	if n == 0 {
		e = c
		f = aE
		goto a
	}
	fy = m.G9
	if n == fy {
		goto X
	}
	fz = m.G10
	if n == fz {
		goto X
	}
	fA = m.G5
	if n != fA {
		goto bl
	}
X:
	fB = m.G9
	cv = base.B2i32(n == fB)
bm:
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cw {
		goto Y
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cx
	if cx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	if cv != 0 {
		goto U
	}
	cy = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[3])))
	bb = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[20])))
	fD = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fC, bb, fD)
	a = m.M
	if ak == 0 {
		goto bn
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cz {
		r = ak
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cz + 1
	r = ak
	goto x
a8:
	fi = m.Env.PyObject_GetAttr(m, g, b4)
	a = m.M
	a7 = fi
	goto a9
ba:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto Z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	c = a7
	goto R
be:
	fm = m.Env.PyObject_GetAttr(m, s, b8)
	a = m.M
	j = fm
	goto bf
bg:
	ca = 0
	cb = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if ca <= cb {
		cc = cb
		goto bh
	}
	U = 389
	V = j
	W = c
	X = ca
	goto e
U:
	cC = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[3])))
	bc = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[17])))
	fI = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fH, bc, fI)
	a = m.M
	if al == 0 {
		goto bo
	}
	cD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cD {
		u = al
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cD + 1
	u = al
aa:
	fM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fN = m.G21
	if fM == fN {
		goto bp
	}
	cK = b + 68
	am = u
	P = 0
	cL = -2147483646
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	o = Fn878(m, am, cK, cL)
	a = m.M
	if P == 0 {
		goto z
	}
	cM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cM {
		goto z
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cN
	if cN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	cO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cO {
		goto ab
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cP
	if cP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ab:
	cQ = 391
	if o == 0 {
		e = c
		f = cQ
		goto a
	}
	fO = m.G9
	if o == fO {
		goto ac
	}
	fP = m.G10
	if o == fP {
		goto ac
	}
	fQ = m.G5
	if o != fQ {
		goto br
	}
ac:
	fR = m.G9
	cT = base.B2i32(o == fR)
bs:
	cU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cU {
		goto ad
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cV
	if cV != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	if cT == 0 {
		goto ae
	}
	cW = m.Env.PySequence_Contains(m, a2, c)
	a = m.M
	if cW < 0 {
		e = c
		f = cQ
		goto a
	}
	if cW != 0 {
		goto ae
	}
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[5])))
	v = Fn856(m, fT)
	a = m.M
	if v != 0 {
		goto bt
	}
	e = c
	f = 392
	goto a
bi:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto bu
	}
	ft = m.G16
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, ch, fu)
	a = m.M
	if fv == 0 {
		e = c
		f = aE
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	ci = Fn871(m, a8)
	a = m.M
	if ci == 0 {
		e = c
		f = aE
		goto a
	}
	t = ci
	goto V
bj:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cj {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cj + 1
bv:
	ck = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ck {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ck + 1
bw:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto af
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	aj = a9
	cn = b + 64
	O = ba
	co = 3
	goto bk
bl:
	ct = 0
	cu = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if ct <= cu {
		cv = cu
		goto bm
	}
	U = 389
	V = n
	W = c
	X = ct
	goto e
bn:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto ag
	}
	fE = m.G16
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, cA, fF)
	a = m.M
	if fG != 0 {
		goto bx
	}
	e = c
	f = 390
	goto a
ag:
	cB = Fn871(m, bb)
	a = m.M
	if cB != 0 {
		r = cB
		goto x
	}
	e = c
	f = 390
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bo:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto ah
	}
	fJ = m.G16
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, cE, fK)
	a = m.M
	if fL != 0 {
		goto by
	}
	e = c
	f = 391
	goto a
ah:
	cF = Fn871(m, bc)
	a = m.M
	if cF != 0 {
		u = cF
		goto aa
	}
	e = c
	f = 391
	goto a
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bp:
	bd = *(*int32)(unsafe.Add(a, uint32(u)+8))
	be = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cG {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cG + 1
bz:
	cH = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cH {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cH + 1
bA:
	cI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cI {
		goto ai
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cJ
	if cJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	cK = b + 64
	am = bd
	P = be
	cL = 3
	goto bq
br:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cR <= cS {
		cT = cS
		goto bs
	}
	ax = o
	ay = 391
	az = cR
	goto m
ae:
	df = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[3])))
	bh = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[17])))
	fY = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, fX, bh, fY)
	a = m.M
	if an == 0 {
		goto bB
	}
	dg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dg {
		p = an
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dg + 1
	p = an
aj:
	dj = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[3])))
	bi = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[21])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bi, f3)
	a = m.M
	if ao == 0 {
		goto bC
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dk {
		S = ao
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dk + 1
	S = ao
ak:
	f7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f8 = m.G21
	if f7 == f8 {
		goto bD
	}
	dr = b + 68
	ap = p
	ds = -2147483646
	T = 0
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	q = Fn878(m, ap, dr, ds)
	a = m.M
	if T == 0 {
		goto A
	}
	dt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dt {
		goto A
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = du
	if du != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	dv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dv {
		goto al
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dw
	if dw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	dx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dx {
		goto am
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dy
	if dy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
am:
	if q != 0 {
		goto bF
	}
	e = c
	f = 393
	goto a
bt:
	fU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fV = m.G21
	if fU == fV {
		goto bG
	}
	c1 = b + 68
	Q = v
	c2 = -2147483647
	aF = 0
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	fW = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[22])))
	if x == 0 {
		c9 = Q
		da = aF
		goto bI
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = c3 + 1
bJ:
	R = m.Env.PyObject_Vectorcall(m, Q, c1, c2, x)
	a = m.M
	Fn836(m, aF)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c4 {
		goto an
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c5
	if c5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c6 {
		goto ao
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c7
	if c7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	if R != 0 {
		goto bK
	}
	c8 = 0
	c9 = c8
	da = c8
bI:
	U = 392
	V = c9
	W = c
	X = da
	goto e
bG:
	bf = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cX {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cX + 1
bL:
	cY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cY {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cY + 1
bM:
	cZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cZ {
		goto ap
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c0
	if c0 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ap:
	c1 = b + 64
	Q = bf
	c2 = 2
	aF = bg
	goto bH
bK:
	aG = m.Env.PyNumber_InPlaceOr(m, d, R)
	a = m.M
	if aG == 0 {
		aa = R
		ab = 392
		ac = c
		ad = 0
		goto l
	}
	db = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < db {
		goto aq
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dc
	if dc != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aq:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		h = aG
		goto b
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = de
	if de == 0 {
		bn = d
		bo = aG
		goto u
	}
	h = aG
	goto b
bB:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto ar
	}
	fZ = m.G16
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_GivenExceptionMatches(m, dh, f0)
	a = m.M
	if f1 != 0 {
		goto bN
	}
	e = c
	f = 393
	goto a
ar:
	di = Fn871(m, bh)
	a = m.M
	if di != 0 {
		p = di
		goto aj
	}
	e = c
	f = 393
	goto a
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
as:
	dJ = 0
	aK = dJ
	aL = 393
	aM = p
	aN = dJ
	goto I
bC:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bO
	}
	f4 = m.G16
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, dl, f5)
	a = m.M
	if f6 == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	dm = Fn871(m, bi)
	a = m.M
	if dm == 0 {
		goto as
	}
	S = dm
	goto ak
bD:
	bj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dn {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dn + 1
bP:
	do = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < do {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = do + 1
bQ:
	dp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dp {
		goto at
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dq
	if dq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
at:
	dr = b + 64
	ap = bj
	ds = 3
	T = bk
	goto bE
bF:
	f9 = m.G9
	if q == f9 {
		goto au
	}
	ga = m.G10
	if q == ga {
		goto au
	}
	gb = m.G5
	if q != gb {
		goto bR
	}
au:
	gc = m.G9
	dB = base.B2i32(q == gc)
bS:
	dC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dC {
		goto av
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dD
	if dD != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
av:
	if dB != 0 {
		goto bT
	}
	h = d
	goto b
bR:
	dz = 0
	dA = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dz <= dA {
		dB = dA
		goto bS
	}
	U = 393
	V = q
	W = c
	X = dz
	goto e
bT:
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dE {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dE + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aH = m.Env.PyObject_VectorcallMethod(m, ge, b+64, int32(-2147483646), int32(0))
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dF {
		goto aw
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dG
	if dG != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aw:
	if aH == 0 {
		e = c
		f = 394
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if !(dH <= 1073741823) {
		h = d
		goto b
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dI
	if dI != 0 {
		h = d
		goto b
	}
	bn = aH
	bo = d
	goto u
bb:
	gi = m.Env.PyObject_GetAttr(m, s, dK)
	a = m.M
	y = gi
	goto bc
bd:
	gj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gk = m.G21
	if gj == gk {
		goto bV
	}
	Y = r
	dQ = b + 68
	z = 0
	dR = -2147483647
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	gl = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[22])))
	if A == 0 {
		goto aR
	}
	dS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dS {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dS + 1
bX:
	Z = m.Env.PyObject_Vectorcall(m, Y, dQ, dR, A)
	a = m.M
	if z == 0 {
		goto B
	}
	dT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dT {
		goto B
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dU
	if dU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	dV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dV {
		goto ax
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dW
	if dW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	dX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dX {
		goto ay
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dY
	if dY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ay:
	dZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dZ {
		goto az
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d0
	if d0 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
az:
	if Z != 0 {
		goto bY
	}
	d1 = m.G1
	Fn868(m, d1+66330, 390, d1+2649)
	a = m.M
	ek = c
	goto H
bV:
	bl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dM {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dM + 1
bZ:
	dN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dN {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dN + 1
b0:
	dO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dO {
		goto aA
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dP
	if dP != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aA:
	Y = bl
	dQ = b + 64
	z = bm
	dR = 2
	goto bW
bY:
	aI = m.Env.PyNumber_InPlaceOr(m, d, Z)
	a = m.M
	if aI == 0 {
		aq = 390
		ar = Z
		as = c
		at = d
		au = 0
		goto F
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d2 {
		goto aB
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d3
	if d3 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aB:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d4 {
		h = aI
		goto b
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d5
	if d5 == 0 {
		bn = d
		bo = aI
		goto u
	}
	h = aI
	goto b
aS:
	*(*int32)(unsafe.Add(a, uint32(h))) = ec + 1
	D = c
	E = h
	F = h
	goto d
}
func Fn1781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bL, fd, b, bM, aD, bN, a7, bO, a8, bP, a9, bQ, fe, ff, ba, bR int32
	var bb, bS, bc, bT, aE, fg, fh, fi, fj, fk, bU, bV, bd, be, fl, bf int32
	var bg, Q, R, fm, fn, fo, fp, bW, fq, bX, d, bh, c, fr, bY, fs int32
	var ft, q, e, fu, bZ, fv, b0, fw, fx, u, b1, b2, b3, b4, fy, bi int32
	var fz, Z, b5, b6, fA, fB, fC, b7, y, b8, bj, b9, ca, cb, cc, cd int32
	var fD, bk, fE, aa, ce, cf, fF, fG, fH, cg, l, fI, ch, fJ, ci, fK int32
	var fL, z, cj, fM, fN, fO, fP, ck, cl, cm, cn, bl, co, cp, bm, S int32
	var fQ, fR, bn, bo, cq, cr, cs, ct, cu, T, ab, cv, A, cw, cx, cy int32
	var cz, cA, cB, cC, cD, fS, cE, fT, cF, fU, fV, cG, cH, cI, cJ, fW int32
	var cK, fX, cL, fY, fZ, r, f0, cM, f1, cN, f2, f3, v, cO, cP, cQ int32
	var cR, cS, cT, cU, f4, bp, f5, ac, cV, cW, f6, f7, f8, cX, B, cY int32
	var cZ, c0, c1, c2, c3, c4, f9, bq, ga, ad, c5, c6, gb, gc, gd, c7 int32
	var n, ge, c8, gf, c9, gg, gh, C, gi, gj, gk, gl, da, db, dc, dd int32
	var br, de, df, bs, U, gm, gn, bt, bu, dg, dh, di, dj, dk, V, dl int32
	var ae, D, dm, dn, do, dp, dq, dr, ds, dt, gp, du, gq, dv, gr, gs int32
	var dw, dx, dy, dz, dA, bv, gt, gu, aF, dB, dC, dD, dE, gv, dF, gw int32
	var dG, gx, gy, o, gz, gA, gB, gC, dH, dI, dJ, dK, dL, gD, dM, gE int32
	var dN, gF, gG, g, dO, gH, gI, dP, dQ, dR, dS, dT, aG, gJ, dU, gK int32
	var bw, aH, aI, aJ, dV, aK, f, af, p, s, gL, gM, dW, gN, bx, dX int32
	var by, dY, dZ, bz, bA, d0, d1, gO, gP, gQ, d2, d3, w, aL, d4, d5 int32
	var d6, gR, bB, gS, ag, d7, d8, gT, gU, gV, d9, t, gW, gX, bC, bD int32
	var ea, eb, ec, ed, W, E, ee, ef, gY, F, eg, aM, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, X, gZ, es, g0, et, g1, g2, Y, eu int32
	var ev, g3, ew, ex, g4, g5, aN, ey, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, bE, G, H, I, J, aO, eI, eJ, eK, eL, eM, eN, eO, bF, bG int32
	var bH, bI, bJ, bK, aP, aQ, aR, aS, aT, aU, aV, eP, eQ, ah, ai, aj int32
	var ak, al, am, an, ao, ap, aq, eR, eS, ar, as, at, au, aW, aX, aY int32
	var aZ, eT, eU, av, aw, ax, K, L, N, O, P, eV, eW, h, i, j int32
	var k, eX, x, ay, az, eY, eZ, a0, e0, e1, a1, e2, e3, a2, e4, e5 int32
	var aA, a3, g6, g7, g8, a4, e6, e7, a5, e8, e9, a6, fa, fb, fc, aB int32
	var aC int32
	var g9, ha int64
	_, _ = fi, g8
	bL = 0
	fd = m.G0
	b = fd - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bM = m.G1
	g9 = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ha
	if l3 == bL {
		goto E
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aD < 0 {
		goto d
	}
	if aD == 0 {
		goto E
	}
	bN = l1 + l2<<2
	switch l2 {
	case 0:
		goto aA
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 18189
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aE + 21920
	fg = m.G12
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, aE+104287, b)
	a = m.M
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a5 == 0 {
		goto n
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < e8 {
		goto n
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = e9
	if e9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
n:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a6 == 0 {
		goto o
	}
	fa = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fa {
		goto o
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fb
	if fb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
o:
	fc = m.G1
	Fn1622(m, fc+18170, 537, fc+2331)
	a = m.M
	aB = b
	aC = 0
f:
	m.G0 = aB + 96
	return aC
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a4 == 0 {
		goto e
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e6 {
		goto e
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = e7
	if e7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a3 + 18189
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a3 + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a3 + 21920
	g6 = m.G12
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_Format(m, g7, a3+104287, b+32)
	a = m.M
	goto d
aD:
	aA = R + 2
	goto c
aE:
	aA = R + 3
	goto c
aF:
	aA = l2 + be
	goto c
g:
	fq = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[26])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if bY == 0 {
		goto aG
	}
	fs = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, c, bX)
	a = m.M
	q = fs
aH:
	e = 0
	if q != 0 {
		goto aI
	}
	h = b
	i = 0
	j = 542
	k = e
a:
	eX = m.G1
	Fn1622(m, eX+18170, j, eX+2331)
	a = m.M
	x = h
	ay = i
	az = k
aJ:
	if ay == 0 {
		goto p
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eY {
		goto p
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eZ
	if eZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
p:
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+64))
	if a0 == 0 {
		goto q
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e0 {
		goto q
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e1
	if e1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+68))
	if a1 == 0 {
		goto r
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < e2 {
		goto r
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = e3
	if e3 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(x)+72))
	if a2 == 0 {
		aB = x
		aC = az
		goto f
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e4 {
		aB = x
		aC = az
		goto f
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = e5
	if e5 != 0 {
		aB = x
		aC = az
		goto f
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	aB = x
	aC = az
	goto f
H:
	bU = 3
	bV = l2 & bU
	if bV == bU {
		bg = l2
		goto aK
	}
	bd = b + 64 + l2<<2
	be = 0
aL:
	fl = *(*int32)(unsafe.Add(a, uint32(bd)))
	if fl == 0 {
		goto aF
	}
	bf = be + 1
	if bV^bf != 3 {
		bd = bd + 4
		be = bf
		goto aL
	}
	bg = l2 + bf
aK:
	if uint32(l2) < 3 {
		goto g
	}
	Q = b + 64 + bg<<2
	R = bg
aM:
	fm = *(*int32)(unsafe.Add(a, uint32(Q)))
	if fm == 0 {
		aA = R
		goto c
	}
	fn = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if fn != 0 {
		goto aN
	}
	aA = R + 1
	goto c
aA:
	fj = m.G1
	fk = Fn1721(m, l3, bN, b+80, b+64, l2, aD, fj+18189)
	a = m.M
	if fk < 0 {
		goto d
	}
	goto H
E:
	if l2 != 3 {
		goto aC
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bR = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bR {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bR + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bS {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bS + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bT {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bT + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	goto g
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < bQ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = bQ + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9
	fe = m.G1
	ff = Fn1721(m, l3, bN, b+80, b+64, l2, aD, fe+18189)
	a = m.M
	if ff < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto H
G:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bP {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bP + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a8
	goto F
aB:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bO {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bO + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7
	goto G
aN:
	fo = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if fo == 0 {
		goto aD
	}
	fp = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	if fp == 0 {
		goto aE
	}
	bW = R + 4
	if bW != 3 {
		Q = Q + 16
		R = bW
		goto aM
	}
	goto g
aG:
	ft = m.Env.PyObject_GetAttr(m, c, bX)
	a = m.M
	q = ft
	goto aH
aI:
	fu = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[27])))
	fv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if b0 == 0 {
		goto aU
	}
	fw = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, q, bZ)
	a = m.M
	u = fw
aV:
	b1 = 542
	if u == 0 {
		cP = q
		cQ = b1
		goto I
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b2 {
		goto J
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b3
	if b3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	b4 = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[28])))
	bi = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[29])))
	fz = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fy, bi, fz)
	a = m.M
	if Z == 0 {
		goto aW
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b5 {
		y = Z
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b5 + 1
	y = Z
K:
	b8 = 0
	bj = Fn1740(m, u, y)
	a = m.M
	if bj < b8 {
		G = y
		H = u
		I = b8
		J = b1
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b9 {
		goto L
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ca
	if ca != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
L:
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cb {
		goto M
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cc
	if cc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
M:
	if bj == 0 {
		goto h
	}
	cd = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[28])))
	bk = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[30])))
	fE = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fD, bk, fE)
	a = m.M
	if aa == 0 {
		goto aX
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ce {
		l = aa
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ce + 1
	l = aa
N:
	fI = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[26])))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if ci == 0 {
		goto aY
	}
	fK = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, c, ch)
	a = m.M
	z = fK
aZ:
	cj = 544
	if z == 0 {
		eG = l
		eH = cj
		goto O
	}
	fM = m.G9
	if d == fM {
		goto P
	}
	fN = m.G10
	if d == fN {
		goto P
	}
	fO = m.G5
	if d != fO {
		goto a0
	}
P:
	fP = m.G9
	cm = base.B2i32(d == fP)
a1:
	if cm == 0 {
		goto a2
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if cn < 1073741824 {
		cp = cn
		bm = d
		goto Q
	}
	S = d
R:
	fQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fR = m.G21
	if fQ == fR {
		goto a3
	}
	cu = b + 80 | 4
	T = 0
	ab = l
	cv = -2147483645
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	A = Fn1628(m, ab, cu, cv)
	a = m.M
	if T == 0 {
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cw {
		goto s
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cx
	if cx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	cy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cy {
		goto S
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cz
	if cz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	cA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cA {
		goto T
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cB
	if cB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
T:
	cC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cC {
		goto U
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cD
	if cD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
U:
	if A == 0 {
		goto t
	}
	fS = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[26])))
	fT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fT)+76))
	if cF == 0 {
		goto a5
	}
	fU = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, c, cE, A)
	a = m.M
	cG = fU
a6:
	cH = 0
	if cH <= cG {
		goto a7
	}
	G = A
	H = cH
	I = 0
	J = 544
b:
	aO = G
	eI = H
	eJ = I
	eK = 0
	eL = J
a8:
	eM = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eM {
		goto V
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eN
	if eN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
V:
	eO = 0
	bF = eO
	bG = eI
	bH = eO
	bI = eJ
	bJ = eK
	bK = eL
a9:
	if bG == 0 {
		ah = bF
		ai = bH
		aj = bI
		ak = bJ
		al = bK
		goto u
	}
	aQ = bF
	aR = bG
	aS = bH
	aT = bI
	aU = bJ
	aV = bK
ba:
	eP = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eP {
		ah = aQ
		ai = aS
		aj = aT
		ak = aU
		al = aV
		goto u
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eQ
	if eQ != 0 {
		ah = aQ
		ai = aS
		aj = aT
		ak = aU
		al = aV
		goto u
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	ah = aQ
	ai = aS
	aj = aT
	ak = aU
	al = aV
u:
	if aj == 0 {
		ar = ah
		as = ai
		at = ak
		au = al
		goto v
	}
	am = ah
	an = ai
	ao = aj
	ap = ak
	aq = al
W:
	eR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eR {
		ar = am
		as = an
		at = ap
		au = aq
		goto v
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eS
	if eS != 0 {
		ar = am
		as = an
		at = ap
		au = aq
		goto v
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	ar = am
	as = an
	at = ap
	au = aq
v:
	if ar == 0 {
		av = as
		aw = at
		ax = au
		goto w
	}
	aW = ar
	aX = as
	aY = at
	aZ = au
bb:
	eT = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eT {
		av = aX
		aw = aY
		ax = aZ
		goto w
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eU
	if eU != 0 {
		av = aX
		aw = aY
		ax = aZ
		goto w
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	av = aX
	aw = aY
	ax = aZ
w:
	if aw == 0 {
		h = b
		i = av
		j = ax
		k = e
		goto a
	}
	K = b
	L = av
	N = aw
	O = ax
	P = e
i:
	eV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eV {
		h = K
		i = L
		j = O
		k = P
		goto a
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eW
	if eW != 0 {
		h = K
		i = L
		j = O
		k = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	h = K
	i = L
	j = O
	k = P
	goto a
aU:
	fx = m.Env.PyObject_GetAttr(m, q, bZ)
	a = m.M
	u = fx
	goto aV
X:
	aP = 0
	aQ = aP
	aR = u
	aS = aP
	aT = aP
	aU = aP
	aV = 542
	goto ba
t:
	h = b
	i = 0
	j = 544
	k = e
	goto a
O:
	bE = 0
	am = bE
	an = bE
	ao = eG
	ap = bE
	aq = eH
	goto W
bc:
	cS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cS {
		goto Y
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cT
	if cT != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Y:
	cU = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[28])))
	bp = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[29])))
	f5 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, f4, bp, f5)
	a = m.M
	if ac == 0 {
		goto bd
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cV {
		B = ac
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cV + 1
	B = ac
Z:
	cY = 0
	cZ = Fn1740(m, v, B)
	a = m.M
	if cZ < cY {
		G = B
		H = cY
		I = v
		J = cO
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c0 {
		goto aa
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c1
	if c1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	c2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c2 {
		goto ab
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c3
	if c3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	if cZ == 0 {
		goto be
	}
	c4 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[28])))
	bq = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[30])))
	ga = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, f9, bq, ga)
	a = m.M
	if ad == 0 {
		goto bf
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c5 {
		n = ad
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = c5 + 1
	n = ad
ac:
	ge = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[31])))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if c9 == 0 {
		goto bg
	}
	gg = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, c, c8)
	a = m.M
	C = gg
bh:
	if C != 0 {
		goto bi
	}
	K = b
	L = 0
	N = n
	O = 547
	P = e
	goto i
I:
	cR = 0
	G = cP
	H = cR
	I = cR
	J = cQ
	goto b
aW:
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto bj
	}
	fA = m.G16
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, b6, fB)
	a = m.M
	if fC == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	b7 = Fn1634(m, bi)
	a = m.M
	if b7 == 0 {
		goto X
	}
	y = b7
	goto K
h:
	fW = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[31])))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if cL == 0 {
		goto bk
	}
	fY = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, cK)
	a = m.M
	r = fY
bl:
	if r != 0 {
		goto bm
	}
	h = b
	i = 0
	j = 545
	k = e
	goto a
aX:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto bn
	}
	fF = m.G16
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cf, fG)
	a = m.M
	if fH == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	cg = Fn1634(m, bk)
	a = m.M
	if cg == 0 {
		goto t
	}
	l = cg
	goto N
aY:
	fL = m.Env.PyObject_GetAttr(m, c, ch)
	a = m.M
	z = fL
	goto aZ
a0:
	ck = 0
	cl = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ck <= cl {
		cm = cl
		goto a1
	}
	am = z
	an = ck
	ao = l
	ap = 0
	aq = cj
	goto W
Q:
	*(*int32)(unsafe.Add(a, uint32(bm))) = cp + 1
	S = bm
	goto R
a2:
	bl = m.G5
	co = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < co {
		S = bl
		goto R
	}
	cp = co
	bm = bl
	goto Q
a3:
	bn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cq {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cq + 1
bo:
	cr = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cr {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cr + 1
bp:
	cs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cs {
		goto ad
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ct
	if ct != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ad:
	cu = b + 80
	T = bo
	ab = bn
	cv = 4
	goto a4
a5:
	fV = m.Env.PyObject_SetAttr(m, c, cE, A)
	a = m.M
	cG = fV
	goto a6
a7:
	cI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cI {
		goto h
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cJ
	if cJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto h
bk:
	fZ = m.Env.PyObject_GetAttr(m, c, cK)
	a = m.M
	r = fZ
	goto bl
bm:
	f0 = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[27])))
	f1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(f1)+72))
	if cN == 0 {
		goto bq
	}
	f2 = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, r, cM)
	a = m.M
	v = f2
br:
	cO = 545
	if v != 0 {
		goto bc
	}
	cP = r
	cQ = cO
	goto I
bq:
	f3 = m.Env.PyObject_GetAttr(m, r, cM)
	a = m.M
	v = f3
	goto br
ae:
	eG = v
	eH = 545
	goto O
bd:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bs
	}
	f6 = m.G16
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, cW, f7)
	a = m.M
	if f8 == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cX = Fn1634(m, bp)
	a = m.M
	if cX == 0 {
		goto ae
	}
	B = cX
	goto Z
x:
	h = b
	i = 0
	j = 547
	k = e
	goto a
j:
	gv = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[32])))
	gw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(gw)+72))
	if dG == 0 {
		goto bt
	}
	gx = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, c, dF)
	a = m.M
	o = gx
bu:
	if o != 0 {
		goto bv
	}
	h = b
	i = 0
	j = 551
	k = e
	goto a
k:
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dA + 1
bw:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bv
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aF = m.Env.PyObject_VectorcallMethod(m, gu, b+80, int32(-2147483647), bv)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dB {
		goto af
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dC
	if dC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if aF != 0 {
		goto bx
	}
	h = b
	i = bv
	j = 549
	k = e
	goto a
ag:
	if dc == 0 {
		goto by
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if dd < 1073741824 {
		df = dd
		bs = d
		goto ah
	}
	U = d
ai:
	gm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gn = m.G21
	if gm == gn {
		goto bz
	}
	dk = b + 80 | 4
	V = 0
	dl = -2147483645
	ae = n
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	D = Fn1628(m, ae, dk, dl)
	a = m.M
	if V == 0 {
		goto y
	}
	dm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dm {
		goto y
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dn
	if dn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	do = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < do {
		goto aj
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dp
	if dp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aj:
	dq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dq {
		goto ak
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dr
	if dr != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ak:
	ds = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ds {
		goto al
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dt
	if dt != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	if D == 0 {
		goto x
	}
	gp = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[31])))
	gq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(gq)+76))
	if dv == 0 {
		goto bB
	}
	gr = m.T0[dv].(func(*base.Module, int32, int32, int32) int32)(m, c, du, D)
	a = m.M
	dw = gr
bC:
	dx = 0
	if dx <= dw {
		goto bD
	}
	G = D
	H = dx
	I = 0
	J = 547
	goto b
be:
	if bj == 0 {
		goto j
	}
	goto k
bf:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bE
	}
	gb = m.G16
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_GivenExceptionMatches(m, c6, gc)
	a = m.M
	if gd == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	c7 = Fn1634(m, bq)
	a = m.M
	if c7 == 0 {
		goto x
	}
	n = c7
	goto ac
bg:
	gh = m.Env.PyObject_GetAttr(m, c, c8)
	a = m.M
	C = gh
	goto bh
bi:
	gi = m.G9
	if d == gi {
		goto am
	}
	gj = m.G10
	if d == gj {
		goto am
	}
	gk = m.G5
	if d != gk {
		goto bF
	}
am:
	gl = m.G9
	dc = base.B2i32(d == gl)
	goto ag
bF:
	da = 0
	db = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if da <= db {
		dc = db
		goto ag
	}
	aW = C
	aX = da
	aY = n
	aZ = 547
	goto bb
ah:
	*(*int32)(unsafe.Add(a, uint32(bs))) = df + 1
	U = bs
	goto ai
by:
	br = m.G5
	de = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < de {
		U = br
		goto ai
	}
	df = de
	bs = br
	goto ah
bz:
	bt = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dg {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dg + 1
bG:
	dh = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dh {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dh + 1
bH:
	di = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < di {
		goto an
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dj
	if dj != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	dk = b + 80
	V = bu
	dl = 4
	ae = bt
	goto bA
bB:
	gs = m.Env.PyObject_SetAttr(m, c, du, D)
	a = m.M
	dw = gs
	goto bC
bD:
	dy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dy {
		goto k
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dz
	if dz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto k
bx:
	dD = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dD {
		goto j
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dE
	if dE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto j
bt:
	gy = m.Env.PyObject_GetAttr(m, c, dF)
	a = m.M
	o = gy
	goto bu
bv:
	gz = m.G9
	if o == gz {
		goto ao
	}
	gA = m.G10
	if o == gA {
		goto ao
	}
	gB = m.G5
	if o != gB {
		goto bI
	}
ao:
	gC = m.G9
	dJ = base.B2i32(o == gC)
bJ:
	dK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dK {
		goto ap
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dL
	if dL != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ap:
	if dJ != 0 {
		goto bK
	}
	X = 0
z:
	gZ = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[34])))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if et == 0 {
		goto bL
	}
	g1 = m.T0[et].(func(*base.Module, int32, int32) int32)(m, c, es)
	a = m.M
	Y = g1
bM:
	if Y != 0 {
		goto bN
	}
	h = b
	i = X
	j = 555
	k = e
	goto a
bI:
	dH = 0
	dI = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dH <= dI {
		dJ = dI
		goto bJ
	}
	G = o
	H = dH
	I = 0
	J = 551
	goto b
bK:
	gD = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[32])))
	gE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if dN == 0 {
		goto bO
	}
	gF = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, c, dM)
	a = m.M
	g = gF
bP:
	if g != 0 {
		goto bQ
	}
	h = b
	i = 0
	j = 552
	k = e
	goto a
bO:
	gG = m.Env.PyObject_GetAttr(m, c, dM)
	a = m.M
	g = gG
	goto bP
bQ:
	dO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gH = m.G32
	if dO == gH {
		goto bR
	}
	gI = m.G31
	if dO != gI {
		goto bS
	}
bR:
	dP = *(*int32)(unsafe.Add(a, uint32(g)))
	if dP <= 1073741823 {
		goto bT
	}
	aK = 0
	f = g
	af = 0
A:
	p = 0
	s = aK
B:
	if af != 0 {
		goto bU
	}
	gL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gM = m.G32
	dW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gL != gM {
		goto bV
	}
	if dW <= s {
		goto l
	}
	gN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(gN+s<<2)))
	dX = *(*int32)(unsafe.Add(a, uint32(bx)))
	if dX < 1073741824 {
		dZ = dX
		bz = bx
		goto aq
	}
	bA = bx
ar:
	w = bA
	aL = s + 1
bW:
	if p == 0 {
		goto C
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d4 {
		goto C
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d5
	if d5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	d6 = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[28])))
	bB = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[35])))
	gS = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gR, bB, gS)
	a = m.M
	if ag == 0 {
		goto bX
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d7 {
		t = ag
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = d7 + 1
	t = ag
as:
	gW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gX = m.G21
	if gW == gX {
		goto bY
	}
	W = t
	E = 0
	ee = -2147483647
	ef = b + 80 | 4
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	gY = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[36])))
	if F == 0 {
		eo = W
		ep = E
		goto b0
	}
	eg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eg {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eg + 1
b1:
	aM = m.Env.PyObject_Vectorcall(m, W, ef, ee, F)
	a = m.M
	if E == 0 {
		goto D
	}
	eh = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eh {
		goto D
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ei
	if ei != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	ej = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ej {
		goto at
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ek
	if ek != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
at:
	el = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < el {
		goto au
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = em
	if em != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
au:
	if aM != 0 {
		goto b2
	}
	en = 0
	eo = en
	ep = en
b0:
	bF = eo
	bG = ep
	bH = w
	bI = 0
	bJ = f
	bK = 553
	goto a9
av:
	if 1073741823 < bw {
		aK = aH
		f = aI
		af = aJ
		goto A
	}
	dV = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dV
	if dV != 0 {
		aK = aH
		f = aI
		af = aJ
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aK = aH
	f = aI
	af = aJ
	goto A
bS:
	dS = 552
	dT = 0
	aG = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if aG != 0 {
		goto b3
	}
	G = g
	H = dT
	I = 0
	J = dS
	goto b
bT:
	dQ = dP + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ
	dR = 0
	bw = dQ
	aH = dR
	aI = g
	aJ = dR
	goto av
b3:
	gJ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(gJ)+112))
	if dU == 0 {
		aO = g
		eI = dT
		eJ = 0
		eK = aG
		eL = dS
		goto a8
	}
	gK = *(*int32)(unsafe.Add(a, uint32(g)))
	bw = gK
	aH = -1
	aI = aG
	aJ = dU
	goto av
l:
	d2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d2 {
		X = p
		goto z
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d3
	if d3 != 0 {
		X = p
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	X = p
	goto z
bU:
	d0 = m.T0[af].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if d0 != 0 {
		w = d0
		aL = s
		goto bW
	}
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto l
	}
	gO = m.G23
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = Fn1655(m, d1, gP)
	a = m.M
	if gQ != 0 {
		goto b4
	}
	K = b
	L = p
	N = f
	O = 552
	P = e
	goto i
aq:
	*(*int32)(unsafe.Add(a, uint32(bz))) = dZ + 1
	bA = bz
	goto ar
bV:
	if dW <= s {
		goto l
	}
	by = *(*int32)(unsafe.Add(a, uint32(f+16+s<<2)))
	dY = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dY {
		bA = by
		goto ar
	}
	dZ = dY
	bz = by
	goto aq
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
bX:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto aw
	}
	gT = m.G16
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_GivenExceptionMatches(m, d8, gU)
	a = m.M
	if gV != 0 {
		goto b5
	}
	K = b
	L = w
	N = f
	O = 553
	P = e
	goto i
aw:
	d9 = Fn1634(m, bB)
	a = m.M
	if d9 != 0 {
		t = d9
		goto as
	}
	K = b
	L = w
	N = f
	O = 553
	P = e
	goto i
b5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
bY:
	bC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ea {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ea + 1
b6:
	eb = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eb {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eb + 1
b7:
	ec = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ec {
		goto ax
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ed
	if ed != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ax:
	W = bC
	E = bD
	ee = 2
	ef = b + 80
	goto bZ
b2:
	eq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eq {
		p = w
		s = aL
		goto B
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = er
	if er != 0 {
		p = w
		s = aL
		goto B
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	p = w
	s = aL
	goto B
bL:
	g2 = m.Env.PyObject_GetAttr(m, c, es)
	a = m.M
	Y = g2
	goto bM
bN:
	eu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eu {
		goto ay
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ev
	if ev != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ay:
	g3 = m.G5
	if Y == g3 {
		goto m
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ew {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ew + 1
b8:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ex
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aN = m.Env.PyObject_VectorcallMethod(m, g5, b+80, int32(-2147483647), ex)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ey {
		goto az
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ez
	if ez != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
az:
	if aN != 0 {
		goto b9
	}
	h = b
	i = X
	j = 556
	k = e
	goto a
m:
	eC = m.G5
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < eD {
		eF = eC
		goto ca
	}
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(eE))) = eD + 1
	eF = eE
ca:
	x = b
	ay = X
	az = eF
	goto aJ
b9:
	eA = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eA {
		goto m
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eB
	if eB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto m
}
func Fn4757(m *base.Module) int32 {
	a := m.M
	var ba, b, ag, c, G, bb, bc, bd, be, bf, ah, H, bg, bh, bi, bj int32
	var bk, ai, I, bl, bm, bn, bo, bp, aj, J, bq, br, bs, bt, bu, ak int32
	var B, bv, bw, bx, by, bz, bA, al, n, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, am, K, bK, bL, bM, bN, bO, an, C, bP, bQ, bR, bS, bT int32
	var bU, ao, o, bV, bW, bX, bY, bZ, b0, b1, b2, b3, ap, L, b4, b5 int32
	var b6, b7, b8, aq, x, b9, ca, cb, cc, cd, ce, cf, ar, r, cg, ch int32
	var ci, cj, ck, cl, cm, cn, as, f, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, at, d, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var au, s, c0, c1, c2, c3, c4, c5, c6, c7, av, t, c8, c9, da, db int32
	var dc, dd, de, df, aw, i, dg, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, ax, u, du, dv, dw, dx, dy, dz, dA, dB, ay, v int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, az, N, dK, dL, dM, dN, dO, aA int32
	var D, dP, dQ, dR, dS, dT, dU, aB, O, dV, dW, dX, dY, dZ, aC, P int32
	var d0, d1, d2, d3, d4, aD, Q, d5, d6, d7, d8, d9, aE, R, ea, eb int32
	var ec, ed, ee, aF, S, ef, eg, eh, ei, ej, aG, E, ek, el, em, en int32
	var eo, ep, aH, T, eq, er, es, et, eu, aI, F, ev, ew, ex, ey, ez int32
	var eA, aJ, p, eB, eC, eD, eE, eF, eG, eH, eI, eJ, aK, l, eK, eL int32
	var eM, eN, eO, eP, eQ, eR, eS, eT, aL, h, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, aM, U, e8, e9, fa, fb, fc, aN int32
	var j, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, aO int32
	var q, fr, fs, ft, fu, fv, fw, fx, fy, fz, aP, y, fA, fB, fC, fD int32
	var fE, fF, fG, aQ, z, fH, fI, fJ, fK, fL, fM, fN, aR, A, fO, fP int32
	var fQ, fR, fS, fT, fU, aS, V, fV, fW, fX, fY, fZ, aT, W, f0, f1 int32
	var f2, f3, f4, aU, X, f5, f6, f7, f8, f9, aV, Y, ga, gb, gc, gd int32
	var ge, aW, Z, gf, gg, gh, gi, gj, aX, aa, gk, gl, gm, gn, gp, aY int32
	var ab, gq, gr, gs, gt, gu, aZ, w, gv, gw, gx, gy, gz, gA, gB, gC int32
	var a0, e, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ int32
	var gR, gS, gT, gU, gV, a1, ac, gW, gX, gY, gZ, g0, a2, k, g1, g2 int32
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, a3, g, hd, he, hf, hg int32
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, a4, a5, a6, ae int32
	var a7, af, a8, a9, ad int32
	var ht int64
	ba = m.G0
	b = ba - 288
	m.G0 = b
	ag = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ad = ag
		goto b
	}
	G = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[40])))
	be = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[41])))
	bf = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[42])))
	ah = Fn4786(m, b+204, b+208, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[43]))) = ah
	if ah == 0 {
		goto a
	}
	H = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[40])))
	bj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[41])))
	bk = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[42])))
	ai = Fn4786(m, b+200, b+208, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[45]))) = ai
	if ai == 0 {
		goto a
	}
	I = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[40])))
	bo = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[41])))
	bp = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[42])))
	aj = Fn4786(m, b+196, b+208, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[47]))) = aj
	if aj == 0 {
		goto a
	}
	J = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[40])))
	bt = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[41])))
	bu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[42])))
	ak = Fn4786(m, b+192, b+208, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[49]))) = ak
	if ak == 0 {
		goto a
	}
	B = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[40])))
	bz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[53])))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[54])))
	al = Fn4786(m, b+188, b+208, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[55]))) = al
	if al == 0 {
		goto a
	}
	n = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[40])))
	bI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[62])))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[63])))
	am = Fn4786(m, b+184, b+208, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[64]))) = am
	if am == 0 {
		goto a
	}
	K = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[40])))
	bN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[66])))
	bO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[67])))
	an = Fn4786(m, b+180, b+208, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[68]))) = an
	if an == 0 {
		goto a
	}
	C = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[40])))
	bT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[71])))
	bU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[72])))
	ao = Fn4786(m, b+176, b+208, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[73]))) = ao
	if ao == 0 {
		goto a
	}
	o = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[40])))
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[79])))
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	ap = Fn4786(m, b+172, b+208, b1, b2, b3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81]))) = ap
	if ap == 0 {
		goto a
	}
	L = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[40])))
	b7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[83])))
	b8 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[84])))
	aq = Fn4786(m, b+168, b+208, b6, b7, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[85]))) = aq
	if aq == 0 {
		goto a
	}
	x = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[40])))
	ce = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[89])))
	cf = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[90])))
	ar = Fn4786(m, b+164, b+208, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[91]))) = ar
	if ar == 0 {
		goto a
	}
	r = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[40])))
	cm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[94])))
	cn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[95])))
	as = Fn4786(m, b+160, b+208, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[96]))) = as
	if as == 0 {
		goto a
	}
	f = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	at = Fn4786(m, b+156, b+208, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112]))) = at
	if at == 0 {
		goto a
	}
	d = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cZ
	au = Fn4786(m, b+152, b+208, cW, cX, cY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131]))) = au
	if au == 0 {
		goto a
	}
	s = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[40])))
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[133])))
	c7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[134])))
	av = Fn4786(m, b+148, b+208, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[135]))) = av
	if av == 0 {
		goto a
	}
	t = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = da
	db = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[40])))
	de = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[133])))
	df = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[137])))
	aw = Fn4786(m, b+144, b+208, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[138]))) = aw
	if aw == 0 {
		goto a
	}
	i = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	ds = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143])))
	dt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	ax = Fn4786(m, b+140, b+208, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145]))) = ax
	if ax == 0 {
		goto a
	}
	u = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[40])))
	dA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[147])))
	dB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[148])))
	ay = Fn4786(m, b+136, b+208, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[149]))) = ay
	if ay == 0 {
		goto a
	}
	v = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[40])))
	dI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[151])))
	dJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[152])))
	az = Fn4786(m, b+132, b+208, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[153]))) = az
	if az == 0 {
		goto a
	}
	N = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[40])))
	dN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[155])))
	dO = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[156])))
	aA = Fn4786(m, b+128, b+208, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[157]))) = aA
	if aA == 0 {
		goto a
	}
	D = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[40])))
	dT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[160])))
	dU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[161])))
	aB = Fn4786(m, b+124, b+208, dS, dT, dU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[162]))) = aB
	if aB == 0 {
		goto a
	}
	O = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[40])))
	dY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[164])))
	dZ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[165])))
	aC = Fn4786(m, b+120, b+208, dX, dY, dZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[166]))) = aC
	if aC == 0 {
		goto a
	}
	P = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[40])))
	d3 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[168])))
	d4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[169])))
	aD = Fn4786(m, b+116, b+208, d2, d3, d4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[170]))) = aD
	if aD == 0 {
		goto a
	}
	Q = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[40])))
	d8 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[57])))
	d9 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[172])))
	aE = Fn4786(m, b+112, b+208, d7, d8, d9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[173]))) = aE
	if aE == 0 {
		goto a
	}
	R = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[40])))
	ed = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[58])))
	ee = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[175])))
	aF = Fn4786(m, b+108, b+208, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[176]))) = aF
	if aF == 0 {
		goto a
	}
	S = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[40])))
	ei = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[178])))
	ej = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[179])))
	aG = Fn4786(m, b+104, b+208, eh, ei, ej, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[180]))) = aG
	if aG == 0 {
		goto a
	}
	E = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = el
	em = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = em
	en = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[40])))
	eo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[183])))
	ep = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[184])))
	aH = Fn4786(m, b+100, b+208, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[185]))) = aH
	if aH == 0 {
		goto a
	}
	T = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = er
	es = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[40])))
	et = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[178])))
	eu = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[187])))
	aI = Fn4786(m, b+96, b+208, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[188]))) = aI
	if aI == 0 {
		goto a
	}
	F = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[40])))
	ez = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[183])))
	eA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[190])))
	aJ = Fn4786(m, b+92, b+208, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[191]))) = aJ
	if aJ == 0 {
		goto a
	}
	p = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40])))
	eI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[194])))
	eJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[195])))
	aK = Fn4786(m, b+88, b+208, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[196]))) = aK
	if aK == 0 {
		goto a
	}
	l = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[40])))
	eS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[203])))
	eT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[204])))
	aL = Fn4786(m, b+84, b+208, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[205]))) = aL
	if aL == 0 {
		goto a
	}
	h = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = e2
	ht = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = ht
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[213])))
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[214])))
	aM = Fn4786(m, b+80, b+208, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215]))) = aM
	if aM == 0 {
		goto a
	}
	U = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[40])))
	fb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[218])))
	fc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[219])))
	aN = Fn4786(m, b+76, b+208, fa, fb, fc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[220]))) = aN
	if aN == 0 {
		goto a
	}
	j = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	fp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[228])))
	fq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[229])))
	aO = Fn4786(m, b+72, b+208, fo, fp, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[230]))) = aO
	if aO == 0 {
		goto a
	}
	q = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[40])))
	fy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[234])))
	fz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[235])))
	aP = Fn4786(m, b+68, b+208, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[236]))) = aP
	if aP == 0 {
		goto a
	}
	y = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[40])))
	fF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[62])))
	fG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[238])))
	aQ = Fn4786(m, b+64, b+208, fE, fF, fG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[239]))) = aQ
	if aQ == 0 {
		goto a
	}
	z = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[40])))
	fM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[242])))
	fN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[243])))
	aR = Fn4786(m, b+60, b+208, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[244]))) = aR
	if aR == 0 {
		goto a
	}
	A = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[40])))
	fT = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[246])))
	fU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[247])))
	aS = Fn4786(m, b+56, b+208, fS, fT, fU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[248]))) = aS
	if aS == 0 {
		goto a
	}
	V = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[40])))
	fY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[250])))
	fZ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[251])))
	aT = Fn4786(m, b+52, b+208, fX, fY, fZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[252]))) = aT
	if aT == 0 {
		goto a
	}
	W = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[40])))
	f3 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[254])))
	f4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[251])))
	aU = Fn4786(m, b+48, b+208, f2, f3, f4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[255]))) = aU
	if aU == 0 {
		goto a
	}
	X = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[40])))
	f8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[257])))
	f9 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[258])))
	aV = Fn4786(m, b+44, b+208, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[259]))) = aV
	if aV == 0 {
		goto a
	}
	Y = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[40])))
	gd = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[60])))
	ge = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[261])))
	aW = Fn4786(m, b+40, b+208, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[262]))) = aW
	if aW == 0 {
		goto a
	}
	Z = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[40])))
	gi = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[264])))
	gj = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[265])))
	aX = Fn4786(m, b+36, b+208, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[266]))) = aX
	if aX == 0 {
		goto a
	}
	aa = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[40])))
	gn = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[97])))
	gp = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[268])))
	aY = Fn4786(m, b+32, b+208, gm, gn, gp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[269]))) = aY
	if aY == 0 {
		goto a
	}
	ab = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[40])))
	gt = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[164])))
	gu = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[271])))
	aZ = Fn4786(m, b+28, b+208, gs, gt, gu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[272]))) = aZ
	if aZ == 0 {
		goto a
	}
	w = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[40])))
	gB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[277])))
	gC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[278])))
	a0 = Fn4786(m, b+24, b+208, gA, gB, gC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[279]))) = a0
	if a0 == 0 {
		goto a
	}
	e = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	gU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[290])))
	gV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[291])))
	a1 = Fn4786(m, b+20, b+208, gT, gU, gV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[292]))) = a1
	if a1 == 0 {
		goto a
	}
	ac = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[40])))
	gZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[294])))
	g0 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[295])))
	a2 = Fn4786(m, b+16, b+208, gY, gZ, g0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[296]))) = a2
	if a2 == 0 {
		goto a
	}
	k = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	ha = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[300])))
	hb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[301])))
	hc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hc
	a3 = Fn4786(m, b+12, b+208, g9, ha, hb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[303]))) = a3
	if a3 == 0 {
		goto a
	}
	g = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	hr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[306])))
	hs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[307])))
	a4 = Fn4786(m, b+8, b+208, hq, hr, hs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[308]))) = a4
	if a4 == 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		ad = 0
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	ae = 0
	if a6 == ae {
		a9 = ae
		goto c
	}
	ad = ae
b:
	m.G0 = b + 288
	return ad
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = a9
	goto b
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		ad = ag
		goto b
	}
	af = -1
	a8 = a7 + af
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		ad = af
		goto b
	}
	a9 = af
	goto c
}
func Fn4859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, fM, b, fN, bh, bi, b4, fO, fP, I, aL, fQ, fR, fS, aM, b5 int32
	var c, fT, fU, fV, fW, b6, fX, fY, aN, fZ, f0, f1, b7, b8, b9, ca int32
	var bj, cb, p, f2, cc, f3, cd, f4, f5, x, f6, ce, f7, cf, f8, f9 int32
	var J, cg, ch, ga, ci, gb, cj, gc, gd, y, bk, ge, ck, gf, cl, gg int32
	var gh, ad, cm, cn, gi, gj, gk, co, gl, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, bl, cy, cz, bm, cA, cB, cC, cD, gm, ai, cE, aj, gn, gp int32
	var aO, cF, cG, gq, cH, gr, cI, gs, gt, ae, gu, cJ, gv, cK, gw, gx int32
	var ak, gy, cL, gz, cM, gA, gB, aP, h, gC, gD, cN, cO, cP, cQ, gE int32
	var cR, cS, cT, cU, z, gF, bn, K, gG, cV, bo, cW, bp, cX, gH, i int32
	var L, j, cY, cZ, gI, gJ, d, c0, c1, gK, gL, gM, gN, c2, c3, gO int32
	var gP, c4, c5, E, gQ, gR, N, aQ, c6, c7, aR, c8, bq, c9, da, db int32
	var dc, dd, de, df, dg, dh, di, dj, dk, dl, O, F, dm, al, dn, am int32
	var do, s, e, dp, gS, br, gT, an, dq, dr, gU, gV, gW, ds, k, gX int32
	var bs, q, gY, gZ, g0, ao, bt, bu, dt, du, bv, bw, dv, bx, g1, by int32
	var dw, g2, dx, bz, dy, bA, bB, dz, dA, bC, dB, g3, l, aS, g4, g5 int32
	var ap, dC, dD, g6, g7, aT, dE, dF, dG, dH, dI, dJ, bD, aU, dK, dL int32
	var dM, dN, aV, dO, dP, dQ, dR, dS, dT, A, g8, bE, P, g9, dU, bF int32
	var dV, bG, dW, ha, Q, t, B, dX, dY, hb, hc, g, dZ, d0, hd, he int32
	var hf, hg, d1, d2, hh, hi, d3, d4, G, hj, hk, R, aW, d5, d6, aX int32
	var d7, bH, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, S int32
	var H, el, aq, em, ar, en, f, u, eo, hl, bI, hm, as, ep, eq, hn int32
	var ho, hp, er, n, hq, bJ, r, hr, hs, ht, at, bK, bL, es, et, bM int32
	var bN, eu, bO, hu, bP, ev, hv, ew, bQ, ex, bR, bS, ey, ez, bT, eA int32
	var hw, o, aY, hx, hy, au, eB, eC, hz, hA, aZ, eD, eE, eF, eG, eH int32
	var eI, bU, a0, eJ, eK, eL, eM, a1, eN, eO, eP, eQ, eR, eS, v, w int32
	var hB, hC, eT, bV, eU, eV, bW, eW, hD, eX, eY, eZ, e0, av, aw, ax int32
	var ay, e1, a2, e2, e3, e4, e5, az, e6, e7, e8, e9, aA, aB, aC, aD int32
	var fa, fb, fc, a3, a4, bX, bY, bZ, b0, b1, b2, fd, fe, aE, aF, aG int32
	var aH, aI, aJ, ff, fg, T, a5, U, V, a6, a7, fh, fi, fj, fk, fl int32
	var fm, fn, fo, W, X, C, Y, Z, D, fp, fq, fr, fs, a8, a9, ba int32
	var bb, ft, fu, bc, bd, be, fv, fw, fx, fy, fz, fA, fB, af, ag, ah int32
	var fC, fD, aa, ab, ac, bf, fE, fF, fG, fH, fI, fJ, bg, fK, fL, aK int32
	var hE int64
	_, _, _, _ = fS, f1, g7, hA
	b3 = 0
	fM = m.G0
	b = fM - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b3
	fN = m.G1
	hE = *(*int64)(unsafe.Add(a, uint32(fN)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hE
	if l3 == b3 {
		goto X
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bh < 0 {
		goto e
	}
	if bh == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto aI
	default:
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aN + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aN + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN + 104833
	fZ = m.G12
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, aN+104287, b)
	a = m.M
e:
	cb = m.G1
	Fn4766(m, cb+86170, 248, cb+922)
	a = m.M
	aK = 0
i:
	m.G0 = b + 80
	return aK
j:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bf == 0 {
		goto m
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fE {
		goto m
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fF
	if fF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
m:
	if ab == 0 {
		goto n
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fG {
		goto n
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fH
	if fH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
n:
	if aa == 0 {
		goto o
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fI {
		goto o
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fJ
	if fJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bg == 0 {
		aK = ac
		goto i
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fK {
		aK = ac
		goto i
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fL
	if fL != 0 {
		aK = ac
		goto i
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aK = ac
	goto i
Z:
	f2 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[310])))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cd == 0 {
		goto aK
	}
	f4 = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	x = f4
aL:
	if x != 0 {
		goto aM
	}
	fw = 254
	fx = 0
aN:
	fy = fw
	fz = fx
	fA = 0
aO:
	fB = m.G1
	Fn4766(m, fB+86170, fy, fB+922)
	a = m.M
	af = fz
	ag = fA
	ah = 0
p:
	fC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fC {
		aa = af
		ab = ag
		ac = ah
		goto j
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fD
	if fD != 0 {
		aa = af
		ab = ag
		ac = ah
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	aa = af
	ab = ag
	ac = ah
	goto j
aP:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b9 != 0 {
		p = b9
		goto Z
	}
	ca = m.G1
	Fn4766(m, ca+86170, 252, ca+922)
	a = m.M
	bj = 0
	aa = bj
	ab = bj
	ac = bj
	goto j
aQ:
	if I == 0 {
		goto e
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b7 {
		goto e
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b8
	if b8 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto e
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[311])))
	fV = m.Env.PyObject_GetOptionalAttr(m, c, fU, b+64)
	a = m.M
	if fV != 0 {
		goto aP
	}
	fW = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < b6 {
		goto aR
	}
	fX = m.G10
	*(*int32)(unsafe.Add(a, uint32(fX))) = b6 + 1
aR:
	fY = m.G10
	p = fY
	goto Z
X:
	if l2 != 1 {
		goto aJ
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < b5 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = b5 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	c = aM
	goto q
Y:
	fO = m.G1
	fP = Fn4845(m, l3, l1+l2<<2, b+64, b+60, l2, bh, fO+87816)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if fP < 0 {
		goto aQ
	}
	if l2 != 0 {
		c = I
		goto q
	}
	if I != 0 {
		c = I
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL + 104833
	fQ = m.G12
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = m.Env.PyErr_Format(m, fR, aL+104287, b+32)
	a = m.M
	goto e
aI:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b4 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b4 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bi
	goto Y
aK:
	f5 = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	x = f5
	goto aL
aM:
	f6 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[312])))
	f7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if cf == 0 {
		goto aU
	}
	f8 = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, x, ce)
	a = m.M
	J = f8
aV:
	if J != 0 {
		goto aW
	}
	fa = x
	fb = 0
	fc = 254
aX:
	a3 = 0
	a4 = fa
	bX = a3
	bY = a3
	bZ = a3
	b0 = fb
	b1 = fc
	b2 = a3
aY:
	fd = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fd {
		goto aa
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fe
	if fe != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aa:
	if J == 0 {
		T = bX
		a5 = bY
		U = bZ
		V = b0
		a6 = b1
		a7 = b2
		goto r
	}
	aE = bX
	aF = bY
	aG = bZ
	aH = b0
	aI = b1
	aJ = b2
ab:
	ff = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ff {
		T = aE
		a5 = aF
		U = aG
		V = aH
		a6 = aI
		a7 = aJ
		goto r
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fg
	if fg != 0 {
		T = aE
		a5 = aF
		U = aG
		V = aH
		a6 = aI
		a7 = aJ
		goto r
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	T = aE
	a5 = aF
	U = aG
	V = aH
	a6 = aI
	a7 = aJ
r:
	if T == 0 {
		goto s
	}
	fh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fh {
		goto s
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fi
	if fi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	if U == 0 {
		goto t
	}
	fj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fj {
		goto t
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fk
	if fk != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	fl = 0
	if V == fl {
		goto u
	}
	fm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fm {
		goto u
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fn
	if fn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
u:
	fo = 0
	W = fo
	X = fo
	C = a5
	Y = fl
	Z = a6
	D = a7
h:
	if C == 0 {
		goto v
	}
	fp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fp {
		goto v
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fq
	if fq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if D == 0 {
		goto w
	}
	fr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fr {
		goto w
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fs
	if fs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	if W == 0 {
		bc = X
		bd = Y
		be = Z
		goto x
	}
	a8 = W
	a9 = X
	ba = Y
	bb = Z
aZ:
	ft = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ft {
		bc = a9
		bd = ba
		be = bb
		goto x
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fu
	if fu != 0 {
		bc = a9
		bd = ba
		be = bb
		goto x
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	bc = a9
	bd = ba
	be = bb
x:
	fv = m.G1
	Fn4766(m, fv+86170, be, fv+922)
	a = m.M
	af = bc
	ag = bd
	ah = 0
	goto p
aU:
	f9 = m.Env.PyObject_GetAttr(m, x, ce)
	a = m.M
	J = f9
	goto aV
aW:
	cg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cg {
		goto ac
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ch
	if ch != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	ga = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[310])))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if cj == 0 {
		goto a0
	}
	gc = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, c, ci)
	a = m.M
	y = gc
a1:
	if y != 0 {
		goto a2
	}
	bk = 0
	cr = bk
	cs = bk
	ct = 255
	cu = bk
a3:
	cv = 0
	aE = cr
	aF = cs
	aG = cv
	aH = cv
	aI = ct
	aJ = cu
	goto ab
a0:
	gd = m.Env.PyObject_GetAttr(m, c, ci)
	a = m.M
	y = gd
	goto a1
ad:
	if cw == 0 {
		goto a4
	}
	cx = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[313])))
	cy = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741824 <= cy {
		ai = bl
		goto ae
	}
	cB = cy
	cC = bl
	cD = cx + 917188
a5:
	*(*int32)(unsafe.Add(a, uint32(cC))) = cB + 1
	gm = *(*int32)(unsafe.Add(a, uint32(cD)))
	ai = gm
ae:
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cE {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cE + 1
a6:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aO = m.Env.PyObject_VectorcallMethod(m, gp, b+64, int32(-2147483647), aj)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cF {
		goto af
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cG
	if cG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	if aO != 0 {
		goto a7
	}
	e8 = 257
a8:
	e9 = 0
	aA = e9
	aB = e9
	aC = e8
	aD = aj
y:
	if ai == 0 {
		aE = ad
		aF = aA
		aG = aO
		aH = aB
		aI = aC
		aJ = aD
		goto ab
	}
	a4 = ai
	bX = ad
	bY = aA
	bZ = aO
	b0 = aB
	b1 = aC
	b2 = aD
	goto aY
a2:
	ge = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[314])))
	gf = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(gf)+72))
	if cl == 0 {
		goto a9
	}
	gg = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, y, ck)
	a = m.M
	ad = gg
ba:
	if ad != 0 {
		goto bb
	}
	fa = y
	fb = 0
	fc = 255
	goto aX
a9:
	gh = m.Env.PyObject_GetAttr(m, y, ck)
	a = m.M
	ad = gh
	goto ba
bb:
	cm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cm {
		goto ag
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cn
	if cn != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	gi = m.G5
	gj = m.G10
	gk = m.G9
	co = base.B2i32(p == gk) | (base.B2i32(p == gj) | base.B2i32(p == gi))
	if co == 1 {
		gl = m.G9
		cw = base.B2i32(p == gl)
		goto ad
	}
	cp = 0
	cq = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cp <= cq {
		cw = cq
		goto ad
	}
	cr = ad
	cs = cp
	ct = 256
	cu = 0
	goto a3
a4:
	cz = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[315])))
	cA = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cA {
		ai = bm
		goto ae
	}
	cB = cA
	cC = bm
	cD = cz + 917176
	goto a5
a7:
	gq = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[57])))
	gr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(gr)+72))
	if cI == 0 {
		goto bc
	}
	gs = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, c, cH)
	a = m.M
	ae = gs
bd:
	if ae != 0 {
		goto be
	}
	e8 = 258
	goto a8
bc:
	gt = m.Env.PyObject_GetAttr(m, c, cH)
	a = m.M
	ae = gt
	goto bd
be:
	gu = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[58])))
	gv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if cK == 0 {
		goto bf
	}
	gw = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, c, cJ)
	a = m.M
	ak = gw
bg:
	if ak != 0 {
		goto bh
	}
	aA = 0
	aB = ae
	aC = 259
	aD = aj
	goto y
bf:
	gx = m.Env.PyObject_GetAttr(m, c, cJ)
	a = m.M
	ak = gx
	goto bg
bh:
	gy = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[59])))
	gz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if cM == 0 {
		goto bi
	}
	gA = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, c, cL)
	a = m.M
	aP = gA
bj:
	if aP != 0 {
		goto bk
	}
	aA = ak
	aB = ae
	aC = 260
	aD = aj
	goto y
bi:
	gB = m.Env.PyObject_GetAttr(m, c, cL)
	a = m.M
	aP = gB
	goto bj
bk:
	h = m.Env.PyTuple_New(m, int32(7))
	a = m.M
	if h == 0 {
		aA = ak
		aB = ae
		aC = 254
		aD = aP
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = aP
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ak
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aO
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = J
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[316])))
	cN = m.Env.PyUnicode_Format(m, gD, h)
	a = m.M
	if cN == 0 {
		cO = 0
		a8 = h
		a9 = cO
		ba = cO
		bb = 254
		goto aZ
	}
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cP {
		goto ah
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cQ
	if cQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cN
	if co == 0 {
		goto bl
	}
	gE = m.G9
	cT = base.B2i32(p == gE)
bm:
	cU = 0
	if cT != 0 {
		v = cU
		w = cU
		goto c
	}
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(z)+92))
	bn = gF
bn:
	K = *(*int32)(unsafe.Add(a, uint32(bn)))
	if K == 0 {
		goto bo
	}
	gG = m.G5
	if K != gG {
		goto bp
	}
bo:
	cV = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if cV != 0 {
		bn = cV
		goto bn
	}
	bo = 0
	i = bo
	L = bo
	j = bo
bq:
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cY + 1
br:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, gJ, b+64, int32(-2147483647), cZ)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c0 {
		goto ai
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c1
	if c1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	if d != 0 {
		goto bs
	}
	O = 264
f:
	F = *(*int32)(unsafe.Add(a, uint32(z)+88))
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = 0
	if F != 0 {
		goto bt
	}
	dm = 0
	s = dm
	e = dm
z:
	dp = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[318])))
	br = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[319])))
	gT = *(*int32)(unsafe.Add(a, uint32(br)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gS, br, gT)
	a = m.M
	if an == 0 {
		goto bu
	}
	dq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dq {
		k = an
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dq + 1
	k = an
aj:
	gX = m.G4
	bs = 0
	if e == k {
		ap = bs
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(gX)))
	if e == q {
		ap = bs
		goto k
	}
	gY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+84))
	if -1 < gZ {
		goto ak
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if g0&64 == 0 {
		goto ak
	}
	if k == 0 {
		goto bv
	}
	ao = 1
	if e == k {
		l = ao
		goto a
	}
	if e == q {
		l = ao
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bt != 0 {
		goto bw
	}
	bu = e
bx:
	if bu == 0 {
		goto by
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bu)+128))
	if dt != k {
		bu = dt
		goto bx
	}
	l = ao
a:
	aS = l
A:
	ap = base.B2i32(aS == 0)
k:
	dC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dC {
		goto al
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dD
	if dD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
al:
	if F == 0 {
		goto am
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if g6 == s {
		goto am
	}
	g7 = m.Env.PyException_SetTraceback(m, F, s)
	a = m.M
am:
	aT = *(*int32)(unsafe.Add(a, uint32(z)+88))
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = F
	if aT == 0 {
		goto B
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dE {
		goto B
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dF
	if dF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	dG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dG {
		goto C
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dH
	if dH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if s == 0 {
		goto D
	}
	dI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dI {
		goto D
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dJ
	if dJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	if ap == 0 {
		goto bz
	}
	bD = 0
	av = bD
	aw = bD
	ax = O
	ay = bD
bA:
	e1 = *(*int32)(unsafe.Add(a, uint32(z)+92))
	a2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = L
	if a2 == 0 {
		goto E
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < e2 {
		goto E
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = e3
	if e3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
E:
	if i == 0 {
		goto F
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e4 {
		goto F
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e5
	if e5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	az = 0
	if j == az {
		W = av
		X = az
		C = aw
		Y = d
		Z = ax
		D = ay
		goto h
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e6 {
		W = av
		X = az
		C = aw
		Y = d
		Z = ax
		D = ay
		goto h
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e7
	if e7 != 0 {
		W = av
		X = az
		C = aw
		Y = d
		Z = ax
		D = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	W = av
	X = az
	C = aw
	Y = d
	Z = ax
	D = ay
	goto h
bl:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cR <= cS {
		cT = cS
		goto bm
	}
	fw = 261
	fx = cR
	goto aN
an:
	Fn4768(m, A, t, Q, B)
	a = m.M
	W = eX
	X = g
	C = eY
	Y = d
	Z = eZ
	D = e0
	goto h
c:
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[320])))
	eT = Fn4860(m, b+76, hC)
	a = m.M
	if eT != 0 {
		goto bB
	}
	fy = 275
	fz = v
	fA = w
	goto aO
bp:
	cW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cW {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cW + 1
bC:
	bp = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cX {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cX + 1
bD:
	gH = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	i = bp
	L = K
	j = gH
	goto bq
d:
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(A)+92))
	bE = g8
bE:
	P = *(*int32)(unsafe.Add(a, uint32(bE)))
	if P == 0 {
		goto bF
	}
	g9 = m.G5
	if P != g9 {
		goto bG
	}
bF:
	dU = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if dU != 0 {
		bE = dU
		goto bE
	}
	bF = 0
	Q = bF
	t = bF
	B = bF
bH:
	dX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dX {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dX + 1
bI:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dY
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, hc, b+64, int32(-2147483647), dY)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dZ {
		goto ao
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d0
	if d0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	if g != 0 {
		goto bJ
	}
	S = 270
g:
	H = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = 0
	if H != 0 {
		goto bK
	}
	el = 0
	f = el
	u = el
G:
	eo = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[318])))
	bI = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[319])))
	hm = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hl, bI, hm)
	a = m.M
	if as == 0 {
		goto bL
	}
	ep = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ep {
		n = as
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ep + 1
	n = as
ap:
	hq = m.G4
	bJ = 0
	if f == n {
		au = bJ
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(hq)))
	if f == r {
		au = bJ
		goto l
	}
	hr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+84))
	if -1 < hs {
		goto aq
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if ht&64 == 0 {
		goto aq
	}
	if n == 0 {
		goto bM
	}
	at = 1
	if f == n {
		o = at
		goto b
	}
	if f == r {
		o = at
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bK != 0 {
		goto bN
	}
	bL = f
bO:
	if bL == 0 {
		goto bP
	}
	es = *(*int32)(unsafe.Add(a, uint32(bL)+128))
	if es != n {
		bL = es
		goto bO
	}
	o = at
b:
	aY = o
H:
	au = base.B2i32(aY == 0)
l:
	eB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eB {
		goto ar
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eC
	if eC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ar:
	if H == 0 {
		goto as
	}
	hz = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if hz == u {
		goto as
	}
	hA = m.Env.PyException_SetTraceback(m, H, u)
	a = m.M
as:
	aZ = *(*int32)(unsafe.Add(a, uint32(A)+88))
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = H
	if aZ == 0 {
		goto I
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eD {
		goto I
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eE
	if eE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
I:
	if f == 0 {
		goto J
	}
	eF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eF {
		goto J
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eG
	if eG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	if u == 0 {
		goto K
	}
	eH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eH {
		goto K
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eI
	if eI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
K:
	if au == 0 {
		goto bQ
	}
	bU = 0
	eX = bU
	eY = bU
	eZ = S
	e0 = bU
	goto an
at:
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto d
bs:
	gK = m.G9
	if d == gK {
		goto au
	}
	gL = m.G10
	if d == gL {
		goto au
	}
	gM = m.G5
	if d != gM {
		goto bR
	}
au:
	gN = m.G9
	c3 = base.B2i32(d == gN)
bS:
	if c3 == 0 {
		goto L
	}
	gO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gP = m.G27
	if gO != gP {
		goto bT
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c4 {
		E = d
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c4 + 1
	E = d
av:
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[322])))
	N = m.Env.PyUnicode_Format(m, gR, E)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if N == 0 {
		goto bU
	}
	if 1073741823 < aQ {
		goto aw
	}
	c6 = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c6
	if c6 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aw:
	c7 = Fn4860(m, b+76, N)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	if c7 == 0 {
		goto bV
	}
	if 1073741823 < aR {
		goto ax
	}
	c8 = aR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c8
	if c8 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ax:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c7
	c9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c9 {
		goto L
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = da
	if da != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
L:
	if i == 0 {
		goto M
	}
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < db {
		goto M
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dc
	if dc != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
M:
	if L == 0 {
		goto N
	}
	dd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dd {
		goto N
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = de
	if de != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	if j == 0 {
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < df {
		goto d
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dg
	if dg == 0 {
		goto at
	}
	goto d
bR:
	c2 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= c2 {
		c3 = c2
		goto bS
	}
	O = 265
	goto f
ay:
	O = 266
	goto f
az:
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	goto ay
bU:
	dj = 266
	if 1073741823 < aQ {
		O = dj
		goto f
	}
	dk = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dk
	if dk != 0 {
		O = dj
		goto f
	}
	dl = E
	goto az
bV:
	dh = 266
	if 1073741823 < aR {
		O = dh
		goto f
	}
	di = aR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = di
	if di == 0 {
		dl = N
		goto az
	}
	O = dh
	goto f
bT:
	c5 = m.Env.PyObject_Str(m, d)
	a = m.M
	if c5 == 0 {
		goto ay
	}
	E = c5
	goto av
bt:
	al = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dn {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dn + 1
bW:
	am = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if am == 0 {
		s = 0
		e = al
		goto z
	}
	do = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < do {
		s = am
		e = al
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = do + 1
	s = am
	e = al
	goto z
bu:
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto bX
	}
	gU = m.G16
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_GivenExceptionMatches(m, dr, gV)
	a = m.M
	if gW == 0 {
		goto bY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bX:
	ds = Fn4790(m, br)
	a = m.M
	if ds != 0 {
		k = ds
		goto aj
	}
bY:
	av = F
	aw = s
	ax = 267
	ay = e
	goto bA
ak:
	g4 = m.Env.PyErr_GivenExceptionMatches(m, e, k)
	a = m.M
	if g4 != 0 {
		ap = bs
		goto k
	}
	g5 = m.Env.PyErr_GivenExceptionMatches(m, e, q)
	a = m.M
	ap = base.B2i32(g5 == 0)
	goto k
bv:
	dx = 1
	if e == q {
		l = dx
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if bz == 0 {
		goto bZ
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if 1 <= dy {
		goto b0
	}
	aS = 0
	goto A
by:
	g1 = m.G18
	if k == g1 {
		l = ao
		goto a
	}
	by = e
b1:
	if by == 0 {
		goto b2
	}
	dw = *(*int32)(unsafe.Add(a, uint32(by)+128))
	if dw != q {
		by = dw
		goto b1
	}
	l = ao
	goto a
bw:
	du = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if !(1 <= du) {
		aS = 0
		goto A
	}
	bv = bt + 16
	bw = du + -1
b3:
	dv = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = base.B2i32(dv == k) | base.B2i32(dv == q)
	if bx != 0 {
		l = bx
		goto a
	}
	if bw != 0 {
		bv = bv + 4
		bw = bw + -1
		goto b3
	}
	l = bx
	goto a
b2:
	g2 = m.G18
	aS = base.B2i32(q == g2)
	goto A
bZ:
	bC = e
b4:
	if bC == 0 {
		goto b5
	}
	dB = *(*int32)(unsafe.Add(a, uint32(bC)+128))
	if dB != q {
		bC = dB
		goto b4
	}
	l = dx
	goto a
b0:
	bA = bz + 16
	bB = dy + -1
b6:
	dz = *(*int32)(unsafe.Add(a, uint32(bA)))
	dA = base.B2i32(dz == q)
	if dz == q {
		l = dA
		goto a
	}
	if bB != 0 {
		bA = bA + 4
		bB = bB + -1
		goto b6
	}
	l = dA
	goto a
b5:
	g3 = m.G18
	l = base.B2i32(q == g3)
	goto a
bz:
	aU = *(*int32)(unsafe.Add(a, uint32(z)+88))
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = dK
	if aU == dK {
		goto O
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dL {
		goto O
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dM
	if dM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
O:
	dN = *(*int32)(unsafe.Add(a, uint32(z)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = L
	if aV == 0 {
		goto P
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dO {
		goto P
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dP
	if dP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
P:
	if i == 0 {
		goto Q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dQ {
		goto Q
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dR
	if dR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	if j == 0 {
		goto d
	}
	dS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dS {
		goto d
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dT
	if dT != 0 {
		goto d
	}
	goto at
bG:
	dV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dV {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dV + 1
b7:
	bG = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dW {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dW + 1
b8:
	ha = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	Q = P
	t = bG
	B = ha
	goto bH
aA:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = g
	w = d
	goto c
bJ:
	hd = m.G9
	if g == hd {
		goto aB
	}
	he = m.G10
	if g == he {
		goto aB
	}
	hf = m.G5
	if g != hf {
		goto b9
	}
aB:
	hg = m.G9
	d2 = base.B2i32(g == hg)
ca:
	if d2 == 0 {
		goto R
	}
	hh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hi = m.G27
	if hh != hi {
		goto cb
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d3 {
		G = g
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d3 + 1
	G = g
aC:
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[323])))
	R = m.Env.PyUnicode_Format(m, hk, G)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if R == 0 {
		goto cc
	}
	if 1073741823 < aW {
		goto aD
	}
	d5 = aW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d5
	if d5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aD:
	d6 = Fn4860(m, b+76, R)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(R)))
	if d6 == 0 {
		goto cd
	}
	if 1073741823 < aX {
		goto aE
	}
	d7 = aX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d7
	if d7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d6
	d8 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < d8 {
		goto R
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = d9
	if d9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
R:
	if t == 0 {
		goto S
	}
	ea = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ea {
		goto S
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eb
	if eb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	if Q == 0 {
		goto T
	}
	ec = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ec {
		goto T
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ed
	if ed != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	if B == 0 {
		v = g
		w = d
		goto c
	}
	ee = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ee {
		v = g
		w = d
		goto c
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ef
	if ef == 0 {
		goto aA
	}
	v = g
	w = d
	goto c
b9:
	d1 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= d1 {
		d2 = d1
		goto ca
	}
	S = 271
	goto g
aF:
	S = 272
	goto g
aG:
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
	goto aF
cc:
	ei = 272
	if 1073741823 < aW {
		S = ei
		goto g
	}
	ej = aW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ej
	if ej != 0 {
		S = ei
		goto g
	}
	ek = G
	goto aG
cd:
	eg = 272
	if 1073741823 < aX {
		S = eg
		goto g
	}
	eh = aX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eh
	if eh == 0 {
		ek = R
		goto aG
	}
	S = eg
	goto g
cb:
	d4 = m.Env.PyObject_Str(m, g)
	a = m.M
	if d4 == 0 {
		goto aF
	}
	G = d4
	goto aC
bK:
	aq = *(*int32)(unsafe.Add(a, uint32(H)+4))
	em = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < em {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = em + 1
ce:
	ar = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if ar == 0 {
		f = aq
		u = 0
		goto G
	}
	en = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < en {
		f = aq
		u = ar
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = en + 1
	f = aq
	u = ar
	goto G
bL:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto cf
	}
	hn = m.G16
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_GivenExceptionMatches(m, eq, ho)
	a = m.M
	if hp == 0 {
		goto cg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	er = Fn4790(m, bI)
	a = m.M
	if er != 0 {
		n = er
		goto ap
	}
cg:
	eX = H
	eY = f
	eZ = 273
	e0 = u
	goto an
aq:
	hx = m.Env.PyErr_GivenExceptionMatches(m, f, n)
	a = m.M
	if hx != 0 {
		au = bJ
		goto l
	}
	hy = m.Env.PyErr_GivenExceptionMatches(m, f, r)
	a = m.M
	au = base.B2i32(hy == 0)
	goto l
bM:
	ew = 1
	if f == r {
		o = ew
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bQ == 0 {
		goto ch
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if 1 <= ex {
		goto ci
	}
	aY = 0
	goto H
bP:
	hu = m.G18
	if n == hu {
		o = at
		goto b
	}
	bP = f
cj:
	if bP == 0 {
		goto ck
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bP)+128))
	if ev != r {
		bP = ev
		goto cj
	}
	o = at
	goto b
bN:
	et = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if !(1 <= et) {
		aY = 0
		goto H
	}
	bM = bK + 16
	bN = et + -1
cl:
	eu = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = base.B2i32(eu == n) | base.B2i32(eu == r)
	if bO != 0 {
		o = bO
		goto b
	}
	if bN != 0 {
		bM = bM + 4
		bN = bN + -1
		goto cl
	}
	o = bO
	goto b
ck:
	hv = m.G18
	aY = base.B2i32(r == hv)
	goto H
ch:
	bT = f
cm:
	if bT == 0 {
		goto cn
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bT)+128))
	if eA != r {
		bT = eA
		goto cm
	}
	o = ew
	goto b
ci:
	bR = bQ + 16
	bS = ex + -1
co:
	ey = *(*int32)(unsafe.Add(a, uint32(bR)))
	ez = base.B2i32(ey == r)
	if ey == r {
		o = ez
		goto b
	}
	if bS != 0 {
		bR = bR + 4
		bS = bS + -1
		goto co
	}
	o = ez
	goto b
cn:
	hw = m.G18
	o = base.B2i32(r == hw)
	goto b
bQ:
	a0 = *(*int32)(unsafe.Add(a, uint32(A)+88))
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = eJ
	if a0 == eJ {
		goto U
	}
	eK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eK {
		goto U
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eL
	if eL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
U:
	eM = *(*int32)(unsafe.Add(a, uint32(A)+92))
	a1 = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = Q
	if a1 == 0 {
		goto V
	}
	eN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eN {
		goto V
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eO
	if eO != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
V:
	if t == 0 {
		goto W
	}
	eP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eP {
		goto W
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eQ
	if eQ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
W:
	if B == 0 {
		v = g
		w = d
		goto c
	}
	eR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eR {
		v = g
		w = d
		goto c
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eS
	if eS != 0 {
		v = g
		w = d
		goto c
	}
	goto aA
bB:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eU {
		goto aH
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = eV
	if eV != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aH:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	eW = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eW {
		af = v
		ag = w
		ah = bW
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = eW + 1
	hD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	af = v
	ag = w
	ah = hD
	goto p
}
func Fn5217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, b, e, H, d, I, J, K, f, h, i, s, t, j, k, u int32
	var l, L, n, v, N, w, o, x, p, q, y, z, r, A, O, c int32
	var g, P, Q, B, R, S, T, U, V, C, D, E, F int32
	if l1 != 0 {
		goto f
	}
	G = m.G75
	b = m.Env.PyErr_Occurred(m)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(G)))
	if b != 0 {
		goto g
	}
	m.Env.PyErr_SetNone(m, e)
	a = m.M
b:
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(R)
c:
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+70)) = uint8(E)
	F = E
h:
	return F
f:
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[324])))
	if T != U {
		F = l1
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn5198(m, V, 0, l2)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	if D != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	goto c
g:
	H = m.G24
	if b == e {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(H)))
	if b == d {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if -1 < J {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if K&64 == 0 {
		goto e
	}
	if e == 0 {
		goto i
	}
	f = 1
	if b == e {
		c = f
		goto a
	}
	if b == d {
		c = f
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if h != 0 {
		goto j
	}
	i = b
k:
	if i == 0 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if s != e {
		i = s
		goto k
	}
	c = f
a:
	g = c
d:
	B = g
m:
	if B == 0 {
		goto c
	}
	goto b
e:
	P = m.Env.PyErr_GivenExceptionMatches(m, b, e)
	a = m.M
	if P != 0 {
		goto b
	}
	Q = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	B = Q
	goto m
i:
	w = 1
	if b == d {
		c = w
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if o == 0 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= x {
		goto o
	}
	g = 0
	goto d
l:
	L = m.G18
	if e == L {
		c = f
		goto a
	}
	n = b
p:
	if n == 0 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if v != d {
		n = v
		goto p
	}
	c = f
	goto a
j:
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if !(1 <= t) {
		g = 0
		goto d
	}
	j = h + 16
	k = t + -1
r:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	l = base.B2i32(u == e) | base.B2i32(u == d)
	if l != 0 {
		c = l
		goto a
	}
	if k != 0 {
		j = j + 4
		k = k + -1
		goto r
	}
	c = l
	goto a
q:
	N = m.G18
	g = base.B2i32(d == N)
	goto d
n:
	r = b
s:
	if r == 0 {
		goto t
	}
	A = *(*int32)(unsafe.Add(a, uint32(r)+128))
	if A != d {
		r = A
		goto s
	}
	c = w
	goto a
o:
	p = o + 16
	q = x + -1
u:
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	z = base.B2i32(y == d)
	if y == d {
		c = z
		goto a
	}
	if q != 0 {
		p = p + 4
		q = q + -1
		goto u
	}
	c = z
	goto a
t:
	O = m.G18
	c = base.B2i32(d == O)
	goto a
}
func Fn6155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ct, fH, b, cu, bc, cv, bO, cw, bP, cx, bQ, cy, bR, fI, fJ, bS int32
	var cz, bT, cA, bU, cB, bd, fK, fL, fM, bV, fN, fO, cC, cD, bW, bX int32
	var fP, bY, bZ, ab, ac, fQ, fR, fS, fT, cE, ad, cF, ae, p, cG, fU int32
	var fV, u, cH, cI, cJ, cK, fW, fX, g, cL, b0, cM, cN, cO, cP, cQ int32
	var fY, fZ, i, cR, cS, f, f0, b1, cT, f1, f2, b2, f3, cU, f4, cV int32
	var f5, f6, o, b3, cW, f7, f8, cX, cY, cZ, be, c0, c1, c2, c3, f9 int32
	var c4, c5, ga, b4, bf, bg, bh, c6, bi, j, aA, b5, l, K, c, L int32
	var w, N, d, O, e, P, gb, gc, c7, gd, b6, c8, b7, c9, b8, da int32
	var b9, db, dc, ge, gf, gg, ca, dd, de, df, dg, cb, gh, dh, bj, aB int32
	var di, dj, gi, bk, dk, dl, dm, dn, do, cc, dp, dq, dr, h, aC, gj int32
	var cd, ce, af, bl, ag, bm, cf, gk, gl, Q, ds, dt, du, gm, dv, gn int32
	var dw, gp, gq, R, bn, dx, gr, dy, dz, q, dA, dB, gs, gt, x, dC int32
	var dD, dE, y, dF, dG, gu, dH, gv, dI, gw, gx, S, bo, dJ, gy, dK int32
	var dL, dM, dN, gz, dO, gA, dP, gB, gC, n, r, bp, dQ, dR, gD, gE int32
	var dS, bq, dT, gF, dU, gG, gH, gI, cg, br, dV, dW, dX, dY, dZ, d0 int32
	var d1, d2, aD, d3, d4, d5, d6, d7, k, bs, d8, gJ, gK, d9, ea, bt int32
	var eb, gL, ec, ch, ed, ee, aE, gM, gN, gO, gP, ci, ef, eg, gQ, gR int32
	var gS, bu, eh, cj, ei, ej, ek, ck, aF, aG, el, em, s, en, eo, gT int32
	var cl, A, aH, ep, gU, gV, eq, er, es, et, eu, v, z, ev, ew, ex int32
	var ey, ez, eA, eB, eC, gW, gX, ah, cm, eD, eE, eF, gY, gZ, g0, g1 int32
	var g2, g3, g4, g5, eG, eH, g6, ai, aj, eI, eJ, eK, eL, eM, bv, eN int32
	var g7, g8, eO, eP, aI, aJ, aK, aL, aM, aN, aO, cn, eQ, eR, eS, co int32
	var g9, eT, eU, ha, hb, hc, bw, eV, cp, cq, cr, eW, eX, eY, eZ, cs int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, e0, bx, by, bz, bA, bB, bC int32
	var bD, bE, bF, bG, e1, e2, aY, aZ, a0, a1, a2, a3, a4, a5, a6, ak int32
	var al, am, an, ao, ap, aq, ar, as, e3, e4, T, U, V, W, X, Y int32
	var Z, aa, e5, e6, e7, e8, e9, fa, fb, fc, B, C, D, E, F, G int32
	var H, I, fd, fe, ff, a7, at, au, av, a8, aw, ax, ay, az, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, J, t, bH, fs, ft, bI int32
	var fu, fv, bJ, fw, fx, a9, bK, hd, he, hf, bL, fy, fz, bM, fA, fB int32
	var bN, fC, fD, fE, ba, bb int32
	var hg, hh, hi, hj, fF, fG int64
	var hk float64
	_, _, _, _, _ = fM, gP, gS, hc, hf
	ct = 0
	fH = m.G0
	b = fH - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	cu = m.G1
	hg = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hh
	if l3 == ct {
		goto O
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc < 0 {
		goto f
	}
	if bc == 0 {
		goto O
	}
	cv = l1 + l2<<2
	switch l2 {
	case 0:
		goto ax
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bd + 90708
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bd + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bd + 21920
	fK = m.G12
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, bd+104287, b+48)
	a = m.M
g:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bM == 0 {
		goto t
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fA {
		goto t
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = fB
	if fB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
t:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bN == 0 {
		goto u
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fC {
		goto u
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fD
	if fD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
u:
	fE = m.G1
	Fn5898(m, fE+90625, 602, fE+1745)
	a = m.M
	ba = 0
	bb = b
h:
	m.G0 = bb + 144
	return ba
f:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bL == 0 {
		goto g
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fy {
		goto g
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = fz
	if fz != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	bK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK + 90708
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bK + 21920
	hd = m.G12
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_Format(m, he, bK+104287, b+80)
	a = m.M
	goto f
aA:
	a9 = ac + 2
	goto b
aB:
	a9 = ac + 3
	goto b
aC:
	a9 = l2 + bX
	goto b
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cF {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cF + 1
aD:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+136))
	p = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cG
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	u = m.Env.PyObject_VectorcallMethod(m, fV, b+112, int32(-2147483647), cG)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cH {
		goto R
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cI
	if cI != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
R:
	if u == 0 {
		goto S
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cJ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cJ + 1
aE:
	cK = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	g = m.Env.PyObject_VectorcallMethod(m, fX, b+112, int32(-2147483646), int32(0))
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cL {
		goto v
	}
	b0 = cL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b0
	if b0 != 0 {
		cN = b0
		goto aF
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cM {
		goto v
	}
	cN = cM
aF:
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cO
	if cO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	if g == 0 {
		goto S
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cP {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cP + 1
aG:
	cQ = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	i = m.Env.PyObject_VectorcallMethod(m, fZ, b+112, int32(-2147483646), int32(0))
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cR {
		goto T
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cS
	if cS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
T:
	if i != 0 {
		goto aH
	}
	fe = 608
aI:
	ff = m.G1
	Fn5898(m, ff+90625, fe, ff+1745)
	a = m.M
	a7 = 0
	at = a7
	au = a7
	av = b
	a8 = g
	aw = i
	ax = a7
	ay = a7
	az = a7
U:
	fg = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fg {
		goto V
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fh
	if fh != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
V:
	if aw == 0 {
		goto w
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fi {
		goto w
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fj
	if fj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
w:
	if ax == 0 {
		goto x
	}
	fk = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fk {
		goto x
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fl
	if fl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
x:
	if au == 0 {
		goto y
	}
	fm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fm {
		goto y
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fn
	if fn != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
y:
	if az == 0 {
		goto z
	}
	fo = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fo {
		goto z
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fp
	if fp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
z:
	if ay == 0 {
		J = at
		t = av
		goto j
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fq {
		J = at
		t = av
		goto j
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fr
	if fr != 0 {
		J = at
		t = av
		goto j
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	J = at
	t = av
j:
	bH = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if bH == 0 {
		goto A
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fs {
		goto A
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ft
	if ft != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
A:
	bI = *(*int32)(unsafe.Add(a, uint32(t)+132))
	if bI == 0 {
		goto B
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fu {
		goto B
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fv
	if fv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
B:
	bJ = *(*int32)(unsafe.Add(a, uint32(t)+136))
	if bJ == 0 {
		ba = J
		bb = t
		goto h
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fw {
		ba = J
		bb = t
		goto h
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fx
	if fx != 0 {
		ba = J
		bb = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	ba = J
	bb = t
	goto h
W:
	cC = 3
	cD = l2 & cC
	if cD == cC {
		bZ = l2
		goto aJ
	}
	bW = b + 128 + l2<<2
	bX = 0
aK:
	fP = *(*int32)(unsafe.Add(a, uint32(bW)))
	if fP == 0 {
		goto aC
	}
	bY = bX + 1
	if cD^bY != 3 {
		bW = bW + 4
		bX = bY
		goto aK
	}
	bZ = l2 + bY
aJ:
	if uint32(l2) < 3 {
		goto i
	}
	ab = b + 128 + bZ<<2
	ac = bZ
aL:
	fQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if fQ == 0 {
		a9 = ac
		goto b
	}
	fR = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if fR != 0 {
		goto aM
	}
	a9 = ac + 1
	goto b
ax:
	bV = 0
	fN = m.G1
	fO = Fn6017(m, l3, cv, b+112, bV, b+128, l2, bc, fN+90708, bV)
	a = m.M
	if fO < bV {
		goto f
	}
	goto W
O:
	if l2 != 3 {
		goto az
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	cz = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cz {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cz + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cA {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cA + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cB {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cB + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bU
	goto i
P:
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cy {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cy + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bQ
	bR = 0
	fI = m.G1
	fJ = Fn6017(m, l3, cv, b+112, bR, b+128, l2, bc, fI+90708, bR)
	a = m.M
	if fJ < bR {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto W
Q:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cx {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cx + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bP
	goto P
ay:
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cw {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cw + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bO
	goto Q
aM:
	fS = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	if fS == 0 {
		goto aA
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if fT == 0 {
		goto aB
	}
	cE = ac + 4
	if cE != 3 {
		ab = ab + 16
		ac = cE
		goto aL
	}
	goto i
a:
	fd = m.G1
	Fn5898(m, fd+90625, D, fd+1745)
	a = m.M
	at = 0
	au = B
	av = C
	a8 = E
	aw = F
	ax = G
	ay = H
	az = I
	goto U
k:
	if U == 0 {
		goto C
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e5 {
		goto C
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e6
	if e6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
C:
	if V == 0 {
		goto D
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e7 {
		goto D
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e8
	if e8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	if X == 0 {
		goto E
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e9 {
		goto E
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fa
	if fa != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
E:
	if Y == 0 {
		B = T
		C = b
		D = W
		E = g
		F = i
		G = f
		H = Z
		I = aa
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fb {
		B = T
		C = b
		D = W
		E = g
		F = i
		G = f
		H = Z
		I = aa
		goto a
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fc
	if fc != 0 {
		B = T
		C = b
		D = W
		E = g
		F = i
		G = f
		H = Z
		I = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	B = T
	C = b
	D = W
	E = g
	F = i
	G = f
	H = Z
	I = aa
	goto a
l:
	e3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e3 {
		T = ak
		U = al
		V = am
		W = an
		X = ap
		Y = aq
		Z = ar
		aa = as
		goto k
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e4
	if e4 != 0 {
		T = ak
		U = al
		V = am
		W = an
		X = ap
		Y = aq
		Z = ar
		aa = as
		goto k
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	T = ak
	U = al
	V = am
	W = an
	X = ap
	Y = aq
	Z = ar
	aa = as
	goto k
m:
	if a2 == 0 {
		T = aY
		U = aZ
		V = a0
		W = a1
		X = a3
		Y = a4
		Z = a5
		aa = a6
		goto k
	}
	ak = aY
	al = aZ
	am = a0
	an = a1
	ao = a2
	ap = a3
	aq = a4
	ar = a5
	as = a6
	goto l
X:
	e1 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < e1 {
		aY = by
		aZ = bz
		a0 = bA
		a1 = bB
		a2 = bC
		a3 = bD
		a4 = bE
		a5 = bF
		a6 = bG
		goto m
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = e2
	if e2 != 0 {
		aY = by
		aZ = bz
		a0 = bA
		a1 = bB
		a2 = bC
		a3 = bD
		a4 = bE
		a5 = bF
		a6 = bG
		goto m
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	aY = by
	aZ = bz
	a0 = bA
	a1 = bB
	a2 = bC
	a3 = bD
	a4 = bE
	a5 = bF
	a6 = bG
	goto m
n:
	e0 = 611
	if aP == 0 {
		aY = aQ
		aZ = aR
		a0 = aS
		a1 = e0
		a2 = aT
		a3 = aU
		a4 = aV
		a5 = aW
		a6 = aX
		goto m
	}
	bx = aP
	by = aQ
	bz = aR
	bA = aS
	bB = e0
	bC = aT
	bD = aU
	bE = aV
	bF = aW
	bG = aX
	goto X
Y:
	cs = 0
	aP = b2
	aQ = cs
	aR = eW
	aS = eX
	aT = eY
	aU = 0
	aV = eZ
	aW = cs
	aX = cs
	goto n
F:
	aP = c
	aQ = l
	aR = 0
	aS = cp
	aT = j
	aU = cq
	aV = cr
	aW = d
	aX = e
	goto n
o:
	eV = 0
	aP = c
	aQ = l
	aR = k
	aS = eV
	aT = j
	aU = bw
	aV = eV
	aW = d
	aX = e
	goto n
Z:
	eR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eR {
		goto aa
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eS
	if eS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	co = 0
	g9 = Fn6026(m)
	a = m.M
	if g9 == co {
		goto aT
	}
	cp = A
	cq = co
	cr = 0
	goto F
c:
	cn = 0
	bx = aI
	by = aJ
	bz = aK
	bA = cn
	bB = aL
	bC = aM
	bD = cn
	bE = cn
	bF = aN
	bG = aO
	goto X
ab:
	aI = aj
	aJ = c
	aK = eK
	aL = eP
	aM = j
	aN = z
	aO = v
	goto c
S:
	eO = m.G1
	Fn5898(m, eO+90625, 607, eO+1745)
	a = m.M
	J = 0
	t = b
	goto j
aH:
	f = m.Env.PyList_New(m, int32(0))
	a = m.M
	if f == 0 {
		fe = 610
		goto aI
	}
	f0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[330])))
	cT = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < cT {
		b2 = b1
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = cT + 1
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[330])))
	b2 = f2
aU:
	f3 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[331])))
	f4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(f4)+72))
	if cV == 0 {
		goto aV
	}
	f5 = m.T0[cV].(func(*base.Module, int32, int32) int32)(m, p, cU)
	a = m.M
	o = f5
aW:
	if o != 0 {
		goto aX
	}
	b3 = 0
	c1 = b3
	c2 = b3
	c3 = b3
aY:
	eW = c1
	eX = c2
	eY = 0
	eZ = c3
	goto Y
aV:
	f6 = m.Env.PyObject_GetAttr(m, p, cU)
	a = m.M
	o = f6
	goto aW
p:
	b5 = 0
	K = b5
	L = b2
	N = bi
	O = b5
	P = b5
	l = K
	c = L
	w = N
	d = O
	e = P
G:
	if aA != 0 {
		goto aZ
	}
	gb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gc = m.G32
	c7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gb != gc {
		goto a0
	}
	if c7 <= w {
		goto q
	}
	gd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(gd+w<<2)))
	c8 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if c8 < 1073741824 {
		b8 = b6
		da = c8
		goto ac
	}
	b9 = b6
ad:
	k = b9
	bs = w + 1
a1:
	d8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gJ = m.G31
	if d8 == gJ {
		goto a2
	}
	gK = m.G32
	if d8 != gK {
		goto a3
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if d9 != 2 {
		aE = d9
		goto ae
	}
	ea = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eb {
		ec = ea
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eb + 1
	gL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ec = gL
a4:
	ch = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ch)))
	if ed <= 1073741823 {
		ej = bt
		ek = ed
		ck = ch
		goto af
	}
	aF = bt
	aG = ch
ag:
	el = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < el {
		v = aF
		z = aG
		goto r
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = em
	if em == 0 {
		es = k
		et = aF
		eu = aG
		goto ah
	}
	v = aF
	z = aG
r:
	if e == 0 {
		goto H
	}
	ev = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ev {
		goto H
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ew
	if ew != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	if d == 0 {
		goto I
	}
	ex = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ex {
		goto I
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ey
	if ey != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	ez = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ez {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ez + 1
a5:
	if l == 0 {
		goto J
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eA {
		goto J
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eB
	if eB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gW = m.G28
	gX = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[332])))
	if eC != gW {
		goto a6
	}
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cm&1 == 0 {
		goto a7
	}
	eD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eD {
		aj = ah
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eD + 1
	aj = ah
ai:
	eI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eI {
		goto aj
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eJ
	if eJ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	eK = 0
	eL = Fn6025(m, v, g)
	a = m.M
	if eK <= eL {
		goto a8
	}
	eP = 612
	goto ab
ak:
	if 1073741823 < b4 {
		bi = bf
		j = bg
		aA = bh
		goto p
	}
	c6 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c6
	if c6 != 0 {
		bi = bf
		j = bg
		aA = bh
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bi = bf
	j = bg
	aA = bh
	goto p
a9:
	f9 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(f9)+112))
	if c4 != 0 {
		goto ba
	}
	c5 = 0
	eW = o
	eX = c5
	eY = be
	eZ = c5
	goto Y
aX:
	cW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	f7 = m.G32
	if cW == f7 {
		goto bb
	}
	f8 = m.G31
	if cW != f8 {
		goto bc
	}
bb:
	cX = *(*int32)(unsafe.Add(a, uint32(o)))
	if cX <= 1073741823 {
		goto bd
	}
	bi = 0
	j = o
	aA = 0
	goto p
bc:
	be = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if be != 0 {
		goto a9
	}
	c0 = 0
	c1 = o
	c2 = c0
	c3 = c0
	goto aY
bd:
	cY = cX + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = cY
	cZ = 0
	b4 = cY
	bf = cZ
	bg = o
	bh = cZ
	goto ak
ba:
	ga = *(*int32)(unsafe.Add(a, uint32(o)))
	b4 = ga
	bf = -1
	bg = be
	bh = c4
	goto ak
be:
	eP = 613
	goto ab
q:
	dd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dd {
		goto al
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = de
	if de != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
al:
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < df {
		goto am
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dg
	if dg != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	cb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 < cb {
		goto bf
	}
	gh = m.Env.PyList_New(m, int32(0))
	a = m.M
	h = gh
K:
	if h != 0 {
		goto bg
	}
	B = l
	C = b
	D = 615
	E = g
	F = i
	G = f
	H = d
	I = e
	goto a
aZ:
	db = m.T0[aA].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if db != 0 {
		k = db
		bs = w
		goto a1
	}
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto q
	}
	ge = m.G23
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = Fn5933(m, dc, gf)
	a = m.M
	if gg != 0 {
		goto bh
	}
	ca = 0
	cp = ca
	cq = ca
	cr = ca
	goto F
ac:
	*(*int32)(unsafe.Add(a, uint32(b8))) = da + 1
	b9 = b8
	goto ad
a0:
	if c7 <= w {
		goto q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(j+16+w<<2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < c9 {
		b9 = b7
		goto ad
	}
	b8 = b7
	da = c9
	goto ac
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
bf:
	dh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bj = cb + -1
	aB = m.Env.PyList_New(m, bj)
	a = m.M
	if aB == 0 {
		B = l
		C = b
		D = 615
		E = g
		F = i
		G = f
		H = d
		I = e
		goto a
	}
	di = dh + 4
	dj = bj << 2
	if dj == 0 {
		goto bi
	}
	gi = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	base.MemoryCopy(m, gi, di, dj)
bi:
	if cb == 2 {
		dp = 0
		goto bj
	}
	bk = dh + 8
	dk = 0
bk:
	dl = *(*int32)(unsafe.Add(a, uint32(bk+-4)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < dm {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm + 1
bl:
	dn = *(*int32)(unsafe.Add(a, uint32(bk)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < do {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = do + 1
bm:
	cc = dk + 2
	if bj&-2 != cc {
		bk = bk + 8
		dk = cc
		goto bk
	}
	if bj&1 == 0 {
		h = aB
		goto K
	}
	dp = cc
bj:
	dq = *(*int32)(unsafe.Add(a, uint32(di+dp<<2)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < dr {
		h = aB
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = dr + 1
	h = aB
	goto K
bg:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if aC < 1073741824 {
		goto bn
	}
	gj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	af = gj
	bl = h + 8
L:
	if af < 1 {
		q = l
		goto an
	}
	ag = l
	bm = af
	cf = af<<2 + -4
bo:
	gk = *(*int32)(unsafe.Add(a, uint32(bl)))
	if bm <= gk {
		goto bp
	}
	q = ag
an:
	dA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dA {
		goto ao
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dB
	if dB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	gs = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gs == 0 {
		goto bq
	}
	gt = *(*int32)(unsafe.Add(a, uint32(f)+12))
	x = *(*int32)(unsafe.Add(a, uint32(gt)))
	dC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dC {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dC + 1
br:
	if q == 0 {
		goto M
	}
	dD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dD {
		goto M
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dE
	if dE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if y != 0 {
		goto bs
	}
	B = x
	C = b
	D = 620
	E = g
	F = i
	G = f
	H = d
	I = e
	goto a
bn:
	*(*int32)(unsafe.Add(a, uint32(h))) = aC + 1
	cd = h + 8
	ce = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if aC == 1073741823 {
		af = ce
		bl = cd
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		af = ce
		bl = cd
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	af = ce
	bl = cd
	goto L
bt:
	q = Q
	goto an
bp:
	gl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(gl+cf)))
	ds = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ds {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ds + 1
bu:
	if ag == 0 {
		goto N
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dt {
		goto N
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = du
	if du != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
N:
	gm = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[331])))
	gn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if dw == 0 {
		goto bv
	}
	gp = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, p, dv)
	a = m.M
	R = gp
bw:
	if R != 0 {
		goto bx
	}
	bn = 0
	ak = Q
	al = bn
	am = bn
	an = 616
	ao = h
	ap = bn
	aq = bn
	ar = d
	as = e
	goto l
bv:
	gq = m.Env.PyObject_GetAttr(m, p, dv)
	a = m.M
	R = gq
	goto bw
bx:
	dx = 0
	gr = m.Env.PyObject_DelItem(m, R, Q)
	a = m.M
	if !(dx <= gr) {
		aI = R
		aJ = Q
		aK = dx
		aL = 616
		aM = h
		aN = d
		aO = e
		goto c
	}
	dy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dy {
		goto ap
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dz
	if dz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	if 1 < uint32(bm) {
		ag = Q
		bm = bm + -1
		cf = cf + -4
		goto bo
	}
	goto bt
aq:
	aI = r
	aJ = q
	aK = d7
	aL = 622
	aM = n
	aN = d
	aO = e
	goto c
d:
	d3 = m.G5
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < d4 {
		d6 = d3
		goto by
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = d4 + 1
	d6 = d5
by:
	at = d6
	au = aD
	av = b
	a8 = g
	aw = i
	ax = f
	ay = d
	az = e
	goto U
ar:
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
	aD = d1
	goto d
bq:
	gz = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[331])))
	gA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if dP == 0 {
		goto bz
	}
	gB = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, p, dO)
	a = m.M
	n = gB
bA:
	if n != 0 {
		goto bB
	}
	B = q
	C = b
	D = 622
	E = g
	F = i
	G = f
	H = d
	I = e
	goto a
bs:
	dF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dF {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dF + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = g
	dG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dG {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dG + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = i
	gu = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[331])))
	gv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if dI == 0 {
		goto bE
	}
	gw = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, p, dH)
	a = m.M
	S = gw
bF:
	if S != 0 {
		goto bG
	}
	bo = 0
	ak = x
	al = bo
	am = bo
	an = 620
	ao = y
	ap = bo
	aq = bo
	ar = d
	as = e
	goto l
bE:
	gx = m.Env.PyObject_GetAttr(m, p, dH)
	a = m.M
	S = gx
	goto bF
bG:
	dJ = 0
	gy = m.Env.PyObject_SetItem(m, S, x, y)
	a = m.M
	if !(dJ <= gy) {
		aI = S
		aJ = x
		aK = dJ
		aL = 620
		aM = y
		aN = d
		aO = e
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dK {
		goto as
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dL
	if dL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
as:
	dM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dM {
		aD = x
		goto d
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dN
	if dN == 0 {
		d1 = x
		d2 = y
		goto ar
	}
	aD = x
	goto d
bz:
	gC = m.Env.PyObject_GetAttr(m, p, dO)
	a = m.M
	n = gC
	goto bA
bB:
	r = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if r == 0 {
		bp = 0
		ak = q
		al = bp
		am = bp
		an = 622
		ao = n
		ap = bp
		aq = bp
		ar = d
		as = e
		goto l
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dQ {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = g
	dR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dR {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dR + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = i
	gD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gE = m.G32
	if gD != gE {
		goto bJ
	}
	dS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dS <= bq {
		goto at
	}
	if bq <= dS>>1 {
		goto at
	}
	dT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dT {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dT + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bq + 1
	gF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(gF+bq<<2))) = r
s:
	dX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dX {
		goto au
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dY
	if dY != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	dZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if dZ <= 1073741823 {
		goto bL
	}
	aD = q
	goto d
bJ:
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	cg = 0
	br = m.Env.PyObject_VectorcallMethod(m, gI, b+112, int32(-2147483646), cg)
	a = m.M
	if br == cg {
		d7 = cg
		goto aq
	}
	dV = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dV {
		goto s
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = dW
	if dW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	goto s
at:
	dU = 0
	gG = m.Env.PyList_Append(m, n, r)
	a = m.M
	if dU <= gG {
		goto s
	}
	d7 = dU
	goto aq
bL:
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d0
	if d0 != 0 {
		aD = q
		goto d
	}
	d1 = q
	d2 = r
	goto ar
ah:
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
	v = et
	z = eu
	goto r
a3:
	s = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if s != 0 {
		goto bM
	}
	bw = 0
	goto o
af:
	*(*int32)(unsafe.Add(a, uint32(ck))) = ek + 1
	aF = ej
	aG = ck
	goto ag
bN:
	bu = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eh = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eh {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = eh + 1
bO:
	cj = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ei = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741824 <= ei {
		aF = bu
		aG = cj
		goto ag
	}
	ej = bu
	ek = ei
	ck = cj
	goto af
ae:
	if aE < 3 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gM = m.G1
	gN = m.G22
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_Format(m, gO, gM+104371, b)
	a = m.M
	bw = 0
	goto o
a2:
	ee = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ee == 2 {
		goto bN
	}
	aE = ee
	goto ae
bP:
	ci = 0
	if aE < ci {
		bw = ci
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	ef = m.G1
	if aE == 1 {
		goto bQ
	}
	eg = 21920
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ef + eg
	gQ = m.G22
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_Format(m, gR, ef+45284, b+16)
	a = m.M
	bw = ci
	goto o
bQ:
	eg = 104833
	goto bR
bM:
	en = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < en {
		goto av
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eo
	if eo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	gT = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(gT)+112))
	A = m.T0[cl].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if A == 0 {
		eQ = 0
		goto Z
	}
	aH = m.T0[cl].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aH == 0 {
		eQ = 1
		goto Z
	}
	ep = 0
	gU = m.T0[cl].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	gV = Fn6023(m, gU, 2)
	a = m.M
	if gV < ep {
		aP = c
		aQ = l
		aR = ep
		aS = A
		aT = j
		aU = aH
		aV = s
		aW = d
		aX = e
		goto n
	}
	eq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eq {
		v = A
		z = aH
		goto r
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = er
	if er != 0 {
		v = A
		z = aH
		goto r
	}
	es = s
	et = A
	eu = aH
	goto ah
e:
	if ai != 0 {
		aj = ai
		goto ai
	}
	aI = c
	aJ = c
	aK = 0
	aL = 611
	aM = j
	aN = z
	aO = v
	goto c
bS:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if eE != 0 {
		goto bT
	}
	eH = eG
bU:
	g6 = m.Env.PyLong_FromLong(m, eH+1)
	a = m.M
	ai = g6
	goto e
a6:
	g3 = m.G29
	if eC != g3 {
		goto bV
	}
	hk = *(*float64)(unsafe.Add(a, uint32(c)+8))
	g4 = m.Env.PyFloat_FromDouble(m, base.F64_add(hk, float64(1)))
	a = m.M
	ai = g4
	goto e
a7:
	eE = cm & 2
	eF = int32(uint32(cm) >> 3)
	if eF == 1 {
		goto bS
	}
	if eF != 2 {
		goto bW
	}
	hi = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	hj = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	fF = hi<<30 | hj
	if eE != 0 {
		goto bX
	}
	fG = fF
bY:
	gY = m.Env.PyLong_FromLongLong(m, fG+1)
	a = m.M
	ai = gY
	goto e
bW:
	gZ = m.G28
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)+48))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	ai = g2
	goto e
bX:
	fG = 0 - fF
	goto bY
bV:
	g5 = m.Env.PyNumber_Add(m, c, ah)
	a = m.M
	ai = g5
	goto e
bT:
	eH = 0 - eG
	goto bU
a8:
	if eL == 0 {
		K = c
		L = aj
		N = bs
		O = z
		P = v
		l = K
		c = L
		w = N
		d = O
		e = P
		goto G
	}
	eM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eM <= bv {
		goto aw
	}
	if bv <= eM>>1 {
		goto aw
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eN {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eN + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bv + 1
	g7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(g7+bv<<2))) = c
	K = c
	L = aj
	N = bs
	O = z
	P = v
	l = K
	c = L
	w = N
	d = O
	e = P
	goto G
aw:
	g8 = m.Env.PyList_Append(m, f, c)
	a = m.M
	if g8 != -1 {
		K = c
		L = aj
		N = bs
		O = z
		P = v
		l = K
		c = L
		w = N
		d = O
		e = P
		goto G
	}
	goto be
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eQ
	eT = m.G1
	if A != 0 {
		goto b0
	}
	eU = 21920
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eT + eU
	ha = m.G22
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_Format(m, hb, eT+45284, b+32)
	a = m.M
	cp = A
	cq = co
	cr = 0
	goto F
b0:
	eU = 104833
	goto b1
}
func Fn6719(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, ec, b, c, ed, ee, be, ef, eg, eh, ei, ej, F, bf, ek, el int32
	var em, bg, bh, en, eo, s, bi, bj, bk, ep, eq, er, es, bl, bm, bn int32
	var bo, bp, aq, bq, et, eu, ev, br, ew, aO, ex, ai, bs, bt, ey, ez int32
	var eA, aP, aQ, aR, bu, aS, aT, aU, aV, bv, eB, eC, bw, eD, aW, aX int32
	var aY, bx, by, bz, G, eE, bA, eF, bB, eG, eH, t, ar, bC, bD, eI int32
	var eJ, as, aZ, bE, bF, bG, bH, aj, S, bI, bJ, bK, H, bL, bM, bN int32
	var bO, bP, eK, bQ, bR, I, eL, bS, bT, bU, A, eM, bV, bW, J, bX int32
	var bY, bZ, at, eN, K, b0, eO, au, a0, b1, b2, b3, b4, ak, T, b5 int32
	var b6, b7, U, b8, b9, ca, cb, cc, cd, ce, cf, eP, eQ, a1, al, i int32
	var cg, ch, eR, a2, L, eS, ci, a3, cj, a4, ck, eT, j, k, l, o int32
	var a5, cl, eU, eV, eW, cm, eX, eY, eZ, am, e0, e1, e2, e3, a6, an int32
	var B, cn, e4, e5, av, co, e6, e7, e8, e9, cp, fa, cq, fb, fc, N int32
	var fd, fe, ff, ao, cr, cs, ct, cu, cv, cw, fg, fh, u, cx, fi, fj int32
	var fk, cy, fl, V, aw, cz, cA, cB, cC, ax, cD, cE, fm, a7, W, X int32
	var Y, Z, cF, cG, cH, cI, cJ, cK, cL, a8, cM, fn, fo, O, a9, cN int32
	var cO, fp, fq, aa, ab, cP, cQ, f, g, e, h, q, ay, cR, cS, cT int32
	var fr, fs, ft, ac, fu, cU, fv, fw, fx, cV, fy, fz, fA, fB, P, cW int32
	var cX, cY, cZ, c0, c1, c2, fC, c3, fD, fE, c4, fF, v, C, ap, ad int32
	var D, fG, fH, fI, fJ, fK, ba, c5, c6, fL, fM, fN, fO, bb, x, ae int32
	var y, c7, az, c8, c9, da, db, aA, dc, dd, aB, de, df, dg, aC, dh int32
	var di, dj, aD, dk, dl, dm, aE, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var n, fP, dw, fQ, dx, fR, fS, fT, dy, fU, fV, fW, fX, Q, dz, dA int32
	var dB, dC, dD, dE, dF, fY, aF, dG, dH, bc, bd, dI, fZ, f0, E, dJ int32
	var f1, f2, f3, dK, dL, f4, f5, w, dM, dN, f6, f7, f8, f9, dO, dP int32
	var dQ, dR, dS, aG, dT, dU, ga, gb, gc, aH, dV, dW, aI, dX, gd, ge int32
	var gf, aJ, dY, gg, dZ, d0, d1, d, aK, d2, d3, R, z, af, aL, d4 int32
	var d5, aM, d6, d7, gh, d8, p, r, ag, gi, d9, ea int32
	var eb, aN int64
	_, _, _, _, _ = em, e8, fk, f3, gf
	ah = 0
	ec = m.G0
	b = ec - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ed {
	case 0:
		goto an
	case 1:
		goto ao
	case 2:
		goto ap
	case 3:
		goto aq
	case 4:
		goto ar
	default:
		d9 = b
		ea = ah
	}
as:
	m.G0 = d9 + 96
	return ea
g:
	gi = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	d9 = ag
	ea = gi
	goto as
b:
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = -1
	Fn6535(m, p)
	a = m.M
	ag = r
	goto g
e:
	aL = *(*int32)(unsafe.Add(a, uint32(z)+84))
	if aL == 0 {
		goto k
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < d4 {
		goto k
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = d5
	if d5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
k:
	aM = *(*int32)(unsafe.Add(a, uint32(z)+80))
	if aM == 0 {
		goto l
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d6 {
		goto l
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d7
	if d7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
l:
	gh = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gh == 0 {
		p = R
		r = z
		goto b
	}
	Fn6705(m, 0)
	a = m.M
	d8 = m.G1
	Fn6522(m, d8+10631, af, d8+2465)
	a = m.M
	p = R
	r = z
	goto b
a:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aK == 0 {
		R = l0
		z = b
		af = d
		goto e
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d2 {
		R = l0
		z = b
		af = d
		goto e
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d3
	if d3 != 0 {
		R = l0
		z = b
		af = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	R = l0
	z = b
	af = d
	goto e
h:
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+8))
	E = *(*int32)(unsafe.Add(a, uint32(f0)+36))
	if E != 0 {
		goto at
	}
	dJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dJ + 7345
	f1 = m.G13
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, dJ+57119, b+16)
	a = m.M
	d = 127
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if 1073741823 < bd {
		goto h
	}
	dI = bd + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dI
	if dI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto h
d:
	if n == 0 {
		goto h
	}
	fP = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[334])))
	fQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(fQ)+64))
	if dx != 0 {
		goto au
	}
	fR = m.Env.PyObject_Call(m, n, dw, int32(0))
	a = m.M
	Q = fR
F:
	dz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dz {
		goto G
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dA
	if dA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	dB = 117
	if Q == 0 {
		d = dB
		goto a
	}
	dC = Fn6702(m, l0, Q, b+92)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dD {
		goto H
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dE
	if dE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	if dC == 1 {
		goto av
	}
	if dC != 0 {
		d = dB
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fY = *(*int32)(unsafe.Add(a, uint32(dF)))
	bc = dF
	bd = fY
	goto E
I:
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	n = du
	goto d
aw:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aB == 0 {
		goto m
	}
	de = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < de {
		goto m
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = df
	if df != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
m:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dg
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC == dg {
		goto n
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dh {
		goto n
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = di
	if di != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
n:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dj
	aD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aD == dj {
		goto o
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dk {
		goto o
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dl
	if dl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
o:
	dm = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = ap
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dn
	if aE == dn {
		goto p
	}
	do = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < do {
		goto p
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dp
	if dp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
p:
	if C == 0 {
		goto q
	}
	dq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dq {
		goto q
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dr
	if dr != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	if D == 0 {
		n = ad
		goto d
	}
	ds = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ds {
		n = ad
		goto d
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dt
	if dt != 0 {
		n = ad
		goto d
	}
	du = ad
	dv = D
	goto I
f:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	az = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ae
	if az == 0 {
		goto r
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c8 {
		goto r
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c9
	if c9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
r:
	if x == 0 {
		goto s
	}
	da = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < da {
		goto s
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = db
	if db != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	aA = 117
	if y == 0 {
		d = aA
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dc {
		d = aA
		goto a
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dd
	if dd != 0 {
		d = aA
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = aA
	goto a
t:
	fG = m.G9
	if v == fG {
		goto J
	}
	fH = m.G10
	if v == fH {
		goto J
	}
	fI = m.G5
	if v != fI {
		goto ax
	}
J:
	fJ = m.G9
	ba = base.B2i32(v == fJ)
ay:
	c5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c5 {
		goto K
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c6
	if c6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	if ba < 0 {
		x = C
		ae = ap
		y = D
		goto f
	}
	if ba != 0 {
		goto aw
	}
	fL = m.Env.PyThreadState_Get(m)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn6553(m, fL, fM, fN, fO)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	x = C
	ae = ap
	y = D
	goto f
c:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ay == 0 {
		goto u
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cR {
		goto u
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cS
	if cS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
u:
	cT = m.G1
	Fn6522(m, cT+10567, q, cT+2465)
	a = m.M
	Fn6703(m, l1, b+80, b+88, b+84)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ft
	ac = m.Env.PyTuple_FromArray(m, b+68, int32(3))
	a = m.M
	if ac == 0 {
		x = f
		ae = g
		y = h
		goto f
	}
	fu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(fu)+64))
	if cU != 0 {
		goto az
	}
	fv = m.Env.PyObject_Call(m, e, ac, int32(0))
	a = m.M
	P = fv
L:
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cW {
		goto M
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cX
	if cX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	cY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cY {
		goto N
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cZ
	if cZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
N:
	if P == 0 {
		x = f
		ae = g
		y = h
		goto f
	}
	c0 = Fn6702(m, l0, P, b+92)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c1 {
		goto O
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c2
	if c2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
O:
	if c0 == 1 {
		goto aA
	}
	if c0 != 0 {
		x = f
		ae = g
		y = h
		goto f
	}
	fC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c3
	v = fC
	C = f
	ap = g
	ad = c3
	D = h
	goto t
j:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cP {
		f = j
		g = k
		e = i
		h = l
		q = ab
		goto c
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cQ
	if cQ != 0 {
		f = j
		g = k
		e = i
		h = l
		q = ab
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	f = j
	g = k
	e = i
	h = l
	q = ab
	goto c
P:
	aa = B
	ab = 124
	goto j
aB:
	fp = m.G4
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	m.Env.PyErr_SetObject(m, fq, bR)
	a = m.M
	d = ar
	goto a
i:
	a9 = 117
	cN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cN {
		d = a9
		goto a
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cO
	if cO != 0 {
		d = a9
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	d = a9
	goto a
aC:
	fn = m.G4
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	m.Env.PyErr_SetObject(m, fo, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	O = A
	goto i
aD:
	a8 = 125
	if 1073741823 < aw {
		f = j
		g = k
		e = i
		h = l
		q = a8
		goto c
	}
	cM = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cM
	if cM != 0 {
		f = j
		g = k
		e = i
		h = l
		q = a8
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = j
	g = k
	e = i
	h = l
	q = a8
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a7
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cF
	if W == cF {
		goto w
	}
	cG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cG {
		goto w
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cH
	if cH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
w:
	if X == 0 {
		goto x
	}
	cI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cI {
		goto x
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ
	if cJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	if Z == 0 {
		n = Y
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cK {
		n = Y
		goto d
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cL
	if cL == 0 {
		du = Y
		dv = Z
		goto I
	}
	n = Y
	goto d
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cg {
		goto Q
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ch
	if ch != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	a2 = eR
aE:
	L = *(*int32)(unsafe.Add(a, uint32(a2)))
	if L == 0 {
		goto aF
	}
	eS = m.G5
	if L != eS {
		goto aG
	}
aF:
	ci = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if ci != 0 {
		a2 = ci
		goto aE
	}
	a3 = 0
	j = a3
	k = a3
	l = a3
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a1
	o = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	if o != 0 {
		goto aI
	}
	f = j
	g = k
	e = i
	h = l
	q = 119
	goto c
R:
	eE = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[335])))
	eF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if bB == 0 {
		goto aJ
	}
	eG = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, G, bA)
	a = m.M
	t = eG
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	ar = 117
	if t == 0 {
		d = ar
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bC {
		goto S
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bD
	if bD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	eI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	eJ = m.G21
	if eI == eJ {
		goto aL
	}
	aj = t
	S = 0
	bI = b + 72
	bJ = -2147483648
aM:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	H = Fn6515(m, aj, bI, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	if S == bK {
		goto z
	}
	bL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bL {
		goto z
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bM
	if bM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
z:
	bN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bN {
		goto T
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bO
	if bO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
T:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bP
	if H == bP {
		d = ar
		goto a
	}
	eK = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[336])))
	I = m.Env.X_PyType_Lookup(m, bQ, bR)
	a = m.M
	if I == 0 {
		goto aB
	}
	eL = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(eL)+136))
	if bS != 0 {
		goto aN
	}
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bT {
		A = I
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bT + 1
	A = I
U:
	eM = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[337])))
	J = m.Env.X_PyType_Lookup(m, bV, bW)
	a = m.M
	if J == 0 {
		goto aC
	}
	bX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+136))
	if bY != 0 {
		goto aO
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bZ {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bZ + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = J
	b0 = bX
aQ:
	eO = m.G21
	if b0 == eO {
		goto aR
	}
	ak = K
	T = 0
	b5 = -2147483648
	b6 = b + 72
aS:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	U = Fn6515(m, ak, b6, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	if T == b7 {
		goto A
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b8 {
		goto A
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b9
	if b9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	ca = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ca {
		goto V
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cb
	if cb != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
V:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cc
	if U == cc {
		O = A
		goto i
	}
	cd = Fn6702(m, l0, U, b+92)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ce {
		goto W
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cf
	if cf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if cd == 1 {
		goto aT
	}
	if cd != 0 {
		O = A
		goto i
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a1 = eP
	al = eQ
	i = A
	goto y
ar:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	if l2 != 0 {
		goto aU
	}
	d = 117
	goto a
aq:
	eB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aN = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aN
	bw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aN
	aW = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aN
	aY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eD
	if l2 == 0 {
		x = aX
		ae = aW
		y = aY
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bx {
		v = l2
		C = aX
		ap = aW
		ad = bw
		D = aY
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bx + 1
	v = l2
	C = aX
	ap = aW
	ad = bw
	D = aY
	goto t
ap:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eb = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eb
	aU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = eb
	if l2 != 0 {
		goto aV
	}
	f = aS
	g = aV
	e = aT
	h = aU
	q = 125
	goto c
ao:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	if l2 == 0 {
		O = aQ
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bu {
		a1 = l2
		al = aR
		i = aQ
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bu + 1
	a1 = l2
	al = aR
	i = aQ
	goto y
an:
	ee = m.G5
	if l2 == ee {
		goto aW
	}
	be = 113
	if l2 == 0 {
		d = be
		goto a
	}
	ef = m.G1
	eg = m.G12
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	m.Env.PyErr_SetString(m, eh, ef+57674)
	a = m.M
	d = be
	goto a
aW:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	F = *(*int32)(unsafe.Add(a, uint32(ej)+36))
	if F == 0 {
		bf = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bf + 7345
		ek = m.G13
		el = *(*int32)(unsafe.Add(a, uint32(ek)))
		em = m.Env.PyErr_Format(m, el, bf+57119, b)
		a = m.M
		d = 114
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bg + 1
aX:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bh
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	s = m.Env.PyObject_VectorcallMethod(m, eo, b+68, int32(-2147483647), bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto X
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	bk = 114
	if s == 0 {
		d = bk
		goto a
	}
	ep = m.G9
	if s == ep {
		goto Y
	}
	eq = m.G10
	if s == eq {
		goto Y
	}
	er = m.G5
	if s != er {
		goto aY
	}
Y:
	es = m.G9
	bm = base.B2i32(s == es)
aZ:
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto Z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bp
	if bm == bp {
		goto a0
	}
	aq = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	if aq != 0 {
		goto a1
	}
	R = l0
	z = b
	af = 115
	goto e
aY:
	bl = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if bl < 0 {
		d = bk
		goto a
	}
	bm = bl
	goto aZ
a0:
	br = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[339])))
	aO = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[340])))
	ex = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, ew, aO, ex)
	a = m.M
	if ai == 0 {
		goto a2
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bs {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bs + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	G = ai
	goto R
a1:
	bq = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[341])))
	eu = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[342])))
	ev = m.Env.PyDict_SetItem(m, aq, et, eu)
	a = m.M
	if !(0 <= ev) {
		d = 115
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	p = l0
	r = b
	goto b
a2:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aa
	}
	ey = m.G16
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, bt, ez)
	a = m.M
	if eA != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	d = 117
	goto a
aa:
	aP = Fn6525(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	if aP != 0 {
		G = aP
		goto R
	}
	d = 117
	goto a
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
aV:
	bv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < bv {
		a7 = l2
		W = aS
		X = aV
		Y = aT
		Z = aU
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = bv + 1
	a7 = l2
	W = aS
	X = aV
	Y = aT
	Z = aU
	goto v
aU:
	by = *(*int32)(unsafe.Add(a, uint32(l2)))
	if !(by < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
		goto h
	}
	bz = by + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = bz
	bc = l2
	bd = bz
	goto E
aJ:
	eH = m.Env.PyObject_GetAttr(m, G, bA)
	a = m.M
	t = eH
	goto aK
aL:
	as = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bE {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bE + 1
a5:
	bF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bF {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bF + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bG {
		goto ab
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bH
	if bH != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	aj = as
	S = aZ
	bI = b + 68
	bJ = 1
	goto aM
aN:
	bU = m.T0[bS].(func(*base.Module, int32, int32, int32) int32)(m, I, H, bQ)
	a = m.M
	if bU == 0 {
		d = ar
		goto a
	}
	A = bU
	goto U
aO:
	at = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, J, H, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	if at == 0 {
		O = A
		goto i
	}
	eN = *(*int32)(unsafe.Add(a, uint32(at)+4))
	K = at
	b0 = eN
	goto aQ
aR:
	au = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < b1 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = b1 + 1
a7:
	b2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b2 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = b2 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	b3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b3 {
		goto ac
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b4
	if b4 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	ak = au
	T = a0
	b5 = 1
	b6 = b + 68
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	Fn6546(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ag = b
	goto g
aG:
	cj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cj {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cj + 1
a9:
	a4 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ck {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ck + 1
ba:
	eT = m.Env.PyException_GetTraceback(m, L)
	a = m.M
	j = a4
	k = L
	l = eT
	goto aH
aI:
	a5 = 119
	cl = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[343])))
	eV = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[344])))
	eW = m.Env.PyDict_SetItem(m, o, eU, eV)
	a = m.M
	if eW < 0 {
		aa = o
		ab = a5
		goto j
	}
	cm = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[345])))
	eY = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[346])))
	eZ = m.Env.PyDict_SetItem(m, o, eX, eY)
	a = m.M
	if eZ < 0 {
		aa = o
		ab = a5
		goto j
	}
	am = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[347])))
	e1 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[348])))
	e2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[339])))
	e3 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[349])))
	a6 = Fn6519(m, am+776680, 8, e0, c, e1, e2, e3)
	a = m.M
	if a6 == 0 {
		aa = o
		ab = a5
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+76)) = o
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = an + 1
	if an == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a6
	B = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	cn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cn {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cn + 1
bb:
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	av = *(*int32)(unsafe.Add(a, uint32(e5)+36))
	if av == 0 {
		co = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = co + 7345
		e6 = m.G13
		e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
		e8 = m.Env.PyErr_Format(m, e7, co+57119, b+48)
		a = m.M
		goto P
	}
	e9 = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[350])))
	fa = *(*int32)(unsafe.Add(a, uint32(av)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if cq == 0 {
		goto bc
	}
	fb = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, av, cp)
	a = m.M
	N = fb
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	if N == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	fd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fd
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	ao = m.Env.PyObject_VectorcallMethod(m, ff, b+68, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	cr = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cr {
		goto ad
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cs
	if cs != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		goto ae
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	if cu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if ao != 0 {
		goto be
	}
	f = j
	g = k
	e = i
	h = l
	q = 124
	goto c
bc:
	fc = m.Env.PyObject_GetAttr(m, av, cp)
	a = m.M
	N = fc
	goto bd
be:
	cv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cv {
		goto af
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cw
	if cw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	fg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	u = *(*int32)(unsafe.Add(a, uint32(fh)+60))
	if u == 0 {
		cx = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = cx + 49184
		fi = m.G13
		fj = *(*int32)(unsafe.Add(a, uint32(fi)))
		fk = m.Env.PyErr_Format(m, fj, cx+57119, b+64)
		a = m.M
		f = j
		g = k
		e = i
		h = l
		q = 125
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	cy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cy {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cy + 1
bf:
	fl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	V = Fn6720(m, fl, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if V == 0 {
		goto aD
	}
	if 1073741823 < aw {
		goto ag
	}
	cz = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cz
	if cz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cA = Fn6702(m, l0, V, b+92)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cB {
		goto ah
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cC
	if cC != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if cA == 1 {
		goto bg
	}
	if cA != 0 {
		f = j
		g = k
		e = i
		h = l
		q = 125
		goto c
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	a7 = fm
	W = j
	X = k
	Y = i
	Z = l
	goto v
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ax == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cD {
		goto C
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cE
	if cE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ag = b
	goto g
az:
	fw = m.G1
	fx = m.Env.Py_EnterRecursiveCall(m, fw+11065)
	a = m.M
	if fx != 0 {
		goto ai
	}
	cV = m.T0[cU].(func(*base.Module, int32, int32, int32) int32)(m, e, ac, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cV != 0 {
		P = cV
		goto L
	}
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy != 0 {
		goto ai
	}
	fz = m.G1
	fA = m.G19
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	m.Env.PyErr_SetString(m, fB, fz+43629)
	a = m.M
ai:
	P = 0
	goto L
aA:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fE
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c4
	fF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = fF
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ag = b
	goto g
ax:
	fK = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	ba = fK
	goto ay
au:
	fS = m.G1
	fT = m.Env.Py_EnterRecursiveCall(m, fS+11065)
	a = m.M
	if fT != 0 {
		goto aj
	}
	dy = m.T0[dx].(func(*base.Module, int32, int32, int32) int32)(m, n, dw, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dy != 0 {
		Q = dy
		goto F
	}
	fU = m.Env.PyErr_Occurred(m)
	a = m.M
	if fU != 0 {
		goto aj
	}
	fV = m.G1
	fW = m.G19
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	m.Env.PyErr_SetString(m, fX, fV+43629)
	a = m.M
aj:
	Q = 0
	goto F
av:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aF == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dG {
		goto D
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dH
	if dH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	ag = b
	goto g
at:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	dK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dK {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dK + 1
bh:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dL
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	w = m.Env.PyObject_VectorcallMethod(m, f5, b+68, int32(-2147483647), dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	dM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dM {
		goto ak
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dN
	if dN != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if w == 0 {
		R = l0
		z = b
		af = 127
		goto e
	}
	f6 = m.G9
	if w == f6 {
		goto al
	}
	f7 = m.G10
	if w == f7 {
		goto al
	}
	f8 = m.G5
	if w != f8 {
		goto bi
	}
al:
	f9 = m.G9
	dP = base.B2i32(w == f9)
bj:
	dQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dQ {
		goto am
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dR
	if dR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dS
	if dP == dS {
		goto bk
	}
	aG = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	dT = 128
	if aG == 0 {
		d = dT
		goto a
	}
	dU = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[341])))
	gb = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[342])))
	gc = m.Env.PyDict_SetItem(m, aG, ga, gb)
	a = m.M
	if gc < 0 {
		d = dT
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aG
	if aH == 0 {
		p = l0
		r = b
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dV {
		p = l0
		r = b
		goto b
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dW
	if dW != 0 {
		p = l0
		r = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	p = l0
	r = b
	goto b
bi:
	dO = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if 0 <= dO {
		dP = dO
		goto bj
	}
	d = 127
	goto a
bk:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aI == 0 {
		dX = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = dX + 62189
		gd = m.G38
		ge = *(*int32)(unsafe.Add(a, uint32(gd)))
		gf = m.Env.PyErr_Format(m, ge, dX+7505, b+32)
		a = m.M
		d = 130
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dY = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dY {
		dZ = aI
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dY + 1
	gg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dZ = gg
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dZ
	if aJ == 0 {
		p = l0
		r = b
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d0 {
		p = l0
		r = b
		goto b
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d1
	if d1 != 0 {
		p = l0
		r = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	p = l0
	r = b
	goto b
}
func Fn7193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, em, b, aR, al, by, aS, bz, aT, bA, aU, bB, aV, bC, aW, bD int32
	var en, eo, aX, bE, aY, bF, aZ, bG, a0, bH, a1, bI, am, ep, eq, er int32
	var es, et, bJ, a2, bK, a3, eu, bL, bM, a4, D, E, ev, ew, ex, ey int32
	var bN, c, e, ez, d, f, bO, bP, eA, a5, eB, T, bQ, bR, eC, eD int32
	var eE, bS, p, eF, bT, eG, bU, eH, eI, q, U, bV, bW, eJ, eK, a6 int32
	var a7, bX, bY, bZ, b0, b1, V, F, b2, w, b3, b4, b5, b6, an, eL int32
	var b7, eM, b8, eN, eO, h, b9, ca, eP, cb, eQ, cc, eR, eS, a8, cd int32
	var eT, eU, eV, eW, a9, ce, G, cf, cg, ch, eX, eY, eZ, ci, cj, ck int32
	var e0, ao, e1, e2, e3, cl, e4, cm, cn, e5, e6, e7, e8, co, cp, e9 int32
	var cq, cr, fa, cs, fb, ct, fc, cu, fd, fe, ff, fg, fh, fi, fj, fk int32
	var fl, fm, ba, fn, cv, cw, fo, cx, cy, fp, fq, fr, cz, fs, cA, cB int32
	var ft, fu, cC, fv, fw, fx, cD, cE, fy, cF, fz, cG, fA, cH, fB, fC int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, j, bb, H, cI, I, cJ, cK, cL int32
	var fL, fM, fN, cM, cN, W, fO, cO, fP, fQ, bc, fR, cP, r, fS, fT int32
	var fU, fV, fW, ap, cQ, cR, fX, cS, fY, aq, bd, cT, cU, cV, cW, X int32
	var cX, be, bf, bg, fZ, f0, bh, cY, f1, bi, f2, cZ, s, f3, f4, f5 int32
	var f6, f7, ar, c0, c1, f8, f9, ga, gb, gc, c2, gd, ge, gf, gg, gh int32
	var c3, gi, gj, gk, gl, t, gm, gn, gp, gq, gr, as, c4, c5, bj, bk int32
	var x, gs, gt, c6, bl, c7, gu, bm, gv, Y, c8, c9, gw, gx, gy, da int32
	var u, gz, db, gA, dc, gB, gC, i, bn, dd, de, y, gD, df, gE, dg int32
	var gF, gG, dh, gH, gI, gJ, gK, di, at, dj, dk, dl, dm, dn, gL, bo int32
	var gM, Z, do, dp, gN, gO, gP, dq, aa, dr, v, gQ, ds, gR, dt, gS int32
	var gT, k, du, dv, dw, dx, dy, A, dz, dA, dB, dC, gU, dD, gV, dE int32
	var gW, gX, dF, gY, gZ, g0, g1, dG, au, dH, dI, dJ, dK, bp, av, aw int32
	var bq, br, bs, dL, dM, bt, J, K, L, N, O, P, Q, R, B, S int32
	var dN, dO, ax, ay, az, aA, aB, dP, dQ, ab, ac, C, ad, dR, dS, aC int32
	var aD, aE, dT, dU, ae, af, aF, dV, bu, l, n, o, dW, dX, g, z int32
	var aG, dY, dZ, aH, d0, d1, aI, d2, d3, aJ, d4, d5, aK, d6, d7, ag int32
	var aL, g2, g3, g4, aM, d8, d9, aN, ea, eb, aO, ec, ed, aP, ee, ef int32
	var aQ, eg, eh, ei, ah, ai int32
	var ej, g5, g6, g7 int64
	var g8, g9, ek, bv, ha, el, bw, hb, hc, hd, aj, ak float64
	_, _, _, _ = er, fl, fJ, g4
	bx = 0
	em = m.G0
	b = em - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bx
	ej = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ej
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ej
	aR = m.G1
	g5 = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[353])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g7
	if l3 == bx {
		goto Q
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto k
	}
	if al == 0 {
		goto Q
	}
	by = l1 + l2<<2
	switch l2 {
	case 0:
		goto az
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 57951
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 21920
	ep = m.G12
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, am+104287, b+32)
	a = m.M
l:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aN == 0 {
		goto v
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ea {
		goto v
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eb
	if eb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
v:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aO == 0 {
		goto w
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ec {
		goto w
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ed
	if ed != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
w:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aP == 0 {
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ee {
		goto x
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ef
	if ef != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aQ == 0 {
		goto y
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eg {
		goto y
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eh
	if eh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
y:
	ei = m.G1
	Fn7064(m, ei+57901, 188, ei+1233)
	a = m.M
	ah = b
	ai = 0
m:
	m.G0 = ah + 160
	return ai
k:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aM == 0 {
		goto l
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d8 {
		goto l
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d9
	if d9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	goto l
g:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 5
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL + 57951
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL + 21920
	g2 = m.G12
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, aL+104287, b+64)
	a = m.M
	goto k
aC:
	ag = E + 2
	goto g
aD:
	ag = E + 3
	goto g
n:
	c = *(*int32)(unsafe.Add(a, uint32(b)+144))
	e = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+136))
	d = *(*int32)(unsafe.Add(a, uint32(b)+132))
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto aE
	}
	bO = m.G1
	Fn7064(m, bO+57901, 191, bO+1233)
	a = m.M
	g = b
	z = 0
o:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if aG == 0 {
		goto z
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dY {
		goto z
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dZ
	if dZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
z:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+132))
	if aH == 0 {
		goto A
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d0 {
		goto A
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d1
	if d1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
A:
	aI = *(*int32)(unsafe.Add(a, uint32(g)+136))
	if aI == 0 {
		goto B
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d2 {
		goto B
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d3
	if d3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+140))
	if aJ == 0 {
		goto C
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d4 {
		goto C
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d5
	if d5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
C:
	aK = *(*int32)(unsafe.Add(a, uint32(g)+144))
	if aK == 0 {
		ah = g
		ai = z
		goto m
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d6 {
		ah = g
		ai = z
		goto m
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d7
	if d7 != 0 {
		ah = g
		ai = z
		goto m
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	ah = g
	ai = z
	goto m
V:
	bJ = (1 - l2) & 3
	if bJ == 0 {
		a4 = l2
		goto aF
	}
	a2 = b + 128 + l2<<2
	bK = bJ
	a3 = l2
aG:
	eu = *(*int32)(unsafe.Add(a, uint32(a2)))
	if eu == 0 {
		ag = a3
		goto g
	}
	bL = a3 + 1
	bM = bK + -1
	if bM != 0 {
		a2 = a2 + 4
		bK = bM
		a3 = bL
		goto aG
	}
	a4 = bL
aF:
	if uint32(l2+-2) < 3 {
		goto n
	}
	D = b + 128 + a4<<2
	E = a4
aH:
	ev = *(*int32)(unsafe.Add(a, uint32(D)))
	if ev == 0 {
		ag = E
		goto g
	}
	ew = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if ew != 0 {
		goto aI
	}
	ag = E + 1
	goto g
az:
	es = m.G1
	et = Fn7174(m, l3, by, b+96, b+128, l2, al, es+57951)
	a = m.M
	if et < 0 {
		goto k
	}
	goto V
Q:
	if l2 != 5 {
		goto aB
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bE {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bE + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bF {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bF + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bG {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bG + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bH {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bH + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bI {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bI + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a1
	goto n
R:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bD {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bD + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aW
	en = m.G1
	eo = Fn7174(m, l3, by, b+96, b+128, l2, al, en+57951)
	a = m.M
	if eo < 0 {
		goto k
	}
	if 4 < uint32(l2) {
		goto n
	}
	goto V
S:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bC {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bC + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	goto R
T:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bB {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bB + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	goto S
U:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bA {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bA + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aT
	goto T
aA:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bz {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bz + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aS
	goto U
aI:
	ex = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if ex == 0 {
		goto aC
	}
	ey = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if ey == 0 {
		goto aD
	}
	bN = E + 4
	if bN != 5 {
		D = D + 16
		E = bN
		goto aH
	}
	goto n
aE:
	bP = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[355])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[356])))
	eB = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, eA, a5, eB)
	a = m.M
	if T == 0 {
		goto aT
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bQ {
		p = T
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bQ + 1
	p = T
W:
	eF = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[357])))
	eG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(eG)+72))
	if bU == 0 {
		goto aU
	}
	eH = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, p, bT)
	a = m.M
	q = eH
aV:
	U = 191
	if q == 0 {
		dL = p
		goto X
	}
	bV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bV {
		goto Y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bW
	if bW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	eJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eK = m.G21
	if eJ == eK {
		goto aW
	}
	b1 = b + 100
	V = q
	F = 0
	b2 = -2147483647
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	w = Fn7091(m, V, b1, b2)
	a = m.M
	if F == 0 {
		goto D
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		goto D
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	if b4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
D:
	b5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b5 {
		goto Z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b6
	if b6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Z:
	an = 0
	if w == an {
		dL = an
		goto X
	}
	eL = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[358])))
	eM = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if b8 == 0 {
		goto aY
	}
	eN = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, w, b7)
	a = m.M
	h = eN
aZ:
	if h == 0 {
		bq = w
		br = an
		bs = U
		goto E
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b9 {
		goto aa
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ca
	if ca != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	eP = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[359])))
	eQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(eQ)+64))
	if cc == 0 {
		goto a0
	}
	eR = m.G1
	eS = m.Env.Py_EnterRecursiveCall(m, eR+11065)
	a = m.M
	if eS != 0 {
		av = h
		aw = an
		goto p
	}
	a8 = 0
	cd = m.T0[cc].(func(*base.Module, int32, int32, int32) int32)(m, h, cb, a8)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cd != 0 {
		G = cd
		goto ab
	}
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT != 0 {
		av = h
		aw = a8
		goto p
	}
	eU = m.G1
	eV = m.G19
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	m.Env.PyErr_SetString(m, eW, eU+43629)
	a = m.M
	J = 0
	K = h
	L = a8
	N = U
h:
	O = J
	P = 0
	Q = K
	R = L
	B = f
	S = N
q:
	dN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dN {
		goto ac
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dO
	if dO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	if O == 0 {
		ab = P
		ac = Q
		C = R
		ad = S
		goto F
	}
	ax = O
	ay = P
	az = Q
	aA = R
	aB = S
a1:
	dP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dP {
		ab = ay
		ac = az
		C = aA
		ad = aB
		goto F
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dQ
	if dQ != 0 {
		ab = ay
		ac = az
		C = aA
		ad = aB
		goto F
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	ab = ay
	ac = az
	C = aA
	ad = aB
F:
	if C == 0 {
		goto G
	}
	dR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dR {
		goto G
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dS
	if dS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	if ac == 0 {
		ae = ab
		af = b
		aF = ad
		goto H
	}
	aC = ab
	aD = ac
	aE = ad
a2:
	dT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dT {
		ae = aC
		af = b
		aF = aE
		goto H
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dU
	if dU != 0 {
		ae = aC
		af = b
		aF = aE
		goto H
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ae = aC
	af = b
	aF = aE
H:
	dV = m.G1
	Fn7064(m, dV+57901, aF, dV+1233)
	a = m.M
	bu = 0
	if ae == bu {
		g = af
		z = bu
		goto o
	}
	l = ae
	n = af
	o = bu
d:
	dW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dW {
		g = n
		z = o
		goto o
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dX
	if dX != 0 {
		g = n
		z = o
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = n
	z = o
	goto o
ad:
	bt = 0
	J = bt
	K = bt
	L = bt
	N = 191
	goto h
aT:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto a3
	}
	eC = m.G16
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = m.Env.PyErr_GivenExceptionMatches(m, bR, eD)
	a = m.M
	if eE == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bS = Fn7108(m, a5)
	a = m.M
	if bS == 0 {
		goto ad
	}
	p = bS
	goto W
aU:
	eI = m.Env.PyObject_GetAttr(m, p, bT)
	a = m.M
	q = eI
	goto aV
X:
	dM = 0
	J = dM
	K = dM
	L = dL
	N = U
	goto h
aW:
	a6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bX {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bX + 1
a4:
	bY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bY {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bY + 1
a5:
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto ae
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ae:
	b1 = b + 96
	V = a6
	F = a7
	b2 = 2
	goto aX
aY:
	eO = m.Env.PyObject_GetAttr(m, w, b7)
	a = m.M
	h = eO
	goto aZ
E:
	J = bq
	K = 0
	L = br
	N = bs
	goto h
p:
	J = 0
	K = av
	L = aw
	N = U
	goto h
ab:
	cf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cf {
		goto af
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cg
	if cg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	ch = 0
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[360])))
	eZ = m.Env.PyDict_SetItem(m, f, eY, G)
	a = m.M
	if eZ < ch {
		bq = G
		br = ch
		bs = U
		goto E
	}
	ci = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ci {
		goto ag
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cj
	if cj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ag:
	ck = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e0 = m.G29
	if ck != e0 {
		goto a6
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e1 = m.G29
	if ao != e1 {
		goto a7
	}
	g8 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	g9 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	e2 = m.Env.PyFloat_FromDouble(m, base.F64_sub(g8, g9))
	a = m.M
	j = e2
c:
	if j == 0 {
		goto i
	}
	H = j
a8:
	cI = 0
	I = Fn7194(m, H, d, cI)
	a = m.M
	if I != 0 {
		goto a9
	}
	bq = H
	br = cI
	bs = 192
	goto E
a0:
	a9 = 0
	ce = m.Env.PyObject_Call(m, h, cb, a9)
	a = m.M
	if ce == a9 {
		av = h
		aw = a9
		goto p
	}
	G = ce
	goto ab
i:
	bp = 0
	J = bp
	K = bp
	L = bp
	N = 192
	goto h
r:
	H = e
	goto a8
I:
	*(*int32)(unsafe.Add(a, uint32(e))) = bb + 1
	goto r
a6:
	fm = m.G28
	if ck != fm {
		goto ba
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fn = m.G28
	if ba != fn {
		goto bb
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(cv) {
		goto bc
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cw) {
		goto ah
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cx = fo * (1 - cw&3)
	if cx != 0 {
		goto bd
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= cy {
		goto r
	}
	bb = cy
	goto I
a7:
	e3 = m.G28
	if ao != e3 {
		goto be
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cl) {
		goto bf
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cm = e4 * (1 - cl&3)
	if cm != 0 {
		goto bg
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if cn < 1073741824 {
		bb = cn
		goto I
	}
	goto r
be:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+87)))
	if e7&1 == 0 {
		goto J
	}
	e8 = m.G29
	co = *(*int32)(unsafe.Add(a, uint32(e8)+48))
	if co == 0 {
		goto J
	}
	cp = *(*int32)(unsafe.Add(a, uint32(co)+4))
	if cp == 0 {
		goto J
	}
	e9 = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	j = e9
	goto c
K:
	ha = *(*float64)(unsafe.Add(a, uint32(e)+8))
	e6 = m.Env.PyFloat_FromDouble(m, base.F64_sub(ha, bv))
	a = m.M
	j = e6
	goto c
bg:
	bv = base.F64_convert_i32_s(cm)
	goto K
bf:
	ek = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(ek, float64(-1)) != 0 {
		bv = ek
		goto K
	}
	e5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e5 == 0 {
		bv = float64(-1)
		goto K
	}
	goto i
J:
	cq = *(*int32)(unsafe.Add(a, uint32(ao)+48))
	if cq == 0 {
		goto s
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if cr == 0 {
		goto s
	}
	fa = m.G37
	cs = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	if fa != cs {
		j = cs
		goto c
	}
	fb = m.G37
	ct = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < ct {
		goto s
	}
	fc = m.G37
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = cu
	if cu != 0 {
		goto s
	}
	fd = m.G37
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 45
	fe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fh
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ff
	fi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	fj = m.G12
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, fi+104678, b)
	a = m.M
	goto i
ba:
	fK = m.Env.PyNumber_Subtract(m, e, c)
	a = m.M
	j = fK
	goto c
L:
	cD = *(*int32)(unsafe.Add(a, uint32(ba)+48))
	if cD == 0 {
		goto t
	}
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	if cE == 0 {
		goto t
	}
	fy = m.G37
	cF = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	if fy != cF {
		j = cF
		goto c
	}
	fz = m.G37
	cG = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < cG {
		goto t
	}
	fA = m.G37
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = cH
	if cH != 0 {
		goto t
	}
	fB = m.G37
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 45
	fC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fD
	fG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	fH = m.G12
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, fG+104678, b+16)
	a = m.M
	goto i
bb:
	fu = m.G29
	if ba != fu {
		goto L
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(cC) {
		goto bh
	}
	fv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bw = base.F64_convert_i32_s(fv * (1 - cC&3))
ai:
	hb = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fx = m.Env.PyFloat_FromDouble(m, base.F64_sub(bw, hb))
	a = m.M
	j = fx
	goto c
ah:
	fs = m.G28
	cA = *(*int32)(unsafe.Add(a, uint32(fs)+48))
	if cA == 0 {
		goto L
	}
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if cB == 0 {
		goto L
	}
	ft = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, e, c)
	a = m.M
	j = ft
	goto c
bc:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if fr&1 == 0 {
		goto ah
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if cz < 1073741824 {
		bb = cz
		goto I
	}
	goto r
bd:
	fp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fq = m.Env.PyLong_FromSsize_t(m, fp*(1-cv&3)-cx)
	a = m.M
	j = fq
	goto c
bh:
	el = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(el, float64(-1)) != 0 {
		bw = el
		goto ai
	}
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw != 0 {
		goto i
	}
	bw = float64(-1)
	goto ai
a9:
	cJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cJ {
		goto aj
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cK
	if cK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aj:
	cL = 0
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[361])))
	fN = m.Env.PyDict_SetItem(m, f, fM, I)
	a = m.M
	if fN < cL {
		av = I
		aw = cL
		goto p
	}
	cM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cM {
		goto ak
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cN
	if cN != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ak:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fO = m.G29
	if W != fO {
		goto bi
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fP = m.G29
	if cO != fP {
		goto bj
	}
	hc = *(*float64)(unsafe.Add(a, uint32(d)+8))
	hd = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_eq(hc, hd) != 0 {
		goto b
	}
a:
	c7 = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[355])))
	bm = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[362])))
	gv = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, gu, bm, gv)
	a = m.M
	if Y == 0 {
		goto bk
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c8 {
		u = Y
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = c8 + 1
	u = Y
al:
	gz = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[363])))
	gA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if dc == 0 {
		goto bl
	}
	gB = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, u, db)
	a = m.M
	i = gB
bm:
	bn = 0
	if i != 0 {
		goto bn
	}
	dz = bn
	dA = u
	dB = 196
bo:
	dC = 0
	O = dC
	P = f
	Q = dC
	R = dz
	B = dA
	S = dB
	goto q
bp:
	gU = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[364])))
	gV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(gV)+64))
	if dE == 0 {
		goto bq
	}
	gW = m.G1
	gX = m.Env.Py_EnterRecursiveCall(m, gW+11065)
	a = m.M
	if gX != 0 {
		goto M
	}
	dF = m.T0[dE].(func(*base.Module, int32, int32, int32) int32)(m, k, dD, A)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dF != 0 {
		au = dF
		goto am
	}
	gY = m.Env.PyErr_Occurred(m)
	a = m.M
	if gY != 0 {
		goto M
	}
	gZ = m.G1
	g0 = m.G19
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	m.Env.PyErr_SetString(m, g1, gZ+43629)
	a = m.M
M:
	O = A
	P = f
	Q = 0
	R = dy
	B = k
	S = dx
	goto q
N:
	gQ = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[363])))
	gR = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(gR)+72))
	if dt == 0 {
		goto br
	}
	gS = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, v, ds)
	a = m.M
	k = gS
bs:
	if k != 0 {
		goto bt
	}
	du = 0
	ax = v
	ay = f
	az = du
	aA = du
	aB = 197
	goto a1
j:
	dr = m.G1
	Fn7064(m, dr+57901, aa, dr+1233)
	a = m.M
	l = f
	n = b
	o = 0
	goto d
b:
	dn = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[355])))
	bo = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[365])))
	gM = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, gL, bo, gM)
	a = m.M
	if Z == 0 {
		goto bu
	}
	do = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < do {
		v = Z
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = do + 1
	v = Z
	goto N
u:
	aa = 195
	goto j
O:
	if bl == 0 {
		goto b
	}
	goto a
an:
	if c6 == 0 {
		goto b
	}
	goto a
bv:
	gs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = gs - gt
	goto O
e:
	if x < 0 {
		goto u
	}
	c6 = x
	goto an
P:
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	x = bk
	goto e
f:
	t = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if t == 0 {
		goto u
	}
	gm = m.G9
	if t == gm {
		goto ao
	}
	gn = m.G10
	if t == gn {
		goto ao
	}
	gp = m.G5
	if t != gp {
		goto bw
	}
ao:
	gq = m.G9
	as = base.B2i32(t == gq)
bx:
	c4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c4 {
		x = as
		goto e
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c5
	if c5 != 0 {
		x = as
		goto e
	}
	bj = t
	bk = as
	goto P
bi:
	fX = m.G28
	if W != fX {
		goto by
	}
	if d == c {
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fY = m.G28
	if cS != fY {
		goto bz
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aq != bd {
		goto bA
	}
	X = int32(uint32(aq) >> 3)
bB:
	if X == 0 {
		goto b
	}
	if X == 1 {
		goto bv
	}
	cX = X<<2 + 8
	be = X
	bf = c + cX
	bg = d + cX
bC:
	fZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	f0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = fZ - f0
	if uint32(be) < 2 {
		bl = bh
		goto O
	}
	cY = -4
	if bh == 0 {
		be = be + -1
		bf = bf + cY
		bg = bg + cY
		goto bC
	}
	bl = bh
	goto O
bj:
	fQ = m.G28
	if cO != fQ {
		goto f
	}
	aj = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bc) {
		goto bD
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(aj, base.F64_convert_i32_s(fR*(1-bc&3))) != 0 {
		goto a
	}
	goto b
bD:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(aj)<<1) {
		goto a
	}
	cP = bc & 3
	if base.F64_ge(aj, float64(0)) == 0 {
		goto bE
	}
	if 1 < uint32(cP) {
		goto a
	}
	if base.F64_lt(aj, float64(1.073741824e+09)) != 0 {
		goto a
	}
bF:
	r = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if r == 0 {
		goto u
	}
	fS = m.G9
	if r == fS {
		goto ap
	}
	fT = m.G10
	if r == fT {
		goto ap
	}
	fU = m.G5
	if r != fU {
		goto bG
	}
ap:
	fV = m.G9
	ap = base.B2i32(r == fV)
bH:
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cQ {
		x = ap
		goto e
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cR
	if cR == 0 {
		bj = r
		bk = ap
		goto P
	}
	x = ap
	goto e
bE:
	if cP == 0 {
		goto a
	}
	if base.F64_gt(aj, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto bF
bG:
	fW = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	ap = fW
	goto bH
by:
	f8 = m.G27
	if W != f8 {
		goto bI
	}
	if d == c {
		goto b
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = m.G27
	if f9 != ga {
		goto f
	}
	gb = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if gb != 0 {
		goto b
	}
	goto a
bz:
	f1 = m.G29
	if cS != f1 {
		goto f
	}
	ak = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bi) {
		goto bJ
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_eq(ak, base.F64_convert_i32_s(f2*(1-bi&3))) != 0 {
		goto b
	}
	goto a
bA:
	cT = 3
	cU = aq & cT
	if cU != bd&cT {
		goto a
	}
	cV = 3
	cW = int32(uint32(aq) >> (uint(cV) % 32))
	if base.B2i32(cW-int32(uint32(bd)>>(uint(cV)%32)) != 0)&base.B2i32(cU != 1) != 0 {
		goto a
	}
	X = cW
	goto bB
bJ:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(ak)<<1) {
		goto a
	}
	cZ = bi & 3
	if base.F64_ge(ak, float64(0)) == 0 {
		goto bK
	}
	if 1 < uint32(cZ) {
		goto a
	}
	if base.F64_lt(ak, float64(1.073741824e+09)) != 0 {
		goto a
	}
bL:
	s = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if s == 0 {
		goto u
	}
	f3 = m.G9
	if s == f3 {
		goto aq
	}
	f4 = m.G10
	if s == f4 {
		goto aq
	}
	f5 = m.G5
	if s != f5 {
		goto bM
	}
aq:
	f6 = m.G9
	ar = base.B2i32(s == f6)
bN:
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c0 {
		x = ar
		goto e
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c1
	if c1 == 0 {
		bj = s
		bk = ar
		goto P
	}
	x = ar
	goto e
bK:
	if cZ == 0 {
		goto a
	}
	if base.F64_gt(ak, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto bL
bM:
	f7 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	ar = f7
	goto bN
bI:
	gc = m.G35
	if W != gc {
		goto bO
	}
	if d == c {
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gd = m.G35
	if c2 != gd {
		goto bP
	}
	ge = Fn7195(m, d, c)
	a = m.M
	if ge == 0 {
		goto b
	}
	goto a
bO:
	gh = m.G36
	if W != gh {
		goto f
	}
	if d == c {
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gi = m.G36
	if c3 != gi {
		goto bQ
	}
	gj = Fn7197(m, d, c)
	a = m.M
	if gj == 0 {
		goto b
	}
	goto a
bP:
	gf = m.G36
	if c2 != gf {
		goto f
	}
	gg = Fn7196(m, d, c)
	a = m.M
	if gg == 0 {
		goto b
	}
	goto a
bQ:
	gk = m.G35
	if c3 != gk {
		goto f
	}
	gl = Fn7198(m, d, c)
	a = m.M
	c6 = gl
	goto an
bw:
	gr = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	as = gr
	goto bx
bk:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto ar
	}
	gw = m.G16
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_GivenExceptionMatches(m, c9, gx)
	a = m.M
	if gy != 0 {
		goto bR
	}
	aa = 196
	goto j
ar:
	da = Fn7108(m, bm)
	a = m.M
	if da != 0 {
		u = da
		goto al
	}
	aa = 196
	goto j
bR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
bl:
	gC = m.Env.PyObject_GetAttr(m, u, db)
	a = m.M
	i = gC
	goto bm
bn:
	dd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dd {
		goto as
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = de
	if de != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	y = m.Env.PyDict_Copy(m, f)
	a = m.M
	if y == 0 {
		aC = f
		aD = i
		aE = 196
		goto a2
	}
	gD = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[364])))
	gE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gE)+64))
	if dg == 0 {
		goto bS
	}
	gF = m.G1
	gG = m.Env.Py_EnterRecursiveCall(m, gF+11065)
	a = m.M
	if gG != 0 {
		goto at
	}
	dh = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, i, df, y)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dh != 0 {
		at = dh
		goto au
	}
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH != 0 {
		goto at
	}
	gI = m.G1
	gJ = m.G19
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	m.Env.PyErr_SetString(m, gK, gI+43629)
	a = m.M
at:
	O = 0
	P = f
	Q = i
	R = bn
	B = y
	S = 196
	goto q
au:
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dj {
		goto av
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	if dk != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
av:
	dl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dl {
		l = f
		n = b
		o = at
		goto d
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dm
	if dm != 0 {
		l = f
		n = b
		o = at
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	l = f
	n = b
	o = at
	goto d
bS:
	di = m.Env.PyObject_Call(m, i, df, y)
	a = m.M
	if di != 0 {
		at = di
		goto au
	}
	O = 0
	P = f
	Q = i
	R = bn
	B = y
	S = 196
	goto q
bu:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto aw
	}
	gN = m.G16
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_GivenExceptionMatches(m, dp, gO)
	a = m.M
	if gP != 0 {
		goto bT
	}
	aa = 197
	goto j
aw:
	dq = Fn7108(m, bo)
	a = m.M
	if dq != 0 {
		v = dq
		goto N
	}
	aa = 197
	goto j
bT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
br:
	gT = m.Env.PyObject_GetAttr(m, v, ds)
	a = m.M
	k = gT
	goto bs
bt:
	dv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dv {
		goto ax
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dw
	if dw != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ax:
	dx = 197
	dy = 0
	A = m.Env.PyDict_Copy(m, f)
	a = m.M
	if A != 0 {
		goto bp
	}
	dz = dy
	dA = k
	dB = dx
	goto bo
am:
	dH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dH {
		goto ay
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dI
	if dI != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ay:
	dJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dJ {
		l = f
		n = b
		o = au
		goto d
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dK
	if dK != 0 {
		l = f
		n = b
		o = au
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	l = f
	n = b
	o = au
	goto d
bq:
	dG = m.Env.PyObject_Call(m, k, dD, A)
	a = m.M
	if dG == 0 {
		goto M
	}
	au = dG
	goto am
}
func Fn9845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eJ, b, E, eK, af, aB, aC, bq, aD, br, aE, bs, aF, bt, aG, bu int32
	var aH, bv, aI, bw, aJ, bx, aK, by, eL, eM, eN, eO, aL, bz, eP, eQ int32
	var aM, bA, bB, eR, ag, bC, aN, bD, eS, bE, eT, bF, aO, bG, eU, bH int32
	var eV, bI, aP, bJ, eW, bK, eX, bL, aQ, bM, eY, bN, eZ, bO, aR, bP int32
	var e0, bQ, e1, bR, aS, bS, e2, bT, e3, bU, aT, e4, ah, e5, e6, e7 int32
	var aU, bV, aV, bW, aW, bX, aX, bY, aY, bZ, aZ, b0, a0, b1, ai, b2 int32
	var b3, a1, b4, e8, b5, e9, a2, b6, fa, fb, a3, b7, b8, fc, aj, b9 int32
	var a4, ca, fd, cb, fe, cc, a5, cd, ff, ce, fg, cf, a6, cg, fh, ch int32
	var fi, ci, a7, cj, fj, ck, fk, cl, a8, cm, fl, cn, fm, co, a9, cp int32
	var fn, cq, fo, cr, d, ak, N, al, am, an, O, cs, ct, h, cu, cv int32
	var fp, fq, cw, F, fr, cx, cy, cz, fs, ft, fu, ao, ba, ap, cA, cB int32
	var cC, cD, cE, fv, aq, fw, o, cF, cG, fx, fy, fz, cH, cI, cJ, fA int32
	var fB, fC, cK, p, fD, cL, fE, cM, fF, fG, q, bb, cN, cO, fH, fI int32
	var bc, bd, cP, cQ, cR, cS, P, cT, G, cU, l, cV, cW, cX, cY, cZ int32
	var c0, c1, fJ, be, fK, Q, c2, c3, fL, fM, fN, c4, r, fO, c5, fP int32
	var c6, fQ, fR, n, c7, c8, c9, fS, bf, fT, R, da, db, fU, fV, fW int32
	var dc, s, fX, dd, fY, de, fZ, f0, t, bg, df, dg, dh, f1, f2, bh int32
	var bi, di, dj, dk, dl, H, dm, dn, S, do, I, dp, dq, dr, ds, f3 int32
	var f4, bj, bk, dt, du, dv, dw, dx, x, J, dy, f5, y, dz, z, dA int32
	var dB, dC, dD, dE, dF, dG, dH, f6, dI, f7, dJ, f8, f9, dK, dL, dM int32
	var dN, bl, T, U, V, W, X, K, dO, dP, u, ga, dQ, gb, dR, gc int32
	var gd, v, dS, dT, dU, ge, gf, bm, bn, dV, dW, dX, dY, dZ, Y, L int32
	var d0, d1, A, d2, d3, d4, d5, gg, d6, gh, d7, gi, gj, d8, d9, ea int32
	var eb, ec, e, gk, ed, gl, ee, gm, gn, ef, gp, eg, gq, eh, gr, gs int32
	var gt, gu, ei, c, w, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF int32
	var gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, ej, gU int32
	var ek, gV, gW, el, em, en, eo, ep, eq, ar, as, at, au, av, er, es int32
	var Z, aa, ab, ac, aw, ax, ay, az, et, eu, B, C, D, ev, ew, i int32
	var j, k, ex, ey, ez, eA, eB, f, g, eC, ad, bo, eD, eE, bp, aA int32
	var eF, eG, eH, eI int32
	var ae, gX, gY, gZ, g0, g1 int64
	_, _, _ = e7, fr, fu
	eJ = m.G0
	b = eJ - 160
	m.G0 = b
	ae = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	E = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eK
	gX = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[367])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[368])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[369])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[370])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g1
	if l3 == 0 {
		goto q
	}
	af = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aB < af {
		ao = af
		goto e
	}
	if aB == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	case 6:
		goto x
	case 7:
		goto y
	case 8:
		goto z
	case 9:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 80351
	fr = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto al
	}
	cx = F + 5130
am:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cx
	if l2 < 1 {
		goto an
	}
	cy = 9
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cy
	if l2 < 1 {
		goto ap
	}
	cz = F + 21920
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cz
	fs = m.G12
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = m.Env.PyErr_Format(m, ft, F+104287, b)
	a = m.M
	ao = 0
e:
	ba = ao
ar:
	ap = *(*int32)(unsafe.Add(a, uint32(b+112+ba)))
	if ap == 0 {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cA {
		goto f
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cB
	if cB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
f:
	cC = ba + 4
	if cC != 40 {
		ba = cC
		goto ar
	}
	cD = m.G1
	Fn9652(m, cD+79163, 767, cD+2501)
	a = m.M
	eI = 0
as:
	m.G0 = b + 160
	return eI
g:
	eD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eD {
		goto A
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eE
	if eE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
A:
	bp = 0
at:
	aA = *(*int32)(unsafe.Add(a, uint32(b+112+bp)))
	if aA == 0 {
		goto h
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eF {
		goto h
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eG
	if eG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
h:
	eH = bp + 4
	if eH != 40 {
		bp = eH
		goto at
	}
	eI = bo
	goto as
a:
	eC = m.G1
	Fn9652(m, eC+79163, g, eC+2501)
	a = m.M
	ad = f
	bo = cv
	goto g
au:
	cE = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[376])))
	aq = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[377])))
	fw = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, fv, aq, fw)
	a = m.M
	if cw != 1 {
		goto av
	}
	if o == 0 {
		goto aw
	}
	cF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cF {
		u = o
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cF + 1
	u = o
B:
	ga = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[380])))
	gb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if dR == 0 {
		goto ax
	}
	gc = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, u, dQ)
	a = m.M
	v = gc
ay:
	if v != 0 {
		goto az
	}
	dS = 0
	ar = d
	as = dS
	at = dS
	au = u
	av = 771
aA:
	er = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < er {
		Z = ar
		aa = as
		ab = at
		ac = av
		goto i
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = es
	if es != 0 {
		Z = ar
		aa = as
		ab = at
		ac = av
		goto i
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	Z = ar
	aa = as
	ab = at
	ac = av
i:
	if ab == 0 {
		B = Z
		C = aa
		D = ac
		goto j
	}
	aw = Z
	ax = aa
	ay = ab
	az = ac
aB:
	et = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < et {
		B = aw
		C = ax
		D = az
		goto j
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eu
	if eu != 0 {
		B = aw
		C = ax
		D = az
		goto j
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	B = aw
	C = ax
	D = az
j:
	if C == 0 {
		f = B
		g = D
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ev {
		f = B
		g = D
		goto a
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ew
	if ew != 0 {
		f = B
		g = D
		goto a
	}
	ez = B
	eA = C
	eB = D
aC:
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	f = ez
	g = eB
	goto a
d:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+116))
	h = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cu {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cu + 1
aD:
	cv = 0
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[375])))
	cw = m.Env.PySequence_Contains(m, cs, fq)
	a = m.M
	if cv <= cw {
		goto au
	}
	f = d
	g = 770
	goto a
q:
	switch l2 + -1 {
	case 0:
		b3 = 0
		goto C
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto G
	case 5:
		goto H
	case 6:
		goto I
	case 7:
		goto J
	case 8:
		goto aE
	default:
		goto ak
	}
r:
	eL = m.G1
	eM = Fn9778(m, l3, l1+l2<<2, b+64, b+112, l2, aB, eL+80351)
	a = m.M
	if eM < 0 {
		ao = af
		goto e
	}
	eN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if eN != 0 {
		goto aF
	}
	eO = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[372])))
	bz = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bz {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bz + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
aF:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if eP != 0 {
		goto aH
	}
	eQ = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[373])))
	bA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bA {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bA + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
aH:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bB != 0 {
		aN = bB
		goto aJ
	}
	eR = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[374])))
	bC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bC {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bC + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	aN = ag
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bD != 0 {
		aO = bD
		goto aL
	}
	eS = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < bE {
		goto aM
	}
	eT = m.G5
	*(*int32)(unsafe.Add(a, uint32(eT))) = bE + 1
aM:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bF
	aO = bF
aL:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bG != 0 {
		aP = bG
		goto aN
	}
	eU = m.G5
	bH = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < bH {
		goto aO
	}
	eV = m.G5
	*(*int32)(unsafe.Add(a, uint32(eV))) = bH + 1
aO:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bI
	aP = bI
aN:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bJ != 0 {
		aQ = bJ
		goto aP
	}
	eW = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < bK {
		goto aQ
	}
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(eX))) = bK + 1
aQ:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bL
	aQ = bL
aP:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bM != 0 {
		aR = bM
		goto aR
	}
	eY = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < bN {
		goto aS
	}
	eZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eZ))) = bN + 1
aS:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bO
	aR = bO
aR:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bP != 0 {
		aS = bP
		goto aT
	}
	e0 = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < bQ {
		goto aU
	}
	e1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e1))) = bQ + 1
aU:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bR
	aS = bR
aT:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bS != 0 {
		aT = bS
		goto aV
	}
	e2 = m.G5
	bT = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < bT {
		goto aW
	}
	e3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e3))) = bT + 1
aW:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bU
	aT = bU
aV:
	if l2 != 0 {
		d = aO
		ak = aN
		N = aP
		al = aQ
		am = aR
		an = aS
		O = aT
		goto d
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if e4 != 0 {
		d = aO
		ak = aN
		N = aP
		al = aQ
		am = aR
		an = aS
		O = aT
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 104833
	e5 = m.G12
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, ah+104287, b+32)
	a = m.M
	ao = af
	goto e
s:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < by {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = by + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
	goto r
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bx {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bx + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aJ
	goto s
u:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bw {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bw + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	goto t
v:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bv {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bv + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aH
	goto u
w:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bu {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bu + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aG
	goto v
x:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bt {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bt + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	goto w
y:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bs {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bs + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aE
	goto x
z:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	br = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < br {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = br + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aD
	goto y
aj:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bq {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bq + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aC
	goto z
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < b4 {
		b5 = b3
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = b4 + 1
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	b5 = e8
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	if b5 != 0 {
		goto a7
	}
	e9 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[372])))
	b6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < b6 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = b6 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a2
a7:
	fa = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if fa != 0 {
		goto a9
	}
	fb = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[373])))
	b7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < b7 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = b7 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
a9:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b8 != 0 {
		a4 = b8
		goto bb
	}
	fc = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[374])))
	b9 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b9 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = b9 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	a4 = aj
bb:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ca != 0 {
		a5 = ca
		goto bd
	}
	fd = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < cb {
		goto be
	}
	fe = m.G5
	*(*int32)(unsafe.Add(a, uint32(fe))) = cb + 1
be:
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cc
	a5 = cc
bd:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cd != 0 {
		a6 = cd
		goto bf
	}
	ff = m.G5
	ce = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < ce {
		goto bg
	}
	fg = m.G5
	*(*int32)(unsafe.Add(a, uint32(fg))) = ce + 1
bg:
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cf
	a6 = cf
bf:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cg != 0 {
		a7 = cg
		goto bh
	}
	fh = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < ch {
		goto bi
	}
	fi = m.G5
	*(*int32)(unsafe.Add(a, uint32(fi))) = ch + 1
bi:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ci
	a7 = ci
bh:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cj != 0 {
		a8 = cj
		goto bj
	}
	fj = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < ck {
		goto bk
	}
	fk = m.G5
	*(*int32)(unsafe.Add(a, uint32(fk))) = ck + 1
bk:
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cl
	a8 = cl
bj:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cm != 0 {
		a9 = cm
		goto bl
	}
	fl = m.G5
	cn = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < cn {
		goto bm
	}
	fm = m.G5
	*(*int32)(unsafe.Add(a, uint32(fm))) = cn + 1
bm:
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = co
	a9 = co
bl:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cp != 0 {
		d = a5
		ak = a4
		N = a6
		al = a7
		am = a8
		an = a9
		O = cp
		goto d
	}
	fn = m.G5
	cq = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < cq {
		goto bn
	}
	fo = m.G5
	*(*int32)(unsafe.Add(a, uint32(fo))) = cq + 1
bn:
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cr
	d = a5
	ak = a4
	N = a6
	al = a7
	am = a8
	an = a9
	O = cr
	goto d
D:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b2 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b2 + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	b3 = ai
	goto C
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < b1 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = b1 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	goto D
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < b0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b0 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aZ
	goto E
G:
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bZ {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bZ + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	goto F
H:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bY {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bY + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aX
	goto G
I:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bX {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bX + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aW
	goto H
J:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bW {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bW + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aV
	goto I
aE:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bV {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bV + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aU
	goto J
al:
	cx = F + 5883
	goto am
an:
	cy = 1
	goto ao
ap:
	cz = F + 104833
	goto aq
b:
	ex = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ex {
		f = i
		g = k
		goto a
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ey
	if ey != 0 {
		f = i
		g = k
		goto a
	}
	ez = i
	eA = j
	eB = k
	goto aC
c:
	gk = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[381])))
	gl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(gl)+76))
	if ee == 0 {
		goto bw
	}
	gm = m.T0[ee].(func(*base.Module, int32, int32, int32) int32)(m, h, ed, ct)
	a = m.M
	ef = gm
bx:
	if 0 <= ef {
		goto by
	}
	f = e
	g = 777
	goto a
K:
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	e = eb
	goto c
av:
	if o == 0 {
		goto bz
	}
	cI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cI {
		p = o
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cI + 1
	p = o
L:
	fD = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[378])))
	fE = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if cM == 0 {
		goto bA
	}
	fF = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, p, cL)
	a = m.M
	q = fF
bB:
	if q != 0 {
		goto bC
	}
	bb = 0
	T = d
	U = bb
	V = bb
	W = bb
	X = 773
	K = p
k:
	dO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dO {
		goto M
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dP
	if dP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
M:
	if W == 0 {
		Z = T
		aa = U
		ab = V
		ac = X
		goto i
	}
	ar = T
	as = U
	at = V
	au = W
	av = X
	goto aA
aw:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto N
	}
	fx = m.G16
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = m.Env.PyErr_GivenExceptionMatches(m, cG, fy)
	a = m.M
	if fz != 0 {
		goto bD
	}
	f = d
	g = 771
	goto a
N:
	cH = Fn9665(m, aq)
	a = m.M
	if cH != 0 {
		u = cH
		goto B
	}
	f = d
	g = 771
	goto a
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
bz:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto O
	}
	fA = m.G16
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, cJ, fB)
	a = m.M
	if fC != 0 {
		goto bE
	}
	f = d
	g = 773
	goto a
O:
	cK = Fn9665(m, aq)
	a = m.M
	if cK != 0 {
		p = cK
		goto L
	}
	f = d
	g = 773
	goto a
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
bA:
	fG = m.Env.PyObject_GetAttr(m, p, cL)
	a = m.M
	q = fG
	goto bB
l:
	f = l
	g = 774
	goto a
bC:
	cN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cN {
		goto P
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cO
	if cO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	fH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fI = m.G21
	if fH == fI {
		goto bF
	}
	P = q
	cT = b + 68
	G = 0
	cU = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	l = Fn9646(m, P, cT, cU)
	a = m.M
	if G == 0 {
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cV {
		goto m
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cW
	if cW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	cX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cX {
		goto Q
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cY
	if cY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Q:
	if l != 0 {
		goto bH
	}
	f = d
	g = 773
	goto a
bF:
	bc = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cP {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cP + 1
bI:
	cQ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cQ {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cQ + 1
bJ:
	cR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cR {
		goto R
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cS
	if cS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	P = bc
	cT = b + 64
	G = bd
	cU = 2
	goto bG
bH:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cZ {
		goto S
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c0
	if c0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	c1 = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[376])))
	be = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[377])))
	fK = *(*int32)(unsafe.Add(a, uint32(be)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, fJ, be, fK)
	a = m.M
	if Q == 0 {
		goto bK
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c2 {
		r = Q
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = c2 + 1
	r = Q
T:
	fO = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[379])))
	fP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if c6 == 0 {
		goto bL
	}
	fQ = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, r, c5)
	a = m.M
	n = fQ
bM:
	if n != 0 {
		goto bN
	}
	aw = l
	ax = 0
	ay = r
	az = 774
	goto aB
bK:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto bO
	}
	fL = m.G16
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_GivenExceptionMatches(m, c3, fM)
	a = m.M
	if fN == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	c4 = Fn9665(m, be)
	a = m.M
	if c4 == 0 {
		goto l
	}
	r = c4
	goto T
bL:
	fR = m.Env.PyObject_GetAttr(m, r, c5)
	a = m.M
	n = fR
	goto bM
bN:
	c7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c7 {
		goto U
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c8
	if c8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
U:
	c9 = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[376])))
	bf = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[377])))
	fT = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fS, bf, fT)
	a = m.M
	if R == 0 {
		goto bP
	}
	da = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < da {
		s = R
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = da + 1
	s = R
V:
	fX = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[380])))
	fY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	de = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if de == 0 {
		goto bQ
	}
	fZ = m.T0[de].(func(*base.Module, int32, int32) int32)(m, s, dd)
	a = m.M
	t = fZ
bR:
	bg = 774
	if t != 0 {
		goto bS
	}
	df = 0
	T = l
	U = s
	V = df
	W = df
	X = bg
	K = n
	goto k
W:
	bl = 0
	T = l
	U = bl
	V = bl
	W = bl
	X = dN
	K = n
	goto k
X:
	dN = 774
	goto W
bP:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto bT
	}
	fU = m.G16
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_GivenExceptionMatches(m, db, fV)
	a = m.M
	if fW == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bT:
	dc = Fn9665(m, bf)
	a = m.M
	if dc == 0 {
		goto X
	}
	s = dc
	goto V
bQ:
	f0 = m.Env.PyObject_GetAttr(m, s, dd)
	a = m.M
	t = f0
	goto bR
bS:
	dg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dg {
		goto Y
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dh
	if dh != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Y:
	f1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f2 = m.G21
	if f1 == f2 {
		goto bU
	}
	H = 0
	dm = b + 68
	dn = -2147483648
	S = t
bV:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = do
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	I = Fn9646(m, S, dm, dn)
	a = m.M
	if H == do {
		goto n
	}
	dp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dp {
		goto n
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dq
	if dq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	dr = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dr {
		goto Z
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ds
	if ds != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Z:
	if I == 0 {
		dN = bg
		goto W
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f4 = m.G21
	if f3 == f4 {
		goto bW
	}
	dx = b + 64 | 4
	x = 0
	J = n
	dy = -2147483647
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	f5 = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[382])))
	if y == 0 {
		goto bY
	}
	dz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dz {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dz + 1
bZ:
	z = m.Env.PyObject_Vectorcall(m, J, dx, dy, y)
	a = m.M
	if x == 0 {
		goto o
	}
	dA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dA {
		goto o
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dB
	if dB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	dC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dC {
		goto aa
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dD
	if dD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aa:
	dE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dE {
		goto ab
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dF
	if dF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	dG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dG {
		goto ac
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dH
	if dH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ac:
	if z == 0 {
		goto l
	}
	f6 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[383])))
	f7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(f7)+76))
	if dJ == 0 {
		goto b0
	}
	f8 = m.T0[dJ].(func(*base.Module, int32, int32, int32) int32)(m, h, dI, z)
	a = m.M
	dK = f8
b1:
	if 0 <= dK {
		goto b2
	}
	i = l
	j = z
	k = 774
	goto b
bU:
	bh = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+12))
	di = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < di {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = di + 1
b3:
	dj = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dj {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dj + 1
b4:
	dk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dk {
		goto ad
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dl
	if dl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	H = bi
	dm = b + 64
	dn = 1
	S = bh
	goto bV
bW:
	bj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dt {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dt + 1
b5:
	du = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < du {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = du + 1
b6:
	dv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dv {
		goto ae
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ae:
	dx = b + 64
	x = bk
	J = bj
	dy = 2
	goto bX
bY:
	T = l
	U = 0
	V = I
	W = x
	X = bg
	K = J
	goto k
b0:
	f9 = m.Env.PyObject_SetAttr(m, h, dI, z)
	a = m.M
	dK = f9
	goto b1
b2:
	dL = *(*int32)(unsafe.Add(a, uint32(z)))
	if !(dL <= 1073741823) {
		e = l
		goto c
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dM
	if dM != 0 {
		e = l
		goto c
	}
	eb = l
	ec = z
	goto K
ax:
	gd = m.Env.PyObject_GetAttr(m, u, dQ)
	a = m.M
	v = gd
	goto ay
az:
	dT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dT {
		goto af
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dU
	if dU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	ge = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gf = m.G21
	if ge == gf {
		goto b7
	}
	dZ = b + 68
	Y = v
	L = 0
	d0 = -2147483648
b8:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	A = Fn9646(m, Y, dZ, d0)
	a = m.M
	if L == d1 {
		goto p
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d2 {
		goto p
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d3
	if d3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	d4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d4 {
		goto ag
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d5
	if d5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ag:
	if A != 0 {
		goto b9
	}
	f = d
	g = 771
	goto a
b7:
	bm = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dV {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dV + 1
ca:
	dW = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dW {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dW + 1
cb:
	dX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dX {
		goto ah
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dY
	if dY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ah:
	dZ = b + 64
	Y = bm
	L = bn
	d0 = 1
	goto b8
b9:
	gg = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[383])))
	gh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(gh)+76))
	if d7 == 0 {
		goto cc
	}
	gi = m.T0[d7].(func(*base.Module, int32, int32, int32) int32)(m, h, d6, A)
	a = m.M
	d8 = gi
cd:
	if 0 <= d8 {
		goto ce
	}
	i = d
	j = A
	k = 771
	goto b
cc:
	gj = m.Env.PyObject_SetAttr(m, h, d6, A)
	a = m.M
	d8 = gj
	goto cd
ce:
	d9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d9 {
		e = d
		goto c
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ea
	if ea != 0 {
		e = d
		goto c
	}
	eb = d
	ec = A
	goto K
bw:
	gn = m.Env.PyObject_SetAttr(m, h, ed, ct)
	a = m.M
	ef = gn
	goto bx
by:
	gp = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[384])))
	gq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(gq)+76))
	if eh == 0 {
		goto cf
	}
	gr = m.G10
	gs = m.T0[eh].(func(*base.Module, int32, int32, int32) int32)(m, h, eg, gr)
	a = m.M
	ei = gs
cg:
	if 0 <= ei {
		goto ch
	}
	f = e
	g = 778
	goto a
cf:
	gt = m.G10
	gu = m.Env.PyObject_SetAttr(m, h, eg, gt)
	a = m.M
	ei = gu
	goto cg
ch:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		f = e
		g = 779
		goto a
	}
	w = 779
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[385])))
	gx = m.Env.PyDict_SetItem(m, c, gw, cs)
	a = m.M
	if gx < 0 {
		i = e
		j = c
		k = w
		goto b
	}
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[386])))
	gA = m.Env.PyDict_SetItem(m, c, gz, ak)
	a = m.M
	if gA < 0 {
		i = e
		j = c
		k = w
		goto b
	}
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[387])))
	gD = m.Env.PyDict_SetItem(m, c, gC, al)
	a = m.M
	if gD < 0 {
		i = e
		j = c
		k = w
		goto b
	}
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[388])))
	gG = m.Env.PyDict_SetItem(m, c, gF, am)
	a = m.M
	if gG < 0 {
		i = e
		j = c
		k = w
		goto b
	}
	gH = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[389])))
	gJ = m.Env.PyDict_SetItem(m, c, gI, e)
	a = m.M
	if gJ < 0 {
		i = e
		j = c
		k = w
		goto b
	}
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[390])))
	gM = m.Env.PyDict_SetItem(m, c, gL, N)
	a = m.M
	if gM < 0 {
		i = e
		j = c
		k = w
		goto b
	}
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[391])))
	gP = m.Env.PyDict_SetItem(m, c, gO, an)
	a = m.M
	if gP < 0 {
		i = e
		j = c
		k = w
		goto b
	}
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[392])))
	gS = m.Env.PyDict_SetItem(m, c, gR, O)
	a = m.M
	if gS < 0 {
		i = e
		j = c
		k = w
		goto b
	}
	gT = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[393])))
	gU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(gU)+76))
	if ek == 0 {
		goto ci
	}
	gV = m.T0[ek].(func(*base.Module, int32, int32, int32) int32)(m, h, ej, c)
	a = m.M
	el = gV
cj:
	if el < 0 {
		i = e
		j = c
		k = w
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < em {
		goto ai
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = en
	if en != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	eo = m.G5
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < ep {
		ad = e
		bo = eo
		goto g
	}
	eq = m.G5
	*(*int32)(unsafe.Add(a, uint32(eq))) = ep + 1
	ad = e
	bo = eq
	goto g
ci:
	gW = m.Env.PyObject_SetAttr(m, h, ej, c)
	a = m.M
	el = gW
	goto cj
}
func Fn11963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, e0, b, e1, aO, aP, bt, e2, e3, B, aj, e4, e5, e6, ak, bu int32
	var q, aQ, e7, bv, e8, bw, e9, al, fa, fb, fc, bx, by, fd, r, bz int32
	var bA, fe, ff, bB, bC, bD, bE, bF, am, bG, fg, bH, fh, aR, an, ao int32
	var ap, bI, aq, h, ab, aS, u, e, v, fi, fj, bJ, fk, aT, bK, aU int32
	var bL, bM, aV, ar, aW, bN, fl, fm, fn, bO, bP, bQ, bR, bS, bT, i int32
	var ac, bU, bV, y, fo, aX, C, fp, bW, aY, bX, aZ, bY, fq, D, l int32
	var n, bZ, fr, b0, fs, b1, ft, fu, E, b2, fv, fw, w, b3, b4, b5 int32
	var b6, z, fx, b7, b8, F, fy, b9, ca, cb, f, fz, cc, cd, G, ce int32
	var cf, cg, as, fA, ch, H, fB, at, a0, ci, cj, ck, cl, ad, R, cm int32
	var cn, co, c, cp, cq, cr, cs, ct, cu, cv, au, fC, a1, I, fD, cw int32
	var a2, cx, a3, cy, fE, J, o, p, cz, cA, cB, ae, fF, fG, s, cC int32
	var cD, cE, cF, fH, fI, fJ, fK, cG, cH, cI, cJ, av, cK, cL, cM, cN int32
	var cO, cP, fL, cQ, fM, cR, fN, cS, cT, cU, cV, cW, cX, S, T, U int32
	var V, fO, cY, fP, fQ, fR, cZ, fS, fT, fU, fV, t, c0, c1, c2, c3 int32
	var fW, fX, fY, fZ, f0, a4, c4, c5, f1, a5, c6, aw, c7, c8, c9, da int32
	var ax, db, dc, dd, de, df, dg, dh, di, dj, ay, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, f2, f3, dt, f4, f5, f6, f7, W, du, dv, dw, dx int32
	var dy, f8, f9, dz, dA, ga, gb, j, k, az, dB, dC, aA, dD, dE, dF int32
	var dG, aB, dH, dI, A, a6, dJ, X, dK, Y, dL, x, d, dM, gc, a7 int32
	var gd, af, dN, dO, ge, gf, gg, dP, g, gh, gi, gj, gk, dQ, gl, dR int32
	var a8, dS, a9, ba, dT, dU, bb, dV, gm, ag, dW, bc, bd, dX, gn, dY int32
	var be, Z, gp, gq, gr, aC, bf, dZ, bg, d0, gs, d1, bh, d2, gt, d3 int32
	var ah, bi, gu, aD, d4, d5, gv, gw, aE, d6, d7, d8, d9, ea, eb, bj int32
	var bk, ec, gx, ed, gy, gz, aa, bl, ee, ef, eg, eh, bm, ei, ej, bn int32
	var ek, el, em, aF, en, eo, ep, eq, er, es, et, bo, eu, aG, ev, ew int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, aH, aI, aJ, K, aK, eH int32
	var eI, eJ, eK, eL, eM, eN, aL, eO, eP, aM, eQ, eR, eS, bp, bq, br int32
	var L, N, O, eT, eU, P, Q, eV, eW, aN, eX, eY, eZ, ai int32
	var gA int64
	_, _, _ = e6, fc, gw
	bs = 0
	e0 = m.G0
	b = e0 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs
	e1 = m.G1
	gA = *(*int64)(unsafe.Add(a, uint32(e1)+uint32(_consts[394])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gA
	if l3 == bs {
		goto aa
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto b
	}
	if aO == 0 {
		goto aa
	}
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 35108
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 104833
	fa = m.G12
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, al+104287, b)
	a = m.M
b:
	eZ = m.G1
	Fn11626(m, eZ+35092, 1660, eZ+2932)
	a = m.M
	ai = 0
h:
	m.G0 = b + 80
	return ai
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	if r != 0 {
		goto aO
	}
	bz = 0
	eL = 1666
	eM = bz
	eN = bz
aP:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aL == 0 {
		goto l
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eO {
		goto l
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eP
	if eP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aM == 0 {
		goto m
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eQ {
		goto m
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eR
	if eR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	eS = m.G1
	Fn11626(m, eS+35092, eL, eS+2932)
	a = m.M
	bp = 0
	bq = eM
	br = eN
aQ:
	if br == 0 {
		P = bp
		Q = bq
		goto n
	}
	L = bp
	N = bq
	O = br
i:
	eT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eT {
		P = L
		Q = N
		goto n
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eU
	if eU != 0 {
		P = L
		Q = N
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = L
	Q = N
n:
	if Q == 0 {
		goto o
	}
	eV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eV {
		goto o
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eW
	if eW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN == 0 {
		ai = P
		goto h
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eX {
		ai = P
		goto h
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eY
	if eY != 0 {
		ai = P
		goto h
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ai = P
	goto h
aR:
	fd = m.Env.PyObject_GetAttr(m, q, bv)
	a = m.M
	r = fd
	goto ac
aS:
	if B == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bx {
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = by
	if by != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
p:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	e7 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[395])))
	e8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if bw == aQ {
		goto aR
	}
	e9 = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, q, bv)
	a = m.M
	r = e9
	goto ac
aa:
	if l2 != 1 {
		goto aN
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bu {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bu + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	q = ak
	goto p
ab:
	e2 = m.G1
	e3 = Fn11780(m, l3, l1+l2<<2, b+56, b+52, l2, aO, e2+35108)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if e3 < 0 {
		goto aS
	}
	if l2 != 0 {
		q = B
		goto p
	}
	if B != 0 {
		q = B
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 35108
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 104833
	e4 = m.G12
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, aj+104287, b+32)
	a = m.M
	goto b
aM:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bt {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bt + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	goto ab
aO:
	bA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fe = m.G32
	if bA == fe {
		goto aV
	}
	ff = m.G31
	if bA != ff {
		goto aW
	}
aV:
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if bB <= 1073741823 {
		goto aX
	}
	aq = 0
	h = r
	ab = 0
q:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	u = aS
	e = aS
	v = aq
j:
	if ab != 0 {
		goto aY
	}
	fi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fj = m.G32
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fi != fj {
		goto aZ
	}
	if bJ <= v {
		goto k
	}
	fk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(fk+v<<2)))
	bK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if bK < 1073741824 {
		bM = bK
		aV = aT
		goto ad
	}
	ar = aT
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	i = ar
	ac = v + 1
a0:
	if u == 0 {
		goto r
	}
	bU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bU {
		goto r
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bV
	if bV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aX = fo
a1:
	C = *(*int32)(unsafe.Add(a, uint32(aX)))
	if C == 0 {
		goto a2
	}
	fp = m.G5
	if C != fp {
		goto a3
	}
a2:
	bW = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if bW != 0 {
		aX = bW
		goto a1
	}
	aY = 0
	D = aY
	l = aY
	n = aY
a4:
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ + 1
a5:
	fr = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[396])))
	fs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if b1 == 0 {
		goto a6
	}
	ft = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, i, b0)
	a = m.M
	E = ft
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	if E != 0 {
		goto a8
	}
	j = e
	k = q
a:
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if az == 0 {
		goto s
	}
	dB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dB {
		goto s
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dC
	if dC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
s:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aA == 0 {
		goto t
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dD {
		goto t
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dE
	if dE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	if k == 0 {
		goto u
	}
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dF {
		goto u
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dG
	if dG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == 0 {
		goto v
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dH {
		goto v
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dI
	if dI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
v:
	A = *(*int32)(unsafe.Add(a, uint32(y)+88))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if A != 0 {
		goto a9
	}
	dJ = 0
	x = dJ
	d = dJ
w:
	dM = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[397])))
	a7 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[398])))
	gd = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gc, a7, gd)
	a = m.M
	if af == 0 {
		goto ba
	}
	dN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dN {
		g = af
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dN + 1
	g = af
af:
	if d == g {
		aD = 1
		goto x
	}
	gh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+84))
	if -1 < gi {
		goto y
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if gj&64 == 0 {
		goto y
	}
	gk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(gk)+84))
	if -1 < dQ {
		goto ag
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if gl&64 == 0 {
		goto ag
	}
	dR = 1
	if d == g {
		ag = dR
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if a8 == 0 {
		goto bb
	}
	dS = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if 1 <= dS {
		goto bc
	}
	dW = 0
bd:
	aD = dW
x:
	d4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d4 {
		goto ah
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d5
	if d5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	if A == 0 {
		goto ai
	}
	gv = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if gv == x {
		goto ai
	}
	gw = m.Env.PyException_SetTraceback(m, A, x)
	a = m.M
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(y)+88))
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = A
	if aE == 0 {
		goto z
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d6 {
		goto z
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d7
	if d7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
z:
	if d == 0 {
		goto A
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d8 {
		goto A
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d9
	if d9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if x == 0 {
		goto B
	}
	ea = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ea {
		goto B
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eb
	if eb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	if aD != 0 {
		goto be
	}
	bo = 1670
aj:
	eu = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = D
	if aG == 0 {
		goto C
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ev {
		goto C
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ew
	if ew != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
C:
	if l == 0 {
		goto D
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ex {
		goto D
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ey
	if ey != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	if n == 0 {
		goto E
	}
	ez = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ez {
		goto E
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eA
	if eA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	aH = bo
	aI = i
	aJ = j
	K = h
F:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aK == 0 {
		goto G
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eH {
		goto G
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eI
	if eI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
G:
	if K == 0 {
		goto H
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eJ {
		goto H
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eK
	if eK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	eL = aH
	eM = aJ
	eN = aI
	goto aP
ak:
	if 1073741823 < aR {
		aq = an
		h = ao
		ab = ap
		goto q
	}
	bI = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	if bI != 0 {
		aq = an
		h = ao
		ab = ap
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	aq = an
	h = ao
	ab = ap
	goto q
aW:
	bE = 0
	bF = 1666
	am = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if am != 0 {
		goto bf
	}
	bG = 0
	aH = bF
	aI = bG
	aJ = bE
	K = bG
	goto F
aX:
	bC = bB + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = bC
	bD = 0
	aR = bC
	an = bD
	ao = r
	ap = bD
	goto ak
bf:
	fg = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(fg)+112))
	if bH == 0 {
		aH = bF
		aI = 0
		aJ = bE
		K = am
		goto F
	}
	fh = *(*int32)(unsafe.Add(a, uint32(r)))
	aR = fh
	an = -1
	ao = am
	ap = bH
	goto ak
k:
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		goto al
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bP
	if bP != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
al:
	bQ = m.G5
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < bR {
		bT = bQ
		goto bg
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR + 1
	bT = bS
bg:
	bp = bT
	bq = e
	br = u
	goto aQ
aY:
	aW = m.T0[ab].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW
	if aW != 0 {
		i = aW
		ac = v
		goto a0
	}
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto k
	}
	fl = m.G23
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = Fn11666(m, bN, fm)
	a = m.M
	if fn != 0 {
		goto bh
	}
	aH = 1666
	aI = u
	aJ = e
	K = h
	goto F
ad:
	*(*int32)(unsafe.Add(a, uint32(aV))) = bM + 1
	ar = aV
	goto ae
aZ:
	if bJ <= v {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+16+v<<2)))
	bL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bL {
		ar = aU
		goto ae
	}
	bM = bL
	aV = aU
	goto ad
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
a3:
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bX {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bX + 1
bi:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bY {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bY + 1
bj:
	fq = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	D = C
	l = aZ
	n = fq
	goto a4
a6:
	fu = m.Env.PyObject_GetAttr(m, i, b0)
	a = m.M
	E = fu
	goto a7
c:
	if l == 0 {
		goto I
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eB {
		goto I
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eC
	if eC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	if D == 0 {
		goto J
	}
	eD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eD {
		goto J
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eE
	if eE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	if n == 0 {
		u = i
		e = c
		v = ac
		goto j
	}
	eF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eF {
		u = i
		e = c
		v = ac
		goto j
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eG
	if eG != 0 {
		u = i
		e = c
		v = ac
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	u = i
	e = c
	v = ac
	goto j
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	b2 = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	w = m.Env.PyObject_VectorcallMethod(m, fw, b+56, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	b3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b3 {
		goto am
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b4
	if b4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b5 {
		goto an
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b6
	if b6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
an:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if w == z {
		j = e
		k = z
		goto a
	}
	fx = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[401])))
	F = m.Env.X_PyType_Lookup(m, b7, b8)
	a = m.M
	if F == 0 {
		goto bk
	}
	fy = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fy)+136))
	if b9 != 0 {
		goto bl
	}
	ca = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ca {
		f = F
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ca + 1
	f = F
ao:
	fz = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[402])))
	G = m.Env.X_PyType_Lookup(m, cc, cd)
	a = m.M
	if G == 0 {
		goto bm
	}
	ce = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+136))
	if cf != 0 {
		goto bn
	}
	cg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cg {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cg + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	ch = ce
	H = G
bp:
	fB = m.G21
	if ch == fB {
		goto bq
	}
	ad = H
	R = 0
	cm = -2147483648
	cn = b + 60
br:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	c = Fn11635(m, ad, cn, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	if R == co {
		goto K
	}
	cp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cp {
		goto K
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cq
	if cq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
K:
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cr {
		goto ap
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cs
	if cs != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ap:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ct
	if c == ct {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cu {
		goto aq
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cv
	if cv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	au = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(au)+92))
	a1 = fC
bs:
	I = *(*int32)(unsafe.Add(a, uint32(a1)))
	if I == 0 {
		goto bt
	}
	fD = m.G5
	if I != fD {
		goto bu
	}
bt:
	cw = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if cw != 0 {
		a1 = cw
		goto bs
	}
	a2 = 0
	J = a2
	o = a2
	p = a2
bv:
	if e == 0 {
		goto M
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto M
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cA
	if cA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
bw:
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cB + 1
bx:
	ae = m.Env.PyLong_FromLong(m, int32(1048576))
	a = m.M
	if ae == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	s = m.Env.PyObject_VectorcallMethod(m, fG, b+56, int32(-2147483646), int32(0))
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		goto ar
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	if cD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cE {
		goto as
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cF
	if cF != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
as:
	if s == 0 {
		goto d
	}
	fH = m.G9
	if s == fH {
		goto at
	}
	fI = m.G10
	if s == fI {
		goto at
	}
	fJ = m.G5
	if s != fJ {
		goto bz
	}
at:
	fK = m.G9
	cH = base.B2i32(s == fK)
bA:
	cI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cI {
		goto au
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cJ
	if cJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
au:
	if cH != 0 {
		goto bw
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	if p == av {
		goto N
	}
	cK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cK {
		goto N
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cL
	if cL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	if J == 0 {
		goto O
	}
	cM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cM {
		goto O
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cN
	if cN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
O:
	if o == 0 {
		goto P
	}
	cO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cO {
		goto P
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cP
	if cP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	fL = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[404])))
	fM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fM)+64))
	if cR != 0 {
		goto bB
	}
	fN = m.Env.PyObject_Call(m, f, cQ, int32(0))
	a = m.M
	W = fN
av:
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < du {
		goto aw
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dv
	if dv != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	if W != 0 {
		goto bC
	}
	j = c
	k = 0
	goto a
bk:
	ga = m.G4
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	m.Env.PyErr_SetObject(m, gb, b8)
	a = m.M
	j = e
	k = z
	goto a
bl:
	cb = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, F, w, b7)
	a = m.M
	if cb == 0 {
		j = e
		k = z
		goto a
	}
	f = cb
	goto ao
L:
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dz {
		j = e
		k = z
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dA
	if dA != 0 {
		j = e
		k = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = e
	k = z
	goto a
bm:
	f8 = m.G4
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	m.Env.PyErr_SetObject(m, f9, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto L
bn:
	as = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, G, w, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	if as == 0 {
		goto L
	}
	fA = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ch = fA
	H = as
	goto bp
bq:
	at = *(*int32)(unsafe.Add(a, uint32(H)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ci {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ci + 1
bD:
	cj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cj {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cj + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	ck = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ck {
		goto ax
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cl
	if cl != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ax:
	ad = at
	R = a0
	cm = 1
	cn = b + 56
	goto br
bu:
	cx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cx {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cx + 1
bF:
	a3 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cy {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cy + 1
bG:
	fE = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	J = I
	o = fE
	p = a3
	goto bv
ay:
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	goto c
bB:
	f2 = m.G1
	f3 = m.Env.Py_EnterRecursiveCall(m, f2+11065)
	a = m.M
	if f3 != 0 {
		goto az
	}
	dt = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, f, cQ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dt != 0 {
		W = dt
		goto av
	}
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 != 0 {
		goto az
	}
	f5 = m.G1
	f6 = m.G19
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	m.Env.PyErr_SetString(m, f7, f5+43629)
	a = m.M
az:
	W = 0
	goto av
d:
	cX = m.G1
	Fn11626(m, cX+35092, 1671, cX+2932)
	a = m.M
	Fn11627(m, au, b+68, b+72, b+76)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if V == 0 {
		goto Q
	}
	fO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fO)+64))
	if cY != 0 {
		goto bH
	}
	fP = m.Env.PyObject_Call(m, f, V, int32(0))
	a = m.M
	t = fP
aA:
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c0 {
		goto aB
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c1
	if c1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	c2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c2 {
		goto aC
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c3
	if c3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aC:
	if t == 0 {
		goto Q
	}
	fW = m.G9
	if t == fW {
		goto aD
	}
	fX = m.G10
	if t == fX {
		goto aD
	}
	fY = m.G5
	if t != fY {
		goto bI
	}
aD:
	fZ = m.G9
	a4 = base.B2i32(t == fZ)
bJ:
	c4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c4 {
		goto aE
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c5
	if c5 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aE:
	if a4 < 0 {
		goto Q
	}
	if a4 != 0 {
		goto bK
	}
	f1 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11667(m, f1, S, T, U)
	a = m.M
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
Q:
	c6 = *(*int32)(unsafe.Add(a, uint32(au)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = J
	if aw == 0 {
		goto R
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c7 {
		goto R
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c8
	if c8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
R:
	if p == 0 {
		goto S
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c9 {
		goto S
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = da
	if da != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	ax = 0
	if o != 0 {
		goto bL
	}
	j = c
	k = ax
	goto a
aF:
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	goto d
bM:
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto d
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cV
	if cV != 0 {
		goto d
	}
	cW = s
	goto aF
by:
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cS {
		goto d
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cT
	if cT == 0 {
		cW = c
		goto aF
	}
	goto d
bz:
	cG = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if cG < 0 {
		goto bM
	}
	cH = cG
	goto bA
bL:
	dr = *(*int32)(unsafe.Add(a, uint32(o)))
	if dr <= 1073741823 {
		goto bN
	}
	j = c
	k = ax
	goto a
bK:
	if S == 0 {
		goto T
	}
	db = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < db {
		goto T
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dc
	if dc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
T:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dd
	if T == dd {
		goto U
	}
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < de {
		goto U
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = df
	if df != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
U:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dg
	if U == dg {
		goto V
	}
	dh = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dh {
		goto V
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = di
	if di != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
V:
	dj = *(*int32)(unsafe.Add(a, uint32(au)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = J
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dk
	if ay == dk {
		goto W
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dl {
		goto W
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dm
	if dm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
W:
	if p == 0 {
		goto X
	}
	dn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dn {
		goto X
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = do
	if do != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	if o == 0 {
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		goto c
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dq
	if dq == 0 {
		dy = o
		goto ay
	}
	goto c
bH:
	fQ = m.G1
	fR = m.Env.Py_EnterRecursiveCall(m, fQ+11065)
	a = m.M
	if fR != 0 {
		goto aG
	}
	cZ = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, f, V, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cZ != 0 {
		t = cZ
		goto aA
	}
	fS = m.Env.PyErr_Occurred(m)
	a = m.M
	if fS != 0 {
		goto aG
	}
	fT = m.G1
	fU = m.G19
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	m.Env.PyErr_SetString(m, fV, fT+43629)
	a = m.M
aG:
	t = 0
	goto aA
bI:
	f0 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	a4 = f0
	goto bJ
bN:
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ds
	if ds != 0 {
		j = c
		k = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = c
	k = ax
	goto a
bC:
	dw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dw {
		goto c
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dx
	if dx != 0 {
		goto c
	}
	dy = W
	goto ay
a9:
	X = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	dK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dK {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dK + 1
bO:
	Y = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	if Y == 0 {
		x = 0
		d = X
		goto w
	}
	dL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dL {
		x = Y
		d = X
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dL + 1
	x = Y
	d = X
	goto w
ba:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto bP
	}
	ge = m.G16
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, dO, gf)
	a = m.M
	if gg == 0 {
		goto bQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	dP = Fn11645(m, a7)
	a = m.M
	if dP != 0 {
		g = dP
		goto af
	}
bQ:
	bo = 1673
	goto aj
y:
	gu = m.Env.PyErr_GivenExceptionMatches(m, d, g)
	a = m.M
	aD = gu
	goto x
ag:
	if dQ&67108864 == 0 {
		goto y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= bc {
		goto bR
	}
	bi = 0
aH:
	aD = bi
	goto x
e:
	dW = ag
	goto bd
bb:
	bb = d
bS:
	if bb == 0 {
		goto bT
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if dV != g {
		bb = dV
		goto bS
	}
	ag = dR
	goto e
bc:
	a9 = a8 + 16
	ba = dS + -1
bU:
	dT = *(*int32)(unsafe.Add(a, uint32(a9)))
	dU = base.B2i32(dT == g)
	if dT == g {
		ag = dU
		goto e
	}
	if ba != 0 {
		a9 = a9 + 4
		ba = ba + -1
		goto bU
	}
	ag = dU
	goto e
bT:
	gm = m.G18
	ag = base.B2i32(g == gm)
	goto e
bR:
	bd = g + 16
	dX = bc
bV:
	gn = *(*int32)(unsafe.Add(a, uint32(bd)))
	if d == gn {
		goto bW
	}
	dY = dX + -1
	if dY != 0 {
		bd = bd + 4
		dX = dY
		goto bV
	}
	be = 0
bX:
	Z = *(*int32)(unsafe.Add(a, uint32(g+16+be<<2)))
	gp = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+84))
	if -1 < gq {
		goto f
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+87)))
	if gr&64 == 0 {
		goto f
	}
	aC = 1
	if d == Z {
		ah = aC
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bf == 0 {
		goto bY
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if dZ < 1 {
		goto f
	}
	bg = bf + 16
	d0 = dZ
bZ:
	gs = *(*int32)(unsafe.Add(a, uint32(bg)))
	if gs == Z {
		ah = aC
		goto g
	}
	d1 = d0 + -1
	if d1 == 0 {
		goto f
	}
	bg = bg + 4
	d0 = d1
	goto bZ
bW:
	bi = 1
	goto aH
g:
	bi = ah
	goto aH
b0:
	ah = 0
	goto g
f:
	d3 = be + 1
	if d3 != bc {
		be = d3
		goto bX
	}
	goto b0
bY:
	bh = d
b1:
	if bh == 0 {
		goto b2
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bh)+128))
	if d2 != Z {
		bh = d2
		goto b1
	}
	ah = aC
	goto g
b2:
	gt = m.G18
	if Z == gt {
		ah = aC
		goto g
	}
	goto f
be:
	bk = m.G1
	Fn11626(m, bk+35092, 1670, bk+2932)
	a = m.M
	Fn11627(m, y, b+68, b+72, b+76)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[396])))
	gx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if ed == 0 {
		goto b3
	}
	gy = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, i, ec)
	a = m.M
	aa = gy
b4:
	if aa != 0 {
		goto b5
	}
	bo = 1674
	goto aj
b3:
	gz = m.Env.PyObject_GetAttr(m, i, ec)
	a = m.M
	aa = gz
	goto b4
b5:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ee = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ee {
		goto aI
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ef
	if ef != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eg {
		goto aJ
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eh
	if eh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aJ:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ei = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ei {
		goto aK
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ej
	if ej != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ek = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ek {
		goto aL
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = el
	if el != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aL:
	em = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = D
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = en
	if aF == en {
		goto Y
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eo {
		goto Y
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ep
	if ep != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Y:
	if l == 0 {
		goto Z
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eq {
		goto Z
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = er
	if er != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	if n == 0 {
		L = aa
		N = j
		O = i
		goto i
	}
	es = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < es {
		L = aa
		N = j
		O = i
		goto i
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = et
	if et != 0 {
		L = aa
		N = j
		O = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	L = aa
	N = j
	O = i
	goto i
}
