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
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a8 + 9130
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a8 + 3522
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a8 + 107829
	fO = m.G16
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, a8+107209, d+32)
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
	iG = m.Env.PyErr_Format(m, iF, iD+72129, d)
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
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = a6 + 107829
	fJ = m.G16
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, a6+107209, d+64)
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
	gq = m.Env.PyErr_Format(m, gp, gm+72129, d+16)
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
func Fn2779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cf, fZ, b, cg, aC, ch, bk, ci, bl, cj, bm, ck, bn, f0, f1, bo int32
	var cl, bp, cm, bq, cn, aD, f2, f3, f4, br, f5, f6, co, cp, bs, bt int32
	var f7, bu, bv, ag, ah, f8, f9, ga, gb, cq, gc, bw, T, bx, gd, ge int32
	var by, O, cr, gf, gg, cs, i, ct, cu, cv, cw, c, aE, bz, cx, gh int32
	var bA, gi, am, cy, cz, gj, gk, gl, cA, C, gm, gn, aF, bB, cB, cC int32
	var cD, cE, an, cF, cG, cH, gp, aG, cI, cJ, bC, cK, cL, y, cM, gq int32
	var gr, cN, cO, cP, aH, gs, cQ, gt, bD, aI, aJ, aK, cR, e, aL, ao int32
	var bE, D, f, E, g, gu, gv, cS, gw, bF, cT, bG, cU, bH, cV, aM int32
	var bI, cW, gx, gy, gz, cX, cY, cZ, c0, gA, bJ, gB, ap, c1, c2, gC int32
	var gD, gE, c3, bK, U, gF, c4, gG, c5, gH, gI, z, c6, c7, c8, c9 int32
	var gJ, gK, ai, aj, da, db, bL, bM, dc, dd, aN, P, aO, V, aq, de int32
	var df, dg, dh, di, ar, as, dj, dk, dl, d, aP, dm, dn, at, gL, bN int32
	var W, gM, do, bO, dp, bP, dq, gN, X, k, o, gO, dr, gP, ds, gQ int32
	var gR, F, gS, dt, gT, du, gU, gV, dv, bQ, gW, gX, gY, gZ, dw, bR int32
	var bS, h, dx, dy, dz, g0, g1, dA, dB, aQ, dC, g2, dD, bT, dE, dF int32
	var au, g3, g4, g5, g6, bU, dG, dH, dI, g7, g8, g9, av, dJ, bV, dK int32
	var bW, dL, dM, aR, p, dN, dO, bX, ha, bY, ak, dP, dQ, dR, dS, dT int32
	var hb, dU, dV, hc, hd, he, hf, hg, dW, dX, j, dY, dZ, d0, q, d1 int32
	var d2, d3, d4, hh, hi, Y, d5, d6, d7, d8, d9, ea, eb, hj, hk, al int32
	var ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, bZ, r, s, t int32
	var u, aS, eo, ep, G, v, w, Q, eq, aT, er, es, et, eu, ev, aU int32
	var ew, ex, ey, ez, hl, Z, R, hm, eA, hn, ho, hp, hq, hr, b0, eB int32
	var b1, eC, hs, eD, b2, eE, ht, hu, b3, eF, eG, eH, hv, hw, aw, eI int32
	var eJ, S, eK, aV, eL, eM, eN, eO, eP, eQ, eR, eS, hx, b4, eT, hy int32
	var hz, ax, eU, eV, aW, eW, eX, eY, aX, eZ, e0, e1, aY, e2, e3, e4 int32
	var aZ, e5, e6, e7, e8, e9, fa, fb, fc, fd, l, n, a0, fe, ff, hA int32
	var A, hB, hC, fg, a1, fh, hD, hE, hF, hG, fi, a2, fj, fk, fl, fm int32
	var fn, b5, b6, b7, fo, b8, fp, fq, ay, H, x, I, J, K, L, N int32
	var a3, fr, fs, a4, ft, fu, fv, fw, a5, fx, fy, fz, b9, ca, cb, cc int32
	var cd, ce, a6, a7, a8, a9, ba, bb, bc, fA, fB, aa, ab, B, ac, ad int32
	var ae, af, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, bd, fM, fN, be int32
	var fO, fP, bf, fQ, fR, az, bg, hH, hI, hJ, bh, fS, fT, bi, fU, fV int32
	var bj, fW, fX, fY, aA, aB int32
	var hK, hL int64
	_, _, _, _, _ = f4, g6, g9, he, hJ
	cf = 0
	fZ = m.G0
	b = fZ - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	cg = m.G1
	hK = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hL
	if l3 == cf {
		goto ae
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto g
	}
	if aC == 0 {
		goto ae
	}
	ch = l1 + l2<<2
	switch l2 {
	case 0:
		goto aK
	case 1:
		goto af
	case 2:
		goto ag
	case 3:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD + 60391
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD + 29282
	f2 = m.G16
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, aD+107209, b+48)
	a = m.M
h:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bi == 0 {
		goto o
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fU {
		goto o
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fV
	if fV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
o:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bj == 0 {
		goto p
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fW {
		goto p
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fX
	if fX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
p:
	fY = m.G1
	Fn2591(m, fY+60369, 668, fY+2886)
	a = m.M
	aA = 0
	aB = b
i:
	m.G0 = aB + 160
	return aA
g:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bh == 0 {
		goto h
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fS {
		goto h
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fT
	if fT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = az
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bg + 60391
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bg + 29282
	hH = m.G16
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, bg+107209, b+80)
	a = m.M
	goto g
aN:
	az = ah + 2
	goto d
aO:
	az = ah + 3
	goto d
aP:
	az = l2 + bt
	goto d
j:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+140))
	T = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[14])))
	by = b + 116
	O = Fn2583(m, ge, by, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = O
	if O != 0 {
		goto aQ
	}
	fp = bx
	fq = 671
aR:
	ay = 0
	H = ay
	x = fp
	I = ay
	J = fq
	K = ay
	L = ay
	N = ay
a:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a3 == 0 {
		goto q
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fr {
		goto q
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fs
	if fs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if a4 == 0 {
		goto r
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ft {
		goto r
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fu
	if fu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
r:
	if x == 0 {
		goto s
	}
	fv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fv {
		goto s
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fw
	if fw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
s:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if a5 == 0 {
		goto t
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fx {
		goto t
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fy
	if fy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
t:
	fz = m.G1
	Fn2591(m, fz+60369, J, fz+2886)
	a = m.M
	b9 = H
	ca = 0
	cb = I
	cc = K
	cd = L
	ce = N
aS:
	if O == 0 {
		aa = b9
		ab = ca
		B = b
		ac = cb
		ad = cc
		ae = cd
		af = ce
		goto u
	}
	a6 = b9
	a7 = ca
	a8 = b
	a9 = cb
	ba = cc
	bb = cd
	bc = ce
aT:
	fA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fA {
		aa = a6
		ab = a7
		B = a8
		ac = a9
		ad = ba
		ae = bb
		af = bc
		goto u
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fB
	if fB != 0 {
		aa = a6
		ab = a7
		B = a8
		ac = a9
		ad = ba
		ae = bb
		af = bc
		goto u
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	aa = a6
	ab = a7
	B = a8
	ac = a9
	ad = ba
	ae = bb
	af = bc
u:
	if ad == 0 {
		goto v
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fC {
		goto v
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fD
	if fD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	if ac == 0 {
		goto w
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fE {
		goto w
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fF
	if fF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
w:
	if aa == 0 {
		goto x
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fG {
		goto x
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fH
	if fH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
x:
	if af == 0 {
		goto y
	}
	fI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fI {
		goto y
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fJ
	if fJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
y:
	if ae == 0 {
		goto z
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fK {
		goto z
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fL
	if fL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
z:
	bd = *(*int32)(unsafe.Add(a, uint32(B)+136))
	if bd == 0 {
		goto A
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fM {
		goto A
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fN
	if fN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
A:
	be = *(*int32)(unsafe.Add(a, uint32(B)+140))
	if be == 0 {
		goto B
	}
	fO = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fO {
		goto B
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fP
	if fP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
B:
	bf = *(*int32)(unsafe.Add(a, uint32(B)+144))
	if bf == 0 {
		aA = ab
		aB = B
		goto i
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fQ {
		aA = ab
		aB = B
		goto i
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fR
	if fR != 0 {
		aA = ab
		aB = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	aA = ab
	aB = B
	goto i
ah:
	co = 3
	cp = l2 & co
	if cp == co {
		bv = l2
		goto aU
	}
	bs = b + 136 + l2<<2
	bt = 0
aV:
	f7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if f7 == 0 {
		goto aP
	}
	bu = bt + 1
	if cp^bu != 3 {
		bs = bs + 4
		bt = bu
		goto aV
	}
	bv = l2 + bu
aU:
	if uint32(l2) < 3 {
		goto j
	}
	ag = b + 136 + bv<<2
	ah = bv
aW:
	f8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if f8 == 0 {
		az = ah
		goto d
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if f9 != 0 {
		goto aX
	}
	az = ah + 1
	goto d
aK:
	br = 0
	f5 = m.G1
	f6 = Fn2694(m, l3, ch, b+112, br, b+136, l2, aC, f5+60391, br)
	a = m.M
	if f6 < br {
		goto g
	}
	goto ah
ae:
	if l2 != 3 {
		goto aM
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	cl = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cl {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cl + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cm {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cm + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cn {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cn + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bq
	goto j
af:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ck {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ck + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bm
	bn = 0
	f0 = m.G1
	f1 = Fn2694(m, l3, ch, b+112, bn, b+136, l2, aC, f0+60391, bn)
	a = m.M
	if f1 < bn {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto ah
ag:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cj {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cj + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bl
	goto af
aL:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ci {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ci + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bk
	goto ag
aX:
	ga = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if ga == 0 {
		goto aN
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	if gb == 0 {
		goto aO
	}
	cq = ah + 4
	if cq != 3 {
		ag = ag + 16
		ah = cq
		goto aW
	}
	goto j
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	cr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cr {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cr + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gc
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	cs = 0
	i = m.Env.PyObject_VectorcallMethod(m, gg, b+112, int32(-2147483645), cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i
	ct = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ct {
		goto ai
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cu
	if cu != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if i == 0 {
		fp = cs
		fq = 672
		goto aR
	}
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cv
	if i != O {
		goto a5
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cw {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cw + 1
a6:
	b8 = 0
	a6 = b8
	a7 = bw
	a8 = b
	a9 = 0
	ba = i
	bb = b8
	bc = b8
	goto aT
a5:
	c = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	if c == 0 {
		aE = 0
		H = aE
		x = cv
		I = aE
		J = 675
		K = i
		L = aE
		N = aE
		goto a
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bz
	cx = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[16])))
	bA = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[17])))
	gi = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, gh, bA, gi)
	a = m.M
	if am == bz {
		goto a7
	}
	cy = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cy {
		C = am
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cy + 1
	C = am
aj:
	gm = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gn = m.G32
	if gm == gn {
		goto a8
	}
	an = C
	cF = -2147483647
	cG = 0
	cH = by
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cG
	gp = Fn2583(m, an, cH, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gp
	aG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aG == 0 {
		goto C
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cI {
		goto C
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cJ
	if cJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
C:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bC
	cK = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cK {
		goto ak
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cL
	if cL != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ak:
	y = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if y == 0 {
		goto al
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gq = m.G11
	if cM == gq {
		goto ba
	}
	gr = m.G13
	if cM != gr {
		goto bb
	}
ba:
	cN = *(*int32)(unsafe.Add(a, uint32(y)))
	if cN <= 1073741823 {
		goto bc
	}
	e = y
	aL = 0
	ao = 0
D:
	bE = 0
	D = bE
	f = bE
	E = aL
	g = bE
E:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if ao != 0 {
		goto bd
	}
	gu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gv = m.G11
	cS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gu != gv {
		goto be
	}
	if cS <= E {
		goto k
	}
	gw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(gw+E<<2)))
	cT = *(*int32)(unsafe.Add(a, uint32(bF)))
	if cT < 1073741824 {
		bH = bF
		cV = cT
		goto am
	}
	aM = bF
an:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aM
	d = aM
	aP = E + 1
bf:
	if D == 0 {
		goto F
	}
	dm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dm {
		goto F
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dn
	if dn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	at = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(at)+92))
	bN = gL
bg:
	W = *(*int32)(unsafe.Add(a, uint32(bN)))
	if W == 0 {
		goto bh
	}
	gM = m.G5
	if W != gM {
		goto bi
	}
bh:
	do = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if do != 0 {
		bN = do
		goto bg
	}
	bO = 0
	X = bO
	k = bO
	o = bO
bj:
	gO = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[18])))
	gP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if ds == 0 {
		goto bk
	}
	gQ = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, d, dr)
	a = m.M
	F = gQ
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	if F != 0 {
		goto bm
	}
	G = 678
	v = f
	w = g
	Q = 0
l:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eq
	aT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aT == eq {
		goto G
	}
	er = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < er {
		goto G
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = es
	if es != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
G:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = et
	if Q == et {
		goto H
	}
	eu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eu {
		goto H
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ev
	if ev != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aU == 0 {
		goto I
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ew {
		goto I
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ex
	if ex != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
I:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(at)+88))
	hl = m.G34
	if ez == ey {
		S = G
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	R = *(*int32)(unsafe.Add(a, uint32(hl)))
	if Z == R {
		goto J
	}
	hm = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(hm)+84))
	if eA&67108864 == 0 {
		goto bn
	}
	hn = Fn2704(m, Z, R)
	a = m.M
	b3 = hn
ao:
	if b3 == 0 {
		S = G
		goto m
	}
J:
	eF = m.G1
	Fn2591(m, eF+60369, G, eF+2886)
	a = m.M
	Fn2705(m, at, b+152, b+148, b+156)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eG {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eG + 1
bo:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eH
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	aw = m.Env.PyObject_VectorcallMethod(m, hw, b+112, int32(-2147483647), eH)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eI {
		goto ap
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eJ
	if eJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	if aw != 0 {
		goto bp
	}
	S = 683
m:
	eK = *(*int32)(unsafe.Add(a, uint32(at)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = X
	if aV == 0 {
		goto K
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eL {
		goto K
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eM
	if eM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
K:
	if k == 0 {
		goto L
	}
	eN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eN {
		goto L
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eO
	if eO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	if o == 0 {
		H = d
		x = e
		I = c
		J = S
		K = i
		L = w
		N = v
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eP {
		H = d
		x = e
		I = c
		J = S
		K = i
		L = w
		N = v
		goto a
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eQ
	if eQ != 0 {
		H = d
		x = e
		I = c
		J = S
		K = i
		L = w
		N = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	H = d
	x = e
	I = c
	J = S
	K = i
	L = w
	N = v
	goto a
M:
	fo = 0
	H = fo
	x = b5
	I = c
	J = b6
	K = i
	L = b7
	N = fo
	goto a
aq:
	fn = 0
	b5 = fn
	b6 = 676
	b7 = fn
	goto M
a7:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto bq
	}
	gj = m.G20
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_GivenExceptionMatches(m, cz, gk)
	a = m.M
	if gl == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cA = Fn2594(m, bA)
	a = m.M
	if cA == 0 {
		goto aq
	}
	C = cA
	goto aj
a8:
	aF = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF
	bB = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cB {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cB + 1
br:
	cC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cC {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cC + 1
bs:
	cD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cD {
		goto ar
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cE
	if cE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ar:
	an = bB
	cF = 2
	cG = aF
	cH = b + 112
	goto a9
al:
	b5 = 0
	b6 = 676
	b7 = bC
	goto M
as:
	if 1073741823 < bD {
		e = aI
		aL = aJ
		ao = aK
		goto D
	}
	cR = bD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cR
	if cR != 0 {
		e = aI
		aL = aJ
		ao = aK
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	e = aI
	aL = aJ
	ao = aK
	goto D
bb:
	aH = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if aH == 0 {
		goto al
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(gs)+112))
	if cQ != 0 {
		goto bt
	}
	b5 = aH
	b6 = 676
	b7 = bC
	goto M
bc:
	cO = cN + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = cO
	cP = 0
	bD = cO
	aI = y
	aJ = cP
	aK = cP
	goto as
bt:
	gt = *(*int32)(unsafe.Add(a, uint32(y)))
	bD = gt
	aI = aH
	aJ = -1
	aK = cQ
	goto as
bu:
	H = d
	x = e
	I = c
	J = 685
	K = i
	L = n
	N = l
	goto a
bv:
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto at
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dk
	if dk != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	dl = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dl {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dl + 1
bw:
	b9 = D
	ca = aq
	cb = aq
	cc = i
	cd = g
	ce = f
	goto aS
e:
	H = D
	x = ar
	I = c
	J = as
	K = i
	L = g
	N = f
	goto a
k:
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cX {
		goto au
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cY
	if cY != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
au:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cZ
	c0 = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[16])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[20])))
	gB = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gA, bJ, gB)
	a = m.M
	if ap == cZ {
		goto bx
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c1 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = c1 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ap
	U = ap
bz:
	gF = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[21])))
	gG = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gG)+72))
	if c5 == 0 {
		goto bA
	}
	gH = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, U, c4)
	a = m.M
	z = gH
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = z
	c6 = 686
	if z != 0 {
		goto bC
	}
	ar = 0
	as = c6
	goto e
bd:
	bI = m.T0[ao].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bI
	if bI != 0 {
		d = bI
		aP = E
		goto bf
	}
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto k
	}
	gx = m.G15
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = Fn2615(m, cW, gy)
	a = m.M
	if gz != 0 {
		goto bD
	}
	ar = e
	as = 676
	goto e
am:
	*(*int32)(unsafe.Add(a, uint32(bH))) = cV + 1
	aM = bH
	goto an
be:
	if cS <= E {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e+16+E<<2)))
	cU = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cU {
		aM = bG
		goto an
	}
	bH = bG
	cV = cU
	goto am
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
bx:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto av
	}
	gC = m.G20
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, c2, gD)
	a = m.M
	if gE != 0 {
		goto bE
	}
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c3
	ar = c3
	as = 686
	goto e
av:
	bK = Fn2594(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bK
	if bK != 0 {
		U = bK
		goto bz
	}
	ar = 0
	as = 686
	goto e
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bA:
	gI = m.Env.PyObject_GetAttr(m, U, c4)
	a = m.M
	z = gI
	goto bB
bC:
	c7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c7 {
		goto aw
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c8
	if c8 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aw:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c9
	gJ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gK = m.G32
	if gJ == gK {
		goto bF
	}
	aN = -2147483647
	P = c9
	aO = by
	V = z
N:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	aq = Fn2583(m, V, aO, aN)
	a = m.M
	if P == 0 {
		goto O
	}
	de = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < de {
		goto O
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = df
	if df != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
O:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dh {
		goto ax
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = di
	if di != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if aq != 0 {
		goto bv
	}
	ar = dg
	as = c6
	goto e
bF:
	ai = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(z)+8))
	da = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < da {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = da + 1
bG:
	db = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < db {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = db + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aj
	bL = 2
	bM = b + 112
	dc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dc {
		aN = bL
		P = ai
		aO = bM
		V = aj
		goto N
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dd
	if dd != 0 {
		aN = bL
		P = ai
		aO = bM
		V = aj
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	aN = bL
	P = ai
	aO = bM
	V = aj
	goto N
bi:
	dp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dp {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dp + 1
bI:
	bP = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dq {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = dq + 1
bJ:
	gN = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	X = W
	k = bP
	o = gN
	goto bj
bk:
	gR = m.Env.PyObject_GetAttr(m, d, dr)
	a = m.M
	F = gR
	goto bl
c:
	a0 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a0
	if a0 == 0 {
		goto P
	}
	fe = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fe {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fe + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(a0)+16)) = l
	ff = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ff {
		A = a0
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ff + 1
	hA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	A = hA
bL:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = n
	hB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hC = m.G11
	if hB != hC {
		goto bM
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fg <= a1 {
		goto ay
	}
	if a1 <= fg>>1 {
		goto ay
	}
	fh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fh {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = fh + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a1 + 1
	hD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(hD+a1<<2))) = A
f:
	fl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fl {
		D = d
		f = l
		E = aP
		g = n
		goto E
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fm
	if fm != 0 {
		D = d
		f = l
		E = aP
		g = n
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	D = d
	f = l
	E = aP
	g = n
	goto E
az:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	l = fc
	n = fd
	goto c
bm:
	gS = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[22])))
	gT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gT)+64))
	if du == 0 {
		goto bO
	}
	gU = m.G1
	gV = m.Env.Py_EnterRecursiveCall(m, gU+14230)
	a = m.M
	if gV != 0 {
		goto Q
	}
	dv = 0
	bQ = m.T0[du].(func(*base.Module, int32, int32, int32) int32)(m, F, dt, dv)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bQ == dv {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bQ
	h = bQ
bQ:
	dx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dx {
		goto aA
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dy
	if dy != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g0 = m.G13
	if dz == g0 {
		goto bR
	}
	g1 = m.G11
	if dz != g1 {
		goto bS
	}
	dA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dA != 2 {
		au = dA
		goto aB
	}
	dB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dC {
		dD = dB
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dC + 1
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dD = g2
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aQ
	bT = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dE {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dE + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bT
	bW = aQ
aC:
	dL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dL {
		goto aD
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dM
	if dM != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	j = bW
R:
	if f == 0 {
		goto S
	}
	dY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dY {
		goto S
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dZ
	if dZ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d0
	q = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if g == d0 {
		goto T
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d1 {
		goto T
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d2
	if d2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	d3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d3 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d3 + 1
bV:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d4
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	Y = m.Env.PyObject_VectorcallMethod(m, hi, b+112, int32(-2147483647), d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Y
	d5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d5 {
		goto aE
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d6
	if d6 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d7
	if Y != 0 {
		goto bW
	}
	r = 679
	s = j
	t = q
	u = d7
b:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aS == 0 {
		G = r
		v = s
		w = t
		Q = u
		goto l
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eo {
		G = r
		v = s
		w = t
		Q = u
		goto l
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ep
	if ep != 0 {
		G = r
		v = s
		w = t
		Q = u
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	G = r
	v = s
	w = t
	Q = u
	goto l
U:
	r = 678
	s = f
	t = g
	u = bZ
	goto b
bO:
	bR = 0
	bS = m.Env.PyObject_Call(m, F, dt, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bS
	if bS == bR {
		bZ = bR
		goto U
	}
	h = bS
	goto bQ
Q:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dw
	bZ = dw
	goto U
bP:
	gW = m.Env.PyErr_Occurred(m)
	a = m.M
	if gW != 0 {
		goto Q
	}
	gX = m.G1
	gY = m.G24
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	m.Env.PyErr_SetString(m, gZ, gX+53462)
	a = m.M
	goto Q
bS:
	aR = 678
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if p != 0 {
		goto bX
	}
	r = aR
	s = f
	t = g
	u = 0
	goto b
bY:
	av = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = av
	dJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dJ {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dJ + 1
bZ:
	bV = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bV
	dK = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dK {
		bW = av
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dK + 1
	bW = av
	goto aC
aB:
	if au < 3 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	g3 = m.G1
	g4 = m.G34
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_Format(m, g5, g3+107293, b)
	a = m.M
	bZ = 0
	goto U
bR:
	dF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dF == 2 {
		goto bY
	}
	au = dF
	goto aB
b0:
	bU = 0
	dG = 678
	if au < bU {
		r = dG
		s = f
		t = g
		u = bU
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = au
	dH = m.G1
	if au == 1 {
		goto b1
	}
	dI = 29282
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dH + dI
	g7 = m.G34
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_Format(m, g8, dH+56032, b+16)
	a = m.M
	r = dG
	s = f
	t = g
	u = bU
	goto b
b1:
	dI = 107829
	goto b2
bX:
	dN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dN {
		goto aF
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dO
	if dO != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aF:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bX
	ha = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ha)+112))
	ak = m.T0[bY].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	if ak == bX {
		dQ = bX
		goto b3
	}
	dP = m.T0[bY].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dP
	if dP != 0 {
		goto b4
	}
	dQ = 1
b3:
	dR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dR {
		goto aG
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dS
	if dS != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aG:
	dT = 0
	hb = Fn2729(m)
	a = m.M
	if hb != 0 {
		r = aR
		s = f
		t = g
		u = dT
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dQ
	dU = m.G1
	if ak != 0 {
		goto b5
	}
	dV = 29282
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dU + dV
	hc = m.G34
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.Env.PyErr_Format(m, hd, dU+56032, b+32)
	a = m.M
	r = aR
	s = f
	t = g
	u = dT
	goto b
b4:
	hf = m.T0[bY].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	hg = Fn2728(m, hf, 2)
	a = m.M
	if hg < 0 {
		r = aR
		s = f
		t = g
		u = p
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dW {
		j = ak
		goto R
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dX
	if dX != 0 {
		j = ak
		goto R
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = ak
	goto R
b5:
	dV = 107829
	goto b6
bW:
	d8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d8 {
		goto aH
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d9
	if d9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = q
	ea = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ea {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ea + 1
b7:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eb
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	al = m.Env.PyObject_VectorcallMethod(m, hk, b+112, int32(-2147483647), eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	ec = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ec {
		goto aI
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ed
	if ed != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aI:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ee
	if al == 0 {
		r = 680
		s = Y
		t = q
		u = ee
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ef {
		goto aJ
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eg
	if eg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aJ:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eh
	if k == eh {
		goto V
	}
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ei {
		goto V
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ej
	if ej != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	if X == 0 {
		goto W
	}
	ek = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ek {
		goto W
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = el
	if el != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
W:
	if o == 0 {
		l = Y
		n = al
		goto c
	}
	em = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < em {
		l = Y
		n = al
		goto c
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = en
	if en == 0 {
		fc = Y
		fd = al
		goto az
	}
	l = Y
	n = al
	goto c
bp:
	if v == 0 {
		goto X
	}
	eR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eR {
		goto X
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eS
	if eS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	hx = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[23])))
	eT = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < eT {
		ax = b4
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eT + 1
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[23])))
	ax = hz
b8:
	if w == 0 {
		goto Y
	}
	eU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eU {
		goto Y
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eV
	if eV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Y:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aW == 0 {
		goto Z
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eW {
		goto Z
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eX
	if eX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
Z:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eY
	aX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aX == eY {
		goto aa
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eZ {
		goto aa
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e0
	if e0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aa:
	e1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aY == e1 {
		goto ab
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e2 {
		goto ab
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e3
	if e3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ab:
	e4 = *(*int32)(unsafe.Add(a, uint32(at)+92))
	aZ = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = X
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e5
	if aZ == e5 {
		goto ac
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e6 {
		goto ac
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e7
	if e7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ac:
	if k == 0 {
		goto ad
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e8 {
		goto ad
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e9
	if e9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ad:
	if o == 0 {
		l = aw
		n = ax
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fa {
		l = aw
		n = ax
		goto c
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fb
	if fb != 0 {
		l = aw
		n = ax
		goto c
	}
	fc = aw
	fd = ax
	goto az
bn:
	ho = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+84))
	if -1 < hp {
		goto n
	}
	if -1 < eA {
		goto n
	}
	hq = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if hq&1073741824 == 0 {
		goto n
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if hr&64 == 0 {
		goto n
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)+172))
	if b0 == 0 {
		goto b9
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if eB < 1 {
		S = G
		goto m
	}
	b1 = b0 + 16
	eC = eB
ca:
	hs = *(*int32)(unsafe.Add(a, uint32(b1)))
	if hs == R {
		goto J
	}
	eD = eC + -1
	if eD == 0 {
		S = G
		goto m
	}
	b1 = b1 + 4
	eC = eD
	goto ca
n:
	hu = m.Env.PyErr_GivenExceptionMatches(m, Z, R)
	a = m.M
	b3 = hu
	goto ao
b9:
	b2 = Z
cb:
	if b2 == 0 {
		goto cc
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b2)+128))
	if eE != R {
		b2 = eE
		goto cb
	}
	goto J
cc:
	ht = m.G23
	b3 = base.B2i32(R == ht)
	goto ao
P:
	goto bu
bM:
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	fi = 0
	a2 = m.Env.PyObject_VectorcallMethod(m, hG, b+112, int32(-2147483646), fi)
	a = m.M
	if a2 == fi {
		goto P
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fj {
		goto f
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fk
	if fk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	goto f
ay:
	hE = m.Env.PyList_Append(m, c, A)
	a = m.M
	if hE < 0 {
		goto P
	}
	goto f
	goto f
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
	aM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aQ
	ib = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ib
	aR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[31])))
	aS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	aT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[33])))
	Q = Fn3812(m, b+264, b+272, aR, aS, aT, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34]))) = Q
	if Q == 0 {
		goto a
	}
	y = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aX
	ic = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ic
	aY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[31])))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[38])))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39])))
	R = Fn3812(m, b+256, b+272, aY, aZ, a0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[40]))) = R
	if R == 0 {
		goto a
	}
	F = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a1
	id = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = id
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[31])))
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[42])))
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[43])))
	S = Fn3812(m, b+248, b+272, a2, a3, a4, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[44]))) = S
	if S == 0 {
		goto a
	}
	A = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = a7
	ie = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ie
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[31])))
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[46])))
	ba = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[47])))
	T = Fn3812(m, b+240, b+272, a8, a9, ba, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[48]))) = T
	if T == 0 {
		goto a
	}
	s = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bf
	ig = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ig
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[31])))
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[55])))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[56])))
	U = Fn3812(m, b+232, b+272, bg, bh, bi, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[57]))) = U
	if U == 0 {
		goto a
	}
	G = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bj
	ih = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ih
	bk = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[31])))
	bl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[60])))
	bm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[61])))
	V = Fn3812(m, b+224, b+272, bk, bl, bm, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[62]))) = V
	if V == 0 {
		goto a
	}
	H = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bn
	ii = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ii
	bo = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[31])))
	bp = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[60])))
	bq = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[64])))
	W = Fn3812(m, b+216, b+272, bo, bp, bq, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[65]))) = W
	if W == 0 {
		goto a
	}
	I = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = br
	ij = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ij
	bs = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[31])))
	bt = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[60])))
	bu = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[67])))
	X = Fn3812(m, b+208, b+272, bs, bt, bu, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[68]))) = X
	if X == 0 {
		goto a
	}
	J = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bv
	ik = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ik
	bw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[31])))
	bx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[60])))
	by = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[70])))
	Y = Fn3812(m, b+200, b+272, bw, bx, by, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[71]))) = Y
	if Y == 0 {
		goto a
	}
	K = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bz
	il = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = il
	bA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[31])))
	bB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[60])))
	bC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[73])))
	Z = Fn3812(m, b+192, b+272, bA, bB, bC, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[74]))) = Z
	if Z == 0 {
		goto a
	}
	c = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bT
	im = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = base.I64_rotl(im, int64(32))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = b0
	in = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = in
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	io = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = io
	aa = Fn3812(m, b+184, b+272, cf, ce, cd, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))) = aa
	if aa == 0 {
		goto a
	}
	q = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cq
	ip = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ip
	cr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[31])))
	cs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[121])))
	ct = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[122])))
	ab = Fn3812(m, b+176, b+272, cr, cs, ct, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[123]))) = ab
	if ab == 0 {
		goto a
	}
	D = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cv
	iq = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iq
	cw = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[31])))
	cx = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[32])))
	cy = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[126])))
	ac = Fn3812(m, b+168, b+272, cw, cx, cy, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[127]))) = ac
	if ac == 0 {
		goto a
	}
	t = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cz
	ad = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ag
	cA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[31])))
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[128])))
	cC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[129])))
	ir = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ir
	ah = Fn3812(m, b+160, b+272, cA, cB, cC, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[131]))) = ah
	if ah == 0 {
		goto a
	}
	e = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	is = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = is
	ai = Fn3812(m, b+152, b+272, c6, c5, c4, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152]))) = ai
	if ai == 0 {
		goto a
	}
	u = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = da
	db = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = db
	it = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = it
	dc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[31])))
	dd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	de = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
	aj = Fn3812(m, b+144, b+272, dc, dd, de, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[157]))) = aj
	if aj == 0 {
		goto a
	}
	v = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dj
	iu = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iu
	dk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[31])))
	dl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[162])))
	dm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[163])))
	ak = Fn3812(m, b+136, b+272, dk, dl, dm, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[164]))) = ak
	if ak == 0 {
		goto a
	}
	f = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dM
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = al
	dN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	dO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165])))
	dP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
	iv = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iv
	am = Fn3812(m, b+128, b+272, dN, dO, dP, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168]))) = am
	if am == 0 {
		goto a
	}
	w = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dU
	iw = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iw
	dV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[31])))
	dW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[170])))
	dX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[171])))
	an = Fn3812(m, b+120, b+272, dV, dW, dX, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[172]))) = an
	if an == 0 {
		goto a
	}
	x = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = d1
	ao = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ao
	ix = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ix
	d2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[31])))
	d3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[174])))
	d4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[175])))
	ap = Fn3812(m, b+112, b+272, d2, d3, d4, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[176]))) = ap
	if ap == 0 {
		goto a
	}
	p = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eh
	iy = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iy
	ei = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[31])))
	ej = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[180])))
	ek = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[181])))
	aq = Fn3812(m, b+104, b+272, ei, ej, ek, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[182]))) = aq
	if aq == 0 {
		goto a
	}
	g = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = el
	em = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = em
	en = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = er
	es = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = es
	et = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eA
	iz = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iz
	eB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
	eK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[184])))
	eL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	iA = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iA
	ar = Fn3812(m, b+96, b+272, eL, eK, eJ, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[186]))) = ar
	if ar == 0 {
		goto a
	}
	h = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = e1
	iB = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iB
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[187])))
	fb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[188])))
	fc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	iC = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iC
	as = Fn3812(m, b+88, b+272, fc, fb, fa, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190]))) = as
	if as == 0 {
		goto a
	}
	i = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fs
	iD = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iD
	ft = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[191])))
	fC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[192])))
	fD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	iE = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iE
	at = Fn3812(m, b+80, b+272, fD, fC, fB, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[194]))) = at
	if at == 0 {
		goto a
	}
	j = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fT
	iF = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iF
	fU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[195])))
	f3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[196])))
	f4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	iG = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iG
	au = Fn3812(m, b+72, b+272, f4, f3, f2, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[198]))) = au
	if au == 0 {
		goto a
	}
	k = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gk
	iH = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iH
	gl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[199])))
	gv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[200])))
	gw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	iI = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iI
	av = Fn3812(m, b+64, b+272, gw, gv, gu, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[202]))) = av
	if av == 0 {
		goto a
	}
	l = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gM
	iJ = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iJ
	gN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[203])))
	gW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[204])))
	gX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	iK = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iK
	aw = Fn3812(m, b+56, b+272, gX, gW, gV, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[206]))) = aw
	if aw == 0 {
		goto a
	}
	n = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hd
	iL = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iL
	he = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[207])))
	hn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[208])))
	ho = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
	iM = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iM
	ax = Fn3812(m, b+48, b+272, ho, hn, hm, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[210]))) = ax
	if ax == 0 {
		goto a
	}
	o = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hE
	iN = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iN
	hF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[211])))
	hO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[212])))
	hP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31])))
	iO = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[213])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iO
	ay = Fn3812(m, b+40, b+272, hP, hO, hN, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[214]))) = ay
	if ay == 0 {
		goto a
	}
	z = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hS
	az = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = az
	iP = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iP
	hT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[31])))
	hU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[216])))
	hV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[217])))
	aA = Fn3812(m, b+32, b+272, hT, hU, hV, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[218]))) = aA
	if aA == 0 {
		goto a
	}
	E = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hX
	iQ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iQ
	hY = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[31])))
	hZ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[221])))
	h0 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[222])))
	aB = Fn3812(m, b+24, b+272, hY, hZ, h0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[223]))) = aB
	if aB == 0 {
		goto a
	}
	B = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h2
	aC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aC
	iR = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[225])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iR
	h3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[31])))
	h4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[89])))
	h5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[226])))
	aD = Fn3812(m, b+16, b+272, h3, h4, h5, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[227]))) = aD
	if aD == 0 {
		goto a
	}
	C = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h7
	aE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aE
	iS = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iS
	h8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[31])))
	h9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[230])))
	ia = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[231])))
	aF = Fn3812(m, b+8, b+272, h8, h9, ia, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[232]))) = aF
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
func Fn8418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, eZ, b, c, e0, e1, bj, e2, e3, e4, e5, aT, u, e6, bk, Q int32
	var bl, ac, bm, e7, bn, aU, aV, e8, j, bo, e9, fa, fb, bp, h, bq int32
	var fc, fd, fe, C, br, ff, fg, fh, fi, fj, fk, bs, bt, fl, fm, ad int32
	var fn, bu, fo, bv, fp, fq, D, fr, fs, ft, bw, bx, fu, fv, ae, fw int32
	var by, fx, bz, fy, fz, E, fA, fB, bA, fC, fD, K, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, aW, bL, bM, af, bN, bO, bP, fE, fF, R int32
	var bQ, bR, ag, bS, bT, ah, bU, bV, aX, fG, fH, fI, fJ, bW, bX, bY int32
	var bZ, b0, ai, b1, b2, b3, b4, fK, aj, F, v, fL, b5, fM, fN, fO int32
	var fP, fQ, aY, b6, b7, aZ, fR, b8, a0, b9, fS, fT, a1, ca, a2, cb int32
	var fU, fV, G, cc, a3, fW, fX, k, cd, ce, ak, fY, fZ, f0, f1, cf int32
	var cg, ch, ci, cj, f2, f3, H, ck, al, f4, f5, l, cl, cm, f6, f7 int32
	var f8, f9, cn, co, cp, cq, cr, ga, cs, gb, a4, gc, ct, gd, ge, d int32
	var am, a5, gf, cu, cv, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr int32
	var an, gs, ao, a6, cw, i, I, a7, gt, cx, gu, gv, gw, gx, gy, gz int32
	var gA, gB, gC, gD, gE, gF, S, w, gG, gH, cy, gI, gJ, a8, cz, cA int32
	var cB, cC, cD, cE, cF, cG, cH, cI, ap, cJ, cK, a9, cL, cM, cN, aq int32
	var cO, cP, cQ, ar, cR, cS, cT, as, cU, cV, cW, at, gK, cX, au, av int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, gL, gM, gN, gO, c6, c7, n, J int32
	var o, L, aw, c8, c9, da, db, dc, p, ba, gP, dd, de, bb, df, T int32
	var dg, bc, dh, U, V, di, bd, dj, dk, dl, dm, ax, dn, do, dp, dq int32
	var dr, ds, N, ay, az, gQ, gR, aA, dt, du, dv, dw, dx, dy, be, W int32
	var x, dz, aB, gS, aC, aD, dA, dB, dC, dD, dE, dF, e, aE, aF, dG int32
	var dH, dI, aG, dJ, dK, dL, aH, dM, dN, dO, q, bf, gT, dP, dQ, dR int32
	var bg, dS, X, dT, bh, dU, r, bi, s, gU, gV, y, dV, dW, gW, gX int32
	var Y, dX, dY, dZ, d0, gY, gZ, z, d1, d2, g0, g1, Z, d3, d4, d5 int32
	var d6, d7, aI, d8, d9, ea, eb, ec, ed, ee, O, aJ, aK, g2, g3, aL int32
	var ef, eg, eh, ei, ej, ek, el, em, g4, g5, g6, g7, P, en, aM, eo int32
	var ep, eq, er, es, et, aN, eu, ev, aO, ew, ex, aP, ey, ez, eA, g8 int32
	var A, eB, g9, ha, hb, eC, eD, hc, hd, aa, eE, eF, eG, eH, he, B int32
	var eI, hf, hg, hh, eJ, eK, hi, hj, ab, eL, eM, eN, eO, eP, eQ, hk int32
	var f, g, aQ, eR, eS, aR, eT, eU, aS, eV, eW, hl, eX, hm, eY int32
	_, _, _, _, _, _, _, _ = fb, fJ, gO, gR, g3, g7, hb, hh
	t = 0
	eZ = m.G0
	b = eZ - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch e0 {
	case 0:
		goto aM
	case 1:
		goto aN
	default:
		eY = t
	}
aO:
	m.G0 = b + 160
	return eY
aa:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+156))
	eY = hm
	goto aO
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8177(m, l0)
	a = m.M
	goto aa
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aQ == 0 {
		goto j
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eR {
		goto j
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eS
	if eS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
j:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aR == 0 {
		goto k
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eT {
		goto k
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eU
	if eU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
k:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aS == 0 {
		goto l
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eV {
		goto l
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eW
	if eW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
l:
	hl = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if hl == 0 {
		goto g
	}
	eX = m.G1
	Fn8396(m)
	a = m.M
	Fn8166(m, eX+50785, g, eX+1010)
	a = m.M
	goto g
c:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(g8)+24))
	if A != 0 {
		goto aP
	}
	eB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eB + 4489
	g9 = m.G17
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, eB+68169, b+32)
	a = m.M
	f = l1
	g = 225
	goto a
ab:
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	goto c
d:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ai == b0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
m:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	fK = m.G20
	aj = 220
	if b4 == b3 {
		W = l1
		x = aj
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	v = *(*int32)(unsafe.Add(a, uint32(fK)))
	if F == v {
		goto n
	}
	fL = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(fL)+84))
	if b5&67108864 == 0 {
		goto aQ
	}
	fM = Fn8380(m, F, v)
	a = m.M
	a1 = fM
ac:
	if a1 == 0 {
		W = l1
		x = aj
		goto h
	}
n:
	ca = m.G1
	Fn8166(m, ca+50753, 220, ca+1010)
	a = m.M
	Fn8381(m, l1, b+140, b+132, b+136)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cb = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cb {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cb + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a2
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(fV)+16))
	if G != 0 {
		goto aS
	}
	c5 = fU + 4667
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c5
	gL = m.G1
	gM = m.G17
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_Format(m, gN, gL+68169, b+16)
	a = m.M
	c6 = 222
	c7 = 0
aU:
	n = 0
	J = c6
	o = c7
e:
	L = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aw
	if o == aw {
		goto o
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c8 {
		goto o
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c9
	if c9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if n == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < da {
		goto p
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = db
	if db != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	dc = *(*int32)(unsafe.Add(a, uint32(L)+92))
	p = *(*int32)(unsafe.Add(a, uint32(dc)))
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(dc))) = ba
	if p == ba {
		goto aV
	}
	gP = m.G5
	if p != gP {
		goto aW
	}
aV:
	if p == 0 {
		goto q
	}
	dd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dd {
		goto q
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = de
	if de != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	dh = 0
	U = dh
	V = dh
	di = ba
aX:
	Fn8381(m, L, b+128, b+124, b+120)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dj {
		goto ad
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dk
	if dk != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ad:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(L)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = di
	if ax == dl {
		goto r
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dn {
		goto r
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = do
	if do != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
r:
	if V == 0 {
		goto s
	}
	dp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dp {
		goto s
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dq
	if dq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	if U == 0 {
		goto t
	}
	dr = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dr {
		goto t
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ds
	if ds != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+128))
	az = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if az == 0 {
		goto ae
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if gQ == N {
		goto ae
	}
	gR = m.Env.PyException_SetTraceback(m, az, N)
	a = m.M
ae:
	aA = *(*int32)(unsafe.Add(a, uint32(L)+88))
	*(*int32)(unsafe.Add(a, uint32(L)+88)) = az
	if aA == 0 {
		goto u
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dt {
		goto u
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = du
	if du != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
u:
	if ay == 0 {
		goto v
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dv {
		goto v
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dw
	if dw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
v:
	if N == 0 {
		goto w
	}
	dx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dx {
		goto w
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dy
	if dy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = be
	W = L
	x = J
h:
	dz = *(*int32)(unsafe.Add(a, uint32(W)+92))
	aB = *(*int32)(unsafe.Add(a, uint32(dz)))
	gS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(dz))) = gS
	aC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aB == 0 {
		goto x
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dA {
		goto x
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dB
	if dB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
x:
	if aD == 0 {
		goto y
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dC {
		goto y
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dD
	if dD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
y:
	if aC == 0 {
		goto z
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dE {
		goto z
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dF
	if dF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
z:
	e = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aF == aE {
		goto A
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dG {
		goto A
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dH
	if dH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
A:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dI
	aG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aG == dI {
		goto B
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dJ {
		goto B
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dK
	if dK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
B:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dL
	aH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aH == dL {
		goto C
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dM {
		goto C
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dN
	if dN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
C:
	dO = *(*int32)(unsafe.Add(a, uint32(e)+92))
	q = *(*int32)(unsafe.Add(a, uint32(dO)))
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(dO))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf
	if q == bf {
		goto aY
	}
	gT = m.G5
	if q != gT {
		goto aZ
	}
aY:
	dP = 0
	if q == dP {
		goto D
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dQ {
		goto D
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dR
	if dR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	dU = 0
	r = dU
	bi = dP
	s = dU
a0:
	Fn8381(m, e, b+144, b+148, b+152)
	a = m.M
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(gV)+24))
	if y != 0 {
		goto a1
	}
	el = gU + 4489
	em = 225
a2:
	*(*int32)(unsafe.Add(a, uint32(b))) = el
	g4 = m.G1
	g5 = m.G17
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, g4+68169, b)
	a = m.M
	P = em
af:
	en = *(*int32)(unsafe.Add(a, uint32(e)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(en))) = bi
	if aM == 0 {
		goto E
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eo {
		goto E
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ep
	if ep != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
E:
	if s == 0 {
		goto F
	}
	eq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eq {
		goto F
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = er
	if er != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	if r == 0 {
		goto G
	}
	es = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < es {
		goto G
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = et
	if et != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aN == 0 {
		goto H
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eu {
		goto H
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ev
	if ev != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
H:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aO == 0 {
		goto I
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ew {
		goto I
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ex
	if ex != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
I:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if aP == 0 {
		f = e
		g = P
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ey {
		f = e
		g = P
		goto a
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ez
	if ez != 0 {
		f = e
		g = P
		goto a
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	f = e
	g = P
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bW {
		goto ag
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bX
	if bX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	if h == 0 {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto d
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	fG = m.G1
	fH = m.G17
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, fG+68169, b+80)
	a = m.M
	goto b
ah:
	if R == 0 {
		goto K
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bQ {
		goto K
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bR
	if bR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
K:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ag == 0 {
		goto L
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bS {
		goto L
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bT
	if bT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
L:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ah == 0 {
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bU {
		goto c
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bV
	if bV != 0 {
		goto c
	}
	eA = ah
	goto ab
M:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto d
aN:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	fE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fE
	if l2 != 0 {
		R = bP
		goto ah
	}
	goto M
aM:
	e1 = m.G5
	if l2 == e1 {
		goto a3
	}
	bj = 217
	if l2 == 0 {
		f = l1
		g = bj
		goto a
	}
	e2 = m.G1
	e3 = m.G16
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	m.Env.PyErr_SetString(m, e4, e2+68759)
	a = m.M
	f = l1
	g = bj
	goto a
a3:
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	aT = e5
a4:
	u = *(*int32)(unsafe.Add(a, uint32(aT)))
	if u == 0 {
		goto a5
	}
	e6 = m.G5
	if u != e6 {
		goto a6
	}
a5:
	bk = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if bk != 0 {
		aT = bk
		goto a4
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Q
	bn = Q
	aU = Q
	aV = Q
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(e8)+28))
	if j != 0 {
		goto a8
	}
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo + 59867
	e9 = m.G17
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_Format(m, fa, bo+68169, b+64)
	a = m.M
	goto M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bl {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bl + 1
a9:
	ac = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ac
	bm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bm {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bm + 1
ba:
	e7 = m.Env.PyException_GetTraceback(m, u)
	a = m.M
	bn = u
	aU = ac
	aV = e7
	goto a7
a8:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bp + 1
bb:
	h = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	if h == 0 {
		goto b
	}
	bq = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[233])))
	fd = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[234])))
	fe = m.Env.PyDict_SetItem(m, h, fc, fd)
	a = m.M
	if fe < 0 {
		goto b
	}
	C = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	if C == 0 {
		goto b
	}
	br = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[235])))
	fg = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[236])))
	fh = m.Env.PyDict_SetItem(m, C, ff, fg)
	a = m.M
	if fh < 0 {
		goto b
	}
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[237])))
	fk = m.Env.PyDict_SetItem(m, h, fj, C)
	a = m.M
	if fk < 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto ai
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(fm)+28))
	if ad == 0 {
		aX = fl + 59867
		goto J
	}
	fn = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[238])))
	fo = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if bv == 0 {
		goto bc
	}
	fp = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, ad, bu)
	a = m.M
	D = fp
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = D
	if D == 0 {
		goto b
	}
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[238])))
	ft = m.Env.PyDict_SetItem(m, h, fs, D)
	a = m.M
	if ft < 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bw {
		goto aj
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bx
	if bx != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(fv)+16))
	if ae != 0 {
		goto be
	}
	aX = fu + 4667
	goto J
bc:
	fq = m.Env.PyObject_GetAttr(m, ad, bu)
	a = m.M
	D = fq
	goto bd
be:
	fw = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[239])))
	fx = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(fx)+72))
	if bz == 0 {
		goto bf
	}
	fy = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, ae, by)
	a = m.M
	E = fy
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	if E == 0 {
		goto b
	}
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(fB)+32))
	if bA != 0 {
		goto bh
	}
	aX = fA + 76058
	goto J
bf:
	fz = m.Env.PyObject_GetAttr(m, ae, by)
	a = m.M
	E = fz
	goto bg
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	K = m.Env.PyObject_VectorcallMethod(m, fD, b+96, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto ak
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bC
	if bC != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bD {
		goto al
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	if bE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bF {
		goto am
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bG
	if bG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bH
	if K == bH {
		goto M
	}
	bI = Fn8395(m, l0, K, b+156)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bJ {
		goto an
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bK
	if bK != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if bI == 1 {
		goto bi
	}
	if bI != 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bL {
		goto ao
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = bM
	if bM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	R = aU
	goto ah
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aU
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bN {
		goto N
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bO
	if bO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto aa
aQ:
	fN = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+84))
	if -1 < fO {
		goto i
	}
	if -1 < b5 {
		goto i
	}
	fP = *(*int32)(unsafe.Add(a, uint32(F)+84))
	if fP&1073741824 == 0 {
		goto i
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if fQ&64 == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)+172))
	if aY == 0 {
		goto bj
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if b6 < 1 {
		W = l1
		x = aj
		goto h
	}
	b7 = b6
	aZ = aY + 16
bk:
	fR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if fR == v {
		goto n
	}
	b8 = b7 + -1
	if b8 == 0 {
		W = l1
		x = aj
		goto h
	}
	b7 = b8
	aZ = aZ + 4
	goto bk
i:
	fT = m.Env.PyErr_GivenExceptionMatches(m, F, v)
	a = m.M
	a1 = fT
	goto ac
bj:
	a0 = F
bl:
	if a0 == 0 {
		goto bm
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a0)+128))
	if b9 != v {
		a0 = b9
		goto bl
	}
	goto n
bm:
	fS = m.G23
	a1 = base.B2i32(v == fS)
	goto ac
aS:
	cc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cc {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cc + 1
bn:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a3
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	k = m.Env.PyObject_VectorcallMethod(m, fX, b+96, int32(-2147483647), a3)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cd {
		goto ap
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ce
	if ce != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ap:
	ak = 222
	if k == 0 {
		c6 = ak
		c7 = a3
		goto aU
	}
	fY = m.G26
	if k == fY {
		goto aq
	}
	fZ = m.G14
	if k == fZ {
		goto aq
	}
	f0 = m.G5
	if k != f0 {
		goto bo
	}
aq:
	f1 = m.G26
	ch = base.B2i32(k == f1)
bp:
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ci {
		goto ar
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cj
	if cj != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	if ch == 0 {
		goto f
	}
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f3)+24))
	if H != 0 {
		goto bq
	}
	c5 = f2 + 4489
	goto aT
bo:
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if cg < cf {
		n = k
		J = ak
		o = cf
		goto e
	}
	ch = cg
	goto bp
as:
	n = al
	J = c4
	o = 0
	goto e
f:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cL {
		goto at
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = cM
	if cM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
at:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cN
	aq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aq == cN {
		goto O
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cO {
		goto O
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cP
	if cP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
O:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cQ
	ar = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ar == cQ {
		goto P
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cR {
		goto P
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cS
	if cS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
P:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cT
	as = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if as == cT {
		goto Q
	}
	cU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cU {
		goto Q
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cV
	if cV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Q:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	at = *(*int32)(unsafe.Add(a, uint32(cW)))
	gK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(cW))) = gK
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cX
	au = *(*int32)(unsafe.Add(a, uint32(b)+144))
	av = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if at == cX {
		goto R
	}
	cY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cY {
		goto R
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cZ
	if cZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
R:
	if av == 0 {
		goto S
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c0 {
		goto S
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c1
	if c1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
S:
	if au == 0 {
		goto c
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c2 {
		goto c
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = c3
	if c3 == 0 {
		eA = au
		goto ab
	}
	goto c
bq:
	ck = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ck {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ck + 1
br:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	l = m.Env.PyObject_VectorcallMethod(m, f5, b+96, int32(-2147483647), al)
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cl {
		goto au
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cm
	if cm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
au:
	if l == 0 {
		c4 = ak
		goto as
	}
	f6 = m.G26
	if l == f6 {
		goto av
	}
	f7 = m.G14
	if l == f7 {
		goto av
	}
	f8 = m.G5
	if l != f8 {
		goto bs
	}
av:
	f9 = m.G26
	cp = base.B2i32(l == f9)
bt:
	cq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cq {
		goto aw
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cr
	if cr != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aw:
	if cp != 0 {
		goto f
	}
	ga = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[243])))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if ct == 0 {
		goto bu
	}
	gd = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, a4, cs)
	a = m.M
	d = gd
bv:
	am = 223
	if d == 0 {
		c4 = am
		goto as
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gf = m.G33
	if a5 != gf {
		goto bw
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	if cu <= 1073741823 {
		goto bx
	}
	i = d
T:
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gt = m.G33
	if a7 != gt {
		goto by
	}
	cx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cx {
		w = I
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cx + 1
	gu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = gu
U:
	if S == 0 {
		n = al
		J = am
		o = i
		goto e
	}
	w = S
bz:
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gH
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	cy = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	gI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a8 = 2
	cz = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cA = 25
	cB = 31
	cC = 7
	cD = Fn8422(m, b+96, gI+gJ+a8, cz<<(uint(cA)%32)>>(uint(cB)%32)+int32(uint32(cz)>>(uint(a8)%32))&cC|(cy<<(uint(cA)%32)>>(uint(cB)%32)+int32(uint32(cy)>>(uint(a8)%32))&cC))
	a = m.M
	if cD != 0 {
		goto bA
	}
	n = w
	J = am
	o = i
	goto e
bs:
	cn = 0
	co = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cn <= co {
		cp = co
		goto bt
	}
	n = l
	J = ak
	o = cn
	goto e
bu:
	ge = m.Env.PyObject_GetAttr(m, a4, cs)
	a = m.M
	d = ge
	goto bv
ax:
	if 1073741823 < a6 {
		i = ao
		goto T
	}
	cw = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw != 0 {
		i = ao
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = ao
	goto T
bw:
	gg = m.G27
	if a5 != gg {
		goto bB
	}
	gh = m.G27
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+44))
	gj = m.T0[gi].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	an = gj
ay:
	if an != 0 {
		goto bC
	}
	n = d
	J = am
	o = 0
	goto e
bx:
	cv = cu + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cv
	ao = d
	a6 = cv
	goto ax
bB:
	gk = m.G25
	if a5 == gk {
		gl = m.G25
		gm = *(*int32)(unsafe.Add(a, uint32(gl)+44))
		gn = m.T0[gm].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		an = gn
		goto ay
	}
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[245])))
	gr = m.Env.PyObject_Format(m, d, gq)
	a = m.M
	an = gr
	goto ay
bC:
	gs = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = an
	a6 = gs
	goto ax
by:
	gv = m.G27
	if a7 == gv {
		gw = m.G27
		gx = *(*int32)(unsafe.Add(a, uint32(gw)+44))
		gy = m.T0[gx].(func(*base.Module, int32) int32)(m, I)
		a = m.M
		S = gy
		goto U
	}
	gz = m.G25
	if a7 == gz {
		gA = m.G25
		gB = *(*int32)(unsafe.Add(a, uint32(gA)+44))
		gC = m.T0[gB].(func(*base.Module, int32) int32)(m, I)
		a = m.M
		S = gC
		goto U
	}
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[245])))
	gF = m.Env.PyObject_Format(m, I, gE)
	a = m.M
	S = gF
	goto U
bA:
	cE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cE {
		goto az
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cF
	if cF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
az:
	cG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cG {
		goto aA
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cH
	if cH != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = cD
	if ap == 0 {
		goto f
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cJ {
		goto f
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cK
	if cK != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto f
aW:
	bb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	df = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < df {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = df + 1
bD:
	T = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if T != 0 {
		goto bE
	}
	bc = 0
aB:
	U = bc
	V = bb
	di = p
	goto aX
bE:
	dg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dg {
		bc = T
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dg + 1
	bc = T
	goto aB
aZ:
	bg = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dS {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dS + 1
bF:
	X = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if X != 0 {
		goto bG
	}
	bh = 0
aC:
	r = bh
	bi = q
	s = bg
	goto a0
bG:
	dT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dT {
		bh = X
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dT + 1
	bh = X
	goto aC
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	dV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dV {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dV + 1
bH:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dW
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	Y = m.Env.PyObject_VectorcallMethod(m, gX, b+88, int32(-2147483647), dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	dX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dX {
		goto aD
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dY
	if dY != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if Y == 0 {
		P = 225
		goto af
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dZ {
		goto aE
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d0
	if d0 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(gZ)+8))
	if z == 0 {
		el = gY + 79421
		em = 226
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	d1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d1 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = d1 + 1
bI:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d2
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	Z = m.Env.PyObject_VectorcallMethod(m, g1, b+88, int32(-2147483647), d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	d3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d3 {
		goto aF
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d4
	if d4 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if Z == 0 {
		P = 226
		goto af
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d5 {
		goto aG
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d6
	if d6 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aG:
	d7 = *(*int32)(unsafe.Add(a, uint32(e)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = bi
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d8
	if aI == d8 {
		goto V
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d9 {
		goto V
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ea
	if ea != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
V:
	if s == 0 {
		goto W
	}
	eb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eb {
		goto W
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ec
	if ec != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
W:
	if r == 0 {
		goto X
	}
	ed = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ed {
		goto X
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ee
	if ee != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	O = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aK == 0 {
		goto aH
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if g2 == O {
		goto aH
	}
	g3 = m.Env.PyException_SetTraceback(m, aK, O)
	a = m.M
aH:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+88))
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = aK
	if aL == 0 {
		goto Y
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ef {
		goto Y
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eg
	if eg != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
Y:
	if aJ == 0 {
		goto Z
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eh {
		goto Z
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ei
	if ei != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Z:
	if O == 0 {
		f = e
		g = x
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ej {
		f = e
		g = x
		goto a
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ek
	if ek != 0 {
		f = e
		g = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	f = e
	g = x
	goto a
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	eC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eC {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = eC + 1
bJ:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eD
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	aa = m.Env.PyObject_VectorcallMethod(m, hd, b+88, int32(-2147483647), eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	eE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eE {
		goto aI
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eF
	if eF != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if aa == 0 {
		f = l1
		g = 225
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eG {
		goto aJ
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eH
	if eH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	he = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(he)+8))
	if B == 0 {
		eI = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = eI + 79421
		hf = m.G17
		hg = *(*int32)(unsafe.Add(a, uint32(hf)))
		hh = m.Env.PyErr_Format(m, hg, eI+68169, b+48)
		a = m.M
		f = l1
		g = 226
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B
	eJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eJ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = eJ + 1
bK:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eK
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	ab = m.Env.PyObject_VectorcallMethod(m, hj, b+88, int32(-2147483647), eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ab
	eL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eL {
		goto aK
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eM
	if eM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if ab == 0 {
		f = l1
		g = 226
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eN {
		goto aL
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eO
	if eO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aL:
	eP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < eQ {
		goto g
	}
	hk = m.G5
	*(*int32)(unsafe.Add(a, uint32(hk))) = eQ + 1
	goto g
}
func Fn8774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cu, b, az, cv, S, aA, ae, aB, af, aC, cw, cx, ag, aD, ah, aE int32
	var T, cy, cz, cA, cB, cC, aF, ai, aj, aG, cD, aH, aI, ak, z, A int32
	var cE, cF, cG, cH, aJ, aK, h, c, cI, al, cJ, H, aL, aM, cK, cL int32
	var cM, aN, o, cN, aO, cO, aP, cP, cQ, w, aQ, aR, aS, aT, aU, aV int32
	var cR, cS, am, an, aW, aX, aY, aZ, a0, B, I, a1, a2, a3, a4, a5 int32
	var a6, a7, cT, cU, cV, cW, a8, cX, a9, cY, cZ, x, c0, ba, U, c1 int32
	var c2, c3, bb, e, bc, bd, c4, be, bf, V, c5, c6, c7, bg, i, c8 int32
	var bh, ao, c9, bi, da, db, s, ap, bj, bk, bl, bm, dc, W, dd, de int32
	var df, bn, t, bo, bp, aq, dg, dh, di, bq, br, dj, dk, dl, ar, as int32
	var at, au, bs, J, bt, bu, bv, bw, bx, by, dm, dn, K, bz, bA, bB int32
	var bC, bD, bE, bF, do, bG, dp, bH, dq, dr, d, bI, bJ, ds, dt, j int32
	var bK, bL, C, bM, bN, bO, du, dv, bP, bQ, bR, dw, av, X, bS, f int32
	var dx, bT, dy, dz, aw, bU, dA, dB, dC, dD, ax, bV, Y, bW, bX, bY int32
	var bZ, u, p, q, r, b0, b1, ay, b2, b3, b4, b5, y, D, E, F int32
	var G, b6, b7, L, N, O, P, b8, b9, ca, cb, cc, cd, k, l, n int32
	var ce, cf, cg, ch, ci, cj, g, ck, v, Z, cl, cm, aa, cn, co, Q int32
	var ab, dE, dF, dG, ac, cp, cq, ad, cr, cs, ct, R int32
	var dH int64
	_, _ = cA, dG
	cu = m.G0
	b = cu - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	az = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cv
	dH = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dH
	if l3 == 0 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto e
	}
	if S == 0 {
		goto p
	}
	aA = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto q
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 14609
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 29282
	cy = m.G16
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, T+107209, b)
	a = m.M
f:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad == 0 {
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cr {
		goto k
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cs
	if cs != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
k:
	ct = m.G1
	Fn8638(m, ct+14590, 335, ct+1614)
	a = m.M
	R = 0
g:
	m.G0 = b + 112
	return R
e:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ac == 0 {
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto f
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ab + 14609
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ab + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab + 29282
	dE = m.G16
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, ab+107209, b+32)
	a = m.M
	goto e
T:
	Q = z + 2
	goto d
U:
	Q = z + 3
	goto d
h:
	aK = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cI = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[249])))
	al = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[250])))
	cJ = *(*int32)(unsafe.Add(a, uint32(al)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cI, al, cJ)
	a = m.M
	if H == 0 {
		goto V
	}
	aL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aL {
		o = H
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aL + 1
	o = H
r:
	cN = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[251])))
	cO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if aP == 0 {
		goto W
	}
	cP = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, o, aO)
	a = m.M
	w = cP
X:
	if w != 0 {
		goto Y
	}
	bj = o
	bk = 0
	bl = 342
Z:
	bm = 0
	y = bj
	D = bm
	E = bm
	F = bk
	G = bl
i:
	b6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b6 {
		goto s
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b7
	if b7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	if F == 0 {
		k = D
		l = E
		n = G
		goto b
	}
	L = D
	N = E
	O = F
	P = G
t:
	b8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b8 {
		k = L
		l = N
		n = P
		goto b
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b9
	if b9 != 0 {
		k = L
		l = N
		n = P
		goto b
	}
	ca = L
	cb = N
	cc = O
	cd = P
aa:
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	k = ca
	l = cb
	n = cd
b:
	if l == 0 {
		goto l
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto l
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cf
	if cf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if k == 0 {
		g = n
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cg {
		g = n
		goto a
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ch
	if ch != 0 {
		g = n
		goto a
	}
	ci = k
	cj = n
ab:
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	g = cj
a:
	ck = m.G1
	Fn8638(m, ck+14590, g, ck+1614)
	a = m.M
	v = 0
j:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Z == 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cl {
		goto m
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cm
	if cm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
m:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aa == 0 {
		R = v
		goto g
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cn {
		R = v
		goto g
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = co
	if co != 0 {
		R = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	R = v
	goto g
u:
	aF = (2 - l2) & 3
	if aF == 0 {
		ak = l2
		goto ac
	}
	ai = l2
	aj = b + 64 + l2<<2
	aG = aF
ad:
	cD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cD == 0 {
		Q = ai
		goto d
	}
	aH = ai + 1
	aI = aG + -1
	if aI != 0 {
		ai = aH
		aj = aj + 4
		aG = aI
		goto ad
	}
	ak = aH
ac:
	if uint32(l2+1) < 3 {
		goto h
	}
	z = ak
	A = b + 64 + ak<<2
ae:
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	if cE == 0 {
		Q = z
		goto d
	}
	cF = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if cF != 0 {
		goto af
	}
	Q = z + 1
	goto d
Q:
	cB = m.G1
	cC = Fn8739(m, l3, aA, b+80, b+64, l2, S, cB+14609)
	a = m.M
	if cC < 0 {
		goto e
	}
	goto u
p:
	if l2 != 2 {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	goto h
q:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aC + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	cw = m.G1
	cx = Fn8739(m, l3, aA, b+80, b+64, l2, S, cw+14609)
	a = m.M
	if cx < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto u
R:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	goto q
af:
	cG = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if cG == 0 {
		goto T
	}
	cH = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if cH == 0 {
		goto U
	}
	aJ = z + 4
	if aJ != 2 {
		z = aJ
		A = A + 16
		goto ae
	}
	goto h
V:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto v
	}
	cK = m.G20
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, aM, cL)
	a = m.M
	if cM != 0 {
		goto ak
	}
	g = 342
	goto a
v:
	aN = Fn8634(m, al)
	a = m.M
	if aN != 0 {
		o = aN
		goto r
	}
	g = 342
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
W:
	cQ = m.Env.PyObject_GetAttr(m, o, aO)
	a = m.M
	w = cQ
	goto X
w:
	b5 = 0
	y = x
	D = b5
	E = ba
	F = b5
	G = 346
	goto i
c:
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b0 {
		goto x
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b1
	if b1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	ay = 0
	if q == ay {
		k = ay
		l = p
		n = r
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b2 {
		k = ay
		l = p
		n = r
		goto b
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b3
	b4 = 0
	if b3 != 0 {
		k = b4
		l = p
		n = r
		goto b
	}
	ca = b4
	cb = p
	cc = q
	cd = r
	goto aa
al:
	du = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dv = m.G13
	if du != dv {
		goto am
	}
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if bP <= 1073741823 {
		goto an
	}
	f = j
n:
	dx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dx)+64))
	if bT == 0 {
		goto ao
	}
	dy = m.G1
	dz = m.Env.Py_EnterRecursiveCall(m, dy+14230)
	a = m.M
	if dz == 0 {
		goto ap
	}
	u = d
	p = 0
	q = f
	r = C
	goto c
y:
	bO = 0
	u = bM
	p = bO
	q = bO
	r = bN
	goto c
z:
	do = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[252])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dp)+72))
	if bH == 0 {
		goto aq
	}
	dq = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, c, bG)
	a = m.M
	d = dq
ar:
	if d != 0 {
		goto as
	}
	g = 347
	goto a
at:
	dc = m.G1
	W = m.Env.PyObject_Str(m, s)
	a = m.M
	if W != 0 {
		goto au
	}
	y = i
	D = 0
	E = s
	F = e
	G = ap
	goto i
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	aS = m.Env.PyObject_IsInstance(m, h, w)
	a = m.M
	if aS == -1 {
		bM = w
		bN = 342
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	if aS == 0 {
		goto av
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aV + 1
aw:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cS = m.G32
	if cR == cS {
		goto ax
	}
	a0 = b + 84
	B = 0
	I = c
	a1 = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	a2 = Fn8624(m, I, a0, a1)
	a = m.M
	if B == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
C:
	if a2 != 0 {
		v = a2
		goto j
	}
	g = 343
	goto a
av:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cT = m.G25
	if a7 == cT {
		goto z
	}
	cU = m.G25
	cV = m.Env.PyType_IsSubtype(m, a7, cU)
	a = m.M
	if cV != 0 {
		goto z
	}
	cW = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[253])))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if a9 == 0 {
		goto az
	}
	cY = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a8)
	a = m.M
	x = cY
aA:
	if x != 0 {
		goto aB
	}
	g = 346
	goto a
ax:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aW {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aW + 1
aC:
	aX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aX {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aX + 1
aD:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	a0 = b + 80
	B = an
	I = am
	a1 = 2
	goto ay
az:
	cZ = m.Env.PyObject_GetAttr(m, c, a8)
	a = m.M
	x = cZ
	goto aA
aB:
	c0 = m.G1
	ba = 0
	U = m.Env.PyObject_Str(m, x)
	a = m.M
	if U == ba {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[254])))
	c2 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	c3 = m.G33
	if c2 == c3 {
		e = U
		goto aE
	}
	bb = Fn8775(m, U, c1)
	a = m.M
	if bb == 0 {
		goto w
	}
	e = bb
aE:
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto E
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	c4 = m.G1
	be = 0
	bf = 346
	V = m.Env.PyObject_Repr(m, h)
	a = m.M
	if V == 0 {
		L = be
		N = 0
		O = e
		P = bf
		goto t
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[254])))
	c6 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	c7 = m.G33
	if c6 == c7 {
		i = V
		goto F
	}
	bg = Fn8775(m, V, c5)
	a = m.M
	if bg != 0 {
		i = bg
		goto F
	}
	L = be
	N = 0
	O = e
	P = bf
	goto t
F:
	c8 = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[253])))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if bi == 0 {
		goto aF
	}
	da = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, ao, bh)
	a = m.M
	s = da
aG:
	ap = 346
	if s != 0 {
		goto at
	}
	bj = i
	bk = e
	bl = ap
	goto Z
aF:
	db = m.Env.PyObject_GetAttr(m, ao, bh)
	a = m.M
	s = db
	goto aG
au:
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[254])))
	de = *(*int32)(unsafe.Add(a, uint32(W)+4))
	df = m.G33
	if de == df {
		t = W
		goto G
	}
	bn = Fn8775(m, W, dd)
	a = m.M
	if bn != 0 {
		t = bn
		goto G
	}
	y = i
	D = 0
	E = s
	F = e
	G = ap
	goto i
G:
	bo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	aq = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	br = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	dj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ar = 25
	as = 31
	at = 2
	au = 7
	bs = *(*int32)(unsafe.Add(a, uint32(t)+16))
	J = Fn8776(m, b+80, 6, dj+dk+dl+40, br<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(br)>>(uint(at)%32))&au|(bq<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(bq)>>(uint(at)%32))&au)|(bs<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(bs)>>(uint(at)%32))&au))
	a = m.M
	if J == 0 {
		y = i
		D = t
		E = 0
		F = e
		G = 345
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	dm = m.G16
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	K = Fn8624(m, dn, b+76, -2147483647)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bz {
		goto L
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bA
	if bA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
L:
	bB = 345
	if K == 0 {
		g = bB
		goto a
	}
	bC = 0
	Fn8670(m, K, bC, bC)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bD {
		g = bB
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bE
	bF = 345
	if bE != 0 {
		g = bF
		goto a
	}
	ci = K
	cj = bF
	goto ab
aq:
	dr = m.Env.PyObject_GetAttr(m, c, bG)
	a = m.M
	d = dr
	goto ar
as:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bI + 1
aH:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bJ
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	j = m.Env.PyObject_VectorcallMethod(m, dt, b+80, int32(-2147483647), bJ)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bK {
		goto M
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	if bL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	C = 347
	if j != 0 {
		goto al
	}
	bM = d
	bN = C
	goto y
N:
	if 1073741823 < av {
		f = X
		goto n
	}
	bS = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		f = X
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = X
	goto n
am:
	bR = m.Env.PySequence_Tuple(m, j)
	a = m.M
	if bR != 0 {
		goto aI
	}
	u = d
	p = j
	q = 0
	r = C
	goto c
an:
	bQ = bP + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	av = bQ
	X = j
	goto N
aI:
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	av = dw
	X = bR
	goto N
O:
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		v = Y
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		v = Y
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	v = Y
	goto j
ao:
	ax = 0
	bV = m.Env.PyObject_Call(m, d, f, ax)
	a = m.M
	if bV == ax {
		u = d
		p = ax
		q = f
		r = C
		goto c
	}
	Y = bV
	goto O
ap:
	aw = 0
	bU = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, d, f, aw)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bU != 0 {
		Y = bU
		goto O
	}
	dA = m.Env.PyErr_Occurred(m)
	a = m.M
	if dA != 0 {
		u = d
		p = aw
		q = f
		r = C
		goto c
	}
	dB = m.G1
	dC = m.G24
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+53462)
	a = m.M
	u = d
	p = aw
	q = f
	r = C
	goto c
}
func Fn8834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ip = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[260])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 82082
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap + 29282
	fV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aO
	}
	b2 = ap + 7868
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
	fY = m.Env.PyErr_Format(m, fX, ap+107209, b)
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
	Fn8638(m, fE+82063, 885, fE+1614)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb + 82082
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb + 29282
	im = m.G16
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_Format(m, in, bb+107209, b+64)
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
	Fn8638(m, fo+82063, w, fo+1614)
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
	cc = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[262])))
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
	cb = Fn8634(m, bt)
	a = m.M
	if cb == 0 {
		goto w
	}
	y = cb
	goto x
aX:
	f4 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[261])))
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
	f2 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[249])))
	bt = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[250])))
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
	fL = Fn8739(m, l3, l1+l2<<2, b+144, b+96, l2, bj, fK+82082)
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
	b2 = ap + 8549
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
	ck = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[263])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[264])))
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
	ct = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[265])))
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
	cp = Fn8746(m, gl)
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
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[266])))
	cv = Fn8745(m, d, gs)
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
	gt = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[249])))
	bu = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[267])))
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
	cA = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[252])))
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
	c1 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[268])))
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
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[266])))
	c5 = Fn8800(m, O, gU)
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
	gV = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[249])))
	bx = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[267])))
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
	dd = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[252])))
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
	dh = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[269])))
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
	cz = Fn8634(m, bu)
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
	cE = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[268])))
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
	cI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[269])))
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
	gO = Fn8624(m, au, cS, cR)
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
	dI = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[268])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[266])))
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
	dS = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[269])))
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
	dc = Fn8634(m, bx)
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
	dn = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[268])))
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
	hg = Fn8624(m, ax, dy, dx)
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
	dO = Fn8746(m, hp)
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
	ek = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[269])))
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
	hD = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[249])))
	bH = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[267])))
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
	ed = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[252])))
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
	bD = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[270])))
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
	ae = Fn8624(m, hC, b+132, -2147483647)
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
	Fn8670(m, ae, bF, bF)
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
	ec = Fn8634(m, bH)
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
	et = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[268])))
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
	hY = Fn8624(m, aA, eH, eG)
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
	iv = Fn8835(m, c)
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
	iy = Fn8835(m, f)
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
	aP = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[261])))
	eY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eY {
		l = aP
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eY + 1
	l = aP
	goto b
bh:
	aM = Fn8825(m, c)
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
	ii = Fn8826(m, b+172)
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
func Fn9486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn9269(m, aV)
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
	Fn9426(m)
	a = m.M
	Fn9258(m, gF+46697, as, gF+3054)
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
	iT = Fn9425(m)
	a = m.M
	if iT != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cc
	iU = m.G1
	iV = m.G34
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, iU+56032, b+144)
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
	m.Env.PyErr_SetString(m, gN, gL+38944)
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
	gU = Fn9471(m, ae)
	a = m.M
	aW = gU
	goto ah
aZ:
	gT = Fn9470(m, ae)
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
	*(*int32)(unsafe.Add(a, uint32(j))) = cv + 59867
	gZ = m.G17
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = m.Env.PyErr_Format(m, g0, cv+68169, j)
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
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[271])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dQ + 22506
	hD = m.G17
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_Format(m, hE, dQ+68169, b+96)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ez + 59867
	hZ = m.G17
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h1 = m.Env.PyErr_Format(m, h0, ez+68169, b+16)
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
	hh = Fn9282(m, c3, hg)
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
	hp = m.Env.PyErr_Format(m, ho, hm+107293, b+112)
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
	dm = 29282
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dl + dm
	hq = m.G34
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, dl+56032, b+128)
	a = m.M
	bl = dk
	bm = bG
	goto j
bD:
	dm = 107829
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
		cc = ht + 29282
		cd = 0
		ce = dx
		goto B
	}
	hv = m.G1
	au = m.T0[a3].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if au == 0 {
		cc = hv + 107829
		cd = 1
		ce = dx
		goto B
	}
	hw = m.G1
	aF = m.T0[a3].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aF == 0 {
		cc = hw + 29282
		cd = 2
		ce = au
		goto B
	}
	dy = 0
	hx = m.T0[a3].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	hy = Fn9422(m, hx, 3)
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
	ak = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[272])))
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
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[273])))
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
	hP = Fn9418(m, al, V)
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
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[274])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eH + 59867
	h6 = m.G17
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_Format(m, h7, eH+68169, b+64)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eX + 58440
	il = m.G17
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, eX+68169, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eK + 59867
	ia = m.G17
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_Format(m, ib, eK+68169, b+80)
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
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[275])))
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
	eL = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[276])))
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
	A = Fn9251(m, an, bd, be)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fd + 7323
	iB = m.G17
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, fd+68169, b+48)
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
	Fn9280(m, d+16)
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
	ao = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[277])))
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
	ft = Fn9424(m, d, aP, b+172)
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
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[278])))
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
	i0 = Fn9418(m, aq, aa)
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
func Fn9581(m *base.Module, l0 int32) int32 {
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
	bb = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[279])))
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
	m.Env.PyErr_SetString(m, dV, dT+104496)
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
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[279]))) = l0
	at = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[280]))) = at
	aG = 0
	if at != 0 {
		goto U
	}
	b = aG
	c = 1
a:
	iu = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[279])))
	if dM == 0 {
		goto V
	}
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[280])))
	if b^1|base.B2i32(iw == 0) != 0 {
		aF = dM
		goto W
	}
	a9 = m.G1
	Fn9598(m, a9+45061, c, a9+2456)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[279])))
	if dN == 0 {
		goto e
	}
	aF = dN
W:
	ix = m.G1
	*(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[279]))) = 0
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
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[279])))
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
	bg = m.Env.PyImport_AddModuleRef(m, bf+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[281]))) = bg
	if bg == 0 {
		b = aG
		c = 1
		goto a
	}
	bh = m.G1
	bi = m.Env.PyImport_AddModuleRef(m, bh+69227)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[282]))) = bi
	if bi == 0 {
		b = aG
		c = 1
		goto a
	}
	bj = 0
	aH = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[279])))
	dX = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[281])))
	dY = m.Env.PyObject_SetAttrString(m, dW, aH+88977, dX)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aJ + 45066
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aJ + 58431
	bl = d + 64
	d0 = m.Env.PyOS_snprintf(m, bl, int32(200), aJ+79963, d+bk)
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
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[283]))) = bo
	if bo == 0 {
		b = bn
		c = 1
		goto a
	}
	bp = 0
	bq = m.G1
	br = m.Env.PyBytes_FromStringAndSize(m, bq+107829, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[284]))) = br
	if br == 0 {
		b = bp
		c = 1
		goto a
	}
	bs = 0
	bt = m.G1
	bu = m.Env.PyUnicode_FromStringAndSize(m, bt+107829, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[285]))) = bu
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
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3+511424+aM))))
	H = bw
	au = d4 | 65280
	s = aM + 1
ac:
	if au&1 == 0 {
		goto ad
	}
	d5 = m.G1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+511424+s))))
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
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(ea+510896+ay))))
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
	bz = d7 + 511424 + s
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
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8+511424+s+2))))
	aO = s + 3
	av = d9
	aP = X<<7&16256 + aN
	goto l
ag:
	ir = m.G1
	is = m.G6
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	m.Env.PyErr_SetString(m, it, ir+78467)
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
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(bH+511344+aB+68))))
	bI = ee & 511
	bJ = m.Env.PyBytes_FromStringAndSize(m, W+aU, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH+994004+aB+704))) = bJ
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
	*(*int32)(unsafe.Add(a, uint32(ed+994004+ay+200))) = aA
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
	eg = *(*int32)(unsafe.Add(a, uint32(ef+994004+aX)))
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
	*(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[286]))) = bQ
	if bQ == I {
		b = I
		c = aY
		goto a
	}
	ej = m.G1
	bR = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[287]))) = bR
	if bR == 0 {
		b = I
		c = aY
		goto a
	}
	aZ = 1
	ek = m.G1
	bS = m.Env.PyLong_FromLong(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[288]))) = bS
	if bS == 0 {
		b = I
		c = aZ
		goto a
	}
	el = m.G1
	bT = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[289]))) = bT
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
	bW = Fn9582(m, 0, bV+864880, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[290]))) = bW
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
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[290])))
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
	Fn9594(m, K, io, ip, iq)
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
	b1 = Fn9582(m, bZ, b0+864968, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[291]))) = b1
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
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[292])))
	if ew == 0 {
		goto ay
	}
	a1 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[279])))
	ey = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[293])))
	ez = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[294])))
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
	eC = m.Env.PyDict_GetItemString(m, a2, eB+45066)
	a = m.M
	if eC != 0 {
		goto az
	}
	b2 = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[279])))
	eE = m.Env.PyDict_SetItemString(m, a2, b2+45066, eD)
	a = m.M
	if eE < 0 {
		goto c
	}
az:
	eF = Fn9583(m)
	a = m.M
	if eF < 0 {
		goto c
	}
	eG = Fn9584(m)
	a = m.M
	if eG < 0 {
		goto c
	}
	eH = Fn9585(m)
	a = m.M
	if eH < 0 {
		goto c
	}
	eI = Fn9586(m)
	a = m.M
	if eI < 0 {
		goto c
	}
	eJ = Fn9587(m)
	a = m.M
	if eJ < 0 {
		goto c
	}
	b3 = 1
	a3 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[280])))
	eL = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[295])))
	eM = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[296])))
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
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[290])))
	bZ = es
	goto n
aA:
	k = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = eX
	iE = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = iE
	eY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = eY
	J = Fn9588(m, d+64, 13)
	a = m.M
	if J == 0 {
		b = 1
		c = 129
		goto a
	}
	b4 = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[280])))
	e0 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[309])))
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
	e2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[297])))
	e3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[310])))
	e4 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[280])))
	e5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[311])))
	t = Fn9589(m, Z+864608, e2, e3, e4, e5)
	a = m.M
	if t == 0 {
		b = 1
		c = 133
		goto a
	}
	e6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	b7 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[280])))
	e8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[297])))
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
	fa = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[298])))
	fb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[310])))
	fc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[280])))
	fd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[312])))
	u = Fn9589(m, aa+864624, fa, fb, fc, fd)
	a = m.M
	if u == 0 {
		b = 1
		c = 138
		goto a
	}
	fe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	ca = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[280])))
	fg = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[298])))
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
	fi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[300])))
	fj = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[310])))
	fk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[280])))
	fl = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[313])))
	v = Fn9589(m, ab+864640, fi, fj, fk, fl)
	a = m.M
	if v == 0 {
		b = 1
		c = 148
		goto a
	}
	fm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	cd = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[280])))
	fo = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[300])))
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
	fq = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[301])))
	fr = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[310])))
	fs = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[280])))
	ft = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[314])))
	w = Fn9589(m, ac+864656, fq, fr, fs, ft)
	a = m.M
	if w == 0 {
		b = 1
		c = 164
		goto a
	}
	fu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	cg = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[280])))
	fw = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[301])))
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
	fy = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[299])))
	fz = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[310])))
	fA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[280])))
	fB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[315])))
	x = Fn9589(m, ad+864672, fy, fz, fA, fB)
	a = m.M
	if x == 0 {
		b = 1
		c = 171
		goto a
	}
	fC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	cj = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[280])))
	fE = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[299])))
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
	fG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[303])))
	fH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[310])))
	fI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[280])))
	fJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[316])))
	y = Fn9589(m, ae+864688, fG, fH, fI, fJ)
	a = m.M
	if y == 0 {
		b = 1
		c = 182
		goto a
	}
	fK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	cm = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[280])))
	fM = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[303])))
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
	fO = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[305])))
	fP = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[310])))
	fQ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[280])))
	fR = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[317])))
	z = Fn9589(m, af+864704, fO, fP, fQ, fR)
	a = m.M
	if z == 0 {
		b = 1
		c = 192
		goto a
	}
	fS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	cp = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[280])))
	fU = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[305])))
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
	fW = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[302])))
	fX = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[310])))
	fY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[280])))
	fZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[318])))
	A = Fn9589(m, ag+864720, fW, fX, fY, fZ)
	a = m.M
	if A == 0 {
		b = 1
		c = 199
		goto a
	}
	f0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	cs = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[280])))
	f2 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[302])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[306])))
	f5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[310])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[280])))
	f7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[319])))
	B = Fn9589(m, ah+864736, f4, f5, f6, f7)
	a = m.M
	if B == 0 {
		b = 1
		c = 204
		goto a
	}
	f8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	cv = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[280])))
	ga = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[306])))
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
	gc = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[304])))
	gd = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[310])))
	ge = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[280])))
	gf = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[320])))
	C = Fn9589(m, ai+864752, gc, gd, ge, gf)
	a = m.M
	if C == 0 {
		b = 1
		c = 211
		goto a
	}
	gg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	cy = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[280])))
	gi = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[304])))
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
	gk = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[321])))
	gl = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[310])))
	gm = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[280])))
	gn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[322])))
	D = Fn9589(m, aj+864768, gk, gl, gm, gn)
	a = m.M
	if D == 0 {
		b = 1
		c = 221
		goto a
	}
	gp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	cB = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[280])))
	gr = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[321])))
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
	gt = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[323])))
	gu = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[310])))
	gv = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[280])))
	gw = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[324])))
	E = Fn9589(m, ak+864784, gt, gu, gv, gw)
	a = m.M
	if E == 0 {
		b = 1
		c = 274
		goto a
	}
	gx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	cE = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[280])))
	gz = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[323])))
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
	gB = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[325])))
	gC = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[310])))
	gD = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[280])))
	gE = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[326])))
	F = Fn9589(m, al+864800, gB, gC, gD, gE)
	a = m.M
	if F == 0 {
		b = 1
		c = 294
		goto a
	}
	gF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	cH = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[280])))
	gH = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[325])))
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
	gJ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[327])))
	gK = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[310])))
	gL = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[280])))
	gM = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[328])))
	G = Fn9589(m, am+864816, gJ, gK, gL, gM)
	a = m.M
	if G == 0 {
		b = 1
		c = 309
		goto a
	}
	gN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	cK = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[280])))
	gP = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[327])))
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
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[329])))
	gT = m.G5
	gU = m.Env.PyDict_SetItem(m, l, gS, gT)
	a = m.M
	if gU < 0 {
		e = a4
		f = l
		goto b
	}
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[330])))
	gX = m.G14
	gY = m.Env.PyDict_SetItem(m, l, gW, gX)
	a = m.M
	if gY < 0 {
		e = a4
		f = l
		goto b
	}
	an = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[308])))
	g0 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[310])))
	g1 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[280])))
	g2 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[331])))
	o = Fn9589(m, an+864832, gZ, g0, g1, g2)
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
	g4 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[280])))
	g5 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[308])))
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
	g7 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[332])))
	g8 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[310])))
	g9 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[280])))
	ha = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[333])))
	p = Fn9589(m, ap+864848, g7, g8, g9, ha)
	a = m.M
	if p == 0 {
		b = 1
		c = 477
		goto a
	}
	hb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	hc = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = a5
	cQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cQ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cQ + 1
aB:
	cR = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[280])))
	he = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[332])))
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
	hg = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[307])))
	hh = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[310])))
	hi = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[280])))
	hj = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[335])))
	q = Fn9589(m, aq+864864, hg, hh, hi, hj)
	a = m.M
	if q == 0 {
		b = 1
		c = 537
		goto a
	}
	hk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	hl = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = a6
	cU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cU + 1
aC:
	cV = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[280])))
	hn = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[307])))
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
	Fn9590(m, K, d+60, d+56, d+52)
	a = m.M
	cY = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[337])))
	L = Fn9591(m, hq, d+64, 1)
	a = m.M
	if L == 0 {
		goto G
	}
	hr = Fn9592(m, L)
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
	Fn9580(m, hs)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(d)+56))
	Fn9580(m, ht)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(d)+52))
	Fn9580(m, hu)
	a = m.M
aD:
	j = 1
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[303])))
	N = Fn9595(m, hC)
	a = m.M
	if N != 0 {
		goto aE
	}
	b = j
	c = 602
	goto a
G:
	Fn9580(m, L)
	a = m.M
	hv = m.G3
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = Fn9593(m, K, hw)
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
	Fn9594(m, K, hy, hz, hA)
	a = m.M
	goto aD
aE:
	c4 = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[280])))
	hE = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[338])))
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
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[305])))
	O = Fn9595(m, hH)
	a = m.M
	if O == 0 {
		b = j
		c = 603
		goto a
	}
	c7 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[280])))
	hJ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[339])))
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
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[302])))
	P = Fn9595(m, hM)
	a = m.M
	if P == 0 {
		b = j
		c = 604
		goto a
	}
	da = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[280])))
	hO = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[340])))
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
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[306])))
	Q = Fn9595(m, hR)
	a = m.M
	if Q == 0 {
		b = j
		c = 605
		goto a
	}
	dd = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[280])))
	hT = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[341])))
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
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[304])))
	R = Fn9595(m, hW)
	a = m.M
	if R == 0 {
		b = j
		c = 606
		goto a
	}
	dg = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[280])))
	hY = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[342])))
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
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[293])))
	S = Fn9595(m, h1)
	a = m.M
	if S == 0 {
		b = j
		c = 608
		goto a
	}
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[294])))
	dj = Fn9596(m, S, h3)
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
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[343])))
	dm = 0
	T = Fn9591(m, h5, dm, dm)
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
	ii = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[344])))
	ij = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[345])))
	ik = m.Env.PyDict_SetItem(m, r, ii, ij)
	a = m.M
	if ik < 0 {
		h = dz
		i = r
		goto d
	}
	dB = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[280])))
	im = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[346])))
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
	h6 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[280])))
	h7 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[343])))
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
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[343])))
	n = Fn9595(m, ia)
	a = m.M
	if n == 0 {
		b = j
		c = U
		goto a
	}
	ib = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[347])))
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
	ar = Fn9597(m, V, d+68, -2147483648)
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
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ar
	aE = Fn9597(m, ih, d+68, -2147483647)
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
	m.Env.PyErr_SetString(m, iB, iz+45061)
	a = m.M
	goto e
X:
	dQ = 0
	goto Y
}
func Fn10324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fk = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fk
	hC = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[350])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[352])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aA + 8373
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA + 29282
	fn = m.G16
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, aA+107209, b+16)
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
	Fn10082(m, fi+8346, 1400, fi+1036)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW + 8373
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW + 29282
	hz = m.G16
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_Format(m, hA, aW+107209, b+48)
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
	aB = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[353])))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[354])))
	if cd < 1 {
		goto S
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if fy != 28 {
		goto S
	}
	ce = m.G1
	cf = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[354]))) = cf
	G = *(*int32)(unsafe.Add(a, uint32(ce+1015396+cf<<2)+2852))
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
	fC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[355])))
	fD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[356])))
	fE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[357])))
	fF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[358])))
	fG = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[359])))
	s = Fn10292(m, fC, fB+5743, fD, H, fE, fF, fG)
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
	Fn10082(m, eF+8346, Z, eF+1036)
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
	fr = Fn10183(m, l3, bQ, b+80, bg, b+112, l2, az, fq+8373, bg)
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
	fm = Fn10183(m, l3, bQ, b+80, a9, b+112, l2, az, fl+8373, a9)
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
	hl = Fn10065(m, K, d0, b+148, b+152, b+156, dZ)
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
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[360])))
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
	Fn10082(m, co+34032, aC, co+1036)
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
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[361])))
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
	fL = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[362])))
	fM = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[363])))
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
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[364])))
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
	fQ = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[365])))
	fR = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[363])))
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
	cz = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[366])))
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
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[367])))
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
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[368])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = dK + 21364
	hc = m.G4
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = m.Env.PyErr_Format(m, hd, dK+107469, b)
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
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[369])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[370])))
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
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[371])))
	c4 = Fn10212(m, I, gh)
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
	bs = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[372])))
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
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	an = Fn10066(m, gu, b+84, -2147483647, aG)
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
	dh = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[360])))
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
	dj = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[374])))
	gJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(gJ)+64))
	if dk == 0 {
		goto bv
	}
	gK = m.G1
	gL = m.G5
	gM = m.G26
	gN = m.Env.Py_EnterRecursiveCall(m, gK+14230)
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
	m.Env.PyErr_SetString(m, gT, gR+53462)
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
	g4 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[360])))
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
	dM = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[376])))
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
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[377])))
	C = Fn10063(m, hr)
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
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hv
	eh = 0
	ei = Fn10066(m, L, aM, aL, eh)
	a = m.M
	Fn10049(m, as)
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
	F = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[379])))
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
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[380])))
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
