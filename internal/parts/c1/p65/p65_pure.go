//go:build !arm64 && !amd64

package p65

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p64"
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
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a8 + 9130
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a8 + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a8 + 107070
	fO = m.G16
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, a8+106450, d+32)
	a = m.M
f:
	fE = m.G1
	Fn780(m, fE+8951, 639, fE+2244)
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
	Fn780(m, fv+8951, av, fv+2244)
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
	Fn780(m, fk+8951, cc, fk+2244)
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
	iG = m.Env.PyErr_Format(m, iF, iD+71406, d)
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
	Fn780(m, fc+8951, 642, fc+2244)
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
	fI = Fn927(m, l3, l1+l2<<2, d+88, bx, d+84, l2, bv, fH+9130, bx)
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
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = a6 + 9130
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = a6 + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = a6 + 107070
	fJ = m.G16
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, a6+106450, d+64)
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
	gq = m.Env.PyErr_Format(m, gp, gm+71406, d+16)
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
func Fn1124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bU, fS, b, fT, bk, bl, bV, bm, fU, fV, E, aT, fW, fX, fY, aU int32
	var bW, c, bX, bY, fZ, bn, f0, ac, bZ, aV, f1, f2, f3, b0, b1, b2 int32
	var f4, f5, f6, b3, v, f7, f8, bo, bp, b4, b5, b6, b7, b8, ad, R int32
	var b9, ca, d, cb, cc, cd, ce, f9, ga, gb, gc, cf, cg, ch, ci, gd int32
	var ge, y, gf, cj, gg, ck, gh, gi, p, cl, cm, gj, S, cn, gk, gl int32
	var co, z, cp, cq, cr, gm, gn, cs, gp, gq, gr, gs, ct, gt, gu, bq int32
	var br, cu, cv, cw, cx, bs, cy, cz, ae, af, cA, cB, cC, cD, aW, ag int32
	var cE, cF, cG, bt, j, cH, gv, cI, gw, gx, gy, gz, ah, bu, cJ, cK int32
	var gA, cL, gB, gC, gD, gE, gF, cM, gG, cN, gH, ai, cO, gI, cP, aX int32
	var cQ, cR, gJ, gK, A, gL, cS, gM, cT, gN, gO, q, cU, cV, gP, T int32
	var cW, gQ, gR, cX, B, cY, cZ, c0, gS, gT, c1, gU, gV, gW, gX, gY int32
	var gZ, bv, bw, c2, c3, c4, c5, aj, bx, c6, c7, ak, c8, c9, da, db int32
	var aY, al, dc, dd, de, df, g0, by, g1, am, dg, dh, g2, g3, g4, di int32
	var n, g5, dj, g6, dk, bz, g7, g8, bA, dl, g9, ha, hb, hc, dm, dn int32
	var s, do, dp, hd, he, dq, aZ, dr, hf, ds, hg, hh, hi, bB, a0, dt int32
	var du, dv, dw, dx, dy, dz, hj, hk, hl, hm, hn, dA, ho, hp, t, dB int32
	var dC, dD, hq, bC, hr, an, dE, dF, hs, ht, hu, dG, w, hv, hw, bD int32
	var bE, dH, dI, dJ, dK, dL, ao, U, dM, l, dN, dO, dP, dQ, dR, hx int32
	var hy, dS, dT, a1, dU, hz, dV, bF, dW, dX, ap, hA, hB, hC, hD, bG int32
	var dY, dZ, d0, hE, hF, hG, a2, d1, bH, d2, bI, d3, d4, aq, ar, d5 int32
	var d6, o, d7, d8, hH, bJ, F, as, hI, hJ, d9, ea, eb, ec, ed, e int32
	var f, ee, ef, hK, hL, eg, a3, eh, hM, hN, hO, hP, ei, a4, ej, ek int32
	var hQ, hR, hS, hT, el, em, at, k, hU, en, hV, hW, hX, hY, au, bK int32
	var eo, ep, hZ, eq, h0, h1, h2, h3, h4, er, h5, es, h6, av, et, h7 int32
	var eu, a5, ev, ew, h8, h9, C, ia, ex, ib, ey, ic, id, r, ez, eA int32
	var eB, ie, V, eC, ig, ih, D, eD, eE, eF, ii, ij, eG, ik, il, im int32
	var in, io, ip, bL, bM, eH, eI, eJ, eK, bN, eL, eM, aw, ax, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, iq, bO, ir, ay, eV, eW, is, it, iu, eX int32
	var x, iv, eY, iw, eZ, bP, ix, iy, bQ, e0, iz, iA, iB, iC, e1, e2 int32
	var u, e3, e4, iD, iE, e5, a6, e6, iF, iG, iH, iI, e7, a7, e8, e9 int32
	var fa, fb, fc, fd, fe, iJ, iK, iL, iM, iN, iO, iP, bR, a8, ff, a9 int32
	var ba, fg, fh, fi, iQ, fj, fk, iR, iS, iT, bS, bT, fl, az, aA, aB int32
	var bb, fm, fn, fo, fp, fq, fr, g, h, i, fs, ft, fu, fv, fw, fx int32
	var aC, aD, aE, aF, aG, aH, fy, fz, fA, fB, aI, aJ, aK, aL, aM, aN int32
	var fC, fD, W, X, Y, Z, aa, G, H, I, J, K, fE, fF, aO, aP int32
	var aQ, aR, L, N, O, P, fG, fH, bc, bd, be, fI, bf, bg, ab, fJ int32
	var fK, fL, fM, bh, bi, fN, fO, Q, bj, fP, fQ, fR, aS int32
	var iU int64
	_, _, _, _, _, _, _, _, _, _ = fY, f3, gs, gX, hn, hD, hG, in, iN, iT
	bU = 0
	fS = m.G0
	b = fS - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bU
	fT = m.G1
	iU = *(*int64)(unsafe.Add(a, uint32(fT)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = iU
	if l3 == bU {
		goto E
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bk < 0 {
		goto b
	}
	if bk == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV + 53778
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aV + 107070
	f1 = m.G16
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, aV+106450, b+128)
	a = m.M
b:
	fR = m.G1
	Fn780(m, fR+53751, 2087, fR+2244)
	a = m.M
	aS = 0
g:
	m.G0 = b + 192
	return aS
h:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bj == 0 {
		aS = Q
		goto g
	}
	fP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fP {
		aS = Q
		goto g
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fQ
	if fQ != 0 {
		aS = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aS = Q
	goto g
G:
	fN = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fN {
		Q = bh
		goto h
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fO
	if fO != 0 {
		Q = bh
		goto h
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	Q = bh
	goto h
r:
	fJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fJ {
		goto H
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fK
	if fK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	if ab == 0 {
		goto s
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fL {
		goto s
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fM
	if fM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	if bg == 0 {
		Q = bf
		goto h
	}
	bh = bf
	bi = bg
	goto G
i:
	fI = m.G1
	Fn780(m, fI+53751, be, fI+2244)
	a = m.M
	bf = 0
	bg = bc
	ab = bd
	goto r
c:
	fG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fG {
		bc = L
		bd = N
		be = P
		goto i
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fH
	if fH != 0 {
		bc = L
		bd = N
		be = P
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	bc = L
	bd = N
	be = P
	goto i
j:
	if aQ == 0 {
		bc = aO
		bd = aP
		be = aR
		goto i
	}
	L = aO
	N = aP
	O = aQ
	P = aR
	goto c
d:
	fE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fE {
		aO = H
		aP = I
		aQ = J
		aR = K
		goto j
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fF
	if fF != 0 {
		aO = H
		aP = I
		aQ = J
		aR = K
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	aO = H
	aP = I
	aQ = J
	aR = K
	goto j
e:
	if W == 0 {
		aO = X
		aP = Y
		aQ = Z
		aR = aa
		goto j
	}
	G = W
	H = X
	I = Y
	J = Z
	K = aa
	goto d
t:
	fC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fC {
		W = aI
		X = aJ
		Y = aL
		Z = aM
		aa = aN
		goto e
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fD
	if fD != 0 {
		W = aI
		X = aJ
		Y = aL
		Z = aM
		aa = aN
		goto e
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	W = aI
	X = aJ
	Y = aL
	Z = aM
	aa = aN
	goto e
I:
	fB = 0
	aI = fB
	aJ = c
	aK = fy
	aL = fB
	aM = fz
	aN = fA
	goto t
k:
	if aE == 0 {
		W = aC
		X = aD
		Y = aF
		Z = aG
		aa = aH
		goto e
	}
	aI = aC
	aJ = aD
	aK = aE
	aL = aF
	aM = aG
	aN = aH
	goto t
J:
	aC = ft
	aD = fu
	aE = fv
	aF = fw
	aG = 0
	aH = fx
	goto k
a:
	fs = m.G1
	Fn780(m, fs+53751, g, fs+2244)
	a = m.M
	bf = 0
	bg = h
	ab = i
	goto r
K:
	if ci != 0 {
		goto aR
	}
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[14])))
	y = Fn769(m, ge)
	a = m.M
	if y != 0 {
		goto aS
	}
	g = 2092
	h = c
	i = 0
	goto a
u:
	ch = m.G1
	Fn780(m, ch+53751, 2090, ch+2244)
	a = m.M
	bh = 0
	bi = c
	goto G
v:
	f7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f8 = m.G32
	if f7 == f8 {
		goto aT
	}
	b8 = b + 188
	ad = v
	R = 0
	b9 = -2147483648
aU:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = R
	d = Fn772(m, ad, b8, b9)
	a = m.M
	if R == ca {
		goto w
	}
	cb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cb {
		goto w
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cc
	if cc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	cd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cd {
		goto L
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ce
	if ce != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
L:
	if d == 0 {
		goto u
	}
	f9 = m.G26
	if c == f9 {
		goto M
	}
	ga = m.G14
	if c == ga {
		goto M
	}
	gb = m.G5
	if c != gb {
		goto aV
	}
M:
	gc = m.G26
	ci = base.B2i32(c == gc)
	goto K
aW:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aX
	}
	f4 = m.G20
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, b2, f5)
	a = m.M
	if f6 == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b3 = Fn783(m, bn)
	a = m.M
	if b3 == 0 {
		goto u
	}
	v = b3
	goto v
aY:
	if E == 0 {
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b0 {
		goto b
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b1
	if b1 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
x:
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bX + 1
aZ:
	bY = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[1])))
	bn = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[13])))
	f0 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fZ, bn, f0)
	a = m.M
	if ac == 0 {
		goto aW
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bZ {
		v = ac
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bZ + 1
	v = ac
	goto v
E:
	if l2 != 1 {
		goto aQ
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bW {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bW + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aU
	c = aU
	goto x
F:
	bm = 0
	fU = m.G1
	fV = Fn927(m, l3, l1+l2<<2, b+184, bm, b+180, l2, bk, fU+53778, bm)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if fV < bm {
		goto aY
	}
	if l2 != 0 {
		c = E
		goto x
	}
	if E != 0 {
		c = E
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b+176))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 1
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aT + 53778
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aT + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aT + 107070
	fW = m.G16
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, aT+106450, b+160)
	a = m.M
	goto b
aP:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bV {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bV + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bl
	goto F
aT:
	bo = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b4 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b4 + 1
a2:
	b5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b5 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b5 + 1
a3:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b6 {
		goto N
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b7
	if b7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	b8 = b + 184
	ad = bo
	R = bp
	b9 = 1
	goto aU
aV:
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cf <= cg {
		ci = cg
		goto K
	}
	g = 2091
	h = c
	i = cf
	goto a
aR:
	bt = 0
	j = Fn948(m, c, bt, bt)
	a = m.M
	if j != 0 {
		goto a4
	}
	g = 2094
	h = c
	i = bt
	goto a
aS:
	gf = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[15])))
	gg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if ck == 0 {
		goto a5
	}
	gh = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, y, cj)
	a = m.M
	p = gh
a6:
	if p != 0 {
		goto a7
	}
	fy = y
	fz = 0
	fA = 2092
	goto I
a5:
	gi = m.Env.PyObject_GetAttr(m, y, cj)
	a = m.M
	p = gi
	goto a6
a7:
	cl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cl {
		goto O
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cm
	if cm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	gj = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[16])))
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cn + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = S
	co = 0
	z = m.Env.PyObject_VectorcallMethod(m, gl, b+184, int32(-2147483646), co)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cp {
		goto P
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cq
	if cq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
P:
	if z == 0 {
		L = c
		N = co
		O = p
		P = 2093
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gm = m.G33
	if cr == gm {
		goto a9
	}
	gn = m.G5
	if z != gn {
		cs = m.G1
		gp = *(*int32)(unsafe.Add(a, uint32(cr)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = cs + 29536
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = gp
		gq = m.G16
		gr = *(*int32)(unsafe.Add(a, uint32(gq)))
		gs = m.Env.PyErr_Format(m, gr, cs+29027, b)
		a = m.M
		ct = 0
		aC = ct
		aD = c
		aE = z
		aF = ct
		aG = p
		aH = 2093
		goto k
	}
a9:
	gt = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gu = m.G32
	if gt == gu {
		goto ba
	}
	bs = 0
	cy = b + 188
	cz = -2147483647
	ae = p
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = z
	af = Fn772(m, ae, cy, cz)
	a = m.M
	Fn746(m, bs)
	a = m.M
	cA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cA {
		goto Q
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cB
	if cB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	cC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cC {
		goto R
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cD
	if cD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
R:
	aW = 2092
	ag = 0
	if af == ag {
		g = aW
		h = c
		i = ag
		goto a
	}
	cE = 0
	Fn815(m, af, cE, cE)
	a = m.M
	cF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cF {
		g = aW
		h = c
		i = ag
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cG
	if cG != 0 {
		g = aW
		h = c
		i = ag
		goto a
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	g = aW
	h = c
	i = ag
	goto a
ba:
	bq = *(*int32)(unsafe.Add(a, uint32(p)+8))
	br = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cu {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cu + 1
bc:
	cv = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cv {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cv + 1
bd:
	cw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cw {
		goto S
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cx
	if cx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	bs = br
	cy = b + 184
	cz = 2
	ae = bq
	goto bb
a4:
	cH = 0
	gv = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[18])))
	if j == cI {
		aX = cH
		goto y
	}
	gw = m.G5
	if j == gw {
		goto T
	}
	gx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gy = m.G33
	if gx != gy {
		goto be
	}
	gz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if gz != 1 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bu = ah & 32
	cJ = int32(uint32(ah)>>2) & 7
	if cJ == 1 {
		goto bf
	}
	if cJ != 2 {
		goto bg
	}
	if bu == 0 {
		goto bh
	}
	if ah&64 != 0 {
		goto bi
	}
	cK = 28
bj:
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(j+cK))))
	ai = gA
l:
	if ai == 91 {
		aX = cH
		goto y
	}
T:
	aX = 1
y:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cQ {
		goto U
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	if cR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	if aX == 0 {
		goto bk
	}
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[14])))
	A = Fn769(m, gK)
	a = m.M
	if A != 0 {
		goto bl
	}
	g = 2095
	h = c
	i = 0
	goto a
V:
	g = 2098
	h = c
	i = 0
	goto a
W:
	fq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fq {
		goto X
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fr
	if fr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
X:
	aC = 0
	aD = fn
	aE = fm
	aF = 0
	aG = fo
	aH = fp
	goto k
f:
	bb = az
	fm = aA
	fn = c
	fo = 0
	fp = aB
	goto W
be:
	cO = 0
	gI = m.Env.PyObject_RichCompare(m, j, cI, int32(3))
	a = m.M
	cP = Fn963(m, gI)
	a = m.M
	if cO <= cP {
		aX = cP
		goto y
	}
	az = j
	aA = cO
	aB = 2094
	goto f
bg:
	if bu == 0 {
		goto bm
	}
	if ah&64 != 0 {
		goto bn
	}
	cM = 28
bo:
	cN = j + cM
bp:
	gH = *(*int32)(unsafe.Add(a, uint32(cN)))
	ai = gH
	goto l
bh:
	gE = *(*int32)(unsafe.Add(a, uint32(j)+28))
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(gE))))
	ai = gF
	goto l
bf:
	if bu == 0 {
		goto bq
	}
	if ah&64 != 0 {
		goto br
	}
	cL = 28
bs:
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(j+cL))))
	ai = gB
	goto l
bi:
	cK = 20
	goto bj
bq:
	gC = *(*int32)(unsafe.Add(a, uint32(j)+28))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(gC))))
	ai = gD
	goto l
br:
	cL = 20
	goto bs
bm:
	gG = *(*int32)(unsafe.Add(a, uint32(j)+28))
	cN = gG
	goto bp
bn:
	cM = 20
	goto bo
bk:
	df = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[1])))
	by = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[19])))
	g1 = *(*int32)(unsafe.Add(a, uint32(by)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, g0, by, g1)
	a = m.M
	if am == 0 {
		goto bt
	}
	dg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dg {
		n = am
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dg + 1
	n = am
Y:
	g5 = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[20])))
	g6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(g6)+64))
	if dk == 0 {
		goto bu
	}
	bz = 2098
	g7 = m.G1
	g8 = m.Env.Py_EnterRecursiveCall(m, g7+14230)
	a = m.M
	if g8 == 0 {
		goto bv
	}
	az = n
	aA = 0
	aB = bz
	goto f
bl:
	gL = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[15])))
	gM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(gM)+72))
	if cT == 0 {
		goto bw
	}
	gN = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, A, cS)
	a = m.M
	q = gN
bx:
	if q != 0 {
		goto by
	}
	fy = A
	fz = 0
	fA = 2095
	goto I
bw:
	gO = m.Env.PyObject_GetAttr(m, A, cS)
	a = m.M
	q = gO
	goto bx
by:
	cU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cU {
		goto Z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cV
	if cV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	gP = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[21])))
	cW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cW {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cW + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = T
	cX = 0
	B = m.Env.PyObject_VectorcallMethod(m, gR, b+184, int32(-2147483646), cX)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cY {
		goto aa
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cZ
	if cZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aa:
	if B == 0 {
		G = q
		H = c
		I = cX
		J = 0
		K = 2097
		goto d
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gS = m.G33
	if c0 == gS {
		goto bA
	}
	gT = m.G5
	if B != gT {
		c1 = m.G1
		gU = *(*int32)(unsafe.Add(a, uint32(c0)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = c1 + 29536
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = gU
		gV = m.G16
		gW = *(*int32)(unsafe.Add(a, uint32(gV)))
		gX = m.Env.PyErr_Format(m, gW, c1+29027, b+112)
		a = m.M
		ft = q
		fu = c
		fv = B
		fw = 0
		fx = 2097
		goto J
	}
bA:
	gY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gZ = m.G32
	if gY == gZ {
		goto bB
	}
	aj = q
	bx = 0
	c6 = b + 188
	c7 = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = B
	ak = Fn772(m, aj, c6, c7)
	a = m.M
	Fn746(m, bx)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c8 {
		goto ab
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c9
	if c9 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	da = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < da {
		goto ac
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = db
	if db != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ac:
	aY = 2095
	al = 0
	if ak == al {
		g = aY
		h = c
		i = al
		goto a
	}
	dc = 0
	Fn815(m, ak, dc, dc)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dd {
		g = aY
		h = c
		i = al
		goto a
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = de
	if de != 0 {
		g = aY
		h = c
		i = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	g = aY
	h = c
	i = al
	goto a
bB:
	bv = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < c2 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = c2 + 1
bD:
	c3 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < c3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = c3 + 1
bE:
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c4 {
		goto ad
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	if c5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	aj = bv
	bx = bw
	c6 = b + 184
	c7 = 2
	goto bC
bt:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto bF
	}
	g2 = m.G20
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_GivenExceptionMatches(m, dh, g3)
	a = m.M
	if g4 == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	di = Fn783(m, by)
	a = m.M
	if di == 0 {
		goto V
	}
	n = di
	goto Y
ae:
	do = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < do {
		goto af
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dp
	if dp != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
af:
	hd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	he = m.G11
	if hd != he {
		goto bG
	}
	dq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dq <= aZ {
		goto ag
	}
	if aZ <= dq>>1 {
		goto ag
	}
	dr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dr {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dr + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aZ + 1
	hf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hf+aZ<<2))) = s
m:
	dv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dv {
		goto ah
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dw
	if dw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+56))
	if dy == 0 {
		goto bI
	}
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	if dz != 0 {
		goto bJ
	}
bI:
	hj = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hj
	hk = m.G1
	hl = m.G16
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, hk+71406, b+16)
	a = m.M
	g = 2099
	h = c
	i = 0
	goto a
bu:
	dm = 0
	dn = m.Env.PyObject_Call(m, n, dj, dm)
	a = m.M
	if dn != 0 {
		s = dn
		goto ae
	}
	az = n
	aA = dm
	aB = 2098
	goto f
bv:
	bA = 0
	dl = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, n, dj, bA)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dl != 0 {
		s = dl
		goto ae
	}
	g9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g9 != 0 {
		az = n
		aA = bA
		aB = bz
		goto f
	}
	ha = m.G1
	hb = m.G24
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	m.Env.PyErr_SetString(m, hc, ha+53042)
	a = m.M
	az = n
	aA = bA
	aB = bz
	goto f
ai:
	G = s
	H = c
	I = fl
	J = 0
	K = 2098
	goto d
bG:
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d
	bB = 0
	a0 = m.Env.PyObject_VectorcallMethod(m, hi, b+184, int32(-2147483646), bB)
	a = m.M
	if a0 == bB {
		fl = bB
		goto ai
	}
	dt = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dt {
		goto m
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = du
	if du != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto m
ag:
	ds = 0
	hg = m.Env.PyList_Append(m, d, s)
	a = m.M
	if ds <= hg {
		goto m
	}
	fl = ds
	goto ai
bJ:
	dA = 0
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[10])))
	t = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, hp)
	a = m.M
	if t == 0 {
		g = 2099
		h = c
		i = dA
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dB {
		goto aj
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dC
	if dC != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	dD = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[1])))
	bC = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[22])))
	hr = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, hq, bC, hr)
	a = m.M
	if an == 0 {
		goto bK
	}
	dE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dE {
		w = an
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dE + 1
	w = an
ak:
	hv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hw = m.G32
	if hv == hw {
		goto bL
	}
	dL = b + 188
	ao = w
	U = 0
	dM = -2147483647
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = U
	l = Fn772(m, ao, dL, dM)
	a = m.M
	if U == 0 {
		goto z
	}
	dN = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dN {
		goto z
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dO
	if dO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
z:
	dP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dP {
		goto al
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dQ
	if dQ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
al:
	if l != 0 {
		goto bN
	}
	g = 2100
	h = t
	i = 0
	goto a
am:
	g = 2100
	h = t
	i = dA
	goto a
bK:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto bO
	}
	hs = m.G20
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_GivenExceptionMatches(m, dF, ht)
	a = m.M
	if hu == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	dG = Fn783(m, bC)
	a = m.M
	if dG == 0 {
		goto am
	}
	w = dG
	goto ak
bL:
	bD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dH {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dH + 1
bP:
	dI = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dI {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = dI + 1
bQ:
	dJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dJ {
		goto an
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dK
	if dK != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	dL = b + 184
	ao = bD
	U = bE
	dM = 2
	goto bM
bN:
	dR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hx = m.G13
	if dR == hx {
		goto bR
	}
	hy = m.G11
	if dR != hy {
		goto bS
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dS != 2 {
		ap = dS
		goto ao
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dU {
		dV = dT
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dU + 1
	hz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dV = hz
bT:
	bF = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if dW <= 1073741823 {
		bI = bF
		d3 = dW
		d4 = a1
		goto ap
	}
	aq = bF
	ar = a1
aq:
	d5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d5 {
		e = aq
		f = ar
		goto n
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d6
	if d6 == 0 {
		eb = l
		ec = aq
		ed = ar
		goto ar
	}
	e = aq
	f = ar
n:
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ee {
		goto as
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ef
	if ef != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
as:
	hK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hL = m.G11
	if hK != hL {
		goto bU
	}
	eg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eg <= a3 {
		goto at
	}
	if a3 <= eg>>1 {
		goto at
	}
	eh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eh {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eh + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a3 + 1
	hM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hM+a3<<2))) = f
o:
	hQ = m.G26
	if e == hQ {
		goto au
	}
	hR = m.G14
	if e == hR {
		goto au
	}
	hS = m.G5
	if e != hS {
		goto bW
	}
au:
	hT = m.G26
	em = base.B2i32(e == hT)
bX:
	if em == 0 {
		goto bY
	}
	at = 0
	k = Fn948(m, e, at, at)
	a = m.M
	if k == at {
		goto av
	}
	hU = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[23])))
	if k == en {
		a5 = at
		goto A
	}
	hV = m.G5
	if k == hV {
		goto aw
	}
	hW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hX = m.G33
	if hW != hX {
		goto bZ
	}
	hY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hY != 1 {
		goto aw
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bK = au & 32
	eo = int32(uint32(au)>>2) & 7
	if eo == 1 {
		goto b0
	}
	if eo != 2 {
		goto b1
	}
	if bK == 0 {
		goto b2
	}
	if au&64 != 0 {
		goto b3
	}
	ep = 28
b4:
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(k+ep))))
	av = hZ
p:
	if av == 93 {
		a5 = at
		goto A
	}
aw:
	a5 = 1
A:
	ev = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ev {
		goto ax
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ew
	if ew != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ax:
	if a5 == 0 {
		goto b5
	}
bY:
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[14])))
	C = Fn769(m, h9)
	a = m.M
	if C != 0 {
		goto b6
	}
	g = 2103
	h = e
	i = f
	goto a
B:
	G = l
	H = t
	I = bS
	J = 0
	K = bT
	goto d
ay:
	fh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fh {
		goto az
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fi
	if fi != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
az:
	iQ = Fn1035(m)
	a = m.M
	if iQ != 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fg
	fj = m.G1
	if F != 0 {
		goto b8
	}
	fk = 29262
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fj + fk
	iR = m.G34
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_Format(m, iS, fj+55352, b+96)
	a = m.M
b7:
	ft = 0
	fu = t
	fv = F
	fw = 0
	fx = 2100
	goto J
ar:
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
	e = ec
	f = ed
	goto n
ca:
	d7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d7 {
		goto aA
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d8
	if d8 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aA:
	hH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(hH)+112))
	F = m.T0[bJ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if F != 0 {
		goto cb
	}
	fg = 0
	goto ay
aB:
	bS = 0
	bT = 2100
	goto B
bS:
	o = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if o != 0 {
		goto ca
	}
	goto aB
ap:
	*(*int32)(unsafe.Add(a, uint32(bI))) = d3 + 1
	aq = bI
	ar = d4
	goto aq
cc:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < d1 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = d1 + 1
cd:
	bH = *(*int32)(unsafe.Add(a, uint32(l)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741824 <= d2 {
		aq = bH
		ar = a2
		goto aq
	}
	bI = bH
	d3 = d2
	d4 = a2
	goto ap
ao:
	if ap < 3 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	hA = m.G1
	hB = m.G34
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_Format(m, hC, hA+106534, b+64)
	a = m.M
	goto aB
bR:
	dX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if dX == 2 {
		goto cc
	}
	ap = dX
	goto ao
ce:
	bG = 0
	dY = 2100
	if ap < bG {
		bS = bG
		bT = dY
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	dZ = m.G1
	if ap == 1 {
		goto cf
	}
	d0 = 29262
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dZ + d0
	hE = m.G34
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = m.Env.PyErr_Format(m, hF, dZ+55352, b+80)
	a = m.M
	bS = bG
	bT = dY
	goto B
cf:
	d0 = 107070
	goto cg
cb:
	as = m.T0[bJ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if as == 0 {
		fg = 1
		goto ay
	}
	hI = m.T0[bJ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	hJ = Fn1038(m, hI, 2)
	a = m.M
	if !(0 <= hJ) {
		bb = as
		fm = F
		fn = t
		fo = o
		fp = 2100
		goto W
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d9 {
		e = as
		f = F
		goto n
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ea
	if ea != 0 {
		e = as
		f = F
		goto n
	}
	eb = o
	ec = as
	ed = F
	goto ar
aC:
	g = 2101
	h = e
	i = f
	goto a
bU:
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d
	ei = 0
	a4 = m.Env.PyObject_VectorcallMethod(m, hP, b+184, int32(-2147483646), ei)
	a = m.M
	if a4 == ei {
		goto aC
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ej {
		goto o
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ek
	if ek != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto o
at:
	hN = m.Env.PyList_Append(m, d, f)
	a = m.M
	if 0 <= hN {
		goto o
	}
	goto aC
b5:
	eU = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[1])))
	bO = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[19])))
	ir = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, iq, bO, ir)
	a = m.M
	if ay == 0 {
		goto ch
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eV {
		x = ay
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eV + 1
	x = ay
aD:
	iv = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[24])))
	iw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(iw)+64))
	if eZ == 0 {
		goto ci
	}
	bP = 2106
	ix = m.G1
	iy = m.Env.Py_EnterRecursiveCall(m, ix+14230)
	a = m.M
	if iy == 0 {
		goto cj
	}
	a9 = 0
	ba = bP
C:
	G = x
	H = e
	I = f
	J = a9
	K = ba
	goto d
bZ:
	et = 0
	h7 = m.Env.PyObject_RichCompare(m, k, en, int32(3))
	a = m.M
	eu = Fn963(m, h7)
	a = m.M
	if et <= eu {
		a5 = eu
		goto A
	}
	W = k
	X = e
	Y = f
	Z = et
	aa = 2102
	goto e
b1:
	if bK == 0 {
		goto ck
	}
	if au&64 != 0 {
		goto cl
	}
	er = 28
cm:
	es = k + er
cn:
	h6 = *(*int32)(unsafe.Add(a, uint32(es)))
	av = h6
	goto p
b2:
	h3 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(h3))))
	av = h4
	goto p
b0:
	if bK == 0 {
		goto co
	}
	if au&64 != 0 {
		goto cp
	}
	eq = 28
cq:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(k+eq))))
	av = h0
	goto p
av:
	g = 2102
	h = e
	i = f
	goto a
bW:
	el = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if el < 0 {
		goto av
	}
	em = el
	goto bX
b3:
	ep = 20
	goto b4
co:
	h1 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(h1))))
	av = h2
	goto p
cp:
	eq = 20
	goto cq
ck:
	h5 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	es = h5
	goto cn
cl:
	er = 20
	goto cm
b6:
	ia = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[15])))
	ib = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if ey == 0 {
		goto cr
	}
	ic = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, C, ex)
	a = m.M
	r = ic
cs:
	if r != 0 {
		goto ct
	}
	ez = 0
	aI = ez
	aJ = e
	aK = C
	aL = f
	aM = ez
	aN = 2103
	goto t
cr:
	id = m.Env.PyObject_GetAttr(m, C, ex)
	a = m.M
	r = id
	goto cs
ct:
	eA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eA {
		goto aE
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aE:
	ie = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[25])))
	eC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eC {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = eC + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = V
	D = m.Env.PyObject_VectorcallMethod(m, ih, b+184, int32(-2147483646), int32(0))
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eD {
		goto aF
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eE
	if eE != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aF:
	if D == 0 {
		L = e
		N = f
		O = r
		P = 2105
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ii = m.G33
	if eF == ii {
		goto cv
	}
	ij = m.G5
	if D != ij {
		eG = m.G1
		ik = *(*int32)(unsafe.Add(a, uint32(eF)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = eG + 29536
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = ik
		il = m.G16
		im = *(*int32)(unsafe.Add(a, uint32(il)))
		in = m.Env.PyErr_Format(m, im, eG+29027, b+32)
		a = m.M
		aC = 0
		aD = e
		aE = D
		aF = f
		aG = r
		aH = 2105
		goto k
	}
cv:
	io = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ip = m.G32
	if io == ip {
		goto cw
	}
	bN = 0
	eL = b + 188
	eM = -2147483647
	aw = r
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = D
	ax = Fn772(m, aw, eL, eM)
	a = m.M
	Fn746(m, bN)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eN {
		goto aG
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eO
	if eO != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aG:
	eP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eP {
		goto aH
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eQ
	if eQ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aH:
	if ax == 0 {
		goto D
	}
	eR = 0
	Fn815(m, ax, eR, eR)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eS {
		goto D
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eT
	if eT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
D:
	g = 2103
	h = e
	i = f
	goto a
cw:
	bL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eH {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eH + 1
cy:
	eI = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eI {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = eI + 1
cz:
	eJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eJ {
		goto aI
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eK
	if eK != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aI:
	bN = bM
	eL = b + 184
	eM = 2
	aw = bL
	goto cx
aJ:
	g = 2106
	h = e
	i = f
	goto a
ch:
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW == 0 {
		goto cA
	}
	is = m.G20
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	iu = m.Env.PyErr_GivenExceptionMatches(m, eW, it)
	a = m.M
	if iu == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cA:
	eX = Fn783(m, bO)
	a = m.M
	if eX == 0 {
		goto aJ
	}
	x = eX
	goto aD
aK:
	e3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e3 {
		goto aL
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e4
	if e4 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aL:
	iD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iE = m.G11
	if iD != iE {
		goto cB
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e5 <= a6 {
		goto aM
	}
	if a6 <= e5>>1 {
		goto aM
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e6 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e6 + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a6 + 1
	iF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(iF+a6<<2))) = u
q:
	fa = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fa {
		goto aN
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fb
	if fb != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aN:
	fc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+56))
	if fd == 0 {
		goto cD
	}
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	if fe != 0 {
		goto cE
	}
cD:
	iJ = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iJ
	iK = m.G1
	iL = m.G16
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_Format(m, iM, iK+71406, b+48)
	a = m.M
cF:
	g = 2107
	h = e
	i = f
	goto a
ci:
	e1 = 0
	e2 = m.Env.PyObject_Call(m, x, eY, e1)
	a = m.M
	if e2 != 0 {
		u = e2
		goto aK
	}
	a9 = e1
	ba = 2106
	goto C
cj:
	bQ = 0
	e0 = m.T0[eZ].(func(*base.Module, int32, int32, int32) int32)(m, x, eY, bQ)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if e0 != 0 {
		u = e0
		goto aK
	}
	iz = m.Env.PyErr_Occurred(m)
	a = m.M
	if iz != 0 {
		a9 = bQ
		ba = bP
		goto C
	}
	iA = m.G1
	iB = m.G24
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	m.Env.PyErr_SetString(m, iC, iA+53042)
	a = m.M
	a9 = bQ
	ba = bP
	goto C
aO:
	L = e
	N = f
	O = u
	P = 2106
	goto c
cB:
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d
	e7 = 0
	a7 = m.Env.PyObject_VectorcallMethod(m, iI, b+184, int32(-2147483646), e7)
	a = m.M
	if a7 == e7 {
		goto aO
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e8 {
		goto q
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e9
	if e9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto q
aM:
	iG = m.Env.PyList_Append(m, d, u)
	a = m.M
	if 0 <= iG {
		goto q
	}
	goto aO
cG:
	a8 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a8 != 0 {
		goto cH
	}
	L = e
	N = f
	O = bR
	P = 2107
	goto c
cE:
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[10])))
	bR = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, e, iP)
	a = m.M
	if bR != 0 {
		goto cG
	}
	goto cF
cH:
	ff = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ff {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ff + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(a8)+20)) = bR
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = d
	bf = a8
	bg = e
	ab = f
	goto r
b8:
	fk = 107070
	goto b9
}
func Fn1135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cj, gO, b, gP, bC, bD, ck, bE, gQ, gR, E, a5, gS, gT, gU, a6 int32
	var cl, e, cm, cn, gV, bF, gW, ah, co, a7, gX, gY, gZ, cp, cq, cr int32
	var g0, g1, g2, cs, v, g3, g4, bG, bH, ct, cu, cv, cw, cx, ai, S int32
	var cy, cz, d, cA, cB, cC, cD, g5, g6, g7, g8, cE, cF, cG, cH, a8 int32
	var F, cI, g9, bI, ha, aj, cJ, cK, hb, hc, hd, cL, G, cM, cN, cO int32
	var cP, cQ, cR, cS, he, bJ, hf, ak, cT, cU, hg, hh, hi, cV, w, hj int32
	var hk, bK, bL, cW, cX, cY, cZ, al, c0, T, c1, i, c2, c3, c4, c5 int32
	var c6, hl, hm, c7, c8, a9, c9, hn, da, bM, db, dc, am, ho, hp, hq int32
	var hr, bN, dd, de, df, hs, ht, hu, ba, dg, bO, dh, bP, di, dj, an int32
	var ao, dk, dl, o, dm, dn, hv, bQ, H, ap, do, hw, hx, dp, dq, dr int32
	var ds, dt, s, l, du, dv, hy, hz, dw, bb, dx, hA, hB, hC, hD, dy int32
	var bc, dz, dA, dB, dC, dD, hE, dE, dF, hF, hG, hH, dG, bR, bS, dH int32
	var c, f, hI, hJ, hK, hL, dI, dJ, bT, I, dK, hM, bU, hN, aq, dL int32
	var dM, hO, hP, hQ, dN, J, dO, dP, dQ, dR, dS, dT, hR, hS, z, hT int32
	var dU, hU, dV, hV, hW, r, dW, dX, dY, hX, U, dZ, hY, hZ, A, d0 int32
	var d1, d2, h0, h1, d3, h2, h3, h4, h5, h6, h7, bV, bW, d4, d5, d6 int32
	var d7, d8, bX, d9, ar, as, ea, eb, ec, ed, bd, ee, ef, eg, eh, h8 int32
	var bY, h9, at, ei, ej, ia, ib, ic, ek, x, id, ie, bZ, b0, el, em int32
	var en, eo, au, V, ep, eq, j, er, es, et, eu, ev, ig, ih, ew, ex int32
	var be, ey, ii, ez, b1, eA, eB, av, ij, ik, il, im, b2, eC, eD, eE int32
	var in, io, ip, bf, eF, b3, eG, eH, b4, eI, aw, ax, eJ, eK, p, eL int32
	var eM, iq, b5, K, ay, ir, is, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var g, h, eW, eX, eY, eZ, it, iu, e0, bg, e1, iv, iw, ix, iy, e2 int32
	var bh, e3, e4, iz, iA, iB, iC, e5, e6, b6, L, e7, iD, b7, iE, az int32
	var e8, e9, iF, iG, iH, fa, N, fb, fc, fd, fe, ff, fg, fh, iI, b8 int32
	var iJ, aA, fi, fj, iK, iL, iM, fk, y, iN, iO, b9, ca, fl, fm, fn int32
	var fo, W, aB, fp, fq, k, fr, fs, ft, fu, fv, iP, iQ, fw, fx, bi int32
	var fy, iR, fz, cb, fA, fB, aC, iS, iT, iU, iV, fC, fD, fE, iW, iX int32
	var iY, bj, fF, cc, fG, fH, cd, fI, aD, aE, fJ, fK, q, fL, fM, iZ int32
	var ce, O, aF, fN, i0, i1, fO, fP, fQ, fR, fS, t, n, fT, fU, fV int32
	var fW, i2, i3, fX, bk, fY, i4, i5, i6, i7, fZ, bl, f0, f1, f2, f3 int32
	var f4, i8, f5, f6, i9, ja, jb, bm, f7, f8, f9, ga, cf, u, P, bn int32
	var gb, gc, cg, gd, ge, gf, jc, gg, gh, jd, je, jf, ch, ci, B, C int32
	var D, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, Q, aG, aH int32
	var aI, aJ, aK, aL, gv, gw, X, Y, Z, aa, ab, ac, bo, bp, bq, br int32
	var bs, bt, gx, gy, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, gz, gA int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, gB, gC, bu, bv, bw, gD, ad, ae int32
	var af, gE, bx, by, ag, gF, gG, gH, gI, bz, bA, gJ, gK, R, bB, gL int32
	var gM, gN, a4 int32
	var jg int64
	_, _, _, _, _, _, _, _, _, _, _, _ = gU, gZ, hr, hu, hH, h5, im, ip, iV, iY, jb, jf
	cj = 0
	gO = m.G0
	b = gO - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cj
	gP = m.G1
	jg = *(*int64)(unsafe.Add(a, uint32(gP)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jg
	if l3 == cj {
		goto J
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bC < 0 {
		goto b
	}
	if bC == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto bc
	default:
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 1
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7 + 62529
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a7 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a7 + 107070
	gX = m.G16
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, a7+106450, b+160)
	a = m.M
b:
	gN = m.G1
	Fn780(m, gN+62502, 2379, gN+2244)
	a = m.M
	a4 = 0
i:
	m.G0 = b + 224
	return a4
j:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bB == 0 {
		a4 = R
		goto i
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gL {
		a4 = R
		goto i
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gM
	if gM != 0 {
		a4 = R
		goto i
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	a4 = R
	goto i
L:
	gJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gJ {
		R = bz
		goto j
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gK
	if gK != 0 {
		R = bz
		goto j
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	R = bz
	goto j
r:
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gF {
		goto M
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	if gG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if ag == 0 {
		goto s
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gH {
		goto s
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gI
	if gI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
s:
	if by == 0 {
		R = bx
		goto j
	}
	bz = bx
	bA = by
	goto L
c:
	gE = m.G1
	Fn780(m, gE+62502, ae, gE+2244)
	a = m.M
	bx = 0
	by = ad
	ag = af
	goto r
k:
	gD = m.G1
	Fn780(m, gD+62502, bw, gD+2244)
	a = m.M
	bx = 0
	by = bu
	ag = bv
	goto r
t:
	gB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gB {
		bu = a0
		bv = a1
		bw = a2
		goto k
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gC
	if gC != 0 {
		bu = a0
		bv = a1
		bw = a2
		goto k
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	bu = a0
	bv = a1
	bw = a2
	goto k
l:
	if aZ == 0 {
		bu = aW
		bv = aX
		bw = aY
		goto k
	}
	a0 = aW
	a1 = aX
	a2 = aY
	a3 = aZ
	goto t
u:
	gz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gz {
		aW = aR
		aX = aT
		aY = aU
		aZ = aV
		goto l
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gA
	if gA != 0 {
		aW = aR
		aX = aT
		aY = aU
		aZ = aV
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aW = aR
	aX = aT
	aY = aU
	aZ = aV
	goto l
m:
	if aN == 0 {
		aW = aM
		aX = aO
		aY = aP
		aZ = aQ
		goto l
	}
	aR = aM
	aS = aN
	aT = aO
	aU = aP
	aV = aQ
	goto u
N:
	gx = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gx {
		aM = bo
		aN = bp
		aO = bq
		aP = bs
		aQ = bt
		goto m
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gy
	if gy != 0 {
		aM = bo
		aN = bp
		aO = bq
		aP = bs
		aQ = bt
		goto m
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aM = bo
	aN = bp
	aO = bq
	aP = bs
	aQ = bt
	goto m
f:
	if aa == 0 {
		aM = X
		aN = Y
		aO = Z
		aP = ab
		aQ = ac
		goto m
	}
	bo = X
	bp = Y
	bq = Z
	br = aa
	bs = ab
	bt = ac
	goto N
g:
	gv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gv {
		goto O
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gw
	if gw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	X = aI
	Y = aG
	Z = aJ
	aa = aH
	ab = aK
	ac = aL
	goto f
P:
	gu = 0
	Q = gp
	aG = gq
	aH = gu
	aI = gr
	aJ = gs
	aK = gt
	aL = gu
	goto g
Q:
	Q = gi
	aG = 0
	aH = gj
	aI = gk
	aJ = gl
	aK = gm
	aL = gn
	goto g
R:
	aR = c
	aS = I
	aT = f
	aU = 2392
	aV = 0
	goto u
a:
	ad = B
	ae = C
	af = D
	goto c
v:
	B = c
	C = 2395
	D = f
	goto a
w:
	gp = j
	gq = ch
	gr = c
	gs = f
	gt = ci
	goto P
S:
	ge = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ge {
		goto T
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gf
	if gf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	jc = Fn1035(m)
	a = m.M
	if jc != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gd
	gg = m.G1
	if K != 0 {
		goto bf
	}
	gh = 29262
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gg + gh
	jd = m.G34
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, gg+55352, b+80)
	a = m.M
be:
	X = c
	Y = 0
	Z = f
	aa = K
	ab = 2395
	ac = 0
	goto f
x:
	ad = g
	ae = cg
	af = h
	goto c
U:
	cg = 2396
	goto x
d:
	bn = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bn != 0 {
		goto bh
	}
	ad = u
	ae = 2400
	af = P
	goto c
V:
	u = g
	P = h
	goto d
W:
	cg = 2397
	goto x
X:
	cf = 0
	Q = f7
	aG = cf
	aH = cf
	aI = f8
	aJ = f9
	aK = ga
	aL = cf
	goto g
e:
	hI = m.G26
	if c == hI {
		goto Y
	}
	hJ = m.G14
	if c == hJ {
		goto Y
	}
	hK = m.G5
	if c != hK {
		goto bi
	}
Y:
	hL = m.G26
	dJ = base.B2i32(c == hL)
bj:
	if dJ == 0 {
		goto Z
	}
	bT = 0
	I = Fn948(m, c, bT, bT)
	a = m.M
	if I == bT {
		goto aa
	}
	dK = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[1])))
	bU = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[27])))
	hN = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hM, bU, hN)
	a = m.M
	if aq == 0 {
		goto bk
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dL {
		J = aq
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dL + 1
	J = aq
ab:
	dO = 0
	dP = m.Env.PySequence_Contains(m, J, I)
	a = m.M
	if dO <= dP {
		goto bl
	}
	Q = J
	aG = I
	aH = 0
	aI = c
	aJ = f
	aK = 2392
	aL = dO
	goto g
ac:
	c = e
	f = 0
	goto e
ad:
	ad = e
	ae = 2389
	af = dH
	goto c
ae:
	if cH == 0 {
		goto ac
	}
	a8 = 0
	F = Fn948(m, e, a8, a8)
	a = m.M
	if F == a8 {
		dH = a8
		goto ad
	}
	cI = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[1])))
	bI = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[28])))
	ha = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bI, ha)
	a = m.M
	if aj == 0 {
		goto bm
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cJ {
		G = aj
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cJ + 1
	G = aj
af:
	cM = 0
	cN = m.Env.PySequence_Contains(m, G, F)
	a = m.M
	if cM <= cN {
		goto bn
	}
	gp = F
	gq = G
	gr = e
	gs = cM
	gt = 2389
	goto P
y:
	cG = m.G1
	Fn780(m, cG+62502, 2388, cG+2244)
	a = m.M
	bz = 0
	bA = e
	goto L
z:
	g3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g4 = m.G32
	if g3 == g4 {
		goto bo
	}
	cx = b + 220
	ai = v
	S = 0
	cy = -2147483648
bp:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	d = Fn772(m, ai, cx, cy)
	a = m.M
	if S == cz {
		goto A
	}
	cA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cA {
		goto A
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cB
	if cB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	cC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cC {
		goto ag
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cD
	if cD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ag:
	if d == 0 {
		goto y
	}
	g5 = m.G26
	if e == g5 {
		goto ah
	}
	g6 = m.G14
	if e == g6 {
		goto ah
	}
	g7 = m.G5
	if e != g7 {
		goto bq
	}
ah:
	g8 = m.G26
	cH = base.B2i32(e == g8)
	goto ae
br:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bs
	}
	g0 = m.G20
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, cr, g1)
	a = m.M
	if g2 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cs = Fn783(m, bF)
	a = m.M
	if cs == 0 {
		goto y
	}
	v = cs
	goto z
bt:
	if E == 0 {
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
B:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
bu:
	cn = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[1])))
	bF = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[26])))
	gW = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bF, gW)
	a = m.M
	if ah == 0 {
		goto br
	}
	co = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < co {
		v = ah
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = co + 1
	v = ah
	goto z
J:
	if l2 != 1 {
		goto bd
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cl {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cl + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a6
	e = a6
	goto B
K:
	bE = 0
	gQ = m.G1
	gR = Fn927(m, l3, l1+l2<<2, b+216, bE, b+212, l2, bC, gQ+62529, bE)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if gR < bE {
		goto bt
	}
	if l2 != 0 {
		e = E
		goto B
	}
	if E != 0 {
		e = E
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+208))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a5 + 62529
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a5 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a5 + 107070
	gS = m.G16
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, a5+106450, b+192)
	a = m.M
	goto b
bc:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ck {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ck + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bD
	goto K
bo:
	bG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ct {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ct + 1
bx:
	cu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cu {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cu + 1
by:
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cv {
		goto ai
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cw
	if cw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	cx = b + 216
	ai = bG
	S = bH
	cy = 1
	goto bp
bq:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cE <= cF {
		cH = cF
		goto ae
	}
	dH = cE
	goto ad
aj:
	f7 = F
	f8 = e
	f9 = 0
	ga = 2389
	goto X
bm:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto bz
	}
	hb = m.G20
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, cK, hc)
	a = m.M
	if hd == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	cL = Fn783(m, bI)
	a = m.M
	if cL == 0 {
		goto aj
	}
	G = cL
	goto af
bn:
	cO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cO {
		goto ak
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cP
	if cP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cQ {
		goto al
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cR
	if cR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
al:
	if cN != 1 {
		goto ac
	}
	cS = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[1])))
	bJ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[29])))
	hf = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, he, bJ, hf)
	a = m.M
	if ak == 0 {
		goto bA
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cT {
		w = ak
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cT + 1
	w = ak
am:
	hj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hk = m.G32
	if hj == hk {
		goto bB
	}
	al = w
	c0 = b + 220
	T = 0
	c1 = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = T
	i = Fn772(m, al, c0, c1)
	a = m.M
	if T == 0 {
		goto C
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c2 {
		goto C
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c3
	if c3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
C:
	c4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c4 {
		goto an
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c5
	if c5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
an:
	if i == 0 {
		goto D
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hl = m.G13
	if c6 == hl {
		goto bD
	}
	hm = m.G11
	if c6 != hm {
		goto bE
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c7 != 2 {
		am = c7
		goto ao
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c9 {
		da = c8
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c9 + 1
	hn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	da = hn
bF:
	bM = *(*int32)(unsafe.Add(a, uint32(da)+4))
	db = *(*int32)(unsafe.Add(a, uint32(bM)))
	if db <= 1073741823 {
		bP = bM
		di = db
		dj = a9
		goto ap
	}
	an = bM
	ao = a9
aq:
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dk {
		s = an
		l = ao
		goto n
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dl
	if dl == 0 {
		dr = an
		ds = i
		dt = ao
		goto ar
	}
	s = an
	l = ao
n:
	du = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < du {
		goto as
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dv
	if dv != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	hy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hz = m.G11
	if hy != hz {
		goto bG
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dw <= bb {
		goto at
	}
	if bb <= dw>>1 {
		goto at
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dx {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dx + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb + 1
	hA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hA+bb<<2))) = l
	c = s
	f = l
	goto e
D:
	ad = e
	ae = 2390
	af = 0
	goto c
bA:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto bI
	}
	hg = m.G20
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_GivenExceptionMatches(m, cU, hh)
	a = m.M
	if hi == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	cV = Fn783(m, bJ)
	a = m.M
	if cV == 0 {
		goto D
	}
	w = cV
	goto am
bB:
	bK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cW {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cW + 1
bJ:
	cX = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cX {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cX + 1
bK:
	cY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cY {
		goto au
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cZ
	if cZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	al = bK
	c0 = b + 216
	T = bL
	c1 = 2
	goto bC
E:
	aR = e
	aS = i
	aT = bR
	aU = bS
	aV = 0
	goto u
av:
	dC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dC {
		goto aw
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dD
	if dD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	hE = Fn1035(m)
	a = m.M
	if hE != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dB
	dE = m.G1
	if H != 0 {
		goto bM
	}
	dF = 29262
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE + dF
	hF = m.G34
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, dE+55352, b+144)
	a = m.M
bL:
	dG = 0
	X = e
	Y = dG
	Z = 0
	aa = H
	ab = 2390
	ac = dG
	goto f
ar:
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
	s = dr
	l = dt
	goto n
bO:
	dm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dm {
		goto ax
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dn
	if dn != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	hv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(hv)+112))
	H = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if H != 0 {
		goto bP
	}
	dB = 0
	goto av
ay:
	bR = 0
	bS = 2390
	goto E
bE:
	o = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if o != 0 {
		goto bO
	}
	goto ay
ap:
	*(*int32)(unsafe.Add(a, uint32(bP))) = di + 1
	an = bP
	ao = dj
	goto aq
bQ:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dg {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dg + 1
bR:
	bO = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741824 <= dh {
		an = bO
		ao = ba
		goto aq
	}
	bP = bO
	di = dh
	dj = ba
	goto ap
ao:
	if am < 3 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	ho = m.G1
	hp = m.G34
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, ho+106534, b+112)
	a = m.M
	goto ay
bD:
	dc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dc == 2 {
		goto bQ
	}
	am = dc
	goto ao
bS:
	bN = 0
	dd = 2390
	if am < bN {
		bR = bN
		bS = dd
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
	de = m.G1
	if am == 1 {
		goto bT
	}
	df = 29262
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = de + df
	hs = m.G34
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, de+55352, b+128)
	a = m.M
	bR = bN
	bS = dd
	goto E
bT:
	df = 107070
	goto bU
bP:
	ap = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ap == 0 {
		dB = 1
		goto av
	}
	do = 0
	hw = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	hx = Fn1038(m, hw, 2)
	a = m.M
	if !(do <= hx) {
		gi = ap
		gj = H
		gk = e
		gl = do
		gm = 2390
		gn = o
		goto Q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		s = ap
		l = H
		goto n
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dq
	if dq != 0 {
		s = ap
		l = H
		goto n
	}
	dr = ap
	ds = o
	dt = H
	goto ar
az:
	B = s
	C = 2391
	D = l
	goto a
bG:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	dy = 0
	bc = m.Env.PyObject_VectorcallMethod(m, hD, b+216, int32(-2147483646), dy)
	a = m.M
	if bc == dy {
		goto az
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dz {
		c = s
		f = l
		goto e
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dA
	if dA != 0 {
		c = s
		f = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	c = s
	f = l
	goto e
at:
	hB = m.Env.PyList_Append(m, d, l)
	a = m.M
	if 0 <= hB {
		c = s
		f = l
		goto e
	}
	goto az
bM:
	dF = 107070
	goto bN
h:
	if f == 0 {
		goto F
	}
	eW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eW {
		goto F
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eX
	if eX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eY {
		goto aA
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ
	if eZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	it = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iu = m.G11
	if it != iu {
		goto bV
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e0 <= bg {
		goto aB
	}
	if bg <= e0>>1 {
		goto aB
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e1 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e1 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bg + 1
	iv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(iv+bg<<2))) = h
o:
	iz = m.G26
	if g == iz {
		goto aC
	}
	iA = m.G14
	if g == iA {
		goto aC
	}
	iB = m.G5
	if g != iB {
		goto bX
	}
aC:
	iC = m.G26
	e6 = base.B2i32(g == iC)
bY:
	if e6 == 0 {
		goto V
	}
	b6 = 0
	L = Fn948(m, g, b6, b6)
	a = m.M
	if L == b6 {
		goto W
	}
	e7 = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[1])))
	b7 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[28])))
	iE = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iD, b7, iE)
	a = m.M
	if az == 0 {
		goto bZ
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e8 {
		N = az
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = e8 + 1
	N = az
aD:
	fb = 0
	fc = m.Env.PySequence_Contains(m, N, L)
	a = m.M
	if fb <= fc {
		goto b0
	}
	gi = L
	gj = fb
	gk = g
	gl = h
	gm = 2397
	gn = N
	goto Q
aE:
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
	g = eU
	h = eV
	goto h
b1:
	eR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eR {
		g = ay
		h = K
		goto h
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eS
	if eS != 0 {
		g = ay
		h = K
		goto h
	}
	eT = p
	eU = ay
	eV = K
	goto aE
aF:
	bo = c
	bp = eN
	bq = f
	br = eO
	bs = eP
	bt = eQ
	goto N
Z:
	eh = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[1])))
	bY = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[30])))
	h9 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, h8, bY, h9)
	a = m.M
	if at == 0 {
		goto b2
	}
	ei = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ei {
		x = at
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ei + 1
	x = at
aG:
	id = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ie = m.G32
	if id == ie {
		goto b3
	}
	au = x
	V = 0
	ep = b + 220
	eq = -2147483647
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = V
	j = Fn772(m, au, ep, eq)
	a = m.M
	if V == 0 {
		goto G
	}
	er = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < er {
		goto G
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = es
	if es != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	et = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < et {
		goto aH
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eu
	if eu != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aH:
	if j == 0 {
		goto v
	}
	ev = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ig = m.G13
	if ev == ig {
		goto b5
	}
	ih = m.G11
	if ev != ih {
		goto b6
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ew != 2 {
		av = ew
		goto aI
	}
	ex = *(*int32)(unsafe.Add(a, uint32(j)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ey {
		ez = ex
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ey + 1
	ii = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ez = ii
b7:
	b1 = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(b1)))
	if eA <= 1073741823 {
		eH = eA
		b4 = b1
		eI = be
		goto aJ
	}
	aw = b1
	ax = be
aK:
	eJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eJ {
		g = aw
		h = ax
		goto h
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eK
	if eK == 0 {
		eT = j
		eU = aw
		eV = ax
		goto aE
	}
	g = aw
	h = ax
	goto h
bk:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto b8
	}
	hO = m.G20
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, dM, hP)
	a = m.M
	if hQ == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	dN = Fn783(m, bU)
	a = m.M
	if dN == 0 {
		goto R
	}
	J = dN
	goto ab
aa:
	B = c
	C = 2392
	D = f
	goto a
bi:
	dI = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dI < 0 {
		goto aa
	}
	dJ = dI
	goto bj
bl:
	dQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dQ {
		goto aL
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dR
	if dR != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aL:
	dS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dS {
		goto aM
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dT
	if dT != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aM:
	if dP != 1 {
		goto Z
	}
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[14])))
	z = Fn769(m, hS)
	a = m.M
	if z == 0 {
		B = c
		C = 2393
		D = f
		goto a
	}
	hT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[15])))
	hU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if dV == 0 {
		goto b9
	}
	hV = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, z, dU)
	a = m.M
	r = hV
ca:
	if r != 0 {
		goto cb
	}
	dW = 0
	eN = dW
	eO = z
	eP = 2393
	eQ = dW
	goto aF
b9:
	hW = m.Env.PyObject_GetAttr(m, z, dU)
	a = m.M
	r = hW
	goto ca
cb:
	dX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dX {
		goto aN
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dY
	if dY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aN:
	hX = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[31])))
	dZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dZ {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dZ + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = U
	A = m.Env.PyObject_VectorcallMethod(m, hZ, b+216, int32(-2147483646), int32(0))
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d0 {
		goto aO
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d1
	if d1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aO:
	if A == 0 {
		a0 = c
		a1 = f
		a2 = 2394
		a3 = r
		goto t
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h0 = m.G33
	if d2 == h0 {
		goto cd
	}
	h1 = m.G5
	if A != h1 {
		d3 = m.G1
		h2 = *(*int32)(unsafe.Add(a, uint32(d2)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = d3 + 29536
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = h2
		h3 = m.G16
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
		h5 = m.Env.PyErr_Format(m, h4, d3+29027, b+96)
		a = m.M
		X = c
		Y = 0
		Z = f
		aa = A
		ab = 2394
		ac = r
		goto f
	}
cd:
	h6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h7 = m.G32
	if h6 == h7 {
		goto ce
	}
	d8 = b + 220
	bX = 0
	d9 = -2147483647
	ar = r
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = A
	as = Fn772(m, ar, d8, d9)
	a = m.M
	Fn746(m, bX)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ea {
		goto aP
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eb
	if eb != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aP:
	ec = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ec {
		goto aQ
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ed
	if ed != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aQ:
	bd = 2393
	if as == 0 {
		B = c
		C = bd
		D = f
		goto a
	}
	ee = 0
	Fn815(m, as, ee, ee)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ef {
		B = c
		C = bd
		D = f
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eg
	if eg != 0 {
		B = c
		C = bd
		D = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	B = c
	C = bd
	D = f
	goto a
ce:
	bV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < d4 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = d4 + 1
cg:
	d5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < d5 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = d5 + 1
ch:
	d6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d6 {
		goto aR
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d7
	if d7 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aR:
	d8 = b + 216
	bX = bW
	d9 = 2
	ar = bV
	goto cf
b2:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto ci
	}
	ia = m.G20
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_GivenExceptionMatches(m, ej, ib)
	a = m.M
	if ic == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	ek = Fn783(m, bY)
	a = m.M
	if ek == 0 {
		goto v
	}
	x = ek
	goto aG
b3:
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	el = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < el {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = el + 1
cj:
	em = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < em {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = em + 1
ck:
	en = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < en {
		goto aS
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eo
	if eo != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	au = bZ
	V = b0
	ep = b + 216
	eq = 2
	goto b4
cl:
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		goto aT
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aT:
	iq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(iq)+112))
	K = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if K != 0 {
		goto cm
	}
	gd = 0
	goto S
aU:
	ch = 0
	ci = 2395
	goto w
b6:
	p = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if p != 0 {
		goto cl
	}
	goto aU
aJ:
	*(*int32)(unsafe.Add(a, uint32(b4))) = eH + 1
	aw = b4
	ax = eI
	goto aK
cn:
	bf = *(*int32)(unsafe.Add(a, uint32(j)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eF {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = eF + 1
co:
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	eG = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741824 <= eG {
		aw = b3
		ax = bf
		goto aK
	}
	eH = eG
	b4 = b3
	eI = bf
	goto aJ
aI:
	if av < 3 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ij = m.G1
	ik = m.G34
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.Env.PyErr_Format(m, il, ij+106534, b+48)
	a = m.M
	goto aU
b5:
	eB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eB == 2 {
		goto cn
	}
	av = eB
	goto aI
cp:
	b2 = 0
	eC = 2395
	if av < b2 {
		ch = b2
		ci = eC
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	eD = m.G1
	if av == 1 {
		goto cq
	}
	eE = 29262
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eD + eE
	in = m.G34
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_Format(m, io, eD+55352, b+64)
	a = m.M
	ch = b2
	ci = eC
	goto w
cq:
	eE = 107070
	goto cr
cm:
	ay = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if ay == 0 {
		gd = 1
		goto S
	}
	ir = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	is = Fn1038(m, ir, 2)
	a = m.M
	if 0 <= is {
		goto b1
	}
	eN = p
	eO = K
	eP = 2395
	eQ = ay
	goto aF
bV:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	e2 = 0
	bh = m.Env.PyObject_VectorcallMethod(m, iy, b+216, int32(-2147483646), e2)
	a = m.M
	if bh == e2 {
		goto U
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e3 {
		goto o
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = e4
	if e4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto o
aB:
	iw = m.Env.PyList_Append(m, d, h)
	a = m.M
	if 0 <= iw {
		goto o
	}
	goto U
bX:
	e5 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if e5 < 0 {
		goto W
	}
	e6 = e5
	goto bY
aV:
	f7 = L
	f8 = g
	f9 = h
	ga = 2397
	goto X
bZ:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto cs
	}
	iF = m.G20
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, e9, iG)
	a = m.M
	if iH == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	fa = Fn783(m, b7)
	a = m.M
	if fa == 0 {
		goto aV
	}
	N = fa
	goto aD
b0:
	fd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fd {
		goto aW
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fe
	if fe != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aW:
	ff = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ff {
		goto aX
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fg
	if fg != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aX:
	if fc != 1 {
		goto V
	}
	fh = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[1])))
	b8 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[29])))
	iJ = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, iI, b8, iJ)
	a = m.M
	if aA == 0 {
		goto ct
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fi {
		y = aA
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fi + 1
	y = aA
aY:
	iN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iO = m.G32
	if iN == iO {
		goto cu
	}
	W = 0
	aB = y
	fp = b + 220
	fq = -2147483647
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = W
	k = Fn772(m, aB, fp, fq)
	a = m.M
	if W == 0 {
		goto H
	}
	fr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fr {
		goto H
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fs
	if fs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	ft = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ft {
		goto aZ
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fu
	if fu != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aZ:
	if k == 0 {
		goto I
	}
	fv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iP = m.G13
	if fv == iP {
		goto cw
	}
	iQ = m.G11
	if fv != iQ {
		goto cx
	}
	fw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fw != 2 {
		aC = fw
		goto a0
	}
	fx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fy {
		fz = fx
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fy + 1
	iR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fz = iR
cy:
	cb = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(cb)))
	if fA <= 1073741823 {
		fH = fA
		cd = cb
		fI = bi
		goto a1
	}
	aD = cb
	aE = bi
a2:
	fJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fJ {
		t = aD
		n = aE
		goto p
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fK
	if fK == 0 {
		fQ = aD
		fR = aE
		fS = k
		goto a3
	}
	t = aD
	n = aE
p:
	fT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fT {
		goto a4
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fU
	if fU != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a4:
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fV {
		goto a5
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fW
	if fW != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a5:
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i3 = m.G11
	if i2 != i3 {
		goto cz
	}
	fX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fX <= bk {
		goto a6
	}
	if bk <= fX>>1 {
		goto a6
	}
	fY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fY {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fY + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bk + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(i4+bk<<2))) = n
	u = t
	P = n
	goto d
I:
	cg = 2398
	goto x
ct:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto cB
	}
	iK = m.G20
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.Env.PyErr_GivenExceptionMatches(m, fj, iL)
	a = m.M
	if iM == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	fk = Fn783(m, b8)
	a = m.M
	if fk == 0 {
		goto I
	}
	y = fk
	goto aY
cu:
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fl {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fl + 1
cC:
	fm = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fm {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fm + 1
cD:
	fn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fn {
		goto a7
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fo
	if fo != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a7:
	W = ca
	aB = b9
	fp = b + 216
	fq = 2
	goto cv
q:
	a0 = g
	a1 = h
	a2 = bm
	a3 = k
	goto t
a8:
	f3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f3 {
		goto a9
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f4
	if f4 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a9:
	i8 = Fn1035(m)
	a = m.M
	if i8 != 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f2
	f5 = m.G1
	if O != 0 {
		goto cF
	}
	f6 = 29262
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f5 + f6
	i9 = m.G34
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_Format(m, ja, f5+55352, b+32)
	a = m.M
cE:
	X = g
	Y = 0
	Z = h
	aa = O
	ab = 2398
	ac = 0
	goto f
a3:
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
	t = fQ
	n = fR
	goto p
cx:
	q = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if q != 0 {
		goto cH
	}
	bm = 2398
	goto q
a1:
	*(*int32)(unsafe.Add(a, uint32(cd))) = fH + 1
	aD = cd
	aE = fI
	goto a2
cI:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fF {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fF + 1
cJ:
	cc = *(*int32)(unsafe.Add(a, uint32(k)+20))
	fG = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741824 <= fG {
		aD = cc
		aE = bj
		goto a2
	}
	fH = fG
	cd = cc
	fI = bj
	goto a1
a0:
	if aC < 3 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	iS = m.G1
	iT = m.G34
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, iS+106534, b)
	a = m.M
	bm = 2398
	goto q
cw:
	fB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fB == 2 {
		goto cI
	}
	aC = fB
	goto a0
cK:
	fC = 2398
	if aC < 0 {
		bm = fC
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	fD = m.G1
	if aC == 1 {
		goto cL
	}
	fE = 29262
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fD + fE
	iW = m.G34
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, fD+55352, b+16)
	a = m.M
	bm = fC
	goto q
cL:
	fE = 107070
	goto cM
cH:
	fL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fL {
		goto ba
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fM
	if fM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ba:
	iZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(iZ)+112))
	O = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if O == 0 {
		f2 = 0
		goto a8
	}
	aF = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aF == 0 {
		f2 = 1
		goto a8
	}
	fN = 0
	i0 = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	i1 = Fn1038(m, i0, 2)
	a = m.M
	if !(fN <= i1) {
		Q = aF
		aG = q
		aH = O
		aI = g
		aJ = h
		aK = 2398
		aL = fN
		goto g
	}
	fO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fO {
		t = aF
		n = O
		goto p
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fP
	if fP != 0 {
		t = aF
		n = O
		goto p
	}
	fQ = aF
	fR = O
	fS = q
	goto a3
bb:
	ad = t
	ae = 2399
	af = n
	goto c
cz:
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	fZ = 0
	bl = m.Env.PyObject_VectorcallMethod(m, i7, b+216, int32(-2147483646), fZ)
	a = m.M
	if bl == fZ {
		goto bb
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f0 {
		u = t
		P = n
		goto d
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = f1
	if f1 != 0 {
		u = t
		P = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	u = t
	P = n
	goto d
a6:
	i5 = m.Env.PyList_Append(m, d, n)
	a = m.M
	if 0 <= i5 {
		u = t
		P = n
		goto d
	}
	goto bb
cF:
	f6 = 107070
	goto cG
bh:
	gb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gb {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gb + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = d
	gc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gc {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gc + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = u
	bx = bn
	by = u
	ag = P
	goto r
bf:
	gh = 107070
	goto bg
}
func Fn1137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cj, gO, b, gP, bC, bD, ck, bE, gQ, gR, E, a5, gS, gT, gU, a6 int32
	var cl, e, cm, cn, gV, bF, gW, ah, co, a7, gX, gY, gZ, cp, cq, cr int32
	var g0, g1, g2, cs, v, g3, g4, bG, bH, ct, cu, cv, cw, cx, ai, S int32
	var cy, cz, d, cA, cB, cC, cD, g5, g6, g7, g8, cE, cF, cG, cH, a8 int32
	var F, cI, g9, bI, ha, aj, cJ, cK, hb, hc, hd, cL, G, cM, cN, cO int32
	var cP, cQ, cR, cS, he, bJ, hf, ak, cT, cU, hg, hh, hi, cV, w, hj int32
	var hk, bK, bL, cW, cX, cY, cZ, al, c0, T, c1, i, c2, c3, c4, c5 int32
	var c6, hl, hm, c7, c8, a9, c9, hn, da, bM, db, dc, am, ho, hp, hq int32
	var hr, bN, dd, de, df, hs, ht, hu, ba, dg, bO, dh, bP, di, dj, an int32
	var ao, dk, dl, o, dm, dn, hv, bQ, H, ap, do, hw, hx, dp, dq, dr int32
	var ds, dt, s, l, du, dv, hy, hz, dw, bb, dx, hA, hB, hC, hD, dy int32
	var bc, dz, dA, dB, dC, dD, hE, dE, dF, hF, hG, hH, dG, bR, bS, dH int32
	var c, f, hI, hJ, hK, hL, dI, dJ, bT, I, dK, hM, bU, hN, aq, dL int32
	var dM, hO, hP, hQ, dN, J, dO, dP, dQ, dR, dS, dT, hR, hS, z, hT int32
	var dU, hU, dV, hV, hW, r, dW, dX, dY, hX, U, dZ, hY, hZ, A, d0 int32
	var d1, d2, h0, h1, d3, h2, h3, h4, h5, h6, h7, bV, bW, d4, d5, d6 int32
	var d7, d8, bX, d9, ar, as, ea, eb, ec, ed, bd, ee, ef, eg, eh, h8 int32
	var bY, h9, at, ei, ej, ia, ib, ic, ek, x, id, ie, bZ, b0, el, em int32
	var en, eo, au, V, ep, eq, j, er, es, et, eu, ev, ig, ih, ew, ex int32
	var be, ey, ii, ez, b1, eA, eB, av, ij, ik, il, im, b2, eC, eD, eE int32
	var in, io, ip, bf, eF, b3, eG, eH, b4, eI, aw, ax, eJ, eK, p, eL int32
	var eM, iq, b5, K, ay, ir, is, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var g, h, eW, eX, eY, eZ, it, iu, e0, bg, e1, iv, iw, ix, iy, e2 int32
	var bh, e3, e4, iz, iA, iB, iC, e5, e6, b6, L, e7, iD, b7, iE, az int32
	var e8, e9, iF, iG, iH, fa, N, fb, fc, fd, fe, ff, fg, fh, iI, b8 int32
	var iJ, aA, fi, fj, iK, iL, iM, fk, y, iN, iO, b9, ca, fl, fm, fn int32
	var fo, W, aB, fp, fq, k, fr, fs, ft, fu, fv, iP, iQ, fw, fx, bi int32
	var fy, iR, fz, cb, fA, fB, aC, iS, iT, iU, iV, fC, fD, fE, iW, iX int32
	var iY, bj, fF, cc, fG, fH, cd, fI, aD, aE, fJ, fK, q, fL, fM, iZ int32
	var ce, O, aF, fN, i0, i1, fO, fP, fQ, fR, fS, t, n, fT, fU, fV int32
	var fW, i2, i3, fX, bk, fY, i4, i5, i6, i7, fZ, bl, f0, f1, f2, f3 int32
	var f4, i8, f5, f6, i9, ja, jb, bm, f7, f8, f9, ga, cf, u, P, bn int32
	var gb, gc, cg, gd, ge, gf, jc, gg, gh, jd, je, jf, ch, ci, B, C int32
	var D, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, Q, aG, aH int32
	var aI, aJ, aK, aL, gv, gw, X, Y, Z, aa, ab, ac, bo, bp, bq, br int32
	var bs, bt, gx, gy, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, gz, gA int32
	var aW, aX, aY, aZ, a0, a1, a2, a3, gB, gC, bu, bv, bw, gD, ad, ae int32
	var af, gE, bx, by, ag, gF, gG, gH, gI, bz, bA, gJ, gK, R, bB, gL int32
	var gM, gN, a4 int32
	var jg int64
	_, _, _, _, _, _, _, _, _, _, _, _ = gU, gZ, hr, hu, hH, h5, im, ip, iV, iY, jb, jf
	cj = 0
	gO = m.G0
	b = gO - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cj
	gP = m.G1
	jg = *(*int64)(unsafe.Add(a, uint32(gP)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jg
	if l3 == cj {
		goto J
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bC < 0 {
		goto b
	}
	if bC == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto bc
	default:
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b+176))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 1
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a7 + 62570
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a7 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a7 + 107070
	gX = m.G16
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, a7+106450, b+160)
	a = m.M
b:
	gN = m.G1
	Fn780(m, gN+62543, 2420, gN+2244)
	a = m.M
	a4 = 0
i:
	m.G0 = b + 224
	return a4
j:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bB == 0 {
		a4 = R
		goto i
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gL {
		a4 = R
		goto i
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gM
	if gM != 0 {
		a4 = R
		goto i
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	a4 = R
	goto i
L:
	gJ = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gJ {
		R = bz
		goto j
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gK
	if gK != 0 {
		R = bz
		goto j
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	R = bz
	goto j
r:
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gF {
		goto M
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	if gG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	if ag == 0 {
		goto s
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gH {
		goto s
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gI
	if gI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
s:
	if by == 0 {
		R = bx
		goto j
	}
	bz = bx
	bA = by
	goto L
c:
	gE = m.G1
	Fn780(m, gE+62543, ae, gE+2244)
	a = m.M
	bx = 0
	by = ad
	ag = af
	goto r
k:
	gD = m.G1
	Fn780(m, gD+62543, bw, gD+2244)
	a = m.M
	bx = 0
	by = bu
	ag = bv
	goto r
t:
	gB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gB {
		bu = a0
		bv = a1
		bw = a2
		goto k
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gC
	if gC != 0 {
		bu = a0
		bv = a1
		bw = a2
		goto k
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	bu = a0
	bv = a1
	bw = a2
	goto k
l:
	if aZ == 0 {
		bu = aW
		bv = aX
		bw = aY
		goto k
	}
	a0 = aW
	a1 = aX
	a2 = aY
	a3 = aZ
	goto t
u:
	gz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gz {
		aW = aR
		aX = aT
		aY = aU
		aZ = aV
		goto l
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gA
	if gA != 0 {
		aW = aR
		aX = aT
		aY = aU
		aZ = aV
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	aW = aR
	aX = aT
	aY = aU
	aZ = aV
	goto l
m:
	if aN == 0 {
		aW = aM
		aX = aO
		aY = aP
		aZ = aQ
		goto l
	}
	aR = aM
	aS = aN
	aT = aO
	aU = aP
	aV = aQ
	goto u
N:
	gx = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gx {
		aM = bo
		aN = bp
		aO = bq
		aP = bs
		aQ = bt
		goto m
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gy
	if gy != 0 {
		aM = bo
		aN = bp
		aO = bq
		aP = bs
		aQ = bt
		goto m
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aM = bo
	aN = bp
	aO = bq
	aP = bs
	aQ = bt
	goto m
f:
	if aa == 0 {
		aM = X
		aN = Y
		aO = Z
		aP = ab
		aQ = ac
		goto m
	}
	bo = X
	bp = Y
	bq = Z
	br = aa
	bs = ab
	bt = ac
	goto N
g:
	gv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gv {
		goto O
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gw
	if gw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	X = aI
	Y = aG
	Z = aJ
	aa = aH
	ab = aK
	ac = aL
	goto f
P:
	gu = 0
	Q = gp
	aG = gq
	aH = gu
	aI = gr
	aJ = gs
	aK = gt
	aL = gu
	goto g
Q:
	Q = gi
	aG = 0
	aH = gj
	aI = gk
	aJ = gl
	aK = gm
	aL = gn
	goto g
R:
	aR = c
	aS = I
	aT = f
	aU = 2432
	aV = 0
	goto u
a:
	ad = B
	ae = C
	af = D
	goto c
v:
	B = c
	C = 2435
	D = f
	goto a
w:
	gp = j
	gq = ch
	gr = c
	gs = f
	gt = ci
	goto P
S:
	ge = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ge {
		goto T
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gf
	if gf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	jc = Fn1035(m)
	a = m.M
	if jc != 0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gd
	gg = m.G1
	if K != 0 {
		goto bf
	}
	gh = 29262
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gg + gh
	jd = m.G34
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, gg+55352, b+80)
	a = m.M
be:
	X = c
	Y = 0
	Z = f
	aa = K
	ab = 2435
	ac = 0
	goto f
x:
	ad = g
	ae = cg
	af = h
	goto c
U:
	cg = 2436
	goto x
d:
	bn = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bn != 0 {
		goto bh
	}
	ad = u
	ae = 2440
	af = P
	goto c
V:
	u = g
	P = h
	goto d
W:
	cg = 2437
	goto x
X:
	cf = 0
	Q = f7
	aG = cf
	aH = cf
	aI = f8
	aJ = f9
	aK = ga
	aL = cf
	goto g
e:
	hI = m.G26
	if c == hI {
		goto Y
	}
	hJ = m.G14
	if c == hJ {
		goto Y
	}
	hK = m.G5
	if c != hK {
		goto bi
	}
Y:
	hL = m.G26
	dJ = base.B2i32(c == hL)
bj:
	if dJ == 0 {
		goto Z
	}
	bT = 0
	I = Fn948(m, c, bT, bT)
	a = m.M
	if I == bT {
		goto aa
	}
	dK = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[1])))
	bU = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[32])))
	hN = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, hM, bU, hN)
	a = m.M
	if aq == 0 {
		goto bk
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dL {
		J = aq
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dL + 1
	J = aq
ab:
	dO = 0
	dP = m.Env.PySequence_Contains(m, J, I)
	a = m.M
	if dO <= dP {
		goto bl
	}
	Q = J
	aG = I
	aH = 0
	aI = c
	aJ = f
	aK = 2432
	aL = dO
	goto g
ac:
	c = e
	f = 0
	goto e
ad:
	ad = e
	ae = 2429
	af = dH
	goto c
ae:
	if cH == 0 {
		goto ac
	}
	a8 = 0
	F = Fn948(m, e, a8, a8)
	a = m.M
	if F == a8 {
		dH = a8
		goto ad
	}
	cI = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[1])))
	bI = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[28])))
	ha = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bI, ha)
	a = m.M
	if aj == 0 {
		goto bm
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cJ {
		G = aj
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cJ + 1
	G = aj
af:
	cM = 0
	cN = m.Env.PySequence_Contains(m, G, F)
	a = m.M
	if cM <= cN {
		goto bn
	}
	gp = F
	gq = G
	gr = e
	gs = cM
	gt = 2429
	goto P
y:
	cG = m.G1
	Fn780(m, cG+62543, 2428, cG+2244)
	a = m.M
	bz = 0
	bA = e
	goto L
z:
	g3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g4 = m.G32
	if g3 == g4 {
		goto bo
	}
	cx = b + 220
	ai = v
	S = 0
	cy = -2147483648
bp:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = S
	d = Fn772(m, ai, cx, cy)
	a = m.M
	if S == cz {
		goto A
	}
	cA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cA {
		goto A
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cB
	if cB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	cC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cC {
		goto ag
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cD
	if cD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ag:
	if d == 0 {
		goto y
	}
	g5 = m.G26
	if e == g5 {
		goto ah
	}
	g6 = m.G14
	if e == g6 {
		goto ah
	}
	g7 = m.G5
	if e != g7 {
		goto bq
	}
ah:
	g8 = m.G26
	cH = base.B2i32(e == g8)
	goto ae
br:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto bs
	}
	g0 = m.G20
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, cr, g1)
	a = m.M
	if g2 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	cs = Fn783(m, bF)
	a = m.M
	if cs == 0 {
		goto y
	}
	v = cs
	goto z
bt:
	if E == 0 {
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto b
B:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cm {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cm + 1
bu:
	cn = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[1])))
	bF = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[26])))
	gW = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gV, bF, gW)
	a = m.M
	if ah == 0 {
		goto br
	}
	co = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < co {
		v = ah
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = co + 1
	v = ah
	goto z
J:
	if l2 != 1 {
		goto bd
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cl {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cl + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a6
	e = a6
	goto B
K:
	bE = 0
	gQ = m.G1
	gR = Fn927(m, l3, l1+l2<<2, b+216, bE, b+212, l2, bC, gQ+62570, bE)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if gR < bE {
		goto bt
	}
	if l2 != 0 {
		e = E
		goto B
	}
	if E != 0 {
		e = E
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+208))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 1
	a5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = a5 + 62570
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a5 + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a5 + 107070
	gS = m.G16
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, a5+106450, b+192)
	a = m.M
	goto b
bc:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ck {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ck + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bD
	goto K
bo:
	bG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ct {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ct + 1
bx:
	cu = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cu {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cu + 1
by:
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cv {
		goto ai
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cw
	if cw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ai:
	cx = b + 216
	ai = bG
	S = bH
	cy = 1
	goto bp
bq:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cE <= cF {
		cH = cF
		goto ae
	}
	dH = cE
	goto ad
aj:
	f7 = F
	f8 = e
	f9 = 0
	ga = 2429
	goto X
bm:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto bz
	}
	hb = m.G20
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, cK, hc)
	a = m.M
	if hd == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	cL = Fn783(m, bI)
	a = m.M
	if cL == 0 {
		goto aj
	}
	G = cL
	goto af
bn:
	cO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cO {
		goto ak
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cP
	if cP != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	cQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cQ {
		goto al
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cR
	if cR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
al:
	if cN != 1 {
		goto ac
	}
	cS = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[1])))
	bJ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[29])))
	hf = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, he, bJ, hf)
	a = m.M
	if ak == 0 {
		goto bA
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cT {
		w = ak
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cT + 1
	w = ak
am:
	hj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hk = m.G32
	if hj == hk {
		goto bB
	}
	al = w
	c0 = b + 220
	T = 0
	c1 = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = T
	i = Fn772(m, al, c0, c1)
	a = m.M
	if T == 0 {
		goto C
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c2 {
		goto C
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c3
	if c3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
C:
	c4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c4 {
		goto an
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c5
	if c5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
an:
	if i == 0 {
		goto D
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hl = m.G13
	if c6 == hl {
		goto bD
	}
	hm = m.G11
	if c6 != hm {
		goto bE
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c7 != 2 {
		am = c7
		goto ao
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < c9 {
		da = c8
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c9 + 1
	hn = *(*int32)(unsafe.Add(a, uint32(i)+12))
	da = hn
bF:
	bM = *(*int32)(unsafe.Add(a, uint32(da)+4))
	db = *(*int32)(unsafe.Add(a, uint32(bM)))
	if db <= 1073741823 {
		bP = bM
		di = db
		dj = a9
		goto ap
	}
	an = bM
	ao = a9
aq:
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dk {
		s = an
		l = ao
		goto n
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dl
	if dl == 0 {
		dr = an
		ds = i
		dt = ao
		goto ar
	}
	s = an
	l = ao
n:
	du = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < du {
		goto as
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dv
	if dv != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	hy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hz = m.G11
	if hy != hz {
		goto bG
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dw <= bb {
		goto at
	}
	if bb <= dw>>1 {
		goto at
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dx {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dx + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bb + 1
	hA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hA+bb<<2))) = l
	c = s
	f = l
	goto e
D:
	ad = e
	ae = 2430
	af = 0
	goto c
bA:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto bI
	}
	hg = m.G20
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_GivenExceptionMatches(m, cU, hh)
	a = m.M
	if hi == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	cV = Fn783(m, bJ)
	a = m.M
	if cV == 0 {
		goto D
	}
	w = cV
	goto am
bB:
	bK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cW {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cW + 1
bJ:
	cX = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cX {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cX + 1
bK:
	cY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cY {
		goto au
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cZ
	if cZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	al = bK
	c0 = b + 216
	T = bL
	c1 = 2
	goto bC
E:
	aR = e
	aS = i
	aT = bR
	aU = bS
	aV = 0
	goto u
av:
	dC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dC {
		goto aw
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dD
	if dD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aw:
	hE = Fn1035(m)
	a = m.M
	if hE != 0 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dB
	dE = m.G1
	if H != 0 {
		goto bM
	}
	dF = 29262
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE + dF
	hF = m.G34
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_Format(m, hG, dE+55352, b+144)
	a = m.M
bL:
	dG = 0
	X = e
	Y = dG
	Z = 0
	aa = H
	ab = 2430
	ac = dG
	goto f
ar:
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
	s = dr
	l = dt
	goto n
bO:
	dm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dm {
		goto ax
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dn
	if dn != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ax:
	hv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(hv)+112))
	H = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if H != 0 {
		goto bP
	}
	dB = 0
	goto av
ay:
	bR = 0
	bS = 2430
	goto E
bE:
	o = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if o != 0 {
		goto bO
	}
	goto ay
ap:
	*(*int32)(unsafe.Add(a, uint32(bP))) = di + 1
	an = bP
	ao = dj
	goto aq
bQ:
	ba = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dg {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dg + 1
bR:
	bO = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741824 <= dh {
		an = bO
		ao = ba
		goto aq
	}
	bP = bO
	di = dh
	dj = ba
	goto ap
ao:
	if am < 3 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	ho = m.G1
	hp = m.G34
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, ho+106534, b+112)
	a = m.M
	goto ay
bD:
	dc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dc == 2 {
		goto bQ
	}
	am = dc
	goto ao
bS:
	bN = 0
	dd = 2430
	if am < bN {
		bR = bN
		bS = dd
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = am
	de = m.G1
	if am == 1 {
		goto bT
	}
	df = 29262
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = de + df
	hs = m.G34
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_Format(m, ht, de+55352, b+128)
	a = m.M
	bR = bN
	bS = dd
	goto E
bT:
	df = 107070
	goto bU
bP:
	ap = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if ap == 0 {
		dB = 1
		goto av
	}
	do = 0
	hw = m.T0[bQ].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	hx = Fn1038(m, hw, 2)
	a = m.M
	if !(do <= hx) {
		gi = ap
		gj = H
		gk = e
		gl = do
		gm = 2430
		gn = o
		goto Q
	}
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		s = ap
		l = H
		goto n
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dq
	if dq != 0 {
		s = ap
		l = H
		goto n
	}
	dr = ap
	ds = o
	dt = H
	goto ar
az:
	B = s
	C = 2431
	D = l
	goto a
bG:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	dy = 0
	bc = m.Env.PyObject_VectorcallMethod(m, hD, b+216, int32(-2147483646), dy)
	a = m.M
	if bc == dy {
		goto az
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dz {
		c = s
		f = l
		goto e
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dA
	if dA != 0 {
		c = s
		f = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	c = s
	f = l
	goto e
at:
	hB = m.Env.PyList_Append(m, d, l)
	a = m.M
	if 0 <= hB {
		c = s
		f = l
		goto e
	}
	goto az
bM:
	dF = 107070
	goto bN
h:
	if f == 0 {
		goto F
	}
	eW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eW {
		goto F
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eX
	if eX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	eY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eY {
		goto aA
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eZ
	if eZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	it = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iu = m.G11
	if it != iu {
		goto bV
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e0 <= bg {
		goto aB
	}
	if bg <= e0>>1 {
		goto aB
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e1 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e1 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bg + 1
	iv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(iv+bg<<2))) = h
o:
	iz = m.G26
	if g == iz {
		goto aC
	}
	iA = m.G14
	if g == iA {
		goto aC
	}
	iB = m.G5
	if g != iB {
		goto bX
	}
aC:
	iC = m.G26
	e6 = base.B2i32(g == iC)
bY:
	if e6 == 0 {
		goto V
	}
	b6 = 0
	L = Fn948(m, g, b6, b6)
	a = m.M
	if L == b6 {
		goto W
	}
	e7 = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[1])))
	b7 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[28])))
	iE = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iD, b7, iE)
	a = m.M
	if az == 0 {
		goto bZ
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e8 {
		N = az
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = e8 + 1
	N = az
aD:
	fb = 0
	fc = m.Env.PySequence_Contains(m, N, L)
	a = m.M
	if fb <= fc {
		goto b0
	}
	gi = L
	gj = fb
	gk = g
	gl = h
	gm = 2437
	gn = N
	goto Q
aE:
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
	g = eU
	h = eV
	goto h
b1:
	eR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eR {
		g = ay
		h = K
		goto h
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eS
	if eS != 0 {
		g = ay
		h = K
		goto h
	}
	eT = p
	eU = ay
	eV = K
	goto aE
aF:
	bo = c
	bp = eN
	bq = f
	br = eO
	bs = eP
	bt = eQ
	goto N
Z:
	eh = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[1])))
	bY = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[33])))
	h9 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, h8, bY, h9)
	a = m.M
	if at == 0 {
		goto b2
	}
	ei = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ei {
		x = at
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ei + 1
	x = at
aG:
	id = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ie = m.G32
	if id == ie {
		goto b3
	}
	au = x
	V = 0
	ep = b + 220
	eq = -2147483647
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = V
	j = Fn772(m, au, ep, eq)
	a = m.M
	if V == 0 {
		goto G
	}
	er = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < er {
		goto G
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = es
	if es != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	et = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < et {
		goto aH
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eu
	if eu != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aH:
	if j == 0 {
		goto v
	}
	ev = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ig = m.G13
	if ev == ig {
		goto b5
	}
	ih = m.G11
	if ev != ih {
		goto b6
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if ew != 2 {
		av = ew
		goto aI
	}
	ex = *(*int32)(unsafe.Add(a, uint32(j)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ex)))
	ey = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ey {
		ez = ex
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ey + 1
	ii = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ez = ii
b7:
	b1 = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(b1)))
	if eA <= 1073741823 {
		eH = eA
		b4 = b1
		eI = be
		goto aJ
	}
	aw = b1
	ax = be
aK:
	eJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eJ {
		g = aw
		h = ax
		goto h
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eK
	if eK == 0 {
		eT = j
		eU = aw
		eV = ax
		goto aE
	}
	g = aw
	h = ax
	goto h
bk:
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto b8
	}
	hO = m.G20
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = m.Env.PyErr_GivenExceptionMatches(m, dM, hP)
	a = m.M
	if hQ == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	dN = Fn783(m, bU)
	a = m.M
	if dN == 0 {
		goto R
	}
	J = dN
	goto ab
aa:
	B = c
	C = 2432
	D = f
	goto a
bi:
	dI = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dI < 0 {
		goto aa
	}
	dJ = dI
	goto bj
bl:
	dQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dQ {
		goto aL
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dR
	if dR != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aL:
	dS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dS {
		goto aM
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dT
	if dT != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aM:
	if dP != 1 {
		goto Z
	}
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[14])))
	z = Fn769(m, hS)
	a = m.M
	if z == 0 {
		B = c
		C = 2433
		D = f
		goto a
	}
	hT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[15])))
	hU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if dV == 0 {
		goto b9
	}
	hV = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, z, dU)
	a = m.M
	r = hV
ca:
	if r != 0 {
		goto cb
	}
	dW = 0
	eN = dW
	eO = z
	eP = 2433
	eQ = dW
	goto aF
b9:
	hW = m.Env.PyObject_GetAttr(m, z, dU)
	a = m.M
	r = hW
	goto ca
cb:
	dX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dX {
		goto aN
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dY
	if dY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aN:
	hX = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[31])))
	dZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dZ {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dZ + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = U
	A = m.Env.PyObject_VectorcallMethod(m, hZ, b+216, int32(-2147483646), int32(0))
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d0 {
		goto aO
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d1
	if d1 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aO:
	if A == 0 {
		a0 = c
		a1 = f
		a2 = 2434
		a3 = r
		goto t
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	h0 = m.G33
	if d2 == h0 {
		goto cd
	}
	h1 = m.G5
	if A != h1 {
		d3 = m.G1
		h2 = *(*int32)(unsafe.Add(a, uint32(d2)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = d3 + 29536
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = h2
		h3 = m.G16
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
		h5 = m.Env.PyErr_Format(m, h4, d3+29027, b+96)
		a = m.M
		X = c
		Y = 0
		Z = f
		aa = A
		ab = 2434
		ac = r
		goto f
	}
cd:
	h6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	h7 = m.G32
	if h6 == h7 {
		goto ce
	}
	d8 = b + 220
	bX = 0
	d9 = -2147483647
	ar = r
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = A
	as = Fn772(m, ar, d8, d9)
	a = m.M
	Fn746(m, bX)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ea {
		goto aP
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eb
	if eb != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aP:
	ec = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ec {
		goto aQ
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ed
	if ed != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aQ:
	bd = 2433
	if as == 0 {
		B = c
		C = bd
		D = f
		goto a
	}
	ee = 0
	Fn815(m, as, ee, ee)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ef {
		B = c
		C = bd
		D = f
		goto a
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eg
	if eg != 0 {
		B = c
		C = bd
		D = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	B = c
	C = bd
	D = f
	goto a
ce:
	bV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < d4 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = d4 + 1
cg:
	d5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < d5 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = d5 + 1
ch:
	d6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d6 {
		goto aR
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d7
	if d7 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aR:
	d8 = b + 216
	bX = bW
	d9 = 2
	ar = bV
	goto cf
b2:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto ci
	}
	ia = m.G20
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_GivenExceptionMatches(m, ej, ib)
	a = m.M
	if ic == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	ek = Fn783(m, bY)
	a = m.M
	if ek == 0 {
		goto v
	}
	x = ek
	goto aG
b3:
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	el = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < el {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = el + 1
cj:
	em = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < em {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = em + 1
ck:
	en = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < en {
		goto aS
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eo
	if eo != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	au = bZ
	V = b0
	ep = b + 216
	eq = 2
	goto b4
cl:
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		goto aT
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aT:
	iq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(iq)+112))
	K = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if K != 0 {
		goto cm
	}
	gd = 0
	goto S
aU:
	ch = 0
	ci = 2435
	goto w
b6:
	p = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if p != 0 {
		goto cl
	}
	goto aU
aJ:
	*(*int32)(unsafe.Add(a, uint32(b4))) = eH + 1
	aw = b4
	ax = eI
	goto aK
cn:
	bf = *(*int32)(unsafe.Add(a, uint32(j)+16))
	eF = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eF {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = eF + 1
co:
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	eG = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741824 <= eG {
		aw = b3
		ax = bf
		goto aK
	}
	eH = eG
	b4 = b3
	eI = bf
	goto aJ
aI:
	if av < 3 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	ij = m.G1
	ik = m.G34
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	im = m.Env.PyErr_Format(m, il, ij+106534, b+48)
	a = m.M
	goto aU
b5:
	eB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eB == 2 {
		goto cn
	}
	av = eB
	goto aI
cp:
	b2 = 0
	eC = 2435
	if av < b2 {
		ch = b2
		ci = eC
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	eD = m.G1
	if av == 1 {
		goto cq
	}
	eE = 29262
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eD + eE
	in = m.G34
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = m.Env.PyErr_Format(m, io, eD+55352, b+64)
	a = m.M
	ch = b2
	ci = eC
	goto w
cq:
	eE = 107070
	goto cr
cm:
	ay = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if ay == 0 {
		gd = 1
		goto S
	}
	ir = m.T0[b5].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	is = Fn1038(m, ir, 2)
	a = m.M
	if 0 <= is {
		goto b1
	}
	eN = p
	eO = K
	eP = 2435
	eQ = ay
	goto aF
bV:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	e2 = 0
	bh = m.Env.PyObject_VectorcallMethod(m, iy, b+216, int32(-2147483646), e2)
	a = m.M
	if bh == e2 {
		goto U
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < e3 {
		goto o
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = e4
	if e4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto o
aB:
	iw = m.Env.PyList_Append(m, d, h)
	a = m.M
	if 0 <= iw {
		goto o
	}
	goto U
bX:
	e5 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if e5 < 0 {
		goto W
	}
	e6 = e5
	goto bY
aV:
	f7 = L
	f8 = g
	f9 = h
	ga = 2437
	goto X
bZ:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto cs
	}
	iF = m.G20
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	iH = m.Env.PyErr_GivenExceptionMatches(m, e9, iG)
	a = m.M
	if iH == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cs:
	fa = Fn783(m, b7)
	a = m.M
	if fa == 0 {
		goto aV
	}
	N = fa
	goto aD
b0:
	fd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fd {
		goto aW
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fe
	if fe != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aW:
	ff = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ff {
		goto aX
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fg
	if fg != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aX:
	if fc != 1 {
		goto V
	}
	fh = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[1])))
	b8 = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[29])))
	iJ = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, iI, b8, iJ)
	a = m.M
	if aA == 0 {
		goto ct
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fi {
		y = aA
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fi + 1
	y = aA
aY:
	iN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iO = m.G32
	if iN == iO {
		goto cu
	}
	W = 0
	aB = y
	fp = b + 220
	fq = -2147483647
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = W
	k = Fn772(m, aB, fp, fq)
	a = m.M
	if W == 0 {
		goto H
	}
	fr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fr {
		goto H
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fs
	if fs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
H:
	ft = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ft {
		goto aZ
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fu
	if fu != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aZ:
	if k == 0 {
		goto I
	}
	fv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	iP = m.G13
	if fv == iP {
		goto cw
	}
	iQ = m.G11
	if fv != iQ {
		goto cx
	}
	fw = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fw != 2 {
		aC = fw
		goto a0
	}
	fx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fy {
		fz = fx
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fy + 1
	iR = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fz = iR
cy:
	cb = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(cb)))
	if fA <= 1073741823 {
		fH = fA
		cd = cb
		fI = bi
		goto a1
	}
	aD = cb
	aE = bi
a2:
	fJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fJ {
		t = aD
		n = aE
		goto p
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fK
	if fK == 0 {
		fQ = aD
		fR = aE
		fS = k
		goto a3
	}
	t = aD
	n = aE
p:
	fT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fT {
		goto a4
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fU
	if fU != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
a4:
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fV {
		goto a5
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fW
	if fW != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a5:
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i3 = m.G11
	if i2 != i3 {
		goto cz
	}
	fX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fX <= bk {
		goto a6
	}
	if bk <= fX>>1 {
		goto a6
	}
	fY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fY {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fY + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bk + 1
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(i4+bk<<2))) = n
	u = t
	P = n
	goto d
I:
	cg = 2438
	goto x
ct:
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto cB
	}
	iK = m.G20
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	iM = m.Env.PyErr_GivenExceptionMatches(m, fj, iL)
	a = m.M
	if iM == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cB:
	fk = Fn783(m, b8)
	a = m.M
	if fk == 0 {
		goto I
	}
	y = fk
	goto aY
cu:
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(y)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fl {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fl + 1
cC:
	fm = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fm {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fm + 1
cD:
	fn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fn {
		goto a7
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fo
	if fo != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a7:
	W = ca
	aB = b9
	fp = b + 216
	fq = 2
	goto cv
q:
	a0 = g
	a1 = h
	a2 = bm
	a3 = k
	goto t
a8:
	f3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f3 {
		goto a9
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f4
	if f4 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a9:
	i8 = Fn1035(m)
	a = m.M
	if i8 != 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f2
	f5 = m.G1
	if O != 0 {
		goto cF
	}
	f6 = 29262
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f5 + f6
	i9 = m.G34
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_Format(m, ja, f5+55352, b+32)
	a = m.M
cE:
	X = g
	Y = 0
	Z = h
	aa = O
	ab = 2438
	ac = 0
	goto f
a3:
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
	t = fQ
	n = fR
	goto p
cx:
	q = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if q != 0 {
		goto cH
	}
	bm = 2438
	goto q
a1:
	*(*int32)(unsafe.Add(a, uint32(cd))) = fH + 1
	aD = cd
	aE = fI
	goto a2
cI:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fF {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = fF + 1
cJ:
	cc = *(*int32)(unsafe.Add(a, uint32(k)+20))
	fG = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741824 <= fG {
		aD = cc
		aE = bj
		goto a2
	}
	fH = fG
	cd = cc
	fI = bj
	goto a1
a0:
	if aC < 3 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	iS = m.G1
	iT = m.G34
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, iS+106534, b)
	a = m.M
	bm = 2438
	goto q
cw:
	fB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if fB == 2 {
		goto cI
	}
	aC = fB
	goto a0
cK:
	fC = 2438
	if aC < 0 {
		bm = fC
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aC
	fD = m.G1
	if aC == 1 {
		goto cL
	}
	fE = 29262
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fD + fE
	iW = m.G34
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_Format(m, iX, fD+55352, b+16)
	a = m.M
	bm = fC
	goto q
cL:
	fE = 107070
	goto cM
cH:
	fL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fL {
		goto ba
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fM
	if fM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ba:
	iZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(iZ)+112))
	O = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if O == 0 {
		f2 = 0
		goto a8
	}
	aF = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aF == 0 {
		f2 = 1
		goto a8
	}
	fN = 0
	i0 = m.T0[ce].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	i1 = Fn1038(m, i0, 2)
	a = m.M
	if !(fN <= i1) {
		Q = aF
		aG = q
		aH = O
		aI = g
		aJ = h
		aK = 2438
		aL = fN
		goto g
	}
	fO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fO {
		t = aF
		n = O
		goto p
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fP
	if fP != 0 {
		t = aF
		n = O
		goto p
	}
	fQ = aF
	fR = O
	fS = q
	goto a3
bb:
	ad = t
	ae = 2439
	af = n
	goto c
cz:
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d
	fZ = 0
	bl = m.Env.PyObject_VectorcallMethod(m, i7, b+216, int32(-2147483646), fZ)
	a = m.M
	if bl == fZ {
		goto bb
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f0 {
		u = t
		P = n
		goto d
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = f1
	if f1 != 0 {
		u = t
		P = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	u = t
	P = n
	goto d
a6:
	i5 = m.Env.PyList_Append(m, d, n)
	a = m.M
	if 0 <= i5 {
		u = t
		P = n
		goto d
	}
	goto bb
cF:
	f6 = 107070
	goto cG
bh:
	gb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gb {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gb + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = d
	gc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gc {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gc + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(bn)+20)) = u
	bx = bn
	by = u
	ag = P
	goto r
bf:
	gh = 107070
	goto bg
}
func Fn1295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a1, e0, c, e1, aO, aP, a2, e2, e3, T, au, e4, e5, e6, av, a3 int32
	var b, d, aw, e7, e8, e9, a4, a5, fa, a6, fb, a7, fc, fd, y, fe int32
	var a8, ff, a9, fg, fh, U, ax, aQ, ba, bb, bc, Z, bd, be, bf, bg int32
	var bh, bi, fi, bj, fj, bk, fk, fl, r, fm, bl, fn, bm, fo, fp, B int32
	var bn, bo, bp, bq, fq, fr, fs, ft, C, br, bs, bt, bu, fu, bv, fv int32
	var bw, fw, fx, V, aR, bx, by, bz, bA, bB, fy, ay, fz, bC, fA, fB int32
	var p, bD, fC, fD, aa, aS, bE, bF, bG, fE, fF, fG, fH, fI, fJ, fK int32
	var fL, fM, bH, fN, fO, s, fP, bI, fQ, bJ, fR, fS, D, bK, bL, bM int32
	var bN, fT, fU, fV, fW, f, bO, bP, bQ, bR, bS, fX, bT, fY, fZ, f0 int32
	var f1, ag, aT, bU, bV, f2, bW, f3, f4, f5, f6, f7, bX, f8, bY, f9 int32
	var ah, bZ, ga, b0, b1, b2, gb, az, b3, b4, gc, aA, gd, b5, ge, gf int32
	var o, b6, b7, gg, gh, t, b8, b9, gi, gj, ca, aB, cb, gk, cc, gl int32
	var gm, gn, cd, aC, ce, cf, cg, ch, ci, cj, gp, ck, gq, gr, u, gs int32
	var cl, gt, cm, gu, gv, E, cn, co, cp, cq, cr, gw, gx, gy, gz, g int32
	var cs, ct, cu, cv, cw, gA, cx, gB, gC, gD, gE, ai, aU, cy, cz, gF int32
	var cA, gG, gH, gI, gJ, gK, cB, gL, cC, gM, aj, gN, cD, aD, cE, cF int32
	var cG, cH, gO, gP, F, cI, cJ, cK, aE, cL, gQ, gR, gS, cM, gT, cN int32
	var gU, gV, v, gW, cO, gX, cP, gY, gZ, G, cQ, cR, cS, cT, g0, g1 int32
	var g2, g3, h, cU, cV, cW, cX, cY, g4, cZ, g5, g6, g7, g8, ak, aV int32
	var c0, c1, g9, c2, ha, hb, hc, hd, he, c3, hf, c4, hg, al, c5, hh int32
	var c6, aF, c7, c8, hi, aG, hj, c9, hk, hl, q, da, hm, hn, ab, aW int32
	var db, dc, dd, ho, hp, hq, hr, hs, ht, hu, hv, hw, de, hx, hy, w int32
	var hz, df, hA, dg, hB, hC, H, dh, di, dj, dk, hD, hE, hF, hG, i int32
	var dl, dm, dn, do, dp, hH, dq, hI, hJ, hK, hL, am, aX, dr, ds, hM int32
	var dt, hN, hO, hP, hQ, hR, du, hS, dv, hT, an, hU, dw, dx, dy, hV int32
	var aH, dz, dA, hW, hX, dB, hY, dC, hZ, dD, h0, h1, x, h2, dE, h3 int32
	var dF, h4, h5, I, dG, dH, dI, dJ, h6, h7, h8, h9, J, dK, dL, dM int32
	var dN, ia, dO, ib, dP, ic, id, W, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var ie, ig, K, dY, dZ, d0, aI, d1, ih, ii, d2, ij, aY, ik, ao, d3 int32
	var d4, il, im, in, d5, L, io, d6, ip, d7, iq, ir, N, d8, d9, is int32
	var it, aZ, a0, ea, eb, ec, ed, ac, ap, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, ad, R, en, eo, iu, ep, iv, eq, iw, ix, er, es, et, eu int32
	var ev, aJ, iy, aK, ew, iz, iA, ex, ey, ae, aL, aM, ez, S, eA, eB int32
	var iB, eC, iC, eD, iD, iE, eE, eF, eG, eH, eI, eJ, j, k, l, n int32
	var eK, eL, aq, ar, as, O, P, Q, eM, eN, X, Y, z, A, eO, eP int32
	var e, eQ, af, eR, eS, aN, eT, eU, eV, at int32
	var iF, iG, iH, eW, eX, iI, iJ, eY, eZ int64
	var iK, iL float64
	_, _ = e6, e9
	a1 = 0
	e0 = m.G0
	c = e0 - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a1
	e1 = m.G1
	iF = *(*int64)(unsafe.Add(a, uint32(e1)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = iF
	if l3 == a1 {
		goto C
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto f
	}
	if aO == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto aK
	default:
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 49898
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aw + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw + 107070
	e7 = m.G16
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, aw+106450, c)
	a = m.M
f:
	eV = m.G1
	Fn1193(m, eV+49867, 403, eV+2429)
	a = m.M
	at = 0
j:
	m.G0 = c + 64
	return at
t:
	if d == 0 {
		goto u
	}
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eR {
		goto u
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eS
	if eS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aN == 0 {
		at = af
		goto j
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eT {
		at = af
		goto j
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eU
	if eU != 0 {
		at = af
		goto j
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	at = af
	goto j
a:
	eQ = m.G1
	Fn1193(m, eQ+49867, e, eQ+2429)
	a = m.M
	af = 0
	goto t
b:
	fa = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[35])))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(fb)+72))
	if a7 == 0 {
		goto aM
	}
	fc = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, b, a6)
	a = m.M
	y = fc
aN:
	if y != 0 {
		goto aO
	}
	e = 406
	goto a
aP:
	if T == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto f
v:
	d = m.Env.PyList_New(m, int32(0))
	a = m.M
	if d != 0 {
		goto b
	}
	e = 405
	goto a
C:
	if l2 != 1 {
		goto aL
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a3 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a3 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = av
	b = av
	goto v
D:
	e2 = m.G1
	e3 = Fn1234(m, l3, l1+l2<<2, c+56, c+52, l2, aO, e2+49898)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if e3 < 0 {
		goto aP
	}
	if l2 != 0 {
		b = T
		goto v
	}
	if T != 0 {
		b = T
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = au + 49898
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = au + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = au + 107070
	e4 = m.G16
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, au+106450, c+32)
	a = m.M
	goto f
aK:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < a2 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = a2 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aP
	goto D
d:
	eO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eO {
		e = A
		goto a
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eP
	if eP != 0 {
		e = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	e = A
	goto a
g:
	if X == 0 {
		e = Y
		goto a
	}
	z = X
	A = Y
	goto d
e:
	eM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eM {
		X = P
		Y = Q
		goto g
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eN
	if eN != 0 {
		X = P
		Y = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	X = P
	Y = Q
	goto g
k:
	if aq == 0 {
		X = ar
		Y = as
		goto g
	}
	O = aq
	P = ar
	Q = as
	goto e
c:
	eK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eK {
		aq = j
		ar = l
		as = n
		goto k
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eL
	if eL != 0 {
		aq = j
		ar = l
		as = n
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	aq = j
	ar = l
	as = n
	goto k
aS:
	j = eH
	k = eI
	l = eJ
	n = 407
	goto c
aM:
	fd = m.Env.PyObject_GetAttr(m, b, a6)
	a = m.M
	y = fd
	goto aN
aO:
	fe = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[36])))
	ff = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if a9 == 0 {
		goto aT
	}
	fg = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, b, a8)
	a = m.M
	U = fg
aU:
	ax = 406
	aQ = 0
	if U != 0 {
		goto aV
	}
	j = 0
	k = y
	l = aQ
	n = ax
	goto c
aT:
	fh = m.Env.PyObject_GetAttr(m, b, a8)
	a = m.M
	U = fh
	goto aU
aV:
	ba = m.Env.PyObject_Size(m, U)
	a = m.M
	if ba == -1 {
		j = U
		k = y
		l = aQ
		n = ax
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	Z = m.Env.PyLong_FromSsize_t(m, ba)
	a = m.M
	if Z == 0 {
		j = 0
		k = y
		l = aQ
		n = ax
		goto c
	}
	bd = 0
	be = Fn1263(m, y, Z)
	a = m.M
	if be < bd {
		j = Z
		k = y
		l = bd
		n = ax
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	bh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
G:
	if be == 0 {
		goto H
	}
	fi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[36])))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if bk == 0 {
		goto aW
	}
	fk = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, b, bj)
	a = m.M
	r = fk
aX:
	if r != 0 {
		goto aY
	}
	e = 407
	goto a
I:
	goto aS
w:
	eA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eA {
		goto J
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eB
	if eB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	iB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[35])))
	iC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(iC)+76))
	if eD == 0 {
		goto aZ
	}
	iD = m.T0[eD].(func(*base.Module, int32, int32, int32) int32)(m, b, eC, S)
	a = m.M
	eE = iD
a0:
	if 0 <= eE {
		goto a1
	}
	z = S
	A = 408
	goto d
l:
	ez = 0
	j = ez
	k = aL
	l = ez
	n = aM
	goto c
h:
	if ae != 0 {
		S = ae
		goto w
	}
	aL = p
	aM = 408
	goto l
K:
	ex = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ex {
		goto b
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ey
	if ey != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
x:
	en = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < en {
		goto L
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eo
	if eo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
L:
	iu = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[35])))
	iv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(iv)+76))
	if eq == 0 {
		goto a2
	}
	iw = m.T0[eq].(func(*base.Module, int32, int32, int32) int32)(m, b, ep, R)
	a = m.M
	er = iw
a3:
	es = 0
	if es <= er {
		goto a4
	}
	O = R
	P = es
	Q = 414
	goto e
i:
	if ad != 0 {
		R = ad
		goto x
	}
	aL = q
	aM = 414
	goto l
M:
	el = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < el {
		goto b
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = em
	if em != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto b
H:
	d2 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[37])))
	aY = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[38])))
	ik = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, ij, aY, ik)
	a = m.M
	if ao == 0 {
		goto a5
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < d3 {
		L = ao
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = d3 + 1
	L = ao
N:
	io = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[39])))
	ip = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(ip)+72))
	if d7 == 0 {
		goto a6
	}
	iq = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, L, d6)
	a = m.M
	N = iq
a7:
	if N != 0 {
		goto a8
	}
	z = L
	A = 424
	goto d
aW:
	fl = m.Env.PyObject_GetAttr(m, b, bj)
	a = m.M
	r = fl
	goto aX
aY:
	fm = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[35])))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if bm == 0 {
		goto a9
	}
	fo = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, b, bl)
	a = m.M
	B = fo
ba:
	if B != 0 {
		goto bb
	}
	O = r
	P = 0
	Q = 407
	goto e
a9:
	fp = m.Env.PyObject_GetAttr(m, b, bl)
	a = m.M
	B = fp
	goto ba
bb:
	bn = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+52))
	bp = *(*int32)(unsafe.Add(a, uint32(bn)+56))
	if bp == 0 {
		goto O
	}
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if bq == 0 {
		goto O
	}
	fq = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, r, B)
	a = m.M
	C = fq
P:
	if C != 0 {
		goto bc
	}
	eH = r
	eI = B
	eJ = 0
	goto I
O:
	if bo == 0 {
		goto bd
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if fr != 0 {
		fs = Fn1275(m, r, B)
		a = m.M
		C = fs
		goto P
	}
bd:
	ft = Fn1276(m, r, B)
	a = m.M
	C = ft
	goto P
bc:
	br = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < br {
		goto Q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bs
	if bs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Q:
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bt {
		goto R
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bu
	if bu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	fu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[40])))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(fv)+72))
	if bw == 0 {
		goto be
	}
	fw = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, b, bv)
	a = m.M
	V = fw
bf:
	if V != 0 {
		goto bg
	}
	z = C
	A = 407
	goto d
be:
	fx = m.Env.PyObject_GetAttr(m, b, bv)
	a = m.M
	V = fx
	goto bf
bg:
	aR = 0
	bx = m.Env.PySequence_Contains(m, V, C)
	a = m.M
	if bx < aR {
		eH = aR
		eI = V
		eJ = C
		goto I
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < by {
		goto S
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bz
	if bz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	bA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bA {
		goto T
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bB
	if bB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
T:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if bx != 1 {
		goto bh
	}
	fz = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[35])))
	if ay == 0 {
		goto bi
	}
	fA = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, b, bC)
	a = m.M
	p = fA
bj:
	if p != 0 {
		goto bk
	}
	e = 408
	goto a
m:
	b3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if az == 0 {
		goto bl
	}
	gd = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[41])))
	if aA == 0 {
		goto bm
	}
	ge = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, b, b5)
	a = m.M
	o = ge
bn:
	if o != 0 {
		goto bo
	}
	e = 410
	goto a
bp:
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if bF != 0 {
		goto bq
	}
	b2 = b1
br:
	gb = m.Env.PyLong_FromLong(m, b2+1)
	a = m.M
	ae = gb
	goto h
bh:
	fM = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[36])))
	if ay == 0 {
		goto bs
	}
	fN = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, b, bH)
	a = m.M
	s = fN
bt:
	if s != 0 {
		goto bu
	}
	e = 409
	goto a
bi:
	fB = m.Env.PyObject_GetAttr(m, b, bC)
	a = m.M
	p = fB
	goto bj
bk:
	bD = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fC = m.G27
	fD = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[42])))
	if bD != fC {
		goto bv
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aS&1 == 0 {
		goto bw
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bE {
		S = aa
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bE + 1
	S = aa
	goto w
bv:
	fJ = m.G25
	if bD != fJ {
		goto bx
	}
	iK = *(*float64)(unsafe.Add(a, uint32(p)+8))
	fK = m.Env.PyFloat_FromDouble(m, base.F64_add(iK, float64(1)))
	a = m.M
	ae = fK
	goto h
bw:
	bF = aS & 2
	bG = int32(uint32(aS) >> 3)
	if bG == 1 {
		goto bp
	}
	if bG != 2 {
		goto by
	}
	iG = int64(*(*uint32)(unsafe.Add(a, uint32(p)+16)))
	iH = int64(*(*uint32)(unsafe.Add(a, uint32(p)+12)))
	eW = iG<<30 | iH
	if bF != 0 {
		goto bz
	}
	eX = eW
bA:
	fE = m.Env.PyLong_FromLongLong(m, eX+1)
	a = m.M
	ae = fE
	goto h
by:
	fF = m.G27
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+48))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, p, aa)
	a = m.M
	ae = fI
	goto h
bz:
	eX = 0 - eW
	goto bA
bx:
	fL = m.Env.PyNumber_InPlaceAdd(m, p, aa)
	a = m.M
	ae = fL
	goto h
bs:
	fO = m.Env.PyObject_GetAttr(m, b, bH)
	a = m.M
	s = fO
	goto bt
bu:
	fP = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[35])))
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if bJ == 0 {
		goto bB
	}
	fR = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, b, bI)
	a = m.M
	D = fR
bC:
	if D != 0 {
		goto bD
	}
	z = s
	A = 409
	goto d
bB:
	fS = m.Env.PyObject_GetAttr(m, b, bI)
	a = m.M
	D = fS
	goto bC
bD:
	bK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+52))
	bM = *(*int32)(unsafe.Add(a, uint32(bK)+56))
	if bM == 0 {
		goto V
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if bN == 0 {
		goto V
	}
	fT = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, s, D)
	a = m.M
	f = fT
W:
	if f != 0 {
		goto bE
	}
	j = aR
	k = D
	l = s
	n = 409
	goto c
V:
	if bL == 0 {
		goto bF
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	if fU != 0 {
		fV = Fn1275(m, s, D)
		a = m.M
		f = fV
		goto W
	}
bF:
	fW = Fn1276(m, s, D)
	a = m.M
	f = fW
	goto W
bE:
	bO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bO {
		goto X
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bP
	if bP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
X:
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bQ {
		goto Y
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bR
	if bR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Y:
	bS = 1
	fX = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[43])))
	if f == bT {
		az = bS
		goto m
	}
	fY = m.G5
	if f == fY {
		goto Z
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f0 = m.G33
	if fZ != f0 {
		goto bG
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if f1 != 1 {
		goto Z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aT = ag & 32
	bU = int32(uint32(ag)>>2) & 7
	if bU == 1 {
		goto bH
	}
	if bU != 2 {
		goto bI
	}
	if aT == 0 {
		goto bJ
	}
	if ag&64 != 0 {
		goto bK
	}
	bV = 28
bL:
	f2 = int32(*(*uint16)(unsafe.Add(a, uint32(f+bV))))
	ah = f2
n:
	if ah == 40 {
		az = bS
		goto m
	}
Z:
	az = 0
	goto m
bG:
	bZ = 0
	ga = m.Env.PyObject_RichCompare(m, f, bT, int32(2))
	a = m.M
	b0 = Fn1252(m, ga)
	a = m.M
	if bZ <= b0 {
		az = b0
		goto m
	}
	aq = f
	ar = bZ
	as = 409
	goto k
bI:
	if aT == 0 {
		goto bM
	}
	if ag&64 != 0 {
		goto bN
	}
	bX = 28
bO:
	bY = f + bX
bP:
	f9 = *(*int32)(unsafe.Add(a, uint32(bY)))
	ah = f9
	goto n
bJ:
	f6 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(f6))))
	ah = f7
	goto n
bH:
	if aT == 0 {
		goto bQ
	}
	if ag&64 != 0 {
		goto bR
	}
	bW = 28
bS:
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(f+bW))))
	ah = f3
	goto n
bK:
	bV = 20
	goto bL
bQ:
	f4 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f4))))
	ah = f5
	goto n
bR:
	bW = 20
	goto bS
bM:
	f8 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bY = f8
	goto bP
bN:
	bX = 20
	goto bO
bq:
	b2 = 0 - b1
	goto br
bl:
	gp = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[36])))
	if aA == 0 {
		goto bT
	}
	gq = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, b, ck)
	a = m.M
	u = gq
bU:
	if u != 0 {
		goto bV
	}
	e = 411
	goto a
bm:
	gf = m.Env.PyObject_GetAttr(m, b, b5)
	a = m.M
	o = gf
	goto bn
bo:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b6 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = b6 + 1
bW:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = b7
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	t = m.Env.PyObject_VectorcallMethod(m, gh, c+56, int32(-2147483647), b7)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < b8 {
		goto aa
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = b9
	if b9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aa:
	if t == 0 {
		O = o
		P = 0
		Q = 410
		goto e
	}
	gi = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gj = m.G11
	if gi != gj {
		goto bX
	}
	ca = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ca <= aB {
		goto ab
	}
	if aB <= ca>>1 {
		goto ab
	}
	cb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cb {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cb + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aB + 1
	gk = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(gk+aB<<2))) = t
o:
	cg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cg {
		goto ac
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ch
	if ch != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ac:
	ci = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ci {
		goto b
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cj
	if cj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
bX:
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o
	cd = 0
	aC = m.Env.PyObject_VectorcallMethod(m, gn, c+56, int32(-2147483646), cd)
	a = m.M
	if aC != 0 {
		goto bZ
	}
	j = o
	k = t
	l = cd
	n = 410
	goto c
ab:
	cc = 0
	gl = m.Env.PyList_Append(m, o, t)
	a = m.M
	if cc <= gl {
		goto o
	}
	j = o
	k = t
	l = cc
	n = 410
	goto c
bZ:
	ce = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto o
bT:
	gr = m.Env.PyObject_GetAttr(m, b, ck)
	a = m.M
	u = gr
	goto bU
bV:
	gs = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[35])))
	gt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	if cm == 0 {
		goto b0
	}
	gu = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, b, cl)
	a = m.M
	E = gu
b1:
	cn = 411
	if E == 0 {
		aL = u
		aM = cn
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+52))
	cq = *(*int32)(unsafe.Add(a, uint32(co)+56))
	if cq == 0 {
		goto ad
	}
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if cr == 0 {
		goto ad
	}
	gw = m.T0[cr].(func(*base.Module, int32, int32) int32)(m, u, E)
	a = m.M
	g = gw
ae:
	if g != 0 {
		goto b2
	}
	j = E
	k = u
	l = 0
	n = cn
	goto c
b0:
	gv = m.Env.PyObject_GetAttr(m, b, cl)
	a = m.M
	E = gv
	goto b1
ad:
	if cp == 0 {
		goto b3
	}
	gx = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	if gx != 0 {
		gy = Fn1275(m, u, E)
		a = m.M
		g = gy
		goto ae
	}
b3:
	gz = Fn1276(m, u, E)
	a = m.M
	g = gz
	goto ae
b2:
	cs = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cs {
		goto af
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ct
	if ct != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	cu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cu {
		goto ag
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cv
	if cv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ag:
	cw = 1
	gA = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[46])))
	if g == cx {
		aD = cw
		goto y
	}
	gB = m.G5
	if g == gB {
		goto ah
	}
	gC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gD = m.G33
	if gC != gD {
		goto b4
	}
	gE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if gE != 1 {
		goto ah
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aU = ai & 32
	cy = int32(uint32(ai)>>2) & 7
	if cy == 1 {
		goto b5
	}
	if cy != 2 {
		goto b6
	}
	if aU == 0 {
		goto b7
	}
	if ai&64 != 0 {
		goto b8
	}
	cz = 28
b9:
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(g+cz))))
	aj = gF
p:
	if aj == 91 {
		aD = cw
		goto y
	}
ah:
	aD = 0
y:
	cE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cE {
		goto ai
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	if cF != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ai:
	if aD == 0 {
		goto ca
	}
	cG = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cG {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cG + 1
cb:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cH
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	F = m.Env.PyObject_VectorcallMethod(m, gP, c+56, int32(-2147483647), cH)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cI {
		goto aj
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cJ
	if cJ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aj:
	if F != 0 {
		goto cc
	}
	e = 412
	goto a
b4:
	gN = m.Env.PyObject_RichCompare(m, g, cx, int32(2))
	a = m.M
	cD = Fn1252(m, gN)
	a = m.M
	if 0 <= cD {
		aD = cD
		goto y
	}
	X = g
	Y = 411
	goto g
b6:
	if aU == 0 {
		goto cd
	}
	if ai&64 != 0 {
		goto ce
	}
	cB = 28
cf:
	cC = g + cB
cg:
	gM = *(*int32)(unsafe.Add(a, uint32(cC)))
	aj = gM
	goto p
b7:
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(gJ))))
	aj = gK
	goto p
b5:
	if aU == 0 {
		goto ch
	}
	if ai&64 != 0 {
		goto ci
	}
	cA = 28
cj:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(g+cA))))
	aj = gG
	goto p
b8:
	cz = 20
	goto b9
ch:
	gH = *(*int32)(unsafe.Add(a, uint32(g)+28))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH))))
	aj = gI
	goto p
ci:
	cA = 20
	goto cj
cd:
	gL = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cC = gL
	goto cg
ce:
	cB = 20
	goto cf
ca:
	gS = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[36])))
	gT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if cN == 0 {
		goto ck
	}
	gU = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, b, cM)
	a = m.M
	v = gU
cl:
	if v != 0 {
		goto cm
	}
	e = 413
	goto a
cc:
	cK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cK <= aE {
		goto ak
	}
	if aE <= cK>>1 {
		goto ak
	}
	cL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cL {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cL + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aE + 1
	gQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(gQ+aE<<2))) = F
	goto K
ak:
	gR = m.Env.PyList_Append(m, d, F)
	a = m.M
	if gR != -1 {
		goto K
	}
	z = F
	A = 412
	goto d
ck:
	gV = m.Env.PyObject_GetAttr(m, b, cM)
	a = m.M
	v = gV
	goto cl
cm:
	gW = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[35])))
	gX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if cP == 0 {
		goto co
	}
	gY = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, b, cO)
	a = m.M
	G = gY
cp:
	if G != 0 {
		goto cq
	}
	z = v
	A = 413
	goto d
co:
	gZ = m.Env.PyObject_GetAttr(m, b, cO)
	a = m.M
	G = gZ
	goto cp
cq:
	cQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+52))
	cS = *(*int32)(unsafe.Add(a, uint32(cQ)+56))
	if cS == 0 {
		goto al
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	if cT == 0 {
		goto al
	}
	g0 = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, v, G)
	a = m.M
	h = g0
am:
	if h != 0 {
		goto cr
	}
	O = G
	P = v
	Q = 413
	goto e
al:
	if cR == 0 {
		goto cs
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	if g1 != 0 {
		g2 = Fn1275(m, v, G)
		a = m.M
		h = g2
		goto am
	}
cs:
	g3 = Fn1276(m, v, G)
	a = m.M
	h = g3
	goto am
cr:
	cU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cU {
		goto an
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cV
	if cV != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	cW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cW {
		goto ao
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cX
	if cX != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ao:
	cY = 1
	g4 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[48])))
	if h == cZ {
		aF = cY
		goto z
	}
	g5 = m.G5
	if h == g5 {
		goto ap
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g7 = m.G33
	if g6 != g7 {
		goto ct
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if g8 != 1 {
		goto ap
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aV = ak & 32
	c0 = int32(uint32(ak)>>2) & 7
	if c0 == 1 {
		goto cu
	}
	if c0 != 2 {
		goto cv
	}
	if aV == 0 {
		goto cw
	}
	if ak&64 != 0 {
		goto cx
	}
	c1 = 28
cy:
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(h+c1))))
	al = g9
q:
	if al == 46 {
		aF = cY
		goto z
	}
ap:
	aF = 0
z:
	c7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c7 {
		goto aq
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c8
	if c8 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aq:
	hi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if aF == 0 {
		goto cz
	}
	hj = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[35])))
	if aG == 0 {
		goto cA
	}
	hk = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, b, c9)
	a = m.M
	q = hk
cB:
	if q != 0 {
		goto cC
	}
	e = 414
	goto a
ct:
	c5 = 0
	hh = m.Env.PyObject_RichCompare(m, h, cZ, int32(2))
	a = m.M
	c6 = Fn1252(m, hh)
	a = m.M
	if c5 <= c6 {
		aF = c6
		goto z
	}
	j = c5
	k = h
	l = 0
	n = 413
	goto c
cv:
	if aV == 0 {
		goto cD
	}
	if ak&64 != 0 {
		goto cE
	}
	c3 = 28
cF:
	c4 = h + c3
cG:
	hg = *(*int32)(unsafe.Add(a, uint32(c4)))
	al = hg
	goto q
cw:
	hd = *(*int32)(unsafe.Add(a, uint32(h)+28))
	he = int32(*(*uint16)(unsafe.Add(a, uint32(hd))))
	al = he
	goto q
cu:
	if aV == 0 {
		goto cH
	}
	if ak&64 != 0 {
		goto cI
	}
	c2 = 28
cJ:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(h+c2))))
	al = ha
	goto q
cx:
	c1 = 20
	goto cy
cH:
	hb = *(*int32)(unsafe.Add(a, uint32(h)+28))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(hb))))
	al = hc
	goto q
cI:
	c2 = 20
	goto cJ
cD:
	hf = *(*int32)(unsafe.Add(a, uint32(h)+28))
	c4 = hf
	goto cG
cE:
	c3 = 20
	goto cF
r:
	dz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dz {
		goto ar
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dA
	if dA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ar:
	if aH == 0 {
		goto cK
	}
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[38])))
	dB = Fn1190(m, hX)
	a = m.M
	if dB != 0 {
		af = dB
		goto t
	}
	e = 419
	goto a
cL:
	dx = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if dc != 0 {
		goto cM
	}
	dy = dx
cN:
	hV = m.Env.PyLong_FromLong(m, dy+1)
	a = m.M
	ad = hV
	goto i
cz:
	hw = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[36])))
	if aG == 0 {
		goto cO
	}
	hx = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, b, de)
	a = m.M
	w = hx
cP:
	if w != 0 {
		goto cQ
	}
	e = 416
	goto a
cA:
	hl = m.Env.PyObject_GetAttr(m, b, c9)
	a = m.M
	q = hl
	goto cB
cC:
	da = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hm = m.G27
	hn = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[42])))
	if da != hm {
		goto cR
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if aW&1 == 0 {
		goto cS
	}
	db = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < db {
		R = ab
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = db + 1
	R = ab
	goto x
cR:
	ht = m.G25
	if da != ht {
		goto cT
	}
	iL = *(*float64)(unsafe.Add(a, uint32(q)+8))
	hu = m.Env.PyFloat_FromDouble(m, base.F64_add(iL, float64(1)))
	a = m.M
	ad = hu
	goto i
cS:
	dc = aW & 2
	dd = int32(uint32(aW) >> 3)
	if dd == 1 {
		goto cL
	}
	if dd != 2 {
		goto cU
	}
	iI = int64(*(*uint32)(unsafe.Add(a, uint32(q)+16)))
	iJ = int64(*(*uint32)(unsafe.Add(a, uint32(q)+12)))
	eY = iI<<30 | iJ
	if dc != 0 {
		goto cV
	}
	eZ = eY
cW:
	ho = m.Env.PyLong_FromLongLong(m, eZ+1)
	a = m.M
	ad = ho
	goto i
cU:
	hp = m.G27
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+48))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.T0[hr].(func(*base.Module, int32, int32) int32)(m, q, ab)
	a = m.M
	ad = hs
	goto i
cV:
	eZ = 0 - eY
	goto cW
cT:
	hv = m.Env.PyNumber_InPlaceAdd(m, q, ab)
	a = m.M
	ad = hv
	goto i
cO:
	hy = m.Env.PyObject_GetAttr(m, b, de)
	a = m.M
	w = hy
	goto cP
cQ:
	hz = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[35])))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if dg == 0 {
		goto cX
	}
	hB = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, b, df)
	a = m.M
	H = hB
cY:
	if H != 0 {
		goto cZ
	}
	O = w
	P = 0
	Q = 416
	goto e
cX:
	hC = m.Env.PyObject_GetAttr(m, b, df)
	a = m.M
	H = hC
	goto cY
cZ:
	dh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+52))
	dj = *(*int32)(unsafe.Add(a, uint32(dh)+56))
	if dj == 0 {
		goto as
	}
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	if dk == 0 {
		goto as
	}
	hD = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, w, H)
	a = m.M
	i = hD
at:
	if i != 0 {
		goto c0
	}
	j = w
	k = H
	l = 0
	n = 416
	goto c
as:
	if di == 0 {
		goto c1
	}
	hE = *(*int32)(unsafe.Add(a, uint32(di)+12))
	if hE != 0 {
		hF = Fn1275(m, w, H)
		a = m.M
		i = hF
		goto at
	}
c1:
	hG = Fn1276(m, w, H)
	a = m.M
	i = hG
	goto at
c0:
	dl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dl {
		goto au
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dm
	if dm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	dn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dn {
		goto av
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = do
	if do != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
av:
	dp = 1
	hH = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[49])))
	if i == dq {
		aH = dp
		goto r
	}
	hI = m.G5
	if i == hI {
		goto aw
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hK = m.G33
	if hJ != hK {
		goto c2
	}
	hL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hL != 1 {
		goto aw
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aX = am & 32
	dr = int32(uint32(am)>>2) & 7
	if dr == 1 {
		goto c3
	}
	if dr != 2 {
		goto c4
	}
	if aX == 0 {
		goto c5
	}
	if am&64 != 0 {
		goto c6
	}
	ds = 28
c7:
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(i+ds))))
	an = hM
s:
	if an == 64 {
		aH = dp
		goto r
	}
aw:
	aH = 0
	goto r
c2:
	hU = m.Env.PyObject_RichCompare(m, i, dq, int32(2))
	a = m.M
	dw = Fn1252(m, hU)
	a = m.M
	if 0 <= dw {
		aH = dw
		goto r
	}
	X = i
	Y = 416
	goto g
c4:
	if aX == 0 {
		goto c8
	}
	if am&64 != 0 {
		goto c9
	}
	du = 28
da:
	dv = i + du
db:
	hT = *(*int32)(unsafe.Add(a, uint32(dv)))
	an = hT
	goto s
c5:
	hQ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(hQ))))
	an = hR
	goto s
c3:
	if aX == 0 {
		goto dc
	}
	if am&64 != 0 {
		goto dd
	}
	dt = 28
de:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(i+dt))))
	an = hN
	goto s
c6:
	ds = 20
	goto c7
dc:
	hO = *(*int32)(unsafe.Add(a, uint32(i)+28))
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(hO))))
	an = hP
	goto s
dd:
	dt = 20
	goto de
c8:
	hS = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dv = hS
	goto db
c9:
	du = 20
	goto da
cM:
	dy = 0 - dx
	goto cN
cK:
	hY = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[36])))
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(hZ)+72))
	if dD == 0 {
		goto df
	}
	h0 = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, b, dC)
	a = m.M
	x = h0
dg:
	if x != 0 {
		goto dh
	}
	e = 420
	goto a
df:
	h1 = m.Env.PyObject_GetAttr(m, b, dC)
	a = m.M
	x = h1
	goto dg
dh:
	h2 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[35])))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(h3)+72))
	if dF == 0 {
		goto di
	}
	h4 = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, b, dE)
	a = m.M
	I = h4
dj:
	if I != 0 {
		goto dk
	}
	z = x
	A = 420
	goto d
di:
	h5 = m.Env.PyObject_GetAttr(m, b, dE)
	a = m.M
	I = h5
	goto dj
dk:
	dG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+52))
	dI = *(*int32)(unsafe.Add(a, uint32(dG)+56))
	if dI == 0 {
		goto ax
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	if dJ == 0 {
		goto ax
	}
	h6 = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, x, I)
	a = m.M
	J = h6
ay:
	if J != 0 {
		goto dl
	}
	j = 0
	k = I
	l = x
	n = 420
	goto c
ax:
	if dH == 0 {
		goto dm
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	if h7 != 0 {
		h8 = Fn1275(m, x, I)
		a = m.M
		J = h8
		goto ay
	}
dm:
	h9 = Fn1276(m, x, I)
	a = m.M
	J = h9
	goto ay
dl:
	dK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dK {
		goto az
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dL
	if dL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
az:
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dM {
		goto aA
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dN
	if dN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aA:
	ia = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[50])))
	ib = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(ib)+72))
	if dP == 0 {
		goto dn
	}
	ic = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, b, dO)
	a = m.M
	W = ic
do:
	if W != 0 {
		goto dp
	}
	O = J
	P = 0
	Q = 420
	goto e
dn:
	id = m.Env.PyObject_GetAttr(m, b, dO)
	a = m.M
	W = id
	goto do
dp:
	dQ = 0
	dR = m.Env.PySequence_Contains(m, W, J)
	a = m.M
	if !(dQ <= dR) {
		j = J
		k = W
		l = dQ
		n = 420
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dS {
		goto aB
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dT
	if dT != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aB:
	dU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dU {
		goto aC
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dV
	if dV != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aC:
	if dR == 1 {
		goto H
	}
	dW = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dW {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = dW + 1
dq:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dX
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = b
	K = m.Env.PyObject_VectorcallMethod(m, ig, c+56, int32(-2147483647), dX)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dY {
		goto aD
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dZ
	if dZ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aD:
	if K == 0 {
		e = 423
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d0 <= aI {
		goto aE
	}
	if aI <= d0>>1 {
		goto aE
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d1 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = d1 + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aI + 1
	ih = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ih+aI<<2))) = K
	goto M
aE:
	ii = m.Env.PyList_Append(m, d, K)
	a = m.M
	if ii != -1 {
		goto M
	}
	aL = K
	aM = 423
	goto l
A:
	e = 424
	goto a
a5:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto ds
	}
	il = m.G20
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_GivenExceptionMatches(m, d4, im)
	a = m.M
	if in == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ds:
	d5 = Fn1199(m, aY)
	a = m.M
	if d5 == 0 {
		goto A
	}
	L = d5
	goto N
a6:
	ir = m.Env.PyObject_GetAttr(m, L, d6)
	a = m.M
	N = ir
	goto a7
a8:
	d8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d8 {
		goto aF
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d9
	if d9 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aF:
	is = *(*int32)(unsafe.Add(a, uint32(N)+4))
	it = m.G32
	if is == it {
		goto dt
	}
	ac = 0
	ap = N
	ee = -2147483647
	ef = c + 60
du:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ac
	eg = Fn1200(m, ap, ef, ee)
	a = m.M
	if ac == 0 {
		goto B
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eh {
		goto B
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ei
	if ei != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
B:
	ej = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ej {
		goto aG
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ek
	if ek != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aG:
	if eg != 0 {
		af = eg
		goto t
	}
	goto A
dt:
	aZ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ea {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ea + 1
dv:
	eb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eb {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eb + 1
dw:
	ec = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ec {
		goto aH
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ed
	if ed != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aH:
	ac = a0
	ap = aZ
	ee = 2
	ef = c + 56
	goto du
a2:
	ix = m.Env.PyObject_SetAttr(m, b, ep, R)
	a = m.M
	er = ix
	goto a3
a4:
	et = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < et {
		goto aI
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eu
	if eu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aI:
	ev = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iy = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[48])))
	if ev <= aJ {
		goto aJ
	}
	if aJ <= ev>>1 {
		goto aJ
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ew {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ew + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aJ + 1
	iz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(iz+aJ<<2))) = aK
	goto b
aJ:
	iA = m.Env.PyList_Append(m, d, aK)
	a = m.M
	if iA != -1 {
		goto b
	}
	e = 415
	goto a
aZ:
	iE = m.Env.PyObject_SetAttr(m, b, eC, S)
	a = m.M
	eE = iE
	goto a0
a1:
	eF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eF {
		goto b
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eG
	if eG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto b
}
func Fn2825(m *base.Module, l0 int32) int32 {
	a := m.M
	var e9, c, fa, bz, fb, fc, fd, bA, bB, aF, aW, bC, bD, bE, bF, bG int32
	var bH, aX, fe, ff, fg, fh, aY, bI, aZ, bJ, fi, bK, a0, fj, bL, fk int32
	var bM, bN, bO, bP, bQ, bR, bS, a1, u, an, bT, bU, a2, fl, fm, Z int32
	var aG, N, fn, fo, bV, bW, fp, bX, bY, a3, ao, fq, fr, a4, aH, a5 int32
	var a6, aI, aJ, a7, a8, aK, a9, fs, ft, bZ, b0, aL, fu, aM, b1, b2 int32
	var fv, b3, b4, ba, aN, b5, fw, b6, b7, bb, bc, b8, b9, ca, cb, cc int32
	var bd, cd, ce, fx, fy, fz, cf, fA, cg, fB, ch, ap, ci, cj, ck, cl int32
	var fC, fD, cm, fE, fF, fG, fH, be, fI, fJ, fK, fL, bf, fM, fN, cn int32
	var fO, fP, y, bg, fQ, fR, fS, H, fT, aa, fU, fV, fW, fX, fY, fZ int32
	var ab, bh, co, f0, f1, f2, cp, cq, cr, f3, w, cs, ct, aO, cu, ac int32
	var cv, f4, f5, f6, cw, cx, ad, cy, f7, f8, f9, cz, cA, cB, cC, bi int32
	var ga, gb, gc, x, cD, cE, aP, cF, ae, cG, gd, ge, gf, cH, cI, af int32
	var cJ, gg, gh, gi, cK, cL, cM, cN, cO, gj, gk, O, cP, gl, cQ, ag int32
	var cR, gm, gn, gp, cS, cT, cU, cV, cW, bj, gq, cX, gr, j, aQ, aq int32
	var gs, gt, gu, gv, v, gw, bk, gx, gy, cY, gz, gA, cZ, gB, gC, gD int32
	var gE, gF, c0, gG, gH, c1, c2, c3, c4, c5, ar, gI, gJ, gK, gL, z int32
	var gM, gN, bl, c6, gO, gP, gQ, c7, gR, gS, c8, c9, da, db, dc, as int32
	var gT, gU, gV, gW, A, gX, gY, bm, dd, gZ, g0, g1, de, g2, g3, df int32
	var dg, dh, di, dj, g4, g5, dk, g6, P, g7, dl, dm, g8, g9, ha, dn int32
	var do, dp, dq, hb, hc, ah, bn, dr, o, ds, dt, du, p, dv, dw, s int32
	var aR, dx, dy, hd, l, he, hf, dz, dA, at, hg, hh, hi, hj, B, hk int32
	var hl, bo, dB, hm, hn, ho, dC, hp, hq, dD, dE, dF, au, hr, hs, ht int32
	var hu, C, hv, hw, bp, dG, hx, hy, hz, dH, hA, hB, dI, dJ, dK, hC int32
	var hD, Q, hE, dL, hF, hG, hH, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var bq, hI, dV, hJ, k, av, hK, hL, hM, hN, I, hO, hP, hQ, hR, dW int32
	var hS, hT, dX, dY, dZ, d0, aw, hU, hV, hW, hX, D, hY, hZ, br, d1 int32
	var h0, h1, h2, d2, h3, h4, d3, d4, d5, d6, ax, h5, h6, h7, h8, E int32
	var h9, ia, bs, d7, ib, ic, id, d8, ie, ig, d9, ea, eb, ec, ed, ih int32
	var ii, ij, R, ik, ee, ef, il, im, in, eg, eh, ei, ej, io, ip, ai int32
	var q, ek, el, em, aS, r, en, eo, ep, t, eq, er, iq, n, ir, is int32
	var es, et, ay, it, iu, iv, iw, F, ix, iy, bt, eu, iz, iA, iB, ev int32
	var iC, iD, ew, ex, ey, az, iE, iF, iG, iH, G, iI, iJ, bu, ez, iK int32
	var iL, iM, eA, iN, iO, eB, eC, eD, iP, iQ, S, iR, eE, iS, iT, iU int32
	var eF, eG, eH, eI, eJ, eK, eL, eM, aj, eN, iV, iW, iX, eO, eP, T int32
	var U, ak, al, am, eQ, b, d, e, f, g, eR, eS, V, W, X, Y int32
	var eT, eU, aA, aB, aC, J, K, L, eV, eW, aD, aE, aT, aU, eX, eY int32
	var eZ, iY, iZ, i0, bv, bw, e0, e1, e2, e3, h, i, i1, e4, i2, i3 int32
	var bx, e5, aV, i4, e6, e7, i5, i6, i7, i8, i9, ja, e8, by int32
	var jb int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fi, gw, gM, gX, g7, hk, hv, hE, hO, hY, h9, ik, ix, iI, iR
	e9 = m.G0
	c = e9 - 256
	m.G0 = c
	fa = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[52])))
	if bz == 0 {
		goto ad
	}
	if bz != l0 {
		goto ae
	}
	by = 0
k:
	m.G0 = c + 256
	return by
ad:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bA {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bA + 1
af:
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[52]))) = l0
	aF = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[53]))) = aF
	aW = 0
	if aF != 0 {
		goto ag
	}
	h = aW
	i = 1
a:
	i1 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[52])))
	if e4 == 0 {
		goto ah
	}
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[53])))
	if h^1|base.B2i32(i3 == 0) != 0 {
		aV = e4
		goto ai
	}
	bx = m.G1
	Fn2841(m, bx+41368, i, bx+2281)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[52])))
	if e5 == 0 {
		goto c
	}
	aV = e5
ai:
	i4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[52]))) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e6 {
		goto c
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e7
	if e7 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
c:
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[52])))
	if ja != 0 {
		goto aj
	}
	e8 = -1
ak:
	by = e8
	goto k
ae:
	fb = m.G1
	fc = m.G6
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	m.Env.PyErr_SetString(m, fd, fb+103170)
	a = m.M
	by = -1
	goto k
ag:
	bC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bC {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bC + 1
al:
	bD = m.G1
	bE = m.Env.PyImport_AddModuleRef(m, bD+21121)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[54]))) = bE
	if bE == 0 {
		h = aW
		i = 1
		goto a
	}
	bF = m.G1
	bG = m.Env.PyImport_AddModuleRef(m, bF+68504)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[55]))) = bG
	if bG == 0 {
		h = aW
		i = 1
		goto a
	}
	bH = 0
	aX = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[52])))
	ff = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[54])))
	fg = m.Env.PyObject_SetAttrString(m, fe, aX+88218, ff)
	a = m.M
	if !(bH <= fg) {
		h = bH
		i = 1
		goto a
	}
	fh = m.G7
	aY = *(*int32)(unsafe.Add(a, uint32(fh)))
	if aY&-65536 == 51314688 {
		goto am
	}
	bI = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(aY) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(aY)>>(uint(bI)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aZ + 41373
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aZ + 57751
	bJ = c + 48
	fi = m.Env.PyOS_snprintf(m, bJ, int32(200), aZ+79204, c+bI)
	a = m.M
	bK = 1
	a0 = 0
	fj = m.Env.PyErr_WarnEx(m, a0, bJ, bK)
	a = m.M
	if fj < a0 {
		h = a0
		i = bK
		goto a
	}
am:
	bL = 0
	fk = m.G1
	bM = m.Env.PyTuple_New(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[56]))) = bM
	if bM == 0 {
		h = bL
		i = 1
		goto a
	}
	bN = 0
	bO = m.G1
	bP = m.Env.PyBytes_FromStringAndSize(m, bO+107070, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[57]))) = bP
	if bP == 0 {
		h = bN
		i = 1
		goto a
	}
	bQ = 0
	bR = m.G1
	bS = m.Env.PyUnicode_FromStringAndSize(m, bR+107070, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[58]))) = bS
	if bS == 0 {
		h = bQ
		i = 1
		goto a
	}
	a1 = 0
	u = m.Env.PyBytes_FromStringAndSize(m, a1, int32(1075))
	a = m.M
	if u == a1 {
		h = a1
		i = 1
		goto a
	}
	an = u + 16
	bT = 0
	bU = bT
	a2 = bT
an:
	fl = m.G1
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl+254560+a2))))
	Z = bU
	aG = fm | 65280
	N = a2 + 1
ao:
	if aG&1 == 0 {
		goto ap
	}
	fn = m.G1
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn+254560+N))))
	*(*uint8)(unsafe.Add(a, uint32(an+Z))) = uint8(fo)
	bV = 1
	aI = Z + bV
	aJ = N + bV
aq:
	if 1075 <= uint32(aI) {
		goto ar
	}
	if aG&512 == 0 {
		bU = aI
		a2 = aJ
		goto an
	}
	Z = aI
	aG = int32(uint32(aG) >> 1)
	N = aJ
	goto ao
ar:
	if aJ != 783 {
		goto as
	}
	a7 = 0
	a8 = a7
	aK = a7
	a9 = a7
at:
	fs = m.G1
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(fs+254208+aK))))
	bZ = ft & 31
	b0 = 0
	aL = m.Env.PyUnicode_DecodeUTF8(m, an+a8, bZ, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aL
	if aL == b0 {
		aM = aL
		goto l
	}
	if uint32(a9) < 7 {
		aM = aL
		goto l
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aM = fu
l:
	if aM != 0 {
		goto au
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	h = 0
	i = 1
	goto a
ap:
	bW = N + 2
	fp = m.G1
	bX = fp + 254560 + N
	bY = int32(*(*int8)(unsafe.Add(a, uint32(bX))))
	a3 = bY & 255
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(bX+1))))
	if bY <= -1 {
		goto av
	}
	a4 = bW
	aH = ao
	a5 = a3
n:
	a6 = aH + 3
	if a6 == 0 {
		goto aw
	}
	base.MemoryCopy(m, an+Z, an+(Z-(a5+aH))+-3, a6)
aw:
	aI = a6 + Z
	aJ = a4
	goto aq
av:
	if !(base.I32_extend8_s(ao) < 0) {
		a4 = bW
		aH = ao & 31
		a5 = ao<<2&384 + a3
		goto n
	}
	fq = m.G1
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(fq+254560+N+2))))
	a4 = N + 3
	aH = fr
	a5 = ao<<7&16256 + a3
	goto n
o:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	h = e2
	i = e3
	goto a
as:
	iY = m.G1
	iZ = m.G6
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	m.Env.PyErr_SetString(m, i0, iY+77708)
	a = m.M
	bv = 0
	bw = 1
	e0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e0 {
		h = bv
		i = bw
		goto a
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e1
	if e1 != 0 {
		h = bv
		i = bw
		goto a
	}
	e2 = bv
	e3 = bw
	goto o
ax:
	ba = b3
	aN = -40
ay:
	b5 = m.G1
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(b5+254512+aN+40))))
	b6 = fw & 127
	b7 = m.Env.PyBytes_FromStringAndSize(m, an+ba, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5+929220+aN+504))) = b7
	if b7 != 0 {
		goto az
	}
	bb = 0
	bc = 1
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		h = bb
		i = bc
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 == 0 {
		e2 = bb
		e3 = bc
		goto o
	}
	h = bb
	i = bc
	goto a
au:
	fv = m.G1
	*(*int32)(unsafe.Add(a, uint32(fv+929220+aK+160))) = aM
	b3 = a8 + bZ
	b4 = a9 + 1
	if b4 != 76 {
		a8 = b3
		aK = aK + 4
		a9 = b4
		goto at
	}
	goto ax
aA:
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto p
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cc
	if cc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	bd = 160
aB:
	cd = 0
	ce = 1
	fx = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(fx+929220+bd)))
	fz = m.Env.PyObject_Hash(m, fy)
	a = m.M
	if fz == -1 {
		h = cd
		i = ce
		goto a
	}
	cf = bd + 4
	if cf != 504 {
		bd = cf
		goto aB
	}
	fA = m.G1
	cg = m.Env.PyLong_FromLong(m, int32(8192))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[59]))) = cg
	if cg == 0 {
		h = cd
		i = ce
		goto a
	}
	fB = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = fB
	ch = 1
	ap = m.Env.PyTuple_Pack(m, ch, c)
	a = m.M
	if ap == 0 {
		goto aC
	}
	ci = m.G1
	cj = Fn2826(m, 0, ci+743008, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[60]))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ck {
		cm = cj
		goto aD
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cl
	if cl != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aE:
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[60])))
	cm = fD
aD:
	if cm != 0 {
		goto q
	}
aC:
	fE = m.Env.PyErr_Occurred(m)
	a = m.M
	if fE == 0 {
		goto q
	}
	h = 1
	i = ch
	goto a
az:
	ca = aN + 4
	if ca != 0 {
		ba = ba + b6
		aN = ca
		goto ay
	}
	goto aA
q:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF != 0 {
		goto d
	}
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[61])))
	if fH == 0 {
		goto aF
	}
	be = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[52])))
	fJ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[62])))
	fK = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[63])))
	fL = m.Env.PyObject_SetAttr(m, fI, fJ, fK)
	a = m.M
	if fL < 0 {
		goto d
	}
aF:
	bf = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bf == 0 {
		goto d
	}
	fM = m.G1
	fN = m.Env.PyDict_GetItemString(m, bf, fM+41373)
	a = m.M
	if fN != 0 {
		goto aG
	}
	cn = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[52])))
	fP = m.Env.PyDict_SetItemString(m, bf, cn+41373, fO)
	a = m.M
	if fP < 0 {
		goto d
	}
aG:
	y = m.G1
	bg = m.G9
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[64]))) = bg
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[65]))) = bg
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[66]))) = bg
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[67]))) = y + 929680
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[68]))) = y + 929656
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[69]))) = y + 929628
	fQ = Fn2827(m)
	a = m.M
	if fQ < 0 {
		goto d
	}
	fR = Fn2828(m)
	a = m.M
	if fR < 0 {
		goto d
	}
	fS = Fn2829(m)
	a = m.M
	if fS < 0 {
		goto d
	}
	H = 1
	fT = Fn2830(m)
	a = m.M
	if 0 <= fT {
		goto aH
	}
	h = H
	i = 1
	goto a
d:
	eZ = 1
	h = eZ
	i = eZ
	goto a
aH:
	aa = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = fZ
	ab = Fn2831(m, c+48, 6)
	a = m.M
	if ab == 0 {
		h = H
		i = 7
		goto a
	}
	bh = 0
	co = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[53])))
	f1 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[76])))
	f2 = m.Env.PyDict_SetItem(m, f0, f1, ab)
	a = m.M
	if bh <= f2 {
		goto aI
	}
	ak = ab
	al = 7
	am = bh
f:
	eQ = 0
	b = ak
	d = al
	e = eQ
	f = am
	g = eQ
b:
	eR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eR {
		goto r
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eS
	if eS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	if e == 0 {
		aA = d
		aB = f
		aC = g
		goto i
	}
	V = d
	W = e
	X = f
	Y = g
h:
	eT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eT {
		aA = V
		aB = X
		aC = Y
		goto i
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eU
	if eU != 0 {
		aA = V
		aB = X
		aC = Y
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aA = V
	aB = X
	aC = Y
i:
	if aC == 0 {
		aD = aA
		aE = aB
		goto j
	}
	J = aA
	K = aB
	L = aC
g:
	eV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eV {
		aD = J
		aE = K
		goto j
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eW
	if eW != 0 {
		aD = J
		aE = K
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	aD = J
	aE = K
j:
	if aE == 0 {
		h = H
		i = aD
		goto a
	}
	aT = aD
	aU = aE
aJ:
	eX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eX {
		h = H
		i = aT
		goto a
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eY
	if eY != 0 {
		h = H
		i = aT
		goto a
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	h = H
	i = aT
	goto a
aI:
	cp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cp {
		goto s
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cq
	if cq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
s:
	cr = m.G1
	jb = *(*int64)(unsafe.Add(a, uint32(cr)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = jb
	f3 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[78])))
	w = Fn2832(m, f3, c+48, 2)
	a = m.M
	if w == 0 {
		h = H
		i = 10
		goto a
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[79])))
	aO = 10
	cu = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[77])))
	ac = Fn2833(m, w, cu)
	a = m.M
	if ac == 0 {
		ak = w
		al = aO
		am = bh
		goto f
	}
	cv = 0
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[53])))
	f6 = m.Env.PyDict_SetItem(m, f5, cu, ac)
	a = m.M
	if !(cv <= f6) {
		b = w
		d = aO
		e = ac
		f = cv
		g = 0
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cw {
		goto t
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cx
	if cx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
t:
	ad = Fn2833(m, w, ct)
	a = m.M
	if ad == 0 {
		T = w
		U = aO
		goto e
	}
	cy = 0
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[53])))
	f9 = m.Env.PyDict_SetItem(m, f8, ct, ad)
	a = m.M
	if cy <= f9 {
		goto aK
	}
	b = w
	d = aO
	e = ad
	f = cy
	g = 0
	goto b
e:
	ak = T
	al = U
	am = 0
	goto f
aK:
	cz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cz {
		goto u
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cA
	if cA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
u:
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cB {
		goto v
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cC
	if cC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	bi = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[80])))
	x = Fn2832(m, gc, c+48, 2)
	a = m.M
	if x == 0 {
		h = H
		i = 12
		goto a
	}
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[75])))
	aP = 12
	cF = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[74])))
	ae = Fn2833(m, x, cF)
	a = m.M
	if ae == 0 {
		T = x
		U = aP
		goto e
	}
	cG = 0
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[53])))
	gf = m.Env.PyDict_SetItem(m, ge, cF, ae)
	a = m.M
	if !(cG <= gf) {
		b = x
		d = aP
		e = ae
		f = cG
		g = 0
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cH {
		goto w
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cI
	if cI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
w:
	af = Fn2833(m, x, cE)
	a = m.M
	if af == 0 {
		T = x
		U = aP
		goto e
	}
	cJ = 0
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[53])))
	gi = m.Env.PyDict_SetItem(m, gh, cE, af)
	a = m.M
	if !(cJ <= gi) {
		b = x
		d = aP
		e = af
		f = cJ
		g = 0
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cK {
		goto x
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cL
	if cL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cM {
		goto y
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cN
	if cN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	cO = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[82])))
	O = Fn2832(m, gk, c+48, 1)
	a = m.M
	if O == 0 {
		h = 1
		i = 13
		goto a
	}
	cP = 13
	gl = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[81])))
	ag = Fn2833(m, O, cQ)
	a = m.M
	if ag == 0 {
		T = O
		U = cP
		goto e
	}
	cR = 0
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[53])))
	gp = m.Env.PyDict_SetItem(m, gn, cQ, ag)
	a = m.M
	if !(cR <= gp) {
		b = O
		d = cP
		e = ag
		f = cR
		g = 0
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cS {
		goto z
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cT
	if cT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	cU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cU {
		goto A
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cV
	if cV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
A:
	cW = 0
	bj = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[56])))
	cX = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[70])))
	gr = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[83])))
	j = Fn2834(m, cW, gq, cX, cX, gr)
	a = m.M
	if j == 0 {
		h = 1
		i = 16
		goto a
	}
	aQ = 17
	aq = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[84])))
	gt = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[83])))
	gu = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[53])))
	gv = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[85])))
	v = Fn2835(m, aq+742848, gs, gt, gu, gv)
	a = m.M
	if v == 0 {
		ak = j
		al = aQ
		am = cW
		goto f
	}
	gw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	bk = 0
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[86])))
	cY = m.Env.PyObject_CallObject(m, gy, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = cY
	if cY == 0 {
		b = j
		d = aQ
		e = v
		f = bk
		g = 0
		goto b
	}
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[81])))
	cZ = Fn2836(m, gA)
	a = m.M
	if cZ == 0 {
		b = j
		d = aQ
		e = v
		f = bk
		g = 0
		goto b
	}
	gB = *(*int32)(unsafe.Add(a, uint32(v)+56))
	*(*int32)(unsafe.Add(a, uint32(gB)+8)) = cZ
	gC = m.G2
	*(*int32)(unsafe.Add(a, uint32(v)+72)) = gC + 1439
	gD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gE = m.G9
	gF = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[87])))
	if gD != gE {
		goto aL
	}
	gG = m.Env.PyDict_SetItem(m, j, c0, v)
	a = m.M
	c1 = gG
aM:
	c2 = 0
	if c2 <= c1 {
		goto aN
	}
	b = j
	d = aQ
	e = v
	f = c2
	g = 0
	goto b
aL:
	gH = m.Env.PyObject_SetItem(m, j, c0, v)
	a = m.M
	c1 = gH
	goto aM
aN:
	c3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c3 {
		goto B
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c4
	if c4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	c5 = 41
	ar = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[88])))
	gJ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[83])))
	gK = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[53])))
	gL = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[89])))
	z = Fn2835(m, ar+742864, gI, gJ, gK, gL)
	a = m.M
	if z == 0 {
		T = j
		U = c5
		goto e
	}
	gM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	gN = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = bl
	c6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < c6 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = c6 + 1
aO:
	gO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gP = m.G9
	gQ = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[91])))
	if gO != gP {
		goto aP
	}
	gR = m.Env.PyDict_SetItem(m, j, c7, z)
	a = m.M
	c8 = gR
aQ:
	c9 = 0
	if c9 <= c8 {
		goto aR
	}
	b = j
	d = c5
	e = z
	f = c9
	g = 0
	goto b
aP:
	gS = m.Env.PyObject_SetItem(m, j, c7, z)
	a = m.M
	c8 = gS
	goto aQ
aR:
	da = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < da {
		goto C
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = db
	if db != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	dc = 56
	as = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[92])))
	gU = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[83])))
	gV = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[53])))
	gW = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[93])))
	A = Fn2835(m, as+742880, gT, gU, gV, gW)
	a = m.M
	if A == 0 {
		T = j
		U = dc
		goto e
	}
	gX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	gY = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(A)+64)) = bm
	dd = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dd {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dd + 1
aS:
	gZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	g0 = m.G9
	g1 = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[94])))
	if gZ != g0 {
		goto aT
	}
	g2 = m.Env.PyDict_SetItem(m, j, de, A)
	a = m.M
	df = g2
aU:
	dg = 0
	if dg <= df {
		goto aV
	}
	b = j
	d = dc
	e = A
	f = dg
	g = 0
	goto b
aT:
	g3 = m.Env.PyObject_SetItem(m, j, de, A)
	a = m.M
	df = g3
	goto aU
aV:
	dh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dh {
		goto D
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = di
	if di != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	dj = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[56])))
	g5 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[70])))
	dk = 16
	g6 = m.G8
	P = Fn2838(m, g6, g5, g4, j)
	a = m.M
	if P == 0 {
		T = j
		U = dk
		goto e
	}
	g7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	dl = 0
	dm = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[53])))
	g9 = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[70])))
	ha = m.Env.PyDict_SetItem(m, g8, g9, P)
	a = m.M
	if !(dl <= ha) {
		b = j
		d = dk
		e = P
		f = dl
		g = 0
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dn {
		goto E
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = do
	if do != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	dp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dp {
		goto F
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dq
	if dq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[70])))
	ah = Fn2836(m, hc)
	a = m.M
	if ah == 0 {
		h = 1
		i = 67
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ah
	bn = 0
	dr = 67
	o = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if o == bn {
		ak = ah
		al = dr
		am = bn
		goto f
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ds {
		goto G
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dt
	if dt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
G:
	du = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < du {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = du + 1
aW:
	p = Fn2839(m, o)
	a = m.M
	if p == 0 {
		b = o
		d = dr
		e = o
		f = bn
		g = 0
		goto b
	}
	dv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dv {
		goto H
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dw
	if dw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	s = Fn2840(m, p)
	a = m.M
	if s == 0 {
		V = 67
		W = o
		X = 0
		Y = p
		goto h
	}
	aR = 67
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[71])))
	hd = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[83])))
	l = Fn2834(m, s, p, dy, dy, hd)
	a = m.M
	if l == 0 {
		b = s
		d = aR
		e = o
		f = 0
		g = p
		goto b
	}
	if p == o {
		goto aX
	}
	he = m.G1
	hf = m.Env.PyDict_SetItemString(m, l, he+88550, o)
	a = m.M
	if hf < 0 {
		b = s
		d = aR
		e = o
		f = l
		g = p
		goto b
	}
aX:
	dz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dz {
		goto I
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dA
	if dA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
I:
	at = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[95])))
	hh = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[83])))
	hi = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[53])))
	hj = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[96])))
	B = Fn2835(m, at+742896, hg, hh, hi, hj)
	a = m.M
	if B == 0 {
		b = s
		d = 68
		e = 0
		f = l
		g = p
		goto b
	}
	hk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	hl = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(B)+64)) = bo
	dB = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dB {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dB + 1
aY:
	hm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hn = m.G9
	ho = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[91])))
	if hm != hn {
		goto aZ
	}
	hp = m.Env.PyDict_SetItem(m, l, dC, B)
	a = m.M
	dD = hp
a0:
	if 0 <= dD {
		goto a1
	}
	b = s
	d = 68
	e = B
	f = l
	g = p
	goto b
aZ:
	hq = m.Env.PyObject_SetItem(m, l, dC, B)
	a = m.M
	dD = hq
	goto a0
a1:
	dE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dE {
		goto J
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dF
	if dF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	au = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[98])))
	hs = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[83])))
	ht = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[53])))
	hu = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[99])))
	C = Fn2835(m, au+742912, hr, hs, ht, hu)
	a = m.M
	if C == 0 {
		b = s
		d = 71
		e = 0
		f = l
		g = p
		goto b
	}
	hv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	hw = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(C)+64)) = bp
	dG = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dG {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dG + 1
a2:
	hx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	hy = m.G9
	hz = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[94])))
	if hx != hy {
		goto a3
	}
	hA = m.Env.PyDict_SetItem(m, l, dH, C)
	a = m.M
	dI = hA
a4:
	if 0 <= dI {
		goto a5
	}
	b = s
	d = 71
	e = C
	f = l
	g = p
	goto b
a3:
	hB = m.Env.PyObject_SetItem(m, l, dH, C)
	a = m.M
	dI = hB
	goto a4
a5:
	dJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dJ {
		goto K
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dK
	if dK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[71])))
	Q = Fn2838(m, s, hD, p, l)
	a = m.M
	if Q == 0 {
		b = s
		d = aR
		e = 0
		f = l
		g = p
		goto b
	}
	hE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	dL = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[53])))
	hG = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[71])))
	hH = m.Env.PyDict_SetItem(m, hF, hG, Q)
	a = m.M
	if hH < 0 {
		b = s
		d = aR
		e = Q
		f = l
		g = p
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dM {
		goto L
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dN
	if dN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
L:
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dO {
		goto M
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dP
	if dP != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	dQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dQ {
		goto N
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dR
	if dR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	dS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dS {
		goto O
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dT
	if dT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
O:
	dU = 0
	bq = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[56])))
	dV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[72])))
	hJ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[83])))
	k = Fn2834(m, dU, hI, dV, dV, hJ)
	a = m.M
	if k == 0 {
		h = 1
		i = 75
		goto a
	}
	av = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[100])))
	hL = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[83])))
	hM = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[53])))
	hN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[101])))
	I = Fn2835(m, av+742928, hK, hL, hM, hN)
	a = m.M
	if I == 0 {
		J = 77
		K = dU
		L = k
		goto g
	}
	hO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hQ = m.G9
	hR = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[87])))
	if hP != hQ {
		goto a6
	}
	hS = m.Env.PyDict_SetItem(m, k, dW, I)
	a = m.M
	dX = hS
a7:
	dY = 0
	if dY <= dX {
		goto a8
	}
	b = I
	d = 77
	e = 0
	f = dY
	g = k
	goto b
a6:
	hT = m.Env.PyObject_SetItem(m, k, dW, I)
	a = m.M
	dX = hT
	goto a7
a8:
	dZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dZ {
		goto P
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d0
	if d0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
P:
	aw = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[102])))
	hV = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[83])))
	hW = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[53])))
	hX = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[103])))
	D = Fn2835(m, aw+742944, hU, hV, hW, hX)
	a = m.M
	if D == 0 {
		J = 95
		K = 0
		L = k
		goto g
	}
	hY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	hZ = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = br
	d1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < d1 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = d1 + 1
a9:
	h0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h1 = m.G9
	h2 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[91])))
	if h0 != h1 {
		goto ba
	}
	h3 = m.Env.PyDict_SetItem(m, k, d2, D)
	a = m.M
	d3 = h3
bb:
	d4 = 0
	if d4 <= d3 {
		goto bc
	}
	b = D
	d = 95
	e = 0
	f = d4
	g = k
	goto b
ba:
	h4 = m.Env.PyObject_SetItem(m, k, d2, D)
	a = m.M
	d3 = h4
	goto bb
bc:
	d5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d5 {
		goto Q
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d6
	if d6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	ax = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[104])))
	h6 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[83])))
	h7 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[53])))
	h8 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[105])))
	E = Fn2835(m, ax+742960, h5, h6, h7, h8)
	a = m.M
	if E == 0 {
		J = 110
		K = 0
		L = k
		goto g
	}
	h9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	ia = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(E)+64)) = bs
	d7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < d7 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = d7 + 1
bd:
	ib = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ic = m.G9
	id = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[106])))
	if ib != ic {
		goto be
	}
	ie = m.Env.PyDict_SetItem(m, k, d8, E)
	a = m.M
	d9 = ie
bf:
	ea = 0
	if ea <= d9 {
		goto bg
	}
	b = E
	d = 110
	e = 0
	f = ea
	g = k
	goto b
be:
	ig = m.Env.PyObject_SetItem(m, k, d8, E)
	a = m.M
	d9 = ig
	goto bf
bg:
	eb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eb {
		goto R
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ec
	if ec != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	ed = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[56])))
	ii = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[72])))
	ij = m.G8
	R = Fn2838(m, ij, ii, ih, k)
	a = m.M
	if R == 0 {
		J = 75
		K = 0
		L = k
		goto g
	}
	ik = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	ee = 0
	ef = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[53])))
	im = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[72])))
	in = m.Env.PyDict_SetItem(m, il, im, R)
	a = m.M
	if !(ee <= in) {
		b = R
		d = 75
		e = 0
		f = ee
		g = k
		goto b
	}
	eg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eg {
		goto S
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eh
	if eh != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
S:
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ei {
		goto T
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ej
	if ej != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[72])))
	ai = Fn2836(m, ip)
	a = m.M
	if ai == 0 {
		h = 1
		i = 122
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ai
	q = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if q == 0 {
		J = 122
		K = 0
		L = ai
		goto g
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ek {
		goto U
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = el
	if el != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
U:
	em = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < em {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = em + 1
bh:
	aS = 122
	r = Fn2839(m, q)
	a = m.M
	if r == 0 {
		en = 0
		b = q
		d = aS
		e = en
		f = en
		g = q
		goto b
	}
	eo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eo {
		goto V
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ep
	if ep != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	t = Fn2840(m, r)
	a = m.M
	if t == 0 {
		ak = q
		al = aS
		am = r
		goto f
	}
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[73])))
	iq = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[83])))
	n = Fn2834(m, t, r, er, er, iq)
	a = m.M
	if n == 0 {
		b = q
		d = aS
		e = 0
		f = r
		g = t
		goto b
	}
	if r == q {
		goto bi
	}
	ir = m.G1
	is = m.Env.PyDict_SetItemString(m, n, ir+88550, q)
	a = m.M
	if is < 0 {
		b = q
		d = aS
		e = n
		f = r
		g = t
		goto b
	}
bi:
	es = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < es {
		goto W
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = et
	if et != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	ay = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[107])))
	iu = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[83])))
	iv = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[53])))
	iw = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[108])))
	F = Fn2835(m, ay+742976, it, iu, iv, iw)
	a = m.M
	if F == 0 {
		V = 123
		W = n
		X = r
		Y = t
		goto h
	}
	ix = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	iy = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(F)+64)) = bt
	eu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eu {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = eu + 1
bj:
	iz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iA = m.G9
	iB = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[91])))
	if iz != iA {
		goto bk
	}
	iC = m.Env.PyDict_SetItem(m, n, ev, F)
	a = m.M
	ew = iC
bl:
	if 0 <= ew {
		goto bm
	}
	b = F
	d = 123
	e = n
	f = r
	g = t
	goto b
bk:
	iD = m.Env.PyObject_SetItem(m, n, ev, F)
	a = m.M
	ew = iD
	goto bl
bm:
	ex = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ex {
		goto X
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ey
	if ey != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
X:
	az = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[109])))
	iF = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[83])))
	iG = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[53])))
	iH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[110])))
	G = Fn2835(m, az+742992, iE, iF, iG, iH)
	a = m.M
	if G == 0 {
		V = 126
		W = n
		X = r
		Y = t
		goto h
	}
	iI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	iJ = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(G)+64)) = bu
	ez = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ez {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = ez + 1
bn:
	iK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	iL = m.G9
	iM = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[106])))
	if iK != iL {
		goto bo
	}
	iN = m.Env.PyDict_SetItem(m, n, eA, G)
	a = m.M
	eB = iN
bp:
	if 0 <= eB {
		goto bq
	}
	b = G
	d = 126
	e = n
	f = r
	g = t
	goto b
bo:
	iO = m.Env.PyObject_SetItem(m, n, eA, G)
	a = m.M
	eB = iO
	goto bp
bq:
	eC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eC {
		goto Y
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eD
	if eD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Y:
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[73])))
	S = Fn2838(m, t, iQ, r, n)
	a = m.M
	if S == 0 {
		V = 122
		W = n
		X = r
		Y = t
		goto h
	}
	iR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	eE = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[53])))
	iT = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[73])))
	iU = m.Env.PyDict_SetItem(m, iS, iT, S)
	a = m.M
	if !(0 <= iU) {
		b = S
		d = 122
		e = n
		f = r
		g = t
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eF {
		goto Z
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eG
	if eG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Z:
	eH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eH {
		goto aa
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eI
	if eI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	eJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eJ {
		goto ab
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eK
	if eK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	eL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eL {
		goto ac
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eM
	if eM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		goto d
	}
	eN = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[53])))
	iW = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[111])))
	iX = m.Env.PyDict_SetItem(m, iV, iW, aj)
	a = m.M
	if !(0 <= iX) {
		aT = 1
		aU = aj
		goto aJ
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eO {
		goto c
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eP
	if eP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	goto c
ah:
	i5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i5 != 0 {
		goto c
	}
	i6 = m.G1
	i7 = m.G3
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	m.Env.PyErr_SetString(m, i8, i6+41368)
	a = m.M
	goto c
aj:
	e8 = 0
	goto ak
}
func Fn3878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn6934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, hq, b, c, hr, hs, cY, ht, hu, hv, hw, hx, hy, hz, hA, b3 int32
	var hB, cZ, c0, hC, bq, hD, br, b4, hE, c1, hF, c2, hG, bs, c3, c4 int32
	var hH, c5, c6, c7, c8, hI, hJ, c9, hK, da, hL, db, hM, dc, dd, hN int32
	var de, df, dg, hO, b5, hP, aW, dh, di, hQ, hR, hS, dj, b6, b7, dk int32
	var dl, dm, dn, do, aX, aY, aZ, a0, dp, dq, dr, ds, dt, du, dv, hT int32
	var b8, hU, b9, ca, hV, dw, dx, dy, H, hW, hX, cb, cc, dz, dA, dB int32
	var dC, aF, a1, dD, dE, cd, hY, dF, dG, dH, dI, aG, hZ, dJ, dK, af int32
	var h0, dL, dM, dN, R, h1, dO, dP, ag, dQ, dR, dS, bt, h2, ah, dT int32
	var h3, bu, ce, dU, dV, dW, dX, a2, aH, dY, dZ, cf, a3, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, h4, h5, v, a4, h, d8, d9, ea, h6, cg, ai int32
	var h7, eb, ch, ec, ci, ed, h8, k, l, n, ee, h9, ef, cj, ia, eg int32
	var ib, ic, aI, id, ie, a5, eh, ei, ej, ek, el, em, en, eo, ig, ck int32
	var ih, a6, ep, eq, ii, ij, ik, cl, il, im, aj, cm, er, es, in, io int32
	var a7, et, ip, cn, iq, a8, eu, ev, ir, is, it, ew, w, aJ, ex, bv int32
	var iu, iv, p, ey, ez, eA, iw, ix, iy, eB, eC, eD, iz, co, bw, eE int32
	var S, iA, iB, cp, cq, eF, eG, eH, eI, aK, eJ, eK, ak, iC, a9, eL int32
	var al, eM, eN, eO, eP, cr, eQ, eR, eS, eT, cs, iD, eU, eV, eW, eX int32
	var eY, iE, eZ, ct, iF, e0, iG, iH, am, T, bx, iI, iJ, aL, ba, e1 int32
	var e2, cu, e3, e4, U, aM, by, bz, iK, iL, iM, iN, iO, V, e5, aN int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, bA, ff, fg, fh, fi, fj, bB int32
	var bC, bD, bE, bF, bG, bH, fk, fl, fm, cv, fn, fo, x, y, z, A int32
	var bI, cw, fp, iP, cx, iQ, bb, fq, fr, iR, iS, iT, cy, an, W, fs int32
	var cz, ft, iU, fu, cA, fv, iV, fw, fx, iW, fy, fz, fA, fB, fC, iX int32
	var iY, aO, cB, fD, iZ, cC, i0, bc, fE, fF, i1, i2, i3, cD, aP, fG int32
	var i4, i5, fH, fI, fJ, fK, fL, X, bJ, fM, fN, i6, fO, fP, fQ, fR int32
	var i7, i8, fS, cE, fT, fU, bK, q, r, s, t, u, bL, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, fV, fW, fX, fY int32
	var fZ, f0, f1, bM, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, f2 int32
	var f3, ao, ap, aq, ar, as, at, au, av, aw, ax, f4, f5, f6, f7, f8 int32
	var I, J, B, K, bo, Y, Z, aa, bN, f9, ga, gb, gc, gd, ge, gf int32
	var gg, gh, bO, gi, gj, gk, i9, ja, jb, aQ, jc, gl, jd, je, jf, gm int32
	var jg, jh, ji, jj, ay, gn, gp, gq, gr, gs, gt, gu, jk, gv, gw, jl int32
	var jm, jn, C, ab, bp, aR, ac, jo, jp, jq, jr, js, cU, gx, gy, jt int32
	var ju, jv, jw, cV, L, D, N, O, aS, P, gz, bP, gA, gB, gC, gD int32
	var bQ, gE, gF, bR, gG, gH, gI, bS, gJ, gK, gL, bT, gM, gN, gO, bU int32
	var gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1, i, ad, j int32
	var az, o, jx, g2, jy, g3, jz, jA, jB, g4, jC, jD, jE, jF, aA, g5 int32
	var g6, g7, g8, g9, ha, hb, jG, bV, hc, hd, bW, cW, bX, cX, he, aT int32
	var aB, hf, hg, jH, e, f, d, g, bY, hh, hi, ae, aC, E, aD, bZ int32
	var hj, hk, b0, hl, hm, jI, hn, aE, aU, aV, jJ, b1, jK, F, G int32
	var ho, hp, b2 int64
	Q = 0
	hq = m.G0
	b = hq - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch hr {
	case 0:
		goto aP
	case 1:
		goto aQ
	case 2:
		goto aR
	case 3:
		goto aS
	case 4:
		goto aT
	case 5:
		goto aU
	case 6:
		goto aV
	default:
		F = b
		G = Q
	}
c:
	m.G0 = F + 48
	return G
T:
	jK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1)+8)) = jK
	m.Env.PyObject_GC_Track(m, b1)
	a = m.M
	F = b
	G = b1
	goto c
h:
	jJ = *(*int32)(unsafe.Add(a, uint32(aV)+44))
	F = aV
	G = jJ
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(aE)+56)) = -1
	Fn6268(m, aE)
	a = m.M
	aV = aU
	goto h
d:
	bZ = *(*int32)(unsafe.Add(a, uint32(E)+36))
	if bZ == 0 {
		goto o
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hj {
		goto o
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hk
	if hk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
o:
	b0 = *(*int32)(unsafe.Add(a, uint32(E)+32))
	if b0 == 0 {
		goto p
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hl {
		goto p
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hm
	if hm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
p:
	jI = *(*int32)(unsafe.Add(a, uint32(aC)+88))
	if jI == 0 {
		aE = ae
		aU = E
		goto f
	}
	Fn6696(m, 1)
	a = m.M
	hn = m.G1
	Fn6255(m, hn+26893, aD, hn+2714)
	a = m.M
	aE = ae
	aU = E
	goto f
a:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if bY == 0 {
		ae = e
		aC = f
		E = d
		aD = g
		goto d
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hh {
		ae = e
		aC = f
		E = d
		aD = g
		goto d
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hi
	if hi != 0 {
		ae = e
		aC = f
		E = d
		aD = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	ae = e
	aC = f
	E = d
	aD = g
	goto d
i:
	hf = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB)+44)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < hg {
		aE = aT
		aU = aB
		goto f
	}
	jH = m.G5
	*(*int32)(unsafe.Add(a, uint32(jH))) = hg + 1
	aE = aT
	aU = aB
	goto f
U:
	if 1073741823 < cX {
		aT = bW
		aB = bX
		goto i
	}
	he = cX + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = he
	if he != 0 {
		aT = bW
		aB = bX
		goto i
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	aT = bW
	aB = bX
	goto i
e:
	if o == 0 {
		aT = i
		aB = j
		goto i
	}
	jx = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[112])))
	jy = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g3 = *(*int32)(unsafe.Add(a, uint32(jy)+64))
	if g3 != 0 {
		goto aW
	}
	jz = m.Env.PyObject_Call(m, o, g2, int32(0))
	a = m.M
	aA = jz
V:
	g5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g5 {
		goto W
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g6
	if g6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	g7 = 2999
	if aA == 0 {
		e = i
		f = ad
		d = j
		g = g7
		goto a
	}
	g8 = Fn6701(m, i, aA, j+44)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < g9 {
		goto X
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ha
	if ha != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
X:
	if g8 == 1 {
		goto aX
	}
	if g8 != 0 {
		e = i
		f = ad
		d = j
		g = g7
		goto a
	}
	hb = *(*int32)(unsafe.Add(a, uint32(j)+44))
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = 0
	jG = *(*int32)(unsafe.Add(a, uint32(hb)))
	bW = i
	cW = hb
	bX = j
	cX = jG
	goto U
Y:
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
	i = gW
	ad = gX
	j = gY
	az = gZ
	o = g0
	goto e
aY:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bR == 0 {
		goto q
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gG {
		goto q
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gH
	if gH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
q:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gI
	bS = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bS == gI {
		goto r
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gJ {
		goto r
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = gK
	if gK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
r:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gL
	bT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bT == gL {
		goto s
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gM {
		goto s
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gN
	if gN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
s:
	gO = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bU = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = bp
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gP
	if bU == gP {
		goto t
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gQ {
		goto t
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gR
	if gR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
t:
	if ab == 0 {
		goto u
	}
	gS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gS {
		goto u
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gT
	if gT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
u:
	if ac == 0 {
		i = l0
		ad = l1
		j = b
		az = c
		o = aR
		goto e
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gU {
		i = l0
		ad = l1
		j = b
		az = c
		o = aR
		goto e
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gV
	if gV != 0 {
		i = l0
		ad = l1
		j = b
		az = c
		o = aR
		goto e
	}
	gW = l0
	gX = l1
	gY = b
	gZ = c
	g0 = aR
	g1 = ac
	goto Y
g:
	gz = *(*int32)(unsafe.Add(a, uint32(D)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = aS
	if bP == 0 {
		goto v
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gA {
		goto v
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gB
	if gB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
v:
	if O == 0 {
		goto w
	}
	gC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gC {
		goto w
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gD
	if gD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	bQ = 2999
	if P == 0 {
		e = L
		f = D
		d = N
		g = bQ
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gE {
		e = L
		f = D
		d = N
		g = bQ
		goto a
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gF
	if gF != 0 {
		e = L
		f = D
		d = N
		g = bQ
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	e = L
	f = D
	d = N
	g = bQ
	goto a
x:
	jo = m.G26
	if C == jo {
		goto Z
	}
	jp = m.G14
	if C == jp {
		goto Z
	}
	jq = m.G5
	if C != jq {
		goto aZ
	}
Z:
	jr = m.G26
	cU = base.B2i32(C == jr)
a0:
	gx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gx {
		goto aa
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gy
	if gy != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	if cU < 0 {
		L = l0
		D = l1
		N = b
		O = ab
		aS = bp
		P = ac
		goto g
	}
	if cU != 0 {
		goto aY
	}
	jt = m.Env.PyThreadState_Get(m)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	jw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn6286(m, jt, ju, jv, jw)
	a = m.M
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cV
	L = l0
	D = l1
	N = b
	O = ab
	aS = bp
	P = ac
	goto g
j:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bN == 0 {
		goto y
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < f9 {
		goto y
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ga
	if ga != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
y:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gb
	if aa == gb {
		goto z
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gc {
		goto z
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gd
	if gd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
z:
	if Y == 0 {
		goto A
	}
	ge = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ge {
		goto A
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gf
	if gf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
A:
	if Z == 0 {
		goto B
	}
	gg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gg {
		goto B
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gh
	if gh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bO == 0 {
		goto C
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gi {
		goto C
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gj
	if gj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
C:
	gk = m.G1
	Fn6255(m, gk+26867, bo, gk+2714)
	a = m.M
	Fn6697(m, l1, b+36, b+32, b+40)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b))) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = jb
	aQ = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	if aQ == 0 {
		L = l0
		D = l1
		N = b
		O = I
		aS = J
		P = K
		goto g
	}
	jc = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(jc)+64))
	if gl != 0 {
		goto a1
	}
	jd = m.Env.PyObject_Call(m, B, aQ, int32(0))
	a = m.M
	ay = jd
ab:
	gn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gn {
		goto ac
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gp
	if gp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ac:
	gq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gq {
		goto ad
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gr
	if gr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ad:
	if ay == 0 {
		L = l0
		D = l1
		N = b
		O = I
		aS = J
		P = K
		goto g
	}
	gs = Fn6701(m, l0, ay, b+44)
	a = m.M
	gt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gt {
		goto ae
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gu
	if gu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ae:
	if gs == 1 {
		goto a2
	}
	if gs != 0 {
		L = l0
		D = l1
		N = b
		O = I
		aS = J
		P = K
		goto g
	}
	jk = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gv
	C = jk
	ab = I
	bp = J
	aR = gv
	ac = K
	goto x
n:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f4
	if ax == f4 {
		goto D
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < f5 {
		goto D
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = f6
	if f6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
D:
	if at == 0 {
		I = ao
		J = ap
		B = aq
		K = ar
		bo = as
		Y = au
		Z = av
		aa = aw
		goto j
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < f7 {
		I = ao
		J = ap
		B = aq
		K = ar
		bo = as
		Y = au
		Z = av
		aa = aw
		goto j
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = f8
	if f8 != 0 {
		I = ao
		J = ap
		B = aq
		K = ar
		bo = as
		Y = au
		Z = av
		aa = aw
		goto j
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	I = ao
	J = ap
	B = aq
	K = ar
	bo = as
	Y = au
	Z = av
	aa = aw
	goto j
E:
	f2 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f2 {
		ao = be
		ap = bf
		aq = bg
		ar = bh
		as = bi
		at = bj
		au = bk
		av = bl
		aw = bm
		ax = bn
		goto n
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f3
	if f3 != 0 {
		ao = be
		ap = bf
		aq = bg
		ar = bh
		as = bi
		at = bj
		au = bk
		av = bl
		aw = bm
		ax = bn
		goto n
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	ao = be
	ap = bf
	aq = bg
	ar = bh
	as = bi
	at = bj
	au = bk
	av = bl
	aw = bm
	ax = bn
	goto n
af:
	bM = 0
	bd = fV
	be = fW
	bf = fX
	bg = fY
	bh = fZ
	bi = f0
	bj = bM
	bk = f1
	bl = bM
	bm = bM
	bn = bM
	goto E
F:
	fV = cO
	fW = cP
	fX = cQ
	fY = cR
	fZ = cS
	f0 = cT
	f1 = 0
	goto af
ag:
	cO = a7
	cP = k
	cQ = l
	cR = h
	cS = n
	cT = 3003
	goto F
G:
	cN = 0
	bd = cF
	be = cG
	bf = cH
	bg = cI
	bh = cJ
	bi = cK
	bj = cL
	bk = cM
	bl = cN
	bm = cN
	bn = cN
	goto E
b:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bL
	I = q
	J = r
	B = s
	K = t
	bo = u
	Y = bL
	Z = bL
	aa = bL
	goto j
ah:
	bI = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI
	cw = 3010
	if bI == 0 {
		q = x
		r = y
		s = z
		t = A
		u = cw
		goto b
	}
	fp = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[113])))
	cx = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[114])))
	iQ = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, iP, cx, iQ)
	a = m.M
	if bb == 0 {
		goto a3
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fq {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = fq + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bb
	an = bb
a5:
	W = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	fs = 3010
	if W == 0 {
		cO = an
		cP = x
		cQ = y
		cR = z
		cS = A
		cT = fs
		goto F
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ft {
		fu = cz
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = ft + 1
	iU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fu = iU
a6:
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = fu
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fv = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < fv {
		fw = cA
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = fv + 1
	iV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fw = iV
a7:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = fw
	fx = 0
	iW = m.Env.PyDict_SetItem(m, bI, an, W)
	a = m.M
	if fx <= iW {
		goto a8
	}
	cF = an
	cG = x
	cH = y
	cI = z
	cJ = A
	cK = fs
	cL = fx
	cM = 0
	goto G
ai:
	et = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[113])))
	cn = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[115])))
	iq = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, ip, cn, iq)
	a = m.M
	if a8 == 0 {
		goto a9
	}
	eu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eu {
		w = a8
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = eu + 1
	w = a8
aj:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ex {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ex + 1
ba:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	p = m.Env.PyObject_VectorcallMethod(m, iv, b, int32(-2147483647), bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	ey = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ey {
		goto ak
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ez
	if ez != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ak:
	eA = 3003
	if p == 0 {
		cF = a7
		cG = k
		cH = l
		cI = h
		cJ = n
		cK = eA
		cL = w
		cM = bv
		goto G
	}
	iw = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ix = m.G11
	if iw != ix {
		goto al
	}
	iy = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, p)
	a = m.M
	if iy == 0 {
		goto al
	}
	eB = *(*int32)(unsafe.Add(a, uint32(p)))
	if eB <= 1073741823 {
		goto bb
	}
	S = p
H:
	iA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iB = m.G32
	if iA == iB {
		goto bc
	}
	aK = w
	eJ = -2147483648
	eK = b + ea
	ak = 0
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	iC = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a9
	if a9 == 0 {
		eU = a7
		eV = aK
		eW = S
		eX = ak
		goto be
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eL {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = eL + 1
bf:
	al = m.Env.PyObject_Vectorcall(m, aK, eK, eJ, a9)
	a = m.M
	if ak == 0 {
		goto I
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eM {
		goto I
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eN
	if eN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
I:
	eO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eO {
		goto am
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eP
	if eP != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
am:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	eQ = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < eQ {
		goto an
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = eR
	if eR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	eS = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eS {
		goto ao
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eT
	if eT != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ao:
	if al != 0 {
		goto bg
	}
	cs = 0
	iD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eU = iD
	eV = cs
	eW = cs
	eX = cs
be:
	eY = 0
	bB = eU
	bC = 3003
	bD = eV
	bE = eY
	bF = eY
	bG = eW
	bH = eX
ap:
	if bB == 0 {
		ao = k
		ap = l
		aq = h
		ar = n
		as = bC
		at = bD
		au = bE
		av = bF
		aw = bG
		ax = bH
		goto n
	}
	bd = bB
	be = k
	bf = l
	bg = h
	bh = n
	bi = bC
	bj = bD
	bk = bE
	bl = bF
	bm = bG
	bn = bH
	goto E
k:
	e = l0
	f = l1
	d = b
	g = 2999
	goto a
bh:
	in = m.G4
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	m.Env.PyErr_SetObject(m, io, dK)
	a = m.M
	goto k
l:
	cm = 2999
	er = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < er {
		e = l0
		f = l1
		d = b
		g = cm
		goto a
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = es
	if es != 0 {
		e = l0
		f = l1
		d = b
		g = cm
		goto a
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	e = l0
	f = l1
	d = b
	g = cm
	goto a
bi:
	il = m.G4
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	m.Env.PyErr_SetObject(m, im, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	aj = R
	goto l
J:
	d8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < d8 {
		goto aq
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = d9
	if d9 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aq:
	ea = 4
	h6 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cg = h6
bj:
	ai = *(*int32)(unsafe.Add(a, uint32(cg)))
	if ai == 0 {
		goto bk
	}
	h7 = m.G5
	if ai != h7 {
		goto bl
	}
bk:
	eb = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if eb != 0 {
		cg = eb
		goto bj
	}
	ch = 0
	k = ch
	l = ch
	n = ch
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v
	ee = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ee {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ee + 1
bn:
	h9 = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[118])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(ia)+72))
	if eg == 0 {
		goto bo
	}
	ib = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, cj, ef)
	a = m.M
	aI = ib
bp:
	if aI != 0 {
		goto bq
	}
	cO = v
	cP = k
	cQ = l
	cR = h
	cS = n
	cT = 3000
	goto F
K:
	hW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hX = m.G32
	if hW == hX {
		goto br
	}
	aF = 0
	a1 = H
	dD = b + 4
	dE = -2147483648
bs:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	hY = Fn6235(m, a1, dD, dE, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hY
	if aF == cd {
		goto L
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dF {
		goto L
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dG
	if dG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
L:
	dH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dH {
		goto ar
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = dI
	if dI != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ar:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aG != 0 {
		goto bt
	}
	ae = l0
	aC = l1
	E = b
	aD = 2999
	goto d
aV:
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 == 0 {
		goto k
	}
	dx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dx {
		aT = l0
		aB = b
		goto i
	}
	dy = dx + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = dy
	bW = l0
	cW = l2
	bX = b
	cX = dy
	goto U
aU:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b2 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = b2
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hU = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = b2
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = b2
	hV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hU
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hV
	if l2 == 0 {
		L = l0
		D = l1
		N = b
		O = b8
		aS = ca
		P = b9
		goto g
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dw {
		C = l2
		ab = b8
		bp = ca
		aR = dv
		ac = b9
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dw + 1
	C = l2
	ab = b8
	bp = ca
	aR = dv
	ac = b9
	goto x
aT:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hp = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = hp
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = hp
	if l2 != 0 {
		goto bu
	}
	q = aX
	r = a0
	s = aY
	t = aZ
	u = 3011
	goto b
aS:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ho = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = ho
	dn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	do = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = ho
	if l2 != 0 {
		x = dl
		y = do
		z = dm
		A = dn
		goto ah
	}
	q = dl
	r = do
	s = dm
	t = dn
	u = 3001
	goto b
aR:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b7
	if l2 == 0 {
		aj = b6
		goto l
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < dk {
		v = l2
		a4 = b7
		h = b6
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = dk + 1
	v = l2
	a4 = b7
	h = b6
	goto J
bv:
	de = m.Env.PyDict_New(m)
	a = m.M
	if de != 0 {
		goto bw
	}
	ae = l0
	aC = l1
	E = b
	aD = 2998
	goto d
aQ:
	if l2 != 0 {
		goto bx
	}
	e = l0
	f = l1
	d = b
	g = 2996
	goto a
aP:
	hs = m.G5
	if l2 == hs {
		goto by
	}
	cY = 2990
	if l2 == 0 {
		e = l0
		f = l1
		d = b
		g = cY
		goto a
	}
	ht = m.G1
	hu = m.G16
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	m.Env.PyErr_SetString(m, hv, ht+38932)
	a = m.M
	e = l0
	f = l1
	d = b
	g = cY
	goto a
by:
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[119])))
	hz = m.Env.PyObject_GetOptionalAttr(m, hx, hy, b)
	a = m.M
	if hz != 0 {
		goto bz
	}
	hA = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < b3 {
		c0 = b3
		goto bA
	}
	hB = m.G5
	cZ = b3 + 1
	*(*int32)(unsafe.Add(a, uint32(hB))) = cZ
	c0 = cZ
bA:
	hC = m.G5
	br = hC
	b4 = c0
bB:
	hE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 1073741823 < b4 {
		goto as
	}
	c1 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = c1
	if c1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
as:
	if br == hE {
		goto bv
	}
	hF = m.G5
	c2 = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < c2 {
		goto bC
	}
	hG = m.G5
	*(*int32)(unsafe.Add(a, uint32(hG))) = c2 + 1
bC:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bs == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c3 {
		goto M
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = c4
	if c4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	hH = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[120])))
	if c5 == 0 {
		goto bD
	}
	c6 = m.G1
	c7 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[120]))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(c6+958836+c7<<2)+uint32(_consts[121])))
	m.Env.X_Py_NewReference(m, c8)
	a = m.M
	b1 = c8
	goto T
bz:
	bq = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq
	if bq == 0 {
		ae = l0
		aC = l1
		E = b
		aD = 2995
		goto d
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = bq
	b4 = hD
	goto bB
bD:
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[122])))
	c9 = m.Env.X_PyObject_GC_New(m, hJ)
	a = m.M
	if c9 != 0 {
		b1 = c9
		goto T
	}
	hK = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < da {
		F = b
		G = Q
		goto c
	}
	hL = m.G5
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = db
	if db != 0 {
		F = b
		G = Q
		goto c
	}
	hM = m.G5
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
	F = b
	G = Q
	goto c
bx:
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < dd {
		aE = l0
		aU = b
		goto f
	}
	hN = m.G5
	*(*int32)(unsafe.Add(a, uint32(hN))) = dd + 1
	aE = l0
	aU = b
	goto f
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = de
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = df
	dg = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[113])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[123])))
	hP = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, hO, b5, hP)
	a = m.M
	if aW == df {
		goto bE
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dh {
		H = aW
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dh + 1
	H = aW
	goto K
bE:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto bF
	}
	hQ = m.G20
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_GivenExceptionMatches(m, di, hR)
	a = m.M
	if hS == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dj = Fn6258(m, b5)
	a = m.M
	if dj != 0 {
		H = dj
		goto K
	}
	goto k
bu:
	if aX == 0 {
		goto N
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dp {
		goto N
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dq
	if dq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
N:
	if a0 == 0 {
		goto O
	}
	dr = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dr {
		goto O
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ds
	if ds != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
O:
	if aZ == 0 {
		i = l0
		ad = l1
		j = b
		az = c
		o = aY
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dt {
		i = l0
		ad = l1
		j = b
		az = c
		o = aY
		goto e
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = du
	if du == 0 {
		gW = l0
		gX = l1
		gY = b
		gZ = c
		g0 = aY
		g1 = aZ
		goto Y
	}
	i = l0
	ad = l1
	j = b
	az = c
	o = aY
	goto e
br:
	cb = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dz {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dz + 1
bG:
	dA = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dA {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = dA + 1
bH:
	dB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dB {
		goto at
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dC
	if dC != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
at:
	aF = cc
	a1 = cb
	dD = b
	dE = 1
	goto bs
bt:
	hZ = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[124])))
	af = m.Env.X_PyType_Lookup(m, dJ, dK)
	a = m.M
	if af == 0 {
		goto bh
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(h0)+136))
	if dL != 0 {
		goto bI
	}
	dM = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dM {
		R = af
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dM + 1
	R = af
au:
	h1 = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[125])))
	ag = m.Env.X_PyType_Lookup(m, dO, dP)
	a = m.M
	if ag == 0 {
		goto bi
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+136))
	if dR != 0 {
		goto bJ
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dS {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dS + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	ah = ag
	dT = dQ
bL:
	h3 = m.G32
	if dT == h3 {
		goto bM
	}
	a2 = ah
	aH = 0
	dY = b + 4
	dZ = -2147483648
bN:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	a3 = Fn6235(m, a2, dY, dZ, cf)
	a = m.M
	if aH == cf {
		goto P
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < d0 {
		goto P
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = d1
	if d1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
P:
	d2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < d2 {
		goto av
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = d3
	if d3 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
av:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d4
	if a3 == d4 {
		aj = R
		goto l
	}
	d5 = Fn6701(m, l0, a3, b+44)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < d6 {
		goto aw
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = d7
	if d7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aw:
	if d5 == 1 {
		goto bO
	}
	if d5 != 0 {
		aj = R
		goto l
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	v = h4
	a4 = h5
	h = R
	goto J
bI:
	dN = m.T0[dL].(func(*base.Module, int32, int32, int32) int32)(m, af, aG, dJ)
	a = m.M
	if dN == 0 {
		goto k
	}
	R = dN
	goto au
bJ:
	bt = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, ag, aG, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt
	if bt == 0 {
		aj = R
		goto l
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ah = bt
	dT = h2
	goto bL
bM:
	bu = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dU {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dU + 1
bP:
	dV = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dV {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dV + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	dW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dW {
		goto ax
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dX
	if dX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ax:
	a2 = bu
	aH = ce
	dY = b
	dZ = 1
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aG
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aV = b
	goto h
bl:
	ec = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ec {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ec + 1
bR:
	ci = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ed {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = ed + 1
bS:
	h8 = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	k = ci
	l = ai
	n = h8
	goto bm
bo:
	ic = m.Env.PyObject_GetAttr(m, cj, ef)
	a = m.M
	aI = ic
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	a5 = m.Env.PyObject_VectorcallMethod(m, ie, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a5
	eh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eh {
		goto ay
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ei
	if ei != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ay:
	ej = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ej {
		goto az
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ek
	if ek != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
az:
	if a5 == 0 {
		q = k
		r = l
		s = h
		t = n
		u = 3000
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < el {
		goto aA
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = em
	if em != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aA:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = en
	eo = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[113])))
	ck = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[127])))
	ih = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, ig, ck, ih)
	a = m.M
	if a6 == en {
		goto bT
	}
	ep = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ep {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ep + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a6
	a7 = a6
	goto ai
bT:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto aB
	}
	ii = m.G20
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = m.Env.PyErr_GivenExceptionMatches(m, eq, ij)
	a = m.M
	if ik != 0 {
		goto bV
	}
	q = k
	r = l
	s = h
	t = n
	u = 3001
	goto b
aB:
	cl = Fn6258(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cl
	if cl != 0 {
		a7 = cl
		goto ai
	}
	q = k
	r = l
	s = h
	t = n
	u = 3001
	goto b
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
a9:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto bW
	}
	ir = m.G20
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_GivenExceptionMatches(m, ev, is)
	a = m.M
	if it == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	ew = Fn6258(m, cn)
	a = m.M
	if ew == 0 {
		goto ag
	}
	w = ew
	goto aj
aC:
	if 1073741823 < co {
		S = bw
		goto H
	}
	eE = co + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eE
	if eE != 0 {
		S = bw
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	S = bw
	goto H
al:
	eD = m.Env.PySequence_List(m, p)
	a = m.M
	if eD == 0 {
		cF = a7
		cG = k
		cH = l
		cI = h
		cJ = n
		cK = eA
		cL = w
		cM = bv
		goto G
	}
	iz = *(*int32)(unsafe.Add(a, uint32(p)))
	co = iz
	bw = eD
	goto aC
bb:
	eC = eB + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = eC
	co = eC
	bw = p
	goto aC
bc:
	cp = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eF {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = eF + 1
bX:
	eG = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eG {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eG + 1
bY:
	eH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eH {
		goto aD
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eI
	if eI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aD:
	aK = cp
	eJ = 1
	eK = b
	ak = cq
	goto bd
bZ:
	fk = Fn6701(m, l0, aN, b+44)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fl {
		goto aE
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fm
	if fm != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	if fk == 1 {
		goto b0
	}
	if fk == 0 {
		goto b1
	}
	q = k
	r = l
	s = h
	t = n
	u = 3001
	goto b
bg:
	iE = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[128])))
	ct = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iF = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(iF)+72))
	if e0 == 0 {
		goto b2
	}
	iG = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, ct, eZ)
	a = m.M
	am = iG
b3:
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if am != 0 {
		goto b4
	}
	bx = 0
	bB = T
	bC = 3004
	bD = bx
	bE = al
	bF = bx
	bG = bx
	bH = bx
	goto ap
b2:
	iH = m.Env.PyObject_GetAttr(m, ct, eZ)
	a = m.M
	am = iH
	goto b3
b4:
	iI = *(*int32)(unsafe.Add(a, uint32(T)+4))
	iJ = m.G32
	if iI == iJ {
		goto b5
	}
	U = T
	aM = 0
	by = b | ea
	bz = -2147483648
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	iK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iK
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	iL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	iN = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = iN
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iM
	iO = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	if V != 0 {
		goto b6
	}
	ff = U
	fg = am
	fh = al
	fi = aM
b7:
	fj = 0
	bB = ff
	bC = 3001
	bD = fg
	bE = fh
	bF = fi
	bG = fj
	bH = fj
	goto ap
b5:
	aL = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(T)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e1 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = e1 + 1
b8:
	e2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e2 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = e2 + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aL
	cu = 1
	e3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e3 {
		U = aL
		aM = ba
		by = b
		bz = cu
		goto Q
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e4
	if e4 != 0 {
		U = aL
		aM = ba
		by = b
		bz = cu
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	U = aL
	aM = ba
	by = b
	bz = cu
	goto Q
b6:
	e5 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e5 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = e5 + 1
ca:
	aN = m.Env.PyObject_Vectorcall(m, U, by, bz, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	Fn6160(m, aM)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e6 {
		goto aF
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e7
	if e7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aF:
	e8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e8 {
		goto aG
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e9
	if e9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aG:
	fa = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fa {
		goto aH
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fb
	if fb != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aH:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fd {
		goto aI
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fe
	if fe != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aI:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bA
	if aN != 0 {
		goto bZ
	}
	ff = fc
	fg = bA
	fh = bA
	fi = bA
	goto b7
b1:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fn = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < fn {
		goto aJ
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = fo
	if fo != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	x = k
	y = l
	z = h
	A = n
	goto ah
b0:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	aV = b
	goto h
a3:
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr == 0 {
		goto cb
	}
	iR = m.G20
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, fr, iS)
	a = m.M
	if iT == 0 {
		q = x
		r = y
		s = z
		t = A
		u = cw
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	cy = Fn6258(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cy
	if cy == 0 {
		q = x
		r = y
		s = z
		t = A
		u = cw
		goto b
	}
	an = cy
	goto a5
a8:
	fy = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fy {
		goto aK
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fz
	if fz != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aK:
	fA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fA {
		goto aL
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fB
	if fB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bI
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fC
	iX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+8))
	if iY == fC {
		goto cc
	}
	aO = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO
	cB = 3011
	if aO == 0 {
		q = x
		r = y
		s = z
		t = A
		u = cB
		goto b
	}
	fD = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[113])))
	cC = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[130])))
	i0 = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, iZ, cC, i0)
	a = m.M
	if bc == 0 {
		goto cd
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fE {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fE + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bc
	aP = bc
cf:
	fG = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i5 = m.Env.PyDict_SetItem(m, aO, aP, i4)
	a = m.M
	if fG <= i5 {
		goto cg
	}
	fV = aP
	fW = x
	fX = y
	fY = z
	fZ = A
	f0 = 3011
	f1 = fG
	goto af
m:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bJ == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fM = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fM {
		goto R
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fN
	if fN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	i6 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[120])))
	if fO == 0 {
		goto ch
	}
	fP = m.G1
	fQ = fO + -1
	*(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[120]))) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(fP+958836+fQ<<2)+uint32(_consts[121])))
	m.Env.X_Py_NewReference(m, fR)
	a = m.M
	bK = fR
ci:
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = X
	m.Env.PyObject_GC_Track(m, bK)
	a = m.M
	F = b
	G = bK
	goto c
cc:
	fJ = m.G5
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < fK {
		X = fJ
		goto m
	}
	fL = m.G5
	*(*int32)(unsafe.Add(a, uint32(fL))) = fK + 1
	X = fL
	goto m
cd:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF == 0 {
		goto aM
	}
	i1 = m.G20
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = m.Env.PyErr_GivenExceptionMatches(m, fF, i2)
	a = m.M
	if i3 != 0 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	q = x
	r = y
	s = z
	t = A
	u = cB
	goto b
aM:
	cD = Fn6258(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cD
	if cD == 0 {
		q = x
		r = y
		s = z
		t = A
		u = cB
		goto b
	}
	aP = cD
	goto cf
cj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
cg:
	fH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fH {
		X = aO
		goto m
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fI
	if fI != 0 {
		X = aO
		goto m
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	X = aO
	goto m
ch:
	i7 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[122])))
	fS = m.Env.X_PyObject_GC_New(m, i8)
	a = m.M
	if fS != 0 {
		bK = fS
		goto ci
	}
	cE = 0
	fT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fT {
		F = b
		G = cE
		goto c
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fU
	if fU != 0 {
		F = b
		G = cE
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	F = b
	G = cE
	goto c
a1:
	je = m.G1
	jf = m.Env.Py_EnterRecursiveCall(m, je+14230)
	a = m.M
	if jf != 0 {
		goto aN
	}
	gm = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, B, aQ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gm != 0 {
		ay = gm
		goto ab
	}
	jg = m.Env.PyErr_Occurred(m)
	a = m.M
	if jg != 0 {
		goto aN
	}
	jh = m.G1
	ji = m.G24
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	m.Env.PyErr_SetString(m, jj, jh+53042)
	a = m.M
aN:
	ay = 0
	goto ab
a2:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gw
	jl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = jl
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = I
	jm = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = jm
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gw
	jn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jn
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	aV = b
	goto h
aZ:
	js = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	cU = js
	goto a0
aW:
	jA = m.G1
	jB = m.Env.Py_EnterRecursiveCall(m, jA+14230)
	a = m.M
	if jB != 0 {
		goto aO
	}
	g4 = m.T0[g3].(func(*base.Module, int32, int32, int32) int32)(m, o, g2, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if g4 != 0 {
		aA = g4
		goto V
	}
	jC = m.Env.PyErr_Occurred(m)
	a = m.M
	if jC != 0 {
		goto aO
	}
	jD = m.G1
	jE = m.G24
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	m.Env.PyErr_SetString(m, jF, jD+53042)
	a = m.M
aO:
	aA = 0
	goto V
aX:
	*(*int64)(unsafe.Add(a, uint32(az)+28)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bV == 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	hc = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hc {
		goto S
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hd
	if hd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 6
	aV = j
	goto h
}
func Fn12100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g6, b, c5, g7, ba, c6, bZ, c7, b0, c8, g8, g9, b1, c9, b2, da int32
	var bb, ha, hb, hc, hd, he, db, b3, b4, dc, hf, dd, de, b5, ab, ac int32
	var hg, hh, hi, hj, df, hk, i, F, hl, hm, hn, dg, dh, di, aF, dj int32
	var u, ho, dk, hp, hq, hr, hs, aG, b6, dl, dm, ht, dn, do, hu, hv int32
	var hw, hx, hy, dp, hz, dq, hA, aH, dr, hB, ds, dt, aI, du, dv, hC int32
	var hD, dw, dx, dy, hE, b7, hF, aJ, dz, hG, dA, dB, hH, hI, hJ, b8 int32
	var hK, aK, b9, dC, hL, hM, ca, hN, hO, y, dD, dE, hP, hQ, dF, ad int32
	var dG, dH, dI, dJ, hR, hS, hT, U, dK, dL, f, dM, hU, cb, hV, aL int32
	var dN, dO, hW, hX, hY, dP, G, hZ, dQ, h0, dR, h1, h2, H, V, dS int32
	var dT, h3, h4, cc, cd, dU, dV, dW, dX, dY, aM, ae, dZ, c, d0, d1 int32
	var d2, d3, ce, h5, h6, h7, h8, d4, d5, d6, W, h9, ia, ib, d7, d8 int32
	var d9, bc, cf, ic, id, ie, ea, eb, ig, ih, z, ec, ed, ee, ef, ii int32
	var ij, cg, eg, eh, ch, ei, ej, ek, X, el, af, ik, il, t, em, en int32
	var eo, im, in, ep, eq, bd, er, io, ci, be, es, ip, et, cj, eu, ev int32
	var aN, iq, ir, is, it, ck, ew, ex, ey, iu, iv, iw, bf, ez, bg, eA int32
	var cl, eB, eC, eD, cm, eE, aO, aP, aQ, eF, eG, v, eH, eI, ix, iy int32
	var bh, ag, eJ, iz, ah, iA, aR, eK, iB, iC, bi, eL, eM, eN, eO, eP int32
	var eQ, d, g, e, iD, eR, iE, iF, iG, iH, aS, cn, eS, eT, iI, eU int32
	var iJ, iK, iL, iM, iN, eV, iO, eW, iP, aT, eX, iQ, eY, iR, iS, co int32
	var eZ, iT, e0, iU, e1, iV, iW, Y, e2, iX, iY, e3, e4, e5, iZ, cp int32
	var e6, i0, i1, bj, e7, e8, i2, cq, e9, i3, i4, bk, fa, fb, fc, j int32
	var i5, fd, fe, i6, i7, i8, aU, cr, ff, fg, i9, fh, ja, jb, jc, jd int32
	var je, fi, jf, fj, jg, aV, fk, jh, fl, fm, bl, ji, fn, jj, fo, jk int32
	var jl, cs, Z, jm, fp, jn, fq, jo, jp, aa, jq, jr, bm, fr, fs, w int32
	var h, js, jt, ju, jv, ft, fu, jw, jx, ai, fv, jy, jz, aj, fw, fx int32
	var bn, ct, fy, fz, fA, fB, B, jA, jB, jC, jD, fC, fD, jE, jF, bo int32
	var fE, fF, k, jG, jH, fG, fH, C, cu, jI, fI, jJ, jK, jL, jM, jN int32
	var jO, jP, jQ, jR, jS, jT, bp, A, cv, jU, fJ, jV, jW, jX, jY, jZ int32
	var j0, j1, j2, j3, j4, j5, bq, fK, D, cw, j6, fL, j7, j8, j9, ka int32
	var kb, kc, kd, ke, kf, kg, kh, br, cx, cy, cz, cA, cB, cC, I, cD int32
	var ki, fM, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, bs, J, ku int32
	var kv, fN, fO, kw, kx, ky, kz, bt, bu, bv, bw, fP, fQ, ak, fR, fS int32
	var fT, fU, fV, fW, fX, fY, bx, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, cE, f9, ga, gb, gc, gd, ge, gf, cF, cG, cH, gg, gh, kA, kB int32
	var kC, kD, kE, cI, cJ, cK, cL, cM, x, cN, cO, al, cP, cQ, gi, gj int32
	var gk, gl, cR, gm, gn, gp, gq, cS, am, by, E, gr, gs, aW, an, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, gt, gu, bz, bA, bB, ao, bC int32
	var bD, bE, bF, bG, bH, bI, gv, gw, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, gx, gy, ap, aq int32
	var ar, as, at, L, au, av, aw, gz, gA, ax, a7, ay, az, aA, aB, aC int32
	var aD, aE, gB, gC, gD, gE, c3, c4, gF, gG, gH, bT, l, n, o, p int32
	var q, r, s, gI, N, O, P, Q, R, S, T, gJ, gK, gL, gM, gN int32
	var gO, gP, gQ, gR, gS, gT, gU, gV, gW, K, bU, gX, gY, bV, gZ, g0 int32
	var a8, bW, kF, kG, kH, bX, g1, g2, bY, g3, g4, g5, a9 int32
	var kI int64
	_, _, _, _, _ = hc, it, iw, kE, kH
	g6 = m.G0
	b = g6 - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	c5 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g7
	kI = *(*int64)(unsafe.Add(a, uint32(c5)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kI
	if l3 == 0 {
		goto O
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba < 0 {
		goto f
	}
	if ba == 0 {
		goto O
	}
	c6 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aT
	case 1:
		goto P
	case 2:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb + 87314
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bb + 29262
	ha = m.G16
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_Format(m, hb, bb+106450, b+48)
	a = m.M
g:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bY == 0 {
		goto q
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < g3 {
		goto q
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = g4
	if g4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
q:
	g5 = m.G1
	Fn11792(m, g5+87261, 613, g5+1278)
	a = m.M
	a9 = 0
h:
	m.G0 = b + 144
	return a9
f:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bX == 0 {
		goto g
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < g1 {
		goto g
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = g2
	if g2 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	bW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW + 87314
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bW + 29262
	kF = m.G16
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_Format(m, kG, bW+106450, b+80)
	a = m.M
	goto f
aW:
	a8 = ab + 2
	goto b
aX:
	a8 = ab + 3
	goto b
i:
	hk = m.G26
	i = *(*int32)(unsafe.Add(a, uint32(b)+104))
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if hk == F {
		goto Q
	}
	hl = m.G14
	if F == hl {
		goto Q
	}
	hm = m.G5
	if F != hm {
		goto aY
	}
Q:
	hn = m.G26
	di = base.B2i32(F == hn)
aZ:
	if di == 0 {
		goto a0
	}
	aF = 0
	dj = 1
	u = Fn12074(m, F, -1, dj)
	a = m.M
	if u == aF {
		dn = aF
		goto R
	}
	ho = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[133])))
	if u == dk {
		aI = dj
		goto j
	}
	hp = m.G5
	if u == hp {
		aI = 0
		goto j
	}
	hq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hr = m.G33
	if hq != hr {
		goto a1
	}
	hs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hs != 1 {
		goto a2
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	b6 = aG & 32
	dl = int32(uint32(aG)>>2) & 7
	if dl == 1 {
		goto a3
	}
	if dl != 2 {
		goto a4
	}
	if b6 == 0 {
		goto a5
	}
	if aG&64 != 0 {
		goto a6
	}
	dm = 28
a7:
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(u+dm))))
	aH = ht
k:
	if aH == 115 {
		aI = 1
		goto j
	}
a2:
	aI = 0
j:
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < du {
		goto S
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dv
	if dv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	if aI == 0 {
		goto a8
	}
a0:
	hC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hD = m.G33
	if hC != hD {
		goto a9
	}
	dw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dw {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dw + 1
ba:
	am = i
bb:
	by = m.Env.PyObject_Format(m, am, F)
	a = m.M
	if by != 0 {
		goto bc
	}
	E = 0
	aW = E
	an = am
	aX = E
	aY = E
	aZ = E
	a0 = 628
	a1 = E
	a2 = E
	a3 = E
	a4 = E
	a5 = E
	a6 = E
r:
	gt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gt {
		goto T
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gu
	if gu != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
T:
	if aZ == 0 {
		cT = a5
		cU = aX
		cV = aW
		cW = aY
		cX = a4
		cY = a0
		cZ = a1
		c0 = a2
		c1 = a6
		c2 = a3
		goto bd
	}
	bz = aW
	bA = aX
	bB = aY
	ao = aZ
	bC = a0
	bD = a1
	bE = a2
	bF = a3
	bG = a4
	bH = a5
	bI = a6
s:
	gv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gv {
		goto U
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gw
	if gw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
U:
	cT = bH
	cU = bA
	cV = bz
	cW = bB
	cX = bG
	cY = bC
	cZ = bD
	c0 = bE
	c1 = bI
	c2 = bF
bd:
	if cW == 0 {
		ap = cT
		aq = cU
		ar = cV
		as = cX
		at = cY
		L = cZ
		au = c0
		av = c1
		aw = c2
		goto l
	}
	bJ = cT
	bK = cU
	bL = cV
	bM = cW
	bN = cX
	bO = cY
	bP = cZ
	bQ = c0
	bR = c1
	bS = c2
be:
	gx = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gx {
		ap = bJ
		aq = bK
		ar = bL
		as = bN
		at = bO
		L = bP
		au = bQ
		av = bR
		aw = bS
		goto l
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gy
	if gy != 0 {
		ap = bJ
		aq = bK
		ar = bL
		as = bN
		at = bO
		L = bP
		au = bQ
		av = bR
		aw = bS
		goto l
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	ap = bJ
	aq = bK
	ar = bL
	as = bN
	at = bO
	L = bP
	au = bQ
	av = bR
	aw = bS
l:
	if L == 0 {
		goto t
	}
	gz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gz {
		goto t
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gA
	if gA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	if aq != 0 {
		goto bf
	}
	l = ap
	n = ar
	o = aw
	p = as
	q = at
	r = au
	s = av
a:
	gI = m.G1
	Fn11792(m, gI+87261, q, gI+1278)
	a = m.M
	N = l
	O = 0
	P = n
	Q = o
	R = p
	S = r
	T = s
m:
	if S == 0 {
		goto u
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gJ {
		goto u
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gK
	if gK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	if P == 0 {
		goto v
	}
	gL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gL {
		goto v
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gM
	if gM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	if T == 0 {
		goto w
	}
	gN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gN {
		goto w
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gO
	if gO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	if N == 0 {
		goto x
	}
	gP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gP {
		goto x
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gQ
	if gQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
x:
	if R == 0 {
		goto y
	}
	gR = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gR {
		goto y
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gS
	if gS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	if Q == 0 {
		K = O
		goto c
	}
	gT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gT {
		K = O
		goto c
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gU
	if gU != 0 {
		K = O
		goto c
	}
	gV = O
	gW = Q
bg:
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
	K = gV
c:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bU == 0 {
		goto z
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gX {
		goto z
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gY
	if gY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
z:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bV == 0 {
		a9 = K
		goto h
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gZ {
		a9 = K
		goto h
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = g0
	if g0 != 0 {
		a9 = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	a9 = K
	goto h
V:
	db = (2 - l2) & 3
	if db == 0 {
		b5 = l2
		goto bh
	}
	b3 = l2
	b4 = b + 104 + l2<<2
	dc = db
bi:
	hf = *(*int32)(unsafe.Add(a, uint32(b4)))
	if hf == 0 {
		a8 = b3
		goto b
	}
	dd = b3 + 1
	de = dc + -1
	if de != 0 {
		b3 = dd
		b4 = b4 + 4
		dc = de
		goto bi
	}
	b5 = dd
bh:
	if uint32(l2+1) < 3 {
		goto i
	}
	ab = b5
	ac = b + 104 + b5<<2
bj:
	hg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if hg == 0 {
		a8 = ab
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if hh != 0 {
		goto bk
	}
	a8 = ab + 1
	goto b
aT:
	hd = m.G1
	he = Fn11978(m, l3, c6, b+112, b+104, l2, ba, hd+87314)
	a = m.M
	if he < 0 {
		goto f
	}
	goto V
O:
	if l2 != 2 {
		goto aV
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c9 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < c9 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = c9 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	da = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < da {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = da + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	goto i
P:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c8 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < c8 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = c8 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b0
	g8 = m.G1
	g9 = Fn11978(m, l3, c6, b+112, b+104, l2, ba, g8+87314)
	a = m.M
	if g9 < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto V
aU:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < c7 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = c7 + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	goto P
bk:
	hi = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	if hi == 0 {
		goto aW
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	if hj == 0 {
		goto aX
	}
	df = ab + 4
	if df != 2 {
		ab = df
		ac = ac + 16
		goto bj
	}
	goto i
W:
	bT = 0
	l = bT
	n = bT
	o = gF
	p = gG
	q = gH
	r = bT
	s = bT
	goto a
A:
	gF = c3
	gG = 0
	gH = c4
	goto W
B:
	gB = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gB {
		goto X
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gC
	if gC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
X:
	if aD == 0 {
		l = ax
		n = ay
		o = az
		p = aA
		q = aB
		r = aC
		s = aE
		goto a
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gD {
		l = ax
		n = ay
		o = az
		p = aA
		q = aB
		r = aC
		s = aE
		goto a
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gE
	if gE != 0 {
		l = ax
		n = ay
		o = az
		p = aA
		q = aB
		r = aC
		s = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	l = ax
	n = ay
	o = az
	p = aA
	q = aB
	r = aC
	s = aE
	goto a
Y:
	c3 = aF
	c4 = 632
	goto A
Z:
	cS = 0
	l = cS
	n = cS
	o = gm
	p = gn
	q = gp
	r = gq
	s = cS
	goto a
C:
	gm = cR
	gn = 0
	gp = 636
	gq = f
	goto Z
aa:
	gl = 0
	l = gl
	n = c
	o = gi
	p = gj
	q = gk
	r = f
	s = gl
	goto a
D:
	gi = cP
	gj = 0
	gk = cQ
	goto aa
E:
	al = 0
	bz = c
	bA = al
	bB = cN
	ao = t
	bC = cO
	bD = al
	bE = f
	bF = al
	bG = al
	bH = al
	bI = al
	goto s
ab:
	x = 0
	if cJ == x {
		ap = x
		aq = x
		ar = cI
		as = x
		at = cK
		L = cL
		au = cM
		av = x
		aw = x
		goto l
	}
	aW = cI
	an = cJ
	aX = x
	aY = x
	aZ = x
	a0 = cK
	a1 = cL
	a2 = cM
	a3 = x
	a4 = x
	a5 = x
	a6 = x
	goto r
a8:
	dy = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[134])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[135])))
	hF = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, hE, b7, hF)
	a = m.M
	if aJ == 0 {
		goto bp
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if dz < 1073741824 {
		goto bq
	}
	hG = m.G5
	if aJ == hG {
		goto F
	}
	f = 0
d:
	dM = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[134])))
	cb = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[135])))
	hV = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, hU, cb, hV)
	a = m.M
	if aL == 0 {
		goto br
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dN {
		G = aL
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dN + 1
	G = aL
ac:
	hZ = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[136])))
	h0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(h0)+72))
	if dR == 0 {
		goto bs
	}
	h1 = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, G, dQ)
	a = m.M
	H = h1
bt:
	if H != 0 {
		goto bu
	}
	V = 0
	bJ = V
	bK = V
	bL = V
	bM = G
	bN = V
	bO = 636
	bP = V
	bQ = f
	bR = V
	bS = V
	goto be
a1:
	dr = 0
	hB = m.Env.PyObject_RichCompare(m, u, dk, int32(2))
	a = m.M
	ds = Fn12007(m, hB)
	a = m.M
	if dr <= ds {
		aI = ds
		goto j
	}
	dt = 0
	cI = dt
	cJ = u
	cK = 627
	cL = dr
	cM = dt
	goto ab
a4:
	if b6 == 0 {
		goto bv
	}
	if aG&64 != 0 {
		goto bw
	}
	dp = 28
bx:
	dq = u + dp
by:
	hA = *(*int32)(unsafe.Add(a, uint32(dq)))
	aH = hA
	goto k
a5:
	hx = *(*int32)(unsafe.Add(a, uint32(u)+28))
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(hx))))
	aH = hy
	goto k
a3:
	if b6 == 0 {
		goto bz
	}
	if aG&64 != 0 {
		goto bA
	}
	do = 28
bB:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(u+do))))
	aH = hu
	goto k
R:
	c3 = dn
	c4 = 627
	goto A
aY:
	dg = 0
	dh = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if dh < dg {
		dn = dg
		goto R
	}
	di = dh
	goto aZ
a6:
	dm = 20
	goto a7
bz:
	hv = *(*int32)(unsafe.Add(a, uint32(u)+28))
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(hv))))
	aH = hw
	goto k
bA:
	do = 20
	goto bB
bv:
	hz = *(*int32)(unsafe.Add(a, uint32(u)+28))
	dq = hz
	goto by
bw:
	dp = 20
	goto bx
a9:
	dx = m.Env.PyObject_Str(m, i)
	a = m.M
	if dx != 0 {
		am = dx
		goto bb
	}
	c3 = 0
	c4 = 628
	goto A
F:
	ca = 0
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[137])))
	y = Fn11779(m, hO, ca, ca)
	a = m.M
	if y != 0 {
		goto bC
	}
	gF = 0
	gG = ca
	gH = 633
	goto W
ad:
	if 1073741823 < b9 {
		goto ae
	}
	dC = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dC
	if dC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	hL = m.G5
	if aK == hL {
		goto F
	}
	f = 0
	goto d
bp:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto bD
	}
	hH = m.G20
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_GivenExceptionMatches(m, dB, hI)
	a = m.M
	if hJ == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	b8 = Fn11799(m, b7)
	a = m.M
	if b8 == 0 {
		goto Y
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b8)))
	aK = b8
	b9 = hK
	goto ad
bq:
	dA = dz + 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dA
	aK = aJ
	b9 = dA
	goto ad
ae:
	hM = m.G5
	if aK == hM {
		goto F
	}
	f = 0
	goto d
bC:
	dD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dD {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dD + 1
bE:
	dE = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	dF = 0
	ad = m.Env.PyObject_VectorcallMethod(m, hQ, b+112, int32(-2147483646), dF)
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dG {
		goto af
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dH
	if dH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	if ad == 0 {
		gm = 0
		gn = dF
		gp = 634
		gq = y
		goto Z
	}
	dI = 0
	dJ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[134])))
	hS = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[135])))
	hT = m.Env.PyDict_SetItem(m, hR, hS, ad)
	a = m.M
	if !(dI <= hT) {
		U = 0
		bz = U
		bA = U
		bB = dI
		ao = ad
		bC = 634
		bD = U
		bE = y
		bF = U
		bG = U
		bH = U
		bI = U
		goto s
	}
	dK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dK {
		f = y
		goto d
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dL
	if dL != 0 {
		f = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	f = y
	goto d
br:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto bF
	}
	hW = m.G20
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_GivenExceptionMatches(m, dO, hX)
	a = m.M
	if hY == 0 {
		cR = aF
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	dP = Fn11799(m, cb)
	a = m.M
	if dP == 0 {
		cR = aF
		goto C
	}
	G = dP
	goto ac
bs:
	h2 = m.Env.PyObject_GetAttr(m, G, dQ)
	a = m.M
	H = h2
	goto bt
bu:
	dS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dS {
		goto ag
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dT
	if dT != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ag:
	h3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	h4 = m.G32
	if h3 == h4 {
		goto bG
	}
	dY = b + 116
	aM = H
	ae = 0
	dZ = -2147483647
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	c = Fn11785(m, aM, dY, dZ)
	a = m.M
	if ae == 0 {
		goto G
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d0 {
		goto G
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d1
	if d1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	d2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < d2 {
		goto ah
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = d3
	if d3 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ah:
	ce = 0
	if c == ce {
		cR = ce
		goto C
	}
	h5 = m.G26
	if c == h5 {
		goto ai
	}
	h6 = m.G14
	if c == h6 {
		goto ai
	}
	h7 = m.G5
	if c != h7 {
		goto bI
	}
ai:
	h8 = m.G26
	d6 = base.B2i32(c == h8)
bJ:
	if d6 != 0 {
		goto bK
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if W != 0 {
		goto bL
	}
	h9 = m.G1
	ia = m.G6
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	m.Env.PyErr_SetString(m, ib, h9+52889)
	a = m.M
	cP = ce
	cQ = 638
	goto D
bG:
	cc = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dU {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dU + 1
bM:
	dV = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dV {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dV + 1
bN:
	dW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dW {
		goto aj
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dX
	if dX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aj:
	dY = b + 112
	aM = cc
	ae = cd
	dZ = 2
	goto bH
bI:
	d4 = 0
	d5 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if d4 <= d5 {
		d6 = d5
		goto bJ
	}
	gi = 0
	gj = d4
	gk = 637
	goto aa
bK:
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < el {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = el + 1
bO:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	t = m.Env.PyObject_VectorcallMethod(m, il, b+112, int32(-2147483647), af)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < em {
		goto ak
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = en
	if en != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	if t != 0 {
		goto bP
	}
	cP = af
	cQ = 640
	goto D
bL:
	d7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d7 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = d7 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	d8 = b + 116
	d9 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[141])))
	cf = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[142])))
	if cf != ic {
		goto bR
	}
	ea = 24
bS:
	eb = *(*int32)(unsafe.Add(a, uint32(bc+ea)))
	if eb == 0 {
		goto al
	}
	ig = m.T0[eb].(func(*base.Module, int32, int32, int32, int32) int32)(m, bc, d8, -2147483646, 0)
	a = m.M
	z = ig
bT:
	ec = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ec {
		goto am
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ed
	if ed != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
am:
	ee = 638
	if z != 0 {
		goto bU
	}
	cP = 0
	cQ = ee
	goto D
al:
	ih = m.Env.PyObject_VectorcallDict(m, bc, d8, int32(-2147483646), int32(0))
	a = m.M
	z = ih
	goto bT
bR:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+85)))
	if id&8 == 0 {
		goto al
	}
	ie = *(*int32)(unsafe.Add(a, uint32(cf)+28))
	ea = ie
	goto bS
bU:
	ef = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ef {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ef + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	cg = 0
	eg = m.Env.PyObject_VectorcallMethod(m, ij, b+112, int32(-2147483646), cg)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eh {
		goto H
	}
	ch = eh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ch
	if ch != 0 {
		ej = ch
		goto bW
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ei {
		goto H
	}
	ej = ei
bW:
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ek
	if ek != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	X = 0
	if eg == X {
		l = X
		n = c
		o = cg
		p = X
		q = ee
		r = f
		s = X
		goto a
	}
	N = X
	O = eg
	P = c
	Q = cg
	R = X
	S = f
	T = X
	goto m
bP:
	eo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	im = m.G13
	if eo == im {
		goto bX
	}
	in = m.G11
	if eo != in {
		goto bY
	}
	ep = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ep != 3 {
		aN = ep
		goto an
	}
	eq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(eq)))
	er = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < er {
		ci = eq
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = er + 1
	io = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ci = io
bZ:
	be = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	es = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < es {
		et = ci
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = es + 1
	ip = *(*int32)(unsafe.Add(a, uint32(t)+12))
	et = ip
b0:
	cj = *(*int32)(unsafe.Add(a, uint32(et)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(cj)))
	if eu <= 1073741823 {
		eC = be
		eD = eu
		cm = cj
		eE = bd
		goto ao
	}
	aO = be
	aP = cj
	aQ = bd
ap:
	eF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eF {
		d = aO
		g = aP
		e = aQ
		goto n
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eG
	if eG == 0 {
		eN = aO
		eO = t
		eP = aP
		eQ = aQ
		goto aq
	}
	d = aO
	g = aP
	e = aQ
n:
	iD = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[144])))
	if g == eR {
		goto ar
	}
	iE = m.G5
	if g == iE {
		goto b1
	}
	iF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iG = m.G33
	if iF != iG {
		goto b2
	}
	iH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if iH != 1 {
		goto b3
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cn = aS & 32
	eS = int32(uint32(aS)>>2) & 7
	if eS == 1 {
		goto b4
	}
	if eS != 2 {
		goto b5
	}
	if cn == 0 {
		goto b6
	}
	if aS&64 != 0 {
		goto b7
	}
	eT = 28
b8:
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(g+eT))))
	aT = iI
o:
	if aT == 110 {
		eX = 2
		goto b9
	}
b3:
	eX = 3
b9:
	eZ = base.B2i32(2 == eX)
ca:
	if eZ != 0 {
		goto ar
	}
	j = g
e:
	i5 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[145])))
	if j == fd {
		bl = j
		goto as
	}
	fe = m.G5
	if j == fe {
		Z = fe
		goto I
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i7 = m.G33
	if i6 != i7 {
		goto cb
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if i8 != 1 {
		goto cc
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cr = aU & 32
	ff = int32(uint32(aU)>>2) & 7
	if ff == 1 {
		goto cd
	}
	if ff != 2 {
		goto ce
	}
	if cr == 0 {
		goto cf
	}
	if aU&64 != 0 {
		goto cg
	}
	fg = 28
ch:
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(j+fg))))
	aV = i9
p:
	if aV == 98 {
		fk = 2
		goto ci
	}
cc:
	fk = 3
ci:
	fm = base.B2i32(2 == fk)
cj:
	if fm == 0 {
		Z = j
		goto I
	}
	bl = j
as:
	ji = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[146])))
	jj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(jj)+72))
	if fo == 0 {
		goto ck
	}
	jk = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, i, fn)
	a = m.M
	cs = jk
cl:
	if cs == 0 {
		goto cm
	}
	w = cs
	h = bl
J:
	js = m.G26
	if d == js {
		goto at
	}
	jt = m.G14
	if d == jt {
		goto at
	}
	ju = m.G5
	if d != ju {
		goto cn
	}
at:
	jv = m.G26
	fu = base.B2i32(d == jv)
co:
	if fu != 0 {
		goto cp
	}
	B = w
K:
	jA = m.G26
	if e == jA {
		goto au
	}
	jB = m.G14
	if e == jB {
		goto au
	}
	jC = m.G5
	if e != jC {
		goto cq
	}
au:
	jD = m.G26
	fD = base.B2i32(e == jD)
cr:
	if fD != 0 {
		goto cs
	}
	k = B
L:
	jG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jH = m.G27
	if jG != jH {
		goto ct
	}
	fG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fG {
		C = i
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fG + 1
	C = i
av:
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jI = m.G33
	if cu != jI {
		goto cu
	}
	fI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fI {
		A = e
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fI + 1
	A = e
aw:
	cv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	jU = m.G33
	if cv != jU {
		goto cv
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fJ {
		D = k
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fJ + 1
	D = k
ax:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j6 = m.G33
	if cw != j6 {
		goto cw
	}
	fL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fL {
		I = d
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fL + 1
	I = d
ay:
	cD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ki = m.G33
	if cD != ki {
		goto cx
	}
	fM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fM {
		J = h
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fM + 1
	J = h
az:
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kv
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	fN = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	fO = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	kw = *(*int32)(unsafe.Add(a, uint32(A)+8))
	kx = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ky = *(*int32)(unsafe.Add(a, uint32(I)+8))
	kz = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bt = 25
	bu = 31
	bv = 2
	bw = 7
	fP = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fQ = *(*int32)(unsafe.Add(a, uint32(J)+16))
	ak = Fn12022(m, b+112, 5, kw+kx+ky+kz+1, fO<<(uint(bt)%32)>>(uint(bu)%32)+int32(uint32(fO)>>(uint(bv)%32))&bw|(fN<<(uint(bt)%32)>>(uint(bu)%32)+int32(uint32(fN)>>(uint(bv)%32))&bw)|(fP<<(uint(bt)%32)>>(uint(bu)%32)+int32(uint32(fP)>>(uint(bv)%32))&bw)|(fQ<<(uint(bt)%32)>>(uint(bu)%32)+int32(uint32(fQ)>>(uint(bv)%32))&bw))
	a = m.M
	if ak == 0 {
		f0 = J
		goto aA
	}
	fR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fR {
		goto aB
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fS
	if fS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aB:
	fT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fT {
		goto aC
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fU
	if fU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aC:
	fV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fV {
		goto aD
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fW
	if fW != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aD:
	fX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fX {
		goto aE
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fY
	if fY != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aE:
	bx = m.Env.PyObject_Format(m, C, ak)
	a = m.M
	if bx != 0 {
		goto cy
	}
	fZ = ak
cz:
	ax = d
	a7 = C
	ay = c
	az = k
	aA = h
	aB = 660
	aC = f
	aD = fZ
	aE = e
	goto B
M:
	gg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gg {
		goto aF
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gh
	if gh != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aF:
	kA = Fn12053(m)
	a = m.M
	if kA != 0 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cG
	kB = m.G1
	kC = m.G34
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	kE = m.Env.PyErr_Format(m, kD, kB+55352, b+32)
	a = m.M
cA:
	cI = c
	cJ = ag
	cK = 640
	cL = cF
	cM = f
	goto ab
aq:
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
	d = eN
	g = eP
	e = eQ
	goto n
cB:
	eH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eH {
		goto aG
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eI
	if eI != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aG:
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(iy)+112))
	ag = m.T0[bh].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ag != 0 {
		goto cC
	}
	eJ = 0
	cF = eJ
	cG = ix + 29262
	cH = eJ
	goto M
aH:
	cN = 0
	cO = 640
	goto E
bY:
	v = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if v != 0 {
		goto cB
	}
	goto aH
ao:
	*(*int32)(unsafe.Add(a, uint32(cm))) = eD + 1
	aO = eC
	aP = cm
	aQ = eE
	goto ap
cD:
	bf = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ez = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ez {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = ez + 1
cE:
	bg = *(*int32)(unsafe.Add(a, uint32(t)+20))
	eA = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eA {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = eA + 1
cF:
	cl = *(*int32)(unsafe.Add(a, uint32(t)+24))
	eB = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741824 <= eB {
		aO = bg
		aP = cl
		aQ = bf
		goto ap
	}
	eC = bg
	eD = eB
	cm = cl
	eE = bf
	goto ao
an:
	if aN < 4 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	iq = m.G1
	ir = m.G34
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_Format(m, is, iq+106534, b)
	a = m.M
	goto aH
bX:
	ev = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ev == 3 {
		goto cD
	}
	aN = ev
	goto an
cG:
	ck = 0
	ew = 640
	if aN < ck {
		cN = ck
		cO = ew
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	ex = m.G1
	if aN == 1 {
		goto cH
	}
	ey = 29262
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ex + ey
	iu = m.G34
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.Env.PyErr_Format(m, iv, ex+55352, b+16)
	a = m.M
	cN = ck
	cO = ew
	goto E
cH:
	ey = 107070
	goto cI
cC:
	iz = m.G1
	ah = m.T0[bh].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if ah == 0 {
		cF = 0
		cG = iz + 107070
		cH = 1
		goto M
	}
	iA = m.G1
	aR = m.T0[bh].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aR == 0 {
		cF = ah
		cG = iA + 29262
		cH = 2
		goto M
	}
	eK = 0
	iB = m.T0[bh].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	iC = Fn12054(m, iB, 3)
	a = m.M
	if !(eK <= iC) {
		bi = 0
		aW = c
		an = ag
		aX = aR
		aY = v
		aZ = bi
		a0 = 640
		a1 = ah
		a2 = f
		a3 = bi
		a4 = bi
		a5 = bi
		a6 = eK
		goto r
	}
	eL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eL {
		d = ah
		g = aR
		e = ag
		goto n
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eM
	if eM != 0 {
		d = ah
		g = aR
		e = ag
		goto n
	}
	eN = ah
	eO = v
	eP = aR
	eQ = ag
	goto aq
aI:
	bz = c
	bA = f9
	bB = ga
	ao = gb
	bC = gd
	bD = ge
	bE = f
	bF = gf
	bG = gc
	bH = d
	bI = e
	goto s
aJ:
	cE = 0
	f9 = cE
	ga = f5
	gb = f6
	gc = f7
	gd = f8
	ge = cE
	gf = cE
	goto aI
I:
	jm = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[146])))
	jn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if fq == 0 {
		goto cJ
	}
	jo = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, i, fp)
	a = m.M
	aa = jo
cK:
	if aa != 0 {
		goto cL
	}
	l = d
	n = c
	o = af
	p = Z
	q = 652
	r = f
	s = e
	goto a
ar:
	iT = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[148])))
	iU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(iU)+72))
	if e1 == 0 {
		goto cM
	}
	iV = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, i, e0)
	a = m.M
	Y = iV
cN:
	if Y != 0 {
		goto cO
	}
	l = d
	n = c
	o = af
	p = g
	q = 644
	r = f
	s = e
	goto a
b1:
	iR = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[145])))
	co = m.G5
	if iS == co {
		bl = co
		goto as
	}
	Z = co
	goto I
b2:
	iQ = m.Env.PyObject_RichCompare(m, g, eR, int32(2))
	a = m.M
	eY = Fn12007(m, iQ)
	a = m.M
	if 0 <= eY {
		eZ = eY
		goto ca
	}
	l = d
	n = c
	o = 0
	p = g
	q = 643
	r = f
	s = e
	goto a
b5:
	if cn == 0 {
		goto cP
	}
	if aS&64 != 0 {
		goto cQ
	}
	eV = 28
cR:
	eW = g + eV
cS:
	iP = *(*int32)(unsafe.Add(a, uint32(eW)))
	aT = iP
	goto o
b6:
	iM = *(*int32)(unsafe.Add(a, uint32(g)+28))
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(iM))))
	aT = iN
	goto o
b4:
	if cn == 0 {
		goto cT
	}
	if aS&64 != 0 {
		goto cU
	}
	eU = 28
cV:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(g+eU))))
	aT = iJ
	goto o
b7:
	eT = 20
	goto b8
cT:
	iK = *(*int32)(unsafe.Add(a, uint32(g)+28))
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(iK))))
	aT = iL
	goto o
cU:
	eU = 20
	goto cV
cP:
	iO = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eW = iO
	goto cS
cQ:
	eV = 20
	goto cR
cM:
	iW = m.Env.PyObject_GetAttr(m, i, e0)
	a = m.M
	Y = iW
	goto cN
cO:
	e2 = 0
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[149])))
	e3 = Fn12011(m, Y, iY, 4)
	a = m.M
	if !(e2 <= e3) {
		f5 = e2
		f6 = Y
		f7 = g
		f8 = 644
		goto aJ
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e4 {
		goto aK
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e5
	if e5 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aK:
	if e3 == 0 {
		goto cW
	}
	iZ = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[145])))
	e6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < e6 {
		bj = cp
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = e6 + 1
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[145])))
	bj = i1
cX:
	e7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e7 {
		j = bj
		goto e
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e8
	if e8 == 0 {
		fc = bj
		goto aL
	}
	j = bj
	goto e
aL:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = fc
	goto e
cW:
	i2 = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[150])))
	e9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < e9 {
		bk = cq
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = e9 + 1
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[150])))
	bk = i4
cY:
	fa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fa {
		j = bk
		goto e
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fb
	if fb != 0 {
		j = bk
		goto e
	}
	fc = bk
	goto aL
cb:
	jh = m.Env.PyObject_RichCompare(m, j, fd, int32(2))
	a = m.M
	fl = Fn12007(m, jh)
	a = m.M
	if 0 <= fl {
		fm = fl
		goto cj
	}
	l = d
	n = c
	o = 0
	p = j
	q = 649
	r = f
	s = e
	goto a
ce:
	if cr == 0 {
		goto cZ
	}
	if aU&64 != 0 {
		goto c0
	}
	fi = 28
c1:
	fj = j + fi
c2:
	jg = *(*int32)(unsafe.Add(a, uint32(fj)))
	aV = jg
	goto p
cf:
	jd = *(*int32)(unsafe.Add(a, uint32(j)+28))
	je = int32(*(*uint16)(unsafe.Add(a, uint32(jd))))
	aV = je
	goto p
cd:
	if cr == 0 {
		goto c3
	}
	if aU&64 != 0 {
		goto c4
	}
	fh = 28
c5:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(j+fh))))
	aV = ja
	goto p
cg:
	fg = 20
	goto ch
c3:
	jb = *(*int32)(unsafe.Add(a, uint32(j)+28))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(jb))))
	aV = jc
	goto p
c4:
	fh = 20
	goto c5
cZ:
	jf = *(*int32)(unsafe.Add(a, uint32(j)+28))
	fj = jf
	goto c2
c0:
	fi = 20
	goto c1
ck:
	jl = m.Env.PyObject_GetAttr(m, i, fn)
	a = m.M
	cs = jl
	goto cl
cm:
	l = d
	n = c
	o = af
	p = bl
	q = 650
	r = f
	s = e
	goto a
cJ:
	jp = m.Env.PyObject_GetAttr(m, i, fp)
	a = m.M
	aa = jp
	goto cK
cL:
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[149])))
	bm = Fn12068(m, aa, jr, 4)
	a = m.M
	if bm == 0 {
		f5 = 0
		f6 = aa
		f7 = Z
		f8 = 652
		goto aJ
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fr {
		w = bm
		h = Z
		goto J
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fs
	if fs != 0 {
		w = bm
		h = Z
		goto J
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	w = bm
	h = Z
	goto J
cn:
	ft = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ft {
		fu = ft
		goto co
	}
	l = d
	n = c
	o = w
	p = h
	q = 654
	r = f
	s = e
	goto a
cy:
	f1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f1 {
		goto aM
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f2
	if f2 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	f3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f3 {
		N = d
		O = bx
		P = c
		Q = k
		R = h
		S = f
		T = e
		goto m
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f4
	if f4 != 0 {
		N = d
		O = bx
		P = c
		Q = k
		R = h
		S = f
		T = e
		goto m
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	N = d
	O = bx
	P = c
	Q = k
	R = h
	S = f
	T = e
	goto m
aA:
	aW = c
	an = I
	aX = C
	aY = f0
	aZ = A
	a0 = 660
	a1 = D
	a2 = f
	a3 = k
	a4 = h
	a5 = d
	a6 = e
	goto r
N:
	f9 = cy
	ga = cz
	gb = cA
	gc = h
	gd = cB
	ge = cC
	gf = cx
	goto aI
cp:
	jw = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[149])))
	ai = Fn12068(m, w, jx, 4)
	a = m.M
	if ai == 0 {
		l = d
		n = c
		o = w
		p = h
		q = 655
		r = f
		s = e
		goto a
	}
	fv = 0
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[151])))
	aj = Fn11790(m, ai, jz, fv)
	a = m.M
	if aj == 0 {
		ax = d
		a7 = ai
		ay = c
		az = w
		aA = h
		aB = 655
		aC = f
		aD = fv
		aE = e
		goto B
	}
	fw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fw {
		goto aN
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fx
	if fx != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aN:
	bn = Fn12020(m, w, aj, 1)
	a = m.M
	if bn == 0 {
		ct = 0
		cx = w
		cy = ct
		cz = ct
		cA = aj
		cB = 655
		cC = ct
		goto N
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fy {
		goto aO
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fz
	if fz != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aO:
	fA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fA {
		B = bn
		goto K
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fB
	if fB != 0 {
		B = bn
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	B = bn
	goto K
cq:
	fC = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= fC {
		fD = fC
		goto cr
	}
	l = d
	n = c
	o = B
	p = h
	q = 657
	r = f
	s = e
	goto a
cs:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[152])))
	bo = Fn12001(m, B, jF, 2, 1)
	a = m.M
	if bo == 0 {
		l = d
		n = c
		o = B
		p = h
		q = 658
		r = f
		s = e
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fE {
		k = bo
		goto L
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fF
	if fF != 0 {
		k = bo
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = bo
	goto L
ct:
	fH = m.Env.PyNumber_Long(m, i)
	a = m.M
	if fH != 0 {
		C = fH
		goto av
	}
	l = d
	n = c
	o = k
	p = h
	q = 660
	r = f
	s = e
	goto a
cu:
	jJ = m.G27
	if cu != jJ {
		goto c6
	}
	jK = m.G27
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+44))
	jM = m.T0[jL].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bp = jM
aP:
	if bp != 0 {
		A = bp
		goto aw
	}
	fZ = 0
	goto cz
c6:
	jN = m.G25
	if cu == jN {
		jO = m.G25
		jP = *(*int32)(unsafe.Add(a, uint32(jO)+44))
		jQ = m.T0[jP].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bp = jQ
		goto aP
	}
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[153])))
	jT = m.Env.PyObject_Format(m, e, jS)
	a = m.M
	bp = jT
	goto aP
cv:
	jV = m.G27
	if cv != jV {
		goto c7
	}
	jW = m.G27
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+44))
	jY = m.T0[jX].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	bq = jY
aQ:
	if bq != 0 {
		D = bq
		goto ax
	}
	fK = 0
	cx = k
	cy = C
	cz = fK
	cA = A
	cB = 660
	cC = fK
	goto N
c7:
	jZ = m.G25
	if cv == jZ {
		j0 = m.G25
		j1 = *(*int32)(unsafe.Add(a, uint32(j0)+44))
		j2 = m.T0[j1].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		bq = j2
		goto aQ
	}
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[153])))
	j5 = m.Env.PyObject_Format(m, k, j4)
	a = m.M
	bq = j5
	goto aQ
cw:
	j7 = m.G27
	if cw != j7 {
		goto c8
	}
	j8 = m.G27
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+44))
	ka = m.T0[j9].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	br = ka
aR:
	if br != 0 {
		I = br
		goto ay
	}
	cx = k
	cy = C
	cz = 0
	cA = A
	cB = 660
	cC = D
	goto N
c8:
	kb = m.G25
	if cw == kb {
		kc = m.G25
		kd = *(*int32)(unsafe.Add(a, uint32(kc)+44))
		ke = m.T0[kd].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		br = ke
		goto aR
	}
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[153])))
	kh = m.Env.PyObject_Format(m, d, kg)
	a = m.M
	br = kh
	goto aR
cx:
	kj = m.G27
	if cD != kj {
		goto c9
	}
	kk = m.G27
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+44))
	km = m.T0[kl].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	bs = km
aS:
	if bs != 0 {
		J = bs
		goto az
	}
	f0 = 0
	goto aA
c9:
	kn = m.G25
	if cD == kn {
		ko = m.G25
		kp = *(*int32)(unsafe.Add(a, uint32(ko)+44))
		kq = m.T0[kp].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		bs = kq
		goto aS
	}
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[153])))
	kt = m.Env.PyObject_Format(m, h, ks)
	a = m.M
	bs = kt
	goto aS
bc:
	gr = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gr {
		K = by
		goto c
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gs
	if gs == 0 {
		gV = by
		gW = am
		goto bg
	}
	K = by
	goto c
bf:
	ax = ap
	a7 = aq
	ay = ar
	az = aw
	aA = as
	aB = at
	aC = au
	aD = 0
	aE = av
	goto B
}
