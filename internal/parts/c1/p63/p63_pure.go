//go:build !arm64 && !amd64

package p63

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p62"
	"unsafe"
)

func Fn1253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a8 + 8260
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a8 + 3762
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = a8 + 99017
	fO = m.G26
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, a8+98397, d+32)
	a = m.M
f:
	fE = m.G1
	Fn1009(m, fE+8081, 639, fE+2354)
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
	Fn1009(m, fv+8081, av, fv+2354)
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
	Fn1009(m, fk+8081, cc, fk+2354)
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
	iE = m.G26
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_Format(m, iF, iD+62991, d)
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
	Fn1009(m, fc+8081, 642, fc+2354)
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
	fR = m.G8
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_GivenExceptionMatches(m, cn, fS)
	a = m.M
	if fT == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	co = Fn1012(m, bz)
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
	fI = Fn1155(m, l3, l1+l2<<2, d+88, bx, d+84, l2, bv, fH+8260, bx)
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
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = a6 + 8260
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = a6 + 3762
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = a6 + 99017
	fJ = m.G26
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_Format(m, fK, a6+98397, d+64)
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
	W = Fn1176(m, by, bB, bB)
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
	fX = m.G8
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = m.Env.PyErr_GivenExceptionMatches(m, cr, fY)
	a = m.M
	if fZ == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	cs = Fn1012(m, bA)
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
	f2 = m.G8
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, cv, f3)
	a = m.M
	if f4 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cw = Fn1012(m, bC)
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
	f6 = m.G22
	if cC == f6 {
		goto bd
	}
	f7 = m.G16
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
	gb = m.G22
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
	gn = m.G26
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_Format(m, gp, gm+62991, d+16)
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
	gd = m.G37
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = Fn1033(m, cR, ge)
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
	gi = m.G8
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, cW, gj)
	a = m.M
	if gk == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	cX = Fn1012(m, bJ)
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
	an = Fn1001(m, aC, c6, c5)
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
	gJ = m.G33
	if K == gJ {
		goto ar
	}
	gK = m.G34
	if K == gK {
		goto ar
	}
	gL = m.G5
	if K != gL {
		goto bK
	}
ar:
	gM = m.G33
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
	gG = m.G12
	if bN == gG {
		goto n
	}
	gH = m.G11
	if bN != gH {
		goto bM
	}
	if g != aF {
		goto n
	}
	aG = 1
	goto o
bM:
	gI = m.G15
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
	g5 = m.G33
	if c == g5 {
		goto av
	}
	g6 = m.G34
	if c == g6 {
		goto av
	}
	g7 = m.G5
	if c != g7 {
		goto bQ
	}
av:
	g8 = m.G33
	dD = base.B2i32(c == g8)
bR:
	if dD == 0 {
		goto e
	}
	X = Fn1176(m, c, -1, 1)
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
	gZ = m.G33
	if L == gZ {
		goto aw
	}
	g0 = m.G34
	if L == g0 {
		goto aw
	}
	g1 = m.G5
	if L != g1 {
		goto bU
	}
aw:
	g2 = m.G33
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
	gW = m.G12
	if bP == gW {
		goto p
	}
	gX = m.G11
	if bP != gX {
		goto bW
	}
	if h != aH {
		goto p
	}
	aI = 1
	goto q
bW:
	gY = m.G15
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
	hg = m.G12
	if bR == hg {
		goto r
	}
	hh = m.G11
	if bR != hh {
		goto b5
	}
	if i != aJ {
		goto r
	}
	aK = 1
	goto s
b5:
	hi = m.G15
	if bR != hi {
		goto r
	}
	if i != aJ {
		goto b3
	}
	aK = 1
	goto s
b4:
	hj = m.G33
	if N == hj {
		goto aB
	}
	hk = m.G34
	if N == hk {
		goto aB
	}
	hl = m.G5
	if N != hl {
		goto b6
	}
aB:
	hm = m.G33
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
	hr = m.G8
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_GivenExceptionMatches(m, dP, hs)
	a = m.M
	if ht == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	dQ = Fn1012(m, bT)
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
	ap = Fn1001(m, aN, d1, d0)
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
	hy = Fn1244(m, f, -1, ap, 1)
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
	hB = m.G8
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = m.Env.PyErr_GivenExceptionMatches(m, ec, hC)
	a = m.M
	if hD == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	ed = Fn1012(m, bW)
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
	hU = m.G33
	if b == hU {
		goto aI
	}
	hV = m.G34
	if b == hV {
		goto aI
	}
	hW = m.G5
	if b != hW {
		goto ci
	}
aI:
	hX = m.G33
	ep = base.B2i32(b == hX)
cj:
	if ep == 0 {
		goto t
	}
	aS = 0
	Y = Fn1176(m, b, aS, aS)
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
	iv = m.G22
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
	hL = m.G12
	if bX == hL {
		goto u
	}
	hM = m.G11
	if bX != hM {
		goto cq
	}
	if j != aQ {
		goto u
	}
	aR = 1
	goto v
cq:
	hN = m.G15
	if bX != hN {
		goto u
	}
	if j != aQ {
		goto co
	}
	aR = 1
	goto v
cp:
	hO = m.G33
	if O == hO {
		goto aN
	}
	hP = m.G34
	if O == hP {
		goto aN
	}
	hQ = m.G5
	if O != hQ {
		goto cr
	}
aN:
	hR = m.G33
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
	h8 = m.G33
	if P == h8 {
		goto aS
	}
	h9 = m.G34
	if P == h9 {
		goto aS
	}
	ia = m.G5
	if P != ia {
		goto cA
	}
aS:
	ib = m.G33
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
	h5 = m.G12
	if bZ == h5 {
		goto w
	}
	h6 = m.G11
	if bZ != h6 {
		goto cC
	}
	if k != aT {
		goto w
	}
	aU = 1
	goto x
cC:
	h7 = m.G15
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
	ih = m.G8
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ij = m.Env.PyErr_GivenExceptionMatches(m, eB, ii)
	a = m.M
	if ij == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	eC = Fn1012(m, b1)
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
	w = Fn1001(m, aX, eM, eL)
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
	ip = m.G22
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
	e9 = Fn1179(m, f, -1)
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
func Fn2967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e4, b, bn, e5, ad, bo, aF, bp, aG, bq, aH, e6, e7, aI, br, aJ int32
	var bs, ae, e8, e9, fa, aK, fb, fc, bt, aL, aM, bu, fd, bv, bw, aN int32
	var A, B, fe, ff, fg, fh, bx, d, j, k, by, fi, bz, bA, fj, fk int32
	var bB, K, bC, bD, fl, bE, bF, bG, fm, bH, fn, bI, fo, fp, fq, fr int32
	var bJ, bK, fs, bL, bM, aO, bN, bO, ft, aP, fu, L, bP, bQ, fv, fw int32
	var fx, bR, aQ, N, bS, bT, bU, bV, bW, bX, fy, aR, fz, O, bY, bZ int32
	var fA, fB, fC, b0, aS, o, fD, fE, af, ag, b1, b2, b3, b4, C, b5 int32
	var P, b6, aT, b7, b8, b9, ca, cb, aU, cc, cd, ce, cf, cg, c, fF int32
	var ch, fG, ci, fH, fI, cj, ck, cl, fJ, fK, cm, fL, cn, fM, co, fN int32
	var fO, l, fP, cp, fQ, cq, fR, fS, cr, fT, fU, fV, fW, cs, ct, aV int32
	var ah, cu, cv, cw, cx, aW, fX, fY, cy, fZ, cz, f0, cA, f1, f2, n int32
	var aX, p, cB, aY, f3, f4, D, cC, cD, cE, aZ, f5, f6, f7, cF, cG int32
	var f8, cH, f9, cI, ga, gb, a0, gc, gd, ge, gf, cJ, a1, ai, cK, cL int32
	var cM, cN, cO, cP, cQ, cR, a2, gg, gh, E, cS, cT, cU, cV, cW, gi int32
	var gj, Q, cX, cY, cZ, c0, a3, c1, c2, c3, c4, a4, gk, gl, F, c5 int32
	var c6, c7, c8, c9, da, db, dc, a5, dd, gm, de, gn, df, gp, gq, q int32
	var dg, gr, gs, r, dh, di, dj, dk, a6, gt, dl, gu, dm, gv, gw, dn int32
	var do, dp, dq, gx, gy, dr, ds, dt, du, a7, gz, gA, i, dv, dw, dx int32
	var R, dy, gB, gC, G, H, dz, dA, a8, a9, dB, dC, aj, s, S, ak int32
	var al, dD, dE, dF, dG, dH, T, gD, gE, gF, I, gG, gH, gI, ba, dI int32
	var gJ, dJ, gK, gL, e, gM, gN, gO, gP, dK, dL, dM, U, gQ, dN, gR int32
	var dO, gS, gT, t, gU, bb, gV, gW, dP, dQ, dR, dS, dT, am, gX, gY int32
	var gZ, dU, bc, g0, g1, g2, dV, dW, g3, dX, g4, dY, g5, g6, J, dZ int32
	var g7, g8, d0, d1, d2, d3, d4, d5, d6, g9, ha, hb, hc, hd, he, u int32
	var d7, hf, hg, d8, v, d9, ea, eb, hh, ec, hi, ed, hj, hk, ee, ef int32
	var eg, eh, ei, ej, hl, hm, ek, V, el, em, en, eo, an, hn, ho, hp int32
	var hq, hr, hs, bd, be, ep, eq, er, es, bf, bg, ht, hu, hv, w, x int32
	var y, hw, hx, hy, W, X, bh, bi, bj, et, eu, f, g, h, ev, ao int32
	var ap, aq, ar, as, at, ew, ex, Y, ey, ez, eA, eB, au, eC, eD, av int32
	var eE, eF, aw, eG, eH, ax, eI, eJ, ay, eK, eL, eM, eN, eO, eP, bk int32
	var Z, aa, eQ, eR, eS, eT, hz, az, bl, bm, eU, z, aA, eV, eW, aB int32
	var eX, eY, ab, aC, hA, hB, hC, aD, eZ, e0, aE, e1, e2, e3, ac int32
	var hD int64
	_, _ = fa, hC
	e4 = m.G0
	b = e4 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bn = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e5
	hD = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hD
	if l3 == 0 {
		goto C
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto e
	}
	if ad == 0 {
		goto C
	}
	bo = l1 + l2<<2
	switch l2 {
	case 0:
		goto ax
	case 1:
		goto D
	case 2:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ae + 11658
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ae + 26280
	e8 = m.G26
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_Format(m, e9, ae+98397, b)
	a = m.M
f:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aE == 0 {
		goto j
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e1 {
		goto j
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e2
	if e2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
j:
	e3 = m.G1
	Fn2814(m, e3+11636, 363, e3+3024)
	a = m.M
	ac = 0
g:
	m.G0 = b + 128
	return ac
e:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aD == 0 {
		goto f
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eZ {
		goto f
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e0
	if e0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC + 11658
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aC + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC + 26280
	hA = m.G26
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_Format(m, hB, aC+98397, b+32)
	a = m.M
	goto e
aA:
	ab = A + 2
	goto c
aB:
	ab = A + 3
	goto c
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	by = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < by {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = by + 1
aC:
	fi = m.G5
	if j != fi {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
aE:
	bA = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bB = 0
	K = m.Env.PyObject_VectorcallMethod(m, fk, b+64, int32(-2147483646), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto E
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fl = m.G5
	if K != 0 {
		goto aF
	}
	f = bB
	g = fl
	h = 378
a:
	ev = 0
	ao = f
	ap = g
	aq = h
	ar = ev
	as = ev
k:
	at = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if at == 0 {
		goto l
	}
	ew = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ew {
		goto l
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ex
	if ex != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	Y = ao
	ey = ap
	ez = ar
	eA = as
	eB = aq
aG:
	au = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if au == 0 {
		goto m
	}
	eC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eC {
		goto m
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eD
	if eD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if av == 0 {
		goto n
	}
	eE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eE {
		goto n
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eF
	if eF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aw == 0 {
		goto o
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eG {
		goto o
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eH
	if eH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
o:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax == 0 {
		goto p
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eI {
		goto p
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eJ
	if eJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
p:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ay == 0 {
		goto q
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eK {
		goto q
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eL
	if eL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
q:
	if Y == 0 {
		goto r
	}
	eM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eM {
		goto r
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eN
	if eN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	eO = m.G1
	Fn2814(m, eO+11636, eB, eO+3024)
	a = m.M
	eP = 0
	bk = ey
	Z = ez
	aa = eA
aH:
	if Z == 0 {
		goto s
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eQ {
		goto s
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eR
	if eR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
s:
	if aa == 0 {
		goto t
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eS {
		goto t
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eT
	if eT != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
t:
	hz = *(*int32)(unsafe.Add(a, uint32(bk)))
	az = eP
	bl = bk
	bm = hz
aI:
	if 1073741823 < bm {
		z = az
		goto u
	}
	eU = bm + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eU
	if eU != 0 {
		z = az
		goto u
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	z = az
u:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aA == 0 {
		goto v
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eV {
		goto v
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eW
	if eW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
v:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB == 0 {
		ac = z
		goto g
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eX {
		ac = z
		goto g
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eY
	if eY != 0 {
		ac = z
		goto g
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	ac = z
	goto g
F:
	bt = (2 - l2) & 3
	if bt == 0 {
		aN = l2
		goto aJ
	}
	aL = l2
	aM = b + 56 + l2<<2
	bu = bt
aK:
	fd = *(*int32)(unsafe.Add(a, uint32(aM)))
	if fd == 0 {
		ab = aL
		goto c
	}
	bv = aL + 1
	bw = bu + -1
	if bw != 0 {
		aL = bv
		aM = aM + 4
		bu = bw
		goto aK
	}
	aN = bv
aJ:
	if uint32(l2+1) < 3 {
		goto h
	}
	A = aN
	B = b + 56 + aN<<2
aL:
	fe = *(*int32)(unsafe.Add(a, uint32(B)))
	if fe == 0 {
		ab = A
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if ff != 0 {
		goto aM
	}
	ab = A + 1
	goto c
ax:
	aK = 0
	fb = m.G1
	fc = Fn2916(m, l3, bo, b+64, aK, b+56, l2, ad, fb+11658, aK)
	a = m.M
	if fc < aK {
		goto e
	}
	goto F
C:
	if l2 != 2 {
		goto az
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < br {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = br + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bs {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bs + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	goto h
D:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bq {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bq + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = 0
	e6 = m.G1
	e7 = Fn2916(m, l3, bo, b+64, aH, b+56, l2, ad, e6+11658, aH)
	a = m.M
	if e7 < aH {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto F
ay:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bp {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bp + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	goto D
aM:
	fg = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if fg == 0 {
		goto aA
	}
	fh = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if fh == 0 {
		goto aB
	}
	bx = A + 4
	if bx != 2 {
		A = bx
		B = B + 16
		goto aL
	}
	goto h
aD:
	bO = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[16])))
	aP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[17])))
	fu = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, ft, aP, fu)
	a = m.M
	if L == 0 {
		goto aR
	}
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bP {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bP + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	N = L
aT:
	bS = m.Env.PyObject_IsInstance(m, j, N)
	a = m.M
	if bS != -1 {
		goto aU
	}
	cc = 0
	cd = 381
aV:
	ce = 0
	ao = cc
	ap = j
	aq = cd
	ar = ce
	as = ce
	goto k
aF:
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bG
	fm = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[18])))
	fn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(fn)+76))
	if bI == bG {
		goto aW
	}
	fo = m.G5
	fp = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, d, bH, fo)
	a = m.M
	bJ = fp
aX:
	bK = 0
	fs = m.G5
	if bK <= bJ {
		goto aY
	}
	f = bK
	g = fs
	h = 379
	goto a
aW:
	fq = m.G5
	fr = m.Env.PyObject_SetAttr(m, d, bH, fq)
	a = m.M
	bJ = fr
	goto aX
aY:
	bL = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < bM {
		z = bL
		goto u
	}
	aO = m.G5
	bN = bM + 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = bN
	az = aO
	bl = aO
	bm = bN
	goto aI
H:
	f = eu
	g = c
	h = 388
	goto a
w:
	et = 0
	Y = et
	ey = bh
	ez = bi
	eA = et
	eB = bj
	goto aG
aR:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto I
	}
	fv = m.G8
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, bQ, fw)
	a = m.M
	if fx != 0 {
		goto aZ
	}
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bR
	bh = j
	bi = bR
	bj = 381
	goto w
I:
	aQ = Fn2817(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	if aQ != 0 {
		N = aQ
		goto aT
	}
	bh = j
	bi = 0
	bj = 381
	goto w
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
J:
	fF = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[18])))
	fG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fG)+76))
	if ci == 0 {
		goto a0
	}
	fH = m.T0[ci].(func(*base.Module, int32, int32, int32) int32)(m, d, ch, c)
	a = m.M
	cj = fH
a1:
	ck = 0
	if ck <= cj {
		goto a2
	}
	f = ck
	g = c
	h = 383
	goto a
a3:
	cf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cf {
		goto K
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cg
	if cg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c = aT
	goto J
aU:
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto L
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bV
	if bS != bV {
		c = j
		goto J
	}
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bW
	bX = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[16])))
	aR = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[17])))
	fz = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, fy, aR, fz)
	a = m.M
	if O == bW {
		goto a4
	}
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bY + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	o = O
a6:
	fD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fE = m.G32
	if fD == fE {
		goto a7
	}
	C = 0
	b5 = b + 68
	P = o
	b6 = -2147483647
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	aT = Fn2806(m, P, b5, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aT
	if C == 0 {
		goto x
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b7 {
		goto x
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b8
	if b8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ca {
		goto M
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cb
	if cb != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if aT != 0 {
		goto a3
	}
	aU = b9
N:
	cc = aU
	cd = 382
	goto aV
a4:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto O
	}
	fA = m.G8
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, bZ, fB)
	a = m.M
	if fC != 0 {
		goto a9
	}
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b0
	aU = b0
	goto N
O:
	aS = Fn2817(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aS
	if aS != 0 {
		o = aS
		goto a6
	}
	aU = 0
	goto N
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
a7:
	af = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b1 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b1 + 1
ba:
	b2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b2 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = b2 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto P
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	C = af
	b5 = b + 64
	P = ag
	b6 = 2
	goto a8
a0:
	fI = m.Env.PyObject_SetAttr(m, d, ch, c)
	a = m.M
	cj = fI
	goto a1
a2:
	cl = 0
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[19])))
	cm = m.Env.PySequence_Contains(m, d, fK)
	a = m.M
	if !(cl <= cm) {
		f = cl
		g = c
		h = 384
		goto a
	}
	if cm != 0 {
		goto Q
	}
	fL = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[20])))
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if co == 0 {
		goto bc
	}
	fN = m.T0[co].(func(*base.Module, int32, int32) int32)(m, d, cn)
	a = m.M
	l = fN
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	if l != 0 {
		goto be
	}
	W = 0
	X = 385
i:
	bh = c
	bi = W
	bj = X
	goto w
Q:
	aW = 0
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[21])))
	cy = m.Env.PySequence_Contains(m, d, fY)
	a = m.M
	if aW <= cy {
		goto bf
	}
	f = aW
	g = c
	h = 386
	goto a
bc:
	fO = m.Env.PyObject_GetAttr(m, d, cn)
	a = m.M
	l = fO
	goto bd
be:
	fP = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[22])))
	fQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fQ)+64))
	if cq == 0 {
		goto bg
	}
	fR = m.G1
	fS = m.Env.Py_EnterRecursiveCall(m, fR+12836)
	a = m.M
	if fS != 0 {
		goto R
	}
	cr = m.T0[cq].(func(*base.Module, int32, int32, int32) int32)(m, l, cp, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cr != 0 {
		ah = cr
		goto S
	}
	fT = m.Env.PyErr_Occurred(m)
	a = m.M
	if fT != 0 {
		goto R
	}
	fU = m.G1
	fV = m.G28
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	m.Env.PyErr_SetString(m, fW, fU+47128)
	a = m.M
R:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cs
	f = cs
	g = c
	h = 385
	goto a
S:
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cu {
		goto T
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cv
	if cv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cw {
		goto U
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cx
	if cx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto Q
bg:
	ct = 0
	aV = m.Env.PyObject_Call(m, l, cp, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV
	if aV != 0 {
		ah = aV
		goto S
	}
	f = ct
	g = c
	h = 385
	goto a
bf:
	if cy != 0 {
		goto bh
	}
	fZ = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[20])))
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if cA == 0 {
		goto bi
	}
	f1 = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, d, cz)
	a = m.M
	n = f1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	aX = 387
	if n == 0 {
		f = aW
		g = c
		h = aX
		goto a
	}
	p = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	if p != 0 {
		goto bk
	}
	W = 0
	X = 388
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c4 + 1
bl:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, gl, b+64, int32(-2147483647), a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		goto V
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	if c6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c7
	c8 = 391
	if F == c7 {
		f = a4
		g = c
		h = c8
		goto a
	}
	c9 = 0
	da = Fn2968(m, c, F)
	a = m.M
	if da < c9 {
		f = c9
		g = c
		h = c8
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < db {
		goto W
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dc
	if dc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
W:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	if da == a5 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	dd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dd {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dd + 1
bm:
	gm = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[24])))
	gn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	df = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if df == 0 {
		goto bn
	}
	gp = m.T0[df].(func(*base.Module, int32, int32) int32)(m, d, de)
	a = m.M
	q = gp
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	dg = 392
	if q != 0 {
		goto bp
	}
	W = 0
	X = dg
	goto i
Y:
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto d
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cQ {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cR + 1
br:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a2
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	E = m.Env.PyObject_VectorcallMethod(m, gh, b+64, int32(-2147483647), a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cS {
		goto Z
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cT
	if cT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cU
	cV = 390
	if E == cU {
		f = a2
		g = c
		h = cV
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	cW = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Q = m.Env.PyObject_VectorcallMethod(m, gj, b+64, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Q
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cX {
		goto aa
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cY
	if cY != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cZ {
		goto ab
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = c0
	if c0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ab:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	if Q == a3 {
		f = a3
		g = c
		h = cV
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c1 {
		goto d
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c2
	if c2 != 0 {
		goto d
	}
	c3 = Q
	goto Y
bi:
	f2 = m.Env.PyObject_GetAttr(m, d, cz)
	a = m.M
	n = f2
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cB + 1
bs:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.Env.PyObject_VectorcallMethod(m, f4, b+64, int32(-2147483647), aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = D
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		goto ac
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	if cD != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cE
	if D == cE {
		eu = aY
		goto H
	}
	aZ = 0
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[14])))
	f7 = m.Env.PyDict_SetItem(m, p, f6, D)
	a = m.M
	if f7 < aZ {
		eu = aZ
		goto H
	}
	cF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cF {
		goto ad
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cG
	if cG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ad:
	f8 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[26])))
	f9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(f9)+64))
	if cI == 0 {
		goto bt
	}
	ga = m.G1
	gb = m.Env.Py_EnterRecursiveCall(m, ga+12836)
	a = m.M
	if gb != 0 {
		goto y
	}
	a0 = m.T0[cI].(func(*base.Module, int32, int32, int32) int32)(m, n, cH, p)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a0 == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	ai = a0
bv:
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cK {
		goto ae
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cL
	if cL != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cM {
		goto af
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cN
	if cN != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cO {
		goto d
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cP
	if cP == 0 {
		c3 = ai
		goto Y
	}
	goto d
bt:
	a1 = m.Env.PyObject_Call(m, n, cH, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	if a1 == 0 {
		f = aZ
		g = c
		h = aX
		goto a
	}
	ai = a1
	goto bv
y:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cJ
	f = cJ
	g = c
	h = aX
	goto a
bu:
	gc = m.Env.PyErr_Occurred(m)
	a = m.M
	if gc != 0 {
		goto y
	}
	gd = m.G1
	ge = m.G28
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	m.Env.PyErr_SetString(m, gf, gd+47128)
	a = m.M
	goto y
X:
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[27])))
	dr = m.Env.PySequence_Contains(m, d, gy)
	a = m.M
	if 0 <= dr {
		goto bw
	}
	ds = 0
	ao = ds
	ap = c
	aq = 393
	ar = ds
	as = a5
	goto k
bn:
	gq = m.Env.PyObject_GetAttr(m, d, de)
	a = m.M
	q = gq
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	r = m.Env.PyObject_VectorcallMethod(m, gs, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		goto ag
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = di
	if di != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dj {
		goto ah
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dk
	if dk != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ah:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6
	if r == a6 {
		W = a6
		X = dg
		goto i
	}
	gt = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[24])))
	gu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gu)+76))
	if dm == 0 {
		goto bx
	}
	gv = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, d, dl, r)
	a = m.M
	dn = gv
by:
	do = 0
	if do <= dn {
		goto bz
	}
	f = do
	g = c
	h = 392
	goto a
bx:
	gw = m.Env.PyObject_SetAttr(m, d, dl, r)
	a = m.M
	dn = gw
	goto by
bz:
	dp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dp {
		goto ai
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dq
	if dq != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	goto X
bw:
	dt = 0
	if dr != 0 {
		bd = dt
		be = dt
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = du + 1
bA:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, gA, b+64, int32(-2147483647), a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto aj
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dw
	if dw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if i != 0 {
		goto bB
	}
	W = a7
	X = 394
	goto i
b:
	hw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn2936(m, R, hw, hx, hy)
	a = m.M
	ao = w
	ap = c
	aq = x
	ar = i
	as = y
	goto k
A:
	ht = *(*int32)(unsafe.Add(a, uint32(b)+96))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	hv = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2936(m, U, ht, hu, hv)
	a = m.M
	w = bf
	x = bg
	y = e
	goto b
z:
	ep = m.G5
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < eq {
		es = ep
		goto bC
	}
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(er))) = eq + 1
	es = er
bC:
	eP = es
	bk = c
	Z = be
	aa = bd
	goto aH
bB:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dx
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2934(m, R, b+108, b+104, b+100)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dy {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dy + 1
bD:
	gB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gC = m.G32
	if gB == gC {
		goto bE
	}
	aj = b + 68
	s = i
	S = dx
	ak = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	al = Fn2806(m, s, aj, ak)
	a = m.M
	Fn2790(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dD {
		goto ak
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dE
	if dE != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ak:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dF
	if al == dF {
		goto bF
	}
	dG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dG {
		goto al
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dH
	if dH != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
al:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	gD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn2790(m, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	gE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2790(m, gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	gF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn2790(m, gF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	bd = T
	be = i
	goto z
bE:
	G = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dz {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = dz + 1
bG:
	dA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dA {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dA + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	a8 = 2
	a9 = b + 64
	dB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dB {
		aj = a9
		s = H
		S = G
		ak = a8
		goto B
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dC
	if dC != 0 {
		aj = a9
		s = H
		S = G
		ak = a8
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aj = a9
	s = H
	S = G
	ak = a8
	goto B
bF:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	gG = m.G26
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = Fn2935(m, R, gH)
	a = m.M
	if gI == 0 {
		w = I
		x = 396
		y = 0
		goto b
	}
	ba = m.G1
	Fn2814(m, ba+11636, 396, ba+3024)
	a = m.M
	Fn2927(m, R, b+120, b+116, b+124)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[24])))
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(gJ)+72))
	if dJ == 0 {
		goto bI
	}
	gK = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, d, dI)
	a = m.M
	e = gK
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	if e != 0 {
		goto bK
	}
	w = I
	x = 401
	y = 0
	goto b
bI:
	gL = m.Env.PyObject_GetAttr(m, d, dI)
	a = m.M
	e = gL
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	gM = m.G33
	if e == gM {
		goto am
	}
	gN = m.G34
	if e == gN {
		goto am
	}
	gO = m.G5
	if e != gO {
		goto bL
	}
am:
	gP = m.G33
	dM = base.B2i32(e == gP)
bM:
	if dM != 0 {
		goto bN
	}
	u = e
an:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d7 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d7 + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d8 = 0
	v = m.Env.PyObject_VectorcallMethod(m, hg, b+64, int32(-2147483646), d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d9 {
		goto ao
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ea
	if ea != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	eb = 407
	if v != 0 {
		goto bP
	}
	w = d8
	x = eb
	y = u
	goto b
bL:
	dK = 0
	dL = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if dK <= dL {
		dM = dL
		goto bM
	}
	w = dK
	x = 402
	y = e
	goto b
bN:
	U = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2934(m, U, b+96, b+92, b+88)
	a = m.M
	gQ = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[30])))
	gR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(gR)+72))
	if dO == 0 {
		goto bQ
	}
	gS = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, e, dN)
	a = m.M
	t = gS
bR:
	if t != 0 {
		goto bS
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	dU = gU
bT:
	Fn2790(m, dU)
	a = m.M
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc
	Fn2790(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bc
	g0 = m.G59
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = Fn2935(m, U, g1)
	a = m.M
	if g2 != 0 {
		goto bU
	}
	bf = bc
	bg = 404
	goto A
bQ:
	gT = m.Env.PyObject_GetAttr(m, e, dN)
	a = m.M
	t = gT
	goto bR
bS:
	bb = 0
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[31])))
	dP = Fn2850(m, t, gW, bb)
	a = m.M
	if dP == bb {
		dU = bb
		goto bT
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dQ {
		goto ap
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dR
	if dR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dS {
		goto aq
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dT
	if dT != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aq:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = am
	gX = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn2790(m, gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	gY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn2790(m, gY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2790(m, gZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
	u = dP
	goto an
bU:
	dV = m.G1
	Fn2814(m, dV+11636, 404, dV+3024)
	a = m.M
	Fn2927(m, U, b+84, b+112, b+80)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dW {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dW + 1
bV:
	g3 = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[32])))
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(g4)+72))
	if dY == 0 {
		goto bW
	}
	g5 = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, c, dX)
	a = m.M
	J = g5
bX:
	dZ = 406
	if J != 0 {
		goto bY
	}
	bf = e
	bg = dZ
	goto A
bW:
	g6 = m.Env.PyObject_GetAttr(m, c, dX)
	a = m.M
	J = g6
	goto bX
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d0 = m.Env.PyObject_VectorcallMethod(m, g8, b+64, int32(-2147483646), int32(0))
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d1 {
		goto ar
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d2
	if d2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	d3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d3 {
		goto as
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d4
	if d4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
as:
	if d0 == 0 {
		bf = 0
		bg = dZ
		goto A
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d5 {
		goto at
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d6
	if d6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
at:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2790(m, g9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ha = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn2790(m, ha)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn2790(m, hb)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	hd = *(*int32)(unsafe.Add(a, uint32(b)+92))
	he = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2936(m, U, hc, hd, he)
	a = m.M
	u = d0
	goto an
bP:
	hh = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[24])))
	hi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hi)+76))
	if ed == 0 {
		goto bZ
	}
	hj = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, d, ec, v)
	a = m.M
	ee = hj
b0:
	ef = 0
	if ef <= ee {
		goto b1
	}
	w = ef
	x = eb
	y = u
	goto b
bZ:
	hk = m.Env.PyObject_SetAttr(m, d, ec, v)
	a = m.M
	ee = hk
	goto b0
b1:
	eg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eg {
		goto au
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eh
	if eh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
au:
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ei + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	ej = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ek = 0
	V = m.Env.PyObject_VectorcallMethod(m, hm, b+64, int32(-2147483645), ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	el = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < el {
		goto av
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = em
	if em != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if V == 0 {
		w = ek
		x = 408
		y = u
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < en {
		goto aw
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eo
	if eo != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aw:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	hn = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn2790(m, hn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	ho = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn2790(m, ho)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	hp = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn2790(m, hp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	hq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hs = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn2936(m, R, hq, hr, hs)
	a = m.M
	bd = u
	be = i
	goto z
}
func Fn3378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gN, b, cJ, gO, br, bs, cK, bt, cL, gP, gQ, cM, gR, aD, cN, bu int32
	var gS, aE, gT, gU, gV, aF, cO, cP, aG, cQ, bv, bw, cR, gW, aH, cS int32
	var d, r, bx, cT, cU, gX, gY, cV, cW, aI, cX, gZ, cY, aJ, cZ, c0 int32
	var I, g0, c1, c2, c3, g1, g2, g3, aK, c4, c5, c6, c7, V, c8, g4 int32
	var g5, g6, g7, by, c9, bz, da, g8, g9, ha, aL, db, aM, dc, dd, h int32
	var hb, de, hc, bA, W, aN, hd, df, he, hf, X, dg, dh, hg, aO, aP int32
	var Y, c, f, di, hh, hi, dj, J, dk, dl, hj, dm, dn, hk, hl, hm int32
	var hn, ho, do, dp, dq, bB, dr, Z, hp, bC, y, hq, ds, bD, dt, bE int32
	var du, hr, bF, n, o, dv, dw, hs, ht, z, dx, dy, hu, dz, dA, hv int32
	var bG, dB, hw, hx, A, dC, hy, bH, hz, aa, dD, dE, hA, hB, hC, bI int32
	var hD, dF, ab, hE, dG, hF, bJ, bK, B, s, hG, dH, hH, hI, hJ, hK int32
	var hL, bL, hM, dI, bM, dJ, hN, dK, bN, dL, hO, hP, bO, hQ, hR, hS int32
	var bP, hT, dM, dN, hU, K, dO, hV, e, ac, dP, dQ, dR, hW, hX, ad int32
	var ae, dS, dT, bQ, bR, dU, dV, C, aQ, af, aR, aS, dW, dX, hY, aT int32
	var dY, dZ, ag, i, d0, hZ, h0, d1, L, d2, d3, h1, bS, d4, bT, aU int32
	var h2, h3, h4, h5, d5, p, d6, aV, h6, h7, h8, h9, d7, t, bU, ia int32
	var ib, d8, ic, id, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, bV, ej int32
	var ek, el, bW, em, en, bX, eo, ep, eq, er, es, et, eu, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, ev, D, ie, ew, ig, ex, ih, ii, j, ij, bY int32
	var ey, ez, eA, eB, eC, ik, il, N, ah, eD, eE, bZ, b0, eF, eG, a4 int32
	var E, u, a5, k, eH, eI, eJ, eK, eL, im, in, io, ip, iq, ir, eM int32
	var eN, eO, eP, eQ, is, b1, eR, it, iu, a6, eS, eT, g, eU, eV, iv int32
	var b2, iw, ai, eW, eX, ix, iy, iz, iA, iB, eY, eZ, q, iC, e0, iD int32
	var e1, iE, iF, l, iG, e2, e3, e4, iH, iI, a7, a8, e5, e6, e7, e8 int32
	var aj, O, e9, fa, iJ, iK, F, fb, fc, b3, fd, fe, iL, ff, fg, iM int32
	var fh, ak, iN, iO, iP, b4, iQ, G, iR, al, iS, iT, iU, b5, iV, H int32
	var b6, iW, iX, fi, iY, iZ, i0, b7, b8, b9, ca, fj, fk, cb, fl, fm int32
	var fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, a9, fy, fz, fA, fB int32
	var fC, fD, fE, cc, fF, fG, fH, cd, ce, cf, am, an, ao, ap, aq, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, cg, ch, ci, cj, ck, i1, fQ, fR, fS int32
	var fT, fU, fV, fW, cl, cm, cn, co, cp, cq, cr, cs, ct, fX, ba, fY int32
	var fZ, f0, f1, f2, f3, f4, f5, f6, cu, i2, i3, cv, f7, i4, i5, i6 int32
	var f8, ar, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, f9, ga, cG, cH, cI, gb, gc, gd, ge int32
	var gf, gg, gh, gi, gj, gk, gl, gm, gn, as, v, at, au, av, aw, ax int32
	var ay, az, w, bm, gp, gq, bn, gr, gs, bo, gt, gu, gv, gw, i7, P int32
	var x, Q, aA, R, S, T, U, gx, gy, gz, gA, gB, gC, gD, gE, gF int32
	var gG, gH, gI, bp, gJ, gK, bq, gL, gM, aB, aC int32
	var i8 int64
	_, _, _, _, _, _ = gV, g0, g3, g6, ha, i6
	gN = m.G0
	b = gN - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cJ = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gO
	i8 = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i8
	if l3 == 0 {
		goto P
	}
	br = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if br < 0 {
		goto j
	}
	if br == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 40398
	g0 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aP
	}
	c1 = I + 7019
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c1
	if l2 < 1 {
		goto aR
	}
	c2 = 2
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c2
	if l2 < 1 {
		goto aT
	}
	c3 = I + 26280
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c3
	g1 = m.G26
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, I+98397, b)
	a = m.M
b:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aK == 0 {
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < c4 {
		goto k
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = c5
	if c5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
k:
	c6 = m.G1
	Fn3282(m, c6+40386, 72, c6+1950)
	a = m.M
	aB = b
	aC = 0
c:
	m.G0 = aB + 160
	return aC
l:
	if T == 0 {
		goto m
	}
	gx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gx {
		goto m
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gy
	if gy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
m:
	if Q == 0 {
		goto n
	}
	gz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gz {
		goto n
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gA
	if gA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
n:
	if P == 0 {
		goto o
	}
	gB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gB {
		goto o
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gC
	if gC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	if U == 0 {
		goto p
	}
	gD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gD {
		goto p
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gE
	if gE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	if R == 0 {
		goto q
	}
	gF = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gF {
		goto q
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gG
	if gG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
q:
	gH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gH {
		goto S
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gI
	if gI != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
S:
	bp = *(*int32)(unsafe.Add(a, uint32(x)+104))
	if bp == 0 {
		goto r
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gJ {
		goto r
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gK
	if gK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
r:
	bq = *(*int32)(unsafe.Add(a, uint32(x)+108))
	if bq == 0 {
		aB = x
		aC = S
		goto c
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gL {
		aB = x
		aC = S
		goto c
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gM
	if gM != 0 {
		aB = x
		aC = S
		goto c
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aB = x
	aC = S
	goto c
a:
	bm = *(*int32)(unsafe.Add(a, uint32(v)+156))
	if bm == 0 {
		goto s
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gp {
		goto s
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = gq
	if gq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
s:
	bn = *(*int32)(unsafe.Add(a, uint32(v)+152))
	if bn == 0 {
		goto t
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gr {
		goto t
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gs
	if gs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
t:
	bo = *(*int32)(unsafe.Add(a, uint32(v)+148))
	if bo == 0 {
		goto u
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gt {
		goto u
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = gu
	if gu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
u:
	if w == 0 {
		goto v
	}
	gv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gv {
		goto v
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gw
	if gw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	i7 = m.G1
	Fn3282(m, i7+40386, ay, aw)
	a = m.M
	P = as
	x = v
	Q = at
	aA = au
	R = av
	S = 0
	T = ax
	U = az
	goto l
T:
	gn = 0
	as = gh
	v = b
	at = gi
	au = d
	av = gn
	aw = gj
	ax = gk
	ay = gl
	az = gm
	w = gn
	goto a
U:
	gh = gc
	gi = gd
	gj = ge
	gk = gf
	gl = gg
	gm = 0
	goto T
w:
	gb = 0
	gc = gb
	gd = gb
	ge = cG
	gf = cH
	gg = cI
	goto U
V:
	f9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < f9 {
		as = bc
		v = bd
		at = be
		au = bf
		av = bg
		aw = bh
		ax = bi
		ay = bj
		az = bk
		w = bl
		goto a
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ga
	if ga != 0 {
		as = bc
		v = bd
		at = be
		au = bf
		av = bg
		aw = bh
		ax = bi
		ay = bj
		az = bk
		w = bl
		goto a
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	as = bc
	v = bd
	at = be
	au = bf
	av = bg
	aw = bh
	ax = bi
	ay = bj
	az = bk
	w = bl
	goto a
W:
	if cw == 0 {
		as = cx
		v = b
		at = cy
		au = cz
		av = cA
		aw = cB
		ax = cC
		ay = cD
		az = cE
		w = cF
		goto a
	}
	bb = cw
	bc = cx
	bd = b
	be = cy
	bf = cz
	bg = cA
	bh = cB
	bi = cC
	bj = cD
	bk = cE
	bl = cF
	goto V
X:
	f5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f5 {
		goto Y
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f6
	if f6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cu
	i2 = m.G1
	i3 = Fn3383(m)
	a = m.M
	if i3 == cu {
		goto aV
	}
	f8 = i2 + 1950
aW:
	ar = 0
	cw = W
	cx = ar
	cy = ar
	cz = d
	cA = ar
	cB = f8
	cC = ar
	cD = 85
	cE = ar
	cF = cu
	goto W
d:
	di = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	dj = 0
	J = m.Env.PyObject_VectorcallMethod(m, hi, b+112, int32(-2147483646), dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = J
	dk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dk {
		goto Z
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dl
	if dl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	hj = m.G1
	if J != 0 {
		goto aX
	}
	gc = dj
	gd = f
	ge = hj + 1950
	gf = c
	gg = 87
	goto U
x:
	if 1073741823 < aP {
		c = aO
		f = Y
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aP + 1
	c = aO
	f = Y
	goto d
aY:
	hc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(hc)+112))
	W = m.T0[bA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if W != 0 {
		goto aZ
	}
	f4 = 0
	goto X
aa:
	cG = de
	cH = 0
	cI = 85
	goto w
a0:
	h = m.Env.PyObject_GetIter(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h
	hb = m.G1
	if h != 0 {
		goto aY
	}
	de = hb + 1950
	goto aa
a1:
	aL = *(*int32)(unsafe.Add(a, uint32(r)+16))
	db = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < db {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = db + 1
a2:
	aM = *(*int32)(unsafe.Add(a, uint32(r)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dc {
		c = aL
		f = aM
		goto d
	}
	dd = dc + 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dd
	aO = aL
	aP = dd
	Y = aM
	goto x
ab:
	if V < 3 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	c8 = m.G1
	g4 = m.G39
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_Format(m, g5, c8+98481, b+32)
	a = m.M
	de = c8 + 1950
	goto aa
a4:
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if c7 == 2 {
		goto a1
	}
	V = c7
	goto ab
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bx
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cT {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cT + 1
a5:
	cU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gX = m.G16
	if cU == gX {
		goto a4
	}
	gY = m.G22
	if cU != gY {
		goto a0
	}
	cV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if cV != 2 {
		V = cV
		goto ab
	}
	cW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cX {
		cY = cW
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cX + 1
	gZ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cY = gZ
a6:
	aJ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cZ {
		c = aI
		f = aJ
		goto d
	}
	c0 = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = c0
	aO = aI
	aP = c0
	Y = aJ
	goto x
P:
	switch l2 + -1 {
	case 0:
		bv = 0
		goto ac
	case 1:
		goto a7
	default:
		goto aO
	}
j:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aF == 0 {
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cO {
		goto b
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cP
	if cP != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto b
Q:
	gP = m.G1
	gQ = Fn3370(m, l3, l1+l2<<2, b+112, b+104, l2, br, gP+40398)
	a = m.M
	if gQ < 0 {
		goto j
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cM != 0 {
		bu = cM
		goto a8
	}
	gR = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[37])))
	cN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cN {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cN + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	bu = aD
a8:
	if l2 != 0 {
		d = bu
		goto e
	}
	gS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if gS != 0 {
		d = bu
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE + 40398
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE + 99017
	gT = m.G26
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_Format(m, gU, aE+98397, b+80)
	a = m.M
	goto j
R:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	cL = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cL {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cL + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bt
	goto Q
aN:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cK {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cK + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	goto R
ac:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	cR = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cR {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cR + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bw
	if bv != 0 {
		d = bv
		goto e
	}
	gW = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[37])))
	cS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cS {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cS + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	d = aH
	goto e
a7:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cQ {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cQ + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	bv = aG
	goto ac
aP:
	c1 = I + 7679
	goto aQ
aR:
	c2 = 1
	goto aS
aT:
	c3 = I + 99017
	goto aU
a3:
	g7 = m.G1
	by = 0
	c9 = 85
	if !(by <= V) {
		cG = g7 + 1950
		cH = by
		cI = c9
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	bz = m.G1
	if V == 1 {
		goto bf
	}
	da = 26280
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz + da
	g8 = m.G39
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_Format(m, g9, bz+49410, b+48)
	a = m.M
	cG = bz + 1950
	cH = by
	cI = c9
	goto w
bf:
	da = 99017
	goto bg
aZ:
	aN = m.T0[bA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aN
	if aN == 0 {
		f4 = 1
		goto X
	}
	hd = m.G1
	df = 0
	he = m.T0[bA].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	hf = Fn3379(m, he, 2)
	a = m.M
	if !(df <= hf) {
		X = 0
		bb = W
		bc = X
		bd = b
		be = X
		bf = d
		bg = X
		bh = hd + 1950
		bi = df
		bj = 85
		bk = X
		bl = X
		goto V
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dg {
		goto ad
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dh
	if dh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hg = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = W
	aP = hg
	Y = aN
	goto x
aX:
	dm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dm {
		goto ae
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dn
	if dn != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	hk = m.G33
	if c == hk {
		goto af
	}
	hl = m.G34
	if c == hl {
		goto af
	}
	hm = m.G5
	if c != hm {
		goto bh
	}
af:
	hn = m.G33
	dq = base.B2i32(c == hn)
bi:
	if dq == 0 {
		goto bj
	}
	bB = b + 116
	if J != 0 {
		goto bk
	}
	dr = 87
bl:
	Z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	bC = hp
bm:
	y = *(*int32)(unsafe.Add(a, uint32(bC)))
	if y == 0 {
		goto bn
	}
	hq = m.G5
	if y != hq {
		goto bo
	}
bn:
	ds = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if ds != 0 {
		bC = ds
		goto bm
	}
	bD = 0
	bF = bD
	n = bD
	o = bD
bp:
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dv {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dv + 1
bq:
	dw = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	z = m.Env.PyObject_VectorcallMethod(m, ht, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = z
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dx {
		goto ag
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dy
	if dy != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	hu = m.G1
	if z == 0 {
		goto br
	}
	dz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dz {
		goto ah
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dA
	if dA != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	hv = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[38])))
	dB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dB {
		A = bG
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dB + 1
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[38])))
	A = hx
bs:
	dC = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[39])))
	bH = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[40])))
	hz = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, hy, bH, hz)
	a = m.M
	if aa == 0 {
		goto bt
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dD {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dD + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aa
	D = aa
bv:
	ie = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[41])))
	ig = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if ex == 0 {
		goto bw
	}
	ih = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, D, ew)
	a = m.M
	j = ih
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	ij = m.G1
	bY = 100
	if j != 0 {
		goto by
	}
	ey = ij + 1950
	ez = bY
bz:
	cd = ey
	ce = ez
	cf = 0
ai:
	am = A
	an = cd
	ao = ce
	ap = cf
	aq = 0
f:
	fI = 0
	fJ = fI
	fK = am
	fL = an
	fM = ao
	fN = fI
	fO = ap
	fP = aq
bA:
	cl = fJ
	cm = d
	cn = fK
	co = fL
	cp = c
	cq = fM
	cr = fN
	cs = fO
	ct = fP
aj:
	fX = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	ba = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = bF
	if ba == 0 {
		goto y
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fY {
		goto y
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fZ
	if fZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
y:
	if n == 0 {
		goto z
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f0 {
		goto z
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = f1
	if f1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	if o == 0 {
		goto A
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f2 {
		goto A
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f3
	if f3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	cw = ct
	cx = cl
	cy = f
	cz = cm
	cA = cn
	cB = co
	cC = cp
	cD = cq
	cE = cr
	cF = cs
	goto W
bh:
	ho = m.G1
	do = 0
	dp = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if do <= dp {
		dq = dp
		goto bi
	}
	gh = 0
	gi = f
	gj = ho + 1950
	gk = c
	gl = 88
	gm = do
	goto T
ak:
	fW = 0
	cl = fW
	cm = d
	cn = fQ
	co = fR
	cp = fS
	cq = fT
	cr = fW
	cs = fU
	ct = fV
	goto aj
B:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(cg))) = ck
	i1 = m.G1
	fQ = ch
	fR = i1 + 1950
	fS = ci
	fT = cj
	fU = ck
	fV = ck
	goto ak
al:
	am = g
	an = fF
	ao = fG
	ap = fH
	aq = 0
	goto f
C:
	fQ = g
	fR = cc
	fS = F
	fT = 103
	fU = b3
	fV = 0
	goto ak
am:
	fx = *(*int32)(unsafe.Add(a, uint32(Z)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = bF
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fy
	if a9 == fy {
		goto D
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fz {
		goto D
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fA
	if fA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
D:
	if n == 0 {
		goto E
	}
	fB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fB {
		goto E
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fC
	if fC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	if o == 0 {
		goto F
	}
	fD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fD {
		goto F
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fE
	if fE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	P = fr
	x = b
	Q = f
	aA = fs
	R = fw
	S = ft
	T = fu
	U = fv
	goto l
by:
	eA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eA {
		goto an
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eB
	if eB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
an:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eC
	ik = *(*int32)(unsafe.Add(a, uint32(j)+4))
	il = m.G32
	if ik == il {
		goto bB
	}
	a4 = -2147483647
	E = j
	u = eC
	a5 = bB
G:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	k = Fn3280(m, E, a5, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	if u == 0 {
		goto H
	}
	eH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eH {
		goto H
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eI
	if eI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	eJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eJ {
		goto ao
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eK
	if eK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ao:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eL
	im = m.G1
	if k != 0 {
		goto bC
	}
	cd = im + 1950
	ce = bY
	cf = eL
	goto ai
g:
	ev = 0
	am = ev
	an = a1
	ao = a2
	ap = a3
	aq = ev
	goto f
ap:
	a1 = bK
	a2 = bJ
	a3 = ab
	goto g
h:
	cl = ag
	cm = i
	cn = d1
	co = aW
	cp = c
	cq = aX
	cr = aY
	cs = aZ
	ct = a0
	goto aj
aq:
	eu = 0
	aW = et
	aX = bT
	aY = L
	aZ = eu
	a0 = eu
	goto h
ar:
	aW = es
	aX = bT
	aY = L
	aZ = 0
	a0 = p
	goto h
I:
	fr = ag
	fs = i
	ft = ee
	fu = c
	fv = L
	fw = el
	goto am
bj:
	eq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eq {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eq + 1
bD:
	er = 0
	P = er
	x = b
	Q = f
	aA = d
	R = 0
	S = f
	T = c
	U = er
	goto l
bk:
	dr = 0
	goto bl
bo:
	dt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dt {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = dt + 1
bE:
	bE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	du = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < du {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = du + 1
bF:
	hr = m.Env.PyException_GetTraceback(m, y)
	a = m.M
	bF = y
	n = bE
	o = hr
	goto bp
br:
	dF = 90
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ab
	hE = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(Z)+88))
	hF = m.G54
	if dG != 0 {
		goto bG
	}
	a1 = hE + 1950
	a2 = dF
	a3 = ab
	goto g
bt:
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE == 0 {
		goto as
	}
	hA = m.G8
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, dE, hB)
	a = m.M
	if hC != 0 {
		goto bH
	}
	cg = b + 152
	ch = A
	ci = c
	cj = 100
	goto B
as:
	bI = Fn3285(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bI
	hD = m.G1
	if bI != 0 {
		D = bI
		goto bv
	}
	ey = hD + 1950
	ez = 100
	goto bz
bH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bG:
	if z != 0 {
		goto bI
	}
	bJ = 90
bJ:
	if z != 0 {
		goto bK
	}
	bK = hu + 1950
bL:
	B = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	s = *(*int32)(unsafe.Add(a, uint32(hF)))
	if B == s {
		goto J
	}
	hG = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(hG)+84))
	if dH&67108864 == 0 {
		goto bM
	}
	hH = Fn3371(m, B, s)
	a = m.M
	bO = hH
at:
	if bO == 0 {
		goto ap
	}
J:
	hQ = m.G1
	Fn3282(m, hQ+40386, bJ, bK)
	a = m.M
	Fn3380(m, Z, b+148, b+152, b+156)
	a = m.M
	hR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(hR)+87)))
	if hS&16 != 0 {
		goto bN
	}
	ag = 0
	i = d
K:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = d0 + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	d1 = 0
	L = m.Env.PyObject_VectorcallMethod(m, h0, b+112, int32(-2147483646), d1)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d2 {
		goto au
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d3
	if d3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
au:
	h1 = m.G1
	if L != 0 {
		goto bP
	}
	bS = 0
	aW = h1 + 1950
	aX = 96
	aY = bS
	aZ = bS
	a0 = bS
	goto h
bI:
	bJ = dr
	goto bJ
bK:
	bK = 0
	goto bL
bM:
	hI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+84))
	if -1 < hJ {
		goto i
	}
	if -1 < dH {
		goto i
	}
	hK = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if hK&1073741824 == 0 {
		goto i
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if hL&64 == 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if bL == 0 {
		goto bQ
	}
	hM = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	if 1 <= dI {
		goto bR
	}
	a1 = hM + 1950
	a2 = dF
	a3 = ab
	goto g
i:
	hP = m.Env.PyErr_GivenExceptionMatches(m, B, s)
	a = m.M
	bO = hP
	goto at
bQ:
	bN = B
bS:
	if bN == 0 {
		goto bT
	}
	dL = *(*int32)(unsafe.Add(a, uint32(bN)+128))
	if dL != s {
		bN = dL
		goto bS
	}
	goto J
bR:
	bM = bL + 16
	dJ = dI
bU:
	hN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if hN == s {
		goto J
	}
	dK = dJ + -1
	if dK != 0 {
		bM = bM + 4
		dJ = dK
		goto bU
	}
	goto ap
bT:
	hO = m.G30
	bO = base.B2i32(s == hO)
	goto at
bN:
	bP = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hT
	dM = 94
	dN = 0
	hU = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[44])))
	K = Fn3277(m, hU, b+112, 1)
	a = m.M
	if K == 0 {
		a1 = bP + 1950
		a2 = dM
		a3 = dN
		goto g
	}
	dO = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[43])))
	e = Fn3278(m, K, hV)
	a = m.M
	if e == 0 {
		am = 0
		an = dO + 1950
		ao = dM
		ap = dN
		aq = K
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac + 1
	if ac == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	dP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dP {
		goto av
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dQ
	if dQ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
av:
	dR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dR {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dR + 1
bV:
	hW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hX = m.G32
	if hW == hX {
		goto bW
	}
	C = e
	aQ = -2147483647
	af = 0
	aR = bB
M:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	aS = Fn3280(m, C, aR, aQ)
	a = m.M
	Fn3266(m, af)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dW {
		goto aw
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dX
	if dX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aw:
	hY = m.G1
	if aS != 0 {
		goto bX
	}
	aT = 0
	fJ = e
	fK = aT
	fL = hY + 1950
	fM = 95
	fN = aT
	fO = aT
	fP = aT
	goto bA
bW:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dS {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dS + 1
bY:
	dT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dT {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dT + 1
bZ:
	bQ = 2
	bR = b + 112
	dU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dU {
		C = ad
		aQ = bQ
		af = ae
		aR = bR
		goto M
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dV
	if dV != 0 {
		C = ad
		aQ = bQ
		af = ae
		aR = bR
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	C = ad
	aQ = bQ
	af = ae
	aR = bR
	goto M
bX:
	dY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dY {
		ag = e
		i = aS
		goto K
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dZ
	if dZ != 0 {
		ag = e
		i = aS
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ag = e
	i = aS
	goto K
bP:
	d4 = m.G1
	bT = 97
	aU = m.Env.PyObject_Str(m, L)
	a = m.M
	if aU == 0 {
		et = d4 + 1950
		goto aq
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[45])))
	h3 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	h4 = m.G15
	if h3 == h4 {
		p = aU
		goto ax
	}
	h5 = m.G1
	d5 = Fn3381(m, aU, h2)
	a = m.M
	if d5 != 0 {
		p = d5
		goto ax
	}
	et = h5 + 1950
	goto aq
ax:
	d6 = m.G1
	aV = m.Env.PyObject_Str(m, f)
	a = m.M
	if aV == 0 {
		es = d6 + 1950
		goto ar
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[45])))
	h7 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	h8 = m.G15
	if h7 == h8 {
		t = aV
		goto ay
	}
	h9 = m.G1
	d7 = Fn3381(m, aV, h6)
	a = m.M
	if d7 != 0 {
		t = d7
		goto ay
	}
	es = h9 + 1950
	goto ar
ay:
	bU = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ib
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	ic = *(*int32)(unsafe.Add(a, uint32(p)+8))
	id = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ea = 25
	eb = 31
	ec = 2
	ed = 7
	ee = Fn3382(m, b+112, 4, ic+id+3, d9<<(uint(ea)%32)>>(uint(eb)%32)+int32(uint32(d9)>>(uint(ec)%32))&ed|(d8<<(uint(ea)%32)>>(uint(eb)%32)+int32(uint32(d8)>>(uint(ec)%32))&ed))
	a = m.M
	if ee == 0 {
		aW = bU + 1950
		aX = bT
		aY = L
		aZ = t
		a0 = p
		goto h
	}
	ef = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ef {
		goto az
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eg
	if eg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
az:
	eh = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eh {
		goto aA
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ei
	if ei != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aA:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ej = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ej {
		goto aB
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = ek
	if ek != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aB:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = el
	bW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	em = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < em {
		goto aC
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = en
	if en != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	eo = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eo {
		goto I
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ep
	if ep != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	goto I
bw:
	ii = m.Env.PyObject_GetAttr(m, D, ew)
	a = m.M
	j = ii
	goto bx
bB:
	N = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eD {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eD + 1
b0:
	eE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eE {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eE + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = N
	bZ = 2
	b0 = b + 112
	eF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eF {
		a4 = bZ
		E = N
		u = ah
		a5 = b0
		goto G
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eG
	if eG != 0 {
		a4 = bZ
		E = N
		u = ah
		a5 = b0
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	a4 = bZ
	E = N
	u = ah
	a5 = b0
	goto G
bC:
	in = m.G33
	if k == in {
		goto aD
	}
	io = m.G34
	if k == io {
		goto aD
	}
	ip = m.G5
	if k != ip {
		goto b2
	}
aD:
	iq = m.G33
	eO = base.B2i32(k == iq)
b3:
	eP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eP {
		goto aE
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eQ
	if eQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if eO != 0 {
		goto b4
	}
	g = A
N:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eU
	eV = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[39])))
	b2 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[48])))
	iw = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, iv, b2, iw)
	a = m.M
	if ai == eU {
		goto b5
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eW {
		q = ai
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = eW + 1
	q = ai
aF:
	iC = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[49])))
	iD = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(iD)+72))
	if e1 == 0 {
		goto b6
	}
	iE = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, q, e0)
	a = m.M
	l = iE
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l
	iG = m.G1
	e2 = 102
	if l != 0 {
		goto b8
	}
	am = g
	an = iG + 1950
	ao = e2
	ap = 0
	aq = q
	goto f
b2:
	ir = m.G1
	eM = 0
	eN = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if eM <= eN {
		eO = eN
		goto b3
	}
	cd = ir + 1950
	ce = bY
	cf = eM
	goto ai
b4:
	is = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[50])))
	eR = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < eR {
		a6 = b1
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = eR + 1
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[50])))
	a6 = iu
b9:
	eS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eS {
		g = a6
		goto N
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eT
	if eT != 0 {
		g = a6
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	g = a6
	goto N
b5:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto aG
	}
	ix = m.G1
	iy = m.G8
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_GivenExceptionMatches(m, eX, iz)
	a = m.M
	if iA != 0 {
		goto ca
	}
	eZ = ix + 1950
cb:
	fF = eZ
	fG = 102
	fH = 0
	goto al
aG:
	iB = m.G1
	eY = Fn3285(m, b2)
	a = m.M
	if eY != 0 {
		q = eY
		goto aF
	}
	eZ = iB + 1950
	goto cb
ca:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
b6:
	iF = m.Env.PyObject_GetAttr(m, q, e0)
	a = m.M
	l = iF
	goto b7
b8:
	e3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e3 {
		goto aH
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = e4
	if e4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aH:
	iH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iI = m.G32
	if iH == iI {
		goto cc
	}
	aj = l
	O = 0
	e9 = -2147483646
	fa = bB
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iK
	F = Fn3280(m, aj, fa, e9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	if O == 0 {
		goto O
	}
	fb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fb {
		goto O
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fc
	if fc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
O:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b3
	fd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fd {
		goto aI
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fe
	if fe != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	iL = m.G1
	if F != 0 {
		goto ce
	}
	fF = iL + 1950
	fG = e2
	fH = b3
	goto al
cc:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e5 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = e5 + 1
cf:
	e6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e6 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = e6 + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a8
	e7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e7 {
		goto aJ
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e8
	if e8 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aJ:
	aj = a8
	O = a7
	e9 = 3
	fa = b + 112
	goto cd
ce:
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ff {
		goto aK
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fg
	if fg != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aK:
	iM = m.G1
	fh = 103
	ak = m.Env.PyObject_Str(m, F)
	a = m.M
	if ak == 0 {
		cg = b + 156
		ch = g
		ci = F
		cj = fh
		goto B
	}
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[45])))
	iO = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	iP = m.G15
	if iO != iP {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	G = ak
ci:
	iR = m.G1
	al = m.Env.PyObject_Str(m, f)
	a = m.M
	if al != 0 {
		goto cj
	}
	cg = b + 152
	ch = g
	ci = F
	cj = fh
	goto B
ch:
	b4 = Fn3381(m, ak, iN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b4
	iQ = m.G1
	if b4 != 0 {
		G = b4
		goto ci
	}
	cc = iQ + 1950
	goto C
cj:
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[45])))
	iT = *(*int32)(unsafe.Add(a, uint32(al)+4))
	iU = m.G15
	if iT != iU {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	H = al
cl:
	b6 = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iW
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	iX = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = iX
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	fi = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	iY = *(*int32)(unsafe.Add(a, uint32(g)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	i0 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	b7 = 25
	b8 = 31
	b9 = 2
	ca = 7
	fj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(H)+16))
	cb = Fn3382(m, b+112, 6, iY<<1+iZ+i0+3, fi<<(uint(b7)%32)>>(uint(b8)%32)+int32(uint32(fi)>>(uint(b9)%32))&ca|(fj<<(uint(b7)%32)>>(uint(b8)%32)+int32(uint32(fj)>>(uint(b9)%32))&ca)|(fk<<(uint(b7)%32)>>(uint(b8)%32)+int32(uint32(fk)>>(uint(b9)%32))&ca))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cb
	if cb != 0 {
		goto cm
	}
	cc = b6 + 1950
	goto C
ck:
	b5 = Fn3381(m, al, iS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b5
	iV = m.G1
	if b5 != 0 {
		H = b5
		goto cl
	}
	cc = iV + 1950
	goto C
cm:
	fl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fl {
		goto aL
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fm
	if fm != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aL:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fo {
		goto aM
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fp
	if fp != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aM:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fq
	fr = fq
	fs = d
	ft = cb
	fu = F
	fv = fn
	fw = g
	goto am
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f4
	cv = m.G1
	if W != 0 {
		goto cn
	}
	f7 = 26280
co:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv + f7
	i4 = m.G39
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_Format(m, i5, cv+49410, b+64)
	a = m.M
	f8 = cv + 1950
	goto aW
cn:
	f7 = 99017
	goto co
}
func Fn7855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ip = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[53])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 72688
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap + 26280
	fV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aO
	}
	b2 = ap + 7019
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b2
	if l2 < 2 {
		goto aQ
	}
	b3 = 3
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b3
	fW = m.G26
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	fY = m.Env.PyErr_Format(m, fX, ap+98397, b)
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
	Fn7660(m, fE+72644, 885, fE+1735)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb + 72688
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb + 26280
	im = m.G26
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_Format(m, in, bb+98397, b+64)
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
	Fn7660(m, fo+72644, w, fo+1735)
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
	cc = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[57])))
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
	f5 = m.G8
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_GivenExceptionMatches(m, ca, f6)
	a = m.M
	if f7 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aW:
	cb = Fn7656(m, bt)
	a = m.M
	if cb == 0 {
		goto w
	}
	y = cb
	goto x
aX:
	f4 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[54])))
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
	f2 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[55])))
	bt = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[56])))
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
	fL = Fn7760(m, l3, l1+l2<<2, b+144, b+96, l2, bj, fK+72688)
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
	b2 = ap + 7679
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
	ck = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[58])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[59])))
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
	ct = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[60])))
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
	h7 = m.G12
	if eS == h7 {
		goto D
	}
	h8 = m.G12
	h9 = m.Env.PyType_IsSubtype(m, eS, h8)
	a = m.M
	if h9 != 0 {
		goto D
	}
	eT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ia = m.G14
	if eT == ia {
		goto D
	}
	ib = m.G14
	ic = m.Env.PyType_IsSubtype(m, eT, ib)
	a = m.M
	if ic == 0 {
		goto bg
	}
D:
	id = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ie = m.G12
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
	gh = m.G11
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
	gk = m.G12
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
	cp = Fn7767(m, gl)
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
	hZ = m.G12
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
	h2 = m.G12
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
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[61])))
	cv = Fn7766(m, d, gs)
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
	gt = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[55])))
	bu = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[62])))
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
	cA = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[63])))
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
	c1 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[64])))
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
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[61])))
	c5 = Fn7821(m, O, gU)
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
	gV = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[55])))
	bx = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[62])))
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
	dd = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[63])))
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
	dh = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[65])))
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
	gv = m.G8
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_GivenExceptionMatches(m, cy, gw)
	a = m.M
	if gx == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bH:
	cz = Fn7656(m, bu)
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
	cE = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[64])))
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
	cI = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[65])))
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
	gO = Fn7646(m, au, cS, cR)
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
	dI = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[64])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[61])))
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
	dS = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[65])))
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
	gX = m.G8
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_GivenExceptionMatches(m, db, gY)
	a = m.M
	if gZ == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	dc = Fn7656(m, bx)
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
	dn = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[64])))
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
	hg = Fn7646(m, ax, dy, dx)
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
	hm = m.G11
	if dM == hm {
		hn = *(*int32)(unsafe.Add(a, uint32(x)+8))
		aJ = hn & 1
		goto F
	}
	ho = m.G12
	if dM == ho {
		is = *(*float64)(unsafe.Add(a, uint32(x)+8))
		aJ = base.F64_eq(is, float64(0))
		goto F
	}
	dN = 0
	hp = m.Env.PyObject_RichCompare(m, x, dL, int32(2))
	a = m.M
	dO = Fn7767(m, hp)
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
	ek = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[65])))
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
	hD = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[55])))
	bH = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[62])))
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
	ed = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[63])))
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
	bD = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[66])))
	hw = m.G5
	if bD == hw {
		goto ci
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(d1)+84))
	hy = m.G15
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
	hB = m.G73
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	ae = Fn7646(m, hC, b+132, -2147483647)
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
	Fn7692(m, ae, bF, bF)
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
	hF = m.G8
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_GivenExceptionMatches(m, eb, hG)
	a = m.M
	if hH == 0 {
		goto X
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	ec = Fn7656(m, bH)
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
	et = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[64])))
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
	hY = Fn7646(m, aA, eH, eG)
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
	h0 = m.G11
	if eQ == h0 {
		iu = m.Env.PyLong_AsDouble(m, c)
		a = m.M
		bg = iu
		goto Z
	}
	iv = Fn7856(m, c)
	a = m.M
	bg = iv
	goto Z
bp:
	h3 = m.G11
	if eR == h3 {
		ix = m.Env.PyLong_AsDouble(m, f)
		a = m.M
		bh = ix
		goto aa
	}
	iy = Fn7856(m, f)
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
	aP = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[54])))
	eY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eY {
		l = aP
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eY + 1
	l = aP
	goto b
bh:
	aM = Fn7846(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aM
	eV = 915
	if aM == 0 {
		aR = cg
		aS = eV
		goto h
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ih = m.G12
	if ig == ih {
		ai = aM
		goto Y
	}
	V = 0
	ii = Fn7847(m, b+172)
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
func Fn8600(m *base.Module, l0 int32) int32 {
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
	bb = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[67])))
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
	m.Env.PyErr_SetString(m, dV, dT+95365)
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
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[67]))) = l0
	at = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[68]))) = at
	aG = 0
	if at != 0 {
		goto U
	}
	b = aG
	c = 1
a:
	iu = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[67])))
	if dM == 0 {
		goto V
	}
	iv = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[68])))
	if b^1|base.B2i32(iw == 0) != 0 {
		aF = dM
		goto W
	}
	a9 = m.G1
	Fn8617(m, a9+40728, c, a9+2566)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[67])))
	if dN == 0 {
		goto e
	}
	aF = dN
W:
	ix = m.G1
	*(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[67]))) = 0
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
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[67])))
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
	bg = m.Env.PyImport_AddModuleRef(m, bf+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[69]))) = bg
	if bg == 0 {
		b = aG
		c = 1
		goto a
	}
	bh = m.G1
	bi = m.Env.PyImport_AddModuleRef(m, bh+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[70]))) = bi
	if bi == 0 {
		b = aG
		c = 1
		goto a
	}
	bj = 0
	aH = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[67])))
	dX = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[69])))
	dY = m.Env.PyObject_SetAttrString(m, dW, aH+79331, dX)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aJ + 40733
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aJ + 50919
	bl = d + 64
	d0 = m.Env.PyOS_snprintf(m, bl, int32(200), aJ+70480, d+bk)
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
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[71]))) = bo
	if bo == 0 {
		b = bn
		c = 1
		goto a
	}
	bp = 0
	bq = m.G1
	br = m.Env.PyBytes_FromStringAndSize(m, bq+99017, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[72]))) = br
	if br == 0 {
		b = bp
		c = 1
		goto a
	}
	bs = 0
	bt = m.G1
	bu = m.Env.PyUnicode_FromStringAndSize(m, bt+99017, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[73]))) = bu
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
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3+443840+aM))))
	H = bw
	au = d4 | 65280
	s = aM + 1
ac:
	if au&1 == 0 {
		goto ad
	}
	d5 = m.G1
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5+443840+s))))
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
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(ea+443312+ay))))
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
	bz = d7 + 443840 + s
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
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(d8+443840+s+2))))
	aO = s + 3
	av = d9
	aP = X<<7&16256 + aN
	goto l
ag:
	ir = m.G1
	is = m.G6
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	m.Env.PyErr_SetString(m, it, ir+69012)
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
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(bH+443760+aB+68))))
	bI = ee & 511
	bJ = m.Env.PyBytes_FromStringAndSize(m, W+aU, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH+949940+aB+704))) = bJ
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
	*(*int32)(unsafe.Add(a, uint32(ed+949940+ay+200))) = aA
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
	eg = *(*int32)(unsafe.Add(a, uint32(ef+949940+aX)))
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
	*(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[74]))) = bQ
	if bQ == I {
		b = I
		c = aY
		goto a
	}
	ej = m.G1
	bR = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[75]))) = bR
	if bR == 0 {
		b = I
		c = aY
		goto a
	}
	aZ = 1
	ek = m.G1
	bS = m.Env.PyLong_FromLong(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[76]))) = bS
	if bS == 0 {
		b = I
		c = aZ
		goto a
	}
	el = m.G1
	bT = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[77]))) = bT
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
	en = m.G10
	*(*int32)(unsafe.Add(a, uint32(d))) = en
	bU = 1
	Y = m.Env.PyTuple_Pack(m, bU, d)
	a = m.M
	if Y == 0 {
		goto ar
	}
	bV = m.G1
	bW = Fn8601(m, 0, bV+822480, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[78]))) = bW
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
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[78])))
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
	Fn8613(m, K, io, ip, iq)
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
	b1 = Fn8601(m, bZ, b0+822568, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[79]))) = b1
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
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[80])))
	if ew == 0 {
		goto ay
	}
	a1 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[67])))
	ey = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[81])))
	ez = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[82])))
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
	eC = m.Env.PyDict_GetItemString(m, a2, eB+40733)
	a = m.M
	if eC != 0 {
		goto az
	}
	b2 = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[67])))
	eE = m.Env.PyDict_SetItemString(m, a2, b2+40733, eD)
	a = m.M
	if eE < 0 {
		goto c
	}
az:
	eF = Fn8602(m)
	a = m.M
	if eF < 0 {
		goto c
	}
	eG = Fn8603(m)
	a = m.M
	if eG < 0 {
		goto c
	}
	eH = Fn8604(m)
	a = m.M
	if eH < 0 {
		goto c
	}
	eI = Fn8605(m)
	a = m.M
	if eI < 0 {
		goto c
	}
	eJ = Fn8606(m)
	a = m.M
	if eJ < 0 {
		goto c
	}
	b3 = 1
	a3 = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[68])))
	eL = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[83])))
	eM = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[84])))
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
	es = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[78])))
	bZ = es
	goto n
aA:
	k = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = eX
	iE = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = iE
	eY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = eY
	J = Fn8607(m, d+64, 13)
	a = m.M
	if J == 0 {
		b = 1
		c = 129
		goto a
	}
	b4 = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[68])))
	e0 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[97])))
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
	e2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[85])))
	e3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[98])))
	e4 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[68])))
	e5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[99])))
	t = Fn8608(m, Z+822208, e2, e3, e4, e5)
	a = m.M
	if t == 0 {
		b = 1
		c = 133
		goto a
	}
	e6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t)
	a = m.M
	b7 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[68])))
	e8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[85])))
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
	fa = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[86])))
	fb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[98])))
	fc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[68])))
	fd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[100])))
	u = Fn8608(m, aa+822224, fa, fb, fc, fd)
	a = m.M
	if u == 0 {
		b = 1
		c = 138
		goto a
	}
	fe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	ca = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[68])))
	fg = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[86])))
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
	fi = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[88])))
	fj = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[98])))
	fk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[68])))
	fl = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[101])))
	v = Fn8608(m, ab+822240, fi, fj, fk, fl)
	a = m.M
	if v == 0 {
		b = 1
		c = 148
		goto a
	}
	fm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	cd = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[68])))
	fo = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[88])))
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
	fq = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[89])))
	fr = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[98])))
	fs = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[68])))
	ft = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[102])))
	w = Fn8608(m, ac+822256, fq, fr, fs, ft)
	a = m.M
	if w == 0 {
		b = 1
		c = 164
		goto a
	}
	fu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	cg = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[68])))
	fw = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[89])))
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
	fy = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[87])))
	fz = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[98])))
	fA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[68])))
	fB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[103])))
	x = Fn8608(m, ad+822272, fy, fz, fA, fB)
	a = m.M
	if x == 0 {
		b = 1
		c = 171
		goto a
	}
	fC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	cj = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[68])))
	fE = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[87])))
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
	fG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[91])))
	fH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[98])))
	fI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[68])))
	fJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[104])))
	y = Fn8608(m, ae+822288, fG, fH, fI, fJ)
	a = m.M
	if y == 0 {
		b = 1
		c = 182
		goto a
	}
	fK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, y)
	a = m.M
	cm = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[68])))
	fM = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[91])))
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
	fO = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[93])))
	fP = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[98])))
	fQ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[68])))
	fR = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[105])))
	z = Fn8608(m, af+822304, fO, fP, fQ, fR)
	a = m.M
	if z == 0 {
		b = 1
		c = 192
		goto a
	}
	fS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	cp = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[68])))
	fU = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[93])))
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
	fW = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[90])))
	fX = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[98])))
	fY = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[68])))
	fZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[106])))
	A = Fn8608(m, ag+822320, fW, fX, fY, fZ)
	a = m.M
	if A == 0 {
		b = 1
		c = 199
		goto a
	}
	f0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	cs = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[68])))
	f2 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[90])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[94])))
	f5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[98])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[68])))
	f7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[107])))
	B = Fn8608(m, ah+822336, f4, f5, f6, f7)
	a = m.M
	if B == 0 {
		b = 1
		c = 204
		goto a
	}
	f8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	cv = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[68])))
	ga = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[94])))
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
	gc = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[92])))
	gd = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[98])))
	ge = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[68])))
	gf = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[108])))
	C = Fn8608(m, ai+822352, gc, gd, ge, gf)
	a = m.M
	if C == 0 {
		b = 1
		c = 211
		goto a
	}
	gg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	cy = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[68])))
	gi = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[92])))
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
	gk = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[109])))
	gl = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[98])))
	gm = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[68])))
	gn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[110])))
	D = Fn8608(m, aj+822368, gk, gl, gm, gn)
	a = m.M
	if D == 0 {
		b = 1
		c = 221
		goto a
	}
	gp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	cB = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[68])))
	gr = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[109])))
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
	gt = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[111])))
	gu = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[98])))
	gv = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[68])))
	gw = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[112])))
	E = Fn8608(m, ak+822384, gt, gu, gv, gw)
	a = m.M
	if E == 0 {
		b = 1
		c = 274
		goto a
	}
	gx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	cE = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[68])))
	gz = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[111])))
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
	gB = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[113])))
	gC = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[98])))
	gD = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[68])))
	gE = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[114])))
	F = Fn8608(m, al+822400, gB, gC, gD, gE)
	a = m.M
	if F == 0 {
		b = 1
		c = 294
		goto a
	}
	gF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	cH = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[68])))
	gH = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[113])))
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
	gJ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[115])))
	gK = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[98])))
	gL = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[68])))
	gM = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[116])))
	G = Fn8608(m, am+822416, gJ, gK, gL, gM)
	a = m.M
	if G == 0 {
		b = 1
		c = 309
		goto a
	}
	gN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	cK = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[68])))
	gP = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[115])))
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
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[117])))
	gT = m.G5
	gU = m.Env.PyDict_SetItem(m, l, gS, gT)
	a = m.M
	if gU < 0 {
		e = a4
		f = l
		goto b
	}
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[118])))
	gX = m.G34
	gY = m.Env.PyDict_SetItem(m, l, gW, gX)
	a = m.M
	if gY < 0 {
		e = a4
		f = l
		goto b
	}
	an = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[96])))
	g0 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[98])))
	g1 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[68])))
	g2 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[119])))
	o = Fn8608(m, an+822432, gZ, g0, g1, g2)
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
	g4 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[68])))
	g5 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[96])))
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
	g7 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[120])))
	g8 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[98])))
	g9 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[68])))
	ha = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[121])))
	p = Fn8608(m, ap+822448, g7, g8, g9, ha)
	a = m.M
	if p == 0 {
		b = 1
		c = 477
		goto a
	}
	hb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	hc = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = a5
	cQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cQ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cQ + 1
aB:
	cR = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[68])))
	he = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[120])))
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
	hg = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[95])))
	hh = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[98])))
	hi = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[68])))
	hj = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[123])))
	q = Fn8608(m, aq+822464, hg, hh, hi, hj)
	a = m.M
	if q == 0 {
		b = 1
		c = 537
		goto a
	}
	hk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q)
	a = m.M
	hl = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = a6
	cU = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cU + 1
aC:
	cV = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[68])))
	hn = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[95])))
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
	Fn8609(m, K, d+60, d+56, d+52)
	a = m.M
	cY = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[125])))
	L = Fn8610(m, hq, d+64, 1)
	a = m.M
	if L == 0 {
		goto G
	}
	hr = Fn8611(m, L)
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
	Fn8599(m, hs)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(d)+56))
	Fn8599(m, ht)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(d)+52))
	Fn8599(m, hu)
	a = m.M
aD:
	j = 1
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[91])))
	N = Fn8614(m, hC)
	a = m.M
	if N != 0 {
		goto aE
	}
	b = j
	c = 602
	goto a
G:
	Fn8599(m, L)
	a = m.M
	hv = m.G3
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = Fn8612(m, K, hw)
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
	Fn8613(m, K, hy, hz, hA)
	a = m.M
	goto aD
aE:
	c4 = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[68])))
	hE = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[126])))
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
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[93])))
	O = Fn8614(m, hH)
	a = m.M
	if O == 0 {
		b = j
		c = 603
		goto a
	}
	c7 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[68])))
	hJ = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[127])))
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
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[90])))
	P = Fn8614(m, hM)
	a = m.M
	if P == 0 {
		b = j
		c = 604
		goto a
	}
	da = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[68])))
	hO = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[128])))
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
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[94])))
	Q = Fn8614(m, hR)
	a = m.M
	if Q == 0 {
		b = j
		c = 605
		goto a
	}
	dd = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[68])))
	hT = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[129])))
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
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[92])))
	R = Fn8614(m, hW)
	a = m.M
	if R == 0 {
		b = j
		c = 606
		goto a
	}
	dg = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[68])))
	hY = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[130])))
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
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[81])))
	S = Fn8614(m, h1)
	a = m.M
	if S == 0 {
		b = j
		c = 608
		goto a
	}
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[82])))
	dj = Fn8615(m, S, h3)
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
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[131])))
	dm = 0
	T = Fn8610(m, h5, dm, dm)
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
	ii = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[132])))
	ij = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[133])))
	ik = m.Env.PyDict_SetItem(m, r, ii, ij)
	a = m.M
	if ik < 0 {
		h = dz
		i = r
		goto d
	}
	dB = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[68])))
	im = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[134])))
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
	h6 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[68])))
	h7 = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[131])))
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
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[131])))
	n = Fn8614(m, ia)
	a = m.M
	if n == 0 {
		b = j
		c = U
		goto a
	}
	ib = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[135])))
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
	ar = Fn8616(m, V, d+68, -2147483648)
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
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ar
	aE = Fn8616(m, ih, d+68, -2147483647)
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
	m.Env.PyErr_SetString(m, iB, iz+40728)
	a = m.M
	goto e
X:
	dQ = 0
	goto Y
}
func Fn8960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	iS = *(*int64)(unsafe.Add(a, uint32(fz)+uint32(_consts[137])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aV + 52523
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aV + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV + 99017
	fH = m.G26
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, aV+98397, b+112)
	a = m.M
f:
	fv = m.G1
	Fn8915(m, fv+52518, 91, fv+3477)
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
	Fn8915(m, fo+52518, j, fo+3477)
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
	k = Fn8961(m, c, am, am)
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
	fF = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[139])))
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
	fB = Fn8955(m, l3, l1+l2<<2, b+176, b+172, l2, a9, fA+52523)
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
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aS + 52523
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aS + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS + 99017
	fC = m.G26
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, aS+98397, b+144)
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
	cb = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[140])))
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
	fN = m.G15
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
	H = Fn8961(m, c, 1, cl)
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
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[141])))
	ad = Fn8913(m, iN)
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
	bS = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[142])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[143])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[144])))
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
	ci = Fn8962(m, fX)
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
	gP = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[145])))
	bt = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[146])))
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
	cm = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[147])))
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
	f1 = m.G26
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	ct = 96
	f3 = m.Env.PyErr_Format(m, f2, f0+62991, b+ct)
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
	gv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[145])))
	bk = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[148])))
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
	gk = m.G26
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, gj+62991, b+80)
	a = m.M
	g = 0
	h = c
	i = b
	j = 98
	goto a
bF:
	be = 96
	f4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[149])))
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
	f6 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[151])))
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
	f8 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f8
	cC = b + 180
	f9 = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[153])))
	ga = m.G11
	bg = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	if f9 != bg {
		goto bM
	}
	cD = 24
bN:
	gd = m.G11
	cE = *(*int32)(unsafe.Add(a, uint32(gd+cD)))
	if cE == 0 {
		goto al
	}
	ge = m.G11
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
	gg = m.G11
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
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[154])))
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
	gq = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[151])))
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
	gt = m.G11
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
	gx = m.G8
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = m.Env.PyErr_GivenExceptionMatches(m, cW, gy)
	a = m.M
	if gz == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	cX = Fn8921(m, bk)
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
	gA = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[145])))
	bm = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[148])))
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
	Y = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[155])))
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
	gC = m.G8
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, c3, gD)
	a = m.M
	if gE == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	c4 = Fn8921(m, bm)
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
		gH = Fn8963(m, u, d)
		a = m.M
		X = gH
		goto ar
	}
b2:
	gI = Fn8964(m, u, d)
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
	di = Fn8962(m, gO)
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
	gR = m.G8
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
	dm = Fn8921(m, bt)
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
	gW = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[145])))
	bv = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[146])))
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
	gY = m.G8
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_GivenExceptionMatches(m, ds, gZ)
	a = m.M
	if g0 == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	dt = Fn8921(m, bv)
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
		g3 = Fn8963(m, v, c)
		a = m.M
		Z = g3
		goto ax
	}
b9:
	g4 = Fn8964(m, v, c)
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
	g7 = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[145])))
	bz = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[146])))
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
	iq = m.G26
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.Env.PyErr_Format(m, ir, ip+62991, b+16)
	a = m.M
	B = l
	C = 0
	D = 113
	goto d
az:
	ij = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ij
	ik = m.G1
	il = m.G26
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, ik+62991, b)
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
	ig = m.G26
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, ie+62991, b+32)
	a = m.M
	O = c
	P = b
	Q = 0
	R = 113
	S = e
	goto i
ay:
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[156])))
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
	hc = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[145])))
	bA = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[146])))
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
	hp = m.G12
	if eg != hp {
		goto cf
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hq = m.G12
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
	g9 = m.G8
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_GivenExceptionMatches(m, dI, ha)
	a = m.M
	if hb == 0 {
		goto ag
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ch:
	dJ = Fn8921(m, bz)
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
	he = m.G8
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, dT, hf)
	a = m.M
	if hg == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	dU = Fn8921(m, bA)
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
		hl = Fn8963(m, l, E)
		a = m.M
		e = hl
		goto aJ
	}
cj:
	hm = Fn8964(m, l, E)
	a = m.M
	e = hm
	goto aJ
cf:
	hL = m.G11
	if eg != hL {
		goto ck
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hM = m.G11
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
	hs = m.G11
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
	hx = m.G12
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
	hz = m.G43
	eo = m.T0[en].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	if hz != eo {
		w = eo
		goto e
	}
	hA = m.G43
	ep = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < ep {
		goto v
	}
	hB = m.G43
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = eq
	if eq != 0 {
		goto v
	}
	hC = m.G43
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
	hI = m.G26
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	hK = m.Env.PyErr_Format(m, hJ, hH+98797, b+48)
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
	hX = m.G43
	eG = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, e, f)
	a = m.M
	if hX != eG {
		w = eG
		goto e
	}
	hY = m.G43
	eH = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < eH {
		goto w
	}
	hZ = m.G43
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = eI
	if eI != 0 {
		goto w
	}
	h0 = m.G43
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
	h6 = m.G26
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_Format(m, h7, h5+98797, b+64)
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
	hT = m.G12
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
	hR = m.G11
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
	eX = Fn8962(m, iy)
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
	e7 = Fn8962(m, iG)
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
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[142])))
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
	bT = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[157])))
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
	fg = Fn8965(m, d)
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
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[157])))
	T = d
	U = c
	V = iQ
	W = b
	goto g
}
func Fn9296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, a7, b, T, D, E, U, F, V, G, W, H, a8, a9, X, ba int32
	var Y, bb, Z, s, bc, I, bd, t, aa, J, K, ab, L, ac, be, ad int32
	var bf, ae, n, bg, af, ag, bh, bi, bj, f, bk, ah, bl, k, bm, ai int32
	var bn, bo, l, aj, ak, bp, o, bq, br, g, bs, bt, N, O, al, am int32
	var an, ao, P, ap, aq, p, ar, q, as, at, Q, au, av, bu, aw, bv int32
	var ax, bw, bx, e, ay, az, by, bz, c, aA, R, aB, aC, aD, bA, bB int32
	var bC, bD, aE, aF, j, aG, aH, d, bE, bF, bG, bH, bI, aI, aJ, bJ int32
	var bK, aK, aL, aM, aN, bL, aO, aP, aQ, S, u, aR, h, aS, i, v int32
	var aT, aU, w, aV, aW, x, aX, aY, aZ, y, bM, bN, bO, z, a0, a1 int32
	var A, a2, a3, B, a4, a5, a6, r int32
	var bP, bQ int64
	_, _, _ = bg, bj, bO
	C = 0
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	if l3 == C {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto f
	}
	if D == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 39793
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 26280
	bg = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	af = n + 7019
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 2 {
		goto E
	}
	ag = 3
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	bh = m.G26
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, n+98397, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a6 = m.G1
	Fn9099(m, a6+39768, 780, a6+1117)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 39793
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 26280
	bM = m.G26
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, y+98397, b+32)
	a = m.M
	goto f
b:
	bk = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[160])))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ai == 0 {
		goto G
	}
	bn = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, k, ah)
	a = m.M
	l = bn
H:
	if l != 0 {
		goto I
	}
	h = 792
a:
	aS = m.G1
	Fn9099(m, aS+39768, h, aS+1117)
	a = m.M
J:
	i = 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		r = i
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		r = i
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		r = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = i
	goto d
m:
	switch l2 + -2 {
	case 0:
		J = C
		goto r
	case 1:
		goto K
	default:
		goto B
	}
n:
	H = 0
	a8 = m.G1
	a9 = Fn9199(m, l3, l1+l2<<2, b+64, H, b+80, l2, D, a8+39793, H)
	a = m.M
	if a9 < H {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X != 0 {
		s = X
		goto L
	}
	ba = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Y {
		goto M
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = Y + 1
M:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	s = Z
L:
	if 1 < uint32(l2) {
		f = s
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bc == 0 {
		aZ = l2
		goto q
	}
	I = l2 + 1
	if I == 2 {
		f = s
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+80+I<<2)))
	if bd == 0 {
		aZ = I
		goto q
	}
	f = s
	goto b
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto n
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto o
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto p
r:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	if J != 0 {
		f = J
		goto b
	}
	be = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ad {
		goto S
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = ad + 1
S:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	f = ae
	goto b
K:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	J = t
	goto r
C:
	af = n + 7679
	goto D
E:
	ag = 2
	goto F
G:
	bo = m.Env.PyObject_GetAttr(m, k, ah)
	a = m.M
	l = bo
	goto H
I:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	bp = m.G5
	if l != bp {
		goto U
	}
	o = 793
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[162])))
	g = Fn9080(m, br)
	a = m.M
	if g == 0 {
		h = o
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bt = m.G32
	if bs == bt {
		goto V
	}
	P = 0
	ap = b + 68
	aq = -2147483648
	p = g
W:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	q = Fn9083(m, p, ap, aq, ar)
	a = m.M
	Fn9066(m, P)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if q == 0 {
		h = o
		goto a
	}
	Q = 0
	Fn9136(m, q, Q, Q, Q)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		h = o
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		h = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = o
	goto a
U:
	bu = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[160])))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ax == 0 {
		goto X
	}
	bw = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, k, aw)
	a = m.M
	e = bw
Y:
	ay = 794
	if e == 0 {
		h = ay
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = az + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = m.Env.PyObject_VectorcallMethod(m, bz, b+64, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto k
	}
	R = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		aC = R
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB
aa:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if c == 0 {
		h = ay
		goto a
	}
	bA = m.G33
	if c == bA {
		goto u
	}
	bB = m.G34
	if c == bB {
		goto u
	}
	bC = m.G5
	if c != bC {
		goto ab
	}
u:
	bD = m.G33
	aF = base.B2i32(c == bD)
ac:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF != 0 {
		goto ad
	}
	if 1073741823 < j {
		goto v
	}
	aG = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		d = f
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
	d = f
w:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+87)))
	if bF&16 != 0 {
		goto x
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[163])))
	bI = m.Env.PyObject_HasAttrWithError(m, d, bH)
	a = m.M
	switch bI + 1 {
	case 0:
		aL = 795
		goto ae
	case 1:
		goto x
	default:
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[164])))
	aK = m.Env.PyUnicode_Join(m, bK, d)
	a = m.M
	if aK != 0 {
		aN = aK
		goto af
	}
	aL = 798
ae:
	aM = m.G1
	Fn9099(m, aM+39768, aL, aM+1117)
	a = m.M
	aN = 0
af:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	S = bL
	u = aN
ag:
	if 1073741823 < S {
		i = u
		goto e
	}
	aR = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		i = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = u
	goto e
V:
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
ah:
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
ai:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	P = O
	ap = b + 64
	aq = 1
	p = N
	goto W
X:
	bx = m.Env.PyObject_GetAttr(m, k, aw)
	a = m.M
	e = bx
	goto Y
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aQ = m.G1
	Fn9099(m, aQ+39768, 794, aQ+1117)
	a = m.M
	goto J
ab:
	aE = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aE < 0 {
		goto aj
	}
	aF = aE
	goto ac
ad:
	if 1073741823 < j {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	d = c
	goto w
x:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(aI <= 1073741823) {
		i = d
		goto e
	}
	aJ = aI + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	S = aJ
	u = d
	goto ag
}
func Fn9328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h4 = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[166])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 6837
	fO = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aC
	}
	co = R + 7019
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
	cq = R + 26280
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cq
	fP = m.G26
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_Format(m, fQ, R+98397, b)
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
	Fn9099(m, cv+6810, 1144, cv+1117)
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
	Fn9099(m, fj+6810, E, fj+1117)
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
	cm = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[167])))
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
	fy = Fn9199(m, l3, l1+l2<<2, b+80, a9, b+96, l2, a5, fx+6837, a9)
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
	fB = m.G34
	ca = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < ca {
		goto aQ
	}
	fC = m.G34
	*(*int32)(unsafe.Add(a, uint32(fC))) = ca + 1
aQ:
	cb = m.G34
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar + 6837
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar + 99017
	fE = m.G26
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_Format(m, fF, ar+98397, b+48)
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
	fJ = m.G34
	ck = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < ck {
		goto aX
	}
	fK = m.G34
	*(*int32)(unsafe.Add(a, uint32(fK))) = ck + 1
aX:
	cl = m.G34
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
	co = R + 7679
	goto aD
aE:
	cp = 1
	goto aF
aG:
	cq = R + 99017
	goto aH
aI:
	cx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cx {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cx + 1
a0:
	cy = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[169])))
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
	cH = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[167])))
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
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[170])))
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
	cN = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[167])))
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
	f8 = m.G26
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = m.Env.PyErr_Format(m, f9, f7+43224, b+32)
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
	gN = m.G22
	if dn == gN {
		goto bd
	}
	gO = m.G16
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
	gR = m.G34
	gS = m.G33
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
	gX = m.G22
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
	hf = m.G33
	if d == hf {
		goto W
	}
	hg = m.G34
	if d == hg {
		goto W
	}
	hh = m.G5
	if d != hh {
		goto bj
	}
W:
	hi = m.G33
	dZ = base.B2i32(d == hi)
bk:
	if dZ != 0 {
		goto bl
	}
	hj = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[171])))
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
	Fn9066(m, gH)
	a = m.M
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	gI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9066(m, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9066(m, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	gK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn9066(m, gK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ad
	gL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn9066(m, gL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	gM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn9066(m, gM)
	a = m.M
	Fn9098(m, ab, J, K, L)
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
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[172])))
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
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[173])))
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
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[174])))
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
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[175])))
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
	Fn9066(m, gq)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	gr = m.G26
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = Fn9097(m, ab, gs)
	a = m.M
	if gt != 0 {
		goto bz
	}
	bx = 1169
Z:
	Fn9098(m, ab, J, K, L)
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
	Fn9099(m, df+6810, 1169, df+1117)
	a = m.M
	Fn9200(m, ab, b+132, b+140, b+136)
	a = m.M
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9094(m, aB, b+128, b+124, b+120)
	a = m.M
	dg = m.Env.PyObject_GetIter(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if dg != 0 {
		goto bp
	}
	gu = m.G26
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = Fn9097(m, aB, gv)
	a = m.M
	if gw != 0 {
		goto bC
	}
	T = 1172
e:
	gE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9098(m, aB, gE, gF, gG)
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
	Fn9099(m, bt+6810, 1172, bt+1117)
	a = m.M
	Fn9200(m, aB, b+116, b+112, b+108)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[176])))
	gx = m.G5
	bv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bu == gx {
		goto bE
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(dh)+84))
	gz = m.G15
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
	gC = m.G26
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	ac = Fn9083(m, gD, b+84, -2147483647, di)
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
	Fn9136(m, ac, bw, bw, bw)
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
	gZ = m.G37
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = Fn9127(m, dC, g0)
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
	dH = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[177])))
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
	dK = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[178])))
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
	hc = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[173])))
	dS = 0
	af = m.Env.PyObject_VectorcallMethod(m, hd, c+80, int32(-2147483646), dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = af
	he = *(*int32)(unsafe.Add(a, uint32(c)+140))
	Fn9066(m, he)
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
	g7 = m.G11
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
	g9 = m.G12
	if dL == g9 {
		h6 = *(*float64)(unsafe.Add(a, uint32(u)+8))
		ae = base.F64_eq(h6, float64(11))
		goto l
	}
	ha = m.Env.PyObject_RichCompare(m, u, dK, int32(2))
	a = m.M
	dM = Fn9218(m, ha)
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
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[180])))
	d2 = Fn9228(m, aH, ho)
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
	hp = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[182])))
	ag = Fn9083(m, hq, gV, -2147483647, bG)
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
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[173])))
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
	eb = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[177])))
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
	ed = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[178])))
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
	hw = m.G11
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
	hz = m.G12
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
	ef = Fn9218(m, hA)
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
	en = int32(*(*int8)(unsafe.Add(a, uint32(hC+516160+(el^em-em))+16)))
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
	A = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[183])))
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
	hJ = m.G35
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	m.Env.PyErr_SetString(m, hK, hI+13327)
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
	hO = m.G15
	if hN != hO {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bS&3 != 0 {
		goto b
	}
	hP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hQ = m.G15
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
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[170])))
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
func Fn10157(m *base.Module, l0 int32) int32 {
	a := m.M
	var f6, d, f7, cc, f8, f9, ga, cd, ce, bb, bI, cf, cg, ch, ci, cj int32
	var ck, bJ, gb, gc, gd, ge, bK, cl, bL, cm, gf, cn, bM, gg, co, gh int32
	var cp, cq, cr, cs, ct, cu, cv, bN, t, aD, cw, cx, bO, gi, gj, al int32
	var bc, V, gk, gl, cy, cz, gm, cA, cB, bP, aE, gn, gp, bQ, bd, bR int32
	var bS, be, bf, bT, bU, bg, bV, gq, gr, cC, cD, bh, gs, bi, cE, cF int32
	var gt, cG, cH, bW, bj, cI, gu, cJ, cK, bX, bY, cL, cM, cN, cO, cP int32
	var bZ, gv, gw, gx, cQ, gy, cR, aF, cS, cT, cU, cV, gz, gA, cW, gB int32
	var gC, gD, gE, gF, b0, gG, gH, gI, gJ, b1, gK, gL, cX, gM, gN, gO int32
	var gP, gQ, gR, gS, gT, gU, aG, am, cY, cZ, gV, gW, gX, c0, c1, b2 int32
	var aH, gY, gZ, an, c2, g0, g1, g2, c3, c4, aI, g3, g4, ao, c5, g5 int32
	var g6, g7, c6, c7, ap, g8, g9, aq, c8, ha, hb, hc, c9, da, b3, hd int32
	var bk, he, hf, W, db, hg, dc, ar, dd, hh, hi, hj, de, df, dg, dh int32
	var hk, hl, J, hm, di, hn, dj, ho, hp, C, dk, dl, hq, dm, hr, dn int32
	var hs, ht, X, do, dp, dq, dr, i, ds, dt, du, dv, s, dw, dx, v int32
	var dy, dz, dA, dB, bl, dC, dD, dE, hu, u, dF, dG, hv, hw, dH, dI int32
	var b4, aJ, hx, hy, hz, hA, K, hB, hC, hD, hE, dJ, hF, hG, dK, dL int32
	var dM, dN, hH, hI, Y, hJ, dO, dP, hK, hL, hM, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, hN, hO, L, hP, dY, hQ, dZ, hR, hS, D, d0, d1, hT int32
	var d2, hU, d3, hV, hW, Z, d4, d5, j, d6, d7, d8, bm, c, d9, ea int32
	var eb, ec, e, b5, b6, ed, hX, hY, b, ee, ef, hZ, h0, eg, eh, ei int32
	var f, ej, ek, el, em, en, eo, ep, h1, h2, as, aa, h3, h4, h5, h6 int32
	var aK, h7, h8, at, eq, er, es, et, eu, ev, ab, ew, ex, h9, ia, ib int32
	var ey, ic, id, ez, eA, eB, eC, bn, E, eD, eE, ie, ig, ih, eF, aL int32
	var ii, ij, ik, il, F, im, in, aM, eG, io, ip, iq, eH, eI, eJ, bo int32
	var aN, ir, is, it, iu, N, iv, iw, ix, iy, eK, iz, iA, eL, eM, eN int32
	var eO, eP, bp, aO, iB, iC, iD, iE, G, iF, iG, iH, iI, iJ, eQ, iK int32
	var iL, eR, eS, eT, eU, eV, bq, aP, iM, iN, iO, iP, H, iQ, iR, iS int32
	var iT, iU, eW, iV, iW, eX, eY, eZ, e0, e1, br, aQ, iX, iY, iZ, i0 int32
	var O, i1, i2, i3, i4, e2, i5, i6, e3, e4, e5, e6, e7, bs, aR, i7 int32
	var i8, i9, ja, I, jb, jc, jd, je, jf, e8, jg, jh, e9, fa, fb, fc int32
	var b7, bt, aS, ji, jj, jk, jl, au, jm, fd, jn, jo, ac, fe, ff, jp int32
	var jq, jr, fg, js, jt, fh, fi, fj, fk, ju, jv, P, jw, fl, fm, fn int32
	var fo, jx, jy, jz, fp, fq, fr, fs, ft, fu, fv, fw, av, fx, fy, jA int32
	var jB, jC, fz, fA, fB, fC, bu, fD, fE, fF, w, x, y, z, A, B int32
	var ad, ae, af, fG, Q, R, S, T, U, fH, k, l, n, o, p, q int32
	var r, aw, ag, ax, ay, az, aA, aB, aC, fI, fJ, aT, aU, aV, aW, aX int32
	var aY, aZ, fK, fL, a0, a1, a2, a3, a4, a5, bv, bw, bx, by, bz, bA int32
	var fM, fN, a6, a7, a8, a9, ba, bB, bC, bD, bE, bF, fO, fP, ah, ai int32
	var aj, ak, fQ, fR, fS, fT, bG, fU, fV, fW, jD, jE, jF, b8, b9, fX int32
	var fY, fZ, f0, g, h, jG, f1, jH, jI, ca, f2, bH, jJ, f3, f4, jK int32
	var jL, jM, jN, jO, jP, f5, cb int32
	var jQ, jR, jS int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = gf, hB, hJ, im, in, iv, iF, iG, iQ, iR, i1, jb, jc, jm, jw
	f6 = m.G0
	d = f6 - 256
	m.G0 = d
	f7 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[184])))
	if cc == 0 {
		goto al
	}
	if cc != l0 {
		goto am
	}
	cb = 0
p:
	m.G0 = d + 256
	return cb
al:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cd {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cd + 1
an:
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[184]))) = l0
	bb = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[185]))) = bb
	bI = 0
	if bb != 0 {
		goto ao
	}
	g = bI
	h = 1
a:
	jG = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[184])))
	if f1 == 0 {
		goto ap
	}
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[185])))
	if g^1|base.B2i32(jI == 0) != 0 {
		bH = f1
		goto aq
	}
	ca = m.G1
	Fn10176(m, ca+17017, h, ca+1462)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[184])))
	if f2 == 0 {
		goto e
	}
	bH = f2
aq:
	jJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[184]))) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < f3 {
		goto e
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = f4
	if f4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
e:
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[184])))
	if jP != 0 {
		goto ar
	}
	f5 = -1
as:
	cb = f5
	goto p
am:
	f8 = m.G1
	f9 = m.G6
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	m.Env.PyErr_SetString(m, ga, f8+92569)
	a = m.M
	cb = -1
	goto p
ao:
	cf = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cf {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cf + 1
at:
	cg = m.G1
	ch = m.Env.PyImport_AddModuleRef(m, cg+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[186]))) = ch
	if ch == 0 {
		g = bI
		h = 1
		goto a
	}
	ci = m.G1
	cj = m.Env.PyImport_AddModuleRef(m, ci+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[187]))) = cj
	if cj == 0 {
		g = bI
		h = 1
		goto a
	}
	ck = 0
	bJ = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[184])))
	gc = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[186])))
	gd = m.Env.PyObject_SetAttrString(m, gb, bJ+79331, gc)
	a = m.M
	if !(ck <= gd) {
		g = ck
		h = 1
		goto a
	}
	ge = m.G7
	bK = *(*int32)(unsafe.Add(a, uint32(ge)))
	if bK&-65536 == 51314688 {
		goto au
	}
	cl = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(bK) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(bK)>>(uint(cl)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	bL = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bL + 17022
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bL + 50919
	cm = d + 48
	gf = m.Env.PyOS_snprintf(m, cm, int32(200), bL+70480, d+cl)
	a = m.M
	cn = 1
	bM = 0
	gg = m.Env.PyErr_WarnEx(m, bM, cm, cn)
	a = m.M
	if gg < bM {
		g = bM
		h = cn
		goto a
	}
au:
	co = 0
	gh = m.G1
	cp = m.Env.PyTuple_New(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[188]))) = cp
	if cp == 0 {
		g = co
		h = 1
		goto a
	}
	cq = 0
	cr = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, cr+99017, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[189]))) = cs
	if cs == 0 {
		g = cq
		h = 1
		goto a
	}
	ct = 0
	cu = m.G1
	cv = m.Env.PyUnicode_FromStringAndSize(m, cu+99017, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[190]))) = cv
	if cv == 0 {
		g = ct
		h = 1
		goto a
	}
	bN = 0
	t = m.Env.PyBytes_FromStringAndSize(m, bN, int32(2555))
	a = m.M
	if t == bN {
		g = bN
		h = 1
		goto a
	}
	aD = t + 16
	cw = 0
	cx = cw
	bO = cw
av:
	gi = m.G1
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(gi+560464+bO))))
	al = cx
	bc = gj | 65280
	V = bO + 1
aw:
	if bc&1 == 0 {
		goto ax
	}
	gk = m.G1
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk+560464+V))))
	*(*uint8)(unsafe.Add(a, uint32(aD+al))) = uint8(gl)
	cy = 1
	be = al + cy
	bf = V + cy
ay:
	if 2555 <= uint32(be) {
		goto az
	}
	if bc&512 == 0 {
		cx = be
		bO = bf
		goto av
	}
	al = be
	bc = int32(uint32(bc) >> 1)
	V = bf
	goto aw
az:
	if bf != 1653 {
		goto aA
	}
	bT = 0
	bU = bT
	bg = bT
	bV = bT
aB:
	gq = m.G1
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(gq+559936+bg))))
	cC = gr & 1023
	cD = 0
	bh = m.Env.PyUnicode_DecodeUTF8(m, aD+bU, cC, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bh
	if bh == cD {
		bi = bh
		goto q
	}
	if uint32(bV) < 23 {
		bi = bh
		goto q
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	gs = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bi = gs
q:
	if bi != 0 {
		goto aC
	}
	cE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cE {
		goto i
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cF
	if cF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	g = 0
	h = 1
	goto a
ax:
	cz = V + 2
	gm = m.G1
	cA = gm + 560464 + V
	cB = int32(*(*int8)(unsafe.Add(a, uint32(cA))))
	bP = cB & 255
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(cA+1))))
	if cB <= -1 {
		goto aD
	}
	bQ = cz
	bd = aE
	bR = bP
r:
	bS = bd + 3
	if bS == 0 {
		goto aE
	}
	base.MemoryCopy(m, aD+al, aD+(al-(bR+bd))+-3, bS)
aE:
	be = bS + al
	bf = bQ
	goto ay
aD:
	if !(base.I32_extend8_s(aE) < 0) {
		bQ = cz
		bd = aE & 31
		bR = aE<<2&384 + bP
		goto r
	}
	gn = m.G1
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(gn+560464+V+2))))
	bQ = V + 3
	bd = gp
	bR = aE<<7&16256 + bP
	goto r
s:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	g = fZ
	h = f0
	goto a
aA:
	jD = m.G1
	jE = m.G6
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	m.Env.PyErr_SetString(m, jF, jD+69012)
	a = m.M
	b8 = 1
	b9 = 0
	fX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fX {
		g = b9
		h = b8
		goto a
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fY
	if fY != 0 {
		g = b9
		h = b8
		goto a
	}
	fZ = b9
	f0 = b8
	goto s
aF:
	bW = cG
	bj = -44
aG:
	cI = m.G1
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(cI+560416+bj+44))))
	cJ = gu & 127
	cK = m.Env.PyBytes_FromStringAndSize(m, aD+bW, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cI+981732+bj+672))) = cK
	if cK != 0 {
		goto aH
	}
	bX = 1
	bY = 0
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cL {
		g = bY
		h = bX
		goto a
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cM
	if cM == 0 {
		fZ = bY
		f0 = bX
		goto s
	}
	g = bY
	h = bX
	goto a
aC:
	gt = m.G1
	*(*int32)(unsafe.Add(a, uint32(gt+981732+bg+148))) = bi
	cG = bU + cC
	cH = bV + 1
	if cH != 120 {
		bU = cG
		bg = bg + 4
		bV = cH
		goto aB
	}
	goto aF
aI:
	cO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cO {
		goto t
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cP
	if cP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	bZ = 148
aJ:
	gv = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(gv+981732+bZ)))
	gx = m.Env.PyObject_Hash(m, gw)
	a = m.M
	if gx == -1 {
		goto i
	}
	cQ = bZ + 4
	if cQ != 672 {
		bZ = cQ
		goto aJ
	}
	gy = m.G10
	*(*int32)(unsafe.Add(a, uint32(d))) = gy
	cR = 1
	aF = m.Env.PyTuple_Pack(m, cR, d)
	a = m.M
	if aF == 0 {
		goto aK
	}
	cS = m.G1
	cT = Fn10158(m, 0, cS+845520, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[191]))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cU {
		cW = cT
		goto aL
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cV
	if cV != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aM:
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[191])))
	cW = gA
aL:
	if cW != 0 {
		goto u
	}
aK:
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB == 0 {
		goto u
	}
	g = cR
	h = 1
	goto a
aH:
	cN = bj + 4
	if cN != 0 {
		bW = bW + cJ
		bj = cN
		goto aG
	}
	goto aI
u:
	gC = m.Env.PyErr_Occurred(m)
	a = m.M
	if gC != 0 {
		goto c
	}
	gD = m.Env.PyErr_Occurred(m)
	a = m.M
	if gD != 0 {
		goto c
	}
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[192])))
	if gF == 0 {
		goto aN
	}
	b0 = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[184])))
	gH = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[193])))
	gI = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[194])))
	gJ = m.Env.PyObject_SetAttr(m, gG, gH, gI)
	a = m.M
	if gJ < 0 {
		goto c
	}
aN:
	b1 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if b1 == 0 {
		goto c
	}
	gK = m.G1
	gL = m.Env.PyDict_GetItemString(m, b1, gK+17022)
	a = m.M
	if gL != 0 {
		goto aO
	}
	cX = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[184])))
	gN = m.Env.PyDict_SetItemString(m, b1, cX+17022, gM)
	a = m.M
	if gN < 0 {
		goto c
	}
aO:
	gO = Fn10159(m)
	a = m.M
	if gO < 0 {
		goto c
	}
	gP = Fn10160(m)
	a = m.M
	if gP < 0 {
		goto c
	}
	gQ = Fn10161(m)
	a = m.M
	if gQ < 0 {
		goto c
	}
	gR = Fn10162(m)
	a = m.M
	if gR < 0 {
		goto c
	}
	gS = Fn10163(m)
	a = m.M
	if gS < 0 {
		goto c
	}
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[195])))
	aG = 0
	am = Fn10164(m, gU, aG, aG, aG, aG)
	a = m.M
	if am == aG {
		goto c
	}
	cY = 0
	cZ = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[185])))
	gW = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[196])))
	gX = m.Env.PyDict_SetItem(m, gV, gW, am)
	a = m.M
	if cY <= gX {
		goto aP
	}
	ad = am
	ae = 1
	af = cY
g:
	fG = 0
	Q = fG
	R = ad
	S = ae
	T = af
	U = fG
f:
	fH = 0
	k = Q
	l = R
	n = S
	o = T
	p = U
	q = fH
	r = fH
b:
	aw = k
	ag = l
	ax = n
	ay = o
	az = 0
	aA = p
	aB = q
	aC = r
h:
	fI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fI {
		goto v
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fJ
	if fJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
v:
	if ay == 0 {
		a0 = aw
		a1 = ax
		a2 = az
		a3 = aA
		a4 = aB
		a5 = aC
		goto j
	}
	aT = aw
	aU = ax
	aV = ay
	aW = az
	aX = aA
	aY = aB
	aZ = aC
w:
	fK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fK {
		a0 = aT
		a1 = aU
		a2 = aW
		a3 = aX
		a4 = aY
		a5 = aZ
		goto j
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fL
	if fL != 0 {
		a0 = aT
		a1 = aU
		a2 = aW
		a3 = aX
		a4 = aY
		a5 = aZ
		goto j
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	a0 = aT
	a1 = aU
	a2 = aW
	a3 = aX
	a4 = aY
	a5 = aZ
j:
	if a3 == 0 {
		a6 = a0
		a7 = a1
		a8 = a2
		a9 = a4
		ba = a5
		goto k
	}
	bv = a0
	bw = a1
	bx = a2
	by = a3
	bz = a4
	bA = a5
aQ:
	fM = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fM {
		a6 = bv
		a7 = bw
		a8 = bx
		a9 = bz
		ba = bA
		goto k
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fN
	if fN != 0 {
		a6 = bv
		a7 = bw
		a8 = bx
		a9 = bz
		ba = bA
		goto k
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	a6 = bv
	a7 = bw
	a8 = bx
	a9 = bz
	ba = bA
k:
	if a6 == 0 {
		ah = a7
		ai = a8
		aj = a9
		ak = ba
		goto l
	}
	bB = a6
	bC = a7
	bD = a8
	bE = a9
	bF = ba
aR:
	fO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fO {
		ah = bC
		ai = bD
		aj = bE
		ak = bF
		goto l
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fP
	if fP != 0 {
		ah = bC
		ai = bD
		aj = bE
		ak = bF
		goto l
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	ah = bC
	ai = bD
	aj = bE
	ak = bF
l:
	if aj == 0 {
		goto m
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fQ {
		goto m
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fR
	if fR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
m:
	if ak == 0 {
		goto n
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fS {
		goto n
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fT
	if fT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	bG = 1
	if ai == 0 {
		g = bG
		h = ah
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fU {
		g = bG
		h = ah
		goto a
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fV
	if fV != 0 {
		g = bG
		h = ah
		goto a
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	g = bG
	h = ah
	goto a
c:
	fW = 1
	g = fW
	h = fW
	goto a
aP:
	c0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c0 {
		goto x
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c1
	if c1 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
x:
	b2 = 1
	aH = 0
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[197])))
	an = Fn10164(m, gZ, aH, aH, aH, aH)
	a = m.M
	if an == 0 {
		g = b2
		h = 2
		goto a
	}
	c2 = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[185])))
	g1 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[196])))
	g2 = m.Env.PyDict_SetItem(m, g0, g1, an)
	a = m.M
	if !(0 <= g2) {
		ad = an
		ae = 2
		af = aH
		goto g
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c3 {
		goto y
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c4
	if c4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
y:
	aI = 0
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[198])))
	ao = Fn10164(m, g4, aI, aI, aI, aI)
	a = m.M
	if ao == 0 {
		g = b2
		h = 3
		goto a
	}
	c5 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[185])))
	g6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[198])))
	g7 = m.Env.PyDict_SetItem(m, g5, g6, ao)
	a = m.M
	if !(0 <= g7) {
		ad = ao
		ae = 3
		af = aI
		goto g
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c6 {
		goto z
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c7
	if c7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
z:
	ap = 0
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[199])))
	aq = Fn10164(m, g9, ap, ap, ap, ap)
	a = m.M
	if aq == 0 {
		g = b2
		h = 4
		goto a
	}
	c8 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[185])))
	hb = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[199])))
	hc = m.Env.PyDict_SetItem(m, ha, hb, aq)
	a = m.M
	if !(0 <= hc) {
		ad = aq
		ae = 4
		af = ap
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c9 {
		goto A
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = da
	if da != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
A:
	b3 = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hd
	bk = 1
	he = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[201])))
	hf = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[202])))
	W = Fn10164(m, he, d+48, bk, hf, bk)
	a = m.M
	if W == 0 {
		g = bk
		h = 6
		goto a
	}
	db = 6
	hg = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[200])))
	ar = Fn10165(m, W, dc)
	a = m.M
	if ar == 0 {
		ad = W
		ae = db
		af = ap
		goto g
	}
	dd = 0
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[185])))
	hj = m.Env.PyDict_SetItem(m, hi, dc, ar)
	a = m.M
	if !(dd <= hj) {
		Q = 0
		R = W
		S = db
		T = ar
		U = dd
		goto f
	}
	de = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < de {
		goto B
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = df
	if df != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
B:
	dg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dg {
		goto C
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dh
	if dh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
C:
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[196])))
	J = Fn10166(m, hl)
	a = m.M
	if J == 0 {
		g = bk
		h = 9
		goto a
	}
	hm = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[203])))
	hn = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(hn)+72))
	if dj == 0 {
		goto aS
	}
	ho = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, J, di)
	a = m.M
	C = ho
aT:
	if C != 0 {
		goto aU
	}
	ad = J
	ae = 9
	af = 0
	goto g
aS:
	hp = m.Env.PyObject_GetAttr(m, J, di)
	a = m.M
	C = hp
	goto aT
aU:
	dk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dk {
		goto D
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dl
	if dl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
D:
	hq = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[204])))
	hr = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(hr)+72))
	if dn == 0 {
		goto aV
	}
	hs = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, C, dm)
	a = m.M
	X = hs
aW:
	if X != 0 {
		goto aX
	}
	dy = 9
	dz = C
	dA = 0
aY:
	dB = 0
	ej = dB
	ek = dy
	el = dz
	em = dA
	en = dB
aZ:
	eo = 0
	aT = ej
	aU = ek
	aV = el
	aW = eo
	aX = em
	aY = en
	aZ = eo
	goto w
aV:
	ht = m.Env.PyObject_GetAttr(m, C, dm)
	a = m.M
	X = ht
	goto aW
d:
	k = w
	l = x
	n = y
	o = z
	p = A
	q = B
	r = 0
	goto b
E:
	fF = 0
	aw = u
	ag = v
	ax = 10
	ay = fD
	az = fF
	aA = s
	aB = fE
	aC = fF
	goto h
F:
	bu = 0
	bv = bu
	bw = 20
	bx = bu
	by = fC
	bz = bu
	bA = bu
	goto aQ
a0:
	ep = 0
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[200])))
	as = Fn10166(m, h2)
	a = m.M
	if as != 0 {
		goto a1
	}
	k = c
	l = f
	n = 59
	o = b
	p = e
	q = ep
	r = 0
	goto b
a2:
	bl = 9
	dC = 0
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[205])))
	hu = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[206])))
	u = Fn10169(m, v, s, dE, dE, hu, dC)
	a = m.M
	if u != 0 {
		goto a3
	}
	dF = 0
	k = dF
	l = v
	n = bl
	o = i
	p = s
	q = dC
	r = dF
	goto b
aX:
	do = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < do {
		goto G
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dp
	if dp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = X
	dq = 9
	dr = 0
	i = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if i == 0 {
		ds = 0
		Q = dr
		R = X
		S = dq
		T = ds
		U = ds
		goto f
	}
	dt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dt {
		goto H
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = du
	if du != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
H:
	dv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dv {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dv + 1
a4:
	s = Fn10167(m, i)
	a = m.M
	if s == 0 {
		Q = dr
		R = i
		S = dq
		T = i
		U = 0
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dw {
		goto I
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dx
	if dx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	v = Fn10168(m, s)
	a = m.M
	if v != 0 {
		goto a2
	}
	dy = 9
	dz = i
	dA = s
	goto aY
a3:
	if s == i {
		goto a5
	}
	dG = 0
	hv = m.G1
	hw = m.Env.PyDict_SetItemString(m, u, hv+79663, i)
	a = m.M
	if hw < dG {
		w = u
		x = v
		y = bl
		z = i
		A = s
		B = dG
		goto d
	}
a5:
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dH {
		goto J
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dI
	if dI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	b4 = 0
	aJ = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[207])))
	hy = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[206])))
	hz = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[185])))
	hA = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[208])))
	K = Fn10170(m, aJ+845392, b4, hx, b4, hy, hz, hA)
	a = m.M
	if K == 0 {
		fD = b4
		fE = 0
		goto E
	}
	hB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hD = m.G23
	hE = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[209])))
	if hC != hD {
		goto a6
	}
	hF = m.Env.PyDict_SetItem(m, u, dJ, K)
	a = m.M
	dK = hF
a7:
	dL = 0
	if dL <= dK {
		goto a8
	}
	fD = K
	fE = dL
	goto E
a6:
	hG = m.Env.PyObject_SetItem(m, u, dJ, K)
	a = m.M
	dK = hG
	goto a7
a8:
	dM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dM {
		goto K
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dN
	if dN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
K:
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[205])))
	Y = Fn10171(m, v, hI, s, u)
	a = m.M
	if Y == 0 {
		Q = u
		R = v
		S = bl
		T = 0
		U = s
		goto f
	}
	hJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	dO = 0
	dP = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[185])))
	hL = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[205])))
	hM = m.Env.PyDict_SetItem(m, hK, hL, Y)
	a = m.M
	if hM < dO {
		w = u
		x = v
		y = bl
		z = Y
		A = s
		B = dO
		goto d
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dQ {
		goto L
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dR
	if dR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
L:
	dS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dS {
		goto M
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dT
	if dT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	dU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dU {
		goto N
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dV
	if dV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
N:
	dW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dW {
		goto O
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dX
	if dX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[196])))
	L = Fn10166(m, hO)
	a = m.M
	if L == 0 {
		g = 1
		h = 20
		goto a
	}
	hP = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[210])))
	hQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(hQ)+72))
	if dZ == 0 {
		goto a9
	}
	hR = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, L, dY)
	a = m.M
	D = hR
ba:
	if D == 0 {
		fC = L
		goto F
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d0 {
		goto P
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d1
	if d1 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
P:
	hT = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[211])))
	hU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if d3 == 0 {
		goto bb
	}
	hV = m.T0[d3].(func(*base.Module, int32, int32) int32)(m, D, d2)
	a = m.M
	Z = hV
bc:
	if Z != 0 {
		goto bd
	}
	ad = D
	ae = 20
	af = 0
	goto g
a9:
	hS = m.Env.PyObject_GetAttr(m, L, dY)
	a = m.M
	D = hS
	goto ba
bb:
	hW = m.Env.PyObject_GetAttr(m, D, d2)
	a = m.M
	Z = hW
	goto bc
bd:
	d4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d4 {
		goto Q
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d5
	if d5 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = Z
	j = m.Env.PyTuple_FromArray(m, d+48, int32(1))
	a = m.M
	if j == 0 {
		fC = Z
		goto F
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d6 {
		goto R
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d7
	if d7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
R:
	d8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d8 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d8 + 1
be:
	bm = 20
	c = Fn10167(m, j)
	a = m.M
	if c == 0 {
		d9 = 0
		Q = d9
		R = j
		S = bm
		T = d9
		U = j
		goto f
	}
	ea = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ea {
		goto S
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eb
	if eb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	ec = 0
	e = Fn10168(m, c)
	a = m.M
	if e == 0 {
		b5 = 0
		k = c
		l = j
		n = bm
		o = b5
		p = b5
		q = ec
		r = b5
		goto b
	}
	b6 = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[211])))
	hX = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[206])))
	hY = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[212])))
	b = Fn10169(m, e, c, ed, ed, hX, hY)
	a = m.M
	if b == 0 {
		ee = 0
		k = c
		l = j
		n = bm
		o = ee
		p = e
		q = ec
		r = ee
		goto b
	}
	if c == j {
		goto bf
	}
	ef = 0
	hZ = m.G1
	h0 = m.Env.PyDict_SetItemString(m, b, hZ+79663, j)
	a = m.M
	if h0 < ef {
		w = c
		x = j
		y = bm
		z = b
		A = e
		B = ef
		goto d
	}
bf:
	eg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eg {
		goto T
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eh
	if eh != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	ei = 0
	f = m.Env.PyList_New(m, ei)
	a = m.M
	if f != 0 {
		goto a0
	}
	ej = c
	ek = 20
	el = b
	em = e
	en = ei
	goto aZ
a1:
	aa = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = h5
	jQ = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[216])))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[218])))
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = jS
	h6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = h6
	aK = Fn10172(m, d+48, 10)
	a = m.M
	if aK == 0 {
		k = c
		l = f
		n = 60
		o = b
		p = e
		q = ep
		r = as
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = as
	at = Fn10173(m, h8, d+52, -2147483646)
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eq {
		goto U
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = er
	if er != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
U:
	es = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < es {
		goto V
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = et
	if et != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
V:
	eu = 0
	if at == 0 {
		k = c
		l = f
		n = 58
		o = b
		p = e
		q = 0
		r = eu
		goto b
	}
	ev = 57
	ab = m.Env.PySet_New(m, at)
	a = m.M
	if ab == 0 {
		k = c
		l = f
		n = ev
		o = b
		p = e
		q = at
		r = eu
		goto b
	}
	ew = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ew {
		goto W
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ex
	if ex != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
W:
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ia = m.G23
	ib = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[221])))
	if h9 != ia {
		goto bg
	}
	ic = m.Env.PyDict_SetItem(m, b, ey, ab)
	a = m.M
	ez = ic
bh:
	eA = 0
	if eA <= ez {
		goto bi
	}
	aw = c
	ag = f
	ax = ev
	ay = b
	az = ab
	aA = e
	aB = eA
	aC = 0
	goto h
bg:
	id = m.Env.PyObject_SetItem(m, b, ey, ab)
	a = m.M
	ez = id
	goto bh
bi:
	eB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eB {
		goto X
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eC
	if eC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
X:
	bn = 78
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		Q = c
		R = f
		S = bn
		T = b
		U = e
		goto f
	}
	eD = 0
	eE = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[222])))
	ig = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[223])))
	ih = m.Env.PyDict_SetItem(m, E, ie, ig)
	a = m.M
	if !(eD <= ih) {
		aw = c
		ag = f
		ax = bn
		ay = b
		az = E
		aA = e
		aB = eD
		aC = 0
		goto h
	}
	eF = 0
	aL = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[224])))
	ij = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[206])))
	ik = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[185])))
	il = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[225])))
	F = Fn10170(m, aL+845408, 1, ii, eF, ij, ik, il)
	a = m.M
	if F == 0 {
		aw = c
		ag = f
		ax = bn
		ay = b
		az = E
		aA = e
		aB = eF
		aC = 0
		goto h
	}
	im = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	in = m.Env.PyList_Append(m, f, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = E
	aM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aM {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aM + 1
	if aM == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aM
	if aM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	eG = 0
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[226])))
	iq = Fn10174(m, b, ip, F)
	a = m.M
	if !(eG <= iq) {
		k = c
		l = f
		n = bn
		o = b
		p = e
		q = F
		r = eG
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eH {
		goto Y
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eI
	if eI != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Y:
	eJ = 83
	bo = 0
	aN = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[227])))
	is = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[206])))
	it = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[185])))
	iu = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[228])))
	N = Fn10170(m, aN+845424, bo, ir, bo, is, it, iu)
	a = m.M
	if N == bo {
		w = c
		x = f
		y = eJ
		z = b
		A = e
		B = bo
		goto d
	}
	iv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	iw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ix = m.G23
	iy = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[229])))
	if iw != ix {
		goto bj
	}
	iz = m.Env.PyDict_SetItem(m, b, eK, N)
	a = m.M
	eL = iz
bk:
	eM = 0
	if eM <= eL {
		goto bl
	}
	k = c
	l = f
	n = eJ
	o = b
	p = e
	q = N
	r = eM
	goto b
bj:
	iA = m.Env.PyObject_SetItem(m, b, eK, N)
	a = m.M
	eL = iA
	goto bk
bl:
	eN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eN {
		goto Z
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eO
	if eO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Z:
	eP = 87
	bp = 0
	aO = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[230])))
	iC = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[206])))
	iD = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[185])))
	iE = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[231])))
	G = Fn10170(m, aO+845440, bp, iB, bp, iC, iD, iE)
	a = m.M
	if G == bp {
		w = c
		x = f
		y = eP
		z = b
		A = e
		B = bp
		goto d
	}
	iF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	iG = m.Env.PyList_Append(m, f, G)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iI = m.G23
	iJ = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[232])))
	if iH != iI {
		goto bm
	}
	iK = m.Env.PyDict_SetItem(m, b, eQ, G)
	a = m.M
	eR = iK
bn:
	eS = 0
	if eS <= eR {
		goto bo
	}
	k = c
	l = f
	n = eP
	o = b
	p = e
	q = G
	r = eS
	goto b
bm:
	iL = m.Env.PyObject_SetItem(m, b, eQ, G)
	a = m.M
	eR = iL
	goto bn
bo:
	eT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eT {
		goto aa
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eU
	if eU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aa:
	eV = 90
	bq = 0
	aP = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[233])))
	iN = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[206])))
	iO = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[185])))
	iP = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[234])))
	H = Fn10170(m, aP+845456, bq, iM, bq, iN, iO, iP)
	a = m.M
	if H == bq {
		w = c
		x = f
		y = eV
		z = b
		A = e
		B = bq
		goto d
	}
	iQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	iR = m.Env.PyList_Append(m, f, H)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iT = m.G23
	iU = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[235])))
	if iS != iT {
		goto bp
	}
	iV = m.Env.PyDict_SetItem(m, b, eW, H)
	a = m.M
	eX = iV
bq:
	eY = 0
	if eY <= eX {
		goto br
	}
	k = c
	l = f
	n = eV
	o = b
	p = e
	q = H
	r = eY
	goto b
bp:
	iW = m.Env.PyObject_SetItem(m, b, eW, H)
	a = m.M
	eX = iW
	goto bq
br:
	eZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eZ {
		goto ab
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e0
	if e0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	e1 = 105
	br = 0
	aQ = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[236])))
	iY = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[206])))
	iZ = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[185])))
	i0 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[237])))
	O = Fn10170(m, aQ+845472, br, iX, br, iY, iZ, i0)
	a = m.M
	if O == br {
		w = c
		x = f
		y = e1
		z = b
		A = e
		B = br
		goto d
	}
	i1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i3 = m.G23
	i4 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[238])))
	if i2 != i3 {
		goto bs
	}
	i5 = m.Env.PyDict_SetItem(m, b, e2, O)
	a = m.M
	e3 = i5
bt:
	e4 = 0
	if e4 <= e3 {
		goto bu
	}
	k = c
	l = f
	n = e1
	o = b
	p = e
	q = O
	r = e4
	goto b
bs:
	i6 = m.Env.PyObject_SetItem(m, b, e2, O)
	a = m.M
	e3 = i6
	goto bt
bu:
	e5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e5 {
		goto ac
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e6
	if e6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ac:
	e7 = 119
	bs = 0
	aR = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[239])))
	i8 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[206])))
	i9 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[185])))
	ja = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[240])))
	I = Fn10170(m, aR+845488, bs, i7, bs, i8, i9, ja)
	a = m.M
	if I == bs {
		w = c
		x = f
		y = e7
		z = b
		A = e
		B = bs
		goto d
	}
	jb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	jc = m.Env.PyList_Append(m, f, I)
	a = m.M
	jd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	je = m.G23
	jf = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[241])))
	if jd != je {
		goto bv
	}
	jg = m.Env.PyDict_SetItem(m, b, e8, I)
	a = m.M
	e9 = jg
bw:
	fa = 0
	if fa <= e9 {
		goto bx
	}
	k = c
	l = f
	n = e7
	o = b
	p = e
	q = I
	r = fa
	goto b
bv:
	jh = m.Env.PyObject_SetItem(m, b, e8, I)
	a = m.M
	e9 = jh
	goto bw
bx:
	fb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fb {
		goto ad
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fc
	if fc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ad:
	b7 = 122
	bt = 0
	aS = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[242])))
	jj = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[206])))
	jk = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[185])))
	jl = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[243])))
	au = Fn10170(m, aS+845504, bt, ji, bt, jj, jk, jl)
	a = m.M
	if au == bt {
		w = c
		x = f
		y = b7
		z = b
		A = e
		B = bt
		goto d
	}
	jm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = au
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fd
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[244])))
	ac = Fn10173(m, jo, d+52, -2147483647)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fe {
		goto ae
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ff
	if ff != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ae:
	if ac == 0 {
		w = c
		x = f
		y = b7
		z = b
		A = e
		B = fd
		goto d
	}
	jp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jq = m.G23
	jr = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[245])))
	if jp != jq {
		goto by
	}
	js = m.Env.PyDict_SetItem(m, b, fg, ac)
	a = m.M
	fh = js
bz:
	fi = 0
	if fi <= fh {
		goto bA
	}
	k = c
	l = f
	n = b7
	o = b
	p = e
	q = ac
	r = fi
	goto b
by:
	jt = m.Env.PyObject_SetItem(m, b, fg, ac)
	a = m.M
	fh = jt
	goto bz
bA:
	fj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fj {
		goto af
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fk
	if fk != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
af:
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[211])))
	P = Fn10171(m, e, jv, c, b)
	a = m.M
	if P == 0 {
		Q = c
		R = f
		S = 20
		T = b
		U = e
		goto f
	}
	jw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	Fn10175(m, f, P)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fl {
		goto ag
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fm
	if fm != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ag:
	fn = 0
	fo = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[185])))
	jy = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[211])))
	jz = m.Env.PyDict_SetItem(m, jx, jy, P)
	a = m.M
	if !(fn <= jz) {
		aT = c
		aU = 20
		aV = b
		aW = 0
		aX = e
		aY = P
		aZ = fn
		goto w
	}
	fp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fp {
		goto ah
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fq
	if fq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ah:
	fr = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fr {
		goto ai
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fs
	if fs != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ai:
	ft = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ft {
		goto aj
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fu
	if fu != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aj:
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fv {
		goto ak
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fw
	if fw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		goto c
	}
	fx = 0
	fy = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[185])))
	jB = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[246])))
	jC = m.Env.PyDict_SetItem(m, jA, jB, av)
	a = m.M
	if !(fx <= jC) {
		fz = 0
		bB = av
		bC = 1
		bD = fz
		bE = fx
		bF = fz
		goto aR
	}
	fA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fA {
		goto e
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fB
	if fB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto e
ap:
	jK = m.Env.PyErr_Occurred(m)
	a = m.M
	if jK != 0 {
		goto e
	}
	jL = m.G1
	jM = m.G3
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	m.Env.PyErr_SetString(m, jN, jL+17017)
	a = m.M
	goto e
ar:
	f5 = 0
	goto as
}
