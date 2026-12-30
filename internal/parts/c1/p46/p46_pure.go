//go:build !arm64 && !amd64

package p46

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p45"
	"unsafe"
)

func Fn577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gO = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gO
	i8 = *(*int64)(unsafe.Add(a, uint32(cJ)+uint32(_consts[1])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 39364
	g0 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aP
	}
	c1 = I + 7248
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
	c3 = I + 24961
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c3
	g1 = m.G10
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = m.Env.PyErr_Format(m, g2, I+94797, b)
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
	Fn481(m, c6+39352, 72, c6+2093)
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
	Fn481(m, i7+39352, ay, aw)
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
	i3 = Fn582(m)
	a = m.M
	if i3 == cu {
		goto aV
	}
	f8 = i2 + 2093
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
	hh = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[3])))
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
	ge = hj + 2093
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
	de = hb + 2093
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
	g4 = m.G24
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_Format(m, g5, c8+94881, b+32)
	a = m.M
	de = c8 + 2093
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
	gX = m.G31
	if cU == gX {
		goto a4
	}
	gY = m.G30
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
	gQ = Fn569(m, l3, l1+l2<<2, b+112, b+104, l2, br, gP+39364)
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
	aD = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[4])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aE + 39364
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE + 95378
	gT = m.G10
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_Format(m, gU, aE+94797, b+80)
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
	aH = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[4])))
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
	c1 = I + 7675
	goto aQ
aR:
	c2 = 1
	goto aS
aT:
	c3 = I + 95378
	goto aU
a3:
	g7 = m.G1
	by = 0
	c9 = 85
	if !(by <= V) {
		cG = g7 + 2093
		cH = by
		cI = c9
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	bz = m.G1
	if V == 1 {
		goto bf
	}
	da = 24961
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz + da
	g8 = m.G24
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	ha = m.Env.PyErr_Format(m, g9, bz+48057, b+48)
	a = m.M
	cG = bz + 2093
	cH = by
	cI = c9
	goto w
bf:
	da = 95378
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
	hf = Fn578(m, he, 2)
	a = m.M
	if !(df <= hf) {
		X = 0
		bb = W
		bc = X
		bd = b
		be = X
		bf = d
		bg = X
		bh = hd + 2093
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
	hk = m.G12
	if c == hk {
		goto af
	}
	hl = m.G11
	if c == hl {
		goto af
	}
	hm = m.G5
	if c != hm {
		goto bh
	}
af:
	hn = m.G12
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
	hs = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[3])))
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
	bG = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[5])))
	dB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dB {
		A = bG
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dB + 1
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[5])))
	A = hx
bs:
	dC = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[6])))
	bH = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[7])))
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
	ew = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[8])))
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
	ey = ij + 2093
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
	gj = ho + 2093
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
	fR = i1 + 2093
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
	il = m.G21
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
	k = Fn479(m, E, a5, a4)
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
	cd = im + 2093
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
	hF = m.G40
	if dG != 0 {
		goto bG
	}
	a1 = hE + 2093
	a2 = dF
	a3 = ab
	goto g
bt:
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE == 0 {
		goto as
	}
	hA = m.G15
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
	bI = Fn484(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bI
	hD = m.G1
	if bI != 0 {
		D = bI
		goto bv
	}
	ey = hD + 2093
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
	bK = hu + 2093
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
	hH = Fn570(m, B, s)
	a = m.M
	bO = hH
at:
	if bO == 0 {
		goto ap
	}
J:
	hQ = m.G1
	Fn481(m, hQ+39352, bJ, bK)
	a = m.M
	Fn579(m, Z, b+148, b+152, b+156)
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
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[9])))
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
	aW = h1 + 2093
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
	a1 = hM + 2093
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
	hO = m.G18
	bO = base.B2i32(s == hO)
	goto at
bN:
	bP = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hT
	dM = 94
	dN = 0
	hU = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[11])))
	K = Fn476(m, hU, b+112, 1)
	a = m.M
	if K == 0 {
		a1 = bP + 2093
		a2 = dM
		a3 = dN
		goto g
	}
	dO = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[10])))
	e = Fn477(m, K, hV)
	a = m.M
	if e == 0 {
		am = 0
		an = dO + 2093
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
	hX = m.G21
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
	aS = Fn479(m, C, aR, aQ)
	a = m.M
	Fn465(m, af)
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
	fL = hY + 2093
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
		et = d4 + 2093
		goto aq
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[12])))
	h3 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	h4 = m.G20
	if h3 == h4 {
		p = aU
		goto ax
	}
	h5 = m.G1
	d5 = Fn580(m, aU, h2)
	a = m.M
	if d5 != 0 {
		p = d5
		goto ax
	}
	et = h5 + 2093
	goto aq
ax:
	d6 = m.G1
	aV = m.Env.PyObject_Str(m, f)
	a = m.M
	if aV == 0 {
		es = d6 + 2093
		goto ar
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[12])))
	h7 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	h8 = m.G20
	if h7 == h8 {
		t = aV
		goto ay
	}
	h9 = m.G1
	d7 = Fn580(m, aV, h6)
	a = m.M
	if d7 != 0 {
		t = d7
		goto ay
	}
	es = h9 + 2093
	goto ar
ay:
	bU = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[14])))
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
	ee = Fn581(m, b+112, 4, ic+id+3, d9<<(uint(ea)%32)>>(uint(eb)%32)+int32(uint32(d9)>>(uint(ec)%32))&ed|(d8<<(uint(ea)%32)>>(uint(eb)%32)+int32(uint32(d8)>>(uint(ec)%32))&ed))
	a = m.M
	if ee == 0 {
		aW = bU + 2093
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
	in = m.G12
	if k == in {
		goto aD
	}
	io = m.G11
	if k == io {
		goto aD
	}
	ip = m.G5
	if k != ip {
		goto b2
	}
aD:
	iq = m.G12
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
	iv = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[6])))
	b2 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[15])))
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
	e0 = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[16])))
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
	an = iG + 2093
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
	cd = ir + 2093
	ce = bY
	cf = eM
	goto ai
b4:
	is = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[17])))
	eR = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < eR {
		a6 = b1
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = eR + 1
	it = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[17])))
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
	iy = m.G15
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_GivenExceptionMatches(m, eX, iz)
	a = m.M
	if iA != 0 {
		goto ca
	}
	eZ = ix + 2093
cb:
	fF = eZ
	fG = 102
	fH = 0
	goto al
aG:
	iB = m.G1
	eY = Fn484(m, b2)
	a = m.M
	if eY != 0 {
		q = eY
		goto aF
	}
	eZ = iB + 2093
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
	iI = m.G21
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
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = iK
	F = Fn479(m, aj, fa, e9)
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
	fF = iL + 2093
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
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[12])))
	iO = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	iP = m.G20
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
	b4 = Fn580(m, ak, iN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b4
	iQ = m.G1
	if b4 != 0 {
		G = b4
		goto ci
	}
	cc = iQ + 2093
	goto C
cj:
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[12])))
	iT = *(*int32)(unsafe.Add(a, uint32(al)+4))
	iU = m.G20
	if iT != iU {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	H = al
cl:
	b6 = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iW
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	iX = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[13])))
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
	cb = Fn581(m, b+112, 6, iY<<1+iZ+i0+3, fi<<(uint(b7)%32)>>(uint(b8)%32)+int32(uint32(fi)>>(uint(b9)%32))&ca|(fj<<(uint(b7)%32)>>(uint(b8)%32)+int32(uint32(fj)>>(uint(b9)%32))&ca)|(fk<<(uint(b7)%32)>>(uint(b8)%32)+int32(uint32(fk)>>(uint(b9)%32))&ca))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cb
	if cb != 0 {
		goto cm
	}
	cc = b6 + 2093
	goto C
ck:
	b5 = Fn580(m, al, iS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b5
	iV = m.G1
	if b5 != 0 {
		H = b5
		goto cl
	}
	cc = iV + 2093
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
	f7 = 24961
co:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv + f7
	i4 = m.G24
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = m.Env.PyErr_Format(m, i5, cv+48057, b+64)
	a = m.M
	f8 = cv + 2093
	goto aW
cn:
	f7 = 95378
	goto co
}
func Fn613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, gb, b, gc, bj, bk, bY, gd, ge, J, aR, gf, gg, gh, aS, bZ int32
	var c, K, b0, gi, bl, gj, al, b1, aT, gk, gl, gm, b2, b3, b4, gn int32
	var gp, gq, b5, l, gr, gs, aU, bm, b6, b7, b8, b9, ca, cb, am, cc int32
	var gt, aV, cd, ce, cf, cg, ch, i, ci, gu, gv, gw, cj, bn, gx, ck int32
	var d, cl, aW, cm, gy, gz, gA, cn, gB, L, an, gC, bo, N, gD, co int32
	var bp, cp, bq, cq, gE, br, n, o, gF, cr, gG, aX, gH, j, cs, ct int32
	var gI, gJ, gK, cu, bs, cv, cw, gL, gM, gN, cx, bt, O, gO, cy, gP int32
	var cz, gQ, gR, e, X, cA, cB, C, gS, P, cC, bu, p, cD, gT, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, f, q, cQ, cR, cS int32
	var cT, cU, gU, bv, gV, ao, cV, cW, gW, gX, gY, cX, r, gZ, cY, g0 int32
	var cZ, g1, g2, h, bw, c0, c1, c2, g3, bx, g4, ap, c3, c4, g5, g6 int32
	var g7, c5, s, g8, c6, g9, c7, ha, hb, t, c8, c9, da, hc, hd, by int32
	var bz, db, dc, dd, de, df, Q, dg, Y, he, R, dh, aq, di, dj, dk int32
	var dl, dm, dn, do, dp, dq, dr, hf, hg, bA, bB, ds, dt, du, dv, Z int32
	var dw, dx, ar, hh, dy, dz, dA, dB, dC, dD, as, hi, bC, aa, hj, hk int32
	var dE, dF, at, hl, dG, hm, hn, bD, ho, hp, hq, hr, dH, bE, dI, dJ int32
	var dK, dL, dM, dN, dO, bF, au, aY, av, aw, ax, ay, az, S, hs, dP int32
	var ht, dQ, hu, hv, u, D, dR, dS, dT, E, hw, T, dU, bG, v, dV int32
	var dW, hx, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, g, bH int32
	var k, d9, ea, hy, eb, hz, hA, ec, hB, hC, hD, hE, aZ, a0, ed, ee int32
	var bI, ef, a1, eg, eh, bJ, ei, ej, aA, aB, aC, ek, el, em, en, eo int32
	var ep, eq, a2, a3, er, es, a4, et, eu, ev, ew, ex, ey, F, G, aD int32
	var ab, ac, ad, U, ae, af, ag, a5, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, a6, eM, eN, eO, eP, eQ, a7, eR, eS, eT, eU int32
	var hF, V, H, hG, eV, hH, hI, hJ, hK, hL, bK, eW, bL, eX, hM, eY int32
	var bM, eZ, hN, hO, bN, e0, ah, e1, hP, hQ, e2, e3, e4, W, hR, hS int32
	var aE, e5, e6, e7, hT, hU, aF, e8, e9, aG, fa, fb, w, aH, a8, fc int32
	var fd, fe, x, ff, hV, fg, fh, fi, bO, fj, aI, fk, bP, fl, aJ, aK int32
	var fm, fn, fo, fp, a9, fq, fr, fs, ft, fu, fv, ai, ba, bb, hW, hX int32
	var bc, fw, fx, fy, fz, fA, fB, bQ, I, fC, bd, fD, fE, fF, fG, fH int32
	var fI, aL, hY, hZ, aj, h0, fJ, fK, fL, fM, bR, h1, h2, ak, fN, fO int32
	var bS, h3, be, fP, fQ, h4, bT, bU, bV, bW, y, z, A, B, bf, fR int32
	var fS, fT, fU, fV, fW, bg, fX, fY, bh, fZ, f0, f1, aM, aN, aO, aP int32
	var f2, f3, f4, f5, f6, f7, bi, f8, f9, ga, aQ int32
	var h5 int64
	_, _, _, _ = gh, gm, gA, hX
	bX = 0
	gb = m.G0
	b = gb - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bX
	gc = m.G1
	h5 = *(*int64)(unsafe.Add(a, uint32(gc)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h5
	if l3 == bX {
		goto X
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto e
	}
	if bj == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto aO
	default:
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT + 56734
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT + 95378
	gk = m.G10
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, aT+94797, b+16)
	a = m.M
e:
	ga = m.G1
	Fn481(m, ga+56722, 315, ga+2093)
	a = m.M
	aQ = 0
i:
	m.G0 = b + 112
	return aQ
Z:
	if aM == 0 {
		goto o
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < f2 {
		goto o
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = f3
	if f3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
o:
	if aN == 0 {
		goto p
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f4 {
		goto p
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = f5
	if f5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
p:
	if aO == 0 {
		goto q
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < f6 {
		goto q
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = f7
	if f7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
q:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bi == 0 {
		aQ = aP
		goto i
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < f8 {
		aQ = aP
		goto i
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = f9
	if f9 != 0 {
		aQ = aP
		goto i
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	aQ = aP
	goto i
aa:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bg == 0 {
		goto r
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fX {
		goto r
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fY
	if fY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
r:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bh == 0 {
		goto s
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fZ {
		goto s
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f0
	if f0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
s:
	f1 = m.G1
	Fn481(m, f1+56722, fW, f1+2093)
	a = m.M
	aM = fT
	aN = fU
	aO = fV
	aP = 0
	goto Z
a:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bf == 0 {
		goto t
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fR {
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fS
	if fS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
t:
	fT = A
	fU = y
	fV = z
	fW = B
	goto aa
ab:
	bW = 0
	y = bW
	z = bW
	A = bW
	B = 316
	goto a
u:
	gr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gs = m.G21
	if gr == gs {
		goto aQ
	}
	ca = b + 84
	cb = 0
	am = l
	cc = -2147483647
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cb
	gt = Fn479(m, am, ca, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gt
	aV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aV == 0 {
		goto v
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cd {
		goto v
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ce
	if ce != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
v:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cg {
		goto ac
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ch
	if ch != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ac:
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if i != 0 {
		goto aS
	}
	bT = cf
	bU = 0
	bV = 316
ad:
	fT = bT
	fU = bU
	fV = 0
	fW = bV
	goto aa
aT:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto aU
	}
	gn = m.G15
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_GivenExceptionMatches(m, b4, gp)
	a = m.M
	if gq == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	b5 = Fn484(m, bl)
	a = m.M
	if b5 == 0 {
		goto ab
	}
	l = b5
	goto u
aV:
	if J == 0 {
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b2 {
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b3
	if b3 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto e
w:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	b0 = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[6])))
	bl = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[20])))
	gj = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gi, bl, gj)
	a = m.M
	if al == K {
		goto aT
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b1 {
		l = al
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b1 + 1
	l = al
	goto u
X:
	if l2 != 1 {
		goto aP
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bZ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bZ + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	c = aS
	goto w
Y:
	gd = m.G1
	ge = Fn569(m, l3, l1+l2<<2, b+80, b+76, l2, bj, gd+56734)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ge < 0 {
		goto aV
	}
	if l2 != 0 {
		c = J
		goto w
	}
	if J != 0 {
		c = J
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR + 56734
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aR + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR + 95378
	gf = m.G10
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, aR+94797, b+48)
	a = m.M
	goto e
aO:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bY {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bY + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	goto Y
aQ:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	bm = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b6 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = b6 + 1
aY:
	b7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b7 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b7 + 1
aZ:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto ae
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	ca = b + 80
	cb = aU
	am = bm
	cc = 2
	goto aR
aS:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ci
	gu = m.G5
	if i != gu {
		goto a0
	}
	gv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gw = m.G20
	if gv != gw {
		goto a1
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	aL = c
a3:
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[21])))
	aj = m.Env.PyUnicode_Format(m, hZ, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	h0 = m.G5
	fJ = 318
	if aj != 0 {
		goto a4
	}
	fK = 0
	y = fK
	z = fK
	A = h0
	B = fJ
	goto a
a0:
	d = m.Env.PySequence_List(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if d != 0 {
		goto a5
	}
	bT = i
	bU = ci
	bV = 319
	goto ad
a1:
	bn = m.Env.PyObject_Str(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	gx = m.G5
	if bn != 0 {
		aL = bn
		goto a3
	}
	ck = 0
	y = ck
	z = ck
	A = gx
	B = 318
	goto a
a5:
	cl = 0
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(cl < aW) {
		*(*int32)(unsafe.Add(a, uint32(b))) = aW
		cm = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = cm + 24961
		gy = m.G24
		gz = *(*int32)(unsafe.Add(a, uint32(gy)))
		gA = m.Env.PyErr_Format(m, gz, cm+48057, b)
		a = m.M
		y = 0
		z = cl
		A = i
		B = 319
		goto a
	}
	cn = b + 84
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aW + -1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	L = *(*int32)(unsafe.Add(a, uint32(gB+aW<<2+-4)))
	an = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(an)+92))
	bo = gC
a6:
	N = *(*int32)(unsafe.Add(a, uint32(bo)))
	if N == 0 {
		goto a7
	}
	gD = m.G5
	if N != gD {
		goto a8
	}
a7:
	co = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if co != 0 {
		bo = co
		goto a6
	}
	bp = 0
	br = bp
	n = bp
	o = bp
a9:
	gF = m.G5
	cr = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[6])))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[22])))
	gH = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, gG, aX, gH)
	a = m.M
	if L != gF {
		goto ba
	}
	if j == 0 {
		goto bb
	}
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cs + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	S = j
bd:
	hs = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[22])))
	ht = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if dQ == 0 {
		goto be
	}
	hu = m.T0[dQ].(func(*base.Module, int32, int32) int32)(m, S, dP)
	a = m.M
	u = hu
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	D = 322
	if u != 0 {
		goto bg
	}
	dR = D
bh:
	F = 0
	G = dR
b:
	aD = 0
	ab = aD
	ac = aD
	ad = F
	U = G
	ae = aD
	af = aD
	ag = aD
af:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a5 == 0 {
		goto x
	}
	ez = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ez {
		goto x
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eA
	if eA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
x:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eB
	if ab == eB {
		goto y
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eC {
		goto y
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eD
	if eD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
y:
	if ag == 0 {
		goto z
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eE {
		goto z
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eF
	if eF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	if ad == 0 {
		goto A
	}
	eG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eG {
		goto A
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eH
	if eH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
A:
	if ac == 0 {
		goto B
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eI {
		goto B
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eJ
	if eJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
B:
	if af == 0 {
		goto C
	}
	eK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eK {
		goto C
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eL
	if eL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
C:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a6 == 0 {
		goto D
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eM {
		goto D
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eN
	if eN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
D:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eO
	if ae == eO {
		goto E
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eP {
		goto E
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eQ
	if eQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a7 == 0 {
		goto F
	}
	eR = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eR {
		goto F
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eS
	if eS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
F:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(an)+88))
	hF = m.G28
	if eU == eT {
		I = U
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	H = *(*int32)(unsafe.Add(a, uint32(hF)))
	if V == H {
		goto G
	}
	hG = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(hG)+84))
	if eV&67108864 == 0 {
		goto bi
	}
	hH = Fn570(m, V, H)
	a = m.M
	bN = hH
ag:
	if bN == 0 {
		I = U
		goto j
	}
G:
	e0 = m.G1
	Fn481(m, e0+56722, U, e0+2093)
	a = m.M
	Fn579(m, an, b+104, b+100, b+108)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e1 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = e1 + 1
bj:
	hP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hQ = m.G20
	if hP != hQ {
		goto bk
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e2 {
		W = c
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e2 + 1
	W = c
ah:
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[21])))
	aE = m.Env.PyUnicode_Format(m, hS, W)
	a = m.M
	if aE != 0 {
		goto bl
	}
	w = W
f:
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a8
	if w == a8 {
		goto H
	}
	fc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fc {
		goto H
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fd
	if fd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	fe = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	x = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(fe))) = ff
	if x == ff {
		goto bm
	}
	hV = m.G5
	if x != hV {
		goto bn
	}
bm:
	fg = 0
	if x == fg {
		goto I
	}
	fh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fh {
		goto I
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fi
	if fi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	fl = 0
	aJ = fl
	aK = fl
	fm = fg
bo:
	Fn579(m, aH, b+96, b+92, b+88)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fn {
		goto ai
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fo
	if fo != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ai:
	fp = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fm
	if a9 == 0 {
		goto J
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fq {
		goto J
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fr
	if fr != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
J:
	if aK == 0 {
		goto K
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fs {
		goto K
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ft
	if ft != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
K:
	if aJ == 0 {
		goto L
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fu {
		goto L
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fv
	if fv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
L:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bb == 0 {
		goto aj
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bb)+20))
	if hW == ai {
		goto aj
	}
	hX = m.Env.PyException_SetTraceback(m, bb, ai)
	a = m.M
aj:
	bc = *(*int32)(unsafe.Add(a, uint32(aH)+88))
	*(*int32)(unsafe.Add(a, uint32(aH)+88)) = bb
	if bc == 0 {
		goto M
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fw {
		goto M
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fx
	if fx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
M:
	if ba == 0 {
		goto N
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fy {
		goto N
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fz
	if fz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
N:
	if ai == 0 {
		goto O
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fA {
		goto O
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fB
	if fB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
O:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bQ
	I = 326
j:
	fC = *(*int32)(unsafe.Add(a, uint32(an)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = br
	if bd == 0 {
		goto P
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fD {
		goto P
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fE
	if fE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
P:
	if n == 0 {
		goto Q
	}
	fF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fF {
		goto Q
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fG
	if fG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	if o == 0 {
		y = d
		z = L
		A = i
		B = I
		goto a
	}
	fH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fH {
		y = d
		z = L
		A = i
		B = I
		goto a
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fI
	if fI != 0 {
		y = d
		z = L
		A = i
		B = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	y = d
	z = L
	A = i
	B = I
	goto a
a8:
	cp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cp {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cp + 1
bp:
	bq = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cq {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cq + 1
bq:
	gE = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	br = N
	n = bq
	o = gE
	goto a9
k:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(a2))) = er
	es = *(*int32)(unsafe.Add(a, uint32(an)+92))
	a4 = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(es))) = br
	if a4 == er {
		goto R
	}
	et = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < et {
		goto R
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eu
	if eu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
R:
	if n == 0 {
		goto S
	}
	ev = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ev {
		goto S
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ew
	if ew != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	if o == 0 {
		goto T
	}
	ex = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ex {
		goto T
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ey
	if ey != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	aM = i
	aN = d
	aO = L
	aP = a3
	goto Z
ak:
	eq = 0
	ab = eq
	ac = el
	ad = em
	U = en
	ae = eo
	af = ep
	ag = eq
	goto af
g:
	ek = 0
	el = ek
	em = aA
	en = aB
	eo = aC
	ep = ek
	goto ak
al:
	eg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eg {
		goto am
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eh
	if eh != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bJ = b + 100
	ei = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ei {
		a2 = bJ
		a3 = a1
		goto k
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ej
	if ej != 0 {
		a2 = bJ
		a3 = a1
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	a2 = bJ
	a3 = a1
	goto k
br:
	ee = 0
	bI = m.Env.PyObject_Call(m, u, k, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bI
	if bI != 0 {
		a1 = bI
		goto al
	}
	ef = 0
	el = ef
	em = ef
	en = D
	eo = k
	ep = ee
	goto ak
l:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ed
	aA = ed
	aB = aZ
	aC = a0
	goto g
bg:
	dS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dS {
		goto an
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dT
	if dT != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
an:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < E {
		goto bs
	}
	hw = m.Env.PyList_New(m, int32(0))
	a = m.M
	g = hw
c:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	bH = 0
	if g == bH {
		F = bH
		G = D
		goto b
	}
	k = m.Env.PySequence_Tuple(m, g)
	a = m.M
	if k == 0 {
		F = bH
		G = D
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d9 {
		goto ao
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ea
	if ea != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	hy = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(hy)+64))
	if eb == 0 {
		goto br
	}
	hz = m.G1
	hA = m.Env.Py_EnterRecursiveCall(m, hz+12646)
	a = m.M
	if hA != 0 {
		aZ = D
		a0 = k
		goto l
	}
	ec = m.T0[eb].(func(*base.Module, int32, int32, int32) int32)(m, u, k, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ec != 0 {
		a1 = ec
		goto al
	}
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB != 0 {
		aZ = D
		a0 = k
		goto l
	}
	hC = m.G1
	hD = m.G14
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	m.Env.PyErr_SetString(m, hE, hC+45831)
	a = m.M
	aZ = D
	a0 = k
	goto l
ba:
	if j == 0 {
		goto bt
	}
	cv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cv {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cv + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	O = j
bv:
	gO = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[22])))
	gP = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if cz == 0 {
		goto bw
	}
	gQ = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, O, cy)
	a = m.M
	e = gQ
bx:
	X = 323
	if e == 0 {
		dR = X
		goto bh
	}
	cA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cA {
		goto ap
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cB
	if cB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ap:
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 0 < C {
		goto by
	}
	gS = m.Env.PyList_New(m, int32(0))
	a = m.M
	f = gS
d:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	q = 0
	if f == q {
		aA = q
		aB = X
		aC = e
		goto g
	}
	cQ = m.Env.PySequence_Tuple(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cQ
	if cQ == 0 {
		aA = q
		aB = X
		aC = e
		goto g
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cR {
		goto aq
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	cT = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cT
	if cT == 0 {
		au = q
		goto h
	}
	cU = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[6])))
	bv = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[22])))
	gV = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bv, gV)
	a = m.M
	if ao == 0 {
		goto bz
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cV {
		r = ao
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cV + 1
	r = ao
ar:
	gZ = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[23])))
	g0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(g0)+72))
	if cZ == 0 {
		goto bA
	}
	g1 = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, r, cY)
	a = m.M
	h = g1
bB:
	if h != 0 {
		goto bC
	}
	bw = 0
	av = r
	aw = bw
	ax = q
	ay = bw
	az = bw
m:
	ab = av
	ac = aw
	ad = ax
	U = 324
	ae = e
	af = ay
	ag = az
	goto af
bb:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto as
	}
	gI = m.G15
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_GivenExceptionMatches(m, ct, gJ)
	a = m.M
	if gK != 0 {
		goto bD
	}
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cu
	F = cu
	G = 322
	goto b
as:
	bs = Fn484(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bs
	if bs != 0 {
		S = bs
		goto bd
	}
	F = 0
	G = 322
	goto b
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
bt:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw == 0 {
		goto at
	}
	gL = m.G15
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_GivenExceptionMatches(m, cw, gM)
	a = m.M
	if gN != 0 {
		goto bE
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cx
	F = cx
	G = 323
	goto b
at:
	bt = Fn484(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt
	if bt != 0 {
		O = bt
		goto bv
	}
	F = 0
	G = 323
	goto b
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bw:
	gR = m.Env.PyObject_GetAttr(m, O, cy)
	a = m.M
	e = gR
	goto bx
by:
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cC = 6
	if C < cC {
		goto bF
	}
	bu = cC
bG:
	p = m.Env.PyList_New(m, bu)
	a = m.M
	if p == 0 {
		aZ = X
		a0 = e
		goto l
	}
	cD = bu << 2
	if cD == 0 {
		goto bH
	}
	gT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	base.MemoryCopy(m, gT, P, cD)
bH:
	cE = *(*int32)(unsafe.Add(a, uint32(P)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < cF {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF + 1
bI:
	if C == 1 {
		f = p
		goto d
	}
	cG = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < cH {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = cH + 1
bJ:
	if C == 2 {
		f = p
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < cJ {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ + 1
bK:
	if C == 3 {
		f = p
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < cL {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL + 1
bL:
	if C == 4 {
		f = p
		goto d
	}
	cM = *(*int32)(unsafe.Add(a, uint32(P)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < cN {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = cN + 1
bM:
	if C == 5 {
		f = p
		goto d
	}
	cO = *(*int32)(unsafe.Add(a, uint32(P)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < cP {
		f = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP + 1
	f = p
	goto d
bF:
	bu = C
	goto bG
h:
	aY = 0
	av = aY
	aw = aY
	ax = au
	ay = aY
	az = aY
	goto m
bz:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bN
	}
	gW = m.G15
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, cW, gX)
	a = m.M
	if gY == 0 {
		au = q
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	cX = Fn484(m, bv)
	a = m.M
	if cX == 0 {
		au = q
		goto h
	}
	r = cX
	goto ar
bA:
	g2 = m.Env.PyObject_GetAttr(m, r, cY)
	a = m.M
	h = g2
	goto bB
bC:
	c0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c0 {
		goto au
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c1
	if c1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
au:
	c2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[6])))
	bx = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[22])))
	g4 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, g3, bx, g4)
	a = m.M
	if ap == 0 {
		goto bO
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c3 {
		s = ap
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = c3 + 1
	s = ap
av:
	g8 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[24])))
	g9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if c7 == 0 {
		goto bP
	}
	ha = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, s, c6)
	a = m.M
	t = ha
bQ:
	if t != 0 {
		goto bR
	}
	c8 = 0
	av = c8
	aw = s
	ax = q
	ay = c8
	az = h
	goto m
aw:
	bF = 0
	av = bF
	aw = bF
	ax = q
	ay = bF
	az = h
	goto m
bO:
	c4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c4 == 0 {
		goto bS
	}
	g5 = m.G15
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, c4, g6)
	a = m.M
	if g7 == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	c5 = Fn484(m, bx)
	a = m.M
	if c5 == 0 {
		goto aw
	}
	s = c5
	goto av
bP:
	hb = m.Env.PyObject_GetAttr(m, s, c6)
	a = m.M
	t = hb
	goto bQ
bR:
	c9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c9 {
		goto ax
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = da
	if da != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ax:
	hc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hd = m.G21
	if hc == hd {
		goto bT
	}
	df = -2147483648
	Q = 0
	dg = cn
	Y = t
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	he = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[25])))
	if R == 0 {
		dp = Q
		dq = Y
		goto bV
	}
	dh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dh {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = dh + 1
bW:
	aq = m.Env.PyObject_Vectorcall(m, Y, dg, df, R)
	a = m.M
	if Q == 0 {
		goto U
	}
	di = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < di {
		goto U
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dj
	if dj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
U:
	dk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dk {
		goto ay
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dl
	if dl != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ay:
	dm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dm {
		goto az
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dn
	if dn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
az:
	if aq != 0 {
		goto bX
	}
	do = 0
	dp = do
	dq = do
bV:
	dr = 0
	av = dr
	aw = dr
	ax = dp
	ay = dq
	az = h
	goto m
bT:
	by = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(t)+12))
	db = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < db {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = db + 1
bY:
	dc = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dc {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dc + 1
bZ:
	dd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dd {
		goto aA
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = de
	if de != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aA:
	df = 1
	Q = bz
	dg = b + 80
	Y = by
	goto bU
bX:
	hf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hg = m.G21
	if hf == hg {
		goto b0
	}
	Z = 0
	dw = -2147483647
	dx = cn
	ar = h
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	hh = Fn479(m, ar, dx, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hh
	if Z == 0 {
		goto V
	}
	dy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dy {
		goto V
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dz
	if dz != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
V:
	dA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dA {
		goto aB
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dB
	if dB != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aB:
	dC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dC {
		goto aC
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dD
	if dD != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aC:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as != 0 {
		goto b2
	}
	au = 0
	goto h
b0:
	bA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ds {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ds + 1
b3:
	dt = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < dt {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = dt + 1
b4:
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < du {
		goto aD
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dv
	if dv != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aD:
	Z = bB
	dw = 2
	dx = b + 80
	ar = bA
	goto b1
b2:
	hi = m.G1
	bC = 0
	aa = *(*int32)(unsafe.Add(a, uint32(b)+100))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[26])))
	hk = m.Env.PyDict_SetItem(m, aa, hj, as)
	a = m.M
	if hk < bC {
		au = bC
		goto h
	}
	dE = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dE {
		goto aE
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dF
	if dF != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aE:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(hl)+64))
	if dG == 0 {
		goto b5
	}
	hm = m.G1
	hn = m.Env.Py_EnterRecursiveCall(m, hm+12646)
	a = m.M
	if hn != 0 {
		goto W
	}
	bD = m.T0[dG].(func(*base.Module, int32, int32, int32) int32)(m, e, at, aa)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bD == 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bD
	dI = bD
b7:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dJ {
		goto aF
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dK
	if dK != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aF:
	dL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dL {
		goto aG
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dM
	if dM != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dN {
		goto aH
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dO
	if dO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	a2 = b + 104
	a3 = dI
	goto k
b5:
	bE = m.Env.PyObject_Call(m, e, at, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bE
	if bE == 0 {
		aA = bC
		aB = X
		aC = e
		goto g
	}
	dI = bE
	goto b7
W:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dH
	aA = dH
	aB = X
	aC = e
	goto g
b6:
	ho = m.Env.PyErr_Occurred(m)
	a = m.M
	if ho != 0 {
		goto W
	}
	hp = m.G1
	hq = m.G14
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	m.Env.PyErr_SetString(m, hr, hp+45831)
	a = m.M
	goto W
be:
	hv = m.Env.PyObject_GetAttr(m, S, dP)
	a = m.M
	u = hv
	goto bf
bs:
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dU = 6
	if E < dU {
		goto b8
	}
	bG = dU
b9:
	v = m.Env.PyList_New(m, bG)
	a = m.M
	if v == 0 {
		dV = 0
		*(*int32)(unsafe.Add(a, uint32(b)+100)) = dV
		F = dV
		G = D
		goto b
	}
	dW = bG << 2
	if dW == 0 {
		goto ca
	}
	hx = *(*int32)(unsafe.Add(a, uint32(v)+12))
	base.MemoryCopy(m, hx, T, dW)
ca:
	dX = *(*int32)(unsafe.Add(a, uint32(T)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < dY {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = dY + 1
cb:
	if E == 1 {
		g = v
		goto c
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < d0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d0 + 1
cc:
	if E == 2 {
		g = v
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < d2 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = d2 + 1
cd:
	if E == 3 {
		g = v
		goto c
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < d4 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = d4 + 1
ce:
	if E == 4 {
		g = v
		goto c
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(T)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < d6 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = d6 + 1
cf:
	if E == 5 {
		g = v
		goto c
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(T)+20))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < d8 {
		g = v
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = d8 + 1
	g = v
	goto c
b8:
	bG = E
	goto b9
bi:
	hI = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+84))
	if -1 < hJ {
		goto n
	}
	if -1 < eV {
		goto n
	}
	hK = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if hK&1073741824 == 0 {
		goto n
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(H)+87)))
	if hL&64 == 0 {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(V)+172))
	if bK == 0 {
		goto cg
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if eW < 1 {
		I = U
		goto j
	}
	bL = bK + 16
	eX = eW
ch:
	hM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if hM == H {
		goto G
	}
	eY = eX + -1
	if eY == 0 {
		I = U
		goto j
	}
	bL = bL + 4
	eX = eY
	goto ch
n:
	hO = m.Env.PyErr_GivenExceptionMatches(m, V, H)
	a = m.M
	bN = hO
	goto ag
cg:
	bM = V
ci:
	if bM == 0 {
		goto cj
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bM)+128))
	if eZ != H {
		bM = eZ
		goto ci
	}
	goto G
cj:
	hN = m.G18
	bN = base.B2i32(H == hN)
	goto ag
bk:
	e3 = 0
	e4 = m.Env.PyObject_Str(m, c)
	a = m.M
	if e4 == e3 {
		w = e3
		goto f
	}
	W = e4
	goto ah
bl:
	e5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e5 {
		goto aI
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e6
	if e6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aI:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	hT = m.G24
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	aF = Fn479(m, hU, b+84, -2147483647)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e8 {
		goto aJ
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e9
	if e9 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aJ:
	if aF == 0 {
		w = e7
		goto f
	}
	aG = 0
	Fn514(m, aF, aG, aG, ah)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fa {
		w = aG
		goto f
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fb
	if fb != 0 {
		w = aG
		goto f
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	w = aG
	goto f
bn:
	bO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fj {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fj + 1
ck:
	aI = *(*int32)(unsafe.Add(a, uint32(x)+20))
	if aI != 0 {
		goto cl
	}
	bP = 0
aK:
	aJ = bP
	aK = bO
	fm = x
	goto bo
cl:
	fk = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fk {
		bP = aI
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fk + 1
	bP = aI
	goto aK
a4:
	fL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fL {
		goto aL
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fM
	if fM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aL:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	h1 = m.G24
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	ak = Fn479(m, h2, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	fN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fN {
		goto aM
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fO
	if fO != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aM:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bS
	h3 = m.G5
	if ak == bS {
		y = bS
		z = bR
		A = h3
		B = fJ
		goto a
	}
	be = 0
	Fn514(m, ak, be, be, be)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fP {
		goto aN
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fQ
	if fQ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	h4 = m.G5
	bT = h4
	bU = be
	bV = 318
	goto ad
}
func Fn4107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, fG, b, c, fH, fI, bY, a5, fJ, fK, fL, fM, fN, fO, bZ, a6 int32
	var fP, b0, fQ, fR, F, b1, b2, b3, b4, fS, fT, fU, b5, a7, a8, b6 int32
	var fV, fW, b7, a9, fX, b8, fY, fZ, q, f0, f1, f2, f3, b9, ca, R int32
	var i, S, cb, ah, T, ai, aj, ak, f4, f5, f6, cc, cd, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, cn, f7, co, f8, cp, f9, cq, d, cr, ga int32
	var gb, gc, cs, gd, ge, j, gf, gg, l, gh, gi, r, gj, gk, v, gl int32
	var gm, gn, gp, gq, gr, gs, gt, ct, cu, cv, cw, cx, cy, cz, cA, ba int32
	var gu, gv, w, gw, gx, cB, cC, cD, cE, cF, cG, cH, cI, bb, bc, cJ int32
	var cK, cL, cM, bd, al, cN, cO, gy, n, cP, cQ, gz, gA, gB, gC, cR int32
	var cS, cT, cU, cV, U, cW, be, gD, gE, x, gF, gG, bf, bg, cX, cY int32
	var cZ, c0, am, bh, c1, c2, gH, an, c3, c4, c5, gI, gJ, aF, aG, c6 int32
	var c7, c8, c9, V, da, bi, gK, gL, y, gM, db, gN, dc, gO, gP, W int32
	var dd, de, gQ, gR, df, aH, dg, dh, di, dj, gS, gT, gU, aI, ao, ap int32
	var aJ, aK, aL, aM, aN, aO, aP, aq, ar, as, at, au, av, bj, bk, dk int32
	var dl, G, gV, gW, gX, gY, gZ, g0, g1, X, dm, dn, do, bl, g2, dp int32
	var bm, bn, bo, aw, s, dq, dr, ds, dt, g3, g4, g5, g6, g7, bp, du int32
	var dv, g8, bq, g9, ha, dw, hb, hc, hd, he, Y, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, hf, dI, hg, br, hh, dJ, hi, hj, t, dK int32
	var hk, hl, hm, hn, dL, bs, dM, dN, dO, z, bt, ho, dP, hp, hq, hr int32
	var hs, ht, hu, hv, hw, hx, hy, hz, hA, Z, H, I, bu, hB, dQ, hC int32
	var hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, ax, A, hO, hP, dR int32
	var hQ, hR, dS, dT, dU, dV, dW, aa, dX, dY, dZ, d0, d1, d2, hS, hT int32
	var hU, hV, d3, d4, hW, d5, bv, hX, d6, hY, hZ, e, d7, J, bw, h0 int32
	var d8, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, ay, ab, id int32
	var ie, ac, d9, ea, ig, eb, ih, K, ec, ii, ij, u, ed, ee, ef, eg int32
	var eh, ei, ej, ek, el, em, az, aA, ik, en, eo, L, il, ep, eq, im int32
	var in, er, ad, io, es, et, N, eu, ev, ew, aQ, ip, ex, O, iq, aR int32
	var bx, ey, ez, eA, eB, ae, aB, eC, eD, by, bz, eE, eF, eG, eH, eI int32
	var eJ, eK, eL, bA, P, ir, eM, bB, eN, bC, eO, is, it, eP, eQ, eR int32
	var eS, bD, Q, iu, eT, bE, eU, bF, eV, iv, eW, eX, eY, iw, eZ, ix int32
	var aS, e0, e1, iy, iz, iA, bG, bH, e2, e3, bI, e4, aT, aU, B, C int32
	var D, E, aV, e5, e6, aW, aX, aY, aZ, e7, e8, o, p, f, a0, e9 int32
	var fa, fb, fc, a1, fd, fe, iB, ff, fg, iC, g, iD, h, iE, iF, iG int32
	var iH, fh, iI, fi, bJ, fj, bK, bL, fk, fl, bM, fm, iJ, aC, fn, bN int32
	var bO, fo, iK, fp, bP, af, iL, iM, iN, a2, bQ, fq, bR, fr, iO, fs int32
	var bS, ft, iP, fu, aD, bT, iQ, bU, a3, fv, fw, a4, fx, fy, fz, iR int32
	var iS, ag, aE, fA, fB, iT, iU, fC, fD, fE, fF, bV, bW int32
	var bX int64
	k = 0
	fG = m.G0
	b = fG - 96
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch fH {
	case 0:
		goto aM
	case 1:
		goto aN
	default:
		bW = k
	}
N:
	m.G0 = b + 96
	return bW
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4028(m, l0)
	a = m.M
	bW = bV
	goto N
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a0 == 0 {
		goto o
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e9 {
		goto o
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fa
	if fa != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	fb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fb {
		goto p
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fc
	if fc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a1 == 0 {
		goto q
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fd {
		goto q
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fe
	if fe != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
q:
	iB = *(*int32)(unsafe.Add(a, uint32(o)+88))
	if iB == 0 {
		goto aO
	}
	ff = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+88))
	if fg != 0 {
		goto aP
	}
	g = 0
aQ:
	iD = m.G25
	h = *(*int32)(unsafe.Add(a, uint32(iD)))
	if g == h {
		goto aR
	}
	iE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+84))
	if -1 < iF {
		goto r
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if iG&64 == 0 {
		goto r
	}
	iH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(iH)+84))
	if -1 < fh {
		goto O
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if iI&64 == 0 {
		goto O
	}
	fi = 1
	if g == h {
		aC = fi
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bJ == 0 {
		goto aS
	}
	fj = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	if 1 <= fj {
		goto aT
	}
	fn = 0
aU:
	bU = fn
P:
	if bU == 0 {
		goto d
	}
aR:
	Fn4109(m, ff, b+16, b+92, b+88)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a3 == 0 {
		goto s
	}
	fv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fv {
		goto s
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fw
	if fw != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if a4 == 0 {
		goto t
	}
	fx = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fx {
		goto t
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fy
	if fy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
t:
	fz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = fz + 42710
	iR = m.G6
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	ag = m.Env.PyObject_CallFunction(m, iS, fz+24961, b)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ag != 0 {
		goto aV
	}
	if aE == 0 {
		goto d
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fA {
		goto d
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fB
	if fB == 0 {
		fE = aE
		goto Q
	}
d:
	fF = m.G1
	Fn4018(m, fF+42867, p, fF+2956)
	a = m.M
aO:
	bV = 0
	goto n
R:
	e7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e7 {
		o = aW
		p = aY
		f = aZ
		goto a
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e8
	if e8 != 0 {
		o = aW
		p = aY
		f = aZ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	o = aW
	p = aY
	f = aZ
	goto a
c:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aV == 0 {
		goto u
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e5 {
		goto u
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e6
	if e6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
u:
	if C == 0 {
		o = B
		p = D
		f = E
		goto a
	}
	aW = B
	aX = C
	aY = D
	aZ = E
	goto R
j:
	B = l1
	C = 0
	D = aT
	E = aU
	goto c
v:
	e4 = 0
	B = l1
	C = e4
	D = bI
	E = e4
	goto c
w:
	io = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(u)+4))
	et = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[27])))
	N = m.Env.X_PyType_Lookup(m, es, et)
	a = m.M
	if N == 0 {
		goto aW
	}
	eu = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+136))
	if ev != 0 {
		goto aX
	}
	ew = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ew {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ew + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	ex = eu
	O = N
aZ:
	iq = m.G21
	if ex == iq {
		goto a0
	}
	ae = 0
	aB = O
	eC = b + 20
	eD = -2147483648
a1:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	bz = Fn4012(m, aB, eC, eD, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bz
	if ae == by {
		goto x
	}
	eE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eE {
		goto x
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eF
	if eF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
x:
	eG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eG {
		goto S
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eH
	if eH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
S:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eI
	if bz == eI {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eJ {
		goto T
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eK
	if eK != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	eL = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bA = eL
a2:
	P = *(*int32)(unsafe.Add(a, uint32(bA)))
	if P == 0 {
		goto a3
	}
	ir = m.G5
	if P != ir {
		goto a4
	}
a3:
	eM = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if eM != 0 {
		bA = eM
		goto a2
	}
	bB = 0
	eP = bB
	eQ = eL
	eR = bB
	eS = bB
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bD = eQ
a6:
	Q = *(*int32)(unsafe.Add(a, uint32(bD)))
	if Q == 0 {
		goto a7
	}
	iu = m.G5
	if Q != iu {
		goto a8
	}
a7:
	eT = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if eT != 0 {
		bD = eT
		goto a6
	}
	bE = 0
	eW = bE
	eX = bE
	eY = bE
a9:
	iw = m.G5
	eZ = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < eZ {
		goto ba
	}
	ix = m.G5
	*(*int32)(unsafe.Add(a, uint32(ix))) = eZ + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eY
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eX
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = eW
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = eS
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eP
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = eR
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ad
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aS == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e0 {
		goto z
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e1
	if e1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	iy = m.G5
	bW = iy
	goto N
U:
	bI = 221
	goto v
bb:
	ik = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[28])))
	L = m.Env.X_PyType_Lookup(m, en, eo)
	a = m.M
	if L == 0 {
		goto bc
	}
	il = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(il)+136))
	if ep != 0 {
		goto bd
	}
	eq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eq {
		ad = L
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = eq + 1
	ad = L
	goto w
f:
	B = l1
	C = az
	D = aA
	E = 0
	goto c
V:
	hW = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[29])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hX = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if d6 == 0 {
		goto be
	}
	hY = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, bv, d5)
	a = m.M
	e = hY
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	if e != 0 {
		goto bg
	}
	o = l1
	p = 221
	f = a8
	goto a
W:
	dF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dF {
		goto X
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dG
	if dG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dE
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dH
	hf = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[30])))
	hg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	br = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(br)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hh)+72))
	if dJ == dH {
		goto bh
	}
	hi = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, br, dI)
	a = m.M
	t = hi
bi:
	dK = 0
	if t != 0 {
		goto bj
	}
	az = dK
	aA = 219
	goto f
aN:
	R = *(*int32)(unsafe.Add(a, uint32(c)+44))
	i = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bX = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bX
	S = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cb
	ah = *(*int32)(unsafe.Add(a, uint32(c)+56))
	T = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = bX
	ai = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = bX
	if l2 != 0 {
		goto bk
	}
	ak = 0
	Fn4002(m, ak)
	a = m.M
	Fn4002(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	Fn4002(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ak
	f4 = m.G15
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = Fn4108(m, l1, f5)
	a = m.M
	if f6 != 0 {
		goto bl
	}
	X = l1
	dm = 0
	dn = cb
	do = 228
bm:
	Fn4112(m, X, ah, aj, ai)
	a = m.M
	Fn4002(m, dm)
	a = m.M
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	Fn4002(m, dn)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn4002(m, g2)
	a = m.M
	dp = m.G1
	Fn4018(m, dp+42844, do, dp+2956)
	a = m.M
	Fn4109(m, X, b+84, b+68, b+64)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bo
	aw = m.Env.PyTuple_FromArray(m, b+16, int32(3))
	a = m.M
	if aw == bl {
		goto A
	}
	s = Fn4051(m, i, aw, 0)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dq {
		goto Y
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dr
	if dr != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	ds = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ds {
		goto Z
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dt
	if dt != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
Z:
	if s == 0 {
		goto A
	}
	g3 = m.G12
	if s == g3 {
		goto aa
	}
	g4 = m.G11
	if s == g4 {
		goto aa
	}
	g5 = m.G5
	if s != g5 {
		goto bn
	}
aa:
	g6 = m.G12
	bp = base.B2i32(s == g6)
bo:
	du = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < du {
		goto ab
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dv
	if dv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	if bp < 0 {
		goto A
	}
	if bp != 0 {
		goto bp
	}
	g8 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4040(m, g8, bm, bn, bo)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
A:
	Fn4112(m, X, R, S, T)
	a = m.M
	B = X
	C = 0
	D = 221
	E = bl
	goto c
aM:
	fI = m.G5
	if l2 == fI {
		goto bq
	}
	bY = 208
	a5 = 0
	if l2 == a5 {
		aT = bY
		aU = a5
		goto j
	}
	fJ = m.G1
	fK = m.G10
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	m.Env.PyErr_SetString(m, fL, fJ+32934)
	a = m.M
	aT = bY
	aU = a5
	goto j
bq:
	fM = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[31])))
	if fN == 0 {
		goto ac
	}
	fO = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[29])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fP = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if b0 == 0 {
		goto br
	}
	fQ = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, a6, bZ)
	a = m.M
	F = fQ
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	b1 = 215
	if F != 0 {
		goto bt
	}
	o = l1
	p = b1
	f = 0
	goto a
ac:
	a7 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	a8 = 0
	if a7 != 0 {
		goto bu
	}
	o = l1
	p = 216
	f = a8
	goto a
br:
	fR = m.Env.PyObject_GetAttr(m, a6, bZ)
	a = m.M
	F = fR
	goto bs
bt:
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b2 {
		goto ad
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b3
	if b3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ad:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b4
	fS = m.G5
	if F != fS {
		goto ac
	}
	fT = m.G51
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	b5 = 0
	Fn4050(m, fU, b5, b5)
	a = m.M
	o = l1
	p = b1
	f = b4
	goto a
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a7
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fV = m.G5
	if b6 == fV {
		goto V
	}
	fW = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[32])))
	a9 = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if b8 == 0 {
		goto bv
	}
	fY = m.T0[b8].(func(*base.Module, int32, int32) int32)(m, a9, b7)
	a = m.M
	q = fY
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	if q != 0 {
		goto bx
	}
	o = l1
	p = 218
	f = a8
	goto a
bv:
	fZ = m.Env.PyObject_GetAttr(m, a9, b7)
	a = m.M
	q = fZ
	goto bw
bx:
	f0 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f2 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[32])))
	f3 = m.Env.PyObject_GetOptionalAttr(m, f1, f2, b+16)
	a = m.M
	if f3 != 0 {
		goto by
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b9 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = b9 + 1
bz:
	dE = q
	goto W
by:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ca != 0 {
		dE = ca
		goto W
	}
	bI = 218
	goto v
g:
	dB = m.G5
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < dC {
		bV = dB
		goto n
	}
	dD = m.G5
	*(*int32)(unsafe.Add(a, uint32(dD))) = dC + 1
	bV = dD
	goto n
bp:
	Fn4002(m, bm)
	a = m.M
	Fn4002(m, bn)
	a = m.M
	Fn4002(m, bo)
	a = m.M
	Fn4112(m, X, R, S, T)
	a = m.M
	goto g
B:
	dx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dx {
		goto ae
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dy
	if dy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	if Y == 0 {
		goto U
	}
	dz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dz {
		goto g
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dA
	if dA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto g
bA:
	g9 = m.G1
	ha = m.Env.Py_EnterRecursiveCall(m, g9+12646)
	a = m.M
	if ha != 0 {
		goto af
	}
	dw = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, i, co, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dw != 0 {
		Y = dw
		goto B
	}
	hb = m.Env.PyErr_Occurred(m)
	a = m.M
	if hb != 0 {
		goto af
	}
	hc = m.G1
	hd = m.G14
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	m.Env.PyErr_SetString(m, he, hc+45831)
	a = m.M
af:
	Y = 0
	goto B
bl:
	cq = m.G1
	Fn4018(m, cq+42844, 228, cq+2956)
	a = m.M
	Fn4109(m, l1, b+64, b+68, b+84)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cr + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gc = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[33])))
	cs = Fn4110(m, gb, gc)
	a = m.M
	if 0 <= cs {
		goto bC
	}
	ao = d
	ap = 230
k:
	aJ = 0
	aK = ao
	aL = ap
C:
	aM = aJ
	aN = aK
	aO = aL
	aP = 0
D:
	aq = aM
	ar = aN
	as = aO
	at = aP
	au = 0
l:
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bj
	Fn4002(m, aq)
	a = m.M
	Fn4002(m, bj)
	a = m.M
	Fn4002(m, bj)
	a = m.M
	Fn4002(m, au)
	a = m.M
	Fn4002(m, at)
	a = m.M
	Fn4111(m, av, b+48, b+44, b+40)
	a = m.M
	Fn4109(m, av, b+60, b+56, b+52)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dk {
		goto ag
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = dl
	if dl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
ag:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	gV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn4112(m, av, gV, gW, gX)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4040(m, av, gY, gZ, g0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	X = av
	dm = g1
	dn = ar
	do = as
	goto bm
bk:
	if ah == 0 {
		goto E
	}
	cc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cc {
		goto E
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cd
	if cd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
E:
	if aj == 0 {
		goto F
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ce {
		goto F
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cf
	if cf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	if ai == 0 {
		goto G
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cg {
		goto G
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ch
	if ch != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
G:
	if R == 0 {
		goto H
	}
	ci = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ci {
		goto H
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cj
	if cj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
H:
	if S == 0 {
		goto I
	}
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ck {
		goto I
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cl
	if cl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	if T == 0 {
		goto J
	}
	cm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cm {
		goto J
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cn
	if cn != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	if i == 0 {
		goto g
	}
	f7 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[34])))
	f8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(f8)+64))
	if cp != 0 {
		goto bA
	}
	f9 = m.Env.PyObject_Call(m, i, co, int32(0))
	a = m.M
	Y = f9
	goto B
bC:
	if cs != 0 {
		goto ah
	}
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[35])))
	j = Fn4011(m, ge)
	a = m.M
	if j != 0 {
		goto bD
	}
	ao = d
	ap = 234
	goto k
b:
	gS = m.Env.PyThreadState_Get(m)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn4040(m, gS, gT, d, gU)
	a = m.M
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	ao = aI
	ap = 244
	goto k
ah:
	U = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cW {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cW + 1
bE:
	be = 242
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[36])))
	x = Fn4011(m, gE)
	a = m.M
	if x == 0 {
		aJ = U
		aK = d
		aL = be
		goto C
	}
	gF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gG = m.G21
	if gF == gG {
		goto bF
	}
	am = x
	bh = 0
	c1 = b + 20
	c2 = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bh
	gH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gH
	an = Fn4012(m, am, c1, c2, 0)
	a = m.M
	Fn4002(m, bh)
	a = m.M
	c3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c3 {
		goto ai
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c4
	if c4 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ai:
	if an == 0 {
		aJ = U
		aK = d
		aL = be
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	c5 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = an
	aF = 0
	aG = m.Env.PyObject_VectorcallMethod(m, gJ, b+16, int32(-2147483645), aF)
	a = m.M
	Fn4002(m, U)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c6 {
		goto aj
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c7
	if c7 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aj:
	if aG != 0 {
		goto bH
	}
	aM = 0
	aN = d
	aO = be
	aP = aF
	goto D
bD:
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[39])))
	l = Fn4011(m, gg)
	a = m.M
	if l == 0 {
		aM = 0
		aN = d
		aO = 235
		aP = j
		goto D
	}
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[40])))
	r = Fn4011(m, gi)
	a = m.M
	if r == 0 {
		aq = 0
		ar = d
		as = 236
		at = j
		au = l
		goto l
	}
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[41])))
	v = Fn4011(m, gk)
	a = m.M
	if v == 0 {
		aq = r
		ar = d
		as = 237
		at = j
		au = l
		goto l
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gm = m.Env.PyObject_IsInstance(m, gl, j)
	a = m.M
	if gm != 0 {
		goto K
	}
	gn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gp = m.Env.PyObject_IsInstance(m, gn, l)
	a = m.M
	if gp != 0 {
		goto K
	}
	gq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gr = m.Env.PyObject_IsInstance(m, gq, r)
	a = m.M
	if gr != 0 {
		goto K
	}
	gs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gt = m.Env.PyObject_IsInstance(m, gs, v)
	a = m.M
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ct {
		goto ak
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cu
	if cu != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	cv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cv {
		goto al
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cw
	if cw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	cx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cx {
		goto am
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cy
	if cy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
am:
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cz {
		goto an
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	if cA != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
an:
	if gt != 0 {
		goto b
	}
	ba = 240
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[42])))
	w = Fn4011(m, gv)
	a = m.M
	if w == 0 {
		ao = d
		ap = ba
		goto k
	}
	gw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gx = m.G21
	if gw == gx {
		goto bI
	}
	bd = 0
	al = w
	cN = -2147483647
	cO = b + 20
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	gy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gy
	n = Fn4012(m, al, cO, cN, 0)
	a = m.M
	Fn4002(m, bd)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cP {
		goto ao
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cQ
	if cQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ao:
	if n == 0 {
		ao = d
		ap = ba
		goto k
	}
	gz = m.G12
	if n == gz {
		goto ap
	}
	gA = m.G11
	if n == gA {
		goto ap
	}
	gB = m.G5
	if n != gB {
		goto bK
	}
ap:
	gC = m.G12
	cT = base.B2i32(n == gC)
bL:
	cU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cU {
		goto aq
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cV
	if cV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aq:
	if cT != 0 {
		goto b
	}
	goto ah
bI:
	bb = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cJ {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cJ + 1
bM:
	cK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cK {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cK + 1
bN:
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto ar
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ar:
	bd = bc
	al = bb
	cN = 2
	cO = b + 16
	goto bJ
K:
	cB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cB {
		goto as
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cC
	if cC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
as:
	cD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cD {
		goto at
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cE
	if cE != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
at:
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cF {
		goto au
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cG
	if cG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
au:
	cH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cH {
		goto b
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cI
	if cI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
bK:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cS < cR {
		aM = cR
		aN = d
		aO = ba
		aP = n
		goto D
	}
	cT = cS
	goto bL
bF:
	bf = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cX {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cX + 1
bO:
	cY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cY {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cY + 1
bP:
	cZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cZ {
		goto av
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c0
	if c0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
av:
	am = bf
	bh = bg
	c1 = b + 16
	c2 = 2
	goto bG
bH:
	c8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c8 {
		goto aw
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = c9
	if c9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aw:
	V = *(*int32)(unsafe.Add(a, uint32(c)+36))
	da = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < da {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = da + 1
bQ:
	bi = 243
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[43])))
	y = Fn4011(m, gL)
	a = m.M
	if y == 0 {
		aq = 0
		ar = d
		as = bi
		at = aF
		au = V
		goto l
	}
	gM = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[44])))
	gN = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gN)+72))
	if dc == 0 {
		goto bR
	}
	gO = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, y, db)
	a = m.M
	W = gO
bS:
	if W == 0 {
		aq = y
		ar = d
		as = bi
		at = aF
		au = V
		goto l
	}
	dd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dd {
		goto ax
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = de
	if de != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	df = 0
	aH = m.Env.PyObject_VectorcallMethod(m, gR, b+16, int32(-2147483646), df)
	a = m.M
	Fn4002(m, V)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dg {
		goto ay
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dh
	if dh != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	if aH == 0 {
		aJ = df
		aK = d
		aL = bi
		goto C
	}
	di = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < di {
		goto b
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dj
	if dj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto b
bR:
	gP = m.Env.PyObject_GetAttr(m, y, db)
	a = m.M
	W = gP
	goto bS
bn:
	g7 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	bp = g7
	goto bo
bh:
	hj = m.Env.PyObject_GetAttr(m, br, dI)
	a = m.M
	t = hj
	goto bi
bj:
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hm = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[30])))
	hn = m.Env.PyObject_GetOptionalAttr(m, hl, hm, b+16)
	a = m.M
	if hn != 0 {
		goto bT
	}
	dL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dL {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dL + 1
bU:
	dM = t
bV:
	dN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dN {
		goto az
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dO
	if dO != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dM
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ho = m.G20
	if bt != ho {
		goto bW
	}
	dP = *(*int32)(unsafe.Add(a, uint32(z)))
	if dP < 1073741824 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	H = z
bY:
	I = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(I)+4))
	hB = m.G20
	if bu != hB {
		goto bZ
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dQ {
		A = I
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dQ + 1
	hC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ax = hC
L:
	if ax != 0 {
		A = ax
		goto aA
	}
	az = dK
	aA = 220
	goto f
bT:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	if bs != 0 {
		dM = bs
		goto bV
	}
	aW = l1
	aX = t
	aY = 219
	aZ = 0
	goto R
m:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	if Z != 0 {
		H = Z
		goto bY
	}
	o = l1
	p = 220
	f = 0
	goto a
bW:
	hq = m.G34
	if bt != hq {
		goto b0
	}
	hr = m.G34
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+44))
	ht = m.T0[hs].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	Z = ht
	goto m
bX:
	*(*int32)(unsafe.Add(a, uint32(z))) = dP + 1
	hp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Z = hp
	goto m
b0:
	hu = m.G33
	if bt == hu {
		hv = m.G33
		hw = *(*int32)(unsafe.Add(a, uint32(hv)+44))
		hx = m.T0[hw].(func(*base.Module, int32) int32)(m, z)
		a = m.M
		Z = hx
		goto m
	}
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[46])))
	hA = m.Env.PyObject_Format(m, z, hz)
	a = m.M
	Z = hA
	goto m
aA:
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hP
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	dR = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	hQ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(A)+16))
	dT = 25
	dU = 31
	dV = 2
	dW = 7
	aa = Fn4102(m, b+72, hQ+hR+1, dS<<(uint(dT)%32)>>(uint(dU)%32)+int32(uint32(dS)>>(uint(dV)%32))&dW|(dR<<(uint(dT)%32)>>(uint(dU)%32)+int32(uint32(dR)>>(uint(dV)%32))&dW))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	dX = 220
	if aa != 0 {
		goto b1
	}
	B = l1
	C = A
	D = dX
	E = 0
	goto c
bZ:
	hD = m.G34
	if bu == hD {
		hE = m.G34
		hF = *(*int32)(unsafe.Add(a, uint32(hE)+44))
		hG = m.T0[hF].(func(*base.Module, int32) int32)(m, I)
		a = m.M
		ax = hG
		goto L
	}
	hH = m.G33
	if bu == hH {
		hI = m.G33
		hJ = *(*int32)(unsafe.Add(a, uint32(hI)+44))
		hK = m.T0[hJ].(func(*base.Module, int32) int32)(m, I)
		a = m.M
		ax = hK
		goto L
	}
	hL = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[46])))
	hN = m.Env.PyObject_Format(m, I, hM)
	a = m.M
	ax = hN
	goto L
b1:
	dY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dY {
		goto aB
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dZ
	if dZ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aB:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d1 {
		goto aC
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d2
	if d2 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aC:
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hU = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[48])))
	hV = m.Env.PyDict_SetItem(m, hT, hU, aa)
	a = m.M
	if hV < 0 {
		az = d0
		aA = dX
		goto f
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d3 {
		goto aD
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d4
	if d4 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto V
be:
	hZ = m.Env.PyObject_GetAttr(m, bv, d5)
	a = m.M
	e = hZ
	goto bf
bg:
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d7 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d7 + 1
b2:
	J = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bw = *(*int32)(unsafe.Add(a, uint32(J)+4))
	h0 = m.G20
	if bw != h0 {
		goto b3
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d8 {
		ab = J
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = d8 + 1
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ay = h1
M:
	if ay != 0 {
		ab = ay
		goto aE
	}
	az = e
	aA = 222
	goto f
aE:
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[49])))
	ac = m.Env.PyUnicode_Concat(m, ie, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	if ac != 0 {
		goto b4
	}
	B = l1
	C = e
	D = 222
	E = ab
	goto c
b3:
	h2 = m.G34
	if bw == h2 {
		h3 = m.G34
		h4 = *(*int32)(unsafe.Add(a, uint32(h3)+44))
		h5 = m.T0[h4].(func(*base.Module, int32) int32)(m, J)
		a = m.M
		ay = h5
		goto M
	}
	h6 = m.G33
	if bw == h6 {
		h7 = m.G33
		h8 = *(*int32)(unsafe.Add(a, uint32(h7)+44))
		h9 = m.T0[h8].(func(*base.Module, int32) int32)(m, J)
		a = m.M
		ay = h9
		goto M
	}
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[46])))
	ic = m.Env.PyObject_Format(m, J, ib)
	a = m.M
	ay = ic
	goto M
b4:
	d9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d9 {
		goto aF
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ea
	if ea != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	ig = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ig
	eb = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eb
	ih = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[50])))
	if K == 0 {
		em = e
		goto b5
	}
	ec = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ec {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ec + 1
b6:
	ii = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[51])))
	u = m.Env.PyObject_VectorcallMethod(m, ij, b+16, int32(-2147483646), K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	ed = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ed {
		goto aG
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ee
	if ee != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aG:
	ef = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ef {
		goto aH
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eg
	if eg != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eh {
		goto aI
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ei
	if ei != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aI:
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ej {
		goto aJ
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ek
	if ek != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aJ:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = el
	if u != 0 {
		goto bb
	}
	em = el
b5:
	az = em
	aA = 221
	goto f
bd:
	er = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, L, u, en)
	a = m.M
	if er != 0 {
		ad = er
		goto w
	}
	goto U
bc:
	im = m.G4
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	m.Env.PyErr_SetObject(m, in, eo)
	a = m.M
	bI = 221
	goto v
y:
	bG = 221
	bH = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e2 {
		aT = bG
		aU = bH
		goto j
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e3
	if e3 != 0 {
		aT = bG
		aU = bH
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	B = l1
	C = 0
	D = bG
	E = bH
	goto c
aW:
	iz = m.G4
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	m.Env.PyErr_SetObject(m, iA, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	goto y
aX:
	aQ = m.T0[ev].(func(*base.Module, int32, int32, int32) int32)(m, N, u, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	if aQ == 0 {
		goto y
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	ex = ip
	O = aQ
	goto aZ
a0:
	aR = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ey = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ey {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ey + 1
b7:
	ez = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ez {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ez + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aR
	eA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eA {
		goto aK
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eB
	if eB != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aK:
	ae = bx
	aB = aR
	eC = b + 16
	eD = 1
	goto a1
a4:
	eN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eN {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eN + 1
b9:
	bC = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eO {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eO + 1
ca:
	is = m.Env.PyException_GetTraceback(m, P)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	eP = P
	eQ = it
	eR = bC
	eS = is
	goto a5
a8:
	eU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eU {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = eU + 1
cb:
	bF = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eV {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eV + 1
cc:
	iv = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	eW = bF
	eX = Q
	eY = iv
	goto a9
aP:
	iC = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	g = iC
	goto aQ
r:
	iQ = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	bU = iQ
	goto P
O:
	if fh&67108864 == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= bN {
		goto cd
	}
	bT = 0
aL:
	bU = bT
	goto P
e:
	fn = aC
	goto aU
aS:
	bM = g
ce:
	if bM == 0 {
		goto cf
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bM)+128))
	if fm != h {
		bM = fm
		goto ce
	}
	aC = fi
	goto e
aT:
	bK = bJ + 16
	bL = fj + -1
cg:
	fk = *(*int32)(unsafe.Add(a, uint32(bK)))
	fl = base.B2i32(fk == h)
	if fk == h {
		aC = fl
		goto e
	}
	if bL != 0 {
		bK = bK + 4
		bL = bL + -1
		goto cg
	}
	aC = fl
	goto e
cf:
	iJ = m.G18
	aC = base.B2i32(h == iJ)
	goto e
cd:
	bO = h + 16
	fo = bN
ch:
	iK = *(*int32)(unsafe.Add(a, uint32(bO)))
	if g == iK {
		goto ci
	}
	fp = fo + -1
	if fp != 0 {
		bO = bO + 4
		fo = fp
		goto ch
	}
	bP = 0
cj:
	af = *(*int32)(unsafe.Add(a, uint32(h+16+bP<<2)))
	iL = *(*int32)(unsafe.Add(a, uint32(af)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+84))
	if -1 < iM {
		goto h
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(af)+87)))
	if iN&64 == 0 {
		goto h
	}
	a2 = 1
	if g == af {
		aD = a2
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if bQ == 0 {
		goto ck
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if fq < 1 {
		goto h
	}
	bR = bQ + 16
	fr = fq
cl:
	iO = *(*int32)(unsafe.Add(a, uint32(bR)))
	if iO == af {
		aD = a2
		goto i
	}
	fs = fr + -1
	if fs == 0 {
		goto h
	}
	bR = bR + 4
	fr = fs
	goto cl
ci:
	bT = 1
	goto aL
i:
	bT = aD
	goto aL
cm:
	aD = 0
	goto i
h:
	fu = bP + 1
	if fu != bN {
		bP = fu
		goto cj
	}
	goto cm
ck:
	bS = g
cn:
	if bS == 0 {
		goto co
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bS)+128))
	if ft != af {
		bS = ft
		goto cn
	}
	aD = a2
	goto i
co:
	iP = m.G18
	if af == iP {
		aD = a2
		goto i
	}
	goto h
Q:
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
	goto d
aV:
	m.Env.PyException_SetCause(m, ag, aE)
	a = m.M
	iT = m.G6
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	m.Env.PyErr_SetObject(m, iU, ag)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fC {
		goto d
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fD
	if fD != 0 {
		goto d
	}
	fE = ag
	goto Q
}
func Fn5078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b, E, au, n, F, v, G, w, H, av, aw, x, I, y, J int32
	var o, ax, ay, az, aA, aB, K, z, A, L, aC, N, O, B, f, g int32
	var aD, aE, aF, aG, P, c, Q, aH, R, aI, C, aJ, i, S, T, aK int32
	var aL, aM, U, d, aN, V, aO, W, aP, aQ, h, X, Y, aR, aS, Z int32
	var aa, ab, ac, ad, j, ae, af, ag, ah, ai, D, aj, p, q, ak, al int32
	var e, r, am, an, k, s, aT, aU, aV, t, ao, ap, u, aq, ar, as int32
	var l int32
	var aW int64
	_, _ = az, aV
	at = m.G0
	b = at - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	E = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	aW = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aW
	if l3 == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto i
	}
	F = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto j
	case 2:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 69088
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 24961
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, o+94797, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u == 0 {
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto g
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	as = m.G1
	Fn4859(m, as+68884, 1043, as+1878)
	a = m.M
	l = 0
d:
	m.G0 = b + 80
	return l
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 69088
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 24961
	aT = m.G10
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, s+94797, b+32)
	a = m.M
	goto b
v:
	k = f + 2
	goto a
w:
	k = f + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Q + 1
x:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	R = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[54])))
	C = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[55])))
	aJ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, aI, C, aJ)
	a = m.M
	if i == 0 {
		goto y
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		d = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
	d = i
k:
	aN = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[56])))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	W = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	if W == 0 {
		goto z
	}
	aP = m.T0[W].(func(*base.Module, int32, int32) int32)(m, d, V)
	a = m.M
	h = aP
A:
	if h == 0 {
		j = d
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto m
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Z = m.Env.PyObject_VectorcallMethod(m, aS, b+64, int32(-2147483645), int32(0))
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if Z != 0 {
		p = c
		q = Z
		goto B
	}
f:
	ai = m.G1
	Fn4859(m, ai+68884, 1045, ai+1878)
	a = m.M
	D = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aj == D {
		e = D
		goto h
	}
	p = aj
	q = D
B:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		e = q
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = al
	if al != 0 {
		e = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = q
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		l = e
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		l = e
		goto d
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		l = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = e
	goto d
p:
	K = (2 - l2) & 3
	if K == 0 {
		B = l2
		goto C
	}
	z = l2
	A = b + 56 + l2<<2
	L = K
D:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if aC == 0 {
		k = z
		goto a
	}
	N = z + 1
	O = L + -1
	if O != 0 {
		z = N
		A = A + 4
		L = O
		goto D
	}
	B = N
C:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = B
	g = b + 56 + B<<2
E:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if aD == 0 {
		k = f
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aE != 0 {
		goto F
	}
	k = f + 1
	goto a
s:
	aA = m.G1
	aB = Fn4959(m, l3, F, b+64, b+56, l2, n, aA+69088)
	a = m.M
	if aB < 0 {
		goto b
	}
	goto p
i:
	if l2 != 2 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	goto e
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < H {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = H + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	av = m.G1
	aw = Fn4959(m, l3, F, b+64, b+56, l2, n, av+69088)
	a = m.M
	if aw < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
t:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto j
F:
	aF = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aF == 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aG == 0 {
		goto w
	}
	P = f + 4
	if P != 2 {
		f = P
		g = g + 16
		goto E
	}
	goto e
l:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if j == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ag {
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto f
r:
	j = 0
	goto l
y:
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		goto K
	}
	aK = m.G15
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = m.Env.PyErr_GivenExceptionMatches(m, T, aL)
	a = m.M
	if aM == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	U = Fn4855(m, C)
	a = m.M
	if U == 0 {
		goto r
	}
	d = U
	goto k
z:
	aQ = m.Env.PyObject_GetAttr(m, d, V)
	a = m.M
	h = aQ
	goto A
}
func Fn6088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fQ, b, bh, fR, aF, bO, bi, bP, bj, bQ, bk, bR, bl, bS, fS, fT int32
	var bm, bT, bn, bU, bo, bV, bp, bW, aG, fU, fV, fW, fX, fY, bX, bY int32
	var bq, bZ, br, fZ, b0, b1, bs, P, Q, f0, f1, f2, f3, b2, b3, e int32
	var b4, r, b5, c, b6, f4, bt, f5, af, b7, b8, f6, f7, f8, b9, s int32
	var f9, ga, bu, bv, ca, cb, cc, cd, ag, R, ce, cf, d, cg, ch, ci int32
	var cj, ck, gb, bw, gc, ah, cl, cm, gd, ge, gf, cn, t, gg, gh, bx int32
	var by, co, cp, cq, cr, cs, ai, S, ct, p, cu, cv, cw, cx, cy, gi int32
	var gj, gk, gl, cz, cA, cB, cC, cD, cE, bz, gm, cF, gn, gp, gq, gr int32
	var gs, gt, gu, gv, gw, gx, gy, aH, gz, cG, gA, cH, gB, gC, gD, gE int32
	var cI, cJ, cK, gF, gG, aj, ak, cL, cM, bA, bB, cN, cO, aI, v, A int32
	var aJ, cP, B, cQ, cR, cS, cT, gH, cU, gI, cV, gJ, gK, cW, cX, cY int32
	var cZ, c0, gL, gM, al, am, c1, c2, bC, bD, c3, c4, aK, w, C, aL int32
	var c5, D, c6, c7, c8, c9, gN, da, gO, db, gP, gQ, dc, dd, de, df int32
	var gR, dg, gS, dh, gT, gU, u, gV, di, gW, dj, gX, gY, x, dk, dl int32
	var gZ, dm, g0, dn, g1, g2, do, dp, dq, dr, ds, g3, bE, g4, an, dt int32
	var du, g5, g6, g7, dv, o, g8, dw, g9, dx, ha, hb, E, dy, dz, bF int32
	var hc, dA, hd, dB, he, hf, T, dC, hg, hh, bG, bH, dD, dE, dF, dG int32
	var dH, ao, U, dI, g, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, V int32
	var dT, dU, dV, dW, hi, hj, ap, aq, dX, dY, bI, bJ, dZ, d0, F, ar int32
	var aM, aN, q, d1, d2, d3, d4, d5, hk, hl, aO, d6, bK, d7, d8, d9 int32
	var ea, eb, n, hm, ec, hn, ed, ho, hp, ee, ef, eg, hq, hr, f, eh int32
	var ei, ej, ek, hs, el, ht, em, hu, hv, k, en, eo, ep, hw, hx, as int32
	var hy, hz, at, eq, er, es, et, eu, hA, hB, aP, ev, ew, ex, ey, ez int32
	var eA, eB, eC, hC, eD, hD, eE, hE, hF, l, eF, eG, eH, hG, hH, au int32
	var hI, hJ, av, eI, eJ, eK, eL, hK, hL, aQ, eM, eN, eO, eP, eQ, eR int32
	var eS, eT, hM, eU, hN, hO, aR, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var aS, e4, e5, e6, aT, aU, aV, e7, aw, aW, aX, aY, aZ, a0, e8, e9 int32
	var fa, W, X, Y, G, Z, aa, ab, fb, fc, H, hP, hQ, ax, bL, fd int32
	var fe, ff, hR, hS, ay, fg, fh, a1, az, fi, fj, a2, a3, a4, a5, a6 int32
	var a7, fk, fl, I, J, K, L, N, fm, fn, aA, aB, y, aC, fo, fp int32
	var fq, h, i, j, fr, bM, bN, ac, ad, ae, fs, ft, fu, fv, z, O int32
	var fw, fx, a8, fy, fz, a9, fA, fB, ba, fC, fD, bb, fE, fF, aD, bc int32
	var hT, hU, hV, bd, fG, fH, be, fI, fJ, bf, fK, fL, bg, fM, fN, fO int32
	var aE int32
	var fP, hW, hX int64
	_, _ = fW, hV
	fQ = m.G0
	b = fQ - 112
	m.G0 = b
	fP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fP
	bh = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fR
	hW = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hX
	if l3 == 0 {
		goto H
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF < 0 {
		goto e
	}
	if aF == 0 {
		goto H
	}
	bO = l1 + l2<<2
	switch l2 {
	case 0:
		goto aJ
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	case 4:
		goto aK
	default:
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aG + 62658
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aG + 24961
	fU = m.G10
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_Format(m, fV, aG+94797, b)
	a = m.M
f:
	be = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if be == 0 {
		goto m
	}
	fI = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fI {
		goto m
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fJ
	if fJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
m:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bf == 0 {
		goto n
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fK {
		goto n
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fL
	if fL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
n:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bg == 0 {
		goto o
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fM {
		goto o
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fN
	if fN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
o:
	fO = m.G1
	Fn5971(m, fO+62648, 139, fO+3376)
	a = m.M
	aE = 0
g:
	m.G0 = b + 112
	return aE
e:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bd == 0 {
		goto f
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fG {
		goto f
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fH
	if fH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc + 62658
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bc + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc + 24961
	hT = m.G10
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, bc+94797, b+32)
	a = m.M
	goto e
aM:
	aD = Q + 2
	goto b
aN:
	aD = Q + 3
	goto b
h:
	e = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b4 + 1
aO:
	r = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b6 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[61])))
	bt = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[62])))
	f5 = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, f4, bt, f5)
	a = m.M
	if af == 0 {
		goto aP
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b7 {
		s = af
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b7 + 1
	s = af
L:
	f9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ga = m.G21
	if f9 == ga {
		goto aQ
	}
	ag = s
	R = 0
	ce = b + 68
	cf = -2147483647
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	d = Fn5976(m, ag, ce, cf)
	a = m.M
	if R == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	ci = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ci {
		goto M
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cj
	if cj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
M:
	if d == 0 {
		goto q
	}
	ck = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[61])))
	bw = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[63])))
	gc = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gb, bw, gc)
	a = m.M
	if ah == 0 {
		goto aS
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cl {
		t = ah
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cl + 1
	t = ah
N:
	gg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gh = m.G21
	if gg == gh {
		goto aT
	}
	cs = b + 68
	ai = t
	S = 0
	ct = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	p = Fn5976(m, ai, cs, ct)
	a = m.M
	if S == 0 {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cu {
		goto r
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cv
	if cv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
r:
	cw = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cw {
		goto O
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cx
	if cx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
O:
	cy = 0
	if p != 0 {
		goto aV
	}
	h = 141
	i = e
	j = cy
a:
	fr = m.G1
	Fn5971(m, fr+62648, h, fr+3376)
	a = m.M
	bM = i
	bN = j
P:
	ac = 0
	ad = bM
	ae = bN
Q:
	fs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fs {
		goto R
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ft
	if ft != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if ae == 0 {
		z = ac
		O = ad
		goto i
	}
	fu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fu {
		z = ac
		O = ad
		goto i
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fv
	if fv != 0 {
		z = ac
		O = ad
		goto i
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	z = ac
	O = ad
i:
	fw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fw {
		goto S
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fx
	if fx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
S:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a8 == 0 {
		goto s
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fy {
		goto s
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fz
	if fz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a9 == 0 {
		goto t
	}
	fA = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fA {
		goto t
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fB
	if fB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
t:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba == 0 {
		goto u
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fC {
		goto u
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fD
	if fD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
u:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bb == 0 {
		aE = z
		goto g
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fE {
		aE = z
		goto g
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fF
	if fF != 0 {
		aE = z
		goto g
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	aE = z
	goto g
T:
	bX = 0
	bY = (bX - l2) & 3
	if bY == bX {
		bs = l2
		goto aW
	}
	bq = b + 96 + l2<<2
	bZ = bY
	br = l2
aX:
	fZ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if fZ == 0 {
		aD = br
		goto b
	}
	b0 = br + 1
	b1 = bZ + -1
	if b1 != 0 {
		bq = bq + 4
		bZ = b1
		br = b0
		goto aX
	}
	bs = b0
aW:
	if uint32(l2+-1) < 3 {
		goto h
	}
	P = b + 96 + bs<<2
	Q = bs
aY:
	f0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if f0 == 0 {
		aD = Q
		goto b
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if f1 != 0 {
		goto aZ
	}
	aD = Q + 1
	goto b
aJ:
	fX = m.G1
	fY = Fn6072(m, l3, bO, b+64, b+96, l2, aF, fX+62658)
	a = m.M
	if fY < 0 {
		goto e
	}
	goto T
H:
	if l2 != 4 {
		goto aL
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	bT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bT {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = bT + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bU {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bU + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bV {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = bV + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bW {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = bW + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	goto h
I:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bS {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bS + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bl
	fS = m.G1
	fT = Fn6072(m, l3, bO, b+64, b+96, l2, aF, fS+62658)
	a = m.M
	if fT < 0 {
		goto e
	}
	if 3 < uint32(l2) {
		goto h
	}
	goto T
J:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bR {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bR + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bk
	goto I
K:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bQ {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bQ + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	goto J
aK:
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bP {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = bP + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	goto K
aZ:
	f2 = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if f2 == 0 {
		goto aM
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if f3 == 0 {
		goto aN
	}
	b2 = 4
	b3 = Q + b2
	if b3 != b2 {
		P = P + 16
		Q = b3
		goto aY
	}
	goto h
U:
	h = 141
	i = e
	j = 0
	goto a
c:
	if y == 0 {
		goto v
	}
	fo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fo {
		goto v
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fp
	if fp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	fq = m.G1
	Fn5971(m, fq+62648, aC, fq+3376)
	a = m.M
	bM = aA
	bN = aB
	goto P
j:
	if I == 0 {
		aA = J
		aB = K
		y = L
		aC = N
		goto c
	}
	fm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fm {
		aA = J
		aB = K
		y = L
		aC = N
		goto c
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fn
	if fn != 0 {
		aA = J
		aB = K
		y = L
		aC = N
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aA = J
	aB = K
	y = L
	aC = N
	goto c
V:
	fk = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fk {
		I = a2
		J = a3
		K = a4
		L = a6
		N = a7
		goto j
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fl
	if fl != 0 {
		I = a2
		J = a3
		K = a4
		L = a6
		N = a7
		goto j
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	I = a2
	J = a3
	K = a4
	L = a6
	N = a7
	goto j
w:
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[64])))
	ax = m.Env.PyUnicode_Concat(m, hQ, H)
	a = m.M
	if ax != 0 {
		goto a8
	}
	bL = 0
	a2 = bL
	a3 = e
	a4 = bL
	a5 = H
	a6 = bL
	a7 = 142
	goto V
d:
	fb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fb {
		goto W
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fc
	if fc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
W:
	if Z == 0 {
		I = W
		J = X
		K = Y
		L = aa
		N = ab
		goto j
	}
	a2 = W
	a3 = X
	a4 = Y
	a5 = Z
	a6 = aa
	a7 = ab
	goto V
x:
	e8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e8 {
		goto X
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = e9
	if e9 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
X:
	if aX != 0 {
		goto a9
	}
	aA = aW
	aB = aY
	y = aZ
	aC = a0
	goto c
k:
	e7 = 0
	aw = aT
	aW = e
	aX = e7
	aY = aU
	aZ = e7
	a0 = aV
	goto x
Y:
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cD {
		goto Z
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cE
	if cE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	if cC == 0 {
		goto ba
	}
	bz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gm = m.G20
	if bz != gm {
		goto bb
	}
	cF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cF {
		H = r
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cF + 1
	H = r
	goto w
q:
	cB = m.G1
	Fn5971(m, cB+62648, 140, cB+3376)
	a = m.M
	z = 0
	O = e
	goto i
aP:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto bc
	}
	f6 = m.G15
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_GivenExceptionMatches(m, b8, f7)
	a = m.M
	if f8 == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	b9 = Fn5983(m, bt)
	a = m.M
	if b9 == 0 {
		goto q
	}
	s = b9
	goto L
aQ:
	bu = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ca {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ca + 1
bd:
	cb = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cb {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cb + 1
be:
	cc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cc {
		goto aa
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cd
	if cd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	ag = bu
	R = bv
	ce = b + 64
	cf = 2
	goto aR
aS:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto bf
	}
	gd = m.G15
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_GivenExceptionMatches(m, cm, ge)
	a = m.M
	if gf == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cn = Fn5983(m, bw)
	a = m.M
	if cn == 0 {
		goto U
	}
	t = cn
	goto N
aT:
	bx = *(*int32)(unsafe.Add(a, uint32(t)+8))
	by = *(*int32)(unsafe.Add(a, uint32(t)+12))
	co = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < co {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = co + 1
bg:
	cp = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cp {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cp + 1
bh:
	cq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cq {
		goto ab
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cr
	if cr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	cs = b + 64
	ai = bx
	S = by
	ct = 2
	goto aU
aV:
	gi = m.G12
	if p == gi {
		goto ac
	}
	gj = m.G11
	if p == gj {
		goto ac
	}
	gk = m.G5
	if p != gk {
		goto bi
	}
ac:
	gl = m.G12
	cC = base.B2i32(p == gl)
	goto Y
bi:
	cz = 0
	cA = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if cz <= cA {
		cC = cA
		goto Y
	}
	aT = p
	aU = cz
	aV = 141
	goto k
ba:
	gz = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[65])))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gA)+76))
	if cH == 0 {
		goto bj
	}
	gB = m.G5
	gC = m.T0[cH].(func(*base.Module, int32, int32, int32) int32)(m, c, cG, gB)
	a = m.M
	cI = gC
bk:
	cJ = 0
	if cJ <= cI {
		goto bl
	}
	h = 144
	i = e
	j = cJ
	goto a
bb:
	gn = m.G34
	if bz != gn {
		goto bm
	}
	gp = m.G34
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+44))
	gr = m.T0[gq].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	aH = gr
ad:
	if aH != 0 {
		H = aH
		goto w
	}
	h = 142
	i = e
	j = cy
	goto a
bm:
	gs = m.G33
	if bz == gs {
		gt = m.G33
		gu = *(*int32)(unsafe.Add(a, uint32(gt)+44))
		gv = m.T0[gu].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		aH = gv
		goto ad
	}
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[66])))
	gy = m.Env.PyObject_Format(m, r, gx)
	a = m.M
	aH = gy
	goto ad
bj:
	gD = m.G5
	gE = m.Env.PyObject_SetAttr(m, c, cG, gD)
	a = m.M
	cI = gE
	goto bk
bl:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cK + 1
bn:
	gF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gG = m.G21
	if gF == gG {
		goto bo
	}
	aI = b + 68
	v = 0
	A = d
	aJ = -2147483648
y:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	B = Fn5976(m, A, aI, aJ)
	a = m.M
	if v == cP {
		goto z
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cQ {
		goto z
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cR
	if cR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	cS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cS {
		goto ae
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cT
	if cT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	if B != 0 {
		goto bp
	}
	h = 145
	i = e
	j = 0
	goto a
bo:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cL {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cL + 1
bq:
	cM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cM {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cM + 1
br:
	bA = 1
	bB = b + 64
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cN {
		aI = bB
		v = ak
		A = aj
		aJ = bA
		goto y
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO != 0 {
		aI = bB
		v = ak
		A = aj
		aJ = bA
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aI = bB
	v = ak
	A = aj
	aJ = bA
	goto y
bp:
	gH = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[67])))
	gI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(gI)+76))
	if cV == 0 {
		goto bs
	}
	gJ = m.T0[cV].(func(*base.Module, int32, int32, int32) int32)(m, c, cU, B)
	a = m.M
	cW = gJ
bt:
	cX = 0
	if cX <= cW {
		goto bu
	}
	aT = B
	aU = cX
	aV = 145
	goto k
bs:
	gK = m.Env.PyObject_SetAttr(m, c, cU, B)
	a = m.M
	cW = gK
	goto bt
bu:
	cY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cY {
		goto af
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cZ
	if cZ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c0 + 1
bv:
	gL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gM = m.G21
	if gL == gM {
		goto bw
	}
	aK = b + 68
	w = 0
	C = d
	aL = -2147483648
A:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	D = Fn5976(m, C, aK, aL)
	a = m.M
	if w == c5 {
		goto B
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c6 {
		goto B
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c7
	if c7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	c8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c8 {
		goto ag
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c9
	if c9 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ag:
	if D != 0 {
		goto bx
	}
	h = 146
	i = e
	j = 0
	goto a
bw:
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c1 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = c1 + 1
by:
	c2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c2 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c2 + 1
bz:
	bC = 1
	bD = b + 64
	c3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c3 {
		aK = bD
		w = am
		C = al
		aL = bC
		goto A
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c4
	if c4 != 0 {
		aK = bD
		w = am
		C = al
		aL = bC
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aK = bD
	w = am
	C = al
	aL = bC
	goto A
bx:
	gN = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[68])))
	gO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gO)+76))
	if db == 0 {
		goto bA
	}
	gP = m.T0[db].(func(*base.Module, int32, int32, int32) int32)(m, c, da, D)
	a = m.M
	dc = gP
bB:
	dd = 0
	if dd <= dc {
		goto bC
	}
	aT = D
	aU = dd
	aV = 146
	goto k
bA:
	gQ = m.Env.PyObject_SetAttr(m, c, da, D)
	a = m.M
	dc = gQ
	goto bB
bC:
	de = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < de {
		goto ah
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = df
	if df != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ah:
	gR = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[68])))
	gS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(gS)+72))
	if dh == 0 {
		goto bD
	}
	gT = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, c, dg)
	a = m.M
	u = gT
bE:
	if u != 0 {
		goto bF
	}
	h = 147
	i = e
	j = 0
	goto a
bD:
	gU = m.Env.PyObject_GetAttr(m, c, dg)
	a = m.M
	u = gU
	goto bE
bF:
	gV = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[69])))
	gW = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if dj == 0 {
		goto bG
	}
	gX = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, u, di)
	a = m.M
	x = gX
bH:
	if x != 0 {
		goto bI
	}
	aT = u
	aU = 0
	aV = 147
	goto k
bG:
	gY = m.Env.PyObject_GetAttr(m, u, di)
	a = m.M
	x = gY
	goto bH
bI:
	dk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dk {
		goto ai
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dl
	if dl != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	gZ = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[69])))
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(g0)+76))
	if dn == 0 {
		goto bJ
	}
	g1 = m.T0[dn].(func(*base.Module, int32, int32, int32) int32)(m, c, dm, x)
	a = m.M
	do = g1
bK:
	dp = 0
	if dp <= do {
		goto bL
	}
	e2 = 147
	e3 = dp
	aS = x
bM:
	e4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e4 {
		goto aj
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e5
	if e5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aj:
	e6 = m.G1
	Fn5971(m, e6+62648, e2, e6+3376)
	a = m.M
	bM = e
	bN = e3
	goto P
bJ:
	g2 = m.Env.PyObject_SetAttr(m, c, dm, x)
	a = m.M
	do = g2
	goto bK
bL:
	dq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dq {
		goto ak
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dr
	if dr != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ak:
	ds = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[61])))
	bE = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[70])))
	g4 = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, g3, bE, g4)
	a = m.M
	if an == 0 {
		goto bN
	}
	dt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dt {
		o = an
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dt + 1
	o = an
al:
	g8 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[68])))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if dx == 0 {
		goto bO
	}
	ha = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, c, dw)
	a = m.M
	E = ha
bP:
	dy = 0
	dz = 149
	if E != 0 {
		goto bQ
	}
	bF = 0
	W = bF
	X = e
	Y = bF
	G = o
	Z = bF
	aa = dy
	ab = dz
	goto d
C:
	h = 149
	i = e
	j = 0
	goto a
bN:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto bR
	}
	g5 = m.G15
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, du, g6)
	a = m.M
	if g7 == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bR:
	dv = Fn5983(m, bE)
	a = m.M
	if dv == 0 {
		goto C
	}
	o = dv
	goto al
bO:
	hb = m.Env.PyObject_GetAttr(m, c, dw)
	a = m.M
	E = hb
	goto bP
bQ:
	hc = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[71])))
	hd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(hd)+72))
	if dB == 0 {
		goto bS
	}
	he = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, c, dA)
	a = m.M
	T = he
bT:
	if T != 0 {
		goto bU
	}
	dC = 0
	W = dC
	X = e
	Y = dC
	G = o
	Z = E
	aa = dy
	ab = dz
	goto d
bS:
	hf = m.Env.PyObject_GetAttr(m, c, dA)
	a = m.M
	T = hf
	goto bT
bU:
	hg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hh = m.G21
	if hg == hh {
		goto bV
	}
	dH = b + 68
	ao = o
	U = 0
	dI = -2147483646
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	g = Fn5976(m, ao, dH, dI)
	a = m.M
	if U == 0 {
		goto D
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dJ {
		goto D
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dK
	if dK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	dL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dL {
		goto am
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dM
	if dM != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	dN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dN {
		goto an
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dO
	if dO != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	dP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dP {
		goto ao
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dQ
	if dQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ao:
	if g == 0 {
		goto C
	}
	dR = 150
	dS = m.Env.PyObject_Size(m, e)
	a = m.M
	if dS == -1 {
		h = dR
		i = e
		j = g
		goto a
	}
	V = m.Env.PyLong_FromSsize_t(m, dS)
	a = m.M
	if V == 0 {
		h = dR
		i = e
		j = g
		goto a
	}
	dT = Fn6089(m, V, g)
	a = m.M
	if 0 <= dT {
		goto bX
	}
	e2 = 150
	e3 = g
	aS = V
	goto bM
bV:
	bG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < dD {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = dD + 1
bY:
	dE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < dE {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = dE + 1
bZ:
	dF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dF {
		goto ap
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dG
	if dG != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ap:
	dH = b + 64
	ao = bG
	U = bH
	dI = 3
	goto bW
bX:
	dU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dU {
		goto aq
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dV
	if dV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aq:
	if dT != 0 {
		goto b0
	}
	n = e
E:
	hm = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[72])))
	hn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(hn)+76))
	if ed == 0 {
		goto b1
	}
	ho = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, c, ec, g)
	a = m.M
	ee = ho
b2:
	if 0 <= ee {
		goto b3
	}
	h = 153
	i = n
	j = g
	goto a
b0:
	dW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dW {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dW + 1
b4:
	hi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hj = m.G21
	if hi == hj {
		goto b5
	}
	F = d
	ar = 0
	aM = b + 68
	aN = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	q = Fn5976(m, F, aM, aN)
	a = m.M
	Fn5957(m, ar)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d1 {
		goto ar
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d2
	if d2 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ar:
	d3 = 151
	if q == 0 {
		h = d3
		i = e
		j = g
		goto a
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d4 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = d4 + 1
b6:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	aO = m.Env.PyObject_VectorcallMethod(m, hl, b+64, int32(-2147483647), d5)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d6 {
		goto G
	}
	bK = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bK
	if bK != 0 {
		d8 = bK
		goto b7
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d7 {
		goto G
	}
	d8 = d7
b7:
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d9
	if d9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	if aO == 0 {
		h = d3
		i = e
		j = g
		goto a
	}
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ea {
		n = aO
		goto E
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eb
	if eb != 0 {
		n = aO
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = aO
	goto E
b5:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dX {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dX + 1
b8:
	dY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dY {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dY + 1
b9:
	bI = 2
	bJ = b + 64
	dZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dZ {
		F = ap
		ar = aq
		aM = bJ
		aN = bI
		goto F
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d0
	if d0 != 0 {
		F = ap
		ar = aq
		aM = bJ
		aN = bI
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	F = ap
	ar = aq
	aM = bJ
	aN = bI
	goto F
b1:
	hp = m.Env.PyObject_SetAttr(m, c, ec, g)
	a = m.M
	ee = hp
	goto b2
b3:
	ef = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ef {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ef + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	eg = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	f = m.Env.PyObject_VectorcallMethod(m, hr, b+64, int32(-2147483645), int32(0))
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eh {
		goto as
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ei
	if ei != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
as:
	if f == 0 {
		h = 155
		i = n
		j = g
		goto a
	}
	ej = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ej {
		goto at
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ek
	if ek != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
at:
	hs = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[67])))
	ht = *(*int32)(unsafe.Add(a, uint32(c)+4))
	em = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if em == 0 {
		goto cb
	}
	hu = m.T0[em].(func(*base.Module, int32, int32) int32)(m, c, el)
	a = m.M
	k = hu
cc:
	if k != 0 {
		goto cd
	}
	h = 156
	i = f
	j = g
	goto a
cb:
	hv = m.Env.PyObject_GetAttr(m, c, el)
	a = m.M
	k = hv
	goto cc
cd:
	en = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < en {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = en + 1
ce:
	eo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eo {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eo + 1
cf:
	ep = 156
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[76])))
	as = Fn5969(m, hx)
	a = m.M
	if as == 0 {
		W = k
		X = f
		Y = g
		G = k
		Z = f
		aa = 0
		ab = ep
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	at = m.Env.PyObject_VectorcallMethod(m, hz, b+64, int32(-2147483646), int32(0))
	a = m.M
	eq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eq {
		goto au
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = er
	if er != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
au:
	es = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < es {
		goto av
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = et
	if et != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
av:
	if at == 0 {
		eu = 0
		W = k
		X = f
		Y = g
		G = k
		Z = eu
		aa = eu
		ab = ep
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aP = m.Env.PyObject_VectorcallMethod(m, hB, b+64, int32(-2147483646), int32(0))
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ev {
		goto aw
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ew
	if ew != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aw:
	ex = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ex {
		goto ax
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ey
	if ey != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ax:
	ez = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ez {
		goto ay
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eA
	if eA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ay:
	if aP == 0 {
		h = 156
		i = f
		j = g
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eB {
		goto az
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eC
	if eC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
az:
	hC = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[68])))
	hD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if eE == 0 {
		goto cg
	}
	hE = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, c, eD)
	a = m.M
	l = hE
ch:
	if l != 0 {
		goto ci
	}
	h = 157
	i = f
	j = g
	goto a
cg:
	hF = m.Env.PyObject_GetAttr(m, c, eD)
	a = m.M
	l = hF
	goto ch
ci:
	eF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eF {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eF + 1
cj:
	eG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eG {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eG + 1
ck:
	eH = 157
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[79])))
	au = Fn5969(m, hH)
	a = m.M
	if au == 0 {
		aw = l
		aW = f
		aX = l
		aY = g
		aZ = f
		a0 = eH
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	av = m.Env.PyObject_VectorcallMethod(m, hJ, b+64, int32(-2147483646), int32(0))
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eI {
		goto aA
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eJ
	if eJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aA:
	eK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eK {
		goto aB
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = eL
	if eL != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aB:
	if av == 0 {
		aw = l
		aW = f
		aX = l
		aY = g
		aZ = 0
		a0 = eH
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aQ = m.Env.PyObject_VectorcallMethod(m, hL, b+64, int32(-2147483646), int32(0))
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eM {
		goto aC
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eN
	if eN != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aC:
	eO = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eO {
		goto aD
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eP
	if eP != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aD:
	eQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eQ {
		goto aE
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eR
	if eR != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aE:
	if aQ == 0 {
		h = 157
		i = f
		j = g
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eS {
		goto aF
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eT
	if eT != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aF:
	hM = m.G5
	if b5 == hM {
		goto l
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eU {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eU + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b5
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aR = m.Env.PyObject_VectorcallMethod(m, hO, b+64, int32(-2147483646), int32(0))
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eV {
		goto aG
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eW
	if eW != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	if aR != 0 {
		goto cm
	}
	h = 159
	i = f
	j = g
	goto a
l:
	eZ = m.G5
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < e0 {
		ac = eZ
		ad = f
		ae = g
		goto Q
	}
	e1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e1))) = e0 + 1
	ac = e1
	ad = f
	ae = g
	goto Q
cm:
	eX = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eX {
		goto l
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eY
	if eY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	goto l
a9:
	fa = 0
	W = fa
	X = aW
	Y = aY
	G = aX
	Z = fa
	aa = aZ
	ab = a0
	goto d
a8:
	fd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fd {
		goto aH
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fe
	if fe != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aH:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	hR = m.G24
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	ay = Fn5976(m, hS, b+68, -2147483647)
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fg {
		goto aI
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fh
	if fh != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aI:
	a1 = 142
	if ay == 0 {
		h = a1
		i = e
		j = ff
		goto a
	}
	az = 0
	Fn6017(m, ay, az, az)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fi {
		h = a1
		i = e
		j = az
		goto a
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fj
	if fj != 0 {
		h = a1
		i = e
		j = az
		goto a
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	h = a1
	i = e
	j = az
	goto a
}
func Fn6474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gb, b, cs, gc, aU, ct, bz, cu, bA, cv, bB, gd, ge, bC, cw, bD int32
	var cx, aV, gf, gg, gh, bE, gi, gj, cy, bF, bG, cz, gk, cA, cB, bH int32
	var S, T, gl, gm, gn, gp, cC, cD, d, U, gq, bI, gr, ag, cE, cF int32
	var gs, gt, gu, cG, v, cH, cI, cJ, cK, cL, gv, cM, cN, bJ, aW, cO int32
	var e, cP, cQ, ah, gw, cR, gx, cS, gy, gz, s, cT, cU, gA, gB, f int32
	var cV, bK, cW, cX, cY, cZ, c0, q, gC, c1, c2, gD, ai, bL, c3, bM int32
	var c4, c5, c6, c7, aj, c8, bN, bO, bP, gE, gF, bQ, c9, gG, gH, gI int32
	var gJ, bR, da, db, gK, gL, ak, dc, aX, al, dd, de, df, dg, dh, r int32
	var gM, bS, di, gN, am, bT, dj, bU, dk, dl, dm, dn, an, do, bV, bW int32
	var bX, gO, gP, bY, dp, gQ, gR, gS, gT, bZ, dq, gU, gV, ao, dr, aY int32
	var ap, ds, dt, gW, gX, w, du, dv, V, b0, aq, dw, dx, gY, gZ, b1 int32
	var b2, dy, dz, dA, dB, ar, dC, b3, dD, as, dE, dF, dG, dH, dI, b4 int32
	var b5, dJ, dK, b6, dL, dM, g0, b7, g1, at, dN, dO, g2, g3, g4, dP int32
	var y, g5, dQ, g6, dR, g7, g8, z, dS, dT, g9, ha, b8, b9, dU, dV int32
	var dW, dX, dY, W, au, dZ, d0, c, d1, d2, d3, d4, d5, d6, d7, hb int32
	var d8, hc, d9, hd, he, A, hf, ea, hg, eb, ca, hh, hi, cb, ec, hj int32
	var hk, hl, hm, ed, ee, aZ, ef, eg, eh, ei, h, E, B, ej, ek, el int32
	var hn, em, en, cc, a0, eo, g, ep, eq, av, er, es, et, ho, eu, hp int32
	var ev, hq, hr, t, ew, ex, hs, ht, aw, ey, cd, ez, eA, eB, hu, hv int32
	var a1, eC, eD, eE, eF, eG, eH, eI, eJ, hw, hx, i, eK, eL, ax, hy int32
	var eM, hz, hA, hB, hC, ce, eN, hD, ay, cf, eO, cg, eP, eQ, eR, eS int32
	var az, eT, ch, ci, cj, hE, hF, ck, eU, hG, hH, hI, hJ, hK, eV, hL int32
	var hM, eW, hN, hO, hP, hQ, hR, eX, hS, hT, hU, hV, C, hW, hX, hY int32
	var hZ, h0, a2, eY, eZ, X, h1, h2, aA, e0, a3, o, e1, e2, e3, e4 int32
	var h3, h4, e5, e6, e7, p, e8, e9, fa, fb, h5, h6, Y, fc, fd, fe int32
	var ff, fg, h7, h8, u, fh, cl, h9, ia, F, fi, fj, cm, fk, cn, ib int32
	var ic, Z, fl, fm, aB, fn, fo, id, ie, aC, aD, fp, fq, co, cp, fr int32
	var fs, a4, G, aE, a5, aF, ft, fu, fv, fw, fx, fy, fz, cq, fA, fB int32
	var fC, fD, fE, fF, fG, fH, aG, aH, a6, a7, a8, a9, ba, bb, bc, bd int32
	var aI, be, bf, bg, bh, bi, aa, fI, fJ, fK, fL, bj, bk, bl, bm, bn int32
	var fM, fN, bo, bp, bq, br, bs, fO, fP, j, k, l, n, fQ, ab, H int32
	var ac, ad, ae, af, fR, fS, aJ, aK, aL, aM, aN, fT, fU, aO, aP, aQ int32
	var bt, fV, cr, I, J, K, L, N, fW, fX, O, P, Q, R, fY, fZ int32
	var f0, f1, x, D, bu, f2, f3, bv, f4, f5, aR, bw, ig, ih, ii, bx int32
	var f6, f7, by, f8, f9, ga, aS, aT int32
	var ij int64
	var ik, il float64
	_, _ = gh, ii
	gb = m.G0
	b = gb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cs = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gc
	ij = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ij
	if l3 == 0 {
		goto O
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aU < 0 {
		goto h
	}
	if aU == 0 {
		goto O
	}
	ct = l1 + l2<<2
	switch l2 {
	case 0:
		goto aO
	case 1:
		goto P
	case 2:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aV + 66147
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aV + 24961
	gf = m.G10
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, aV+94797, b)
	a = m.M
i:
	by = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if by == 0 {
		goto u
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < f8 {
		goto u
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = f9
	if f9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
u:
	ga = m.G1
	Fn6298(m, ga+66122, 670, ga+1266)
	a = m.M
	aS = b
	aT = 0
j:
	m.G0 = aS + 80
	return aT
h:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bx == 0 {
		goto i
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f6 {
		goto i
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f7
	if f7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bw + 66147
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bw + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bw + 24961
	ig = m.G10
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = m.Env.PyErr_Format(m, ih, bw+94797, b+32)
	a = m.M
	goto h
aR:
	aR = S + 2
	goto d
aS:
	aR = S + 3
	goto d
k:
	cD = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gq = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[82])))
	bI = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[83])))
	gr = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gq, bI, gr)
	a = m.M
	if ag == 0 {
		goto aT
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cE {
		v = ag
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cE + 1
	v = ag
Q:
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cH {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cH + 1
aU:
	cI = 0
	cJ = Fn6475(m, v, d)
	a = m.M
	if cI <= cJ {
		goto aV
	}
	cK = 0
	ab = cI
	H = v
	ac = d
	ad = cK
	ae = cK
	af = 677
l:
	fR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fR {
		goto R
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fS
	if fS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	if ac == 0 {
		aO = ab
		aP = ad
		aQ = ae
		bt = af
		goto v
	}
	aJ = ab
	aK = ac
	aL = ad
	aM = ae
	aN = af
S:
	fT = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fT {
		aO = aJ
		aP = aL
		aQ = aM
		bt = aN
		goto v
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fU
	if fU != 0 {
		aO = aJ
		aP = aL
		aQ = aM
		bt = aN
		goto v
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	aO = aJ
	aP = aL
	aQ = aM
	bt = aN
v:
	fV = m.G1
	Fn6298(m, fV+66122, bt, fV+1266)
	a = m.M
	cr = 0
	if aO == cr {
		O = b
		P = aP
		Q = aQ
		R = cr
		goto w
	}
	I = aO
	J = b
	K = aP
	L = aQ
	N = cr
m:
	fW = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fW {
		O = J
		P = K
		Q = L
		R = N
		goto w
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fX
	if fX != 0 {
		O = J
		P = K
		Q = L
		R = N
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	O = J
	P = K
	Q = L
	R = N
w:
	if Q == 0 {
		goto x
	}
	fY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fY {
		goto x
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fZ
	if fZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	if P == 0 {
		x = O
		D = R
		goto n
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f0 {
		x = O
		D = R
		goto n
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f1
	if f1 != 0 {
		x = O
		D = R
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	x = O
	D = R
n:
	bu = *(*int32)(unsafe.Add(a, uint32(x)+56))
	if bu == 0 {
		goto y
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f2 {
		goto y
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f3
	if f3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
y:
	bv = *(*int32)(unsafe.Add(a, uint32(x)+60))
	if bv == 0 {
		aS = x
		aT = D
		goto j
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f4 {
		aS = x
		aT = D
		goto j
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f5
	if f5 != 0 {
		aS = x
		aT = D
		goto j
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	aS = x
	aT = D
	goto j
T:
	cy = (2 - l2) & 3
	if cy == 0 {
		bH = l2
		goto aW
	}
	bF = l2
	bG = b + 56 + l2<<2
	cz = cy
aX:
	gk = *(*int32)(unsafe.Add(a, uint32(bG)))
	if gk == 0 {
		aR = bF
		goto d
	}
	cA = bF + 1
	cB = cz + -1
	if cB != 0 {
		bF = cA
		bG = bG + 4
		cz = cB
		goto aX
	}
	bH = cA
aW:
	if uint32(l2+1) < 3 {
		goto k
	}
	S = bH
	T = b + 56 + bH<<2
aY:
	gl = *(*int32)(unsafe.Add(a, uint32(T)))
	if gl == 0 {
		aR = S
		goto d
	}
	gm = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if gm != 0 {
		goto aZ
	}
	aR = S + 1
	goto d
aO:
	bE = 0
	gi = m.G1
	gj = Fn6398(m, l3, ct, b+64, bE, b+56, l2, aU, gi+66147, bE)
	a = m.M
	if gj < bE {
		goto h
	}
	goto T
O:
	if l2 != 2 {
		goto aQ
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cw {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cw + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cx {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cx + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD
	goto k
P:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cv {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cv + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bA
	bB = 0
	gd = m.G1
	ge = Fn6398(m, l3, ct, b+64, bB, b+56, l2, aU, gd+66147, bB)
	a = m.M
	if ge < bB {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto T
aP:
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cu {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cu + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bz
	goto P
aZ:
	gn = *(*int32)(unsafe.Add(a, uint32(T+8)))
	if gn == 0 {
		goto aR
	}
	gp = *(*int32)(unsafe.Add(a, uint32(T+12)))
	if gp == 0 {
		goto aS
	}
	cC = S + 4
	if cC != 2 {
		S = cC
		T = T + 16
		goto aY
	}
	goto k
a:
	fQ = m.G1
	Fn6298(m, fQ+66122, n, fQ+1266)
	a = m.M
	I = j
	J = b
	K = k
	L = l
	N = cT
	goto m
U:
	fP = 0
	j = e
	k = fP
	l = fP
	n = 678
	goto a
e:
	dd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dd {
		goto V
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = de
	if de != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
V:
	if al == 0 {
		goto a4
	}
	df = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < df {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = df + 1
a5:
	I = e
	J = b
	K = 0
	L = f
	N = f
	goto m
o:
	al = int32(uint32(aX^-1) >> 31)
	goto e
z:
	if ak != 0 {
		goto a6
	}
	al = 1
	goto e
a7:
	gK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	gL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ak = gK - gL
	goto z
W:
	db = m.G1
	Fn6298(m, db+66122, 677, db+1266)
	a = m.M
	x = b
	D = 0
	goto n
aT:
	cF = m.Env.PyErr_Occurred(m)
	a = m.M
	if cF == 0 {
		goto a8
	}
	gs = m.G15
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_GivenExceptionMatches(m, cF, gt)
	a = m.M
	if gu == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	cG = Fn6301(m, bI)
	a = m.M
	if cG == 0 {
		goto W
	}
	v = cG
	goto Q
aV:
	if cJ == 0 {
		goto a9
	}
	cL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cL {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cL + 1
ba:
	gv = *(*int32)(unsafe.Add(a, uint32(d)))
	bJ = gv
	aW = v
bb:
	if 1073741823 < bJ {
		e = aW
		goto A
	}
	cO = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	if cO != 0 {
		e = aW
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = aW
A:
	cP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cP {
		goto X
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cQ
	if cQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ah + 1
	if ah == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	gw = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[84])))
	gx = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if cS == 0 {
		goto bc
	}
	gy = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, U, cR)
	a = m.M
	s = gy
bd:
	cT = 0
	if s == cT {
		goto U
	}
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cU + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	f = m.Env.PyObject_VectorcallMethod(m, gB, b+64, int32(-2147483646), int32(0))
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cV {
		goto C
	}
	bK = cV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	if bK != 0 {
		cX = bK
		goto bf
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cW {
		goto C
	}
	cX = cW
bf:
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cY
	if cY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if f == 0 {
		goto U
	}
	cZ = 679
	c0 = m.Env.PyObject_Size(m, f)
	a = m.M
	if c0 != -1 {
		goto bg
	}
	j = e
	k = 0
	l = f
	n = cZ
	goto a
a9:
	cM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cM {
		e = d
		goto A
	}
	cN = cM + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cN
	bJ = cN
	aW = d
	goto bb
bc:
	gz = m.Env.PyObject_GetAttr(m, U, cR)
	a = m.M
	s = gz
	goto bd
bg:
	q = m.Env.PyLong_FromSsize_t(m, c0)
	a = m.M
	if q == 0 {
		j = e
		k = 0
		l = f
		n = cZ
		goto a
	}
	gC = m.G5
	if q == gC {
		goto Y
	}
	c1 = 1
	if q == d {
		al = c1
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gD = m.G34
	if c2 != gD {
		goto bh
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ai != bL {
		goto bi
	}
	aj = int32(uint32(ai) >> 3)
bj:
	if aj == 0 {
		al = c1
		goto e
	}
	if aj == 1 {
		goto a7
	}
	c8 = aj<<2 + 8
	bN = aj
	bO = q + c8
	bP = d + c8
bk:
	gE = *(*int32)(unsafe.Add(a, uint32(bO)))
	gF = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = gE - gF
	if uint32(bN) < 2 {
		ak = bQ
		goto z
	}
	c9 = -4
	if bQ == 0 {
		bN = bN + -1
		bO = bO + c9
		bP = bP + c9
		goto bk
	}
	ak = bQ
	goto z
Z:
	da = 0
	if da <= bR {
		al = bR
		goto e
	}
	ab = e
	H = q
	ac = 0
	ad = da
	ae = f
	af = 679
	goto l
Y:
	gI = m.Env.PyObject_RichCompare(m, q, d, int32(5))
	a = m.M
	gJ = Fn6417(m, gI)
	a = m.M
	bR = gJ
	goto Z
bh:
	gG = m.G33
	if c2 != gG {
		goto Y
	}
	gH = Fn6476(m, q, d)
	a = m.M
	bR = gH
	goto Z
bi:
	c3 = 3
	bM = ai & c3
	c4 = bL & c3
	if !(uint32(bM) <= uint32(c4)) {
		aX = -1
		goto o
	}
	if !(uint32(c4) <= uint32(bM)) {
		aX = 1
		goto o
	}
	c5 = 3
	c6 = int32(uint32(ai) >> (uint(c5) % 32))
	c7 = (c6 - int32(uint32(bL)>>(uint(c5)%32))) * (1 - bM)
	if c7 != 0 {
		aX = c7
		goto o
	}
	aj = c6
	goto bj
a6:
	if ai&2 != 0 {
		goto bl
	}
	dc = ak
bm:
	aX = dc
	goto o
bl:
	dc = 0 - ak
	goto bm
a4:
	dg = 681
	dh = m.Env.PyObject_Size(m, f)
	a = m.M
	if dh == -1 {
		j = e
		k = 0
		l = f
		n = dg
		goto a
	}
	r = m.Env.PyLong_FromSsize_t(m, dh)
	a = m.M
	if r == 0 {
		j = e
		k = 0
		l = f
		n = dg
		goto a
	}
	gM = m.G5
	if r == gM {
		goto aa
	}
	bS = 0
	if r == e {
		ap = bS
		goto p
	}
	di = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gN = m.G34
	if di != gN {
		goto bn
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if am != bT {
		goto bo
	}
	an = int32(uint32(am) >> 3)
bp:
	if an == 0 {
		ap = bS
		goto p
	}
	if an == 1 {
		goto bq
	}
	do = an<<2 + 8
	bV = an
	bW = r + do
	bX = e + do
br:
	gO = *(*int32)(unsafe.Add(a, uint32(bW)))
	gP = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = gO - gP
	if uint32(bV) < 2 {
		ao = bY
		goto ab
	}
	dp = -4
	if bY == 0 {
		bV = bV + -1
		bW = bW + dp
		bX = bX + dp
		goto br
	}
	ao = bY
ab:
	if ao == 0 {
		ap = bS
		goto p
	}
	if am&2 != 0 {
		goto bs
	}
	dr = ao
bt:
	aY = dr
D:
	ap = int32(uint32(aY) >> 31)
p:
	ds = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ds {
		goto ac
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dt
	if dt != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	if ap == 0 {
		goto bu
	}
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[86])))
	w = Fn6279(m, gX)
	a = m.M
	if w != 0 {
		goto bv
	}
	j = e
	k = 0
	l = f
	n = 682
	goto a
bq:
	gU = *(*int32)(unsafe.Add(a, uint32(r)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = gU - gV
	goto ab
ad:
	dq = 0
	if dq <= bZ {
		ap = bZ
		goto p
	}
	ab = e
	H = r
	ac = 0
	ad = dq
	ae = f
	af = 681
	goto l
aa:
	gS = m.Env.PyObject_RichCompare(m, r, e, int32(0))
	a = m.M
	gT = Fn6417(m, gS)
	a = m.M
	bZ = gT
	goto ad
bn:
	gQ = m.G33
	if di != gQ {
		goto aa
	}
	gR = Fn6477(m, r, e)
	a = m.M
	bZ = gR
	goto ad
bo:
	dj = 3
	bU = am & dj
	dk = bT & dj
	if !(uint32(bU) <= uint32(dk)) {
		aY = -1
		goto D
	}
	if !(uint32(dk) <= uint32(bU)) {
		aY = 1
		goto D
	}
	dl = 3
	dm = int32(uint32(am) >> (uint(dl) % 32))
	dn = (dm - int32(uint32(bT)>>(uint(dl)%32))) * (1 - bU)
	if dn != 0 {
		aY = dn
		goto D
	}
	an = dm
	goto bp
bs:
	dr = 0 - ao
	goto bt
q:
	fO = m.G1
	Fn6298(m, fO+66122, bs, fO+1266)
	a = m.M
	I = bo
	J = bp
	K = bq
	L = br
	N = 0
	goto m
ae:
	fM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fM {
		bo = bj
		bp = b
		bq = bl
		br = bm
		bs = bn
		goto q
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fN
	if fN != 0 {
		bo = bj
		bp = b
		bq = bl
		br = bm
		bs = bn
		goto q
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	bo = bj
	bp = b
	bq = bl
	br = bm
	bs = bn
	goto q
E:
	fI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fI {
		goto af
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fJ
	if fJ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
af:
	if aa == 0 {
		goto F
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fK {
		goto F
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fL
	if fL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
F:
	if bf == 0 {
		bo = be
		bp = b
		bq = bg
		br = bh
		bs = bi
		goto q
	}
	bj = be
	bk = bf
	bl = bg
	bm = bh
	bn = bi
	goto ae
r:
	aI = a8
	be = a9
	bf = 0
	bg = ba
	bh = bb
	bi = bc
	aa = bd
	goto E
ag:
	a8 = w
	a9 = e
	ba = 0
	bb = f
	bc = du
	bd = 0
	goto r
ah:
	j = e
	k = 0
	l = f
	n = 684
	goto a
s:
	ab = e
	H = A
	ac = 0
	ad = a6
	ae = c
	af = a7
	goto l
ai:
	a8 = c
	a9 = h
	ba = g
	bb = c
	bc = 690
	bd = ew
	goto r
f:
	j = h
	k = aG
	l = c
	n = aH
	goto a
aj:
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
	j = fD
	k = fF
	l = fG
	n = fH
	goto a
bu:
	dM = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[82])))
	b7 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[87])))
	g1 = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, g0, b7, g1)
	a = m.M
	if at == 0 {
		goto bw
	}
	dN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dN {
		y = at
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dN + 1
	y = at
ak:
	g5 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[88])))
	g6 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if dR == 0 {
		goto bx
	}
	g7 = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, y, dQ)
	a = m.M
	z = g7
by:
	if z != 0 {
		goto bz
	}
	bj = e
	bk = y
	bl = 0
	bm = f
	bn = 684
	goto ae
bv:
	du = 682
	dv = m.Env.PyObject_Size(m, f)
	a = m.M
	if dv == -1 {
		goto ag
	}
	V = m.Env.PyLong_FromSsize_t(m, dv)
	a = m.M
	if V == 0 {
		goto ag
	}
	b0 = 0
	aq = Fn6452(m, d, V, b0)
	a = m.M
	if aq == b0 {
		a8 = w
		a9 = e
		ba = b0
		bb = f
		bc = du
		bd = V
		goto r
	}
	dw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dw {
		goto al
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dx
	if dx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
al:
	gY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gZ = m.G21
	if gY == gZ {
		goto bA
	}
	ar = w
	dC = b + 68
	b3 = 0
	dD = -2147483646
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	as = Fn6282(m, ar, dC, dD, 0)
	a = m.M
	Fn6265(m, b3)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dE {
		goto am
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dF
	if dF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
am:
	dG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dG {
		goto an
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dH
	if dH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
an:
	dI = 682
	b4 = 0
	if as == b4 {
		j = e
		k = b4
		l = f
		n = dI
		goto a
	}
	b5 = 0
	Fn6335(m, as, b5, b5, b5)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dJ {
		j = e
		k = b4
		l = f
		n = dI
		goto a
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dK
	b6 = 0
	dL = 682
	if dK == b6 {
		fD = e
		fE = as
		fF = b6
		fG = f
		fH = dL
		goto aj
	}
	j = e
	k = b6
	l = f
	n = dL
	goto a
bA:
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < dy {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = dy + 1
bC:
	dz = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < dz {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = dz + 1
bD:
	dA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dA {
		goto ao
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dB
	if dB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ao:
	ar = b1
	dC = b + 64
	b3 = b2
	dD = 3
	goto bB
bw:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto bE
	}
	g2 = m.G15
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_GivenExceptionMatches(m, dO, g3)
	a = m.M
	if g4 == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	dP = Fn6301(m, b7)
	a = m.M
	if dP == 0 {
		goto ah
	}
	y = dP
	goto ak
bx:
	g8 = m.Env.PyObject_GetAttr(m, y, dQ)
	a = m.M
	z = g8
	goto by
bz:
	dS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dS {
		goto ap
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dT
	if dT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	g9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ha = m.G21
	if g9 == ha {
		goto bF
	}
	dY = b + 68
	W = 0
	au = z
	dZ = -2147483647
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	d0 = 0
	c = Fn6282(m, au, dY, dZ, d0)
	a = m.M
	if W == d0 {
		goto G
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d1 {
		goto G
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d2
	if d2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	d3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d3 {
		goto aq
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d4
	if d4 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aq:
	d5 = 0
	if c != 0 {
		goto bH
	}
	j = e
	k = d5
	l = f
	n = 684
	goto a
bF:
	b8 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dU {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dU + 1
bI:
	dV = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dV {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dV + 1
bJ:
	dW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ar:
	dY = b + 64
	W = b9
	au = b8
	dZ = 2
	goto bG
bH:
	d6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d6 {
		goto as
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d7
	if d7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	hb = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[89])))
	hc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if d9 == 0 {
		goto bK
	}
	hd = m.T0[d9].(func(*base.Module, int32, int32) int32)(m, c, d8)
	a = m.M
	A = hd
bL:
	if A != 0 {
		goto bM
	}
	j = e
	k = d5
	l = c
	n = 685
	goto a
bK:
	he = m.Env.PyObject_GetAttr(m, c, d8)
	a = m.M
	A = he
	goto bL
bM:
	hf = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[90])))
	hg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(hg)+64))
	if eb == 0 {
		goto bN
	}
	ca = 685
	hh = m.G1
	hi = m.Env.Py_EnterRecursiveCall(m, hh+12646)
	a = m.M
	if hi == 0 {
		goto bO
	}
	a6 = 0
	a7 = ca
	goto s
at:
	ef = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ef {
		goto au
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eg
	if eg != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
au:
	eh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eh {
		goto av
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ei
	if ei != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
av:
	h = e
	E = 0
bP:
	B = Fn6461(m, d, h, 0)
	a = m.M
	if B != 0 {
		goto bQ
	}
	aG = E
	aH = 689
	goto f
bN:
	ed = 0
	ee = m.Env.PyObject_Call(m, A, ea, ed)
	a = m.M
	if ee != 0 {
		aZ = ee
		goto at
	}
	a6 = ed
	a7 = 685
	goto s
bO:
	cb = 0
	ec = m.T0[eb].(func(*base.Module, int32, int32, int32) int32)(m, A, ea, cb)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ec != 0 {
		aZ = ec
		goto at
	}
	hj = m.Env.PyErr_Occurred(m)
	a = m.M
	if hj != 0 {
		a6 = cb
		a7 = ca
		goto s
	}
	hk = m.G1
	hl = m.G14
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	m.Env.PyErr_SetString(m, hm, hk+45831)
	a = m.M
	a6 = cb
	a7 = ca
	goto s
bR:
	h7 = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[86])))
	u = Fn6279(m, h8)
	a = m.M
	if u != 0 {
		goto bS
	}
	j = p
	k = g
	l = c
	n = 695
	goto a
bQ:
	ej = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ej {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ej + 1
bT:
	ek = Fn6475(m, B, h)
	a = m.M
	if !(0 <= ek) {
		ab = h
		H = h
		ac = B
		ad = E
		ae = c
		af = 689
		goto l
	}
	if ek == 0 {
		goto bU
	}
	el = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < el {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = el + 1
bV:
	hn = *(*int32)(unsafe.Add(a, uint32(h)))
	cc = hn
	a0 = B
bW:
	if 1073741823 < cc {
		g = a0
		goto H
	}
	eo = cc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eo
	if eo != 0 {
		g = a0
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = a0
H:
	ep = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ep {
		goto aw
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eq
	if eq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aw:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = av + 1
	if av == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	if E == 0 {
		goto J
	}
	er = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < er {
		goto J
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = es
	if es != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = et + 1
bX:
	ho = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[84])))
	hp = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if ev == 0 {
		goto bY
	}
	hq = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, U, eu)
	a = m.M
	t = hq
bZ:
	ew = 0
	if t == ew {
		goto ai
	}
	ex = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ex {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ex + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	hs = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	aw = m.Env.PyObject_VectorcallMethod(m, ht, b+64, int32(-2147483646), int32(0))
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ey {
		goto K
	}
	cd = ey + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cd
	if cd != 0 {
		eA = cd
		goto b1
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	ez = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ez {
		goto K
	}
	eA = ez
b1:
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eB
	if eB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	if aw == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	hu = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a1 = m.Env.PyObject_VectorcallMethod(m, hv, b+64, int32(-2147483646), int32(0))
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eC {
		goto ax
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eD
	if eD != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	eE = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eE {
		goto ay
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eF
	if eF != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ay:
	if a1 != 0 {
		goto b2
	}
	aG = g
	aH = 690
	goto f
bU:
	em = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < em {
		g = h
		goto H
	}
	en = em + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = en
	cc = en
	a0 = h
	goto bW
bY:
	hr = m.Env.PyObject_GetAttr(m, U, eu)
	a = m.M
	t = hr
	goto bZ
b2:
	eG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eG {
		goto az
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eH
	if eH != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
az:
	eI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eI {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eI + 1
b3:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eJ
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, hx, b+64, int32(-2147483647), eJ)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eK {
		goto aA
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eL
	if eL != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	if i == 0 {
		aG = g
		aH = 691
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hy = m.G33
	if ax != hy {
		goto b4
	}
	eM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hz = m.G33
	if eM != hz {
		goto b5
	}
	ik = *(*float64)(unsafe.Add(a, uint32(i)+8))
	il = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ge(ik, il) == 0 {
		goto b6
	}
	o = 1
b:
	e1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e1 {
		goto aB
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e2
	if e2 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aB:
	if o == 0 {
		goto b7
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e3 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e3 + 1
b8:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e4
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e5 = m.Env.PyObject_VectorcallMethod(m, h4, b+64, int32(-2147483647), e4)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e6 {
		goto aC
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e7
	if e7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	if e5 == 0 {
		goto b9
	}
	I = h
	J = b
	K = g
	L = c
	N = e5
	goto m
t:
	o = int32(uint32(a3^-1) >> 31)
	goto b
L:
	if aA == 0 {
		o = ce
		goto b
	}
	if ay&2 != 0 {
		goto ca
	}
	e0 = aA
cb:
	a3 = e0
	goto t
M:
	aJ = h
	aK = i
	aL = g
	aM = c
	aN = 691
	goto S
b6:
	o = 0
	goto b
cc:
	h1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = h1 - h2
	goto L
aD:
	o = int32(uint32(eV^-1) >> 31)
	goto b
g:
	if X < 0 {
		goto M
	}
	o = X
	goto b
c:
	C = m.Env.PyObject_RichCompare(m, i, d, int32(5))
	a = m.M
	if C == 0 {
		goto M
	}
	hW = m.G12
	if C == hW {
		goto aE
	}
	hX = m.G11
	if C == hX {
		goto aE
	}
	hY = m.G5
	if C != hY {
		goto cd
	}
aE:
	hZ = m.G12
	a2 = base.B2i32(C == hZ)
ce:
	eY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eY {
		X = a2
		goto g
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eZ
	if eZ != 0 {
		X = a2
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	X = a2
	goto g
b4:
	hC = m.G34
	if ax != hC {
		goto cf
	}
	ce = 1
	if i == d {
		o = ce
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hD = m.G34
	if eN != hD {
		goto cg
	}
	ay = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ay != cf {
		goto ch
	}
	az = int32(uint32(ay) >> 3)
ci:
	if az == 0 {
		o = ce
		goto b
	}
	if az == 1 {
		goto cc
	}
	eT = az << 2
	ch = az
	ci = i + eT + 8
	cj = d + 8 + eT
cj:
	hE = *(*int32)(unsafe.Add(a, uint32(ci)))
	hF = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = hE - hF
	if uint32(ch) < 2 {
		aA = ck
		goto L
	}
	eU = -4
	if ck == 0 {
		ch = ch + -1
		ci = ci + eU
		cj = cj + eU
		goto cj
	}
	aA = ck
	goto L
b5:
	hA = m.G34
	if eM != hA {
		goto c
	}
	hB = Fn6453(m, i, d)
	a = m.M
	X = hB
	goto g
cf:
	hI = m.G20
	if ax != hI {
		goto ck
	}
	if i != d {
		goto cl
	}
	o = 1
	goto b
cg:
	hG = m.G33
	if eN != hG {
		goto c
	}
	hH = Fn6476(m, i, d)
	a = m.M
	X = hH
	goto g
ch:
	eO = 3
	cg = ay & eO
	eP = cf & eO
	if !(uint32(cg) <= uint32(eP)) {
		a3 = -1
		goto t
	}
	if !(uint32(eP) <= uint32(cg)) {
		a3 = 1
		goto t
	}
	eQ = 3
	eR = int32(uint32(ay) >> (uint(eQ) % 32))
	eS = (eR - int32(uint32(cf)>>(uint(eQ)%32))) * (1 - cg)
	if eS != 0 {
		a3 = eS
		goto t
	}
	az = eR
	goto ci
ck:
	hM = m.G35
	if ax != hM {
		goto cm
	}
	if i != d {
		goto cn
	}
	o = 1
	goto b
cl:
	hJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hK = m.G20
	if hJ != hK {
		goto c
	}
	eV = m.Env.PyUnicode_Compare(m, i, d)
	a = m.M
	if eV != -1 {
		goto aD
	}
	hL = m.Env.PyErr_Occurred(m)
	a = m.M
	if hL == 0 {
		goto aD
	}
	goto M
cm:
	hR = m.G36
	if ax != hR {
		goto c
	}
	if i != d {
		goto co
	}
	o = 1
	goto b
cn:
	eW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hN = m.G35
	if eW == hN {
		hO = Fn6478(m, i, d)
		a = m.M
		o = hO
		goto b
	}
	hP = m.G36
	if eW != hP {
		goto c
	}
	hQ = Fn6479(m, i, d)
	a = m.M
	o = hQ
	goto b
co:
	eX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hS = m.G36
	if eX == hS {
		hT = Fn6480(m, i, d)
		a = m.M
		o = hT
		goto b
	}
	hU = m.G35
	if eX != hU {
		goto c
	}
	hV = Fn6481(m, i, d)
	a = m.M
	o = hV
	goto b
cd:
	h0 = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	a2 = h0
	goto ce
ca:
	e0 = 0 - aA
	goto cb
b7:
	p = Fn6473(m, h, g, 1)
	a = m.M
	if p != 0 {
		goto cp
	}
	aG = g
	aH = 693
	goto f
b9:
	aG = g
	aH = 692
	goto f
cp:
	e8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e8 {
		goto aF
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e9
	if e9 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aF:
	fa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fa {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fa + 1
cq:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fb
	h5 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Y = m.Env.PyObject_VectorcallMethod(m, h6, b+64, int32(-2147483647), fb)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fc {
		goto aG
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fd
	if fd != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aG:
	if Y == 0 {
		j = p
		k = g
		l = c
		n = 694
		goto a
	}
	fe = Fn6475(m, Y, p)
	a = m.M
	if !(0 <= fe) {
		aJ = p
		aK = Y
		aL = g
		aM = c
		aN = 694
		goto S
	}
	ff = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ff {
		goto aH
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fg
	if fg != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aH:
	if fe == 0 {
		h = p
		E = g
		goto bP
	}
	goto bR
bS:
	fh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fh {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fh + 1
cr:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	F = m.Env.PyObject_VectorcallMethod(m, ia, b+64, int32(-2147483647), cl)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fi {
		goto aI
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fj
	if fj != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	cm = 695
	if F == 0 {
		a8 = u
		a9 = p
		ba = g
		bb = c
		bc = cm
		bd = cl
		goto r
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fk {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fk + 1
cs:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cn
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	Z = m.Env.PyObject_VectorcallMethod(m, ic, b+64, int32(-2147483647), cn)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fl {
		goto aJ
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fm
	if fm != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aJ:
	if Z == 0 {
		aI = u
		be = p
		bf = cn
		bg = g
		bh = c
		bi = cm
		aa = F
		goto E
	}
	aB = Fn6461(m, d, Z, 0)
	a = m.M
	if aB == 0 {
		aI = u
		be = p
		bf = Z
		bg = g
		bh = c
		bi = cm
		aa = F
		goto E
	}
	fn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fn {
		goto aK
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fo
	if fo != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aK:
	id = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ie = m.G21
	if id == ie {
		goto ct
	}
	a4 = -2147483646
	G = u
	aE = 0
	a5 = b + 68
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	aF = Fn6282(m, G, a5, a4, 0)
	a = m.M
	Fn6265(m, aE)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ft {
		goto aL
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fu
	if fu != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aL:
	fv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fv {
		goto aM
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fw
	if fw != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aM:
	fx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fx {
		goto aN
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fy
	if fy != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aN:
	fz = 695
	if aF != 0 {
		goto cu
	}
	j = p
	k = g
	l = c
	n = fz
	goto a
ct:
	aC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fp {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fp + 1
cv:
	fq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fq {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = fq + 1
cw:
	co = 3
	cp = b + 64
	fr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fr {
		a4 = co
		G = aC
		aE = aD
		a5 = cp
		goto N
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fs
	if fs != 0 {
		a4 = co
		G = aC
		aE = aD
		a5 = cp
		goto N
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	a4 = co
	G = aC
	aE = aD
	a5 = cp
	goto N
cu:
	cq = 0
	Fn6335(m, aF, cq, cq, cq)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if !(fA <= 1073741823) {
		j = p
		k = g
		l = c
		n = fz
		goto a
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fB
	fC = 695
	if fB != 0 {
		j = p
		k = g
		l = c
		n = fC
		goto a
	}
	fD = p
	fE = aF
	fF = g
	fG = c
	fH = fC
	goto aj
}
func Fn7356(m *base.Module, l0 int32) int32 {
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
	cc = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[94])))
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
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[94]))) = l0
	bb = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[95]))) = bb
	bI = 0
	if bb != 0 {
		goto ao
	}
	g = bI
	h = 1
a:
	jG = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[94])))
	if f1 == 0 {
		goto ap
	}
	jH = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[95])))
	if g^1|base.B2i32(jI == 0) != 0 {
		bH = f1
		goto aq
	}
	ca = m.G1
	Fn7375(m, ca+16556, h, ca+1612)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[94])))
	if f2 == 0 {
		goto e
	}
	bH = f2
aq:
	jJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[94]))) = 0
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
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[94])))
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
	m.Env.PyErr_SetString(m, ga, f8+88822)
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
	ch = m.Env.PyImport_AddModuleRef(m, cg+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[96]))) = ch
	if ch == 0 {
		g = bI
		h = 1
		goto a
	}
	ci = m.G1
	cj = m.Env.PyImport_AddModuleRef(m, ci+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[97]))) = cj
	if cj == 0 {
		g = bI
		h = 1
		goto a
	}
	ck = 0
	bJ = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[94])))
	gc = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[96])))
	gd = m.Env.PyObject_SetAttrString(m, gb, bJ+76223, gc)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bL + 16561
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bL + 49329
	cm = d + 48
	gf = m.Env.PyOS_snprintf(m, cm, int32(200), bL+66380, d+cl)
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
	*(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[98]))) = cp
	if cp == 0 {
		g = co
		h = 1
		goto a
	}
	cq = 0
	cr = m.G1
	cs = m.Env.PyBytes_FromStringAndSize(m, cr+95378, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[99]))) = cs
	if cs == 0 {
		g = cq
		h = 1
		goto a
	}
	ct = 0
	cu = m.G1
	cv = m.Env.PyUnicode_FromStringAndSize(m, cu+95378, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[100]))) = cv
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
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(gi+401376+bO))))
	al = cx
	bc = gj | 65280
	V = bO + 1
aw:
	if bc&1 == 0 {
		goto ax
	}
	gk = m.G1
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk+401376+V))))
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
	gr = int32(*(*uint16)(unsafe.Add(a, uint32(gq+400848+bg))))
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
	cA = gm + 401376 + V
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
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(gn+401376+V+2))))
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
	m.Env.PyErr_SetString(m, jF, jD+64509)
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
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(cI+401328+bj+44))))
	cJ = gu & 127
	cK = m.Env.PyBytes_FromStringAndSize(m, aD+bW, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cI+893380+bj+672))) = cK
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
	*(*int32)(unsafe.Add(a, uint32(gt+893380+bg+148))) = bi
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
	gw = *(*int32)(unsafe.Add(a, uint32(gv+893380+bZ)))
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
	gy = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = gy
	cR = 1
	aF = m.Env.PyTuple_Pack(m, cR, d)
	a = m.M
	if aF == 0 {
		goto aK
	}
	cS = m.G1
	cT = Fn7357(m, 0, cS+746448, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[101]))) = cT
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
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[101])))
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
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[102])))
	if gF == 0 {
		goto aN
	}
	b0 = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[94])))
	gH = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[103])))
	gI = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[104])))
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
	gL = m.Env.PyDict_GetItemString(m, b1, gK+16561)
	a = m.M
	if gL != 0 {
		goto aO
	}
	cX = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[94])))
	gN = m.Env.PyDict_SetItemString(m, b1, cX+16561, gM)
	a = m.M
	if gN < 0 {
		goto c
	}
aO:
	gO = Fn7358(m)
	a = m.M
	if gO < 0 {
		goto c
	}
	gP = Fn7359(m)
	a = m.M
	if gP < 0 {
		goto c
	}
	gQ = Fn7360(m)
	a = m.M
	if gQ < 0 {
		goto c
	}
	gR = Fn7361(m)
	a = m.M
	if gR < 0 {
		goto c
	}
	gS = Fn7362(m)
	a = m.M
	if gS < 0 {
		goto c
	}
	gT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[105])))
	aG = 0
	am = Fn7363(m, gU, aG, aG, aG, aG)
	a = m.M
	if am == aG {
		goto c
	}
	cY = 0
	cZ = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[95])))
	gW = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[106])))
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
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[107])))
	an = Fn7363(m, gZ, aH, aH, aH, aH)
	a = m.M
	if an == 0 {
		g = b2
		h = 2
		goto a
	}
	c2 = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[95])))
	g1 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[106])))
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
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[108])))
	ao = Fn7363(m, g4, aI, aI, aI, aI)
	a = m.M
	if ao == 0 {
		g = b2
		h = 3
		goto a
	}
	c5 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[95])))
	g6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[108])))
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
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[109])))
	aq = Fn7363(m, g9, ap, ap, ap, ap)
	a = m.M
	if aq == 0 {
		g = b2
		h = 4
		goto a
	}
	c8 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[95])))
	hb = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[109])))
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
	hd = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = hd
	bk = 1
	he = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[111])))
	hf = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[112])))
	W = Fn7363(m, he, d+48, bk, hf, bk)
	a = m.M
	if W == 0 {
		g = bk
		h = 6
		goto a
	}
	db = 6
	hg = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[110])))
	ar = Fn7364(m, W, dc)
	a = m.M
	if ar == 0 {
		ad = W
		ae = db
		af = ap
		goto g
	}
	dd = 0
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[95])))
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
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[106])))
	J = Fn7365(m, hl)
	a = m.M
	if J == 0 {
		g = bk
		h = 9
		goto a
	}
	hm = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[113])))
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
	dm = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[114])))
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
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[110])))
	as = Fn7365(m, h2)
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
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[115])))
	hu = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[116])))
	u = Fn7368(m, v, s, dE, dE, hu, dC)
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
	s = Fn7366(m, i)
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
	v = Fn7367(m, s)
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
	hw = m.Env.PyDict_SetItemString(m, u, hv+76538, i)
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
	hx = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[117])))
	hy = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[116])))
	hz = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[95])))
	hA = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[118])))
	K = Fn7369(m, aJ+746320, b4, hx, b4, hy, hz, hA)
	a = m.M
	if K == 0 {
		fD = b4
		fE = 0
		goto E
	}
	hB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hD = m.G9
	hE = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[119])))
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
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[115])))
	Y = Fn7370(m, v, hI, s, u)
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
	hK = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[95])))
	hL = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[115])))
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
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[106])))
	L = Fn7365(m, hO)
	a = m.M
	if L == 0 {
		g = 1
		h = 20
		goto a
	}
	hP = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[120])))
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
	d2 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[121])))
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
	c = Fn7366(m, j)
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
	e = Fn7367(m, c)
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
	ed = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[121])))
	hX = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[116])))
	hY = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[122])))
	b = Fn7368(m, e, c, ed, ed, hX, hY)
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
	h0 = m.Env.PyDict_SetItemString(m, b, hZ+76538, j)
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
	h3 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = h5
	jQ = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(d)+76)) = jS
	h6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = h6
	aK = Fn7371(m, d+48, 10)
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
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = as
	at = Fn7372(m, h8, d+52, -2147483646)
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
	ia = m.G9
	ib = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[131])))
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
	ie = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[132])))
	ig = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[133])))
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
	ii = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[134])))
	ij = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[116])))
	ik = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[95])))
	il = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[135])))
	F = Fn7369(m, aL+746336, 1, ii, eF, ij, ik, il)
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
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[136])))
	iq = Fn7373(m, b, ip, F)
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
	ir = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[137])))
	is = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[116])))
	it = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[95])))
	iu = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[138])))
	N = Fn7369(m, aN+746352, bo, ir, bo, is, it, iu)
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
	ix = m.G9
	iy = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[139])))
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
	iB = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[140])))
	iC = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[116])))
	iD = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[95])))
	iE = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[141])))
	G = Fn7369(m, aO+746368, bp, iB, bp, iC, iD, iE)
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
	iI = m.G9
	iJ = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[142])))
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
	iM = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[143])))
	iN = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[116])))
	iO = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[95])))
	iP = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[144])))
	H = Fn7369(m, aP+746384, bq, iM, bq, iN, iO, iP)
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
	iT = m.G9
	iU = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[145])))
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
	iX = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[146])))
	iY = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[116])))
	iZ = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[95])))
	i0 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[147])))
	O = Fn7369(m, aQ+746400, br, iX, br, iY, iZ, i0)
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
	i3 = m.G9
	i4 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[148])))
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
	i7 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[149])))
	i8 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[116])))
	i9 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[95])))
	ja = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[150])))
	I = Fn7369(m, aR+746416, bs, i7, bs, i8, i9, ja)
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
	je = m.G9
	jf = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[151])))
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
	ji = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[152])))
	jj = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[116])))
	jk = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[95])))
	jl = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[153])))
	au = Fn7369(m, aS+746432, bt, ji, bt, jj, jk, jl)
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
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[154])))
	ac = Fn7372(m, jo, d+52, -2147483647)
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
	jq = m.G9
	jr = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[155])))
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
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[121])))
	P = Fn7370(m, e, jv, c, b)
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
	Fn7374(m, f, P)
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
	jx = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[95])))
	jy = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[121])))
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
	jA = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[95])))
	jB = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[156])))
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
	m.Env.PyErr_SetString(m, jN, jL+16556)
	a = m.M
	goto e
ar:
	f5 = 0
	goto as
}
func Fn10142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e5, b, aw, e6, aZ, a0, bT, a1, bU, a2, bV, a3, bW, a4, bX, a5 int32
	var bY, e7, bZ, e8, b0, e9, b1, fa, b2, t, fb, a6, fc, a7, fd, a8 int32
	var fe, a9, ff, ax, b3, ba, bb, b4, bc, b5, bd, b6, be, b7, bf, b8 int32
	var fg, b9, fh, ca, Y, fi, cb, cc, fj, fk, fl, c, bg, bh, bi, h int32
	var u, cd, ce, fm, fn, i, cf, cg, bj, ch, ci, cj, fo, fp, Z, ck int32
	var bk, cl, cm, cn, v, fq, co, fr, cp, fs, ft, ay, l, bl, cq, fu int32
	var bm, cr, fv, cs, fw, fx, f, az, ct, cu, fy, aA, fz, fA, fB, cv int32
	var fC, fD, cw, fE, cx, fF, fG, k, bn, fH, fI, fJ, cy, cz, w, fK int32
	var cA, cB, fL, fM, fN, fO, cC, g, fP, cD, cE, x, cF, cG, cH, aB int32
	var fQ, y, cI, fR, aC, bo, cJ, cK, cL, cM, aa, J, cN, cO, bp, ab int32
	var cP, cQ, cR, cS, cT, cU, cV, cW, cX, aD, fS, bq, z, fT, cY, br int32
	var cZ, bs, c0, fU, A, B, C, fV, c1, fW, c2, fX, fY, D, fZ, f0 int32
	var c3, bt, bu, f1, f2, c4, c5, f3, f4, ac, c6, f5, c7, f6, c8, f7 int32
	var f8, aE, f9, aF, ga, gb, n, gc, gd, c9, bv, da, ge, gf, gg, gh int32
	var gi, ad, gj, gk, db, dc, gl, gm, gn, gp, gq, d, gr, gs, dd, de int32
	var gt, df, gu, dg, gv, ae, gw, dh, gx, gy, gz, bw, gA, gB, gC, di int32
	var dj, dk, gD, dl, gE, aG, bx, gF, dm, dn, gG, do, dp, af, dq, by int32
	var bz, bA, gH, gI, bB, dr, gJ, bC, gK, gL, gM, ds, dt, du, gN, gO int32
	var gP, gQ, gR, gS, dv, gT, dw, gU, gV, gW, gX, gY, dx, gZ, g0, g1 int32
	var g2, g3, g4, p, g5, g6, dy, g7, g8, g9, dz, ha, hb, dA, dB, dC int32
	var hc, hd, dD, he, hf, dE, hg, hh, hi, hj, dF, dG, ag, bD, hk, hl int32
	var bE, hm, hn, bF, ho, hp, E, dH, e, hq, dI, dJ, dK, dL, dM, dN int32
	var K, L, dO, dP, dQ, dR, dS, dT, dU, hr, dV, hs, dW, ht, hu, hv int32
	var dX, hw, hx, hy, hz, N, dY, dZ, d0, d1, q, r, F, G, hA, hB int32
	var d2, bG, bH, bI, ah, o, d3, d4, d5, d6, hC, hD, hE, hF, hG, bJ int32
	var d7, d8, hH, bK, hI, hJ, O, P, Q, d9, ea, hK, bL, hL, ai, eb int32
	var ec, hM, hN, hO, bM, s, hP, hQ, aH, aI, ed, ee, ef, eg, aj, R int32
	var eh, ei, hR, H, ej, ek, el, em, en, eo, ep, eq, hS, S, ak, T int32
	var U, I, V, W, X, aJ, er, es, bN, bO, bP, al, bQ, bR, aK, et int32
	var eu, aL, ev, ew, ex, am, an, ao, j, ap, aq, ey, ez, eA, eB, eC int32
	var eD, eE, eF, aM, eG, eH, aN, eI, eJ, aO, eK, eL, aP, eM, eN, aQ int32
	var eO, eP, aR, eQ, eR, ar, aS, hT, hU, hV, aT, eS, eT, aU, eU, eV int32
	var aV, eW, eX, aW, eY, eZ, aX, e0, e1, aY, e2, e3, e4, as, at int32
	var bS, hW, hX, hY int64
	var hZ, h0, au, av float64
	_, _, _ = fi, fl, hV
	e5 = m.G0
	b = e5 - 160
	m.G0 = b
	bS = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bS
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	aw = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e6
	hW = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hW
	hX = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hY
	if l3 == 0 {
		goto P
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aZ < 0 {
		goto o
	}
	if aZ == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	case 3:
		goto T
	case 4:
		goto U
	case 5:
		goto V
	case 6:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 8577
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 24961
	fi = base.B2i32(l2 < 5)
	if l2 < 5 {
		goto aD
	}
	cb = Y + 7248
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cb
	if l2 < 5 {
		goto aF
	}
	cc = 6
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cc
	fj = m.G10
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_Format(m, fk, Y+94797, b)
	a = m.M
k:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aU == 0 {
		goto p
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eU {
		goto p
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eV
	if eV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
p:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aV == 0 {
		goto q
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eW {
		goto q
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eX
	if eX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
q:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aW == 0 {
		goto r
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eY {
		goto r
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eZ
	if eZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
r:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aX == 0 {
		goto s
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e0 {
		goto s
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e1
	if e1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
s:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aY == 0 {
		goto t
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e2 {
		goto t
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e3
	if e3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
t:
	e4 = m.G1
	Fn10076(m, e4+8539, 232, e4+4010)
	a = m.M
	as = b
	at = 0
l:
	m.G0 = as + 160
	return at
o:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aT == 0 {
		goto k
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eS {
		goto k
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eT
	if eT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto k
f:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS + 8577
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS + 24961
	hT = m.G10
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, aS+94797, b+48)
	a = m.M
	goto o
c:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+120))
	h = *(*int32)(unsafe.Add(a, uint32(b)+112))
	u = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = u
	cd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cd {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cd + 1
aH:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ce
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	i = m.Env.PyObject_VectorcallMethod(m, fn, b+80, int32(-2147483647), ce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	cf = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cf {
		goto W
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cg
	if cg != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bj
	ch = 252
	if i == bj {
		ag = bj
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ci {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ci + 1
aI:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cj
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	Z = m.Env.PyObject_VectorcallMethod(m, fp, b+80, int32(-2147483647), cj)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(i)))
	if ck < 1073741824 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
u:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	if Z == v {
		ag = v
		goto g
	}
	fq = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[163])))
	fr = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if cp == 0 {
		goto aK
	}
	fs = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, bi, co)
	a = m.M
	ay = fs
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ay
	if ay == 0 {
		goto X
	}
	l = m.Env.PyList_New(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	if l == 0 {
		goto X
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(bl))) = Z
	cq = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cq {
		bm = bl
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cq + 1
	fu = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bm = fu
aM:
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = bh
	cr = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cr {
		cs = bm
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cr + 1
	fv = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cs = fv
aN:
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = bg
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[164])))
	f = m.Env.PyUnicode_Join(m, fx, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f
	az = 0
	if f == az {
		T = az
		U = az
		I = b
		V = az
		W = v
		X = ch
		goto h
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ct {
		goto Y
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cu
	if cu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fy = m.G11
	aA = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < aA {
		goto Z
	}
	fz = m.G11
	*(*int32)(unsafe.Add(a, uint32(fz))) = aA + 1
	if aA == 1073741823 {
		goto Z
	}
	fA = m.G11
	*(*int32)(unsafe.Add(a, uint32(fA))) = aA + 2
Z:
	fB = m.G5
	cv = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < cv {
		goto aO
	}
	fC = m.G5
	*(*int32)(unsafe.Add(a, uint32(fC))) = cv + 1
aO:
	fD = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[165])))
	fE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if cx == 0 {
		goto aP
	}
	fF = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, h, cw)
	a = m.M
	k = fF
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	bn = 258
	fH = m.G5
	fI = m.G11
	if k == 0 {
		S = fI
		ak = fH
		goto i
	}
	fJ = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[166])))
	w = m.Env.X_PyType_Lookup(m, cy, cz)
	a = m.M
	if w == 0 {
		goto aR
	}
	fK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fK)+136))
	if cA != 0 {
		goto aS
	}
	cB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cB {
		g = w
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cB + 1
	g = w
aa:
	fP = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[167])))
	x = m.Env.X_PyType_Lookup(m, cD, cE)
	a = m.M
	if x == 0 {
		goto aT
	}
	cF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+136))
	if cG != 0 {
		goto aU
	}
	cH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cH {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cH + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = x
	y = x
	cI = cF
aW:
	fR = m.G21
	if cI == fR {
		goto aX
	}
	aa = y
	J = 0
	cN = b + 84
	cO = -2147483648
aY:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	ab = Fn10068(m, aa, cN, cO, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ab
	if J == bp {
		goto v
	}
	cP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cP {
		goto v
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cQ
	if cQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	cR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cR {
		goto ab
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cS
	if cS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ab:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cT
	if ab == cT {
		goto w
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cU {
		goto ac
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cV
	if cV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cW {
		goto ad
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cX
	if cX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ad:
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	bq = fS
aZ:
	z = *(*int32)(unsafe.Add(a, uint32(bq)))
	if z == 0 {
		goto a0
	}
	fT = m.G5
	if z != fT {
		goto a1
	}
a0:
	cY = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if cY != 0 {
		bq = cY
		goto aZ
	}
	br = 0
	A = br
	B = br
	C = br
a2:
	fV = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[168])))
	fW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if c2 == 0 {
		goto a3
	}
	fX = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, h, c1)
	a = m.M
	D = fX
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = D
	fZ = m.G11
	f0 = m.G5
	c3 = 260
	bt = 0
	if D == bt {
		q = fZ
		r = f0
		F = bt
		G = c3
		goto d
	}
	bu = m.Env.PySequence_Contains(m, D, f)
	a = m.M
	f1 = m.G11
	f2 = m.G5
	if bu < 0 {
		q = f1
		r = f2
		F = bt
		G = c3
		goto d
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c4 {
		goto ae
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c5
	if c5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	f3 = m.G11
	f4 = m.G12
	if bu == 1 {
		goto a5
	}
	ac = f3
a6:
	c6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c6 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = c6 + 1
a7:
	f5 = m.G11
	c7 = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < c7 {
		goto af
	}
	f6 = m.G11
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = c8
	if c8 != 0 {
		goto af
	}
	f7 = m.G11
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	f8 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[168])))
	f9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(f9)+72))
	if bu != 1 {
		goto a8
	}
	if aF == 0 {
		goto a9
	}
	ga = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, h, aE)
	a = m.M
	n = ga
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = n
	gc = m.G12
	gd = m.G5
	c9 = 262
	bv = 0
	if n == bv {
		q = gc
		r = gd
		F = bv
		G = c9
		goto d
	}
	da = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ge = m.G9
	if da == ge {
		goto bb
	}
	gf = m.G32
	if da != gf {
		goto bc
	}
bb:
	gg = m.Env.PyDict_GetItemRef(m, n, f, b+80)
	a = m.M
	if gg != 0 {
		goto j
	}
	gh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(gh)+87)))
	if gi&4 == 0 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	ad = m.Env.PyTuple_Pack(m, int32(1), b+32)
	a = m.M
	if ad == 0 {
		goto j
	}
	gj = m.G46
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	m.Env.PyErr_SetObject(m, gk, ad)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < db {
		goto j
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dc
	if dc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	gl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = gl
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	gr = m.G12
	gs = m.G5
	if d == 0 {
		q = gr
		r = gs
		F = bv
		G = c9
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dd {
		goto ah
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = de
	if de != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gt = m.G5
	df = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < df {
		goto ai
	}
	gu = m.G5
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = dg
	if dg != 0 {
		goto ai
	}
	gv = m.G5
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
ai:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gw = m.G33
	if ae != gw {
		goto be
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gx = m.G33
	if dh != gx {
		goto bf
	}
	hZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	h0 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	gy = m.G12
	if base.F64_eq(h0, hZ) != 0 {
		goto e
	}
	e = gy
a:
	hq = m.G11
	dI = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < dI {
		K = e
		L = d
		goto m
	}
	dJ = m.G11
	dK = dI + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dK
	if dK != 0 {
		K = e
		L = d
		goto m
	}
	dL = e
	dM = d
	dN = dJ
bg:
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	K = dL
	L = dM
m:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dO
	if B == dO {
		goto x
	}
	dP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dP {
		goto x
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dQ
	if dQ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	if A == 0 {
		goto y
	}
	dR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dR {
		goto y
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dS
	if dS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	if C == 0 {
		goto z
	}
	dT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dT {
		goto z
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dU
	if dU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	hr = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[169])))
	hs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hs)+64))
	if dW != 0 {
		goto bh
	}
	ht = m.Env.PyObject_Call(m, g, dV, int32(0))
	a = m.M
	N = ht
aj:
	dY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dY {
		goto ak
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dZ
	if dZ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ak:
	if N != 0 {
		goto bi
	}
	T = ac
	U = L
	I = b
	V = K
	W = f
	X = bn
h:
	aJ = *(*int32)(unsafe.Add(a, uint32(I)+156))
	if aJ == 0 {
		goto A
	}
	er = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < er {
		goto A
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = es
	if es != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
A:
	bN = T
	bO = U
	bP = W
	al = I
	bQ = V
	bR = X
al:
	aK = *(*int32)(unsafe.Add(a, uint32(al)+152))
	if aK == 0 {
		goto B
	}
	et = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < et {
		goto B
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eu
	if eu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
B:
	aL = *(*int32)(unsafe.Add(a, uint32(al)+148))
	if aL == 0 {
		goto C
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ev {
		goto C
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ew
	if ew != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
C:
	ex = m.G1
	Fn10076(m, ex+8539, bR, ex+4010)
	a = m.M
	am = bN
	an = bO
	ao = bP
	j = al
	ap = 0
	aq = bQ
bj:
	if ao == 0 {
		goto D
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ey {
		goto D
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ez
	if ez != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
D:
	if am == 0 {
		goto E
	}
	eA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eA {
		goto E
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eB
	if eB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
E:
	if aq == 0 {
		goto F
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eC {
		goto F
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eD
	if eD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
F:
	if an == 0 {
		goto G
	}
	eE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eE {
		goto G
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eF
	if eF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
G:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+112))
	if aM == 0 {
		goto H
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eG {
		goto H
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eH
	if eH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
H:
	aN = *(*int32)(unsafe.Add(a, uint32(j)+116))
	if aN == 0 {
		goto I
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eI {
		goto I
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eJ
	if eJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
I:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+120))
	if aO == 0 {
		goto J
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eK {
		goto J
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eL
	if eL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
J:
	aP = *(*int32)(unsafe.Add(a, uint32(j)+124))
	if aP == 0 {
		goto K
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eM {
		goto K
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eN
	if eN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if aQ == 0 {
		goto L
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eO {
		goto L
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eP
	if eP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
L:
	aR = *(*int32)(unsafe.Add(a, uint32(j)+132))
	if aR == 0 {
		as = j
		at = ap
		goto l
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eQ {
		as = j
		at = ap
		goto l
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eR
	if eR != 0 {
		as = j
		at = ap
		goto l
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	as = j
	at = ap
	goto l
P:
	switch l2 + -5 {
	case 0:
		ba = 0
		goto am
	case 1:
		goto bk
	default:
		goto aC
	}
Q:
	e7 = m.G1
	bZ = 0
	e8 = Fn10125(m, l3, l1+l2<<2, b+80, b+112, l2, aZ, e7+8577, bZ)
	a = m.M
	if e8 < bZ {
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b0 != 0 {
		t = b0
		goto bl
	}
	e9 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < b1 {
		goto bm
	}
	fa = m.G5
	*(*int32)(unsafe.Add(a, uint32(fa))) = b1 + 1
bm:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b2
	t = b2
bl:
	if 4 < uint32(l2) {
		c = t
		goto c
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if fb != 0 {
		goto bn
	}
	ar = l2
	goto f
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bY {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bY + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a5
	goto Q
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < bX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = bX + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	goto R
T:
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < bW {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = bW + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a3
	goto S
U:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < bV {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = bV + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a2
	goto T
V:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bU {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bU + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a1
	goto U
aB:
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bT {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bT + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a0
	goto V
bn:
	a6 = l2 + 1
	if a6 == 5 {
		c = t
		goto c
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b+112+a6<<2)))
	if fc == 0 {
		ar = a6
		goto f
	}
	a7 = l2 + 2
	if a7 == 5 {
		c = t
		goto c
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b+112+a7<<2)))
	if fd == 0 {
		ar = a7
		goto f
	}
	a8 = l2 + 3
	if a8 == 5 {
		c = t
		goto c
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b+112+a8<<2)))
	if fe == 0 {
		ar = a8
		goto f
	}
	a9 = l2 + 4
	if a9 == 5 {
		c = t
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b+112+a9<<2)))
	if ff == 0 {
		ar = a9
		goto f
	}
	c = t
	goto c
am:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < b4 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = b4 + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b5 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = b5 + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b6 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b6 + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < b7 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = b7 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < b8 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = b8 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bf
	if ba != 0 {
		c = ba
		goto c
	}
	fg = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < b9 {
		goto bz
	}
	fh = m.G5
	*(*int32)(unsafe.Add(a, uint32(fh))) = b9 + 1
bz:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ca
	c = ca
	goto c
bk:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < b3 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = b3 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ax
	ba = ax
	goto am
aD:
	cb = Y + 7675
	goto aE
aF:
	cc = 5
	goto aG
i:
	T = S
	U = ak
	I = b
	V = S
	W = f
	X = bn
	goto h
an:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d9
	ea = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[170])))
	bL = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[171])))
	hL = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, hK, bL, hL)
	a = m.M
	if ai == d9 {
		goto bB
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eb {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = eb + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	s = ai
bD:
	hP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hQ = m.G21
	if hP == hQ {
		goto bE
	}
	aj = s
	R = 0
	eh = -2147483648
	ei = b + 80 | 4
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	hR = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[172])))
	if H == 0 {
		goto bG
	}
	ej = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ej {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ej + 1
bH:
	ek = m.Env.PyObject_Vectorcall(m, aj, ei, eh, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ek
	if R == 0 {
		goto M
	}
	el = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < el {
		goto M
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = em
	if em != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	en = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < en {
		goto ao
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eo
	if eo != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ao:
	ep = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ep {
		goto ap
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eq
	if eq != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if ek != 0 {
		goto bI
	}
bG:
	T = O
	U = P
	I = b
	V = Q
	W = f
	X = 267
	goto h
d:
	Fn10057(m, F)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn10057(m, hA)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn10057(m, hB)
	a = m.M
	d2 = m.G1
	Fn10076(m, d2+8539, G, d2+4010)
	a = m.M
	Fn10131(m, aD, b+156, b+152, b+148)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	ah = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if ah == 0 {
		goto N
	}
	o = Fn10121(m, g, ah, 0)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d3 {
		goto aq
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d4
	if d4 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aq:
	d5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d5 {
		goto ar
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d6
	if d6 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ar:
	if o == 0 {
		goto N
	}
	hC = m.G12
	if o == hC {
		goto as
	}
	hD = m.G11
	if o == hD {
		goto as
	}
	hE = m.G5
	if o != hE {
		goto bJ
	}
as:
	hF = m.G12
	bJ = base.B2i32(o == hF)
bK:
	d7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < d7 {
		goto at
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = d8
	if d8 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
at:
	if bJ < 0 {
		goto N
	}
	if bJ != 0 {
		goto bL
	}
	hH = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10132(m, hH, bG, bH, bI)
	a = m.M
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bK
N:
	Fn10133(m, aD, B, A, C)
	a = m.M
	hI = m.G11
	T = q
	U = r
	I = b
	V = hI
	W = f
	X = bn
	goto h
n:
	dH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dH {
		e = E
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dH + 1
	e = E
	goto a
au:
	hp = m.G11
	E = hp
	goto n
O:
	ho = m.G12
	if bF != 0 {
		E = ho
		goto n
	}
	goto au
e:
	hn = m.G11
	e = hn
	goto a
b:
	bE = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bE
	hm = m.G12
	if bE != 0 {
		e = bE
		goto a
	}
	q = hm
	r = d
	F = 0
	G = 263
	goto d
bM:
	hk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = hk - hl
	goto O
g:
	bD = 0
	T = bD
	U = bD
	I = b
	V = bD
	W = ag
	X = ch
	goto h
aJ:
	bk = ck + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cm = bk
bO:
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cn
	if cn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto u
bN:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cl {
		goto u
	}
	cm = cl
	goto bO
aK:
	ft = m.Env.PyObject_GetAttr(m, bi, co)
	a = m.M
	ay = ft
	goto aL
X:
	dF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dF {
		ag = v
		goto g
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dG
	if dG != 0 {
		ag = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	ag = v
	goto g
aP:
	fG = m.Env.PyObject_GetAttr(m, h, cw)
	a = m.M
	k = fG
	goto aQ
av:
	hi = m.G5
	hj = m.G11
	S = hj
	ak = hi
	goto i
aS:
	fN = m.G5
	fO = m.G11
	cC = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, w, k, cy)
	a = m.M
	if cC == 0 {
		S = fO
		ak = fN
		goto i
	}
	g = cC
	goto aa
aR:
	fL = m.G4
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	m.Env.PyErr_SetObject(m, fM, cz)
	a = m.M
	goto av
w:
	dD = *(*int32)(unsafe.Add(a, uint32(g)))
	he = m.G5
	hf = m.G11
	if 1073741823 < dD {
		S = hf
		ak = he
		goto i
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dE
	hg = m.G5
	hh = m.G11
	if dE != 0 {
		S = hh
		ak = hg
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto av
aT:
	hc = m.G4
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	m.Env.PyErr_SetObject(m, hd, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto w
aU:
	aB = m.T0[cG].(func(*base.Module, int32, int32, int32) int32)(m, x, k, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aB
	if aB == 0 {
		goto w
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	y = aB
	cI = fQ
	goto aW
aX:
	aC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cJ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cJ + 1
bP:
	cK = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cK {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cK + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aC
	cL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cL {
		goto aw
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cM
	if cM != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aw:
	aa = aC
	J = bo
	cN = b + 80
	cO = 1
	goto aY
a1:
	cZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cZ {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = cZ + 1
bR:
	bs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = c0 + 1
bS:
	fU = m.Env.PyException_GetTraceback(m, z)
	a = m.M
	A = z
	B = bs
	C = fU
	goto a2
a3:
	fY = m.Env.PyObject_GetAttr(m, h, c1)
	a = m.M
	D = fY
	goto a4
a5:
	ac = f4
	goto a6
a8:
	if aF == 0 {
		goto bT
	}
	g3 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, h, aE)
	a = m.M
	p = g3
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = p
	g5 = m.G11
	g6 = m.G5
	dy = 265
	if p != 0 {
		goto bV
	}
	q = g5
	r = g6
	F = 0
	G = dy
	goto d
a9:
	gb = m.Env.PyObject_GetAttr(m, h, aE)
	a = m.M
	n = gb
	goto ba
bc:
	gq = m.Env.PyObject_GetItem(m, n, f)
	a = m.M
	d = gq
	goto ag
j:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = gp
	goto ag
bd:
	gm = m.G46
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	m.Env.PyErr_SetObject(m, gn, f)
	a = m.M
	goto j
be:
	gD = m.G34
	if ae != gD {
		goto bW
	}
	if d == c {
		goto e
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gE = m.G34
	if dl != gE {
		goto bX
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aG != bx {
		goto bY
	}
	af = int32(uint32(aG) >> 3)
bZ:
	if af == 0 {
		goto au
	}
	if af == 1 {
		goto bM
	}
	dq = af<<2 + 8
	by = af
	bz = d + dq
	bA = c + dq
b0:
	gH = *(*int32)(unsafe.Add(a, uint32(bz)))
	gI = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = gH - gI
	if uint32(by) < 2 {
		bF = bB
		goto O
	}
	dr = -4
	if bB == 0 {
		by = by + -1
		bz = bz + dr
		bA = bA + dr
		goto b0
	}
	bF = bB
	goto O
bf:
	gz = m.G34
	if dh != gz {
		goto b
	}
	au = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bw) {
		goto b1
	}
	gA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gB = m.G12
	if base.F64_eq(au, base.F64_convert_i32_s(gA*(1-bw&3))) != 0 {
		goto e
	}
	e = gB
	goto a
b1:
	gC = m.G12
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(au)<<1) {
		e = gC
		goto a
	}
	di = bw & 3
	if base.F64_ge(au, float64(0)) == 0 {
		goto b2
	}
	dj = m.G12
	if 1 < uint32(di) {
		e = dj
		goto a
	}
	if base.F64_lt(au, float64(1.073741824e+09)) == 0 {
		goto b
	}
	e = dj
	goto a
b2:
	dk = m.G12
	if di == 0 {
		e = dk
		goto a
	}
	if base.F64_gt(au, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = dk
	goto a
bW:
	gN = m.G20
	if ae != gN {
		goto b3
	}
	if d == c {
		goto e
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gP = m.G20
	if gO != gP {
		goto b
	}
	gQ = m.G12
	gR = m.G11
	gS = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if gS != 0 {
		goto b4
	}
	dv = gQ
b5:
	e = dv
	goto a
bX:
	gJ = m.G33
	if dl != gJ {
		goto b
	}
	av = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bC) {
		goto b6
	}
	gK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gL = m.G12
	if base.F64_ne(av, base.F64_convert_i32_s(gK*(1-bC&3))) != 0 {
		e = gL
		goto a
	}
	goto e
bY:
	gF = m.G12
	dm = 3
	dn = aG & dm
	if dn != bx&dm {
		E = gF
		goto n
	}
	gG = m.G12
	do = 3
	dp = int32(uint32(aG) >> (uint(do) % 32))
	if base.B2i32(dp-int32(uint32(bx)>>(uint(do)%32)) != 0)&base.B2i32(dn != 1) != 0 {
		E = gG
		goto n
	}
	af = dp
	goto bZ
b6:
	gM = m.G12
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(av)<<1) {
		e = gM
		goto a
	}
	ds = bC & 3
	if base.F64_ge(av, float64(0)) == 0 {
		goto b7
	}
	dt = m.G12
	if 1 < uint32(ds) {
		e = dt
		goto a
	}
	if base.F64_lt(av, float64(1.073741824e+09)) != 0 {
		e = dt
		goto a
	}
	goto b
b7:
	du = m.G12
	if ds == 0 {
		e = du
		goto a
	}
	if base.F64_gt(av, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = du
	goto a
b3:
	gT = m.G35
	if ae != gT {
		goto b8
	}
	if d == c {
		goto e
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gU = m.G35
	if dw != gU {
		goto b9
	}
	gV = Fn10143(m, d, c)
	a = m.M
	e = gV
	goto a
b4:
	dv = gR
	goto b5
b8:
	gY = m.G36
	if ae != gY {
		goto b
	}
	if d == c {
		goto e
	}
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gZ = m.G36
	if dx != gZ {
		goto ca
	}
	g0 = Fn10145(m, d, c)
	a = m.M
	e = g0
	goto a
b9:
	gW = m.G36
	if dw != gW {
		goto b
	}
	gX = Fn10144(m, d, c)
	a = m.M
	e = gX
	goto a
ca:
	g1 = m.G35
	if dx != g1 {
		goto b
	}
	g2 = Fn10146(m, d, c)
	a = m.M
	e = g2
	goto a
bT:
	g4 = m.Env.PyObject_GetAttr(m, h, aE)
	a = m.M
	p = g4
	goto bU
bV:
	g7 = m.Env.PyObject_SetItem(m, p, f, c)
	a = m.M
	g8 = m.G11
	g9 = m.G5
	if g7 < 0 {
		q = g8
		r = g9
		F = p
		G = dy
		goto d
	}
	dz = *(*int32)(unsafe.Add(a, uint32(p)))
	ha = m.G11
	hb = m.G5
	if 1073741823 < dz {
		K = ha
		L = hb
		goto m
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dA
	dB = m.G11
	dC = m.G5
	if dA != 0 {
		K = dB
		L = dC
		goto m
	}
	dL = dB
	dM = dC
	dN = p
	goto bg
bh:
	hu = m.G1
	hv = m.Env.Py_EnterRecursiveCall(m, hu+12646)
	a = m.M
	if hv != 0 {
		goto ax
	}
	dX = m.T0[dW].(func(*base.Module, int32, int32, int32) int32)(m, g, dV, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dX != 0 {
		N = dX
		goto aj
	}
	hw = m.Env.PyErr_Occurred(m)
	a = m.M
	if hw != 0 {
		goto ax
	}
	hx = m.G1
	hy = m.G14
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	m.Env.PyErr_SetString(m, hz, hx+45831)
	a = m.M
ax:
	N = 0
	goto aj
bi:
	d0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d0 {
		goto ay
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d1
	if d1 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ay:
	O = ac
	P = L
	Q = K
	goto an
bL:
	Fn10057(m, bG)
	a = m.M
	Fn10057(m, bH)
	a = m.M
	Fn10057(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	Fn10133(m, aD, B, A, C)
	a = m.M
	hJ = m.G11
	O = q
	P = r
	Q = hJ
	goto an
bJ:
	hG = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bJ = hG
	goto bK
bB:
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec == 0 {
		goto az
	}
	hM = m.G15
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_GivenExceptionMatches(m, ec, hN)
	a = m.M
	if hO != 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	bN = O
	bO = P
	bP = f
	al = b
	bQ = Q
	bR = 267
	goto al
az:
	bM = Fn10078(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bM
	if bM == 0 {
		bN = O
		bO = P
		bP = f
		al = b
		bQ = Q
		bR = 267
		goto al
	}
	s = bM
	goto bD
cb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
bE:
	aH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ed {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ed + 1
cc:
	ee = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ee {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ee + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aI
	ef = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ef {
		goto aA
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eg
	if eg != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aA:
	aj = aI
	R = aH
	eh = 1
	ei = b + 80
	goto bF
bI:
	hS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	am = O
	an = P
	ao = f
	j = b
	ap = hS
	aq = Q
	goto bj
}
func Fn11758(m *base.Module) int32 {
	a := m.M
	var bX, b, aE, c, aj, bY, bZ, b0, b1, b2, aF, p, b3, b4, b5, b6 int32
	var b7, b8, aG, q, b9, aH, ca, cb, cc, cd, aI, ak, ce, cf, cg, ch int32
	var ci, aJ, al, cj, ck, cl, cm, cn, aK, r, co, aL, cp, cq, cr, cs int32
	var aM, s, ct, cu, cv, cw, cx, cy, aN, t, cz, cA, cB, cC, cD, cE int32
	var aO, u, cF, cG, cH, cI, cJ, cK, aP, v, cL, cM, cN, cO, cP, cQ int32
	var aQ, w, cR, cS, cT, cU, cV, cW, aR, x, cX, cY, cZ, c0, c1, c2 int32
	var aS, y, c3, c4, c5, c6, c7, c8, aT, am, c9, da, db, dc, dd, aU int32
	var an, de, df, dg, dh, di, aV, z, dj, dk, dl, dm, dn, do, aW, A int32
	var dp, dq, dr, ds, dt, du, aX, ao, dv, dw, dx, dy, dz, aY, ap, dA int32
	var dB, dC, dD, dE, aZ, aq, dF, dG, dH, dI, dJ, a0, B, dK, dL, dM int32
	var dN, dO, dP, a1, C, dQ, dR, dS, dT, dU, dV, a2, D, dW, dX, dY int32
	var dZ, d0, d1, a3, ar, d2, d3, d4, d5, d6, a4, as, d7, d8, d9, ea int32
	var eb, a5, E, ec, ed, ee, ef, eg, eh, a6, F, ei, ej, ek, el, em int32
	var en, a7, G, eo, ep, eq, er, es, et, a8, H, eu, ev, ew, ex, ey int32
	var ez, a9, at, eA, eB, eC, eD, eE, ba, I, eF, eG, eH, eI, eJ, eK int32
	var bb, au, eL, eM, eN, eO, eP, bc, J, eQ, eR, eS, eT, eU, eV, bd int32
	var K, eW, eX, eY, eZ, e0, e1, be, L, e2, e3, e4, e5, e6, e7, bf int32
	var N, e8, e9, fa, fb, fc, fd, bg, O, fe, ff, fg, fh, fi, fj, bh int32
	var j, fk, fl, fm, fn, fo, fp, fq, bi, P, fr, fs, ft, fu, fv, fw int32
	var bj, f, fx, fy, fz, fA, fB, fC, fD, fE, bk, Q, fF, fG, fH, fI int32
	var fJ, fK, bl, R, fL, fM, fN, fO, fP, fQ, bm, g, fR, fS, fT, fU int32
	var fV, fW, fX, fY, bn, k, fZ, f0, f1, f2, f3, f4, f5, bo, e, f6 int32
	var f7, f8, f9, ga, gb, gc, gd, ge, bp, l, gf, gg, gh, gi, gj, gk int32
	var gl, bq, d, gm, gn, gp, gq, aA, gr, gs, gt, gu, gv, br, S, gw int32
	var gx, gy, gz, gA, gB, bs, av, gC, gD, gE, gF, gG, bt, aw, gH, gI int32
	var gJ, gK, gL, bu, h, gM, gN, gO, aB, gP, gQ, gR, gS, bv, T, gT int32
	var gU, gV, gW, gX, gY, bw, ax, gZ, g0, g1, g2, g3, bx, ay, g4, g5 int32
	var g6, g7, g8, by, i, g9, ha, hb, hc, hd, he, hf, hg, bz, U, hh int32
	var hi, hj, hk, hl, hm, bA, n, hn, ho, bB, hp, hq, hr, hs, bC, V int32
	var ht, hu, hv, hw, hx, hy, bD, W, hz, hA, hB, hC, hD, hE, bE, X int32
	var hF, hG, hH, hI, hJ, hK, bF, o, hL, hM, hN, hO, hP, hQ, hR, bG int32
	var Y, hS, hT, hU, hV, hW, hX, bH, Z, hY, hZ, h0, h1, h2, h3, bI int32
	var aa, h4, h5, h6, h7, h8, h9, bJ, ab, ia, ib, ic, id, ie, ig, bK int32
	var ac, ih, ii, ij, ik, il, im, bL, ad, in, io, ip, iq, ir, is, bM int32
	var ae, it, iu, iv, iw, ix, iy, bN, af, iz, iA, iB, iC, iD, iE, bO int32
	var ag, iF, iG, iH, iI, iJ, iK, bP, ah, iL, iM, iN, iO, iP, iQ, bQ int32
	var ai, iR, iS, iT, iU, iV, iW, bR, bS, bT, aC, bU, aD, bV, bW, az int32
	bX = m.G0
	b = bX - 320
	m.G0 = b
	aE = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		az = aE
		goto b
	}
	aj = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[175])))
	b1 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[176])))
	b2 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[177])))
	aF = Fn11779(m, b+284, b+288, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[178]))) = aF
	if aF == 0 {
		goto a
	}
	p = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[175])))
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[182])))
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[183])))
	aG = Fn11779(m, b+280, b+288, b6, b7, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[184]))) = aG
	if aG == 0 {
		goto a
	}
	q = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = b9
	aH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aH
	ca = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[175])))
	cc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[182])))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[186])))
	aI = Fn11779(m, b+276, b+288, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[187]))) = aI
	if aI == 0 {
		goto a
	}
	ak = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[175])))
	ch = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[176])))
	ci = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[190])))
	aJ = Fn11779(m, b+272, b+288, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[191]))) = aJ
	if aJ == 0 {
		goto a
	}
	al = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[175])))
	cm = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[182])))
	cn = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[193])))
	aK = Fn11779(m, b+268, b+288, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[194]))) = aK
	if aK == 0 {
		goto a
	}
	r = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = co
	aL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aL
	cp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[175])))
	cr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[182])))
	cs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[196])))
	aM = Fn11779(m, b+264, b+288, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[197]))) = aM
	if aM == 0 {
		goto a
	}
	s = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[175])))
	cx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[176])))
	cy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[201])))
	aN = Fn11779(m, b+260, b+288, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[202]))) = aN
	if aN == 0 {
		goto a
	}
	t = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[175])))
	cD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[206])))
	cE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[207])))
	aO = Fn11779(m, b+256, b+288, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[208]))) = aO
	if aO == 0 {
		goto a
	}
	u = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[175])))
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[210])))
	cK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[211])))
	aP = Fn11779(m, b+252, b+288, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[212]))) = aP
	if aP == 0 {
		goto a
	}
	v = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[175])))
	cP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[214])))
	cQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[211])))
	aQ = Fn11779(m, b+248, b+288, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[215]))) = aQ
	if aQ == 0 {
		goto a
	}
	w = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[175])))
	cV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[217])))
	cW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[211])))
	aR = Fn11779(m, b+244, b+288, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[218]))) = aR
	if aR == 0 {
		goto a
	}
	x = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[175])))
	c1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[220])))
	c2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[211])))
	aS = Fn11779(m, b+240, b+288, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[221]))) = aS
	if aS == 0 {
		goto a
	}
	y = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[175])))
	c7 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[223])))
	c8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[207])))
	aT = Fn11779(m, b+236, b+288, c6, c7, c8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[224]))) = aT
	if aT == 0 {
		goto a
	}
	am = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = da
	db = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[175])))
	dc = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[226])))
	dd = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[227])))
	aU = Fn11779(m, b+232, b+288, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[228]))) = aU
	if aU == 0 {
		goto a
	}
	an = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = de
	df = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[175])))
	dh = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[230])))
	di = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[231])))
	aV = Fn11779(m, b+228, b+288, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[232]))) = aV
	if aV == 0 {
		goto a
	}
	z = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[175])))
	dn = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[234])))
	do = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[211])))
	aW = Fn11779(m, b+224, b+288, dm, dn, do, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[235]))) = aW
	if aW == 0 {
		goto a
	}
	A = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[175])))
	dt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[237])))
	du = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[238])))
	aX = Fn11779(m, b+220, b+288, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[239]))) = aX
	if aX == 0 {
		goto a
	}
	ao = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[175])))
	dy = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[241])))
	dz = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[211])))
	aY = Fn11779(m, b+216, b+288, dx, dy, dz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[242]))) = aY
	if aY == 0 {
		goto a
	}
	ap = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[175])))
	dD = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[244])))
	dE = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[238])))
	aZ = Fn11779(m, b+212, b+288, dC, dD, dE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[245]))) = aZ
	if aZ == 0 {
		goto a
	}
	aq = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[175])))
	dI = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[247])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[248])))
	a0 = Fn11779(m, b+208, b+288, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[249]))) = a0
	if a0 == 0 {
		goto a
	}
	B = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[175])))
	dO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[251])))
	dP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[207])))
	a1 = Fn11779(m, b+204, b+288, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[252]))) = a1
	if a1 == 0 {
		goto a
	}
	C = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[175])))
	dU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[254])))
	dV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[207])))
	a2 = Fn11779(m, b+200, b+288, dT, dU, dV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[255]))) = a2
	if a2 == 0 {
		goto a
	}
	D = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[175])))
	d0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[257])))
	d1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[211])))
	a3 = Fn11779(m, b+196, b+288, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[258]))) = a3
	if a3 == 0 {
		goto a
	}
	ar = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[175])))
	d5 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[260])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[261])))
	a4 = Fn11779(m, b+192, b+288, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[262]))) = a4
	if a4 == 0 {
		goto a
	}
	as = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[175])))
	ea = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[264])))
	eb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[265])))
	a5 = Fn11779(m, b+188, b+288, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[266]))) = a5
	if a5 == 0 {
		goto a
	}
	E = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[175])))
	eg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[268])))
	eh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[211])))
	a6 = Fn11779(m, b+184, b+288, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[269]))) = a6
	if a6 == 0 {
		goto a
	}
	F = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[175])))
	em = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[271])))
	en = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[207])))
	a7 = Fn11779(m, b+180, b+288, el, em, en, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[272]))) = a7
	if a7 == 0 {
		goto a
	}
	G = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[175])))
	es = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[274])))
	et = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[207])))
	a8 = Fn11779(m, b+176, b+288, er, es, et, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[275]))) = a8
	if a8 == 0 {
		goto a
	}
	H = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[175])))
	ey = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[277])))
	ez = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[207])))
	a9 = Fn11779(m, b+172, b+288, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[278]))) = a9
	if a9 == 0 {
		goto a
	}
	at = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[175])))
	eD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[280])))
	eE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[265])))
	ba = Fn11779(m, b+168, b+288, eC, eD, eE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[281]))) = ba
	if ba == 0 {
		goto a
	}
	I = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[175])))
	eJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[283])))
	eK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[207])))
	bb = Fn11779(m, b+164, b+288, eI, eJ, eK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[284]))) = bb
	if bb == 0 {
		goto a
	}
	au = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[175])))
	eO = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[286])))
	eP = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[265])))
	bc = Fn11779(m, b+160, b+288, eN, eO, eP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[287]))) = bc
	if bc == 0 {
		goto a
	}
	J = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[175])))
	eU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[289])))
	eV = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[211])))
	bd = Fn11779(m, b+156, b+288, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[290]))) = bd
	if bd == 0 {
		goto a
	}
	K = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[175])))
	e0 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[292])))
	e1 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[211])))
	be = Fn11779(m, b+152, b+288, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[293]))) = be
	if be == 0 {
		goto a
	}
	L = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[175])))
	e6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[295])))
	e7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[207])))
	bf = Fn11779(m, b+148, b+288, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[296]))) = bf
	if bf == 0 {
		goto a
	}
	N = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[175])))
	fc = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[298])))
	fd = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[207])))
	bg = Fn11779(m, b+144, b+288, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[299]))) = bg
	if bg == 0 {
		goto a
	}
	O = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[175])))
	fi = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[301])))
	fj = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[207])))
	bh = Fn11779(m, b+140, b+288, fh, fi, fj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[302]))) = bh
	if bh == 0 {
		goto a
	}
	j = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175])))
	fp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[305])))
	fq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[306])))
	bi = Fn11779(m, b+136, b+288, fo, fp, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[307]))) = bi
	if bi == 0 {
		goto a
	}
	P = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[175])))
	fv = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[309])))
	fw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[211])))
	bj = Fn11779(m, b+132, b+288, fu, fv, fw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[310]))) = bj
	if bj == 0 {
		goto a
	}
	f = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	fD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[313])))
	fE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[314])))
	bk = Fn11779(m, b+128, b+288, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[315]))) = bk
	if bk == 0 {
		goto a
	}
	Q = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[175])))
	fJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[317])))
	fK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[318])))
	bl = Fn11779(m, b+124, b+288, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[319]))) = bl
	if bl == 0 {
		goto a
	}
	R = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[175])))
	fP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[321])))
	fQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[322])))
	bm = Fn11779(m, b+120, b+288, fO, fP, fQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[323]))) = bm
	if bm == 0 {
		goto a
	}
	g = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	fX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[326])))
	fY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[327])))
	bn = Fn11779(m, b+116, b+288, fW, fX, fY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[328]))) = bn
	if bn == 0 {
		goto a
	}
	k = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[175])))
	f4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[331])))
	f5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[332])))
	bo = Fn11779(m, b+112, b+288, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[333]))) = bo
	if bo == 0 {
		goto a
	}
	e = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	gd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[338])))
	ge = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[339])))
	bp = Fn11779(m, b+108, b+288, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[340]))) = bp
	if bp == 0 {
		goto a
	}
	l = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[175])))
	gk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[344])))
	gl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[345])))
	bq = Fn11779(m, b+104, b+288, gj, gk, gl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[346]))) = bq
	if bq == 0 {
		goto a
	}
	d = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = gq
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = aA
	gr = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	gt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[352])))
	gu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[353])))
	gv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gv
	br = Fn11779(m, b+100, b+288, gs, gt, gu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[355]))) = br
	if br == 0 {
		goto a
	}
	S = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[175])))
	gA = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[357])))
	gB = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[358])))
	bs = Fn11779(m, b+96, b+288, gz, gA, gB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[359]))) = bs
	if bs == 0 {
		goto a
	}
	av = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[175])))
	gF = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[361])))
	gG = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[362])))
	bt = Fn11779(m, b+92, b+288, gE, gF, gG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[363]))) = bt
	if bt == 0 {
		goto a
	}
	aw = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[175])))
	gK = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[365])))
	gL = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[366])))
	bu = Fn11779(m, b+88, b+288, gJ, gK, gL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[367]))) = bu
	if bu == 0 {
		goto a
	}
	h = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = gO
	aB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = aB
	gP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	gR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[352])))
	gS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[371])))
	bv = Fn11779(m, b+84, b+288, gQ, gR, gS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[372]))) = bv
	if bv == 0 {
		goto a
	}
	T = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[175])))
	gX = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[357])))
	gY = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[358])))
	bw = Fn11779(m, b+80, b+288, gW, gX, gY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[374]))) = bw
	if bw == 0 {
		goto a
	}
	ax = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[175])))
	g2 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[361])))
	g3 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[362])))
	bx = Fn11779(m, b+76, b+288, g1, g2, g3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[376]))) = bx
	if bx == 0 {
		goto a
	}
	ay = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[175])))
	g7 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[365])))
	g8 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[366])))
	by = Fn11779(m, b+72, b+288, g6, g7, g8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[378]))) = by
	if by == 0 {
		goto a
	}
	i = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[175])))
	hf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[352])))
	hg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[380])))
	bz = Fn11779(m, b+68, b+288, he, hf, hg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[381]))) = bz
	if bz == 0 {
		goto a
	}
	U = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[175])))
	hl = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[357])))
	hm = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[383])))
	bA = Fn11779(m, b+64, b+288, hk, hl, hm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[384]))) = bA
	if bA == 0 {
		goto a
	}
	n = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ho
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bB
	hp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[175])))
	hr = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[361])))
	hs = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[386])))
	bC = Fn11779(m, b+60, b+288, hq, hr, hs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[387]))) = bC
	if bC == 0 {
		goto a
	}
	V = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[175])))
	hx = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[365])))
	hy = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[390])))
	bD = Fn11779(m, b+56, b+288, hw, hx, hy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[391]))) = bD
	if bD == 0 {
		goto a
	}
	W = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[175])))
	hD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[393])))
	hE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[394])))
	bE = Fn11779(m, b+52, b+288, hC, hD, hE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[395]))) = bE
	if bE == 0 {
		goto a
	}
	X = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[175])))
	hJ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[397])))
	hK = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[394])))
	bF = Fn11779(m, b+48, b+288, hI, hJ, hK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[398]))) = bF
	if bF == 0 {
		goto a
	}
	o = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	hQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[400])))
	hR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[401])))
	bG = Fn11779(m, b+44, b+288, hP, hQ, hR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[402]))) = bG
	if bG == 0 {
		goto a
	}
	Y = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[175])))
	hW = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[404])))
	hX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[405])))
	bH = Fn11779(m, b+40, b+288, hV, hW, hX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[406]))) = bH
	if bH == 0 {
		goto a
	}
	Z = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h0
	h1 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[175])))
	h2 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[408])))
	h3 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[405])))
	bI = Fn11779(m, b+36, b+288, h1, h2, h3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[409]))) = bI
	if bI == 0 {
		goto a
	}
	aa = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[175])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[411])))
	h9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[394])))
	bJ = Fn11779(m, b+32, b+288, h7, h8, h9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[412]))) = bJ
	if bJ == 0 {
		goto a
	}
	ab = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[175])))
	ie = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[414])))
	ig = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[394])))
	bK = Fn11779(m, b+28, b+288, id, ie, ig, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[415]))) = bK
	if bK == 0 {
		goto a
	}
	ac = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[175])))
	il = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[417])))
	im = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[394])))
	bL = Fn11779(m, b+24, b+288, ik, il, im, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[418]))) = bL
	if bL == 0 {
		goto a
	}
	ad = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = in
	io = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[175])))
	ir = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[420])))
	is = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[394])))
	bM = Fn11779(m, b+20, b+288, iq, ir, is, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[421]))) = bM
	if bM == 0 {
		goto a
	}
	ae = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[175])))
	ix = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[423])))
	iy = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[394])))
	bN = Fn11779(m, b+16, b+288, iw, ix, iy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[424]))) = bN
	if bN == 0 {
		goto a
	}
	af = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[175])))
	iD = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[426])))
	iE = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[405])))
	bO = Fn11779(m, b+12, b+288, iC, iD, iE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[427]))) = bO
	if bO == 0 {
		goto a
	}
	ag = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[175])))
	iJ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[429])))
	iK = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[394])))
	bP = Fn11779(m, b+8, b+288, iI, iJ, iK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[430]))) = bP
	if bP == 0 {
		goto a
	}
	ah = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[175])))
	iP = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[432])))
	iQ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[394])))
	bQ = Fn11779(m, b+4, b+288, iO, iP, iQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[433]))) = bQ
	if bQ == 0 {
		goto a
	}
	ai = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b))) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[175])))
	iV = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[435])))
	iW = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[394])))
	bR = Fn11779(m, b, b+288, iU, iV, iW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[436]))) = bR
	if bR == 0 {
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		az = 0
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	aC = 0
	if bT == aC {
		bW = aC
		goto c
	}
	az = aC
b:
	m.G0 = b + 320
	return az
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	az = bW
	goto b
a:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		az = aE
		goto b
	}
	aD = -1
	bV = bU + aD
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		az = aD
		goto b
	}
	bW = aD
	goto c
}
