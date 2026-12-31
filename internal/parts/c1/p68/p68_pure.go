//go:build !arm64 && !amd64

package p68

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p67"
	"unsafe"
)

func Fn1025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cg, fF, d, fG, bv, bw, ch, bx, fH, fI, aa, a6, fJ, fK, fL, a7 int32
	var ci, by, cj, fM, bz, fN, aw, ck, a8, fO, fP, fQ, cl, cm, cn, fR int32
	var fS, fT, co, a9, f, ba, fU, cp, fV, bA, fW, ax, cq, cr, fX, fY int32
	var fZ, cs, J, bB, W, ct, f0, bC, f1, ay, cu, cv, f2, f3, f4, cw int32
	var bb, ab, cx, f5, n, cy, cz, cA, cB, cC, f6, f7, cD, cE, cF, cG int32
	var cH, bc, cI, f8, cJ, f9, bd, bD, be, bf, cK, bg, e, az, bE, cL int32
	var bh, bi, c, bj, ac, G, ga, gb, cM, gc, bF, cN, bG, cO, bH, cP int32
	var bI, cQ, cR, gd, ge, gf, cS, cT, cU, gg, bJ, gh, aA, cV, cW, gi int32
	var gj, gk, cX, H, cY, cZ, c0, gl, gm, gn, gp, gq, gr, gs, aB, gt int32
	var gu, bK, bL, c1, c2, c3, c4, c5, am, aC, c6, an, c7, c8, c9, da int32
	var db, dc, dd, de, gv, df, gw, dg, gx, gy, bM, dh, di, aD, b, dj int32
	var dk, gz, dl, gA, dm, gB, gC, g, aE, gD, aF, gE, gF, bN, gG, gH int32
	var gI, dn, K, gJ, gK, gL, gM, gN, bO, do, dp, dq, gO, aG, dr, ds int32
	var gP, dt, gQ, du, gR, gS, h, gT, aH, gU, gV, bP, gW, gX, gY, dv int32
	var L, gZ, g0, g1, g2, g3, bQ, dw, dx, dy, g4, aI, dz, dA, g5, g6 int32
	var g7, g8, dB, dC, dD, X, g9, dE, ha, dF, hb, hc, i, dG, dH, hd int32
	var aJ, he, hf, bR, hg, hh, hi, dI, N, hj, hk, hl, hm, hn, bS, dJ int32
	var dK, ho, aK, dL, dM, dN, hp, bT, hq, aL, dO, dP, hr, hs, ht, dQ int32
	var v, dR, dS, dT, dU, dV, hu, hv, aM, hw, hx, bU, bV, dW, dX, dY int32
	var dZ, aN, d0, ao, d1, ap, d2, d3, d4, d5, d6, d7, hy, d8, d9, ea int32
	var hz, bW, hA, aO, eb, ec, hB, hC, hD, ed, ad, aP, ee, ef, hE, eg int32
	var hF, eh, hG, hH, j, hI, aQ, hJ, hK, bX, hL, hM, hN, ei, O, hO int32
	var hP, hQ, hR, hS, bY, ej, ek, hT, aR, el, em, hU, hV, hW, hX, en int32
	var eo, ep, aS, Y, hY, eq, hZ, er, h0, h1, k, es, et, h2, aT, h3 int32
	var h4, bZ, h5, h6, h7, eu, P, h8, h9, ia, ib, ic, b0, ev, ew, id int32
	var aU, ex, ey, ez, ie, b1, ig, aV, eA, eB, ih, ii, ij, eC, o, eD int32
	var eE, b2, eF, eG, bk, ik, il, aW, im, in, b3, b4, eH, eI, eJ, eK int32
	var aX, eL, aq, eM, w, eN, eO, eP, eQ, eR, eS, io, ip, eT, bl, eU int32
	var iq, eV, ir, is, it, eW, bm, eX, eY, eZ, e0, iu, iv, e1, bn, e2 int32
	var e3, iw, e4, ix, iy, iz, b5, bo, e5, e6, e7, iA, b6, iB, bp, e8 int32
	var e9, aY, fa, fb, fc, fd, fe, ff, b7, b8, b9, ca, iC, iD, iE, iF int32
	var iG, fg, fh, fi, fj, cb, cc, cd, ce, fk, Q, I, R, S, T, U int32
	var fl, fm, p, q, r, s, t, fn, fo, ar, as, at, au, x, y, z int32
	var A, B, C, u, D, E, F, l, fp, fq, fr, fs, bq, br, bs, bt int32
	var ft, fu, ae, af, ag, av, ah, fv, cf, aZ, a0, a1, a2, a3, fw, fx int32
	var ai, aj, ak, al, fy, fz, fA, fB, V, Z, bu, fC, fD, fE, a4, a5 int32
	var iH int64
	_, _, _, _ = fL, fQ, gq, iG
	cg = 0
	fF = m.G0
	d = fF - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = cg
	fG = m.G1
	iH = *(*int64)(unsafe.Add(a, uint32(fG)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = iH
	if l3 == cg {
		goto M
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bv < 0 {
		goto f
	}
	if bv == 0 {
		goto M
	}
	switch l2 {
	case 0:
		goto N
	case 1:
		goto aY
	default:
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a8 + 8958
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a8 + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a8 + 107136
	fO = m.G16
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, a8+106516, d+32)
	a = m.M
f:
	fE = m.G1
	Fn780(m, fE+8779, 639, fE+2244)
	a = m.M
	a4 = d
	a5 = 0
k:
	m.G0 = a4 + 96
	return a5
i:
	bu = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if bu == 0 {
		a4 = V
		a5 = Z
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fC {
		a4 = V
		a5 = Z
		goto k
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fD
	if fD != 0 {
		a4 = V
		a5 = Z
		goto k
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	a4 = V
	a5 = Z
	goto k
l:
	if al == 0 {
		goto z
	}
	fy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fy {
		goto z
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fz
	if fz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
z:
	if ai == 0 {
		V = aj
		Z = ak
		goto i
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fA {
		V = aj
		Z = ak
		goto i
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fB
	if fB != 0 {
		V = aj
		Z = ak
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	V = aj
	Z = ak
	goto i
A:
	fw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fw {
		ai = aZ
		aj = a0
		ak = a1
		al = a3
		goto l
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fx
	if fx != 0 {
		ai = aZ
		aj = a0
		ak = a1
		al = a3
		goto l
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	ai = aZ
	aj = a0
	ak = a1
	al = a3
	goto l
g:
	fv = m.G1
	Fn780(m, fv+8779, av, fv+2244)
	a = m.M
	cf = 0
	if ag == cf {
		ai = ae
		aj = af
		ak = cf
		al = ah
		goto l
	}
	aZ = ae
	a0 = af
	a1 = cf
	a2 = ag
	a3 = ah
	goto A
O:
	ft = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ft {
		ae = bq
		af = d
		ag = f
		av = bs
		ah = bt
		goto g
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fu
	if fu != 0 {
		ae = bq
		af = d
		ag = f
		av = bs
		ah = bt
		goto g
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	ae = bq
	af = d
	ag = f
	av = bs
	ah = bt
	goto g
b:
	fp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fp {
		goto P
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fq
	if fq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	if l == 0 {
		goto B
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fr {
		goto B
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fs
	if fs != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if D == 0 {
		ae = C
		af = d
		ag = f
		av = E
		ah = F
		goto g
	}
	bq = C
	br = D
	bs = E
	bt = F
	goto O
a:
	C = x
	u = y
	D = 0
	E = z
	F = A
	l = B
	goto b
j:
	if as != 0 {
		goto a0
	}
	ae = ar
	af = d
	ag = f
	av = au
	ah = at
	goto g
c:
	fn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fn {
		ar = p
		as = q
		at = s
		au = t
		goto j
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fo
	if fo != 0 {
		ar = p
		as = q
		at = s
		au = t
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	ar = p
	as = q
	at = s
	au = t
	goto j
d:
	fl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fl {
		goto Q
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fm
	if fm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	if S == 0 {
		ar = Q
		as = R
		at = T
		au = U
		goto j
	}
	p = Q
	q = R
	r = S
	s = T
	t = U
	goto c
C:
	fk = m.G1
	Fn780(m, fk+8779, cc, fk+2244)
	a = m.M
	aZ = cb
	a0 = d
	a1 = 0
	a2 = cd
	a3 = ce
	goto A
R:
	fj = 0
	cb = fj
	cc = 643
	cd = f
	ce = fj
	goto C
S:
	fi = 0
	p = fi
	q = fi
	r = W
	s = J
	t = 645
	goto c
T:
	Q = b
	I = fg
	R = e
	S = 0
	T = c
	U = fh
	goto d
U:
	x = b
	y = e
	z = 650
	A = c
	B = 0
	goto a
D:
	iC = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = iC
	iD = m.G1
	iE = m.G16
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_Format(m, iF, iD+71579, d)
	a = m.M
	C = b
	u = e
	D = b7
	E = b8
	F = c
	l = b9
	goto b
V:
	b7 = dR
	b8 = 650
	b9 = v
	ca = dS
	goto D
W:
	x = b
	y = e
	z = ff
	A = c
	B = 0
	goto a
X:
	x = b
	y = e
	z = 651
	A = c
	B = aE
	goto a
Y:
	x = b
	y = e
	z = 652
	A = c
	B = fe
	goto a
Z:
	C = b
	u = e
	D = aS
	E = 654
	F = c
	l = 0
	goto b
aa:
	x = b
	y = e
	z = 656
	A = c
	B = fd
	goto a
ab:
	fc = m.G1
	Fn780(m, fc+8779, 642, fc+2244)
	a = m.M
	V = d
	Z = 0
	goto i
E:
	f = m.Env.PyList_New(m, int32(1))
	a = m.M
	if f != 0 {
		goto a1
	}
	ba = 0
	Q = ba
	I = a9
	R = ba
	S = ba
	T = ba
	U = 642
	goto d
a2:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto a3
	}
	fR = m.G20
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, cn, fS)
	a = m.M
	if fT == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	co = Fn783(m, bz)
	a = m.M
	if co == 0 {
		goto ab
	}
	a9 = co
	goto E
a4:
	if aa == 0 {
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cl {
		goto f
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cm
	if cm != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto f
F:
	cj = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[1])))
	bz = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[2])))
	fN = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, fM, bz, fN)
	a = m.M
	if aw == 0 {
		goto a2
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ck {
		a9 = aw
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ck + 1
	a9 = aw
	goto E
M:
	if l2 != 1 {
		goto aZ
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ci {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ci + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = a7
	by = a7
	goto F
N:
	bx = 0
	fH = m.G1
	fI = Fn927(m, l3, l1+l2<<2, d+88, bx, d+84, l2, bv, fH+8958, bx)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if fI < bx {
		goto a4
	}
	if l2 != 0 {
		by = aa
		goto F
	}
	if aa != 0 {
		by = aa
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = a6 + 8958
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = a6 + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = a6 + 107136
	fJ = m.G16
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, a6+106516, d+64)
	a = m.M
	goto f
aY:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ch {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ch + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = bw
	goto N
a1:
	fU = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(fU))) = a9
	cp = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[1])))
	bA = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[2])))
	fW = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, fV, bA, fW)
	a = m.M
	if ax == 0 {
		goto a7
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cq {
		J = ax
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cq + 1
	J = ax
ac:
	bB = 0
	W = Fn948(m, by, bB, bB)
	a = m.M
	if W != 0 {
		goto a8
	}
	cb = bB
	cc = 645
	cd = f
	ce = J
	goto C
a7:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto a9
	}
	fX = m.G20
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, cr, fY)
	a = m.M
	if fZ == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	cs = Fn783(m, bA)
	a = m.M
	if cs == 0 {
		goto R
	}
	J = cs
	goto ac
a8:
	ct = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[1])))
	bC = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[2])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bC, f1)
	a = m.M
	if ay == 0 {
		goto ba
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cu {
		bb = ay
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cu + 1
	bb = ay
ad:
	ab = m.Env.PyList_New(m, int32(1))
	a = m.M
	if ab != 0 {
		goto bb
	}
	cx = 0
	Q = cx
	I = bb
	R = cx
	S = W
	T = J
	U = 645
	goto d
ba:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto bc
	}
	f2 = m.G20
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, cv, f3)
	a = m.M
	if f4 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cw = Fn783(m, bC)
	a = m.M
	if cw == 0 {
		goto S
	}
	bb = cw
	goto ad
bb:
	f5 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(f5))) = bb
	n = m.Env.PyNumber_Add(m, W, ab)
	a = m.M
	if n == 0 {
		p = 0
		q = ab
		r = W
		s = J
		t = 645
		goto c
	}
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto ae
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ae:
	cA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cA {
		goto af
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cB
	if cB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
af:
	cC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f6 = m.G11
	if cC == f6 {
		goto bd
	}
	f7 = m.G13
	if cC != f7 {
		goto be
	}
bd:
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	if cD <= 1073741823 {
		goto bf
	}
	bg = 0
	e = n
	az = 0
G:
	bE = d + 92
	cL = 0
	bh = bg
	bi = cL
	c = J
	bj = cL
H:
	ac = bh
	G = bi
bg:
	if az != 0 {
		goto bh
	}
	ga = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gb = m.G11
	cM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ga != gb {
		goto bi
	}
	if cM <= ac {
		goto m
	}
	gc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(gc+ac<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(bF)))
	if cN < 1073741824 {
		bH = bF
		cP = cN
		goto ag
	}
	bI = bF
ah:
	aD = ac + 1
	b = bI
bj:
	if G == 0 {
		goto I
	}
	dj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dj {
		goto I
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dk
	if dk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	gz = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[3])))
	gA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if dm == 0 {
		goto bk
	}
	gB = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, b, dl)
	a = m.M
	g = gB
bl:
	aE = 0
	if g != 0 {
		goto bm
	}
	x = b
	y = e
	z = 646
	A = c
	B = aE
	goto a
ai:
	if 1073741823 < bD {
		bg = bd
		e = be
		az = bf
		goto G
	}
	cK = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cK
	if cK != 0 {
		bg = bd
		e = be
		az = bf
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bg = bd
	e = be
	az = bf
	goto G
be:
	cG = 0
	cH = 645
	bc = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if bc != 0 {
		goto bn
	}
	cI = 0
	Q = cI
	I = n
	R = cI
	S = cG
	T = J
	U = cH
	goto d
bf:
	cE = cD + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = cE
	cF = 0
	bd = cF
	bD = cE
	be = n
	bf = cF
	goto ai
bn:
	f8 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(f8)+112))
	if cJ == 0 {
		Q = 0
		I = n
		R = bc
		S = cG
		T = J
		U = cH
		goto d
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(n)))
	bd = -1
	bD = f9
	be = bc
	bf = cJ
	goto ai
bo:
	if bj == 0 {
		goto e
	}
	gP = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[3])))
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if du == 0 {
		goto bp
	}
	gR = m.T0[du].(func(*base.Module, int32, int32) int32)(m, b, dt)
	a = m.M
	h = gR
bq:
	if h != 0 {
		goto br
	}
	x = b
	y = e
	z = 648
	A = c
	B = aE
	goto a
m:
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		goto aj
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	cU = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[1])))
	bJ = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[4])))
	gh = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, gg, bJ, gh)
	a = m.M
	if aA == 0 {
		goto bs
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cV {
		H = aA
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cV + 1
	H = aA
ak:
	cY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+56))
	if cZ == 0 {
		goto bt
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	if c0 != 0 {
		goto bu
	}
bt:
	gl = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = gl
	gm = m.G1
	gn = m.G16
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_Format(m, gp, gm+71579, d+16)
	a = m.M
bv:
	bq = G
	br = H
	bs = 659
	bt = c
	goto O
bh:
	cQ = m.T0[az].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if cQ != 0 {
		aD = ac
		b = cQ
		goto bj
	}
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto m
	}
	gd = m.G15
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = Fn804(m, cR, ge)
	a = m.M
	if gf != 0 {
		goto bw
	}
	x = G
	y = e
	z = 645
	A = c
	B = 0
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(bH))) = cP + 1
	bI = bH
	goto ah
bi:
	if cM <= ac {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e+16+ac<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cO {
		bI = bG
		goto ah
	}
	bH = bG
	cP = cO
	goto ag
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
al:
	ae = G
	af = d
	ag = f
	av = 659
	ah = c
	goto g
bs:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bx
	}
	gi = m.G20
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, cW, gj)
	a = m.M
	if gk == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	cX = Fn783(m, bJ)
	a = m.M
	if cX == 0 {
		goto al
	}
	H = cX
	goto ak
by:
	gt = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gu = m.G32
	if gt == gu {
		goto bz
	}
	c5 = -2147483647
	am = 0
	aC = H
	c6 = bE
bA:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aB
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = am
	an = Fn772(m, aC, c6, c5)
	a = m.M
	if am == 0 {
		goto J
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c7 {
		goto J
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c8
	if c8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
J:
	c9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c9 {
		goto am
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = da
	if da != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
am:
	db = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < db {
		goto an
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dc
	if dc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
an:
	if an != 0 {
		goto bB
	}
	dh = 659
	di = f
bC:
	cb = G
	cc = dh
	cd = di
	ce = c
	goto C
bu:
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[5])))
	aB = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, f, gs)
	a = m.M
	if aB != 0 {
		goto by
	}
	goto bv
bz:
	bK = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(H)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < c1 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = c1 + 1
bD:
	c2 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < c2 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = c2 + 1
bE:
	c3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c3 {
		goto ao
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c4
	if c4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ao:
	c5 = 2
	am = bL
	aC = bK
	c6 = d + 88
	goto bA
bB:
	dd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dd {
		goto ap
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = de
	if de != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	gv = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[6])))
	gw = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gw)+72))
	if dg == 0 {
		goto bF
	}
	gx = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, an, df)
	a = m.M
	bM = gx
bG:
	if bM == 0 {
		goto bH
	}
	aZ = G
	a0 = d
	a1 = bM
	a2 = an
	a3 = c
	goto A
bF:
	gy = m.Env.PyObject_GetAttr(m, an, df)
	a = m.M
	bM = gy
	goto bG
bH:
	dh = 660
	di = an
	goto bC
bk:
	gC = m.Env.PyObject_GetAttr(m, b, dl)
	a = m.M
	g = gC
	goto bl
bm:
	gD = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[7])))
	gE = m.G5
	if aF != gE {
		goto bI
	}
	gF = m.G5
	if g != gF {
		goto n
	}
	aG = 1
o:
	dr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dr {
		goto aq
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ds
	if ds != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	if aG != 0 {
		ac = aD
		G = b
		goto bg
	}
	goto bo
bJ:
	gO = m.Env.PyUnicode_Equal(m, g, aF)
	a = m.M
	aG = base.B2i32(gO != 0)
	goto o
n:
	dn = 646
	K = m.Env.PyObject_RichCompare(m, g, aF, int32(2))
	a = m.M
	if K == 0 {
		fg = g
		fh = dn
		goto T
	}
	gJ = m.G26
	if K == gJ {
		goto ar
	}
	gK = m.G14
	if K == gK {
		goto ar
	}
	gL = m.G5
	if K != gL {
		goto bK
	}
ar:
	gM = m.G26
	bO = base.B2i32(K == gM)
bL:
	do = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < do {
		goto as
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dp
	if dp != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
as:
	dq = 0
	if dq <= bO {
		aG = bO
		goto o
	}
	Q = b
	I = g
	R = e
	S = dq
	T = c
	U = dn
	goto d
bI:
	bN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gG = m.G25
	if bN == gG {
		goto n
	}
	gH = m.G27
	if bN != gH {
		goto bM
	}
	if g != aF {
		goto n
	}
	aG = 1
	goto o
bM:
	gI = m.G33
	if bN != gI {
		goto n
	}
	if g != aF {
		goto bJ
	}
	aG = 1
	goto o
bK:
	gN = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	bO = gN
	goto bL
e:
	ea = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[1])))
	bW = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[4])))
	hA = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, hz, bW, hA)
	a = m.M
	if aO == 0 {
		goto bN
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eb {
		ad = aO
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = eb + 1
	ad = aO
at:
	aP = m.Env.PyObject_IsInstance(m, b, ad)
	a = m.M
	if aP != -1 {
		goto bO
	}
	p = b
	q = e
	r = ad
	s = c
	t = 651
	goto c
bp:
	gS = m.Env.PyObject_GetAttr(m, b, dt)
	a = m.M
	h = gS
	goto bq
br:
	gT = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[8])))
	gU = m.G5
	if aH != gU {
		goto bP
	}
	gV = m.G5
	if h != gV {
		goto p
	}
	aI = 1
q:
	dz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dz {
		goto au
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dA
	if dA != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
au:
	if aI == 0 {
		goto e
	}
	g5 = m.G26
	if c == g5 {
		goto av
	}
	g6 = m.G14
	if c == g6 {
		goto av
	}
	g7 = m.G5
	if c != g7 {
		goto bQ
	}
av:
	g8 = m.G26
	dD = base.B2i32(c == g8)
bR:
	if dD == 0 {
		goto e
	}
	X = Fn948(m, c, -1, 1)
	a = m.M
	if X != 0 {
		goto bS
	}
	x = b
	y = e
	z = 649
	A = c
	B = aE
	goto a
bT:
	g4 = m.Env.PyUnicode_Equal(m, h, aH)
	a = m.M
	aI = base.B2i32(g4 != 0)
	goto q
p:
	dv = 648
	L = m.Env.PyObject_RichCompare(m, h, aH, int32(2))
	a = m.M
	if L == 0 {
		fg = h
		fh = dv
		goto T
	}
	gZ = m.G26
	if L == gZ {
		goto aw
	}
	g0 = m.G14
	if L == g0 {
		goto aw
	}
	g1 = m.G5
	if L != g1 {
		goto bU
	}
aw:
	g2 = m.G26
	bQ = base.B2i32(L == g2)
bV:
	dw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dw {
		goto ax
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dx
	if dx != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ax:
	dy = 0
	if dy <= bQ {
		aI = bQ
		goto q
	}
	Q = b
	I = h
	R = e
	S = dy
	T = c
	U = dv
	goto d
bP:
	bP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gW = m.G25
	if bP == gW {
		goto p
	}
	gX = m.G27
	if bP != gX {
		goto bW
	}
	if h != aH {
		goto p
	}
	aI = 1
	goto q
bW:
	gY = m.G33
	if bP != gY {
		goto p
	}
	if h != aH {
		goto bT
	}
	aI = 1
	goto q
bU:
	g3 = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	bQ = g3
	goto bV
bQ:
	dB = 0
	dC = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dB <= dC {
		dD = dC
		goto bR
	}
	C = b
	u = e
	D = dB
	E = 648
	F = c
	l = 0
	goto b
bS:
	g9 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[3])))
	ha = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if dF == 0 {
		goto bX
	}
	hb = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, X, dE)
	a = m.M
	i = hb
bY:
	if i != 0 {
		goto bZ
	}
	Q = b
	I = X
	R = e
	S = 0
	T = c
	U = 649
	goto d
bX:
	hc = m.Env.PyObject_GetAttr(m, X, dE)
	a = m.M
	i = hc
	goto bY
bZ:
	dG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dG {
		goto ay
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dH
	if dH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ay:
	hd = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[7])))
	he = m.G5
	if aJ != he {
		goto b0
	}
	hf = m.G5
	if i != hf {
		goto r
	}
	aK = 1
s:
	dL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dL {
		goto az
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dM
	if dM != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	if aK == 0 {
		goto e
	}
	dN = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[1])))
	bT = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[4])))
	hq = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, hp, bT, hq)
	a = m.M
	if aL == 0 {
		goto b1
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dO {
		v = aL
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dO + 1
	v = aL
aA:
	dR = 0
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+56))
	if dT == dR {
		goto V
	}
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	if dU == 0 {
		goto V
	}
	dV = 650
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[9])))
	aM = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, c, hv)
	a = m.M
	if aM != 0 {
		goto b2
	}
	C = b
	u = e
	D = 0
	E = dV
	F = c
	l = v
	goto b
b3:
	ho = m.Env.PyUnicode_Equal(m, i, aJ)
	a = m.M
	aK = base.B2i32(ho != 0)
	goto s
r:
	dI = 649
	N = m.Env.PyObject_RichCompare(m, i, aJ, int32(2))
	a = m.M
	if N != 0 {
		goto b4
	}
	p = b
	q = e
	r = i
	s = c
	t = dI
	goto c
b0:
	bR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hg = m.G25
	if bR == hg {
		goto r
	}
	hh = m.G27
	if bR != hh {
		goto b5
	}
	if i != aJ {
		goto r
	}
	aK = 1
	goto s
b5:
	hi = m.G33
	if bR != hi {
		goto r
	}
	if i != aJ {
		goto b3
	}
	aK = 1
	goto s
b4:
	hj = m.G26
	if N == hj {
		goto aB
	}
	hk = m.G14
	if N == hk {
		goto aB
	}
	hl = m.G5
	if N != hl {
		goto b6
	}
aB:
	hm = m.G26
	bS = base.B2i32(N == hm)
b7:
	dJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dJ {
		goto aC
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dK
	if dK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aC:
	if 0 <= bS {
		aK = bS
		goto s
	}
	p = b
	q = e
	r = i
	s = c
	t = dI
	goto c
b6:
	hn = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	bS = hn
	goto b7
b1:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto b8
	}
	hr = m.G20
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_GivenExceptionMatches(m, dP, hs)
	a = m.M
	if ht == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	dQ = Fn783(m, bT)
	a = m.M
	if dQ == 0 {
		goto U
	}
	v = dQ
	goto aA
b2:
	hw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hx = m.G32
	if hw == hx {
		goto b9
	}
	aN = v
	d0 = -2147483647
	ao = 0
	d1 = bE
ca:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ao
	ap = Fn772(m, aN, d1, d0)
	a = m.M
	if ao == 0 {
		goto K
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d2 {
		goto K
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = d3
	if d3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
K:
	d4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d4 {
		goto aD
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d5
	if d5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aD:
	d6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d6 {
		goto aE
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = d7
	if d7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aE:
	if ap == 0 {
		ff = dV
		goto W
	}
	hy = Fn1016(m, f, -1, ap, 1)
	a = m.M
	if 0 <= hy {
		goto cb
	}
	p = b
	q = e
	r = ap
	s = c
	t = 650
	goto c
b9:
	bU = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dW {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dW + 1
cc:
	dX = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dX {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dX + 1
cd:
	dY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dY {
		goto aF
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dZ
	if dZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aF:
	aN = bU
	d0 = 2
	ao = bV
	d1 = d + 88
	goto ca
cb:
	d8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d8 {
		goto e
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d9
	if d9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto e
bN:
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec == 0 {
		goto ce
	}
	hB = m.G20
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_GivenExceptionMatches(m, ec, hC)
	a = m.M
	if hD == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	ed = Fn783(m, bW)
	a = m.M
	if ed == 0 {
		goto X
	}
	ad = ed
	goto at
bO:
	ee = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ee {
		goto aG
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ef
	if ef != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aG:
	if aP == 0 {
		goto t
	}
	hE = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[3])))
	hF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if eh == 0 {
		goto cf
	}
	hG = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, c, eg)
	a = m.M
	j = hG
cg:
	if j == 0 {
		fe = aE
		goto Y
	}
	hI = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[8])))
	hJ = m.G5
	if aQ != hJ {
		goto ch
	}
	hK = m.G5
	if j != hK {
		goto u
	}
	aR = 1
v:
	el = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < el {
		goto aH
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = em
	if em != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aH:
	if aR == 0 {
		goto t
	}
	hU = m.G26
	if b == hU {
		goto aI
	}
	hV = m.G14
	if b == hV {
		goto aI
	}
	hW = m.G5
	if b != hW {
		goto ci
	}
aI:
	hX = m.G26
	ep = base.B2i32(b == hX)
cj:
	if ep == 0 {
		goto t
	}
	aS = 0
	Y = Fn948(m, b, aS, aS)
	a = m.M
	if Y != 0 {
		goto ck
	}
	C = b
	u = e
	D = aS
	E = 653
	F = c
	l = 0
	goto b
aJ:
	if b6 == 0 {
		goto cl
	}
	iB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(iB+b6<<2+-4)))
	e8 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < e8 {
		aY = bp
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = e8 + 1
	aY = bp
aK:
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fa {
		bh = aD
		bi = b
		c = aY
		bj = aP
		goto H
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fb
	if fb != 0 {
		bh = aD
		bi = b
		c = aY
		bj = aP
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bh = aD
	bi = b
	c = aY
	bj = aP
	goto H
h:
	iA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b6 = iA
	goto aJ
aL:
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
	goto h
t:
	iu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iv = m.G11
	if iu != iv {
		goto cm
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if e1 <= bn {
		goto aM
	}
	if bn <= e1>>1 {
		goto aM
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e2 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e2 + 1
cn:
	e3 = bn + 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = e3
	iw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(iw+bn<<2))) = b
	b6 = e3
	goto aJ
cf:
	hH = m.Env.PyObject_GetAttr(m, c, eg)
	a = m.M
	j = hH
	goto cg
co:
	hT = m.Env.PyUnicode_Equal(m, j, aQ)
	a = m.M
	aR = base.B2i32(hT != 0)
	goto v
u:
	ei = 652
	O = m.Env.PyObject_RichCompare(m, j, aQ, int32(2))
	a = m.M
	if O != 0 {
		goto cp
	}
	p = b
	q = e
	r = j
	s = c
	t = ei
	goto c
ch:
	bX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hL = m.G25
	if bX == hL {
		goto u
	}
	hM = m.G27
	if bX != hM {
		goto cq
	}
	if j != aQ {
		goto u
	}
	aR = 1
	goto v
cq:
	hN = m.G33
	if bX != hN {
		goto u
	}
	if j != aQ {
		goto co
	}
	aR = 1
	goto v
cp:
	hO = m.G26
	if O == hO {
		goto aN
	}
	hP = m.G14
	if O == hP {
		goto aN
	}
	hQ = m.G5
	if O != hQ {
		goto cr
	}
aN:
	hR = m.G26
	bY = base.B2i32(O == hR)
cs:
	ej = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ej {
		goto aO
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ek
	if ek != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aO:
	if 0 <= bY {
		aR = bY
		goto v
	}
	p = b
	q = e
	r = j
	s = c
	t = ei
	goto c
cr:
	hS = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	bY = hS
	goto cs
ci:
	en = 0
	eo = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if eo < en {
		fe = en
		goto Y
	}
	ep = eo
	goto cj
ck:
	hY = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[3])))
	hZ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	er = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if er == 0 {
		goto ct
	}
	h0 = m.T0[er].(func(*base.Module, int32, int32) int32)(m, Y, eq)
	a = m.M
	k = h0
cu:
	if k != 0 {
		goto cv
	}
	p = b
	q = e
	r = Y
	s = c
	t = 653
	goto c
ct:
	h1 = m.Env.PyObject_GetAttr(m, Y, eq)
	a = m.M
	k = h1
	goto cu
cv:
	es = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < es {
		goto aP
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = et
	if et != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aP:
	h2 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[7])))
	h3 = m.G5
	if aT != h3 {
		goto cw
	}
	h4 = m.G5
	if k != h4 {
		goto w
	}
	aU = 1
x:
	ex = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ex {
		goto aQ
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ey
	if ey != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aQ:
	if aU == 0 {
		goto t
	}
	ez = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[1])))
	b1 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[4])))
	ig = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, ie, b1, ig)
	a = m.M
	if aV == 0 {
		goto cx
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eA {
		o = aV
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eA + 1
	o = aV
aR:
	eD = 654
	eE = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(b2)+56))
	if eF != 0 {
		goto cy
	}
	b7 = o
	b8 = eD
	b9 = eE
	ca = b2
	goto D
cz:
	id = m.Env.PyUnicode_Equal(m, k, aT)
	a = m.M
	aU = base.B2i32(id != 0)
	goto x
w:
	eu = 653
	P = m.Env.PyObject_RichCompare(m, k, aT, int32(2))
	a = m.M
	if P == 0 {
		C = b
		u = e
		D = aS
		E = eu
		F = c
		l = k
		goto b
	}
	h8 = m.G26
	if P == h8 {
		goto aS
	}
	h9 = m.G14
	if P == h9 {
		goto aS
	}
	ia = m.G5
	if P != ia {
		goto cA
	}
aS:
	ib = m.G26
	b0 = base.B2i32(P == ib)
cB:
	ev = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ev {
		goto aT
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ew
	if ew != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aT:
	if 0 <= b0 {
		aU = b0
		goto x
	}
	x = b
	y = e
	z = eu
	A = c
	B = k
	goto a
cw:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h5 = m.G25
	if bZ == h5 {
		goto w
	}
	h6 = m.G27
	if bZ != h6 {
		goto cC
	}
	if k != aT {
		goto w
	}
	aU = 1
	goto x
cC:
	h7 = m.G33
	if bZ != h7 {
		goto w
	}
	if k != aT {
		goto cz
	}
	aU = 1
	goto x
cA:
	ic = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	b0 = ic
	goto cB
cx:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto cD
	}
	ih = m.G20
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_GivenExceptionMatches(m, eB, ii)
	a = m.M
	if ij == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	eC = Fn783(m, b1)
	a = m.M
	if eC == 0 {
		goto Z
	}
	o = eC
	goto aR
cy:
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	if eG == 0 {
		b7 = o
		b8 = eD
		b9 = eE
		ca = b2
		goto D
	}
	bk = 654
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[10])))
	aW = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, b, il)
	a = m.M
	if aW == 0 {
		C = b
		u = e
		D = o
		E = bk
		F = c
		l = 0
		goto b
	}
	im = *(*int32)(unsafe.Add(a, uint32(o)+4))
	in = m.G32
	if im == in {
		goto cE
	}
	aX = o
	eL = -2147483647
	aq = 0
	eM = bE
cF:
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aW
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = aq
	w = Fn772(m, aX, eM, eL)
	a = m.M
	if aq == 0 {
		goto L
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eN {
		goto L
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eO
	if eO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
L:
	eP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eP {
		goto aU
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eQ
	if eQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aU:
	eR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eR {
		goto aV
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eS
	if eS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aV:
	if w == 0 {
		ff = bk
		goto W
	}
	io = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ip = m.G11
	if io != ip {
		goto cG
	}
	eT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eT <= bl {
		goto aW
	}
	if bl <= eT>>1 {
		goto aW
	}
	eU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eU {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eU + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bl + 1
	iq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(iq+bl<<2))) = w
y:
	eZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eZ {
		goto h
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e0
	if e0 == 0 {
		e7 = w
		goto aL
	}
	goto h
cE:
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < eH {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eH + 1
cI:
	eI = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < eI {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = eI + 1
cJ:
	eJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eJ {
		goto aX
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eK
	if eK != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aX:
	aX = b3
	eL = 2
	aq = b4
	eM = d + 88
	goto cF
cG:
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = f
	eW = 0
	bm = m.Env.PyObject_VectorcallMethod(m, it, d+88, int32(-2147483646), eW)
	a = m.M
	if bm != 0 {
		goto cK
	}
	C = b
	u = e
	D = eW
	E = bk
	F = c
	l = w
	goto b
aW:
	eV = 0
	ir = m.Env.PyList_Append(m, f, w)
	a = m.M
	if eV <= ir {
		goto y
	}
	C = b
	u = e
	D = eV
	E = bk
	F = c
	l = w
	goto b
cK:
	eX = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eX {
		goto y
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eY
	if eY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto y
cm:
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = f
	b5 = 0
	bo = m.Env.PyObject_VectorcallMethod(m, iz, d+88, int32(-2147483646), b5)
	a = m.M
	if bo == b5 {
		fd = b5
		goto aa
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < e5 {
		goto h
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = e6
	if e6 != 0 {
		goto h
	}
	e7 = bo
	goto aL
aM:
	e4 = 0
	ix = m.Env.PyList_Append(m, f, b)
	a = m.M
	if e4 <= ix {
		goto h
	}
	fd = e4
	goto aa
cl:
	e9 = Fn951(m, f, -1)
	a = m.M
	if e9 != 0 {
		aY = e9
		goto aK
	}
	ar = b
	as = e
	at = c
	au = 657
	goto j
a0:
	x = ar
	y = as
	z = au
	A = at
	B = 0
	goto a
}
func Fn1084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, cf, b, cg, ac, ad, at, ae, ch, ci, r, S, cj, ck, cl, T int32
	var au, c, av, aw, cm, af, cn, D, ax, U, co, cp, cq, ay, az, aA int32
	var cr, cs, ct, aB, g, cu, cv, ag, ah, aC, aD, aE, aF, E, aG, w int32
	var aH, d, aI, aJ, aK, aL, cw, cx, cy, cz, aM, aN, aO, cA, cB, k int32
	var cC, aP, cD, aQ, cE, cF, e, aR, aS, cG, x, aT, cH, cI, l, aU int32
	var aV, aW, cJ, cK, cL, cM, F, G, aX, aY, ai, aj, aZ, a0, s, H int32
	var V, W, I, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, cN, cO int32
	var f, bc, bd, J, be, bf, ak, cP, K, bg, L, bh, bi, cQ, t, bj int32
	var bk, bl, bm, bn, cR, al, cS, N, bo, bp, cT, cU, cV, bq, h, cW int32
	var cX, am, an, br, bs, bt, bu, O, y, bv, bw, cY, cZ, u, bx, by int32
	var bz, bA, bB, bC, bD, c0, ao, c1, P, bE, bF, c2, c3, c4, bG, i int32
	var c5, c6, ap, aq, bH, bI, bJ, bK, z, Q, bL, bM, X, bN, bO, bP int32
	var bQ, bR, bS, Y, bT, bU, bV, c7, c8, c9, da, Z, ar, bW, bX, aa int32
	var bY, bZ, db, dc, dd, de, df, b0, n, o, p, b1, b2, b3, j, b4 int32
	var b5, A, B, C, b6, b7, b8, b9, v, q, ca, cb, ab, cc, cd, ce int32
	var R int32
	var dg int64
	_, _, _, _ = cl, cq, da, df
	as = 0
	cf = m.G0
	b = cf - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	cg = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dg
	if l3 == as {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto c
	}
	if ac == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 6759
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 107136
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, U+106516, b+32)
	a = m.M
c:
	ce = m.G1
	Fn780(m, ce+6732, 1228, ce+2244)
	a = m.M
	R = 0
e:
	m.G0 = b + 112
	return R
d:
	ca = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ca {
		goto r
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cb
	if cb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ab == 0 {
		R = q
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		R = q
		goto e
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd != 0 {
		R = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	R = q
	goto e
f:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if A == 0 {
		v = B
		q = C
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b8 {
		v = B
		q = C
		goto d
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b9
	if b9 != 0 {
		v = B
		q = C
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = B
	q = C
	goto d
a:
	b4 = m.G1
	Fn780(m, b4+6732, j, b4+2244)
	a = m.M
	b5 = 0
	A = b5
	B = c
	C = b5
	goto f
t:
	if aO != 0 {
		goto V
	}
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[14])))
	k = Fn769(m, cB)
	a = m.M
	if k != 0 {
		goto W
	}
	j = 1236
	goto a
g:
	aN = m.G1
	Fn780(m, aN+6732, 1234, aN+2244)
	a = m.M
	v = c
	q = 0
	goto d
h:
	cu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cv = m.G32
	if cu == cv {
		goto X
	}
	E = g
	aG = b + 100
	w = 0
	aH = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = w
	d = Fn772(m, E, aG, aH)
	a = m.M
	if w == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	aK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	if d == 0 {
		goto g
	}
	cw = m.G26
	if d == cw {
		goto v
	}
	cx = m.G14
	if d == cx {
		goto v
	}
	cy = m.G5
	if d != cy {
		goto Z
	}
v:
	cz = m.G26
	aO = base.B2i32(d == cz)
	goto t
aa:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ab
	}
	cr = m.G20
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aA, cs)
	a = m.M
	if ct == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aB = Fn783(m, af)
	a = m.M
	if aB == 0 {
		goto g
	}
	g = aB
	goto h
ac:
	if r == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
j:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
ad:
	aw = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[1])))
	af = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[13])))
	cn = *(*int32)(unsafe.Add(a, uint32(af)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cm, af, cn)
	a = m.M
	if D == 0 {
		goto aa
	}
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ax {
		g = D
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ax + 1
	g = D
	goto h
p:
	if l2 != 1 {
		goto U
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	c = T
	goto j
q:
	ae = 0
	ch = m.G1
	ci = Fn927(m, l3, l1+l2<<2, b+96, ae, b+92, l2, ac, ch+6759, ae)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ci < ae {
		goto ac
	}
	if l2 != 0 {
		c = r
		goto j
	}
	if r != 0 {
		c = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S + 6759
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S + 107136
	cj = m.G16
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, S+106516, b+64)
	a = m.M
	goto c
T:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = at + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	goto q
X:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	E = ag
	aG = b + 96
	w = ah
	aH = 2
	goto Y
Z:
	aM = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aM {
		aO = aM
		goto t
	}
	j = 1235
	goto a
x:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	j = b3
	goto a
b:
	b1 = m.G1
	Fn780(m, b1+6732, p, b1+2244)
	a = m.M
	A = n
	B = o
	C = 0
	goto f
k:
	n = f
	o = t
	p = 1240
	goto b
y:
	n = u
	o = t
	p = b0
	goto b
l:
	b0 = 1241
	goto y
z:
	db = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = db
	dc = m.G1
	dd = m.G16
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, dc+71579, b+16)
	a = m.M
	n = f
	o = c
	p = J
	goto b
A:
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		j = aa
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bZ
	if bZ == 0 {
		b2 = e
		b3 = aa
		goto x
	}
	j = aa
	goto a
B:
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bW {
		goto C
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bX
	if bX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
C:
	if e == 0 {
		j = ar
		goto a
	}
	aa = ar
	goto A
ai:
	bV = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bV + 29334
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c7
	c8 = m.G16
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, bV+28825, b)
	a = m.M
	Z = l
	ar = 1237
	goto B
V:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
aj:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bb
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	f = m.Env.PyObject_VectorcallMethod(m, cO, b+96, int32(-2147483647), bb)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	if f != 0 {
		goto ak
	}
	n = 0
	o = c
	p = 1238
	goto b
W:
	cC = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[16])))
	cD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cD)+72))
	if aQ == 0 {
		goto al
	}
	cE = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, k, aP)
	a = m.M
	e = cE
am:
	if e != 0 {
		goto an
	}
	Z = k
	ar = 1236
	goto B
al:
	cF = m.Env.PyObject_GetAttr(m, k, aP)
	a = m.M
	e = cF
	goto am
an:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cG = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[17])))
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aT + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	l = m.Env.PyObject_VectorcallMethod(m, cI, b+96, int32(-2147483646), int32(0))
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	if l == 0 {
		aa = 1237
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cJ = m.G33
	if aW == cJ {
		goto ap
	}
	cK = m.G5
	if l != cK {
		goto ai
	}
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cM = m.G32
	if cL == cM {
		goto aq
	}
	s = e
	H = 0
	V = b + 100
	W = -2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l
	I = Fn772(m, s, V, W)
	a = m.M
	Fn746(m, H)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	a5 = 1236
	if I == 0 {
		j = a5
		goto a
	}
	a6 = 0
	Fn815(m, I, a6, a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		j = a5
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	a9 = 1236
	if a8 != 0 {
		j = a9
		goto a
	}
	b2 = I
	b3 = a9
	goto x
aq:
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	G = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aX + 1
ar:
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aY + 1
as:
	ai = 2
	aj = b + 96
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		s = F
		H = G
		V = aj
		W = ai
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		s = F
		H = G
		V = aj
		W = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	s = F
	H = G
	V = aj
	W = ai
	goto m
ak:
	J = 1239
	be = m.Env.PyObject_Size(m, f)
	a = m.M
	if be == -1 {
		n = f
		o = c
		p = J
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bf)+56))
	if ak == 0 {
		goto z
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if cP == 0 {
		goto z
	}
	K = m.Env.PyLong_FromSsize_t(m, be)
	a = m.M
	if K == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	bg = m.G5
	L = m.Env.PySlice_New(m, K, bg, bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	if L == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	t = m.T0[cQ].(func(*base.Module, int32, int32) int32)(m, c, L)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	if t == 0 {
		n = f
		o = c
		p = J
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	bn = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[1])))
	al = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[19])))
	cS = *(*int32)(unsafe.Add(a, uint32(al)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, cR, al, cS)
	a = m.M
	if N == 0 {
		goto at
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		h = N
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bo + 1
	h = N
L:
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cX = m.G32
	if cW == cX {
		goto au
	}
	O = h
	y = 0
	bv = b + 100
	bw = -2147483646
av:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = y
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	u = Fn772(m, O, bv, bw)
	a = m.M
	if y == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	if u == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto N
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	bD = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[1])))
	ao = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[21])))
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, c0, ao, c1)
	a = m.M
	if P == 0 {
		goto aw
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		i = P
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bE + 1
	i = P
O:
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c6 = m.G32
	if c5 == c6 {
		goto ax
	}
	z = 0
	Q = i
	bL = b + 100
	bM = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	X = Fn772(m, Q, bL, bM)
	a = m.M
	if z == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto P
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
P:
	if X == 0 {
		goto l
	}
	bR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Q:
	Y = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Y != 0 {
		goto az
	}
	b0 = 1242
	goto y
at:
	bp = m.Env.PyErr_Occurred(m)
	a = m.M
	if bp == 0 {
		goto aA
	}
	cT = m.G20
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, bp, cU)
	a = m.M
	if cV == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	bq = Fn783(m, al)
	a = m.M
	if bq == 0 {
		goto k
	}
	h = bq
	goto L
au:
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	br = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < br {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = br + 1
aB:
	bs = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bs {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bs + 1
aC:
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	O = am
	y = an
	bv = b + 96
	bw = 3
	goto av
aw:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto aD
	}
	c2 = m.G20
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_GivenExceptionMatches(m, bF, c3)
	a = m.M
	if c4 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	bG = Fn783(m, ao)
	a = m.M
	if bG == 0 {
		goto l
	}
	i = bG
	goto O
ax:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bH {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bH + 1
aE:
	bI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bI {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bI + 1
aF:
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto S
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bK
	if bK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	z = aq
	Q = ap
	bL = b + 96
	bM = 2
	goto ay
az:
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bT + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = u
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bU + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = t
	A = u
	B = t
	C = Y
	goto f
}
func Fn1094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cp, gy, b, gz, bq, br, cq, bs, gA, gB, D, bb, gC, gD, gE, bc int32
	var cr, i, cs, bt, E, ct, bd, gF, gG, gH, cu, cv, cw, gI, bu, gJ int32
	var an, cx, cy, gK, gL, gM, cz, F, cA, cB, cC, cD, cE, cF, cG, gN int32
	var bv, gO, ao, cH, cI, gP, gQ, gR, cJ, u, gS, gT, bw, bx, cK, cL int32
	var cM, cN, ap, cO, aa, cP, n, cQ, cR, cS, cT, cU, gU, gV, cV, cW int32
	var be, cX, gW, cY, by, cZ, c0, aq, gX, gY, gZ, g0, bz, c1, c2, c3 int32
	var g1, g2, g3, bf, c4, bA, c5, bB, c6, c7, ar, as, c8, c9, p, da int32
	var db, g4, bC, G, at, dc, g5, g6, dd, de, df, dg, dh, au, av, di int32
	var dj, dk, dl, dm, c, d, g7, g8, g9, ha, dn, do, dp, hb, hc, y int32
	var hd, dq, he, dr, hf, hg, v, ds, dt, hh, hi, bD, bE, du, dv, dw int32
	var dx, bF, aw, dy, dz, hj, hk, ax, dA, dB, dC, bG, dD, dE, dF, bH int32
	var dG, ay, l, hl, dH, bI, hm, hn, ho, hp, az, bJ, dI, dJ, hq, dK int32
	var hr, hs, ht, hu, hv, dL, hw, dM, hx, aA, dN, hy, dO, aB, dP, dQ int32
	var dR, hz, bK, hA, aC, dS, dT, hB, hC, hD, dU, bL, H, dV, hE, bM int32
	var hF, aD, dW, dX, hG, hH, hI, dY, I, dZ, d0, d1, d2, d3, d4, hJ int32
	var hK, z, hL, d5, hM, d6, hN, hO, s, d7, d8, hP, ab, d9, hQ, hR int32
	var ea, A, eb, ec, ed, hS, hT, ee, hU, hV, hW, hX, hY, hZ, bN, bO int32
	var ef, eg, eh, ei, bP, ej, ek, aE, aF, el, em, en, eo, ep, bQ, eq int32
	var er, es, et, eu, ev, h0, bR, h1, aG, ew, ex, h2, h3, h4, ey, w int32
	var h5, h6, bS, bT, ez, eA, eB, eC, ac, aH, eD, eE, j, eF, eG, eH int32
	var eI, eJ, h7, h8, eK, eL, bg, eM, h9, eN, bU, eO, eP, aI, ia, ib int32
	var ic, id, bV, eQ, eR, eS, ie, ig, ih, bh, eT, bW, eU, eV, eW, bX int32
	var aJ, aK, eX, eY, q, eZ, e0, ii, bY, B, aL, ij, ik, e1, e2, e3 int32
	var e4, e5, J, K, e6, e7, e8, e9, fa, fb, fc, il, fd, fe, im, in int32
	var io, x, ip, iq, bZ, b0, ff, fg, fh, fi, ad, fj, aM, fk, k, fl int32
	var fm, fn, fo, fp, ir, is, fq, fr, bi, fs, it, ft, b1, fu, fv, aN int32
	var iu, iv, iw, ix, b2, fw, fx, fy, iy, iz, iA, bj, fz, b3, fA, fB int32
	var fC, b4, aO, aP, fD, fE, r, fF, fG, iB, b5, C, aQ, fH, iC, iD int32
	var fI, fJ, fK, fL, fM, L, N, fN, fO, fP, fQ, o, t, iE, O, fR int32
	var iF, fS, fT, fU, iG, iH, iI, iJ, iK, iL, iM, iN, fV, fW, bk, fX int32
	var fY, fZ, f0, f1, f2, f3, iO, f4, f5, iP, iQ, iR, ae, af, ag, bl int32
	var bm, bn, bo, f6, f7, f8, iS, f9, ga, iT, iU, iV, b6, b7, gb, gc int32
	var gd, b8, b9, ca, cb, cc, ge, P, aR, aS, aT, aU, aV, aW, gf, gg int32
	var cd, ce, cf, cg, ch, ci, ah, ai, aj, ak, al, am, gh, gi, Q, R int32
	var S, T, U, aX, aY, aZ, a0, a1, gj, gk, a2, a3, a4, a5, cj, V int32
	var W, X, Y, Z, gl, gm, ck, cl, cm, cn, co, e, f, g, h, gn int32
	var a6, a7, a8, a9, gp, gq, gr, gs, gt, gu, bp, gv, gw, gx, ba int32
	var iW int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = gE, gH, g0, g3, hX, id, ih, io, ix, iA, iK, iR, iV
	cp = 0
	gy = m.G0
	b = gy - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cp
	gz = m.G1
	iW = *(*int64)(unsafe.Add(a, uint32(gz)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = iW
	if l3 == cp {
		goto B
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bq < 0 {
		goto b
	}
	if bq == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 1
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bd + 74430
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bd + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bd + 107136
	gF = m.G16
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, bd+106516, b+176)
	a = m.M
b:
	gx = m.G1
	Fn780(m, gx+74403, 1413, gx+2244)
	a = m.M
	ba = 0
f:
	m.G0 = b + 240
	return ba
D:
	if a8 == 0 {
		goto p
	}
	gp = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gp {
		goto p
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gq
	if gq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
p:
	if a6 == 0 {
		goto q
	}
	gr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gr {
		goto q
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gs
	if gs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
q:
	if a7 == 0 {
		goto r
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gt {
		goto r
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gu
	if gu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
r:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bp == 0 {
		ba = a9
		goto f
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gv {
		ba = a9
		goto f
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gw
	if gw != 0 {
		ba = a9
		goto f
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	ba = a9
	goto f
a:
	gn = m.G1
	Fn780(m, gn+74403, h, gn+2244)
	a = m.M
	a6 = e
	a7 = f
	a8 = g
	a9 = bt
	goto D
aO:
	cw = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[1])))
	bu = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[22])))
	gJ = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gI, bu, gJ)
	a = m.M
	if an == 0 {
		goto aP
	}
	cx = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cx {
		F = an
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cx + 1
	F = an
E:
	cA = 0
	cB = m.Env.PySequence_Contains(m, F, E)
	a = m.M
	if cA <= cB {
		goto aQ
	}
	b8 = E
	b9 = i
	ca = F
	cb = cA
	cc = 1429
F:
	ge = 0
	P = b8
	aR = b9
	aS = ca
	aT = cb
	aU = cc
	aV = ge
	aW = ge
g:
	gf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gf {
		goto G
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gg
	if gg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	cd = aS
	ce = aR
	cf = aV
	cg = aT
	ch = aU
	ci = aW
aR:
	if cd == 0 {
		Q = ce
		R = cf
		S = cg
		T = ch
		U = ci
		goto c
	}
	ah = cd
	ai = ce
	aj = cf
	ak = cg
	al = ch
	am = ci
s:
	gh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gh {
		Q = ai
		R = aj
		S = ak
		T = al
		U = am
		goto c
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gi
	if gi != 0 {
		Q = ai
		R = aj
		S = ak
		T = al
		U = am
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	Q = ai
	R = aj
	S = ak
	T = al
	U = am
c:
	if U == 0 {
		a2 = Q
		a3 = R
		a4 = S
		a5 = T
		goto t
	}
	aX = Q
	aY = R
	aZ = S
	a0 = T
	a1 = U
H:
	gj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gj {
		a2 = aX
		a3 = aY
		a4 = aZ
		a5 = a0
		goto t
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gk
	if gk != 0 {
		a2 = aX
		a3 = aY
		a4 = aZ
		a5 = a0
		goto t
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	a2 = aX
	a3 = aY
	a4 = aZ
	a5 = a0
t:
	cj = 0
	if a3 == cj {
		e = cj
		f = a2
		g = a4
		h = a5
		goto a
	}
	V = cj
	W = a2
	X = a3
	Y = a4
	Z = a5
h:
	gl = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gl {
		e = V
		f = W
		g = Y
		h = Z
		goto a
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gm
	if gm != 0 {
		e = V
		f = W
		g = Y
		h = Z
		goto a
	}
	ck = V
	cl = W
	cm = X
	cn = Y
	co = Z
I:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	e = ck
	f = cl
	g = cn
	h = co
	goto a
aS:
	if D == 0 {
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cu {
		goto b
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cv
	if cv != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto b
u:
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cs + 1
aT:
	bt = 0
	E = Fn948(m, i, bt, bt)
	a = m.M
	if E != 0 {
		goto aO
	}
	ct = 0
	e = ct
	f = i
	g = ct
	h = 1429
	goto a
B:
	if l2 != 1 {
		goto aN
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	cr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cr {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cr + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bc
	i = bc
	goto u
C:
	bs = 0
	gA = m.G1
	gB = Fn927(m, l3, l1+l2<<2, b+232, bs, b+228, l2, bq, gA+74430, bs)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if gB < bs {
		goto aS
	}
	if l2 != 0 {
		i = D
		goto u
	}
	if D != 0 {
		i = D
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+224))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 1
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bb + 74430
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bb + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bb + 107136
	gC = m.G16
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, bb+106516, b+208)
	a = m.M
	goto b
aM:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	cq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cq {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cq + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = br
	goto C
J:
	gd = 0
	b8 = E
	b9 = i
	ca = gd
	cb = gd
	cc = 1429
	goto F
aP:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto aW
	}
	gK = m.G20
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_GivenExceptionMatches(m, cy, gL)
	a = m.M
	if gM == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	cz = Fn783(m, bu)
	a = m.M
	if cz == 0 {
		goto J
	}
	F = cz
	goto E
aQ:
	cC = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cC {
		goto K
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cD
	if cD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
K:
	cE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cE {
		goto L
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cF
	if cF != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	if cB != 1 {
		goto aX
	}
	cG = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[1])))
	bv = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[25])))
	gO = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gN, bv, gO)
	a = m.M
	if ao == 0 {
		goto aY
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cH {
		u = ao
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cH + 1
	u = ao
M:
	gS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gT = m.G32
	if gS == gT {
		goto aZ
	}
	ap = u
	cO = b + 236
	aa = 0
	cP = -2147483647
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aa
	n = Fn772(m, ap, cO, cP)
	a = m.M
	if aa == 0 {
		goto v
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cQ {
		goto v
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cR
	if cR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
v:
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cS {
		goto N
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cT
	if cT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
N:
	if n == 0 {
		goto w
	}
	cU = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gU = m.G13
	if cU == gU {
		goto a1
	}
	gV = m.G11
	if cU != gV {
		goto a2
	}
	cV = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cV != 2 {
		aq = cV
		goto O
	}
	cW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	be = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cX {
		cY = cW
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cX + 1
	gW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cY = gW
a3:
	by = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(by)))
	if cZ <= 1073741823 {
		bB = by
		c6 = cZ
		c7 = be
		goto P
	}
	ar = by
	as = be
Q:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		au = ar
		av = as
		goto i
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c9
	if c9 == 0 {
		df = ar
		dg = n
		dh = as
		goto R
	}
	au = ar
	av = as
i:
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < di {
		goto S
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dj
	if dj != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	c = au
	d = av
T:
	g7 = m.G26
	if c == g7 {
		goto U
	}
	g8 = m.G14
	if c == g8 {
		goto U
	}
	g9 = m.G5
	if c != g9 {
		goto a4
	}
U:
	ha = m.G26
	dp = base.B2i32(c == ha)
a5:
	if dp != 0 {
		goto a6
	}
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[14])))
	y = Fn769(m, hc)
	a = m.M
	if y != 0 {
		goto a7
	}
	e = 0
	f = c
	g = d
	h = 1434
	goto a
w:
	gc = 0
	e = gc
	f = i
	g = gc
	h = 1430
	goto a
x:
	gb = 0
	ah = n
	ai = i
	aj = b6
	ak = gb
	al = b7
	am = gb
	goto s
V:
	f7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f7 {
		goto W
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f8
	if f8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
W:
	iS = Fn1035(m)
	a = m.M
	if iS != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = f6
	f9 = m.G1
	if G != 0 {
		goto a9
	}
	ga = 29060
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f9 + ga
	iT = m.G34
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, f9+55638, b+160)
	a = m.M
a8:
	Q = i
	R = 0
	S = 0
	T = 1430
	U = G
	goto c
aX:
	dk = m.G5
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < dl {
		c = i
		d = dk
		goto T
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = dl + 1
	c = i
	d = dm
	goto T
aY:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto bb
	}
	gP = m.G20
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_GivenExceptionMatches(m, cI, gQ)
	a = m.M
	if gR == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cJ = Fn783(m, bv)
	a = m.M
	if cJ == 0 {
		goto w
	}
	u = cJ
	goto M
aZ:
	bw = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cK {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cK + 1
bc:
	cL = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cL {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cL + 1
bd:
	cM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cM {
		goto X
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cN
	if cN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	ap = bw
	cO = b + 232
	aa = bx
	cP = 2
	goto a0
R:
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	au = df
	av = dh
	goto i
be:
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < da {
		goto Y
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = db
	if db != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	g4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(g4)+112))
	G = m.T0[bC].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if G != 0 {
		goto bf
	}
	f6 = 0
	goto V
Z:
	b6 = 0
	b7 = 1430
	goto x
a2:
	p = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if p != 0 {
		goto be
	}
	goto Z
P:
	*(*int32)(unsafe.Add(a, uint32(bB))) = c6 + 1
	ar = bB
	as = c7
	goto Q
bg:
	bf = *(*int32)(unsafe.Add(a, uint32(n)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c4 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c4 + 1
bh:
	bA = *(*int32)(unsafe.Add(a, uint32(n)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741824 <= c5 {
		ar = bA
		as = bf
		goto Q
	}
	bB = bA
	c6 = c5
	c7 = bf
	goto P
O:
	if aq < 3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	gX = m.G1
	gY = m.G34
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_Format(m, gZ, gX+106600, b+128)
	a = m.M
	goto Z
a1:
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if c0 == 2 {
		goto bg
	}
	aq = c0
	goto O
bi:
	bz = 0
	c1 = 1430
	if aq < bz {
		b6 = bz
		b7 = c1
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aq
	c2 = m.G1
	if aq == 1 {
		goto bj
	}
	c3 = 29060
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c2 + c3
	g1 = m.G34
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, c2+55638, b+144)
	a = m.M
	b6 = bz
	b7 = c1
	goto x
bj:
	c3 = 107136
	goto bk
bf:
	at = m.T0[bC].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if at == 0 {
		f6 = 1
		goto V
	}
	dc = 0
	g5 = m.T0[bC].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	g6 = Fn1038(m, g5, 2)
	a = m.M
	if !(dc <= g6) {
		P = at
		aR = i
		aS = 0
		aT = dc
		aU = 1430
		aV = p
		aW = G
		goto g
	}
	dd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dd {
		au = at
		av = G
		goto i
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = de
	if de != 0 {
		au = at
		av = G
		goto i
	}
	df = at
	dg = p
	dh = G
	goto R
a4:
	dn = 0
	do = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dn <= do {
		dp = do
		goto a5
	}
	e = dn
	f = c
	g = d
	h = 1433
	goto a
a6:
	ay = 0
	l = Fn948(m, c, ay, ay)
	a = m.M
	if l != 0 {
		goto bl
	}
	e = ay
	f = c
	g = d
	h = 1436
	goto a
a7:
	hd = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[16])))
	he = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if dr == 0 {
		goto bm
	}
	hf = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, y, dq)
	a = m.M
	v = hf
bn:
	if v != 0 {
		goto bo
	}
	aX = c
	aY = 0
	aZ = d
	a0 = 1434
	a1 = y
	goto H
bm:
	hg = m.Env.PyObject_GetAttr(m, y, dq)
	a = m.M
	v = hg
	goto bn
bo:
	ds = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ds {
		goto aa
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dt
	if dt != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aa:
	hh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hi = m.G32
	if hh == hi {
		goto bp
	}
	bF = 0
	aw = v
	dy = b + 236
	dz = -2147483647
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bF
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = hk
	ax = Fn772(m, aw, dy, dz)
	a = m.M
	Fn746(m, bF)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dA {
		goto ab
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dB
	if dB != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ab:
	dC = 1434
	bG = 0
	if ax == bG {
		e = bG
		f = c
		g = d
		h = dC
		goto a
	}
	dD = 0
	Fn815(m, ax, dD, dD)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dE {
		e = bG
		f = c
		g = d
		h = dC
		goto a
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dF
	bH = 0
	dG = 1434
	if dF == bH {
		ck = bH
		cl = c
		cm = ax
		cn = d
		co = dG
		goto I
	}
	e = bH
	f = c
	g = d
	h = dG
	goto a
bp:
	bD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+12))
	du = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < du {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = du + 1
br:
	dv = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dv {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dv + 1
bs:
	dw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dw {
		goto ac
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dx
	if dx != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	bF = bE
	aw = bD
	dy = b + 232
	dz = 2
	goto bq
bl:
	hl = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[23])))
	if l == dH {
		goto ad
	}
	bI = 0
	hm = m.G5
	if l == hm {
		aB = bI
		goto j
	}
	hn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ho = m.G33
	if hn != ho {
		goto bt
	}
	hp = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hp != 1 {
		aB = bI
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bJ = az & 32
	dI = int32(uint32(az)>>2) & 7
	if dI == 1 {
		goto bu
	}
	if dI != 2 {
		goto bv
	}
	if bJ == 0 {
		goto bw
	}
	if az&64 != 0 {
		goto bx
	}
	dJ = 28
by:
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(l+dJ))))
	aA = hq
k:
	if aA == 34 {
		goto ad
	}
	aB = bI
j:
	dP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dP {
		goto ae
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dQ
	if dQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	if aB == 0 {
		goto bz
	}
	dR = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[1])))
	bK = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[27])))
	hA = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hz, bK, hA)
	a = m.M
	if aC == 0 {
		goto bA
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dS {
		x = aC
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dS + 1
	x = aC
af:
	ip = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iq = m.G32
	if ip == iq {
		goto bB
	}
	ad = 0
	fj = b + 236
	aM = x
	fk = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ad
	k = Fn772(m, aM, fj, fk)
	a = m.M
	if ad == 0 {
		goto y
	}
	fl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fl {
		goto y
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fm
	if fm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	fn = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fn {
		goto ag
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fo
	if fo != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ag:
	if k != 0 {
		goto bD
	}
	e = 0
	f = c
	g = d
	h = 1437
	goto a
ad:
	aB = 1
	goto j
bt:
	dN = 0
	hy = m.Env.PyObject_RichCompare(m, l, dH, int32(2))
	a = m.M
	dO = Fn963(m, hy)
	a = m.M
	if dN <= dO {
		aB = dO
		goto j
	}
	cd = l
	ce = c
	cf = 0
	cg = d
	ch = 1436
	ci = dN
	goto aR
bv:
	if bJ == 0 {
		goto bE
	}
	if az&64 != 0 {
		goto bF
	}
	dL = 28
bG:
	dM = l + dL
bH:
	hx = *(*int32)(unsafe.Add(a, uint32(dM)))
	aA = hx
	goto k
bw:
	hu = *(*int32)(unsafe.Add(a, uint32(l)+28))
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(hu))))
	aA = hv
	goto k
bu:
	if bJ == 0 {
		goto bI
	}
	if az&64 != 0 {
		goto bJ
	}
	dK = 28
bK:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(l+dK))))
	aA = hr
	goto k
bx:
	dJ = 20
	goto by
bI:
	hs = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(hs))))
	aA = ht
	goto k
bJ:
	dK = 20
	goto bK
bE:
	hw = *(*int32)(unsafe.Add(a, uint32(l)+28))
	dM = hw
	goto bH
bF:
	dL = 20
	goto bG
l:
	ah = bm
	ai = c
	aj = bn
	ak = d
	al = bo
	am = 0
	goto s
d:
	bl = 0
	if ae == bl {
		Q = c
		R = bl
		S = d
		T = af
		U = ag
		goto c
	}
	P = ae
	aR = c
	aS = bl
	aT = d
	aU = af
	aV = bl
	aW = ag
	goto g
ah:
	f0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f0 {
		goto ai
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f1
	if f1 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	f2 = 0
	f3 = 1437
	iO = Fn1035(m)
	a = m.M
	if iO != 0 {
		ae = C
		af = f3
		ag = f2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fZ
	f4 = m.G1
	if C != 0 {
		goto bL
	}
	f5 = 29060
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f4 + f5
	iP = m.G34
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_Format(m, iQ, f4+55638, b+112)
	a = m.M
	ae = C
	af = f3
	ag = f2
	goto d
e:
	iE = m.G5
	if d == iE {
		goto m
	}
	O = m.Env.PyList_New(m, int32(1))
	a = m.M
	if O != 0 {
		goto bN
	}
	e = o
	f = t
	g = d
	h = 1444
	goto a
aj:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = fP
	t = fQ
	goto e
bz:
	bL = 0
	H = Fn948(m, c, bL, bL)
	a = m.M
	if H != 0 {
		goto bO
	}
	e = bL
	f = c
	g = d
	h = 1438
	goto a
bA:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto ak
	}
	hB = m.G20
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_GivenExceptionMatches(m, dT, hC)
	a = m.M
	if hD != 0 {
		goto bP
	}
	e = ay
	f = c
	g = d
	h = 1437
	goto a
ak:
	dU = Fn783(m, bK)
	a = m.M
	if dU != 0 {
		x = dU
		goto af
	}
	e = ay
	f = c
	g = d
	h = 1437
	goto a
bP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bO:
	dV = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[1])))
	bM = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[24])))
	hF = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, hE, bM, hF)
	a = m.M
	if aD == 0 {
		goto bQ
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dW {
		I = aD
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dW + 1
	I = aD
al:
	dZ = 0
	d0 = m.Env.PySequence_Contains(m, I, H)
	a = m.M
	if dZ <= d0 {
		goto bR
	}
	ah = H
	ai = c
	aj = I
	ak = d
	al = 1438
	am = dZ
	goto s
am:
	bm = H
	bn = 0
	bo = 1438
	goto l
bQ:
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto bS
	}
	hG = m.G20
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_GivenExceptionMatches(m, dX, hH)
	a = m.M
	if hI == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	dY = Fn783(m, bM)
	a = m.M
	if dY == 0 {
		goto am
	}
	I = dY
	goto al
bR:
	d1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d1 {
		goto an
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d2
	if d2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
an:
	d3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d3 {
		goto ao
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d4
	if d4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	if d0 != 1 {
		goto bT
	}
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[14])))
	z = Fn769(m, hK)
	a = m.M
	if z != 0 {
		goto bU
	}
	e = 0
	f = c
	g = d
	h = 1439
	goto a
bT:
	ev = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[1])))
	bR = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[28])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, h0, bR, h1)
	a = m.M
	if aG == 0 {
		goto bV
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ew {
		w = aG
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ew + 1
	w = aG
ap:
	h5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h6 = m.G32
	if h5 == h6 {
		goto bW
	}
	ac = 0
	aH = w
	eD = b + 236
	eE = -2147483647
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ac
	j = Fn772(m, aH, eD, eE)
	a = m.M
	if ac == 0 {
		goto z
	}
	eF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eF {
		goto z
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eG
	if eG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
z:
	eH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eH {
		goto aq
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eI
	if eI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aq:
	if j == 0 {
		goto A
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h7 = m.G13
	if eJ == h7 {
		goto bY
	}
	h8 = m.G11
	if eJ != h8 {
		goto bZ
	}
	eK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eK != 2 {
		aI = eK
		goto ar
	}
	eL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(eL)))
	eM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eM {
		eN = eL
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eM + 1
	h9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eN = h9
b0:
	bU = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(bU)))
	if eO <= 1073741823 {
		eV = bg
		eW = eO
		bX = bU
		goto as
	}
	aJ = bg
	aK = bU
at:
	eX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eX {
		J = aJ
		K = aK
		goto n
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eY
	if eY == 0 {
		e3 = aJ
		e4 = j
		e5 = aK
		goto au
	}
	J = aJ
	K = aK
n:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e6 {
		o = J
		t = K
		goto e
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e7
	if e7 != 0 {
		o = J
		t = K
		goto e
	}
	fP = J
	fQ = K
	goto aj
bU:
	hL = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[16])))
	hM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hM)+72))
	if d6 == 0 {
		goto b1
	}
	hN = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, z, d5)
	a = m.M
	s = hN
b2:
	if s != 0 {
		goto b3
	}
	b8 = z
	b9 = c
	ca = 0
	cb = d
	cc = 1439
	goto F
b1:
	hO = m.Env.PyObject_GetAttr(m, z, d5)
	a = m.M
	s = hO
	goto b2
b3:
	d7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d7 {
		goto av
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d8
	if d8 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
av:
	hP = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[29])))
	d9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d9 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = d9 + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ab
	ea = 0
	A = m.Env.PyObject_VectorcallMethod(m, hR, b+232, int32(-2147483646), ea)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eb {
		goto aw
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ec
	if ec != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aw:
	if A == 0 {
		aX = c
		aY = ea
		aZ = d
		a0 = 1440
		a1 = s
		goto H
	}
	ed = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hS = m.G33
	if ed == hS {
		goto b5
	}
	hT = m.G5
	if A != hT {
		ee = m.G1
		hU = *(*int32)(unsafe.Add(a, uint32(ed)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = ee + 29334
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = hU
		hV = m.G16
		hW = *(*int32)(unsafe.Add(a, uint32(hV)))
		hX = m.Env.PyErr_Format(m, hW, ee+28825, b)
		a = m.M
		ae = A
		af = 1440
		ag = s
		goto d
	}
b5:
	hY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hZ = m.G32
	if hY == hZ {
		goto b6
	}
	bP = 0
	ej = b + 236
	ek = -2147483647
	aE = s
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = A
	aF = Fn772(m, aE, ej, ek)
	a = m.M
	Fn746(m, bP)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < el {
		goto ax
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = em
	if em != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	en = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < en {
		goto ay
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eo
	if eo != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ay:
	ep = 1439
	bQ = 0
	if aF == bQ {
		e = bQ
		f = c
		g = d
		h = ep
		goto a
	}
	eq = 0
	Fn815(m, aF, eq, eq)
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < er {
		e = bQ
		f = c
		g = d
		h = ep
		goto a
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = es
	et = 0
	eu = 1439
	if es != 0 {
		e = et
		f = c
		g = d
		h = eu
		goto a
	}
	ck = et
	cl = c
	cm = aF
	cn = d
	co = eu
	goto I
b6:
	bN = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ef = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ef {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = ef + 1
b8:
	eg = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eg {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eg + 1
b9:
	eh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eh {
		goto az
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ei
	if ei != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	bP = bO
	ej = b + 232
	ek = 2
	aE = bN
	goto b7
A:
	e = 0
	f = c
	g = d
	h = 1442
	goto a
bV:
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto ca
	}
	h2 = m.G20
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, ex, h3)
	a = m.M
	if h4 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	ey = Fn783(m, bR)
	a = m.M
	if ey == 0 {
		goto A
	}
	w = ey
	goto ap
bW:
	bS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ez {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = ez + 1
cb:
	eA = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eA {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eA + 1
cc:
	eB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eB {
		goto aA
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eC
	if eC != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	ac = bT
	aH = bS
	eD = b + 232
	eE = 2
	goto bX
aB:
	e9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e9 {
		goto aC
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fa
	if fa != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aC:
	fb = 0
	fc = 1442
	il = Fn1035(m)
	a = m.M
	if il != 0 {
		ae = B
		af = fc
		ag = fb
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e8
	fd = m.G1
	if B != 0 {
		goto cd
	}
	fe = 29060
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fd + fe
	im = m.G34
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_Format(m, in, fd+55638, b+64)
	a = m.M
	ae = B
	af = fc
	ag = fb
	goto d
au:
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
	J = e3
	K = e5
	goto n
cf:
	eZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eZ {
		goto aD
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e0
	if e0 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aD:
	ii = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ii)+112))
	B = m.T0[bY].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if B != 0 {
		goto cg
	}
	e8 = 0
	goto aB
aE:
	V = 0
	W = c
	X = j
	Y = d
	Z = 1442
	goto h
bZ:
	q = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if q != 0 {
		goto cf
	}
	goto aE
as:
	*(*int32)(unsafe.Add(a, uint32(bX))) = eW + 1
	aJ = eV
	aK = bX
	goto at
ch:
	bh = *(*int32)(unsafe.Add(a, uint32(j)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eT {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = eT + 1
ci:
	bW = *(*int32)(unsafe.Add(a, uint32(j)+20))
	eU = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741824 <= eU {
		aJ = bh
		aK = bW
		goto at
	}
	eV = bh
	eW = eU
	bX = bW
	goto as
ar:
	if aI < 3 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	ia = m.G1
	ib = m.G34
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = m.Env.PyErr_Format(m, ic, ia+106600, b+32)
	a = m.M
	goto aE
bY:
	eP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eP == 2 {
		goto ch
	}
	aI = eP
	goto ar
cj:
	bV = 0
	eQ = 1442
	if aI < bV {
		V = bV
		W = c
		X = j
		Y = d
		Z = eQ
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	eR = m.G1
	if aI == 1 {
		goto ck
	}
	eS = 29060
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eR + eS
	ie = m.G34
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_Format(m, ig, eR+55638, b+48)
	a = m.M
	V = bV
	W = c
	X = j
	Y = d
	Z = eQ
	goto h
ck:
	eS = 107136
	goto cl
cg:
	aL = m.T0[bY].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aL == 0 {
		e8 = 1
		goto aB
	}
	ij = m.T0[bY].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	ik = Fn1038(m, ij, 2)
	a = m.M
	if !(0 <= ik) {
		P = B
		aR = c
		aS = q
		aT = d
		aU = 1442
		aV = 0
		aW = aL
		goto g
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e1 {
		J = B
		K = aL
		goto n
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e2
	if e2 != 0 {
		J = B
		K = aL
		goto n
	}
	e3 = B
	e4 = q
	e5 = aL
	goto au
cd:
	fe = 107136
	goto ce
bB:
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ff {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = ff + 1
cm:
	fg = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fg {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fg + 1
cn:
	fh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fh {
		goto aF
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fi
	if fi != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aF:
	ad = b0
	fj = b + 232
	aM = bZ
	fk = 2
	goto bC
bD:
	fp = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ir = m.G13
	if fp == ir {
		goto co
	}
	is = m.G11
	if fp != is {
		goto cp
	}
	fq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fq != 2 {
		aN = fq
		goto aG
	}
	fr = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fs {
		ft = fr
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fs + 1
	it = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ft = it
cq:
	b1 = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(b1)))
	if fu <= 1073741823 {
		fB = bi
		fC = fu
		b4 = b1
		goto aH
	}
	aO = bi
	aP = b1
aI:
	fD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fD {
		L = aO
		N = aP
		goto o
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fE
	if fE == 0 {
		fK = aO
		fL = k
		fM = aP
		goto aJ
	}
	L = aO
	N = aP
o:
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		o = L
		t = N
		goto e
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fO
	if fO != 0 {
		o = L
		t = N
		goto e
	}
	fP = L
	fQ = N
	goto aj
aJ:
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
	L = fK
	N = fM
	goto o
cr:
	fF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fF {
		goto aK
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fG
	if fG != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aK:
	iB = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(iB)+112))
	C = m.T0[b5].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if C != 0 {
		goto cs
	}
	fZ = 0
	goto ah
aL:
	bm = k
	bn = 0
	bo = 1437
	goto l
cp:
	r = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if r != 0 {
		goto cr
	}
	goto aL
aH:
	*(*int32)(unsafe.Add(a, uint32(b4))) = fC + 1
	aO = fB
	aP = b4
	goto aI
ct:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fz {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fz + 1
cu:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	fA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741824 <= fA {
		aO = bj
		aP = b3
		goto aI
	}
	fB = bj
	fC = fA
	b4 = b3
	goto aH
aG:
	if aN < 3 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	iu = m.G1
	iv = m.G34
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = m.Env.PyErr_Format(m, iw, iu+106600, b+80)
	a = m.M
	goto aL
co:
	fv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fv == 2 {
		goto ct
	}
	aN = fv
	goto aG
cv:
	b2 = 0
	fw = 1437
	if aN < b2 {
		bm = k
		bn = b2
		bo = fw
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	fx = m.G1
	if aN == 1 {
		goto cw
	}
	fy = 29060
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fx + fy
	iy = m.G34
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_Format(m, iz, fx+55638, b+96)
	a = m.M
	bm = k
	bn = b2
	bo = fw
	goto l
cw:
	fy = 107136
	goto cx
cs:
	aQ = m.T0[b5].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aQ == 0 {
		fZ = 1
		goto ah
	}
	fH = 0
	iC = m.T0[b5].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	iD = Fn1038(m, iC, 2)
	a = m.M
	if !(fH <= iD) {
		P = C
		aR = c
		aS = fH
		aT = d
		aU = 1437
		aV = aQ
		aW = r
		goto g
	}
	fI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fI {
		L = C
		N = aQ
		goto o
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fJ
	if fJ != 0 {
		L = C
		N = aQ
		goto o
	}
	fK = C
	fL = r
	fM = aQ
	goto aJ
m:
	bk = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bk != 0 {
		goto cy
	}
	e = o
	f = t
	g = d
	h = 1445
	goto a
bN:
	fR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fR {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fR + 1
cz:
	iF = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(iF))) = d
	fS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+56))
	if fT == 0 {
		goto cA
	}
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+8))
	if fU != 0 {
		goto cB
	}
cA:
	iG = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iG
	iH = m.G1
	iI = m.G16
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = m.Env.PyErr_Format(m, iJ, iH+10588, b+16)
	a = m.M
cC:
	V = o
	W = t
	X = O
	Y = d
	Z = 1444
	goto h
cD:
	fV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fV {
		goto m
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fW
	if fW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto m
cB:
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[30])))
	iN = m.T0[fU].(func(*base.Module, int32, int32, int32) int32)(m, o, iM, O)
	a = m.M
	if 0 <= iN {
		goto cD
	}
	goto cC
cy:
	fX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fX {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fX + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = o
	fY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fY {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fY + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(bk)+20)) = t
	a6 = o
	a7 = t
	a8 = d
	a9 = bk
	goto D
bL:
	f5 = 107136
	goto bM
a9:
	ga = 107136
	goto ba
}
func Fn3774(m *base.Module) int32 {
	a := m.M
	var aL, b, P, d, r, aM, aN, aO, aP, aQ, aR, aS, aT, Q, y, aU int32
	var aV, aW, aX, aY, aZ, a0, R, F, a1, a2, a3, a4, S, A, a5, a6 int32
	var a7, a8, a9, ba, T, s, bb, bc, bd, be, bf, bg, bh, bi, U, G int32
	var bj, bk, bl, bm, V, H, bn, bo, bp, bq, W, I, br, bs, bt, bu int32
	var X, J, bv, bw, bx, by, Y, K, bz, bA, bB, bC, Z, c, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ce, cf, aa, q, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var cp, cq, cr, cs, ct, ab, D, cu, cv, cw, cx, cy, ac, t, cz, ad int32
	var ae, af, ag, cA, cB, cC, ah, e, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, ai, u, c7, c8, c9, da, db, dc, dd, de int32
	var aj, v, df, dg, dh, di, dj, dk, dl, dm, ak, f, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG int32
	var dH, dI, dJ, dK, dL, dM, al, dN, dO, dP, am, w, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, an, x, dY, dZ, d0, d1, ao, d2, d3, d4, ap, p int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var aq, g, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, ar, h, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, as, i, fd, fe, ff, fg int32
	var fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw int32
	var fx, fy, fz, fA, fB, fC, fD, at, j, fE, fF, fG, fH, fI, fJ, fK int32
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, f4, au, k, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge int32
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv int32
	var gw, av, l, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, aw, n int32
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd int32
	var he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, ax, o, hp, hq, hr int32
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH int32
	var hI, hJ, hK, hL, hM, hN, hO, hP, ay, z, hQ, hR, hS, az, hT, hU int32
	var hV, aA, E, hW, hX, hY, hZ, h0, aB, B, h1, h2, aC, h3, h4, h5 int32
	var aD, C, h6, h7, aE, h8, h9, ia, aF, aG, aH, N, aI, O, aJ, aK int32
	var L int32
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir int64
	var is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH int64
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS int64
	aL = m.G0
	b = aL - 432
	m.G0 = b
	P = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		L = P
		goto b
	}
	r = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aQ
	ib = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ib
	aR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[37])))
	aS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[38])))
	aT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[39])))
	Q = Fn3812(m, b+264, b+272, aR, aS, aT, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[40]))) = Q
	if Q == 0 {
		goto a
	}
	y = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aX
	ic = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ic
	aY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[37])))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[44])))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[45])))
	R = Fn3812(m, b+256, b+272, aY, aZ, a0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[46]))) = R
	if R == 0 {
		goto a
	}
	F = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a1
	id = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = id
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[37])))
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[48])))
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[49])))
	S = Fn3812(m, b+248, b+272, a2, a3, a4, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[50]))) = S
	if S == 0 {
		goto a
	}
	A = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = a7
	ie = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ie
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[37])))
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[52])))
	ba = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[53])))
	T = Fn3812(m, b+240, b+272, a8, a9, ba, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[54]))) = T
	if T == 0 {
		goto a
	}
	s = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bf
	ig = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ig
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[37])))
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[61])))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[62])))
	U = Fn3812(m, b+232, b+272, bg, bh, bi, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[63]))) = U
	if U == 0 {
		goto a
	}
	G = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bj
	ih = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ih
	bk = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[37])))
	bl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[66])))
	bm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[67])))
	V = Fn3812(m, b+224, b+272, bk, bl, bm, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[68]))) = V
	if V == 0 {
		goto a
	}
	H = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bn
	ii = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ii
	bo = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[37])))
	bp = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[66])))
	bq = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[70])))
	W = Fn3812(m, b+216, b+272, bo, bp, bq, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[71]))) = W
	if W == 0 {
		goto a
	}
	I = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = br
	ij = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ij
	bs = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[37])))
	bt = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[66])))
	bu = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[73])))
	X = Fn3812(m, b+208, b+272, bs, bt, bu, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[74]))) = X
	if X == 0 {
		goto a
	}
	J = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bv
	ik = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ik
	bw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[37])))
	bx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[66])))
	by = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[76])))
	Y = Fn3812(m, b+200, b+272, bw, bx, by, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[77]))) = Y
	if Y == 0 {
		goto a
	}
	K = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bz
	il = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = il
	bA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[37])))
	bB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[66])))
	bC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[79])))
	Z = Fn3812(m, b+192, b+272, bA, bB, bC, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[80]))) = Z
	if Z == 0 {
		goto a
	}
	c = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bT
	im = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = base.I64_rotl(im, int64(32))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = b0
	in = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = in
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	io = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = io
	aa = Fn3812(m, b+184, b+272, cf, ce, cd, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118]))) = aa
	if aa == 0 {
		goto a
	}
	q = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cq
	ip = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ip
	cr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[37])))
	cs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[127])))
	ct = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[128])))
	ab = Fn3812(m, b+176, b+272, cr, cs, ct, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[129]))) = ab
	if ab == 0 {
		goto a
	}
	D = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cv
	iq = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iq
	cw = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[37])))
	cx = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[38])))
	cy = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[132])))
	ac = Fn3812(m, b+168, b+272, cw, cx, cy, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[133]))) = ac
	if ac == 0 {
		goto a
	}
	t = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cz
	ad = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ag
	cA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[37])))
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[134])))
	cC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[135])))
	ir = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ir
	ah = Fn3812(m, b+160, b+272, cA, cB, cC, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[137]))) = ah
	if ah == 0 {
		goto a
	}
	e = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	is = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = is
	ai = Fn3812(m, b+152, b+272, c6, c5, c4, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158]))) = ai
	if ai == 0 {
		goto a
	}
	u = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = da
	db = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = db
	it = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = it
	dc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[37])))
	dd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[161])))
	de = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[162])))
	aj = Fn3812(m, b+144, b+272, dc, dd, de, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[163]))) = aj
	if aj == 0 {
		goto a
	}
	v = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dj
	iu = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iu
	dk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[37])))
	dl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[168])))
	dm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[169])))
	ak = Fn3812(m, b+136, b+272, dk, dl, dm, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[170]))) = ak
	if ak == 0 {
		goto a
	}
	f = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dM
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = al
	dN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	dO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171])))
	dP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
	iv = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iv
	am = Fn3812(m, b+128, b+272, dN, dO, dP, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174]))) = am
	if am == 0 {
		goto a
	}
	w = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dU
	iw = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iw
	dV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[37])))
	dW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[176])))
	dX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[177])))
	an = Fn3812(m, b+120, b+272, dV, dW, dX, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[178]))) = an
	if an == 0 {
		goto a
	}
	x = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = d1
	ao = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ao
	ix = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ix
	d2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[37])))
	d3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[180])))
	d4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[181])))
	ap = Fn3812(m, b+112, b+272, d2, d3, d4, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[182]))) = ap
	if ap == 0 {
		goto a
	}
	p = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eh
	iy = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iy
	ei = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[37])))
	ej = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[186])))
	ek = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[187])))
	aq = Fn3812(m, b+104, b+272, ei, ej, ek, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[188]))) = aq
	if aq == 0 {
		goto a
	}
	g = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = el
	em = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = em
	en = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = er
	es = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = es
	et = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eA
	iz = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iz
	eB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[189])))
	eK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[190])))
	eL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	iA = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[191])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iA
	ar = Fn3812(m, b+96, b+272, eL, eK, eJ, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192]))) = ar
	if ar == 0 {
		goto a
	}
	h = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = e1
	iB = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iB
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[193])))
	fb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[194])))
	fc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	iC = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iC
	as = Fn3812(m, b+88, b+272, fc, fb, fa, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[196]))) = as
	if as == 0 {
		goto a
	}
	i = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fs
	iD = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iD
	ft = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[197])))
	fC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[198])))
	fD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	iE = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iE
	at = Fn3812(m, b+80, b+272, fD, fC, fB, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[200]))) = at
	if at == 0 {
		goto a
	}
	j = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fT
	iF = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iF
	fU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[201])))
	f3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
	f4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37])))
	iG = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iG
	au = Fn3812(m, b+72, b+272, f4, f3, f2, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204]))) = au
	if au == 0 {
		goto a
	}
	k = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gk
	iH = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iH
	gl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[205])))
	gv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[206])))
	gw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
	iI = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iI
	av = Fn3812(m, b+64, b+272, gw, gv, gu, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[208]))) = av
	if av == 0 {
		goto a
	}
	l = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gM
	iJ = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iJ
	gN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[209])))
	gW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[210])))
	gX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37])))
	iK = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iK
	aw = Fn3812(m, b+56, b+272, gX, gW, gV, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[212]))) = aw
	if aw == 0 {
		goto a
	}
	n = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hd
	iL = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iL
	he = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[213])))
	hn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[214])))
	ho = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37])))
	iM = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iM
	ax = Fn3812(m, b+48, b+272, ho, hn, hm, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[216]))) = ax
	if ax == 0 {
		goto a
	}
	o = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hE
	iN = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iN
	hF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[217])))
	hO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[218])))
	hP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37])))
	iO = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iO
	ay = Fn3812(m, b+40, b+272, hP, hO, hN, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[220]))) = ay
	if ay == 0 {
		goto a
	}
	z = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hS
	az = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = az
	iP = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iP
	hT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[37])))
	hU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[222])))
	hV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[223])))
	aA = Fn3812(m, b+32, b+272, hT, hU, hV, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[224]))) = aA
	if aA == 0 {
		goto a
	}
	E = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hX
	iQ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iQ
	hY = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[37])))
	hZ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[227])))
	h0 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[228])))
	aB = Fn3812(m, b+24, b+272, hY, hZ, h0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[229]))) = aB
	if aB == 0 {
		goto a
	}
	B = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h2
	aC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aC
	iR = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[231])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iR
	h3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[37])))
	h4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[95])))
	h5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[232])))
	aD = Fn3812(m, b+16, b+272, h3, h4, h5, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[233]))) = aD
	if aD == 0 {
		goto a
	}
	C = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h7
	aE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aE
	iS = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iS
	h8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[37])))
	h9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[236])))
	ia = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[237])))
	aF = Fn3812(m, b+8, b+272, h8, h9, ia, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[238]))) = aF
	if aF == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		L = 0
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	N = 0
	if aH == N {
		aK = N
		goto c
	}
	L = N
b:
	m.G0 = b + 432
	return L
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	L = aK
	goto b
a:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		L = P
		goto b
	}
	O = -1
	aJ = aI + O
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		L = O
		goto b
	}
	aK = O
	goto c
}
func Fn8782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, fJ, b, bR, bj, bk, bS, bl, bT, bm, bU, fK, fL, bV, fM, bW int32
	var fN, bX, aD, fO, bn, fP, aE, bY, bo, bp, bZ, bq, b0, fQ, b1, fR int32
	var fS, fT, fU, br, ap, fV, b2, b3, fW, fX, fY, aF, fZ, f0, f1, bs int32
	var c, f, b4, b5, b6, b7, f2, bt, f3, aq, b8, f4, aG, b9, ca, f5 int32
	var f6, f7, cb, y, f8, cc, f9, cd, ga, gb, J, aH, ce, cf, cg, ch int32
	var ci, cj, gc, ck, gd, cl, ge, gf, u, cm, gg, cn, co, gh, gi, gj int32
	var gk, K, gl, cp, ar, cq, cr, cs, gm, ct, gn, cu, gp, gq, d, aI int32
	var z, gr, gs, cv, cw, gt, bu, gu, as, cx, cy, gv, gw, gx, cz, A int32
	var gy, cA, gz, cB, gA, gB, v, W, cC, cD, gC, cE, gD, cF, gE, gF int32
	var L, gG, X, cG, cH, gH, cI, gI, cJ, gJ, gK, N, gL, at, cK, cL int32
	var cM, gM, gN, bv, bw, cN, cO, cP, cQ, Y, cR, cS, au, gO, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, gP, c1, gQ, c2, gR, gS, O, c3, c4, gT int32
	var gU, c5, c6, c7, c8, c9, gV, bx, gW, av, da, db, gX, gY, gZ, dc int32
	var B, g0, dd, g1, de, g2, g3, n, by, df, dg, g4, dh, g5, di, g6 int32
	var g7, D, bz, Z, g8, E, dj, dk, dl, dm, g9, dn, ha, do, hb, hc int32
	var F, bA, aa, hd, aw, dp, dq, dr, ds, he, hf, bB, bC, dt, du, dv int32
	var dw, ab, dx, ax, dy, hg, dz, dA, dB, dC, dD, dE, dF, dG, dH, hh int32
	var dI, hi, dJ, hj, hk, x, dK, hl, dL, dM, hm, hn, ho, dN, hp, dO int32
	var aJ, dP, dQ, dR, hq, dS, hr, dT, hs, ht, P, dU, aK, ac, hu, G int32
	var dV, dW, dX, dY, dZ, d0, hv, bD, hw, d1, hx, hy, hz, hA, ad, bE int32
	var d2, d3, d4, hB, hC, ae, d5, d6, bF, d7, d8, bG, d9, hD, bH, hE int32
	var ay, ea, eb, hF, hG, hH, ec, C, hI, ed, hJ, ee, hK, hL, e, H int32
	var ef, eg, eh, ei, ej, hM, ek, hN, el, hO, hP, Q, R, S, em, en int32
	var af, eo, hQ, I, ep, eq, er, es, hR, et, hS, eu, hT, hU, T, U int32
	var ev, ew, ex, ag, hV, az, ey, ez, eA, eB, hW, hX, bI, bJ, eC, eD int32
	var eE, eF, ah, eG, eH, aA, hY, eI, eJ, eK, eL, eM, eN, eO, eP, eQ int32
	var hZ, h0, h1, eR, h2, h3, h4, h5, h6, aL, eS, h7, h8, h9, eT, ia int32
	var ib, ic, id, ie, eU, aM, eV, ig, ih, V, ii, ij, ai, ik, aN, aO int32
	var eW, eX, il, aP, eY, aQ, bK, eZ, e0, bL, bM, bN, e1, e2, e3, aB int32
	var e4, aR, aS, bO, e5, aT, aU, e6, aV, aW, aX, aY, e7, aj, ak, al int32
	var am, an, ao, e8, e9, aZ, a0, a1, a2, a3, fa, a4, o, p, q, r int32
	var s, fb, g, t, h, w, i, j, k, a5, fc, fd, fe, ff, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, bP, a6, a7, fp, fq, l, a8, fr, fs int32
	var a9, ft, fu, ba, fv, fw, fx, bb, im, in, io, bc, fy, fz, bd, fA int32
	var fB, be, fC, fD, fE, aC int32
	var ip, iq, bf int64
	var ir, is, it, iu, iv, bg, iw, ix, iy, bh, bQ, fF, fG, fH, fI float64
	_, _, _ = fV, fY, io
	bi = 0
	fJ = m.G0
	b = fJ - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	bR = m.G1
	ip = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = iq
	if l3 == bi {
		goto I
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto l
	}
	if bj == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 81422
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap + 29060
	fV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aO
	}
	b2 = ap + 7696
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b2
	if l2 < 2 {
		goto aQ
	}
	b3 = 3
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b3
	fW = m.G16
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, ap+106516, b)
	a = m.M
e:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bd == 0 {
		goto m
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fA {
		goto m
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fB
	if fB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
m:
	be = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if be == 0 {
		goto n
	}
	fC = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fC {
		goto n
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fD
	if fD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
n:
	fE = m.G1
	Fn8586(m, fE+81403, 885, fE+1614)
	a = m.M
	aC = 0
f:
	m.G0 = b + 176
	return aC
l:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bc == 0 {
		goto e
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fy {
		goto e
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fz
	if fz != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto e
M:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb + 81422
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb + 29060
	im = m.G16
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_Format(m, in, bb+106516, b+64)
	a = m.M
	goto l
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a8 == 0 {
		goto o
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fr {
		goto o
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fs
	if fs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a9 == 0 {
		goto p
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ft {
		goto p
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fu
	if fu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
p:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba == 0 {
		aC = l
		goto f
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fv {
		aC = l
		goto f
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fw
	if fw != 0 {
		aC = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	aC = l
	goto f
N:
	fp = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fp {
		l = a6
		goto b
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fq
	if fq != 0 {
		l = a6
		goto b
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	l = a6
	goto b
c:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if a5 == 0 {
		goto q
	}
	fc = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fc {
		goto q
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fd
	if fd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	fe = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fe {
		goto r
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ff
	if ff != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if j == 0 {
		goto s
	}
	fg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fg {
		goto s
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fh
	if fh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if h == 0 {
		goto t
	}
	fi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fi {
		goto t
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fj
	if fj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if i == 0 {
		goto u
	}
	fk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fk {
		goto u
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fl
	if fl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if k == 0 {
		goto v
	}
	fm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fm {
		goto v
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fn
	if fn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	fo = m.G1
	Fn8586(m, fo+81403, w, fo+1614)
	a = m.M
	bP = 0
	if t == bP {
		l = bP
		goto b
	}
	a6 = bP
	a7 = t
	goto N
a:
	fb = 0
	g = o
	t = p
	h = q
	w = r
	i = fb
	j = s
	k = fb
	goto c
w:
	a4 = 0
	o = a4
	p = a4
	q = a4
	r = 895
	s = a4
	goto a
x:
	f8 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[244])))
	f9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(f9)+72))
	if cd == 0 {
		goto aS
	}
	ga = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, y, cc)
	a = m.M
	J = ga
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = J
	if J != 0 {
		goto aU
	}
	aH = 0
	aj = y
	ak = aH
	al = aH
	am = aH
	an = 895
	ao = aH
y:
	e8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e8 {
		aZ = ak
		a0 = al
		a1 = am
		a2 = an
		a3 = ao
		goto z
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e9
	if e9 != 0 {
		aZ = ak
		a0 = al
		a1 = am
		a2 = an
		a3 = ao
		goto z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	aZ = ak
	a0 = al
	a1 = am
	a2 = an
	a3 = ao
z:
	fa = 0
	g = aZ
	t = a0
	h = a1
	w = a2
	i = a3
	j = fa
	k = fa
	goto c
aV:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto aW
	}
	f5 = m.G20
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_GivenExceptionMatches(m, ca, f6)
	a = m.M
	if f7 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	cb = Fn8582(m, bt)
	a = m.M
	if cb == 0 {
		goto w
	}
	y = cb
	goto x
aX:
	f4 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[241])))
	b9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < b9 {
		l = aG
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = b9 + 1
	l = aG
	goto b
O:
	b7 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[242])))
	bt = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[243])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bt, f3)
	a = m.M
	if aq == 0 {
		goto aV
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b8 {
		y = aq
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = b8 + 1
	y = aq
	goto x
g:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	f1 = m.G5
	if aF != f1 {
		goto aX
	}
	bs = b + 132
	c = f0
	f = fZ
	b4 = bs
	b5 = bs
	b6 = bs
	goto O
I:
	switch l2 + -2 {
	case 0:
		bo = bi
		goto P
	case 1:
		goto aY
	default:
		goto aN
	}
J:
	fK = m.G1
	fL = Fn8687(m, l3, l1+l2<<2, b+144, b+96, l2, bj, fK+81422)
	a = m.M
	if fL < 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bV != 0 {
		aD = bV
		goto aZ
	}
	fM = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < bW {
		goto a0
	}
	fN = m.G5
	*(*int32)(unsafe.Add(a, uint32(fN))) = bW + 1
a0:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	aD = bX
aZ:
	if 1 < uint32(l2) {
		aF = aD
		goto g
	}
	fO = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if fO == 0 {
		fx = l2
		goto M
	}
	bn = l2 + 1
	if bn == 2 {
		aF = aD
		goto g
	}
	fP = *(*int32)(unsafe.Add(a, uint32(b+96+bn<<2)))
	if fP == 0 {
		fx = bn
		goto M
	}
	aF = aD
	goto g
K:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bU {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = bU + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	goto J
L:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bT {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bT + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bl
	goto K
aM:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bS {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bS + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	goto L
P:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bZ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = bZ + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b0 + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	if bo != 0 {
		aF = bo
		goto g
	}
	fQ = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < b1 {
		goto a6
	}
	fR = m.G5
	*(*int32)(unsafe.Add(a, uint32(fR))) = b1 + 1
a6:
	fS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fU = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	br = b + 132
	c = fT
	f = fU
	b4 = br
	b5 = br
	b6 = br
	goto O
aY:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bY {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bY + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	bo = aE
	goto P
aO:
	b2 = ap + 8377
	goto aP
aQ:
	b3 = 2
	goto aR
aS:
	gb = m.Env.PyObject_GetAttr(m, y, cc)
	a = m.M
	J = gb
	goto aT
aU:
	ce = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ce {
		goto Q
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cf
	if cf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	cg = 0
	ch = m.Env.PyObject_IsInstance(m, f, J)
	a = m.M
	if ch == -1 {
		goto w
	}
	ci = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ci {
		goto R
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cj
	if cj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
R:
	if ch == 0 {
		goto a8
	}
	gc = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[245])))
	gd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(gd)+72))
	if cl == 0 {
		goto a9
	}
	ge = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, f, ck)
	a = m.M
	u = ge
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = u
	cm = 896
	if u == 0 {
		aR = cg
		aS = cm
		goto h
	}
	gg = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[246])))
	if u != cn {
		goto bb
	}
	ar = 1
i:
	cq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cq {
		goto S
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cr
	if cr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cs
	if ar == cs {
		goto bc
	}
	gm = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[247])))
	gn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cu == 0 {
		goto bd
	}
	gp = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, f, ct)
	a = m.M
	d = gp
be:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	if d != 0 {
		goto bf
	}
	aI = 0
	o = aI
	p = aI
	q = aI
	r = 897
	s = aI
	goto a
j:
	e7 = 0
	g = aV
	t = d
	h = e7
	w = aW
	i = aX
	j = aY
	k = e7
	goto c
k:
	e6 = 0
	aV = e6
	aW = aT
	aX = aU
	aY = e6
	goto j
T:
	aT = 899
	aU = z
	goto k
U:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	a6 = e5
	a7 = d
	goto N
h:
	bO = 0
	o = bO
	p = aR
	q = bO
	r = aS
	s = bO
	goto a
d:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if e4 != 0 {
		e5 = e4
		goto U
	}
	aR = d
	aS = aB
	goto h
V:
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
	aB = e2
	goto d
A:
	e1 = 0
	o = bM
	p = d
	q = e1
	r = bN
	s = e1
	goto a
B:
	bL = 0
	o = bL
	p = d
	q = bL
	r = 902
	s = bL
	goto a
W:
	o = eZ
	p = d
	q = n
	r = e0
	s = 0
	goto a
X:
	bK = 0
	o = bK
	p = d
	q = bK
	r = 908
	s = bK
	goto a
C:
	aQ = 0
	o = aQ
	p = aQ
	q = aQ
	r = 913
	s = aQ
	goto a
a8:
	eS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h7 = m.G25
	if eS == h7 {
		goto D
	}
	h8 = m.G25
	h9 = m.Env.PyType_IsSubtype(m, eS, h8)
	a = m.M
	if h9 != 0 {
		goto D
	}
	eT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ia = m.G75
	if eT == ia {
		goto D
	}
	ib = m.G75
	ic = m.Env.PyType_IsSubtype(m, eT, ib)
	a = m.M
	if ic == 0 {
		goto bg
	}
D:
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ie = m.G25
	if id != ie {
		goto bh
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eU {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eU + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	ai = c
Y:
	ik = m.G5
	aN = m.Env.PyNumber_Power(m, ai, f, ik)
	a = m.M
	if aN != 0 {
		goto bj
	}
	aO = 0
	o = aO
	p = aO
	q = aO
	r = 915
	s = aO
	goto a
a9:
	gf = m.Env.PyObject_GetAttr(m, f, ck)
	a = m.M
	u = gf
	goto ba
bb:
	co = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gh = m.G27
	if co != gh {
		goto bk
	}
	gi = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if gi&-6 == 8 {
		goto bl
	}
	ar = 0
	goto i
bk:
	gk = m.G25
	if co != gk {
		goto bm
	}
	ir = *(*float64)(unsafe.Add(a, uint32(u)+8))
	ar = base.F64_eq(ir, float64(1))
	goto i
bl:
	gj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ar = base.B2i32(gj == 1)
	goto i
bm:
	K = 0
	gl = m.Env.PyObject_RichCompare(m, u, cn, int32(2))
	a = m.M
	cp = Fn8694(m, gl)
	a = m.M
	if cp < K {
		g = K
		t = K
		h = K
		w = cm
		i = K
		j = K
		k = K
		goto c
	}
	ar = cp
	goto i
bc:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hZ = m.G25
	if eQ != hZ {
		goto bn
	}
	it = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bg = it
Z:
	if base.F64_ne(bg, float64(-1)) != 0 {
		goto bo
	}
	h1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h1 != 0 {
		goto C
	}
bo:
	eR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h2 = m.G25
	if eR != h2 {
		goto bp
	}
	iw = *(*float64)(unsafe.Add(a, uint32(f)+8))
	bh = iw
aa:
	if base.F64_ne(bh, float64(-1)) != 0 {
		goto bq
	}
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 != 0 {
		goto C
	}
bq:
	bf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = bf
	bQ = float64(0)
	fF = base.F64_add(bg, bQ)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = fF
	fG = base.F64_add(bh, bQ)
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = fG
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bf
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = fG
	m.Env.Cpow(m, b+144, b+48, b+32)
	a = m.M
	fH = *(*float64)(unsafe.Add(a, uint32(b)+144))
	fI = *(*float64)(unsafe.Add(a, uint32(b)+152))
	if base.F64_eq(fI, bQ) != 0 {
		goto br
	}
	h5 = m.Env.PyComplex_FromDoubles(m, fH, fI)
	a = m.M
	aL = h5
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aL
	if aL == 0 {
		goto C
	}
	l = aL
	goto b
bd:
	gq = m.Env.PyObject_GetAttr(m, f, ct)
	a = m.M
	d = gq
	goto be
bf:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = z
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[248])))
	cv = Fn8693(m, d, gs)
	a = m.M
	if !(z <= cv) {
		aT = 898
		aU = z
		goto k
	}
	if cv == 0 {
		goto bt
	}
	cw = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[242])))
	bu = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[249])))
	gu = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, gt, bu, gu)
	a = m.M
	if as == 0 {
		goto bu
	}
	cx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cx {
		A = as
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cx + 1
	A = as
ab:
	gy = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[250])))
	gz = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if cB == 0 {
		goto bv
	}
	gA = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, A, cA)
	a = m.M
	v = gA
bw:
	W = 899
	if v != 0 {
		goto bx
	}
	aV = A
	aW = W
	aX = z
	aY = 0
	goto j
bt:
	gP = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[251])))
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if c2 == 0 {
		goto by
	}
	gR = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, c, c1)
	a = m.M
	O = gR
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = O
	c3 = 901
	if O == 0 {
		aT = c3
		aU = z
		goto k
	}
	c4 = 0
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[248])))
	c5 = Fn8748(m, O, gU)
	a = m.M
	if c5 < c4 {
		bM = c4
		bN = c3
		goto A
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c6 {
		goto ac
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c7
	if c7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ac:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c8
	if c5 == c8 {
		goto bA
	}
	c9 = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[242])))
	bx = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[249])))
	gW = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bx, gW)
	a = m.M
	if av == 0 {
		goto bB
	}
	da = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < da {
		B = av
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = da + 1
	B = av
ad:
	g0 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[250])))
	g1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	de = *(*int32)(unsafe.Add(a, uint32(g1)+72))
	if de == 0 {
		goto bC
	}
	g2 = m.T0[de].(func(*base.Module, int32, int32) int32)(m, B, dd)
	a = m.M
	n = g2
bD:
	by = 902
	if n == 0 {
		aT = by
		aU = B
		goto k
	}
	df = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < df {
		goto ae
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dg
	if dg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	g4 = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[252])))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if di == 0 {
		goto bE
	}
	g6 = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	D = g6
bF:
	bz = 0
	if D == bz {
		eZ = bz
		e0 = by
		goto W
	}
	Z = m.Env.PyNumber_Negative(m, d)
	a = m.M
	if Z == 0 {
		aZ = bz
		a0 = d
		a1 = n
		a2 = by
		a3 = D
		goto z
	}
	g8 = m.G5
	E = m.Env.PyNumber_Power(m, D, Z, g8)
	a = m.M
	if E != 0 {
		goto bG
	}
	aj = Z
	ak = 0
	al = d
	am = n
	an = 902
	ao = D
	goto y
bu:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto bH
	}
	gv = m.G20
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_GivenExceptionMatches(m, cy, gw)
	a = m.M
	if gx == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	cz = Fn8582(m, bu)
	a = m.M
	if cz == 0 {
		goto T
	}
	A = cz
	goto ab
bv:
	gB = m.Env.PyObject_GetAttr(m, A, cA)
	a = m.M
	v = gB
	goto bw
bx:
	cC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cC {
		goto af
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cD
	if cD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	gC = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[251])))
	gD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if cF == 0 {
		goto bI
	}
	gE = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, c, cE)
	a = m.M
	L = gE
bJ:
	if L != 0 {
		goto bK
	}
	aV = 0
	aW = W
	aX = z
	aY = v
	goto j
bI:
	gF = m.Env.PyObject_GetAttr(m, c, cE)
	a = m.M
	L = gF
	goto bJ
bK:
	gG = m.G5
	X = m.Env.PyNumber_Power(m, L, d, gG)
	a = m.M
	if X == 0 {
		aV = L
		aW = W
		aX = z
		aY = v
		goto j
	}
	cG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cG {
		goto ag
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cH
	if cH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ag:
	gH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[252])))
	gI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if cJ == 0 {
		goto bL
	}
	gJ = m.T0[cJ].(func(*base.Module, int32, int32) int32)(m, c, cI)
	a = m.M
	N = gJ
bM:
	if N != 0 {
		goto bN
	}
	cK = 0
bO:
	g = cK
	t = d
	h = X
	w = 900
	i = z
	j = v
	k = 0
	goto c
bL:
	gK = m.Env.PyObject_GetAttr(m, c, cI)
	a = m.M
	N = gK
	goto bM
bP:
	cL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cL {
		goto ah
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cM
	if cM != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ah:
	gM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gN = m.G32
	if gM == gN {
		goto bQ
	}
	Y = 0
	cR = -2147483646
	cS = b4
	au = v
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Y
	gO = Fn8572(m, au, cS, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gO
	if Y == 0 {
		goto E
	}
	cT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cT {
		goto E
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cU
	if cU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	cV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cV {
		goto ai
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cW
	if cW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ai:
	cX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cX {
		goto aj
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cY
	if cY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aj:
	cZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cZ {
		aB = W
		goto d
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c0
	if c0 != 0 {
		aB = W
		goto d
	}
	e2 = W
	e3 = au
	goto V
bN:
	gL = m.G5
	at = m.Env.PyNumber_Power(m, N, d, gL)
	a = m.M
	if at != 0 {
		goto bP
	}
	cK = N
	goto bO
bQ:
	bv = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cN {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cN + 1
bS:
	cO = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cO {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cO + 1
bT:
	cP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cP {
		goto ak
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cQ
	if cQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	Y = bw
	cR = 3
	cS = b + 128
	au = bv
	goto bR
by:
	gS = m.Env.PyObject_GetAttr(m, c, c1)
	a = m.M
	O = gS
	goto bz
bA:
	hh = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[251])))
	hi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if dJ == 0 {
		goto bU
	}
	hj = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, c, dI)
	a = m.M
	x = hj
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = x
	dK = 904
	if x == 0 {
		aR = d
		aS = dK
		goto h
	}
	hl = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[248])))
	if x != dL {
		goto bW
	}
	aJ = 1
F:
	dP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dP {
		goto al
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dQ
	if dQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
al:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dR
	if aJ == dR {
		goto bX
	}
	hq = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[252])))
	hr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hr)+72))
	if dT == 0 {
		goto bY
	}
	hs = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, c, dS)
	a = m.M
	P = hs
bZ:
	dU = 906
	aK = 0
	if P == aK {
		ef = aK
		eg = dU
		goto am
	}
	ac = m.Env.PyNumber_Negative(m, d)
	a = m.M
	if ac != 0 {
		goto b0
	}
	dV = 0
b1:
	dW = 0
	g = dV
	t = d
	h = aK
	w = dU
	i = dW
	j = dW
	k = P
	goto c
bB:
	db = m.Env.PyErr_Occurred(m)
	a = m.M
	if db == 0 {
		goto b2
	}
	gX = m.G20
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, db, gY)
	a = m.M
	if gZ == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	dc = Fn8582(m, bx)
	a = m.M
	if dc == 0 {
		goto B
	}
	B = dc
	goto ad
bC:
	g3 = m.Env.PyObject_GetAttr(m, B, dd)
	a = m.M
	n = g3
	goto bD
bE:
	g7 = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	D = g7
	goto bF
bG:
	dj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dj {
		goto an
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dk
	if dk != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	dl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dl {
		goto ao
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dm
	if dm != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ao:
	g9 = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[251])))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if do == 0 {
		goto b3
	}
	hb = m.T0[do].(func(*base.Module, int32, int32) int32)(m, c, dn)
	a = m.M
	F = hb
b4:
	bA = 903
	if F == 0 {
		eZ = E
		e0 = bA
		goto W
	}
	aa = m.Env.PyNumber_Negative(m, d)
	a = m.M
	if aa != 0 {
		goto b5
	}
	aj = F
	ak = E
	al = d
	am = n
	an = bA
	ao = 0
	goto y
b3:
	hc = m.Env.PyObject_GetAttr(m, c, dn)
	a = m.M
	F = hc
	goto b4
b5:
	hd = m.G5
	aw = m.Env.PyNumber_Power(m, F, aa, hd)
	a = m.M
	if aw == 0 {
		aj = F
		ak = E
		al = d
		am = n
		an = bA
		ao = aa
		goto y
	}
	dp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dp {
		goto ap
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dq
	if dq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ap:
	dr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dr {
		goto aq
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ds
	if ds != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aq:
	he = *(*int32)(unsafe.Add(a, uint32(n)+4))
	hf = m.G32
	if he == hf {
		goto b6
	}
	ab = 0
	dx = -2147483646
	ax = n
	dy = b5
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
	hg = Fn8572(m, ax, dy, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hg
	if ab == 0 {
		goto G
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dz {
		goto G
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dA
	if dA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
G:
	dB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dB {
		goto ar
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dC
	if dC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	dD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dD {
		goto as
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dE
	if dE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
as:
	dF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dF {
		goto at
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dG
	if dG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
at:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dH == 0 {
		goto B
	}
	e5 = dH
	goto U
b6:
	bB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dt {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dt + 1
b8:
	du = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < du {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = du + 1
b9:
	dv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dv {
		goto au
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dw
	if dw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	ab = bC
	dx = 3
	ax = bB
	dy = b + 128
	goto b7
bU:
	hk = m.Env.PyObject_GetAttr(m, c, dI)
	a = m.M
	x = hk
	goto bV
bW:
	dM = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hm = m.G27
	if dM == hm {
		hn = *(*int32)(unsafe.Add(a, uint32(x)+8))
		aJ = hn & 1
		goto F
	}
	ho = m.G25
	if dM == ho {
		is = *(*float64)(unsafe.Add(a, uint32(x)+8))
		aJ = base.F64_eq(is, float64(0))
		goto F
	}
	dN = 0
	hp = m.Env.PyObject_RichCompare(m, x, dL, int32(2))
	a = m.M
	dO = Fn8694(m, hp)
	a = m.M
	if dO < dN {
		bM = dN
		bN = dK
		goto A
	}
	aJ = dO
	goto F
ca:
	ei = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ei {
		goto av
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ej
	if ej != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
av:
	hM = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[252])))
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	el = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	if el == 0 {
		goto cb
	}
	hO = m.T0[el].(func(*base.Module, int32, int32) int32)(m, c, ek)
	a = m.M
	Q = hO
cc:
	R = 0
	if Q != 0 {
		goto cd
	}
	o = R
	p = d
	q = 0
	r = H
	s = e
	goto a
am:
	eh = 0
	o = eh
	p = d
	q = ef
	r = eg
	s = eh
	goto a
bX:
	d9 = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[242])))
	bH = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[249])))
	hE = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hD, bH, hE)
	a = m.M
	if ay == 0 {
		goto ce
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ea {
		C = ay
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ea + 1
	C = ay
aw:
	hI = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[250])))
	hJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if ee == 0 {
		goto cf
	}
	hK = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, C, ed)
	a = m.M
	e = hK
cg:
	H = 908
	if e != 0 {
		goto ca
	}
	ef = C
	eg = H
	goto am
bY:
	ht = m.Env.PyObject_GetAttr(m, c, dS)
	a = m.M
	P = ht
	goto bZ
ch:
	dX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dX {
		goto ax
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dY
	if dY != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ax:
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dZ {
		goto ay
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d0
	if d0 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ay:
	hv = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[253])))
	hw = m.G5
	if bD == hw {
		goto ci
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(d1)+84))
	hy = m.G33
	if d1 == hy {
		goto az
	}
	if hx&268435456 == 0 {
		goto az
	}
ci:
	hz = m.Env.PyNumber_Remainder(m, bD, G)
	a = m.M
	ad = hz
cj:
	bE = 905
	if ad != 0 {
		goto ck
	}
	o = 0
	p = d
	q = aK
	r = bE
	s = G
	goto a
b0:
	hu = m.G5
	G = m.Env.PyNumber_Power(m, P, ac, hu)
	a = m.M
	if G != 0 {
		goto ch
	}
	dV = ac
	goto b1
az:
	hA = m.Env.PyUnicode_Format(m, bD, G)
	a = m.M
	ad = hA
	goto cj
ck:
	d2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < d2 {
		goto aA
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d3
	if d3 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aA:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ad
	hB = m.G74
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	ae = Fn8572(m, hC, b+132, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ae
	d5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d5 {
		goto aB
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d6
	if d6 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aB:
	if ae == 0 {
		bM = d4
		bN = bE
		goto A
	}
	bF = 0
	Fn8618(m, ae, bF, bF)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d7 {
		goto aC
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d8
	if d8 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aC:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bG
	o = bF
	p = d
	q = bG
	r = bE
	s = bG
	goto a
ce:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto cl
	}
	hF = m.G20
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_GivenExceptionMatches(m, eb, hG)
	a = m.M
	if hH == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	ec = Fn8582(m, bH)
	a = m.M
	if ec == 0 {
		goto X
	}
	C = ec
	goto aw
cf:
	hL = m.Env.PyObject_GetAttr(m, C, ed)
	a = m.M
	e = hL
	goto cg
cb:
	hP = m.Env.PyObject_GetAttr(m, c, ek)
	a = m.M
	Q = hP
	goto cc
cd:
	S = m.Env.PyNumber_Negative(m, Q)
	a = m.M
	if S == 0 {
		o = R
		p = d
		q = Q
		r = H
		s = e
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < em {
		goto aD
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = en
	if en != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aD:
	af = m.Env.PyNumber_Negative(m, d)
	a = m.M
	if af == 0 {
		eo = 0
		g = R
		t = d
		h = eo
		w = H
		i = eo
		j = e
		k = S
		goto c
	}
	hQ = m.G5
	I = m.Env.PyNumber_Power(m, S, af, hQ)
	a = m.M
	if I == 0 {
		g = R
		t = d
		h = af
		w = H
		i = 0
		j = e
		k = S
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ep {
		goto aE
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eq
	if eq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aE:
	er = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < er {
		goto aF
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = es
	if es != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aF:
	hR = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[251])))
	hS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(hS)+72))
	if eu == 0 {
		goto cm
	}
	hT = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, c, et)
	a = m.M
	T = hT
cn:
	if T != 0 {
		goto co
	}
	ev = 0
cp:
	g = R
	t = d
	h = ev
	w = 909
	i = I
	j = e
	k = 0
	goto c
cm:
	hU = m.Env.PyObject_GetAttr(m, c, et)
	a = m.M
	T = hU
	goto cn
cq:
	ew = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ew {
		goto aG
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ex
	if ex != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aG:
	ag = m.Env.PyNumber_Negative(m, d)
	a = m.M
	if ag != 0 {
		goto cr
	}
	g = R
	t = d
	h = 0
	w = 909
	i = I
	j = e
	k = U
	goto c
co:
	U = m.Env.PyNumber_Negative(m, T)
	a = m.M
	if U != 0 {
		goto cq
	}
	ev = T
	goto cp
cr:
	hV = m.G5
	az = m.Env.PyNumber_Power(m, U, ag, hV)
	a = m.M
	if az == 0 {
		g = R
		t = d
		h = ag
		w = 909
		i = I
		j = e
		k = U
		goto c
	}
	ey = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ey {
		goto aH
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ez
	if ez != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aH:
	eA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eA {
		goto aI
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eB
	if eB != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aI:
	hW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hX = m.G32
	if hW == hX {
		goto cs
	}
	ah = 0
	eG = -2147483646
	eH = b6
	aA = e
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ah
	hY = Fn8572(m, aA, eH, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hY
	if ah == 0 {
		goto H
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eI {
		goto H
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eJ
	if eJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
H:
	eK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eK {
		goto aJ
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eL
	if eL != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aJ:
	eM = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eM {
		goto aK
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eN
	if eN != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aK:
	eO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eO {
		aB = H
		goto d
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eP
	if eP == 0 {
		e2 = H
		e3 = aA
		goto V
	}
	aB = H
	goto d
cs:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eC {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eC + 1
cu:
	eD = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eD {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eD + 1
cv:
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eE {
		goto aL
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eF
	if eF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aL:
	ah = bJ
	eG = 3
	eH = b + 128
	aA = bI
	goto ct
bn:
	h0 = m.G27
	if eQ == h0 {
		iu = m.Env.PyLong_AsDouble(m, c)
		a = m.M
		bg = iu
		goto Z
	}
	iv = Fn8783(m, c)
	a = m.M
	bg = iv
	goto Z
bp:
	h3 = m.G27
	if eR == h3 {
		ix = m.Env.PyLong_AsDouble(m, f)
		a = m.M
		bh = ix
		goto aa
	}
	iy = Fn8783(m, f)
	a = m.M
	bh = iy
	goto aa
br:
	h6 = m.Env.PyFloat_FromDouble(m, fH)
	a = m.M
	aL = h6
	goto bs
bg:
	il = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[241])))
	eY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eY {
		l = aP
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eY + 1
	l = aP
	goto b
bh:
	aM = Fn8773(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aM
	eV = 915
	if aM == 0 {
		aR = cg
		aS = eV
		goto h
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ih = m.G25
	if ig == ih {
		ai = aM
		goto Y
	}
	V = 0
	ii = Fn8774(m, b+172)
	a = m.M
	if ii < V {
		g = V
		t = V
		h = V
		w = eV
		i = V
		j = V
		k = V
		goto c
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ai = ij
	goto Y
bj:
	eW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eW {
		l = aN
		goto b
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eX
	if eX != 0 {
		l = aN
		goto b
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	l = aN
	goto b
}
func Fn9434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var cn, gI, j, k, co, gJ, gK, cp, gL, gM, gN, ae, gO, gP, cq, gQ int32
	var cr, gR, gS, gT, gU, aW, gV, bs, af, gW, cs, bt, ct, bu, cu, gX int32
	var ay, S, T, gY, ag, cv, gZ, g0, g1, cw, g2, g3, g4, U, cx, cy int32
	var cz, g5, g6, cA, cB, bv, cC, aX, az, g7, cD, bw, bx, by, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, g8, g9, cQ, cR, cS, cT int32
	var cU, cV, cW, d, f, b, c, bz, ha, hb, g, h, i, e, aY, cX int32
	var ah, hc, hd, cY, he, bA, cZ, bB, c0, c1, bC, bD, c2, c3, hf, hg int32
	var hh, c4, c5, c6, c7, c8, c9, da, db, l, aA, dc, hi, hj, dd, de int32
	var aZ, df, hk, bE, a0, dg, hl, dh, bF, di, dj, aB, hm, hn, ho, hp int32
	var bG, dk, dl, dm, hq, hr, hs, a1, dn, a2, do, bH, dp, bI, dq, dr int32
	var ds, aC, aD, aE, dt, du, bJ, w, dv, dw, ht, dx, hu, a3, at, hv int32
	var au, hw, aF, dy, hx, hy, dz, dA, dB, dC, dD, dE, aG, aH, aI, a4 int32
	var dF, dG, a5, dH, dI, a6, dJ, dK, hz, bK, ai, hA, dL, bL, dM, bM int32
	var dN, hB, aj, x, y, C, dO, hC, dP, dQ, hD, hE, hF, hG, ak, dR int32
	var hH, hI, z, dS, dT, dU, dV, hJ, hK, hL, hM, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, bN, hN, al, V, hO, eb int32
	var hP, hQ, hR, hS, hT, bO, ec, bP, ed, hU, ee, bQ, ef, hV, hW, bR int32
	var eg, eh, a7, ei, ej, ek, a8, el, em, en, eo, ep, eq, er, a9, es int32
	var et, eu, ev, aJ, ba, ew, ex, ey, hX, hY, am, ez, hZ, h0, h1, eA int32
	var h2, h3, h4, av, eB, eC, eD, bb, eE, eF, eG, h5, D, eH, h6, h7 int32
	var h8, eI, h9, eJ, eK, ia, ib, ic, bc, id, eL, ie, eM, ig, ih, aw int32
	var eN, eO, ii, ij, ik, eP, eQ, eR, eS, eT, bS, eU, eV, eW, aK, eX int32
	var il, im, in, io, eY, ip, iq, W, ir, is, aL, aM, eZ, e0, bT, bU int32
	var e1, e2, X, bd, an, be, it, iu, A, e3, e4, e5, e6, e7, iv, iw int32
	var ix, iy, e8, e9, fa, fb, fc, iz, bV, iA, bf, fd, iB, iC, iD, fe int32
	var iE, iF, Y, iG, iH, aN, aO, ff, fg, bW, bX, fh, fi, Z, E, bg int32
	var bh, iI, iJ, iK, ao, fj, aP, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var ft, fu, fv, bi, fw, fx, bY, fy, fz, bZ, fA, iL, fB, iM, ap, iN int32
	var iO, aQ, fC, bj, fD, iP, fE, iQ, iR, iS, b0, bk, fF, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, n, o, p, q, r, s, t, u, v int32
	var fQ, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, fR, cc, cd, ce int32
	var fS, fT, iT, iU, iV, iW, iX, fU, bl, bm, fV, fW, fX, fY, fZ, cf int32
	var iY, aR, bn, aq, aa, iZ, f0, i0, i1, i2, i3, i4, cg, f1, f2, ch int32
	var i5, f3, ci, f4, i6, i7, cj, f5, f6, bo, f7, f8, f9, bp, ga, gb int32
	var gc, gd, ge, gf, gg, gh, gi, ab, F, gj, gk, i8, aS, aT, aU, G int32
	var B, H, I, J, K, ax, L, N, O, P, Q, R, gl, bq, gm, gn int32
	var gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE int32
	var ac, ar, ad, as, i9, gF, aV, br, ck, ja, cl, cm int32
	var gG, gH int64
	_, _, _, _, _, _, _, _, _, _ = g1, hp, hs, hF, h1, h8, ic, in, iD, iX
	cn = 0
	gI = m.G0
	j = gI - 176
	m.G0 = j
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+172)) = cn
	co = j + 164
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gJ {
	case 0:
		goto aO
	case 1:
		goto aP
	case 2:
		goto aQ
	default:
		cl = j
		cm = cn
	}
V:
	m.G0 = cl + 176
	return cm
W:
	ja = *(*int32)(unsafe.Add(a, uint32(ck)+172))
	cl = ck
	cm = ja
	goto V
i:
	*(*int32)(unsafe.Add(a, uint32(aV)+56)) = -1
	Fn9217(m, aV)
	a = m.M
	ck = br
	goto W
b:
	i9 = *(*int32)(unsafe.Add(a, uint32(ar)+88))
	if i9 == 0 {
		aV = ac
		br = ad
		goto i
	}
	gF = m.G1
	Fn9374(m)
	a = m.M
	Fn9206(m, gF+46351, as, gF+3054)
	a = m.M
	aV = ac
	br = ad
	goto i
d:
	gl = *(*int32)(unsafe.Add(a, uint32(B)+92))
	bq = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = ax
	if bq == 0 {
		goto q
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gm {
		goto q
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gn
	if gn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
q:
	if L == 0 {
		goto r
	}
	gp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gp {
		goto r
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gq
	if gq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	if N == 0 {
		goto s
	}
	gr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gr {
		goto s
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gs
	if gs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
s:
	if O == 0 {
		goto t
	}
	gt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gt {
		goto t
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gu
	if gu != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
t:
	if J == 0 {
		goto u
	}
	gv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gv {
		goto u
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gw
	if gw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	if R == 0 {
		goto v
	}
	gx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gx {
		goto v
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gy
	if gy != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	if Q == 0 {
		goto w
	}
	gz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gz {
		goto w
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gA
	if gA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	if H == 0 {
		goto x
	}
	gB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gB {
		goto x
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gC
	if gC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
x:
	if P == 0 {
		ac = G
		ar = B
		ad = I
		as = K
		goto b
	}
	gD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gD {
		ac = G
		ar = B
		ad = I
		as = K
		goto b
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gE
	if gE != 0 {
		ac = G
		ar = B
		ad = I
		as = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	ac = G
	ar = B
	ad = I
	as = K
	goto b
f:
	aU = 0
	G = l0
	B = l1
	H = aU
	I = j
	J = aU
	K = aS
	ax = ay
	L = S
	N = T
	O = aU
	P = aT
	Q = aU
	R = aU
	goto d
c:
	gj = m.G5
	*(*int32)(unsafe.Add(a, uint32(F)+172)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < gk {
		aV = ab
		br = F
		goto i
	}
	i8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i8))) = gk + 1
	aV = ab
	br = F
	goto i
X:
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
	ab = gg
	F = gh
	goto c
Y:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	iY = m.G71
	aR = 0
	bn = 498
	if cf == aR {
		aS = bn
		aT = aR
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(iY)))
	if aq != aa {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = 0
	bo = cf
aS:
	f7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < f7 {
		goto y
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = f8
	if f8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
y:
	f9 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bp = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = ay
	if bp == 0 {
		goto z
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ga {
		goto z
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gb
	if gb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
z:
	if S == 0 {
		goto A
	}
	gc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gc {
		goto A
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gd
	if gd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if T == 0 {
		ab = l0
		F = j
		goto c
	}
	ge = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ge {
		ab = l0
		F = j
		goto c
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gf
	if gf != 0 {
		ab = l0
		F = j
		goto c
	}
	gg = l0
	gh = j
	gi = T
	goto X
Z:
	fZ = 0
	G = d
	B = f
	H = fV
	I = b
	J = fW
	K = fX
	ax = g
	L = h
	N = i
	O = e
	P = fY
	Q = fZ
	R = fZ
	goto d
j:
	fV = 0
	fW = l
	fX = bl
	fY = bm
	goto Z
B:
	fS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fS {
		goto aa
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fT
	if fT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	iT = Fn9373(m)
	a = m.M
	if iT != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cc
	iU = m.G1
	iV = m.G34
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, iU+55638, b+144)
	a = m.M
aT:
	fU = 0
	G = d
	B = f
	H = fU
	I = b
	J = fU
	K = bJ
	ax = g
	L = h
	N = i
	O = e
	P = 0
	Q = ce
	R = at
	goto d
C:
	fR = 0
	G = b1
	B = b2
	H = b3
	I = b4
	J = fR
	K = b5
	ax = b6
	L = b7
	N = b8
	O = b9
	P = ca
	Q = cb
	R = fR
	goto d
a:
	fQ = 0
	b1 = n
	b2 = o
	b3 = fQ
	b4 = p
	b5 = q
	b6 = r
	b7 = s
	b8 = t
	b9 = u
	ca = v
	cb = fQ
	goto C
ab:
	n = d
	o = f
	p = b
	q = fP
	r = g
	s = h
	t = i
	u = e
	v = 0
	goto a
ac:
	n = fI
	o = fJ
	p = fK
	q = 516
	r = fL
	s = fM
	t = fN
	u = fO
	v = 0
	goto a
ad:
	d = l0
	f = l1
	b = j
	c = k
	bz = cQ
	ha = co
	hb = co
	g = cR
	h = cS
	i = cT
	e = cU
	aY = cV
	cX = cW
ae:
	switch bz {
	case 0:
		goto aU
	default:
	}
	iM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if iM == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iN = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	iO = m.G11
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if iN != iO {
		goto aV
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if fC <= bj {
		goto af
	}
	if bj <= fC>>1 {
		goto af
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fD {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fD + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bj + 1
	iP = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(iP+bj<<2))) = aQ
g:
	bz = 0
	goto ae
ag:
	g8 = *(*int32)(unsafe.Add(a, uint32(k)+68))
	g9 = *(*int32)(unsafe.Add(a, uint32(k)+64))
	cQ = 1
	cR = cM
	cS = cN
	cT = cO
	cU = cP
	cV = g8
	cW = g9
	goto ad
aQ:
	cI = *(*int32)(unsafe.Add(a, uint32(k)+52))
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+48))
	gH = 0
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = gH
	cK = *(*int32)(unsafe.Add(a, uint32(k)+60))
	cL = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = gH
	if l2 != 0 {
		cM = cL
		cN = cI
		cO = cK
		cP = cJ
		goto ag
	}
	n = l0
	o = l1
	p = j
	q = 520
	r = cL
	s = cI
	t = cK
	u = cJ
	v = 0
	goto a
aP:
	cE = *(*int32)(unsafe.Add(a, uint32(k)+52))
	cF = *(*int32)(unsafe.Add(a, uint32(k)+48))
	gG = 0
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = gG
	cG = *(*int32)(unsafe.Add(a, uint32(k)+60))
	cH = *(*int32)(unsafe.Add(a, uint32(k)+56))
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = gG
	if l2 == 0 {
		fI = l0
		fJ = l1
		fK = j
		fL = cH
		fM = cE
		fN = cG
		fO = cF
		goto ac
	}
	cM = cH
	cN = cE
	cO = cG
	cP = cF
	goto ag
aO:
	gK = m.G5
	if l2 == gK {
		goto aX
	}
	cp = 495
	if l2 == 0 {
		ac = l0
		ar = l1
		ad = j
		as = cp
		goto b
	}
	gL = m.G1
	gM = m.G16
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	m.Env.PyErr_SetString(m, gN, gL+38801)
	a = m.M
	ac = l0
	ar = l1
	ad = j
	as = cp
	goto b
aX:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+44))
	gO = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	gP = m.G11
	if gO != gP {
		goto aY
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if cq <= gQ>>1 {
		goto aZ
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = cr
	gR = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(gR+cr<<2)))
	aW = gS
ah:
	if aW != 0 {
		goto a0
	}
	ac = l0
	ar = l1
	ad = j
	as = 496
	goto b
aY:
	gU = Fn9419(m, ae)
	a = m.M
	aW = gU
	goto ah
aZ:
	gT = Fn9418(m, ae)
	a = m.M
	aW = gT
	goto ah
a0:
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = aW
	gV = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bs = gV
a1:
	af = *(*int32)(unsafe.Add(a, uint32(bs)))
	if af == 0 {
		goto a2
	}
	gW = m.G5
	if af != gW {
		goto a3
	}
a2:
	cs = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if cs != 0 {
		bs = cs
		goto a1
	}
	bt = 0
	ay = bt
	S = bt
	T = bt
a4:
	gY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(gY)+28))
	if ag != 0 {
		goto a5
	}
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(j))) = cv + 59317
	gZ = m.G17
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, cv+67619, j)
	a = m.M
	goto Y
a3:
	ct = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ct {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ct + 1
a6:
	bu = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cu {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cu + 1
a7:
	gX = m.Env.PyException_GetTraceback(m, af)
	a = m.M
	ay = af
	S = bu
	T = gX
	goto a4
a5:
	cw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cw {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cw + 1
a8:
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+164)) = g2
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(j)+160)) = ag
	U = m.Env.PyObject_VectorcallMethod(m, g4, j+160, int32(-2147483646), int32(0))
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cx {
		goto ai
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cy
	if cy != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ai:
	if U == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = U
	cz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	g5 = m.G11
	if cz == g5 {
		goto a9
	}
	g6 = m.G13
	if cz != g6 {
		goto ba
	}
a9:
	cA = *(*int32)(unsafe.Add(a, uint32(U)))
	if cA <= 1073741823 {
		goto bb
	}
	bw = U
	bx = 0
	by = 0
aj:
	cQ = 0
	cR = ay
	cS = S
	cT = T
	cU = bw
	cV = bx
	cW = by
	goto ad
ba:
	bv = 0
	cC = 502
	aX = m.Env.PyObject_GetIter(m, U)
	a = m.M
	if aX == bv {
		aS = cC
		aT = bv
		goto f
	}
	az = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(g7)+112))
	if cD == az {
		G = l0
		B = l1
		H = az
		I = j
		J = az
		K = cC
		ax = ay
		L = S
		N = T
		O = aX
		P = bv
		Q = az
		R = az
		goto d
	}
	bw = aX
	bx = cD
	by = -1
	goto aj
bb:
	*(*int32)(unsafe.Add(a, uint32(U))) = cA + 1
	cB = 0
	bw = U
	bx = cB
	by = cB
	goto aj
bc:
	n = d
	o = f
	p = b
	q = 522
	r = g
	s = h
	t = i
	u = e
	v = fH
	goto a
aU:
	ah = cX
bd:
	if aY != 0 {
		goto be
	}
	hc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hd = m.G11
	cY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hc != hd {
		goto bf
	}
	if cY <= ah {
		goto k
	}
	he = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(he+ah<<2)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if cZ < 1073741824 {
		c1 = cZ
		bC = bA
		goto ak
	}
	bD = bA
al:
	l = bD
	aA = ah + 1
bg:
	dc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hi = m.G13
	if dc == hi {
		goto bh
	}
	hj = m.G11
	if dc != hj {
		goto bi
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dd != 3 {
		aB = dd
		goto am
	}
	de = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < df {
		bE = de
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = df + 1
	hk = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bE = hk
bj:
	a0 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dg {
		dh = bE
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dg + 1
	hl = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dh = hl
bk:
	bF = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	di = *(*int32)(unsafe.Add(a, uint32(bF)))
	if di <= 1073741823 {
		bI = bF
		dq = di
		dr = aZ
		ds = a0
		goto an
	}
	aC = bF
	aD = aZ
	aE = a0
ao:
	dt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dt {
		aG = aC
		aH = aD
		aI = aE
		goto l
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = du
	if du == 0 {
		dB = aC
		dC = l
		dD = aD
		dE = aE
		goto ap
	}
	aG = aC
	aH = aD
	aI = aE
l:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aH
	if a4 == 0 {
		goto D
	}
	dF = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dF {
		goto D
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dG
	if dG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aI
	if a5 == 0 {
		goto E
	}
	dH = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dH {
		goto E
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = dI
	if dI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aG
	if a6 == 0 {
		goto F
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dJ {
		goto F
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = dK
	if dK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	hz = *(*int32)(unsafe.Add(a, uint32(f)+92))
	bK = hz
bl:
	ai = *(*int32)(unsafe.Add(a, uint32(bK)))
	if ai == 0 {
		goto bm
	}
	hA = m.G5
	if ai != hA {
		goto bn
	}
bm:
	dL = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if dL != 0 {
		bK = dL
		goto bl
	}
	bL = 0
	aj = bL
	x = bL
	y = bL
bo:
	C = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dO {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = dO + 1
bp:
	hC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(hC)+12))
	if dP != 0 {
		goto bq
	}
	dQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dQ + 22310
	hD = m.G17
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_Format(m, hE, dQ+67619, b+96)
	a = m.M
br:
	d8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d8 {
		goto h
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d9
	if d9 != 0 {
		goto h
	}
	ea = C
bs:
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
h:
	bN = *(*int32)(unsafe.Add(a, uint32(f)+88))
	hN = m.G71
	if bN == 0 {
		goto m
	}
	al = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	V = *(*int32)(unsafe.Add(a, uint32(hN)))
	if al != V {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = 0
	a7 = bN
bu:
	ei = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ei {
		goto G
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ej
	if ej != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
G:
	ek = *(*int32)(unsafe.Add(a, uint32(f)+92))
	a8 = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = aj
	if a8 == 0 {
		goto H
	}
	el = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < el {
		goto H
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = em
	if em != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
H:
	if x == 0 {
		goto I
	}
	en = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < en {
		goto I
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eo
	if eo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	if y == 0 {
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ep {
		goto e
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eq
	if eq == 0 {
		goto aq
	}
e:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if hX != 0 {
		goto bv
	}
	hY = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	if hY != 0 {
		ah = aA
		goto bd
	}
bv:
	am = *(*int32)(unsafe.Add(a, uint32(ey)+28))
	if am != 0 {
		goto bw
	}
	ez = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ez + 59317
	hZ = m.G17
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_Format(m, h0, ez+67619, b+16)
	a = m.M
	n = d
	o = f
	p = b
	q = 511
	r = g
	s = h
	t = i
	u = e
	v = 0
	goto a
k:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c4 {
		goto ar
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c5
	if c5 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	if h == 0 {
		goto J
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c6 {
		goto J
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c7
	if c7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if g == 0 {
		goto K
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c8 {
		goto K
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c9
	if c9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	if i == 0 {
		ab = d
		F = b
		goto c
	}
	da = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < da {
		ab = d
		F = b
		goto c
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = db
	if db == 0 {
		gg = d
		gh = b
		gi = i
		goto X
	}
	ab = d
	F = b
	goto c
be:
	c2 = m.T0[aY].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if c2 != 0 {
		l = c2
		aA = ah
		goto bg
	}
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto k
	}
	hf = m.G15
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = Fn9230(m, c3, hg)
	a = m.M
	if hh != 0 {
		goto bx
	}
	n = d
	o = f
	p = b
	q = 502
	r = g
	s = h
	t = i
	u = e
	v = 0
	goto a
ak:
	*(*int32)(unsafe.Add(a, uint32(bC))) = c1 + 1
	bD = bC
	goto al
bf:
	if cY <= ah {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e+16+ah<<2)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < c0 {
		bD = bB
		goto al
	}
	c1 = c0
	bC = bB
	goto ak
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ap:
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	aG = dB
	aH = dD
	aI = dE
	goto l
bi:
	bJ = 502
	w = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if w != 0 {
		goto by
	}
	bl = bJ
	bm = 0
	goto j
an:
	*(*int32)(unsafe.Add(a, uint32(bI))) = dq + 1
	aC = bI
	aD = dr
	aE = ds
	goto ao
bz:
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dn {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dn + 1
bA:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	do = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < do {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = do + 1
bB:
	bH = *(*int32)(unsafe.Add(a, uint32(l)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741824 <= dp {
		aC = bH
		aD = a1
		aE = a2
		goto ao
	}
	bI = bH
	dq = dp
	dr = a1
	ds = a2
	goto an
am:
	if aB < 4 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 3
	hm = m.G1
	hn = m.G34
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_Format(m, ho, hm+106600, b+112)
	a = m.M
	bl = 502
	bm = 0
	goto j
bh:
	dj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dj == 3 {
		goto bz
	}
	aB = dj
	goto am
bC:
	bG = 0
	dk = 502
	if aB < bG {
		bl = dk
		bm = bG
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aB
	dl = m.G1
	if aB == 1 {
		goto bD
	}
	dm = 29060
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dl + dm
	hq = m.G34
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, dl+55638, b+128)
	a = m.M
	bl = dk
	bm = bG
	goto j
bD:
	dm = 107136
	goto bE
by:
	dv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dv {
		goto as
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dw
	if dw != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	ht = m.G1
	dx = 0
	hu = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(hu)+112))
	at = m.T0[a3].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if at == 0 {
		cc = ht + 29060
		cd = 0
		ce = dx
		goto B
	}
	hv = m.G1
	au = m.T0[a3].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if au == 0 {
		cc = hv + 107136
		cd = 1
		ce = dx
		goto B
	}
	hw = m.G1
	aF = m.T0[a3].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aF == 0 {
		cc = hw + 29060
		cd = 2
		ce = au
		goto B
	}
	dy = 0
	hx = m.T0[a3].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	hy = Fn9370(m, hx, 3)
	a = m.M
	if !(dy <= hy) {
		G = d
		B = f
		H = aF
		I = b
		J = dy
		K = bJ
		ax = g
		L = h
		N = i
		O = e
		P = w
		Q = au
		R = at
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dz {
		aG = aF
		aH = at
		aI = au
		goto l
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dA
	if dA != 0 {
		aG = aF
		aH = at
		aI = au
		goto l
	}
	dB = aF
	dC = w
	dD = at
	dE = au
	goto ap
bn:
	dM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dM {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dM + 1
bF:
	bM = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dN {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dN + 1
bG:
	hB = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	aj = ai
	x = bM
	y = hB
	goto bo
aq:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto e
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = C
	hG = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[255])))
	if ak == 0 {
		goto br
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dR {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dR + 1
bH:
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[256])))
	z = m.Env.PyObject_VectorcallMethod(m, hI, b+160, int32(-2147483647), ak)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dS {
		goto at
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dT
	if dT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
at:
	dU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dU {
		goto au
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dV
	if dV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
au:
	if z == 0 {
		goto h
	}
	hJ = m.G26
	if z == hJ {
		goto av
	}
	hK = m.G14
	if z == hK {
		goto av
	}
	hL = m.G5
	if z != hL {
		goto bI
	}
av:
	hM = m.G26
	dX = base.B2i32(z == hM)
bJ:
	dY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dY {
		goto aw
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dZ
	if dZ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aw:
	if dX == 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 1
bK:
	if x == 0 {
		goto L
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d0 {
		goto L
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d1
	if d1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
L:
	if aj == 0 {
		goto M
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d2 {
		goto M
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d3
	if d3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
M:
	if y == 0 {
		goto e
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d4 {
		goto e
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d5
	if d5 != 0 {
		goto e
	}
	goto aq
bL:
	d6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d6 {
		goto h
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d7
	if d7 != 0 {
		goto h
	}
	ea = z
	goto bs
bI:
	dW = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if dW < 0 {
		goto bL
	}
	dX = dW
	goto bJ
m:
	er = *(*int32)(unsafe.Add(a, uint32(f)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(er))) = aj
	if a9 == 0 {
		goto N
	}
	es = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < es {
		goto N
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = et
	if et != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
N:
	if x == 0 {
		goto O
	}
	eu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eu {
		goto O
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ev
	if ev != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	aJ = 0
	ba = 505
	if y == aJ {
		n = d
		o = f
		p = b
		q = ba
		r = g
		s = h
		t = i
		u = e
		v = aJ
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ew {
		n = d
		o = f
		p = b
		q = ba
		r = g
		s = h
		t = i
		u = e
		v = aJ
		goto a
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ex
	if ex != 0 {
		n = d
		o = f
		p = b
		q = ba
		r = g
		s = h
		t = i
		u = e
		v = aJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	n = d
	o = f
	p = b
	q = ba
	r = g
	s = h
	t = i
	u = e
	v = aJ
	goto a
bt:
	hO = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(hO)+84))
	if eb&67108864 == 0 {
		goto bM
	}
	hP = Fn9366(m, al, V)
	a = m.M
	bR = hP
ax:
	if bR == 0 {
		goto m
	}
ay:
	eg = *(*int32)(unsafe.Add(a, uint32(f)+88))
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = eh
	if eg == eh {
		goto G
	}
	a7 = eg
	goto bu
bM:
	hQ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+84))
	if -1 < hR {
		goto n
	}
	if -1 < eb {
		goto n
	}
	hS = *(*int32)(unsafe.Add(a, uint32(al)+84))
	if hS&1073741824 == 0 {
		goto n
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if hT&64 == 0 {
		goto n
	}
	bO = *(*int32)(unsafe.Add(a, uint32(al)+172))
	if bO == 0 {
		goto bN
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if ec < 1 {
		goto m
	}
	bP = bO + 16
	ed = ec
bO:
	hU = *(*int32)(unsafe.Add(a, uint32(bP)))
	if hU == V {
		goto ay
	}
	ee = ed + -1
	if ee == 0 {
		goto m
	}
	bP = bP + 4
	ed = ee
	goto bO
n:
	hW = m.Env.PyErr_GivenExceptionMatches(m, al, V)
	a = m.M
	bR = hW
	goto ax
bN:
	bQ = al
bP:
	if bQ == 0 {
		goto bQ
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bQ)+128))
	if ef != V {
		bQ = ef
		goto bP
	}
	goto ay
bQ:
	hV = m.G23
	bR = base.B2i32(V == hV)
	goto ax
bw:
	eA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eA {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = eA + 1
bR:
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h2
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = am
	av = 0
	eB = m.Env.PyObject_VectorcallMethod(m, h4, b+160, int32(-2147483646), av)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eC {
		goto az
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eD
	if eD != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
az:
	if eB == 0 {
		n = d
		o = f
		p = b
		q = 511
		r = g
		s = h
		t = i
		u = e
		v = av
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eB
	if bb == 0 {
		goto P
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eE {
		goto P
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eF
	if eF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
P:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(eG)+8))
	if h5 == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(eG)+28))
	if D != 0 {
		goto bS
	}
	eH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eH + 59317
	h6 = m.G17
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_Format(m, h7, eH+67619, b+64)
	a = m.M
	n = d
	o = f
	p = b
	q = 513
	r = g
	s = h
	t = i
	u = e
	v = av
	goto a
o:
	eW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(eW)+16))
	if aK != 0 {
		goto bT
	}
	eX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eX + 57890
	il = m.G17
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, eX+67619, b+32)
	a = m.M
	n = d
	o = f
	p = b
	q = 514
	r = g
	s = h
	t = i
	u = e
	v = av
	goto a
bS:
	eI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eI {
		bc = D
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = eI + 1
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(h9)+28))
	if eJ != 0 {
		bc = eJ
		goto aA
	}
	eK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eK + 59317
	ia = m.G17
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, eK+67619, b+80)
	a = m.M
	eO = 513
bU:
	b1 = d
	b2 = f
	b3 = 0
	b4 = b
	b5 = eO
	b6 = g
	b7 = h
	b8 = i
	b9 = e
	ca = av
	cb = D
	goto C
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	ii = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ii
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = D
	eP = m.Env.PyObject_VectorcallMethod(m, ik, b+160, int32(-2147483645), int32(0))
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eQ {
		goto aB
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eR
	if eR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aB:
	eS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eS {
		goto aC
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eT
	if eT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aC:
	if eP == 0 {
		fP = eN
		goto ab
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eP
	eU = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eU {
		goto o
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = eV
	if eV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto o
aA:
	id = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[259])))
	ie = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(ie)+72))
	if eM == 0 {
		goto bW
	}
	ig = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, bc, eL)
	a = m.M
	aw = ig
bX:
	eN = 513
	if aw != 0 {
		goto bV
	}
	eO = eN
	goto bU
bW:
	ih = m.Env.PyObject_GetAttr(m, bc, eL)
	a = m.M
	aw = ih
	goto bX
bT:
	io = m.G5
	if aK == io {
		bV = eW
		goto bY
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eY {
		W = aK
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eY + 1
	ip = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+16))
	W = iq
bZ:
	ir = *(*int32)(unsafe.Add(a, uint32(W)+4))
	is = m.G32
	if ir == is {
		goto b0
	}
	X = 0
	bd = ha
	an = W
	be = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = X
	it = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iu
	A = Fn9199(m, an, bd, be)
	a = m.M
	if X == 0 {
		goto R
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e3 {
		goto R
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e4
	if e4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
R:
	e5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e5 {
		goto aD
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e6
	if e6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aD:
	e7 = 514
	if A == 0 {
		fP = e7
		goto ab
	}
	iv = m.G26
	if A == iv {
		goto aE
	}
	iw = m.G14
	if A == iw {
		goto aE
	}
	ix = m.G5
	if A != ix {
		goto b1
	}
aE:
	iy = m.G26
	fa = base.B2i32(A == iy)
b2:
	fb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fb {
		goto aF
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fc
	if fc != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aF:
	if fa == 0 {
		goto aG
	}
	iz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bV = iz
bY:
	iA = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if iA == 0 {
		goto b3
	}
	bf = *(*int32)(unsafe.Add(a, uint32(bV)+20))
	if bf != 0 {
		goto b4
	}
	fd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fd + 7252
	iB = m.G17
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, fd+67619, b+48)
	a = m.M
	n = d
	o = f
	p = b
	q = 516
	r = g
	s = h
	t = i
	u = e
	v = av
	goto a
b3:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fA = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fA {
		fB = bZ
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fA + 1
	iL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fB = iL
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	Fn9228(m, d+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 2
	cl = b
	cm = fB
	goto V
aG:
	bz = 1
	cX = aA
	goto ae
b4:
	fe = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fe {
		Y = bf
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = fe + 1
	iE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+20))
	Y = iF
b6:
	iG = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	iH = m.G32
	if iG == iH {
		goto b7
	}
	Z = Y
	E = 0
	bg = -2147483647
	bh = hb
S:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = E
	iI = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iJ
	iK = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[260])))
	if ao == 0 {
		fr = Z
		fs = E
		goto b8
	}
	fj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fj {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = fj + 1
b9:
	aP = m.Env.PyObject_Vectorcall(m, Z, bh, bg, ao)
	a = m.M
	if E == 0 {
		goto T
	}
	fk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fk {
		goto T
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fl
	if fl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	fm = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fm {
		goto aH
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fn
	if fn != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aH:
	fo = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fo {
		goto aI
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fp
	if fp != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aI:
	if aP != 0 {
		goto ca
	}
	fq = 0
	fr = fq
	fs = fq
b8:
	b1 = d
	b2 = f
	b3 = fr
	b4 = b
	b5 = 516
	b6 = g
	b7 = h
	b8 = i
	b9 = e
	ca = 0
	cb = fs
	goto C
cb:
	fV = e8
	fW = A
	fX = e7
	fY = 0
	goto Z
b0:
	aL = *(*int32)(unsafe.Add(a, uint32(W)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(W)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eZ {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = eZ + 1
cc:
	e0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = e0 + 1
cd:
	bT = 3
	bU = b + 160
	e1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e1 {
		X = aM
		bd = bU
		an = aL
		be = bT
		goto Q
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e2
	if e2 != 0 {
		X = aM
		bd = bU
		an = aL
		be = bT
		goto Q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	X = aM
	bd = bU
	an = aL
	be = bT
	goto Q
b1:
	e8 = 0
	e9 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if e9 < e8 {
		goto cb
	}
	fa = e9
	goto b2
b7:
	aN = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ff {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ff + 1
ce:
	fg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fg {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fg + 1
cf:
	bW = 2
	bX = b + 160
	fh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fh {
		Z = aN
		E = aO
		bg = bW
		bh = bX
		goto S
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fi
	if fi != 0 {
		Z = aN
		E = aO
		bg = bW
		bh = bX
		goto S
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	Z = aN
	E = aO
	bg = bW
	bh = bX
	goto S
ca:
	ft = Fn9372(m, d, aP, b+172)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fu {
		goto aJ
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fv
	if fv != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aJ:
	if ft == 1 {
		goto cg
	}
	if ft != 0 {
		fI = d
		fJ = f
		fK = b
		fL = g
		fM = h
		fN = i
		fO = e
		goto ac
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fy = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fy {
		goto aK
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = fz
	if fz != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto aG
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aA
	bi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bi == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	fw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fw {
		goto U
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fx
	if fx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 1
	ck = b
	goto W
aL:
	goto bc
aV:
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ap
	b0 = 0
	bk = m.Env.PyObject_VectorcallMethod(m, iS, b+160, int32(-2147483646), b0)
	a = m.M
	if bk == b0 {
		fH = b0
		goto aL
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fF {
		goto g
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fG
	if fG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto g
af:
	fE = 0
	iQ = m.Env.PyList_Append(m, ap, aQ)
	a = m.M
	if fE <= iQ {
		goto g
	}
	fH = fE
	goto aL
aR:
	iZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(iZ)+84))
	if f0&67108864 == 0 {
		goto ch
	}
	i0 = Fn9366(m, aq, aa)
	a = m.M
	cj = i0
aM:
	if cj == 0 {
		aS = bn
		aT = aR
		goto f
	}
aN:
	f5 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = f6
	if f5 == f6 {
		goto y
	}
	bo = f5
	goto aS
ch:
	i1 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+84))
	if -1 < i2 {
		goto p
	}
	if -1 < f0 {
		goto p
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aq)+84))
	if i3&1073741824 == 0 {
		goto p
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if i4&64 == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aq)+172))
	if cg == 0 {
		goto ci
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	if f1 < 1 {
		aS = bn
		aT = aR
		goto f
	}
	f2 = f1
	ch = cg + 16
cj:
	i5 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if i5 == aa {
		goto aN
	}
	f3 = f2 + -1
	if f3 == 0 {
		aS = bn
		aT = aR
		goto f
	}
	f2 = f3
	ch = ch + 4
	goto cj
p:
	i7 = m.Env.PyErr_GivenExceptionMatches(m, aq, aa)
	a = m.M
	cj = i7
	goto aM
ci:
	ci = aq
ck:
	if ci == 0 {
		goto cl
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ci)+128))
	if f4 != aa {
		ci = f4
		goto ck
	}
	goto aN
cl:
	i6 = m.G23
	cj = base.B2i32(aa == i6)
	goto aM
}
func Fn9529(m *base.Module, l0 int32) int32 {
	a := m.M
	var as, dR, d, dS, bb, dT, dU, dV, bc, bd, at, aG, be, bf, bg, bh int32
	var bi, bj, aH, dW, dX, dY, dZ, aI, bk, aJ, bl, d0, bm, aK, d1, bn int32
	var d2, bo, bp, bq, br, bs, bt, bu, aL, g, W, bv, bw, aM, d3, d4 int32
	var H, au, s, d5, d6, bx, by, d7, bz, bA, aN, X, d8, d9, aO, av int32
	var aP, aQ, aw, ax, aR, aS, ay, aT, ea, eb, bB, bC, az, ec, aA, bD int32
	var bE, ed, bF, bG, aU, aB, bH, ee, bI, bJ, aV, aW, bK, bL, bM, bN int32
	var bO, aX, aY, ef, eg, eh, bP, I, ei, bQ, ej, bR, aZ, ek, bS, el int32
	var bT, em, en, bU, Y, bV, bW, bX, bY, eo, ep, a0, eq, er, es, bZ int32
	var b0, b1, et, eu, ev, ew, a1, ex, ey, ez, eA, a2, eB, eC, b2, eD int32
	var eE, eF, eG, eH, eI, eJ, b3, a3, eK, eL, eM, eN, k, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, eY, J, b4, eZ, e0, e1, b5, b6, Z int32
	var e2, e3, e4, e5, t, e6, b7, e7, e8, e9, b8, b9, aa, fa, fb, fc int32
	var fd, u, fe, ca, ff, fg, fh, cb, cc, ab, fi, fj, fk, fl, v, fm int32
	var cd, fn, fo, fp, ce, cf, ac, fq, fr, fs, ft, w, fu, cg, fv, fw int32
	var fx, ch, ci, ad, fy, fz, fA, fB, x, fC, cj, fD, fE, fF, ck, cl int32
	var ae, fG, fH, fI, fJ, y, fK, cm, fL, fM, fN, cn, co, af, fO, fP int32
	var fQ, fR, z, fS, cp, fT, fU, fV, cq, cr, ag, fW, fX, fY, fZ, A int32
	var f0, cs, f1, f2, f3, ct, cu, ah, f4, f5, f6, f7, B, f8, cv, f9 int32
	var ga, gb, cw, cx, ai, gc, gd, ge, gf, C, gg, cy, gh, gi, gj, cz int32
	var cA, aj, gk, gl, gm, gn, D, gp, cB, gq, gr, gs, cC, cD, ak, gt int32
	var gu, gv, gw, E, gx, cE, gy, gz, gA, cF, cG, al, gB, gC, gD, gE int32
	var F, gF, cH, gG, gH, gI, cI, cJ, am, gJ, gK, gL, gM, G, gN, cK int32
	var gO, gP, gQ, cL, cM, l, a4, gR, gS, gT, gU, gV, gW, gX, gY, an int32
	var gZ, g0, g1, g2, o, g3, ao, cN, g4, g5, g6, cO, cP, ap, g7, g8 int32
	var g9, ha, p, hb, hc, a5, cQ, cR, hd, he, hf, cS, cT, aq, hg, hh int32
	var hi, hj, q, hk, hl, a6, cU, cV, hm, hn, ho, cW, cX, K, cY, hp int32
	var hq, L, hr, cZ, c0, hs, ht, hu, hv, hw, hx, aC, c1, c2, c3, hy int32
	var hz, hA, j, hB, hC, N, c4, hD, hE, hF, c5, c6, hG, hH, O, c7 int32
	var hI, hJ, hK, c8, c9, hL, hM, P, da, hN, hO, hP, db, dc, hQ, hR int32
	var Q, dd, hS, hT, hU, de, df, hV, hW, R, dg, hX, hY, hZ, dh, di int32
	var h0, h1, S, h2, h3, dj, dk, dl, h4, h5, dm, T, dn, h6, h7, h8 int32
	var do, dp, U, h9, ia, n, ib, dq, ic, dr, id, ie, V, aD, ds, ar int32
	var dt, du, ig, ih, aE, dv, dw, dx, dy, r, dz, dA, ii, ij, ik, dB int32
	var il, im, in, dC, dD, dE, io, ip, iq, h, i, dF, dG, e, f, dH int32
	var dI, dJ, ir, is, it, a7, a8, dK, dL, b, c, iu, dM, iv, iw, a9 int32
	var dN, aF, ix, dO, dP, iy, iz, iA, iB, iC, iD, dQ, ba int32
	var iE int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d0, e6, fe, fm, fu, fC, fK, fS, f0, f8, gg, gp, gx, gF, gN, g3
	_, _ = hb, hk
	as = 0
	dR = m.G0
	d = dR - 272
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = as
	dS = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[262])))
	if bb == as {
		goto S
	}
	if bb == l0 {
		ba = as
		goto i
	}
	dT = m.G1
	dU = m.G6
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	m.Env.PyErr_SetString(m, dV, dT+103803)
	a = m.M
	ba = -1
i:
	m.G0 = d + 272
	return ba
S:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = l0
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bc {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bc + 1
T:
	bd = m.G1
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[262]))) = l0
	at = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[263]))) = at
	aG = 0
	if at != 0 {
		goto U
	}
	b = aG
	c = 1
a:
	iu = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[262])))
	if dM == 0 {
		goto V
	}
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[263])))
	if b^1|base.B2i32(iw == 0) != 0 {
		aF = dM
		goto W
	}
	a9 = m.G1
	Fn9546(m, a9+44737, c, a9+2456)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[262])))
	if dN == 0 {
		goto e
	}
	aF = dN
W:
	ix = m.G1
	*(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[262]))) = 0
	dO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dO {
		goto e
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dP
	if dP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
e:
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[262])))
	if iD != 0 {
		goto X
	}
	dQ = -1
Y:
	ba = dQ
	goto i
U:
	be = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < be {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = be + 1
Z:
	bf = m.G1
	bg = m.Env.PyImport_AddModuleRef(m, bf+20945)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[264]))) = bg
	if bg == 0 {
		b = aG
		c = 1
		goto a
	}
	bh = m.G1
	bi = m.Env.PyImport_AddModuleRef(m, bh+68677)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[265]))) = bi
	if bi == 0 {
		b = aG
		c = 1
		goto a
	}
	bj = 0
	aH = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[262])))
	dX = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[264])))
	dY = m.Env.PyObject_SetAttrString(m, dW, aH+88284, dX)
	a = m.M
	if !(bj <= dY) {
		b = bj
		c = 1
		goto a
	}
	dZ = m.G7
	aI = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if aI&-65536 == 51314688 {
		goto aa
	}
	bk = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(aI) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(aI)>>(uint(bk)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aJ + 44742
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aJ + 57881
	bl = d + 64
	d0 = m.Env.PyOS_snprintf(m, bl, int32(200), aJ+79303, d+bk)
	a = m.M
	bm = 1
	aK = 0
	d1 = m.Env.PyErr_WarnEx(m, aK, bl, bm)
	a = m.M
	if d1 < aK {
		b = aK
		c = bm
		goto a
	}
aa:
	bn = 0
	d2 = m.G1
	bo = m.Env.PyTuple_New(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[266]))) = bo
	if bo == 0 {
		b = bn
		c = 1
		goto a
	}
	bp = 0
	bq = m.G1
	br = m.Env.PyBytes_FromStringAndSize(m, bq+107136, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[267]))) = br
	if br == 0 {
		b = bp
		c = 1
		goto a
	}
	bs = 0
	bt = m.G1
	bu = m.Env.PyUnicode_FromStringAndSize(m, bt+107136, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[268]))) = bu
	if bu == 0 {
		b = bs
		c = 1
		goto a
	}
	aL = 0
	g = m.Env.PyBytes_FromStringAndSize(m, aL, int32(7922))
	a = m.M
	if g == aL {
		b = aL
		c = 1
		goto a
	}
	W = g + 16
	bv = 0
	bw = bv
	aM = bv
ab:
	d3 = m.G1
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3+509392+aM))))
	H = bw
	au = d4 | 65280
	s = aM + 1
ac:
	if au&1 == 0 {
		goto ad
	}
	d5 = m.G1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+509392+s))))
	*(*uint8)(unsafe.Add(a, uint32(W+H))) = uint8(d6)
	bx = 1
	aw = H + bx
	ax = s + bx
ae:
	if 7922 <= uint32(aw) {
		goto af
	}
	if au&512 == 0 {
		bw = aw
		aM = ax
		goto ab
	}
	H = aw
	au = int32(uint32(au) >> 1)
	s = ax
	goto ac
af:
	if ax != 5347 {
		goto ag
	}
	aR = 0
	aS = aR
	ay = aR
	aT = aR
ah:
	ea = m.G1
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(ea+508864+ay))))
	bB = eb & 8191
	bC = 0
	az = m.Env.PyUnicode_DecodeUTF8(m, W+aS, bB, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = az
	if az == bC {
		aA = az
		goto j
	}
	if uint32(aT) < 9 {
		aA = az
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, d+64)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(d)+64))
	aA = ec
j:
	if aA != 0 {
		goto ai
	}
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	b = 0
	c = 1
	goto a
ad:
	by = s + 2
	d7 = m.G1
	bz = d7 + 509392 + s
	bA = int32(*(*int8)(unsafe.Add(a, uint32(bz))))
	aN = bA & 255
	X = int32(*(*uint8)(unsafe.Add(a, uint32(bz+1))))
	if bA <= -1 {
		goto aj
	}
	aO = by
	av = X
	aP = aN
l:
	aQ = av + 3
	if aQ == 0 {
		goto ak
	}
	base.MemoryCopy(m, W+H, W+(H-(aP+av))+-3, aQ)
ak:
	aw = aQ + H
	ax = aO
	goto ae
aj:
	if !(base.I32_extend8_s(X) < 0) {
		aO = by
		av = X & 31
		aP = X<<2&384 + aN
		goto l
	}
	d8 = m.G1
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8+509392+s+2))))
	aO = s + 3
	av = d9
	aP = X<<7&16256 + aN
	goto l
ag:
	ir = m.G1
	is = m.G6
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	m.Env.PyErr_SetString(m, it, ir+77807)
	a = m.M
	a7 = 1
	a8 = 0
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dK {
		b = a8
		c = a7
		goto a
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dL
	if dL != 0 {
		b = a8
		c = a7
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = a8
	c = a7
	goto a
al:
	aU = bF
	aB = -68
am:
	bH = m.G1
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(bH+509312+aB+68))))
	bI = ee & 511
	bJ = m.Env.PyBytes_FromStringAndSize(m, W+aU, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH+989988+aB+704))) = bJ
	if bJ != 0 {
		goto an
	}
	aV = 1
	aW = 0
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		b = aW
		c = aV
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		b = aW
		c = aV
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b = aW
	c = aV
	goto a
ai:
	ed = m.G1
	*(*int32)(unsafe.Add(a, uint32(ed+989988+ay+200))) = aA
	bF = aS + bB
	bG = aT + 1
	if bG != 109 {
		aS = bF
		ay = ay + 4
		aT = bG
		goto ah
	}
	goto al
ao:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto m
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	aX = 200
ap:
	aY = 1
	ef = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(ef+989988+aX)))
	eh = m.Env.PyObject_Hash(m, eg)
	a = m.M
	if eh == -1 {
		goto aq
	}
	bP = aX + 4
	if bP != 704 {
		aX = bP
		goto ap
	}
	I = 0
	ei = m.G1
	bQ = m.Env.PyLong_FromLong(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[269]))) = bQ
	if bQ == I {
		b = I
		c = aY
		goto a
	}
	ej = m.G1
	bR = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[270]))) = bR
	if bR == 0 {
		b = I
		c = aY
		goto a
	}
	aZ = 1
	ek = m.G1
	bS = m.Env.PyLong_FromLong(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[271]))) = bS
	if bS == 0 {
		b = I
		c = aZ
		goto a
	}
	el = m.G1
	bT = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[272]))) = bT
	if bT == 0 {
		b = I
		c = aZ
		goto a
	}
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em != 0 {
		goto c
	}
	en = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = en
	bU = 1
	Y = m.Env.PyTuple_Pack(m, bU, d)
	a = m.M
	if Y == 0 {
		goto ar
	}
	bV = m.G1
	bW = Fn9530(m, 0, bV+861408, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[273]))) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bX {
		a0 = bW
		goto as
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bY
	if bY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
at:
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[273])))
	a0 = ep
as:
	if a0 != 0 {
		bZ = a0
		goto n
	}
ar:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto au
	}
	b = bU
	c = 1
	goto a
an:
	bM = aB + 4
	if bM != 0 {
		aU = aU + bI
		aB = bM
		goto am
	}
	goto ao
c:
	dJ = 1
	b = dJ
	c = dJ
	goto a
b:
	dH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dH {
		b = b3
		c = e
		goto a
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dI
	if dI != 0 {
		b = b3
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = 1
	c = e
	goto a
d:
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	if dF <= 1073741823 {
		goto av
	}
	b = 1
	c = h
	goto a
aw:
	io = *(*int32)(unsafe.Add(a, uint32(d)+60))
	ip = *(*int32)(unsafe.Add(a, uint32(d)+56))
	iq = *(*int32)(unsafe.Add(a, uint32(d)+52))
	Fn9542(m, K, io, ip, iq)
	a = m.M
	b = 1
	c = 597
	goto a
aq:
	b = 0
	c = aY
	goto a
n:
	b0 = m.G1
	b1 = Fn9530(m, bZ, b0+861496, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[274]))) = b1
	if b1 != 0 {
		goto ax
	}
	et = m.Env.PyErr_Occurred(m)
	a = m.M
	if et != 0 {
		goto c
	}
ax:
	eu = m.Env.PyErr_Occurred(m)
	a = m.M
	if eu != 0 {
		goto c
	}
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[275])))
	if ew == 0 {
		goto ay
	}
	a1 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[262])))
	ey = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[276])))
	ez = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[277])))
	eA = m.Env.PyObject_SetAttr(m, ex, ey, ez)
	a = m.M
	if eA < 0 {
		goto c
	}
ay:
	a2 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a2 == 0 {
		goto c
	}
	eB = m.G1
	eC = m.Env.PyDict_GetItemString(m, a2, eB+44742)
	a = m.M
	if eC != 0 {
		goto az
	}
	b2 = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[262])))
	eE = m.Env.PyDict_SetItemString(m, a2, b2+44742, eD)
	a = m.M
	if eE < 0 {
		goto c
	}
az:
	eF = Fn9531(m)
	a = m.M
	if eF < 0 {
		goto c
	}
	eG = Fn9532(m)
	a = m.M
	if eG < 0 {
		goto c
	}
	eH = Fn9533(m)
	a = m.M
	if eH < 0 {
		goto c
	}
	eI = Fn9534(m)
	a = m.M
	if eI < 0 {
		goto c
	}
	eJ = Fn9535(m)
	a = m.M
	if eJ < 0 {
		goto c
	}
	b3 = 1
	a3 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[263])))
	eL = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[278])))
	eM = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[279])))
	eN = m.Env.PyDict_SetItem(m, eK, eL, eM)
	a = m.M
	if 0 <= eN {
		goto aA
	}
	b = 1
	c = 35
	goto a
au:
	er = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[273])))
	bZ = es
	goto n
aA:
	k = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = eX
	iE = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = iE
	eY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = eY
	J = Fn9536(m, d+64, 13)
	a = m.M
	if J == 0 {
		b = 1
		c = 129
		goto a
	}
	b4 = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[263])))
	e0 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[292])))
	e1 = m.Env.PyDict_SetItem(m, eZ, e0, J)
	a = m.M
	if !(0 <= e1) {
		e = 129
		f = J
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b5 {
		goto o
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b6
	if b6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	Z = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[280])))
	e3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[293])))
	e4 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[263])))
	e5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[294])))
	t = Fn9537(m, Z+861136, e2, e3, e4, e5)
	a = m.M
	if t == 0 {
		b = 1
		c = 133
		goto a
	}
	e6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	b7 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[263])))
	e8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[280])))
	e9 = m.Env.PyDict_SetItem(m, e7, e8, t)
	a = m.M
	if !(0 <= e9) {
		e = 133
		f = t
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b8 {
		goto p
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b9
	if b9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	aa = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[281])))
	fb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[293])))
	fc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[263])))
	fd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[295])))
	u = Fn9537(m, aa+861152, fa, fb, fc, fd)
	a = m.M
	if u == 0 {
		b = 1
		c = 138
		goto a
	}
	fe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	ca = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[263])))
	fg = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[281])))
	fh = m.Env.PyDict_SetItem(m, ff, fg, u)
	a = m.M
	if !(0 <= fh) {
		e = 138
		f = u
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto q
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cc
	if cc != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
q:
	ab = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[283])))
	fj = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[293])))
	fk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[263])))
	fl = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[296])))
	v = Fn9537(m, ab+861168, fi, fj, fk, fl)
	a = m.M
	if v == 0 {
		b = 1
		c = 148
		goto a
	}
	fm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	cd = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[263])))
	fo = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[283])))
	fp = m.Env.PyDict_SetItem(m, fn, fo, v)
	a = m.M
	if !(0 <= fp) {
		e = 148
		f = v
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ce {
		goto r
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cf
	if cf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
r:
	ac = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[284])))
	fr = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[293])))
	fs = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[263])))
	ft = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[297])))
	w = Fn9537(m, ac+861184, fq, fr, fs, ft)
	a = m.M
	if w == 0 {
		b = 1
		c = 164
		goto a
	}
	fu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	cg = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[263])))
	fw = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[284])))
	fx = m.Env.PyDict_SetItem(m, fv, fw, w)
	a = m.M
	if !(0 <= fx) {
		e = 164
		f = w
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ch {
		goto s
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ci
	if ci != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	ad = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[282])))
	fz = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[293])))
	fA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[263])))
	fB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[298])))
	x = Fn9537(m, ad+861200, fy, fz, fA, fB)
	a = m.M
	if x == 0 {
		b = 1
		c = 171
		goto a
	}
	fC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	cj = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[263])))
	fE = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[282])))
	fF = m.Env.PyDict_SetItem(m, fD, fE, x)
	a = m.M
	if !(0 <= fF) {
		e = 171
		f = x
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ck {
		goto t
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cl
	if cl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	ae = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[286])))
	fH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[293])))
	fI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[263])))
	fJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[299])))
	y = Fn9537(m, ae+861216, fG, fH, fI, fJ)
	a = m.M
	if y == 0 {
		b = 1
		c = 182
		goto a
	}
	fK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	cm = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[263])))
	fM = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[286])))
	fN = m.Env.PyDict_SetItem(m, fL, fM, y)
	a = m.M
	if !(0 <= fN) {
		e = 182
		f = y
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cn {
		goto u
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = co
	if co != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	af = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[288])))
	fP = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[293])))
	fQ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[263])))
	fR = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[300])))
	z = Fn9537(m, af+861232, fO, fP, fQ, fR)
	a = m.M
	if z == 0 {
		b = 1
		c = 192
		goto a
	}
	fS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	cp = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[263])))
	fU = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[288])))
	fV = m.Env.PyDict_SetItem(m, fT, fU, z)
	a = m.M
	if !(0 <= fV) {
		e = 192
		f = z
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cq {
		goto v
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cr
	if cr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	ag = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[285])))
	fX = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[293])))
	fY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[263])))
	fZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[301])))
	A = Fn9537(m, ag+861248, fW, fX, fY, fZ)
	a = m.M
	if A == 0 {
		b = 1
		c = 199
		goto a
	}
	f0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	cs = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[263])))
	f2 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[285])))
	f3 = m.Env.PyDict_SetItem(m, f1, f2, A)
	a = m.M
	if !(0 <= f3) {
		e = 199
		f = A
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ct {
		goto w
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cu
	if cu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	ah = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[289])))
	f5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[293])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[263])))
	f7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[302])))
	B = Fn9537(m, ah+861264, f4, f5, f6, f7)
	a = m.M
	if B == 0 {
		b = 1
		c = 204
		goto a
	}
	f8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	cv = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[263])))
	ga = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[289])))
	gb = m.Env.PyDict_SetItem(m, f9, ga, B)
	a = m.M
	if !(0 <= gb) {
		e = 204
		f = B
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cw {
		goto x
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cx
	if cx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	ai = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[287])))
	gd = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[293])))
	ge = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[263])))
	gf = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[303])))
	C = Fn9537(m, ai+861280, gc, gd, ge, gf)
	a = m.M
	if C == 0 {
		b = 1
		c = 211
		goto a
	}
	gg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	cy = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[263])))
	gi = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[287])))
	gj = m.Env.PyDict_SetItem(m, gh, gi, C)
	a = m.M
	if !(0 <= gj) {
		e = 211
		f = C
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cz {
		goto y
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cA
	if cA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	aj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[304])))
	gl = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[293])))
	gm = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[263])))
	gn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[305])))
	D = Fn9537(m, aj+861296, gk, gl, gm, gn)
	a = m.M
	if D == 0 {
		b = 1
		c = 221
		goto a
	}
	gp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	cB = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[263])))
	gr = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[304])))
	gs = m.Env.PyDict_SetItem(m, gq, gr, D)
	a = m.M
	if !(0 <= gs) {
		e = 221
		f = D
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cC {
		goto z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cD
	if cD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	ak = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[306])))
	gu = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[293])))
	gv = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[263])))
	gw = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[307])))
	E = Fn9537(m, ak+861312, gt, gu, gv, gw)
	a = m.M
	if E == 0 {
		b = 1
		c = 274
		goto a
	}
	gx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	cE = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[263])))
	gz = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[306])))
	gA = m.Env.PyDict_SetItem(m, gy, gz, E)
	a = m.M
	if !(0 <= gA) {
		e = 274
		f = E
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cF {
		goto A
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cG
	if cG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
A:
	al = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[308])))
	gC = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[293])))
	gD = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[263])))
	gE = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[309])))
	F = Fn9537(m, al+861328, gB, gC, gD, gE)
	a = m.M
	if F == 0 {
		b = 1
		c = 294
		goto a
	}
	gF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	cH = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[263])))
	gH = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[308])))
	gI = m.Env.PyDict_SetItem(m, gG, gH, F)
	a = m.M
	if !(0 <= gI) {
		e = 294
		f = F
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cI {
		goto B
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cJ
	if cJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
B:
	am = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[310])))
	gK = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[293])))
	gL = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[263])))
	gM = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[311])))
	G = Fn9537(m, am+861344, gJ, gK, gL, gM)
	a = m.M
	if G == 0 {
		b = 1
		c = 309
		goto a
	}
	gN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	cK = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[263])))
	gP = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[310])))
	gQ = m.Env.PyDict_SetItem(m, gO, gP, G)
	a = m.M
	if !(0 <= gQ) {
		e = 309
		f = G
		goto b
	}
	cL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cL {
		goto C
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cM
	if cM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		b = 1
		c = 330
		goto a
	}
	a4 = 330
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[312])))
	gT = m.G5
	gU = m.Env.PyDict_SetItem(m, l, gS, gT)
	a = m.M
	if gU < 0 {
		e = a4
		f = l
		goto b
	}
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[313])))
	gX = m.G14
	gY = m.Env.PyDict_SetItem(m, l, gW, gX)
	a = m.M
	if gY < 0 {
		e = a4
		f = l
		goto b
	}
	an = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[291])))
	g0 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[293])))
	g1 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[263])))
	g2 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[314])))
	o = Fn9537(m, an+861360, gZ, g0, g1, g2)
	a = m.M
	if o == 0 {
		e = a4
		f = l
		goto b
	}
	g3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = l
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ao + 1
	if ao == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	cN = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[263])))
	g5 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[291])))
	g6 = m.Env.PyDict_SetItem(m, g4, g5, o)
	a = m.M
	if !(0 <= g6) {
		h = 330
		i = o
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cO {
		goto D
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cP
	if cP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	ap = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[315])))
	g8 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[293])))
	g9 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[263])))
	ha = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[316])))
	p = Fn9537(m, ap+861376, g7, g8, g9, ha)
	a = m.M
	if p == 0 {
		b = 1
		c = 477
		goto a
	}
	hb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	hc = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = a5
	cQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cQ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cQ + 1
aB:
	cR = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[263])))
	he = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[315])))
	hf = m.Env.PyDict_SetItem(m, hd, he, p)
	a = m.M
	if !(0 <= hf) {
		h = 477
		i = p
		goto d
	}
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		goto E
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cT
	if cT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	aq = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[290])))
	hh = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[293])))
	hi = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[263])))
	hj = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[318])))
	q = Fn9537(m, aq+861392, hg, hh, hi, hj)
	a = m.M
	if q == 0 {
		b = 1
		c = 537
		goto a
	}
	hk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	hl = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = a6
	cU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cU + 1
aC:
	cV = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[263])))
	hn = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[290])))
	ho = m.Env.PyDict_SetItem(m, hm, hn, q)
	a = m.M
	if !(0 <= ho) {
		h = 537
		i = q
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cW {
		goto F
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cX
	if cX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9538(m, K, d+60, d+56, d+52)
	a = m.M
	cY = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[320])))
	L = Fn9539(m, hq, d+64, 1)
	a = m.M
	if L == 0 {
		goto G
	}
	hr = Fn9540(m, L)
	a = m.M
	if hr < 0 {
		goto G
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cZ {
		goto H
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c0
	if c0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	hs = *(*int32)(unsafe.Add(a, uint32(d)+60))
	Fn9528(m, hs)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(d)+56))
	Fn9528(m, ht)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(d)+52))
	Fn9528(m, hu)
	a = m.M
aD:
	j = 1
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[286])))
	N = Fn9543(m, hC)
	a = m.M
	if N != 0 {
		goto aE
	}
	b = j
	c = 602
	goto a
G:
	Fn9528(m, L)
	a = m.M
	hv = m.G3
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = Fn9541(m, K, hw)
	a = m.M
	if hx == 0 {
		goto aw
	}
	aC = *(*int32)(unsafe.Add(a, uint32(K)+88))
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(K)+88)) = c1
	if aC == c1 {
		goto h
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c2 {
		goto h
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c3
	if c3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
h:
	hy = *(*int32)(unsafe.Add(a, uint32(d)+60))
	hz = *(*int32)(unsafe.Add(a, uint32(d)+56))
	hA = *(*int32)(unsafe.Add(a, uint32(d)+52))
	Fn9542(m, K, hy, hz, hA)
	a = m.M
	goto aD
aE:
	c4 = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[263])))
	hE = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[321])))
	hF = m.Env.PyDict_SetItem(m, hD, hE, N)
	a = m.M
	if !(0 <= hF) {
		h = 602
		i = N
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c5 {
		goto I
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c6
	if c6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[288])))
	O = Fn9543(m, hH)
	a = m.M
	if O == 0 {
		b = j
		c = 603
		goto a
	}
	c7 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[263])))
	hJ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[322])))
	hK = m.Env.PyDict_SetItem(m, hI, hJ, O)
	a = m.M
	if !(0 <= hK) {
		h = 603
		i = O
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c8 {
		goto J
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c9
	if c9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[285])))
	P = Fn9543(m, hM)
	a = m.M
	if P == 0 {
		b = j
		c = 604
		goto a
	}
	da = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[263])))
	hO = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[323])))
	hP = m.Env.PyDict_SetItem(m, hN, hO, P)
	a = m.M
	if !(0 <= hP) {
		h = 604
		i = P
		goto d
	}
	db = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < db {
		goto K
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dc
	if dc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[289])))
	Q = Fn9543(m, hR)
	a = m.M
	if Q == 0 {
		b = j
		c = 605
		goto a
	}
	dd = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[263])))
	hT = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[324])))
	hU = m.Env.PyDict_SetItem(m, hS, hT, Q)
	a = m.M
	if !(0 <= hU) {
		h = 605
		i = Q
		goto d
	}
	de = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < de {
		goto L
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = df
	if df != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
L:
	hV = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[287])))
	R = Fn9543(m, hW)
	a = m.M
	if R == 0 {
		b = j
		c = 606
		goto a
	}
	dg = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[263])))
	hY = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[325])))
	hZ = m.Env.PyDict_SetItem(m, hX, hY, R)
	a = m.M
	if !(0 <= hZ) {
		h = 606
		i = R
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dh {
		goto M
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = di
	if di != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
M:
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[276])))
	S = Fn9543(m, h1)
	a = m.M
	if S == 0 {
		b = j
		c = 608
		goto a
	}
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[277])))
	dj = Fn9544(m, S, h3)
	a = m.M
	if !(0 <= dj) {
		h = 608
		i = S
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dk {
		goto N
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dl
	if dl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
N:
	if dj == 0 {
		goto f
	}
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[326])))
	dm = 0
	T = Fn9539(m, h5, dm, dm)
	a = m.M
	if T != 0 {
		goto aF
	}
	b = j
	c = 610
	goto a
aG:
	if 1073741823 < aD {
		b = j
		c = U
		goto a
	}
	dE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dE
	if dE != 0 {
		b = j
		c = U
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	b = j
	c = U
	goto a
f:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		goto c
	}
	dz = 1
	dA = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[327])))
	ij = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[328])))
	ik = m.Env.PyDict_SetItem(m, r, ii, ij)
	a = m.M
	if ik < 0 {
		h = dz
		i = r
		goto d
	}
	dB = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[263])))
	im = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[329])))
	in = m.Env.PyDict_SetItem(m, il, im, r)
	a = m.M
	if in < 0 {
		h = dz
		i = r
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dC {
		goto e
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dD
	if dD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto e
aF:
	dn = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[263])))
	h7 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[326])))
	h8 = m.Env.PyDict_SetItem(m, h6, h7, T)
	a = m.M
	if !(0 <= h8) {
		h = 610
		i = T
		goto d
	}
	do = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < do {
		goto O
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dp
	if dp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	U = 611
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[326])))
	n = Fn9543(m, ia)
	a = m.M
	if n == 0 {
		b = j
		c = U
		goto a
	}
	ib = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[330])))
	ic = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(ic)+72))
	if dr == 0 {
		goto aH
	}
	id = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, n, dq)
	a = m.M
	V = id
aI:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if V == 0 {
		goto aG
	}
	if 1073741823 < aD {
		goto P
	}
	ds = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ds
	if ds != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 0
	ar = Fn9545(m, V, d+68, -2147483648)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dt {
		goto Q
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = du
	if du != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
Q:
	if ar == 0 {
		b = j
		c = U
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 0
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ar
	aE = Fn9545(m, ih, d+68, -2147483647)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dv {
		goto R
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dw
	if dw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
R:
	if aE == 0 {
		b = j
		c = U
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dx {
		goto f
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dy
	if dy != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	goto f
aH:
	ie = m.Env.PyObject_GetAttr(m, n, dq)
	a = m.M
	V = ie
	goto aI
av:
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dG
	if dG != 0 {
		b = 1
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = 1
	c = h
	goto a
V:
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy != 0 {
		goto e
	}
	iz = m.G1
	iA = m.G3
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	m.Env.PyErr_SetString(m, iB, iz+44737)
	a = m.M
	goto e
X:
	dQ = 0
	goto Y
}
func Fn9891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b0, fy, b, fz, a9, ba, b1, fA, fB, G, aS, fC, fD, fE, aT, b2 int32
	var n, aU, b3, fF, fG, b4, c, b5, b6, aV, fH, fI, fJ, b7, b8, b9 int32
	var ca, am, k, fK, cb, bb, fL, fM, fN, fO, an, bc, cc, cd, fP, ce int32
	var fQ, fR, fS, fT, fU, cf, fV, cg, fW, ao, ch, fX, ci, ap, cj, ck int32
	var cl, H, fY, cm, cn, co, cp, cq, cr, bd, aW, cs, fZ, f0, f1, f2 int32
	var ct, f3, be, f4, f5, s, cu, cv, f6, f7, cw, aq, cx, bf, cy, cz int32
	var cA, cB, f8, cC, f9, ga, bg, gb, gc, cD, gd, cE, ge, gf, gg, gh int32
	var bh, cF, cG, cH, gi, gj, gk, gl, gm, cI, gn, gp, t, cJ, cK, gq int32
	var gr, cL, q, cM, bi, cN, cO, cP, gs, gt, cQ, cR, cS, gu, bj, aX int32
	var cT, d, cU, gv, bk, gw, ar, cV, cW, gx, gy, gz, cX, I, bl, cY int32
	var cZ, c0, c1, gA, bm, gB, as, c2, c3, gC, gD, gE, c4, u, c5, c6 int32
	var c7, c8, gF, gG, gH, gI, X, c9, da, gJ, gK, Y, gL, at, bn, db int32
	var bo, dc, dd, de, df, au, dg, bp, bq, br, gM, gN, bs, dh, gO, di int32
	var dj, gP, bt, gQ, av, dk, dl, gR, gS, gT, dm, gU, gV, J, bu, dn int32
	var do, dp, dq, gW, bv, gX, aw, dr, ds, gY, gZ, g0, dt, v, du, dv int32
	var dw, dx, g1, g2, g3, g4, Z, dy, dz, aa, bw, aY, dA, bx, g5, by int32
	var ax, dB, ay, dC, dD, g6, K, dE, dF, dG, g7, bz, g8, az, dH, dI int32
	var g9, ha, hb, dJ, L, dK, dL, dM, dN, dO, dP, dQ, dR, hc, bA, hd int32
	var aA, dS, dT, he, hf, hg, dU, l, dV, bB, hh, aZ, aB, dW, aC, dX int32
	var aD, dY, dZ, hi, E, d0, d1, d2, d3, d4, d5, hj, hk, hl, hm, e int32
	var d6, d7, d8, d9, ea, bC, hn, bD, a0, aE, eb, aF, ec, ed, ho, f int32
	var ee, ef, eg, hp, a1, hq, hr, hs, eh, ht, ei, ej, hu, hv, hw, hx int32
	var ek, el, hy, em, en, hz, eo, hA, ep, hB, eq, hC, hD, hE, hF, hG int32
	var hH, hI, hJ, hK, hL, bE, hM, er, hN, es, et, eu, hO, ev, ew, hP int32
	var hQ, ex, hR, ey, ez, hS, hT, eA, hU, eB, eC, eD, hV, hW, eE, eF int32
	var hX, eG, hY, eH, hZ, eI, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int32
	var w, a2, ia, ib, ic, eJ, id, ie, ig, ih, ii, ij, ik, il, im, in int32
	var io, ip, iq, ir, is, B, C, D, a3, a4, bF, eK, F, eL, eM, eN int32
	var aG, eO, a5, eP, it, iu, ab, iv, aH, bG, eQ, bH, eR, eS, eT, eU int32
	var aI, eV, bI, bJ, bK, iw, ix, bL, eW, iy, eX, iz, iA, aJ, eY, a6 int32
	var eZ, iB, iC, ac, iD, aK, bM, e0, bN, e1, e2, e3, e4, aL, e5, bO int32
	var bP, bQ, iE, iF, bR, e6, iG, e7, iH, iI, aM, e8, a7, e9, iJ, bS int32
	var fa, iK, iL, iM, iN, ad, fb, fc, fd, fe, iO, bT, ff, iP, iQ, fg int32
	var iR, fh, ae, aN, aO, aP, fi, fj, N, af, ag, ah, fk, fl, O, P int32
	var Q, R, S, fm, fn, x, y, z, A, g, h, i, j, fo, T, U int32
	var V, W, ai, aj, ak, al, fp, fq, bU, bV, bW, bX, r, p, o, fr int32
	var fs, a8, ft, fu, fv, aQ, aR int32
	var iS int64
	var iT, iU, fw, bY, iV, fx, bZ, iW float64
	_, _, _, _, _, _, _, _, _ = fE, fJ, f3, gm, hK, h8, ii, in, is
	b0 = 0
	fy = m.G0
	b = fy - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b0
	fz = m.G1
	iS = *(*int64)(unsafe.Add(a, uint32(fz)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = iS
	if l3 == b0 {
		goto M
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 < 0 {
		goto f
	}
	if a9 == 0 {
		goto M
	}
	switch l2 {
	case 0:
		goto N
	case 1:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV + 59327
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV + 107136
	fH = m.G16
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, aV+106516, b+112)
	a = m.M
f:
	fv = m.G1
	Fn9846(m, fv+59322, 91, fv+3278)
	a = m.M
	aQ = 0
	aR = b
n:
	m.G0 = aR + 192
	return aQ
c:
	fr = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fr {
		goto O
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fs
	if fs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if a8 == 0 {
		aQ = p
		aR = o
		goto n
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ft {
		aQ = p
		aR = o
		goto n
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fu
	if fu != 0 {
		aQ = p
		aR = o
		goto n
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aQ = p
	aR = o
	goto n
x:
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	r = bV
	p = bW
	o = bX
	goto c
o:
	fp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fp {
		r = aj
		p = ak
		o = al
		goto c
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fq
	if fq != 0 {
		r = aj
		p = ak
		o = al
		goto c
	}
	bU = ai
	bV = aj
	bW = ak
	bX = al
	goto x
g:
	if T == 0 {
		r = U
		p = V
		o = W
		goto c
	}
	ai = T
	aj = U
	ak = V
	al = W
	goto o
a:
	fo = m.G1
	Fn9846(m, fo+59322, j, fo+3278)
	a = m.M
	T = g
	U = h
	V = 0
	W = i
	goto g
aV:
	b9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b9 {
		goto P
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ca
	if ca != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	am = 0
	k = Fn9892(m, c, am, am)
	a = m.M
	if k != 0 {
		goto aW
	}
	g = am
	h = c
	i = b
	j = 93
	goto a
aX:
	if G == 0 {
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b7 {
		goto f
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	if b8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto f
y:
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aU + 1
	if aU == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aU + 2
Q:
	b3 = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = n
	b4 = 0
	c = m.Env.PyObject_VectorcallMethod(m, fG, b+176, int32(-2147483646), b4)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b5 {
		goto R
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b6
	if b6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	if c != 0 {
		goto aV
	}
	g = b4
	h = n
	i = b
	j = 92
	goto a
M:
	if l2 != 1 {
		goto aU
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b2 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b2 + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aT
	n = aT
	goto y
N:
	fA = m.G1
	fB = Fn9886(m, l3, l1+l2<<2, b+176, b+172, l2, a9, fA+59327)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if fB < 0 {
		goto aX
	}
	if l2 != 0 {
		n = G
		goto y
	}
	if G != 0 {
		n = G
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aS + 59327
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aS + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS + 107136
	fC = m.G16
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, aS+106516, b+144)
	a = m.M
	goto f
aT:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < b1 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = b1 + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ba
	goto N
aW:
	fK = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[335])))
	if k == cb {
		goto S
	}
	bb = 0
	fL = m.G5
	if k == fL {
		ap = bb
		goto p
	}
	fM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fN = m.G33
	if fM != fN {
		goto a0
	}
	fO = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fO != 1 {
		ap = bb
		goto p
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bc = an & 32
	cc = int32(uint32(an)>>2) & 7
	if cc == 1 {
		goto a1
	}
	if cc != 2 {
		goto a2
	}
	if bc == 0 {
		goto a3
	}
	if an&64 != 0 {
		goto a4
	}
	cd = 28
a5:
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(k+cd))))
	ao = fP
q:
	if ao == 35 {
		goto S
	}
	ap = bb
p:
	cj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cj {
		goto T
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ck
	if ck != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	if ap == 0 {
		goto a6
	}
	cl = 0
	H = Fn9892(m, c, 1, cl)
	a = m.M
	if H != 0 {
		goto a7
	}
	g = cl
	h = c
	i = b
	j = 95
	goto a
b:
	g = z
	h = x
	i = y
	j = A
	goto a
U:
	x = c
	y = b
	z = d
	A = 99
	goto b
V:
	x = c
	y = b
	z = d
	A = 100
	goto b
z:
	x = c
	y = b
	z = d
	A = 101
	goto b
W:
	x = c
	y = b
	z = d
	A = 105
	goto b
i:
	fm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fm {
		x = O
		y = P
		z = Q
		A = R
		goto b
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fn
	if fn != 0 {
		x = O
		y = P
		z = Q
		A = R
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	x = O
	y = P
	z = Q
	A = R
	goto b
j:
	fk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fk {
		goto X
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fl
	if fl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
X:
	if ah == 0 {
		x = c
		y = b
		z = af
		A = ag
		goto b
	}
	O = c
	P = b
	Q = af
	R = ag
	S = ah
	goto i
r:
	fi = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fi {
		goto Y
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fj
	if fj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Y:
	if aN == 0 {
		x = c
		y = b
		z = aO
		A = aP
		goto b
	}
	N = aN
	af = aO
	ag = aP
	ah = 0
	goto j
s:
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[336])))
	ad = Fn9844(m, iN)
	a = m.M
	if ad != 0 {
		goto a8
	}
	x = c
	y = b
	z = d
	A = 103
	goto b
k:
	iJ = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[337])))
	fa = *(*int32)(unsafe.Add(a, uint32(bS)))
	if fa <= 1073741823 {
		goto a9
	}
	T = d
	U = c
	V = bS
	W = b
	goto g
Z:
	iB = m.G5
	iC = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[338])))
	if d == iB {
		goto aa
	}
	iD = m.G5
	if ac == iD {
		goto aa
	}
	if d == ac {
		goto s
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if aK != bM {
		goto ba
	}
	aL = int32(uint32(aK) >> 3)
bb:
	if aL == 0 {
		goto s
	}
	if aL == 1 {
		goto bc
	}
	e5 = aL<<2 + 8
	bO = d + e5
	bP = aL
	bQ = ac + e5
bd:
	iE = *(*int32)(unsafe.Add(a, uint32(bO)))
	iF = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = iE - iF
	if uint32(bP) < 2 {
		aM = bR
		goto ab
	}
	e6 = -4
	if bR == 0 {
		bO = bO + e6
		bP = bP + -1
		bQ = bQ + e6
		goto bd
	}
	aM = bR
ab:
	if aM == 0 {
		goto s
	}
	if aK&2 != 0 {
		goto be
	}
	e8 = aM
bf:
	a7 = e8
A:
	e9 = base.B2i32(0 < a7)
bg:
	if e9 == 0 {
		goto s
	}
	goto k
t:
	it = m.G5
	iu = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[339])))
	if d == it {
		goto ac
	}
	iv = m.G5
	if ab == iv {
		goto ac
	}
	if d == ab {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if aH != bG {
		goto bh
	}
	aI = int32(uint32(aH) >> 3)
bi:
	if aI == 0 {
		goto k
	}
	if aI == 1 {
		goto bj
	}
	eV = aI<<2 + 8
	bI = d + eV
	bJ = aI
	bK = ab + eV
bk:
	iw = *(*int32)(unsafe.Add(a, uint32(bI)))
	ix = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = iw - ix
	if uint32(bJ) < 2 {
		aJ = bL
		goto ad
	}
	eW = -4
	if bL == 0 {
		bI = bI + eW
		bJ = bJ + -1
		bK = bK + eW
		goto bk
	}
	aJ = bL
ad:
	if aJ == 0 {
		goto k
	}
	if aH&2 != 0 {
		goto bl
	}
	eY = aJ
bm:
	a6 = eY
B:
	eZ = base.B2i32(a6 < 1)
bn:
	if eZ != 0 {
		goto k
	}
	goto Z
ae:
	if eP == 0 {
		goto Z
	}
	goto t
u:
	eP = base.B2i32(a5 < 1)
	goto ae
C:
	if aG == 0 {
		goto t
	}
	if at&2 != 0 {
		goto bo
	}
	eO = aG
bp:
	a5 = eO
	goto u
af:
	g = 0
	h = c
	i = b
	j = 109
	goto a
ag:
	eN = 0
	N = K
	af = eN
	ag = 112
	ah = eN
	goto j
ah:
	g = 0
	h = c
	i = b
	j = 113
	goto a
h:
	eL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eL {
		r = c
		p = F
		o = b
		goto c
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eM
	if eM == 0 {
		bU = f
		bV = c
		bW = F
		bX = b
		goto x
	}
	r = c
	p = F
	o = b
	goto c
ai:
	if 1073741823 < bF {
		F = a4
		goto h
	}
	eK = bF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eK
	if eK != 0 {
		F = a4
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	F = a4
	goto h
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	a4 = e
	bF = a3
	goto ai
l:
	N = f
	af = 0
	ag = 113
	ah = e
	goto j
d:
	ae = B
	aN = 0
	aO = C
	aP = D
	goto r
S:
	ap = 1
	goto p
a0:
	ch = 0
	fX = m.Env.PyObject_RichCompare(m, k, cb, int32(2))
	a = m.M
	ci = Fn9893(m, fX)
	a = m.M
	if ch <= ci {
		ap = ci
		goto p
	}
	B = k
	C = ch
	D = 93
	goto d
a2:
	if bc == 0 {
		goto bq
	}
	if an&64 != 0 {
		goto br
	}
	cf = 28
bs:
	cg = k + cf
bt:
	fW = *(*int32)(unsafe.Add(a, uint32(cg)))
	ao = fW
	goto q
a3:
	fT = *(*int32)(unsafe.Add(a, uint32(k)+28))
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(fT))))
	ao = fU
	goto q
a1:
	if bc == 0 {
		goto bu
	}
	if an&64 != 0 {
		goto bv
	}
	ce = 28
bw:
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(k+ce))))
	ao = fQ
	goto q
a4:
	cd = 20
	goto a5
bu:
	fR = *(*int32)(unsafe.Add(a, uint32(k)+28))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR))))
	ao = fS
	goto q
bv:
	ce = 20
	goto bw
bq:
	fV = *(*int32)(unsafe.Add(a, uint32(k)+28))
	cg = fV
	goto bt
br:
	cf = 20
	goto bs
E:
	bu = 0
	dn = m.Env.PySequence_Contains(m, J, c)
	a = m.M
	if bu <= dn {
		goto bx
	}
	B = J
	C = bu
	D = 108
	goto d
by:
	gU = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = gU - gV
	goto C
bz:
	B = H
	C = cn
	D = 95
	goto d
a6:
	dj = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[340])))
	bt = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[341])))
	gQ = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, gP, bt, gQ)
	a = m.M
	if av == 0 {
		goto bA
	}
	dk = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dk {
		J = av
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dk + 1
	J = av
	goto E
a7:
	fY = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[342])))
	if H != cm {
		goto bB
	}
	cp = 0
bC:
	cq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cq {
		goto aj
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cr
	if cr != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aj:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(bd)+56))
	if cp != 0 {
		goto bD
	}
	if aW == 0 {
		goto bE
	}
	cs = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if cs != 0 {
		goto bF
	}
bE:
	fZ = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fZ
	f0 = m.G1
	f1 = m.G16
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	ct = 96
	f3 = m.Env.PyErr_Format(m, f2, f0+71579, b+ct)
	a = m.M
	g = 0
	h = c
	i = b
	j = ct
	goto a
bB:
	cn = 0
	co = m.Env.PyUnicode_Contains(m, cm, H)
	a = m.M
	if co < cn {
		goto bz
	}
	cp = base.B2i32(co != 1)
	goto bC
m:
	cU = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[340])))
	bk = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[343])))
	gw = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, gv, bk, gw)
	a = m.M
	if ar == 0 {
		goto bG
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cV {
		I = ar
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cV + 1
	I = ar
ak:
	bl = 0
	cY = m.Env.PySequence_Contains(m, I, d)
	a = m.M
	if bl <= cY {
		goto bH
	}
	N = I
	af = d
	ag = 99
	ah = bl
	goto j
bD:
	if aW == 0 {
		goto bI
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if cH != 0 {
		goto bJ
	}
bI:
	gi = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gi
	gj = m.G1
	gk = m.G16
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, gj+71579, b+80)
	a = m.M
	g = 0
	h = c
	i = b
	j = 98
	goto a
bF:
	be = 96
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[344])))
	s = m.T0[cs].(func(*base.Module, int32, int32) int32)(m, c, f5)
	a = m.M
	if s == 0 {
		g = 0
		h = c
		i = b
		j = be
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cu {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cu + 1
bK:
	cv = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = s
	cw = 0
	aq = m.Env.PyObject_VectorcallMethod(m, f7, b+176, int32(-2147483646), cw)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cx {
		goto F
	}
	bf = cx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		cz = bf
		goto bL
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	cy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cy {
		goto F
	}
	cz = cy
bL:
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cA
	if cA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	if aq == 0 {
		g = cw
		h = c
		i = b
		j = be
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	cB = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f8
	cC = b + 180
	f9 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[348])))
	ga = m.G27
	bg = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	if f9 != bg {
		goto bM
	}
	cD = 24
bN:
	gd = m.G27
	cE = *(*int32)(unsafe.Add(a, uint32(gd+cD)))
	if cE == 0 {
		goto al
	}
	ge = m.G27
	gf = m.T0[cE].(func(*base.Module, int32, int32, int32, int32) int32)(m, ge, cC, -2147483646, 0)
	a = m.M
	bh = gf
bO:
	cF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cF {
		goto am
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cG
	if cG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
am:
	if bh != 0 {
		d = bh
		goto m
	}
	g = 0
	h = c
	i = b
	j = be
	goto a
al:
	gg = m.G27
	gh = m.Env.PyObject_VectorcallDict(m, gg, cC, int32(-2147483646), int32(0))
	a = m.M
	bh = gh
	goto bO
bM:
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+85)))
	if gb&8 == 0 {
		goto al
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bg)+28))
	cD = gc
	goto bN
bJ:
	cI = 98
	gn = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[349])))
	t = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, c, gp)
	a = m.M
	if t == 0 {
		g = 0
		h = c
		i = b
		j = cI
		goto a
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cJ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cJ + 1
bP:
	cK = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = t
	cL = 0
	q = m.Env.PyObject_VectorcallMethod(m, gr, b+176, int32(-2147483646), cL)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cM {
		goto G
	}
	bi = cM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bi
	if bi != 0 {
		cO = bi
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cN {
		goto G
	}
	cO = cN
bQ:
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cP
	if cP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	if q == 0 {
		g = cL
		h = c
		i = b
		j = cI
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gt = m.G27
	if gs != gt {
		goto bR
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if cQ <= 1073741823 {
		goto bS
	}
	d = q
	goto m
an:
	if 1073741823 < bj {
		d = aX
		goto m
	}
	cT = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cT
	if cT != 0 {
		d = aX
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d = aX
	goto m
bR:
	cS = m.Env.PyNumber_Long(m, q)
	a = m.M
	if cS != 0 {
		goto bT
	}
	B = q
	C = 0
	D = 98
	goto d
bS:
	cR = cQ + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = cR
	bj = cR
	aX = q
	goto an
bT:
	gu = *(*int32)(unsafe.Add(a, uint32(q)))
	bj = gu
	aX = cS
	goto an
bG:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bU
	}
	gx = m.G20
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_GivenExceptionMatches(m, cW, gy)
	a = m.M
	if gz == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	cX = Fn9852(m, bk)
	a = m.M
	if cX == 0 {
		goto U
	}
	I = cX
	goto ak
bH:
	cZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cZ {
		goto ao
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c0
	if c0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	if cY != 1 {
		goto bV
	}
	c1 = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[340])))
	bm = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[343])))
	gB = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, gA, bm, gB)
	a = m.M
	if as == 0 {
		goto bW
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c2 {
		u = as
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = c2 + 1
	u = as
ap:
	c5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+52))
	c7 = *(*int32)(unsafe.Add(a, uint32(c5)+56))
	if c7 == 0 {
		goto aq
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if c8 == 0 {
		goto aq
	}
	gF = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, u, d)
	a = m.M
	X = gF
ar:
	if X != 0 {
		goto bX
	}
	N = u
	af = d
	ag = 100
	ah = bl
	goto j
bV:
	gJ = m.G5
	gK = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[350])))
	if d == gJ {
		goto as
	}
	gL = m.G5
	if Y == gL {
		goto as
	}
	if Y == d {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if at != bn {
		goto bY
	}
	au = int32(uint32(at) >> 3)
bZ:
	if au == 0 {
		goto t
	}
	if au == 1 {
		goto by
	}
	dg = au<<2 + 8
	bp = Y + dg
	bq = au
	br = d + dg
b0:
	gM = *(*int32)(unsafe.Add(a, uint32(bp)))
	gN = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = gM - gN
	if uint32(bq) < 2 {
		aG = bs
		goto C
	}
	dh = -4
	if bs == 0 {
		bp = bp + dh
		bq = bq + -1
		br = br + dh
		goto b0
	}
	aG = bs
	goto C
bW:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto b1
	}
	gC = m.G20
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, c3, gD)
	a = m.M
	if gE == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	c4 = Fn9852(m, bm)
	a = m.M
	if c4 == 0 {
		goto V
	}
	u = c4
	goto ap
aq:
	if c6 == 0 {
		goto b2
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	if gG != 0 {
		gH = Fn9894(m, u, d)
		a = m.M
		X = gH
		goto ar
	}
b2:
	gI = Fn9895(m, u, d)
	a = m.M
	X = gI
	goto ar
bX:
	c9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(c9 <= 1073741823) {
		ai = d
		aj = c
		ak = X
		al = b
		goto o
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = da
	if da != 0 {
		ai = d
		aj = c
		ak = X
		al = b
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	ai = d
	aj = c
	ak = X
	al = b
	goto o
as:
	gO = m.Env.PyObject_RichCompare(m, Y, d, int32(1))
	a = m.M
	di = Fn9893(m, gO)
	a = m.M
	if 0 <= di {
		eP = di
		goto ae
	}
	goto z
bY:
	db = 3
	bo = at & db
	dc = bn & db
	if !(uint32(bo) <= uint32(dc)) {
		a5 = -1
		goto u
	}
	if !(uint32(dc) <= uint32(bo)) {
		a5 = 1
		goto u
	}
	dd = 3
	de = int32(uint32(at) >> (uint(dd) % 32))
	df = (de - int32(uint32(bn)>>(uint(dd)%32))) * (1 - bo)
	if df != 0 {
		a5 = df
		goto u
	}
	au = de
	goto bZ
bA:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto at
	}
	gR = m.G20
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_GivenExceptionMatches(m, dl, gS)
	a = m.M
	if gT != 0 {
		goto b3
	}
	g = am
	h = c
	i = b
	j = 108
	goto a
at:
	dm = Fn9852(m, bt)
	a = m.M
	if dm != 0 {
		J = dm
		goto E
	}
	g = am
	h = c
	i = b
	j = 108
	goto a
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bx:
	do = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < do {
		goto au
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dp
	if dp != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	if dn != 1 {
		goto b4
	}
	dq = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[340])))
	bv = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[341])))
	gX = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, gW, bv, gX)
	a = m.M
	if aw == 0 {
		goto b5
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dr {
		v = aw
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dr + 1
	v = aw
av:
	du = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+52))
	dw = *(*int32)(unsafe.Add(a, uint32(du)+56))
	if dw == 0 {
		goto aw
	}
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	if dx == 0 {
		goto aw
	}
	g1 = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, v, c)
	a = m.M
	Z = g1
ax:
	if Z != 0 {
		goto b6
	}
	B = v
	C = bu
	D = 109
	goto d
b4:
	aa = 0
	bw = m.Env.PyObject_Size(m, c)
	a = m.M
	if bw != -1 {
		goto b7
	}
	g = aa
	h = c
	i = b
	j = 111
	goto a
b5:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto b8
	}
	gY = m.G20
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_GivenExceptionMatches(m, ds, gZ)
	a = m.M
	if g0 == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	dt = Fn9852(m, bv)
	a = m.M
	if dt == 0 {
		goto af
	}
	v = dt
	goto av
aw:
	if dv == 0 {
		goto b9
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	if g2 != 0 {
		g3 = Fn9894(m, v, c)
		a = m.M
		Z = g3
		goto ax
	}
b9:
	g4 = Fn9895(m, v, c)
	a = m.M
	Z = g4
	goto ax
b6:
	dy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dy {
		r = c
		p = Z
		o = b
		goto c
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dz
	if dz == 0 {
		bU = v
		bV = c
		bW = Z
		bX = b
		goto x
	}
	r = c
	p = Z
	o = b
	goto c
b7:
	if bw < 3 {
		goto ay
	}
	aY = bw + 1
ca:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dA)+56))
	if bx == 0 {
		goto az
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if g5 == 0 {
		goto az
	}
	by = 112
	ax = m.Env.PyLong_FromSsize_t(m, aY+-2)
	a = m.M
	if ax == 0 {
		g = aa
		h = c
		i = b
		j = by
		goto a
	}
	dB = m.G5
	ay = m.Env.PySlice_New(m, dB, ax, dB)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dC {
		goto aA
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dD
	if dD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aA:
	if ay == 0 {
		g = aa
		h = c
		i = b
		j = by
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	K = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, c, ay)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dE {
		goto aB
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dF
	if dF != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aB:
	if K == 0 {
		g = aa
		h = c
		i = b
		j = by
		goto a
	}
	dG = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[340])))
	bz = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[341])))
	g8 = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, g7, bz, g8)
	a = m.M
	if az == 0 {
		goto cb
	}
	dH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dH {
		L = az
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dH + 1
	L = az
aC:
	dK = 0
	dL = m.Env.PySequence_Contains(m, L, K)
	a = m.M
	if dK <= dL {
		goto cc
	}
	ae = L
	aN = K
	aO = dK
	aP = 112
	goto r
aD:
	io = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = io
	ip = m.G1
	iq = m.G16
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.Env.PyErr_Format(m, ir, ip+71579, b+16)
	a = m.M
	B = l
	C = 0
	D = 113
	goto d
az:
	ij = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ij
	ik = m.G1
	il = m.G16
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, ik+71579, b)
	a = m.M
	g = aa
	h = c
	i = b
	j = 112
	goto a
aE:
	id = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = id
	ie = m.G1
	ig = m.G16
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, ie+71579, b+32)
	a = m.M
	O = c
	P = b
	Q = 0
	R = 113
	S = e
	goto i
ay:
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[351])))
	eJ = m.Env.PyNumber_Add(m, ic, c)
	a = m.M
	if eJ != 0 {
		r = c
		p = eJ
		o = b
		goto c
	}
	g = aa
	h = c
	i = b
	j = 115
	goto a
cd:
	dR = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[340])))
	bA = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[341])))
	hd = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bA, hd)
	a = m.M
	if aA == 0 {
		goto ce
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dS {
		l = aA
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = dS + 1
	l = aA
aF:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dV)+56))
	if bB == 0 {
		goto aD
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if hh == 0 {
		goto aD
	}
	aZ = 113
	aB = 0
	dW = aY + -2
	aC = m.Env.PyLong_FromSsize_t(m, dW)
	a = m.M
	if aC == aB {
		B = l
		C = aB
		D = aZ
		goto d
	}
	dX = m.G5
	aD = m.Env.PySlice_New(m, dX, aC, dX)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dY {
		goto aG
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dZ
	if dZ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aG:
	if aD == 0 {
		B = l
		C = aB
		D = aZ
		goto d
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	E = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d0 {
		goto aH
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d1
	if d1 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aH:
	if E == 0 {
		B = l
		C = aB
		D = aZ
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+52))
	d4 = *(*int32)(unsafe.Add(a, uint32(d2)+56))
	if d4 == 0 {
		goto aI
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	if d5 == 0 {
		goto aI
	}
	hj = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, l, E)
	a = m.M
	e = hj
aJ:
	if e == 0 {
		ae = l
		aN = E
		aO = aB
		aP = aZ
		goto r
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d6 {
		goto aK
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d7
	if d7 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aK:
	d8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d8 {
		goto aL
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d9
	if d9 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aL:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(ea)+56))
	if bC == 0 {
		goto aE
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if hn == 0 {
		goto aE
	}
	bD = 113
	a0 = 0
	aE = m.Env.PyLong_FromSsize_t(m, dW)
	a = m.M
	if aE == a0 {
		O = c
		P = b
		Q = a0
		R = bD
		S = e
		goto i
	}
	eb = m.G5
	aF = m.Env.PySlice_New(m, aE, eb, eb)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ec {
		goto aM
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ed
	if ed != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aM:
	if aF == 0 {
		O = c
		P = b
		Q = a0
		R = bD
		S = e
		goto i
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	f = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ee {
		goto aN
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ef
	if ef != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aN:
	if f == 0 {
		O = c
		P = b
		Q = a0
		R = bD
		S = e
		goto i
	}
	eg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hp = m.G25
	if eg != hp {
		goto cf
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hq = m.G25
	if a1 != hq {
		goto cg
	}
	iT = *(*float64)(unsafe.Add(a, uint32(f)+8))
	iU = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hr = m.Env.PyFloat_FromDouble(m, base.F64_add(iT, iU))
	a = m.M
	w = hr
e:
	if w == 0 {
		goto l
	}
	a2 = w
H:
	ia = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = a2
	bF = ia
	goto ai
cb:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto ch
	}
	g9 = m.G20
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_GivenExceptionMatches(m, dI, ha)
	a = m.M
	if hb == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	dJ = Fn9852(m, bz)
	a = m.M
	if dJ == 0 {
		goto ag
	}
	L = dJ
	goto aC
cc:
	dM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dM {
		goto aO
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dN
	if dN != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aO:
	dO = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dO {
		goto aP
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dP
	if dP != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aP:
	if dL == 1 {
		goto cd
	}
	dQ = aY + -1
	if dQ < 4 {
		goto ay
	}
	aY = dQ
	goto ca
ce:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto ci
	}
	he = m.G20
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, dT, hf)
	a = m.M
	if hg == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	dU = Fn9852(m, bA)
	a = m.M
	if dU == 0 {
		goto ah
	}
	l = dU
	goto aF
aI:
	if d3 == 0 {
		goto cj
	}
	hk = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	if hk != 0 {
		hl = Fn9894(m, l, E)
		a = m.M
		e = hl
		goto aJ
	}
cj:
	hm = Fn9895(m, l, E)
	a = m.M
	e = hm
	goto aJ
cf:
	hL = m.G27
	if eg != hL {
		goto ck
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hM = m.G27
	if bE != hM {
		goto cl
	}
	er = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(er) {
		goto cm
	}
	hN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	es = hN * (1 - er&3)
	if es != 0 {
		goto cn
	}
	et = *(*int32)(unsafe.Add(a, uint32(f)))
	if et < 1073741824 {
		eD = et
		goto aQ
	}
	a2 = f
	goto H
cg:
	hs = m.G27
	if a1 != hs {
		goto co
	}
	eh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(eh) {
		goto cp
	}
	ht = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ei = ht * (1 - eh&3)
	if ei != 0 {
		goto cq
	}
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	if ej <= 1073741823 {
		goto cr
	}
	F = e
	goto h
co:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+87)))
	if hw&1 == 0 {
		goto I
	}
	hx = m.G25
	ek = *(*int32)(unsafe.Add(a, uint32(hx)+48))
	if ek == 0 {
		goto I
	}
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	if el == 0 {
		goto I
	}
	hy = m.T0[el].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	w = hy
	goto e
J:
	iV = *(*float64)(unsafe.Add(a, uint32(e)+8))
	hv = m.Env.PyFloat_FromDouble(m, base.F64_add(bY, iV))
	a = m.M
	w = hv
	goto e
cq:
	bY = base.F64_convert_i32_s(ei)
	goto J
cp:
	fw = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	if base.F64_ne(fw, float64(-1)) != 0 {
		bY = fw
		goto J
	}
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		bY = float64(-1)
		goto J
	}
	goto l
cr:
	a3 = ej + 1
	goto D
I:
	em = *(*int32)(unsafe.Add(a, uint32(a1)+48))
	if em == 0 {
		goto v
	}
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	if en == 0 {
		goto v
	}
	hz = m.G39
	eo = m.T0[en].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	if hz != eo {
		w = eo
		goto e
	}
	hA = m.G39
	ep = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < ep {
		goto v
	}
	hB = m.G39
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = eq
	if eq != 0 {
		goto v
	}
	hC = m.G39
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 43
	hD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hG
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hE
	hH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 176
	hI = m.G16
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, hH+106916, b+48)
	a = m.M
	goto l
ck:
	h9 = m.Env.PyNumber_Add(m, e, f)
	a = m.M
	w = h9
	goto e
K:
	eE = *(*int32)(unsafe.Add(a, uint32(bE)+48))
	if eE == 0 {
		goto w
	}
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	if eF == 0 {
		goto w
	}
	hX = m.G39
	eG = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	if hX != eG {
		w = eG
		goto e
	}
	hY = m.G39
	eH = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < eH {
		goto w
	}
	hZ = m.G39
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = eI
	if eI != 0 {
		goto w
	}
	h0 = m.G39
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 43
	h1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h2
	h5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 176
	h6 = m.G16
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_Format(m, h7, h5+106916, b+64)
	a = m.M
	goto l
L:
	iW = *(*float64)(unsafe.Add(a, uint32(f)+8))
	hW = m.Env.PyFloat_FromDouble(m, base.F64_add(bZ, iW))
	a = m.M
	w = hW
	goto e
cs:
	bZ = base.F64_convert_i32_s(eB)
	goto L
ct:
	fx = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(fx, float64(-1)) != 0 {
		bZ = fx
		goto L
	}
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV != 0 {
		goto l
	}
	bZ = float64(-1)
	goto L
aQ:
	*(*int32)(unsafe.Add(a, uint32(f))) = eD + 1
	a2 = f
	goto H
cl:
	hT = m.G25
	if bE != hT {
		goto K
	}
	eA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(eA) {
		goto ct
	}
	hU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eB = hU * (1 - eA&3)
	if eB != 0 {
		goto cs
	}
	eC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= eC {
		a2 = f
		goto H
	}
	eD = eC
	goto aQ
aR:
	hR = m.G27
	ey = *(*int32)(unsafe.Add(a, uint32(hR)+48))
	if ey == 0 {
		goto K
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	if ez == 0 {
		goto K
	}
	hS = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	w = hS
	goto e
cm:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if hQ&1 == 0 {
		goto aR
	}
	ex = *(*int32)(unsafe.Add(a, uint32(e)))
	if ex <= 1073741823 {
		goto cu
	}
	F = e
	goto h
cn:
	eu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(eu) {
		goto aR
	}
	hO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ev = hO * (1 - eu&3)
	if ev != 0 {
		goto cv
	}
	ew = *(*int32)(unsafe.Add(a, uint32(e)))
	if ew <= 1073741823 {
		goto cw
	}
	F = e
	goto h
cv:
	hP = m.Env.PyLong_FromSsize_t(m, ev+es)
	a = m.M
	w = hP
	goto e
cw:
	a3 = ew + 1
	goto D
cu:
	a3 = ex + 1
	goto D
bo:
	eO = 0 - aG
	goto bp
bj:
	iz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iA = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	aJ = iz - iA
	goto ad
ac:
	iy = m.Env.PyObject_RichCompare(m, d, ab, int32(1))
	a = m.M
	eX = Fn9893(m, iy)
	a = m.M
	if eX < 0 {
		goto z
	}
	eZ = eX
	goto bn
bh:
	eQ = 3
	bH = aH & eQ
	eR = bG & eQ
	if !(uint32(bH) <= uint32(eR)) {
		a6 = -1
		goto B
	}
	if !(uint32(eR) <= uint32(bH)) {
		a6 = 1
		goto B
	}
	eS = 3
	eT = int32(uint32(aH) >> (uint(eS) % 32))
	eU = (eT - int32(uint32(bG)>>(uint(eS)%32))) * (1 - bH)
	if eU != 0 {
		a6 = eU
		goto B
	}
	aI = eT
	goto bi
bl:
	eY = 0 - aJ
	goto bm
bc:
	iH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	iI = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	aM = iH - iI
	goto ab
aa:
	iG = m.Env.PyObject_RichCompare(m, d, ac, int32(4))
	a = m.M
	e7 = Fn9893(m, iG)
	a = m.M
	if e7 < 0 {
		goto z
	}
	e9 = e7
	goto bg
ba:
	e0 = 3
	bN = aK & e0
	e1 = bM & e0
	if !(uint32(bN) <= uint32(e1)) {
		a7 = -1
		goto A
	}
	if !(uint32(e1) <= uint32(bN)) {
		a7 = 1
		goto A
	}
	e2 = 3
	e3 = int32(uint32(aK) >> (uint(e2) % 32))
	e4 = (e3 - int32(uint32(bM)>>(uint(e2)%32))) * (1 - bN)
	if e4 != 0 {
		a7 = e4
		goto A
	}
	aL = e3
	goto bb
be:
	e8 = 0 - aM
	goto bf
a9:
	*(*int32)(unsafe.Add(a, uint32(bS))) = fa + 1
	iK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[337])))
	T = d
	U = c
	V = iL
	W = b
	goto g
a8:
	fb = 0
	fc = m.Env.PySequence_Contains(m, ad, d)
	a = m.M
	if !(fb <= fc) {
		ae = ad
		aN = fb
		aO = d
		aP = 103
		goto r
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fd {
		goto aS
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fe
	if fe != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aS:
	if fc != 1 {
		goto cx
	}
	iO = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[352])))
	ff = *(*int32)(unsafe.Add(a, uint32(bT)))
	if ff <= 1073741823 {
		goto cy
	}
	T = d
	U = c
	V = bT
	W = b
	goto g
cx:
	fg = Fn9896(m, d)
	a = m.M
	if fg != -1 {
		goto cz
	}
	iR = m.Env.PyErr_Occurred(m)
	a = m.M
	if iR != 0 {
		goto W
	}
cz:
	fh = m.Env.PyUnicode_FromOrdinal(m, fg)
	a = m.M
	if fh == 0 {
		goto W
	}
	T = d
	U = c
	V = fh
	W = b
	goto g
cy:
	*(*int32)(unsafe.Add(a, uint32(bT))) = ff + 1
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[352])))
	T = d
	U = c
	V = iQ
	W = b
	goto g
}
func Fn10272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fj, b, ay, fk, az, bQ, a3, bR, a4, bS, a5, bT, a6, bU, a7, bV int32
	var a8, bW, a9, fl, fm, ba, bX, bb, bY, bc, bZ, bd, b0, be, b1, bf int32
	var b2, aA, fn, fo, fp, bg, fq, fr, b3, bh, b4, bi, fs, b5, b6, bj int32
	var N, O, ft, fu, fv, fw, b7, i, r, fx, b8, c, g, b9, ca, cb int32
	var cc, aB, cd, fy, ce, cf, G, fz, fA, cg, ch, ci, cj, H, ck, fB int32
	var ai, fC, fD, fE, fF, fG, s, cl, cm, fH, fI, cn, aj, aC, co, bk int32
	var cp, cq, cr, bl, bm, bn, aD, cs, d, e, bo, fJ, fK, ct, cu, cv int32
	var fL, fM, fN, aE, fO, fP, cw, cx, cy, fQ, fR, fS, fT, cz, fU, cA int32
	var fV, fW, A, ak, fX, fY, aF, bp, cB, cC, cD, cE, al, P, cF, cG int32
	var am, cH, cI, cJ, cK, cL, cM, bq, cN, cO, br, fZ, f0, cP, cQ, f1 int32
	var f2, cR, f3, cS, f4, cT, cU, cV, f5, f6, cW, j, cX, cY, f7, f8 int32
	var cZ, f9, ga, c0, gb, c1, gc, gd, I, c2, ge, gf, c3, gg, gh, c4 int32
	var gi, gj, c5, c6, c7, gk, bs, gl, c8, gm, gn, gp, gq, Q, c9, gr int32
	var gs, aG, gt, gu, an, da, db, gv, gw, dc, dd, gx, de, gy, gz, df int32
	var gA, dg, gB, gC, dh, gD, di, gE, gF, B, ao, bt, gG, gH, gI, dj int32
	var gJ, dk, gK, gL, gM, gN, bu, dl, gO, gP, gQ, gR, gS, gT, gU, gV int32
	var bv, gW, gX, dm, aH, dn, do, dp, gY, gZ, dq, dr, ds, dt, g0, g1 int32
	var du, g2, E, dv, g3, dw, g4, g5, aI, dx, dy, dz, dA, bw, g6, dB int32
	var g7, dC, dD, g8, dE, g9, dF, ha, dG, dH, dI, bx, by, bz, h, f int32
	var dJ, hb, dK, hc, hd, he, dL, hf, hg, dM, hh, dN, dO, dP, dQ, J int32
	var dR, dS, hi, hj, bA, bB, dT, dU, hk, aJ, aK, ap, bC, bD, bE, bF int32
	var dV, R, S, dW, dX, dY, K, dZ, d0, bG, t, u, hl, bH, d1, d2 int32
	var bI, d3, d4, d5, hm, hn, aq, d6, d7, d8, d9, ea, eb, ho, hp, bJ int32
	var hq, hr, C, ec, hs, ht, T, ar, ed, ee, bK, bL, ef, eg, L, aL int32
	var as, aM, hu, hv, eh, ei, ej, ek, bM, el, em, at, en, hw, F, eo int32
	var hx, hy, aN, ep, eq, er, es, et, eu, ev, ew, ex, bN, v, w, x int32
	var y, z, k, l, n, o, p, q, ey, U, V, D, W, X, Y, Z int32
	var aa, ab, aO, ez, eA, aP, eB, eC, eD, eE, eF, ac, ad, ae, af, ag int32
	var au, av, ah, eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS int32
	var eT, aQ, eU, eV, aR, eW, eX, aS, eY, eZ, aT, e0, e1, aU, e2, e3 int32
	var aV, e4, e5, aw, aW, hz, hA, hB, aX, e6, e7, aY, e8, e9, aZ, fa int32
	var fb, a0, fc, fd, a1, fe, ff, a2, fg, fh, fi, ax int32
	var bO, hC, hD, hE, bP int64
	_, _, _, _ = fp, fz, he, hB
	fj = m.G0
	b = fj - 160
	m.G0 = b
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bO
	ay = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fk
	hC = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[355])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hE
	if l3 == 0 {
		goto M
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto g
	}
	if az == 0 {
		goto M
	}
	bQ = l1 + l2<<2
	switch l2 {
	case 0:
		goto az
	case 1:
		goto N
	case 2:
		goto O
	case 3:
		goto P
	case 4:
		goto Q
	case 5:
		goto R
	case 6:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 6
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA + 8201
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA + 29060
	fn = m.G16
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, aA+106516, b+16)
	a = m.M
h:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aY == 0 {
		goto l
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e8 {
		goto l
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e9
	if e9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aZ == 0 {
		goto m
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fa {
		goto m
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fb
	if fb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a0 == 0 {
		goto n
	}
	fc = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fc {
		goto n
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fd
	if fd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a1 == 0 {
		goto o
	}
	fe = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fe {
		goto o
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ff
	if ff != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a2 == 0 {
		goto p
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fg {
		goto p
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fh
	if fh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
p:
	fi = m.G1
	Fn10030(m, fi+8174, 1400, fi+1036)
	a = m.M
	ax = 0
i:
	m.G0 = b + 160
	return ax
g:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aX == 0 {
		goto h
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e6 {
		goto h
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e7
	if e7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 6
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW + 8201
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW + 29060
	hz = m.G16
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_Format(m, hA, aW+106516, b+48)
	a = m.M
	goto g
aC:
	aw = O + 2
	goto e
aD:
	aw = O + 3
	goto e
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+132))
	r = *(*int32)(unsafe.Add(a, uint32(b)+128))
	fx = *(*int32)(unsafe.Add(a, uint32(b)+120))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	g = *(*int32)(unsafe.Add(a, uint32(b)+124))
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ca + 1
aE:
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cb {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cb + 1
aF:
	cc = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[357])))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[358])))
	if cd < 1 {
		goto S
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if fy != 28 {
		goto S
	}
	ce = m.G1
	cf = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[358]))) = cf
	G = *(*int32)(unsafe.Add(a, uint32(ce+1011380+cf<<2)+2852))
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = 0
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = bP
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(G))) = bP
	fz = m.Env.PyObject_Init(m, G, aB)
	a = m.M
	m.Env.PyObject_GC_Track(m, G)
	a = m.M
	H = G
aG:
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = r
	ck = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ck {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ck + 1
aH:
	fB = m.G2
	ai = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[359])))
	fD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[360])))
	fE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[361])))
	fF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[362])))
	fG = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[363])))
	s = Fn10240(m, fC, fB+5698, fD, H, fE, fF, fG)
	a = m.M
	if s == 0 {
		aj = H
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cl {
		goto T
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cm
	if cm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	fH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	fI = m.G45
	if fH != fI {
		goto aI
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if cn <= 1073741823 {
		goto aJ
	}
	d = s
r:
	e = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	if e != 0 {
		goto aK
	}
	dW = d
	dX = 0
	dY = 1403
aL:
	v = 0
	w = dW
	x = dX
	y = dY
	z = i
b:
	k = 0
	l = v
	n = w
	o = x
	p = y
	q = z
a:
	ey = 0
	U = k
	V = l
	D = ey
	W = n
	X = o
	Y = g
	Z = p
	aa = q
	ab = ey
f:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aO == 0 {
		goto s
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ez {
		goto s
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eA
	if eA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
s:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aP == 0 {
		goto t
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eB {
		goto t
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eC
	if eC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
t:
	if D == 0 {
		goto u
	}
	eD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eD {
		goto u
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eE
	if eE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	eF = m.G1
	Fn10030(m, eF+8174, Z, eF+1036)
	a = m.M
	ac = U
	ad = V
	ae = 0
	af = W
	ag = X
	au = Y
	av = aa
	ah = ab
U:
	if af == 0 {
		goto v
	}
	eG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eG {
		goto v
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eH
	if eH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
v:
	if ag == 0 {
		goto w
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eI {
		goto w
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eJ
	if eJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
w:
	if ad == 0 {
		goto x
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eK {
		goto x
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eL
	if eL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
x:
	if ac == 0 {
		goto y
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eM {
		goto y
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eN
	if eN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	if ah == 0 {
		goto z
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eO {
		goto z
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eP
	if eP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
z:
	eQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eQ {
		goto V
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eR
	if eR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
V:
	eS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eS {
		goto W
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eT
	if eT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aQ == 0 {
		goto A
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eU {
		goto A
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eV
	if eV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
A:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aR == 0 {
		goto B
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eW {
		goto B
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eX
	if eX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
B:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aS == 0 {
		goto C
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eY {
		goto C
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eZ
	if eZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
C:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aT == 0 {
		goto D
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e0 {
		goto D
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e1
	if e1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
D:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aU == 0 {
		goto E
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e2 {
		goto E
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e3
	if e3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
E:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aV == 0 {
		ax = ae
		goto i
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e4 {
		ax = ae
		goto i
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e5
	if e5 != 0 {
		ax = ae
		goto i
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	ax = ae
	goto i
X:
	b3 = (2 - l2) & 3
	if b3 == 0 {
		bj = l2
		goto aM
	}
	bh = b + 112 + l2<<2
	b4 = b3
	bi = l2
aN:
	fs = *(*int32)(unsafe.Add(a, uint32(bh)))
	if fs == 0 {
		aw = bi
		goto e
	}
	b5 = bi + 1
	b6 = b4 + -1
	if b6 != 0 {
		bh = bh + 4
		b4 = b6
		bi = b5
		goto aN
	}
	bj = b5
aM:
	if uint32(l2+-3) < 3 {
		goto j
	}
	N = b + 112 + bj<<2
	O = bj
aO:
	ft = *(*int32)(unsafe.Add(a, uint32(N)))
	if ft == 0 {
		aw = O
		goto e
	}
	fu = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if fu != 0 {
		goto aP
	}
	aw = O + 1
	goto e
az:
	bg = 0
	fq = m.G1
	fr = Fn10131(m, l3, bQ, b+80, bg, b+112, l2, az, fq+8201, bg)
	a = m.M
	if fr < bg {
		goto g
	}
	goto X
M:
	if l2 != 6 {
		goto aB
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bX {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bX + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bY {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bY + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bZ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bZ + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b0 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b1 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b1 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b2 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b2 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf
	goto j
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bW {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bW + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	a9 = 0
	fl = m.G1
	fm = Fn10131(m, l3, bQ, b+80, a9, b+112, l2, az, fl+8201, a9)
	a = m.M
	if fm < a9 {
		goto g
	}
	if 5 < uint32(l2) {
		goto j
	}
	goto X
O:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < bV {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = bV + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a7
	goto N
P:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bU {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bU + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a6
	goto O
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bT {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bT + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	goto P
R:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bS {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bS + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	goto Q
aA:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bR {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bR + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a3
	goto R
aP:
	fv = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if fv == 0 {
		goto aC
	}
	fw = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if fw == 0 {
		goto aD
	}
	b7 = O + 4
	if b7 != 6 {
		N = N + 16
		O = b7
		goto aO
	}
	goto j
F:
	v = bN
	w = d
	x = e
	y = 1409
	z = i
	goto b
Y:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bG
	t = bG
	u = bG
a2:
	hl = Fn10013(m, K, d0, b+148, b+152, b+156, dZ)
	a = m.M
	switch hl + 1 {
	case 0:
		U = t
		V = h
		D = K
		W = d
		X = e
		Y = g
		Z = 1438
		aa = f
		ab = u
		goto f
	case 1:
		goto a3
	default:
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if t == 0 {
		goto G
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d1 {
		goto G
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d2
	if d2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if u == 0 {
		goto H
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d3 {
		goto H
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d4
	if d4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d5 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d5 + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, hn, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aq
	d6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d6 {
		goto Z
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d7
	if d7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if aq != 0 {
		goto a5
	}
	U = bH
	V = h
	D = K
	W = d
	X = e
	Y = g
	Z = 1439
	aa = f
	ab = bI
	goto f
aa:
	K = J
	dZ = dQ
	d0 = 0
	goto Y
d:
	dW = R
	dX = 0
	dY = S
	goto aL
a6:
	bE = 1402
	bF = 0
	if 1073741823 < bm {
		R = bF
		S = bE
		goto d
	}
	dV = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dV
	if dV != 0 {
		R = bF
		S = bE
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	R = bF
	S = bE
	goto d
ab:
	if 1073741823 < bn {
		d = aD
		goto r
	}
	cs = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cs
	if cs != 0 {
		d = aD
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = aD
	goto r
aI:
	bl = m.Env.PyFrozenSet_New(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if bl == 0 {
		goto a6
	}
	bn = bm
	aD = bl
	goto ab
aJ:
	cr = cn + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = cr
	bn = cr
	aD = s
	goto ab
q:
	aC = 1402
	co = m.G1
	Fn10030(m, co+33856, aC, co+1036)
	a = m.M
	bk = 0
	cp = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cp {
		R = bk
		S = aC
		goto d
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cq
	if cq != 0 {
		R = bk
		S = aC
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	R = bk
	S = aC
	goto d
S:
	fA = *(*int32)(unsafe.Add(a, uint32(aB)+152))
	cg = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, aB, 0)
	a = m.M
	if cg != 0 {
		H = cg
		goto aG
	}
	ch = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ci {
		aj = ch
		goto q
	}
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = ci + 1
	aj = cj
	goto q
aK:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bo
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[365])))
	ct = m.Env.PySequence_Contains(m, d, fK)
	a = m.M
	if !(bo <= ct) {
		v = bo
		w = d
		x = e
		y = 1404
		z = i
		goto b
	}
	if ct != 1 {
		goto a7
	}
	cu = 0
	cv = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[366])))
	fM = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[367])))
	fN = m.Env.PyDict_SetItem(m, e, fL, fM)
	a = m.M
	if !(cu <= fN) {
		v = cu
		w = d
		x = e
		y = 1405
		z = i
		goto b
	}
a7:
	aE = 0
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[368])))
	cw = m.Env.PySequence_Contains(m, d, fP)
	a = m.M
	if !(aE <= cw) {
		v = aE
		w = d
		x = e
		y = 1406
		z = i
		goto b
	}
	if cw != 1 {
		goto a8
	}
	cx = 0
	cy = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[369])))
	fR = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[367])))
	fS = m.Env.PyDict_SetItem(m, e, fQ, fR)
	a = m.M
	if !(cx <= fS) {
		k = cx
		l = 0
		n = d
		o = e
		p = 1407
		q = i
		goto a
	}
a8:
	fT = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[370])))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fU)+72))
	if cA == 0 {
		goto a9
	}
	fV = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, c, cz)
	a = m.M
	A = fV
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = A
	if A == 0 {
		bN = aE
		goto F
	}
	ak = m.Env.PyDict_Copy(m, e)
	a = m.M
	if ak == 0 {
		bN = aE
		goto F
	}
	fX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fY = m.G32
	if fX == fY {
		goto bb
	}
	al = A
	P = 0
	cF = b + 84
	cG = -2147483646
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	am = m.Env.PyObject_VectorcallDict(m, al, cF, cG, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = am
	if P == 0 {
		goto I
	}
	cH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cH {
		goto I
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cI
	if cI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
I:
	cJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cJ {
		goto ac
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cK
	if cK != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ac:
	cL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cL {
		goto ad
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cM
	if cM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ad:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bq
	if am == bq {
		bN = bq
		goto F
	}
	cN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cN {
		goto ae
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cO
	if cO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ae:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = br
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[371])))
	cP = m.Env.PySequence_Contains(m, d, f0)
	a = m.M
	if br <= cP {
		goto bd
	}
	v = br
	w = d
	x = e
	y = 1418
	z = i
	goto b
a9:
	fW = m.Env.PyObject_GetAttr(m, c, cz)
	a = m.M
	A = fW
	goto ba
bb:
	aF = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cB {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cB + 1
be:
	cC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cC {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cC + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cD {
		goto af
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cE
	if cE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	al = aF
	P = bp
	cF = b + 80
	cG = 3
	goto bc
bd:
	if cP != 0 {
		goto bg
	}
	cQ = 0
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[372])))
	cR = m.Env.PySequence_Contains(m, d, f2)
	a = m.M
	if cQ <= cR {
		goto bh
	}
	v = cQ
	w = d
	x = e
	y = 1422
	z = i
	goto b
c:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dJ
	hb = m.G5
	if r != hb {
		goto bi
	}
	dK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dK + 21168
	hc = m.G4
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.Env.PyErr_Format(m, hd, dK+106776, b)
	a = m.M
	k = dJ
	l = h
	n = d
	o = e
	p = 1438
	q = f
	goto a
J:
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	h = bx
	f = bz
	goto c
bg:
	g8 = m.G14
	dE = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < dE {
		goto bj
	}
	g9 = m.G14
	*(*int32)(unsafe.Add(a, uint32(g9))) = dE + 1
bj:
	dF = *(*int32)(unsafe.Add(a, uint32(i)))
	ha = m.G14
	if dF <= 1073741823 {
		goto bk
	}
	h = 0
	f = ha
	goto c
bh:
	if cR != 0 {
		h = 0
		f = i
		goto c
	}
	f3 = m.G14
	cS = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < cS {
		goto bl
	}
	f4 = m.G14
	*(*int32)(unsafe.Add(a, uint32(f4))) = cS + 1
bl:
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto ag
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cU
	if cU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	cV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cV {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cV + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	cW = 0
	j = m.Env.PyObject_VectorcallMethod(m, f6, b+80, int32(-2147483645), cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto ah
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	if cY != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	f7 = m.G14
	if j == 0 {
		k = cW
		l = 0
		n = d
		o = e
		p = 1426
		q = f7
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	f8 = m.G5
	if j != f8 {
		goto bn
	}
	cZ = m.G5
	f9 = m.G14
	if g == cZ {
		h = cZ
		f = f9
		goto c
	}
	ga = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[374])))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if c1 == 0 {
		goto bo
	}
	gc = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, c, c0)
	a = m.M
	I = gc
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I
	c2 = 1429
	ge = m.G5
	gf = m.G14
	if I == 0 {
		v = ge
		w = d
		x = e
		y = c2
		z = gf
		goto b
	}
	c3 = 0
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[375])))
	c4 = Fn10160(m, I, gh)
	a = m.M
	gi = m.G5
	gj = m.G14
	if c4 < c3 {
		k = c3
		l = gi
		n = d
		o = e
		p = c2
		q = gj
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c5 {
		goto ai
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c6
	if c6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c7
	if c4 == c7 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gk = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[376])))
	gl = m.G5
	if bs == gl {
		goto bq
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(c8)+84))
	gn = m.G33
	if c8 == gn {
		goto aj
	}
	if gm&268435456 == 0 {
		goto aj
	}
bq:
	gp = m.Env.PyNumber_Remainder(m, bs, g)
	a = m.M
	Q = gp
br:
	c9 = 1430
	gr = m.G5
	gs = m.G14
	if Q == 0 {
		v = gr
		w = d
		x = e
		y = c9
		z = gs
		goto b
	}
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	gt = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	an = Fn10014(m, gu, b+84, -2147483647, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = an
	da = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < da {
		goto ak
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = db
	if db != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ak:
	gv = m.G5
	gw = m.G14
	if an == 0 {
		k = aG
		l = gv
		n = d
		o = e
		p = c9
		q = gw
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dc {
		goto K
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dd
	if dd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
K:
	gx = m.G26
	de = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < de {
		goto bs
	}
	gy = m.G26
	*(*int32)(unsafe.Add(a, uint32(gy))) = de + 1
bs:
	gz = m.G14
	df = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < df {
		goto al
	}
	gA = m.G14
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = dg
	if dg != 0 {
		goto al
	}
	gB = m.G14
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
al:
	gC = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[364])))
	gD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if di == 0 {
		goto bt
	}
	gE = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	B = gE
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = B
	ao = 1432
	bt = 0
	gG = m.G5
	gH = m.G26
	if B == bt {
		k = bt
		l = gG
		n = d
		o = e
		p = ao
		q = gH
		goto a
	}
	gI = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[378])))
	gJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gJ)+64))
	if dk == 0 {
		goto bv
	}
	gK = m.G1
	gL = m.G5
	gM = m.G26
	gN = m.Env.Py_EnterRecursiveCall(m, gK+14034)
	a = m.M
	if gN != 0 {
		k = bt
		l = gL
		n = d
		o = e
		p = ao
		q = gM
		goto a
	}
	bu = 0
	dl = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, B, dj, bu)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dl != 0 {
		aH = dl
		goto am
	}
	gO = m.G5
	gP = m.G26
	gQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gQ != 0 {
		k = bu
		l = gO
		n = d
		o = e
		p = ao
		q = gP
		goto a
	}
	gR = m.G1
	gS = m.G24
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	m.Env.PyErr_SetString(m, gT, gR+53068)
	a = m.M
	gU = m.G5
	gV = m.G26
	k = bu
	l = gU
	n = d
	o = e
	p = ao
	q = gV
	goto a
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	dt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dt {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dt + 1
bw:
	g0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g1 = m.G33
	if g0 != g1 {
		goto bx
	}
	du = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < du {
		E = j
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = du + 1
	E = j
an:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = E
	dv = 1434
	g3 = m.G14
	if E == 0 {
		v = j
		w = d
		x = e
		y = dv
		z = g3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	dw = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aI = m.Env.PyObject_VectorcallMethod(m, g5, b+80, int32(-2147483645), int32(0))
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dx {
		goto ao
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dy
	if dy != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dz {
		goto ap
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dA
	if dA != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bw
	g6 = m.G14
	if aI == bw {
		k = bw
		l = j
		n = d
		o = e
		p = dv
		q = g6
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aI)))
	g7 = m.G14
	if 1073741823 < dB {
		h = j
		f = g7
		goto c
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dC
	dD = m.G14
	if dC == 0 {
		bx = j
		by = aI
		bz = dD
		goto J
	}
	h = j
	f = dD
	goto c
bo:
	gd = m.Env.PyObject_GetAttr(m, c, c0)
	a = m.M
	I = gd
	goto bp
aj:
	gq = m.Env.PyUnicode_Format(m, bs, g)
	a = m.M
	Q = gq
	goto br
bt:
	gF = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	B = gF
	goto bu
am:
	dn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dn {
		goto aq
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = do
	if do != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(aH)))
	gY = m.G26
	gZ = m.G5
	if 1073741823 < dp {
		h = gZ
		f = gY
		goto c
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dq
	dr = m.G26
	ds = m.G5
	if dq == 0 {
		bx = ds
		by = aH
		bz = dr
		goto J
	}
	h = ds
	f = dr
	goto c
bv:
	bv = 0
	gW = m.G5
	gX = m.G26
	dm = m.Env.PyObject_Call(m, B, dj, bv)
	a = m.M
	if dm == bv {
		k = bv
		l = gW
		n = d
		o = e
		p = ao
		q = gX
		goto a
	}
	aH = dm
	goto am
bx:
	g2 = m.Env.PyObject_Str(m, j)
	a = m.M
	E = g2
	goto an
bk:
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dG
	dH = m.G14
	dI = 0
	if dG != 0 {
		h = dI
		f = dH
		goto c
	}
	bx = dI
	by = i
	bz = dH
	goto J
bi:
	dL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hf = m.G9
	hg = m.G1
	if dL == hf {
		goto by
	}
	dM = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[380])))
	hh = m.G10
	if dL != hh {
		goto bz
	}
by:
	dN = m.Env.PyDict_Size(m, r)
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dO {
		ap = r
		bC = 1
		bD = dN
		goto ar
	}
	dP = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = dO + dP
	ap = r
	bC = dP
	bD = dN
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ap
	if ap != 0 {
		K = ap
		dZ = bC
		d0 = bD
		goto Y
	}
	v = h
	w = d
	x = e
	y = 1438
	z = f
	goto b
bz:
	if dM == 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	dQ = 0
	J = m.Env.PyObject_VectorcallMethod(m, dM, b+80, int32(-2147483647), dQ)
	a = m.M
	if J != 0 {
		goto bB
	}
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dR
	k = dR
	l = h
	n = d
	o = e
	p = 1438
	q = f
	goto a
k:
	ap = aJ
	bC = 0
	bD = aK
	goto ar
bA:
	hk = m.Env.PyObject_GetIter(m, r)
	a = m.M
	aJ = hk
	aK = 0
	goto k
bB:
	dS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hi = m.G13
	if dS == hi {
		goto aa
	}
	hj = m.G11
	if dS == hj {
		goto aa
	}
	bA = m.Env.PyObject_GetIter(m, J)
	a = m.M
	bB = 0
	dT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dT {
		aJ = bA
		aK = bB
		goto k
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dU
	if dU != 0 {
		aJ = bA
		aK = bB
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aJ = bA
	aK = bB
	goto k
a3:
	ea = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ea {
		goto as
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eb
	if eb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
as:
	ho = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+87)))
	if hp&16 == 0 {
		at = g
		goto bC
	}
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bJ
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[381])))
	C = Fn10011(m, hr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = C
	ec = 1443
	if C == bJ {
		U = t
		V = h
		D = bJ
		W = d
		X = e
		Y = g
		Z = ec
		aa = f
		ab = u
		goto f
	}
	hs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ht = m.G32
	if hs == ht {
		goto bD
	}
	L = C
	aL = -2147483646
	as = 0
	aM = b + 84
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hv
	eh = 0
	ei = Fn10014(m, L, aM, aL, eh)
	a = m.M
	Fn9997(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eh
	ej = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ej {
		goto at
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ek
	if ek != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
at:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bM
	if ei == bM {
		U = t
		V = h
		D = bM
		W = d
		X = e
		Y = g
		Z = ec
		aa = f
		ab = u
		goto f
	}
	el = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < el {
		goto au
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = em
	if em != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
au:
	at = ei
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < en {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = en + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	hw = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	if F == 0 {
		goto bF
	}
	eo = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eo {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eo + 1
bG:
	hx = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[384])))
	aN = m.Env.PyObject_VectorcallMethod(m, hy, b+80, int32(-2147483646), F)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ep {
		goto av
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eq
	if eq != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < er {
		goto aw
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = es
	if es != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if aN != 0 {
		goto bH
	}
bF:
	U = t
	V = h
	D = 0
	W = d
	X = e
	Y = at
	Z = 1444
	aa = f
	ab = u
	goto f
a5:
	d8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < d8 {
		goto ax
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = d9
	if d9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	t = bH
	u = bI
	goto a2
bD:
	T = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ed {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ed + 1
bI:
	ee = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ee {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ee + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	bK = 3
	bL = b + 80
	ef = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ef {
		L = T
		aL = bK
		as = ar
		aM = bL
		goto L
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eg
	if eg != 0 {
		L = T
		aL = bK
		as = ar
		aM = bL
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	L = T
	aL = bK
	as = ar
	aM = bL
	goto L
bH:
	et = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < et {
		goto ay
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eu
	if eu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ay:
	ev = m.G5
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < ew {
		ac = t
		ad = h
		ae = ev
		af = d
		ag = e
		au = at
		av = f
		ah = u
		goto U
	}
	ex = m.G5
	*(*int32)(unsafe.Add(a, uint32(ex))) = ew + 1
	ac = t
	ad = h
	ae = ex
	af = d
	ag = e
	au = at
	av = f
	ah = u
	goto U
}
