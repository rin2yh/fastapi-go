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
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a8 + 107899
	fO = m.G16
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, a8+107279, d+32)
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
	iG = m.Env.PyErr_Format(m, iF, iD+72199, d)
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
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = a6 + 107899
	fJ = m.G16
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, a6+107279, d+64)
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
	gq = m.Env.PyErr_Format(m, gp, gm+72199, d+16)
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
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bd + 75160
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bd + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bd + 107899
	gF = m.G16
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, bd+107279, b+176)
	a = m.M
b:
	gx = m.G1
	Fn780(m, gx+75133, 1413, gx+2244)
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
	Fn780(m, gn+75133, h, gn+2244)
	a = m.M
	a6 = e
	a7 = f
	a8 = g
	a9 = bt
	goto D
aO:
	cw = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[1])))
	bu = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[13])))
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
	gB = Fn927(m, l3, l1+l2<<2, b+232, bs, b+228, l2, bq, gA+75160, bs)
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
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bb + 75160
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bb + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bb + 107899
	gC = m.G16
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_Format(m, gD, bb+107279, b+208)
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
	bv = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[16])))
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
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[17])))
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
	ga = 29282
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f9 + ga
	iT = m.G34
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = m.Env.PyErr_Format(m, iU, f9+56102, b+160)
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
	g0 = m.Env.PyErr_Format(m, gZ, gX+107363, b+128)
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
	c3 = 29282
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c2 + c3
	g1 = m.G34
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, c2+56102, b+144)
	a = m.M
	b6 = bz
	b7 = c1
	goto x
bj:
	c3 = 107899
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
	dq = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[18])))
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
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[19])))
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
	dH = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[14])))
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
	bK = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[20])))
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
	f5 = 29282
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f4 + f5
	iP = m.G34
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = m.Env.PyErr_Format(m, iQ, f4+56102, b+112)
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
	bM = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[15])))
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
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[17])))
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
	bR = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[21])))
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
	d5 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[18])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[22])))
	d9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d9 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = d9 + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[23])))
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
		*(*int32)(unsafe.Add(a, uint32(b))) = ee + 29556
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = hU
		hV = m.G16
		hW = *(*int32)(unsafe.Add(a, uint32(hV)))
		hX = m.Env.PyErr_Format(m, hW, ee+29047, b)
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
	fe = 29282
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fd + fe
	im = m.G34
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_Format(m, in, fd+56102, b+64)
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
	id = m.Env.PyErr_Format(m, ic, ia+107363, b+32)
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
	eS = 29282
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eR + eS
	ie = m.G34
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = m.Env.PyErr_Format(m, ig, eR+56102, b+48)
	a = m.M
	V = bV
	W = c
	X = j
	Y = d
	Z = eQ
	goto h
ck:
	eS = 107899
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
	fe = 107899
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
	ix = m.Env.PyErr_Format(m, iw, iu+107363, b+80)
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
	fy = 29282
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fx + fy
	iy = m.G34
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_Format(m, iz, fx+56102, b+96)
	a = m.M
	bm = k
	bn = b2
	bo = fw
	goto l
cw:
	fy = 107899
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
	iK = m.Env.PyErr_Format(m, iJ, iH+10760, b+16)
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
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[24])))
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
	f5 = 107899
	goto bM
a9:
	ga = 107899
	goto ba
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
	hK = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[26])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aD + 60461
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD + 29282
	f2 = m.G16
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, aD+107279, b+48)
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
	Fn2591(m, fY+60439, 668, fY+2886)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bg + 60461
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bg + 29282
	hH = m.G16
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, bg+107279, b+80)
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
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[27])))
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
	Fn2591(m, fz+60439, J, fz+2886)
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
	f6 = Fn2694(m, l3, ch, b+112, br, b+136, l2, aC, f5+60461, br)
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
	f1 = Fn2694(m, l3, ch, b+112, bn, b+136, l2, aC, f0+60461, bn)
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
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[28])))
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
	gh = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[29])))
	bA = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[30])))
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
	dr = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[31])))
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
	Fn2591(m, eF+60439, G, eF+2886)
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
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[32])))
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
	gA = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[29])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[33])))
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
	c4 = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[34])))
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
	dt = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[35])))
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
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[32])))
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
	m.Env.PyErr_SetString(m, gZ, gX+53532)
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
	g6 = m.Env.PyErr_Format(m, g5, g3+107363, b)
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
	g9 = m.Env.PyErr_Format(m, g8, dH+56102, b+16)
	a = m.M
	r = dG
	s = f
	t = g
	u = bU
	goto b
b1:
	dI = 107899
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
	he = m.Env.PyErr_Format(m, hd, dU+56102, b+32)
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
	dV = 107899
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
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[32])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[36])))
	eT = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < eT {
		ax = b4
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eT + 1
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[36])))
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
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[37])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = aQ
	ib = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ib
	aR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[44])))
	aS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[45])))
	aT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[46])))
	Q = Fn3812(m, b+264, b+272, aR, aS, aT, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[47]))) = Q
	if Q == 0 {
		goto a
	}
	y = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aX
	ic = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ic
	aY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[44])))
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[51])))
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[52])))
	R = Fn3812(m, b+256, b+272, aY, aZ, a0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[53]))) = R
	if R == 0 {
		goto a
	}
	F = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a1
	id = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = id
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[44])))
	a3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[55])))
	a4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[56])))
	S = Fn3812(m, b+248, b+272, a2, a3, a4, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[57]))) = S
	if S == 0 {
		goto a
	}
	A = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = a7
	ie = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ie
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[44])))
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[59])))
	ba = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[60])))
	T = Fn3812(m, b+240, b+272, a8, a9, ba, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[61]))) = T
	if T == 0 {
		goto a
	}
	s = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bf
	ig = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ig
	bg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[44])))
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[68])))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[69])))
	U = Fn3812(m, b+232, b+272, bg, bh, bi, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[70]))) = U
	if U == 0 {
		goto a
	}
	G = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bj
	ih = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ih
	bk = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[44])))
	bl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[73])))
	bm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[74])))
	V = Fn3812(m, b+224, b+272, bk, bl, bm, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[75]))) = V
	if V == 0 {
		goto a
	}
	H = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bn
	ii = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ii
	bo = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[44])))
	bp = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[73])))
	bq = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[77])))
	W = Fn3812(m, b+216, b+272, bo, bp, bq, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[78]))) = W
	if W == 0 {
		goto a
	}
	I = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = br
	ij = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ij
	bs = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[44])))
	bt = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[73])))
	bu = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[80])))
	X = Fn3812(m, b+208, b+272, bs, bt, bu, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[81]))) = X
	if X == 0 {
		goto a
	}
	J = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bv
	ik = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ik
	bw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[44])))
	bx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[73])))
	by = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[83])))
	Y = Fn3812(m, b+200, b+272, bw, bx, by, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[84]))) = Y
	if Y == 0 {
		goto a
	}
	K = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bz
	il = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = il
	bA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[44])))
	bB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[73])))
	bC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[86])))
	Z = Fn3812(m, b+192, b+272, bA, bB, bC, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[87]))) = Z
	if Z == 0 {
		goto a
	}
	c = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = bT
	im = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = base.I64_rotl(im, int64(32))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = b0
	in = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = in
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	io = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = io
	aa = Fn3812(m, b+184, b+272, cf, ce, cd, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))) = aa
	if aa == 0 {
		goto a
	}
	q = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cq
	ip = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ip
	cr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[44])))
	cs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[134])))
	ct = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[135])))
	ab = Fn3812(m, b+176, b+272, cr, cs, ct, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[136]))) = ab
	if ab == 0 {
		goto a
	}
	D = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cv
	iq = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = iq
	cw = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[44])))
	cx = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[45])))
	cy = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[139])))
	ac = Fn3812(m, b+168, b+272, cw, cx, cy, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[140]))) = ac
	if ac == 0 {
		goto a
	}
	t = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cz
	ad = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ag
	cA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[44])))
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[141])))
	cC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[142])))
	ir = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ir
	ah = Fn3812(m, b+160, b+272, cA, cB, cC, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[144]))) = ah
	if ah == 0 {
		goto a
	}
	e = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	is = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = is
	ai = Fn3812(m, b+152, b+272, c6, c5, c4, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165]))) = ai
	if ai == 0 {
		goto a
	}
	u = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = da
	db = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = db
	it = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = it
	dc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[44])))
	dd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[168])))
	de = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[169])))
	aj = Fn3812(m, b+144, b+272, dc, dd, de, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[170]))) = aj
	if aj == 0 {
		goto a
	}
	v = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dj
	iu = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iu
	dk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[44])))
	dl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[175])))
	dm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[176])))
	ak = Fn3812(m, b+136, b+272, dk, dl, dm, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[177]))) = ak
	if ak == 0 {
		goto a
	}
	f = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dM
	al = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = al
	dN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	dO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	dP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	iv = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iv
	am = Fn3812(m, b+128, b+272, dN, dO, dP, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181]))) = am
	if am == 0 {
		goto a
	}
	w = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dU
	iw = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iw
	dV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	dW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[183])))
	dX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[184])))
	an = Fn3812(m, b+120, b+272, dV, dW, dX, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[185]))) = an
	if an == 0 {
		goto a
	}
	x = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = d1
	ao = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ao
	ix = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ix
	d2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[44])))
	d3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[187])))
	d4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[188])))
	ap = Fn3812(m, b+112, b+272, d2, d3, d4, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[189]))) = ap
	if ap == 0 {
		goto a
	}
	p = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eh
	iy = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = iy
	ei = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44])))
	ej = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[193])))
	ek = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[194])))
	aq = Fn3812(m, b+104, b+272, ei, ej, ek, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[195]))) = aq
	if aq == 0 {
		goto a
	}
	g = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = el
	em = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = em
	en = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = er
	es = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = es
	et = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = eA
	iz = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iz
	eB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	eK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	eL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[44])))
	iA = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = iA
	ar = Fn3812(m, b+96, b+272, eL, eK, eJ, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199]))) = ar
	if ar == 0 {
		goto a
	}
	h = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = e1
	iB = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iB
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[200])))
	fb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	fc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	iC = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = iC
	as = Fn3812(m, b+88, b+272, fc, fb, fa, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203]))) = as
	if as == 0 {
		goto a
	}
	i = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fs
	iD = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iD
	ft = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[204])))
	fC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[205])))
	fD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	iE = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iE
	at = Fn3812(m, b+80, b+272, fD, fC, fB, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[207]))) = at
	if at == 0 {
		goto a
	}
	j = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fT
	iF = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iF
	fU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[208])))
	f3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[209])))
	f4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	iG = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iG
	au = Fn3812(m, b+72, b+272, f4, f3, f2, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[211]))) = au
	if au == 0 {
		goto a
	}
	k = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gk
	iH = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iH
	gl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[212])))
	gv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[213])))
	gw = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	iI = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[214])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = iI
	av = Fn3812(m, b+64, b+272, gw, gv, gu, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[215]))) = av
	if av == 0 {
		goto a
	}
	l = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = gM
	iJ = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iJ
	gN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[216])))
	gW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[217])))
	gX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	iK = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = iK
	aw = Fn3812(m, b+56, b+272, gX, gW, gV, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[219]))) = aw
	if aw == 0 {
		goto a
	}
	n = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hd
	iL = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iL
	he = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[220])))
	hn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[221])))
	ho = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	iM = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = iM
	ax = Fn3812(m, b+48, b+272, ho, hn, hm, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[223]))) = ax
	if ax == 0 {
		goto a
	}
	o = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hE
	iN = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = iN
	hF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[224])))
	hO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[225])))
	hP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
	iO = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = iO
	ay = Fn3812(m, b+40, b+272, hP, hO, hN, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[227]))) = ay
	if ay == 0 {
		goto a
	}
	z = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hS
	az = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = az
	iP = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iP
	hT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[44])))
	hU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[229])))
	hV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[230])))
	aA = Fn3812(m, b+32, b+272, hT, hU, hV, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[231]))) = aA
	if aA == 0 {
		goto a
	}
	E = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hX
	iQ = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iQ
	hY = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[44])))
	hZ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[234])))
	h0 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[235])))
	aB = Fn3812(m, b+24, b+272, hY, hZ, h0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[236]))) = aB
	if aB == 0 {
		goto a
	}
	B = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h2
	aC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aC
	iR = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iR
	h3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44])))
	h4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[102])))
	h5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[239])))
	aD = Fn3812(m, b+16, b+272, h3, h4, h5, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[240]))) = aD
	if aD == 0 {
		goto a
	}
	C = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = h7
	aE = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aE
	iS = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iS
	h8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[44])))
	h9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[243])))
	ia = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[244])))
	aF = Fn3812(m, b+8, b+272, h8, h9, ia, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[245]))) = aF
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
func Fn8457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8178(m, l0)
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
	Fn8430(m, 0)
	a = m.M
	eX = m.G1
	Fn8167(m, eX+50855, g, eX+1010)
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
	hb = m.Env.PyErr_Format(m, ha, eB+68239, b+32)
	a = m.M
	f = l1
	g = 234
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
	aj = 229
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
	fM = Fn8414(m, F, v)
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
	Fn8167(m, ca+50823, 229, ca+1010)
	a = m.M
	Fn8415(m, l1, b+140, b+132, b+136)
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
	gO = m.Env.PyErr_Format(m, gN, gL+68239, b+16)
	a = m.M
	c6 = 231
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
	Fn8415(m, L, b+128, b+124, b+120)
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
	Fn8415(m, e, b+144, b+148, b+152)
	a = m.M
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(gV)+24))
	if y != 0 {
		goto a1
	}
	el = gU + 4489
	em = 234
a2:
	*(*int32)(unsafe.Add(a, uint32(b))) = el
	g4 = m.G1
	g5 = m.G17
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, g4+68239, b)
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
	fJ = m.Env.PyErr_Format(m, fI, fG+68239, b+80)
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
	bj = 226
	if l2 == 0 {
		f = l1
		g = bj
		goto a
	}
	e2 = m.G1
	e3 = m.G16
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	m.Env.PyErr_SetString(m, e4, e2+68829)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo + 59937
	e9 = m.G17
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_Format(m, fa, bo+68239, b+64)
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
	fc = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[246])))
	fd = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[247])))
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
	ff = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[248])))
	fg = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[249])))
	fh = m.Env.PyDict_SetItem(m, C, ff, fg)
	a = m.M
	if fh < 0 {
		goto b
	}
	fi = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[250])))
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
		aX = fl + 59937
		goto J
	}
	fn = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[251])))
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
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[251])))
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
	by = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[252])))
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
	aX = fA + 76128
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
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[253])))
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
	bI = Fn8429(m, l0, K, b+156)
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
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[254])))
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
	ak = 231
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
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[255])))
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
	cs = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[256])))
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
	am = 232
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
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[257])))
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
	cD = Fn8461(m, b+96, gI+gJ+a8, cz<<(uint(cA)%32)>>(uint(cB)%32)+int32(uint32(cz)>>(uint(a8)%32))&cC|(cy<<(uint(cA)%32)>>(uint(cB)%32)+int32(uint32(cy)>>(uint(a8)%32))&cC))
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
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[258])))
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
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[258])))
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
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[259])))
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
		P = 234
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
		el = gY + 79491
		em = 235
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
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[259])))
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
		P = 235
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
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[259])))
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
		g = 234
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
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = eI + 79491
		hf = m.G17
		hg = *(*int32)(unsafe.Add(a, uint32(hf)))
		hh = m.Env.PyErr_Format(m, hg, eI+68239, b+48)
		a = m.M
		f = l1
		g = 235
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
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[259])))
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
		g = 235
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
func Fn8873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ip = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[261])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 82152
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
	fY = m.Env.PyErr_Format(m, fX, ap+107279, b)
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
	Fn8677(m, fE+82133, 885, fE+1614)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb + 82152
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb + 29282
	im = m.G16
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_Format(m, in, bb+107279, b+64)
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
	Fn8677(m, fo+82133, w, fo+1614)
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
	cc = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[265])))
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
	cb = Fn8673(m, bt)
	a = m.M
	if cb == 0 {
		goto w
	}
	y = cb
	goto x
aX:
	f4 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[262])))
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
	f2 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[263])))
	bt = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[264])))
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
	fL = Fn8778(m, l3, l1+l2<<2, b+144, b+96, l2, bj, fK+82152)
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
	ck = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[266])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[267])))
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
	ct = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[268])))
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
	cp = Fn8785(m, gl)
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
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[269])))
	cv = Fn8784(m, d, gs)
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
	gt = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[263])))
	bu = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[270])))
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
	cA = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[271])))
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
	c1 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[272])))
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
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[269])))
	c5 = Fn8839(m, O, gU)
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
	gV = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[263])))
	bx = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[270])))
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
	dd = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[271])))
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
	dh = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[273])))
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
	cz = Fn8673(m, bu)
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
	cE = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[272])))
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
	cI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[273])))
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
	gO = Fn8663(m, au, cS, cR)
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
	dI = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[272])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[269])))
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
	dS = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[273])))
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
	dc = Fn8673(m, bx)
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
	dn = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[272])))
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
	hg = Fn8663(m, ax, dy, dx)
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
	dO = Fn8785(m, hp)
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
	ek = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[273])))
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
	hD = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[263])))
	bH = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[270])))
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
	ed = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[271])))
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
	bD = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[274])))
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
	ae = Fn8663(m, hC, b+132, -2147483647)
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
	Fn8709(m, ae, bF, bF)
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
	ec = Fn8673(m, bH)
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
	et = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[272])))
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
	hY = Fn8663(m, aA, eH, eG)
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
	iv = Fn8874(m, c)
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
	iy = Fn8874(m, f)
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
	aP = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[262])))
	eY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eY {
		l = aP
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eY + 1
	l = aP
	goto b
bh:
	aM = Fn8864(m, c)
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
	ii = Fn8865(m, b+172)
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
func Fn9620(m *base.Module, l0 int32) int32 {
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
	bb = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[275])))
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
	m.Env.PyErr_SetString(m, dV, dT+104566)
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
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[275]))) = l0
	at = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[276]))) = at
	aG = 0
	if at != 0 {
		goto U
	}
	b = aG
	c = 1
a:
	iu = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[275])))
	if dM == 0 {
		goto V
	}
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[276])))
	if b^1|base.B2i32(iw == 0) != 0 {
		aF = dM
		goto W
	}
	a9 = m.G1
	Fn9637(m, a9+45107, c, a9+2456)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[275])))
	if dN == 0 {
		goto e
	}
	aF = dN
W:
	ix = m.G1
	*(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[275]))) = 0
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
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[275])))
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
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[277]))) = bg
	if bg == 0 {
		b = aG
		c = 1
		goto a
	}
	bh = m.G1
	bi = m.Env.PyImport_AddModuleRef(m, bh+69297)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[278]))) = bi
	if bi == 0 {
		b = aG
		c = 1
		goto a
	}
	bj = 0
	aH = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[275])))
	dX = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[277])))
	dY = m.Env.PyObject_SetAttrString(m, dW, aH+89047, dX)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aJ + 45112
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aJ + 58501
	bl = d + 64
	d0 = m.Env.PyOS_snprintf(m, bl, int32(200), aJ+80033, d+bk)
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
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[279]))) = bo
	if bo == 0 {
		b = bn
		c = 1
		goto a
	}
	bp = 0
	bq = m.G1
	br = m.Env.PyBytes_FromStringAndSize(m, bq+107899, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[280]))) = br
	if br == 0 {
		b = bp
		c = 1
		goto a
	}
	bs = 0
	bt = m.G1
	bu = m.Env.PyUnicode_FromStringAndSize(m, bt+107899, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[281]))) = bu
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
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3+512768+aM))))
	H = bw
	au = d4 | 65280
	s = aM + 1
ac:
	if au&1 == 0 {
		goto ad
	}
	d5 = m.G1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+512768+s))))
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
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(ea+512240+ay))))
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
	bz = d7 + 512768 + s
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
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8+512768+s+2))))
	aO = s + 3
	av = d9
	aP = X<<7&16256 + aN
	goto l
ag:
	ir = m.G1
	is = m.G6
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	m.Env.PyErr_SetString(m, it, ir+78537)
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
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(bH+512688+aB+68))))
	bI = ee & 511
	bJ = m.Env.PyBytes_FromStringAndSize(m, W+aU, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH+997108+aB+704))) = bJ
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
	*(*int32)(unsafe.Add(a, uint32(ed+997108+ay+200))) = aA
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
	eg = *(*int32)(unsafe.Add(a, uint32(ef+997108+aX)))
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
	*(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[282]))) = bQ
	if bQ == I {
		b = I
		c = aY
		goto a
	}
	ej = m.G1
	bR = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[283]))) = bR
	if bR == 0 {
		b = I
		c = aY
		goto a
	}
	aZ = 1
	ek = m.G1
	bS = m.Env.PyLong_FromLong(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[284]))) = bS
	if bS == 0 {
		b = I
		c = aZ
		goto a
	}
	el = m.G1
	bT = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[285]))) = bT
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
	bW = Fn9621(m, 0, bV+867232, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[286]))) = bW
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
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[286])))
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
	Fn9633(m, K, io, ip, iq)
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
	b1 = Fn9621(m, bZ, b0+867320, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[287]))) = b1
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
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[288])))
	if ew == 0 {
		goto ay
	}
	a1 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[275])))
	ey = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[289])))
	ez = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[290])))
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
	eC = m.Env.PyDict_GetItemString(m, a2, eB+45112)
	a = m.M
	if eC != 0 {
		goto az
	}
	b2 = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[275])))
	eE = m.Env.PyDict_SetItemString(m, a2, b2+45112, eD)
	a = m.M
	if eE < 0 {
		goto c
	}
az:
	eF = Fn9622(m)
	a = m.M
	if eF < 0 {
		goto c
	}
	eG = Fn9623(m)
	a = m.M
	if eG < 0 {
		goto c
	}
	eH = Fn9624(m)
	a = m.M
	if eH < 0 {
		goto c
	}
	eI = Fn9625(m)
	a = m.M
	if eI < 0 {
		goto c
	}
	eJ = Fn9626(m)
	a = m.M
	if eJ < 0 {
		goto c
	}
	b3 = 1
	a3 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[276])))
	eL = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[291])))
	eM = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[292])))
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
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[286])))
	bZ = es
	goto n
aA:
	k = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = eX
	iE = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = iE
	eY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = eY
	J = Fn9627(m, d+64, 13)
	a = m.M
	if J == 0 {
		b = 1
		c = 129
		goto a
	}
	b4 = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[276])))
	e0 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[305])))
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
	e2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[293])))
	e3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[306])))
	e4 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[276])))
	e5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[307])))
	t = Fn9628(m, Z+866960, e2, e3, e4, e5)
	a = m.M
	if t == 0 {
		b = 1
		c = 133
		goto a
	}
	e6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	b7 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[276])))
	e8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[293])))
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
	fa = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[294])))
	fb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[306])))
	fc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[276])))
	fd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[308])))
	u = Fn9628(m, aa+866976, fa, fb, fc, fd)
	a = m.M
	if u == 0 {
		b = 1
		c = 138
		goto a
	}
	fe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	ca = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[276])))
	fg = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[294])))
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
	fi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[296])))
	fj = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[306])))
	fk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[276])))
	fl = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[309])))
	v = Fn9628(m, ab+866992, fi, fj, fk, fl)
	a = m.M
	if v == 0 {
		b = 1
		c = 148
		goto a
	}
	fm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	cd = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[276])))
	fo = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[296])))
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
	fq = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[297])))
	fr = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[306])))
	fs = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[276])))
	ft = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[310])))
	w = Fn9628(m, ac+867008, fq, fr, fs, ft)
	a = m.M
	if w == 0 {
		b = 1
		c = 164
		goto a
	}
	fu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	cg = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[276])))
	fw = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[297])))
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
	fy = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[295])))
	fz = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[306])))
	fA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[276])))
	fB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[311])))
	x = Fn9628(m, ad+867024, fy, fz, fA, fB)
	a = m.M
	if x == 0 {
		b = 1
		c = 171
		goto a
	}
	fC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	cj = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[276])))
	fE = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[295])))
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
	fG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[299])))
	fH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[306])))
	fI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[276])))
	fJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[312])))
	y = Fn9628(m, ae+867040, fG, fH, fI, fJ)
	a = m.M
	if y == 0 {
		b = 1
		c = 182
		goto a
	}
	fK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	cm = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[276])))
	fM = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[299])))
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
	fO = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[301])))
	fP = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[306])))
	fQ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[276])))
	fR = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[313])))
	z = Fn9628(m, af+867056, fO, fP, fQ, fR)
	a = m.M
	if z == 0 {
		b = 1
		c = 192
		goto a
	}
	fS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	cp = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[276])))
	fU = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[301])))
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
	fW = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[298])))
	fX = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[306])))
	fY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[276])))
	fZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[314])))
	A = Fn9628(m, ag+867072, fW, fX, fY, fZ)
	a = m.M
	if A == 0 {
		b = 1
		c = 199
		goto a
	}
	f0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	cs = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[276])))
	f2 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[298])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[302])))
	f5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[306])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[276])))
	f7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[315])))
	B = Fn9628(m, ah+867088, f4, f5, f6, f7)
	a = m.M
	if B == 0 {
		b = 1
		c = 204
		goto a
	}
	f8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	cv = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[276])))
	ga = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[302])))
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
	gc = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[300])))
	gd = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[306])))
	ge = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[276])))
	gf = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[316])))
	C = Fn9628(m, ai+867104, gc, gd, ge, gf)
	a = m.M
	if C == 0 {
		b = 1
		c = 211
		goto a
	}
	gg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	cy = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[276])))
	gi = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[300])))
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
	gk = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[317])))
	gl = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[306])))
	gm = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[276])))
	gn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[318])))
	D = Fn9628(m, aj+867120, gk, gl, gm, gn)
	a = m.M
	if D == 0 {
		b = 1
		c = 221
		goto a
	}
	gp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	cB = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[276])))
	gr = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[317])))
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
	gt = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[319])))
	gu = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[306])))
	gv = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[276])))
	gw = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[320])))
	E = Fn9628(m, ak+867136, gt, gu, gv, gw)
	a = m.M
	if E == 0 {
		b = 1
		c = 274
		goto a
	}
	gx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	cE = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[276])))
	gz = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[319])))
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
	gB = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[321])))
	gC = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[306])))
	gD = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[276])))
	gE = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[322])))
	F = Fn9628(m, al+867152, gB, gC, gD, gE)
	a = m.M
	if F == 0 {
		b = 1
		c = 294
		goto a
	}
	gF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	cH = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[276])))
	gH = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[321])))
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
	gJ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[323])))
	gK = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[306])))
	gL = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[276])))
	gM = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[324])))
	G = Fn9628(m, am+867168, gJ, gK, gL, gM)
	a = m.M
	if G == 0 {
		b = 1
		c = 309
		goto a
	}
	gN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	cK = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[276])))
	gP = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[323])))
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
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[325])))
	gT = m.G5
	gU = m.Env.PyDict_SetItem(m, l, gS, gT)
	a = m.M
	if gU < 0 {
		e = a4
		f = l
		goto b
	}
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[326])))
	gX = m.G14
	gY = m.Env.PyDict_SetItem(m, l, gW, gX)
	a = m.M
	if gY < 0 {
		e = a4
		f = l
		goto b
	}
	an = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[304])))
	g0 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[306])))
	g1 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[276])))
	g2 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[327])))
	o = Fn9628(m, an+867184, gZ, g0, g1, g2)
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
	g4 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[276])))
	g5 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[304])))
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
	g7 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[328])))
	g8 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[306])))
	g9 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[276])))
	ha = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[329])))
	p = Fn9628(m, ap+867200, g7, g8, g9, ha)
	a = m.M
	if p == 0 {
		b = 1
		c = 477
		goto a
	}
	hb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	hc = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = a5
	cQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cQ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cQ + 1
aB:
	cR = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[276])))
	he = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[328])))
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
	hg = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[303])))
	hh = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[306])))
	hi = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[276])))
	hj = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[331])))
	q = Fn9628(m, aq+867216, hg, hh, hi, hj)
	a = m.M
	if q == 0 {
		b = 1
		c = 537
		goto a
	}
	hk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	hl = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = a6
	cU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cU + 1
aC:
	cV = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[276])))
	hn = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[303])))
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
	Fn9629(m, K, d+60, d+56, d+52)
	a = m.M
	cY = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[333])))
	L = Fn9630(m, hq, d+64, 1)
	a = m.M
	if L == 0 {
		goto G
	}
	hr = Fn9631(m, L)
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
	Fn9619(m, hs)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(d)+56))
	Fn9619(m, ht)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(d)+52))
	Fn9619(m, hu)
	a = m.M
aD:
	j = 1
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[299])))
	N = Fn9634(m, hC)
	a = m.M
	if N != 0 {
		goto aE
	}
	b = j
	c = 602
	goto a
G:
	Fn9619(m, L)
	a = m.M
	hv = m.G3
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = Fn9632(m, K, hw)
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
	Fn9633(m, K, hy, hz, hA)
	a = m.M
	goto aD
aE:
	c4 = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[276])))
	hE = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[334])))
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
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[301])))
	O = Fn9634(m, hH)
	a = m.M
	if O == 0 {
		b = j
		c = 603
		goto a
	}
	c7 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[276])))
	hJ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[335])))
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
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[298])))
	P = Fn9634(m, hM)
	a = m.M
	if P == 0 {
		b = j
		c = 604
		goto a
	}
	da = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[276])))
	hO = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[336])))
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
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[302])))
	Q = Fn9634(m, hR)
	a = m.M
	if Q == 0 {
		b = j
		c = 605
		goto a
	}
	dd = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[276])))
	hT = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[337])))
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
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[300])))
	R = Fn9634(m, hW)
	a = m.M
	if R == 0 {
		b = j
		c = 606
		goto a
	}
	dg = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[276])))
	hY = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[338])))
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
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[289])))
	S = Fn9634(m, h1)
	a = m.M
	if S == 0 {
		b = j
		c = 608
		goto a
	}
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[290])))
	dj = Fn9635(m, S, h3)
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
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[339])))
	dm = 0
	T = Fn9630(m, h5, dm, dm)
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
	ii = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[340])))
	ij = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[341])))
	ik = m.Env.PyDict_SetItem(m, r, ii, ij)
	a = m.M
	if ik < 0 {
		h = dz
		i = r
		goto d
	}
	dB = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[276])))
	im = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[342])))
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
	h6 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[276])))
	h7 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[339])))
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
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[339])))
	n = Fn9634(m, ia)
	a = m.M
	if n == 0 {
		b = j
		c = U
		goto a
	}
	ib = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[343])))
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
	ar = Fn9636(m, V, d+68, -2147483648)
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
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ar
	aE = Fn9636(m, ih, d+68, -2147483647)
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
	m.Env.PyErr_SetString(m, iB, iz+45107)
	a = m.M
	goto e
X:
	dQ = 0
	goto Y
}
func Fn10351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aq, fw, b, b2, a5, a6, b3, a7, b4, a8, b5, a9, fx, fy, b6, fz int32
	var b7, fA, b8, ba, b9, fB, ca, fC, cb, bb, fD, ar, fE, fF, fG, as int32
	var cc, cd, at, ce, cf, au, cg, bc, bd, be, ch, fH, ci, fI, cj, bf int32
	var fJ, ck, fK, cl, H, s, n, x, fL, cm, fM, cn, fN, R, fO, co int32
	var cp, cq, fP, fQ, fR, av, cr, cs, aw, ct, cu, cv, fS, t, cw, cx int32
	var cy, fT, fU, cz, cA, bg, cB, cC, cD, fV, X, Y, cE, cF, cG, fW int32
	var cH, fX, cI, fY, fZ, ax, cJ, f0, f1, v, bh, cK, cL, cM, f2, cN int32
	var f3, cO, f4, f5, B, bi, bj, cP, cQ, cR, f6, f7, f8, f9, ga, bk int32
	var gb, gc, gd, cS, cT, cU, bl, ge, gf, Z, ay, cV, cW, cX, cY, bm int32
	var gg, aa, gh, gi, gj, cZ, bn, gk, gl, bo, az, c0, c1, ab, gm, bp int32
	var I, gn, c2, bq, c3, br, c4, gp, J, K, L, aA, gq, bs, gr, gs int32
	var gt, c5, c6, N, c7, c8, c9, da, db, dc, dd, de, df, aB, dg, gu int32
	var gv, gw, bt, bu, gx, bv, dh, gy, gz, gA, gB, S, di, gC, gD, ac int32
	var dj, dk, aC, bw, dl, dm, T, gE, gF, gG, bx, aD, aE, gH, ad, gI int32
	var gJ, gK, gL, gM, o, dn, gN, gO, do, dp, dq, aF, dr, gP, ds, by int32
	var bz, bA, gQ, gR, gS, dt, y, g, c, du, p, O, e, f, dv, dw int32
	var dx, gT, gU, gV, gW, gX, dy, gY, bB, dz, bC, dA, dB, bD, aG, bE int32
	var dC, gZ, g0, g1, dD, dE, dF, dG, g2, dH, g3, dI, g4, g5, u, dJ int32
	var g6, dK, dL, g7, g8, g9, ha, dM, hb, ae, dN, dO, dP, dQ, dR, hc int32
	var hd, dS, af, he, dT, dU, d, dV, dW, dX, hf, hg, hh, hi, dY, dZ int32
	var hj, d0, hk, d1, hl, hm, aH, hn, ho, d2, bF, d3, d4, d5, bG, d6 int32
	var hp, hq, ag, d7, d8, d9, ea, hr, eb, hs, ec, ht, hu, q, hv, ed int32
	var ee, hw, hx, hy, hz, hA, ef, hB, P, ah, eg, eh, ei, bH, bI, bJ int32
	var bK, aI, ej, hC, ek, el, em, en, bL, eo, ai, hD, ep, z, bM, eq int32
	var aJ, U, aK, er, es, hE, aL, et, aM, hF, bN, bO, bP, bQ, eu, hG int32
	var ev, ew, bR, w, hH, A, aN, ex, aO, ey, aP, ez, hI, hJ, hK, hL int32
	var hM, hN, hO, bS, hP, hQ, eA, eB, eC, hR, hS, eD, hT, bT, eE, hU int32
	var hV, aQ, aR, bU, bV, eF, eG, eH, eI, bW, eJ, eK, hW, V, bX, eL int32
	var eM, hX, hY, eN, eO, eP, hZ, eQ, eR, Q, eS, h0, h1, bY, eT, eU int32
	var h2, W, eV, eW, eX, eY, aj, eZ, h3, aS, aT, aU, aV, e0, e1, e2 int32
	var e3, bZ, b0, b1, e4, e5, e6, i, h, j, k, l, aW, e7, e8, C int32
	var D, r, E, F, aX, e9, fa, aY, fb, fc, aZ, fd, fe, a0, ff, fg int32
	var a1, fh, fi, fj, ak, al, am, G, an, fk, fl, fm, fn, fo, fp, a2 int32
	var fq, fr, a3, fs, ft, a4, fu, fv, ao, ap int32
	var h4, h5 int64
	var h6, h7 float64
	_, _, _, _ = fG, fO, fR, ga
	aq = 0
	fw = m.G0
	b = fw - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	b2 = m.G1
	h4 = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[346])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h5
	if l3 == aq {
		goto I
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a5 < 0 {
		goto n
	}
	if a5 == 0 {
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
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 7558
	fO = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aC
	}
	co = R + 7868
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = co
	if l2 < 1 {
		goto aE
	}
	cp = 3
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cp
	if l2 < 1 {
		goto aG
	}
	cq = R + 29282
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cq
	fP = m.G16
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_Format(m, fQ, R+107279, b)
	a = m.M
g:
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av == 0 {
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cr {
		goto o
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cs
	if cs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
o:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aw == 0 {
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ct {
		goto p
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cu
	if cu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
p:
	cv = m.G1
	Fn10121(m, cv+7531, 1144, cv+1036)
	a = m.M
	ao = 0
	ap = b
h:
	m.G0 = ap + 144
	return ao
M:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = t
	cw = 1150
	if t != 0 {
		goto aI
	}
	e4 = 0
	e5 = cw
aJ:
	e6 = 0
	i = e4
	h = b
	j = e5
	k = e6
	l = e6
a:
	aW = *(*int32)(unsafe.Add(a, uint32(h)+140))
	if aW == 0 {
		goto q
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e7 {
		goto q
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e8
	if e8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
q:
	C = k
	D = i
	r = h
	E = j
	F = l
c:
	aX = *(*int32)(unsafe.Add(a, uint32(r)+136))
	if aX == 0 {
		goto r
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e9 {
		goto r
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fa
	if fa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
r:
	aY = *(*int32)(unsafe.Add(a, uint32(r)+132))
	if aY == 0 {
		goto s
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fb {
		goto s
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fc
	if fc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+116))
	if aZ == 0 {
		goto t
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fd {
		goto t
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fe
	if fe != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+112))
	if a0 == 0 {
		goto u
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ff {
		goto u
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fg
	if fg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+108))
	if a1 == 0 {
		goto v
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fh {
		goto v
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fi
	if fi != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
v:
	fj = m.G1
	Fn10121(m, fj+7531, E, fj+1036)
	a = m.M
	ak = C
	al = D
	am = 0
	G = r
	an = F
aK:
	if an == 0 {
		goto w
	}
	fk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fk {
		goto w
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fl
	if fl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	if ak == 0 {
		goto x
	}
	fm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fm {
		goto x
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fn
	if fn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
x:
	if al == 0 {
		goto y
	}
	fo = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fo {
		goto y
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fp
	if fp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
y:
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+96))
	if a2 == 0 {
		goto z
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fq {
		goto z
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fr
	if fr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)+100))
	if a3 == 0 {
		goto A
	}
	fs = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fs {
		goto A
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ft
	if ft != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(G)+104))
	if a4 == 0 {
		ao = am
		ap = G
		goto h
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fu {
		ao = am
		ap = G
		goto h
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fv
	if fv != 0 {
		ao = am
		ap = G
		goto h
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	ao = am
	ap = G
	goto h
aL:
	fS = m.Env.PyObject_GetAttr(m, n, cm)
	a = m.M
	t = fS
	goto M
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	fL = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[347])))
	fM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if cn == x {
		goto aL
	}
	fN = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, n, cm)
	a = m.M
	t = fN
	goto M
I:
	switch l2 + -1 {
	case 0:
		bc = aq
		bd = 0
		goto N
	case 1:
		cf = aq
		goto O
	case 2:
		goto aM
	default:
		goto aB
	}
n:
	as = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if as == 0 {
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cc {
		goto g
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cd
	if cd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto g
J:
	a9 = 0
	fx = m.G1
	fy = Fn10222(m, l3, l1+l2<<2, b+80, a9, b+96, l2, a5, fx+7558, a9)
	a = m.M
	if fy < a9 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if b6 != 0 {
		ba = b6
		goto aN
	}
	fz = m.G5
	b7 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < b7 {
		goto aO
	}
	fA = m.G5
	*(*int32)(unsafe.Add(a, uint32(fA))) = b7 + 1
aO:
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b8
	ba = b8
aN:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if b9 != 0 {
		bb = b9
		goto aP
	}
	fB = m.G14
	ca = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < ca {
		goto aQ
	}
	fC = m.G14
	*(*int32)(unsafe.Add(a, uint32(fC))) = ca + 1
aQ:
	cb = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cb
	bb = cb
aP:
	if l2 != 0 {
		H = bb
		s = ba
		goto i
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if fD != 0 {
		H = bb
		s = ba
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar + 7558
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar + 107899
	fE = m.G16
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, ar+107279, b+48)
	a = m.M
	goto n
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b5 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b5 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	goto J
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < b4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = b4 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a7
	goto K
aA:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < b3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = b3 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a6
	goto L
N:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ch {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ch + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	if bd != 0 {
		bf = bd
		goto aV
	}
	fH = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < ci {
		goto aW
	}
	fI = m.G5
	*(*int32)(unsafe.Add(a, uint32(fI))) = ci + 1
aW:
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cj
	bf = cj
aV:
	if bc != 0 {
		H = bc
		s = bf
		goto i
	}
	fJ = m.G14
	ck = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < ck {
		goto aX
	}
	fK = m.G14
	*(*int32)(unsafe.Add(a, uint32(fK))) = ck + 1
aX:
	cl = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cl
	H = cl
	s = bf
	goto i
O:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cg {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cg + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	bc = cf
	bd = au
	goto N
aM:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ce {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ce + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	cf = at
	goto O
aC:
	co = R + 8549
	goto aD
aE:
	cp = 1
	goto aF
aG:
	cq = R + 107899
	goto aH
aI:
	cx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cx {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cx + 1
a0:
	cy = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	cz = m.Env.PyObject_VectorcallMethod(m, fU, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	if cA < 1073741824 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	X = cz
a2:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	if X == Y {
		i = Y
		h = b
		j = cw
		k = Y
		l = Y
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cE {
		goto P
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cF
	if cF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
P:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cG
	fW = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[347])))
	fX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if cI == cG {
		goto a3
	}
	fY = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, n, cH)
	a = m.M
	ax = fY
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ax
	if ax != 0 {
		goto a5
	}
	cJ = 0
	bZ = cJ
	b0 = 1151
	b1 = cJ
Q:
	C = bZ
	D = 0
	r = b
	E = b0
	F = b1
	goto c
a1:
	bg = cA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bg
	if bg == 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cC = bg
a7:
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cD
	if cD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	fV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	X = fV
	goto a2
a6:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cB {
		goto R
	}
	cC = cB
	goto a7
a3:
	fZ = m.Env.PyObject_GetAttr(m, n, cH)
	a = m.M
	ax = fZ
	goto a4
a5:
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[350])))
	v = m.Env.PyBytes_Join(m, f1, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	if v == 0 {
		e4 = 0
		e5 = 1151
		goto aJ
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cK = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cK {
		goto S
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = cL
	if cL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
S:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cM
	f2 = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[347])))
	f3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cO == cM {
		goto a8
	}
	f4 = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, n, cN)
	a = m.M
	B = f4
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B
	bi = 0
	bj = 1152
	if B == bi {
		aD = bi
		aE = bj
		goto B
	}
	cP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+56))
	if cQ == 0 {
		goto ba
	}
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	if cR != 0 {
		goto bb
	}
ba:
	f6 = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f6
	f7 = m.G1
	f8 = m.G16
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_Format(m, f9, f7+48667, b+32)
	a = m.M
	aD = bi
	aE = bj
B:
	i = aD
	h = b
	j = aE
	k = 0
	l = v
	goto a
a8:
	f5 = m.Env.PyObject_GetAttr(m, n, cN)
	a = m.M
	B = f5
	goto a9
C:
	C = e
	D = d
	r = c
	E = 1190
	F = f
	goto c
j:
	e0 = m.G5
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < e1 {
		e3 = e0
		goto bc
	}
	e2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e2))) = e1 + 1
	e3 = e2
bc:
	ak = aU
	al = aT
	am = e3
	G = aS
	an = aV
	goto aK
d:
	dn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gN = m.G11
	if dn == gN {
		goto bd
	}
	gO = m.G13
	if dn != gO {
		goto be
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	do = 0
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		by = o
		bz = do
		bA = do
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dp + 1
	dq = 0
	by = o
	bz = dq
	bA = dq
T:
	gQ = m.G5
	gR = m.G14
	gS = m.G26
	dt = base.B2i32(H == gS)
	y = by
	g = n
	c = b
	du = H
	p = 0
	O = bz
	e = o
	f = v
	dv = bA
	dw = dt
	dx = dt | (base.B2i32(H == gR) | base.B2i32(H == gQ))
	gT = b + 94
	gU = b + 95
	gV = b + 84
bf:
	if dv != 0 {
		goto bg
	}
	gW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gX = m.G11
	dy = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if gW != gX {
		goto bh
	}
	if dy <= O {
		goto k
	}
	gY = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(gY+O<<2)))
	dz = *(*int32)(unsafe.Add(a, uint32(bB)))
	if dz < 1073741824 {
		dB = dz
		bD = bB
		goto U
	}
	aG = bB
V:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aG
	d = aG
	dV = O + 1
bi:
	if p == 0 {
		goto D
	}
	dW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dW {
		goto D
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dX
	if dX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	hf = m.G26
	if d == hf {
		goto W
	}
	hg = m.G14
	if d == hg {
		goto W
	}
	hh = m.G5
	if d != hh {
		goto bj
	}
W:
	hi = m.G26
	dZ = base.B2i32(d == hi)
bk:
	if dZ != 0 {
		goto bl
	}
	hj = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[351])))
	hk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if d1 == 0 {
		goto bm
	}
	hl = m.T0[d1].(func(*base.Module, int32, int32) int32)(m, g, d0)
	a = m.M
	aH = hl
bn:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = aH
	if aH != 0 {
		goto bo
	}
	C = e
	D = d
	r = c
	E = 1184
	F = f
	goto c
bp:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn10088(m, gH)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	gI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn10088(m, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn10088(m, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	gK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn10088(m, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ad
	gL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn10088(m, gL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	gM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn10088(m, gM)
	a = m.M
	Fn10120(m, ab, J, K, L)
	a = m.M
	o = dg
	goto d
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	o = bo
	goto d
bb:
	bk = 0
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[352])))
	gd = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, B, gc, bk)
	a = m.M
	if gd < bk {
		aD = bk
		aE = bj
		goto B
	}
	cS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cS {
		goto X
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cT
	if cT != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	cU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cU {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cU + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	bl = 0
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[353])))
	Z = m.Env.PyObject_VectorcallMethod(m, gf, b+80, int32(-2147483646), bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Z
	ay = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ay == bl {
		goto E
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cV {
		goto E
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cW
	if cW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if Z == 0 {
		bZ = bl
		b0 = 1153
		b1 = v
		goto Q
	}
	cX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cX {
		goto Y
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cY
	if cY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bm
	gg = m.G5
	if s == gg {
		aS = b
		aT = bm
		aU = bm
		aV = v
		goto j
	}
	aa = 0
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[354])))
	gj = m.Env.PyObject_HasAttrWithError(m, s, gi)
	a = m.M
	switch gj + 1 {
	case 0:
		i = aa
		h = b
		j = 1158
		k = aa
		l = v
		goto a
	case 1:
		goto bs
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cZ {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cZ + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	bn = 0
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[355])))
	bo = m.Env.PyObject_VectorcallMethod(m, gl, b+80, int32(-2147483646), bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bo
	az = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if az == bn {
		goto F
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c0 {
		goto F
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c1
	if c1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if bo != 0 {
		goto bq
	}
	bZ = bn
	b0 = 1162
	b1 = v
	goto Q
bs:
	ab = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	bp = gm
bu:
	I = *(*int32)(unsafe.Add(a, uint32(bp)))
	if I == 0 {
		goto bv
	}
	gn = m.G5
	if I != gn {
		goto bw
	}
bv:
	c2 = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if c2 != 0 {
		bp = c2
		goto bu
	}
	bq = 0
	J = bq
	K = bq
	L = bq
bx:
	aA = m.Env.PyMemoryView_FromObject(m, s)
	a = m.M
	if aA != 0 {
		goto by
	}
	gq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn10088(m, gq)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	gr = m.G16
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = Fn10119(m, ab, gs)
	a = m.M
	if gt != 0 {
		goto bz
	}
	bx = 1169
Z:
	Fn10120(m, ab, J, K, L)
	a = m.M
	aD = aa
	aE = bx
	goto B
bw:
	c3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c3 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = c3 + 1
bA:
	br = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c4 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = c4 + 1
bB:
	gp = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	J = br
	K = I
	L = gp
	goto bx
bz:
	df = m.G1
	Fn10121(m, df+7531, 1169, df+1036)
	a = m.M
	Fn10223(m, ab, b+132, b+140, b+136)
	a = m.M
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10116(m, aB, b+128, b+124, b+120)
	a = m.M
	dg = m.Env.PyObject_GetIter(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if dg != 0 {
		goto bp
	}
	gu = m.G16
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = Fn10119(m, aB, gv)
	a = m.M
	if gw != 0 {
		goto bC
	}
	T = 1172
e:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn10120(m, aB, gE, gF, gG)
	a = m.M
	bx = T
	goto Z
by:
	c5 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c5 {
		goto aa
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c6
	if c6 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aa:
	N = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = N
	if N == 0 {
		bx = 1180
		goto Z
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c7 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c7 + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = s
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c8
	if J == c8 {
		goto G
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c9 {
		goto G
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = da
	if da != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
G:
	if K == 0 {
		goto H
	}
	db = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < db {
		goto H
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dc
	if dc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	if L == 0 {
		o = N
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dd {
		o = N
		goto d
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = de
	if de != 0 {
		o = N
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	o = N
	goto d
bC:
	bt = m.G1
	Fn10121(m, bt+7531, 1172, bt+1036)
	a = m.M
	Fn10223(m, aB, b+116, b+112, b+108)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[356])))
	gx = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bu == gx {
		goto bE
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(dh)+84))
	gz = m.G33
	if dh == gz {
		goto ab
	}
	if gy&268435456 == 0 {
		goto ab
	}
bE:
	gA = m.Env.PyNumber_Remainder(m, bu, bv)
	a = m.M
	S = gA
bF:
	if S != 0 {
		goto bG
	}
	T = 1176
	goto e
ab:
	gB = m.Env.PyUnicode_Format(m, bu, bv)
	a = m.M
	S = gB
	goto bF
bG:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	gC = m.G16
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	ac = Fn10105(m, gD, b+84, -2147483647, di)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dj {
		goto ac
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dk
	if dk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	aC = 1174
	if ac == 0 {
		T = aC
		goto e
	}
	bw = 0
	Fn10158(m, ac, bw, bw, bw)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dl {
		T = aC
		goto e
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dm
	if dm != 0 {
		T = aC
		goto e
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	T = aC
	goto e
be:
	aF = m.Env.PyObject_GetIter(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aF
	dr = 1182
	if aF == 0 {
		i = aa
		h = b
		j = dr
		k = o
		l = v
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(gP)+112))
	if ds == 0 {
		i = aa
		h = b
		j = dr
		k = o
		l = v
		goto a
	}
	by = aF
	bz = -1
	bA = ds
	goto T
k:
	dD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dD {
		goto ad
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dE
	if dE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	if dx != 0 {
		dG = dw
		goto ae
	}
	dF = m.Env.PyObject_IsTrue(m, du)
	a = m.M
	if 0 <= dF {
		dG = dF
		goto ae
	}
	i = p
	h = c
	j = 1194
	k = e
	l = f
	goto a
bg:
	bE = m.T0[dv].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bE
	if bE != 0 {
		d = bE
		dV = O
		goto bi
	}
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto k
	}
	gZ = m.G15
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = Fn10149(m, dC, g0)
	a = m.M
	if g1 != 0 {
		goto bH
	}
	i = p
	h = c
	j = 1182
	k = e
	l = f
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(bD))) = dB + 1
	aG = bD
	goto V
bh:
	if dy <= O {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(y+O<<2+16)))
	dA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dA {
		aG = bC
		goto V
	}
	dB = dA
	bD = bC
	goto U
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ae:
	if dG == 0 {
		aS = c
		aT = p
		aU = e
		aV = f
		goto j
	}
	g2 = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[357])))
	g3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if dI == 0 {
		goto bI
	}
	g4 = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, g, dH)
	a = m.M
	u = g4
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = u
	dJ = 1194
	if u != 0 {
		goto bK
	}
	i = p
	h = c
	j = dJ
	k = e
	l = f
	goto a
bI:
	g5 = m.Env.PyObject_GetAttr(m, g, dH)
	a = m.M
	u = g5
	goto bJ
bK:
	g6 = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[358])))
	if u != dK {
		goto bL
	}
	ae = 1
l:
	dN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dN {
		goto af
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dO
	if dO != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = dP
	if ae == dP {
		aS = c
		aT = p
		aU = e
		aV = f
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = g
	dQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dQ {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dQ + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	dR = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[353])))
	dS = 0
	af = m.Env.PyObject_VectorcallMethod(m, hd, c+80, int32(-2147483646), dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = af
	he = *(*int32)(unsafe.Add(a, uint32(c)+140))
	Fn10088(m, he)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = dS
	if af != 0 {
		goto bN
	}
	C = e
	D = p
	r = c
	E = 1196
	F = f
	goto c
bL:
	dL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	g7 = m.G27
	if dL != g7 {
		goto bO
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if g8&-6 != 8 {
		ae = 0
		goto l
	}
	hb = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ae = base.B2i32(hb == 11)
	goto l
bO:
	g9 = m.G25
	if dL == g9 {
		h6 = *(*float64)(unsafe.Add(a, uint32(u)+8))
		ae = base.F64_eq(h6, float64(11))
		goto l
	}
	ha = m.Env.PyObject_RichCompare(m, u, dK, int32(2))
	a = m.M
	dM = Fn10241(m, ha)
	a = m.M
	if 0 <= dM {
		ae = dM
		goto l
	}
	i = p
	h = c
	j = dJ
	k = e
	l = f
	goto a
bN:
	dT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dT {
		goto ag
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dU
	if dU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	aS = c
	aT = p
	aU = e
	aV = f
	goto j
bj:
	dY = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= dY {
		dZ = dY
		goto bk
	}
	i = d
	h = c
	j = 1183
	k = e
	l = f
	goto a
ah:
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	y = h3
	p = eZ
	O = dV
	goto bf
f:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	eZ = aj
	goto ah
ai:
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	aj = eY
	goto f
bl:
	if dx != 0 {
		ea = dw
		goto aj
	}
	d9 = m.Env.PyObject_IsTrue(m, du)
	a = m.M
	if 0 <= d9 {
		ea = d9
		goto aj
	}
	i = d
	h = c
	j = 1188
	k = e
	l = f
	goto a
bm:
	hm = m.Env.PyObject_GetAttr(m, g, d0)
	a = m.M
	aH = hm
	goto bn
bo:
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[360])))
	d2 = Fn10251(m, aH, ho)
	a = m.M
	if !(0 <= d2) {
		i = d
		h = c
		j = 1184
		k = e
		l = f
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(c)+140))
	d3 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < d3 {
		goto ak
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = d4
	if d4 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ak:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d5
	if d2 == d5 {
		eZ = d
		goto ah
	}
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bG
	d6 = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[362])))
	ag = Fn10105(m, hq, gV, -2147483647, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bG
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ag
	if ag == 0 {
		C = e
		D = d
		r = c
		E = 1185
		F = f
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d7 {
		aj = d
		goto f
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d8
	if d8 == 0 {
		eX = ag
		eY = d
		goto ai
	}
	aj = d
	goto f
aj:
	if ea != 0 {
		goto bP
	}
	Q = d
al:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = g
	eS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eS {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eS + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = Q
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g
	bY = m.Env.PyObject_VectorcallMethod(m, h1, c+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bY
	eT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eT {
		W = bY
		goto am
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eU
	if eU != 0 {
		W = bY
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	W = h2
am:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 0
	if W != 0 {
		goto bR
	}
	i = Q
	h = c
	j = 1192
	k = e
	l = f
	goto a
bP:
	hr = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[357])))
	hs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hs)+72))
	if ec == 0 {
		goto bS
	}
	ht = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, g, eb)
	a = m.M
	q = ht
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = q
	if q != 0 {
		goto bU
	}
	C = e
	D = d
	r = c
	E = 1188
	F = f
	goto c
bS:
	hu = m.Env.PyObject_GetAttr(m, g, eb)
	a = m.M
	q = hu
	goto bT
bU:
	hv = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[358])))
	if q != ed {
		goto bV
	}
	P = q
	ah = 0
m:
	eg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eg {
		goto an
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eh
	if eh != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
an:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ei
	if ah == ei {
		goto bW
	}
	Q = d
	goto al
bV:
	ee = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hw = m.G27
	if ee != hw {
		goto bX
	}
	hx = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if hx&-6 == 8 {
		goto bY
	}
	P = q
	ah = 1
	goto m
bX:
	hz = m.G25
	if ee != hz {
		goto bZ
	}
	h7 = *(*float64)(unsafe.Add(a, uint32(q)+8))
	P = q
	ah = base.F64_ne(h7, float64(11))
	goto m
bY:
	hy = *(*int32)(unsafe.Add(a, uint32(q)+12))
	P = q
	ah = base.B2i32(hy != 11)
	goto m
bZ:
	hA = m.Env.PyObject_RichCompare(m, q, ed, int32(2))
	a = m.M
	ef = Fn10241(m, hA)
	a = m.M
	if !(0 <= ef) {
		i = d
		h = c
		j = 1188
		k = e
		l = f
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(c)+140))
	P = hB
	ah = base.B2i32(ef == 0)
	goto m
bW:
	bH = 1190
	bI = m.Env.PyObject_Size(m, d)
	a = m.M
	if bI == -1 {
		i = d
		h = c
		j = bH
		k = e
		l = f
		goto a
	}
	bJ = 0
	bK = gT
	aI = bI
	ej = gU
b0:
	hC = m.G1
	ek = base.I32_div_s(aI, int32(16))
	el = aI - ek<<4
	em = el >> 31
	en = int32(*(*int8)(unsafe.Add(a, uint32(hC+585088+(el^em-em))+16)))
	*(*uint8)(unsafe.Add(a, uint32(c+80+bJ+13))) = uint8(en)
	bL = -1
	eo = ej + bL
	ai = bJ + bL
	if 30 < uint32(aI+15) {
		bJ = ai
		bK = bK + bL
		aI = ek
		ej = eo
		goto b0
	}
	if -1 < bI {
		goto b1
	}
	hD = 45
	*(*uint8)(unsafe.Add(a, uint32(c+80+ai+13))) = uint8(hD)
	z = 1 - ai
	bM = -2
b2:
	eq = 0
	if eq < z {
		goto b3
	}
	aJ = eq
b4:
	U = m.Env.PyUnicode_New(m, aJ, int32(127))
	a = m.M
	if U != 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	goto C
ao:
	hH = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[363])))
	aN = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if aN != 0 {
		goto b6
	}
	ex = *(*int32)(unsafe.Add(a, uint32(A)))
	if ex < 1073741824 {
		aP = A
		ez = ex
		goto ap
	}
	aR = A
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aR
	bU = aR
ar:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+140))
	eF = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eF {
		goto as
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = eG
	if eG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
as:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = eH
	eI = m.Env.PyUnicode_AsASCIIString(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = eI
	if eI == eH {
		goto C
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+132))
	eJ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eJ {
		goto at
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = eK
	if eK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 0
	hW = *(*int32)(unsafe.Add(a, uint32(c)+140))
	V = m.Env.PyNumber_Add(m, hW, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = V
	if V != 0 {
		goto b7
	}
	i = d
	h = c
	j = 1190
	k = e
	l = f
	goto a
b8:
	bR = m.Env.PyUnicode_FromOrdinal(m, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = bR
	if bR == 0 {
		goto C
	}
	w = bR
	goto ao
b1:
	ep = -1
	if ai == ep {
		goto b8
	}
	z = 0 - ai
	bM = ep
	goto b2
b5:
	aK = aJ - z
	er = *(*int32)(unsafe.Add(a, uint32(U)+16))
	if er&32 == 0 {
		goto b9
	}
	if er&64 != 0 {
		goto ca
	}
	es = 28
cb:
	aL = U + es
cc:
	if aK < 1 {
		goto au
	}
	if aK == 0 {
		goto au
	}
	base.MemoryFill(m, aL, int32(32), aK)
au:
	if z < 1 {
		goto av
	}
	et = z & 3
	if uint32(z) < 4 {
		bO = 0
		goto cd
	}
	aM = 0
ce:
	hF = *(*int32)(unsafe.Add(a, uint32(eo+bM+aM)))
	*(*int32)(unsafe.Add(a, uint32(aL+aK+aM))) = hF
	bN = aM + 4
	if z&2147483644 != bN {
		aM = bN
		goto ce
	}
	if et == 0 {
		goto av
	}
	bO = bN
cd:
	bP = bK + (bO + bM)
	bQ = aL + (bO + aJ - z)
	eu = et
cf:
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	*(*uint8)(unsafe.Add(a, uint32(bQ))) = uint8(hG)
	ev = 1
	ew = eu + -1
	if ew != 0 {
		bP = bP + ev
		bQ = bQ + ev
		eu = ew
		goto cf
	}
av:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = U
	w = U
	goto ao
b3:
	aJ = z
	goto b4
b9:
	hE = *(*int32)(unsafe.Add(a, uint32(U)+28))
	aL = hE
	goto cc
ca:
	es = 20
	goto cb
cg:
	if aN <= aO^2147483647 {
		goto ch
	}
	hI = m.G1
	hJ = m.G40
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	m.Env.PyErr_SetString(m, hK, hI+14747)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 0
	i = d
	h = c
	j = bH
	k = e
	l = f
	goto a
ap:
	*(*int32)(unsafe.Add(a, uint32(aP))) = ez + 1
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aP
	bU = aP
	goto ar
b6:
	aO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aO != 0 {
		goto cg
	}
	ey = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741824 <= ey {
		aR = w
		goto aq
	}
	aP = w
	ez = ey
	goto ap
ch:
	if w == A {
		goto b
	}
	hL = *(*int32)(unsafe.Add(a, uint32(w)))
	if hL != 1 {
		goto b
	}
	hM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if hM != -1 {
		goto b
	}
	hN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hO = m.G33
	if hN != hO {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bS&3 != 0 {
		goto b
	}
	hP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hQ = m.G33
	if hP != hQ {
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(A)+16))
	eB = 2
	eC = 7
	if uint32(int32(uint32(bS)>>(uint(eB)%32))&eC) < uint32(int32(uint32(eA)>>(uint(eB)%32))&eC) {
		goto b
	}
	if bS&64 == 0 {
		goto ci
	}
	if eA&64 == 0 {
		goto b
	}
ci:
	hR = m.Env.PyUnicode_Resize(m, c+140, aO+aN)
	a = m.M
	if hR != 0 {
		goto aw
	}
	hS = *(*int32)(unsafe.Add(a, uint32(c)+140))
	eD = 0
	hT = m.Env.PyUnicode_CopyCharacters(m, hS, aN, A, eD, aO)
	a = m.M
	if hT < eD {
		goto aw
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+140))
	eE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eE {
		aR = bT
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eE + 1
	hU = *(*int32)(unsafe.Add(a, uint32(c)+140))
	aQ = hU
cj:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aQ
	if aQ == 0 {
		i = d
		h = c
		j = bH
		k = e
		l = f
		goto a
	}
	bU = aQ
	goto ar
b:
	hV = m.Env.PyUnicode_Concat(m, w, A)
	a = m.M
	aQ = hV
	goto cj
b7:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+140))
	eL = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eL {
		goto ax
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = eM
	if eM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[350])))
	eN = m.Env.PyNumber_Add(m, V, hY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = eN
	if eN == 0 {
		C = e
		D = d
		r = c
		E = 1191
		F = f
		goto c
	}
	eO = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eO {
		goto ay
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eP
	if eP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 0
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+140))
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eQ {
		goto az
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eR
	if eR != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = 0
	Q = hZ
	goto al
bR:
	eV = *(*int32)(unsafe.Add(a, uint32(W)))
	if !(eV <= 1073741823) {
		aj = Q
		goto f
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eW
	if eW != 0 {
		aj = Q
		goto f
	}
	eX = W
	eY = Q
	goto ai
}
func Fn12316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, bQ, c, bR, Z, aa, as, bS, bT, x, N, bU, bV, bW, O, at int32
	var A, au, P, av, bX, aw, ax, E, bY, Q, bZ, b0, b1, ay, az, ab int32
	var b2, aA, aB, aC, aD, aE, aF, b, aG, b3, R, b4, aH, b5, aI, b6 int32
	var b7, t, S, ac, ad, ae, af, b8, b9, aJ, ca, aK, cb, cc, ag, cd int32
	var aL, ah, ce, aM, cf, cg, q, ch, F, ci, aN, cj, aO, ck, cl, r int32
	var cm, aP, aQ, aR, T, aS, cn, aT, aU, B, co, cp, aV, aW, aX, aY int32
	var u, aZ, a0, cq, G, cr, cs, ct, cu, cv, k, a1, a2, a3, a4, cw int32
	var cx, ai, cy, cz, cA, cB, H, a5, a6, a7, cC, a8, cD, cE, a9, cF int32
	var aj, d, ba, bb, cG, cH, cI, cJ, bc, bd, cK, be, y, bf, cL, bg int32
	var ak, cM, bh, cN, cO, s, cP, U, V, cQ, cR, cS, cT, bi, cU, bj int32
	var cV, cW, j, cX, bk, bl, bm, W, bn, cY, bo, bp, C, cZ, c0, bq int32
	var br, bs, bt, v, bu, bv, c1, I, c2, c3, c4, c5, c6, l, bw, bx int32
	var by, bz, c7, c8, al, c9, da, db, dc, J, X, bA, bB, dd, bC, de int32
	var df, bD, dg, bE, w, bF, bG, K, dh, di, dj, am, dk, an, e, f int32
	var g, h, i, bH, ao, ap, aq, n, o, p, bI, bJ, D, z, bK, bL int32
	var Y, bM, bN, L int32
	var dl, bO, bP int64
	_, _, _, _, _, _, _ = bW, bY, b1, co, cF, cZ, dg
	ar = 0
	bQ = m.G0
	c = bQ - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ar
	bR = m.G1
	dl = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dl
	if l3 == ar {
		goto k
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto c
	}
	if Z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 63939
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = Q + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q + 107899
	bZ = m.G16
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, Q+107279, c)
	a = m.M
c:
	aF = m.G1
	Fn11890(m, aF+63850, 2092, aF+1278)
	a = m.M
	L = 0
d:
	m.G0 = c + 80
	return L
e:
	bK = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bK {
		goto m
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bL
	if bL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if Y == 0 {
		L = z
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		L = z
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		L = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	L = z
	goto d
b:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		D = o
		z = p
		goto e
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		D = o
		z = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	D = o
	z = p
	goto e
n:
	if ao == 0 {
		D = ap
		z = aq
		goto e
	}
	n = ao
	o = ap
	p = aq
	goto b
a:
	Fn11849(m, f)
	a = m.M
	Fn11849(m, h)
	a = m.M
	bH = m.G1
	Fn11890(m, bH+63850, i, bH+1278)
	a = m.M
	ao = e
	ap = g
	aq = 0
	goto n
F:
	b8 = m.G5
	if t == b8 {
		goto G
	}
	b9 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[377])))
	ca = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aK == 0 {
		goto H
	}
	cb = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, t, aJ)
	a = m.M
	ag = cb
I:
	if ag != 0 {
		ao = t
		ap = b
		aq = ag
		goto n
	}
	e = t
	f = 0
	g = b
	h = S
	i = 2111
	goto a
f:
	e = 0
	f = ac
	g = ad
	h = ae
	i = af
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		R = A
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aG + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = b3
J:
	b4 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[367])))
	b5 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aI == 0 {
		goto K
	}
	b6 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, R, aH)
	a = m.M
	t = b6
L:
	S = 0
	if t != 0 {
		goto F
	}
	ac = 0
	ad = b
	ae = S
	af = 2109
	goto f
p:
	ab = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(P)+152))
	aA = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, P, ab)
	a = m.M
	if aA != 0 {
		b = aA
		goto o
	}
	aB = 2092
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD <= 1073741823 {
		goto M
	}
	ac = ab
	ad = aC
	ae = 0
	af = aB
	goto f
N:
	if x == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		goto c
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = az
	if az != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto c
g:
	au = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[365])))
	av = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[366])))
	if av < 1 {
		goto p
	}
	bX = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if bX != 12 {
		goto p
	}
	aw = m.G1
	ax = av + -1
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[366]))) = ax
	E = *(*int32)(unsafe.Add(a, uint32(aw+1033060+ax<<2)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(E))) = 0
	bY = m.Env.PyObject_Init(m, E, P)
	a = m.M
	m.Env.PyObject_GC_Track(m, E)
	a = m.M
	b = E
	goto o
k:
	if l2 != 1 {
		goto E
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = O
	A = O
	goto g
l:
	bS = m.G1
	bT = Fn12076(m, l3, l1+l2<<2, c+64, c+76, l2, Z, bS+63939)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bT < 0 {
		goto N
	}
	if l2 != 0 {
		A = x
		goto g
	}
	if x != 0 {
		A = x
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = N + 63939
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = N + 3522
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = N + 107899
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, N+107279, c+32)
	a = m.M
	goto c
D:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = as + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aa
	goto l
M:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	ac = ab
	ad = aE
	ae = 0
	af = aB
	goto f
K:
	b7 = m.Env.PyObject_GetAttr(m, R, aH)
	a = m.M
	t = b7
	goto L
G:
	cd = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[368])))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aM == 0 {
		goto Q
	}
	cf = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, ah, aL)
	a = m.M
	q = cf
R:
	ch = m.G5
	F = 2113
	if q != 0 {
		goto S
	}
	e = ch
	f = 0
	g = b
	h = S
	i = F
	goto a
H:
	cc = m.Env.PyObject_GetAttr(m, t, aJ)
	a = m.M
	ag = cc
	goto I
Q:
	cg = m.Env.PyObject_GetAttr(m, ah, aL)
	a = m.M
	q = cg
	goto R
S:
	ci = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[369])))
	cj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aO == 0 {
		goto T
	}
	ck = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, q, aN)
	a = m.M
	r = ck
U:
	cm = m.G5
	if r == 0 {
		e = cm
		f = q
		g = b
		h = S
		i = F
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto q
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ
	if aQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	aR = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[370])))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[371])))
	if aS < 1 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if cn != 20 {
		goto r
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[371]))) = aU
	B = *(*int32)(unsafe.Add(a, uint32(aT+1033060+aU<<2)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 0
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = bO
	*(*int64)(unsafe.Add(a, uint32(B))) = bO
	co = m.Env.PyObject_Init(m, B, T)
	a = m.M
	m.Env.PyObject_GC_Track(m, B)
	a = m.M
	u = B
V:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = b
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aZ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ + 1
W:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a0 + 1
X:
	cq = m.G2
	G = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[372])))
	cs = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[373])))
	ct = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[374])))
	cu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[375])))
	cv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[376])))
	k = Fn12095(m, cr, cq+6834, cs, u, ct, cu, cv)
	a = m.M
	if k == 0 {
		H = u
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto t
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(k)+60)))
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+60)) = uint8(cx)
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ai
	if cw == ai {
		goto Y
	}
	cy = m.G1
	cz = m.G34
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	m.Env.PyErr_SetString(m, cA, cy+58699)
	a = m.M
	cB = m.G5
	e = cB
	f = k
	g = b
	h = ai
	i = F
	goto a
T:
	cl = m.Env.PyObject_GetAttr(m, q, aN)
	a = m.M
	r = cl
	goto U
i:
	e = an
	f = 0
	g = b
	h = r
	i = a5
	goto a
Y:
	a9 = m.G5
	cF = Fn11906(m, k, a9, c+64)
	a = m.M
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+60)) = uint8(aj)
	d = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if d == aj {
		e = a9
		f = k
		g = b
		h = aj
		i = F
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto u
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	if bb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	cG = m.G26
	if d == cG {
		goto v
	}
	cH = m.G14
	if d == cH {
		goto v
	}
	cI = m.G5
	if d != cI {
		goto Z
	}
v:
	cJ = m.G26
	be = base.B2i32(d == cJ)
aa:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if be == 0 {
		goto ab
	}
	if 1073741823 < y {
		goto w
	}
	bf = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	cL = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[368])))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if bh == 0 {
		goto ac
	}
	cN = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, ak, bg)
	a = m.M
	s = cN
ad:
	cP = m.G5
	U = 2114
	V = 0
	if s != 0 {
		goto ae
	}
	e = cP
	f = 0
	g = b
	h = V
	i = U
	goto a
h:
	a5 = 2113
	a6 = m.G1
	Fn11890(m, a6+36123, a5, a6+1278)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	cC = m.G5
	if 1073741823 < a7 {
		an = cC
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	cD = m.G5
	if a8 != 0 {
		an = cD
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	cE = m.G5
	an = cE
	goto i
r:
	cp = *(*int32)(unsafe.Add(a, uint32(T)+152))
	aV = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, T, 0)
	a = m.M
	if aV != 0 {
		u = aV
		goto V
	}
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		H = aW
		goto h
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	H = aY
	goto h
Z:
	bc = 0
	bd = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	cK = m.G5
	if bc <= bd {
		be = bd
		goto aa
	}
	e = cK
	f = bc
	g = b
	h = d
	i = F
	goto a
x:
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	dk = m.G5
	n = dk
	o = b
	p = am
	goto b
ae:
	cT = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[380])))
	cU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if bj == 0 {
		goto af
	}
	cV = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, s, bi)
	a = m.M
	j = cV
ag:
	cX = m.G5
	if j != 0 {
		goto ah
	}
	e = cX
	f = 0
	g = b
	h = s
	i = U
	goto a
ab:
	cQ = m.G5
	if 1073741823 < y {
		n = cQ
		o = b
		p = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
	cR = m.G5
	if y == 1073741823 {
		n = cR
		o = b
		p = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	cS = m.G5
	if y == 0 {
		am = d
		goto x
	}
	n = cS
	o = b
	p = d
	goto b
ac:
	cO = m.Env.PyObject_GetAttr(m, ak, bg)
	a = m.M
	s = cO
	goto ad
af:
	cW = m.Env.PyObject_GetAttr(m, s, bi)
	a = m.M
	j = cW
	goto ag
ah:
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto y
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	bm = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[381])))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[382])))
	if bn < 1 {
		goto z
	}
	cY = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if cY != 20 {
		goto z
	}
	bo = m.G1
	bp = bn + -1
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[382]))) = bp
	C = *(*int32)(unsafe.Add(a, uint32(bo+1033060+bp<<2)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = 0
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(C))) = bP
	cZ = m.Env.PyObject_Init(m, C, W)
	a = m.M
	m.Env.PyObject_GC_Track(m, C)
	a = m.M
	v = C
ai:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = b
	bu = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bu {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bu + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bv + 1
ak:
	c1 = m.G2
	I = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[372])))
	c3 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[384])))
	c4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[374])))
	c5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[375])))
	c6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[376])))
	l = Fn12095(m, c2, c1+6835, c3, v, c4, c5, c6)
	a = m.M
	if l == 0 {
		J = v
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto A
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		goto B
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bz
	if bz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+60)))
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(c8)
	al = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = al
	if c7 != al {
		c9 = m.G1
		da = m.G34
		db = *(*int32)(unsafe.Add(a, uint32(da)))
		m.Env.PyErr_SetString(m, db, c9+58699)
		a = m.M
		dc = m.G5
		e = dc
		f = al
		g = b
		h = l
		i = U
		goto a
	}
	bD = m.G5
	dg = Fn11906(m, l, bD, c+64)
	a = m.M
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+60)) = uint8(bE)
	w = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if w != 0 {
		goto al
	}
	e = bD
	f = bE
	g = b
	h = l
	i = U
	goto a
j:
	X = 2114
	bA = m.G1
	Fn11890(m, bA+36123, X, bA+1278)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	dd = m.G5
	if 1073741823 < bB {
		e = dd
		f = j
		g = b
		h = V
		i = X
		goto a
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	de = m.G5
	if bC != 0 {
		e = de
		f = j
		g = b
		h = V
		i = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	df = m.G5
	e = df
	f = j
	g = b
	h = V
	i = X
	goto a
z:
	c0 = *(*int32)(unsafe.Add(a, uint32(W)+152))
	bq = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, W, 0)
	a = m.M
	if bq != 0 {
		v = bq
		goto ai
	}
	br = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
		J = br
		goto j
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	J = bt
	goto j
al:
	bF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bF {
		goto C
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bG
	if bG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	dh = m.G5
	if 1073741823 < K {
		n = dh
		o = b
		p = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
	di = m.G5
	if K == 1073741823 {
		n = di
		o = b
		p = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	dj = m.G5
	if K != 0 {
		n = dj
		o = b
		p = w
		goto b
	}
	am = w
	goto x
}
