//go:build !arm64 && !amd64

package p21

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p20"
	"unsafe"
)

func Fn2204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fE, b, bc, fF, bd, be, bS, bf, bT, bg, bU, bh, bV, fG, fH, bW int32
	var fI, bX, fJ, bY, az, bZ, fK, aA, b0, aB, fL, bi, fM, bj, aC, b1 int32
	var b2, aD, b3, bk, bl, bm, b4, bn, b5, fN, b6, fO, b7, bo, fP, aE int32
	var b8, Y, fQ, b9, ca, fR, fS, fT, g, S, T, d, cb, cc, cd, fU int32
	var fV, ce, fW, cf, fX, fY, U, fZ, f0, cg, f1, ch, ci, cj, ck, f2 int32
	var bp, f3, Z, cl, cm, f4, f5, f6, cn, f7, bq, f8, co, cp, cq, aa int32
	var f9, cr, cs, ct, cu, cv, cw, ga, br, gb, ab, cx, cy, gc, gd, ge int32
	var cz, gf, bs, gg, F, gh, gi, aF, aG, cA, cB, cC, cD, ac, cE, V int32
	var cF, ad, cG, cH, cI, cJ, cK, gj, cL, cM, cN, cO, ae, c, cP, gk int32
	var gl, gm, cQ, gn, cR, gp, gq, e, gr, cS, cT, gs, gt, gu, gv, gw int32
	var cU, cV, cW, H, cX, gx, bt, cY, gy, gz, q, cZ, gA, bu, gB, af int32
	var c0, c1, gC, gD, gE, c2, gF, bv, gG, I, gH, c3, gI, c4, gJ, gK int32
	var J, gL, c5, c6, c7, aH, gM, c8, c9, da, gN, db, gO, dc, gP, gQ int32
	var t, gR, gS, dd, gT, de, gU, gV, df, gW, gX, gY, gZ, dg, g0, dh int32
	var bw, g1, aI, di, dj, dk, dl, dm, g2, g3, dn, ag, do, dp, g4, dq int32
	var dr, ds, ah, ai, k, g5, dt, g6, du, g7, g8, f, g9, dv, ha, hb int32
	var hc, hd, he, dw, dx, dy, K, dz, hf, bx, dA, hg, hh, i, dB, hi int32
	var by, hj, aj, dC, dD, hk, hl, hm, hn, bz, ho, dE, L, hp, dF, hq int32
	var dG, hr, hs, N, ht, dH, dI, dJ, hu, dK, dL, dM, dN, dO, ak, hv int32
	var bA, O, hw, dP, bB, dQ, bC, dR, hx, P, j, l, dS, hy, W, hz int32
	var hA, dT, Q, dU, dV, dW, hB, dX, dY, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, aJ, d7, d8, d9, hC, ea, hD, eb, aK, aL, R, G, hE, ec, hF int32
	var hG, hH, hI, hJ, bD, hK, ed, bE, ee, hL, ef, bF, eg, hM, hN, bG int32
	var eh, al, hO, hP, bH, hQ, hR, hS, hT, hU, ei, u, hV, hW, hX, hY int32
	var hZ, bI, ej, ek, h0, el, h1, h2, h3, h4, bJ, h5, em, h6, bK, h7 int32
	var am, en, eo, h8, h9, ia, ib, ic, ep, n, o, eq, aM, er, es, et int32
	var eu, ev, ew, X, ex, ey, aN, ez, eA, eB, aO, eC, eD, eE, aP, eF int32
	var eG, eH, aQ, eI, eJ, eK, eL, eM, eN, eO, eP, h, id, eQ, ie, eR int32
	var ig, ih, bL, ii, bM, ij, eS, ik, bN, eT, il, r, s, im, in, eU int32
	var aR, eV, io, ip, iq, eW, ir, aS, eX, eY, eZ, e0, e1, e2, e3, e4 int32
	var e5, e6, v, w, x, bO, bP, bQ, bR, aT, aU, aV, aW, aX, aY, an int32
	var ao, ap, aq, ar, as, aZ, e7, e8, y, z, A, p, B, C, D, a0 int32
	var e9, fa, a1, fb, fc, is, at, au, a2, E, av, aw, fd, fe, ff, fg int32
	var fh, fi, fj, fk, a3, fl, fm, a4, fn, fo, a5, fp, fq, a6, fr, fs int32
	var ft, a7, it, iu, iv, a8, fu, fv, a9, fw, fx, ba, fy, fz, bb, fA int32
	var fB, fC, ax, ay int32
	var fD, iw, ix int64
	_, _, _ = fQ, fT, iv
	fE = m.G0
	b = fE - 128
	m.G0 = b
	fD = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fD
	bc = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fF
	iw = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ix
	if l3 == 0 {
		goto T
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd < 0 {
		goto q
	}
	if bd == 0 {
		goto T
	}
	switch l2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 74951
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 29040
	fQ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aO
	}
	b9 = Y + 7696
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9
	if l2 < 2 {
		goto aQ
	}
	ca = 4
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca
	fR = m.G16
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, Y+106044, b)
	a = m.M
i:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a9 == 0 {
		goto r
	}
	fw = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fw {
		goto r
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fx
	if fx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
r:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ba == 0 {
		goto s
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fy {
		goto s
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fz
	if fz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
s:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bb == 0 {
		goto t
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fA {
		goto t
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fB
	if fB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
t:
	fC = m.G1
	Fn2071(m, fC+74931, 270, fC+2406)
	a = m.M
	ax = b
	ay = 0
j:
	m.G0 = ax + 128
	return ay
q:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if a8 == 0 {
		goto i
	}
	fu = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fu {
		goto i
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fv
	if fv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto i
Y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ft
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a7 + 74951
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a7 + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7 + 29040
	it = m.G16
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_Format(m, iu, a7+106044, b+32)
	a = m.M
	goto q
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cc + 1
aS:
	cd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cd {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cd + 1
aT:
	fU = m.G5
	if g != fU {
		goto aU
	}
	fV = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[3])))
	fW = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cf == 0 {
		goto aV
	}
	fX = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, T, ce)
	a = m.M
	U = fX
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	fZ = m.G1
	f0 = m.G5
	if U != 0 {
		goto aX
	}
	cg = 0
	y = cg
	z = d
	A = f0
	p = b
	B = cg
	C = fZ + 2406
	D = 292
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+120))
	if a0 == 0 {
		goto u
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e9 {
		goto u
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fa
	if fa != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
u:
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+116))
	if a1 == 0 {
		goto v
	}
	fb = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fb {
		goto v
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fc
	if fc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
v:
	is = m.G1
	Fn2071(m, is+74931, D, C)
	a = m.M
	at = y
	au = z
	a2 = A
	E = p
	av = 0
	aw = B
aY:
	if aw == 0 {
		goto w
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fd {
		goto w
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fe
	if fe != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
w:
	if at == 0 {
		goto x
	}
	ff = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ff {
		goto x
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fg
	if fg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
x:
	if au == 0 {
		goto y
	}
	fh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fh {
		goto y
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fi
	if fi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
y:
	fj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fj {
		goto Z
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fk
	if fk != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
Z:
	a3 = *(*int32)(unsafe.Add(a, uint32(E)+96))
	if a3 == 0 {
		goto z
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fl {
		goto z
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fm
	if fm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(E)+100))
	if a4 == 0 {
		goto A
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fn {
		goto A
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fo
	if fo != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+104))
	if a5 == 0 {
		goto B
	}
	fp = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fp {
		goto B
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fq
	if fq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(E)+108))
	if a6 == 0 {
		ax = E
		ay = av
		goto j
	}
	fr = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fr {
		ax = E
		ay = av
		goto j
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fs
	if fs != 0 {
		ax = E
		ay = av
		goto j
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	ax = E
	ay = av
	goto j
T:
	bj = 0
	switch l2 + -2 {
	case 0:
		bk = bj
		bl = bj
		goto aa
	case 1:
		b2 = bj
		goto ab
	case 2:
		goto aZ
	default:
		goto aN
	}
U:
	fG = m.G1
	fH = Fn2161(m, l3, l1+l2<<2, b+64, b+96, l2, bd, fG+74951)
	a = m.M
	if fH < 0 {
		goto q
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bW != 0 {
		az = bW
		goto a0
	}
	fI = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < bX {
		goto a1
	}
	fJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(fJ))) = bX + 1
a1:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bY
	az = bY
a0:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bZ != 0 {
		aB = bZ
		goto a2
	}
	fK = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[4])))
	b0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < b0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = b0 + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	aB = aA
a2:
	if 1 < uint32(l2) {
		g = az
		S = aB
		goto e
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if fL == 0 {
		ft = l2
		goto Y
	}
	bi = l2 + 1
	if bi == 2 {
		g = az
		S = aB
		goto e
	}
	fM = *(*int32)(unsafe.Add(a, uint32(b+96+bi<<2)))
	if fM == 0 {
		ft = bi
		goto Y
	}
	g = az
	S = aB
	goto e
V:
	bh = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bV {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = bV + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bh
	goto U
W:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bU {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = bU + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bg
	goto V
X:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bT {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bT + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bf
	goto W
aM:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bS {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bS + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	goto X
aa:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < b4 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = b4 + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < b5 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = b5 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bn
	if bk != 0 {
		bo = bk
		goto ba
	}
	fN = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < b6 {
		goto bb
	}
	fO = m.G5
	*(*int32)(unsafe.Add(a, uint32(fO))) = b6 + 1
bb:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	bo = b7
ba:
	if bl != 0 {
		g = bo
		S = bl
		goto e
	}
	fP = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[4])))
	b8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < b8 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = b8 + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	g = bo
	S = aE
	goto e
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < b3 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = b3 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	bk = aD
	bl = b2
	goto aa
aZ:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b1 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b1 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	b2 = aC
	goto ab
aO:
	b9 = Y + 8377
	goto aP
aQ:
	ca = 2
	goto aR
f:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aZ == 0 {
		goto C
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e7 {
		goto C
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e8
	if e8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
C:
	y = ar
	z = an
	A = ao
	p = b
	B = as
	C = ap
	D = aq
	goto a
k:
	an = d
	ao = g
	ap = aW
	aq = aX
	ar = aY
	as = 0
	goto f
ac:
	cP = 0
	gk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(gk)+87)))
	if gl&16 == cP {
		goto bf
	}
	ai = cP
	k = d
bg:
	g5 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[5])))
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if du == 0 {
		goto bh
	}
	g7 = m.T0[du].(func(*base.Module, int32, int32) int32)(m, c, dt)
	a = m.M
	f = g7
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	g9 = m.G1
	dv = 303
	if f != 0 {
		goto bj
	}
	bO = c
	bP = g9 + 2406
	bQ = dv
	bR = 0
ad:
	an = k
	ao = bO
	ap = bP
	aq = bQ
	ar = bR
	as = ai
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c = ae
	goto ac
ae:
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	ae = cN
	goto g
aU:
	ck = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[6])))
	bp = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[7])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bp, f3)
	a = m.M
	if Z == 0 {
		goto bk
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cl {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cl + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Z
	aa = Z
bm:
	f9 = m.G1
	cr = m.Env.PyObject_IsInstance(m, g, aa)
	a = m.M
	if cr != -1 {
		goto bn
	}
	aW = f9 + 2406
	aX = 293
	aY = 0
	goto k
aV:
	fY = m.Env.PyObject_GetAttr(m, T, ce)
	a = m.M
	U = fY
	goto aW
aX:
	f1 = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < ch {
		ae = U
		goto g
	}
	ci = m.G5
	cj = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	if cj == 0 {
		cN = U
		cO = ci
		goto ae
	}
	ae = U
	goto g
bk:
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto af
	}
	f4 = m.G20
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, cm, f5)
	a = m.M
	if f6 != 0 {
		goto bo
	}
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cn
	f7 = m.G1
	co = cn
	cp = f7 + 2406
	cq = 293
bp:
	y = 0
	z = d
	A = g
	p = b
	B = co
	C = cp
	D = cq
	goto a
af:
	bq = Fn2074(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bq
	f8 = m.G1
	if bq != 0 {
		aa = bq
		goto bm
	}
	co = 0
	cp = f8 + 2406
	cq = 293
	goto bp
bo:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
bn:
	cs = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cs {
		goto ag
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ct
	if ct != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ag:
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cu
	if cr != cu {
		c = g
		goto ac
	}
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cv
	cw = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[6])))
	br = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[7])))
	gb = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, ga, br, gb)
	a = m.M
	if ab == cv {
		goto bq
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cx {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cx + 1
br:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ab
	F = ab
bs:
	gh = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gi = m.G32
	if gh == gi {
		goto bt
	}
	ac = F
	cE = b + 68
	V = 0
	cF = -2147483647
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	ad = Fn2063(m, ac, cE, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	if V == 0 {
		goto D
	}
	cG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
D:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cJ {
		goto ah
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cK
	if cK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	gj = m.G1
	if ad != 0 {
		goto bv
	}
	aW = gj + 2406
	aX = 294
	aY = cI
	goto k
bq:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto ai
	}
	gc = m.G20
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, cy, gd)
	a = m.M
	if ge != 0 {
		goto bw
	}
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cz
	gf = m.G1
	aW = gf + 2406
	aX = 294
	aY = cz
	goto k
ai:
	bs = Fn2074(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bs
	gg = m.G1
	if bs != 0 {
		F = bs
		goto bs
	}
	aW = gg + 2406
	aX = 294
	aY = 0
	goto k
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bt:
	aF = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cA {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cA + 1
bx:
	cB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cB {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cB + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	cC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cC {
		goto aj
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cD
	if cD != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aj:
	ac = aG
	cE = b + 64
	V = aF
	cF = 2
	goto bu
bv:
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		ae = ad
		goto g
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM != 0 {
		ae = ad
		goto g
	}
	cN = ad
	cO = g
	goto ae
l:
	an = d
	ao = c
	ap = aT
	aq = aU
	ar = aV
	as = q
	goto f
bf:
	gm = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[8])))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cR == 0 {
		goto bz
	}
	gp = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, c, cQ)
	a = m.M
	e = gp
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	gr = m.G1
	cS = 0
	cT = 296
	if e != 0 {
		goto bB
	}
	an = d
	ao = c
	ap = gr + 2406
	aq = cT
	ar = cS
	as = 0
	goto f
bz:
	gq = m.Env.PyObject_GetAttr(m, c, cQ)
	a = m.M
	e = gq
	goto bA
bB:
	gs = m.G26
	if e == gs {
		goto ak
	}
	gt = m.G14
	if e == gt {
		goto ak
	}
	gu = m.G5
	if e != gu {
		goto bC
	}
ak:
	gv = m.G26
	cW = base.B2i32(e == gv)
bD:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if cW != 0 {
		goto bE
	}
	if 1073741823 < H {
		goto al
	}
	cX = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cX
	if cX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	gx = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[9])))
	cY = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cY {
		q = bt
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cY + 1
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[9])))
	q = gz
am:
	cZ = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[6])))
	bu = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[3])))
	gB = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gA, bu, gB)
	a = m.M
	if af == 0 {
		goto bF
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < c0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = c0 + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	I = af
bH:
	gH = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[10])))
	gI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(gI)+72))
	if c4 == 0 {
		goto bI
	}
	gJ = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, I, c3)
	a = m.M
	J = gJ
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	gL = m.G1
	c5 = 297
	if J != 0 {
		goto bK
	}
	aT = gL + 2406
	aU = c5
	aV = cS
	goto l
bC:
	gw = m.G1
	cU = 0
	cV = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cU <= cV {
		cW = cV
		goto bD
	}
	an = d
	ao = c
	ap = gw + 2406
	aq = cT
	ar = 0
	as = cU
	goto f
bE:
	if H < 1073741824 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
E:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	q = e
	goto am
bL:
	*(*int32)(unsafe.Add(a, uint32(e))) = H + 1
	if H == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto E
bF:
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto an
	}
	gC = m.G20
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = m.Env.PyErr_GivenExceptionMatches(m, c1, gD)
	a = m.M
	if gE != 0 {
		goto bM
	}
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c2
	gF = m.G1
	y = c2
	z = d
	A = c
	p = b
	B = q
	C = gF + 2406
	D = 297
	goto a
an:
	bv = Fn2074(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	gG = m.G1
	if bv != 0 {
		I = bv
		goto bH
	}
	y = 0
	z = d
	A = c
	p = b
	B = q
	C = gG + 2406
	D = 297
	goto a
bM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bI:
	gK = m.Env.PyObject_GetAttr(m, I, c3)
	a = m.M
	J = gK
	goto bJ
bK:
	c6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c6 {
		goto ao
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c7
	if c7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aH
	gM = m.G1
	c8 = Fn2198(m, q, J)
	a = m.M
	if !(aH <= c8) {
		aT = gM + 2406
		aU = c5
		aV = aH
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c9 {
		goto ap
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = da
	if da != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ap:
	if c8 == 0 {
		goto bN
	}
	gN = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[11])))
	gO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gO)+72))
	if dc == 0 {
		goto bO
	}
	gP = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, d, db)
	a = m.M
	t = gP
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = t
	gR = m.G1
	if t != 0 {
		goto bQ
	}
	aT = gR + 2406
	aU = 298
	aV = aH
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ai = q
	k = ah
	goto bg
aq:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ah = ds
	goto h
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	dm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dm {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dm + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	dn = 0
	ag = m.Env.PyObject_VectorcallMethod(m, g3, b+64, int32(-2147483645), dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < do {
		goto ar
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dp
	if dp != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	g4 = m.G1
	if ag != 0 {
		goto bS
	}
	aT = g4 + 2406
	aU = 300
	aV = dn
	goto l
bO:
	gQ = m.Env.PyObject_GetAttr(m, d, db)
	a = m.M
	t = gQ
	goto bP
bQ:
	gS = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[12])))
	gT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	de = *(*int32)(unsafe.Add(a, uint32(gT)+64))
	if de == 0 {
		goto bT
	}
	gU = m.G1
	gV = m.Env.Py_EnterRecursiveCall(m, gU+14034)
	a = m.M
	if gV != 0 {
		goto as
	}
	df = m.T0[de].(func(*base.Module, int32, int32, int32) int32)(m, t, dd, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if df != 0 {
		aI = df
		goto at
	}
	gW = m.Env.PyErr_Occurred(m)
	a = m.M
	if gW != 0 {
		goto as
	}
	gX = m.G1
	gY = m.G24
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	m.Env.PyErr_SetString(m, gZ, gX+52899)
	a = m.M
as:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dg
	g0 = m.G1
	y = dg
	z = d
	A = c
	p = b
	B = q
	C = g0 + 2406
	D = 298
	goto a
at:
	di = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < di {
		goto au
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dj
	if dj != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dk {
		ah = aI
		goto h
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dl
	if dl == 0 {
		ds = aI
		goto aq
	}
	ah = aI
	goto h
bT:
	dh = 0
	bw = m.Env.PyObject_Call(m, t, dd, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bw
	g1 = m.G1
	if bw != 0 {
		aI = bw
		goto at
	}
	y = dh
	z = d
	A = c
	p = b
	B = q
	C = g1 + 2406
	D = 298
	goto a
bS:
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dq {
		ah = ag
		goto h
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dr
	if dr != 0 {
		ah = ag
		goto h
	}
	ds = ag
	goto aq
bh:
	g8 = m.Env.PyObject_GetAttr(m, c, dt)
	a = m.M
	f = g8
	goto bi
bj:
	ha = m.G26
	if f == ha {
		goto av
	}
	hb = m.G14
	if f == hb {
		goto av
	}
	hc = m.G5
	if f != hc {
		goto bU
	}
av:
	hd = m.G26
	dy = base.B2i32(f == hd)
bV:
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if dy != 0 {
		goto bW
	}
	if 1073741823 < K {
		goto aw
	}
	dz = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dz
	if dz != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	hf = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[9])))
	dA = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dA {
		i = bx
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dA + 1
	hg = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[9])))
	i = hh
ax:
	dB = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[6])))
	by = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[3])))
	hj = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, hi, by, hj)
	a = m.M
	if aj == 0 {
		goto bX
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dC {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dC + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	L = aj
bZ:
	hp = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[10])))
	hq = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if dG == 0 {
		goto b0
	}
	hr = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, L, dF)
	a = m.M
	N = hr
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	ht = m.G1
	dH = 304
	if N != 0 {
		goto b2
	}
	v = c
	w = ht + 2406
	x = dH
b:
	bO = v
	bP = w
	bQ = x
	bR = i
	goto ad
bU:
	he = m.G1
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if dw <= dx {
		dy = dx
		goto bV
	}
	bO = c
	bP = he + 2406
	bQ = dv
	bR = dw
	goto ad
bW:
	if K < 1073741824 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
F:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	i = f
	goto ax
b3:
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 1
	if K == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto F
bX:
	dD = m.Env.PyErr_Occurred(m)
	a = m.M
	if dD == 0 {
		goto ay
	}
	hk = m.G20
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_GivenExceptionMatches(m, dD, hl)
	a = m.M
	if hm != 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hn = m.G1
	dE = hn + 2406
b5:
	y = i
	z = k
	A = c
	p = b
	B = ai
	C = dE
	D = 304
	goto a
ay:
	bz = Fn2074(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bz
	ho = m.G1
	if bz != 0 {
		L = bz
		goto bZ
	}
	dE = ho + 2406
	goto b5
b4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
b0:
	hs = m.Env.PyObject_GetAttr(m, L, dF)
	a = m.M
	N = hs
	goto b1
b2:
	dI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dI {
		goto az
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dJ
	if dJ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
az:
	hu = m.G1
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dK
	dL = Fn2181(m, i, N)
	a = m.M
	if !(dK <= dL) {
		v = c
		w = hu + 2406
		x = dH
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dM {
		goto aA
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dN
	if dN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aA:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dO
	if dL == dO {
		h = c
		goto d
	}
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hv = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	bA = hv
b6:
	O = *(*int32)(unsafe.Add(a, uint32(bA)))
	if O == 0 {
		goto b7
	}
	hw = m.G5
	if O != hw {
		goto b8
	}
b7:
	dP = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if dP != 0 {
		bA = dP
		goto b6
	}
	bB = 0
	P = bB
	j = bB
	l = bB
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	dS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dS {
		W = k
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dS + 1
	hy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	W = hy
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	hz = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[13])))
	dT = 0
	Q = m.Env.PyObject_VectorcallMethod(m, hA, b+64, int32(-2147483645), dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	if W == dT {
		goto G
	}
	dU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dU {
		goto G
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dV
	if dV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dW
	hB = m.G1
	if Q == dW {
		goto cb
	}
	dX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dX {
		goto aB
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dY
	if dY != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aB:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dZ
	if j == dZ {
		goto H
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d0 {
		goto H
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d1
	if d1 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if P == 0 {
		goto I
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d2 {
		goto I
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d3
	if d3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
I:
	if l == 0 {
		h = c
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d4 {
		h = c
		goto d
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = d5
	if d5 == 0 {
		eP = c
		goto aC
	}
	h = c
d:
	id = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[14])))
	ie = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(ie)+72))
	if eR == 0 {
		goto cc
	}
	ig = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, T, eQ)
	a = m.M
	bL = ig
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
	ii = m.G1
	if bL != 0 {
		goto ce
	}
	v = h
	w = ii + 2406
	x = 311
	goto b
b8:
	dQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dQ {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dQ + 1
cf:
	bC = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < dR {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = dR + 1
cg:
	hx = m.Env.PyException_GetTraceback(m, O)
	a = m.M
	P = O
	j = bC
	l = hx
	goto b9
aC:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = eP
	goto d
cb:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d6
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aJ == d6 {
		goto J
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d7 {
		goto J
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d8
	if d8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
J:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d9
	hC = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	hD = m.G51
	eb = 306
	if ea != 0 {
		goto ch
	}
	n = hC + 2406
	o = eb
c:
	eq = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = P
	if aM == 0 {
		goto K
	}
	er = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < er {
		goto K
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = es
	if es != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	if j == 0 {
		goto L
	}
	et = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < et {
		goto L
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eu
	if eu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	if l == 0 {
		v = c
		w = n
		x = o
		goto b
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ev {
		v = c
		w = n
		x = o
		goto b
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ew
	if ew != 0 {
		v = c
		w = n
		x = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	v = c
	w = n
	x = o
	goto b
M:
	ex = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ex {
		goto aD
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ey
	if ey != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aN == 0 {
		goto N
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ez {
		goto N
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eA
	if eA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
N:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eB
	aO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aO == eB {
		goto O
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eC {
		goto O
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eD
	if eD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
O:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eE
	aP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aP == eE {
		goto P
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eF {
		goto P
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eG
	if eG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
P:
	eH = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = P
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eI
	if aQ == eI {
		goto Q
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eJ {
		goto Q
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eK
	if eK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
Q:
	if j == 0 {
		goto R
	}
	eL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eL {
		goto R
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eM
	if eM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	if l != 0 {
		goto ci
	}
	h = X
	goto d
ch:
	if Q != 0 {
		goto cj
	}
	aK = 306
ck:
	if Q != 0 {
		goto cl
	}
	aL = hB + 2406
cm:
	R = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	G = *(*int32)(unsafe.Add(a, uint32(hD)))
	if R == G {
		goto m
	}
	hE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hE)+84))
	if ec&67108864 == 0 {
		goto cn
	}
	hF = Fn2205(m, R, G)
	a = m.M
	bG = hF
aE:
	if bG != 0 {
		goto m
	}
	n = aL
	o = aK
	goto c
cj:
	aK = 0
	goto ck
cl:
	aL = 0
	goto cm
m:
	eh = m.G1
	Fn2071(m, eh+74931, aK, aL)
	a = m.M
	Fn2179(m, ak, b+116, b+124, b+120)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[9])))
	hO = m.G5
	if al != hO {
		goto co
	}
	hP = m.G5
	if i != hP {
		goto n
	}
S:
	em = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[6])))
	bK = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[15])))
	h7 = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	am = m.Env.X_PyDict_GetItem_KnownHash(m, h6, bK, h7)
	a = m.M
	if am == 0 {
		goto cp
	}
	en = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < en {
		X = am
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = en + 1
	X = am
	goto M
cn:
	hG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+84))
	if -1 < hH {
		goto o
	}
	if -1 < ec {
		goto o
	}
	hI = *(*int32)(unsafe.Add(a, uint32(R)+84))
	if hI&1073741824 == 0 {
		goto o
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if hJ&64 == 0 {
		goto o
	}
	bD = *(*int32)(unsafe.Add(a, uint32(R)+172))
	if bD == 0 {
		goto cq
	}
	hK = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if 1 <= ed {
		goto cr
	}
	n = hK + 2406
	o = eb
	goto c
o:
	hN = m.Env.PyErr_GivenExceptionMatches(m, R, G)
	a = m.M
	bG = hN
	goto aE
cq:
	bF = R
cs:
	if bF == 0 {
		goto ct
	}
	eg = *(*int32)(unsafe.Add(a, uint32(bF)+128))
	if eg == G {
		goto m
	}
	bF = eg
	goto cs
cr:
	bE = bD + 16
	ee = ed
cu:
	hL = *(*int32)(unsafe.Add(a, uint32(bE)))
	if hL == G {
		goto m
	}
	ef = ee + -1
	if ef != 0 {
		bE = bE + 4
		ee = ef
		goto cu
	}
	n = aL
	o = aK
	goto c
ct:
	hM = m.G23
	bG = base.B2i32(G == hM)
	goto aE
aF:
	if el == 0 {
		goto S
	}
	h1 = m.Env.PyThreadState_Get(m)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn2094(m, h1, h2, h3, h4)
	a = m.M
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bJ
	h5 = m.G1
	n = h5 + 2406
	o = 309
	goto c
n:
	hU = m.G1
	ei = 308
	u = m.Env.PyObject_RichCompare(m, i, al, int32(3))
	a = m.M
	if u != 0 {
		goto cv
	}
	n = hU + 2406
	o = ei
	goto c
co:
	bH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hQ = m.G25
	if bH == hQ {
		goto n
	}
	hR = m.G27
	if bH != hR {
		goto cw
	}
	if i == al {
		goto S
	}
	goto n
cw:
	hS = m.G33
	if bH != hS {
		goto n
	}
	if i == al {
		goto S
	}
	hT = m.Env.PyUnicode_Equal(m, i, al)
	a = m.M
	el = base.B2i32(hT == 0)
	goto aF
cv:
	hV = m.G26
	if u == hV {
		goto aG
	}
	hW = m.G14
	if u == hW {
		goto aG
	}
	hX = m.G5
	if u != hX {
		goto cx
	}
aG:
	hY = m.G26
	bI = base.B2i32(u == hY)
cy:
	ej = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ej {
		goto aH
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ek
	if ek != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aH:
	h0 = m.G1
	if 0 <= bI {
		el = bI
		goto aF
	}
	n = h0 + 2406
	o = ei
	goto c
cx:
	hZ = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	bI = hZ
	goto cy
cp:
	eo = m.Env.PyErr_Occurred(m)
	a = m.M
	if eo == 0 {
		goto aI
	}
	h8 = m.G1
	h9 = m.G20
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_GivenExceptionMatches(m, eo, ia)
	a = m.M
	if ib != 0 {
		goto cz
	}
	n = h8 + 2406
	o = 310
	goto c
aI:
	ic = m.G1
	ep = Fn2074(m, bK)
	a = m.M
	if ep != 0 {
		X = ep
		goto M
	}
	n = ic + 2406
	o = 310
	goto c
cz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
ci:
	eN = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(eN <= 1073741823) {
		h = X
		goto d
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eO
	if eO != 0 {
		h = X
		goto d
	}
	eP = X
	goto aC
cc:
	ih = m.Env.PyObject_GetAttr(m, T, eQ)
	a = m.M
	bL = ih
	goto cd
ce:
	bM = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bM
	ij = m.G1
	if bM == 0 {
		y = i
		z = k
		A = h
		p = b
		B = ai
		C = ij + 2406
		D = 311
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eS {
		bN = bM
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = eS + 1
	ik = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bN = ik
cA:
	*(*int32)(unsafe.Add(a, uint32(bN)+16)) = k
	eT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eT {
		r = bN
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eT + 1
	il = *(*int32)(unsafe.Add(a, uint32(b)+124))
	r = il
cB:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = h
	s = *(*int32)(unsafe.Add(a, uint32(b)+120))
	im = *(*int32)(unsafe.Add(a, uint32(s)+4))
	in = m.G11
	if im != in {
		goto cC
	}
	eU = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if eU <= aR {
		goto aJ
	}
	if aR <= eU>>1 {
		goto aJ
	}
	eV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eV {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eV + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aR + 1
	io = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(io+aR<<2))) = r
p:
	eZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eZ {
		goto aK
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e0
	if e0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < e1 {
		goto aL
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = e2
	if e2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	e3 = m.G5
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < e4 {
		e6 = e3
		goto cE
	}
	e5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e5))) = e4 + 1
	e6 = e5
cE:
	at = i
	au = k
	a2 = h
	E = b
	av = e6
	aw = ai
	goto aY
cC:
	eW = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aS = m.Env.PyObject_VectorcallMethod(m, ir, b+64, int32(-2147483646), int32(0))
	a = m.M
	if aS != 0 {
		goto cF
	}
	v = h
	w = eW + 2406
	x = 311
	goto b
aJ:
	ip = m.G1
	iq = m.Env.PyList_Append(m, s, r)
	a = m.M
	if 0 <= iq {
		goto p
	}
	v = h
	w = ip + 2406
	x = 311
	goto b
cF:
	eX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eX {
		goto p
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eY
	if eY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto p
}
func Fn3530(m *base.Module, l0 int32) int32 {
	a := m.M
	var sh, b, si, fX, sj, sk, sl, fY, fZ, d0, ev, f0, f1, f2, f3, f4 int32
	var f5, ew, sm, sn, so, sp, ex, f6, ey, f7, sq, f8, ez, sr, f9, ss int32
	var ga, gb, gc, gd, ge, gf, gg, eA, af, cI, gh, gi, eB, st, su, bV int32
	var d1, bl, sv, sw, gj, gk, sx, gl, gm, eC, cJ, sy, sz, eD, d2, eE int32
	var eF, d3, d4, eG, eH, d5, eI, sA, sB, gn, gp, d6, sC, d7, gq, gr int32
	var sD, gs, gt, eJ, d8, gu, sE, gv, gw, eK, eL, gx, gy, gz, gA, gB int32
	var eM, eN, eO, sF, sG, sH, gC, sI, gD, sJ, gE, sK, gF, sL, cK, cL int32
	var gG, gH, gI, gJ, gK, sM, gL, sN, sO, sP, gM, cM, gN, gO, gP, gQ int32
	var sQ, sR, gR, sS, sT, eP, sU, gS, sV, sW, sX, eQ, sY, sZ, s0, s1 int32
	var eR, s2, s3, gT, s4, s5, s6, s7, s8, s9, ta, tb, tc, td, d9, te int32
	var tf, bW, gU, tg, th, ti, gV, gW, ea, tj, tk, bX, gX, tl, tm, tn int32
	var gY, gZ, g0, to, g1, tp, bm, g2, tq, g3, bY, g4, tr, ts, tt, g5 int32
	var g6, g7, g8, tu, g9, eS, bn, ha, tv, hb, bZ, hc, tw, tx, ty, hd int32
	var he, hf, hg, eT, tz, tA, tB, ay, hh, hi, eb, hj, b0, hk, tC, tD int32
	var tE, hl, hm, b1, hn, tF, tG, tH, ho, hp, hq, hr, hs, tI, ht, tJ int32
	var bo, hu, tK, hv, b2, hw, tL, tM, tN, hx, hy, hz, hA, hB, tO, ec int32
	var tP, bp, hC, tQ, hD, b3, hE, tR, tS, tT, hF, hG, hH, hI, bq, tU int32
	var tV, tW, tX, tY, tZ, b4, b5, t0, t1, t2, t3, t4, eU, hJ, b6, t5 int32
	var t6, t7, hK, hL, hM, hN, hO, eV, t8, t9, ua, az, hP, hQ, ed, hR int32
	var b7, hS, ub, uc, ud, hT, hU, b8, hV, ue, uf, ug, hW, hX, hY, hZ int32
	var h0, uh, ee, ui, br, h1, uj, h2, b9, h3, uk, ul, um, h4, h5, h6 int32
	var h7, ef, un, uo, up, uq, ai, eW, h8, h9, ca, ia, cb, ib, ur, us int32
	var ut, ic, id, cc, ie, uu, uv, uw, ig, ih, cd, ii, ux, uy, uz, ij int32
	var ik, il, im, ce, uA, uB, uC, uD, uE, uF, O, cN, in, io, ip, iq int32
	var aA, ir, cf, is, uG, uH, uI, it, iu, cg, iv, uJ, uK, uL, iw, ix int32
	var ch, iy, uM, uN, uO, iz, iA, ci, iB, uP, uQ, uR, iC, iD, cj, iE int32
	var uS, uT, uU, iF, iG, iH, iI, iJ, uV, iK, uW, bs, iL, uX, iM, ck int32
	var iN, uY, uZ, u0, iO, iP, iQ, iR, iS, u1, iT, u2, bt, iU, u3, iV int32
	var cl, iW, u4, u5, u6, iX, iY, iZ, i0, i1, u7, i2, u8, bu, i3, u9 int32
	var i4, cm, i5, va, vb, vc, i6, i7, i8, i9, ja, vd, jb, ve, bv, jc int32
	var vf, vg, cn, jd, je, vh, vi, vj, jf, jg, jh, ji, jj, vk, jk, vl int32
	var bw, jl, vm, jm, co, jn, vn, vo, vp, jo, jp, jq, jr, js, vq, jt int32
	var vr, bx, ju, vs, jv, cp, jw, vt, vu, vv, jx, jy, jz, jA, jB, vw int32
	var jC, vx, by, jD, vy, vz, cq, jE, jF, vA, vB, vC, jG, jH, jI, jJ int32
	var jK, vD, jL, vE, bz, jM, vF, jN, cr, jO, vG, vH, vI, jP, jQ, jR int32
	var jS, jT, vJ, jU, vK, bA, jV, vL, jW, cs, jX, vM, vN, vO, jY, jZ int32
	var j0, j1, j2, vP, j3, vQ, bB, j4, vR, j5, ct, j6, vS, vT, vU, j7 int32
	var j8, j9, ka, kb, vV, kc, vW, bC, kd, vX, ke, cu, kf, vY, vZ, v0 int32
	var kg, kh, ki, kj, kk, v1, cv, v2, bD, kl, v3, km, cw, kn, v4, v5 int32
	var v6, ko, kp, kq, kr, v7, v8, cx, ks, kt, v9, wa, wb, ku, kv, wc int32
	var wd, cy, kw, kx, we, wf, wg, ky, kz, aa, kA, cO, kB, wh, wi, wj int32
	var kC, kD, wk, wl, wm, kE, kF, wn, wo, wp, eX, kG, wq, wr, ws, cP int32
	var wt, wu, wv, ww, aJ, wx, wy, eY, kH, cQ, eZ, kI, wz, wA, wB, kJ int32
	var kK, wC, wD, cz, V, kL, kM, kN, eg, Q, kO, kP, kQ, ab, kR, kS int32
	var kT, wE, W, wF, wG, kU, kV, ap, e0, kW, wH, wI, wJ, kX, wK, wL int32
	var wM, cR, wN, wO, wP, wQ, aK, wR, cS, wS, wT, wU, kY, wV, wW, kZ int32
	var k0, k1, k2, wX, wY, bE, wZ, k3, w0, w1, w2, k4, k5, k6, k7, k8 int32
	var k9, la, lb, H, k, lc, N, w3, w4, w5, w6, ld, w7, w8, w9, xa int32
	var le, xb, xc, xd, xe, lf, xf, xg, xh, xi, lg, xj, xk, xl, xm, lh int32
	var xn, xo, xp, xq, li, xr, xs, xt, xu, lj, xv, xw, xx, xy, lk, xz int32
	var xA, xB, xC, ll, xD, xE, xF, xG, lm, xH, xI, xJ, xK, ln, xL, xM int32
	var xN, xO, lo, xP, xQ, xR, xS, lp, xT, xU, xV, xW, lq, xX, xY, xZ int32
	var x0, lr, x1, x2, x3, x4, ls, x5, x6, x7, x8, lt, x9, ya, yb, yc int32
	var lu, yd, ye, yf, yg, lv, yh, yi, yj, yk, lw, yl, ym, yn, yo, lx int32
	var ly, yp, yq, yr, lz, lA, aq, lB, e1, lC, ys, yt, yu, e2, lD, yv int32
	var yw, yx, cT, yy, yz, yA, yB, a4, yC, cU, lE, lF, yD, yE, yF, lG int32
	var lH, lI, e3, yG, lJ, yH, c, ar, lK, lL, lM, yI, yJ, yK, lN, lO int32
	var yL, yM, yN, lP, lQ, yO, yP, yQ, lR, lS, yR, yS, yT, yU, yV, yW int32
	var lT, yX, yY, lU, lV, lW, lX, yZ, y0, lY, lZ, l1, y1, y2, l2, l3 int32
	var y3, y4, y5, l4, y6, y7, y8, y9, l5, e4, cV, aL, e5, l6, za, zb int32
	var zc, cW, zd, ze, zf, zg, bF, zh, cX, e6, zi, zj, bG, l7, l8, zk int32
	var zl, zm, l9, zn, zo, ma, mb, mc, md, eh, a5, me, mf, zp, zq, zr int32
	var cY, zs, zt, zu, zv, bH, zw, cZ, e7, zx, zy, bI, mg, mh, zz, zA int32
	var zB, mi, zC, zD, mj, mk, ml, mm, aM, e8, mn, mo, zE, zF, zG, c0 int32
	var zH, zI, zJ, zK, bJ, zL, c1, e9, zM, zN, bK, mp, mq, mr, zO, zP int32
	var zQ, ms, zR, zS, mt, mu, mv, mw, c2, aN, fa, mx, zT, zU, zV, c3 int32
	var zW, zX, zY, zZ, bL, z0, c4, fb, z1, z2, bM, my, mz, z3, z4, z5 int32
	var mA, z6, z7, mB, mC, mD, mE, fc, aO, fd, mF, z8, z9, Aa, c5, Ab int32
	var Ac, Ad, Ae, aP, Af, c6, Ag, Ah, Ai, mG, Aj, Ak, mH, mI, mJ, mK int32
	var aQ, fe, mL, mM, Al, Am, An, c7, Ao, Ap, Aq, Ar, aR, As, c8, At int32
	var Au, Av, mN, Aw, Ax, mO, mP, mQ, mR, bN, P, mS, mT, Ay, Az, AA int32
	var mU, mV, AB, AC, AD, mW, mX, AE, AF, AG, mY, mZ, AH, AI, AJ, ff int32
	var m0, AK, AL, AM, c9, AN, AO, AP, AQ, ag, AR, ei, AS, AT, m1, m2 int32
	var m3, AU, AV, da, AW, AX, AY, m4, AZ, A0, m5, m6, m7, m8, A, m9 int32
	var R, na, A1, A2, A3, nb, A4, A5, A6, A7, nc, A8, A9, Ba, Bb, nd int32
	var Bc, Bd, Be, Bf, ne, Bg, Bh, Bi, Bj, nf, Bk, Bl, Bm, Bn, fg, Bo int32
	var Bp, Bq, Br, G, ng, nh, Bs, Bt, Bu, ni, nj, Bv, Bw, Bx, nk, nl int32
	var By, Bz, BA, nm, nn, BB, BC, BD, no, np, BE, BF, BG, nq, nr, BH int32
	var BI, BJ, ns, nt, BK, BL, BM, nu, nv, BN, BO, BP, nw, BQ, BR, BS int32
	var db, BT, BU, BV, BW, aB, BX, nx, ny, nz, nA, nB, nC, BY, BZ, B0 int32
	var nD, B1, B2, nE, nF, nG, nH, fh, ac, nI, B3, B4, B5, B6, nJ, B7 int32
	var B8, B9, Ca, nK, Cb, Cc, Cd, Ce, nL, Cf, Cg, Ch, Ci, nM, Cj, Ck int32
	var Cl, Cm, fi, Cn, Co, Cp, Cq, X, nN, nO, Cr, Cs, Ct, nP, nQ, Cu int32
	var Cv, Cw, nR, nS, Cx, Cy, Cz, nT, nU, CA, CB, CC, nV, nW, CD, CE int32
	var CF, nX, nY, CG, CH, CI, nZ, n0, CJ, CK, CL, fj, n1, CM, CN, CO int32
	var dc, CP, CQ, CR, CS, aC, CT, n2, n3, n4, n5, n6, n7, CU, CV, CW int32
	var n8, CX, CY, n9, oa, ob, oc, aS, fk, od, oe, CZ, C0, C1, dd, C2 int32
	var C3, C4, C5, aT, C6, de, C7, C8, C9, of, Da, Db, og, oh, oi, oj int32
	var ok, Dc, Dd, ol, De, aU, Df, om, Dg, Dh, df, fl, cA, on, oo, op int32
	var oq, Di, Dj, Dk, or, os, ot, ou, ov, ow, aj, ox, ej, oy, Dl, Dm int32
	var Dn, oz, oA, Do, Dp, Dq, fm, oB, Dr, Ds, Dt, dg, Du, Dv, Dw, Dx int32
	var a6, Dy, dh, oC, oD, Dz, DA, DB, oE, oF, as, oG, fn, oH, DC, DD int32
	var DE, fo, oI, DF, DG, DH, di, DI, DJ, DK, DL, a7, DM, dj, oJ, oK int32
	var DN, DO, DP, oL, oM, ak, oN, ek, DQ, DR, DS, DT, fp, DU, DV, DW int32
	var DX, ah, oO, oP, DY, DZ, D0, oQ, oR, D1, D2, D3, oS, oT, D4, D5 int32
	var D6, oU, oV, D7, D8, D9, oW, oX, Ea, Eb, Ec, fq, oY, Ed, Ee, Ef int32
	var dk, Eg, Eh, Ei, Ej, aV, Ek, oZ, o0, o1, o2, o3, o4, o5, o6, El int32
	var Em, En, o7, o8, ad, fr, bO, Eo, Ep, Eq, Er, Y, o9, pa, Es, Et int32
	var Eu, pb, pc, Ev, Ew, Ex, pd, pe, Ey, Ez, EA, fs, pf, EB, EC, ED int32
	var dl, EE, EF, EG, EH, aW, EI, pg, ph, pi, pj, pk, pl, pm, pn, EJ int32
	var EK, EL, po, pp, at, pq, ft, pr, EM, EN, EO, fu, ps, EP, EQ, ER int32
	var dm, ES, ET, EU, EV, a8, EW, dn, pt, pu, EX, EY, EZ, pv, pw, aD int32
	var px, py, E0, E1, E2, pz, pA, E3, E4, E5, fv, pB, E6, E7, E8, do int32
	var E9, Fa, Fb, Fc, a9, Fd, dp, pC, pD, Fe, Ff, Fg, pE, pF, al, pG int32
	var el, pH, Fh, Fi, Fj, pI, pJ, Fk, Fl, Fm, fw, pK, Fn, Fo, Fp, dq int32
	var Fq, Fr, Fs, Ft, ba, Fu, dr, pL, pM, Fv, Fw, Fx, pN, pO, aX, pP int32
	var pQ, Fy, Fz, FA, fx, pR, FB, FC, FD, ds, FE, FF, FG, FH, bb, FI int32
	var dt, pS, pT, FJ, FK, FL, pU, pV, au, pW, fy, pX, FM, FN, FO, fz int32
	var pY, FP, FQ, FR, du, FS, FT, FU, FV, bc, FW, dv, pZ, p0, FX, FY int32
	var FZ, p1, p2, ae, fA, p3, F0, F1, F2, F3, Z, p4, dw, p5, F4, F5 int32
	var F6, p6, p7, F7, F8, F9, p8, p9, Ga, Gb, Gc, fB, qa, Gd, Ge, Gf int32
	var dx, Gg, Gh, Gi, Gj, aY, Gk, qb, qc, qd, qe, qf, qg, qh, qi, Gl int32
	var Gm, Gn, qj, qk, av, ql, fC, qm, Go, Gp, Gq, fD, qn, Gr, Gs, Gt int32
	var dy, Gu, Gv, Gw, Gx, bd, Gy, dz, qo, qp, Gz, GA, GB, qq, qr, GC int32
	var GD, aZ, em, aw, qs, qt, GE, GF, GG, qu, GH, GI, GJ, dA, GK, GL int32
	var GM, GN, bP, GO, dB, qv, cB, qw, qx, qy, qz, dC, qA, GP, GQ, GR int32
	var qB, qC, GS, GT, GU, be, fE, GV, GW, cC, GX, cD, qD, qE, cE, qF int32
	var qG, qH, qI, fF, qJ, GY, GZ, G4, qK, qL, Ha, Hb, cF, Hc, cG, qM int32
	var qN, qO, qP, Hd, He, Hf, qQ, qR, ax, qS, fG, qT, Hg, Hh, Hi, fH int32
	var qU, Hj, Hk, Hl, dD, Hm, Hn, Ho, Hp, bf, Hq, dE, qV, qW, Hr, Hs int32
	var Ht, qX, qY, a0, qZ, q0, Hu, Hv, Hw, fI, q1, Hx, Hy, Hz, dF, HA int32
	var HB, HC, HD, bg, HE, dG, q2, q3, HF, HG, HH, q4, q5, am, q6, en int32
	var q7, HI, HJ, HK, q8, q9, HL, HM, HN, fJ, ra, HO, HP, HQ, dH, HR int32
	var HS, HT, HU, a1, HV, HW, fK, rb, dI, rc, rd, HX, HY, HZ, re, rf int32
	var aE, rg, rh, H0, H1, H2, ri, rj, H3, H4, H5, fL, rk, H6, H7, H8 int32
	var dJ, H9, Ia, Ib, Ic, bh, Id, dK, rl, rm, Ie, If, Ig, rn, ro, an int32
	var rp, eo, rq, Ih, Ii, Ij, rr, rs, Ik, Il, Im, fM, rt, In, Io, Ip int32
	var dL, Iq, Ir, Is, It, bi, Iu, dM, ru, rv, Iv, Iw, Ix, rw, rx, aF int32
	var ry, rz, Iy, Iz, IA, rA, rB, IB, IC, ID, fN, rC, IE, IF, IG, dN int32
	var IH, II, IJ, IK, bj, IL, dO, rD, rE, IM, IN, IO, rF, rG, ao, rH int32
	var ep, rI, IP, IQ, IR, rJ, rK, IS, IT, IU, fO, rL, IV, IW, IX, dP int32
	var IY, IZ, I0, I1, bk, I2, dQ, rM, rN, I3, I4, I5, rO, rP, cH, rQ int32
	var rR, I6, I7, I8, rS, rT, w, x, y, z, eq, er, fP, fQ, es, bQ int32
	var aG, aH, aI, rU, a2, bR, dR, B, C, D, rV, dS, rW, rX, E, F int32
	var S, T, U, rY, l, s, t, u, v, rZ, r0, fR, n, o, p, q int32
	var r, r1, r2, dT, dU, dV, dW, g, h, i, j, r3, r4, dX, dY, dZ int32
	var I, J, K, L, r5, r6, bS, bT, bU, et, r7, r8, r9, I9, Ja, Jb int32
	var fS, fT, sa, sb, d, e, f, Jc, sc, Jd, Je, fU, sd, eu, Jf, se int32
	var sf, Jg, Jh, Ji, Jj, a3, Jk, Jl, sg, fV, fW int32
	var Jm, Jn int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sq, wx, wR, wZ, yC, zh, zw, zL, z0, Af, As, AR, BX, CT, C6, Df
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Dy, DM, Ek, EI, EW, Fd, Fu, FI, FW, Gk, Gy, GO, Hq, HE, HV, Id
	_, _, _ = Iu, IL, I2
	sh = m.G0
	b = sh - 256
	m.G0 = b
	si = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[17])))
	if fX == 0 {
		goto cm
	}
	if fX != l0 {
		goto cn
	}
	fV = 0
	fW = b
ab:
	m.G0 = fW + 256
	return fV
cm:
	fY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fY {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fY + 1
co:
	fZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[17]))) = l0
	d0 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[18]))) = d0
	ev = 0
	if d0 != 0 {
		goto cp
	}
	d = b
	e = ev
	f = 1
a:
	Jc = m.G1
	sc = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[17])))
	if sc == 0 {
		goto cq
	}
	Jd = m.G1
	Je = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[18])))
	if e^1|base.B2i32(Je == 0) != 0 {
		eu = sc
		goto cr
	}
	fU = m.G1
	Fn3552(m, fU+96993, f, fU+3459)
	a = m.M
	sd = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[17])))
	if sd == 0 {
		a3 = d
		goto m
	}
	eu = sd
cr:
	Jf = m.G1
	*(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[17]))) = 0
	se = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < se {
		a3 = d
		goto m
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = sf
	if sf != 0 {
		a3 = d
		goto m
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	a3 = d
m:
	Jk = m.G1
	Jl = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[17])))
	if Jl != 0 {
		goto cs
	}
	sg = -1
ct:
	fV = sg
	fW = a3
	goto ab
cn:
	sj = m.G1
	sk = m.G6
	sl = *(*int32)(unsafe.Add(a, uint32(sk)))
	m.Env.PyErr_SetString(m, sl, sj+105802)
	a = m.M
	fV = -1
	fW = b
	goto ab
cp:
	f0 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < f0 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = f0 + 1
cu:
	f1 = m.G1
	f2 = m.Env.PyImport_AddModuleRef(m, f1+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[19]))) = f2
	if f2 == 0 {
		d = b
		e = ev
		f = 1
		goto a
	}
	f3 = m.G1
	f4 = m.Env.PyImport_AddModuleRef(m, f3+68205)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[20]))) = f4
	if f4 == 0 {
		d = b
		e = ev
		f = 1
		goto a
	}
	f5 = 0
	ew = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[17])))
	sn = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[19])))
	so = m.Env.PyObject_SetAttrString(m, sm, ew+87812, sn)
	a = m.M
	if !(f5 <= so) {
		d = b
		e = f5
		f = 1
		goto a
	}
	sp = m.G7
	ex = *(*int32)(unsafe.Add(a, uint32(sp)))
	if ex&-65536 == 51314688 {
		goto cv
	}
	f6 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(ex) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(ex)>>(uint(f6)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	ey = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ey + 96998
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ey + 57452
	f7 = b + 48
	sq = m.Env.PyOS_snprintf(m, f7, int32(200), ey+78831, b+f6)
	a = m.M
	f8 = 1
	ez = 0
	sr = m.Env.PyErr_WarnEx(m, ez, f7, f8)
	a = m.M
	if sr < ez {
		d = b
		e = ez
		f = f8
		goto a
	}
cv:
	f9 = 0
	ss = m.G1
	ga = m.Env.PyTuple_New(m, f9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[21]))) = ga
	if ga == 0 {
		d = b
		e = f9
		f = 1
		goto a
	}
	gb = 0
	gc = m.G1
	gd = m.Env.PyBytes_FromStringAndSize(m, gc+106664, gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[22]))) = gd
	if gd == 0 {
		d = b
		e = gb
		f = 1
		goto a
	}
	ge = 0
	gf = m.G1
	gg = m.Env.PyUnicode_FromStringAndSize(m, gf+106664, ge)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[23]))) = gg
	if gg == 0 {
		d = b
		e = ge
		f = 1
		goto a
	}
	eA = 0
	af = m.Env.PyBytes_FromStringAndSize(m, eA, int32(7103))
	a = m.M
	if af == eA {
		d = b
		e = eA
		f = 1
		goto a
	}
	cI = af + 16
	gh = 0
	gi = gh
	eB = gh
cw:
	st = m.G1
	su = int32(*(*uint8)(unsafe.Add(a, uint32(st+278928+eB))))
	bV = gi
	d1 = su | 65280
	bl = eB + 1
cx:
	if d1&1 == 0 {
		goto cy
	}
	sv = m.G1
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(sv+278928+bl))))
	*(*uint8)(unsafe.Add(a, uint32(cI+bV))) = uint8(sw)
	gj = 1
	d3 = bV + gj
	d4 = bl + gj
cz:
	if 7103 <= uint32(d3) {
		goto cA
	}
	if d1&512 == 0 {
		gi = d3
		eB = d4
		goto cw
	}
	bV = d3
	d1 = int32(uint32(d1) >> 1)
	bl = d4
	goto cx
cA:
	if d4 != 4813 {
		goto cB
	}
	eG = 0
	eH = eG
	d5 = eG
	eI = eG
cC:
	sA = m.G1
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(sA+277440+d5))))
	gn = sB & 127
	gp = 0
	d6 = m.Env.PyUnicode_DecodeUTF8(m, cI+eH, gn, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d6
	if d6 == gp {
		d7 = d6
		goto ac
	}
	if uint32(eI) < 34 {
		d7 = d6
		goto ac
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	sC = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d7 = sC
ac:
	if d7 != 0 {
		goto cD
	}
	gq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gq {
		goto ad
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gr
	if gr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ad:
	d = b
	e = 0
	f = 1
	goto a
cy:
	gk = bl + 2
	sx = m.G1
	gl = sx + 278928 + bl
	gm = int32(*(*int8)(unsafe.Add(a, uint32(gl))))
	eC = gm & 255
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(gl+1))))
	if gm <= -1 {
		goto cE
	}
	eD = gk
	d2 = cJ
	eE = eC
ae:
	eF = d2 + 3
	if eF == 0 {
		goto cF
	}
	base.MemoryCopy(m, cI+bV, cI+(bV-(eE+d2))+-3, eF)
cF:
	d3 = eF + bV
	d4 = eD
	goto cz
cE:
	if !(base.I32_extend8_s(cJ) < 0) {
		eD = gk
		d2 = cJ & 31
		eE = cJ<<2&384 + eC
		goto ae
	}
	sy = m.G1
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(sy+278928+bl+2))))
	eD = bl + 3
	d2 = sz
	eE = cJ<<7&16256 + eC
	goto ae
cB:
	I9 = m.G1
	Ja = m.G6
	Jb = *(*int32)(unsafe.Add(a, uint32(Ja)))
	m.Env.PyErr_SetString(m, Jb, I9+77335)
	a = m.M
	fS = 1
	fT = 0
	sa = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < sa {
		d = b
		e = fT
		f = fS
		goto a
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = sb
	if sb != 0 {
		d = b
		e = fT
		f = fS
		goto a
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	d = b
	e = fT
	f = fS
	goto a
cG:
	eJ = gs
	d8 = -136
cH:
	gu = m.G1
	sE = int32(*(*uint16)(unsafe.Add(a, uint32(gu+278784+d8+136))))
	gv = sE & 511
	gw = m.Env.PyBytes_FromStringAndSize(m, cI+eJ, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gu+932852+d8+1812))) = gw
	if gw != 0 {
		goto cI
	}
	eK = 1
	eL = 0
	gx = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gx {
		d = b
		e = eL
		f = eK
		goto a
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gy
	if gy != 0 {
		d = b
		e = eL
		f = eK
		goto a
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	d = b
	e = eL
	f = eK
	goto a
cD:
	sD = m.G1
	*(*int32)(unsafe.Add(a, uint32(sD+932852+d5+344))) = d7
	gs = eH + gn
	gt = eI + 1
	if gt != 333 {
		eH = gs
		d5 = d5 + 4
		eI = gt
		goto cC
	}
	goto cG
cJ:
	gA = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gA {
		goto af
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gB
	if gB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
af:
	eM = 344
cK:
	eN = 1
	eO = 0
	sF = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(sF+932852+eM)))
	sH = m.Env.PyObject_Hash(m, sG)
	a = m.M
	if sH == -1 {
		d = b
		e = eO
		f = eN
		goto a
	}
	gC = eM + 4
	if gC != 1812 {
		eM = gC
		goto cK
	}
	sI = m.G1
	gD = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[24]))) = gD
	if gD == 0 {
		d = b
		e = eO
		f = eN
		goto a
	}
	sJ = m.G1
	gE = m.Env.PyLong_FromLong(m, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[25]))) = gE
	if gE == 0 {
		d = b
		e = eO
		f = eN
		goto a
	}
	sK = m.Env.PyErr_Occurred(m)
	a = m.M
	if sK != 0 {
		goto j
	}
	gF = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if gF == 0 {
		goto r
	}
	sL = m.G1
	cK = m.Env.PyUnicode_FromStringAndSize(m, sL+94613, int32(9))
	a = m.M
	if cK == 0 {
		goto r
	}
	cL = m.Env.PyObject_GetItem(m, gF, cK)
	a = m.M
	gG = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gG {
		goto ag
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = gH
	if gH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ag:
	if cL == 0 {
		goto r
	}
	gI = m.Env.PyObject_IsTrue(m, cL)
	a = m.M
	gJ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gJ {
		goto ah
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = gK
	if gK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
ah:
	if gI == -1 {
		goto r
	}
	sM = m.G1
	*(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[26]))) = gI
cL:
	sP = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = sP
	gM = 1
	cM = m.Env.PyTuple_Pack(m, gM, b)
	a = m.M
	if cM == 0 {
		goto cM
	}
	gN = m.G1
	gO = Fn3531(m, 0, gN+753440, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[27]))) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gP {
		gR = gO
		goto cN
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = gQ
	if gQ != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
cO:
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[27])))
	gR = sR
cN:
	if gR != 0 {
		goto ai
	}
cM:
	sS = m.Env.PyErr_Occurred(m)
	a = m.M
	if sS == 0 {
		goto ai
	}
	d = b
	e = gM
	f = 1
	goto a
cI:
	gz = d8 + 4
	if gz != 0 {
		eJ = eJ + gv
		d8 = gz
		goto cH
	}
	goto cJ
j:
	r9 = 1
	d = b
	e = r9
	f = r9
	goto a
r:
	gL = 1
	sN = m.G1
	*(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[26]))) = gL
	sO = m.Env.PyErr_Occurred(m)
	a = m.M
	if sO == 0 {
		goto cL
	}
	d = b
	e = gL
	f = 1
	goto a
ai:
	sT = m.Env.PyErr_Occurred(m)
	a = m.M
	if sT != 0 {
		goto j
	}
	eP = m.G1
	sU = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[27])))
	gS = Fn3531(m, sU, eP+753528, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[28]))) = gS
	if gS != 0 {
		goto cP
	}
	sV = m.Env.PyErr_Occurred(m)
	a = m.M
	if sV != 0 {
		goto j
	}
cP:
	sW = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[29])))
	if sX == 0 {
		goto cQ
	}
	eQ = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[17])))
	sZ = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[30])))
	s0 = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[31])))
	s1 = m.Env.PyObject_SetAttr(m, sY, sZ, s0)
	a = m.M
	if s1 < 0 {
		goto j
	}
cQ:
	eR = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if eR == 0 {
		goto j
	}
	s2 = m.G1
	s3 = m.Env.PyDict_GetItemString(m, eR, s2+96998)
	a = m.M
	if s3 != 0 {
		goto cR
	}
	gT = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[17])))
	s5 = m.Env.PyDict_SetItemString(m, eR, gT+96998, s4)
	a = m.M
	if s5 < 0 {
		goto j
	}
cR:
	s6 = Fn3532(m)
	a = m.M
	if s6 < 0 {
		goto j
	}
	s7 = Fn3533(m)
	a = m.M
	if s7 < 0 {
		goto j
	}
	s8 = Fn3534(m)
	a = m.M
	if s8 < 0 {
		goto j
	}
	s9 = Fn3535(m)
	a = m.M
	if s9 < 0 {
		goto j
	}
	ta = Fn3536(m)
	a = m.M
	if ta < 0 {
		goto j
	}
	tb = Fn3537(m)
	a = m.M
	if tb < 0 {
		goto j
	}
	tc = Fn3538(m)
	a = m.M
	if tc < 0 {
		goto j
	}
	td = Fn3539(m)
	a = m.M
	if td < 0 {
		goto j
	}
	d9 = 0
	te = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[32])))
	bW = Fn3540(m, tf, d9, d9)
	a = m.M
	if bW == d9 {
		goto j
	}
	gU = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[18])))
	th = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[32])))
	ti = m.Env.PyDict_SetItem(m, tg, th, bW)
	a = m.M
	if 0 <= ti {
		goto cS
	}
	S = bW
	T = 1
	U = d9
i:
	rY = 0
	l = S
	s = T
	t = U
	u = rY
	v = rY
c:
	rZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < rZ {
		goto aj
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = r0
	if r0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aj:
	fR = 0
	if u == fR {
		dT = s
		dU = t
		dV = v
		dW = fR
		goto v
	}
	n = s
	o = t
	p = u
	q = v
	r = fR
d:
	r1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < r1 {
		dT = n
		dU = o
		dV = q
		dW = r
		goto v
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = r2
	if r2 != 0 {
		dT = n
		dU = o
		dV = q
		dW = r
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	dT = n
	dU = o
	dV = q
	dW = r
v:
	if dV == 0 {
		dX = dT
		dY = dU
		dZ = dW
		goto w
	}
	g = dT
	h = dU
	i = dV
	j = dW
b:
	r3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r3 {
		dX = g
		dY = h
		dZ = j
		goto w
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = r4
	if r4 != 0 {
		dX = g
		dY = h
		dZ = j
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	dX = g
	dY = h
	dZ = j
w:
	if dY == 0 {
		bS = b
		bT = dX
		bU = dZ
		goto x
	}
	I = b
	J = dX
	K = dY
	L = dZ
h:
	r5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < r5 {
		bS = I
		bT = J
		bU = L
		goto x
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = r6
	if r6 != 0 {
		bS = I
		bT = J
		bU = L
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	bS = I
	bT = J
	bU = L
x:
	et = 1
	if bU == 0 {
		d = bS
		e = et
		f = bT
		goto a
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < r7 {
		d = bS
		e = et
		f = bT
		goto a
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = r8
	if r8 != 0 {
		d = bS
		e = et
		f = bT
		goto a
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	d = bS
	e = et
	f = bT
	goto a
cS:
	gV = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gV {
		goto ak
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gW
	if gW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ak:
	ea = 0
	tj = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[33])))
	bX = Fn3540(m, tk, ea, ea)
	a = m.M
	if bX == 0 {
		d = b
		e = 1
		f = 2
		goto a
	}
	gX = m.G1
	tl = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[18])))
	tm = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[33])))
	tn = m.Env.PyDict_SetItem(m, tl, tm, bX)
	a = m.M
	if !(0 <= tn) {
		S = bX
		T = 2
		U = ea
		goto i
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gY {
		goto al
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gZ
	if gZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
al:
	g0 = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = to
	g1 = 1
	tp = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[35])))
	bm = Fn3540(m, tp, b+48, g1)
	a = m.M
	if bm == 0 {
		d = b
		e = g1
		f = 3
		goto a
	}
	g2 = 3
	tq = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[34])))
	bY = Fn3541(m, bm, g3)
	a = m.M
	if bY == 0 {
		S = bm
		T = g2
		U = ea
		goto i
	}
	g4 = 0
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[18])))
	tt = m.Env.PyDict_SetItem(m, ts, g3, bY)
	a = m.M
	if tt < g4 {
		w = bm
		x = g2
		y = g4
		z = bY
		goto e
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < g5 {
		goto am
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = g6
	if g6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
am:
	g7 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < g7 {
		goto an
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = g8
	if g8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
an:
	tu = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g9
	eS = 1
	bn = Fn3540(m, g9, b+48, eS)
	a = m.M
	if bn != 0 {
		goto cT
	}
	d = b
	e = eS
	f = 4
	goto a
g:
	S = E
	T = F
	U = 0
	goto i
ao:
	n = 114
	o = 0
	p = c
	q = rW
	r = rX
	goto d
p:
	rW = ar
	rX = dS
	goto ao
f:
	rV = 0
	n = B
	o = rV
	p = C
	q = D
	r = rV
	goto d
q:
	B = dR
	C = c
	D = 0
	goto f
ap:
	n = eh
	o = a5
	p = c
	q = me
	r = 0
	goto d
n:
	n = fh
	o = ac
	p = c
	q = bR
	r = 0
	goto d
l:
	n = fh
	o = ac
	p = c
	q = X
	r = a2
	goto d
k:
	rU = 0
	n = aG
	o = rU
	p = aH
	q = rU
	r = aI
	goto d
o:
	n = ek
	o = 0
	p = ak
	q = ah
	r = bQ
	goto d
s:
	g = 384
	h = 0
	i = aD
	j = es
	goto b
y:
	g = 409
	h = 0
	i = aX
	j = fQ
	goto b
z:
	g = 492
	h = 0
	i = a0
	j = fP
	goto b
t:
	g = 509
	h = 0
	i = aE
	j = er
	goto b
u:
	g = 541
	h = 0
	i = aF
	j = eq
	goto b
e:
	l = w
	s = x
	t = y
	u = z
	v = 0
	goto c
cT:
	ha = 4
	tv = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[36])))
	bZ = Fn3541(m, bn, hb)
	a = m.M
	if bZ == 0 {
		E = bn
		F = ha
		goto g
	}
	hc = 0
	tw = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[18])))
	ty = m.Env.PyDict_SetItem(m, tx, hb, bZ)
	a = m.M
	if ty < hc {
		w = bn
		x = ha
		y = hc
		z = bZ
		goto e
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hd {
		goto aq
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = he
	if he != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aq:
	hf = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hf {
		goto ar
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hg
	if hg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ar:
	eT = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tz
	tA = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tA
	tB = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[39])))
	ay = Fn3540(m, tB, b+48, 2)
	a = m.M
	if ay == 0 {
		d = b
		e = eS
		f = 5
		goto a
	}
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[38])))
	eb = 5
	hj = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[37])))
	b0 = Fn3541(m, ay, hj)
	a = m.M
	if b0 == 0 {
		E = ay
		F = eb
		goto g
	}
	hk = 0
	tC = m.G1
	tD = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[18])))
	tE = m.Env.PyDict_SetItem(m, tD, hj, b0)
	a = m.M
	if tE < hk {
		w = ay
		x = eb
		y = hk
		z = b0
		goto e
	}
	hl = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hl {
		goto as
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hm
	if hm != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
as:
	b1 = Fn3541(m, ay, hi)
	a = m.M
	if b1 == 0 {
		E = ay
		F = eb
		goto g
	}
	hn = 0
	tF = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[18])))
	tH = m.Env.PyDict_SetItem(m, tG, hi, b1)
	a = m.M
	if tH < hn {
		w = ay
		x = eb
		y = hn
		z = b1
		goto e
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ho {
		goto at
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hp
	if hp != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
at:
	hq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hq {
		goto au
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hr
	if hr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
au:
	hs = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tI
	ht = 1
	tJ = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[41])))
	bo = Fn3540(m, tJ, b+48, ht)
	a = m.M
	if bo == 0 {
		d = b
		e = ht
		f = 6
		goto a
	}
	hu = 6
	tK = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[40])))
	b2 = Fn3541(m, bo, hv)
	a = m.M
	if b2 == 0 {
		E = bo
		F = hu
		goto g
	}
	hw = 0
	tL = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[18])))
	tN = m.Env.PyDict_SetItem(m, tM, hv, b2)
	a = m.M
	if tN < hw {
		w = bo
		x = hu
		y = hw
		z = b2
		goto e
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hx {
		goto av
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hy
	if hy != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
av:
	hz = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hz {
		goto aw
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hA
	if hA != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aw:
	hB = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tO
	ec = 1
	tP = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[43])))
	bp = Fn3540(m, tP, b+48, ec)
	a = m.M
	if bp == 0 {
		d = b
		e = ec
		f = 7
		goto a
	}
	hC = 7
	tQ = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[42])))
	b3 = Fn3541(m, bp, hD)
	a = m.M
	if b3 == 0 {
		E = bp
		F = hC
		goto g
	}
	hE = 0
	tR = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[18])))
	tT = m.Env.PyDict_SetItem(m, tS, hD, b3)
	a = m.M
	if tT < hE {
		w = bp
		x = hC
		y = hE
		z = b3
		goto e
	}
	hF = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hF {
		goto ax
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hG
	if hG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
ax:
	hH = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hH {
		goto ay
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = hI
	if hI != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ay:
	bq = m.G1
	Jm = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Jm
	tU = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tU
	tV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = tV
	tW = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tW
	tX = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tX
	tY = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tY
	tZ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[50])))
	b4 = Fn3540(m, tZ, b+48, 7)
	a = m.M
	if b4 == 0 {
		d = b
		e = ec
		f = 8
		goto a
	}
	b5 = m.G1
	Jn = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Jn
	t0 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t0
	t1 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t1
	t2 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t2
	t3 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t3
	t4 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t4
	eU = 0
cU:
	hJ = *(*int32)(unsafe.Add(a, uint32(b+48+eU)))
	b6 = Fn3541(m, b4, hJ)
	a = m.M
	if b6 == 0 {
		goto az
	}
	t5 = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[18])))
	t7 = m.Env.PyDict_SetItem(m, t6, hJ, b6)
	a = m.M
	if t7 < 0 {
		goto az
	}
	hK = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < hK {
		goto aA
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = hL
	if hL != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aA:
	hM = eU + 4
	if hM != 28 {
		eU = hM
		goto cU
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hN {
		goto aB
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = hO
	if hO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aB:
	eV = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t8
	t9 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t9
	ua = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[53])))
	az = Fn3540(m, ua, b+48, 2)
	a = m.M
	if az != 0 {
		goto cV
	}
	d = b
	e = ec
	f = 18
	goto a
az:
	w = b4
	x = 8
	y = 0
	z = b6
	goto e
cV:
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[52])))
	ed = 18
	hR = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[51])))
	b7 = Fn3541(m, az, hR)
	a = m.M
	if b7 == 0 {
		E = az
		F = ed
		goto g
	}
	hS = 0
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[18])))
	ud = m.Env.PyDict_SetItem(m, uc, hR, b7)
	a = m.M
	if ud < hS {
		w = az
		x = ed
		y = hS
		z = b7
		goto e
	}
	hT = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hT {
		goto aC
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hU
	if hU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aC:
	b8 = Fn3541(m, az, hQ)
	a = m.M
	if b8 == 0 {
		E = az
		F = ed
		goto g
	}
	hV = 0
	ue = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[18])))
	ug = m.Env.PyDict_SetItem(m, uf, hQ, b8)
	a = m.M
	if ug < hV {
		w = az
		x = ed
		y = hV
		z = b8
		goto e
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hW {
		goto aD
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hX
	if hX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aD:
	hY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hY {
		goto aE
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hZ
	if hZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aE:
	h0 = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uh
	ee = 1
	ui = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[55])))
	br = Fn3540(m, ui, b+48, ee)
	a = m.M
	if br == 0 {
		d = b
		e = ee
		f = 19
		goto a
	}
	h1 = 19
	uj = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[54])))
	b9 = Fn3541(m, br, h2)
	a = m.M
	if b9 == 0 {
		E = br
		F = h1
		goto g
	}
	h3 = 0
	uk = m.G1
	ul = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[18])))
	um = m.Env.PyDict_SetItem(m, ul, h2, b9)
	a = m.M
	if um < h3 {
		w = br
		x = h1
		y = h3
		z = b9
		goto e
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < h4 {
		goto aF
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = h5
	if h5 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aF:
	h6 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h6 {
		goto aG
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = h7
	if h7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aG:
	ef = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = un
	uo = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uo
	up = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = up
	uq = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[59])))
	ai = Fn3540(m, uq, b+48, 3)
	a = m.M
	if ai == 0 {
		d = b
		e = ee
		f = 20
		goto a
	}
	eW = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[58])))
	h9 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[57])))
	ca = 20
	ia = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[56])))
	cb = Fn3541(m, ai, ia)
	a = m.M
	if cb == 0 {
		E = ai
		F = ca
		goto g
	}
	ib = 0
	ur = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[18])))
	ut = m.Env.PyDict_SetItem(m, us, ia, cb)
	a = m.M
	if ut < ib {
		w = ai
		x = ca
		y = ib
		z = cb
		goto e
	}
	ic = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ic {
		goto aH
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = id
	if id != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aH:
	cc = Fn3541(m, ai, h9)
	a = m.M
	if cc == 0 {
		E = ai
		F = ca
		goto g
	}
	ie = 0
	uu = m.G1
	uv = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[18])))
	uw = m.Env.PyDict_SetItem(m, uv, h9, cc)
	a = m.M
	if uw < ie {
		w = ai
		x = ca
		y = ie
		z = cc
		goto e
	}
	ig = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ig {
		goto aI
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ih
	if ih != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aI:
	cd = Fn3541(m, ai, h8)
	a = m.M
	if cd == 0 {
		E = ai
		F = ca
		goto g
	}
	ii = 0
	ux = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[18])))
	uz = m.Env.PyDict_SetItem(m, uy, h8, cd)
	a = m.M
	if uz < ii {
		w = ai
		x = ca
		y = ii
		z = cd
		goto e
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ij {
		goto aJ
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ik
	if ik != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aJ:
	il = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < il {
		goto aK
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = im
	if im != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aK:
	ce = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uA
	uB = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uB
	uC = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uC
	uD = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = uD
	uE = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uE
	uF = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[65])))
	O = Fn3540(m, uF, b+48, 5)
	a = m.M
	if O == 0 {
		d = b
		e = ee
		f = 21
		goto a
	}
	cN = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[64])))
	io = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[63])))
	ip = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[62])))
	iq = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[61])))
	aA = 21
	ir = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[60])))
	cf = Fn3541(m, O, ir)
	a = m.M
	if cf == 0 {
		E = O
		F = aA
		goto g
	}
	is = 0
	uG = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[18])))
	uI = m.Env.PyDict_SetItem(m, uH, ir, cf)
	a = m.M
	if uI < is {
		w = O
		x = aA
		y = is
		z = cf
		goto e
	}
	it = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < it {
		goto aL
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = iu
	if iu != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aL:
	cg = Fn3541(m, O, iq)
	a = m.M
	if cg == 0 {
		E = O
		F = aA
		goto g
	}
	iv = 0
	uJ = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[18])))
	uL = m.Env.PyDict_SetItem(m, uK, iq, cg)
	a = m.M
	if uL < iv {
		w = O
		x = aA
		y = iv
		z = cg
		goto e
	}
	iw = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iw {
		goto aM
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ix
	if ix != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aM:
	ch = Fn3541(m, O, ip)
	a = m.M
	if ch == 0 {
		E = O
		F = aA
		goto g
	}
	iy = 0
	uM = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[18])))
	uO = m.Env.PyDict_SetItem(m, uN, ip, ch)
	a = m.M
	if uO < iy {
		w = O
		x = aA
		y = iy
		z = ch
		goto e
	}
	iz = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iz {
		goto aN
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iA
	if iA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aN:
	ci = Fn3541(m, O, io)
	a = m.M
	if ci == 0 {
		E = O
		F = aA
		goto g
	}
	iB = 0
	uP = m.G1
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[18])))
	uR = m.Env.PyDict_SetItem(m, uQ, io, ci)
	a = m.M
	if uR < iB {
		w = O
		x = aA
		y = iB
		z = ci
		goto e
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iC {
		goto aO
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iD
	if iD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aO:
	cj = Fn3541(m, O, in)
	a = m.M
	if cj == 0 {
		E = O
		F = aA
		goto g
	}
	iE = 0
	uS = m.G1
	uT = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[18])))
	uU = m.Env.PyDict_SetItem(m, uT, in, cj)
	a = m.M
	if !(iE <= uU) {
		l = O
		s = aA
		t = 0
		u = cj
		v = iE
		goto c
	}
	iF = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iF {
		goto aP
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iG
	if iG != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aP:
	iH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iH {
		goto aQ
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iI
	if iI != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aQ:
	iJ = m.G1
	uV = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uV
	iK = 1
	uW = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[65])))
	bs = Fn3540(m, uW, b+48, iK)
	a = m.M
	if bs == 0 {
		d = b
		e = iK
		f = 22
		goto a
	}
	iL = 22
	uX = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[66])))
	ck = Fn3541(m, bs, iM)
	a = m.M
	if ck == 0 {
		E = bs
		F = iL
		goto g
	}
	iN = 0
	uY = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[18])))
	u0 = m.Env.PyDict_SetItem(m, uZ, iM, ck)
	a = m.M
	if !(iN <= u0) {
		l = bs
		s = iL
		t = 0
		u = ck
		v = iN
		goto c
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iO {
		goto aR
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iP
	if iP != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aR:
	iQ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iQ {
		goto aS
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = iR
	if iR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aS:
	iS = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u1
	iT = 1
	u2 = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[65])))
	bt = Fn3540(m, u2, b+48, iT)
	a = m.M
	if bt == 0 {
		d = b
		e = iT
		f = 23
		goto a
	}
	iU = 23
	u3 = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[67])))
	cl = Fn3541(m, bt, iV)
	a = m.M
	if cl == 0 {
		E = bt
		F = iU
		goto g
	}
	iW = 0
	u4 = m.G1
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[18])))
	u6 = m.Env.PyDict_SetItem(m, u5, iV, cl)
	a = m.M
	if !(iW <= u6) {
		l = bt
		s = iU
		t = 0
		u = cl
		v = iW
		goto c
	}
	iX = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iX {
		goto aT
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iY
	if iY != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aT:
	iZ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iZ {
		goto aU
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = i0
	if i0 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aU:
	i1 = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u7
	i2 = 1
	u8 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[65])))
	bu = Fn3540(m, u8, b+48, i2)
	a = m.M
	if bu == 0 {
		d = b
		e = i2
		f = 24
		goto a
	}
	i3 = 24
	u9 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[68])))
	cm = Fn3541(m, bu, i4)
	a = m.M
	if cm == 0 {
		E = bu
		F = i3
		goto g
	}
	i5 = 0
	va = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[18])))
	vc = m.Env.PyDict_SetItem(m, vb, i4, cm)
	a = m.M
	if !(i5 <= vc) {
		l = bu
		s = i3
		t = 0
		u = cm
		v = i5
		goto c
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < i6 {
		goto aV
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = i7
	if i7 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aV:
	i8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < i8 {
		goto aW
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = i9
	if i9 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aW:
	ja = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vd
	jb = 1
	ve = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[70])))
	bv = Fn3540(m, ve, b+48, jb)
	a = m.M
	if bv == 0 {
		d = b
		e = jb
		f = 25
		goto a
	}
	jc = 25
	vf = m.G1
	vg = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[69])))
	cn = Fn3541(m, bv, vg)
	a = m.M
	if cn == 0 {
		E = bv
		F = jc
		goto g
	}
	jd = 0
	je = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[18])))
	vi = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[71])))
	vj = m.Env.PyDict_SetItem(m, vh, vi, cn)
	a = m.M
	if !(jd <= vj) {
		l = bv
		s = jc
		t = 0
		u = cn
		v = jd
		goto c
	}
	jf = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jf {
		goto aX
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jg
	if jg != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
aX:
	jh = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jh {
		goto aY
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ji
	if ji != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aY:
	jj = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vk
	jk = 1
	vl = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[73])))
	bw = Fn3540(m, vl, b+48, jk)
	a = m.M
	if bw == 0 {
		d = b
		e = jk
		f = 26
		goto a
	}
	jl = 26
	vm = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[72])))
	co = Fn3541(m, bw, jm)
	a = m.M
	if co == 0 {
		E = bw
		F = jl
		goto g
	}
	jn = 0
	vn = m.G1
	vo = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[18])))
	vp = m.Env.PyDict_SetItem(m, vo, jm, co)
	a = m.M
	if !(jn <= vp) {
		l = bw
		s = jl
		t = 0
		u = co
		v = jn
		goto c
	}
	jo = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jo {
		goto aZ
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jp
	if jp != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aZ:
	jq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < jq {
		goto a0
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = jr
	if jr != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a0:
	js = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vq
	jt = 1
	vr = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[75])))
	bx = Fn3540(m, vr, b+48, jt)
	a = m.M
	if bx == 0 {
		d = b
		e = jt
		f = 29
		goto a
	}
	ju = 29
	vs = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[74])))
	cp = Fn3541(m, bx, jv)
	a = m.M
	if cp == 0 {
		E = bx
		F = ju
		goto g
	}
	jw = 0
	vt = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[18])))
	vv = m.Env.PyDict_SetItem(m, vu, jv, cp)
	a = m.M
	if !(jw <= vv) {
		l = bx
		s = ju
		t = 0
		u = cp
		v = jw
		goto c
	}
	jx = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jx {
		goto a1
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jy
	if jy != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
a1:
	jz = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jz {
		goto a2
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jA
	if jA != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
a2:
	jB = m.G1
	vw = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vw
	jC = 1
	vx = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[77])))
	by = Fn3540(m, vx, b+48, jC)
	a = m.M
	if by == 0 {
		d = b
		e = jC
		f = 30
		goto a
	}
	jD = 30
	vy = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[76])))
	cq = Fn3541(m, by, vz)
	a = m.M
	if cq == 0 {
		E = by
		F = jD
		goto g
	}
	jE = 0
	jF = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[18])))
	vB = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[78])))
	vC = m.Env.PyDict_SetItem(m, vA, vB, cq)
	a = m.M
	if !(jE <= vC) {
		l = by
		s = jD
		t = 0
		u = cq
		v = jE
		goto c
	}
	jG = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jG {
		goto a3
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jH
	if jH != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
a3:
	jI = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jI {
		goto a4
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = jJ
	if jJ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
a4:
	jK = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vD
	jL = 1
	vE = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[77])))
	bz = Fn3540(m, vE, b+48, jL)
	a = m.M
	if bz == 0 {
		d = b
		e = jL
		f = 31
		goto a
	}
	jM = 31
	vF = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[79])))
	cr = Fn3541(m, bz, jN)
	a = m.M
	if cr == 0 {
		E = bz
		F = jM
		goto g
	}
	jO = 0
	vG = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[18])))
	vI = m.Env.PyDict_SetItem(m, vH, jN, cr)
	a = m.M
	if !(jO <= vI) {
		l = bz
		s = jM
		t = 0
		u = cr
		v = jO
		goto c
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jP {
		goto a5
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jQ
	if jQ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
a5:
	jR = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jR {
		goto a6
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = jS
	if jS != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
a6:
	jT = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vJ
	jU = 1
	vK = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[81])))
	bA = Fn3540(m, vK, b+48, jU)
	a = m.M
	if bA == 0 {
		d = b
		e = jU
		f = 32
		goto a
	}
	jV = 32
	vL = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[80])))
	cs = Fn3541(m, bA, jW)
	a = m.M
	if cs == 0 {
		E = bA
		F = jV
		goto g
	}
	jX = 0
	vM = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[18])))
	vO = m.Env.PyDict_SetItem(m, vN, jW, cs)
	a = m.M
	if !(jX <= vO) {
		l = bA
		s = jV
		t = 0
		u = cs
		v = jX
		goto c
	}
	jY = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jY {
		goto a7
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jZ
	if jZ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
a7:
	j0 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < j0 {
		goto a8
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = j1
	if j1 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
a8:
	j2 = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vP
	j3 = 1
	vQ = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[81])))
	bB = Fn3540(m, vQ, b+48, j3)
	a = m.M
	if bB == 0 {
		d = b
		e = j3
		f = 33
		goto a
	}
	j4 = 33
	vR = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[82])))
	ct = Fn3541(m, bB, j5)
	a = m.M
	if ct == 0 {
		E = bB
		F = j4
		goto g
	}
	j6 = 0
	vS = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[18])))
	vU = m.Env.PyDict_SetItem(m, vT, j5, ct)
	a = m.M
	if !(j6 <= vU) {
		l = bB
		s = j4
		t = 0
		u = ct
		v = j6
		goto c
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < j7 {
		goto a9
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = j8
	if j8 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
a9:
	j9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < j9 {
		goto ba
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = ka
	if ka != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ba:
	kb = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vV
	kc = 1
	vW = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[81])))
	bC = Fn3540(m, vW, b+48, kc)
	a = m.M
	if bC == 0 {
		d = b
		e = kc
		f = 34
		goto a
	}
	kd = 34
	vX = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[83])))
	cu = Fn3541(m, bC, ke)
	a = m.M
	if cu == 0 {
		E = bC
		F = kd
		goto g
	}
	kf = 0
	vY = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[18])))
	v0 = m.Env.PyDict_SetItem(m, vZ, ke, cu)
	a = m.M
	if !(kf <= v0) {
		l = bC
		s = kd
		t = 0
		u = cu
		v = kf
		goto c
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kg {
		goto bb
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kh
	if kh != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bb:
	ki = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ki {
		goto bc
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = kj
	if kj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bc:
	kk = m.G1
	v1 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v1
	cv = 1
	v2 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[85])))
	bD = Fn3540(m, v2, b+48, cv)
	a = m.M
	if bD == 0 {
		d = b
		e = cv
		f = 35
		goto a
	}
	kl = 35
	v3 = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[84])))
	cw = Fn3541(m, bD, km)
	a = m.M
	if cw == 0 {
		E = bD
		F = kl
		goto g
	}
	kn = 0
	v4 = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[18])))
	v6 = m.Env.PyDict_SetItem(m, v5, km, cw)
	a = m.M
	if !(kn <= v6) {
		l = bD
		s = kl
		t = 0
		u = cw
		v = kn
		goto c
	}
	ko = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ko {
		goto bd
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = kp
	if kp != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bd:
	kq = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < kq {
		goto be
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = kr
	if kr != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
be:
	v7 = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[82])))
	cx = Fn3542(m, v8)
	a = m.M
	if cx == 0 {
		d = b
		e = cv
		f = 39
		goto a
	}
	ks = 0
	kt = m.G1
	v9 = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[18])))
	wa = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[86])))
	wb = m.Env.PyDict_SetItem(m, v9, wa, cx)
	a = m.M
	if !(ks <= wb) {
		S = cx
		T = 39
		U = ks
		goto i
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ku {
		goto bf
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = kv
	if kv != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bf:
	wc = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[82])))
	cy = Fn3542(m, wd)
	a = m.M
	if cy == 0 {
		d = b
		e = cv
		f = 40
		goto a
	}
	kw = 0
	kx = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[18])))
	wf = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[87])))
	wg = m.Env.PyDict_SetItem(m, we, wf, cy)
	a = m.M
	if !(kw <= wg) {
		S = cy
		T = 40
		U = kw
		goto i
	}
	ky = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ky {
		goto bg
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kz
	if kz != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bg:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		d = b
		e = cv
		f = 43
		goto a
	}
	kA = 0
	cO = 43
	kB = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[88])))
	wi = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[89])))
	wj = m.Env.PyDict_SetItem(m, aa, wh, wi)
	a = m.M
	if wj < kA {
		S = aa
		T = cO
		U = kA
		goto i
	}
	kC = 0
	kD = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[90])))
	wl = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[91])))
	wm = m.Env.PyDict_SetItem(m, aa, wk, wl)
	a = m.M
	if wm < kC {
		S = aa
		T = cO
		U = kC
		goto i
	}
	kE = 0
	kF = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[92])))
	wo = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[91])))
	wp = m.Env.PyDict_SetItem(m, aa, wn, wo)
	a = m.M
	if wp < kE {
		S = aa
		T = cO
		U = kE
		goto i
	}
	eX = 0
	kG = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[93])))
	wr = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[89])))
	ws = m.Env.PyDict_SetItem(m, aa, wq, wr)
	a = m.M
	if ws < eX {
		S = aa
		T = cO
		U = eX
		goto i
	}
	cP = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[94])))
	wu = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[95])))
	wv = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[18])))
	ww = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[96])))
	aJ = Fn3543(m, cP+752928, wt, wu, wv, ww)
	a = m.M
	if aJ == 0 {
		S = aa
		T = cO
		U = eX
		goto i
	}
	wx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	wy = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(aJ)+64)) = eY
	kH = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < kH {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = kH + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = aa
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cQ {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cQ + 1
	if cQ == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cQ
	if cQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
A:
	eZ = 0
	kI = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[18])))
	wA = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[94])))
	wB = m.Env.PyDict_SetItem(m, wz, wA, aJ)
	a = m.M
	if !(eZ <= wB) {
		B = 43
		C = aJ
		D = eZ
		goto f
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kJ {
		goto bh
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kK
	if kK != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bh:
	wC = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[78])))
	cz = Fn3542(m, wD)
	a = m.M
	if cz == 0 {
		d = b
		e = cv
		f = 57
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cz
	V = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if V == 0 {
		B = 57
		C = cz
		D = eZ
		goto f
	}
	kL = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < kL {
		goto bi
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kM
	if kM != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bi:
	kN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kN {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = kN + 1
cX:
	eg = 57
	Q = Fn3544(m, V)
	a = m.M
	if Q == 0 {
		kO = 0
		l = V
		s = eg
		t = kO
		u = V
		v = kO
		goto c
	}
	kP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kP {
		goto bj
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kQ
	if kQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bj:
	ab = Fn3545(m, Q)
	a = m.M
	if ab == 0 {
		kR = 0
		l = V
		s = eg
		t = kR
		u = kR
		v = Q
		goto c
	}
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[76])))
	wE = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[95])))
	W = Fn3546(m, ab, Q, kT, kT, wE)
	a = m.M
	if W == 0 {
		l = V
		s = eg
		t = 0
		u = ab
		v = Q
		goto c
	}
	if Q == V {
		goto cY
	}
	wF = m.G1
	wG = m.Env.PyDict_SetItemString(m, W, wF+88144, V)
	a = m.M
	if wG < 0 {
		l = V
		s = eg
		t = W
		u = ab
		v = Q
		goto c
	}
cY:
	kU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kU {
		goto bk
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kV
	if kV != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bk:
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		n = 60
		o = W
		p = ab
		q = Q
		r = 0
		goto d
	}
	e0 = 60
	kW = m.G1
	wH = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[98])))
	wI = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[80])))
	wJ = m.Env.PyDict_SetItem(m, ap, wH, wI)
	a = m.M
	if wJ < 0 {
		l = ap
		s = e0
		t = W
		u = ab
		v = Q
		goto c
	}
	kX = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[93])))
	wL = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[79])))
	wM = m.Env.PyDict_SetItem(m, ap, wK, wL)
	a = m.M
	if wM < 0 {
		l = ap
		s = e0
		t = W
		u = ab
		v = Q
		goto c
	}
	cR = m.G1
	wN = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[99])))
	wO = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[95])))
	wP = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[18])))
	wQ = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[100])))
	aK = Fn3543(m, cR+752944, wN, wO, wP, wQ)
	a = m.M
	if aK == 0 {
		l = ap
		s = e0
		t = W
		u = ab
		v = Q
		goto c
	}
	wR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+76)) = ap
	cS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cS {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cS + 1
	if cS == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cS
	if cS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
B:
	wS = *(*int32)(unsafe.Add(a, uint32(W)+4))
	wT = m.G9
	wU = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[101])))
	if wS != wT {
		goto cZ
	}
	wV = m.Env.PyDict_SetItem(m, W, kY, aK)
	a = m.M
	kZ = wV
c0:
	if 0 <= kZ {
		goto c1
	}
	n = 60
	o = W
	p = ab
	q = Q
	r = aK
	goto d
cZ:
	wW = m.Env.PyObject_SetItem(m, W, kY, aK)
	a = m.M
	kZ = wW
	goto c0
c1:
	k0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < k0 {
		goto bl
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = k1
	if k1 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bl:
	k2 = 57
	wX = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(wX)+uint32(_consts[76])))
	bE = Fn3547(m, ab, wY, Q, W)
	a = m.M
	if bE == 0 {
		n = k2
		o = W
		p = ab
		q = Q
		r = 0
		goto d
	}
	wZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	k3 = m.G1
	w0 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[18])))
	w1 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[76])))
	w2 = m.Env.PyDict_SetItem(m, w0, w1, bE)
	a = m.M
	if w2 < 0 {
		n = k2
		o = W
		p = ab
		q = Q
		r = bE
		goto d
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < k4 {
		goto bm
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = k5
	if k5 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bm:
	k6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < k6 {
		goto bn
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = k7
	if k7 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bn:
	k8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < k8 {
		goto bo
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = k9
	if k9 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bo:
	la = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < la {
		goto bp
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = lb
	if lb != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bp:
	H = 1
	k = m.Env.X_PyDict_NewPresized(m, int32(21))
	a = m.M
	if k == 0 {
		d = b
		e = H
		f = 75
		goto a
	}
	lc = 0
	N = 75
	w3 = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[102])))
	w5 = m.G62
	w6 = m.Env.PyDict_SetItem(m, k, w4, w5)
	a = m.M
	if !(lc <= w6) {
		g = N
		h = 0
		i = k
		j = lc
		goto b
	}
	ld = 0
	w7 = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[103])))
	w9 = m.G5
	xa = m.Env.PyDict_SetItem(m, k, w8, w9)
	a = m.M
	if !(ld <= xa) {
		g = N
		h = 0
		i = k
		j = ld
		goto b
	}
	le = 0
	xb = m.G1
	xc = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[104])))
	xd = m.G5
	xe = m.Env.PyDict_SetItem(m, k, xc, xd)
	a = m.M
	if !(le <= xe) {
		g = N
		h = 0
		i = k
		j = le
		goto b
	}
	lf = 0
	xf = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[105])))
	xh = m.G5
	xi = m.Env.PyDict_SetItem(m, k, xg, xh)
	a = m.M
	if !(lf <= xi) {
		g = N
		h = 0
		i = k
		j = lf
		goto b
	}
	lg = 0
	xj = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[106])))
	xl = m.G5
	xm = m.Env.PyDict_SetItem(m, k, xk, xl)
	a = m.M
	if !(lg <= xm) {
		g = N
		h = 0
		i = k
		j = lg
		goto b
	}
	lh = 0
	xn = m.G1
	xo = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[107])))
	xp = m.G5
	xq = m.Env.PyDict_SetItem(m, k, xo, xp)
	a = m.M
	if !(lh <= xq) {
		g = N
		h = 0
		i = k
		j = lh
		goto b
	}
	li = 0
	xr = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[108])))
	xt = m.G5
	xu = m.Env.PyDict_SetItem(m, k, xs, xt)
	a = m.M
	if !(li <= xu) {
		g = N
		h = 0
		i = k
		j = li
		goto b
	}
	lj = 0
	xv = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[109])))
	xx = m.G5
	xy = m.Env.PyDict_SetItem(m, k, xw, xx)
	a = m.M
	if !(lj <= xy) {
		g = N
		h = 0
		i = k
		j = lj
		goto b
	}
	lk = 0
	xz = m.G1
	xA = *(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[110])))
	xB = m.G5
	xC = m.Env.PyDict_SetItem(m, k, xA, xB)
	a = m.M
	if !(lk <= xC) {
		g = N
		h = 0
		i = k
		j = lk
		goto b
	}
	ll = 0
	xD = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[111])))
	xF = m.G5
	xG = m.Env.PyDict_SetItem(m, k, xE, xF)
	a = m.M
	if !(ll <= xG) {
		g = N
		h = 0
		i = k
		j = ll
		goto b
	}
	lm = 0
	xH = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[112])))
	xJ = m.G5
	xK = m.Env.PyDict_SetItem(m, k, xI, xJ)
	a = m.M
	if !(lm <= xK) {
		g = N
		h = 0
		i = k
		j = lm
		goto b
	}
	ln = 0
	xL = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[113])))
	xN = m.G5
	xO = m.Env.PyDict_SetItem(m, k, xM, xN)
	a = m.M
	if !(ln <= xO) {
		g = N
		h = 0
		i = k
		j = ln
		goto b
	}
	lo = 0
	xP = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[114])))
	xR = m.G5
	xS = m.Env.PyDict_SetItem(m, k, xQ, xR)
	a = m.M
	if !(lo <= xS) {
		g = N
		h = 0
		i = k
		j = lo
		goto b
	}
	lp = 0
	xT = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[115])))
	xV = m.G5
	xW = m.Env.PyDict_SetItem(m, k, xU, xV)
	a = m.M
	if !(lp <= xW) {
		g = N
		h = 0
		i = k
		j = lp
		goto b
	}
	lq = 0
	xX = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[116])))
	xZ = m.G5
	x0 = m.Env.PyDict_SetItem(m, k, xY, xZ)
	a = m.M
	if !(lq <= x0) {
		g = N
		h = 0
		i = k
		j = lq
		goto b
	}
	lr = 0
	x1 = m.G1
	x2 = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[117])))
	x3 = m.G5
	x4 = m.Env.PyDict_SetItem(m, k, x2, x3)
	a = m.M
	if !(lr <= x4) {
		g = N
		h = 0
		i = k
		j = lr
		goto b
	}
	ls = 0
	x5 = m.G1
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[118])))
	x7 = m.G5
	x8 = m.Env.PyDict_SetItem(m, k, x6, x7)
	a = m.M
	if !(ls <= x8) {
		g = N
		h = 0
		i = k
		j = ls
		goto b
	}
	lt = 0
	x9 = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[119])))
	yb = m.G26
	yc = m.Env.PyDict_SetItem(m, k, ya, yb)
	a = m.M
	if !(lt <= yc) {
		g = N
		h = 0
		i = k
		j = lt
		goto b
	}
	lu = 0
	yd = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[120])))
	yf = m.G5
	yg = m.Env.PyDict_SetItem(m, k, ye, yf)
	a = m.M
	if !(lu <= yg) {
		g = N
		h = 0
		i = k
		j = lu
		goto b
	}
	lv = 0
	yh = m.G1
	yi = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[121])))
	yj = m.G5
	yk = m.Env.PyDict_SetItem(m, k, yi, yj)
	a = m.M
	if !(lv <= yk) {
		g = N
		h = 0
		i = k
		j = lv
		goto b
	}
	lw = 0
	yl = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[122])))
	yn = m.G5
	yo = m.Env.PyDict_SetItem(m, k, ym, yn)
	a = m.M
	if !(lw <= yo) {
		g = N
		h = 0
		i = k
		j = lw
		goto b
	}
	lx = 0
	ly = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[18])))
	yq = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[123])))
	yr = m.Env.PyDict_SetItem(m, yp, yq, k)
	a = m.M
	if !(lx <= yr) {
		g = 74
		h = 0
		i = k
		j = lx
		goto b
	}
	lz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lz {
		goto bq
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = lA
	if lA != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bq:
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq == 0 {
		d = b
		e = H
		f = 100
		goto a
	}
	lB = 0
	e1 = 100
	lC = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[124])))
	yt = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[74])))
	yu = m.Env.PyDict_SetItem(m, aq, ys, yt)
	a = m.M
	if !(lB <= yu) {
		g = e1
		h = 0
		i = aq
		j = lB
		goto b
	}
	e2 = 0
	lD = m.G1
	yv = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[93])))
	yw = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[125])))
	yx = m.Env.PyDict_SetItem(m, aq, yv, yw)
	a = m.M
	if !(e2 <= yx) {
		g = e1
		h = 0
		i = aq
		j = e2
		goto b
	}
	cT = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[126])))
	yz = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[95])))
	yA = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[18])))
	yB = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[127])))
	a4 = Fn3543(m, cT+752960, yy, yz, yA, yB)
	a = m.M
	if a4 == 0 {
		g = e1
		h = 0
		i = aq
		j = e2
		goto b
	}
	yC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+76)) = aq
	cU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cU {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cU + 1
	if cU == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cU
	if cU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
C:
	lE = 0
	lF = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[18])))
	yE = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[126])))
	yF = m.Env.PyDict_SetItem(m, yD, yE, a4)
	a = m.M
	if !(lE <= yF) {
		B = 100
		C = a4
		D = lE
		goto f
	}
	lG = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lG {
		goto br
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = lH
	if lH != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
br:
	lI = 0
	e3 = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[21])))
	lJ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[128])))
	yH = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[95])))
	c = Fn3546(m, lI, yG, lJ, lJ, yH)
	a = m.M
	if c == 0 {
		d = b
		e = H
		f = 114
		goto a
	}
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		lK = 0
		n = 114
		o = lK
		p = c
		q = lI
		r = lK
		goto d
	}
	lL = 0
	lM = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[124])))
	yJ = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[74])))
	yK = m.Env.PyDict_SetItem(m, ar, yI, yJ)
	a = m.M
	if yK < lL {
		dS = lL
		goto p
	}
	lN = 0
	lO = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[129])))
	yM = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[130])))
	yN = m.Env.PyDict_SetItem(m, ar, yL, yM)
	a = m.M
	if yN < lN {
		dS = lN
		goto p
	}
	lP = 0
	lQ = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[131])))
	yP = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[132])))
	yQ = m.Env.PyDict_SetItem(m, ar, yO, yP)
	a = m.M
	if yQ < lP {
		dS = lP
		goto p
	}
	lR = 0
	lS = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[133])))
	yS = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[134])))
	yT = m.Env.PyDict_SetItem(m, ar, yR, yS)
	a = m.M
	if yT < lR {
		dS = lR
		goto p
	}
	yU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yV = m.G9
	yW = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[135])))
	if yU != yV {
		goto c2
	}
	yX = m.Env.PyDict_SetItem(m, c, lT, ar)
	a = m.M
	lU = yX
c3:
	lV = 0
	if lU < lV {
		dS = lV
		goto p
	}
	lW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < lW {
		goto bs
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = lX
	if lX != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bs:
	yZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y0 = m.G9
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[136])))
	l1 = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[131])))
	if yZ != y0 {
		goto c4
	}
	y1 = m.Env.PyDict_SetItem(m, c, l1, lZ)
	a = m.M
	l2 = y1
c5:
	l3 = 0
	if l3 <= l2 {
		goto c6
	}
	B = 117
	C = c
	D = l3
	goto f
c2:
	yY = m.Env.PyObject_SetItem(m, c, lT, ar)
	a = m.M
	lU = yY
	goto c3
c4:
	y2 = m.Env.PyObject_SetItem(m, c, l1, lZ)
	a = m.M
	l2 = y2
	goto c5
c6:
	y3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y4 = m.G9
	y5 = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[133])))
	if y3 != y4 {
		goto c7
	}
	y6 = m.G5
	y7 = m.Env.PyDict_SetItem(m, c, l4, y6)
	a = m.M
	l5 = y7
c8:
	e4 = 0
	if e4 <= l5 {
		goto c9
	}
	B = 118
	C = c
	D = e4
	goto f
c7:
	y8 = m.G5
	y9 = m.Env.PyObject_SetItem(m, c, l4, y8)
	a = m.M
	l5 = y9
	goto c8
c9:
	cV = 120
	aL = m.Env.PyDict_New(m)
	a = m.M
	if aL == 0 {
		B = cV
		C = c
		D = e4
		goto f
	}
	e5 = 0
	l6 = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[93])))
	zb = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[130])))
	zc = m.Env.PyDict_SetItem(m, aL, za, zb)
	a = m.M
	if !(e5 <= zc) {
		n = cV
		o = 0
		p = c
		q = e5
		r = aL
		goto d
	}
	cW = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[137])))
	ze = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[95])))
	zf = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[18])))
	zg = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[138])))
	bF = Fn3543(m, cW+752976, zd, ze, zf, zg)
	a = m.M
	if bF == 0 {
		n = cV
		o = 0
		p = c
		q = e5
		r = aL
		goto d
	}
	zh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+76)) = aL
	cX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cX {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cX + 1
	if cX == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = cX
	if cX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
D:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e6
	zi = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bF
	bG = Fn3548(m, zj, b+52, -2147483647, e6)
	a = m.M
	l7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < l7 {
		goto bt
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = l8
	if l8 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bt:
	if bG == 0 {
		B = cV
		C = c
		D = e6
		goto f
	}
	zk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zl = m.G9
	zm = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[104])))
	if zk != zl {
		goto da
	}
	zn = m.Env.PyDict_SetItem(m, c, l9, bG)
	a = m.M
	ma = zn
db:
	mb = 0
	if mb <= ma {
		goto dc
	}
	n = cV
	o = 0
	p = c
	q = bG
	r = mb
	goto d
da:
	zo = m.Env.PyObject_SetItem(m, c, l9, bG)
	a = m.M
	ma = zo
	goto db
dc:
	mc = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < mc {
		goto bu
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = md
	if md != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bu:
	eh = 125
	a5 = m.Env.PyDict_New(m)
	a = m.M
	if a5 == 0 {
		dR = eh
		goto q
	}
	me = 0
	mf = m.G1
	zp = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[93])))
	zq = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[140])))
	zr = m.Env.PyDict_SetItem(m, a5, zp, zq)
	a = m.M
	if zr < me {
		goto ap
	}
	cY = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[141])))
	zt = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[95])))
	zu = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[18])))
	zv = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[142])))
	bH = Fn3543(m, cY+752992, zs, zt, zu, zv)
	a = m.M
	if bH == 0 {
		goto ap
	}
	zw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+76)) = a5
	cZ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cZ {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cZ + 1
	if cZ == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cZ
	if cZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
E:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e7
	zx = m.G1
	zy = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bH
	bI = Fn3548(m, zy, b+52, -2147483647, e7)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < mg {
		goto bv
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = mh
	if mh != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bv:
	if bI == 0 {
		B = eh
		C = c
		D = e7
		goto f
	}
	zz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zA = m.G9
	zB = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[106])))
	if zz != zA {
		goto dd
	}
	zC = m.Env.PyDict_SetItem(m, c, mi, bI)
	a = m.M
	mj = zC
de:
	mk = 0
	if mk <= mj {
		goto df
	}
	n = eh
	o = 0
	p = c
	q = bI
	r = mk
	goto d
dd:
	zD = m.Env.PyObject_SetItem(m, c, mi, bI)
	a = m.M
	mj = zD
	goto de
df:
	ml = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ml {
		goto bw
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = mm
	if mm != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bw:
	aM = m.Env.PyDict_New(m)
	a = m.M
	if aM == 0 {
		B = 132
		C = c
		D = 0
		goto f
	}
	e8 = 0
	mn = 132
	mo = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[93])))
	zF = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[140])))
	zG = m.Env.PyDict_SetItem(m, aM, zE, zF)
	a = m.M
	if zG < e8 {
		w = aM
		x = mn
		y = e8
		z = c
		goto e
	}
	c0 = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[143])))
	zI = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[95])))
	zJ = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[18])))
	zK = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[144])))
	bJ = Fn3543(m, c0+753008, zH, zI, zJ, zK)
	a = m.M
	if bJ == 0 {
		w = aM
		x = mn
		y = e8
		z = c
		goto e
	}
	zL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+76)) = aM
	c1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < c1 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = c1 + 1
	if c1 == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = c1
	if c1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
F:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e9
	zM = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bJ
	bK = Fn3548(m, zN, b+52, -2147483647, e9)
	a = m.M
	mp = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < mp {
		goto bx
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = mq
	if mq != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bx:
	mr = 132
	if bK == 0 {
		B = mr
		C = c
		D = e9
		goto f
	}
	zO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zP = m.G9
	zQ = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[107])))
	if zO != zP {
		goto dg
	}
	zR = m.Env.PyDict_SetItem(m, c, ms, bK)
	a = m.M
	mt = zR
dh:
	mu = 0
	if mu <= mt {
		goto di
	}
	n = mr
	o = 0
	p = c
	q = bK
	r = mu
	goto d
dg:
	zS = m.Env.PyObject_SetItem(m, c, ms, bK)
	a = m.M
	mt = zS
	goto dh
di:
	mv = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < mv {
		goto by
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = mw
	if mw != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
by:
	c2 = 137
	aN = m.Env.PyDict_New(m)
	a = m.M
	if aN == 0 {
		dR = c2
		goto q
	}
	fa = 0
	mx = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[93])))
	zU = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[89])))
	zV = m.Env.PyDict_SetItem(m, aN, zT, zU)
	a = m.M
	if !(fa <= zV) {
		n = c2
		o = 0
		p = c
		q = fa
		r = aN
		goto d
	}
	c3 = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[145])))
	zX = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[95])))
	zY = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[18])))
	zZ = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[146])))
	bL = Fn3543(m, c3+753024, zW, zX, zY, zZ)
	a = m.M
	if bL == 0 {
		n = c2
		o = 0
		p = c
		q = fa
		r = aN
		goto d
	}
	z0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+76)) = aN
	c4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < c4 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = c4 + 1
	if c4 == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = c4
	if c4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
G:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fb
	z1 = m.G1
	z2 = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bL
	bM = Fn3548(m, z2, b+52, -2147483647, fb)
	a = m.M
	my = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < my {
		goto bz
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = mz
	if mz != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bz:
	if bM == 0 {
		B = c2
		C = c
		D = fb
		goto f
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z4 = m.G9
	z5 = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(z5)+uint32(_consts[102])))
	if z3 != z4 {
		goto dj
	}
	z6 = m.Env.PyDict_SetItem(m, c, mA, bM)
	a = m.M
	mB = z6
dk:
	mC = 0
	if mC <= mB {
		goto dl
	}
	n = c2
	o = 0
	p = c
	q = bM
	r = mC
	goto d
dj:
	z7 = m.Env.PyObject_SetItem(m, c, mA, bM)
	a = m.M
	mB = z7
	goto dk
dl:
	mD = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < mD {
		goto bA
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = mE
	if mE != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bA:
	fc = 141
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO == 0 {
		dR = fc
		goto q
	}
	fd = 0
	mF = m.G1
	z8 = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[93])))
	z9 = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[147])))
	Aa = m.Env.PyDict_SetItem(m, aO, z8, z9)
	a = m.M
	if !(fd <= Aa) {
		n = fc
		o = 0
		p = c
		q = aO
		r = fd
		goto d
	}
	c5 = m.G1
	Ab = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[148])))
	Ac = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[95])))
	Ad = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[18])))
	Ae = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[149])))
	aP = Fn3543(m, c5+753040, Ab, Ac, Ad, Ae)
	a = m.M
	if aP == 0 {
		n = fc
		o = 0
		p = c
		q = aO
		r = fd
		goto d
	}
	Af = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+76)) = aO
	c6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c6 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = c6 + 1
	if c6 == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = c6
	if c6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
H:
	Ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ah = m.G9
	Ai = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[150])))
	if Ag != Ah {
		goto dm
	}
	Aj = m.Env.PyDict_SetItem(m, c, mG, aP)
	a = m.M
	mH = Aj
dn:
	mI = 0
	if mI <= mH {
		goto do
	}
	w = aP
	x = 141
	y = mI
	z = c
	goto e
dm:
	Ak = m.Env.PyObject_SetItem(m, c, mG, aP)
	a = m.M
	mH = Ak
	goto dn
do:
	mJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < mJ {
		goto bB
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = mK
	if mK != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bB:
	aQ = m.Env.PyDict_New(m)
	a = m.M
	if aQ == 0 {
		B = 168
		C = c
		D = 0
		goto f
	}
	fe = 0
	mL = 168
	mM = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[93])))
	Am = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[89])))
	An = m.Env.PyDict_SetItem(m, aQ, Al, Am)
	a = m.M
	if An < fe {
		w = aQ
		x = mL
		y = fe
		z = c
		goto e
	}
	c7 = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[151])))
	Ap = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[95])))
	Aq = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[18])))
	Ar = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[152])))
	aR = Fn3543(m, c7+753056, Ao, Ap, Aq, Ar)
	a = m.M
	if aR == 0 {
		w = aQ
		x = mL
		y = fe
		z = c
		goto e
	}
	As = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+76)) = aQ
	c8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < c8 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c8 + 1
	if c8 == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = c8
	if c8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
I:
	At = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Au = m.G9
	Av = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[153])))
	if At != Au {
		goto dp
	}
	Aw = m.Env.PyDict_SetItem(m, c, mN, aR)
	a = m.M
	mO = Aw
dq:
	mP = 0
	if mP <= mO {
		goto dr
	}
	n = 168
	o = mP
	p = c
	q = aR
	r = 0
	goto d
dp:
	Ax = m.Env.PyObject_SetItem(m, c, mN, aR)
	a = m.M
	mO = Ax
	goto dq
dr:
	mQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mQ {
		goto bC
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = mR
	if mR != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bC:
	bN = 173
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		dR = bN
		goto q
	}
	mS = 0
	mT = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[88])))
	Az = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[89])))
	AA = m.Env.PyDict_SetItem(m, P, Ay, Az)
	a = m.M
	if !(mS <= AA) {
		n = bN
		o = 0
		p = c
		q = P
		r = mS
		goto d
	}
	mU = 0
	mV = m.G1
	AB = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[154])))
	AC = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[125])))
	AD = m.Env.PyDict_SetItem(m, P, AB, AC)
	a = m.M
	if !(mU <= AD) {
		n = bN
		o = 0
		p = c
		q = P
		r = mU
		goto d
	}
	mW = 0
	mX = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[155])))
	AF = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[156])))
	AG = m.Env.PyDict_SetItem(m, P, AE, AF)
	a = m.M
	if !(mW <= AG) {
		n = bN
		o = 0
		p = c
		q = P
		r = mW
		goto d
	}
	mY = 0
	mZ = m.G1
	AH = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[157])))
	AI = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[158])))
	AJ = m.Env.PyDict_SetItem(m, P, AH, AI)
	a = m.M
	if !(mY <= AJ) {
		n = bN
		o = 0
		p = c
		q = P
		r = mY
		goto d
	}
	ff = 0
	m0 = m.G1
	AK = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[93])))
	AL = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[159])))
	AM = m.Env.PyDict_SetItem(m, P, AK, AL)
	a = m.M
	if !(ff <= AM) {
		n = bN
		o = 0
		p = c
		q = P
		r = ff
		goto d
	}
	c9 = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[160])))
	AO = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[95])))
	AP = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[18])))
	AQ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[161])))
	ag = Fn3543(m, c9+753072, AN, AO, AP, AQ)
	a = m.M
	if ag == 0 {
		n = bN
		o = 0
		p = c
		q = P
		r = ff
		goto d
	}
	AR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	ei = 0
	AS = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[162])))
	m1 = m.Env.PyObject_CallObject(m, AT, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+56)) = m1
	m2 = 173
	if m1 == ei {
		l = ag
		s = m2
		t = ei
		u = c
		v = P
		goto c
	}
	m3 = m.Env.PyDict_New(m)
	a = m.M
	if m3 == 0 {
		l = ag
		s = 176
		t = ei
		u = c
		v = P
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = P
	AU = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(AU)+8)) = m3
	AV = m.G2
	*(*int32)(unsafe.Add(a, uint32(ag)+72)) = AV + 1832
	da = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < da {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = da + 1
	if da == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = da
	if da != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
J:
	AW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AX = m.G9
	AY = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[163])))
	if AW != AX {
		goto ds
	}
	AZ = m.Env.PyDict_SetItem(m, c, m4, ag)
	a = m.M
	m5 = AZ
dt:
	m6 = 0
	if m6 <= m5 {
		goto du
	}
	l = ag
	s = m2
	t = 0
	u = c
	v = m6
	goto c
ds:
	A0 = m.Env.PyObject_SetItem(m, c, m4, ag)
	a = m.M
	m5 = A0
	goto dt
du:
	m7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < m7 {
		goto bD
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = m8
	if m8 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bD:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		B = 193
		C = c
		D = 0
		goto f
	}
	m9 = 0
	R = 193
	na = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[131])))
	A2 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[164])))
	A3 = m.Env.PyDict_SetItem(m, A, A1, A2)
	a = m.M
	if A3 < m9 {
		w = A
		x = R
		y = m9
		z = c
		goto e
	}
	nb = 0
	A4 = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[165])))
	A6 = m.G5
	A7 = m.Env.PyDict_SetItem(m, A, A5, A6)
	a = m.M
	if A7 < nb {
		w = A
		x = R
		y = nb
		z = c
		goto e
	}
	nc = 0
	A8 = m.G1
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[112])))
	Ba = m.G5
	Bb = m.Env.PyDict_SetItem(m, A, A9, Ba)
	a = m.M
	if Bb < nc {
		w = A
		x = R
		y = nc
		z = c
		goto e
	}
	nd = 0
	Bc = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[166])))
	Be = m.G26
	Bf = m.Env.PyDict_SetItem(m, A, Bd, Be)
	a = m.M
	if Bf < nd {
		w = A
		x = R
		y = nd
		z = c
		goto e
	}
	ne = 0
	Bg = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[167])))
	Bi = m.G14
	Bj = m.Env.PyDict_SetItem(m, A, Bh, Bi)
	a = m.M
	if Bj < ne {
		w = A
		x = R
		y = ne
		z = c
		goto e
	}
	nf = 0
	Bk = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[168])))
	Bm = m.G14
	Bn = m.Env.PyDict_SetItem(m, A, Bl, Bm)
	a = m.M
	if Bn < nf {
		w = A
		x = R
		y = nf
		z = c
		goto e
	}
	fg = 0
	Bo = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[169])))
	Bq = m.G14
	Br = m.Env.PyDict_SetItem(m, A, Bp, Bq)
	a = m.M
	if Br < fg {
		w = A
		x = R
		y = fg
		z = c
		goto e
	}
	G = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if G == 0 {
		w = A
		x = R
		y = fg
		z = c
		goto e
	}
	ng = 0
	nh = m.G1
	Bs = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[88])))
	Bt = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[89])))
	Bu = m.Env.PyDict_SetItem(m, G, Bs, Bt)
	a = m.M
	if Bu < ng {
		l = A
		s = R
		t = ng
		u = c
		v = G
		goto c
	}
	ni = 0
	nj = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[131])))
	Bw = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[170])))
	Bx = m.Env.PyDict_SetItem(m, G, Bv, Bw)
	a = m.M
	if Bx < ni {
		l = A
		s = R
		t = ni
		u = c
		v = G
		goto c
	}
	nk = 0
	nl = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[165])))
	Bz = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[171])))
	BA = m.Env.PyDict_SetItem(m, G, By, Bz)
	a = m.M
	if BA < nk {
		l = A
		s = R
		t = nk
		u = c
		v = G
		goto c
	}
	nm = 0
	nn = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[112])))
	BC = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[171])))
	BD = m.Env.PyDict_SetItem(m, G, BB, BC)
	a = m.M
	if BD < nm {
		l = A
		s = R
		t = nm
		u = c
		v = G
		goto c
	}
	no = 0
	np = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[166])))
	BF = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[158])))
	BG = m.Env.PyDict_SetItem(m, G, BE, BF)
	a = m.M
	if BG < no {
		l = A
		s = R
		t = no
		u = c
		v = G
		goto c
	}
	nq = 0
	nr = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[167])))
	BI = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[158])))
	BJ = m.Env.PyDict_SetItem(m, G, BH, BI)
	a = m.M
	if BJ < nq {
		l = A
		s = R
		t = nq
		u = c
		v = G
		goto c
	}
	ns = 0
	nt = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[168])))
	BL = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[158])))
	BM = m.Env.PyDict_SetItem(m, G, BK, BL)
	a = m.M
	if BM < ns {
		l = A
		s = R
		t = ns
		u = c
		v = G
		goto c
	}
	nu = 0
	nv = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[169])))
	BO = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[158])))
	BP = m.Env.PyDict_SetItem(m, G, BN, BO)
	a = m.M
	if BP < nu {
		l = A
		s = R
		t = nu
		u = c
		v = G
		goto c
	}
	nw = m.G1
	BQ = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[93])))
	BR = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[89])))
	BS = m.Env.PyDict_SetItem(m, G, BQ, BR)
	a = m.M
	if !(0 <= BS) {
		l = A
		s = R
		t = 0
		u = c
		v = G
		goto c
	}
	db = m.G1
	BT = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[172])))
	BU = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[95])))
	BV = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[18])))
	BW = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[173])))
	aB = Fn3543(m, db+753088, BT, BU, BV, BW)
	a = m.M
	if aB == 0 {
		l = A
		s = R
		t = 0
		u = c
		v = G
		goto c
	}
	BX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+68)) = A
	nx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nx {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = nx + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = G
	ny = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ny {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ny + 1
dw:
	nz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nz {
		goto bE
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = nA
	if nA != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bE:
	nB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < nB {
		goto bF
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = nC
	if nC != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bF:
	BY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BZ = m.G9
	B0 = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(B0)+uint32(_consts[174])))
	if BY != BZ {
		goto dx
	}
	B1 = m.Env.PyDict_SetItem(m, c, nD, aB)
	a = m.M
	nE = B1
dy:
	nF = 0
	if nF <= nE {
		goto dz
	}
	n = 193
	o = aB
	p = c
	q = nF
	r = 0
	goto d
dx:
	B2 = m.Env.PyObject_SetItem(m, c, nD, aB)
	a = m.M
	nE = B2
	goto dy
dz:
	nG = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < nG {
		goto bG
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = nH
	if nH != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bG:
	fh = 218
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		dR = fh
		goto q
	}
	nI = 0
	B3 = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(B3)+uint32(_consts[165])))
	B5 = m.G5
	B6 = m.Env.PyDict_SetItem(m, ac, B4, B5)
	a = m.M
	if B6 < nI {
		bR = nI
		goto n
	}
	nJ = 0
	B7 = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[112])))
	B9 = m.G5
	Ca = m.Env.PyDict_SetItem(m, ac, B8, B9)
	a = m.M
	if Ca < nJ {
		bR = nJ
		goto n
	}
	nK = 0
	Cb = m.G1
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[166])))
	Cd = m.G26
	Ce = m.Env.PyDict_SetItem(m, ac, Cc, Cd)
	a = m.M
	if Ce < nK {
		bR = nK
		goto n
	}
	nL = 0
	Cf = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[167])))
	Ch = m.G14
	Ci = m.Env.PyDict_SetItem(m, ac, Cg, Ch)
	a = m.M
	if Ci < nL {
		bR = nL
		goto n
	}
	nM = 0
	Cj = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[168])))
	Cl = m.G14
	Cm = m.Env.PyDict_SetItem(m, ac, Ck, Cl)
	a = m.M
	if Cm < nM {
		bR = nM
		goto n
	}
	fi = 0
	Cn = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[169])))
	Cp = m.G14
	Cq = m.Env.PyDict_SetItem(m, ac, Co, Cp)
	a = m.M
	if Cq < fi {
		bR = fi
		goto n
	}
	X = m.Env.PyDict_New(m)
	a = m.M
	if X == 0 {
		bR = fi
		goto n
	}
	nN = 0
	nO = m.G1
	Cr = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[88])))
	Cs = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[89])))
	Ct = m.Env.PyDict_SetItem(m, X, Cr, Cs)
	a = m.M
	if Ct < nN {
		a2 = nN
		goto l
	}
	nP = 0
	nQ = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[165])))
	Cv = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[171])))
	Cw = m.Env.PyDict_SetItem(m, X, Cu, Cv)
	a = m.M
	if Cw < nP {
		a2 = nP
		goto l
	}
	nR = 0
	nS = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[112])))
	Cy = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[171])))
	Cz = m.Env.PyDict_SetItem(m, X, Cx, Cy)
	a = m.M
	if Cz < nR {
		a2 = nR
		goto l
	}
	nT = 0
	nU = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[166])))
	CB = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[158])))
	CC = m.Env.PyDict_SetItem(m, X, CA, CB)
	a = m.M
	if CC < nT {
		a2 = nT
		goto l
	}
	nV = 0
	nW = m.G1
	CD = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[167])))
	CE = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[158])))
	CF = m.Env.PyDict_SetItem(m, X, CD, CE)
	a = m.M
	if CF < nV {
		a2 = nV
		goto l
	}
	nX = 0
	nY = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[168])))
	CH = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[158])))
	CI = m.Env.PyDict_SetItem(m, X, CG, CH)
	a = m.M
	if CI < nX {
		a2 = nX
		goto l
	}
	nZ = 0
	n0 = m.G1
	CJ = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[169])))
	CK = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[158])))
	CL = m.Env.PyDict_SetItem(m, X, CJ, CK)
	a = m.M
	if CL < nZ {
		a2 = nZ
		goto l
	}
	fj = 0
	n1 = m.G1
	CM = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[93])))
	CN = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[175])))
	CO = m.Env.PyDict_SetItem(m, X, CM, CN)
	a = m.M
	if CO < fj {
		a2 = fj
		goto l
	}
	dc = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[176])))
	CQ = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[95])))
	CR = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[18])))
	CS = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[177])))
	aC = Fn3543(m, dc+753104, CP, CQ, CR, CS)
	a = m.M
	if aC == 0 {
		a2 = fj
		goto l
	}
	CT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+68)) = ac
	n2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < n2 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = n2 + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(aC)+76)) = X
	n3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < n3 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = n3 + 1
dB:
	n4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < n4 {
		goto bH
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = n5
	if n5 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bH:
	n6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < n6 {
		goto bI
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = n7
	if n7 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bI:
	CU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	CV = m.G9
	CW = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[178])))
	if CU != CV {
		goto dC
	}
	CX = m.Env.PyDict_SetItem(m, c, n8, aC)
	a = m.M
	n9 = CX
dD:
	oa = 0
	if oa <= n9 {
		goto dE
	}
	w = aC
	x = 218
	y = oa
	z = c
	goto e
dC:
	CY = m.Env.PyObject_SetItem(m, c, n8, aC)
	a = m.M
	n9 = CY
	goto dD
dE:
	ob = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ob {
		goto bJ
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = oc
	if oc != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bJ:
	aS = m.Env.PyDict_New(m)
	a = m.M
	if aS == 0 {
		B = 244
		C = c
		D = 0
		goto f
	}
	fk = 0
	od = 244
	oe = m.G1
	CZ = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[93])))
	C0 = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[179])))
	C1 = m.Env.PyDict_SetItem(m, aS, CZ, C0)
	a = m.M
	if C1 < fk {
		w = aS
		x = od
		y = fk
		z = c
		goto e
	}
	dd = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[180])))
	C3 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[95])))
	C4 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[18])))
	C5 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[181])))
	aT = Fn3543(m, dd+753120, C2, C3, C4, C5)
	a = m.M
	if aT == 0 {
		w = aS
		x = od
		y = fk
		z = c
		goto e
	}
	C6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = aS
	de = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < de {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = de + 1
	if de == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = de
	if de != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
K:
	C7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C8 = m.G9
	C9 = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(C9)+uint32(_consts[182])))
	if C7 != C8 {
		goto dF
	}
	Da = m.Env.PyDict_SetItem(m, c, of, aT)
	a = m.M
	og = Da
dG:
	oh = 0
	if oh <= og {
		goto dH
	}
	n = 244
	o = oh
	p = c
	q = aT
	r = 0
	goto d
dF:
	Db = m.Env.PyObject_SetItem(m, c, of, aT)
	a = m.M
	og = Db
	goto dG
dH:
	oi = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < oi {
		goto bK
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = oj
	if oj != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bK:
	ok = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[21])))
	Dd = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[128])))
	ol = 0
	De = m.G8
	aU = Fn3547(m, De, Dd, Dc, c)
	a = m.M
	if aU == 0 {
		rW = 0
		rX = ol
		goto ao
	}
	Df = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	om = 113
	Dg = m.G1
	Dh = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[37])))
	df = Fn3542(m, Dh)
	a = m.M
	if df == 0 {
		n = om
		o = 0
		p = c
		q = aU
		r = ol
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aU
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fl
	cA = Fn3548(m, df, b+52, -2147483647, fl)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < on {
		goto bL
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = oo
	if oo != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
bL:
	if cA == 0 {
		n = om
		o = 0
		p = c
		q = aU
		r = fl
		goto d
	}
	op = 0
	oq = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[18])))
	Dj = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[128])))
	Dk = m.Env.PyDict_SetItem(m, Di, Dj, cA)
	a = m.M
	if !(op <= Dk) {
		l = cA
		s = 114
		t = op
		u = c
		v = aU
		goto c
	}
	or = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < or {
		goto bM
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = os
	if os != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
bM:
	ot = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ot {
		goto bN
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ou
	if ou != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bN:
	ov = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ov {
		goto bO
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ow
	if ow != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bO:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		d = b
		e = H
		f = 250
		goto a
	}
	ox = 0
	ej = 250
	oy = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[183])))
	Dm = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[89])))
	Dn = m.Env.PyDict_SetItem(m, aj, Dl, Dm)
	a = m.M
	if Dn < ox {
		B = ej
		C = aj
		D = ox
		goto f
	}
	oz = 0
	oA = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[184])))
	Dp = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[185])))
	Dq = m.Env.PyDict_SetItem(m, aj, Do, Dp)
	a = m.M
	if Dq < oz {
		B = ej
		C = aj
		D = oz
		goto f
	}
	fm = 0
	oB = m.G1
	Dr = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[93])))
	Ds = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[158])))
	Dt = m.Env.PyDict_SetItem(m, aj, Dr, Ds)
	a = m.M
	if Dt < fm {
		aG = ej
		aH = aj
		aI = fm
		goto k
	}
	dg = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[186])))
	Dv = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[95])))
	Dw = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[18])))
	Dx = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[187])))
	a6 = Fn3543(m, dg+753136, Du, Dv, Dw, Dx)
	a = m.M
	if a6 == 0 {
		aG = ej
		aH = aj
		aI = fm
		goto k
	}
	Dy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+76)) = aj
	dh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dh {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dh + 1
	if dh == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dh
	if dh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
L:
	oC = 0
	oD = m.G1
	Dz = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[18])))
	DA = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[186])))
	DB = m.Env.PyDict_SetItem(m, Dz, DA, a6)
	a = m.M
	if !(oC <= DB) {
		g = 250
		h = 0
		i = a6
		j = oC
		goto b
	}
	oE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < oE {
		goto bP
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = oF
	if oF != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bP:
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		d = b
		e = H
		f = 271
		goto a
	}
	oG = 0
	fn = 271
	oH = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[188])))
	DD = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[128])))
	DE = m.Env.PyDict_SetItem(m, as, DC, DD)
	a = m.M
	if !(oG <= DE) {
		g = fn
		h = 0
		i = as
		j = oG
		goto b
	}
	fo = 0
	oI = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[93])))
	DG = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[158])))
	DH = m.Env.PyDict_SetItem(m, as, DF, DG)
	a = m.M
	if !(fo <= DH) {
		g = fn
		h = 0
		i = as
		j = fo
		goto b
	}
	di = m.G1
	DI = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[189])))
	DJ = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[95])))
	DK = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[18])))
	DL = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[190])))
	a7 = Fn3543(m, di+753152, DI, DJ, DK, DL)
	a = m.M
	if a7 == 0 {
		g = fn
		h = 0
		i = as
		j = fo
		goto b
	}
	DM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+76)) = as
	dj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dj + 1
	if dj == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dj
	if dj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
M:
	oJ = 0
	oK = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[18])))
	DO = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[189])))
	DP = m.Env.PyDict_SetItem(m, DN, DO, a7)
	a = m.M
	if !(oJ <= DP) {
		B = 271
		C = a7
		D = oJ
		goto f
	}
	oL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < oL {
		goto bQ
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = oM
	if oM != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bQ:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		d = b
		e = H
		f = 281
		goto a
	}
	oN = 0
	ek = 281
	DQ = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[191])))
	DS = m.G26
	DT = m.Env.PyDict_SetItem(m, ak, DR, DS)
	a = m.M
	if DT < oN {
		B = ek
		C = ak
		D = oN
		goto f
	}
	fp = 0
	DU = m.G1
	DV = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[192])))
	DW = m.G5
	DX = m.Env.PyDict_SetItem(m, ak, DV, DW)
	a = m.M
	if DX < fp {
		B = ek
		C = ak
		D = fp
		goto f
	}
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		B = ek
		C = ak
		D = fp
		goto f
	}
	oO = 0
	oP = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[188])))
	DZ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[128])))
	D0 = m.Env.PyDict_SetItem(m, ah, DY, DZ)
	a = m.M
	if D0 < oO {
		bQ = oO
		goto o
	}
	oQ = 0
	oR = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[193])))
	D2 = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[57])))
	D3 = m.Env.PyDict_SetItem(m, ah, D1, D2)
	a = m.M
	if D3 < oQ {
		bQ = oQ
		goto o
	}
	oS = 0
	oT = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[194])))
	D5 = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[195])))
	D6 = m.Env.PyDict_SetItem(m, ah, D4, D5)
	a = m.M
	if D6 < oS {
		bQ = oS
		goto o
	}
	oU = 0
	oV = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[191])))
	D8 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[158])))
	D9 = m.Env.PyDict_SetItem(m, ah, D7, D8)
	a = m.M
	if D9 < oU {
		bQ = oU
		goto o
	}
	oW = 0
	oX = m.G1
	Ea = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[192])))
	Eb = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[140])))
	Ec = m.Env.PyDict_SetItem(m, ah, Ea, Eb)
	a = m.M
	if Ec < oW {
		bQ = oW
		goto o
	}
	fq = 0
	oY = m.G1
	Ed = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[93])))
	Ee = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[125])))
	Ef = m.Env.PyDict_SetItem(m, ah, Ed, Ee)
	a = m.M
	if Ef < fq {
		bQ = fq
		goto o
	}
	dk = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[196])))
	Eh = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[95])))
	Ei = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[18])))
	Ej = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[197])))
	aV = Fn3543(m, dk+753168, Eg, Eh, Ei, Ej)
	a = m.M
	if aV == 0 {
		bQ = fq
		goto o
	}
	Ek = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+68)) = ak
	oZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < oZ {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = oZ + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = ah
	o0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < o0 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = o0 + 1
dJ:
	o1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < o1 {
		goto bR
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = o2
	if o2 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bR:
	o3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < o3 {
		goto bS
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = o4
	if o4 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bS:
	o5 = 0
	o6 = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[18])))
	Em = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[196])))
	En = m.Env.PyDict_SetItem(m, El, Em, aV)
	a = m.M
	if !(o5 <= En) {
		S = aV
		T = 281
		U = o5
		goto i
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < o7 {
		goto bT
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = o8
	if o8 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bT:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		d = b
		e = H
		f = 312
		goto a
	}
	fr = 0
	bO = 312
	Eo = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(Eo)+uint32(_consts[191])))
	Eq = m.G26
	Er = m.Env.PyDict_SetItem(m, ad, Ep, Eq)
	a = m.M
	if Er < fr {
		S = ad
		T = bO
		U = fr
		goto i
	}
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		S = ad
		T = bO
		U = fr
		goto i
	}
	o9 = 0
	pa = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[198])))
	Et = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[199])))
	Eu = m.Env.PyDict_SetItem(m, Y, Es, Et)
	a = m.M
	if !(o9 <= Eu) {
		l = ad
		s = bO
		t = o9
		u = 0
		v = Y
		goto c
	}
	pb = 0
	pc = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[193])))
	Ew = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[57])))
	Ex = m.Env.PyDict_SetItem(m, Y, Ev, Ew)
	a = m.M
	if !(pb <= Ex) {
		l = ad
		s = bO
		t = pb
		u = 0
		v = Y
		goto c
	}
	pd = 0
	pe = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[191])))
	Ez = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[158])))
	EA = m.Env.PyDict_SetItem(m, Y, Ey, Ez)
	a = m.M
	if !(pd <= EA) {
		l = ad
		s = bO
		t = pd
		u = 0
		v = Y
		goto c
	}
	fs = 0
	pf = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[93])))
	EC = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[200])))
	ED = m.Env.PyDict_SetItem(m, Y, EB, EC)
	a = m.M
	if !(fs <= ED) {
		l = ad
		s = bO
		t = fs
		u = 0
		v = Y
		goto c
	}
	dl = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[201])))
	EF = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[95])))
	EG = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[18])))
	EH = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[202])))
	aW = Fn3543(m, dl+753184, EE, EF, EG, EH)
	a = m.M
	if aW == 0 {
		l = ad
		s = bO
		t = fs
		u = 0
		v = Y
		goto c
	}
	EI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+68)) = ad
	pg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < pg {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = pg + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(aW)+76)) = Y
	ph = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ph {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ph + 1
dL:
	pi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < pi {
		goto bU
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = pj
	if pj != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bU:
	pk = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < pk {
		goto bV
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = pl
	if pl != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bV:
	pm = 0
	pn = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[18])))
	EK = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[201])))
	EL = m.Env.PyDict_SetItem(m, EJ, EK, aW)
	a = m.M
	if !(pm <= EL) {
		B = 312
		C = aW
		D = pm
		goto f
	}
	po = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < po {
		goto bW
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = pp
	if pp != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bW:
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		d = b
		e = H
		f = 376
		goto a
	}
	pq = 0
	ft = 376
	pr = m.G1
	EM = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[188])))
	EN = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[128])))
	EO = m.Env.PyDict_SetItem(m, at, EM, EN)
	a = m.M
	if EO < pq {
		B = ft
		C = at
		D = pq
		goto f
	}
	fu = 0
	ps = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[93])))
	EQ = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[158])))
	ER = m.Env.PyDict_SetItem(m, at, EP, EQ)
	a = m.M
	if ER < fu {
		aG = ft
		aH = at
		aI = fu
		goto k
	}
	dm = m.G1
	ES = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[203])))
	ET = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[95])))
	EU = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[18])))
	EV = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[204])))
	a8 = Fn3543(m, dm+753200, ES, ET, EU, EV)
	a = m.M
	if a8 == 0 {
		aG = ft
		aH = at
		aI = fu
		goto k
	}
	EW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+76)) = at
	dn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dn {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dn + 1
	if dn == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dn
	if dn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
N:
	pt = 0
	pu = m.G1
	EX = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[18])))
	EY = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[203])))
	EZ = m.Env.PyDict_SetItem(m, EX, EY, a8)
	a = m.M
	if !(pt <= EZ) {
		g = 376
		h = 0
		i = a8
		j = pt
		goto b
	}
	pv = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < pv {
		goto bX
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = pw
	if pw != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bX:
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		d = b
		e = H
		f = 384
		goto a
	}
	px = 0
	py = m.G1
	E0 = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[124])))
	E1 = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[74])))
	E2 = m.Env.PyDict_SetItem(m, aD, E0, E1)
	a = m.M
	if E2 < px {
		es = px
		goto s
	}
	pz = 0
	pA = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[183])))
	E4 = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[89])))
	E5 = m.Env.PyDict_SetItem(m, aD, E3, E4)
	a = m.M
	if E5 < pz {
		es = pz
		goto s
	}
	fv = 0
	pB = m.G1
	E6 = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[93])))
	E7 = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[74])))
	E8 = m.Env.PyDict_SetItem(m, aD, E6, E7)
	a = m.M
	if E8 < fv {
		es = fv
		goto s
	}
	do = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[205])))
	Fa = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[95])))
	Fb = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[18])))
	Fc = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[206])))
	a9 = Fn3543(m, do+753216, E9, Fa, Fb, Fc)
	a = m.M
	if a9 == 0 {
		es = fv
		goto s
	}
	Fd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+76)) = aD
	dp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dp {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dp + 1
	if dp == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dp
	if dp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
O:
	pC = 0
	pD = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[18])))
	Ff = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[205])))
	Fg = m.Env.PyDict_SetItem(m, Fe, Ff, a9)
	a = m.M
	if !(pC <= Fg) {
		B = 384
		C = a9
		D = pC
		goto f
	}
	pE = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < pE {
		goto bY
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = pF
	if pF != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bY:
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		d = b
		e = H
		f = 396
		goto a
	}
	pG = 0
	el = 396
	pH = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[188])))
	Fi = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[128])))
	Fj = m.Env.PyDict_SetItem(m, al, Fh, Fi)
	a = m.M
	if Fj < pG {
		B = el
		C = al
		D = pG
		goto f
	}
	pI = 0
	pJ = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[88])))
	Fl = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[89])))
	Fm = m.Env.PyDict_SetItem(m, al, Fk, Fl)
	a = m.M
	if Fm < pI {
		B = el
		C = al
		D = pI
		goto f
	}
	fw = 0
	pK = m.G1
	Fn = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[93])))
	Fo = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[207])))
	Fp = m.Env.PyDict_SetItem(m, al, Fn, Fo)
	a = m.M
	if Fp < fw {
		aG = el
		aH = al
		aI = fw
		goto k
	}
	dq = m.G1
	Fq = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[208])))
	Fr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[95])))
	Fs = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[18])))
	Ft = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[209])))
	ba = Fn3543(m, dq+753232, Fq, Fr, Fs, Ft)
	a = m.M
	if ba == 0 {
		aG = el
		aH = al
		aI = fw
		goto k
	}
	Fu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+76)) = al
	dr = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dr {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dr + 1
	if dr == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = dr
	if dr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
P:
	pL = 0
	pM = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[18])))
	Fw = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[208])))
	Fx = m.Env.PyDict_SetItem(m, Fv, Fw, ba)
	a = m.M
	if !(pL <= Fx) {
		g = 396
		h = 0
		i = ba
		j = pL
		goto b
	}
	pN = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < pN {
		goto bZ
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = pO
	if pO != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bZ:
	aX = m.Env.PyDict_New(m)
	a = m.M
	if aX == 0 {
		d = b
		e = H
		f = 409
		goto a
	}
	pP = 0
	pQ = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[155])))
	Fz = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[156])))
	FA = m.Env.PyDict_SetItem(m, aX, Fy, Fz)
	a = m.M
	if FA < pP {
		fQ = pP
		goto y
	}
	fx = 0
	pR = m.G1
	FB = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[93])))
	FC = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[125])))
	FD = m.Env.PyDict_SetItem(m, aX, FB, FC)
	a = m.M
	if FD < fx {
		fQ = fx
		goto y
	}
	ds = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[210])))
	FF = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[95])))
	FG = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[18])))
	FH = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[211])))
	bb = Fn3543(m, ds+753248, FE, FF, FG, FH)
	a = m.M
	if bb == 0 {
		fQ = fx
		goto y
	}
	FI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+76)) = aX
	dt = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dt {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dt + 1
	if dt == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dt
	if dt != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Q:
	pS = 0
	pT = m.G1
	FJ = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[18])))
	FK = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[210])))
	FL = m.Env.PyDict_SetItem(m, FJ, FK, bb)
	a = m.M
	if !(pS <= FL) {
		B = 409
		C = bb
		D = pS
		goto f
	}
	pU = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < pU {
		goto b0
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = pV
	if pV != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
b0:
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		d = b
		e = H
		f = 417
		goto a
	}
	pW = 0
	fy = 417
	pX = m.G1
	FM = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[98])))
	FN = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[79])))
	FO = m.Env.PyDict_SetItem(m, au, FM, FN)
	a = m.M
	if FO < pW {
		B = fy
		C = au
		D = pW
		goto f
	}
	fz = 0
	pY = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[93])))
	FQ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[147])))
	FR = m.Env.PyDict_SetItem(m, au, FP, FQ)
	a = m.M
	if FR < fz {
		aG = fy
		aH = au
		aI = fz
		goto k
	}
	du = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[212])))
	FT = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[95])))
	FU = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[18])))
	FV = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[213])))
	bc = Fn3543(m, du+753264, FS, FT, FU, FV)
	a = m.M
	if bc == 0 {
		aG = fy
		aH = au
		aI = fz
		goto k
	}
	FW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+76)) = au
	dv = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dv {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dv + 1
	if dv == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dv
	if dv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
R:
	pZ = 0
	p0 = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[18])))
	FY = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[212])))
	FZ = m.Env.PyDict_SetItem(m, FX, FY, bc)
	a = m.M
	if !(pZ <= FZ) {
		g = 417
		h = 0
		i = bc
		j = pZ
		goto b
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < p1 {
		goto b1
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = p2
	if p2 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
b1:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		d = b
		e = H
		f = 433
		goto a
	}
	fA = 0
	p3 = 433
	F0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[133])))
	F2 = m.G5
	F3 = m.Env.PyDict_SetItem(m, ae, F1, F2)
	a = m.M
	if !(fA <= F3) {
		g = p3
		h = 0
		i = ae
		j = fA
		goto b
	}
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		g = p3
		h = 0
		i = ae
		j = fA
		goto b
	}
	p4 = 0
	dw = 433
	p5 = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[198])))
	F5 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[199])))
	F6 = m.Env.PyDict_SetItem(m, Z, F4, F5)
	a = m.M
	if !(p4 <= F6) {
		n = dw
		o = 0
		p = Z
		q = ae
		r = p4
		goto d
	}
	p6 = 0
	p7 = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[214])))
	F8 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[130])))
	F9 = m.Env.PyDict_SetItem(m, Z, F7, F8)
	a = m.M
	if !(p6 <= F9) {
		n = dw
		o = 0
		p = Z
		q = ae
		r = p6
		goto d
	}
	p8 = 0
	p9 = m.G1
	Ga = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[133])))
	Gb = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[134])))
	Gc = m.Env.PyDict_SetItem(m, Z, Ga, Gb)
	a = m.M
	if !(p8 <= Gc) {
		n = dw
		o = 0
		p = Z
		q = ae
		r = p8
		goto d
	}
	fB = 0
	qa = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[93])))
	Ge = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[215])))
	Gf = m.Env.PyDict_SetItem(m, Z, Gd, Ge)
	a = m.M
	if !(fB <= Gf) {
		n = dw
		o = 0
		p = Z
		q = ae
		r = fB
		goto d
	}
	dx = m.G1
	Gg = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[216])))
	Gh = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[95])))
	Gi = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[18])))
	Gj = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[217])))
	aY = Fn3543(m, dx+753280, Gg, Gh, Gi, Gj)
	a = m.M
	if aY == 0 {
		n = dw
		o = 0
		p = Z
		q = ae
		r = fB
		goto d
	}
	Gk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+68)) = ae
	qb = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < qb {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = qb + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(aY)+76)) = Z
	qc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < qc {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = qc + 1
dN:
	qd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < qd {
		goto b2
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = qe
	if qe != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
b2:
	qf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < qf {
		goto b3
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = qg
	if qg != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
b3:
	qh = 0
	qi = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[18])))
	Gm = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[216])))
	Gn = m.Env.PyDict_SetItem(m, Gl, Gm, aY)
	a = m.M
	if !(qh <= Gn) {
		S = aY
		T = 433
		U = qh
		goto i
	}
	qj = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < qj {
		goto b4
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = qk
	if qk != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
b4:
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		d = b
		e = H
		f = 458
		goto a
	}
	ql = 0
	fC = 458
	qm = m.G1
	Go = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[218])))
	Gp = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[215])))
	Gq = m.Env.PyDict_SetItem(m, av, Go, Gp)
	a = m.M
	if Gq < ql {
		S = av
		T = fC
		U = ql
		goto i
	}
	fD = 0
	qn = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[93])))
	Gs = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[219])))
	Gt = m.Env.PyDict_SetItem(m, av, Gr, Gs)
	a = m.M
	if Gt < fD {
		S = av
		T = fC
		U = fD
		goto i
	}
	dy = m.G1
	Gu = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[220])))
	Gv = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[95])))
	Gw = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[18])))
	Gx = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[221])))
	bd = Fn3543(m, dy+753296, Gu, Gv, Gw, Gx)
	a = m.M
	if bd == 0 {
		S = av
		T = fC
		U = fD
		goto i
	}
	Gy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+76)) = av
	dz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dz {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dz + 1
	if dz == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dz
	if dz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
S:
	qo = 0
	qp = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[18])))
	GA = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[220])))
	GB = m.Env.PyDict_SetItem(m, Gz, GA, bd)
	a = m.M
	if !(qo <= GB) {
		B = 458
		C = bd
		D = qo
		goto f
	}
	qq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < qq {
		goto b5
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = qr
	if qr != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
b5:
	GC = m.G1
	GD = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[42])))
	aZ = Fn3542(m, GD)
	a = m.M
	if aZ == 0 {
		d = b
		e = H
		f = 476
		goto a
	}
	em = 476
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		qs = 0
		g = em
		h = qs
		i = aZ
		j = qs
		goto b
	}
	qt = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[218])))
	GF = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[215])))
	GG = m.Env.PyDict_SetItem(m, aw, GE, GF)
	a = m.M
	if !(0 <= GG) {
		g = em
		h = 0
		i = aZ
		j = aw
		goto b
	}
	qu = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[93])))
	GI = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[219])))
	GJ = m.Env.PyDict_SetItem(m, aw, GH, GI)
	a = m.M
	if !(0 <= GJ) {
		g = em
		h = 0
		i = aZ
		j = aw
		goto b
	}
	dA = m.G1
	GK = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[222])))
	GL = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[95])))
	GM = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[18])))
	GN = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[223])))
	bP = Fn3543(m, dA+753312, GK, GL, GM, GN)
	a = m.M
	if bP == 0 {
		g = em
		h = 0
		i = aZ
		j = aw
		goto b
	}
	GO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+76)) = aw
	dB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dB {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dB + 1
	if dB == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dB
	if dB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
T:
	qv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qv
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bP
	cB = Fn3548(m, aZ, b+52, -2147483647, qv)
	a = m.M
	qw = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < qw {
		goto b6
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = qx
	if qx != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
b6:
	qy = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < qy {
		goto b7
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = qz
	if qz != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
b7:
	if cB == 0 {
		d = b
		e = H
		f = 476
		goto a
	}
	dC = 0
	qA = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[18])))
	GQ = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[222])))
	GR = m.Env.PyDict_SetItem(m, GP, GQ, cB)
	a = m.M
	if !(dC <= GR) {
		aG = 476
		aH = cB
		aI = dC
		goto k
	}
	qB = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < qB {
		goto b8
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = qC
	if qC != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
b8:
	GS = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[60])))
	GU = m.G8
	be = Fn3550(m, GU, GT)
	a = m.M
	if be == 0 {
		d = b
		e = H
		f = 484
		goto a
	}
	fE = 484
	GV = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[40])))
	cC = Fn3542(m, GW)
	a = m.M
	if cC == 0 {
		aG = fE
		aH = be
		aI = dC
		goto k
	}
	GX = m.G8
	cD = Fn3550(m, GX, cC)
	a = m.M
	if cD == 0 {
		n = fE
		o = 0
		p = be
		q = cC
		r = dC
		goto d
	}
	qD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < qD {
		goto b9
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = qE
	if qE != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
b9:
	cE = Fn3551(m, be, cD)
	a = m.M
	if cE == 0 {
		n = fE
		o = cD
		p = be
		q = 0
		r = dC
		goto d
	}
	qF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < qF {
		goto ca
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = qG
	if qG != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ca:
	qH = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < qH {
		goto cb
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = qI
	if qI != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cb:
	fF = 0
	qJ = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[18])))
	GZ = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[224])))
	G4 = m.Env.PyDict_SetItem(m, GY, GZ, cE)
	a = m.M
	if !(fF <= G4) {
		g = 484
		h = 0
		i = cE
		j = fF
		goto b
	}
	qK = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < qK {
		goto cc
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = qL
	if qL != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
cc:
	Ha = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[224])))
	cF = Fn3542(m, Hb)
	a = m.M
	if cF == 0 {
		d = b
		e = H
		f = 485
		goto a
	}
	Hc = m.G44
	cG = Fn3550(m, Hc, cF)
	a = m.M
	if cG == 0 {
		g = 485
		h = 0
		i = cF
		j = fF
		goto b
	}
	qM = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < qM {
		goto cd
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = qN
	if qN != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cd:
	qO = 0
	qP = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[18])))
	He = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[225])))
	Hf = m.Env.PyDict_SetItem(m, Hd, He, cG)
	a = m.M
	if !(qO <= Hf) {
		I = b
		J = 485
		K = cG
		L = qO
		goto h
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < qQ {
		goto ce
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = qR
	if qR != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
ce:
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		d = b
		e = H
		f = 488
		goto a
	}
	qS = 0
	fG = 488
	qT = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[129])))
	Hh = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[130])))
	Hi = m.Env.PyDict_SetItem(m, ax, Hg, Hh)
	a = m.M
	if !(qS <= Hi) {
		I = b
		J = fG
		K = ax
		L = qS
		goto h
	}
	fH = 0
	qU = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[93])))
	Hk = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[130])))
	Hl = m.Env.PyDict_SetItem(m, ax, Hj, Hk)
	a = m.M
	if !(fH <= Hl) {
		I = b
		J = fG
		K = ax
		L = fH
		goto h
	}
	dD = m.G1
	Hm = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[226])))
	Hn = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[95])))
	Ho = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[18])))
	Hp = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[227])))
	bf = Fn3543(m, dD+753328, Hm, Hn, Ho, Hp)
	a = m.M
	if bf == 0 {
		I = b
		J = fG
		K = ax
		L = fH
		goto h
	}
	Hq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+76)) = ax
	dE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dE {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dE + 1
	if dE == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dE
	if dE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
U:
	qV = 0
	qW = m.G1
	Hr = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[18])))
	Hs = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[226])))
	Ht = m.Env.PyDict_SetItem(m, Hr, Hs, bf)
	a = m.M
	if !(qV <= Ht) {
		g = 488
		h = 0
		i = bf
		j = qV
		goto b
	}
	qX = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < qX {
		goto cf
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = qY
	if qY != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cf:
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		d = b
		e = H
		f = 492
		goto a
	}
	qZ = 0
	q0 = m.G1
	Hu = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[228])))
	Hv = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[225])))
	Hw = m.Env.PyDict_SetItem(m, a0, Hu, Hv)
	a = m.M
	if Hw < qZ {
		fP = qZ
		goto z
	}
	fI = 0
	q1 = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[93])))
	Hy = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[229])))
	Hz = m.Env.PyDict_SetItem(m, a0, Hx, Hy)
	a = m.M
	if Hz < fI {
		fP = fI
		goto z
	}
	dF = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[230])))
	HB = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[95])))
	HC = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[18])))
	HD = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[231])))
	bg = Fn3543(m, dF+753344, HA, HB, HC, HD)
	a = m.M
	if bg == 0 {
		fP = fI
		goto z
	}
	HE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+76)) = a0
	dG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dG {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dG + 1
	if dG == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dG
	if dG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
V:
	q2 = 0
	q3 = m.G1
	HF = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[18])))
	HG = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[230])))
	HH = m.Env.PyDict_SetItem(m, HF, HG, bg)
	a = m.M
	if !(q2 <= HH) {
		I = b
		J = 492
		K = bg
		L = q2
		goto h
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < q4 {
		goto cg
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = q5
	if q5 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cg:
	am = m.Env.PyDict_New(m)
	a = m.M
	if am == 0 {
		d = b
		e = H
		f = 500
		goto a
	}
	q6 = 0
	en = 500
	q7 = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[218])))
	HJ = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[232])))
	HK = m.Env.PyDict_SetItem(m, am, HI, HJ)
	a = m.M
	if !(q6 <= HK) {
		I = b
		J = en
		K = am
		L = q6
		goto h
	}
	q8 = 0
	q9 = m.G1
	HL = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[184])))
	HM = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[233])))
	HN = m.Env.PyDict_SetItem(m, am, HL, HM)
	a = m.M
	if !(q8 <= HN) {
		I = b
		J = en
		K = am
		L = q8
		goto h
	}
	fJ = 0
	ra = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[93])))
	HP = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[225])))
	HQ = m.Env.PyDict_SetItem(m, am, HO, HP)
	a = m.M
	if !(fJ <= HQ) {
		I = b
		J = en
		K = am
		L = fJ
		goto h
	}
	dH = m.G1
	HR = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[234])))
	HS = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[95])))
	HT = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[18])))
	HU = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[235])))
	a1 = Fn3543(m, dH+753360, HR, HS, HT, HU)
	a = m.M
	if a1 == 0 {
		I = b
		J = en
		K = am
		L = fJ
		goto h
	}
	HV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	HW = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(a1)+64)) = fK
	rb = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < rb {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = rb + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(a1)+76)) = am
	dI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dI {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dI + 1
	if dI == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dI
	if dI != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
W:
	rc = 0
	rd = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[18])))
	HY = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[234])))
	HZ = m.Env.PyDict_SetItem(m, HX, HY, a1)
	a = m.M
	if !(rc <= HZ) {
		g = 500
		h = 0
		i = a1
		j = rc
		goto b
	}
	re = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < re {
		goto ch
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = rf
	if rf != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ch:
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		d = b
		e = H
		f = 509
		goto a
	}
	rg = 0
	rh = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[183])))
	H1 = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[89])))
	H2 = m.Env.PyDict_SetItem(m, aE, H0, H1)
	a = m.M
	if H2 < rg {
		er = rg
		goto t
	}
	ri = 0
	rj = m.G1
	H3 = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[184])))
	H4 = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[225])))
	H5 = m.Env.PyDict_SetItem(m, aE, H3, H4)
	a = m.M
	if H5 < ri {
		er = ri
		goto t
	}
	fL = 0
	rk = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[93])))
	H7 = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[225])))
	H8 = m.Env.PyDict_SetItem(m, aE, H6, H7)
	a = m.M
	if H8 < fL {
		er = fL
		goto t
	}
	dJ = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[237])))
	Ia = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[95])))
	Ib = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[18])))
	Ic = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[238])))
	bh = Fn3543(m, dJ+753376, H9, Ia, Ib, Ic)
	a = m.M
	if bh == 0 {
		er = fL
		goto t
	}
	Id = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+76)) = aE
	dK = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dK {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dK + 1
	if dK == 1073741823 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = dK
	if dK != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
X:
	rl = 0
	rm = m.G1
	Ie = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[18])))
	If = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[237])))
	Ig = m.Env.PyDict_SetItem(m, Ie, If, bh)
	a = m.M
	if !(rl <= Ig) {
		I = b
		J = 509
		K = bh
		L = rl
		goto h
	}
	rn = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < rn {
		goto ci
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = ro
	if ro != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ci:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		d = b
		e = H
		f = 525
		goto a
	}
	rp = 0
	eo = 525
	rq = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[188])))
	Ii = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[128])))
	Ij = m.Env.PyDict_SetItem(m, an, Ih, Ii)
	a = m.M
	if !(rp <= Ij) {
		I = b
		J = eo
		K = an
		L = rp
		goto h
	}
	rr = 0
	rs = m.G1
	Ik = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[184])))
	Il = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[225])))
	Im = m.Env.PyDict_SetItem(m, an, Ik, Il)
	a = m.M
	if !(rr <= Im) {
		I = b
		J = eo
		K = an
		L = rr
		goto h
	}
	fM = 0
	rt = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[93])))
	Io = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[225])))
	Ip = m.Env.PyDict_SetItem(m, an, In, Io)
	a = m.M
	if !(fM <= Ip) {
		I = b
		J = eo
		K = an
		L = fM
		goto h
	}
	dL = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[239])))
	Ir = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[95])))
	Is = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[18])))
	It = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[240])))
	bi = Fn3543(m, dL+753392, Iq, Ir, Is, It)
	a = m.M
	if bi == 0 {
		I = b
		J = eo
		K = an
		L = fM
		goto h
	}
	Iu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+76)) = an
	dM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dM {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dM + 1
	if dM == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dM
	if dM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
Y:
	ru = 0
	rv = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[18])))
	Iw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[239])))
	Ix = m.Env.PyDict_SetItem(m, Iv, Iw, bi)
	a = m.M
	if !(ru <= Ix) {
		g = 525
		h = 0
		i = bi
		j = ru
		goto b
	}
	rw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < rw {
		goto cj
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = rx
	if rx != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cj:
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF == 0 {
		d = b
		e = H
		f = 541
		goto a
	}
	ry = 0
	rz = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[198])))
	Iz = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[199])))
	IA = m.Env.PyDict_SetItem(m, aF, Iy, Iz)
	a = m.M
	if IA < ry {
		eq = ry
		goto u
	}
	rA = 0
	rB = m.G1
	IB = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[184])))
	IC = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[225])))
	ID = m.Env.PyDict_SetItem(m, aF, IB, IC)
	a = m.M
	if ID < rA {
		eq = rA
		goto u
	}
	fN = 0
	rC = m.G1
	IE = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[93])))
	IF = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[225])))
	IG = m.Env.PyDict_SetItem(m, aF, IE, IF)
	a = m.M
	if IG < fN {
		eq = fN
		goto u
	}
	dN = m.G1
	IH = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[241])))
	II = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[95])))
	IJ = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[18])))
	IK = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[242])))
	bj = Fn3543(m, dN+753408, IH, II, IJ, IK)
	a = m.M
	if bj == 0 {
		eq = fN
		goto u
	}
	IL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+76)) = aF
	dO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dO {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dO + 1
	if dO == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dO
	if dO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Z:
	rD = 0
	rE = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[18])))
	IN = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[241])))
	IO = m.Env.PyDict_SetItem(m, IM, IN, bj)
	a = m.M
	if !(rD <= IO) {
		I = b
		J = 541
		K = bj
		L = rD
		goto h
	}
	rF = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < rF {
		goto ck
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = rG
	if rG != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ck:
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao == 0 {
		d = b
		e = H
		f = 549
		goto a
	}
	rH = 0
	ep = 549
	rI = m.G1
	IP = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[243])))
	IQ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[207])))
	IR = m.Env.PyDict_SetItem(m, ao, IP, IQ)
	a = m.M
	if !(rH <= IR) {
		I = b
		J = ep
		K = ao
		L = rH
		goto h
	}
	rJ = 0
	rK = m.G1
	IS = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[244])))
	IT = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[245])))
	IU = m.Env.PyDict_SetItem(m, ao, IS, IT)
	a = m.M
	if !(rJ <= IU) {
		I = b
		J = ep
		K = ao
		L = rJ
		goto h
	}
	fO = 0
	rL = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[93])))
	IW = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[246])))
	IX = m.Env.PyDict_SetItem(m, ao, IV, IW)
	a = m.M
	if !(fO <= IX) {
		I = b
		J = ep
		K = ao
		L = fO
		goto h
	}
	dP = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[247])))
	IZ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[95])))
	I0 = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[18])))
	I1 = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[248])))
	bk = Fn3543(m, dP+753424, IY, IZ, I0, I1)
	a = m.M
	if bk == 0 {
		I = b
		J = ep
		K = ao
		L = fO
		goto h
	}
	I2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+76)) = ao
	dQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dQ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dQ + 1
	if dQ == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dQ
	if dQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aa:
	rM = 0
	rN = m.G1
	I3 = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[18])))
	I4 = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[247])))
	I5 = m.Env.PyDict_SetItem(m, I3, I4, bk)
	a = m.M
	if !(rM <= I5) {
		g = 549
		h = 0
		i = bk
		j = rM
		goto b
	}
	rO = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < rO {
		goto cl
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = rP
	if rP != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cl:
	cH = m.Env.PyDict_New(m)
	a = m.M
	if cH == 0 {
		goto j
	}
	rQ = 0
	rR = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[18])))
	I7 = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[249])))
	I8 = m.Env.PyDict_SetItem(m, I6, I7, cH)
	a = m.M
	if !(rQ <= I8) {
		g = 1
		h = 0
		i = cH
		j = rQ
		goto b
	}
	rS = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < rS {
		a3 = b
		goto m
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = rT
	if rT != 0 {
		a3 = b
		goto m
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
	a3 = b
	goto m
cq:
	Jg = m.Env.PyErr_Occurred(m)
	a = m.M
	if Jg != 0 {
		a3 = d
		goto m
	}
	Jh = m.G1
	Ji = m.G3
	Jj = *(*int32)(unsafe.Add(a, uint32(Ji)))
	m.Env.PyErr_SetString(m, Jj, Jh+96993)
	a = m.M
	a3 = d
	goto m
cs:
	sg = 0
	goto ct
}
func Fn6807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32, l18 int32, l19 int32, l20 int32, l21 int32, l22 int32, l23 int32, l24 int32, l25 int32, l26 int32, l27 int32, l28 int32, l29 int32, l30 int32) int32 {
	a := m.M
	var kl, A3, b, km, kn, ko, A4, kp, A5, kq, A6, A7, kr, ks, A8, kt int32
	var A9, ku, Ba, Bb, kv, kw, Bc, kx, Bd, ky, Be, Bf, kz, kA, Bg, kB int32
	var Bh, kC, Bi, Bj, kD, kE, Bk, kF, Bl, kG, Bm, Bn, kH, kI, Bo, kJ int32
	var Bp, kK, Bq, Br, kL, kM, Bs, kN, Bt, kO, Bu, Bv, kP, kQ, Bw, kR int32
	var Bx, kS, By, Bz, kT, kU, BA, kV, BB, kW, BC, BD, kX, kY, BE, kZ int32
	var BF, k0, BG, BH, k1, k2, BI, k3, BJ, k4, BK, BL, k5, k6, BM, k7 int32
	var BN, k8, BO, BP, k9, la, BQ, lb, BR, lc, BS, BT, ld, le, BU, lf int32
	var BV, lg, BW, BX, lh, li, BY, lj, BZ, lk, B0, B1, ll, lm, B2, ln int32
	var B3, lo, B4, B5, lp, lq, B6, lr, B7, ls, B8, B9, lt, lu, Ca, lv int32
	var Cb, lw, Cc, Cd, lx, ly, Ce, lz, Cf, lA, Cg, Ch, lB, lC, Ci, lD int32
	var Cj, lE, Ck, Cl, lF, gj, Cm, Cn, az, lG, Co, Cp, dF, gk, lH, lI int32
	var lJ, lK, lL, lM, ci, gl, Cq, lN, lO, lP, dG, dH, lQ, lR, lS, Cr int32
	var lT, Cs, lU, Ct, Cu, lV, lW, Cv, Cw, Cx, Cy, lX, lY, lZ, ma, gm int32
	var aW, mb, mc, md, Cz, gn, CA, me, CB, mf, CC, CD, mg, mh, gp, mi int32
	var mj, CE, CF, CG, CH, mk, ml, mm, mn, aX, mo, mp, mq, CI, gq, CJ int32
	var mr, CK, ms, CL, CM, mt, mu, gr, mv, mw, mx, CN, my, CO, CP, aY int32
	var CQ, CR, gs, gt, mz, mA, mB, mC, mD, mE, cj, gu, gv, mF, mG, mH int32
	var ck, CS, mI, CT, mJ, CU, CV, mK, mL, gw, mM, mN, CW, CX, CY, CZ int32
	var mO, mP, mQ, mR, mS, C0, C1, aZ, C2, C3, gx, gy, mT, mU, mV, mW int32
	var mX, gz, cl, mY, a0, mZ, m0, m1, m2, m3, C4, ae, m4, C5, C6, m5 int32
	var m6, cm, m7, C7, gA, dI, m8, C8, m9, gB, na, nb, cn, C9, Da, Db int32
	var Dc, gC, nc, nd, ne, Dd, De, Df, co, nf, dJ, ng, gD, nh, gE, ni int32
	var nj, nk, gF, gG, gH, gI, nl, nm, gJ, T, gK, nn, no, gL, Dg, dK int32
	var cp, Dh, Di, bX, Dj, cq, np, Dk, Dl, nq, nr, ns, am, aA, a1, Dm int32
	var nt, Dn, nu, Do, Dp, nv, nw, nx, ny, nz, nA, Dq, nB, Dr, nC, Ds int32
	var Dt, nD, nE, nF, nG, Du, nH, Dv, nI, Dw, Dx, nJ, nK, gM, nL, nM int32
	var Dy, gN, Dz, DA, gO, nN, DB, DC, DD, nO, nP, DE, DF, DG, nQ, DH int32
	var nR, DI, e, bY, nS, nT, DJ, DK, nU, nV, dL, dM, gP, DL, nW, aa int32
	var gQ, nX, an, cr, bZ, DM, DN, nY, dN, DO, gR, nZ, gS, n0, n1, gT int32
	var gU, DP, n2, n3, DQ, DR, DS, n4, n5, DT, n6, n7, DU, n8, DV, DW int32
	var n9, oa, gV, ob, oc, dO, DX, DY, gW, od, oe, gX, gY, of, og, oh int32
	var DZ, oi, D0, oj, D1, D2, dP, ok, f, D3, ol, D4, om, D5, D6, P int32
	var dQ, D7, D8, D9, Ea, on, oo, gZ, op, dR, oq, or, Eb, Ec, os, ot int32
	var g0, cs, ou, ov, g1, g2, ow, ox, dS, dT, ct, dU, bj, oy, oz, g3 int32
	var oA, oB, oC, oD, Ed, oE, oF, Ee, oG, Ef, Eg, oH, oI, dV, g4, oJ int32
	var oK, dW, Eh, Ei, g5, oL, oM, dX, g6, oN, oO, oP, Ej, Ek, g7, oQ int32
	var oR, g8, El, g9, oS, oT, c, Em, oU, En, oV, Eo, Ep, oW, ha, Eq int32
	var Er, Es, Et, oX, oY, oZ, o0, hb, bk, o1, o2, o3, hc, Eu, Ev, Ew int32
	var cu, o4, o5, o6, a2, hd, o7, o8, o9, Ex, pa, Ey, pb, Ez, EA, pc int32
	var pd, he, pe, pf, EB, EC, ED, EE, pg, ph, pi, pj, cv, cw, EF, EG int32
	var a3, EH, pk, EI, pl, EJ, EK, af, dY, pm, pn, EL, po, EM, pp, EN int32
	var EO, aB, pq, EP, pr, EQ, ps, ER, ES, J, pt, pu, ET, EU, EV, EW int32
	var pv, pw, px, py, bl, pz, EX, hf, pA, EY, EZ, aC, E0, E1, b0, cx int32
	var pB, pC, hg, hh, pD, pE, dZ, d0, d1, bm, pF, E2, E3, pG, pH, pI int32
	var pJ, d2, pK, b1, pL, pM, d3, a4, E4, pN, E5, pO, E6, E7, pP, pQ int32
	var hi, pR, pS, E8, pT, E9, pU, Fa, Fb, ab, cy, pV, pW, Fc, Fd, pX int32
	var b2, pY, hj, pZ, p0, p1, p2, hk, aD, p3, p4, p5, p6, Fe, p7, d4 int32
	var Ff, Fg, bn, Fh, p8, p9, qa, Fi, qb, Fj, qc, Fk, Fl, qd, qe, hl int32
	var qf, qg, h, qh, Fm, qi, Fn, qj, Fo, Fp, a5, qk, ql, Fq, qm, Fr int32
	var Fs, Ft, Fu, Fv, qn, qo, qp, bo, b3, i, g, qq, qr, qs, Fw, Fx int32
	var r, K, L, aE, Fy, p, hm, a6, Fz, FA, FB, FC, FD, FE, hn, FF int32
	var FG, qt, FH, qu, qv, FI, cz, FJ, ag, FK, qw, qx, a7, FL, FM, FN int32
	var FO, qy, qz, qA, qB, FP, FQ, qC, FR, qD, FS, FT, qE, qF, qG, bp int32
	var FU, qH, FV, qI, FW, FX, qJ, qK, ho, qL, qM, FY, FZ, F0, F1, F2 int32
	var F3, hp, F4, F5, d5, qN, F6, F7, ao, d6, d7, hq, F8, qO, F9, qP int32
	var Ga, Gb, a8, qQ, Gc, qR, Gd, qS, Ge, Gf, hr, Gg, qT, Gh, qU, Gi int32
	var Gj, bq, Gk, Gl, d8, hs, qV, qW, qX, qY, qZ, ht, q0, b4, Gm, Gn int32
	var br, q1, N, q2, q3, hu, q4, q5, q6, q7, q8, q9, ra, rb, hv, rc int32
	var rd, re, rf, rg, Go, Gp, rh, ri, d9, rj, Gq, hw, ea, rk, Gr, rl int32
	var hx, rm, rn, cA, Gs, Gt, Gu, Gv, hy, ro, rp, rq, Gw, Gx, Gy, eb int32
	var rr, ec, rs, hz, rt, ru, rv, hA, rw, cB, cC, cD, rx, ry, rz, hB int32
	var rA, rB, Gz, rC, rD, GA, ed, ee, GB, GC, ef, GD, GE, hC, rE, GF int32
	var GG, GH, hD, rF, rG, aF, s, ap, GI, rH, GJ, rI, GK, GL, rJ, rK int32
	var rL, rM, GM, rN, GN, rO, GO, GP, rP, rQ, rR, rS, eg, hE, GQ, GR int32
	var aq, GS, rT, GT, rU, GU, GV, a9, rV, GW, rW, GX, rX, GY, GZ, hF int32
	var G2, G3, hG, hH, rY, rZ, r0, r1, r2, r3, eh, b5, G6, G7, bs, r4 int32
	var bt, r5, r6, hI, r7, r8, r9, sa, sb, sc, hJ, sd, se, sf, G8, sg int32
	var G9, sh, Ha, Hb, si, sj, cE, sk, sl, Hc, Hd, sm, ei, cF, He, sn int32
	var Hf, so, Hg, Hh, aG, Hi, sp, Hj, sq, Hk, Hl, b6, sr, ss, st, hK int32
	var Hm, Hn, hL, cG, su, sv, hM, hN, hO, sw, sx, ej, ek, cH, Ho, Q int32
	var sy, sz, hP, sA, sB, hQ, el, Hp, Hq, Hr, Hs, sC, sD, sE, bu, sF int32
	var cI, Ht, Hu, ar, Hv, sG, Hw, sH, Hx, Hy, aH, Hz, sI, HA, sJ, HB int32
	var HC, b7, hR, sK, sL, HD, HE, hS, cJ, sM, sN, hT, hU, sO, sP, em int32
	var en, bv, HF, sQ, ba, HG, sR, sS, sT, sU, cK, hV, d, HH, HI, HJ int32
	var hW, HK, sV, sW, sX, sY, sZ, HL, HM, aI, hX, HN, HO, s0, s1, HP int32
	var HQ, cL, cM, s2, s3, hY, hZ, s4, s5, eo, ep, bw, cN, HR, aJ, h0 int32
	var s6, s7, s8, s9, ta, bx, cO, ah, HS, tb, HT, tc, HU, HV, td, te int32
	var tf, tg, HW, th, ti, tj, tk, tl, HX, HY, b8, tm, tn, to, HZ, H0 int32
	var eq, tp, h1, tq, bb, H1, tr, H2, ts, H3, H4, tt, tu, tv, tw, tx int32
	var ty, H5, H6, b9, cP, tz, er, tA, tB, tC, tD, H7, H8, bc, H9, Ia int32
	var cQ, cR, tE, tF, h2, h3, tG, tH, es, et, cS, by, O, tI, tJ, tK int32
	var cT, h4, Ib, Ic, aK, tL, Id, Ie, tM, If, Ig, cU, cV, tN, tO, h5 int32
	var h6, tP, tQ, eu, cW, bz, ev, Ih, as, h7, tR, tS, h8, tT, tU, Ii int32
	var Ij, Ik, Il, tV, h9, tW, tX, tY, Im, tZ, In, t0, Io, t1, t2, t3 int32
	var Ip, Iq, cX, t4, Ir, Is, ia, cY, t5, t6, ib, ic, id, t7, t8, ew int32
	var cZ, ex, It, q, ie, t9, ua, ey, Iu, Iv, ub, uc, ig, ud, ue, Iw int32
	var Ix, ca, uf, ih, ug, uh, ui, ez, Iy, Iz, aL, IA, IB, c0, IC, ID int32
	var ii, c1, uj, uk, ij, ik, ul, um, eA, bA, eB, IE, un, at, IF, uo int32
	var up, uq, ur, IG, IH, II, IJ, us, il, ut, uu, uv, uw, ux, uy, eC int32
	var IK, IL, aM, IM, IN, uz, uA, IO, IP, c2, c3, uB, uC, im, in, uD int32
	var uE, eD, bB, c4, eE, IQ, au, io, uF, uG, uH, uI, IR, IS, IT, IU int32
	var uJ, ip, uK, uL, uM, IV, uN, IW, uO, IX, IY, uP, uQ, IZ, uR, I0 int32
	var uS, I1, uT, uU, uV, uW, c5, iq, ir, R, U, V, I2, uX, I3, uY int32
	var I4, I5, uZ, ai, I6, u0, I7, u1, I8, I9, aj, u2, Ja, Jb, Jc, Jd int32
	var u3, is, u4, u5, u6, Je, Jf, Jg, Jh, c6, eF, Ji, Jj, it, c7, u7 int32
	var u8, iu, iv, iw, u9, va, eG, c8, eH, Jk, av, ix, vb, vc, c9, Jl int32
	var Jm, Jn, Jo, vd, iy, Jp, ve, Jq, vf, Jr, Js, Jt, Ju, vg, vh, vi int32
	var vj, vk, iz, Jv, vl, Jw, Jx, Jy, Jz, JA, JB, JC, JD, JE, JF, JG int32
	var eI, JH, vm, JI, vn, JJ, JK, eJ, vo, JL, JM, da, eK, iA, vp, vq int32
	var iB, eL, JN, JO, aN, vr, JP, vs, JQ, vt, JR, JS, bC, JT, JU, iC int32
	var db, vu, vv, iD, iE, vw, vx, eM, bd, eN, JV, vy, JW, bD, vz, bE int32
	var JX, vA, vB, vC, vD, vE, vF, vG, eO, eP, eQ, iF, JY, vH, JZ, vI int32
	var J0, J1, vJ, dc, vK, vL, ak, J2, vM, J3, vN, J4, J5, al, vO, J6 int32
	var J7, J8, J9, vP, iG, vQ, vR, vS, vT, Ka, vU, vV, Kb, Kc, bF, vW int32
	var Kd, Ke, aO, iH, vX, vY, iI, Kf, Kg, aP, eR, Kh, vZ, Ki, v0, Kj int32
	var Kk, bG, iJ, Kl, Km, iK, iL, v1, v2, v3, v4, cb, v5, eS, v6, v7 int32
	var Kn, dd, v8, Ko, v9, bH, wa, wb, iM, wc, wd, we, wf, wg, wh, wi int32
	var wj, wk, Kp, wl, Kq, wm, Kr, Ks, wn, iN, wo, wp, Kt, wq, wr, Ku int32
	var Kv, Kw, Kx, ws, wt, eT, wu, wv, ww, wx, aQ, wy, Ky, Kz, KA, wz int32
	var wA, wB, wC, iO, wD, wE, iP, KB, KC, KD, iQ, wF, wG, eU, eV, eW int32
	var eX, eY, eZ, e0, iR, iS, e1, e2, e3, e4, e5, e6, e7, e8, bI, bJ int32
	var bK, e9, fa, fb, fc, fd, fe, ff, fg, wH, wI, wJ, wK, wL, iT, cc int32
	var cd, wM, wN, wO, wP, wQ, wR, wS, wT, wU, wV, de, df, dg, dh, di int32
	var dj, wW, wX, wY, fh, wZ, w0, w1, iU, w2, w3, w4, w5, fi, fj, w6 int32
	var w7, w8, w9, xa, xb, iV, iW, iX, iY, iZ, i0, fk, fl, fm, fn, fo int32
	var fp, fq, xc, i1, xd, xe, xf, xg, xh, xi, xj, xk, xl, xm, xn, xo int32
	var xp, xq, xr, xs, xt, xu, xv, fr, fs, ft, fu, fv, xw, xx, xy, xz int32
	var xA, xB, i2, i3, i4, i5, i6, i7, i8, xC, xD, xE, xF, xG, xH, xI int32
	var xJ, xK, i9, ja, jb, jc, xL, xM, xN, KE, KF, KG, KH, KI, xO, xP int32
	var xQ, xR, xS, jd, je, jf, jg, jh, fw, fx, ji, xT, xU, fy, fz, fA int32
	var fB, fC, fD, xV, xW, xX, xY, xZ, x0, x1, x2, x3, x4, x5, x6, x7 int32
	var x8, x9, ya, jj, yb, KJ, KK, fE, KL, KM, be, KN, KO, jk, dk, yc int32
	var yd, jl, jm, ye, yf, fF, fG, bL, KP, yg, aw, KQ, yh, yi, KR, KS int32
	var KT, KU, yj, yk, dl, yl, ym, yn, jn, KV, yo, KW, KX, KY, KZ, K0 int32
	var K1, K2, K3, K4, K5, K6, dm, jo, K7, yp, K8, K9, La, Lb, Lc, Ld int32
	var Le, Lf, Lg, Lh, Li, fH, aR, Lj, yq, Lk, yr, Ll, Lm, W, jp, Ln int32
	var ys, Lo, Lp, Lq, Lr, Ls, Lt, Lu, Lv, Lw, Lx, Ly, fI, yt, yu, jq int32
	var yv, Lz, LA, yw, LB, LC, yx, yy, yz, yA, yB, bM, yC, yD, jr, yE int32
	var yF, dn, LD, LE, bf, bg, LF, LG, js, do, yG, yH, jt, ju, yI, yJ int32
	var fJ, fK, bh, LH, yK, LI, bN, yL, dp, LJ, yM, yN, yO, yP, yQ, bO int32
	var jv, LK, bi, jw, bP, yR, LL, LM, LN, yS, dq, yT, yU, dr, LO, LP int32
	var yV, yW, yX, yY, fL, fM, jx, jy, fN, fO, fP, fQ, fR, fS, fT, yZ int32
	var y0, y1, y2, y3, y4, y5, jz, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int32
	var f3, f4, f5, y6, y7, y8, y9, za, zb, zc, zd, ze, zf, zg, zh, zi int32
	var S, zj, zk, zl, jA, jB, jC, jD, jE, jF, jG, jH, zm, zn, f6, f7 int32
	var jI, zo, zp, zq, zr, zs, zt, zu, zv, zw, zx, f8, f9, ga, gb, jJ int32
	var zy, zz, zA, zB, zC, zD, bQ, bR, bS, bT, bU, bV, bW, jK, jL, jM int32
	var jN, jO, jP, jQ, jR, zE, zF, zG, zH, zI, zJ, zK, zL, zM, aS, ax int32
	var zN, LQ, jS, gc, LR, LS, ce, LT, LU, zO, zP, cf, cg, ch, zQ, zR int32
	var gd, jT, jU, jV, zS, zT, LV, LW, LX, LY, LZ, zU, ge, aT, aU, aV int32
	var zV, zW, zX, zY, jW, jX, jY, jZ, j0, j1, j2, j3, j4, zZ, z0, z1 int32
	var z2, z3, z4, z5, z6, z7, z8, z9, Aa, Ab, ac, ad, X, Y, Z, Ac int32
	var Ad, Ae, Af, Ag, Ah, j5, j6, j7, j8, j9, ka, kb, Ai, kc, kd, ke int32
	var kf, kg, kh, ki, kj, kk, ay, t, u, v, j, k, l, w, x, y int32
	var z, A, B, C, D, E, F, G, H, I, n, o, gf, Aj, Ak, Al int32
	var Am, gg, An, Ao, Ap, Aq, Ar, As, At, Au, Av, Aw, Ax, Ay, ds, gh int32
	var gi, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, Az, AA, AB int32
	var AC, AD, AE, AF, AG, AH, AI, AJ, AK, AL, AM, AN, AO, AP, AQ, AR int32
	var AS, AT, AU, AV, AW, AX, AY, AZ, A0, A1, A2 int32
	_, _, _, _, _, _, _ = Dc, Df, Ft, Gv, Gy, KI, LZ
	kl = 0
	A3 = m.G0
	b = A3 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kl
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < km {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = km + 1
dI:
	kn = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < kn {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = kn + 1
dJ:
	ko = *(*int32)(unsafe.Add(a, uint32(l14)))
	if 1073741823 < ko {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(l14))) = ko + 1
dK:
	A4 = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[250])))
	A5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kq = *(*int32)(unsafe.Add(a, uint32(A5)+76))
	if kq == 0 {
		goto dL
	}
	A6 = m.T0[kq].(func(*base.Module, int32, int32, int32) int32)(m, l0, kp, l1)
	a = m.M
	kr = A6
dM:
	ks = 0
	if ks <= kr {
		goto dN
	}
	ac = 1121
	ad = ks
c:
	X = ac
	Y = ad
	Z = 0
b:
	Ac = 0
	Ad = l14
	Ae = X
	Af = Y
	Ag = Z
dO:
	Ah = 0
	j5 = Ah
	j6 = Ac
	j7 = Ah
	j8 = Ad
	j9 = Ae
	ka = Af
	kb = Ag
aJ:
	Ai = 0
	kc = Ai
	kd = j5
	ke = j6
	kf = j7
	kg = j8
	kh = j9
	ki = Ai
	kj = ka
	kk = kb
aK:
	ay = 0
	t = kc
	u = l4
	v = l5
	j = kd
	k = ke
	l = kf
	w = kg
	x = ay
	y = ay
	z = ay
	A = ay
	B = ay
	C = ay
	D = ay
	E = ay
	F = ay
	G = kh
	H = ay
	I = ki
	n = kj
	o = kk
a:
	gf = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if gf == 0 {
		goto y
	}
	Aj = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < Aj {
		goto y
	}
	Ak = Aj + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = Ak
	if Ak != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
y:
	if j == 0 {
		goto z
	}
	Al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Al {
		goto z
	}
	Am = Al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Am
	if Am != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	gg = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if gg == 0 {
		goto A
	}
	An = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < An {
		goto A
	}
	Ao = An + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = Ao
	if Ao != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
A:
	if l == 0 {
		goto B
	}
	Ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Ap {
		goto B
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Aq
	if Aq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if k == 0 {
		goto C
	}
	Ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Ar {
		goto C
	}
	As = Ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = As
	if As != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	if o == 0 {
		goto D
	}
	At = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < At {
		goto D
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Au
	if Au != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	if n == 0 {
		goto E
	}
	Av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Av {
		goto E
	}
	Aw = Av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Aw
	if Aw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	Ax = m.G1
	Fn6255(m, Ax+62928, G, Ax+2714)
	a = m.M
	Ay = 0
	ds = t
	gh = u
	gi = v
	dt = w
	du = x
	dv = y
	dw = z
	dx = A
	dy = B
	dz = C
	dA = D
	dB = E
	dC = F
	dD = H
	dE = I
dP:
	if dD == 0 {
		goto F
	}
	Az = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < Az {
		goto F
	}
	AA = Az + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = AA
	if AA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
F:
	if dC == 0 {
		goto G
	}
	AB = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < AB {
		goto G
	}
	AC = AB + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = AC
	if AC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
G:
	if dB == 0 {
		goto H
	}
	AD = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < AD {
		goto H
	}
	AE = AD + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = AE
	if AE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
H:
	if dA == 0 {
		goto I
	}
	AF = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < AF {
		goto I
	}
	AG = AF + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = AG
	if AG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
I:
	if dz == 0 {
		goto J
	}
	AH = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < AH {
		goto J
	}
	AI = AH + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = AI
	if AI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
J:
	if dy == 0 {
		goto K
	}
	AJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < AJ {
		goto K
	}
	AK = AJ + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = AK
	if AK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
K:
	if dx == 0 {
		goto L
	}
	AL = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < AL {
		goto L
	}
	AM = AL + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = AM
	if AM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
L:
	if dw == 0 {
		goto M
	}
	AN = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < AN {
		goto M
	}
	AO = AN + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = AO
	if AO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
M:
	if dv == 0 {
		goto N
	}
	AP = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < AP {
		goto N
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = AQ
	if AQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
N:
	if du == 0 {
		goto O
	}
	AR = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < AR {
		goto O
	}
	AS = AR + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = AS
	if AS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
O:
	if dE == 0 {
		goto P
	}
	AT = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < AT {
		goto P
	}
	AU = AT + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = AU
	if AU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
P:
	if ds == 0 {
		goto Q
	}
	AV = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < AV {
		goto Q
	}
	AW = AV + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = AW
	if AW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
Q:
	AX = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < AX {
		goto aL
	}
	AY = AX + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = AY
	if AY != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
aL:
	AZ = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < AZ {
		goto aM
	}
	A0 = AZ + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = A0
	if A0 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
aM:
	if dt == 0 {
		goto R
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < A1 {
		goto R
	}
	A2 = A1 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = A2
	if A2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
R:
	m.G0 = b + 176
	return Ay
dL:
	A7 = m.Env.PyObject_SetAttr(m, l0, kp, l1)
	a = m.M
	kr = A7
	goto dM
dN:
	A8 = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[251])))
	A9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(A9)+76))
	if ku == 0 {
		goto dQ
	}
	Ba = m.T0[ku].(func(*base.Module, int32, int32, int32) int32)(m, l0, kt, l2)
	a = m.M
	kv = Ba
dR:
	kw = 0
	if kw <= kv {
		goto dS
	}
	ac = 1122
	ad = kw
	goto c
dQ:
	Bb = m.Env.PyObject_SetAttr(m, l0, kt, l2)
	a = m.M
	kv = Bb
	goto dR
dS:
	Bc = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[252])))
	Bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ky = *(*int32)(unsafe.Add(a, uint32(Bd)+76))
	if ky == 0 {
		goto dT
	}
	Be = m.T0[ky].(func(*base.Module, int32, int32, int32) int32)(m, l0, kx, l29)
	a = m.M
	kz = Be
dU:
	kA = 0
	if kA <= kz {
		goto dV
	}
	ac = 1123
	ad = kA
	goto c
dT:
	Bf = m.Env.PyObject_SetAttr(m, l0, kx, l29)
	a = m.M
	kz = Bf
	goto dU
dV:
	Bg = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[253])))
	Bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(Bh)+76))
	if kC == 0 {
		goto dW
	}
	Bi = m.T0[kC].(func(*base.Module, int32, int32, int32) int32)(m, l0, kB, l8)
	a = m.M
	kD = Bi
dX:
	kE = 0
	if kE <= kD {
		goto dY
	}
	ac = 1124
	ad = kE
	goto c
dW:
	Bj = m.Env.PyObject_SetAttr(m, l0, kB, l8)
	a = m.M
	kD = Bj
	goto dX
dY:
	Bk = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[254])))
	Bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(Bl)+76))
	if kG == 0 {
		goto dZ
	}
	Bm = m.T0[kG].(func(*base.Module, int32, int32, int32) int32)(m, l0, kF, l10)
	a = m.M
	kH = Bm
d0:
	kI = 0
	if kI <= kH {
		goto d1
	}
	ac = 1125
	ad = kI
	goto c
dZ:
	Bn = m.Env.PyObject_SetAttr(m, l0, kF, l10)
	a = m.M
	kH = Bn
	goto d0
d1:
	Bo = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[255])))
	Bp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(Bp)+76))
	if kK == 0 {
		goto d2
	}
	Bq = m.T0[kK].(func(*base.Module, int32, int32, int32) int32)(m, l0, kJ, l12)
	a = m.M
	kL = Bq
d3:
	kM = 0
	if kM <= kL {
		goto d4
	}
	ac = 1126
	ad = kM
	goto c
d2:
	Br = m.Env.PyObject_SetAttr(m, l0, kJ, l12)
	a = m.M
	kL = Br
	goto d3
d4:
	Bs = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[256])))
	Bt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(Bt)+76))
	if kO == 0 {
		goto d5
	}
	Bu = m.T0[kO].(func(*base.Module, int32, int32, int32) int32)(m, l0, kN, l15)
	a = m.M
	kP = Bu
d6:
	kQ = 0
	if kQ <= kP {
		goto d7
	}
	ac = 1127
	ad = kQ
	goto c
d5:
	Bv = m.Env.PyObject_SetAttr(m, l0, kN, l15)
	a = m.M
	kP = Bv
	goto d6
d7:
	Bw = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[257])))
	Bx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(Bx)+76))
	if kS == 0 {
		goto d8
	}
	By = m.T0[kS].(func(*base.Module, int32, int32, int32) int32)(m, l0, kR, l16)
	a = m.M
	kT = By
d9:
	kU = 0
	if kU <= kT {
		goto ea
	}
	ac = 1128
	ad = kU
	goto c
d8:
	Bz = m.Env.PyObject_SetAttr(m, l0, kR, l16)
	a = m.M
	kT = Bz
	goto d9
ea:
	BA = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[258])))
	BB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kW = *(*int32)(unsafe.Add(a, uint32(BB)+76))
	if kW == 0 {
		goto eb
	}
	BC = m.T0[kW].(func(*base.Module, int32, int32, int32) int32)(m, l0, kV, l17)
	a = m.M
	kX = BC
ec:
	kY = 0
	if kY <= kX {
		goto ed
	}
	ac = 1129
	ad = kY
	goto c
eb:
	BD = m.Env.PyObject_SetAttr(m, l0, kV, l17)
	a = m.M
	kX = BD
	goto ec
ed:
	BE = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[259])))
	BF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k0 = *(*int32)(unsafe.Add(a, uint32(BF)+76))
	if k0 == 0 {
		goto ee
	}
	BG = m.T0[k0].(func(*base.Module, int32, int32, int32) int32)(m, l0, kZ, l18)
	a = m.M
	k1 = BG
ef:
	k2 = 0
	if k2 <= k1 {
		goto eg
	}
	ac = 1130
	ad = k2
	goto c
ee:
	BH = m.Env.PyObject_SetAttr(m, l0, kZ, l18)
	a = m.M
	k1 = BH
	goto ef
eg:
	BI = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[260])))
	BJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(BJ)+76))
	if k4 == 0 {
		goto eh
	}
	BK = m.T0[k4].(func(*base.Module, int32, int32, int32) int32)(m, l0, k3, l19)
	a = m.M
	k5 = BK
ei:
	k6 = 0
	if k6 <= k5 {
		goto ej
	}
	ac = 1131
	ad = k6
	goto c
eh:
	BL = m.Env.PyObject_SetAttr(m, l0, k3, l19)
	a = m.M
	k5 = BL
	goto ei
ej:
	BM = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[261])))
	BN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(BN)+76))
	if k8 == 0 {
		goto ek
	}
	BO = m.T0[k8].(func(*base.Module, int32, int32, int32) int32)(m, l0, k7, l20)
	a = m.M
	k9 = BO
el:
	la = 0
	if la <= k9 {
		goto em
	}
	ac = 1132
	ad = la
	goto c
ek:
	BP = m.Env.PyObject_SetAttr(m, l0, k7, l20)
	a = m.M
	k9 = BP
	goto el
em:
	BQ = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[262])))
	BR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lc = *(*int32)(unsafe.Add(a, uint32(BR)+76))
	if lc == 0 {
		goto en
	}
	BS = m.T0[lc].(func(*base.Module, int32, int32, int32) int32)(m, l0, lb, l21)
	a = m.M
	ld = BS
eo:
	le = 0
	if le <= ld {
		goto ep
	}
	X = 1133
	Y = 0
	Z = le
	goto b
en:
	BT = m.Env.PyObject_SetAttr(m, l0, lb, l21)
	a = m.M
	ld = BT
	goto eo
ep:
	BU = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[263])))
	BV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lg = *(*int32)(unsafe.Add(a, uint32(BV)+76))
	if lg == 0 {
		goto eq
	}
	BW = m.T0[lg].(func(*base.Module, int32, int32, int32) int32)(m, l0, lf, l22)
	a = m.M
	lh = BW
er:
	li = 0
	if li <= lh {
		goto es
	}
	X = 1134
	Y = 0
	Z = li
	goto b
eq:
	BX = m.Env.PyObject_SetAttr(m, l0, lf, l22)
	a = m.M
	lh = BX
	goto er
es:
	BY = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[264])))
	BZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(BZ)+76))
	if lk == 0 {
		goto et
	}
	B0 = m.T0[lk].(func(*base.Module, int32, int32, int32) int32)(m, l0, lj, l23)
	a = m.M
	ll = B0
eu:
	lm = 0
	if lm <= ll {
		goto ev
	}
	X = 1135
	Y = 0
	Z = lm
	goto b
et:
	B1 = m.Env.PyObject_SetAttr(m, l0, lj, l23)
	a = m.M
	ll = B1
	goto eu
ev:
	B2 = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[265])))
	B3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lo = *(*int32)(unsafe.Add(a, uint32(B3)+76))
	if lo == 0 {
		goto ew
	}
	B4 = m.T0[lo].(func(*base.Module, int32, int32, int32) int32)(m, l0, ln, l24)
	a = m.M
	lp = B4
ex:
	lq = 0
	if lq <= lp {
		goto ey
	}
	X = 1136
	Y = 0
	Z = lq
	goto b
ew:
	B5 = m.Env.PyObject_SetAttr(m, l0, ln, l24)
	a = m.M
	lp = B5
	goto ex
ey:
	B6 = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[266])))
	B7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ls = *(*int32)(unsafe.Add(a, uint32(B7)+76))
	if ls == 0 {
		goto ez
	}
	B8 = m.T0[ls].(func(*base.Module, int32, int32, int32) int32)(m, l0, lr, l25)
	a = m.M
	lt = B8
eA:
	lu = 0
	if lu <= lt {
		goto eB
	}
	X = 1137
	Y = 0
	Z = lu
	goto b
ez:
	B9 = m.Env.PyObject_SetAttr(m, l0, lr, l25)
	a = m.M
	lt = B9
	goto eA
eB:
	Ca = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[267])))
	Cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(Cb)+76))
	if lw == 0 {
		goto eC
	}
	Cc = m.T0[lw].(func(*base.Module, int32, int32, int32) int32)(m, l0, lv, l26)
	a = m.M
	lx = Cc
eD:
	ly = 0
	if ly <= lx {
		goto eE
	}
	X = 1138
	Y = 0
	Z = ly
	goto b
eC:
	Cd = m.Env.PyObject_SetAttr(m, l0, lv, l26)
	a = m.M
	lx = Cd
	goto eD
eE:
	Ce = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[268])))
	Cf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lA = *(*int32)(unsafe.Add(a, uint32(Cf)+76))
	if lA == 0 {
		goto eF
	}
	Cg = m.T0[lA].(func(*base.Module, int32, int32, int32) int32)(m, l0, lz, l27)
	a = m.M
	lB = Cg
eG:
	lC = 0
	if lC <= lB {
		goto eH
	}
	X = 1139
	Y = 0
	Z = lC
	goto b
eF:
	Ch = m.Env.PyObject_SetAttr(m, l0, lz, l27)
	a = m.M
	lB = Ch
	goto eG
eH:
	Ci = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[269])))
	Cj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(Cj)+76))
	if lE == 0 {
		goto eI
	}
	Ck = m.T0[lE].(func(*base.Module, int32, int32, int32) int32)(m, l0, lD, l28)
	a = m.M
	lF = Ck
eJ:
	gj = 0
	if gj <= lF {
		goto eK
	}
	X = 1140
	Y = 0
	Z = gj
	goto b
eI:
	Cl = m.Env.PyObject_SetAttr(m, l0, lD, l28)
	a = m.M
	lF = Cl
	goto eJ
eK:
	Cm = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[270])))
	az = Fn6228(m, Cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = az
	lG = 1141
	if az == 0 {
		X = lG
		Y = 0
		Z = gj
		goto b
	}
	Co = *(*int32)(unsafe.Add(a, uint32(az)+4))
	Cp = m.G32
	if Co == Cp {
		goto eL
	}
	lL = -2147483647
	lM = b + 132
	ci = az
	gl = 0
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l30
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gl
	Cq = Fn6235(m, ci, lM, lL, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Cq
	Fn6160(m, gl)
	a = m.M
	lN = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < lN {
		goto aN
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = lO
	if lO != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aN:
	lP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = lP
	dG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dG != 0 {
		goto eN
	}
	dH = 0
	zZ = dH
	z0 = dH
	z1 = lG
	z2 = lP
	z3 = dH
	z4 = dH
eO:
	z5 = 0
	z6 = zZ
	z7 = z0
	z8 = z1
	z9 = z2
	Aa = z3
	Ab = z4
eP:
	kc = 0
	kd = z5
	ke = z6
	kf = z7
	kg = l14
	kh = z8
	ki = z9
	kj = Aa
	kk = Ab
	goto aK
eL:
	dF = *(*int32)(unsafe.Add(a, uint32(az)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(az)+12))
	lH = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < lH {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(gk))) = lH + 1
eQ:
	lI = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < lI {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = lI + 1
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dF
	lJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lJ {
		goto aO
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lK
	if lK != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aO:
	lL = 2
	lM = b + 128
	ci = dF
	gl = gk
	goto eM
eN:
	lQ = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < lQ {
		goto aP
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = lR
	if lR != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
aP:
	lS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lS
	Cr = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[271])))
	Cs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lU = *(*int32)(unsafe.Add(a, uint32(Cs)+76))
	if lU == lS {
		goto eS
	}
	Ct = m.T0[lU].(func(*base.Module, int32, int32, int32) int32)(m, l0, lT, l30)
	a = m.M
	lV = Ct
eT:
	lW = 0
	if lW <= lV {
		goto eU
	}
	X = 1142
	Y = 0
	Z = lW
	goto b
eS:
	Cu = m.Env.PyObject_SetAttr(m, l0, lT, l30)
	a = m.M
	lV = Cu
	goto eT
eU:
	Cv = m.G26
	if l6 == Cv {
		goto aQ
	}
	Cw = m.G14
	if l6 == Cw {
		goto aQ
	}
	Cx = m.G5
	if l6 != Cx {
		goto eV
	}
aQ:
	Cy = m.G26
	lZ = base.B2i32(l6 == Cy)
eW:
	if lZ == 0 {
		goto eX
	}
	ma = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < ma {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = ma + 1
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l6
	gn = l6
eZ:
	CA = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[272])))
	CB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mf = *(*int32)(unsafe.Add(a, uint32(CB)+76))
	if mf == 0 {
		goto e0
	}
	CC = m.T0[mf].(func(*base.Module, int32, int32, int32) int32)(m, l0, me, gn)
	a = m.M
	mg = CC
e1:
	mh = 0
	if mg < mh {
		j4 = mh
		goto S
	}
	gp = *(*int32)(unsafe.Add(a, uint32(b)+172))
	mi = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < mi {
		goto aR
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = mj
	if mj != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	CE = m.G26
	if l11 == CE {
		goto aS
	}
	CF = m.G14
	if l11 == CF {
		goto aS
	}
	CG = m.G5
	if l11 != CG {
		goto e2
	}
aS:
	CH = m.G26
	mm = base.B2i32(l11 == CH)
e3:
	if mm == 0 {
		goto e4
	}
	mn = *(*int32)(unsafe.Add(a, uint32(l11)))
	if 1073741823 < mn {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(l11))) = mn + 1
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l11
	gq = l11
e6:
	CJ = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(CJ)+uint32(_consts[273])))
	CK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ms = *(*int32)(unsafe.Add(a, uint32(CK)+76))
	if ms == 0 {
		goto e7
	}
	CL = m.T0[ms].(func(*base.Module, int32, int32, int32) int32)(m, l0, mr, gq)
	a = m.M
	mt = CL
e8:
	mu = 0
	if mt < mu {
		j3 = mu
		goto T
	}
	gr = *(*int32)(unsafe.Add(a, uint32(b)+172))
	mv = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < mv {
		goto aT
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = mw
	if mw != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
aT:
	mx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = mx
	CN = m.G5
	if l13 != CN {
		goto e9
	}
	my = 1145
	CO = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[274])))
	aY = Fn6228(m, CP)
	a = m.M
	if aY == 0 {
		zW = mx
		zX = l14
		zY = my
		goto aU
	}
	CQ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	CR = m.G32
	if CQ == CR {
		goto fa
	}
	mD = -2147483647
	mE = b + 132
	cj = aY
	gu = 0
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gu
	gv = Fn6235(m, cj, mE, mD, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gv
	Fn6160(m, gu)
	a = m.M
	mF = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < mF {
		goto aV
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = mG
	if mG != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aV:
	if gv == 0 {
		ge = my
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ck = gv
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ck
	CS = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(CS)+uint32(_consts[275])))
	CT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mJ = *(*int32)(unsafe.Add(a, uint32(CT)+76))
	if mJ == 0 {
		goto fc
	}
	CU = m.T0[mJ].(func(*base.Module, int32, int32, int32) int32)(m, l0, mI, ck)
	a = m.M
	mK = CU
fd:
	mL = 0
	if mL <= mK {
		goto fe
	}
	aT = mL
	aU = l14
	aV = 1145
d:
	zV = 0
	Ac = aT
	Ad = aU
	Ae = aV
	Af = zV
	Ag = zV
	goto dO
S:
	X = 1143
	Y = 0
	Z = j4
	goto b
eV:
	lX = 0
	lY = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	if lY < lX {
		j4 = lX
		goto S
	}
	lZ = lY
	goto eW
eX:
	gm = 0
	aW = m.Env.PyList_New(m, gm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aW
	if aW == gm {
		j4 = gm
		goto S
	}
	mb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < mb {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = mb + 1
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aW
	mc = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < mc {
		goto aX
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = md
	if md != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	Cz = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gn = Cz
	goto eZ
e0:
	CD = m.Env.PyObject_SetAttr(m, l0, me, gn)
	a = m.M
	mg = CD
	goto e1
T:
	X = 1144
	Y = 0
	Z = j3
	goto b
e2:
	mk = 0
	ml = m.Env.PyObject_IsTrue(m, l11)
	a = m.M
	if ml < mk {
		j3 = mk
		goto T
	}
	mm = ml
	goto e3
e4:
	aX = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aX
	if aX == 0 {
		j3 = 0
		goto T
	}
	mo = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < mo {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = mo + 1
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aX
	mp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < mp {
		goto aY
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = mq
	if mq != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	CI = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gq = CI
	goto e6
e7:
	CM = m.Env.PyObject_SetAttr(m, l0, mr, gq)
	a = m.M
	mt = CM
	goto e8
U:
	j5 = jX
	j6 = jY
	j7 = 0
	j8 = jZ
	j9 = j0
	ka = j1
	kb = j2
	goto aJ
aU:
	jW = 0
	jX = zW
	jY = jW
	jZ = zX
	j0 = zY
	j1 = jW
	j2 = jW
	goto U
n:
	aT = 0
	aU = l14
	aV = ge
	goto d
e9:
	mH = *(*int32)(unsafe.Add(a, uint32(l13)))
	if 1073741823 < mH {
		ck = l13
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l13))) = mH + 1
	ck = l13
	goto aW
fa:
	gs = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	mz = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < mz {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = mz + 1
fh:
	mA = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < mA {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = mA + 1
fi:
	mB = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mB {
		goto aZ
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = mC
	if mC != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aZ:
	mD = 2
	mE = b + 128
	cj = gs
	gu = gt
	goto fb
fc:
	CV = m.Env.PyObject_SetAttr(m, l0, mI, ck)
	a = m.M
	mK = CV
	goto fd
fe:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	mM = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < mM {
		goto a0
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = mN
	if mN != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	CW = m.G26
	if l3 == CW {
		goto a1
	}
	CX = m.G14
	if l3 == CX {
		goto a1
	}
	CY = m.G5
	if l3 != CY {
		goto fj
	}
a1:
	CZ = m.G26
	mQ = base.B2i32(l3 == CZ)
fk:
	if mQ == 0 {
		goto fl
	}
	mR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < mR {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = mR + 1
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l3
	ae = l3
fn:
	m4 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	C5 = m.G13
	if m4 == C5 {
		goto fo
	}
	C6 = m.G11
	if m4 != C6 {
		goto fp
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if m5 != 3 {
		cn = m5
		goto a2
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(m6)))
	m7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < m7 {
		gA = m6
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = m7 + 1
	C7 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	gA = C7
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cm
	dI = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	m8 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < m8 {
		m9 = gA
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = m8 + 1
	C8 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	m9 = C8
fr:
	gB = *(*int32)(unsafe.Add(a, uint32(m9)+8))
	na = *(*int32)(unsafe.Add(a, uint32(gB)))
	if na <= 1073741823 {
		gE = gB
		ni = dI
		nj = cm
		nk = na
		goto a3
	}
	gF = gB
	gG = dI
	gH = cm
a4:
	gI = *(*int32)(unsafe.Add(a, uint32(b)+172))
	nl = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < nl {
		goto a5
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = nm
	if nm != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	am = gF
	aA = gG
	a1 = gH
V:
	Dm = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[276])))
	Dn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nu = *(*int32)(unsafe.Add(a, uint32(Dn)+76))
	if nu == 0 {
		goto fs
	}
	Do = m.T0[nu].(func(*base.Module, int32, int32, int32) int32)(m, l0, nt, a1)
	a = m.M
	nv = Do
ft:
	nw = 0
	nx = 1146
	if nv < nw {
		zR = nw
		goto a6
	}
	ny = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ny {
		goto a7
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = nz
	if nz != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a7:
	nA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = nA
	Dq = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[277])))
	Dr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nC = *(*int32)(unsafe.Add(a, uint32(Dr)+76))
	if nC == nA {
		goto fu
	}
	Ds = m.T0[nC].(func(*base.Module, int32, int32, int32) int32)(m, l0, nB, aA)
	a = m.M
	nD = Ds
fv:
	nE = 0
	if nD < nE {
		zR = nE
		goto a6
	}
	nF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < nF {
		goto a8
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = nG
	if nG != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a8:
	Du = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[278])))
	Dv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(Dv)+76))
	if nI == 0 {
		goto fw
	}
	Dw = m.T0[nI].(func(*base.Module, int32, int32, int32) int32)(m, l0, nH, am)
	a = m.M
	nJ = Dw
fx:
	nK = 0
	if nK <= nJ {
		goto fy
	}
	gM = 0
	zZ = gM
	z0 = am
	z1 = nx
	z2 = nK
	z3 = gM
	z4 = gM
	goto eO
fj:
	mO = 0
	mP = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if mO <= mP {
		mQ = mP
		goto fk
	}
	aT = mO
	aU = l14
	aV = 1147
	goto d
fl:
	mS = 1147
	C0 = m.G1
	C1 = *(*int32)(unsafe.Add(a, uint32(C0)+uint32(_consts[279])))
	aZ = Fn6228(m, C1)
	a = m.M
	if aZ == 0 {
		ge = mS
		goto n
	}
	C2 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	C3 = m.G32
	if C2 == C3 {
		goto fz
	}
	mX = -2147483647
	gz = 0
	cl = aZ
	mY = b + 132
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gz
	a0 = Fn6235(m, cl, mY, mX, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a0
	Fn6160(m, gz)
	a = m.M
	mZ = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < mZ {
		goto a9
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = m0
	if m0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
a9:
	if a0 == 0 {
		ge = mS
		goto n
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < m1 {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = m1 + 1
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a0
	m2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < m2 {
		goto ba
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = m3
	if m3 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	C4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ae = C4
	goto fn
fz:
	gx = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	mT = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < mT {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(gy))) = mT + 1
fC:
	mU = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < mU {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = mU + 1
fD:
	mV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mV {
		goto bb
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mW
	if mW != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bb:
	mX = 2
	gz = gy
	cl = gx
	mY = b + 128
	goto fA
W:
	zS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < zS {
		goto bc
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = zT
	if zT != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bc:
	LV = Fn6738(m)
	a = m.M
	if LV != 0 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jU
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jV
	LW = m.G1
	LX = m.G34
	LY = *(*int32)(unsafe.Add(a, uint32(LX)))
	LZ = m.Env.PyErr_Format(m, LY, LW+55209, b+96)
	a = m.M
fE:
	zU = 0
	jX = jT
	jY = 0
	jZ = l14
	j0 = gJ
	j1 = zU
	j2 = zU
	goto U
fp:
	gJ = 1146
	T = m.Env.PyObject_GetIter(m, ae)
	a = m.M
	if T == 0 {
		ge = gJ
		goto n
	}
	gK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	nn = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < nn {
		goto bd
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = no
	if no != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
bd:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gL
	Dg = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(Dg)+112))
	cp = m.T0[dK].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cp
	Dh = m.G1
	if cp != 0 {
		goto fF
	}
	jT = gL
	jU = 0
	jV = Dh + 29040
	goto W
a3:
	*(*int32)(unsafe.Add(a, uint32(gE))) = nk + 1
	gF = gE
	gG = ni
	gH = nj
	goto a4
fG:
	co = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = co
	nf = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < nf {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = nf + 1
fH:
	dJ = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ng = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < ng {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ng + 1
fI:
	gD = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	nh = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741824 <= nh {
		gF = gD
		gG = dJ
		gH = co
		goto a4
	}
	gE = gD
	ni = dJ
	nj = co
	nk = nh
	goto a3
a2:
	if cn < 4 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	C9 = m.G1
	Da = m.G34
	Db = *(*int32)(unsafe.Add(a, uint32(Da)))
	Dc = m.Env.PyErr_Format(m, Db, C9+106128, b+64)
	a = m.M
	aT = 0
	aU = l14
	aV = 1146
	goto d
fo:
	nb = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if nb == 3 {
		goto fG
	}
	cn = nb
	goto a2
fJ:
	gC = 0
	nc = 1146
	if cn < gC {
		aT = gC
		aU = l14
		aV = nc
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cn
	nd = m.G1
	if cn == 1 {
		goto fK
	}
	ne = 29040
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nd + ne
	Dd = m.G34
	De = *(*int32)(unsafe.Add(a, uint32(Dd)))
	Df = m.Env.PyErr_Format(m, De, nd+55209, b+80)
	a = m.M
	aT = gC
	aU = l14
	aV = nc
	goto d
fK:
	ne = 106664
	goto fL
fF:
	Di = m.G1
	bX = m.T0[dK].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	if bX == 0 {
		jT = gL
		jU = 1
		jV = Di + 106664
		goto W
	}
	Dj = m.G1
	cq = m.T0[dK].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	if cq == 0 {
		jT = bX
		jU = 2
		jV = Dj + 29040
		goto W
	}
	np = 0
	Dk = m.T0[dK].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	Dl = Fn6741(m, Dk, 3)
	a = m.M
	if !(np <= Dl) {
		nq = 0
		z5 = bX
		z6 = T
		z7 = cq
		z8 = gJ
		z9 = np
		Aa = nq
		Ab = nq
		goto eP
	}
	nr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < nr {
		am = cq
		aA = bX
		a1 = cp
		goto V
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ns
	if ns != 0 {
		am = cq
		aA = bX
		a1 = cp
		goto V
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	am = cq
	aA = bX
	a1 = cp
	goto V
fs:
	Dp = m.Env.PyObject_SetAttr(m, l0, nt, a1)
	a = m.M
	nv = Dp
	goto ft
a6:
	gd = 0
	kc = zR
	kd = aA
	ke = gd
	kf = am
	kg = l14
	kh = nx
	ki = gd
	kj = gd
	kk = gd
	goto aK
fu:
	Dt = m.Env.PyObject_SetAttr(m, l0, nB, aA)
	a = m.M
	nD = Dt
	goto fv
fw:
	Dx = m.Env.PyObject_SetAttr(m, l0, nH, am)
	a = m.M
	nJ = Dx
	goto fx
fy:
	nL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < nL {
		goto be
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = nM
	if nM != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
be:
	Dy = m.G5
	if l14 != Dy {
		e = l14
		goto bf
	}
	gN = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gN
	Dz = m.G5
	if gN != 0 {
		goto fM
	}
	aT = 0
	aU = Dz
	aV = 1150
	goto d
bf:
	bY = 0
	nS = m.Env.PySet_New(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = nS
	if nS == bY {
		cf = bY
		cg = bY
		ch = bY
		goto j
	}
	nT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	DJ = m.G11
	if nT == DJ {
		goto fN
	}
	DK = m.G13
	if nT != DK {
		goto fO
	}
fN:
	nU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nU {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = nU + 1
fP:
	nV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nV
	aa = e
	gQ = nV
fQ:
	nX = b + 132
	an = b + 116
	cr = b + 112 | 4
	bZ = 0
X:
	if gQ != 0 {
		goto fR
	}
	DM = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	DN = m.G11
	nY = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if DM != DN {
		goto fS
	}
	if nY <= dN {
		goto o
	}
	DO = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(DO+dN<<2)))
	nZ = *(*int32)(unsafe.Add(a, uint32(gR)))
	if nZ < 1073741824 {
		n1 = nZ
		gT = gR
		goto bg
	}
	gU = gR
bh:
	DP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = DP + 1
	ax = gU
fT:
	Fn6160(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ax
	zN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < zN {
		jS = ax
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = zN + 1
	LQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	jS = LQ
fU:
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gc
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jS
	LR = m.G1
	LS = *(*int32)(unsafe.Add(a, uint32(LR)+uint32(_consts[280])))
	ce = m.Env.PyObject_VectorcallMethod(m, LS, b+128, int32(-2147483647), gc)
	a = m.M
	Fn6160(m, jS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gc
	if ce != 0 {
		goto fV
	}
	cf = gc
	cg = ax
	ch = aa
j:
	Fn6160(m, cg)
	a = m.M
	zQ = 0
	j5 = cf
	j6 = zQ
	j7 = ch
	j8 = e
	j9 = 1151
	ka = bY
	kb = zQ
	goto aJ
fM:
	DA = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(DA)+uint32(_consts[281])))
	nN = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < nN {
		nO = gO
		nP = gN
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(gO))) = nN + 1
	DB = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(DB)+uint32(_consts[281])))
	DD = *(*int32)(unsafe.Add(a, uint32(b)+172))
	nO = DC
	nP = DD
fW:
	DE = *(*int32)(unsafe.Add(a, uint32(nP)+12))
	*(*int32)(unsafe.Add(a, uint32(DE))) = nO
	DF = m.G5
	DG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	nQ = *(*int32)(unsafe.Add(a, uint32(DF)))
	if 1073741823 < nQ {
		goto bi
	}
	DH = m.G5
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(DH))) = nR
	if nR != 0 {
		goto bi
	}
	DI = m.G5
	m.Env.X_Py_Dealloc(m, DI)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	e = DG
	goto bf
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = -1
	dL = 0
	dM = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if dM == dL {
		cf = dL
		cg = dL
		ch = dL
		goto j
	}
	gP = 0
	DL = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	nW = *(*int32)(unsafe.Add(a, uint32(DL)+112))
	if nW == gP {
		cf = gP
		cg = gP
		ch = dM
		goto j
	}
	aa = dM
	gQ = nW
	goto fQ
o:
	n4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < n4 {
		goto bj
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = n5
	if n5 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bj:
	Fn6160(m, bZ)
	a = m.M
	DT = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(DT)+uint32(_consts[282])))
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	DU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n8 = *(*int32)(unsafe.Add(a, uint32(DU)+76))
	if n8 == 0 {
		goto fX
	}
	DV = m.T0[n8].(func(*base.Module, int32, int32, int32) int32)(m, l0, n6, n7)
	a = m.M
	n9 = DV
fY:
	oa = 0
	if oa <= n9 {
		goto fZ
	}
	aT = oa
	aU = e
	aV = 1151
	goto d
fR:
	n2 = m.T0[gQ].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	if n2 != 0 {
		ax = n2
		goto fT
	}
	n3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if n3 == 0 {
		goto o
	}
	DQ = m.G15
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)))
	DS = Fn6292(m, n3, DR)
	a = m.M
	if DS != 0 {
		goto f0
	}
	cf = 0
	cg = bZ
	ch = aa
	goto j
bg:
	*(*int32)(unsafe.Add(a, uint32(gT))) = n1 + 1
	gU = gT
	goto bh
fS:
	if nY <= dN {
		goto o
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aa+16+dN<<2)))
	n0 = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < n0 {
		gU = gS
		goto bh
	}
	n1 = n0
	gT = gS
	goto bg
f0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
fX:
	DW = m.Env.PyObject_SetAttr(m, l0, n6, n7)
	a = m.M
	n9 = DW
	goto fY
fZ:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ob = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < ob {
		goto bk
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = oc
	if oc != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
bk:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dO
	DX = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(DX)+uint32(_consts[283])))
	gW = Fn6228(m, DY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gW
	od = 1152
	if gW == dO {
		zW = dO
		zX = e
		zY = od
		goto aU
	}
	oe = m.Env.PyObject_IsInstance(m, l27, gW)
	a = m.M
	if oe == -1 {
		gX = 0
		jX = dO
		jY = gX
		jZ = e
		j0 = od
		j1 = gX
		j2 = gX
		goto U
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	of = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < of {
		goto bl
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = og
	if og != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
bl:
	oh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = oh
	if oe == oh {
		goto f1
	}
	DZ = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[284])))
	D0 = *(*int32)(unsafe.Add(a, uint32(l27)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(D0)+72))
	if oj == 0 {
		goto f2
	}
	D1 = m.T0[oj].(func(*base.Module, int32, int32) int32)(m, l27, oi)
	a = m.M
	dP = D1
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dP
	if dP != 0 {
		goto f4
	}
	aT = 0
	aU = e
	aV = 1154
	goto d
Y:
	D3 = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(D3)+uint32(_consts[256])))
	D4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	om = *(*int32)(unsafe.Add(a, uint32(D4)+72))
	if om == 0 {
		goto f5
	}
	D5 = m.T0[om].(func(*base.Module, int32, int32) int32)(m, l0, ol)
	a = m.M
	P = D5
f6:
	dQ = 1158
	if P != 0 {
		goto f7
	}
	f9 = l5
	ga = 0
	gb = dQ
Z:
	jJ = 0
	zy = f9
	zz = ga
	zA = jJ
	zB = gb
	zC = jJ
	zD = jJ
f8:
	bQ = zy
	bR = 0
	bS = zz
	bT = zA
	bU = zB
	bV = zC
	bW = zD
f:
	jK = 0
	jL = bQ
	jM = bR
	jN = bS
	jO = bT
	jP = bU
	jQ = bV
	jR = bW
bm:
	zE = jK
	zF = jL
	zG = jM
	zH = jN
	zI = jO
	zJ = jP
	zK = 0
	zL = jQ
	zM = jR
f9:
	aS = 0
	t = zE
	u = l4
	v = zF
	j = zG
	k = zH
	l = zI
	w = e
	x = aS
	y = aS
	z = aS
	A = aS
	B = aS
	C = aS
	D = aS
	E = aS
	F = aS
	G = zJ
	H = f
	I = zK
	n = zL
	o = zM
	goto a
f1:
	ok = *(*int32)(unsafe.Add(a, uint32(l27)))
	if 1073741823 < ok {
		f = l27
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l27))) = ok + 1
	f = l27
	goto Y
f2:
	D2 = m.Env.PyObject_GetAttr(m, l27, oi)
	a = m.M
	dP = D2
	goto f3
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	f = dP
	goto Y
f5:
	D6 = m.Env.PyObject_GetAttr(m, l0, ol)
	a = m.M
	P = D6
	goto f6
f7:
	D7 = m.G26
	if P == D7 {
		goto bn
	}
	D8 = m.G14
	if P == D8 {
		goto bn
	}
	D9 = m.G5
	if P != D9 {
		goto ga
	}
bn:
	Ea = m.G26
	op = base.B2i32(P == Ea)
gb:
	dR = *(*int32)(unsafe.Add(a, uint32(P)))
	if op != 0 {
		goto gc
	}
	if 1073741823 < dR {
		goto bo
	}
	oq = dR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = oq
	if oq != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bo:
	or = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < or {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = or + 1
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = f
	Eb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Ec = m.G32
	if Eb == Ec {
		goto ge
	}
	dS = nX
	dT = -2147483647
	ct = 0
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ct
	dU = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bj = Fn6235(m, dU, dS, dT, 0)
	a = m.M
	Fn6160(m, ct)
	a = m.M
	oy = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < oy {
		goto bp
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = oz
	if oz != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
bp:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g3
	if bj == g3 {
		zw = g3
		zx = dQ
		goto bq
	}
	oA = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < oA {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = oA + 1
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bj
	oB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < oB {
		goto p
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = oC
	if oC != 0 {
		goto p
	}
	oD = bj
gg:
	m.Env.X_Py_Dealloc(m, oD)
	a = m.M
p:
	Ed = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[285])))
	oF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Ee = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oG = *(*int32)(unsafe.Add(a, uint32(Ee)+76))
	if oG == 0 {
		goto gh
	}
	Ef = m.T0[oG].(func(*base.Module, int32, int32, int32) int32)(m, l0, oE, oF)
	a = m.M
	oH = Ef
gi:
	oI = 0
	if oI <= oH {
		goto gj
	}
	dV = 0
	zo = l5
	zp = dV
	zq = dV
	zr = dQ
	zs = oI
	zt = dV
	zu = dV
gk:
	zv = 0
	zE = zv
	zF = zo
	zG = zv
	zH = zp
	zI = zq
	zJ = zr
	zK = zs
	zL = zt
	zM = zu
	goto f9
ga:
	on = 0
	oo = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if on <= oo {
		op = oo
		goto gb
	}
	gZ = 0
	bQ = l5
	bR = on
	bS = gZ
	bT = P
	bU = dQ
	bV = gZ
	bW = gZ
	goto f
bq:
	f8 = 0
	bQ = l5
	bR = zw
	bS = f8
	bT = f8
	bU = zx
	bV = f8
	bW = f8
	goto f
ge:
	g0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ou = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ou {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = ou + 1
gl:
	ov = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < ov {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = ov + 1
gm:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g0
	g1 = 2
	g2 = b + 128
	ow = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ow {
		dS = g2
		dT = g1
		ct = cs
		goto aa
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ox
	if ox != 0 {
		dS = g2
		dT = g1
		ct = cs
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	dS = g2
	dT = g1
	ct = cs
	goto aa
gc:
	if 1073741823 < dR {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = dR + 1
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = P
	os = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < os {
		goto p
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ot
	if ot == 0 {
		oD = P
		goto gg
	}
	goto p
gh:
	Eg = m.Env.PyObject_SetAttr(m, l0, oE, oF)
	a = m.M
	oH = Eg
	goto gi
gj:
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	oJ = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < oJ {
		goto br
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = oK
	if oK != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
br:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dW
	Eh = m.G1
	Ei = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[286])))
	g5 = Fn6228(m, Ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g5
	oL = 1160
	if g5 == dW {
		zw = dW
		zx = oL
		goto bq
	}
	oM = m.Env.PyObject_IsInstance(m, l5, g5)
	a = m.M
	if oM == -1 {
		dX = 0
		bQ = l5
		bR = dW
		bS = dX
		bT = dX
		bU = oL
		bV = dX
		bW = dX
		goto f
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	oN = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < oN {
		goto bs
	}
	oO = oN + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = oO
	if oO != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
bs:
	oP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = oP
	if oM == oP {
		c = l5
		goto gp
	}
	Ej = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	Ek = m.G27
	if Ej != Ek {
		goto gq
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < g7 {
		oR = g7
		goto gr
	}
	oQ = g7 + 1
	*(*int32)(unsafe.Add(a, uint32(l5))) = oQ
	oR = oQ
gr:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l5
	g9 = oR
	oS = l5
gs:
	if 1073741823 < g9 {
		goto bt
	}
	oT = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = oT
	if oT != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	c = oS
gp:
	Em = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[287])))
	En = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oV = *(*int32)(unsafe.Add(a, uint32(En)+76))
	if oV == 0 {
		goto gt
	}
	Eo = m.T0[oV].(func(*base.Module, int32, int32, int32) int32)(m, l0, oU, c)
	a = m.M
	oW = Eo
gu:
	ha = 0
	if ha <= oW {
		goto gv
	}
	f9 = c
	ga = ha
	gb = 1162
	goto Z
gq:
	g8 = m.Env.PyNumber_Long(m, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g8
	if g8 == 0 {
		f9 = l5
		ga = 0
		gb = 1161
		goto Z
	}
	El = *(*int32)(unsafe.Add(a, uint32(l5)))
	g9 = El
	oS = g8
	goto gs
gt:
	Ep = m.Env.PyObject_SetAttr(m, l0, oU, c)
	a = m.M
	oW = Ep
	goto gu
gv:
	Eq = m.G26
	if l7 == Eq {
		goto bu
	}
	Er = m.G14
	if l7 == Er {
		goto bu
	}
	Es = m.G5
	if l7 != Es {
		goto gw
	}
bu:
	Et = m.G26
	oZ = base.B2i32(l7 == Et)
gx:
	if oZ == 0 {
		goto gy
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < o0 {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = o0 + 1
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = l7
ab:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Eu = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	Ev = m.G11
	if Eu != Ev {
		o4 = hc
		goto gA
	}
	Ew = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, hc)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if Ew != 0 {
		goto gB
	}
	o4 = cu
gA:
	o5 = m.Env.PySequence_List(m, o4)
	a = m.M
	if o5 != 0 {
		a2 = o5
		goto ac
	}
	f9 = c
	ga = ha
	gb = 1163
	goto Z
q:
	jI = 0
	zy = c
	zz = jI
	zA = f6
	zB = f7
	zC = jI
	zD = jI
	goto f8
bv:
	f6 = zn
	f7 = 1163
	goto q
gw:
	oX = 0
	oY = m.Env.PyObject_IsTrue(m, l7)
	a = m.M
	if oY < oX {
		zn = oX
		goto bv
	}
	oZ = oY
	goto gx
gy:
	hb = 0
	bk = m.Env.PyList_New(m, hb)
	a = m.M
	if bk == hb {
		zn = hb
		goto bv
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < o1 {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = o1 + 1
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bk
	o2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < o2 {
		goto ab
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = o3
	if o3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto ab
ac:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+172))
	o7 = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < o7 {
		goto bw
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = o8
	if o8 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
bw:
	o9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = o9
	Ex = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[288])))
	Ey = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pb = *(*int32)(unsafe.Add(a, uint32(Ey)+76))
	if pb == o9 {
		goto gD
	}
	Ez = m.T0[pb].(func(*base.Module, int32, int32, int32) int32)(m, l0, pa, a2)
	a = m.M
	pc = Ez
gE:
	pd = 0
	if pd <= pc {
		goto gF
	}
	he = 0
	bQ = c
	bR = pd
	bS = he
	bT = a2
	bU = 1163
	bV = he
	bW = he
	goto f
gB:
	o6 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < o6 {
		a2 = cu
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = o6 + 1
	a2 = cu
	goto ac
gD:
	EA = m.Env.PyObject_SetAttr(m, l0, pa, a2)
	a = m.M
	pc = EA
	goto gE
gF:
	pe = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < pe {
		goto bx
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = pf
	if pf != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bx:
	EB = m.G26
	if l9 == EB {
		goto by
	}
	EC = m.G14
	if l9 == EC {
		goto by
	}
	ED = m.G5
	if l9 != ED {
		goto gG
	}
by:
	EE = m.G26
	pi = base.B2i32(l9 == EE)
gH:
	if pi == 0 {
		goto gI
	}
	pj = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < pj {
		a4 = l9
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = pj + 1
	a4 = l9
bz:
	E4 = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[289])))
	E5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pO = *(*int32)(unsafe.Add(a, uint32(E5)+76))
	if pO == 0 {
		goto gJ
	}
	E6 = m.T0[pO].(func(*base.Module, int32, int32, int32) int32)(m, l0, pN, a4)
	a = m.M
	pP = E6
gK:
	pQ = 0
	if pQ <= pP {
		goto gL
	}
	hi = 0
	bQ = c
	bR = pQ
	bS = hi
	bT = a4
	bU = 1164
	bV = hi
	bW = hi
	goto f
gG:
	pg = 0
	ph = m.Env.PyObject_IsTrue(m, l9)
	a = m.M
	if pg <= ph {
		pi = ph
		goto gH
	}
	f6 = pg
	f7 = 1164
	goto q
ad:
	zm = 0
	jK = jD
	jL = c
	jM = zm
	jN = jE
	jO = zm
	jP = jF
	jQ = jG
	jR = jH
	goto bm
ae:
	jC = 0
	jD = jA
	jE = jC
	jF = jB
	jG = jC
	jH = jC
	goto ad
bA:
	jD = cv
	jE = af
	jF = cw
	jG = zk
	jH = zl
	goto ad
bB:
	f6 = 0
	f7 = zj
	goto q
gI:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cv
	cw = 1164
	EF = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[290])))
	a3 = Fn6228(m, EG)
	a = m.M
	if a3 == cv {
		jA = cv
		jB = cw
		goto ae
	}
	EH = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[291])))
	EI = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	pl = *(*int32)(unsafe.Add(a, uint32(EI)+72))
	if pl == 0 {
		goto gM
	}
	EJ = m.T0[pl].(func(*base.Module, int32, int32) int32)(m, a3, pk)
	a = m.M
	af = EJ
gN:
	if af != 0 {
		goto gO
	}
	dY = 0
	jK = cv
	jL = c
	jM = a3
	jN = dY
	jO = dY
	jP = cw
	jQ = dY
	jR = dY
	goto bm
gM:
	EK = m.Env.PyObject_GetAttr(m, a3, pk)
	a = m.M
	af = EK
	goto gN
gO:
	pm = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < pm {
		goto bC
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = pn
	if pn != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bC:
	EL = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[251])))
	EM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(EM)+72))
	if pp == 0 {
		goto gP
	}
	EN = m.T0[pp].(func(*base.Module, int32, int32) int32)(m, l0, po)
	a = m.M
	aB = EN
gQ:
	if aB != 0 {
		goto gR
	}
	pq = 0
	zk = pq
	zl = pq
	goto bA
gP:
	EO = m.Env.PyObject_GetAttr(m, l0, po)
	a = m.M
	aB = EO
	goto gQ
gR:
	EP = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(EP)+uint32(_consts[292])))
	EQ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ps = *(*int32)(unsafe.Add(a, uint32(EQ)+72))
	if ps == 0 {
		goto gS
	}
	ER = m.T0[ps].(func(*base.Module, int32, int32) int32)(m, aB, pr)
	a = m.M
	J = ER
gT:
	if J != 0 {
		goto gU
	}
	zk = 0
	zl = aB
	goto bA
gS:
	ES = m.Env.PyObject_GetAttr(m, aB, pr)
	a = m.M
	J = ES
	goto gT
gU:
	pt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < pt {
		goto bD
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = pu
	if pu != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bD:
	ET = m.G26
	if J == ET {
		goto bE
	}
	EU = m.G14
	if J == EU {
		goto bE
	}
	EV = m.G5
	if J != EV {
		goto gV
	}
bE:
	EW = m.G26
	py = base.B2i32(J == EW)
gW:
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if py != 0 {
		goto gX
	}
	if 1073741823 < bl {
		goto bF
	}
	pz = bl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = pz
	if pz != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bF:
	EX = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[293])))
	pA = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < pA {
		aC = hf
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(hf))) = pA + 1
	EY = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(EY)+uint32(_consts[293])))
	aC = EZ
k:
	E0 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	E1 = m.G32
	if E0 == E1 {
		goto gY
	}
	dZ = 0
	d0 = -2147483647
	d1 = nX
	bm = af
af:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aC
	pF = 0
	E2 = Fn6235(m, bm, d1, d0, pF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = E2
	E3 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn6160(m, E3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = pF
	pG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < pG {
		goto bG
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = pH
	if pH != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bG:
	pI = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < pI {
		goto bH
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = pJ
	if pJ != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bH:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d2 == 0 {
		zj = cw
		goto bB
	}
	pK = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < pK {
		d3 = d2
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = pK + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	pL = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < pL {
		d3 = b1
		goto ag
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = pM
	if pM != 0 {
		d3 = b1
		goto ag
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	d3 = b1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	a4 = d3
	goto bz
gV:
	pv = 0
	pw = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if pv <= pw {
		py = pw
		goto gW
	}
	px = 0
	bQ = c
	bR = pv
	bS = af
	bT = px
	bU = cw
	bV = J
	bW = px
	goto f
gX:
	if 1073741823 < bl {
		aC = J
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bl + 1
	if bl == 1073741823 {
		aC = J
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bl
	if bl != 0 {
		aC = J
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aC = J
	goto k
gY:
	b0 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b0
	cx = *(*int32)(unsafe.Add(a, uint32(af)+8))
	pB = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < pB {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = pB + 1
gZ:
	pC = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < pC {
		goto g0
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = pC + 1
g0:
	hg = 2
	hh = b + 128
	pD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < pD {
		dZ = b0
		d0 = hg
		d1 = hh
		bm = cx
		goto af
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = pE
	if pE != 0 {
		dZ = b0
		d0 = hg
		d1 = hh
		bm = cx
		goto af
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	dZ = b0
	d0 = hg
	d1 = hh
	bm = cx
	goto af
gJ:
	E7 = m.Env.PyObject_SetAttr(m, l0, pN, a4)
	a = m.M
	pP = E7
	goto gK
gL:
	pR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < pR {
		goto bI
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = pS
	if pS != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bI:
	E8 = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(E8)+uint32(_consts[289])))
	E9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pU = *(*int32)(unsafe.Add(a, uint32(E9)+72))
	if pU == 0 {
		goto g1
	}
	Fa = m.T0[pU].(func(*base.Module, int32, int32) int32)(m, l0, pT)
	a = m.M
	ab = Fa
g2:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ab
	cy = 1167
	if ab == 0 {
		zj = cy
		goto bB
	}
	pV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < pV {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = pV + 1
g3:
	pW = m.G1
	Fc = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Fc
	Fd = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ab
	pX = 0
	b2 = m.Env.PyObject_VectorcallMethod(m, Fd, b+128, int32(-2147483646), pX)
	a = m.M
	pY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < pY {
		goto ah
	}
	hj = pY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hj
	if hj != 0 {
		p0 = hj
		goto g4
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	pZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < pZ {
		goto ah
	}
	p0 = pZ
g4:
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = p1
	if p1 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ah:
	p2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = p2
	if b2 == p2 {
		jA = pX
		jB = cy
		goto ae
	}
	hk = 0
	aD = Fn6682(m, b2, hk, hk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aD
	if aD != 0 {
		goto g5
	}
	p3 = 0
	jD = hk
	jE = b2
	jF = cy
	jG = p3
	jH = p3
	goto ad
g1:
	Fb = m.Env.PyObject_GetAttr(m, l0, pT)
	a = m.M
	ab = Fb
	goto g2
g5:
	p4 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < p4 {
		goto bJ
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = p5
	if p5 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	p6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < p6 {
		p7 = aD
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = p6 + 1
	Fe = *(*int32)(unsafe.Add(a, uint32(b)+172))
	p7 = Fe
g6:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p7
	Ff = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[296])))
	bn = m.Env.PyObject_VectorcallMethod(m, Fg, b+128, int32(-2147483647), d4)
	a = m.M
	Fh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn6160(m, Fh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d4
	p8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < p8 {
		goto bK
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = p9
	if p9 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bK:
	qa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = qa
	if bn == qa {
		jA = d4
		jB = cy
		goto ae
	}
	Fi = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[289])))
	Fj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qc = *(*int32)(unsafe.Add(a, uint32(Fj)+76))
	if qc == 0 {
		goto g7
	}
	Fk = m.T0[qc].(func(*base.Module, int32, int32, int32) int32)(m, l0, qb, bn)
	a = m.M
	qd = Fk
g8:
	qe = 0
	if qe <= qd {
		goto g9
	}
	hl = 0
	zo = c
	zp = hl
	zq = bn
	zr = cy
	zs = qe
	zt = hl
	zu = hl
	goto gk
g7:
	Fl = m.Env.PyObject_SetAttr(m, l0, qb, bn)
	a = m.M
	qd = Fl
	goto g8
g9:
	qf = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < qf {
		goto bL
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = qg
	if qg != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bL:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		f6 = 0
		f7 = 1168
		goto q
	}
	qh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = qh
	Fm = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[273])))
	Fn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qj = *(*int32)(unsafe.Add(a, uint32(Fn)+72))
	if qj == qh {
		goto ha
	}
	Fo = m.T0[qj].(func(*base.Module, int32, int32) int32)(m, l0, qi)
	a = m.M
	a5 = Fo
hb:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a5
	qk = 0
	ql = 1169
	if a5 == qk {
		goto bM
	}
	Fq = m.G5
	if a5 != Fq {
		goto hc
	}
	qm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = qm + 21148
	Fr = m.G4
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)))
	Ft = m.Env.PyErr_Format(m, Fs, qm+106304, b)
	a = m.M
bM:
	S = 0
	t = S
	u = l4
	v = c
	j = S
	k = S
	l = qk
	w = e
	x = S
	y = S
	z = S
	A = S
	B = S
	C = S
	D = S
	E = S
	F = h
	G = ql
	H = f
	I = S
	n = S
	o = S
	goto a
ha:
	Fp = m.Env.PyObject_GetAttr(m, l0, qi)
	a = m.M
	a5 = Fp
	goto hb
hc:
	Fu = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[297])))
	qn = Fn6737(m, a5, Fv, b+160, b+156)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qn
	if qn == 0 {
		goto bM
	}
	qo = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < qo {
		goto bN
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = qp
	if qp != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bN:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bo
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bo
	i = bo
	g = bo
	qq = bo
	qr = bo
	qs = bo
hd:
	Fw = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fx = *(*int32)(unsafe.Add(a, uint32(b)+160))
	r = qq
	K = qr
	L = qs
he:
	aE = 0
	Fy = Fn6736(m, b3, Fx, b+164, b+172, b+168, Fw)
	a = m.M
	switch Fy + 1 {
	case 0:
		t = aE
		u = l4
		v = c
		j = aE
		k = aE
		l = b3
		w = e
		x = aE
		y = aE
		z = aE
		A = i
		B = g
		C = r
		D = K
		E = L
		F = h
		G = ql
		H = f
		I = aE
		n = aE
		o = aE
		goto a
	case 1:
		goto hf
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn6160(m, L)
	a = m.M
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hm
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn6160(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hm
	Fz = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[298])))
	if FA == hm {
		goto bO
	}
	FB = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	FC = int32(*(*uint8)(unsafe.Add(a, uint32(FB)+87)))
	if FC&32 != 0 {
		goto bO
	}
	FD = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[299])))
	hn = 0
	FF = m.G12
	FG = *(*int32)(unsafe.Add(a, uint32(FF)))
	Fn6291(m, FG, FE, hn, hn)
	a = m.M
	qw = hn
	qx = 1170
hg:
	a7 = 0
	y6 = a7
	y7 = qw
	y8 = a7
	y9 = a7
	za = a7
	zb = a7
	zc = i
	zd = g
	ze = r
	zf = qx
	zg = a7
	zh = a7
	zi = a7
hh:
	t = y6
	u = l4
	v = c
	j = y7
	k = y8
	l = b3
	w = e
	x = y9
	y = za
	z = zb
	A = zc
	B = zd
	C = ze
	D = a6
	E = p
	F = h
	G = zf
	H = f
	I = zg
	n = zh
	o = zi
	goto a
r:
	y6 = fU
	y7 = fV
	y8 = fW
	y9 = fX
	za = fY
	zb = fZ
	zc = f0
	zd = f1
	ze = ag
	zf = f2
	zg = f3
	zh = f4
	zi = f5
	goto hh
bP:
	jz = 0
	fU = yZ
	fV = y0
	fW = y1
	fX = jz
	fY = jz
	fZ = jz
	f0 = i
	f1 = g
	f2 = y2
	f3 = y3
	f4 = y4
	f5 = y5
	goto r
s:
	yZ = fO
	y0 = fP
	y1 = fQ
	y2 = fR
	y3 = 0
	y4 = fS
	y5 = fT
	goto bP
ai:
	fN = 0
	fO = jx
	fP = fN
	fQ = fN
	fR = jy
	fS = fN
	fT = fN
	goto s
bQ:
	jx = fE
	jy = 1173
	goto ai
bR:
	fM = 0
	fO = fM
	fP = dr
	fQ = fM
	fR = 1173
	fS = fM
	fT = fM
	goto s
bS:
	fL = 0
	fO = fL
	fP = yX
	fQ = fL
	fR = yY
	fS = fL
	fT = fL
	goto s
hi:
	yW = yV + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = yW
	if yW != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	yX = dr
	yY = 1173
	goto bS
bT:
	jx = fE
	jy = 1174
	goto ai
bU:
	yR = m.G1
	LL = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = LL
	LM = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = LM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bP
	LN = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	yS = *(*int32)(unsafe.Add(a, uint32(bP)+16))
	dq = Fn6750(m, b+112, 3, LN+42, yS<<25>>31+int32(uint32(yS)>>2)&7)
	a = m.M
	if dq == 0 {
		goto bT
	}
	yT = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < yT {
		goto bV
	}
	yU = yT + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = yU
	if yU != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bV:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dr
	LO = m.G12
	LP = *(*int32)(unsafe.Add(a, uint32(LO)))
	Fn6291(m, LP, dq, dr, dr)
	a = m.M
	yV = *(*int32)(unsafe.Add(a, uint32(dq)))
	if yV <= 1073741823 {
		goto hi
	}
	goto bR
aj:
	jw = 0
	fO = jw
	fP = cz
	fQ = aR
	fR = 1176
	fS = jw
	fT = jw
	goto s
hj:
	bi = 0
	fU = bi
	fV = bi
	fW = bi
	fX = bi
	fY = bi
	fZ = bi
	f0 = dp
	f1 = bM
	f2 = 1180
	f3 = jv
	f4 = bi
	f5 = bi
	goto r
hk:
	KJ = m.G1
	KK = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[298])))
	if KK == 0 {
		goto bW
	}
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fE
	KL = m.G1
	KM = *(*int32)(unsafe.Add(a, uint32(KL)+uint32(_consts[302])))
	be = Fn6228(m, KM)
	a = m.M
	if be == fE {
		goto bQ
	}
	KN = *(*int32)(unsafe.Add(a, uint32(be)+4))
	KO = m.G32
	if KN == KO {
		goto hl
	}
	fF = an
	fG = -2147483647
	bL = be
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	KP = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = KP
	yg = 0
	aw = Fn6235(m, bL, fF, fG, yg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	KQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn6160(m, KQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = yg
	yh = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < yh {
		goto bX
	}
	yi = yh + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = yi
	if yi != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bX:
	if aw == 0 {
		goto bQ
	}
	KR = m.G26
	if aw == KR {
		goto bY
	}
	KS = m.G14
	if aw == KS {
		goto bY
	}
	KT = m.G5
	if aw != KT {
		goto hm
	}
bY:
	KU = m.G26
	yl = base.B2i32(aw == KU)
hn:
	ym = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ym {
		goto bZ
	}
	yn = ym + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = yn
	if yn != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if yl != 0 {
		goto bW
	}
	jn = *(*int32)(unsafe.Add(a, uint32(p)+4))
	KV = m.G33
	if jn != KV {
		goto ho
	}
	yo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < yo {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = yo + 1
hp:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = p
	bP = p
	goto bU
b0:
	if yb == 0 {
		r = ag
		K = a6
		L = p
		goto he
	}
	goto hk
hf:
	qA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < qA {
		goto b1
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = qB
	if qB != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
b1:
	FP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if FP == 0 {
		goto hq
	}
	FQ = m.G1
	qC = *(*int32)(unsafe.Add(a, uint32(FQ)+uint32(_consts[303])))
	FR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qD = *(*int32)(unsafe.Add(a, uint32(FR)+76))
	if qD == 0 {
		goto hr
	}
	FS = m.T0[qD].(func(*base.Module, int32, int32, int32) int32)(m, l0, qC, h)
	a = m.M
	qE = FS
hs:
	qF = 0
	if qF <= qE {
		goto t
	}
	d6 = qF
	d7 = 1182
al:
	hq = 0
	jd = hq
	je = d6
	jf = d7
	jg = hq
	jh = hq
b2:
	fy = 0
	fz = jd
	fA = je
	fB = jf
	fC = jg
	fD = jh
am:
	xV = 0
	x3 = xV
	x4 = fy
	x5 = fz
	x6 = fA
	x7 = fB
	x8 = xV
	x9 = fC
	ya = fD
ht:
	jj = 0
	t = x3
	u = l4
	v = c
	j = x4
	k = x5
	l = x6
	w = e
	x = jj
	y = jj
	z = jj
	A = i
	B = g
	C = r
	D = K
	E = L
	F = h
	G = x7
	H = f
	I = x8
	n = x9
	o = ya
	goto a
hu:
	Fn6160(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	FL = m.G26
	if ag == FL {
		goto b3
	}
	FM = m.G14
	if ag == FM {
		goto b3
	}
	FN = m.G5
	if ag != FN {
		goto hv
	}
b3:
	FO = m.G26
	yb = base.B2i32(ag == FO)
	goto b0
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a6
	qt = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < qt {
		qu = a6
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = qt + 1
	FH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	qu = FH
hw:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = qu
	qv = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = FI
	cz = 0
	FJ = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[305])))
	ag = m.Env.PyObject_VectorcallMethod(m, FJ, b+112, int32(-2147483646), cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ag
	FK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn6160(m, FK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cz
	if ag != 0 {
		goto hu
	}
	qw = cz
	qx = 1171
	goto hg
hv:
	qy = 0
	qz = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	if qy <= qz {
		yb = qz
		goto b0
	}
	jx = qy
	jy = 1172
	goto ai
b4:
	x2 = 0
	x3 = x2
	x4 = x2
	x5 = xW
	x6 = xX
	x7 = xY
	x8 = xZ
	x9 = x0
	ya = x1
	goto ht
b5:
	xU = 0
	fy = a8
	fz = ao
	fA = d5
	fB = xT
	fC = xU
	fD = xU
	goto am
u:
	ji = 0
	fy = fw
	fz = ji
	fA = N
	fB = fx
	fC = ji
	fD = ji
	goto am
hx:
	F8 = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[277])))
	F9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qP = *(*int32)(unsafe.Add(a, uint32(F9)+72))
	if qP == 0 {
		goto hy
	}
	Ga = m.T0[qP].(func(*base.Module, int32, int32) int32)(m, l0, qO)
	a = m.M
	a8 = Ga
hz:
	if a8 != 0 {
		goto hA
	}
	qQ = 0
	jd = ao
	je = d5
	jf = 1192
	jg = qQ
	jh = qQ
	goto b2
t:
	FY = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[298])))
	if FZ == 0 {
		goto b6
	}
	F0 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+64))
	if F1 != 0 {
		goto b6
	}
	F2 = m.G1
	F3 = *(*int32)(unsafe.Add(a, uint32(F2)+uint32(_consts[306])))
	hp = 0
	F4 = m.G12
	F5 = *(*int32)(unsafe.Add(a, uint32(F4)))
	Fn6291(m, F5, F3, hp, hp)
	a = m.M
	d6 = hp
	d7 = 1186
	goto al
hq:
	qG = 1184
	bp = m.Env.PyDict_New(m)
	a = m.M
	if bp != 0 {
		goto hB
	}
	d6 = 0
	d7 = qG
	goto al
hr:
	FT = m.Env.PyObject_SetAttr(m, l0, qC, h)
	a = m.M
	qE = FT
	goto hs
hB:
	FU = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[303])))
	FV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qI = *(*int32)(unsafe.Add(a, uint32(FV)+76))
	if qI == 0 {
		goto hC
	}
	FW = m.T0[qI].(func(*base.Module, int32, int32, int32) int32)(m, l0, qH, bp)
	a = m.M
	qJ = FW
hD:
	qK = 0
	if qK <= qJ {
		goto hE
	}
	ho = 0
	xW = ho
	xX = bp
	xY = qG
	xZ = qK
	x0 = ho
	x1 = ho
	goto b4
hC:
	FX = m.Env.PyObject_SetAttr(m, l0, qH, bp)
	a = m.M
	qJ = FX
	goto hD
hE:
	qL = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < qL {
		goto t
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = qM
	if qM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	goto t
b6:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d5
	qN = 1191
	F6 = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(F6)+uint32(_consts[307])))
	ao = Fn6228(m, F7)
	a = m.M
	if ao != 0 {
		goto hx
	}
	d6 = d5
	d7 = qN
	goto al
hy:
	Gb = m.Env.PyObject_GetAttr(m, l0, qO)
	a = m.M
	a8 = Gb
	goto hz
hA:
	Gc = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(Gc)+uint32(_consts[251])))
	Gd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qS = *(*int32)(unsafe.Add(a, uint32(Gd)+72))
	if qS == 0 {
		goto hF
	}
	Ge = m.T0[qS].(func(*base.Module, int32, int32) int32)(m, l0, qR)
	a = m.M
	hr = Ge
hG:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hr
	if hr != 0 {
		goto hH
	}
	xT = 1193
	goto b5
hF:
	Gf = m.Env.PyObject_GetAttr(m, l0, qR)
	a = m.M
	hr = Gf
	goto hG
hH:
	Gg = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[288])))
	Gh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qU = *(*int32)(unsafe.Add(a, uint32(Gh)+72))
	if qU == 0 {
		goto hI
	}
	Gi = m.T0[qU].(func(*base.Module, int32, int32) int32)(m, l0, qT)
	a = m.M
	bq = Gi
hJ:
	if bq != 0 {
		goto hK
	}
	xT = 1194
	goto b5
hI:
	Gj = m.Env.PyObject_GetAttr(m, l0, qT)
	a = m.M
	bq = Gj
	goto hJ
hK:
	Gk = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	Gl = m.G32
	if Gk == Gl {
		goto hL
	}
	qZ = -2147483648
	ht = 0
	q0 = cr
	b4 = ao
hM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ht
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bq
	Gm = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Gm
	Gn = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(Gn)+uint32(_consts[308])))
	if br != 0 {
		goto hN
	}
	rc = a8
	rd = b4
	re = bq
hO:
	rf = 0
	fy = rc
	fz = rd
	fA = rf
	fB = qN
	fC = re
	fD = rf
	goto am
hL:
	d8 = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d8
	hs = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	qV = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < qV {
		goto hP
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = qV + 1
hP:
	qW = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < qW {
		goto hQ
	}
	*(*int32)(unsafe.Add(a, uint32(hs))) = qW + 1
hQ:
	qX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < qX {
		goto b7
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = qY
	if qY != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
b7:
	qZ = 1
	ht = d8
	q0 = b + 112
	b4 = hs
	goto hM
hR:
	rg = *(*int32)(unsafe.Add(a, uint32(N)+4))
	Go = m.G13
	if rg == Go {
		goto hS
	}
	Gp = m.G11
	if rg != Gp {
		goto hT
	}
	rh = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if rh != 3 {
		cA = rh
		goto b8
	}
	ri = *(*int32)(unsafe.Add(a, uint32(N)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(ri)))
	rj = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < rj {
		hw = ri
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = rj + 1
	Gq = *(*int32)(unsafe.Add(a, uint32(N)+12))
	hw = Gq
hU:
	ea = *(*int32)(unsafe.Add(a, uint32(hw)+4))
	rk = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < rk {
		rl = hw
		goto hV
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = rk + 1
	Gr = *(*int32)(unsafe.Add(a, uint32(N)+12))
	rl = Gr
hV:
	hx = *(*int32)(unsafe.Add(a, uint32(rl)+8))
	rm = *(*int32)(unsafe.Add(a, uint32(hx)))
	if rm <= 1073741823 {
		ru = d9
		rv = ea
		hA = hx
		rw = rm
		goto b9
	}
	cB = d9
	cC = ea
	cD = hx
ca:
	rx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < rx {
		aF = cB
		s = cC
		ap = cD
		goto an
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ry
	if ry != 0 {
		aF = cB
		s = cC
		ap = cD
		goto an
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	aF = cB
	s = cC
	ap = cD
an:
	GI = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[309])))
	GJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rI = *(*int32)(unsafe.Add(a, uint32(GJ)+76))
	if rI == 0 {
		goto hW
	}
	GK = m.T0[rI].(func(*base.Module, int32, int32, int32) int32)(m, l0, rH, aF)
	a = m.M
	rJ = GK
hX:
	rK = 0
	if rK <= rJ {
		goto hY
	}
	xO = aF
	xP = rK
	xQ = 1188
	xR = ap
	xS = s
hZ:
	jd = xO
	je = xP
	jf = xQ
	jg = xR
	jh = xS
	goto b2
hN:
	q1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < q1 {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = q1 + 1
h0:
	N = m.Env.PyObject_Vectorcall(m, b4, q0, qZ, br)
	a = m.M
	Fn6160(m, ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	q2 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < q2 {
		goto cb
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = q3
	if q3 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
cb:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+172))
	q4 = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < q4 {
		goto cc
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = q5
	if q5 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	q6 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < q6 {
		goto cd
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = q7
	if q7 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cd:
	q8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < q8 {
		goto ce
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = q9
	if q9 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ce:
	ra = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ra {
		goto cf
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = rb
	if rb != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
cf:
	if N != 0 {
		goto hR
	}
	hv = 0
	rc = hv
	rd = hv
	re = hv
	goto hO
ao:
	jc = *(*int32)(unsafe.Add(a, uint32(b)+172))
	xL = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < xL {
		goto cg
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = xM
	if xM != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
cg:
	xN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = xN
	KE = Fn6738(m)
	a = m.M
	if KE != 0 {
		goto h1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jb
	KF = m.G1
	KG = m.G34
	KH = *(*int32)(unsafe.Add(a, uint32(KG)))
	KI = m.Env.PyErr_Format(m, KH, KF+55209, b+48)
	a = m.M
h1:
	xO = ee
	xP = xN
	xQ = hB
	xR = 0
	xS = ja
	goto hZ
hT:
	rz = m.Env.PyObject_GetIter(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = rz
	hB = 1188
	if rz != 0 {
		goto h2
	}
	fw = 0
	fx = hB
	goto u
b9:
	*(*int32)(unsafe.Add(a, uint32(hA))) = rw + 1
	cB = ru
	cC = rv
	cD = hA
	goto ca
h3:
	eb = *(*int32)(unsafe.Add(a, uint32(N)+16))
	rr = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < rr {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = rr + 1
h4:
	ec = *(*int32)(unsafe.Add(a, uint32(N)+20))
	rs = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < rs {
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = rs + 1
h5:
	hz = *(*int32)(unsafe.Add(a, uint32(N)+24))
	rt = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741824 <= rt {
		cB = eb
		cC = ec
		cD = hz
		goto ca
	}
	ru = eb
	rv = ec
	hA = hz
	rw = rt
	goto b9
b8:
	if cA < 4 {
		goto h6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	Gs = m.G1
	Gt = m.G34
	Gu = *(*int32)(unsafe.Add(a, uint32(Gt)))
	Gv = m.Env.PyErr_Format(m, Gu, Gs+106128, b+16)
	a = m.M
	fw = 0
	fx = 1188
	goto u
hS:
	rn = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if rn == 3 {
		goto h3
	}
	cA = rn
	goto b8
h6:
	hy = 0
	ro = 1188
	if cA < hy {
		fw = hy
		fx = ro
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cA
	rp = m.G1
	if cA == 1 {
		goto h7
	}
	rq = 29040
h8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = rp + rq
	Gw = m.G34
	Gx = *(*int32)(unsafe.Add(a, uint32(Gw)))
	Gy = m.Env.PyErr_Format(m, Gx, rp+55209, b+32)
	a = m.M
	fw = hy
	fx = ro
	goto u
h7:
	rq = 106664
	goto h8
h2:
	rA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < rA {
		goto ch
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = rB
	if rB != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ch:
	Gz = m.G1
	rC = 0
	rD = *(*int32)(unsafe.Add(a, uint32(b)+172))
	GA = *(*int32)(unsafe.Add(a, uint32(rD)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(GA)+112))
	ee = m.T0[ed].(func(*base.Module, int32) int32)(m, rD)
	a = m.M
	if ee == 0 {
		i9 = 0
		ja = rC
		jb = Gz + 29040
		goto ao
	}
	GB = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ef = m.T0[ed].(func(*base.Module, int32) int32)(m, GC)
	a = m.M
	if ef == 0 {
		i9 = 1
		ja = rC
		jb = GB + 106664
		goto ao
	}
	GD = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hC = m.T0[ed].(func(*base.Module, int32) int32)(m, GE)
	a = m.M
	if hC == 0 {
		i9 = 2
		ja = ef
		jb = GD + 29040
		goto ao
	}
	rE = 0
	GF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	GG = m.T0[ed].(func(*base.Module, int32) int32)(m, GF)
	a = m.M
	GH = Fn6741(m, GG, 3)
	a = m.M
	if !(rE <= GH) {
		xW = ee
		xX = 0
		xY = hB
		xZ = rE
		x0 = hC
		x1 = ef
		goto b4
	}
	hD = *(*int32)(unsafe.Add(a, uint32(b)+172))
	rF = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < rF {
		goto ci
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = rG
	if rG != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	aF = ee
	s = ef
	ap = hC
	goto an
hW:
	GL = m.Env.PyObject_SetAttr(m, l0, rH, aF)
	a = m.M
	rJ = GL
	goto hX
hY:
	rL = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < rL {
		goto cj
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = rM
	if rM != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cj:
	GM = m.G1
	rN = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[310])))
	GN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rO = *(*int32)(unsafe.Add(a, uint32(GN)+76))
	if rO == 0 {
		goto h9
	}
	GO = m.T0[rO].(func(*base.Module, int32, int32, int32) int32)(m, l0, rN, ap)
	a = m.M
	rP = GO
ia:
	rQ = 0
	if rQ <= rP {
		goto ib
	}
	xs = rQ
	xt = 1190
	xu = ap
ic:
	xv = 0
	fr = xv
	fs = xs
	ft = xt
	fu = xu
	fv = xv
ap:
	xw = 0
	xx = fr
	xy = fs
	xz = ft
	xA = fu
	xB = fv
id:
	i2 = 0
	i3 = xw
	i4 = xx
	i5 = xy
	i6 = xz
	i7 = xA
	i8 = xB
ck:
	xC = i2
	xD = i3
	xE = i4
	xF = i5
	xG = i6
	xH = 0
	xI = i7
	xJ = i8
ie:
	xK = 0
	t = xC
	u = l4
	v = c
	j = xD
	k = xE
	l = xF
	w = e
	x = xK
	y = xK
	z = s
	A = i
	B = g
	C = r
	D = K
	E = L
	F = h
	G = xG
	H = f
	I = xH
	n = xI
	o = xJ
	goto a
h9:
	GP = m.Env.PyObject_SetAttr(m, l0, rN, ap)
	a = m.M
	rP = GP
	goto ia
ib:
	rR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < rR {
		goto cl
	}
	rS = rR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = rS
	if rS != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cl:
	eg = 0
	hE = 1196
	GQ = m.G1
	GR = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[311])))
	aq = Fn6228(m, GR)
	a = m.M
	if aq == eg {
		xq = eg
		xr = hE
		goto cm
	}
	GS = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[285])))
	GT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rU = *(*int32)(unsafe.Add(a, uint32(GT)+72))
	if rU == 0 {
		goto ig
	}
	GU = m.T0[rU].(func(*base.Module, int32, int32) int32)(m, l0, rT)
	a = m.M
	a9 = GU
ih:
	if a9 != 0 {
		goto ii
	}
	rV = 0
	fr = rV
	fs = eg
	ft = 1198
	fu = rV
	fv = aq
	goto ap
cm:
	xs = xq
	xt = xr
	xu = 0
	goto ic
ig:
	GV = m.Env.PyObject_GetAttr(m, l0, rT)
	a = m.M
	a9 = GV
	goto ih
ii:
	GW = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[310])))
	GX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	rX = *(*int32)(unsafe.Add(a, uint32(GX)+72))
	if rX == 0 {
		goto ij
	}
	GY = m.T0[rX].(func(*base.Module, int32, int32) int32)(m, l0, rW)
	a = m.M
	hF = GY
ik:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hF
	if hF != 0 {
		goto il
	}
	fr = a9
	fs = eg
	ft = 1199
	fu = 0
	fv = aq
	goto ap
ij:
	GZ = m.Env.PyObject_GetAttr(m, l0, rW)
	a = m.M
	hF = GZ
	goto ik
il:
	G2 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	G3 = m.G32
	if G2 == G3 {
		goto im
	}
	r2 = cr
	r3 = -2147483648
	eh = 0
	b5 = aq
in:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eh
	G6 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = G6
	G7 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(G7)+uint32(_consts[312])))
	if bs != 0 {
		goto io
	}
	sd = a9
	se = eh
	sf = b5
ip:
	fr = sd
	fs = 0
	ft = hE
	fu = se
	fv = sf
	goto ap
im:
	hG = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	hH = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	rY = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < rY {
		goto iq
	}
	*(*int32)(unsafe.Add(a, uint32(hH))) = rY + 1
iq:
	rZ = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < rZ {
		goto ir
	}
	*(*int32)(unsafe.Add(a, uint32(hG))) = rZ + 1
ir:
	r0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < r0 {
		goto cn
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = r1
	if r1 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cn:
	r2 = b + 112
	r3 = 1
	eh = hH
	b5 = hG
	goto in
is:
	G8 = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(G8)+uint32(_consts[313])))
	G9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sh = *(*int32)(unsafe.Add(a, uint32(G9)+76))
	if sh == 0 {
		goto it
	}
	Ha = m.T0[sh].(func(*base.Module, int32, int32, int32) int32)(m, l0, sg, bt)
	a = m.M
	si = Ha
iu:
	sj = 0
	if sj <= si {
		goto iv
	}
	cE = 0
	xC = cE
	xD = cE
	xE = cE
	xF = bt
	xG = hE
	xH = sj
	xI = cE
	xJ = cE
	goto ie
io:
	r4 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < r4 {
		goto iw
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = r4 + 1
iw:
	bt = m.Env.PyObject_Vectorcall(m, b5, r2, r3, bs)
	a = m.M
	Fn6160(m, eh)
	a = m.M
	r5 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < r5 {
		goto co
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = r6
	if r6 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
co:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+172))
	r7 = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < r7 {
		goto cp
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = r8
	if r8 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	r9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < r9 {
		goto cq
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = sa
	if sa != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cq:
	sb = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < sb {
		goto cr
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = sc
	if sc != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
cr:
	if bt != 0 {
		goto is
	}
	hJ = 0
	sd = hJ
	se = hJ
	sf = hJ
	goto ip
it:
	Hb = m.Env.PyObject_SetAttr(m, l0, sg, bt)
	a = m.M
	si = Hb
	goto iu
iv:
	sk = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < sk {
		goto cs
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = sl
	if sl != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cs:
	Hc = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[314])))
	sm = Fn6228(m, Hd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = sm
	ei = 0
	cF = 1202
	if sm == ei {
		i1 = ei
		goto aq
	}
	He = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(He)+uint32(_consts[309])))
	Hf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	so = *(*int32)(unsafe.Add(a, uint32(Hf)+72))
	if so == 0 {
		goto ix
	}
	Hg = m.T0[so].(func(*base.Module, int32, int32) int32)(m, l0, sn)
	a = m.M
	aG = Hg
iy:
	if aG == 0 {
		i1 = ei
		goto aq
	}
	Hi = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(Hi)+uint32(_consts[315])))
	Hj = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	sq = *(*int32)(unsafe.Add(a, uint32(Hj)+72))
	if sq == 0 {
		goto iz
	}
	Hk = m.T0[sq].(func(*base.Module, int32, int32) int32)(m, aG, sp)
	a = m.M
	b6 = Hk
iA:
	if b6 != 0 {
		goto iB
	}
	sr = 0
	xk = ei
	xl = aG
	xm = cF
	xn = sr
	xo = sr
iC:
	xp = 0
	i2 = xk
	i3 = xp
	i4 = xl
	i5 = xp
	i6 = xm
	i7 = xn
	i8 = xo
	goto ck
ct:
	xk = xg
	xl = 0
	xm = xh
	xn = xi
	xo = xj
	goto iC
cu:
	xg = xd
	xh = xe
	xi = xf
	xj = 0
	goto ct
aq:
	xd = i1
	xe = cF
	xf = 0
	goto cu
ix:
	Hh = m.Env.PyObject_GetAttr(m, l0, sn)
	a = m.M
	aG = Hh
	goto iy
iz:
	Hl = m.Env.PyObject_GetAttr(m, aG, sp)
	a = m.M
	b6 = Hl
	goto iA
iB:
	ss = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ss {
		goto cv
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = st
	if st != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cv:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Hm = *(*int32)(unsafe.Add(a, uint32(hK)+4))
	Hn = m.G32
	if Hm != Hn {
		ej = -2147483647
		ek = an
		cH = 0
		goto ar
	}
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(hK)+12))
	su = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < su {
		goto iD
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = su + 1
iD:
	sv = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < sv {
		goto iE
	}
	*(*int32)(unsafe.Add(a, uint32(hL))) = sv + 1
iE:
	hM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hL
	hN = 2
	hO = b + 112
	sw = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < sw {
		ej = hN
		ek = hO
		cH = cG
		goto ar
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = sx
	if sx != 0 {
		ej = hN
		ek = hO
		cH = cG
		goto ar
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
	ej = hN
	ek = hO
	cH = cG
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b6
	Ho = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Q = Fn6235(m, Ho, ek, ej, 0)
	a = m.M
	Fn6160(m, cH)
	a = m.M
	sy = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < sy {
		goto cw
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = sz
	if sz != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
cw:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+172))
	sA = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < sA {
		goto cx
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = sB
	if sB != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
cx:
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hQ
	if Q == 0 {
		el = 0
		xw = hQ
		xx = el
		xy = el
		xz = cF
		xA = el
		xB = el
		goto id
	}
	Hp = m.G26
	if Q == Hp {
		goto cy
	}
	Hq = m.G14
	if Q == Hq {
		goto cy
	}
	Hr = m.G5
	if Q != Hr {
		goto iF
	}
cy:
	Hs = m.G26
	sE = base.B2i32(Q == Hs)
iG:
	bu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if sE != 0 {
		goto iH
	}
	if 1073741823 < bu {
		goto cz
	}
	sF = bu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = sF
	if sF != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cz:
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cI
	Ht = m.G1
	Hu = *(*int32)(unsafe.Add(a, uint32(Ht)+uint32(_consts[316])))
	ar = Fn6228(m, Hu)
	a = m.M
	if ar == cI {
		i1 = cI
		goto aq
	}
	Hv = m.G1
	sG = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[309])))
	Hw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sH = *(*int32)(unsafe.Add(a, uint32(Hw)+72))
	if sH == 0 {
		goto iI
	}
	Hx = m.T0[sH].(func(*base.Module, int32, int32) int32)(m, l0, sG)
	a = m.M
	aH = Hx
iJ:
	if aH != 0 {
		goto iK
	}
	xd = cI
	xe = 1203
	xf = ar
	goto cu
iF:
	sC = 0
	sD = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if sC <= sD {
		sE = sD
		goto iG
	}
	xg = sC
	xh = cF
	xi = 0
	xj = Q
	goto ct
e:
	HH = m.G5
	HI = m.G14
	HJ = m.G26
	hW = base.B2i32(d == HJ) | (base.B2i32(d == HI) | base.B2i32(d == HH))
	if hW != 1 {
		goto iL
	}
	HK = m.G26
	sX = base.B2i32(d == HK)
iM:
	if sX != 0 {
		goto iN
	}
	sY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < sY {
		ah = d
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = sY + 1
	ah = d
l:
	HS = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[317])))
	HT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	tc = *(*int32)(unsafe.Add(a, uint32(HT)+76))
	if tc == 0 {
		goto iO
	}
	HU = m.T0[tc].(func(*base.Module, int32, int32, int32) int32)(m, l0, tb, ah)
	a = m.M
	td = HU
iP:
	te = 0
	if te <= td {
		goto iQ
	}
	wZ = te
	w0 = ah
	w1 = 1205
iR:
	iU = 0
	iV = wZ
	iW = iU
	iX = w0
	iY = w1
	iZ = iU
	i0 = iU
cA:
	fk = 0
	fl = iV
	fm = iW
	fn = iX
	fo = iY
	fp = iZ
	fq = i0
as:
	xc = 0
	t = fk
	u = l4
	v = c
	j = fl
	k = fm
	l = fn
	w = e
	x = xc
	y = d
	z = s
	A = i
	B = g
	C = r
	D = K
	E = L
	F = h
	G = fo
	H = f
	I = xc
	n = fp
	o = fq
	goto a
cB:
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
	d = hV
	goto e
iI:
	Hy = m.Env.PyObject_GetAttr(m, l0, sG)
	a = m.M
	aH = Hy
	goto iJ
iH:
	if 1073741823 < bu {
		d = Q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bu + 1
	if bu == 1073741823 {
		d = Q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bu
	if bu == 0 {
		hV = Q
		goto cB
	}
	d = Q
	goto e
iK:
	Hz = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(Hz)+uint32(_consts[315])))
	HA = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	sJ = *(*int32)(unsafe.Add(a, uint32(HA)+72))
	if sJ == 0 {
		goto iS
	}
	HB = m.T0[sJ].(func(*base.Module, int32, int32) int32)(m, aH, sI)
	a = m.M
	b7 = HB
iT:
	if b7 != 0 {
		goto iU
	}
	hR = 0
	i2 = cI
	i3 = aH
	i4 = hR
	i5 = hR
	i6 = 1203
	i7 = ar
	i8 = hR
	goto ck
iS:
	HC = m.Env.PyObject_GetAttr(m, aH, sI)
	a = m.M
	b7 = HC
	goto iT
iU:
	sK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < sK {
		goto cC
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = sL
	if sL != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cC:
	HD = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	HE = m.G32
	if HD == HE {
		goto iV
	}
	em = an
	en = -2147483647
	bv = ar
at:
	HF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = HF
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b7
	sQ = 0
	ba = Fn6235(m, bv, em, en, sQ)
	a = m.M
	HG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn6160(m, HG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = sQ
	sR = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < sR {
		goto cD
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = sS
	if sS != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
cD:
	sT = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < sT {
		goto cE
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = sU
	if sU != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cE:
	if ba != 0 {
		goto iW
	}
	xq = 0
	xr = cF
	goto cm
iV:
	hS = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hS
	cJ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	sM = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < sM {
		goto iX
	}
	*(*int32)(unsafe.Add(a, uint32(hS))) = sM + 1
iX:
	sN = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < sN {
		goto iY
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = sN + 1
iY:
	hT = 2
	hU = b + 112
	sO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < sO {
		em = hU
		en = hT
		bv = cJ
		goto at
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = sP
	if sP != 0 {
		em = hU
		en = hT
		bv = cJ
		goto at
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	em = hU
	en = hT
	bv = cJ
	goto at
iW:
	cK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cK {
		d = ba
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cK + 1
	if cK == 1073741823 {
		d = ba
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cK
	if cK != 0 {
		d = ba
		goto e
	}
	hV = ba
	goto cB
cF:
	xb = 0
	iV = xb
	iW = xb
	iX = w7
	iY = w8
	iZ = w9
	i0 = xa
	goto cA
v:
	w6 = 0
	w7 = fi
	w8 = fj
	w9 = w6
	xa = w6
	goto cF
iL:
	sV = 0
	sW = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if sV <= sW {
		sX = sW
		goto iM
	}
	fi = sV
	fj = 1205
	goto v
cG:
	iV = hQ
	iW = w2
	iX = 0
	iY = w3
	iZ = w4
	i0 = w5
	goto cA
iN:
	sZ = 1205
	HL = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[318])))
	aI = Fn6228(m, HM)
	a = m.M
	if aI == 0 {
		hX = 0
		w2 = hX
		w3 = sZ
		w4 = hX
		w5 = hX
		goto cG
	}
	HN = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[319])))
	s0 = Fn6228(m, HO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = s0
	if s0 == 0 {
		s1 = 0
		w2 = aI
		w3 = 1206
		w4 = s1
		w5 = s1
		goto cG
	}
	HP = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	HQ = m.G32
	if HP == HQ {
		goto iZ
	}
	eo = -2147483646
	ep = an
	bw = aI
	cN = 0
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l23
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cN
	HR = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = HR
	aJ = Fn6235(m, bw, ep, eo, 0)
	a = m.M
	Fn6160(m, cN)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	s6 = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < s6 {
		goto cH
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = s7
	if s7 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
cH:
	s8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = s8
	s9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < s9 {
		goto cI
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ta
	if ta != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cI:
	if aJ != 0 {
		goto i0
	}
	bx = 0
	t = bx
	u = l4
	v = c
	j = bx
	k = bx
	l = bx
	w = e
	x = bx
	y = d
	z = s
	A = i
	B = g
	C = r
	D = K
	E = L
	F = h
	G = sZ
	H = f
	I = s8
	n = bx
	o = bx
	goto a
iZ:
	cL = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	s2 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < s2 {
		goto i1
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = s2 + 1
i1:
	s3 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < s3 {
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = s3 + 1
i2:
	hY = 3
	hZ = b + 112
	s4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < s4 {
		eo = hY
		ep = hZ
		bw = cL
		cN = cM
		goto au
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = s5
	if s5 != 0 {
		eo = hY
		ep = hZ
		bw = cL
		cN = cM
		goto au
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	eo = hY
	ep = hZ
	bw = cL
	cN = cM
	goto au
i0:
	cO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cO {
		ah = aJ
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cO + 1
	if cO == 1073741823 {
		ah = aJ
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cO
	if cO != 0 {
		ah = aJ
		goto l
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	ah = aJ
	goto l
iO:
	HV = m.Env.PyObject_SetAttr(m, l0, tb, ah)
	a = m.M
	td = HV
	goto iP
iQ:
	tf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < tf {
		goto cJ
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = tg
	if tg != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
cJ:
	if hW == 0 {
		goto i3
	}
	HW = m.G26
	tj = base.B2i32(d == HW)
i4:
	if tj != 0 {
		goto i5
	}
	tk = *(*int32)(unsafe.Add(a, uint32(d)))
	if tk < 1073741824 {
		h1 = d
		tq = tk
		goto cK
	}
	bb = d
cL:
	H1 = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[320])))
	H2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ts = *(*int32)(unsafe.Add(a, uint32(H2)+76))
	if ts == 0 {
		goto i6
	}
	H3 = m.T0[ts].(func(*base.Module, int32, int32, int32) int32)(m, l0, tr, bb)
	a = m.M
	tt = H3
i7:
	tu = 0
	if tu <= tt {
		goto i8
	}
	wZ = tu
	w0 = bb
	w1 = 1208
	goto iR
i3:
	th = 0
	ti = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if th <= ti {
		tj = ti
		goto i4
	}
	fi = th
	fj = 1208
	goto v
cK:
	*(*int32)(unsafe.Add(a, uint32(h1))) = tq + 1
	bb = h1
	goto cL
i5:
	tl = 0
	HX = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[283])))
	b8 = Fn6228(m, HY)
	a = m.M
	if b8 == 0 {
		fi = tl
		fj = 1209
		goto v
	}
	tm = m.Env.PyObject_IsInstance(m, l23, b8)
	a = m.M
	if tm == -1 {
		w7 = tl
		w8 = 1208
		w9 = 0
		xa = b8
		goto cF
	}
	tn = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < tn {
		goto cM
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = to
	if to != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cM:
	HZ = m.G14
	H0 = m.G26
	if tm != 0 {
		goto i9
	}
	eq = HZ
ja:
	tp = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < tp {
		bb = eq
		goto cL
	}
	h1 = eq
	tq = tp
	goto cK
i9:
	eq = H0
	goto ja
i6:
	H4 = m.Env.PyObject_SetAttr(m, l0, tr, bb)
	a = m.M
	tt = H4
	goto i7
i8:
	tv = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < tv {
		goto cN
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = tw
	if tw != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
cN:
	tx = 0
	ty = 1211
	H5 = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[283])))
	b9 = Fn6228(m, H6)
	a = m.M
	if b9 == 0 {
		cP = 0
		fk = tx
		fl = cP
		fm = cP
		fn = cP
		fo = ty
		fp = cP
		fq = cP
		goto as
	}
	tz = m.Env.PyObject_IsInstance(m, l4, b9)
	a = m.M
	if tz == -1 {
		er = 0
		fk = tx
		fl = er
		fm = er
		fn = b9
		fo = ty
		fp = er
		fq = er
		goto as
	}
	tA = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < tA {
		goto cO
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = tB
	if tB != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
cO:
	if tz != 0 {
		goto jb
	}
	tC = 0
	R = l4
	U = tC
	V = tC
g:
	I2 = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[321])))
	I3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uY = *(*int32)(unsafe.Add(a, uint32(I3)+76))
	if uY == 0 {
		goto jc
	}
	I4 = m.T0[uY].(func(*base.Module, int32, int32, int32) int32)(m, l0, uX, R)
	a = m.M
	uZ = I4
jd:
	ai = 0
	if ai <= uZ {
		goto je
	}
	bI = ai
	bJ = g
	bK = 1232
h:
	e9 = 0
	fa = bI
	fb = e9
	fc = e9
	fd = bJ
	fe = bK
	ff = e9
	fg = e9
av:
	t = 0
	u = R
	v = c
	j = fa
	k = fb
	l = fc
	w = e
	x = U
	y = d
	z = s
	A = i
	B = fd
	C = r
	D = K
	E = L
	F = h
	G = fe
	H = f
	I = V
	n = ff
	o = fg
	goto a
cP:
	fh = 0
	t = tK
	u = l4
	v = c
	j = fh
	k = fh
	l = fh
	w = e
	x = O
	y = d
	z = s
	A = i
	B = g
	C = r
	D = K
	E = L
	F = h
	G = h4
	H = f
	I = fh
	n = wX
	o = wY
	goto a
m:
	wW = 0
	t = wW
	u = l4
	v = c
	j = wW
	k = de
	l = df
	w = e
	x = O
	y = d
	z = s
	A = i
	B = g
	C = r
	D = K
	E = L
	F = h
	G = dg
	H = f
	I = dh
	n = di
	o = dj
	goto a
cQ:
	de = wR
	df = 0
	dg = wS
	dh = wT
	di = wU
	dj = wV
	goto m
cR:
	wR = 0
	wS = wN
	wT = wO
	wU = wP
	wV = wQ
	goto cQ
i:
	wM = 0
	wN = cc
	wO = cd
	wP = wM
	wQ = wM
	goto cR
cS:
	iT = 0
	t = iT
	u = l4
	v = c
	j = iT
	k = wH
	l = wI
	w = e
	x = O
	y = d
	z = s
	A = i
	B = g
	C = r
	D = K
	E = L
	F = h
	G = wJ
	H = f
	I = iT
	n = wK
	o = wL
	goto a
jb:
	tD = 1212
	H7 = m.G1
	H8 = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[322])))
	bc = Fn6228(m, H8)
	a = m.M
	if bc == 0 {
		fi = 0
		fj = tD
		goto v
	}
	H9 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	Ia = m.G32
	if H9 == Ia {
		goto jf
	}
	es = -2147483647
	et = an
	cS = 0
	by = bc
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cS
	O = Fn6235(m, by, et, es, 0)
	a = m.M
	Fn6160(m, cS)
	a = m.M
	tI = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < tI {
		goto cT
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = tJ
	if tJ != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cT:
	tK = 0
	if O != 0 {
		goto jg
	}
	cT = 0
	fk = tK
	fl = cT
	fm = cT
	fn = cT
	fo = tD
	fp = cT
	fq = cT
	goto as
jf:
	cQ = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	tE = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < tE {
		goto jh
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = tE + 1
jh:
	tF = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < tF {
		goto ji
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = tF + 1
ji:
	h2 = 2
	h3 = b + 112
	tG = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < tG {
		es = h2
		et = h3
		cS = cR
		by = cQ
		goto aw
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = tH
	if tH != 0 {
		es = h2
		et = h3
		cS = cR
		by = cQ
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	es = h2
	et = h3
	cS = cR
	by = cQ
	goto aw
jg:
	h4 = 1213
	Ib = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(Ib)+uint32(_consts[318])))
	aK = Fn6228(m, Ic)
	a = m.M
	if aK == 0 {
		tL = 0
		wX = tL
		wY = tL
		goto cP
	}
	Id = m.G1
	Ie = *(*int32)(unsafe.Add(a, uint32(Id)+uint32(_consts[323])))
	tM = Fn6228(m, Ie)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = tM
	if tM == 0 {
		wX = 0
		wY = aK
		goto cP
	}
	If = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	Ig = m.G32
	if If == Ig {
		goto jj
	}
	eu = -2147483646
	cW = 0
	bz = aK
	ev = an
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cW
	Ih = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Ih
	as = Fn6235(m, bz, ev, eu, 0)
	a = m.M
	Fn6160(m, cW)
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	tR = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < tR {
		goto cU
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = tS
	if tS != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
cU:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h8
	tT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < tT {
		goto cV
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = tU
	if tU != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cV:
	if as == 0 {
		cc = h4
		cd = h8
		goto i
	}
	Ii = m.G26
	if as == Ii {
		goto cW
	}
	Ij = m.G14
	if as == Ij {
		goto cW
	}
	Ik = m.G5
	if as != Ik {
		goto jk
	}
cW:
	Il = m.G26
	tW = base.B2i32(as == Il)
jl:
	tX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < tX {
		goto cX
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = tY
	if tY != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cX:
	if tW == 0 {
		goto jm
	}
	Im = m.G5
	tZ = *(*int32)(unsafe.Add(a, uint32(Im)))
	if 1073741823 < tZ {
		goto jn
	}
	In = m.G5
	*(*int32)(unsafe.Add(a, uint32(In))) = tZ + 1
jn:
	t0 = *(*int32)(unsafe.Add(a, uint32(l4)))
	Io = m.G5
	if t0 <= 1073741823 {
		goto jo
	}
	R = Io
	U = O
	V = 0
	goto g
jj:
	cU = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	tN = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < tN {
		goto jp
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = tN + 1
jp:
	tO = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < tO {
		goto jq
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = tO + 1
jq:
	h5 = 3
	h6 = b + 112
	tP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < tP {
		eu = h5
		cW = cV
		bz = cU
		ev = h6
		goto ax
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = tQ
	if tQ != 0 {
		eu = h5
		cW = cV
		bz = cU
		ev = h6
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	eu = h5
	cW = cV
	bz = cU
	ev = h6
	goto ax
jk:
	tV = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	if 0 <= tV {
		tW = tV
		goto jl
	}
	h9 = 0
	wH = h9
	wI = as
	wJ = h4
	wK = h9
	wL = h9
	goto cS
ay:
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
	R = iq
	U = O
	V = ir
	goto g
jm:
	Ip = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[324])))
	cX = Fn6228(m, Iq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cX
	t4 = 1216
	if cX == 0 {
		cc = t4
		cd = h8
		goto i
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	Is = m.G32
	if Ir != Is {
		ew = -2147483647
		cZ = 0
		ex = an
		goto az
	}
	ia = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	t5 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < t5 {
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = t5 + 1
jr:
	t6 = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < t6 {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(ia))) = t6 + 1
js:
	ib = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ia
	ic = 2
	id = b + 112
	t7 = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < t7 {
		ew = ic
		cZ = cY
		ex = id
		goto az
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = t8
	if t8 != 0 {
		ew = ic
		cZ = cY
		ex = id
		goto az
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
	ew = ic
	cZ = cY
	ex = id
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cZ
	It = *(*int32)(unsafe.Add(a, uint32(b)+172))
	q = Fn6235(m, It, ex, ew, 0)
	a = m.M
	Fn6160(m, cZ)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(b)+172))
	t9 = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < t9 {
		goto cY
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = ua
	if ua != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if q != 0 {
		goto jt
	}
	ey = 0
	wH = ey
	wI = ey
	wJ = t4
	wK = ey
	wL = ey
	goto cS
jo:
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = t1
	t2 = m.G5
	t3 = 0
	if t1 != 0 {
		R = t2
		U = O
		V = t3
		goto g
	}
	iq = t2
	ir = t3
	goto ay
jt:
	Iu = m.G5
	if q == Iu {
		goto cZ
	}
	if hW == 0 {
		goto ju
	}
	Iv = m.G26
	ud = base.B2i32(d == Iv)
jv:
	if ud == 0 {
		goto cZ
	}
	ue = 1225
	Iw = m.G1
	Ix = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[283])))
	ca = Fn6228(m, Ix)
	a = m.M
	if ca == 0 {
		cc = ue
		cd = q
		goto i
	}
	uf = m.Env.PyObject_IsInstance(m, l23, ca)
	a = m.M
	if uf != -1 {
		goto jw
	}
	ih = 0
	de = ih
	df = ca
	dg = ue
	dh = q
	di = ih
	dj = ih
	goto m
c0:
	c5 = 0
	t = c5
	u = l4
	v = c
	j = uV
	k = c5
	l = c5
	w = e
	x = O
	y = d
	z = s
	A = i
	B = g
	C = r
	D = K
	E = L
	F = h
	G = uW
	H = f
	I = q
	n = c5
	o = c5
	goto a
aA:
	IZ = m.G5
	uR = *(*int32)(unsafe.Add(a, uint32(IZ)))
	if 1073741823 < uR {
		goto jx
	}
	I0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(I0))) = uR + 1
jx:
	uS = *(*int32)(unsafe.Add(a, uint32(l4)))
	I1 = m.G5
	if 1073741823 < uS {
		R = I1
		U = O
		V = q
		goto g
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = uT
	uU = m.G5
	if uT == 0 {
		iq = uU
		ir = q
		goto ay
	}
	R = uU
	U = O
	V = q
	goto g
c1:
	eC = 1227
	IK = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[318])))
	aM = Fn6228(m, IL)
	a = m.M
	if aM == 0 {
		cc = eC
		cd = q
		goto i
	}
	IM = m.G1
	IN = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[325])))
	uz = Fn6228(m, IN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = uz
	if uz != 0 {
		goto jy
	}
	uA = 0
	wR = aM
	wS = eC
	wT = q
	wU = uA
	wV = uA
	goto cQ
c2:
	ux = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ux {
		goto c3
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = uy
	if uy != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
c3:
	if uw == 0 {
		goto aA
	}
	goto c1
cZ:
	ut = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ut {
		goto jz
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ut + 1
jz:
	uu = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < uu {
		goto jA
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = uv
	if uv == 0 {
		iq = O
		ir = q
		goto ay
	}
jA:
	R = O
	U = O
	V = q
	goto g
ju:
	ub = 0
	uc = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ub <= uc {
		ud = uc
		goto jv
	}
	ig = 0
	de = ig
	df = ub
	dg = 1217
	dh = q
	di = ig
	dj = ig
	goto m
jw:
	ug = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ug {
		goto c4
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = uh
	if uh != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
c4:
	if uf != 0 {
		goto c1
	}
	ui = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ui
	ez = 1226
	Iy = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[318])))
	aL = Fn6228(m, Iz)
	a = m.M
	if aL == ui {
		cc = ez
		cd = q
		goto i
	}
	IA = m.G1
	IB = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[319])))
	c0 = Fn6228(m, IB)
	a = m.M
	if c0 == 0 {
		wN = ez
		wO = q
		wP = 0
		wQ = aL
		goto cR
	}
	IC = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	ID = m.G32
	if IC == ID {
		goto jB
	}
	eA = -2147483646
	bA = aL
	eB = an
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l23
	IE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = IE
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c0
	un = 0
	at = Fn6235(m, bA, eB, eA, un)
	a = m.M
	IF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn6160(m, IF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = un
	uo = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < uo {
		goto c5
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = up
	if up != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
c5:
	uq = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < uq {
		goto c6
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ur
	if ur != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
c6:
	if at != 0 {
		goto jC
	}
	uV = 0
	uW = ez
	goto c0
jB:
	ii = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ii
	c1 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	uj = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < uj {
		goto jD
	}
	*(*int32)(unsafe.Add(a, uint32(ii))) = uj + 1
jD:
	uk = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < uk {
		goto jE
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = uk + 1
jE:
	ij = 3
	ik = b + 112
	ul = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ul {
		eA = ij
		bA = c1
		eB = ik
		goto aB
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = um
	if um != 0 {
		eA = ij
		bA = c1
		eB = ik
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	eA = ij
	bA = c1
	eB = ik
	goto aB
jC:
	IG = m.G26
	if at == IG {
		goto c7
	}
	IH = m.G14
	if at == IH {
		goto c7
	}
	II = m.G5
	if at != II {
		goto jF
	}
c7:
	IJ = m.G26
	uw = base.B2i32(at == IJ)
	goto c2
jF:
	us = m.Env.PyObject_IsTrue(m, at)
	a = m.M
	if 0 <= us {
		uw = us
		goto c2
	}
	il = 0
	de = il
	df = at
	dg = ez
	dh = q
	di = il
	dj = il
	goto m
jy:
	IO = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	IP = m.G32
	if IO == IP {
		goto jG
	}
	eD = -2147483646
	bB = aM
	c4 = 0
	eE = an
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c4
	IQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = IQ
	au = Fn6235(m, bB, eE, eD, 0)
	a = m.M
	Fn6160(m, c4)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(b)+172))
	uF = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < uF {
		goto c8
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = uG
	if uG != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	uH = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < uH {
		goto c9
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = uI
	if uI != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
c9:
	if au == 0 {
		cc = eC
		cd = q
		goto i
	}
	IR = m.G26
	if au == IR {
		goto da
	}
	IS = m.G14
	if au == IS {
		goto da
	}
	IT = m.G5
	if au != IT {
		goto jH
	}
da:
	IU = m.G26
	uK = base.B2i32(au == IU)
jI:
	uL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < uL {
		goto db
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = uM
	if uM != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
db:
	if uK != 0 {
		goto aA
	}
	IV = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[252])))
	IW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uO = *(*int32)(unsafe.Add(a, uint32(IW)+76))
	if uO == 0 {
		goto jJ
	}
	IX = m.T0[uO].(func(*base.Module, int32, int32, int32) int32)(m, l0, uN, q)
	a = m.M
	uP = IX
jK:
	uQ = 0
	if uQ <= uP {
		goto aA
	}
	uV = uQ
	uW = 1228
	goto c0
jG:
	c2 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	uB = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < uB {
		goto jL
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = uB + 1
jL:
	uC = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < uC {
		goto jM
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = uC + 1
jM:
	im = 3
	in = b + 112
	uD = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < uD {
		eD = im
		bB = c2
		c4 = c3
		eE = in
		goto aC
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = uE
	if uE != 0 {
		eD = im
		bB = c2
		c4 = c3
		eE = in
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	eD = im
	bB = c2
	c4 = c3
	eE = in
	goto aC
jH:
	uJ = m.Env.PyObject_IsTrue(m, au)
	a = m.M
	if 0 <= uJ {
		uK = uJ
		goto jI
	}
	ip = 0
	de = ip
	df = au
	dg = eC
	dh = q
	di = ip
	dj = ip
	goto m
jJ:
	IY = m.Env.PyObject_SetAttr(m, l0, uN, q)
	a = m.M
	uP = IY
	goto jK
jc:
	I5 = m.Env.PyObject_SetAttr(m, l0, uX, R)
	a = m.M
	uZ = I5
	goto jd
je:
	I6 = m.G1
	u0 = *(*int32)(unsafe.Add(a, uint32(I6)+uint32(_consts[321])))
	I7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u1 = *(*int32)(unsafe.Add(a, uint32(I7)+72))
	if u1 == 0 {
		goto jN
	}
	I8 = m.T0[u1].(func(*base.Module, int32, int32) int32)(m, l0, u0)
	a = m.M
	aj = I8
jO:
	u2 = 1233
	if aj == 0 {
		bI = ai
		bJ = g
		bK = u2
		goto h
	}
	Ja = m.G26
	if aj == Ja {
		goto dc
	}
	Jb = m.G14
	if aj == Jb {
		goto dc
	}
	Jc = m.G5
	if aj != Jc {
		goto jP
	}
dc:
	Jd = m.G26
	u4 = base.B2i32(aj == Jd)
jQ:
	u5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < u5 {
		goto dd
	}
	u6 = u5 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = u6
	if u6 != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
dd:
	if u4 == 0 {
		goto jR
	}
	Je = m.G1
	Jf = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[298])))
	if Jf == 0 {
		goto de
	}
	Jg = m.G1
	Jh = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[302])))
	c6 = Fn6228(m, Jh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c6
	eF = 1234
	if c6 == 0 {
		bI = ai
		bJ = g
		bK = eF
		goto h
	}
	Ji = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	Jj = m.G32
	if Ji != Jj {
		eG = -2147483647
		c8 = 0
		eH = an
		goto aD
	}
	it = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	u7 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < u7 {
		goto jS
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = u7 + 1
jS:
	u8 = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < u8 {
		goto jT
	}
	*(*int32)(unsafe.Add(a, uint32(it))) = u8 + 1
jT:
	iu = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = it
	iv = 2
	iw = b + 112
	u9 = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < u9 {
		eG = iv
		c8 = c7
		eH = iw
		goto aD
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = va
	if va != 0 {
		eG = iv
		c8 = c7
		eH = iw
		goto aD
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
	eG = iv
	c8 = c7
	eH = iw
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c8
	Jk = *(*int32)(unsafe.Add(a, uint32(b)+172))
	av = Fn6235(m, Jk, eH, eG, 0)
	a = m.M
	Fn6160(m, c8)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(b)+172))
	vb = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < vb {
		goto df
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = vc
	if vc != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
df:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c9
	if av == c9 {
		iR = c9
		iS = eF
		goto aE
	}
	Jl = m.G26
	if av == Jl {
		goto dg
	}
	Jm = m.G14
	if av == Jm {
		goto dg
	}
	Jn = m.G5
	if av != Jn {
		goto jU
	}
dg:
	Jo = m.G26
	vi = base.B2i32(av == Jo)
jV:
	vj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < vj {
		goto dh
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = vk
	if vk != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
dh:
	if vi != 0 {
		goto de
	}
	iz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Jv = m.G33
	if iz != Jv {
		goto jW
	}
	vl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < vl {
		aQ = c
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = vl + 1
	aQ = c
di:
	wy = m.G1
	Ky = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Ky
	Kz = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Kz
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	KA = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	wz = KA + 42
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = wz
	wA = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	wB = wA<<25>>31 + int32(uint32(wA)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = wB
	wC = Fn6750(m, b+112, 3, wz, wB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = wC
	if wC != 0 {
		goto jX
	}
	iO = 0
	e2 = c9
	e3 = iO
	e4 = aQ
	e5 = g
	e6 = 1235
	e7 = iO
	e8 = iO
aF:
	t = e2
	u = R
	v = c
	j = 0
	k = e3
	l = e4
	w = e
	x = U
	y = d
	z = s
	A = i
	B = e5
	C = r
	D = K
	E = L
	F = h
	G = e6
	H = f
	I = V
	n = e7
	o = e8
	goto a
jN:
	I9 = m.Env.PyObject_GetAttr(m, l0, u0)
	a = m.M
	aj = I9
	goto jO
aE:
	e1 = 0
	e2 = iR
	e3 = e1
	e4 = e1
	e5 = g
	e6 = iS
	e7 = e1
	e8 = e1
	goto aF
w:
	fa = 0
	fb = eV
	fc = eW
	fd = eX
	fe = eY
	ff = eZ
	fg = e0
	goto av
jP:
	u3 = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	if 0 <= u3 {
		u4 = u3
		goto jQ
	}
	is = 0
	eV = is
	eW = aj
	eX = g
	eY = u2
	eZ = is
	e0 = is
	goto w
dj:
	J2 = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(J2)+uint32(_consts[252])))
	J3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vN = *(*int32)(unsafe.Add(a, uint32(J3)+72))
	if vN == 0 {
		goto jY
	}
	J4 = m.T0[vN].(func(*base.Module, int32, int32) int32)(m, l0, vM)
	a = m.M
	al = J4
jZ:
	vO = 1245
	if al == 0 {
		bI = ai
		bJ = ak
		bK = vO
		goto h
	}
	J6 = m.G26
	if al == J6 {
		goto dk
	}
	J7 = m.G14
	if al == J7 {
		goto dk
	}
	J8 = m.G5
	if al != J8 {
		goto j0
	}
dk:
	J9 = m.G26
	vQ = base.B2i32(al == J9)
j1:
	vR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < vR {
		goto dl
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = vS
	if vS != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
dl:
	vT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if vQ == 0 {
		goto j2
	}
	Ka = m.G1
	vU = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[285])))
	vV = *(*int32)(unsafe.Add(a, uint32(vT)+72))
	if vV == 0 {
		goto j3
	}
	Kb = m.T0[vV].(func(*base.Module, int32, int32) int32)(m, l0, vU)
	a = m.M
	bF = Kb
j4:
	vW = 1246
	if bF == 0 {
		bI = ai
		bJ = ak
		bK = vW
		goto h
	}
	Kd = m.G1
	Ke = *(*int32)(unsafe.Add(a, uint32(Kd)+uint32(_consts[326])))
	aO = m.Env.PyNumber_Add(m, Ke, bF)
	a = m.M
	if aO != 0 {
		goto j5
	}
	iH = 0
	fa = ai
	fb = iH
	fc = bF
	fd = ak
	fe = vW
	ff = iH
	fg = iH
	goto av
de:
	JH = m.G1
	vm = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[285])))
	JI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vn = *(*int32)(unsafe.Add(a, uint32(JI)+72))
	if vn == 0 {
		goto j6
	}
	JJ = m.T0[vn].(func(*base.Module, int32, int32) int32)(m, l0, vm)
	a = m.M
	eJ = JJ
j7:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eJ
	vo = 1237
	if eJ == 0 {
		bI = ai
		bJ = g
		bK = vo
		goto h
	}
	JL = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[327])))
	da = m.Env.PyNumber_Add(m, JM, eJ)
	a = m.M
	if da != 0 {
		goto j8
	}
	eK = 0
	fa = ai
	fb = eK
	fc = eK
	fd = g
	fe = vo
	ff = eK
	fg = eK
	goto av
jR:
	Jp = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[328])))
	Jq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vf = *(*int32)(unsafe.Add(a, uint32(Jq)+76))
	if vf == 0 {
		goto j9
	}
	Jr = m.G5
	Js = m.T0[vf].(func(*base.Module, int32, int32, int32) int32)(m, l0, ve, Jr)
	a = m.M
	vg = Js
ka:
	vh = 0
	if vh <= vg {
		ak = g
		goto dj
	}
	iR = vh
	iS = 1244
	goto aE
jU:
	vd = m.Env.PyObject_IsTrue(m, av)
	a = m.M
	if 0 <= vd {
		vi = vd
		goto jV
	}
	iy = 0
	eV = iy
	eW = av
	eX = g
	eY = eF
	eZ = iy
	e0 = iy
	goto w
j9:
	Jt = m.G5
	Ju = m.Env.PyObject_SetAttr(m, l0, ve, Jt)
	a = m.M
	vg = Ju
	goto ka
jW:
	Jw = m.G27
	if iz != Jw {
		goto kb
	}
	Jx = m.G27
	Jy = *(*int32)(unsafe.Add(a, uint32(Jx)+44))
	Jz = m.T0[Jy].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	eI = Jz
dm:
	if eI != 0 {
		aQ = eI
		goto di
	}
	iR = c9
	iS = 1235
	goto aE
kb:
	JA = m.G25
	if iz == JA {
		JB = m.G25
		JC = *(*int32)(unsafe.Add(a, uint32(JB)+44))
		JD = m.T0[JC].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		eI = JD
		goto dm
	}
	JE = m.G1
	JF = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[329])))
	JG = m.Env.PyObject_Format(m, c, JF)
	a = m.M
	eI = JG
	goto dm
j6:
	JK = m.Env.PyObject_GetAttr(m, l0, vm)
	a = m.M
	eJ = JK
	goto j7
j8:
	iA = *(*int32)(unsafe.Add(a, uint32(b)+172))
	vp = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < vp {
		goto dn
	}
	vq = vp + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = vq
	if vq != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
dn:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iB
	Fn6160(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iB
	eL = 1238
	JN = m.G1
	JO = *(*int32)(unsafe.Add(a, uint32(JN)+uint32(_consts[330])))
	aN = Fn6228(m, JO)
	a = m.M
	if aN != 0 {
		goto kc
	}
	vr = 0
	eO = vr
	eP = eL
	eQ = vr
aG:
	iF = 0
	t = iF
	u = R
	v = c
	j = iF
	k = eO
	l = iF
	w = e
	x = U
	y = d
	z = s
	A = i
	B = da
	C = r
	D = K
	E = L
	F = h
	G = eP
	H = f
	I = V
	n = iB
	o = eQ
	goto a
kd:
	JY = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(JY)+uint32(_consts[328])))
	JZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vI = *(*int32)(unsafe.Add(a, uint32(JZ)+76))
	if vI == 0 {
		goto ke
	}
	J0 = m.T0[vI].(func(*base.Module, int32, int32, int32) int32)(m, l0, vH, bE)
	a = m.M
	vJ = J0
kf:
	if 0 <= vJ {
		goto kg
	}
	dc = 0
	t = dc
	u = R
	v = c
	j = dc
	k = dc
	l = bE
	w = e
	x = U
	y = d
	z = s
	A = i
	B = da
	C = r
	D = K
	E = L
	F = h
	G = eL
	H = f
	I = V
	n = dc
	o = dc
	goto a
kc:
	JP = m.G1
	vs = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[321])))
	JQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vt = *(*int32)(unsafe.Add(a, uint32(JQ)+72))
	if vt == 0 {
		goto kh
	}
	JR = m.T0[vt].(func(*base.Module, int32, int32) int32)(m, l0, vs)
	a = m.M
	bC = JR
ki:
	if bC != 0 {
		goto kj
	}
	eO = aN
	eP = 1240
	eQ = 0
	goto aG
kh:
	JS = m.Env.PyObject_GetAttr(m, l0, vs)
	a = m.M
	bC = JS
	goto ki
kj:
	JT = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	JU = m.G32
	if JT == JU {
		goto kk
	}
	eM = -2147483648
	bd = aN
	eN = cr
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = da
	JV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = JV
	vy = m.G1
	JW = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = JW
	bD = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[332])))
	if bD != 0 {
		goto kl
	}
	eO = bd
	eP = eL
	eQ = bC
	goto aG
kk:
	iC = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = iC
	db = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	vu = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < vu {
		goto km
	}
	*(*int32)(unsafe.Add(a, uint32(iC))) = vu + 1
km:
	vv = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < vv {
		goto kn
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = vv + 1
kn:
	iD = 1
	iE = b + 112
	vw = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < vw {
		eM = iD
		bd = db
		eN = iE
		goto aH
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = vx
	if vx != 0 {
		eM = iD
		bd = db
		eN = iE
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	eM = iD
	bd = db
	eN = iE
	goto aH
kl:
	vz = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < vz {
		goto ko
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = vz + 1
ko:
	bE = m.Env.PyObject_Vectorcall(m, bd, eN, eM, bD)
	a = m.M
	JX = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn6160(m, JX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	vA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < vA {
		goto do
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = vB
	if vB != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
do:
	vC = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < vC {
		goto dp
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = vD
	if vD != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
dp:
	vE = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < vE {
		goto dq
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = vF
	if vF != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
dq:
	if bE != 0 {
		goto kd
	}
	vG = 0
	eO = vG
	eP = eL
	eQ = vG
	goto aG
ke:
	J1 = m.Env.PyObject_SetAttr(m, l0, vH, bE)
	a = m.M
	vJ = J1
	goto kf
kg:
	vK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < vK {
		goto dr
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = vL
	if vL != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
dr:
	ak = da
	goto dj
jY:
	J5 = m.Env.PyObject_GetAttr(m, l0, vM)
	a = m.M
	al = J5
	goto jZ
j0:
	vP = m.Env.PyObject_IsTrue(m, al)
	a = m.M
	if 0 <= vP {
		vQ = vP
		goto j1
	}
	iG = 0
	eV = iG
	eW = al
	eX = ak
	eY = vO
	eZ = iG
	e0 = iG
	goto w
kp:
	bI = wt
	bJ = ak
	bK = 1253
	goto h
x:
	wu = m.G5
	wv = *(*int32)(unsafe.Add(a, uint32(wu)))
	if 1073741823 < wv {
		wx = wu
		goto kq
	}
	ww = m.G5
	*(*int32)(unsafe.Add(a, uint32(ww))) = wv + 1
	wx = ww
kq:
	Ay = wx
	ds = eT
	gh = R
	gi = c
	dt = e
	du = U
	dv = d
	dw = s
	dx = i
	dy = ak
	dz = r
	dA = K
	dB = L
	dC = h
	dD = f
	dE = V
	goto dP
j2:
	Kt = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(Kt)+uint32(_consts[333])))
	wr = *(*int32)(unsafe.Add(a, uint32(vT)+76))
	if wr == 0 {
		goto kr
	}
	Ku = m.G5
	Kv = m.T0[wr].(func(*base.Module, int32, int32, int32) int32)(m, l0, wq, Ku)
	a = m.M
	ws = Kv
ks:
	wt = 0
	if ws < wt {
		goto kp
	}
	eT = 0
	goto x
j3:
	Kc = m.Env.PyObject_GetAttr(m, l0, vU)
	a = m.M
	bF = Kc
	goto j4
j5:
	vX = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < vX {
		goto ds
	}
	vY = vX + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = vY
	if vY != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ds:
	iI = 1247
	Kf = m.G1
	Kg = *(*int32)(unsafe.Add(a, uint32(Kf)+uint32(_consts[330])))
	aP = Fn6228(m, Kg)
	a = m.M
	if aP == 0 {
		eR = 0
		t = aO
		u = R
		v = c
		j = ai
		k = eR
		l = eR
		w = e
		x = U
		y = d
		z = s
		A = i
		B = ak
		C = r
		D = K
		E = L
		F = h
		G = iI
		H = f
		I = V
		n = eR
		o = eR
		goto a
	}
	Kh = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(Kh)+uint32(_consts[252])))
	Ki = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v0 = *(*int32)(unsafe.Add(a, uint32(Ki)+72))
	if v0 == 0 {
		goto kt
	}
	Kj = m.T0[v0].(func(*base.Module, int32, int32) int32)(m, l0, vZ)
	a = m.M
	bG = Kj
ku:
	if bG != 0 {
		goto kv
	}
	iJ = 0
	t = aO
	u = R
	v = c
	j = ai
	k = iJ
	l = iJ
	w = e
	x = U
	y = d
	z = s
	A = i
	B = ak
	C = r
	D = K
	E = L
	F = h
	G = 1249
	H = f
	I = V
	n = aP
	o = iJ
	goto a
kt:
	Kk = m.Env.PyObject_GetAttr(m, l0, vZ)
	a = m.M
	bG = Kk
	goto ku
kv:
	Kl = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	Km = m.G32
	if Kl == Km {
		goto kw
	}
	cb = aP
	v5 = -2147483648
	eS = 0
	v6 = cr
kx:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eS
	v7 = m.G1
	Kn = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Kn
	dd = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dd
	if dd != 0 {
		goto ky
	}
	wi = eS
	wj = cb
	wk = bG
kz:
	e2 = aO
	e3 = 0
	e4 = wi
	e5 = ak
	e6 = iI
	e7 = wj
	e8 = wk
	goto aF
kw:
	iK = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	iL = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	v1 = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < v1 {
		goto kA
	}
	*(*int32)(unsafe.Add(a, uint32(iL))) = v1 + 1
kA:
	v2 = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < v2 {
		goto kB
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = v2 + 1
kB:
	v3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < v3 {
		goto dt
	}
	v4 = v3 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = v4
	if v4 != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
dt:
	cb = iK
	v5 = 1
	eS = iL
	v6 = b + 112
	goto kx
kC:
	Kp = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(Kp)+uint32(_consts[333])))
	Kq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	wm = *(*int32)(unsafe.Add(a, uint32(Kq)+76))
	if wm == 0 {
		goto kD
	}
	Kr = m.T0[wm].(func(*base.Module, int32, int32, int32) int32)(m, l0, wl, bH)
	a = m.M
	wn = Kr
kE:
	if 0 <= wn {
		goto kF
	}
	iN = 0
	e2 = aO
	e3 = bH
	e4 = iN
	e5 = ak
	e6 = iI
	e7 = iN
	e8 = iN
	goto aF
ky:
	v8 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < v8 {
		v9 = dd
		goto kG
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = v8 + 1
	Ko = *(*int32)(unsafe.Add(a, uint32(b)+172))
	v9 = Ko
kG:
	bH = m.Env.PyObject_Vectorcall(m, cb, v6, v5, v9)
	a = m.M
	Fn6160(m, eS)
	a = m.M
	wa = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < wa {
		goto du
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = wb
	if wb != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
du:
	iM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	wc = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < wc {
		goto dv
	}
	wd = wc + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = wd
	if wd != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, iM)
	a = m.M
dv:
	we = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = we
	wf = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < wf {
		goto dw
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = wg
	if wg != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
dw:
	wh = 0
	if bH != 0 {
		goto kC
	}
	wi = wh
	wj = we
	wk = wh
	goto kz
kD:
	Ks = m.Env.PyObject_SetAttr(m, l0, wl, bH)
	a = m.M
	wn = Ks
	goto kE
kF:
	wo = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < wo {
		eT = aO
		goto x
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = wp
	if wp != 0 {
		eT = aO
		goto x
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	eT = aO
	goto x
kr:
	Kw = m.G5
	Kx = m.Env.PyObject_SetAttr(m, l0, wq, Kw)
	a = m.M
	ws = Kx
	goto ks
jX:
	wD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < wD {
		goto dx
	}
	wE = wD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = wE
	if wE != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
dx:
	iP = 0
	KB = m.G12
	KC = *(*int32)(unsafe.Add(a, uint32(KB)))
	KD = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn6291(m, KC, KD, iP, iP)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	wF = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < wF {
		goto dy
	}
	wG = wF + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = wG
	if wG != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
dy:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eU
	eV = eU
	eW = eU
	eX = g
	eY = eF
	eZ = iP
	e0 = eU
	goto w
bW:
	jo = *(*int32)(unsafe.Add(a, uint32(p)+4))
	K7 = m.G33
	if jo != K7 {
		goto kH
	}
	yp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < yp {
		aR = p
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = yp + 1
	aR = p
dz:
	Lj = m.G1
	yq = *(*int32)(unsafe.Add(a, uint32(Lj)+uint32(_consts[285])))
	Lk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	yr = *(*int32)(unsafe.Add(a, uint32(Lk)+72))
	if yr == 0 {
		goto kI
	}
	Ll = m.T0[yr].(func(*base.Module, int32, int32) int32)(m, l0, yq)
	a = m.M
	W = Ll
kJ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = W
	if W == 0 {
		goto aj
	}
	jp = *(*int32)(unsafe.Add(a, uint32(W)+4))
	Ln = m.G33
	if jp != Ln {
		goto kK
	}
	ys = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ys {
		goto kL
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ys + 1
kL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = W
kM:
	yt = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < yt {
		goto dA
	}
	yu = yt + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = yu
	if yu != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
dA:
	jq = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jq
	yv = m.G1
	Lz = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Lz
	LA = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = LA
	yw = *(*int32)(unsafe.Add(a, uint32(jq)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	LB = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	LC = *(*int32)(unsafe.Add(a, uint32(jq)+8))
	yx = 25
	yy = 31
	yz = 2
	yA = 7
	yB = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	bM = Fn6750(m, b+128, 4, LB+LC+10, yw<<(uint(yx)%32)>>(uint(yy)%32)+int32(uint32(yw)>>(uint(yz)%32))&yA|(yB<<(uint(yx)%32)>>(uint(yy)%32)+int32(uint32(yB)>>(uint(yz)%32))&yA))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bM
	if bM == 0 {
		goto aj
	}
	yC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < yC {
		goto dB
	}
	yD = yC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = yD
	if yD != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
dB:
	jr = *(*int32)(unsafe.Add(a, uint32(b)+172))
	yE = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < yE {
		goto dC
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = yF
	if yF != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
dC:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dn
	Fn6160(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dn
	LD = m.G1
	LE = *(*int32)(unsafe.Add(a, uint32(LD)+uint32(_consts[330])))
	bf = Fn6228(m, LE)
	a = m.M
	if bf != 0 {
		goto kN
	}
	bg = 0
	fU = bg
	fV = bg
	fW = bg
	fX = bg
	fY = bg
	fZ = bg
	f0 = i
	f1 = bM
	f2 = 1177
	f3 = bg
	f4 = dn
	f5 = bg
	goto r
hl:
	jk = *(*int32)(unsafe.Add(a, uint32(be)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jk
	dk = *(*int32)(unsafe.Add(a, uint32(be)+8))
	yc = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < yc {
		goto kO
	}
	*(*int32)(unsafe.Add(a, uint32(jk))) = yc + 1
kO:
	yd = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < yd {
		goto kP
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = yd + 1
kP:
	jl = 2
	jm = b + 112
	ye = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ye {
		fF = jm
		fG = jl
		bL = dk
		goto ak
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = yf
	if yf != 0 {
		fF = jm
		fG = jl
		bL = dk
		goto ak
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	fF = jm
	fG = jl
	bL = dk
	goto ak
hm:
	yj = 0
	yk = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	if yj <= yk {
		yl = yk
		goto hn
	}
	dl = 0
	yZ = dl
	y0 = dl
	y1 = dl
	y2 = 1173
	y3 = yj
	y4 = dl
	y5 = dl
	goto bP
ho:
	KW = m.G27
	if jn != KW {
		goto kQ
	}
	KX = m.G27
	KY = *(*int32)(unsafe.Add(a, uint32(KX)+44))
	KZ = m.T0[KY].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	dm = KZ
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dm
	if dm != 0 {
		bP = dm
		goto bU
	}
	goto bT
kQ:
	K0 = m.G25
	if jn == K0 {
		K1 = m.G25
		K2 = *(*int32)(unsafe.Add(a, uint32(K1)+44))
		K3 = m.T0[K2].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		dm = K3
		goto dD
	}
	K4 = m.G1
	K5 = *(*int32)(unsafe.Add(a, uint32(K4)+uint32(_consts[329])))
	K6 = m.Env.PyObject_Format(m, p, K5)
	a = m.M
	dm = K6
	goto dD
kH:
	K8 = m.G27
	if jo != K8 {
		goto kR
	}
	K9 = m.G27
	La = *(*int32)(unsafe.Add(a, uint32(K9)+44))
	Lb = m.T0[La].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	fH = Lb
dE:
	if fH != 0 {
		aR = fH
		goto dz
	}
	yX = cz
	yY = 1176
	goto bS
kR:
	Lc = m.G25
	if jo == Lc {
		Ld = m.G25
		Le = *(*int32)(unsafe.Add(a, uint32(Ld)+44))
		Lf = m.T0[Le].(func(*base.Module, int32) int32)(m, p)
		a = m.M
		fH = Lf
		goto dE
	}
	Lg = m.G1
	Lh = *(*int32)(unsafe.Add(a, uint32(Lg)+uint32(_consts[329])))
	Li = m.Env.PyObject_Format(m, p, Lh)
	a = m.M
	fH = Li
	goto dE
kI:
	Lm = m.Env.PyObject_GetAttr(m, l0, yq)
	a = m.M
	W = Lm
	goto kJ
kK:
	Lo = m.G27
	if jp != Lo {
		goto kS
	}
	Lp = m.G27
	Lq = *(*int32)(unsafe.Add(a, uint32(Lp)+44))
	Lr = m.T0[Lq].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	fI = Lr
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fI
	if fI == 0 {
		goto aj
	}
	goto kM
kS:
	Ls = m.G25
	if jp == Ls {
		Lt = m.G25
		Lu = *(*int32)(unsafe.Add(a, uint32(Lt)+44))
		Lv = m.T0[Lu].(func(*base.Module, int32) int32)(m, W)
		a = m.M
		fI = Lv
		goto dF
	}
	Lw = m.G1
	Lx = *(*int32)(unsafe.Add(a, uint32(Lw)+uint32(_consts[329])))
	Ly = m.Env.PyObject_Format(m, W, Lx)
	a = m.M
	fI = Ly
	goto dF
kN:
	LF = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	LG = m.G32
	if LF == LG {
		goto kT
	}
	fJ = -2147483648
	fK = cr
	bh = bf
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bM
	LH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = LH
	yK = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = LI
	bN = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[332])))
	if bN != 0 {
		goto kU
	}
	yQ = bh
kV:
	bO = 0
	fU = bO
	fV = bO
	fW = yQ
	fX = bO
	fY = bO
	fZ = bO
	f0 = i
	f1 = bM
	f2 = 1177
	f3 = bO
	f4 = dn
	f5 = bO
	goto r
kT:
	js = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = js
	do = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	yG = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < yG {
		goto kW
	}
	*(*int32)(unsafe.Add(a, uint32(js))) = yG + 1
kW:
	yH = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < yH {
		goto kX
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = yH + 1
kX:
	jt = 1
	ju = b + 112
	yI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < yI {
		fJ = jt
		fK = ju
		bh = do
		goto aI
	}
	yJ = yI + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = yJ
	if yJ != 0 {
		fJ = jt
		fK = ju
		bh = do
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	fJ = jt
	fK = ju
	bh = do
	goto aI
kY:
	Fn6160(m, i)
	a = m.M
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jv
	LK = m.Env.PyDict_SetItem(m, h, p, dp)
	a = m.M
	if jv <= LK {
		i = dp
		g = bM
		qq = ag
		qr = a6
		qs = p
		goto hd
	}
	goto hj
kU:
	yL = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < yL {
		goto kZ
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = yL + 1
kZ:
	dp = m.Env.PyObject_Vectorcall(m, bh, fK, fJ, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dp
	LJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn6160(m, LJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	yM = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < yM {
		goto dG
	}
	yN = yM + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = yN
	if yN != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
dG:
	yO = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < yO {
		goto dH
	}
	yP = yO + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = yP
	if yP != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
dH:
	if dp != 0 {
		goto kY
	}
	yQ = 0
	goto kV
fV:
	LT = *(*int32)(unsafe.Add(a, uint32(b)+172))
	LU = m.Env.PySet_Add(m, LT, ce)
	a = m.M
	if LU != 0 {
		cf = ce
		cg = ax
		ch = aa
		goto j
	}
	zO = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < zO {
		bZ = ax
		goto X
	}
	zP = zO + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = zP
	if zP != 0 {
		bZ = ax
		goto X
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	bZ = ax
	goto X
}
