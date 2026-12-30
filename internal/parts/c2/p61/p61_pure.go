//go:build !arm64 && !amd64

package p61

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p60"
	"unsafe"
)

func Fn761(m *base.Module, l0 int32) int32 {
	Fn755(m, l0)
	return 0
}
func Fn1096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, fB, b, fC, bc, bd, bU, fD, fE, C, ay, fF, fG, fH, az, bV int32
	var c, d, fI, fJ, fK, aA, fL, fM, fN, bW, bX, bY, fO, fP, i, be int32
	var fQ, bZ, fR, b0, fS, fT, p, bf, bg, fU, b1, fV, b2, fW, fX, D int32
	var b3, b4, fY, aj, b5, fZ, f0, f1, bh, b6, b7, b8, f2, bi, f3, ak int32
	var b9, ca, f4, f5, f6, cb, h, f7, cc, f8, cd, f9, ga, aB, bj, gb int32
	var ce, gc, cf, gd, ge, aC, cg, gf, gg, bk, bl, ch, ci, cj, ck, S int32
	var al, cl, cm, gh, cn, co, bm, cp, cq, bn, cr, cs, ct, cu, E, gi int32
	var cv, gj, cw, gk, gl, cx, aD, cy, cz, gm, cA, gn, cB, gp, gq, j int32
	var cC, gr, cD, gs, cE, gt, gu, u, cF, cG, cH, gv, cI, gw, cJ, gx int32
	var gy, cK, cL, cM, cN, gz, cO, gA, cP, gB, gC, q, cQ, bo, gD, cR int32
	var gE, cS, gF, gG, r, cT, cU, gH, cV, gI, cW, gJ, gK, cX, cY, cZ int32
	var c0, gL, c1, gM, c2, gN, gO, k, c3, gP, c4, gQ, c5, gR, gS, v int32
	var c6, c7, c8, gT, c9, gU, da, gV, gW, db, dc, dd, de, df, bp, F int32
	var gX, dg, gY, dh, gZ, g0, di, dj, dk, dl, dm, bq, G, g1, dn, g2 int32
	var do, g3, g4, dp, dq, dr, ds, g5, dt, g6, du, g7, g8, s, dv, br int32
	var g9, dw, ha, dx, hb, hc, t, dy, dz, hd, dA, he, dB, hf, hg, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, hh, dK, hi, hj, dL, bs, hk, dM, hl int32
	var dN, hm, hn, e, ho, dO, hp, dP, hq, hr, l, dQ, dR, H, hs, w int32
	var n, dS, ht, hu, am, an, dT, dU, bt, bu, dV, dW, aE, I, x, aF int32
	var hv, hw, f, dX, dY, dZ, d0, d1, d2, d3, hx, hy, hz, hA, d4, d5 int32
	var d6, T, hB, hC, hD, hE, d7, hF, hG, U, d8, d9, ea, V, hH, hI int32
	var bv, aG, y, eb, ec, ed, ee, hJ, hK, hL, hM, o, ef, eg, eh, hN int32
	var hO, bw, bx, ei, ej, ek, el, ao, W, em, en, aH, eo, ep, eq, er int32
	var es, by, et, eu, ap, aq, ar, ev, ew, bz, bA, bB, aI, bC, aJ, ex int32
	var bD, ey, X, hP, hQ, as, ez, Y, eA, Z, eB, aa, aK, hR, hS, at int32
	var hT, eC, eD, au, eE, g, eF, hU, eG, hV, eH, hW, hX, bE, aL, eI int32
	var eJ, hY, hZ, h0, h1, h2, h3, ab, h4, aM, aN, h5, h6, h7, bF, eK int32
	var eL, eM, eN, bG, eO, eP, eQ, eR, h8, h9, ia, eS, J, K, L, bH int32
	var aO, aP, bI, bJ, bK, bL, bM, eT, aQ, aR, aS, aT, aU, eU, eV, N int32
	var eW, eX, eY, ib, ic, bN, id, eZ, av, e0, e1, ie, ig, aV, bO, e2 int32
	var e3, e4, e5, e6, bP, aw, e7, ac, e8, e9, fa, fb, fc, fd, aW, fe int32
	var ff, fg, z, A, B, fh, bQ, fi, ad, ae, af, ag, ah, aX, aY, O int32
	var aZ, a0, a1, a2, fj, fk, fl, fm, a3, ai, a4, bR, a5, a6, fn, fo int32
	var fp, fq, fr, bS, a7, a8, a9, ba, fs, ft, P, Q, R, fu, fv, fw int32
	var fx, bb, fy, fz, fA, ax int32
	var ih int64
	_, _ = fH, fN
	bT = 0
	fB = m.G0
	b = fB - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bT
	fC = m.G1
	ih = *(*int64)(unsafe.Add(a, uint32(fC)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ih
	if l3 == bT {
		goto B
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc < 0 {
		goto b
	}
	if bc == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 57290
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 104795
	fL = m.G13
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, aA+104387, b)
	a = m.M
b:
	fA = m.G1
	Fn886(m, fA+57272, 1320, fA+2447)
	a = m.M
	ax = 0
f:
	m.G0 = b + 128
	return ax
g:
	if R == 0 {
		goto j
	}
	fu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fu {
		goto j
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fv
	if fv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	if Q == 0 {
		goto k
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fw {
		goto k
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fx
	if fx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bb == 0 {
		ax = P
		goto f
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fy {
		ax = P
		goto f
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fz
	if fz != 0 {
		ax = P
		goto f
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	ax = P
	goto f
D:
	fs = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fs {
		P = a8
		Q = a9
		R = ba
		goto g
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ft
	if ft != 0 {
		P = a8
		Q = a9
		R = ba
		goto g
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	P = a8
	Q = a9
	R = ba
	goto g
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if a6 == 0 {
		goto m
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fn {
		goto m
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fo
	if fo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
m:
	if ai == 0 {
		goto n
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fp {
		goto n
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fq
	if fq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
n:
	fr = m.G1
	Fn886(m, fr+57272, bR, fr+2447)
	a = m.M
	bS = 0
	if a3 == bS {
		P = bS
		Q = a4
		R = a5
		goto g
	}
	a7 = a3
	a8 = bS
	a9 = a4
	ba = a5
	goto D
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a2 == 0 {
		goto o
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fj {
		goto o
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fk
	if fk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
o:
	if O == 0 {
		goto p
	}
	fl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fl {
		goto p
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fm
	if fm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	a3 = aX
	ai = aY
	a4 = aZ
	bR = a0
	a5 = a1
	goto l
c:
	aX = ad
	aY = 0
	O = ae
	aZ = af
	a0 = ag
	a1 = ah
	goto h
q:
	fi = 0
	ad = bg
	ae = i
	af = fi
	ag = bQ
	ah = fi
	goto c
a:
	fh = 0
	ad = z
	ae = fh
	af = fh
	ag = A
	ah = B
	goto c
az:
	aW = 0
	Fn934(m, ac, aW, aW, aW)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fe {
		goto E
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ff
	if ff != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
E:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fg
	z = aW
	A = bN
	B = fg
	goto a
F:
	fd = 0
	z = fd
	A = fc
	B = fd
	goto a
G:
	eW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eW {
		goto H
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eX
	if eX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	eY = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ic
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	bN = 1328
	id = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(N)+16))
	av = Fn1025(m, b+104, 3, id+50, eZ<<25>>31+int32(uint32(eZ)>>2)&7)
	a = m.M
	if av == 0 {
		bQ = bN
		goto q
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e0 {
		goto I
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e1
	if e1 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ie = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ig = m.G22
	if ie == ig {
		goto aA
	}
	e6 = b + 64
	bP = 0
	aw = i
	e7 = -2147483647
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	ac = Fn895(m, aw, e6, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	Fn871(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < e8 {
		goto J
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = e9
	if e9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
J:
	fa = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fa {
		goto K
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fb
	if fb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
K:
	if ac != 0 {
		goto az
	}
	fc = bN
	goto F
aC:
	b8 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[3])))
	bi = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[4])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bi, f3)
	a = m.M
	if ak == 0 {
		goto aD
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b9 {
		h = ak
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = b9 + 1
	h = ak
L:
	f7 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[5])))
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if cd == 0 {
		goto aE
	}
	f9 = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	aB = f9
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	if aB != 0 {
		goto aG
	}
	bj = 0
	a3 = bj
	ai = h
	a4 = bj
	bR = 1330
	a5 = bj
	goto l
aH:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bY
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[6])))
	i = Fn883(m, fP)
	a = m.M
	if i != 0 {
		goto aI
	}
	be = 0
	a3 = bY
	ai = be
	a4 = be
	bR = 1328
	a5 = be
	goto l
aJ:
	if C == 0 {
		goto b
	}
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto b
r:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[5])))
	fK = m.Env.PyObject_HasAttrWithError(m, c, fJ)
	a = m.M
	switch fK + 1 {
	case 0:
		aX = d
		aY = d
		O = d
		aZ = d
		a0 = 1327
		a1 = d
		goto h
	case 1:
		goto aH
	default:
		goto aC
	}
B:
	if l2 != 1 {
		goto ay
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	bV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bV {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bV + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	c = az
	goto r
C:
	fD = m.G1
	fE = Fn978(m, l3, l1+l2<<2, b+104, b+56, l2, bc, fD+57290)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fE < 0 {
		goto aJ
	}
	if l2 != 0 {
		c = C
		goto r
	}
	if C != 0 {
		c = C
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ay = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay + 57290
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ay + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ay + 104795
	fF = m.G13
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_Format(m, fG, ay+104387, b+32)
	a = m.M
	goto b
ax:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	bU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bU {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bU + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	goto C
aI:
	fQ = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[7])))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fR)+72))
	if b0 == 0 {
		goto aM
	}
	fS = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	p = fS
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	bf = 1329
	bg = 0
	if p == bg {
		bQ = bf
		goto q
	}
	fU = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[8])))
	fV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fV)+72))
	if b2 == 0 {
		goto aO
	}
	fW = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, p, b1)
	a = m.M
	D = fW
aP:
	if D == 0 {
		bQ = bf
		goto q
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto M
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
M:
	fY = m.G1
	aj = m.Env.PyObject_Str(m, D)
	a = m.M
	if aj != 0 {
		goto aQ
	}
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b5
	b6 = b5
aR:
	b7 = 0
	aX = b6
	aY = D
	O = i
	aZ = b7
	a0 = bf
	a1 = b7
	goto h
aM:
	fT = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	p = fT
	goto aN
aO:
	fX = m.Env.PyObject_GetAttr(m, p, b1)
	a = m.M
	D = fX
	goto aP
aQ:
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[9])))
	f0 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	f1 = m.G25
	if f0 == f1 {
		*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
		N = aj
		goto G
	}
	bh = Fn1021(m, aj, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bh
	if bh != 0 {
		N = bh
		goto G
	}
	b6 = bg
	goto aR
N:
	z = d
	A = 1330
	B = 0
	goto a
aD:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto aS
	}
	f4 = m.G17
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, ca, f5)
	a = m.M
	if f6 == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	cb = Fn899(m, bi)
	a = m.M
	if cb == 0 {
		goto N
	}
	h = cb
	goto L
aE:
	ga = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	aB = ga
	goto aF
aG:
	gb = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[10])))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(gc)+72))
	if cf == 0 {
		goto aT
	}
	gd = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	aC = gd
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	cg = 1330
	if aC != 0 {
		goto aV
	}
	J = 0
	K = h
	L = cg
d:
	bH = 0
	aX = J
	aY = K
	O = bH
	aZ = bH
	a0 = L
	a1 = bH
	goto h
aT:
	ge = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	aC = ge
	goto aU
O:
	eU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eU {
		ad = aQ
		ae = aD
		af = aR
		ag = aT
		ah = aU
		goto c
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eV
	if eV != 0 {
		ad = aQ
		ae = aD
		af = aR
		ag = aT
		ah = aU
		goto c
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ad = aQ
	ae = aD
	af = aR
	ag = aT
	ah = aU
	goto c
s:
	eT = 0
	aQ = bK
	aR = eT
	aS = bL
	aT = bM
	aU = eT
	goto O
t:
	bK = 0
	bL = bI
	bM = bJ
	goto s
i:
	z = aO
	A = aP
	B = 0
	goto a
aV:
	gf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gg = m.G22
	if gf == gg {
		goto aW
	}
	S = 0
	al = h
	cl = b + 108
	cm = -2147483646
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	gh = Fn895(m, al, cl, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gh
	if S == 0 {
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto u
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cp = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cp {
		goto P
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = cq
	if cq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cr = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cr {
		goto Q
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = cs
	if cs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ct {
		goto R
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cu
	if cu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
R:
	E = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if E == 0 {
		fc = cg
		goto F
	}
	gi = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[11])))
	gj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(gj)+76))
	if cw == 0 {
		goto aY
	}
	gk = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, c, cv, E)
	a = m.M
	cx = gk
aZ:
	aD = 0
	if aD <= cx {
		goto a0
	}
	bI = E
	bJ = 1330
	goto t
aW:
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ch {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ch + 1
a1:
	ci = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ci {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ci + 1
a2:
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cj {
		goto S
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	S = bl
	al = bk
	cl = b + 104
	cm = 3
	goto aX
aY:
	gl = m.Env.PyObject_SetAttr(m, c, cv, E)
	a = m.M
	cx = gl
	goto aZ
a0:
	cy = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cy {
		goto T
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cz
	if cz != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	gm = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[11])))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(gn)+72))
	if cB == 0 {
		goto a3
	}
	gp = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, c, cA)
	a = m.M
	j = gp
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	if j != 0 {
		goto a5
	}
	cC = 0
	z = cC
	A = 1331
	B = cC
	goto a
a3:
	gq = m.Env.PyObject_GetAttr(m, c, cA)
	a = m.M
	j = gq
	goto a4
a5:
	gr = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[12])))
	gs = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(gs)+72))
	if cE == 0 {
		goto a6
	}
	gt = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, j, cD)
	a = m.M
	u = gt
a7:
	if u != 0 {
		goto a8
	}
	bI = j
	bJ = 1331
	goto t
a6:
	gu = m.Env.PyObject_GetAttr(m, j, cD)
	a = m.M
	u = gu
	goto a7
a8:
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cF {
		goto U
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cG
	if cG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
U:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cH
	gv = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[12])))
	gw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(gw)+76))
	if cJ == cH {
		goto a9
	}
	gx = m.T0[cJ].(func(*base.Module, int32, int32, int32) int32)(m, c, cI, u)
	a = m.M
	cK = gx
ba:
	cL = 0
	if cL <= cK {
		goto bb
	}
	J = cL
	K = u
	L = 1331
	goto d
a9:
	gy = m.Env.PyObject_SetAttr(m, c, cI, u)
	a = m.M
	cK = gy
	goto ba
bb:
	cM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cM {
		goto V
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cN
	if cN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
V:
	gz = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[11])))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(gA)+72))
	if cP == 0 {
		goto bc
	}
	gB = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, c, cO)
	a = m.M
	q = gB
bd:
	cQ = 1332
	bo = 0
	if q == bo {
		aO = bo
		aP = cQ
		goto i
	}
	gD = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[13])))
	gE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(gE)+72))
	if cS == 0 {
		goto be
	}
	gF = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, q, cR)
	a = m.M
	r = gF
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	if r == 0 {
		J = bo
		K = q
		L = cQ
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cT {
		goto W
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cU
	if cU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	gH = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[13])))
	gI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gI)+76))
	if cW == 0 {
		goto bg
	}
	gJ = m.T0[cW].(func(*base.Module, int32, int32, int32) int32)(m, c, cV, r)
	a = m.M
	cX = gJ
bh:
	cY = 0
	if cY <= cX {
		goto bi
	}
	bK = cY
	bL = r
	bM = 1332
	goto s
bc:
	gC = m.Env.PyObject_GetAttr(m, c, cO)
	a = m.M
	q = gC
	goto bd
be:
	gG = m.Env.PyObject_GetAttr(m, q, cR)
	a = m.M
	r = gG
	goto bf
bg:
	gK = m.Env.PyObject_SetAttr(m, c, cV, r)
	a = m.M
	cX = gK
	goto bh
bi:
	cZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cZ {
		goto X
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c0
	if c0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	gL = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[11])))
	gM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(gM)+72))
	if c2 == 0 {
		goto bj
	}
	gN = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, c, c1)
	a = m.M
	k = gN
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	if k != 0 {
		goto bl
	}
	c3 = 0
	z = c3
	A = 1333
	B = c3
	goto a
bj:
	gO = m.Env.PyObject_GetAttr(m, c, c1)
	a = m.M
	k = gO
	goto bk
bl:
	gP = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[14])))
	gQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if c5 == 0 {
		goto bm
	}
	gR = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, k, c4)
	a = m.M
	v = gR
bn:
	if v != 0 {
		goto bo
	}
	bI = k
	bJ = 1333
	goto t
bm:
	gS = m.Env.PyObject_GetAttr(m, k, c4)
	a = m.M
	v = gS
	goto bn
bo:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c6 {
		goto Y
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c7
	if c7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c8
	gT = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[14])))
	gU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gU)+76))
	if da == c8 {
		goto bp
	}
	gV = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, c, c9, v)
	a = m.M
	db = gV
bq:
	dc = 0
	if dc <= db {
		goto br
	}
	J = dc
	K = v
	L = 1333
	goto d
bp:
	gW = m.Env.PyObject_SetAttr(m, c, c9, v)
	a = m.M
	db = gW
	goto bq
br:
	dd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dd {
		goto Z
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = de
	if de != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	df = 1334
	bp = 0
	F = m.Env.PyList_New(m, bp)
	a = m.M
	if F == bp {
		aO = bp
		aP = df
		goto i
	}
	gX = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[15])))
	gY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(gY)+76))
	if dh == 0 {
		goto bs
	}
	gZ = m.T0[dh].(func(*base.Module, int32, int32, int32) int32)(m, c, dg, F)
	a = m.M
	di = gZ
bt:
	dj = 0
	if di < dj {
		J = dj
		K = F
		L = df
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dk {
		goto aa
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dl
	if dl != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	dm = 1335
	bq = 0
	G = m.Env.PyList_New(m, bq)
	a = m.M
	if G == bq {
		aO = bq
		aP = dm
		goto i
	}
	g1 = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[16])))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(g2)+76))
	if do == 0 {
		goto bu
	}
	g3 = m.T0[do].(func(*base.Module, int32, int32, int32) int32)(m, c, dn, G)
	a = m.M
	dp = g3
bv:
	dq = 0
	if dp < dq {
		J = dq
		K = G
		L = dm
		goto d
	}
	dr = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dr {
		goto ab
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ds
	if ds != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	g5 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[16])))
	g6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if du == 0 {
		goto bw
	}
	g7 = m.T0[du].(func(*base.Module, int32, int32) int32)(m, c, dt)
	a = m.M
	s = g7
bx:
	dv = 1336
	br = 0
	if s == br {
		aO = br
		aP = dv
		goto i
	}
	g9 = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[17])))
	ha = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(ha)+72))
	if dx == 0 {
		goto by
	}
	hb = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, s, dw)
	a = m.M
	t = hb
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	if t == 0 {
		J = br
		K = s
		L = dv
		goto d
	}
	dy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dy {
		goto ac
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dz
	if dz != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	hd = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[17])))
	he = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(he)+76))
	if dB == 0 {
		goto bA
	}
	hf = m.T0[dB].(func(*base.Module, int32, int32, int32) int32)(m, c, dA, t)
	a = m.M
	dC = hf
bB:
	dD = 0
	if dD <= dC {
		goto bC
	}
	bK = dD
	bL = t
	bM = 1336
	goto s
bs:
	g0 = m.Env.PyObject_SetAttr(m, c, dg, F)
	a = m.M
	di = g0
	goto bt
bu:
	g4 = m.Env.PyObject_SetAttr(m, c, dn, G)
	a = m.M
	dp = g4
	goto bv
bw:
	g8 = m.Env.PyObject_GetAttr(m, c, dt)
	a = m.M
	s = g8
	goto bx
by:
	hc = m.Env.PyObject_GetAttr(m, s, dw)
	a = m.M
	t = hc
	goto bz
bA:
	hg = m.Env.PyObject_SetAttr(m, c, dA, t)
	a = m.M
	dC = hg
	goto bB
bC:
	dE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dE {
		goto ad
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dF
	if dF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dG
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[18])))
	dJ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[19])))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(hh)+76))
	if dK == dG {
		goto bD
	}
	hi = m.T0[dK].(func(*base.Module, int32, int32, int32) int32)(m, c, dJ, dI)
	a = m.M
	dL = hi
bE:
	bs = 0
	if bs <= dL {
		goto bF
	}
	eS = 1337
bG:
	z = 0
	A = eS
	B = bs
	goto a
bD:
	hj = m.Env.PyObject_SetAttr(m, c, dJ, dI)
	a = m.M
	dL = hj
	goto bE
bF:
	hk = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[12])))
	hl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if dN == 0 {
		goto bH
	}
	hm = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, c, dM)
	a = m.M
	e = hm
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	if e != 0 {
		goto bJ
	}
	eS = 1338
	goto bG
bH:
	hn = m.Env.PyObject_GetAttr(m, c, dM)
	a = m.M
	e = hn
	goto bI
bJ:
	ho = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[20])))
	hp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(hp)+72))
	if dP == 0 {
		goto bK
	}
	hq = m.T0[dP].(func(*base.Module, int32, int32) int32)(m, c, dO)
	a = m.M
	l = hq
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	if l != 0 {
		goto bM
	}
	z = e
	A = 1339
	B = bs
	goto a
bK:
	hr = m.Env.PyObject_GetAttr(m, c, dO)
	a = m.M
	l = hr
	goto bL
bM:
	dQ = b + 108
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dR
	H = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn882(m, H, b+100, b+96, b+92)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(b)+120))
	w = dR
	n = hs
v:
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dS {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dS + 1
bN:
	ht = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hu = m.G22
	if ht == hu {
		goto bO
	}
	aE = -2147483647
	I = e
	x = 0
	aF = dQ
w:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hw
	f = Fn895(m, I, aF, aE)
	a = m.M
	if x == 0 {
		goto x
	}
	dX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dX {
		goto x
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dY
	if dY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	dZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dZ {
		goto ae
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d0
	if d0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ae:
	if f != 0 {
		goto bP
	}
	d1 = 0
	bz = w
	bA = d1
	bB = 1342
	aI = d1
	bC = n
af:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bC
	aJ = bz
	ex = bA
	bD = bB
	ey = aI
bQ:
	Fn871(m, ey)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	hP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn871(m, hP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn871(m, hQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	Fn871(m, ex)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(H)+88))
	*(*int32)(unsafe.Add(a, uint32(H)+88)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	if as != 0 {
		goto bR
	}
	ez = 0
	aa = ez
	aK = ez
y:
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[22])))
	at = Fn883(m, hS)
	a = m.M
	if at != 0 {
		goto bS
	}
	aM = aa
	aN = 1347
ag:
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn888(m, H, h5, h6, h7)
	a = m.M
	if aM == 0 {
		goto bT
	}
	aQ = e
	aR = aJ
	aS = aM
	aT = aN
	aU = l
	goto O
ah:
	aJ = f
	ex = 0
	bD = ev
	ey = ew
	goto bQ
bU:
	bz = f
	bA = 0
	bB = ap
	aI = aq
	bC = ar
	goto af
bO:
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	an = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dT {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dT + 1
bV:
	dU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dU {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dU + 1
bW:
	bt = 2
	bu = b + 104
	dV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dV {
		aE = bt
		I = am
		x = an
		aF = bu
		goto w
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dW
	if dW != 0 {
		aE = bt
		I = am
		x = an
		aF = bu
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aE = bt
	I = am
	x = an
	aF = bu
	goto w
bP:
	if w == 0 {
		goto z
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < d2 {
		goto z
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d3
	if d3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	hx = m.G12
	if f == hx {
		goto ai
	}
	hy = m.G11
	if f == hy {
		goto ai
	}
	hz = m.G5
	if f != hz {
		goto bX
	}
ai:
	hA = m.G12
	d6 = base.B2i32(f == hA)
bY:
	if d6 != 0 {
		goto bZ
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	hB = m.G50
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	Fn934(m, hC, T, T, T)
	a = m.M
	ev = 1344
	ew = T
	goto ah
e:
	goto bU
bX:
	d4 = 0
	d5 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if d4 <= d5 {
		d6 = d5
		goto bY
	}
	ap = 1343
	aq = d4
	ar = n
	goto e
bZ:
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[23])))
	if hE == 0 {
		goto aj
	}
	d7 = 1345
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[24])))
	U = Fn883(m, hG)
	a = m.M
	if U != 0 {
		goto b0
	}
	ap = d7
	aq = 0
	ar = n
	goto e
aj:
	bv = 1346
	aG = 0
	y = Fn896(m, f, aG, aG)
	a = m.M
	if y == aG {
		ap = bv
		aq = aG
		ar = n
		goto e
	}
	eb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+52))
	ed = *(*int32)(unsafe.Add(a, uint32(eb)+56))
	if ed == 0 {
		goto ak
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if ee == 0 {
		goto ak
	}
	hJ = m.T0[ee].(func(*base.Module, int32, int32) int32)(m, l, y)
	a = m.M
	o = hJ
al:
	if o != 0 {
		goto b1
	}
	ef = 0
	bz = f
	bA = y
	bB = bv
	aI = ef
	bC = ef
	goto af
b0:
	d8 = m.Env.PyObject_IsInstance(m, f, U)
	a = m.M
	if d8 == -1 {
		ap = d7
		aq = U
		ar = n
		goto e
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d9 {
		goto am
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ea
	if ea != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	if d8 != 0 {
		goto aj
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	hH = m.G52
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	Fn934(m, hI, V, V, V)
	a = m.M
	ev = 1345
	ew = V
	goto ah
ak:
	if ec == 0 {
		goto b2
	}
	hK = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	if hK != 0 {
		hL = Fn1023(m, l, y)
		a = m.M
		o = hL
		goto al
	}
b2:
	hM = Fn1024(m, l, y)
	a = m.M
	o = hM
	goto al
b1:
	eg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eg {
		goto an
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eh
	if eh != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
an:
	hN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hO = m.G22
	if hN == hO {
		goto b3
	}
	ao = o
	W = 0
	em = -2147483647
	en = dQ
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	aH = Fn895(m, ao, en, em)
	a = m.M
	if W == 0 {
		goto A
	}
	eo = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eo {
		goto A
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ep
	if ep != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
A:
	eq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eq {
		goto ao
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = er
	if er != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ao:
	if aH != 0 {
		goto b5
	}
	es = 0
	ap = bv
	aq = es
	ar = es
	goto e
b3:
	bw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ei {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ei + 1
b6:
	ej = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ej {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ej + 1
b7:
	ek = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ek {
		goto ap
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = el
	if el != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ap:
	ao = bw
	W = bx
	em = 2
	en = b + 104
	goto b4
b5:
	by = 0
	et = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < et {
		w = f
		n = by
		goto v
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eu
	if eu != 0 {
		w = f
		n = by
		goto v
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	w = f
	n = by
	goto v
bR:
	Y = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	eA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eA {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = eA + 1
b8:
	Z = *(*int32)(unsafe.Add(a, uint32(as)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	if Z == 0 {
		aa = Y
		aK = 0
		goto y
	}
	eB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eB {
		aa = Y
		aK = Z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = eB + 1
	aa = Y
	aK = Z
	goto y
bT:
	ad = e
	ae = 0
	af = aJ
	ag = aN
	ah = l
	goto c
b9:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eK = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eK {
		goto aq
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = eL
	if eL != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eM {
		goto ar
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eN
	if eN != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eO = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eO {
		goto as
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = eP
	if eP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eQ {
		goto at
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eR
	if eR != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ia = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn888(m, H, h8, h9, ia)
	a = m.M
	a7 = e
	a8 = bE
	a9 = aJ
	ba = l
	goto D
bS:
	hT = Fn924(m, aa, at)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eC {
		goto au
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eD
	if eD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
au:
	Fn925(m, H, aa, as, aK)
	a = m.M
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	if hT == au {
		aM = au
		aN = bD
		goto ag
	}
	eE = m.G1
	Fn886(m, eE+57272, bD, eE+2447)
	a = m.M
	Fn887(m, H, b+116, b+120, b+124)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eF {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eF + 1
ca:
	hU = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[25])))
	hV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if eH == 0 {
		goto cb
	}
	hW = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, g, eG)
	a = m.M
	bE = hW
cc:
	if bE != 0 {
		goto b9
	}
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Fn1031(m, aL, b+76, b+72, b+68)
	a = m.M
	Fn887(m, aL, b+88, b+84, b+80)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eI {
		goto av
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eJ
	if eJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
av:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn888(m, aL, hY, hZ, h0)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn925(m, aL, h1, h2, h3)
	a = m.M
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aM = h4
	aN = 1348
	goto ag
cb:
	hX = m.Env.PyObject_GetAttr(m, g, eG)
	a = m.M
	bE = hX
	goto cc
aA:
	aV = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aV
	bO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e2 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = e2 + 1
cd:
	e3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < e3 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = e3 + 1
ce:
	e4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e4 {
		goto aw
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e5
	if e5 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aw:
	e6 = b + 60
	bP = aV
	aw = bO
	e7 = 2
	goto aB
}
func Fn2684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cT, g1, b, g2, b8, b9, cU, g3, g4, K, bJ, g5, g6, g7, bK, cV int32
	var ca, cW, g8, cb, g9, aK, cX, bL, ha, hb, hc, cY, cZ, c0, hd, he int32
	var hf, c1, s, hg, hh, cc, cd, c2, c3, c4, c5, ai, aL, c6, c7, k int32
	var c8, c9, da, db, dc, hi, hj, dd, de, df, dg, dh, bM, bN, hk, di int32
	var dj, hl, ce, bO, bP, bQ, dk, bR, d, aM, aN, cf, n, o, L, i int32
	var dl, hm, hn, dm, ho, cg, dn, ch, do, ci, dp, cj, dq, dr, hp, hq int32
	var hr, ds, dt, du, hs, ck, ht, aO, dv, dw, hu, hv, hw, dx, t, hx int32
	var dy, hy, dz, hz, hA, aP, dA, dB, C, dC, hB, bS, hC, dD, hD, hE int32
	var dE, dF, dG, c, dH, dI, dJ, hF, dK, hG, dL, hH, hI, l, cl, dM int32
	var dN, hJ, hK, j, dO, cm, dP, dQ, dR, dS, dT, hL, dU, hM, dV, hN int32
	var hO, h, dW, dX, hP, cn, hQ, aQ, dY, dZ, hR, hS, hT, d0, u, hU int32
	var d1, hV, d2, hW, hX, aj, d3, d4, d5, hY, hZ, e, d6, d7, d8, d9 int32
	var ea, eb, ak, ec, ed, h0, ee, h1, co, h2, aR, ef, eg, h3, h4, h5 int32
	var h6, h7, eh, v, h8, ei, h9, ej, ia, ib, w, ek, ic, el, em, en int32
	var id, ie, cp, cq, eo, ep, eq, er, aS, es, al, et, p, eu, ev, ew int32
	var ex, ig, ih, ii, ij, ik, ey, il, ez, eA, eB, im, eC, eD, in, io int32
	var eE, ip, cr, iq, aT, eF, eG, ir, is, it, eH, x, iu, eI, iv, eJ int32
	var iw, ix, bT, eK, eL, aU, eM, eN, eO, cs, eP, iy, ct, iz, aV, eQ int32
	var eR, iA, iB, iC, iD, iE, eS, y, iF, eT, iG, eU, iH, iI, q, iJ int32
	var cu, eV, eW, eX, iK, cv, iL, aW, eY, eZ, iM, iN, iO, e0, z, iP int32
	var iQ, cw, cx, e1, e2, e3, e4, aX, am, e5, e6, aY, e7, e8, e9, fa int32
	var iR, iS, cy, cz, fb, fc, fd, fe, an, aZ, ff, fg, f, fh, fi, fj int32
	var fk, fl, fm, iT, iU, iV, iW, iX, fn, iY, fo, iZ, i0, i1, fp, D int32
	var i2, i3, cA, cB, fq, fr, fs, ft, cC, a0, fu, fv, ao, fw, fx, i4 int32
	var cD, i5, fy, fz, fA, fB, fC, g, i6, i7, i8, E, i9, fD, ja, fE int32
	var jb, jc, A, cE, fF, fG, jd, je, cF, cG, fH, fI, fJ, fK, a1, cH int32
	var fL, fM, r, fN, fO, jf, jg, jh, ji, jj, fP, fQ, jk, fR, fS, fT int32
	var jl, jm, jn, F, jo, fU, jp, fV, jq, jr, bU, js, fW, fX, fY, jt int32
	var a2, ju, fZ, jv, jw, cI, f0, jx, a3, jy, f1, jz, jA, f2, f3, f4 int32
	var cJ, cK, bV, cL, cM, bW, cN, cO, cP, bX, a4, bY, bZ, f5, f6, f7 int32
	var f8, f9, ga, N, O, P, Q, R, S, T, gb, gc, b0, gd, ap, aq int32
	var ar, as, at, au, av, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp int32
	var gq, gr, gs, gt, gu, gv, gw, gx, a5, a6, a7, a8, a9, ba, bb, bc int32
	var cQ, gy, U, V, W, X, Y, Z, gz, gA, gB, gC, gD, gE, gF, gG int32
	var bd, be, bf, bg, bh, bi, bj, bk, bl, gH, gI, aw, ax, ay, az, aA int32
	var aB, aC, aD, bm, bn, bo, bp, bq, br, bs, bt, bu, gJ, gK, aa, ab int32
	var ac, ad, ae, af, ag, ah, gL, gM, gN, gO, bv, bw, bx, by, bz, bA int32
	var aE, aF, aG, aH, aI, aJ, b1, b2, b3, b4, cR, b5, b6, gP, cS, bB int32
	var bC, bD, bE, bF, bG, gQ, gR, B, G, H, I, J, gS, gT, gU, gV int32
	var gW, gX, b7, gY, gZ, g0, bH, bI int32
	var jB int64
	_, _ = g7, hc
	cT = 0
	g1 = m.G0
	b = g1 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cT
	g2 = m.G1
	jB = *(*int64)(unsafe.Add(a, uint32(g2)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jB
	if l3 == cT {
		goto J
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b8 < 0 {
		goto b
	}
	if b8 == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto aP
	default:
	}
aQ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	bL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bL + 14913
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bL + 104795
	ha = m.G13
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = m.Env.PyErr_Format(m, hb, bL+104387, b)
	a = m.M
b:
	g0 = m.G1
	Fn2460(m, g0+14877, 361, g0+2690)
	a = m.M
	bH = b
	bI = 0
f:
	m.G0 = bH + 80
	return bI
c:
	if G == 0 {
		goto k
	}
	gS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gS {
		goto k
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gT
	if gT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	if I == 0 {
		goto l
	}
	gU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gU {
		goto l
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gV
	if gV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	if J == 0 {
		goto m
	}
	gW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gW {
		goto m
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gX
	if gX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	b7 = *(*int32)(unsafe.Add(a, uint32(B)+60))
	if b7 == 0 {
		bH = B
		bI = H
		goto f
	}
	gY = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gY {
		bH = B
		bI = H
		goto f
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gZ
	if gZ != 0 {
		bH = B
		bI = H
		goto f
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	bH = B
	bI = H
	goto f
n:
	gQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gQ {
		B = bC
		G = bD
		H = bE
		I = bF
		J = bG
		goto c
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gR
	if gR != 0 {
		B = bC
		G = bD
		H = bE
		I = bF
		J = bG
		goto c
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	B = bC
	G = bD
	H = bE
	I = bF
	J = bG
	goto c
o:
	gP = m.G1
	Fn2460(m, gP+14877, cR, gP+2690)
	a = m.M
	cS = 0
	if b2 == cS {
		B = b3
		G = b4
		H = cS
		I = b5
		J = b6
		goto c
	}
	bB = b2
	bC = b3
	bD = b4
	bE = cS
	bF = b5
	bG = b6
	goto n
p:
	b1 = 0
	b2 = b1
	b3 = b
	b4 = b1
	cR = 369
	b5 = b1
	b6 = b1
	goto o
q:
	hg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hh = m.G22
	if hg == hh {
		goto aR
	}
	ai = 0
	aL = s
	c6 = b + 68
	c7 = -2147483647
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	k = Fn2447(m, aL, c6, c7)
	a = m.M
	if ai == 0 {
		goto r
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c8 {
		goto r
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c9
	if c9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
r:
	da = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < da {
		goto L
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = db
	if db != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
L:
	if k == 0 {
		goto p
	}
	dc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hi = m.G37
	if dc == hi {
		goto aT
	}
	hj = m.G32
	if dc != hj {
		goto aU
	}
aT:
	dd = *(*int32)(unsafe.Add(a, uint32(k)))
	if dd <= 1073741823 {
		goto aV
	}
	bR = 0
	d = k
	aM = 0
s:
	aN = b + 68
	cf = 0
	n = cf
	o = cf
	L = bR
	i = cf
	dl = 1
aW:
	if aM != 0 {
		goto aX
	}
	hm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hn = m.G37
	dm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if hm != hn {
		goto aY
	}
	if dm <= L {
		goto g
	}
	ho = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(ho+L<<2)))
	dn = *(*int32)(unsafe.Add(a, uint32(cg)))
	if dn < 1073741824 {
		ci = cg
		dp = dn
		goto M
	}
	cj = cg
N:
	c = cj
	dH = L + 1
aZ:
	if n == 0 {
		goto t
	}
	dI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dI {
		goto t
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dJ
	if dJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	hF = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[27])))
	hG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(hG)+72))
	if dL == 0 {
		goto a0
	}
	hH = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, c, dK)
	a = m.M
	l = hH
a1:
	cl = 0
	if l == cl {
		goto O
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dM {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dM + 1
a2:
	dN = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	j = m.Env.PyObject_VectorcallMethod(m, hK, b+64, int32(-2147483646), int32(0))
	a = m.M
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dO {
		goto u
	}
	cm = dO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cm
	if cm != 0 {
		dQ = cm
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dP {
		goto u
	}
	dQ = dP
a3:
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dR
	if dR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if j == 0 {
		goto O
	}
	if dl&1 != 0 {
		goto v
	}
	dS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dS {
		goto v
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dT
	if dT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	hL = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[27])))
	hM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(hM)+72))
	if dV == 0 {
		goto a4
	}
	hN = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, c, dU)
	a = m.M
	h = hN
a5:
	if h == 0 {
		gy = cl
		goto P
	}
	dW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dW {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dW + 1
a6:
	dX = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[30])))
	cn = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[31])))
	hQ = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, hP, cn, hQ)
	a = m.M
	if aQ == 0 {
		goto a7
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dY {
		u = aQ
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dY + 1
	u = aQ
Q:
	hU = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[32])))
	hV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if d2 == 0 {
		goto a8
	}
	hW = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, u, d1)
	a = m.M
	aj = hW
a9:
	if aj != 0 {
		goto ba
	}
	ap = h
	aq = h
	ar = u
	as = d
	at = 372
	au = i
	av = 0
w:
	ge = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ge {
		gq = c
		gr = ap
		gs = ar
		gt = as
		gu = at
		gv = j
		gw = au
		gx = av
		goto bb
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gf
	if gf != 0 {
		a5 = c
		a6 = ar
		a7 = ap
		a8 = as
		a9 = at
		ba = j
		bb = au
		bc = av
		goto x
	}
	gg = c
	gh = ap
	gi = aq
	gj = ar
	gk = as
	gl = at
	gm = j
	gn = au
	gp = av
bc:
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
	gq = gg
	gr = gh
	gs = gj
	gt = gk
	gu = gl
	gv = gm
	gw = gn
	gx = gp
bb:
	a5 = gq
	a6 = gs
	a7 = gr
	a8 = gt
	a9 = gu
	ba = gv
	bb = gw
	bc = gx
x:
	cQ = 0
	if a8 == cQ {
		aw = a5
		ax = cQ
		ay = a6
		az = a7
		aA = a9
		aB = ba
		aC = bb
		aD = bc
		goto h
	}
	bd = a5
	be = cQ
	bf = a6
	bg = a7
	bh = a8
	bi = a9
	bj = ba
	bk = bb
	bl = bc
R:
	gH = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gH {
		aw = bd
		ax = be
		ay = bf
		az = bg
		aA = bi
		aB = bj
		aC = bk
		aD = bl
		goto h
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gI
	if gI != 0 {
		aw = bd
		ax = be
		ay = bf
		az = bg
		aA = bi
		aB = bj
		aC = bk
		aD = bl
		goto h
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aw = bd
	ax = be
	ay = bf
	az = bg
	aA = bi
	aB = bj
	aC = bk
	aD = bl
h:
	if az == 0 {
		aa = aw
		ab = ax
		ac = b
		ad = ay
		ae = aA
		af = aB
		ag = aC
		ah = aD
		goto y
	}
	bm = aw
	bn = ax
	bo = b
	bp = ay
	bq = az
	br = aA
	bs = aB
	bt = aC
	bu = aD
S:
	gJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gJ {
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = br
		af = bs
		ag = bt
		ah = bu
		goto y
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gK
	if gK != 0 {
		aa = bm
		ab = bn
		ac = bo
		ad = bp
		ae = br
		af = bs
		ag = bt
		ah = bu
		goto y
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aa = bm
	ab = bn
	ac = bo
	ad = bp
	ae = br
	af = bs
	ag = bt
	ah = bu
y:
	if ad == 0 {
		goto z
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gL {
		goto z
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gM
	if gM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
z:
	if ab == 0 {
		bv = aa
		bw = ac
		bx = ae
		by = af
		bz = ag
		bA = ah
		goto i
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gN {
		bv = aa
		bw = ac
		bx = ae
		by = af
		bz = ag
		bA = ah
		goto i
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gO
	if gO != 0 {
		bv = aa
		bw = ac
		bx = ae
		by = af
		bz = ag
		bA = ah
		goto i
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	bv = aa
	bw = ac
	bx = ae
	by = af
	bz = ag
	bA = ah
i:
	aE = bv
	aF = bw
	aG = by
	aH = bx
	aI = bz
	aJ = bA
d:
	b2 = aE
	b3 = aF
	b4 = aG
	cR = aH
	b5 = aI
	b6 = aJ
	goto o
bd:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto be
	}
	hd = m.G17
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = m.Env.PyErr_GivenExceptionMatches(m, c0, he)
	a = m.M
	if hf == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	c1 = Fn2463(m, cb)
	a = m.M
	if c1 == 0 {
		goto p
	}
	s = c1
	goto q
bf:
	if K == 0 {
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cY {
		goto b
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cZ
	if cZ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto b
A:
	cW = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[30])))
	cb = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[33])))
	g9 = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, g8, cb, g9)
	a = m.M
	if aK == 0 {
		goto bd
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cX {
		s = aK
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cX + 1
	s = aK
	goto q
J:
	if l2 != 1 {
		goto aQ
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cV {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cV + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bK
	ca = bK
	goto A
K:
	g3 = m.G1
	g4 = Fn2662(m, l3, l1+l2<<2, b+64, b+60, l2, b8, g3+14913)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if g4 < 0 {
		goto bf
	}
	if l2 != 0 {
		ca = K
		goto A
	}
	if K != 0 {
		ca = K
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bJ + 14913
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bJ + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bJ + 104795
	g5 = m.G13
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, bJ+104387, b+32)
	a = m.M
	goto b
aP:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < cU {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = cU + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b9
	goto K
aR:
	cc = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < c2 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = c2 + 1
bi:
	c3 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < c3 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = c3 + 1
bj:
	c4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c4 {
		goto T
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c5
	if c5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
T:
	ai = cd
	aL = cc
	c6 = b + 64
	c7 = 2
	goto aS
U:
	gG = 0
	bd = gz
	be = gG
	bf = gG
	bg = gA
	bh = gB
	bi = gC
	bj = gD
	bk = gE
	bl = gF
	goto R
a:
	gz = U
	gA = 0
	gB = V
	gC = W
	gD = X
	gE = Y
	gF = Z
	goto U
O:
	U = c
	V = d
	W = 371
	X = o
	Y = i
	Z = cl
	goto a
P:
	U = c
	V = d
	W = 372
	X = j
	Y = i
	Z = gy
	goto a
V:
	gd = 0
	ap = h
	aq = h
	ar = gd
	as = d
	at = 372
	au = i
	av = gd
	goto w
e:
	gb = *(*int32)(unsafe.Add(a, uint32(O)))
	if gb <= 1073741823 {
		goto bk
	}
	a5 = N
	a6 = 0
	a7 = 0
	a8 = P
	a9 = Q
	ba = R
	bb = S
	bc = T
	goto x
W:
	N = f5
	O = f6
	P = f7
	Q = f8
	R = f9
	S = ga
	T = 0
	goto e
X:
	if 1073741823 < ce {
		bR = bO
		d = bP
		aM = bQ
		goto s
	}
	dk = ce + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dk
	if dk != 0 {
		bR = bO
		d = bP
		aM = bQ
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bR = bO
	d = bP
	aM = bQ
	goto s
aU:
	dg = 369
	dh = 0
	bM = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if bM != 0 {
		goto bl
	}
	bN = 0
	N = dh
	O = k
	P = bN
	Q = dg
	R = bN
	S = bN
	T = bN
	goto e
aV:
	de = dd + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = de
	df = 0
	ce = de
	bO = df
	bP = k
	bQ = df
	goto X
bl:
	hk = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	di = *(*int32)(unsafe.Add(a, uint32(hk)+112))
	if di == 0 {
		dj = 0
		f5 = dh
		f6 = k
		f7 = bM
		f8 = dg
		f9 = dj
		ga = dj
		goto W
	}
	hl = *(*int32)(unsafe.Add(a, uint32(k)))
	ce = hl
	bO = -1
	bP = bM
	bQ = di
	goto X
bm:
	eC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eC {
		goto Y
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eD
	if eD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	in = m.G5
	io = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[30])))
	if j == in {
		goto bn
	}
	ip = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[31])))
	iq = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, eE, cr, iq)
	a = m.M
	if aT == 0 {
		goto bo
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eF {
		x = aT
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eF + 1
	x = aT
Z:
	iu = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[32])))
	iv = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(iv)+72))
	if eJ == 0 {
		goto bp
	}
	iw = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, x, eI)
	a = m.M
	bT = iw
bq:
	if bT != 0 {
		goto br
	}
	U = c
	V = x
	W = 380
	X = j
	Y = e
	Z = ak
	goto a
aa:
	U = n
	V = dF
	W = dG
	X = o
	Y = i
	Z = 0
	goto a
g:
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ds {
		goto ab
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dt
	if dt != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	du = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[30])))
	ck = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[31])))
	ht = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, hs, ck, ht)
	a = m.M
	if aO == 0 {
		goto bs
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dv {
		t = aO
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dv + 1
	t = aO
ac:
	hx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[32])))
	hy = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(hy)+72))
	if dz == 0 {
		goto bt
	}
	hz = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, t, dy)
	a = m.M
	aP = hz
bu:
	if aP != 0 {
		goto bv
	}
	dF = t
	dG = 376
	goto aa
aX:
	dq = m.T0[aM].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if dq != 0 {
		c = dq
		dH = L
		goto aZ
	}
	dr = m.Env.PyErr_Occurred(m)
	a = m.M
	if dr == 0 {
		goto g
	}
	hp = m.G27
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = Fn2484(m, dr, hq)
	a = m.M
	if hr != 0 {
		goto bw
	}
	dF = d
	dG = 369
	goto aa
M:
	*(*int32)(unsafe.Add(a, uint32(ci))) = dp + 1
	cj = ci
	goto N
aY:
	if dm <= L {
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(d+16+L<<2)))
	do = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < do {
		cj = ch
		goto N
	}
	ci = ch
	dp = do
	goto M
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
ad:
	b2 = n
	b3 = b
	b4 = o
	cR = 376
	b5 = i
	b6 = 0
	goto o
bs:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto bx
	}
	hu = m.G17
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_GivenExceptionMatches(m, dw, hv)
	a = m.M
	if hw == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	dx = Fn2463(m, ck)
	a = m.M
	if dx == 0 {
		goto ad
	}
	t = dx
	goto ac
bt:
	hA = m.Env.PyObject_GetAttr(m, t, dy)
	a = m.M
	aP = hA
	goto bu
bv:
	dA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dA {
		goto ae
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dB
	if dB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	C = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if C == 0 {
		dC = 0
		N = n
		O = aP
		P = dC
		Q = 376
		R = o
		S = i
		T = dC
		goto e
	}
	hB = m.G11
	bS = *(*int32)(unsafe.Add(a, uint32(hB)))
	if bS < 1073741824 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aP
	hC = m.G11
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = hC
af:
	hE = m.G11
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = hE
	dE = 0
	if n != 0 {
		bB = n
		bC = b
		bD = o
		bE = C
		bF = i
		bG = dE
		goto n
	}
	B = b
	G = o
	H = C
	I = i
	J = dE
	goto c
by:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aP
	dD = m.G11
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = dD
	*(*int32)(unsafe.Add(a, uint32(dD))) = bS + 1
	if bS == 1073741823 {
		goto af
	}
	hD = m.G11
	*(*int32)(unsafe.Add(a, uint32(hD))) = bS + 2
	goto af
a0:
	hI = m.Env.PyObject_GetAttr(m, c, dK)
	a = m.M
	l = hI
	goto a1
a4:
	hO = m.Env.PyObject_GetAttr(m, c, dU)
	a = m.M
	h = hO
	goto a5
a7:
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ == 0 {
		goto bz
	}
	hR = m.G17
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	hT = m.Env.PyErr_GivenExceptionMatches(m, dZ, hS)
	a = m.M
	if hT == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bz:
	d0 = Fn2463(m, cn)
	a = m.M
	if d0 == 0 {
		goto V
	}
	u = d0
	goto Q
a8:
	hX = m.Env.PyObject_GetAttr(m, u, d1)
	a = m.M
	aj = hX
	goto a9
ba:
	d3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d3 {
		goto ag
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d4
	if d4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	d5 = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	e = m.Env.PyObject_VectorcallMethod(m, hZ, b+64, int32(-2147483645), int32(0))
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d6 {
		goto ah
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d7
	if d7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	d8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d8 {
		goto ai
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d9
	if d9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ai:
	ea = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ea {
		goto aj
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eb
	if eb != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aj:
	ak = 0
	if e == ak {
		gy = ak
		goto P
	}
	if i == 0 {
		goto B
	}
	ec = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ec {
		goto B
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ed
	if ed != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	h0 = m.G5
	if j != h0 {
		goto ak
	}
	ee = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[30])))
	co = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[35])))
	h2 = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, h1, co, h2)
	a = m.M
	if aR == 0 {
		goto bA
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ef {
		v = aR
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = ef + 1
	v = aR
al:
	h8 = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[36])))
	h9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(h9)+72))
	if ej == 0 {
		goto bB
	}
	ia = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, v, ei)
	a = m.M
	w = ia
bC:
	ek = 373
	ic = m.G5
	if w != 0 {
		goto bD
	}
	el = 0
	bd = c
	be = v
	bf = el
	bg = el
	bh = d
	bi = ek
	bj = ic
	bk = e
	bl = ak
	goto R
ak:
	goto bm
bA:
	eg = m.Env.PyErr_Occurred(m)
	a = m.M
	if eg == 0 {
		goto am
	}
	h3 = m.G17
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = m.G5
	h6 = m.Env.PyErr_GivenExceptionMatches(m, eg, h4)
	a = m.M
	if h6 != 0 {
		goto bE
	}
	U = c
	V = d
	W = 373
	X = h5
	Y = e
	Z = ak
	goto a
am:
	h7 = m.G5
	eh = Fn2463(m, co)
	a = m.M
	if eh != 0 {
		v = eh
		goto al
	}
	U = c
	V = d
	W = 373
	X = h7
	Y = e
	Z = ak
	goto a
bE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
bB:
	ib = m.Env.PyObject_GetAttr(m, v, ei)
	a = m.M
	w = ib
	goto bC
bD:
	em = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < em {
		goto an
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = en
	if en != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	id = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ie = m.G22
	if id == ie {
		goto bF
	}
	aS = w
	es = -2147483647
	al = 0
	et = aN
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	p = Fn2447(m, aS, et, es)
	a = m.M
	if al == 0 {
		goto C
	}
	eu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eu {
		goto C
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ev
	if ev != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	ew = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ew {
		goto ao
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ex
	if ex != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ao:
	ig = m.G5
	if p != 0 {
		goto bH
	}
	U = c
	V = d
	W = ek
	X = ig
	Y = e
	Z = 0
	goto a
bF:
	cp = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eo = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < eo {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = eo + 1
bI:
	ep = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < ep {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = ep + 1
bJ:
	eq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eq {
		goto ap
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = er
	if er != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ap:
	aS = cp
	es = 2
	al = cq
	et = b + 64
	goto bG
bH:
	ih = m.G12
	if p == ih {
		goto aq
	}
	ii = m.G11
	if p == ii {
		goto aq
	}
	ij = m.G5
	if p != ij {
		goto bK
	}
aq:
	ik = m.G12
	ez = base.B2i32(p == ik)
bL:
	eA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eA {
		goto ar
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eB
	if eB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ar:
	im = m.G5
	if ez != 0 {
		n = c
		o = im
		L = dH
		i = e
		dl = 0
		goto aW
	}
	goto ak
bK:
	ey = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	il = m.G5
	if 0 <= ey {
		ez = ey
		goto bL
	}
	f5 = c
	f6 = p
	f7 = d
	f8 = 373
	f9 = il
	ga = e
	goto W
as:
	bv = c
	bw = b
	bx = 380
	by = j
	bz = e
	bA = 0
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(a4)+24)) = bX
	bB = c
	bC = b
	bD = j
	bE = a4
	bF = bY
	bG = bZ
	goto n
D:
	*(*int32)(unsafe.Add(a, uint32(bW))) = cM + 1
	bX = bW
	a4 = cN
	bY = cO
	bZ = cP
	goto j
bn:
	iy = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[35])))
	iz = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, eE, ct, iz)
	a = m.M
	if aV == 0 {
		goto bM
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eQ {
		y = aV
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eQ + 1
	y = aV
at:
	iF = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[37])))
	iG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(iG)+72))
	if eU == 0 {
		goto bN
	}
	iH = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, y, eT)
	a = m.M
	q = iH
bO:
	iJ = m.G5
	if q != 0 {
		goto bP
	}
	cu = 0
	bm = c
	bn = cu
	bo = b
	bp = cu
	bq = y
	br = 382
	bs = iJ
	bt = e
	bu = cu
	goto S
bo:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto bQ
	}
	ir = m.G17
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = m.Env.PyErr_GivenExceptionMatches(m, eG, is)
	a = m.M
	if it == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	eH = Fn2463(m, cr)
	a = m.M
	if eH == 0 {
		goto as
	}
	x = eH
	goto Z
bp:
	ix = m.Env.PyObject_GetAttr(m, x, eI)
	a = m.M
	bT = ix
	goto bq
br:
	eK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eK {
		goto au
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eL
	if eL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
au:
	aU = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if aU == 0 {
		eM = 0
		N = c
		O = bT
		P = eM
		Q = 380
		R = j
		S = e
		T = eM
		goto e
	}
	eN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eN {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eN + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(aU)+20)) = bT
	*(*int32)(unsafe.Add(a, uint32(aU)+16)) = j
	eO = 0
	cs = m.G11
	eP = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741824 <= eP {
		bX = cs
		a4 = aU
		bY = e
		bZ = eO
		goto j
	}
	cM = eP
	bW = cs
	cN = aU
	cO = e
	cP = eO
	goto D
E:
	aE = c
	aF = b
	aG = cL
	aH = 382
	aI = e
	aJ = 0
	goto d
bM:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR == 0 {
		goto bS
	}
	iA = m.G17
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	iC = m.G5
	iD = m.Env.PyErr_GivenExceptionMatches(m, eR, iB)
	a = m.M
	if iD == 0 {
		cL = iC
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	iE = m.G5
	eS = Fn2463(m, ct)
	a = m.M
	if eS == 0 {
		cL = iE
		goto E
	}
	y = eS
	goto at
bN:
	iI = m.Env.PyObject_GetAttr(m, y, eT)
	a = m.M
	q = iI
	goto bO
bP:
	eV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eV {
		goto av
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eW
	if eW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	eX = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[30])))
	cv = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[38])))
	iL = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, iK, cv, iL)
	a = m.M
	if aW == 0 {
		goto bT
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eY {
		z = aW
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = eY + 1
	z = aW
aw:
	iP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iQ = m.G22
	if iP == iQ {
		goto bU
	}
	aX = z
	am = 0
	e5 = -2147483647
	e6 = aN
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	aY = Fn2447(m, aX, e6, e5)
	a = m.M
	if am == 0 {
		goto F
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e7 {
		goto F
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e8
	if e8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
F:
	e9 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e9 {
		goto ax
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fa
	if fa != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ax:
	if aY == 0 {
		goto G
	}
	iR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	iS = m.G22
	if iR == iS {
		goto bW
	}
	an = 0
	aZ = q
	ff = -2147483647
	fg = aN
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	f = Fn2447(m, aZ, fg, ff)
	a = m.M
	if an == 0 {
		goto H
	}
	fh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fh {
		goto H
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fi
	if fi != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
H:
	fj = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fj {
		goto ay
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fk
	if fk != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ay:
	fl = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fl {
		goto az
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fm
	if fm != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
az:
	iT = m.G5
	if f == 0 {
		cL = iT
		goto E
	}
	iU = m.G12
	if f == iU {
		goto aA
	}
	iV = m.G11
	if f == iV {
		goto aA
	}
	iW = m.G5
	if f != iW {
		goto bY
	}
aA:
	iX = m.G12
	fo = base.B2i32(f == iX)
bZ:
	if fo == 0 {
		g = e
		goto aB
	}
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[39])))
	i1 = m.G5
	fp = 384
	D = Fn2441(m, i0)
	a = m.M
	if D == 0 {
		cJ = i1
		cK = fp
		goto I
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	i3 = m.G22
	if i2 == i3 {
		goto b0
	}
	cC = 0
	a0 = D
	fu = -2147483647
	fv = aN
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cC
	ao = Fn2447(m, a0, fv, fu)
	a = m.M
	Fn2410(m, cC)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fw {
		goto aC
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fx
	if fx != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aC:
	i4 = m.G5
	if ao == 0 {
		cJ = i4
		cK = fp
		goto I
	}
	cD = 0
	i5 = m.G5
	fy = Fn2657(m, ao, cD, cD)
	a = m.M
	if fy != 0 {
		goto b2
	}
	gz = c
	gA = cD
	gB = ao
	gC = 384
	gD = i5
	gE = e
	gF = f
	goto U
G:
	bV = 0
	ap = bV
	aq = q
	ar = bV
	as = bV
	at = 382
	au = e
	av = bV
	goto w
bT:
	eZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eZ == 0 {
		goto b3
	}
	iM = m.G17
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_GivenExceptionMatches(m, eZ, iN)
	a = m.M
	if iO == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	e0 = Fn2463(m, cv)
	a = m.M
	if e0 == 0 {
		goto G
	}
	z = e0
	goto aw
bU:
	cw = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(z)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < e1 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = e1 + 1
b4:
	e2 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < e2 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = e2 + 1
b5:
	e3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e3 {
		goto aD
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e4
	if e4 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aD:
	aX = cw
	am = cx
	e5 = 2
	e6 = b + 64
	goto bV
bW:
	cy = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fb {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fb + 1
b6:
	fc = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fc {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fc + 1
b7:
	fd = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fd {
		goto aE
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fe
	if fe != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aE:
	an = cz
	aZ = cy
	ff = 2
	fg = b + 64
	goto bX
I:
	aE = c
	aF = b
	aG = cJ
	aH = cK
	aI = e
	aJ = f
	goto d
bY:
	fn = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	iY = m.G5
	if 0 <= fn {
		fo = fn
		goto bZ
	}
	cJ = iY
	cK = 383
	goto I
aB:
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[35])))
	i8 = m.G5
	E = Fn2441(m, i7)
	a = m.M
	if E == 0 {
		f4 = i8
		goto aF
	}
	i9 = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[40])))
	ja = *(*int32)(unsafe.Add(a, uint32(E)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(ja)+72))
	if fE == 0 {
		goto b8
	}
	jb = m.T0[fE].(func(*base.Module, int32, int32) int32)(m, E, fD)
	a = m.M
	A = jb
b9:
	if A != 0 {
		goto ca
	}
	cE = 0
	ap = cE
	aq = E
	ar = cE
	as = cE
	at = 387
	au = g
	av = f
	goto w
b0:
	cA = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(D)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < fq {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = fq + 1
cb:
	fr = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < fr {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = fr + 1
cc:
	fs = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fs {
		goto aG
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ft
	if ft != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aG:
	cC = cB
	a0 = cA
	fu = 2
	fv = b + 64
	goto b1
b2:
	fz = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fz {
		goto aH
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fA
	if fA != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aH:
	fB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fB {
		goto aI
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fC
	if fC != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aI:
	g = fy
	goto aB
aF:
	aE = c
	aF = b
	aG = f4
	aH = 387
	aI = g
	aJ = f
	goto d
b8:
	jc = m.Env.PyObject_GetAttr(m, E, fD)
	a = m.M
	A = jc
	goto b9
ca:
	fF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fF {
		goto aJ
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fG
	if fG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aJ:
	jd = *(*int32)(unsafe.Add(a, uint32(A)+4))
	je = m.G22
	if jd == je {
		goto cd
	}
	a1 = A
	cH = 0
	fL = -2147483647
	fM = aN
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cH
	r = Fn2447(m, a1, fM, fL)
	a = m.M
	Fn2410(m, cH)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fN {
		goto aK
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fO
	if fO != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aK:
	jf = m.G5
	if r == 0 {
		f4 = jf
		goto aF
	}
	jg = m.G12
	if r == jg {
		goto aL
	}
	jh = m.G11
	if r == jh {
		goto aL
	}
	ji = m.G5
	if r != ji {
		goto cf
	}
aL:
	jj = m.G12
	fR = base.B2i32(r == jj)
cg:
	fS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fS {
		goto aM
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fT
	if fT != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aM:
	if fR == 0 {
		goto ch
	}
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[31])))
	jn = m.G5
	F = Fn2441(m, jm)
	a = m.M
	if F != 0 {
		goto ci
	}
	aE = c
	aF = b
	aG = jn
	aH = 388
	aI = g
	aJ = f
	goto d
cd:
	cF = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fH = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fH {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fH + 1
cj:
	fI = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < fI {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = fI + 1
ck:
	fJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fJ {
		goto aN
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fK
	if fK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aN:
	a1 = cF
	cH = cG
	fL = 2
	fM = b + 64
	goto ce
cf:
	fP = 0
	fQ = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	jk = m.G5
	if fP <= fQ {
		fR = fQ
		goto cg
	}
	aw = c
	ax = 0
	ay = fP
	az = r
	aA = 387
	aB = jk
	aC = g
	aD = f
	goto h
ch:
	jx = m.G5
	a3 = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if a3 != 0 {
		goto cl
	}
	aE = c
	aF = b
	aG = jx
	aH = 389
	aI = g
	aJ = f
	goto d
ci:
	jo = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[32])))
	jp = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(jp)+72))
	if fV == 0 {
		goto cm
	}
	jq = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, F, fU)
	a = m.M
	bU = jq
cn:
	js = m.G5
	if bU != 0 {
		goto co
	}
	fW = 0
	bm = c
	bn = fW
	bo = b
	bp = fW
	bq = F
	br = 388
	bs = js
	bt = g
	bu = f
	goto S
cm:
	jr = m.Env.PyObject_GetAttr(m, F, fU)
	a = m.M
	bU = jr
	goto cn
co:
	fX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fX {
		goto aO
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fY
	if fY != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aO:
	jt = m.G5
	a2 = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if a2 == 0 {
		N = c
		O = bU
		P = 0
		Q = 388
		R = jt
		S = g
		T = f
		goto e
	}
	ju = m.G12
	fZ = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < fZ {
		goto cp
	}
	jv = m.G12
	*(*int32)(unsafe.Add(a, uint32(jv))) = fZ + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(a2)+20)) = bU
	jw = m.G12
	*(*int32)(unsafe.Add(a, uint32(a2)+16)) = jw
	cI = m.G11
	f0 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if f0 < 1073741824 {
		cM = f0
		bW = cI
		cN = a2
		cO = g
		cP = f
		goto D
	}
	bX = cI
	a4 = a2
	bY = g
	bZ = f
	goto j
cl:
	jy = m.G11
	f1 = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < f1 {
		goto cq
	}
	jz = m.G11
	*(*int32)(unsafe.Add(a, uint32(jz))) = f1 + 1
cq:
	jA = m.G11
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = jA
	f2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f2 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f2 + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(a3)+20)) = g
	f3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if f3 < 1073741824 {
		cM = f3
		bW = f
		cN = a3
		cO = g
		cP = f
		goto D
	}
	bX = f
	a4 = a3
	bY = g
	bZ = f
	goto j
bk:
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gc
	b0 = 0
	if gc != 0 {
		a5 = N
		a6 = b0
		a7 = b0
		a8 = P
		a9 = Q
		ba = R
		bb = S
		bc = T
		goto x
	}
	gg = N
	gh = b0
	gi = O
	gj = b0
	gk = P
	gl = Q
	gm = R
	gn = S
	gp = T
	goto bc
}
func Fn3924(m *base.Module, l0 int32) int32 {
	a := m.M
	var eW, d, eX, bm, eY, eZ, e0, bn, bo, az, aM, bp, bq, br, bs, bt int32
	var bu, aN, e1, e2, e3, e4, aO, bv, aP, bw, e5, bx, aQ, e6, by, e7 int32
	var bz, bA, bB, bC, bD, bE, bF, aR, q, af, bG, bH, aS, e8, e9, Q int32
	var aA, G, fa, fb, bI, bJ, fc, bK, bL, aT, ag, fd, fe, aU, aB, aV int32
	var aW, aC, aD, aX, aE, aY, aZ, ff, fg, bM, bN, aF, fh, aG, bO, bP int32
	var fi, bQ, bR, fj, ah, bS, fk, bT, fl, bU, fm, bV, fn, bW, bX, bY int32
	var a0, bZ, fo, fp, fq, b0, b1, fr, b2, fs, ft, b3, ai, b4, b5, b6 int32
	var b7, fu, fv, b8, fw, fx, fy, fz, a1, fA, fB, fC, fD, a2, fE, fF int32
	var b9, fG, fH, y, a3, fI, fJ, fK, aj, fL, fM, aH, R, ca, cb, fN int32
	var fO, fP, cc, cd, ce, fQ, a4, fR, H, cf, fS, cg, S, ch, fT, fU int32
	var fV, ci, cj, ck, cl, a5, fW, fX, a6, fY, v, cm, cn, aI, co, T int32
	var cp, fZ, f0, f1, cq, cr, U, cs, f2, f3, f4, ct, cu, cv, cw, a7 int32
	var f5, f6, a8, f7, w, cx, cy, aJ, cz, V, cA, f8, f9, ga, cB, cC int32
	var W, cD, gb, gc, gd, cE, cF, cG, cH, cI, ge, a9, gf, I, cJ, gg int32
	var cK, X, cL, gh, gi, gj, cM, cN, cO, cP, ba, gk, gl, cQ, gm, J int32
	var cR, gn, cS, Y, cT, gp, gq, gr, cU, cV, cW, cX, bb, gs, gt, cY int32
	var gu, K, cZ, gv, c0, Z, c1, gw, gx, gy, c2, c3, c4, c5, gz, gA int32
	var x, gB, gC, gD, gE, c6, c7, c8, c9, da, bc, gF, gG, gH, L, db int32
	var gI, dc, aa, dd, gJ, gK, gL, de, df, dg, dh, bd, gM, gN, gO, N int32
	var di, gP, dj, ab, dk, gQ, gR, gS, dl, dm, dn, do, dp, gT, gU, s int32
	var dq, ak, gV, gW, gX, gY, A, gZ, g0, g1, g2, dr, g3, g4, ds, dt int32
	var du, dv, dw, dx, g5, g6, O, g7, dy, dz, g8, g9, ha, dA, dB, dC int32
	var dD, dE, hb, hc, al, ac, dF, dG, dH, dI, hd, he, hf, dJ, dK, p int32
	var dL, am, dM, hg, hh, hi, dN, dO, hj, hk, hl, dP, dQ, hm, hn, ho int32
	var be, dR, hp, hq, hr, an, hs, ht, hu, hv, B, hw, ao, dS, hx, hy int32
	var hz, dT, dU, r, aK, dV, hA, hB, hC, dW, hD, hE, hF, dX, hG, hH int32
	var hI, ap, hJ, hK, hL, hM, C, hN, aq, dY, dZ, hO, hP, hQ, d0, d1 int32
	var n, d2, ad, d3, hR, hS, hT, d4, d5, hU, hV, hW, d6, d7, hX, hY int32
	var hZ, d8, d9, h0, h1, h2, bf, ea, h3, h4, h5, ar, h6, h7, h8, h9 int32
	var D, ia, as, eb, ib, ic, id, ec, ed, o, ee, ie, ig, ih, ii, i int32
	var ef, P, eg, ij, ik, il, eh, ei, im, in, io, ej, ek, ip, iq, ir int32
	var el, em, is, it, iu, en, eo, iv, iw, ix, ep, iy, iz, iA, at, iB int32
	var iC, iD, iE, z, iF, eq, er, es, et, eu, ev, ew, ex, iG, iH, iI int32
	var ey, ez, ae, eA, eB, iJ, iK, iL, eC, eD, E, F, j, k, l, f int32
	var e, g, h, eE, eF, au, av, aw, eG, eH, ax, ay, t, u, eI, eJ int32
	var eK, bg, bh, eL, eM, iM, iN, iO, bi, bj, eN, eO, eP, eQ, b, c int32
	var iP, eR, iQ, iR, bk, eS, aL, iS, eT, eU, iT, iU, iV, iW, iX, iY int32
	var eV, bl int32
	_, _, _, _, _, _, _ = e5, gZ, g7, hw, hN, ia, iF
	eW = m.G0
	d = eW - 256
	m.G0 = d
	eX = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[41])))
	if bm == 0 {
		goto ab
	}
	if bm != l0 {
		goto ac
	}
	bl = 0
n:
	m.G0 = d + 256
	return bl
ab:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bn {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bn + 1
ad:
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[41]))) = l0
	az = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[42]))) = az
	aM = 0
	if az != 0 {
		goto ae
	}
	b = 1
	c = aM
a:
	iP = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[41])))
	if eR == 0 {
		goto af
	}
	iQ = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[42])))
	if c^1|base.B2i32(iR == 0) != 0 {
		aL = eR
		goto ag
	}
	bk = m.G1
	Fn3936(m, bk+48838, b, bk+2407)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[41])))
	if eS == 0 {
		goto e
	}
	aL = eS
ag:
	iS = m.G1
	*(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[41]))) = 0
	eT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eT {
		goto e
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eU
	if eU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
e:
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[41])))
	if iY != 0 {
		goto ah
	}
	eV = -1
ai:
	bl = eV
	goto n
ac:
	eY = m.G1
	eZ = m.G6
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	m.Env.PyErr_SetString(m, e0, eY+103321)
	a = m.M
	bl = -1
	goto n
ae:
	bp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bp {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bp + 1
aj:
	bq = m.G1
	br = m.Env.PyImport_AddModuleRef(m, bq+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[43]))) = br
	if br == 0 {
		b = 1
		c = aM
		goto a
	}
	bs = m.G1
	bt = m.Env.PyImport_AddModuleRef(m, bs+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[44]))) = bt
	if bt == 0 {
		b = 1
		c = aM
		goto a
	}
	bu = 0
	aN = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[41])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[43])))
	e3 = m.Env.PyObject_SetAttrString(m, e1, aN+79008, e2)
	a = m.M
	if !(bu <= e3) {
		b = 1
		c = bu
		goto a
	}
	e4 = m.G7
	aO = *(*int32)(unsafe.Add(a, uint32(e4)))
	if aO&-65536 == 51314688 {
		goto ak
	}
	bv = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(aO) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(aO)>>(uint(bv)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aP + 48843
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aP + 43003
	bw = d + 48
	e5 = m.Env.PyOS_snprintf(m, bw, int32(200), aP+57353, d+bv)
	a = m.M
	bx = 1
	aQ = 0
	e6 = m.Env.PyErr_WarnEx(m, aQ, bw, bx)
	a = m.M
	if e6 < aQ {
		b = bx
		c = aQ
		goto a
	}
ak:
	by = 0
	e7 = m.G1
	bz = m.Env.PyTuple_New(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[45]))) = bz
	if bz == 0 {
		b = 1
		c = by
		goto a
	}
	bA = 0
	bB = m.G1
	bC = m.Env.PyBytes_FromStringAndSize(m, bB+104795, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[46]))) = bC
	if bC == 0 {
		b = 1
		c = bA
		goto a
	}
	bD = 0
	bE = m.G1
	bF = m.Env.PyUnicode_FromStringAndSize(m, bE+104795, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[47]))) = bF
	if bF == 0 {
		b = 1
		c = bD
		goto a
	}
	aR = 0
	q = m.Env.PyBytes_FromStringAndSize(m, aR, int32(2052))
	a = m.M
	if q == aR {
		b = 1
		c = aR
		goto a
	}
	af = q + 16
	bG = 0
	bH = bG
	aS = bG
al:
	e8 = m.G1
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(e8+305952+aS))))
	Q = bH
	aA = e9 | 65280
	G = aS + 1
am:
	if aA&1 == 0 {
		goto an
	}
	fa = m.G1
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(fa+305952+G))))
	*(*uint8)(unsafe.Add(a, uint32(af+Q))) = uint8(fb)
	bI = 1
	aC = Q + bI
	aD = G + bI
ao:
	if 2052 <= uint32(aC) {
		goto ap
	}
	if aA&512 == 0 {
		bH = aC
		aS = aD
		goto al
	}
	Q = aC
	aA = int32(uint32(aA) >> 1)
	G = aD
	goto am
ap:
	if aD != 1585 {
		goto aq
	}
	aX = 0
	aE = aX
	aY = aX
	aZ = aX
ar:
	ff = m.G1
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ff+305520+aE))))
	bM = fg & 63
	bN = 0
	aF = m.Env.PyUnicode_DecodeUTF8(m, af+aY, bM, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aF
	if aF == bN {
		aG = aF
		goto o
	}
	if uint32(aZ) < 12 {
		aG = aF
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(d)+48))
	aG = fh
o:
	if aG != 0 {
		goto as
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bO {
		goto p
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bP
	if bP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	b = 1
	c = 0
	goto a
an:
	bJ = G + 2
	fc = m.G1
	bK = fc + 305952 + G
	bL = int32(*(*int8)(unsafe.Add(a, uint32(bK))))
	aT = bL & 255
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(bK+1))))
	if bL <= -1 {
		goto at
	}
	aU = bJ
	aB = ag
	aV = aT
q:
	aW = aB + 3
	if aW == 0 {
		goto au
	}
	base.MemoryCopy(m, af+Q, af+(Q-(aV+aB))+-3, aW)
au:
	aC = aW + Q
	aD = aU
	goto ao
at:
	if !(base.I32_extend8_s(ag) < 0) {
		aU = bJ
		aB = ag & 31
		aV = ag<<2&384 + aT
		goto q
	}
	fd = m.G1
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(fd+305952+G+2))))
	aU = G + 3
	aB = fe
	aV = ag<<7&16256 + aT
	goto q
r:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	b = eP
	c = eQ
	goto a
aq:
	iM = m.G1
	iN = m.G6
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	m.Env.PyErr_SetString(m, iO, iM+56996)
	a = m.M
	bi = 1
	bj = 0
	eN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eN {
		b = bi
		c = bj
		goto a
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eO
	if eO != 0 {
		b = bi
		c = bj
		goto a
	}
	eP = bi
	eQ = bj
	goto r
av:
	fj = m.G1
	ah = af + bQ
	bS = m.Env.PyBytes_FromStringAndSize(m, ah, int32(469))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[48]))) = bS
	if bS == 0 {
		goto h
	}
	fk = m.G1
	bT = m.Env.PyBytes_FromStringAndSize(m, ah+469, int32(103))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[49]))) = bT
	if bT == 0 {
		goto h
	}
	fl = m.G1
	bU = m.Env.PyBytes_FromStringAndSize(m, ah+572, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[50]))) = bU
	if bU == 0 {
		goto h
	}
	fm = m.G1
	bV = m.Env.PyBytes_FromStringAndSize(m, ah+579, int32(146))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[51]))) = bV
	if bV == 0 {
		goto h
	}
	fn = m.G1
	bW = m.Env.PyBytes_FromStringAndSize(m, ah+725, int32(92))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[52]))) = bW
	if bW == 0 {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bX {
		goto s
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bY
	if bY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	a0 = 124
aw:
	bZ = 0
	fo = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(fo+822228+a0)))
	fq = m.Env.PyObject_Hash(m, fp)
	a = m.M
	if fq == -1 {
		goto ax
	}
	b0 = a0 + 4
	if b0 == 564 {
		goto ay
	}
	a0 = b0
	goto aw
as:
	fi = m.G1
	*(*int32)(unsafe.Add(a, uint32(fi+822228+aE+124))) = aG
	bQ = aY + bM
	bR = aZ + 1
	if bR != 105 {
		aE = aE + 4
		aY = bQ
		aZ = bR
		goto ar
	}
	goto av
h:
	bg = 1
	bh = 0
	eL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eL {
		b = bg
		c = bh
		goto a
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eM
	if eM == 0 {
		eP = bg
		eQ = bh
		goto r
	}
	b = bg
	c = bh
	goto a
ay:
	b1 = 1
	fr = m.G1
	b2 = m.Env.PyLong_FromLong(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[53]))) = b2
	if b2 == 0 {
		b = b1
		c = bZ
		goto a
	}
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs != 0 {
		goto d
	}
	ft = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = ft
	b3 = 1
	ai = m.Env.PyTuple_Pack(m, b3, d)
	a = m.M
	if ai == 0 {
		goto az
	}
	b4 = m.G1
	b5 = Fn3925(m, 0, b4+698048, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[54]))) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b6 {
		b8 = b5
		goto aA
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = b7
	if b7 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aB:
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[54])))
	b8 = fv
aA:
	if b8 != 0 {
		goto t
	}
az:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto t
	}
	b = 1
	c = b3
	goto a
ax:
	b = 1
	c = bZ
	goto a
d:
	eK = 1
	b = eK
	c = eK
	goto a
t:
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx != 0 {
		goto d
	}
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[55])))
	if fz == 0 {
		goto aC
	}
	a1 = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[41])))
	fB = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[56])))
	fC = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[57])))
	fD = m.Env.PyObject_SetAttr(m, fA, fB, fC)
	a = m.M
	if fD < 0 {
		goto d
	}
aC:
	a2 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a2 == 0 {
		goto d
	}
	fE = m.G1
	fF = m.Env.PyDict_GetItemString(m, a2, fE+48843)
	a = m.M
	if fF != 0 {
		goto aD
	}
	b9 = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[41])))
	fH = m.Env.PyDict_SetItemString(m, a2, b9+48843, fG)
	a = m.M
	if fH < 0 {
		goto d
	}
aD:
	y = m.G1
	a3 = m.G10
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[58]))) = a3
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[59]))) = a3
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[60]))) = a3
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[61]))) = y + 822760
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[62]))) = y + 822692
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[63]))) = y + 822648
	fI = Fn3926(m)
	a = m.M
	if fI < 0 {
		goto d
	}
	fJ = Fn3927(m)
	a = m.M
	if fJ < 0 {
		goto d
	}
	fK = Fn3928(m)
	a = m.M
	if fK < 0 {
		goto d
	}
	aj = 1
	fL = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[64])))
	aH = 0
	R = Fn3929(m, fM, aH, aH, aH, aH)
	a = m.M
	if R == 0 {
		b = 3
		c = aj
		goto a
	}
	ca = 0
	cb = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[42])))
	fO = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[64])))
	fP = m.Env.PyDict_SetItem(m, fN, fO, R)
	a = m.M
	if ca <= fP {
		goto aE
	}
	j = 3
	k = R
	l = ca
c:
	f = j
	e = k
	g = 0
	h = l
b:
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eE {
		goto u
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eF
	if eF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if g == 0 {
		ax = f
		ay = h
		goto j
	}
	au = f
	av = g
	aw = h
v:
	eG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eG {
		ax = au
		ay = aw
		goto j
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eH
	if eH != 0 {
		ax = au
		ay = aw
		goto j
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	ax = au
	ay = aw
j:
	if ay == 0 {
		b = ax
		c = aj
		goto a
	}
	t = ax
	u = ay
f:
	eI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eI {
		b = t
		c = aj
		goto a
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eJ
	if eJ != 0 {
		b = t
		c = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	b = t
	c = aj
	goto a
aE:
	cc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cc {
		goto w
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cd
	if cd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	ce = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fQ
	a4 = 0
	fR = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[66])))
	H = Fn3929(m, fR, d+48, 1, a4, a4)
	a = m.M
	if H == 0 {
		b = 4
		c = 1
		goto a
	}
	cf = 4
	fS = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[65])))
	S = Fn3930(m, H, cg)
	a = m.M
	if S == 0 {
		j = cf
		k = H
		l = a4
		goto c
	}
	ch = 0
	fT = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[42])))
	fV = m.Env.PyDict_SetItem(m, fU, cg, S)
	a = m.M
	if fV < ch {
		f = cf
		e = H
		g = S
		h = ch
		goto b
	}
	ci = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ci {
		goto x
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cj
	if cj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
x:
	ck = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ck {
		goto y
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cl
	if cl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
y:
	a5 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = fX
	a6 = 0
	fY = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[69])))
	v = Fn3929(m, fY, d+48, 2, a6, a6)
	a = m.M
	if v == 0 {
		b = 5
		c = 1
		goto a
	}
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[68])))
	aI = 5
	co = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[67])))
	T = Fn3930(m, v, co)
	a = m.M
	if T == 0 {
		j = aI
		k = v
		l = a6
		goto c
	}
	cp = 0
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[42])))
	f1 = m.Env.PyDict_SetItem(m, f0, co, T)
	a = m.M
	if f1 < cp {
		f = aI
		e = v
		g = T
		h = cp
		goto b
	}
	cq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cq {
		goto z
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cr
	if cr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
z:
	U = Fn3930(m, v, cn)
	a = m.M
	if U == 0 {
		E = aI
		F = v
		goto g
	}
	cs = 0
	f2 = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[42])))
	f4 = m.Env.PyDict_SetItem(m, f3, cn, U)
	a = m.M
	if f4 < cs {
		f = aI
		e = v
		g = U
		h = cs
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ct {
		goto A
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	if cu != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
A:
	cv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cv {
		goto B
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cw
	if cw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	a7 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = f6
	a8 = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[72])))
	w = Fn3929(m, f7, d+48, 2, a8, a8)
	a = m.M
	if w != 0 {
		goto aF
	}
	b = 6
	c = 1
	goto a
g:
	j = E
	k = F
	l = 0
	goto c
aF:
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[71])))
	aJ = 6
	cz = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[70])))
	V = Fn3930(m, w, cz)
	a = m.M
	if V == 0 {
		j = aJ
		k = w
		l = a8
		goto c
	}
	cA = 0
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[42])))
	ga = m.Env.PyDict_SetItem(m, f9, cz, V)
	a = m.M
	if ga < cA {
		f = aJ
		e = w
		g = V
		h = cA
		goto b
	}
	cB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cB {
		goto C
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cC
	if cC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	W = Fn3930(m, w, cy)
	a = m.M
	if W == 0 {
		E = aJ
		F = w
		goto g
	}
	cD = 0
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[42])))
	gd = m.Env.PyDict_SetItem(m, gc, cy, W)
	a = m.M
	if gd < cD {
		f = aJ
		e = w
		g = W
		h = cD
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cE {
		goto D
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cF
	if cF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	cG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cG {
		goto E
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cH
	if cH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	cI = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ge
	a9 = 0
	gf = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[74])))
	I = Fn3929(m, gf, d+48, 1, a9, a9)
	a = m.M
	if I == 0 {
		b = 8
		c = 1
		goto a
	}
	cJ = 8
	gg = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[73])))
	X = Fn3930(m, I, cK)
	a = m.M
	if X == 0 {
		j = cJ
		k = I
		l = a9
		goto c
	}
	cL = 0
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[42])))
	gj = m.Env.PyDict_SetItem(m, gi, cK, X)
	a = m.M
	if gj < cL {
		f = cJ
		e = I
		g = X
		h = cL
		goto b
	}
	cM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cM {
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cN
	if cN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
F:
	cO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cO {
		goto G
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cP
	if cP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	ba = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[76])))
	cQ = 1
	gm = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[77])))
	J = Fn3929(m, gl, d+48, cQ, gm, cQ)
	a = m.M
	if J == 0 {
		b = 10
		c = 1
		goto a
	}
	cR = 10
	gn = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[75])))
	Y = Fn3930(m, J, cS)
	a = m.M
	if Y == 0 {
		E = cR
		F = J
		goto g
	}
	cT = 0
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[42])))
	gr = m.Env.PyDict_SetItem(m, gq, cS, Y)
	a = m.M
	if gr < cT {
		f = cR
		e = J
		g = Y
		h = cT
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cU {
		goto H
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cV
	if cV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
H:
	cW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cW {
		goto I
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cX
	if cX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	bb = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[79])))
	cY = 1
	gu = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[80])))
	K = Fn3929(m, gt, d+48, cY, gu, cY)
	a = m.M
	if K == 0 {
		b = 11
		c = 1
		goto a
	}
	cZ = 11
	gv = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[78])))
	Z = Fn3930(m, K, c0)
	a = m.M
	if Z == 0 {
		E = cZ
		F = K
		goto g
	}
	c1 = 0
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[42])))
	gy = m.Env.PyDict_SetItem(m, gx, c0, Z)
	a = m.M
	if gy < c1 {
		f = cZ
		e = K
		g = Z
		h = c1
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c2 {
		goto J
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c3
	if c3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	c4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c4 {
		goto K
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c5
	if c5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
K:
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[70])))
	x = Fn3931(m, gA)
	a = m.M
	if x == 0 {
		b = 13
		c = 1
		goto a
	}
	gB = m.G12
	if x == gB {
		goto L
	}
	gC = m.G11
	if x == gC {
		goto L
	}
	gD = m.G5
	if x != gD {
		goto aG
	}
L:
	gE = m.G12
	c8 = base.B2i32(x == gE)
aH:
	c9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c9 {
		goto M
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = da
	if da != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	if c8 == 0 {
		goto i
	}
	bc = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[82])))
	gH = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[83])))
	L = Fn3929(m, gG, d+48, 1, gH, 2)
	a = m.M
	if L != 0 {
		goto aI
	}
	b = 14
	c = 1
	goto a
aG:
	c6 = 0
	c7 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if c6 <= c7 {
		c8 = c7
		goto aH
	}
	j = 13
	k = x
	l = c6
	goto c
i:
	dp = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[84])))
	gU = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[85])))
	s = Fn3932(m, gT, gU)
	a = m.M
	if s != 0 {
		goto aJ
	}
	b = 19
	c = 1
	goto a
aI:
	db = 14
	gI = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[81])))
	aa = Fn3930(m, L, dc)
	a = m.M
	if aa == 0 {
		E = db
		F = L
		goto g
	}
	dd = 0
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[42])))
	gL = m.Env.PyDict_SetItem(m, gK, dc, aa)
	a = m.M
	if gL < dd {
		f = db
		e = L
		g = aa
		h = dd
		goto b
	}
	de = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < de {
		goto N
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = df
	if df != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
N:
	dg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dg {
		goto O
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dh
	if dh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
O:
	bd = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[87])))
	gO = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[88])))
	N = Fn3929(m, gN, d+48, 1, gO, 2)
	a = m.M
	if N == 0 {
		b = 15
		c = 1
		goto a
	}
	di = 15
	gP = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[86])))
	ab = Fn3930(m, N, dj)
	a = m.M
	if ab == 0 {
		E = di
		F = N
		goto g
	}
	dk = 0
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[42])))
	gS = m.Env.PyDict_SetItem(m, gR, dj, ab)
	a = m.M
	if gS < dk {
		f = di
		e = N
		g = ab
		h = dk
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dl {
		goto P
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dm
	if dm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
P:
	dn = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dn {
		goto i
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = do
	if do != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto i
aJ:
	dq = 20
	ak = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[89])))
	gW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[85])))
	gX = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[42])))
	gY = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[90])))
	A = Fn3933(m, ak+697968, gV, gW, gX, gY)
	a = m.M
	if A == 0 {
		E = dq
		F = s
		goto g
	}
	gZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g1 = m.G10
	g2 = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[91])))
	if g0 != g1 {
		goto aK
	}
	g3 = m.Env.PyDict_SetItem(m, s, dr, A)
	a = m.M
	ds = g3
aL:
	dt = 0
	if ds < dt {
		f = dq
		e = s
		g = A
		h = dt
		goto b
	}
	du = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < du {
		goto Q
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dv
	if dv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	dw = 19
	dx = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[84])))
	g6 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[45])))
	O = Fn3934(m, g5, g6, s)
	a = m.M
	if O == 0 {
		E = dw
		F = s
		goto g
	}
	g7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	dy = 0
	dz = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[42])))
	g9 = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[84])))
	ha = m.Env.PyDict_SetItem(m, g8, g9, O)
	a = m.M
	if ha < dy {
		f = dw
		e = s
		g = O
		h = dy
		goto b
	}
	dA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dA {
		goto R
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dB
	if dB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
R:
	dC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dC {
		goto S
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dD
	if dD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	dE = 24
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[84])))
	al = Fn3931(m, hc)
	a = m.M
	if al != 0 {
		goto aM
	}
	b = dE
	c = 1
	goto a
aK:
	g4 = m.Env.PyObject_SetItem(m, s, dr, A)
	a = m.M
	ds = g4
	goto aL
aM:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	ac = Fn3935(m, al, d+52, -2147483648)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dF {
		goto T
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dG
	if dG != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
T:
	if ac == 0 {
		b = dE
		c = 1
		goto a
	}
	dH = 0
	dI = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[42])))
	he = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[92])))
	hf = m.Env.PyDict_SetItem(m, hd, he, ac)
	a = m.M
	if !(dH <= hf) {
		j = 24
		k = ac
		l = dH
		goto c
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dJ {
		goto U
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dK
	if dK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
U:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		b = 27
		c = 1
		goto a
	}
	dL = 0
	am = 27
	dM = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[93])))
	hh = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[94])))
	hi = m.Env.PyDict_SetItem(m, p, hg, hh)
	a = m.M
	if hi < dL {
		j = am
		k = p
		l = dL
		goto c
	}
	dN = 0
	dO = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[95])))
	hk = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[86])))
	hl = m.Env.PyDict_SetItem(m, p, hj, hk)
	a = m.M
	if hl < dN {
		j = am
		k = p
		l = dN
		goto c
	}
	dP = 0
	dQ = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[96])))
	hn = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[97])))
	ho = m.Env.PyDict_SetItem(m, p, hm, hn)
	a = m.M
	if ho < dP {
		j = am
		k = p
		l = dP
		goto c
	}
	be = 0
	dR = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[98])))
	hq = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[94])))
	hr = m.Env.PyDict_SetItem(m, p, hp, hq)
	a = m.M
	if !(be <= hr) {
		f = am
		e = p
		g = be
		h = 0
		goto b
	}
	an = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[99])))
	ht = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[85])))
	hu = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[42])))
	hv = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[100])))
	B = Fn3933(m, an+697984, hs, ht, hu, hv)
	a = m.M
	if B == 0 {
		f = am
		e = p
		g = be
		h = 0
		goto b
	}
	hw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+76)) = p
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao + 1
	if ao == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	dS = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[42])))
	hy = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[99])))
	hz = m.Env.PyDict_SetItem(m, hx, hy, B)
	a = m.M
	if !(0 <= hz) {
		t = 27
		u = B
		goto f
	}
	dT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dT {
		goto V
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dU
	if dU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		b = 50
		c = 1
		goto a
	}
	aK = 50
	dV = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[101])))
	hB = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[67])))
	hC = m.Env.PyDict_SetItem(m, r, hA, hB)
	a = m.M
	if hC < 0 {
		t = aK
		u = r
		goto f
	}
	dW = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[96])))
	hE = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[97])))
	hF = m.Env.PyDict_SetItem(m, r, hD, hE)
	a = m.M
	if hF < 0 {
		t = aK
		u = r
		goto f
	}
	dX = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[98])))
	hH = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[67])))
	hI = m.Env.PyDict_SetItem(m, r, hG, hH)
	a = m.M
	if hI < 0 {
		t = aK
		u = r
		goto f
	}
	ap = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[102])))
	hK = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[85])))
	hL = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[42])))
	hM = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[103])))
	C = Fn3933(m, ap+698000, hJ, hK, hL, hM)
	a = m.M
	if C == 0 {
		t = aK
		u = r
		goto f
	}
	hN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+76)) = r
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
	if aq == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	dY = 0
	dZ = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[42])))
	hP = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[102])))
	hQ = m.Env.PyDict_SetItem(m, hO, hP, C)
	a = m.M
	if !(dY <= hQ) {
		j = 50
		k = C
		l = dY
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d0 {
		goto W
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d1
	if d1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		b = 87
		c = 1
		goto a
	}
	d2 = 0
	ad = 87
	d3 = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[104])))
	hS = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[105])))
	hT = m.Env.PyDict_SetItem(m, n, hR, hS)
	a = m.M
	if hT < d2 {
		j = ad
		k = n
		l = d2
		goto c
	}
	d4 = 0
	d5 = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[87])))
	hV = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[106])))
	hW = m.Env.PyDict_SetItem(m, n, hU, hV)
	a = m.M
	if hW < d4 {
		j = ad
		k = n
		l = d4
		goto c
	}
	d6 = 0
	d7 = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[107])))
	hY = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[108])))
	hZ = m.Env.PyDict_SetItem(m, n, hX, hY)
	a = m.M
	if hZ < d6 {
		j = ad
		k = n
		l = d6
		goto c
	}
	d8 = 0
	d9 = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[96])))
	h1 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[97])))
	h2 = m.Env.PyDict_SetItem(m, n, h0, h1)
	a = m.M
	if h2 < d8 {
		j = ad
		k = n
		l = d8
		goto c
	}
	bf = 0
	ea = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[98])))
	h4 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[109])))
	h5 = m.Env.PyDict_SetItem(m, n, h3, h4)
	a = m.M
	if !(bf <= h5) {
		f = ad
		e = n
		g = bf
		h = 0
		goto b
	}
	ar = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[110])))
	h7 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[85])))
	h8 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[42])))
	h9 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[111])))
	D = Fn3933(m, ar+698016, h6, h7, h8, h9)
	a = m.M
	if D == 0 {
		f = ad
		e = n
		g = bf
		h = 0
		goto b
	}
	ia = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+76)) = n
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = as + 1
	if as == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = as
	if as != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	eb = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[42])))
	ic = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[110])))
	id = m.Env.PyDict_SetItem(m, ib, ic, D)
	a = m.M
	if !(0 <= id) {
		t = 87
		u = D
		goto f
	}
	ec = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ec {
		goto X
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ed
	if ed != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
X:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		b = 168
		c = 1
		goto a
	}
	ee = 168
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[112])))
	ih = m.G11
	ii = m.Env.PyDict_SetItem(m, o, ig, ih)
	a = m.M
	if ii < 0 {
		t = ee
		u = o
		goto f
	}
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		t = ee
		u = o
		goto f
	}
	ef = 0
	P = 168
	eg = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[104])))
	ik = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[105])))
	il = m.Env.PyDict_SetItem(m, i, ij, ik)
	a = m.M
	if il < ef {
		f = P
		e = i
		g = ef
		h = o
		goto b
	}
	eh = 0
	ei = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[87])))
	in = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[106])))
	io = m.Env.PyDict_SetItem(m, i, im, in)
	a = m.M
	if io < eh {
		f = P
		e = i
		g = eh
		h = o
		goto b
	}
	ej = 0
	ek = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[96])))
	iq = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[97])))
	ir = m.Env.PyDict_SetItem(m, i, ip, iq)
	a = m.M
	if ir < ej {
		f = P
		e = i
		g = ej
		h = o
		goto b
	}
	el = 0
	em = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[107])))
	it = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[108])))
	iu = m.Env.PyDict_SetItem(m, i, is, it)
	a = m.M
	if iu < el {
		f = P
		e = i
		g = el
		h = o
		goto b
	}
	en = 0
	eo = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[112])))
	iw = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[97])))
	ix = m.Env.PyDict_SetItem(m, i, iv, iw)
	a = m.M
	if ix < en {
		f = P
		e = i
		g = en
		h = o
		goto b
	}
	ep = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[98])))
	iz = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[68])))
	iA = m.Env.PyDict_SetItem(m, i, iy, iz)
	a = m.M
	if iA < 0 {
		j = P
		k = i
		l = o
		goto c
	}
	at = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[113])))
	iC = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[85])))
	iD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[42])))
	iE = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[114])))
	z = Fn3933(m, at+698032, iB, iC, iD, iE)
	a = m.M
	if z == 0 {
		j = P
		k = i
		l = o
		goto c
	}
	iF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+68)) = o
	eq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eq {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = eq + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = i
	er = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < er {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = er + 1
aO:
	es = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < es {
		goto Y
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = et
	if et != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Y:
	eu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eu {
		goto Z
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ev
	if ev != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	ew = 0
	ex = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[42])))
	iH = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[113])))
	iI = m.Env.PyDict_SetItem(m, iG, iH, z)
	a = m.M
	if !(ew <= iI) {
		au = 168
		av = z
		aw = ew
		goto v
	}
	ey = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ey {
		goto aa
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ez
	if ez != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		goto d
	}
	eA = 0
	eB = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[42])))
	iK = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[115])))
	iL = m.Env.PyDict_SetItem(m, iJ, iK, ae)
	a = m.M
	if !(eA <= iL) {
		au = 1
		av = ae
		aw = eA
		goto v
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eC {
		goto e
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eD
	if eD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto e
af:
	iT = m.Env.PyErr_Occurred(m)
	a = m.M
	if iT != 0 {
		goto e
	}
	iU = m.G1
	iV = m.G3
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	m.Env.PyErr_SetString(m, iW, iU+48838)
	a = m.M
	goto e
ah:
	eV = 0
	goto ai
}
func Fn5799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fd, b, bk, fe, as, bl, aM, bm, aN, bn, ff, fg, aO, bo, aP, bp int32
	var at, fh, fi, fj, fk, fl, bq, aQ, aR, br, fm, bs, bt, aS, O, P int32
	var fn, fo, fp, fq, bu, f, i, bv, bw, fr, fs, bx, ft, fu, fv, z int32
	var aT, by, fw, aU, fx, aa, bz, bA, fy, fz, fA, bB, t, fB, fC, fD int32
	var fE, bC, fF, bD, aV, bE, fG, fH, au, aW, bF, bG, bH, bI, bJ, ab int32
	var bK, bL, fI, fJ, fK, av, bM, bN, aX, bO, bP, bQ, bR, c, bS, fL int32
	var bT, fM, bU, fN, fO, o, bV, bW, fP, fQ, D, A, bX, aY, bY, bZ int32
	var b0, b1, fR, b2, b3, E, fS, b4, b5, fT, fU, b6, g, fV, b7, b8 int32
	var F, b9, ca, cb, aw, fW, G, cc, fX, ax, aZ, cd, ce, cf, cg, ac int32
	var Q, ch, ci, cj, ad, ck, cl, cm, cn, co, cp, cq, cr, cs, ay, fY int32
	var a0, H, fZ, ct, a1, cu, a2, cv, f0, I, j, k, cw, cx, f1, f2 int32
	var cy, f3, f4, f5, R, f6, f7, p, cz, cA, cB, cC, cD, cE, f8, f9 int32
	var S, cF, a3, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, ga, cR int32
	var gb, cS, gc, cT, cU, cV, T, U, V, W, gd, cW, ge, gf, gg, cX int32
	var gh, gi, gj, gk, q, cY, cZ, c0, c1, gl, gm, gn, gp, gq, a4, c2 int32
	var c3, gr, a5, c4, az, c5, c6, c7, c8, ae, c9, da, db, dc, dd, de int32
	var df, dg, dh, di, dj, aA, dk, dl, dm, dn, do, a6, dp, dq, a7, gs int32
	var gt, dr, gu, gv, gw, gx, X, ds, dt, du, dv, dw, dx, gy, gz, dy int32
	var dz, e, gA, gB, gC, gD, dA, dB, dC, dD, J, af, d, a8, dE, gE int32
	var gF, dF, dG, dH, ag, dI, dJ, gG, gH, r, dK, dL, dM, dN, dO, dP int32
	var gI, gJ, h, dQ, a9, dR, dS, dT, ba, ah, dU, dV, dW, dX, dY, gK int32
	var bb, gL, ai, dZ, d0, gM, gN, gO, d1, bc, B, gP, gQ, gR, gS, gT int32
	var gU, gV, d2, d3, gW, d4, d5, K, d6, d7, gX, gY, gZ, g0, g1, Y int32
	var Z, d8, d9, bd, be, ea, eb, L, aj, aB, aC, g2, g3, bf, ec, ed int32
	var ee, ef, eg, eh, ei, C, N, ej, ek, g4, g5, g6, el, g7, g8, em int32
	var ak, en, eo, ep, eq, er, bg, es, bh, et, eu, ev, ew, ex, ey, bi int32
	var s, bj, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, aD, u, v, l int32
	var w, x, n, y, aE, eJ, eK, aF, eL, eM, eN, eO, aG, eP, eQ, eR int32
	var eS, eT, al, am, an, ao, ap, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var e3, aH, e4, e5, aI, e6, e7, aq, aJ, g9, ha, hb, aK, e8, e9, aL int32
	var fa, fb, fc, ar int32
	var hc int64
	_, _, _ = fj, g6, hb
	fd = m.G0
	b = fd - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bk = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fe
	hc = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hc
	if l3 == 0 {
		goto T
	}
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as < 0 {
		goto f
	}
	if as == 0 {
		goto T
	}
	bl = l1 + l2<<2
	switch l2 {
	case 0:
		goto aF
	case 1:
		goto U
	case 2:
		goto aG
	default:
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at + 62183
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at + 21106
	fh = m.G13
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = m.Env.PyErr_Format(m, fi, at+104387, b+16)
	a = m.M
g:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aL == 0 {
		goto k
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fa {
		goto k
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fb
	if fb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
k:
	fc = m.G1
	Fn5516(m, fc+62143, 1966, fc+2659)
	a = m.M
	ar = 0
h:
	m.G0 = b + 112
	return ar
f:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aK == 0 {
		goto g
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e8 {
		goto g
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = e9
	if e9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ + 62183
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ + 21106
	g9 = m.G13
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, aJ+104387, b+48)
	a = m.M
	goto f
aI:
	aq = O + 2
	goto c
aJ:
	aq = O + 3
	goto c
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fr = m.G10
	fs = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[118])))
	if bw == fr {
		goto aK
	}
	ft = m.G38
	if bw != ft {
		goto aL
	}
aK:
	fu = Fn5674(m, i, bx)
	a = m.M
	z = fu
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	if z != 0 {
		goto aN
	}
	eE = 1976
aO:
	eF = 0
	eG = eF
	eH = eE
	eI = eF
aP:
	aD = 0
	u = aD
	v = aD
	l = eG
	w = aD
	x = eH
	n = eI
	y = aD
b:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aE == 0 {
		goto l
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eJ {
		goto l
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eK
	if eK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
l:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aF == 0 {
		goto m
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eL {
		goto m
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eM
	if eM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eN {
		goto n
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eO
	if eO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aG == 0 {
		goto o
	}
	eP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eP {
		goto o
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eQ
	if eQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
o:
	if n == 0 {
		goto p
	}
	eR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eR {
		goto p
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eS
	if eS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	eT = m.G1
	Fn5516(m, eT+62143, x, eT+2659)
	a = m.M
	al = u
	am = v
	an = 0
	ao = w
	ap = y
aQ:
	if z == 0 {
		goto q
	}
	eU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eU {
		goto q
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eV
	if eV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	if am == 0 {
		goto r
	}
	eW = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eW {
		goto r
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eX
	if eX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
r:
	if ao == 0 {
		goto s
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eY {
		goto s
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = eZ
	if eZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
s:
	if al == 0 {
		goto t
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e0 {
		goto t
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e1
	if e1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
t:
	if ap == 0 {
		goto u
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < e2 {
		goto u
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = e3
	if e3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
u:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aH == 0 {
		goto v
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e4 {
		goto v
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e5
	if e5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
v:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aI == 0 {
		ar = an
		goto h
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e6 {
		ar = an
		goto h
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e7
	if e7 != 0 {
		ar = an
		goto h
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	ar = an
	goto h
V:
	bq = (2 - l2) & 3
	if bq == 0 {
		aS = l2
		goto aR
	}
	aQ = l2
	aR = b + 72 + l2<<2
	br = bq
aS:
	fm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if fm == 0 {
		aq = aQ
		goto c
	}
	bs = aQ + 1
	bt = br + -1
	if bt != 0 {
		aQ = bs
		aR = aR + 4
		br = bt
		goto aS
	}
	aS = bs
aR:
	if uint32(l2+1) < 3 {
		goto i
	}
	O = aS
	P = b + 72 + aS<<2
aT:
	fn = *(*int32)(unsafe.Add(a, uint32(P)))
	if fn == 0 {
		aq = O
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if fo != 0 {
		goto aU
	}
	aq = O + 1
	goto c
aF:
	fk = m.G1
	fl = Fn5653(m, l3, bl, b+80, b+72, l2, as, fk+62183)
	a = m.M
	if fl < 0 {
		goto f
	}
	goto V
T:
	if l2 != 2 {
		goto aH
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bo {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bo + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bp {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bp + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	goto i
U:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bn {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bn + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aN
	ff = m.G1
	fg = Fn5653(m, l3, bl, b+80, b+72, l2, as, ff+62183)
	a = m.M
	if fg < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto V
aG:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bm {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bm + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	goto U
aU:
	fp = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if fp == 0 {
		goto aI
	}
	fq = *(*int32)(unsafe.Add(a, uint32(P+12)))
	if fq == 0 {
		goto aJ
	}
	bu = O + 4
	if bu != 2 {
		O = bu
		P = P + 16
		goto aT
	}
	goto i
aL:
	fv = m.Env.PyObject_GetItem(m, i, bx)
	a = m.M
	z = fv
	goto aM
aN:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aT
	by = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[119])))
	aU = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[120])))
	fx = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, fw, aU, fx)
	a = m.M
	if aa == aT {
		goto aZ
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bz {
		t = aa
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bz + 1
	t = aa
W:
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[121])))
	fD = m.Env.PyObject_GetOptionalAttr(m, z, fC, b+80)
	a = m.M
	if fD != 0 {
		goto a0
	}
	fE = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < bC {
		goto a1
	}
	fF = m.G5
	*(*int32)(unsafe.Add(a, uint32(fF))) = bC + 1
a1:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	bE = bD
a2:
	fG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fH = m.G22
	if fG == fH {
		goto a3
	}
	bJ = 0
	ab = t
	bK = b + 84
	bL = -2147483646
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bE
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fJ
	fK = Fn5509(m, ab, bK, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fK
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if av == 0 {
		goto w
	}
	bM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bM {
		goto w
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bN
	if bN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bO {
		goto X
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = bP
	if bP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bQ {
		goto Y
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bR
	if bR != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Y:
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if c == 0 {
		goto x
	}
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	fL = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[123])))
	fM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if bU == bS {
		goto a5
	}
	fN = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, f, bT)
	a = m.M
	o = fN
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	bV = 1980
	if o != 0 {
		goto a7
	}
	s = 0
a:
	bj = 0
	ez = bj
	eA = bj
	eB = bV
	eC = s
	eD = bj
a8:
	u = ez
	v = c
	l = eA
	w = 0
	x = eB
	n = eC
	y = eD
	goto b
x:
	eE = 1978
	goto aO
aZ:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto a9
	}
	fy = m.G17
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_GivenExceptionMatches(m, bA, fz)
	a = m.M
	if fA == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a9:
	bB = Fn5519(m, aU)
	a = m.M
	if bB == 0 {
		goto x
	}
	t = bB
	goto W
a0:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	if aV != 0 {
		bE = aV
		goto a2
	}
	eG = t
	eH = 1978
	eI = 0
	goto aP
a3:
	au = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	aW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bF {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bF + 1
ba:
	bG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bG {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bG + 1
bb:
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		goto Z
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	bJ = au
	ab = aW
	bK = b + 80
	bL = 3
	goto a4
a5:
	fO = m.Env.PyObject_GetAttr(m, f, bT)
	a = m.M
	o = fO
	goto a6
a7:
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bW + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	D = 0
	A = m.Env.PyObject_VectorcallMethod(m, fQ, b+80, int32(-2147483646), D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		goto y
	}
	aY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY != 0 {
		bZ = aY
		goto bd
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bY {
		goto y
	}
	bZ = bY
bd:
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b1
	if A == b1 {
		s = D
		goto a
	}
	fR = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[125])))
	E = m.Env.X_PyType_Lookup(m, b2, b3)
	a = m.M
	if E == 0 {
		goto be
	}
	fS = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(fS)+136))
	if b4 != 0 {
		goto bf
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b5 {
		g = E
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = b5 + 1
	g = E
aa:
	fV = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[126])))
	F = m.Env.X_PyType_Lookup(m, b7, b8)
	a = m.M
	if F == 0 {
		goto bg
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+136))
	if ca != 0 {
		goto bh
	}
	cb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cb {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cb + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	G = F
	cc = b9
bj:
	fX = m.G22
	if cc == fX {
		goto bk
	}
	ac = G
	Q = 0
	ch = b + 84
	ci = -2147483648
bl:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	ad = Fn5509(m, ac, ch, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	if Q == cj {
		goto z
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ck {
		goto z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cl
	if cl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	cm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cm {
		goto ab
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cn
	if cn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ab:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = co
	if ad == co {
		goto A
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cp {
		goto ac
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cq
	if cq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cr {
		goto ad
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cs
	if cs != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	a0 = fY
bm:
	H = *(*int32)(unsafe.Add(a, uint32(a0)))
	if H == 0 {
		goto bn
	}
	fZ = m.G5
	if H != fZ {
		goto bo
	}
bn:
	ct = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if ct != 0 {
		a0 = ct
		goto bm
	}
	a1 = 0
	I = a1
	j = a1
	k = a1
bp:
	cw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cw {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cw + 1
bq:
	cx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	f1 = m.G10
	f2 = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[127])))
	if cx == f1 {
		goto br
	}
	f3 = m.G38
	if cx != f3 {
		goto bs
	}
br:
	f4 = Fn5674(m, i, cy)
	a = m.M
	R = f4
bt:
	if R == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	p = m.Env.PyObject_VectorcallMethod(m, f7, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		goto ae
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cA
	if cA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	cB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cB {
		goto af
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cC
	if cC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
af:
	if p == 0 {
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cD {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cD + 1
bv:
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cE
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	S = m.Env.PyObject_VectorcallMethod(m, f9, b+80, int32(-2147483647), cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	cF = *(*int32)(unsafe.Add(a, uint32(p)))
	if cF < 1073741824 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
B:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cJ
	if S == cJ {
		goto d
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cK
	if j == cK {
		goto C
	}
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cL {
		goto C
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	if cM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if I == 0 {
		goto D
	}
	cN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cN {
		goto D
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cO
	if cO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
D:
	if k == 0 {
		goto E
	}
	cP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cP {
		goto E
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cQ
	if cQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	ga = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[130])))
	gb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(gb)+64))
	if cS != 0 {
		goto bx
	}
	gc = m.Env.PyObject_Call(m, g, cR, int32(0))
	a = m.M
	X = gc
ag:
	ds = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ds {
		goto ah
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dt
	if dt != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	if X == 0 {
		eu = S
		ev = bV
		goto ai
	}
	du = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < du {
		e = S
		goto e
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dv
	if dv != 0 {
		e = S
		goto e
	}
	dw = S
	dx = X
by:
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	e = dw
e:
	gA = m.G12
	if c == gA {
		goto aj
	}
	gB = m.G11
	if c == gB {
		goto aj
	}
	gC = m.G5
	if c != gC {
		goto bz
	}
aj:
	gD = m.G12
	dC = base.B2i32(c == gD)
bA:
	if dC == 0 {
		goto bB
	}
	dD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dD {
		d = c
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dD + 1
	d = c
ak:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8
	dE = 1986
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[131])))
	dF = m.Env.PySequence_Contains(m, d, gF)
	a = m.M
	if dF < a8 {
		bh = a8
		goto F
	}
	dG = 0
	if dF == dG {
		goto bC
	}
	C = d
	N = dG
j:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	ej = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ej {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ej + 1
bD:
	if e != 0 {
		goto bE
	}
	ek = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ek + 64835
	g4 = m.G35
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = m.Env.PyErr_Format(m, g5, ek+5851, b)
	a = m.M
	el = 0
	ez = C
	eA = el
	eB = 1989
	eC = el
	eD = N
	goto a8
bf:
	b6 = m.T0[b4].(func(*base.Module, int32, int32, int32) int32)(m, E, A, b2)
	a = m.M
	if b6 == 0 {
		s = D
		goto a
	}
	g = b6
	goto aa
be:
	fT = m.G4
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	m.Env.PyErr_SetObject(m, fU, b3)
	a = m.M
	s = D
	goto a
al:
	bi = 0
	u = bi
	v = c
	l = bi
	w = ew
	x = ex
	n = ey
	y = bi
	goto b
ai:
	ew = eu
	ex = ev
	ey = 0
	goto al
A:
	dy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dy {
		s = D
		goto a
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dz
	if dz != 0 {
		s = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = D
	goto a
bg:
	gy = m.G4
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	m.Env.PyErr_SetObject(m, gz, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto A
bh:
	aw = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, F, A, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	if aw == 0 {
		goto A
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	G = aw
	cc = fW
	goto bj
bk:
	ax = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cd {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cd + 1
bF:
	ce = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ce {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ce + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cf {
		goto am
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cg
	if cg != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
am:
	ac = ax
	Q = aZ
	ch = b + 80
	ci = 1
	goto bl
bo:
	cu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cu {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cu + 1
bH:
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cv {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cv + 1
bI:
	f0 = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	I = H
	j = a2
	k = f0
	goto bp
bs:
	f5 = m.Env.PyObject_GetItem(m, i, cy)
	a = m.M
	R = f5
	goto bt
bx:
	gs = m.G1
	gt = m.Env.Py_EnterRecursiveCall(m, gs+8445)
	a = m.M
	if gt != 0 {
		goto an
	}
	dr = m.T0[cS].(func(*base.Module, int32, int32, int32) int32)(m, g, cR, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dr != 0 {
		X = dr
		goto ag
	}
	gu = m.Env.PyErr_Occurred(m)
	a = m.M
	if gu != 0 {
		goto an
	}
	gv = m.G1
	gw = m.G18
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	m.Env.PyErr_SetString(m, gx, gv+40250)
	a = m.M
an:
	X = 0
	goto ag
d:
	cV = m.G1
	Fn5516(m, cV+62143, 1981, cV+2659)
	a = m.M
	Fn5668(m, ay, b+108, b+104, b+100)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	W = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if W == 0 {
		goto G
	}
	gd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(gd)+64))
	if cW != 0 {
		goto bJ
	}
	ge = m.Env.PyObject_Call(m, g, W, int32(0))
	a = m.M
	q = ge
ao:
	cY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cY {
		goto ap
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cZ
	if cZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	c0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c0 {
		goto aq
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c1
	if c1 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aq:
	if q == 0 {
		goto G
	}
	gl = m.G12
	if q == gl {
		goto ar
	}
	gm = m.G11
	if q == gm {
		goto ar
	}
	gn = m.G5
	if q != gn {
		goto bK
	}
ar:
	gp = m.G12
	a4 = base.B2i32(q == gp)
bL:
	c2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c2 {
		goto as
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c3
	if c3 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	if a4 < 0 {
		goto G
	}
	if a4 != 0 {
		goto bM
	}
	gr = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn5541(m, gr, T, U, V)
	a = m.M
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
G:
	c4 = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	az = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = I
	if az == 0 {
		goto H
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c5 {
		goto H
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c6
	if c6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
H:
	if j == 0 {
		goto I
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c7 {
		goto I
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c8
	if c8 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	ae = 0
	if k == ae {
		s = ae
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c9 {
		s = ae
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = da
	if da != 0 {
		s = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	s = ae
	goto a
bu:
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cT {
		goto d
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cU
	if cU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
bw:
	a3 = cF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cH = a3
bO:
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cI
	if cI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto B
bN:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cG {
		goto B
	}
	cH = cG
	goto bO
bM:
	if T == 0 {
		goto J
	}
	db = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < db {
		goto J
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dc
	if dc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dd
	if U == dd {
		goto K
	}
	de = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < de {
		goto K
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = df
	if df != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
K:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dg
	if V == dg {
		goto L
	}
	dh = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dh {
		goto L
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = di
	if di != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
L:
	dj = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	aA = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = I
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dk
	if aA == dk {
		goto M
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dl {
		goto M
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dm
	if dm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
M:
	if j == 0 {
		goto N
	}
	dn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dn {
		goto N
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = do
	if do != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	a6 = 0
	if k == a6 {
		e = a6
		goto e
	}
	dp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dp {
		e = a6
		goto e
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dq
	a7 = 0
	if dq == a7 {
		dw = a7
		dx = k
		goto by
	}
	e = a7
	goto e
bJ:
	gf = m.G1
	gg = m.Env.Py_EnterRecursiveCall(m, gf+8445)
	a = m.M
	if gg != 0 {
		goto at
	}
	cX = m.T0[cW].(func(*base.Module, int32, int32, int32) int32)(m, g, W, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cX != 0 {
		q = cX
		goto ao
	}
	gh = m.Env.PyErr_Occurred(m)
	a = m.M
	if gh != 0 {
		goto at
	}
	gi = m.G1
	gj = m.G18
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	m.Env.PyErr_SetString(m, gk, gi+40250)
	a = m.M
at:
	q = 0
	goto ao
bK:
	gq = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	a4 = gq
	goto bL
bz:
	dA = 0
	dB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dA <= dB {
		dC = dB
		goto bA
	}
	ew = e
	ex = 1985
	ey = dA
	goto al
bB:
	J = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	if J == 0 {
		eu = e
		ev = 1985
		goto ai
	}
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
	if af == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af
	if af != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	d = J
	goto ak
F:
	et = 0
	u = d
	v = c
	l = et
	w = e
	x = dE
	n = bh
	y = et
	goto b
P:
	es = 0
	u = bg
	v = c
	l = es
	w = e
	x = 1987
	n = es
	y = h
	goto b
bC:
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dH {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dH + 1
bP:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		dI = 0
		u = d
		v = c
		l = dI
		w = e
		x = dE
		n = i
		y = dI
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	dJ = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	r = m.Env.PyObject_VectorcallMethod(m, gH, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	dK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dK {
		goto au
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dL
	if dL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
au:
	dM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dM {
		goto av
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dN
	if dN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
av:
	if r == 0 {
		bh = 0
		goto F
	}
	dO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dO {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dO + 1
bQ:
	dP = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	h = m.Env.PyObject_VectorcallMethod(m, gJ, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	dQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if dQ < 1073741824 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
Q:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ba
	if h == ba {
		bh = ba
		goto F
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if ah < 1073741824 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dU = m.G5
	if h != dU {
		goto R
	}
	C = d
	N = dU
	goto j
bR:
	a9 = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	if a9 == 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dS = a9
bU:
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dT
	if dT != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto Q
bT:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dR {
		goto Q
	}
	dS = dR
	goto bU
R:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dX
	dY = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[119])))
	bb = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[120])))
	gL = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gK, bb, gL)
	a = m.M
	if ai == dX {
		goto bV
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dZ {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dZ + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	B = ai
bX:
	gP = m.G5
	if d != gP {
		goto bY
	}
	gQ = m.G1
	gR = m.G13
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	m.Env.PyErr_SetString(m, gS, gQ+49899)
	a = m.M
	gT = m.G5
	bg = gT
	goto P
bS:
	*(*int32)(unsafe.Add(a, uint32(h))) = ah + 1
	if ah == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dV = m.G5
	if h != dV {
		goto R
	}
	C = d
	N = dV
	goto j
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dW = m.G5
	if h != dW {
		goto R
	}
	C = d
	N = dW
	goto j
ax:
	d6 = 0
	d7 = 1987
	gX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[131])))
	gZ = m.Env.PyDict_SetItem(m, K, gY, h)
	a = m.M
	if gZ < d6 {
		u = d
		v = c
		l = K
		w = e
		x = d7
		n = d6
		y = h
		goto b
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	g1 = m.G22
	if g0 == g1 {
		goto bZ
	}
	L = B
	aj = 0
	aB = -2147483646
	aC = b + 84
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aj
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	bf = Fn5509(m, L, aC, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	Fn5484(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ec = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ec {
		goto ay
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ed
	if ed != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ay:
	ee = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ee {
		goto az
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ef
	if ef != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
az:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eg
	if bf != 0 {
		goto b0
	}
	u = d
	v = c
	l = 0
	w = e
	x = d7
	n = eg
	y = h
	goto b
aA:
	u = d
	v = c
	l = 0
	w = e
	x = 1987
	n = d5
	y = h
	goto b
bV:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto aB
	}
	gM = m.G17
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_GivenExceptionMatches(m, d0, gN)
	a = m.M
	if gO != 0 {
		goto b1
	}
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d1
	d5 = d1
	goto aA
aB:
	bc = Fn5519(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	if bc == 0 {
		bg = d
		goto P
	}
	B = bc
	goto bX
b1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
bY:
	gU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gV = m.G10
	if gU != gV {
		goto b2
	}
	d2 = m.Env.PyDict_Copy(m, d)
	a = m.M
	if d2 == 0 {
		bg = d
		goto P
	}
	K = d2
	goto ax
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d3
	gW = m.G10
	d4 = Fn5509(m, gW, b+84, -2147483647)
	a = m.M
	if d4 != 0 {
		K = d4
		goto ax
	}
	d5 = d3
	goto aA
bZ:
	Y = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(B)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d8 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = d8 + 1
b3:
	d9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d9 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = d9 + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	bd = 3
	be = b + 80
	ea = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ea {
		L = Z
		aj = Y
		aB = bd
		aC = be
		goto S
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eb
	if eb != 0 {
		L = Z
		aj = Y
		aB = bd
		aC = be
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	L = Z
	aj = Y
	aB = bd
	aC = be
	goto S
b0:
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eh {
		goto aC
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ei
	if ei != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	C = bf
	N = h
	goto j
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	em = 0
	ak = m.Env.PyObject_VectorcallMethod(m, g8, b+80, int32(-2147483644), em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	en = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < en {
		goto aD
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eo
	if eo != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ak == 0 {
		u = C
		v = c
		l = 0
		w = e
		x = 1989
		n = em
		y = N
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ep {
		goto aE
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eq
	if eq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < er {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = er + 1
b5:
	al = C
	am = c
	an = e
	ao = e
	ap = N
	goto aQ
}
func Fn6603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b9, fB, b, fC, bk, bl, ca, bm, cb, bn, cc, fD, fE, fF, aI, fG int32
	var fH, fI, aJ, cd, ce, bo, cf, bp, cg, bq, ch, l, c, ci, v, fJ int32
	var br, w, fK, cj, ab, aK, fL, fM, fN, aL, ck, cl, aM, cm, cn, co int32
	var cp, aN, cq, fO, f, aO, h, cr, fP, fQ, cs, ct, ac, fR, fS, L int32
	var N, cu, cv, bs, bt, cw, cx, x, aP, aQ, B, O, cy, cz, cA, cB int32
	var cC, cD, cE, cF, aR, cG, cH, cI, cJ, cK, cL, cM, cN, cO, bu, ad int32
	var fT, C, y, fU, cP, fV, fW, fX, fY, fZ, bv, cQ, bw, cR, f0, cS int32
	var bx, cT, f1, f2, by, f3, aS, cU, aT, cV, cW, cX, aU, cY, cZ, c0 int32
	var c1, c2, c3, f4, c4, f5, c5, f6, c6, aV, c7, c8, c9, da, ae, aW int32
	var db, dc, f7, i, bz, bA, dd, f8, f9, de, bB, af, ga, gb, d, df int32
	var dg, dh, di, bC, dj, dk, dl, gc, gd, ge, P, gf, bD, bE, gg, gh int32
	var Q, gi, dm, dn, aX, do, dp, gj, dq, ag, gk, gl, e, dr, ds, dt int32
	var z, du, gm, gn, dv, dw, ah, dx, gp, dy, bF, dz, dA, ai, gq, gr int32
	var gs, gt, bG, dB, dC, gu, gv, gw, aj, dD, bH, dE, dF, bI, dG, ak int32
	var al, dH, n, dI, dJ, bJ, gx, bK, R, am, dK, dL, dM, bL, gy, dN int32
	var dO, gz, gA, gB, dP, gC, gD, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var an, S, j, dZ, gE, gF, bM, d0, gG, gH, aY, gI, d1, gJ, d2, gK int32
	var g, aZ, gL, bN, D, gM, d3, bO, d4, bP, d5, gN, T, gO, d6, gP int32
	var d7, gQ, gR, o, d8, d9, gS, gT, A, ea, eb, ec, ed, ee, ef, gU int32
	var gV, gW, gX, U, eg, eh, ei, ej, bQ, a0, ek, el, em, a1, en, eo int32
	var ep, eq, er, es, ao, et, gY, gZ, eu, ap, g0, g1, g2, g3, g4, bR int32
	var a2, g5, q, E, ev, g6, g7, g8, g9, ha, aq, ar, ew, ex, bS, bT int32
	var ey, ez, F, a3, as, a4, eA, hb, hc, V, eB, eC, eD, eE, bU, eF int32
	var eG, bV, bW, bX, bY, bZ, hd, he, hf, a5, eH, hg, hh, eI, hi, eJ int32
	var W, p, hj, eK, eL, hk, hl, b0, eM, eN, eO, hm, b1, at, eP, hn int32
	var ho, hp, hq, X, Y, eQ, eR, b2, b3, eS, eT, G, a6, a7, au, b4 int32
	var eU, eV, eW, eX, b5, av, aw, hr, ax, hs, ht, hu, hv, hw, b6, hx int32
	var Z, ay, hy, hz, eY, az, eZ, e0, b7, e1, e2, aa, hA, hB, hC, hD int32
	var hE, hF, r, s, t, e3, e4, e5, e6, b8, H, I, aA, J, a8, a9 int32
	var ba, K, bb, bc, bd, e7, e8, be, e9, fa, bf, fb, fc, bg, fd, fe int32
	var ff, fg, fh, fi, fj, aB, aC, aD, aE, aF, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, fu, k, u, bh, fv, fw, bi, fx, fy, bj, fz, fA int32
	var aG, aH int32
	var hG int64
	_, _, _, _, _ = fI, fN, gt, gw, gB
	b9 = 0
	fB = m.G0
	b = fB - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	fC = m.G1
	hG = *(*int64)(unsafe.Add(a, uint32(fC)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hG
	if l3 == b9 {
		goto S
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bk < 0 {
		goto k
	}
	if bk == 0 {
		goto S
	}
	switch l2 + -2 {
	case 0:
		goto T
	case 1:
		goto aC
	default:
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK + 47989
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK + 21106
	fL = m.G13
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = m.Env.PyErr_Format(m, fM, aK+104387, b+48)
	a = m.M
e:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL == 0 {
		goto l
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ck {
		goto l
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cl
	if cl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aM == 0 {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cm {
		goto m
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = cn
	if cn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	co = m.G1
	Fn6406(m, co+47921, 2157, co+1553)
	a = m.M
	aG = b
	aH = 0
f:
	m.G0 = aG + 176
	return aH
U:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cr + 1
aE:
	fP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fQ = m.G24
	if fP != fQ {
		goto aF
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cs + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l
	ac = l
aH:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = m.G22
	if fR == fS {
		goto aI
	}
	x = 0
	aP = ci
	aQ = -2147483647
	B = c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	O = Fn6392(m, B, aP, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = O
	if x == 0 {
		goto o
	}
	cy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cy {
		goto o
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cz
	if cz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	cA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cA {
		goto V
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cB
	if cB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cC {
		goto W
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cD
	if cD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	if O != 0 {
		goto aJ
	}
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cE
p:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bu
	ad = *(*int32)(unsafe.Add(a, uint32(v)+88))
	fT = m.G26
	if ad == bu {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	y = *(*int32)(unsafe.Add(a, uint32(fT)))
	if C != y {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = 0
	aT = ad
aL:
	cV = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cV {
		goto q
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = cW
	if cW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
q:
	cX = *(*int32)(unsafe.Add(a, uint32(v)+92))
	aU = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = aO
	if aU == 0 {
		goto r
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cY {
		goto r
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = cZ
	if cZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
r:
	if h == 0 {
		goto s
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c0 {
		goto s
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c1
	if c1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if f == 0 {
		goto t
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c2 {
		goto t
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c3
	if c3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	f4 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[138])))
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if c5 == 0 {
		goto aM
	}
	f6 = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, c, c4)
	a = m.M
	i = f6
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i
	bz = 0
	bA = 2164
	if i == bz {
		H = bz
		I = bA
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	dd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dd {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dd + 1
aO:
	f8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f9 = m.G25
	if f8 != f9 {
		goto aP
	}
	de = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < de {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = de + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	af = l
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = af
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	d = m.Env.PyObject_VectorcallMethod(m, gb, b+128, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	df = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < df {
		goto X
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dg
	if dg != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dh {
		goto Y
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = di
	if di != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Y:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bC
	dj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dj {
		goto Z
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dk
	if dk != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dl
	if d == dl {
		H = bC
		I = bA
		goto b
	}
	gc = m.G5
	if d != gc {
		goto aS
	}
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[140])))
	P = Fn6391(m, ge)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = P
	gf = m.G5
	bD = 2166
	if P == 0 {
		r = gf
		s = bC
		t = bD
		goto a
	}
	bE = 0
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[141])))
	Q = Fn6404(m, P, gh, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Q
	gi = m.G5
	if Q == bE {
		r = gi
		s = bE
		t = bD
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dm {
		goto aa
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dn
	if dn != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aX
	Fn6447(m, Q, aX, aX)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < do {
		goto ab
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dp
	if dp != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gj = m.G5
	r = gj
	s = aX
	t = bD
a:
	e3 = 0
	e4 = r
	e5 = s
	e6 = t
aT:
	b8 = 0
	J = e3
	a8 = b8
	a9 = e4
	ba = b8
	K = e5
	bb = b8
	bc = e6
u:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bd == 0 {
		goto v
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e7 {
		goto v
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = e8
	if e8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
v:
	be = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if be == 0 {
		goto w
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e9 {
		goto w
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fa
	if fa != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
w:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bf == 0 {
		goto x
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fb {
		goto x
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fc
	if fc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
x:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bg == 0 {
		goto y
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fd {
		goto y
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fe
	if fe != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
y:
	if J == 0 {
		goto z
	}
	ff = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ff {
		goto z
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fg
	if fg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	if K == 0 {
		goto A
	}
	fh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fh {
		goto A
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fi
	if fi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
A:
	fj = m.G1
	Fn6406(m, fj+47921, bc, fj+1553)
	a = m.M
	aB = a8
	aC = a9
	aD = ba
	aE = 0
	aF = bb
aU:
	if aC == 0 {
		goto B
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fk {
		goto B
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fl
	if fl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
B:
	if aF == 0 {
		goto C
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fm {
		goto C
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fn
	if fn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
C:
	if aD == 0 {
		goto D
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fo {
		goto D
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fp
	if fp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
D:
	if aB == 0 {
		k = b
		u = aE
		goto c
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fq {
		k = b
		u = aE
		goto c
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fr
	if fr != 0 {
		k = b
		u = aE
		goto c
	}
	fs = aB
	ft = b
	fu = aE
aV:
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
	k = ft
	u = fu
c:
	bh = *(*int32)(unsafe.Add(a, uint32(k)+112))
	if bh == 0 {
		goto E
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fv {
		goto E
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fw
	if fw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
E:
	bi = *(*int32)(unsafe.Add(a, uint32(k)+116))
	if bi == 0 {
		goto F
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fx {
		goto F
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fy
	if fy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
F:
	bj = *(*int32)(unsafe.Add(a, uint32(k)+120))
	if bj == 0 {
		aG = k
		aH = u
		goto f
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fz {
		aG = k
		aH = u
		goto f
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fA
	if fA != 0 {
		aG = k
		aH = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aG = k
	aH = u
	goto f
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = w
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cp {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cp + 1
aX:
	aN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aN
	cq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cq {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cq + 1
aY:
	fO = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	f = fO
	aO = w
	h = aN
	goto U
G:
	l = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ci = b + 132
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(v)+92))
	br = fJ
aZ:
	w = *(*int32)(unsafe.Add(a, uint32(br)))
	if w == 0 {
		goto a0
	}
	fK = m.G5
	if w != fK {
		goto aW
	}
a0:
	cj = *(*int32)(unsafe.Add(a, uint32(br)+4))
	if cj != 0 {
		br = cj
		goto aZ
	}
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ab
	f = ab
	aO = ab
	h = ab
	goto U
S:
	if l2 != 3 {
		goto aD
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	cf = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cf {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cf + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cg {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cg + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ch {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ch + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bq
	goto G
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aJ == 0 {
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cd {
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ce
	if ce != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto e
T:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cb {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cb + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	cc = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cc + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	fD = m.G1
	fE = Fn6510(m, l3, l1+l2<<2, b+128, b+120, l2+-2, bk, fD+47989)
	a = m.M
	if fE < 0 {
		goto k
	}
	if 2 < uint32(l2) {
		goto G
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if fF != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI + 47989
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aI + 21106
	fG = m.G13
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, aI+104387, b+80)
	a = m.M
	goto k
aC:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ca {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ca + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	goto T
a7:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto p
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cO
	if cO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto p
aF:
	ct = m.Env.PyNumber_Long(m, l)
	a = m.M
	if ct == 0 {
		goto a7
	}
	ac = ct
	goto aH
aI:
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = L
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cu {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cu + 1
a8:
	cv = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cv {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cv + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = N
	bs = 2
	bt = b + 128
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		x = L
		aP = bt
		aQ = bs
		B = N
		goto n
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		x = L
		aP = bt
		aQ = bs
		B = N
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	x = L
	aP = bt
	aQ = bs
	B = N
	goto n
aJ:
	cF = *(*int32)(unsafe.Add(a, uint32(v)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aO
	if aR == 0 {
		goto H
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cG {
		goto H
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = cH
	if cH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
H:
	if h == 0 {
		goto I
	}
	cI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cI {
		goto I
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cJ
	if cJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	if f == 0 {
		k = b
		u = O
		goto c
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cK {
		k = b
		u = O
		goto c
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cL
	if cL == 0 {
		fs = f
		ft = b
		fu = O
		goto aV
	}
	k = b
	u = O
	goto c
b:
	aA = 0
	J = aA
	a8 = aA
	a9 = aA
	ba = aA
	K = H
	bb = aA
	bc = I
	goto u
aM:
	f7 = m.Env.PyObject_GetAttr(m, c, c4)
	a = m.M
	i = f7
	goto aN
g:
	c6 = *(*int32)(unsafe.Add(a, uint32(v)+92))
	aV = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = aO
	if aV == 0 {
		goto J
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < c7 {
		goto J
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = c8
	if c8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
J:
	if h == 0 {
		goto K
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c9 {
		goto K
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = da
	if da != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	ae = 0
	aW = 2160
	if f == ae {
		H = ae
		I = aW
		goto b
	}
	db = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < db {
		H = ae
		I = aW
		goto b
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dc
	if dc != 0 {
		H = ae
		I = aW
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	H = ae
	I = aW
	goto b
aK:
	fU = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(fU)+84))
	if cP&67108864 == 0 {
		goto ba
	}
	fV = Fn6604(m, C, y)
	a = m.M
	by = fV
ac:
	if by == 0 {
		goto g
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(v)+88))
	aS = f3
ad:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = cU
	if aS == cU {
		goto q
	}
	aT = aS
	goto aL
ba:
	fW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+84))
	if -1 < fX {
		goto h
	}
	if -1 < cP {
		goto h
	}
	fY = *(*int32)(unsafe.Add(a, uint32(C)+84))
	if fY&1073741824 == 0 {
		goto h
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if fZ&64 == 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(C)+172))
	if bv == 0 {
		goto bb
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if cQ < 1 {
		goto g
	}
	bw = bv + 16
	cR = cQ
bc:
	f0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if f0 == y {
		aS = ad
		goto ad
	}
	cS = cR + -1
	if cS == 0 {
		goto g
	}
	bw = bw + 4
	cR = cS
	goto bc
h:
	f2 = m.Env.PyErr_GivenExceptionMatches(m, C, y)
	a = m.M
	by = f2
	goto ac
bb:
	bx = C
bd:
	if bx == 0 {
		goto be
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bx)+128))
	if cT != y {
		bx = cT
		goto bd
	}
	aS = ad
	goto ad
be:
	f1 = m.G19
	by = base.B2i32(y == f1)
	goto ac
aP:
	bB = m.Env.PyObject_Str(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bB
	if bB == 0 {
		H = bz
		I = bA
		goto b
	}
	af = bB
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dq {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dq + 1
bf:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ag
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = d
	e = m.Env.PyObject_VectorcallMethod(m, gl, b+128, int32(-2147483647), ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dr {
		goto ae
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ds
	if ds != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dt
	z = 2168
	if e == dt {
		r = d
		s = ag
		t = z
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gm = m.G32
	if du == gm {
		goto bg
	}
	gn = m.G37
	if du != gn {
		goto bh
	}
	dv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dv != 2 {
		ai = dv
		goto af
	}
	dw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dx {
		dy = dw
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dx + 1
	gp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dy = gp
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ah
	bF = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(bF)))
	if dz <= 1073741823 {
		dF = dz
		bI = bF
		dG = ah
		goto ag
	}
	ak = bF
	al = ah
ah:
	dH = *(*int32)(unsafe.Add(a, uint32(e)))
	if dH <= 1073741823 {
		goto bj
	}
	an = b + 148
	S = ak
	j = al
i:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dZ
	gE = m.G5
	if S != gE {
		g = S
		goto L
	}
	gF = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[143])))
	d0 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < d0 {
		aY = bM
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = d0 + 1
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[143])))
	aY = gH
bk:
	gI = m.G5
	d1 = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < d1 {
		g = aY
		goto L
	}
	gJ = m.G5
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = d2
	if d2 != 0 {
		g = aY
		goto L
	}
	gK = m.G5
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
	g = aY
L:
	aZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(aZ)+92))
	bN = gL
bl:
	D = *(*int32)(unsafe.Add(a, uint32(bN)))
	if D == 0 {
		goto bm
	}
	gM = m.G5
	if D != gM {
		goto bn
	}
bm:
	d3 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if d3 != 0 {
		bN = d3
		goto bl
	}
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bO
	T = bO
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = T
	gO = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[144])))
	gP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(gP)+72))
	if d7 == 0 {
		goto bp
	}
	gQ = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, c, d6)
	a = m.M
	o = gQ
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	if o == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	d8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d8 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d8 + 1
br:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d9
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	A = m.Env.PyObject_VectorcallMethod(m, gT, b+128, int32(-2147483647), d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = A
	ea = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ea {
		goto ai
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = eb
	if eb != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ai:
	if A == 0 {
		goto M
	}
	ec = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+52))
	ee = *(*int32)(unsafe.Add(a, uint32(ec)+56))
	if ee == 0 {
		goto aj
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	if ef == 0 {
		goto aj
	}
	gU = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, o, A)
	a = m.M
	U = gU
ak:
	if U == 0 {
		goto M
	}
	eg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eg {
		goto al
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eh
	if eh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ei {
		goto am
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ej
	if ej != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
am:
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bQ
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a0 == bQ {
		goto N
	}
	ek = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ek {
		goto N
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = el
	if el != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
N:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = em
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a1 == em {
		goto O
	}
	en = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < en {
		goto O
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eo
	if eo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
O:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ep
	if T == ep {
		goto P
	}
	eq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eq {
		goto P
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = er
	if er != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
P:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = es
	ao = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn6605(m, ao, b+172, b+168, b+164)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = es
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = et + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c
	gY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gZ = m.G23
	if gY != gZ {
		goto bt
	}
	eu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eu {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = eu + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	W = j
an:
	p = Fn6610(m, W, U)
	a = m.M
	if p != 0 {
		goto bv
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	av = 0
	aw = hj
j:
	Fn6378(m, av)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn6378(m, hr)
	a = m.M
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ax
	hs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn6378(m, hs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ax
	Fn6378(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ax
	ht = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn6378(m, ht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ax
	hu = m.G36
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = Fn6606(m, ao, hv)
	a = m.M
	if hw != 0 {
		goto bw
	}
	aa = 2178
d:
	hA = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn6607(m, ao, hA, hB, hC)
	a = m.M
	J = 0
	a8 = U
	a9 = d
	ba = g
	K = ax
	bb = j
	bc = aa
	goto u
ao:
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	an = dW
	S = dX
	j = dY
	goto i
bj:
	dT = dH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dT
	dU = b + 148
	if dT != 0 {
		an = dU
		S = ak
		j = al
		goto i
	}
	dV = e
	dW = dU
	dX = ak
	dY = al
	goto ao
bh:
	n = m.Env.PyObject_GetIter(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = n
	if n == 0 {
		r = d
		s = ag
		t = z
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dI {
		goto ap
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dJ
	if dJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ap:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bJ
	gx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(gx)+112))
	R = m.T0[bK].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = R
	if R == bJ {
		dK = bJ
		goto bx
	}
	am = m.T0[bK].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = am
	if am != 0 {
		goto by
	}
	dK = 1
bx:
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dL {
		goto aq
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dM
	if dM != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aq:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bL
	gy = Fn6416(m)
	a = m.M
	if gy != 0 {
		r = d
		s = bL
		t = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dK
	dN = m.G1
	if R != 0 {
		goto bz
	}
	dO = 21106
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dN + dO
	gz = m.G26
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, dN+41674, b+32)
	a = m.M
	r = d
	s = bL
	t = z
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(bI))) = dF + 1
	ak = bI
	al = dG
	goto ah
bB:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aj
	dD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dD {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dD + 1
bC:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dE = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741824 <= dE {
		ak = bH
		al = aj
		goto ah
	}
	dF = dE
	bI = bH
	dG = aj
	goto ag
af:
	if ai < 3 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	gq = m.G1
	gr = m.G26
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_Format(m, gs, gq+104471, b)
	a = m.M
	r = d
	s = ag
	t = z
	goto a
bg:
	dA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dA == 2 {
		goto bB
	}
	ai = dA
	goto af
bD:
	bG = 0
	if ai < bG {
		r = d
		s = bG
		t = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai
	dB = m.G1
	if ai == 1 {
		goto bE
	}
	dC = 21106
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dB + dC
	gu = m.G26
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gw = m.Env.PyErr_Format(m, gv, dB+41674, b+16)
	a = m.M
	r = d
	s = bG
	t = z
	goto a
bE:
	dC = 104795
	goto bF
by:
	dP = 0
	gC = m.T0[bK].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	gD = Fn6601(m, gC)
	a = m.M
	if dP <= gD {
		goto bG
	}
	e3 = dP
	e4 = d
	e5 = 0
	e6 = z
	goto aT
bz:
	dO = 104795
	goto bA
bG:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(dQ <= 1073741823) {
		an = b + 152
		S = am
		j = R
		goto i
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dR
	dS = b + 152
	if dR == 0 {
		dV = n
		dW = dS
		dX = am
		dY = R
		goto ao
	}
	an = dS
	S = am
	j = R
	goto i
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = D
	d4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d4 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = d4 + 1
bH:
	bP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bP
	d5 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < d5 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = d5 + 1
bI:
	gN = m.Env.PyException_GetTraceback(m, D)
	a = m.M
	T = gN
	goto bo
bp:
	gR = m.Env.PyObject_GetAttr(m, c, d6)
	a = m.M
	o = gR
	goto bq
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	hD = *(*int32)(unsafe.Add(a, uint32(b)+172))
	hE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	hF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn6607(m, ao, hD, hE, hF)
	a = m.M
	aB = U
	aC = d
	aD = g
	aE = b4
	aF = j
	goto aU
bt:
	a5 = Fn6608(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a5
	if a5 != 0 {
		goto bK
	}
	eH = 0
	av = eH
	aw = eH
	goto j
M:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ap
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn6378(m, g0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ap
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn6378(m, g1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ap
	Fn6378(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ap
	g2 = m.G51
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = Fn6606(m, aZ, g3)
	a = m.M
	if g4 != 0 {
		goto bL
	}
	bV = 0
	bW = 2173
ar:
	bX = 0
	bY = bV
	bZ = bW
as:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	he = *(*int32)(unsafe.Add(a, uint32(b)+168))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn6607(m, aZ, hd, he, hf)
	a = m.M
	J = bX
	a8 = ap
	a9 = d
	ba = g
	K = bY
	bb = j
	bc = bZ
	goto u
aj:
	if ed == 0 {
		goto bM
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	if gV != 0 {
		gW = Fn6414(m, o, A)
		a = m.M
		U = gW
		goto ak
	}
bM:
	gX = Fn6415(m, o, A)
	a = m.M
	U = gX
	goto ak
bL:
	bR = m.G1
	Fn6406(m, bR+47921, 2173, bR+1553)
	a = m.M
	Fn6522(m, aZ, b+160, b+156, b+148)
	a = m.M
	a2 = 2175
	g5 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[140])))
	q = Fn6391(m, g5)
	a = m.M
	if q == 0 {
		goto at
	}
	E = m.Env.PyDict_New(m)
	a = m.M
	if E != 0 {
		goto bN
	}
	bX = q
	bY = 0
	bZ = a2
	goto as
bO:
	bU = 0
	Fn6447(m, V, bU, bU)
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eF {
		goto au
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eG
	if eG != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	bV = bU
	bW = a2
	goto ar
at:
	bV = 0
	bW = a2
	goto ar
bN:
	ev = 0
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[146])))
	g8 = m.Env.PyDict_SetItem(m, E, g7, g)
	a = m.M
	if g8 < ev {
		bX = q
		bY = E
		bZ = a2
		goto as
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ha = m.G22
	if g9 == ha {
		goto bP
	}
	F = q
	a3 = b + 128 | 4
	as = ev
	a4 = -2147483645
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	eA = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = hc
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = E
	V = Fn6392(m, F, a3, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	Fn6378(m, as)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eB {
		goto av
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eC
	if eC != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
av:
	eD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eD {
		goto aw
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eE
	if eE != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aw:
	if V != 0 {
		goto bO
	}
	goto at
bP:
	aq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ew {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ew + 1
bQ:
	ex = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ex {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ex + 1
bR:
	bS = 4
	bT = b + 128
	ey = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ey {
		F = aq
		a3 = bT
		as = ar
		a4 = bS
		goto Q
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ez
	if ez != 0 {
		F = aq
		a3 = bT
		as = ar
		a4 = bS
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	F = aq
	a3 = bT
	as = ar
	a4 = bS
	goto Q
bK:
	hg = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	hh = m.G23
	if hg == hh {
		W = a5
		goto an
	}
	eI = 0
	hi = Fn6609(m, b+152)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if hi < eI {
		av = eI
		aw = eJ
		goto j
	}
	W = eJ
	goto an
bv:
	eK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eK {
		goto ax
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eL
	if eL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ax:
	hk = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hl = m.G24
	if hk != hl {
		goto bS
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b0 {
		eN = b0
		goto bT
	}
	eM = b0 + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = eM
	eN = eM
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = p
	b1 = eN
	at = p
bU:
	if 1073741823 < b1 {
		goto ay
	}
	eP = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eP
	if eP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ay:
	hn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ho = m.G22
	if hn == ho {
		goto bV
	}
	hp = *(*int32)(unsafe.Add(a, uint32(b)+160))
	hq = *(*int32)(unsafe.Add(a, uint32(b)+156))
	G = hp
	a6 = -2147483647
	a7 = ci
	au = hq
R:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = at
	b4 = Fn6392(m, G, a7, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b4
	Fn6378(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eU = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eU {
		goto az
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eV
	if eV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	eW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eW {
		goto aA
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eX
	if eX != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aA:
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b5
	if b4 != 0 {
		goto bJ
	}
	av = b5
	aw = b5
	goto j
bS:
	eO = m.Env.PyNumber_Long(m, p)
	a = m.M
	if eO == 0 {
		av = p
		aw = 0
		goto j
	}
	hm = *(*int32)(unsafe.Add(a, uint32(p)))
	b1 = hm
	at = eO
	goto bU
bV:
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eQ {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = eQ + 1
bW:
	eR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eR {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = eR + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Y
	b2 = 2
	b3 = b + 128
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eS {
		G = Y
		a6 = b2
		a7 = b3
		au = X
		goto R
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	if eT != 0 {
		G = Y
		a6 = b2
		a7 = b3
		au = X
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	G = Y
	a6 = b2
	a7 = b3
	au = X
	goto R
bw:
	b6 = m.G1
	Fn6406(m, b6+47921, 2178, b6+1553)
	a = m.M
	Fn6522(m, ao, b+148, b+160, b+152)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[140])))
	Z = Fn6391(m, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Z
	ay = 2180
	if Z == 0 {
		aa = ay
		goto d
	}
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[141])))
	eY = 0
	az = Fn6404(m, Z, hz, eY)
	a = m.M
	if az == eY {
		aa = ay
		goto d
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eZ {
		goto aB
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e0
	if e0 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aB:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b7
	Fn6447(m, az, b7, b7)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e1 {
		aa = ay
		goto d
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e2
	if e2 != 0 {
		aa = ay
		goto d
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aa = ay
	goto d
}
func Fn6964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cn, gc, b, gd, bx, by, co, ge, gf, X, aZ, gg, gh, gi, a0, cp int32
	var r, bz, cq, gj, gk, ai, bA, a1, gl, gm, gn, cr, cs, ct, gp, gq int32
	var U, V, bB, gr, cu, bC, a2, cv, e, cw, cx, cy, g, cz, cA, h int32
	var cB, gs, cC, gt, gu, gv, cD, gw, gx, cE, gy, cF, cG, cH, cI, Y int32
	var cJ, cK, cL, gz, gA, bD, bE, cM, cN, gB, a3, a4, ap, bF, bG, j int32
	var cO, cP, cQ, aj, s, t, p, l, k, Z, gC, f, cR, cS, cT, n int32
	var cU, cV, cW, gD, bH, gE, aq, cX, cY, gF, gG, gH, cZ, bI, ar, gI int32
	var gJ, c0, gK, c1, bJ, c, c2, c3, c4, c5, c6, gL, gM, gN, gO, c7 int32
	var c8, c9, da, gP, db, gQ, dc, gR, gS, ak, dd, de, gT, gU, al, as int32
	var df, dg, bK, bL, dh, di, aa, a5, a6, a7, gV, a8, dj, dk, dl, dm int32
	var dn, do, am, d, dp, dq, dr, gW, ds, gX, dt, gY, gZ, u, du, dv int32
	var g0, g1, q, dw, bM, dx, dy, dz, g2, g3, g4, dA, dB, dC, g5, bN int32
	var a9, dD, i, dE, dF, dG, g6, g7, ba, dH, bO, dI, o, g8, at, g9 int32
	var ha, bP, hb, hc, hd, dJ, R, he, hf, hg, hh, hi, bQ, dK, dL, dM int32
	var hj, au, dN, dO, av, aw, hk, hl, y, bR, hm, dP, hn, ho, hp, hq int32
	var hr, hs, ht, hu, hv, hw, hx, ax, dQ, W, hy, hz, v, bS, hA, dR int32
	var hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, ay, hM, dS, hN, dT int32
	var hO, hP, w, dU, hQ, hR, hS, hT, dV, dW, dX, dY, dZ, hU, bb, hV int32
	var d0, hW, hX, z, d1, d2, bc, d3, hY, hZ, d4, d5, h0, d6, h1, h2 int32
	var az, bd, h3, d7, h4, d8, h5, h6, be, x, d9, bf, ea, h7, h8, eb int32
	var ec, ed, ee, bg, ef, eg, an, ab, bT, h9, eh, ia, ib, ic, id, ie int32
	var ig, ih, ii, ij, ik, il, bh, S, bU, im, in, io, ei, ip, iq, ej int32
	var ek, el, em, en, ao, eo, ep, eq, er, es, ir, is, aA, aB, et, eu int32
	var bV, bW, ev, ew, ac, bi, bj, aC, aD, ex, ey, ez, eA, eB, aE, eC int32
	var eD, ad, bX, it, eE, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE int32
	var bk, T, bY, iF, iG, iH, eF, iI, iJ, eG, eH, eI, eJ, eK, aF, eL int32
	var eM, eN, eO, iK, iL, iM, bZ, b0, eP, eQ, eR, eS, eT, b1, eU, aG int32
	var aH, eV, eW, eX, eY, aI, eZ, e0, e1, e2, e3, e4, e5, b2, b3, b4 int32
	var A, B, e6, e7, e8, e9, b5, b6, fa, b7, b8, b9, fb, fc, fd, fe int32
	var ff, fg, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, C, D, E, F, G int32
	var H, I, J, K, L, N, O, P, Q, fu, fv, aJ, aK, aL, aM, aN int32
	var aO, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, cm, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, ae, af, ag, ah, bu, fG, fH, bv, fI, fJ, fK int32
	var fL, fM, fN, fO, fP, fQ, fR, fS, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7 int32
	var f8, bw, f9, ga, gb, aY int32
	var iN int64
	_, _, _ = gi, gn, gv
	cn = 0
	gc = m.G0
	b = gc - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cn
	gd = m.G1
	iN = *(*int64)(unsafe.Add(a, uint32(gd)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iN
	if l3 == cn {
		goto R
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bx < 0 {
		goto c
	}
	if bx == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a1 + 12298
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a1 + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a1 + 104795
	gl = m.G13
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = m.Env.PyErr_Format(m, gm, a1+104387, b+16)
	a = m.M
c:
	gb = m.G1
	Fn6807(m, gb+12269, 209, gb+839)
	a = m.M
	aY = 0
f:
	m.G0 = b + 112
	return aY
T:
	if aT == 0 {
		goto l
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fT {
		goto l
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fU
	if fU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
l:
	if aV == 0 {
		goto m
	}
	fV = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fV {
		goto m
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fW
	if fW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
m:
	if aU == 0 {
		goto n
	}
	fX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fX {
		goto n
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fY
	if fY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
n:
	if aQ == 0 {
		goto o
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fZ {
		goto o
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f0
	if f0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
o:
	if aP == 0 {
		goto p
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f1 {
		goto p
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f2
	if f2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	if aS == 0 {
		goto q
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < f3 {
		goto q
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = f4
	if f4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
q:
	if aW == 0 {
		goto r
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < f5 {
		goto r
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = f6
	if f6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
r:
	if aX == 0 {
		goto s
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f7 {
		goto s
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f8
	if f8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
s:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bw == 0 {
		aY = aR
		goto f
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f9 {
		aY = aR
		goto f
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ga
	if ga != 0 {
		aY = aR
		goto f
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	aY = aR
	goto f
g:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bu == 0 {
		goto t
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fG {
		goto t
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fH
	if fH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
t:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bv == 0 {
		goto u
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fI {
		goto u
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fJ
	if fJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
u:
	if ah == 0 {
		goto v
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fK {
		goto v
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fL
	if fL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
v:
	if ag == 0 {
		goto w
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fM {
		goto w
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fN
	if fN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
w:
	if af == 0 {
		goto x
	}
	fO = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fO {
		goto x
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fP
	if fP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	if ae == 0 {
		goto y
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fQ {
		goto y
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fR
	if fR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
y:
	fS = m.G1
	Fn6807(m, fS+12269, bq, fS+839)
	a = m.M
	aP = bl
	aQ = bm
	aR = 0
	aS = bn
	aT = bo
	aU = bp
	aV = br
	aW = bs
	aX = bt
	goto T
U:
	cm = 0
	bl = fw
	bm = fx
	bn = fy
	bo = fz
	bp = fA
	bq = fB
	br = fC
	bs = fD
	bt = fE
	ae = fF
	af = cm
	ag = cm
	ah = cm
	goto g
e:
	aO = 0
	fw = aO
	fx = aJ
	fy = aO
	fz = aK
	fA = aL
	fB = aM
	fC = aN
	fD = aO
	fE = aO
	fF = aO
	goto U
aO:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ct
	gp = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[150])))
	U = Fn6799(m, ai, gq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	if U != 0 {
		goto aP
	}
	V = 0
	cb = V
	cc = V
	cd = ai
	ce = V
	cf = ct
	cg = V
	ch = 210
	ci = V
	cj = V
	ck = V
	cl = V
V:
	fh = cb
	fi = cc
	fj = cd
	fk = ce
	fl = cf
	fm = cg
	fn = ch
	fo = ci
	fp = cj
	fq = ck
	fr = cl
	fs = 0
aQ:
	ft = 0
	C = fh
	D = fi
	E = fj
	F = fk
	G = fl
	H = fm
	I = fn
	J = fo
	K = fp
	L = fq
	N = fr
	O = fs
	P = ft
	Q = ft
b:
	fu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fu {
		bl = C
		bm = D
		bn = F
		bo = G
		bp = H
		bq = I
		br = J
		bs = K
		bt = L
		ae = N
		af = O
		ag = P
		ah = Q
		goto g
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fv
	if fv != 0 {
		bl = C
		bm = D
		bn = F
		bo = G
		bp = H
		bq = I
		br = J
		bs = K
		bt = L
		ae = N
		af = O
		ag = P
		ah = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	bl = C
	bm = D
	bn = F
	bo = G
	bp = H
	bq = I
	br = J
	bs = K
	bt = L
	ae = N
	af = O
	ag = P
	ah = Q
	goto g
aR:
	if X == 0 {
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cr {
		goto c
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cs
	if cs != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto c
z:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	cq = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[151])))
	ai = Fn6798(m, gk, b+80, 1)
	a = m.M
	if ai != 0 {
		goto aO
	}
	bA = 0
	aJ = bA
	aK = bz
	aL = bA
	aM = 210
	aN = bA
	goto e
R:
	if l2 != 1 {
		goto aN
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cp {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cp + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	r = a0
	goto z
S:
	ge = m.G1
	gf = Fn6927(m, l3, l1+l2<<2, b+80, b+68, l2, bx, ge+12298)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if gf < 0 {
		goto aR
	}
	if l2 != 0 {
		r = X
		goto z
	}
	if X != 0 {
		r = X
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ + 12298
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aZ + 104795
	gg = m.G13
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_Format(m, gh, aZ+104387, b+48)
	a = m.M
	goto c
aM:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < co {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = co + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = by
	goto S
aP:
	bB = *(*int32)(unsafe.Add(a, uint32(U)))
	gr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if gr != 0 {
		bC = bB
		a2 = 0
		goto W
	}
	if bB <= 1073741823 {
		goto aU
	}
	e = U
A:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
X:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto aV
	}
	cz = 0
	aJ = cz
	aK = e
	aL = cw
	aM = 212
	aN = cz
	goto e
W:
	if 1073741823 < bC {
		e = a2
		goto A
	}
	cv = bC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cv
	if cv != 0 {
		e = a2
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	e = a2
	goto A
aU:
	cu = bB + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = cu
	bC = cu
	a2 = U
	goto W
aV:
	cA = 0
	h = m.Env.PyList_New(m, cA)
	a = m.M
	if h == 0 {
		aJ = cA
		aK = e
		aL = 0
		aM = 213
		aN = g
		goto e
	}
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cB
	gs = m.G5
	if r != gs {
		goto aW
	}
	cC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cC + 14935
	gt = m.G4
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = m.Env.PyErr_Format(m, gu, cC+104551, b)
	a = m.M
	cK = cB
aX:
	aJ = cK
	aK = e
	aL = h
	aM = 214
	aN = g
	goto e
Y:
	cQ = b + 76
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	s = aj
	t = aj
	p = aj
	l = aj
	k = aj
h:
	Z = 0
	gC = Fn6959(m, j, cO, b+108, b+104, b+100, cP)
	a = m.M
	switch gC + 1 {
	case 0:
		C = s
		D = t
		E = j
		F = p
		G = e
		H = h
		I = 214
		J = g
		K = l
		L = k
		N = Z
		O = Z
		P = Z
		Q = Z
		goto b
	case 1:
		goto aY
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto B
	}
	cR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cR {
		goto B
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cS
	if cS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cT
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == cT {
		goto C
	}
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto C
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cV
	if cV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	cW = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[152])))
	bH = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[153])))
	gE = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gD, bH, gE)
	a = m.M
	if aq == 0 {
		goto aZ
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cX {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cX + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	ar = aq
a1:
	gI = m.Env.PyObject_GetOptionalAttr(m, n, ar, b+80)
	a = m.M
	if gI != 0 {
		goto a2
	}
	gJ = m.G5
	c0 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < c0 {
		goto a3
	}
	gK = m.G5
	*(*int32)(unsafe.Add(a, uint32(gK))) = c0 + 1
a3:
	c1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c1
	c = c1
a4:
	c2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c2 {
		goto Z
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c3
	if c3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Z:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c4
	if p == c4 {
		goto D
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		goto D
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gL = m.G12
	if c == gL {
		goto aa
	}
	gM = m.G11
	if c == gM {
		goto aa
	}
	gN = m.G5
	if c != gN {
		goto a5
	}
aa:
	gO = m.G12
	c9 = base.B2i32(c == gO)
a6:
	if c9 == 0 {
		s = n
		t = f
		p = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < da {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = da + 1
a7:
	gP = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[154])))
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if dc == 0 {
		goto a8
	}
	gR = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, c, db)
	a = m.M
	ak = gR
a9:
	dd = 217
	if ak != 0 {
		goto ba
	}
	de = 0
	C = n
	D = f
	E = j
	F = c
	G = e
	H = h
	I = dd
	J = g
	K = l
	L = k
	N = Z
	O = de
	P = de
	Q = e
	goto b
ab:
	j = Y
	cO = 0
	cP = cI
	goto Y
E:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	if ap != 0 {
		j = ap
		cO = bF
		cP = bG
		goto Y
	}
	aJ = 0
	aK = e
	aL = h
	aM = 214
	aN = g
	goto e
i:
	ap = a3
	bF = a4
	bG = 0
	goto E
bb:
	gB = m.Env.PyObject_GetIter(m, r)
	a = m.M
	a3 = gB
	a4 = 0
	goto i
bc:
	cL = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	gz = m.G32
	if cL == gz {
		goto ab
	}
	gA = m.G37
	if cL == gA {
		goto ab
	}
	bD = m.Env.PyObject_GetIter(m, Y)
	a = m.M
	bE = 0
	cM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cM {
		a3 = bD
		a4 = bE
		goto i
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cN
	if cN != 0 {
		a3 = bD
		a4 = bE
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	a3 = bD
	a4 = bE
	goto i
aW:
	cD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gw = m.G10
	gx = m.G1
	if cD == gw {
		goto bd
	}
	cE = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[155])))
	gy = m.G38
	if cD != gy {
		goto be
	}
bd:
	cF = m.Env.PyDict_Size(m, r)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(r)))
	if cG <= 1073741823 {
		goto bf
	}
	ap = r
	bF = cF
	bG = 1
	goto E
be:
	if cE == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	cI = 0
	Y = m.Env.PyObject_VectorcallMethod(m, cE, b+80, int32(-2147483647), cI)
	a = m.M
	if Y != 0 {
		goto bc
	}
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cJ
	cK = cJ
	goto aX
bf:
	cH = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = cG + cH
	ap = r
	bF = cF
	bG = cH
	goto E
F:
	cb = n
	cc = f
	cd = j
	ce = p
	cf = e
	cg = h
	ch = 215
	ci = g
	cj = l
	ck = k
	cl = ca
	goto V
ac:
	fg = 0
	C = n
	D = f
	E = j
	F = c
	G = e
	H = h
	I = fb
	J = g
	K = fc
	L = fd
	N = fe
	O = fg
	P = fg
	Q = ff
	goto b
G:
	fb = b7
	fc = b8
	fd = b9
	fe = 0
	ff = am
	goto ac
H:
	b7 = 218
	b8 = d
	b9 = k
	goto G
I:
	fa = 0
	C = n
	D = f
	E = j
	F = c
	G = e
	H = h
	I = b5
	J = g
	K = d
	L = i
	N = fa
	O = fa
	P = b6
	Q = am
	goto b
ad:
	e9 = 0
	C = n
	D = f
	E = j
	F = c
	G = e
	H = h
	I = e6
	J = g
	K = d
	L = i
	N = e7
	O = e9
	P = e8
	Q = e9
	goto b
a:
	cb = n
	cc = f
	cd = j
	ce = c
	cf = e
	cg = h
	ch = A
	ci = g
	cj = d
	ck = i
	cl = B
	goto V
J:
	fb = b2
	fc = d
	fd = i
	fe = b3
	ff = b4
	goto ac
ae:
	b2 = 221
	b3 = av
	b4 = y
	goto J
af:
	C = n
	D = f
	E = j
	F = c
	G = e
	H = h
	I = e2
	J = g
	K = d
	L = i
	N = e3
	O = e4
	P = 0
	Q = e5
	goto b
ag:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	it = m.G25
	if bX != it {
		goto bg
	}
	eE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eE {
		T = d
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eE + 1
	T = d
ah:
	bY = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iH
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	eF = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T
	iI = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	iJ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(T)+16))
	eH = 25
	eI = 31
	eJ = 2
	eK = 7
	aF = Fn6946(m, b+80, 5, iI+iJ+106, eG<<(uint(eH)%32)>>(uint(eI)%32)+int32(uint32(eG)>>(uint(eJ)%32))&eK|(eF<<(uint(eH)%32)>>(uint(eI)%32)+int32(uint32(eF)>>(uint(eJ)%32))&eK))
	a = m.M
	if aF != 0 {
		goto bh
	}
	e2 = 221
	e3 = av
	e4 = T
	e5 = y
	goto af
ai:
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h9 = m.G25
	if bT != h9 {
		goto bi
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eh {
		S = d
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eh + 1
	S = d
aj:
	bU = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = im
	in = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = in
	io = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = io
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	ei = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	ip = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	iq = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(S)+16))
	ek = 25
	el = 31
	em = 2
	en = 7
	ao = Fn6946(m, b+80, 5, ip+iq+66, ej<<(uint(ek)%32)>>(uint(el)%32)+int32(uint32(ej)>>(uint(em)%32))&en|(ei<<(uint(ek)%32)>>(uint(el)%32)+int32(uint32(ei)>>(uint(em)%32))&en))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	if ao == 0 {
		e2 = W
		e3 = v
		e4 = S
		e5 = am
		goto af
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eo {
		goto ak
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ep
	if ep != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ak:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < er {
		goto al
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = es
	if es != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	ir = *(*int32)(unsafe.Add(a, uint32(v)+4))
	is = m.G22
	if ir == is {
		goto bj
	}
	ac = v
	bi = -2147483647
	bj = cQ
	aC = eq
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	aD = Fn6806(m, ac, bj, bi)
	a = m.M
	Fn6783(m, aC)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ex {
		goto am
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ey
	if ey != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
am:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eA {
		goto an
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eB
	if eB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
an:
	if aD == 0 {
		A = W
		B = ez
		goto a
	}
	aE = 0
	Fn6842(m, aD, aE, aE)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eC {
		A = W
		B = aE
		goto a
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eD
	if eD != 0 {
		A = W
		B = aE
		goto a
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	A = W
	B = aE
	goto a
d:
	b7 = an
	b8 = d
	b9 = i
	goto G
aY:
	ed = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ed {
		goto ao
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ee
	if ee != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ao:
	bg = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bg != 0 {
		goto bk
	}
	fw = s
	fx = t
	fy = p
	fz = e
	fA = h
	fB = 231
	fC = g
	fD = l
	fE = k
	fF = 0
	goto U
aZ:
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY == 0 {
		goto ap
	}
	gF = m.G17
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_GivenExceptionMatches(m, cY, gG)
	a = m.M
	if gH != 0 {
		goto bl
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cZ
	ca = cZ
	goto F
ap:
	bI = Fn6810(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bI
	if bI == 0 {
		ca = Z
		goto F
	}
	ar = bI
	goto a1
bl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
a2:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bJ
	if bJ == 0 {
		ca = Z
		goto F
	}
	c = bJ
	goto a4
a8:
	gS = m.Env.PyObject_GetAttr(m, c, db)
	a = m.M
	ak = gS
	goto a9
bm:
	fh = n
	fi = f
	fj = j
	fk = c
	fl = e
	fm = h
	fn = 216
	fo = g
	fp = l
	fq = k
	fr = 0
	fs = c7
	goto aQ
a5:
	c7 = 0
	c8 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if c8 < c7 {
		goto bm
	}
	c9 = c8
	goto a6
ba:
	gT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gU = m.G22
	if gT == gU {
		goto bn
	}
	aa = e
	a5 = 0
	a6 = b + 84
	a7 = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	gV = Fn6806(m, aa, a6, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gV
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a8 == 0 {
		goto M
	}
	dj = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < dj {
		goto M
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = dk
	if dk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dl {
		goto aq
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dm
	if dm != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aq:
	dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dn {
		goto ar
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = do
	if do != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ar:
	am = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if d != 0 {
		goto bo
	}
	b7 = dd
	b8 = l
	b9 = k
	goto G
bn:
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	df = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < df {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = df + 1
bp:
	dg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dg {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dg + 1
bq:
	bK = 2
	bL = b + 80
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dh {
		aa = as
		a5 = al
		a6 = bL
		a7 = bK
		goto L
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = di
	if di != 0 {
		aa = as
		a5 = al
		a6 = bL
		a7 = bK
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aa = as
	a5 = al
	a6 = bL
	a7 = bK
	goto L
bo:
	if l == 0 {
		goto N
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dp {
		goto N
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dq
	if dq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dr
	gW = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[160])))
	gX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if dt == dr {
		goto br
	}
	gY = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, d, ds)
	a = m.M
	u = gY
bs:
	if u == 0 {
		goto H
	}
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < du {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = du + 1
bt:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dv
	g0 = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	q = m.Env.PyObject_VectorcallMethod(m, g1, b+80, int32(-2147483647), dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dw {
		goto O
	}
	bM = dw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		dy = bM
		goto bu
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dx {
		goto O
	}
	dy = dx
bu:
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dz
	if dz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	if q == 0 {
		goto H
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g3 = m.G37
	if g2 != g3 {
		goto as
	}
	g4 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, q)
	a = m.M
	if g4 == 0 {
		goto as
	}
	dA = *(*int32)(unsafe.Add(a, uint32(q)))
	if dA <= 1073741823 {
		goto bv
	}
	i = q
P:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dE
	if k == dE {
		goto Q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dF {
		goto Q
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dG
	if dG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	g6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if g6 == 0 {
		goto bw
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(g7)))
	dH = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dH {
		o = ba
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dH + 1
	o = ba
at:
	g8 = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[162])))
	g9 = m.G5
	if at != g9 {
		goto bx
	}
	ha = m.G5
	if o != ha {
		goto j
	}
	au = 1
k:
	dN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dN {
		goto au
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dO
	if dO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
au:
	if au == 0 {
		goto by
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = av
	aw = 220
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[163])))
	y = Fn6800(m, hl)
	a = m.M
	if y == av {
		A = aw
		B = av
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hm = m.G25
	if bR != hm {
		goto bz
	}
	dP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dP {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dP + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	ad = f
	goto ag
br:
	gZ = m.Env.PyObject_GetAttr(m, d, ds)
	a = m.M
	u = gZ
	goto bs
av:
	if 1073741823 < bN {
		i = a9
		goto P
	}
	dD = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dD
	if dD != 0 {
		i = a9
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = a9
	goto P
as:
	dC = m.Env.PySequence_List(m, q)
	a = m.M
	if dC == 0 {
		goto H
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(q)))
	bN = g5
	a9 = dC
	goto av
bv:
	dB = dA + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = dB
	bN = dB
	a9 = q
	goto av
bB:
	hj = m.Env.PyUnicode_Equal(m, o, at)
	a = m.M
	au = base.B2i32(hj != 0)
	goto k
j:
	dJ = 219
	R = m.Env.PyObject_RichCompare(m, o, at, int32(2))
	a = m.M
	if R == 0 {
		b5 = dJ
		b6 = o
		goto I
	}
	he = m.G12
	if R == he {
		goto aw
	}
	hf = m.G11
	if R == hf {
		goto aw
	}
	hg = m.G5
	if R != hg {
		goto bC
	}
aw:
	hh = m.G12
	bQ = base.B2i32(R == hh)
bD:
	dK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dK {
		goto ax
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dL
	if dL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ax:
	dM = 0
	if dM <= bQ {
		au = bQ
		goto k
	}
	e6 = dJ
	e7 = dM
	e8 = o
	goto ad
bx:
	bP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hb = m.G23
	if bP == hb {
		goto j
	}
	hc = m.G24
	if bP != hc {
		goto bE
	}
	if o != at {
		goto j
	}
	au = 1
	goto k
bF:
	A = 219
	B = bO
	goto a
bw:
	bO = 0
	dI = Fn6933(m, i, bO)
	a = m.M
	if dI == bO {
		goto bF
	}
	o = dI
	goto at
bE:
	hd = m.G25
	if bP != hd {
		goto j
	}
	if o != at {
		goto bB
	}
	au = 1
	goto k
bC:
	hi = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	bQ = hi
	goto bD
by:
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if dQ == 2 {
		goto bG
	}
	if dQ != -1 {
		goto bH
	}
	an = 224
	goto d
bz:
	hn = m.G24
	if bR != hn {
		goto bI
	}
	ho = m.G24
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+44))
	hq = m.T0[hp].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ax = hq
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	if ax != 0 {
		ad = ax
		goto ag
	}
	goto ae
bI:
	hr = m.G23
	if bR == hr {
		hs = m.G23
		ht = *(*int32)(unsafe.Add(a, uint32(hs)+44))
		hu = m.T0[ht].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ax = hu
		goto ay
	}
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[164])))
	hx = m.Env.PyObject_Format(m, f, hw)
	a = m.M
	ax = hx
	goto ay
bG:
	hM = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[165])))
	hN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(hN)+72))
	if dT == 0 {
		goto bJ
	}
	hO = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, c, dS)
	a = m.M
	w = hO
bK:
	dU = 227
	if w == 0 {
		an = dU
		goto d
	}
	hQ = m.G12
	if w == hQ {
		goto az
	}
	hR = m.G11
	if w == hR {
		goto az
	}
	hS = m.G5
	if w != hS {
		goto bL
	}
az:
	hT = m.G12
	dX = base.B2i32(w == hT)
bM:
	dY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dY {
		goto aA
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dZ
	if dZ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	hU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if dX == 0 {
		goto bN
	}
	hV = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[154])))
	if bb == 0 {
		goto bO
	}
	hW = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, d0)
	a = m.M
	z = hW
bP:
	d1 = 228
	if z == 0 {
		an = d1
		goto d
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if d2 <= bc {
		goto aB
	}
	if bc <= d2>>1 {
		goto aB
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d3 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = d3 + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bc + 1
	hY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(hY+bc<<2))) = z
bR:
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d4 {
		s = n
		t = f
		p = c
		l = d
		k = i
		goto h
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d5
	if d5 != 0 {
		s = n
		t = f
		p = c
		l = d
		k = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bS:
	s = n
	t = f
	p = c
	l = d
	k = i
	goto h
bH:
	W = 225
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[163])))
	v = Fn6800(m, hz)
	a = m.M
	if v == 0 {
		an = W
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hA = m.G25
	if bS != hA {
		goto bT
	}
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dR {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dR + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	ab = f
	goto ai
bT:
	hB = m.G24
	if bS != hB {
		goto bV
	}
	hC = m.G24
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+44))
	hE = m.T0[hD].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ay = hE
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	if ay != 0 {
		ab = ay
		goto ai
	}
	b2 = W
	b3 = v
	b4 = am
	goto J
bV:
	hF = m.G23
	if bS == hF {
		hG = m.G23
		hH = *(*int32)(unsafe.Add(a, uint32(hG)+44))
		hI = m.T0[hH].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ay = hI
		goto aC
	}
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[164])))
	hL = m.Env.PyObject_Format(m, f, hK)
	a = m.M
	ay = hL
	goto aC
bJ:
	hP = m.Env.PyObject_GetAttr(m, c, dS)
	a = m.M
	w = hP
	goto bK
bL:
	dV = 0
	dW = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dW < dV {
		e6 = dU
		e7 = dV
		e8 = w
		goto ad
	}
	dX = dW
	goto bM
bN:
	h0 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[166])))
	if bb == 0 {
		goto bW
	}
	h1 = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, d6)
	a = m.M
	az = h1
bX:
	bd = 230
	if az == 0 {
		an = bd
		goto d
	}
	h3 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[154])))
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(h4)+72))
	if d8 == 0 {
		goto bY
	}
	h5 = m.T0[d8].(func(*base.Module, int32, int32) int32)(m, c, d7)
	a = m.M
	be = h5
bZ:
	if be == 0 {
		b5 = bd
		b6 = az
		goto I
	}
	x = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	if x != 0 {
		goto b0
	}
	C = n
	D = f
	E = j
	F = c
	G = e
	H = h
	I = bd
	J = g
	K = d
	L = i
	N = be
	O = 0
	P = az
	Q = am
	goto b
bO:
	hX = m.Env.PyObject_GetAttr(m, c, d0)
	a = m.M
	z = hX
	goto bP
aB:
	hZ = m.Env.PyList_Append(m, g, z)
	a = m.M
	if hZ == -1 {
		b5 = d1
		b6 = z
		goto I
	}
	goto bR
bW:
	h2 = m.Env.PyObject_GetAttr(m, c, d6)
	a = m.M
	az = h2
	goto bX
bY:
	h6 = m.Env.PyObject_GetAttr(m, c, d7)
	a = m.M
	be = h6
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = az
	d9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if d9 <= bf {
		goto aD
	}
	if bf <= d9>>1 {
		goto aD
	}
	ea = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ea {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ea + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bf + 1
	h7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h7+bf<<2))) = x
b2:
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto aE
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ec
	if ec != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto bS
aD:
	h8 = m.Env.PyList_Append(m, h, x)
	a = m.M
	if h8 == -1 {
		an = bd
		goto d
	}
	goto b2
bk:
	ef = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ef {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ef + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(bg)+16)) = g
	eg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eg {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eg + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(bg)+20)) = h
	aP = s
	aQ = t
	aR = bg
	aS = p
	aT = e
	aU = h
	aV = g
	aW = l
	aX = k
	goto T
bi:
	ia = m.G24
	if bT != ia {
		goto b5
	}
	ib = m.G24
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+44))
	id = m.T0[ic].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bh = id
aF:
	if bh == 0 {
		b2 = W
		b3 = v
		b4 = am
		goto J
	}
	S = bh
	goto aj
b5:
	ie = m.G23
	if bT == ie {
		ig = m.G23
		ih = *(*int32)(unsafe.Add(a, uint32(ig)+44))
		ii = m.T0[ih].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		bh = ii
		goto aF
	}
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[164])))
	il = m.Env.PyObject_Format(m, d, ik)
	a = m.M
	bh = il
	goto aF
bj:
	aA = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(v)+12))
	et = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < et {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = et + 1
b6:
	eu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eu {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eu + 1
b7:
	bV = 2
	bW = b + 72
	ev = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ev {
		ac = aA
		bi = bV
		bj = bW
		aC = aB
		goto K
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ew
	if ew != 0 {
		ac = aA
		bi = bV
		bj = bW
		aC = aB
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ac = aA
	bi = bV
	bj = bW
	aC = aB
	goto K
bg:
	iu = m.G24
	if bX != iu {
		goto b8
	}
	iv = m.G24
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+44))
	ix = m.T0[iw].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bk = ix
aG:
	if bk == 0 {
		goto ae
	}
	T = bk
	goto ah
b8:
	iy = m.G23
	if bX == iy {
		iz = m.G23
		iA = *(*int32)(unsafe.Add(a, uint32(iz)+44))
		iB = m.T0[iA].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		bk = iB
		goto aG
	}
	iC = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[164])))
	iE = m.Env.PyObject_Format(m, d, iD)
	a = m.M
	bk = iE
	goto aG
bh:
	eL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eL {
		goto aH
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eM
	if eM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eN {
		goto aI
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eO
	if eO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aI:
	iK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	iL = m.G22
	if iK == iL {
		goto b9
	}
	iM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eT = -2147483647
	b1 = iM
	eU = cQ
	aG = y
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	aH = Fn6806(m, aG, eU, eT)
	a = m.M
	Fn6783(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eV {
		goto aJ
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eW
	if eW != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aJ:
	eX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eX {
		goto aK
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eY
	if eY != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aK:
	aI = 0
	if aH == aI {
		A = aw
		B = aI
		goto a
	}
	eZ = 0
	Fn6842(m, aH, eZ, eZ)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e0 {
		A = aw
		B = aI
		goto a
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e1
	if e1 != 0 {
		A = aw
		B = aI
		goto a
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	A = aw
	B = aI
	goto a
b9:
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eP = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eP {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eP + 1
cb:
	eQ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eQ {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eQ + 1
cc:
	eR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eR {
		goto aL
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eS
	if eS != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aL:
	eT = 2
	b1 = b0
	eU = b + 72
	aG = bZ
	goto ca
}
func Fn7512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, fC, b, fD, bm, bn, bZ, bo, fE, fF, K, aP, fG, fH, fI, aQ int32
	var b0, d, aR, fJ, bp, fK, fL, fM, b1, fN, aS, fO, fP, fQ, b2, b3 int32
	var fR, k, b4, fS, fT, fU, fV, b5, b6, b7, b8, b9, ca, cb, cc, fW int32
	var fX, fY, fZ, cd, f0, f1, l, ce, bq, f2, f3, cf, cg, al, L, ch int32
	var ci, c, cj, f4, ck, f5, cl, f6, f7, f, aT, aU, f8, cm, f9, ga int32
	var gb, cn, gc, gd, co, ge, gf, cp, cq, br, N, cr, cs, gg, gh, bs int32
	var bt, ct, cu, gi, F, T, cv, gj, cw, gk, cx, gl, gm, g, G, aV int32
	var gn, cy, gp, gq, gr, cz, gs, gt, cA, gu, gv, cB, cC, bu, O, cD int32
	var cE, gw, gx, bv, bw, cF, cG, gy, H, U, B, cH, cI, cJ, aW, q int32
	var r, gz, gA, V, cK, cL, am, cM, cN, bx, cO, gB, by, gC, an, cP int32
	var cQ, gD, gE, gF, bz, cR, cS, I, gG, gH, aX, aY, cT, cU, cV, cW int32
	var ao, cX, W, cY, cZ, s, c0, c1, c2, c3, c4, gI, gJ, gK, gL, c5 int32
	var c6, c7, c8, gM, X, Y, c9, da, ap, db, dc, C, dd, de, df, aZ int32
	var n, o, gN, gO, Z, dg, dh, di, aa, dj, dk, dl, gP, bA, gQ, aq int32
	var dm, dn, gR, gS, gT, bB, ar, a0, do, dp, dq, dr, ds, gU, bC, gV int32
	var as, dt, du, gW, gX, gY, bD, J, gZ, g0, a1, a2, dv, dw, dx, dy int32
	var at, dz, ab, dA, dB, t, dC, dD, dE, dF, dG, g1, g2, g3, g4, dH int32
	var dI, dJ, dK, g5, dL, dM, dN, dO, dP, au, av, g6, g7, D, a3, g8 int32
	var dQ, g9, dR, ha, hb, P, dS, hc, dT, hd, dU, he, hf, Q, hg, hh int32
	var a4, bE, dV, dW, dX, dY, a5, aw, dZ, d0, hi, R, d1, e, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, hj, hk, ed, ee, ax, ef, hl int32
	var bF, a6, eg, hm, eh, bG, ei, ej, ay, hn, ho, hp, hq, bH, ek, el int32
	var em, hr, hs, ht, az, en, a7, eo, bI, ep, bJ, eq, er, es, aA, aB int32
	var aC, et, eu, h, ev, ew, hu, a8, bK, hv, ex, hw, a9, bL, hx, ey int32
	var hy, hz, ez, eA, i, S, ac, eB, hA, hB, hC, hD, eC, eD, eE, bM int32
	var hE, eF, hF, eG, hG, hH, p, eH, hI, hJ, ba, eI, bN, eJ, eK, eL int32
	var eM, eN, hK, ad, eO, hL, eP, hM, hN, eQ, bb, eR, eS, eT, eU, eV int32
	var eW, eX, bc, bd, bO, bP, be, eY, eZ, bf, e0, hO, hP, hQ, hR, hS int32
	var bQ, bR, e1, ae, aD, aE, aF, e2, e3, aG, e4, e5, u, v, w, x int32
	var j, y, z, e6, e7, aH, e8, e9, fa, fb, aI, aJ, aK, aL, fc, bg int32
	var bh, bS, bT, bU, bV, bW, bX, bi, fd, fe, ff, fg, fh, fi, aM, fj int32
	var bj, fk, fl, bk, fm, fn, fo, fp, fq, af, ag, ah, ai, aj, ak, fr int32
	var fs, ft, fu, fv, fw, fx, fy, E, A, bl, fz, fA, fB, aN, aO int32
	var hT int64
	_, _, _, _, _, _, _ = fI, fQ, gb, gr, hq, ht, hS
	bY = 0
	fC = m.G0
	b = fC - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bY
	fD = m.G1
	hT = *(*int64)(unsafe.Add(a, uint32(fD)+uint32(_consts[167])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hT
	if l3 == bY {
		goto K
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bm < 0 {
		goto c
	}
	if bm == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto aK
	default:
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS + 17592
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aS + 104795
	fO = m.G13
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = m.Env.PyErr_Format(m, fP, aS+104387, b+80)
	a = m.M
c:
	fB = m.G1
	Fn7346(m, fB+17568, 433, fB+1454)
	a = m.M
	aN = 0
	aO = b
j:
	m.G0 = aO + 192
	return aN
M:
	b4 = 0
	if k != 0 {
		goto aM
	}
	bg = 436
m:
	bh = 0
	bS = bh
	bT = bh
	bU = bh
	bV = b4
	bW = bg
	bX = bh
N:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bi == 0 {
		goto n
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fd {
		goto n
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fe
	if fe != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
n:
	ff = bX
	fg = bS
	fh = bT
	fi = bU
	aM = bV
	fj = bW
aN:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bj == 0 {
		goto o
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fk {
		goto o
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fl
	if fl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
o:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bk == 0 {
		goto p
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fm {
		goto p
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fn
	if fn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
p:
	if aM == 0 {
		goto q
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fo {
		goto q
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fp
	if fp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
q:
	fq = m.G1
	Fn7346(m, fq+17568, fj, fq+1454)
	a = m.M
	af = 0
	ag = ff
	ah = fg
	ai = b
	aj = fh
	ak = fi
O:
	if ah == 0 {
		goto r
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fr {
		goto r
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fs
	if fs != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
r:
	if aj == 0 {
		goto s
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ft {
		goto s
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fu
	if fu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
s:
	if ak == 0 {
		goto t
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fv {
		goto t
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fw
	if fw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
t:
	if ag == 0 {
		E = af
		A = ai
		goto e
	}
	fx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fx {
		E = af
		A = ai
		goto e
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fy
	if fy != 0 {
		E = af
		A = ai
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	E = af
	A = ai
e:
	bl = *(*int32)(unsafe.Add(a, uint32(A)+140))
	if bl == 0 {
		aN = E
		aO = A
		goto j
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fz {
		aN = E
		aO = A
		goto j
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fA
	if fA != 0 {
		aN = E
		aO = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	aN = E
	aO = A
	goto j
P:
	fR = m.Env.PyObject_GetAttr(m, d, bp)
	a = m.M
	k = fR
	goto M
aO:
	if K == 0 {
		goto c
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b2 {
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b3
	if b3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto c
u:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	fJ = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[168])))
	fK = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(fK)+87)))
	if fL&16 == aR {
		goto P
	}
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(fM)+72))
	if b1 == 0 {
		goto P
	}
	fN = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, d, bp)
	a = m.M
	k = fN
	goto M
K:
	if l2 != 1 {
		goto aL
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b0 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aQ
	d = aQ
	goto u
L:
	bo = 0
	fE = m.G1
	fF = Fn7464(m, l3, l1+l2<<2, b+144, bo, b+140, l2, bm, fE+17592, bo)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fF < bo {
		goto aO
	}
	if l2 != 0 {
		d = K
		goto u
	}
	if K != 0 {
		d = K
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP + 17592
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP + 104795
	fG = m.G13
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, aP+104387, b+112)
	a = m.M
	goto c
aK:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bZ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bZ + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bn
	goto L
aM:
	fS = m.G12
	if k == fS {
		goto Q
	}
	fT = m.G11
	if k == fT {
		goto Q
	}
	fU = m.G5
	if k != fU {
		goto aR
	}
Q:
	fV = m.G12
	b7 = base.B2i32(k == fV)
aS:
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	if b7 == 0 {
		goto aT
	}
	ca = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < cb {
		E = ca
		A = b
		goto e
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = cb + 1
	E = cc
	A = b
	goto e
f:
	fc = 0
	bS = aI
	bT = fc
	bU = fc
	bV = aJ
	bW = aK
	bX = aL
	goto N
S:
	if aH == 0 {
		goto v
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fa {
		goto v
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fb
	if fb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
v:
	aI = e8
	aJ = b4
	aK = e9
	aL = 0
	goto f
a:
	e6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e6 {
		goto T
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e7
	if e7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	aH = x
	e8 = y
	e9 = z
	goto S
b:
	x = 0
	j = u
	y = v
	z = w
	goto a
aR:
	b5 = 0
	b6 = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if b5 <= b6 {
		b7 = b6
		goto aS
	}
	u = k
	v = b5
	w = 436
	goto b
aT:
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[169])))
	fY = m.Env.PyObject_GetOptionalAttr(m, d, fX, b+144)
	a = m.M
	if fY != 0 {
		goto aU
	}
	fZ = m.G11
	cd = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < cd {
		goto aV
	}
	f0 = m.G11
	*(*int32)(unsafe.Add(a, uint32(f0))) = cd + 1
aV:
	f1 = m.G11
	al = 0
	L = f1
k:
	ch = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ch {
		goto U
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ci
	if ci != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
U:
	c = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		goto aW
	}
	if c != 0 {
		goto aX
	}
	bg = 441
	goto m
aU:
	l = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if l == 0 {
		bg = 438
		goto m
	}
	ce = m.G12
	bq = base.B2i32(l == ce)
	if l == ce {
		al = bq
		L = l
		goto k
	}
	f2 = m.G11
	if l == f2 {
		al = bq
		L = l
		goto k
	}
	f3 = m.G5
	if l == f3 {
		al = bq
		L = l
		goto k
	}
	cf = 0
	cg = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if cf <= cg {
		al = cg
		L = l
		goto k
	}
	u = l
	v = cf
	w = 438
	goto b
V:
	if aE == 0 {
		goto w
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e2 {
		goto w
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e3
	if e3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
w:
	aG = 0
	if aD == aG {
		x = C
		j = c
		y = aG
		z = aF
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e4 {
		x = C
		j = c
		y = aG
		z = aF
		goto a
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e5
	if e5 != 0 {
		x = C
		j = c
		y = aG
		z = aF
		goto a
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	x = C
	j = c
	y = aG
	z = aF
	goto a
d:
	aD = aa
	aE = Z
	aF = ae
	goto V
W:
	ae = 444
	goto d
X:
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
	goto W
g:
	Fn7317(m, av)
	a = m.M
	Fn7317(m, au)
	a = m.M
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[170])))
	D = Fn7335(m, g7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = D
	if D != 0 {
		goto aY
	}
	a3 = 0
	ff = a3
	fg = c
	fh = a3
	fi = a3
	aM = a3
	fj = 448
	goto aN
Y:
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	au = dO
	av = dP
	goto g
Z:
	de = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < de {
		goto aa
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = df
	if df != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aZ
	n = aZ
	o = aZ
x:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+184))
	gO = Fn7496(m, C, gN, b+188, b+176, b+180, dd)
	a = m.M
	switch gO + 1 {
	case 0:
		aD = n
		aE = o
		aF = 443
		goto V
	case 1:
		goto aZ
	default:
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if o == 0 {
		goto y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dg {
		goto y
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dh
	if dh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = di
	aa = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if n == di {
		goto z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dj {
		goto z
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dk
	if dk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	dl = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[171])))
	bA = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[172])))
	gQ = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, gP, bA, gQ)
	a = m.M
	if aq == 0 {
		goto a0
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dm {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dm + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aq
	ar = aq
a2:
	a0 = 444
	do = m.Env.PyObject_IsInstance(m, aa, ar)
	a = m.M
	if do == -1 {
		ae = a0
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dp {
		goto ab
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dq
	if dq != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if do != 0 {
		n = aa
		o = Z
		goto x
	}
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dr
	ds = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[171])))
	bC = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[173])))
	gV = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, gU, bC, gV)
	a = m.M
	if as == dr {
		goto a3
	}
	dt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dt {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dt + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = as
	J = as
a5:
	gZ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	g0 = m.G22
	if gZ == g0 {
		goto a6
	}
	at = J
	dz = -2147483646
	ab = 0
	dA = b + 148
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ab
	dB = 0
	t = Fn7343(m, at, dA, dz, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	if ab == dB {
		goto A
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dC {
		goto A
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dD
	if dD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	dE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dE {
		goto ac
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dF
	if dF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ac:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dG
	if t == dG {
		ae = a0
		goto d
	}
	g1 = m.G12
	if t == g1 {
		goto ad
	}
	g2 = m.G11
	if t == g2 {
		goto ad
	}
	g3 = m.G5
	if t != g3 {
		goto a8
	}
ad:
	g4 = m.G12
	dI = base.B2i32(t == g4)
a9:
	dJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dJ {
		goto ae
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dK
	if dK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if dI != 0 {
		n = aa
		o = Z
		goto x
	}
	g5 = m.Env.PyDict_SetItem(m, c, Z, aa)
	a = m.M
	if g5 == 0 {
		n = aa
		o = Z
		goto x
	}
	ae = 442
	goto d
af:
	C = N
	dd = 0
	goto Z
aW:
	if c != 0 {
		goto ba
	}
	bg = 447
	goto m
aX:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cj
	f4 = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[174])))
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(f5)+72))
	if cl == cj {
		goto bb
	}
	f6 = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, d, ck)
	a = m.M
	f = f6
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = f
	aT = 443
	aU = 0
	if f == aU {
		u = c
		v = aU
		w = aT
		goto b
	}
	f8 = m.G5
	if f != f8 {
		goto bd
	}
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm + 14935
	f9 = m.G4
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, cm+104551, b+64)
	a = m.M
	u = c
	v = aU
	w = aT
	goto b
bb:
	f7 = m.Env.PyObject_GetAttr(m, d, ck)
	a = m.M
	f = f7
	goto bc
bd:
	cn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gc = m.G10
	gd = m.G1
	if cn == gc {
		goto be
	}
	co = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[175])))
	ge = m.G38
	if cn != ge {
		goto bf
	}
be:
	gf = m.Env.PyDict_Size(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gf
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		F = f
		T = 1
		goto h
	}
	cq = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = cp + cq
	F = f
	T = cq
h:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = F
	if F == 0 {
		u = c
		v = aU
		w = aT
		goto b
	}
	C = F
	dd = T
	goto Z
bf:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = br
	if co == br {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	N = m.Env.PyObject_VectorcallMethod(m, co, b+144, int32(-2147483647), int32(0))
	a = m.M
	if N != 0 {
		goto bh
	}
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cr
	u = c
	v = cr
	w = aT
	goto b
bg:
	gi = m.Env.PyObject_GetIter(m, f)
	a = m.M
	F = gi
	T = br
	goto h
bh:
	cs = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gg = m.G32
	if cs == gg {
		goto af
	}
	gh = m.G37
	if cs == gh {
		goto af
	}
	bs = m.Env.PyObject_GetIter(m, N)
	a = m.M
	bt = 0
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		F = bs
		T = bt
		goto h
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cu
	if cu != 0 {
		F = bs
		T = bt
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	F = bs
	T = bt
	goto h
ba:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cv
	gj = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[174])))
	gk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if cx == cv {
		goto bi
	}
	gl = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, d, cw)
	a = m.M
	g = gl
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g
	G = 447
	aV = 0
	if g == aV {
		u = c
		v = aV
		w = G
		goto b
	}
	gn = m.G5
	if g != gn {
		goto bk
	}
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cy + 14935
	gp = m.G4
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, cy+104551, b)
	a = m.M
	u = c
	v = aV
	w = G
	goto b
bi:
	gm = m.Env.PyObject_GetAttr(m, d, cw)
	a = m.M
	g = gm
	goto bj
bk:
	cz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gs = m.G10
	gt = m.G1
	if cz == gs {
		goto bl
	}
	cA = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[175])))
	gu = m.G38
	if cz != gu {
		goto bm
	}
bl:
	gv = m.Env.PyDict_Size(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gv
	cB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cB {
		H = g
		U = 1
		goto i
	}
	cC = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cB + cC
	H = g
	U = cC
i:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = H
	if H == 0 {
		u = c
		v = aV
		w = G
		goto b
	}
	B = H
	cH = U
bn:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		goto ag
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ag:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aW
	q = aW
	r = aW
ah:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	gA = Fn7496(m, B, gz, b+184, b+172, b+180, cH)
	a = m.M
	switch gA + 1 {
	case 0:
		X = q
		Y = r
		goto ai
	case 1:
		goto bo
	default:
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto B
	}
	cK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cK {
		goto B
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cL
	if cL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	am = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if q == 0 {
		goto C
	}
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		goto C
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bx
	cO = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[171])))
	by = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[173])))
	gC = *(*int32)(unsafe.Add(a, uint32(by)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, gB, by, gC)
	a = m.M
	if an == bx {
		goto bp
	}
	cP = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cP {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cP + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = an
	I = an
br:
	gG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gH = m.G22
	if gG == gH {
		goto bs
	}
	ao = I
	cX = -2147483646
	W = 0
	cY = b + 148
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = W
	cZ = 0
	s = Fn7343(m, ao, cY, cX, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s
	if W == cZ {
		goto D
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < c0 {
		goto D
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = c1
	if c1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c2 {
		goto aj
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c3
	if c3 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aj:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = c4
	if s == c4 {
		goto l
	}
	gI = m.G12
	if s == gI {
		goto ak
	}
	gJ = m.G11
	if s == gJ {
		goto ak
	}
	gK = m.G5
	if s != gK {
		goto bu
	}
ak:
	gL = m.G12
	c6 = base.B2i32(s == gL)
bv:
	c7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c7 {
		goto al
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c8
	if c8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	if c6 != 0 {
		q = am
		r = V
		goto ah
	}
	gM = m.Env.PyDict_SetItem(m, c, V, am)
	a = m.M
	if gM == 0 {
		q = am
		r = V
		goto ah
	}
	X = am
	Y = V
ai:
	if Y == 0 {
		goto E
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c9 {
		goto E
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = da
	if da != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	ap = 0
	if X == ap {
		x = B
		j = c
		y = ap
		z = G
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < db {
		x = B
		j = c
		y = ap
		z = G
		goto a
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dc
	if dc != 0 {
		x = B
		j = c
		y = ap
		z = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	x = B
	j = c
	y = ap
	z = G
	goto a
am:
	B = O
	cH = 0
	goto bn
bm:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bu
	if cA == bu {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	O = m.Env.PyObject_VectorcallMethod(m, cA, b+144, int32(-2147483647), int32(0))
	a = m.M
	if O != 0 {
		goto bx
	}
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cD
	u = c
	v = cD
	w = G
	goto b
bw:
	gy = m.Env.PyObject_GetIter(m, g)
	a = m.M
	H = gy
	U = bu
	goto i
bx:
	cE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gw = m.G32
	if cE == gw {
		goto am
	}
	gx = m.G37
	if cE == gx {
		goto am
	}
	bv = m.Env.PyObject_GetIter(m, O)
	a = m.M
	bw = 0
	cF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cF {
		H = bv
		U = bw
		goto i
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cG
	if cG != 0 {
		H = bv
		U = bw
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	H = bv
	U = bw
	goto i
l:
	X = am
	Y = V
	goto ai
bo:
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		au = q
		av = r
		goto g
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cS
	if cS != 0 {
		au = q
		av = r
		goto g
	}
	dN = B
	dO = q
	dP = r
	goto Y
bp:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto an
	}
	gD = m.G17
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_GivenExceptionMatches(m, cQ, gE)
	a = m.M
	if gF != 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	goto l
an:
	bz = Fn7352(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bz
	if bz != 0 {
		I = bz
		goto br
	}
	goto l
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bs:
	aX = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cT {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cT + 1
bz:
	cU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cU {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cU + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aY
	cV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cV {
		goto ao
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cW
	if cW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	ao = aY
	cX = 3
	W = aX
	cY = b + 144
	goto bt
bu:
	c5 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if c5 < 0 {
		goto l
	}
	c6 = c5
	goto bv
aZ:
	dL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dL {
		au = n
		av = o
		goto g
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dM
	if dM != 0 {
		au = n
		av = o
		goto g
	}
	dN = C
	dO = n
	dP = o
	goto Y
a0:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto ap
	}
	gR = m.G17
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_GivenExceptionMatches(m, dn, gS)
	a = m.M
	if gT != 0 {
		goto bB
	}
	e1 = b + 180
	goto X
ap:
	bB = Fn7352(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bB
	if bB == 0 {
		goto W
	}
	ar = bB
	goto a2
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
a3:
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du == 0 {
		goto aq
	}
	gW = m.G17
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_GivenExceptionMatches(m, du, gX)
	a = m.M
	if gY != 0 {
		goto bC
	}
	e1 = b + 172
	goto X
aq:
	bD = Fn7352(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bD
	if bD == 0 {
		ae = a0
		goto d
	}
	J = bD
	goto a5
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
a6:
	a1 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dv {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dv + 1
bD:
	dw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dw {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = dw + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a2
	dx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dx {
		goto ar
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dy
	if dy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ar:
	at = a2
	dz = 3
	ab = a1
	dA = b + 144
	goto a7
a8:
	dH = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if dH < 0 {
		ae = a0
		goto d
	}
	dI = dH
	goto a9
aY:
	g8 = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[176])))
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if dR == 0 {
		goto bF
	}
	ha = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, d, dQ)
	a = m.M
	P = ha
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = P
	dS = 0
	if P == dS {
		goto as
	}
	hc = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[177])))
	hd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(hd)+72))
	if dU == 0 {
		goto bH
	}
	he = m.T0[dU].(func(*base.Module, int32, int32) int32)(m, d, dT)
	a = m.M
	Q = he
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Q
	if Q == 0 {
		goto as
	}
	hg = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hh = m.G22
	if hg == hh {
		goto bJ
	}
	a5 = 0
	aw = D
	dZ = b + 144 | 4
	d0 = -2147483646
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5
	hi = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[178])))
	if R == 0 {
		eb = a5
		goto bL
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d1 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = d1 + 1
bM:
	e = m.Env.PyObject_Vectorcall(m, aw, dZ, d0, R)
	a = m.M
	Fn7317(m, a5)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d2 {
		goto at
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d3
	if d3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < d4 {
		goto au
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = d5
	if d5 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	d6 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d6 {
		goto av
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d7
	if d7 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
av:
	d8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d8 {
		goto aw
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d9
	if d9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aw:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ea
	if e != 0 {
		goto bN
	}
	eb = ea
bL:
	aH = eb
	e8 = c
	e9 = 448
	goto S
bF:
	hb = m.Env.PyObject_GetAttr(m, d, dQ)
	a = m.M
	P = hb
	goto bG
as:
	aI = c
	aJ = 0
	aK = 448
	aL = dS
	goto f
bH:
	hf = m.Env.PyObject_GetAttr(m, d, dT)
	a = m.M
	Q = hf
	goto bI
bJ:
	a4 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dV {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dV + 1
bO:
	dW = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dW {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dW + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a4
	dX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dX {
		goto ax
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dY
	if dY != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ax:
	a5 = bE
	aw = a4
	dZ = b + 144
	d0 = 3
	goto bK
bN:
	ec = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hj = m.G32
	if ec == hj {
		goto bQ
	}
	hk = m.G37
	if ec != hk {
		goto bR
	}
	ed = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ed != 3 {
		ay = ed
		goto ay
	}
	ee = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ef {
		bF = ee
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ef + 1
	hl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = hl
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ax
	a6 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eg {
		eh = bF
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = eg + 1
	hm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eh = hm
bT:
	bG = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(bG)))
	if ei <= 1073741823 {
		bJ = bG
		eq = ax
		er = a6
		es = ei
		goto az
	}
	aA = bG
	aB = ax
	aC = a6
aA:
	et = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < et {
		i = aA
		S = aB
		ac = aC
		goto F
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eu
	if eu != 0 {
		i = aA
		S = aB
		ac = aC
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = aA
	S = aB
	ac = aC
F:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eB
	hA = m.G12
	if i == hA {
		goto aB
	}
	hB = m.G11
	if i == hB {
		goto aB
	}
	hC = m.G5
	if i != hC {
		goto bU
	}
aB:
	hD = m.G12
	eE = base.B2i32(i == hD)
bV:
	if eE == 0 {
		goto bW
	}
	bM = 0
	Fn7383(m, i, bM, bM)
	a = m.M
	bc = bM
	bd = 450
G:
	bS = c
	bT = S
	bU = ac
	bV = bc
	bW = bd
	bX = i
	goto N
H:
	x = bQ
	j = e
	y = c
	z = bR
	goto a
I:
	eY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eY {
		goto aC
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eZ
	if eZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aC:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bf
	e0 = 448
	hO = Fn7497(m)
	a = m.M
	if hO == bf {
		goto bX
	}
	aI = c
	aJ = be
	aK = e0
	aL = bf
	goto f
bY:
	ev = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ev {
		goto aD
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ew
	if ew != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	hu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(hu)+112))
	bK = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bK
	hv = m.G1
	if bK != 0 {
		goto bZ
	}
	ex = 0
	bO = hv + 21106
	bP = ex
	be = ex
	goto I
aE:
	bQ = 0
	bR = 448
	goto H
bR:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h
	if h != 0 {
		goto bY
	}
	goto aE
az:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = es + 1
	aA = bJ
	aB = eq
	aC = er
	goto aA
b0:
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = az
	en = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < en {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = en + 1
b1:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eo {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = eo + 1
b2:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ep = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741824 <= ep {
		aA = bI
		aB = az
		aC = a7
		goto aA
	}
	bJ = bI
	eq = az
	er = a7
	es = ep
	goto az
ay:
	if ay < 4 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 3
	hn = m.G1
	ho = m.G26
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, hn+104471, b+16)
	a = m.M
	goto aE
bQ:
	ej = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ej == 3 {
		goto b0
	}
	ay = ej
	goto ay
b3:
	bH = 0
	ek = 448
	if ay < bH {
		bQ = bH
		bR = ek
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	el = m.G1
	if ay == 1 {
		goto b4
	}
	em = 21106
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = el + em
	hr = m.G26
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_Format(m, hs, el+41674, b+32)
	a = m.M
	bQ = bH
	bR = ek
	goto H
b4:
	em = 104795
	goto b5
bZ:
	hw = m.G1
	a9 = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if a9 == 0 {
		bO = hw + 104795
		bP = 1
		be = 0
		goto I
	}
	bL = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bL
	hx = m.G1
	if bL == 0 {
		bO = hx + 21106
		bP = 2
		be = a9
		goto I
	}
	ey = 0
	hy = m.T0[a8].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	hz = Fn7500(m, hy, 3)
	a = m.M
	if !(ey <= hz) {
		aI = c
		aJ = a9
		aK = 448
		aL = ey
		goto f
	}
	ez = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ez {
		goto aF
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eA
	if eA != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	i = bL
	S = bK
	ac = a9
	goto F
bU:
	eC = 0
	eD = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if eC <= eD {
		eE = eD
		goto bV
	}
	bc = eC
	bd = 449
	goto G
bW:
	hE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[174])))
	hF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(hF)+72))
	if eG == 0 {
		goto b6
	}
	hG = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, d, eF)
	a = m.M
	p = hG
b7:
	if p == 0 {
		goto aG
	}
	eH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eH {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = eH + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = p
	ba = m.Env.PyObject_VectorcallMethod(m, hJ, b+144, int32(-2147483646), int32(0))
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(p)))
	if eI < 1073741824 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
J:
	if ba == 0 {
		goto aG
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eM {
		goto aH
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eN
	if eN != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aH:
	hK = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[180])))
	eO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eO {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = eO + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	hL = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hL
	eP = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ad
	eQ = 0
	bb = m.Env.PyObject_VectorcallMethod(m, hN, b+144, int32(-2147483644), eQ)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eR {
		goto aI
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eS
	if eS != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aI:
	if bb != 0 {
		goto cb
	}
	bc = eQ
	bd = 452
	goto G
b6:
	hH = m.Env.PyObject_GetAttr(m, d, eF)
	a = m.M
	p = hH
	goto b7
aG:
	bc = 0
	bd = 451
	goto G
b9:
	bN = eI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bN
	if bN == 0 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eK = bN
cd:
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eL
	if eL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto J
cc:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eJ {
		goto J
	}
	eK = eJ
	goto cd
cb:
	eT = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eT {
		goto aJ
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eU
	if eU != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aJ:
	eV = m.G5
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < eW {
		af = eV
		ag = i
		ah = c
		ai = b
		aj = S
		ak = ac
		goto O
	}
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(eX))) = eW + 1
	af = eX
	ag = i
	ah = c
	ai = b
	aj = S
	ak = ac
	goto O
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bO
	hP = m.G1
	hQ = m.G26
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = m.Env.PyErr_Format(m, hR, hP+41674, b+48)
	a = m.M
	aI = c
	aJ = be
	aK = e0
	aL = bf
	goto f
}
func Fn9033(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cP, d, aZ, cQ, au, cR, H, a0, cS, a1, a2, cT, cU, cV, av, cW int32
	var I, aw, a3, cX, cY, a4, cZ, ax, c0, J, a5, a6, c1, c2, c3, a7 int32
	var p, c4, a8, c5, a9, c6, c7, l, ba, bb, bc, bd, c8, ay, c9, K int32
	var be, bf, da, db, dc, bg, e, az, dd, bh, bi, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, Z, dp, aA, aa, bj, b, bk, dq, aB, dr int32
	var L, bl, bm, ds, dt, du, bn, f, aC, dv, bo, bp, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, ab, dH, aD, ac, bq, c, br, dI, aE int32
	var dJ, N, bs, bt, dK, dL, dM, bu, g, aF, dN, bv, bw, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, dY, ad, dZ, aG, ae, bx, h, by, d0 int32
	var aH, d1, O, bz, bA, d2, d3, d4, bB, i, aI, d5, bC, bD, d6, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, af, eh, aJ, ag, bE, n, bF int32
	var ei, aK, ej, P, bG, bH, ek, el, em, bI, j, aL, en, bJ, bK, eo int32
	var ep, eq, er, es, et, eu, ev, ew, ex, ey, ah, ez, ai, aM, bL, o int32
	var eA, eB, bM, bN, eC, eD, eE, eF, eG, Q, R, S, T, bO, bP, bQ int32
	var x, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, eH, aN, eI, U int32
	var b2, b3, eJ, eK, eL, b4, q, eM, b5, eN, b6, eO, eP, F, aj, b7 int32
	var b8, eQ, eR, aO, aP, b9, ca, cb, cc, G, V, cd, ce, cf, y, cg int32
	var ch, ci, cj, ck, cl, cm, cn, ak, co, eS, eT, eU, al, cp, cq, eV int32
	var aQ, eW, W, cr, cs, eX, eY, eZ, ct, cu, cv, aR, am, X, aS, aT int32
	var cw, cx, cy, cz, aU, aV, aW, aX, aY, Y, an, ao, ap, aq, ar, as int32
	var cA, cB, r, s, t, u, v, w, cC, cD, z, A, B, C, D, E int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, k, cO, at int32
	cP = m.G0
	d = cP - 48
	m.G0 = d
	aZ = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[182])))
	au = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[183])))
	cR = *(*int32)(unsafe.Add(a, uint32(au)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, au, cR)
	a = m.M
	if H == 0 {
		goto ai
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a0 < 1073741824 {
		goto aj
	}
	cS = m.G5
	if H == cS {
		goto e
	}
c:
	cq = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[182])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[183])))
	eW = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eV, aQ, eW)
	a = m.M
	if W == 0 {
		goto ak
	}
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cr {
		at = W
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cr + 1
	at = W
f:
	m.G0 = d + 48
	return at
a:
	cO = m.G1
	Fn8910(m, cO+4030, k, cO+1306)
	a = m.M
	at = 0
	goto f
d:
	if B == 0 {
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cE {
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cF
	if cF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	if C == 0 {
		goto h
	}
	cG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cG {
		goto h
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cH
	if cH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	if D == 0 {
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cI {
		goto i
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cJ
	if cJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	if E == 0 {
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cK {
		goto j
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cL
	if cL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	if A == 0 {
		k = z
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cM {
		k = z
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cN
	if cN != 0 {
		k = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	k = z
	goto a
b:
	cC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cC {
		z = r
		A = s
		B = t
		C = u
		D = v
		E = w
		goto d
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cD
	if cD != 0 {
		z = r
		A = s
		B = t
		C = u
		D = v
		E = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	z = r
	A = s
	B = t
	C = u
	D = v
	E = w
	goto d
k:
	cA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cA {
		goto t
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cB
	if cB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
t:
	if l == 0 {
		z = an
		A = ao
		B = ap
		C = aq
		D = ar
		E = as
		goto d
	}
	r = an
	s = ao
	t = ap
	u = aq
	v = ar
	w = as
	goto b
l:
	Y = aU
	an = aV
	ao = ba
	ap = aW
	aq = aX
	ar = aY
	as = 0
	goto k
u:
	cz = 0
	aU = cw
	aV = cx
	aW = cy
	aX = cz
	aY = cz
	goto l
m:
	cw = aS
	cx = aT
	cy = 0
	goto u
v:
	X = 0
	r = 133
	s = X
	t = X
	u = X
	v = X
	w = X
	goto b
w:
	am = 0
	r = 133
	s = am
	t = b
	u = am
	v = am
	w = am
	goto b
x:
	aR = 0
	r = 135
	s = aR
	t = b
	u = c
	v = aR
	w = aR
	goto b
y:
	cv = 0
	r = 135
	s = cv
	t = b
	u = c
	v = h
	w = cv
	goto b
z:
	r = 135
	s = 0
	t = b
	u = c
	v = h
	w = n
	goto b
A:
	aS = x
	aT = 136
	goto m
al:
	if 1073741823 < al {
		k = ak
		goto a
	}
	cu = al + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cu
	if cu != 0 {
		k = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	k = ak
	goto a
e:
	a4 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[182])))
	ax = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[184])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, ax, c0)
	a = m.M
	if J == 0 {
		goto am
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a5 {
		p = J
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a5 + 1
	p = J
B:
	c4 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[185])))
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a9 == 0 {
		goto an
	}
	c6 = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, p, a8)
	a = m.M
	l = c6
ao:
	ba = 0
	if l != 0 {
		goto ap
	}
	aS = p
	aT = 132
	goto m
C:
	if 1073741823 < aw {
		goto D
	}
	a3 = aw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	cX = m.G5
	if I == cX {
		goto e
	}
	goto c
ai:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto E
	}
	cT = m.G17
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, a2, cU)
	a = m.M
	if cV != 0 {
		goto aq
	}
	k = 131
	goto a
aj:
	a1 = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = a1
	I = H
	aw = a1
	goto C
E:
	av = Fn8913(m, au)
	a = m.M
	if av != 0 {
		goto ar
	}
	k = 131
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ar:
	cW = *(*int32)(unsafe.Add(a, uint32(av)))
	I = av
	aw = cW
	goto C
D:
	cY = m.G5
	if I != cY {
		goto c
	}
	goto e
am:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto F
	}
	c1 = m.G17
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, a6, c2)
	a = m.M
	if c3 != 0 {
		goto as
	}
	k = 132
	goto a
F:
	a7 = Fn8913(m, ax)
	a = m.M
	if a7 != 0 {
		p = a7
		goto B
	}
	k = 132
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
an:
	c7 = m.Env.PyObject_GetAttr(m, p, a8)
	a = m.M
	l = c7
	goto ao
ap:
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	bd = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[182])))
	ay = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[186])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, c8, ay, c9)
	a = m.M
	if K == 0 {
		goto at
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		e = K
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = be + 1
	e = K
H:
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dd = m.G25
	if az != dd {
		goto au
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if bh <= 1073741823 {
		goto av
	}
	b = e
n:
	bk = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[182])))
	aB = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[187])))
	dr = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dq, aB, dr)
	a = m.M
	if L == 0 {
		goto aw
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bl {
		f = L
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bl + 1
	f = L
I:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dv = m.G25
	if aC != dv {
		goto ax
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if bo <= 1073741823 {
		goto ay
	}
	c = f
o:
	br = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[182])))
	aE = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[188])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dI, aE, dJ)
	a = m.M
	if N == 0 {
		goto az
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		g = N
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bs + 1
	g = N
J:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dN = m.G25
	if aF != dN {
		goto aA
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if bv <= 1073741823 {
		goto aB
	}
	h = g
p:
	by = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[182])))
	aH = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[189])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aH, d1)
	a = m.M
	if O == 0 {
		goto aC
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		i = O
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bz + 1
	i = O
K:
	aI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d5 = m.G25
	if aI != d5 {
		goto aD
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if bC <= 1073741823 {
		goto aE
	}
	n = i
q:
	bF = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[182])))
	aK = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[190])))
	ej = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ei, aK, ej)
	a = m.M
	if P == 0 {
		goto aF
	}
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bG {
		j = P
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bG + 1
	j = P
L:
	aL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	en = m.G25
	if aL != en {
		goto aG
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if bJ <= 1073741823 {
		goto aH
	}
	o = j
r:
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = eB
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	bM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	bN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	eC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Q = 25
	R = 31
	S = 2
	T = 7
	bO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	x = Fn9032(m, d+16, 6, eC+eD+eE+eF+eG+18, bN<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(bN)>>(uint(S)%32))&T|(bM<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(bM)>>(uint(S)%32))&T)|(bO<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(bO)>>(uint(S)%32))&T)|(bP<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(bP)>>(uint(S)%32))&T)|(bQ<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(bQ)>>(uint(S)%32))&T))
	a = m.M
	if x != 0 {
		goto aI
	}
	r = 133
	s = o
	t = b
	u = c
	v = h
	w = n
	goto b
at:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aJ
	}
	da = m.G17
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bf, db)
	a = m.M
	if dc == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bg = Fn8913(m, ay)
	a = m.M
	if bg == 0 {
		goto v
	}
	e = bg
	goto H
M:
	if 1073741823 < aA {
		b = aa
		goto n
	}
	bj = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		b = aa
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = aa
	goto n
au:
	de = m.G24
	if az != de {
		goto aK
	}
	df = m.G24
	dg = *(*int32)(unsafe.Add(a, uint32(df)+44))
	dh = m.T0[dg].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	Z = dh
N:
	if Z != 0 {
		goto aL
	}
	aS = e
	aT = 133
	goto m
av:
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	aA = bi
	aa = e
	goto M
aK:
	di = m.G23
	if az == di {
		dj = m.G23
		dk = *(*int32)(unsafe.Add(a, uint32(dj)+44))
		dl = m.T0[dk].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		Z = dl
		goto N
	}
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[192])))
	do = m.Env.PyObject_Format(m, e, dn)
	a = m.M
	Z = do
	goto N
aL:
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = dp
	aa = Z
	goto M
aw:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aM
	}
	ds = m.G17
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bm, dt)
	a = m.M
	if du == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bn = Fn8913(m, aB)
	a = m.M
	if bn == 0 {
		goto w
	}
	f = bn
	goto I
O:
	if 1073741823 < aD {
		c = ac
		goto o
	}
	bq = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		c = ac
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = ac
	goto o
ax:
	dw = m.G24
	if aC != dw {
		goto aN
	}
	dx = m.G24
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+44))
	dz = m.T0[dy].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ab = dz
P:
	if ab != 0 {
		goto aO
	}
	cw = f
	cx = 133
	cy = b
	goto u
ay:
	bp = bo + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	aD = bp
	ac = f
	goto O
aN:
	dA = m.G23
	if aC == dA {
		dB = m.G23
		dC = *(*int32)(unsafe.Add(a, uint32(dB)+44))
		dD = m.T0[dC].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ab = dD
		goto P
	}
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[192])))
	dG = m.Env.PyObject_Format(m, f, dF)
	a = m.M
	ab = dG
	goto P
aO:
	dH = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = dH
	ac = ab
	goto O
az:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aP
	}
	dK = m.G17
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bt, dL)
	a = m.M
	if dM == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bu = Fn8913(m, aE)
	a = m.M
	if bu == 0 {
		goto x
	}
	g = bu
	goto J
Q:
	if 1073741823 < aG {
		h = ae
		goto p
	}
	bx = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		h = ae
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = ae
	goto p
aA:
	dO = m.G24
	if aF != dO {
		goto aQ
	}
	dP = m.G24
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+44))
	dR = m.T0[dQ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ad = dR
R:
	if ad != 0 {
		goto aR
	}
	aU = g
	aV = 135
	aW = b
	aX = c
	aY = 0
	goto l
aB:
	bw = bv + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	aG = bw
	ae = g
	goto Q
aQ:
	dS = m.G23
	if aF == dS {
		dT = m.G23
		dU = *(*int32)(unsafe.Add(a, uint32(dT)+44))
		dV = m.T0[dU].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ad = dV
		goto R
	}
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[192])))
	dY = m.Env.PyObject_Format(m, g, dX)
	a = m.M
	ad = dY
	goto R
aR:
	dZ = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = dZ
	ae = ad
	goto Q
aC:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aS
	}
	d2 = m.G17
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bA, d3)
	a = m.M
	if d4 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bB = Fn8913(m, aH)
	a = m.M
	if bB == 0 {
		goto y
	}
	i = bB
	goto K
S:
	if 1073741823 < aJ {
		n = ag
		goto q
	}
	bE = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		n = ag
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = ag
	goto q
aD:
	d6 = m.G24
	if aI != d6 {
		goto aT
	}
	d7 = m.G24
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+44))
	d9 = m.T0[d8].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	af = d9
T:
	if af != 0 {
		goto aU
	}
	aU = i
	aV = 135
	aW = b
	aX = c
	aY = h
	goto l
aE:
	bD = bC + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bD
	aJ = bD
	ag = i
	goto S
aT:
	ea = m.G23
	if aI == ea {
		eb = m.G23
		ec = *(*int32)(unsafe.Add(a, uint32(eb)+44))
		ed = m.T0[ec].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		af = ed
		goto T
	}
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[192])))
	eg = m.Env.PyObject_Format(m, i, ef)
	a = m.M
	af = eg
	goto T
aU:
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = eh
	ag = af
	goto S
aF:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aV
	}
	ek = m.G17
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, bH, el)
	a = m.M
	if em == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bI = Fn8913(m, aK)
	a = m.M
	if bI == 0 {
		goto z
	}
	j = bI
	goto L
U:
	if 1073741823 < aM {
		o = ai
		goto r
	}
	bL = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bL
	if bL != 0 {
		o = ai
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = ai
	goto r
aG:
	eo = m.G24
	if aL != eo {
		goto aW
	}
	ep = m.G24
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+44))
	er = m.T0[eq].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ah = er
V:
	if ah != 0 {
		goto aX
	}
	Y = j
	an = 135
	ao = ba
	ap = b
	aq = c
	ar = h
	as = n
	goto k
aH:
	bK = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	ai = j
	aM = bK
	goto U
aW:
	es = m.G23
	if aL == es {
		et = m.G23
		eu = *(*int32)(unsafe.Add(a, uint32(et)+44))
		ev = m.T0[eu].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		ah = ev
		goto V
	}
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[192])))
	ey = m.Env.PyObject_Format(m, j, ex)
	a = m.M
	ah = ey
	goto V
aX:
	ez = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = ah
	aM = ez
	goto U
aI:
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bR {
		goto W
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bS
	if bS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
W:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto X
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto Y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	bX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bX {
		goto Z
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bY
	if bY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto aa
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	b1 = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[182])))
	aN = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[184])))
	eI = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eH, aN, eI)
	a = m.M
	if U == 0 {
		goto aY
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b2 {
		q = U
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b2 + 1
	q = U
ab:
	eM = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[193])))
	eN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if b6 == 0 {
		goto aZ
	}
	eO = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, q, b5)
	a = m.M
	F = eO
a0:
	if F != 0 {
		goto a1
	}
	aj = 0
	Y = x
	an = 136
	ao = q
	ap = aj
	aq = aj
	ar = aj
	as = aj
	goto k
aY:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto a2
	}
	eJ = m.G17
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, b3, eK)
	a = m.M
	if eL == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	b4 = Fn8913(m, aN)
	a = m.M
	if b4 == 0 {
		goto A
	}
	q = b4
	goto ab
aZ:
	eP = m.Env.PyObject_GetAttr(m, q, b5)
	a = m.M
	F = eP
	goto a0
a1:
	b7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b7 {
		goto ac
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b8
	if b8 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	eQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eR = m.G22
	if eQ == eR {
		goto a3
	}
	G = 0
	V = l
	cd = d + 8
	ce = -2147483646
a4:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	cf = 0
	y = Fn8906(m, V, cd, ce, cf)
	a = m.M
	if G == cf {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cg {
		goto s
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ch
	if ch != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	ci = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ci {
		goto ad
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cj
	if cj != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	ck = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ck {
		goto ae
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cl
	if cl != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	cm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cm {
		goto af
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cn
	if cn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
af:
	ak = 132
	if y == 0 {
		k = ak
		goto a
	}
	co = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[182])))
	eT = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[183])))
	eU = m.Env.PyDict_SetItem(m, eS, eT, y)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if eU < 0 {
		goto al
	}
	if 1073741823 < al {
		goto c
	}
	cp = al + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cp
	if cp != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a3:
	aO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b9 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b9 + 1
a5:
	ca = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ca {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ca + 1
a6:
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cb {
		goto ag
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cc
	if cc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	G = aP
	V = aO
	cd = d + 4
	ce = 3
	goto a4
ak:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto ah
	}
	eX = m.G17
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_GivenExceptionMatches(m, cs, eY)
	a = m.M
	if eZ != 0 {
		goto a7
	}
	k = 138
	goto a
ah:
	ct = Fn8913(m, aQ)
	a = m.M
	if ct != 0 {
		at = ct
		goto f
	}
	k = 138
	goto a
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
}
func Fn9380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gQ, b, bm, gR, c1, b1, b2, c2, gS, gT, c3, gU, c4, gV, c5, b3 int32
	var c6, gW, c7, gX, c8, b4, c9, gY, da, gZ, db, b5, dc, g0, dd, g1 int32
	var de, b6, df, bn, dg, b7, g2, bo, g3, g4, g5, bp, dh, di, b8, dj int32
	var g6, dk, g7, g8, g9, Y, ha, dl, hb, dm, hc, hd, bq, dn, he, b9 int32
	var ca, z, A, cb, cc, Z, do, c, dp, br, hf, hg, hh, bs, dq, dr int32
	var bt, ds, dt, bu, du, dv, bv, dw, dx, bw, dy, dz, dA, dB, hi, hj int32
	var dC, dD, dE, dF, bx, s, k, hk, dG, cd, q, by, ce, B, r, hl int32
	var hm, dH, hn, cf, dI, cg, dJ, dK, ch, ci, dL, dM, ho, hp, hq, dN int32
	var dO, dP, dQ, dR, hr, cj, hs, ay, dS, dT, ht, hu, hv, dU, dV, t int32
	var u, hw, hx, ck, cl, dW, dX, dY, dZ, d0, aa, az, d1, h, d2, d3 int32
	var d4, d5, cm, d6, C, d7, hy, cn, hz, aA, d8, d9, hA, hB, hC, ea int32
	var v, hD, hE, co, cp, eb, ec, ed, ee, ef, ab, aB, eg, d, eh, ei int32
	var ej, ek, bz, g, ac, f, aC, hF, hG, hH, hI, el, em, en, eo, hJ int32
	var hK, hL, hM, hN, hO, hP, ep, eq, er, es, hQ, hR, hS, et, ad, j int32
	var l, n, H, o, eu, cq, ev, hT, hU, i, ew, ex, ey, ez, hV, cr int32
	var hW, aD, eA, eB, hX, hY, hZ, eC, w, h0, h1, cs, ct, eD, eE, eF int32
	var eG, I, ae, eH, eI, h2, J, eJ, e, eK, eL, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, eU, h3, h4, eV, eW, bA, eX, h5, cu, bB, eY, h6, eZ int32
	var cv, e0, e1, aE, h7, h8, h9, ia, cw, e2, e3, e4, ib, ic, id, bC int32
	var e5, bD, e6, cx, e7, e8, cy, e9, fa, aF, aG, aH, fb, fc, cz, p int32
	var fd, fe, ff, ie, ig, bE, af, fg, ih, ag, ii, aI, fh, ij, ik, fi int32
	var fj, fk, fl, fm, fn, K, D, E, fo, fp, fq, fr, fs, ft, il, bF int32
	var fu, fv, fw, fx, fy, fz, im, in, io, ip, ah, fA, fB, fC, iq, fD int32
	var fE, ir, is, it, iu, fF, fG, cA, cB, cC, fH, fI, iv, iw, ix, iy int32
	var iz, bG, bH, bI, cD, L, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var fJ, cE, F, fK, fL, fM, iA, cF, iB, aJ, fN, fO, iC, iD, iE, fP int32
	var x, iF, iG, cG, cH, fQ, fR, fS, fT, fU, aK, as, fV, N, fW, fX int32
	var fY, fZ, iH, cI, iI, iJ, f0, f1, bJ, f2, bK, f3, f4, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, y, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, f5, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, cX, at, au, av, bL, aw, cY, bM, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, ax, f6, f7, f8, f9, ga, gb, gc, gd, ge int32
	var gf, gg, gh, gi, cZ, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var gj, gk, O, P, Q, R, S, T, U, V, W, X, gl, gm, gn, gp int32
	var gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, G, bV int32
	var gE, gF, bW, gG, gH, bX, gI, gJ, bY, gK, gL, bZ, gM, gN, b0, gO int32
	var gP, bl int32
	var c0, iK, iL, iM int64
	_, _, _, _, _ = g5, hh, ia, id, iz
	gQ = m.G0
	b = gQ - 176
	m.G0 = b
	c0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c0
	bm = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gR
	iK = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = iM
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto ac
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b1 < 0 {
		goto k
	}
	if b1 == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto aT
	default:
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = br + 70777
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = br + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br + 104795
	hf = m.G13
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = m.Env.PyErr_Format(m, hg, br+104387, b+48)
	a = m.M
e:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bs == 0 {
		goto l
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dq {
		goto l
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = dr
	if dr != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
l:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bt == 0 {
		goto m
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ds {
		goto m
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = dt
	if dt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
m:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bu == 0 {
		goto n
	}
	du = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < du {
		goto n
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = dv
	if dv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
n:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bv == 0 {
		goto o
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dw {
		goto o
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = dx
	if dx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
o:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bw == 0 {
		goto p
	}
	dy = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dy {
		goto p
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = dz
	if dz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
p:
	dA = m.G1
	Fn9234(m, dA+70734, 109, dA+2736)
	a = m.M
	bl = 0
f:
	m.G0 = b + 176
	return bl
b:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bV == 0 {
		goto q
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gE {
		goto q
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gF
	if gF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
q:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bW == 0 {
		goto r
	}
	gG = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gG {
		goto r
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gH
	if gH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
r:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bX == 0 {
		goto s
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gI {
		goto s
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = gJ
	if gJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
s:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bY == 0 {
		goto t
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gK {
		goto t
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gL
	if gL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
t:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bZ == 0 {
		goto u
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gM {
		goto u
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gN
	if gN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
u:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b0 == 0 {
		bl = G
		goto f
	}
	gO = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gO {
		bl = G
		goto f
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gP
	if gP != 0 {
		bl = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	bl = G
	goto f
aV:
	dB = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hi = m.G37
	if dB == hi {
		goto aW
	}
	hj = m.G32
	if dB != hj {
		goto aX
	}
aW:
	dC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if dC <= 1073741823 {
		goto aY
	}
	cd = 0
	q = Z
	by = 0
ae:
	ce = b + 116
	B = cd
	r = 0
af:
	if by != 0 {
		goto aZ
	}
	hl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hm = m.G37
	dH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if hl != hm {
		goto a0
	}
	if dH <= B {
		goto g
	}
	hn = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(hn+B<<2)))
	dI = *(*int32)(unsafe.Add(a, uint32(cf)))
	if dI < 1073741824 {
		dK = dI
		ch = cf
		goto ag
	}
	ci = cf
ah:
	cE = B + 1
	F = ci
a1:
	if r == 0 {
		goto v
	}
	fK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fK {
		goto v
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fL
	if fL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	fM = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[198])))
	cF = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[199])))
	iB = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, iA, cF, iB)
	a = m.M
	if aJ == 0 {
		goto a2
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fN {
		x = aJ
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fN + 1
	x = aJ
ai:
	iF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	iG = m.G22
	if iF == iG {
		goto a3
	}
	fU = -2147483647
	aK = x
	as = 0
	fV = ce
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	N = Fn9244(m, aK, fV, fU)
	a = m.M
	if as == 0 {
		goto w
	}
	fW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fW {
		goto w
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fX
	if fX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
w:
	fY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fY {
		goto aj
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fZ
	if fZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aj:
	if N == 0 {
		bJ = F
		goto h
	}
	iH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if iH <= cI {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cI + 1
	iI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(iI+cI<<2))) = N
	B = cE
	r = F
	goto af
x:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	do = 0
	c = m.Env.PyList_New(m, do)
	a = m.M
	if c != 0 {
		goto aV
	}
	dp = m.G1
	Fn9234(m, dp+70734, 137, dp+2736)
	a = m.M
	G = do
	goto b
ac:
	if l2 != 1 {
		goto aU
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dj = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < dj {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = dj + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b8
	g6 = m.G12
	dk = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < dk {
		goto a7
	}
	g7 = m.G12
	*(*int32)(unsafe.Add(a, uint32(g7))) = dk + 1
a7:
	g8 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g8
	g9 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(g9)))
	if Y < 1073741824 {
		goto a8
	}
	ha = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ha
a9:
	hb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hb
ak:
	hd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hd
	bq = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dn {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dn + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bq
	he = m.G12
	b9 = m.G5
	ca = he
	z = b9
	A = b9
	cb = b9
	cc = bq
	goto x
k:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bp == 0 {
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dh {
		goto e
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = di
	if di != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	goto e
ad:
	gS = m.G1
	gT = Fn9374(m, l3, l1+l2<<2, b+112, b+144, l2, b1, gS+70777)
	a = m.M
	if gT < 0 {
		goto k
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if c3 != 0 {
		b3 = c3
		goto bb
	}
	gU = m.G12
	c4 = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < c4 {
		goto bc
	}
	gV = m.G12
	*(*int32)(unsafe.Add(a, uint32(gV))) = c4 + 1
bc:
	c5 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c5
	b3 = c5
bb:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if c6 != 0 {
		b4 = c6
		goto bd
	}
	gW = m.G5
	c7 = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < c7 {
		goto be
	}
	gX = m.G5
	*(*int32)(unsafe.Add(a, uint32(gX))) = c7 + 1
be:
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c8
	b4 = c8
bd:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if c9 != 0 {
		b5 = c9
		goto bf
	}
	gY = m.G5
	da = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < da {
		goto bg
	}
	gZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(gZ))) = da + 1
bg:
	db = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = db
	b5 = db
bf:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if dc != 0 {
		b6 = dc
		goto bh
	}
	g0 = m.G5
	dd = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < dd {
		goto bi
	}
	g1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(g1))) = dd + 1
bi:
	de = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = de
	b6 = de
bh:
	df = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if df != 0 {
		b7 = df
		goto bj
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dg {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dg + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bn
	b7 = bn
bj:
	if l2 != 0 {
		ca = b3
		z = b4
		A = b5
		cb = b6
		cc = b7
		goto x
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if g2 != 0 {
		ca = b3
		z = b4
		A = b5
		cb = b6
		cc = b7
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo + 70777
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bo + 104795
	g3 = m.G13
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, bo+104387, b+80)
	a = m.M
	goto k
aT:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < c2 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = c2 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b2
	goto ad
bm:
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = Y + 2
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dm
	if 1073741821 < Y {
		goto ak
	}
	hc = m.G5
	*(*int32)(unsafe.Add(a, uint32(hc))) = Y + 3
	goto ak
a8:
	dl = m.G5
	*(*int32)(unsafe.Add(a, uint32(dl))) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dl
	if Y != 1073741823 {
		goto bm
	}
	goto a9
i:
	if Q == 0 {
		goto y
	}
	gl = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gl {
		goto y
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gm
	if gm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	if R == 0 {
		goto z
	}
	gn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gn {
		goto z
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gp
	if gp != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	if S == 0 {
		goto A
	}
	gq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gq {
		goto A
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gr
	if gr != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if T == 0 {
		goto B
	}
	gs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gs {
		goto B
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gt
	if gt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	if P == 0 {
		goto C
	}
	gu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gu {
		goto C
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gv
	if gv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
C:
	if U == 0 {
		goto D
	}
	gw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gw {
		goto D
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gx
	if gx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
D:
	if V == 0 {
		goto E
	}
	gy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gy {
		goto E
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gz
	if gz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	if W == 0 {
		goto F
	}
	gA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gA {
		goto F
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gB
	if gB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	if X == 0 {
		G = O
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gC {
		G = O
		goto b
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gD
	if gD != 0 {
		G = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	G = O
	goto b
G:
	gj = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gj {
		O = bb
		P = bc
		Q = bd
		R = be
		S = bf
		T = bg
		U = bh
		V = bi
		W = bj
		X = bk
		goto i
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gk
	if gk != 0 {
		O = bb
		P = bc
		Q = bd
		R = be
		S = bf
		T = bg
		U = bh
		V = bi
		W = bj
		X = bk
		goto i
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	O = bb
	P = bc
	Q = bd
	R = be
	S = bf
	T = bg
	U = bh
	V = bi
	W = bj
	X = bk
	goto i
H:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f6 {
		goto al
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f7
	if f7 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if av == 0 {
		goto I
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < f8 {
		goto I
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = f9
	if f9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
I:
	if at == 0 {
		goto J
	}
	ga = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ga {
		goto J
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gb
	if gb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
J:
	if aw == 0 {
		goto K
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gc {
		goto K
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gd
	if gd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
K:
	if au == 0 {
		goto L
	}
	ge = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ge {
		goto L
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gf
	if gf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
L:
	if ax == 0 {
		goto M
	}
	gg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gg {
		goto M
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gh
	if gh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
M:
	gi = m.G1
	Fn9234(m, gi+70734, cY, gi+2736)
	a = m.M
	cZ = 0
	if bM == cZ {
		O = cZ
		P = bL
		Q = bN
		R = bO
		S = bP
		T = bQ
		U = bR
		V = bS
		W = bT
		X = bU
		goto i
	}
	ba = bM
	bb = cZ
	bc = bL
	bd = bN
	be = bO
	bf = bP
	bg = bQ
	bh = bR
	bi = bS
	bj = bT
	bk = bU
	goto G
N:
	at = cJ
	au = cK
	av = cL
	bL = cM
	aw = cN
	cY = cO
	bM = cP
	bN = cQ
	bO = cR
	bP = cS
	bQ = cT
	bR = cU
	bS = cV
	bT = cW
	bU = cX
	ax = 0
	goto H
c:
	f5 = 0
	cJ = aX
	cK = f5
	cL = aY
	cM = aZ
	cN = f5
	cO = a0
	cP = a1
	cQ = a2
	cR = a3
	cS = a4
	cT = a5
	cU = a6
	cV = a7
	cW = a8
	cX = a9
	goto N
O:
	y = 0
	aX = f2
	aY = q
	aZ = y
	a0 = 137
	a1 = 0
	a2 = y
	a3 = y
	a4 = y
	a5 = y
	a6 = y
	a7 = y
	a8 = y
	a9 = y
	goto c
d:
	aX = 0
	aY = aL
	aZ = aM
	a0 = aN
	a1 = aO
	a2 = aP
	a3 = aQ
	a4 = aR
	a5 = aS
	a6 = aT
	a7 = aU
	a8 = aV
	a9 = aW
	goto c
aX:
	dE = 137
	dF = 0
	bx = m.Env.PyObject_GetIter(m, Z)
	a = m.M
	if bx != 0 {
		goto bn
	}
	s = 0
	aL = s
	aM = s
	aN = dE
	aO = dF
	aP = s
	aQ = s
	aR = s
	aS = s
	aT = s
	aU = s
	aV = s
	aW = s
	goto d
aY:
	*(*int32)(unsafe.Add(a, uint32(Z))) = dC + 1
	dD = 0
	cd = dD
	q = Z
	by = dD
	goto ae
bn:
	k = 0
	hk = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(hk)+112))
	if dG == k {
		at = k
		au = k
		av = bx
		bL = k
		aw = k
		cY = dE
		bM = dF
		bN = k
		bO = k
		bP = k
		bQ = k
		bR = k
		bS = k
		bT = k
		bU = k
		ax = k
		goto H
	}
	cd = -1
	q = bx
	by = dG
	goto ae
am:
	f3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < f3 {
		goto O
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = f4
	if f4 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto O
h:
	f2 = 0
	bK = bJ
	goto am
a:
	fJ = m.G1
	Fn9234(m, fJ+70734, ai, fJ+2736)
	a = m.M
	ba = c
	bb = 0
	bc = aj
	bd = ak
	be = al
	bf = am
	bg = an
	bh = ao
	bi = ap
	bj = aq
	bk = ar
	goto G
bo:
	d7 = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[198])))
	cn = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[200])))
	hz = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hy, cn, hz)
	a = m.M
	if aA == 0 {
		goto bp
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d8 {
		v = aA
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = d8 + 1
	v = aA
an:
	hD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hE = m.G22
	if hD == hE {
		goto bq
	}
	ef = -2147483647
	ab = 0
	aB = v
	eg = ce
br:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	d = Fn9244(m, aB, eg, ef)
	a = m.M
	if ab == 0 {
		goto P
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eh {
		goto P
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ei
	if ei != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
P:
	ej = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ej {
		goto ao
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ek
	if ek != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ao:
	bz = 0
	if d == bz {
		cD = bz
		goto Q
	}
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto bs
	}
	ac = 0
	ai = 140
	aj = ac
	ak = h
	al = d
	am = ac
	an = ac
	ao = ac
	ap = ac
	aq = ac
	ar = bz
	goto a
ap:
	C = 0
	ai = 138
	aj = C
	ak = C
	al = C
	am = C
	an = C
	ao = C
	ap = C
	aq = C
	ar = d6
	goto a
R:
	hw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hx = m.G22
	if hw == hx {
		goto bt
	}
	d0 = -2147483647
	aa = 0
	az = u
	d1 = ce
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	h = Fn9244(m, az, d1, d0)
	a = m.M
	if aa == 0 {
		goto S
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d2 {
		goto S
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = d3
	if d3 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	d4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d4 {
		goto aq
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d5
	if d5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aq:
	cm = 0
	if h != 0 {
		goto bo
	}
	d6 = cm
	goto ap
ar:
	d6 = 0
	goto ap
bv:
	dV = 0
	if r == dV {
		goto bw
	}
	bJ = r
	goto h
g:
	dN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dN {
		goto as
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dO
	if dO != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	if r == 0 {
		goto T
	}
	dP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dP {
		goto T
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dQ
	if dQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
T:
	dR = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[198])))
	cj = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[201])))
	hs = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hr, cj, hs)
	a = m.M
	if ay == 0 {
		goto bx
	}
	dS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dS {
		u = ay
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dS + 1
	u = ay
	goto R
aZ:
	dL = m.T0[by].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if dL != 0 {
		cE = B
		F = dL
		goto a1
	}
	dM = m.Env.PyErr_Occurred(m)
	a = m.M
	if dM == 0 {
		goto g
	}
	ho = m.G27
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = Fn9259(m, dM, hp)
	a = m.M
	if hq == 0 {
		goto bv
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
ag:
	*(*int32)(unsafe.Add(a, uint32(ch))) = dK + 1
	ci = ch
	goto ah
a0:
	if dH <= B {
		goto g
	}
	cg = *(*int32)(unsafe.Add(a, uint32(q+16+B<<2)))
	dJ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dJ {
		ci = cg
		goto ah
	}
	dK = dJ
	ch = cg
	goto ag
bx:
	dT = m.Env.PyErr_Occurred(m)
	a = m.M
	if dT == 0 {
		goto by
	}
	ht = m.G17
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = m.Env.PyErr_GivenExceptionMatches(m, dT, hu)
	a = m.M
	if hv == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
by:
	dU = Fn9237(m, cj)
	a = m.M
	if dU != 0 {
		u = dU
		goto R
	}
	goto ar
bw:
	t = 0
	aL = q
	aM = t
	aN = 137
	aO = dV
	aP = t
	aQ = t
	aR = t
	aS = t
	aT = t
	aU = t
	aV = t
	aW = t
	goto d
bt:
	ck = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dW {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dW + 1
bz:
	dX = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dX {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dX + 1
bA:
	dY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dY {
		goto at
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dZ
	if dZ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	d0 = 2
	aa = cl
	az = ck
	d1 = b + 112
	goto bu
Q:
	L = 0
	ai = 139
	aj = L
	ak = h
	al = L
	am = L
	an = L
	ao = L
	ap = L
	aq = L
	ar = cD
	goto a
bp:
	d9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d9 == 0 {
		goto bB
	}
	hA = m.G17
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	hC = m.Env.PyErr_GivenExceptionMatches(m, d9, hB)
	a = m.M
	if hC == 0 {
		cD = cm
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bB:
	ea = Fn9237(m, cn)
	a = m.M
	if ea == 0 {
		cD = cm
		goto Q
	}
	v = ea
	goto an
bq:
	co = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eb {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eb + 1
bC:
	ec = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ec {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = ec + 1
bD:
	ed = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ed {
		goto au
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ee
	if ee != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
au:
	ef = 2
	ab = cp
	aB = co
	eg = b + 112
	goto br
bs:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		aC = 0
		ai = 141
		aj = aC
		ak = h
		al = d
		am = g
		an = aC
		ao = aC
		ap = aC
		aq = aC
		ar = bz
		goto a
	}
	hF = m.G12
	if z == hF {
		goto av
	}
	hG = m.G11
	if z == hG {
		goto av
	}
	hH = m.G5
	if z != hH {
		goto bE
	}
av:
	hI = m.G12
	en = base.B2i32(z == hI)
bF:
	if en == 0 {
		goto aw
	}
	eo = 0
	hJ = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[202])))
	hL = m.Env.PyDict_SetItem(m, f, hK, z)
	a = m.M
	if eo <= hL {
		goto aw
	}
	bG = 143
	bH = eo
U:
	bI = 0
	ai = bG
	aj = bI
	ak = h
	al = d
	am = g
	an = f
	ao = bI
	ap = bI
	aq = bI
	ar = bH
	goto a
bE:
	el = 0
	em = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if el <= em {
		en = em
		goto bF
	}
	bG = 142
	bH = el
	goto U
aw:
	hM = m.G12
	if A == hM {
		goto ax
	}
	hN = m.G11
	if A == hN {
		goto ax
	}
	hO = m.G5
	if A != hO {
		goto bG
	}
ax:
	hP = m.G12
	er = base.B2i32(A == hP)
bH:
	if er == 0 {
		goto ay
	}
	es = 0
	hQ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[203])))
	hS = m.Env.PyDict_SetItem(m, f, hR, A)
	a = m.M
	if es <= hS {
		goto ay
	}
	bG = 145
	bH = es
	goto U
bG:
	ep = 0
	eq = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if ep <= eq {
		er = eq
		goto bH
	}
	bG = 144
	bH = ep
	goto U
ay:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = et + 1
bI:
	ad = 0
	j = ad
	l = ad
	n = ad
	H = ad
	o = ad
	eu = -1
	cq = ad
bJ:
	ev = eu + 1
	hT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hT <= ev {
		goto bK
	}
	hU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(hU+cq)))
	ew = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ew {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ew + 1
bL:
	if H == 0 {
		goto V
	}
	ex = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ex {
		goto V
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ey
	if ey != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	ez = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[198])))
	cr = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[204])))
	hW = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, hV, cr, hW)
	a = m.M
	if aD == 0 {
		goto bM
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eA {
		w = aD
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = eA + 1
	w = aD
az:
	h0 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h1 = m.G22
	if h0 == h1 {
		goto bN
	}
	I = 0
	ae = w
	eH = -2147483647
	eI = b + 112 | 4
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	h2 = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[205])))
	if J == 0 {
		eR = I
		eS = ae
		goto bP
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eJ {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = eJ + 1
bQ:
	e = m.Env.PyObject_Vectorcall(m, ae, eI, eH, J)
	a = m.M
	if I == 0 {
		goto W
	}
	eK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eK {
		goto W
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eL
	if eL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	eM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eM {
		goto aA
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eN
	if eN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aA:
	eO = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eO {
		goto aB
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eP
	if eP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aB:
	if e != 0 {
		goto bR
	}
	eQ = 0
	eR = eQ
	eS = eQ
bP:
	eT = 0
	cJ = eR
	cK = eS
	cL = eT
	cM = i
	cN = eT
	cO = 147
	cP = c
	cQ = h
	cR = d
	cS = g
	cT = f
	cU = n
	cV = o
	cW = l
	cX = j
	goto N
aC:
	aL = 0
	aM = i
	aN = 147
	aO = c
	aP = h
	aQ = d
	aR = g
	aS = f
	aT = n
	aU = o
	aV = l
	aW = j
	goto d
X:
	fH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fH {
		goto aD
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fI
	if fI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aD:
	iv = Fn9383(m)
	a = m.M
	if iv != 0 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cB
	iw = m.G1
	ix = m.G26
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	iz = m.Env.PyErr_Format(m, iy, iw+41674, b+32)
	a = m.M
bS:
	cJ = 0
	cK = af
	cL = 0
	cM = i
	cN = cC
	cO = cz
	cP = c
	cQ = h
	cR = d
	cS = g
	cT = f
	cU = n
	cV = o
	cW = l
	cX = j
	goto N
aE:
	aL = 0
	aM = i
	aN = fG
	aO = c
	aP = h
	aQ = d
	aR = g
	aS = f
	aT = D
	aU = E
	aV = K
	aW = j
	goto d
bK:
	fD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fD {
		goto aF
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fE
	if fE != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aF:
	ir = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ir == 0 {
		goto aG
	}
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[206])))
	iu = m.Env.PyDict_SetItem(m, f, it, g)
	a = m.M
	if 0 <= iu {
		goto aG
	}
	ai = 158
	aj = H
	ak = h
	al = d
	am = g
	an = f
	ao = n
	ap = o
	aq = l
	ar = j
	goto a
bT:
	aL = fC
	aM = i
	aN = 156
	aO = c
	aP = h
	aQ = d
	aR = g
	aS = f
	aT = D
	aU = E
	aV = K
	aW = ah
	goto d
bM:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto bU
	}
	hX = m.G17
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, eB, hY)
	a = m.M
	if hZ == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	eC = Fn9237(m, cr)
	a = m.M
	if eC == 0 {
		goto aC
	}
	w = eC
	goto az
bN:
	cs = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(w)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < eD {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = eD + 1
bV:
	eE = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eE {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = eE + 1
bW:
	eF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eF {
		goto aH
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eG
	if eG != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aH:
	I = ct
	ae = cs
	eH = 2
	eI = b + 112
	goto bO
bR:
	eU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h3 = m.G32
	if eU == h3 {
		goto bX
	}
	h4 = m.G37
	if eU != h4 {
		goto bY
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eV != 3 {
		aE = eV
		goto aI
	}
	eW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eX {
		cu = eW
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eX + 1
	h5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cu = h5
bZ:
	bB = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eY {
		eZ = cu
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eY + 1
	h6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eZ = h6
b0:
	cv = *(*int32)(unsafe.Add(a, uint32(eZ)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if e0 <= 1073741823 {
		e8 = e0
		cy = cv
		e9 = bA
		fa = bB
		goto aJ
	}
	aF = cv
	aG = bA
	aH = bB
aK:
	fb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fb {
		K = aF
		D = aG
		E = aH
		goto j
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fc
	if fc == 0 {
		fk = aF
		fl = aG
		fm = e
		fn = aH
		goto aL
	}
	K = aF
	D = aG
	E = aH
j:
	if n == 0 {
		goto Y
	}
	fo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fo {
		goto Y
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fp
	if fp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	if o == 0 {
		goto Z
	}
	fq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fq {
		goto Z
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fr
	if fr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
Z:
	if l == 0 {
		goto aa
	}
	fs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fs {
		goto aa
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ft
	if ft != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	il = m.G1
	bF = Fn9382(m, il+879296, g, E)
	a = m.M
	if bF != 0 {
		goto b1
	}
	fG = 154
	goto aE
aL:
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
	K = fk
	D = fl
	E = fn
	goto j
b2:
	fe = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fe {
		goto aM
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ff
	if ff != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aM:
	ie = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ig)+112))
	af = m.T0[bE].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if af != 0 {
		goto b3
	}
	fg = 0
	cA = fg
	cB = ie + 21106
	cC = fg
	goto X
aN:
	aX = 0
	aY = e
	aZ = i
	a0 = fd
	a1 = c
	a2 = h
	a3 = d
	a4 = g
	a5 = f
	a6 = n
	a7 = o
	a8 = l
	a9 = j
	goto c
bY:
	cz = 147
	p = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if p != 0 {
		goto b2
	}
	fd = cz
	goto aN
aJ:
	*(*int32)(unsafe.Add(a, uint32(cy))) = e8 + 1
	aF = cy
	aG = e9
	aH = fa
	goto aK
b4:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	e5 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < e5 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = e5 + 1
b5:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	e6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < e6 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = e6 + 1
b6:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+24))
	e7 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741824 <= e7 {
		aF = cx
		aG = bC
		aH = bD
		goto aK
	}
	e8 = e7
	cy = cx
	e9 = bC
	fa = bD
	goto aJ
aI:
	if aE < 4 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	h7 = m.G1
	h8 = m.G26
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = m.Env.PyErr_Format(m, h9, h7+104471, b)
	a = m.M
	fd = 147
	goto aN
bX:
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if e1 == 3 {
		goto b4
	}
	aE = e1
	goto aI
b7:
	cw = 0
	e2 = 147
	if !(cw <= aE) {
		aX = cw
		aY = e
		aZ = i
		a0 = e2
		a1 = c
		a2 = h
		a3 = d
		a4 = g
		a5 = f
		a6 = n
		a7 = o
		a8 = l
		a9 = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aE
	e3 = m.G1
	if aE == 1 {
		goto b8
	}
	e4 = 21106
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e3 + e4
	ib = m.G26
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = m.Env.PyErr_Format(m, ic, e3+41674, b+16)
	a = m.M
	aX = cw
	aY = e
	aZ = i
	a0 = e2
	a1 = c
	a2 = h
	a3 = d
	a4 = g
	a5 = f
	a6 = n
	a7 = o
	a8 = l
	a9 = j
	goto c
b8:
	e4 = 104795
	goto b9
b3:
	ih = m.G1
	ag = m.T0[bE].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if ag == 0 {
		cA = 1
		cB = ih + 104795
		cC = 0
		goto X
	}
	ii = m.G1
	aI = m.T0[bE].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if aI == 0 {
		cA = 2
		cB = ii + 21106
		cC = ag
		goto X
	}
	fh = 0
	ij = m.T0[bE].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	ik = Fn9381(m, ij, 3)
	a = m.M
	if !(fh <= ik) {
		at = aI
		au = af
		av = fh
		bL = i
		aw = ag
		cY = cz
		bM = c
		bN = h
		bO = d
		bP = g
		bQ = f
		bR = n
		bS = o
		bT = l
		bU = j
		ax = p
		goto H
	}
	fi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fi {
		K = aI
		D = af
		E = ag
		goto j
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fj
	if fj != 0 {
		K = aI
		D = af
		E = ag
		goto j
	}
	fk = aI
	fl = af
	fm = p
	fn = ag
	goto aL
b1:
	fu = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fu {
		goto aO
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = fv
	if fv != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aO:
	fw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+52))
	fy = *(*int32)(unsafe.Add(a, uint32(fw)+56))
	if fy == 0 {
		goto aP
	}
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	if fz == 0 {
		goto aP
	}
	im = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, d, i)
	a = m.M
	ah = im
aQ:
	if ah != 0 {
		goto ca
	}
	fG = 155
	goto aE
aP:
	if fx == 0 {
		goto cb
	}
	in = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	if in != 0 {
		io = Fn9238(m, d, i)
		a = m.M
		ah = io
		goto aQ
	}
cb:
	ip = Fn9239(m, d, i)
	a = m.M
	ah = ip
	goto aQ
ca:
	if j == 0 {
		goto ab
	}
	fA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fA {
		goto ab
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fB
	if fB != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ab:
	fC = 0
	iq = m.Env.PyDict_SetItem(m, g, ah, D)
	a = m.M
	if fC <= iq {
		j = ah
		l = K
		n = D
		H = i
		o = E
		eu = ev
		cq = cq + 4
		goto bJ
	}
	goto bT
aG:
	fF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fF {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fF + 1
cc:
	ba = c
	bb = f
	bc = H
	bd = h
	be = d
	bf = g
	bg = f
	bh = n
	bi = o
	bj = l
	bk = j
	goto G
a2:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto cd
	}
	iC = m.G17
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_GivenExceptionMatches(m, fO, iD)
	a = m.M
	if iE == 0 {
		bJ = F
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	fP = Fn9237(m, cF)
	a = m.M
	if fP == 0 {
		bJ = F
		goto h
	}
	x = fP
	goto ai
a3:
	cG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < fQ {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = fQ + 1
ce:
	fR = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < fR {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = fR + 1
cf:
	fS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fS {
		goto aR
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fT
	if fT != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aR:
	fU = 2
	aK = cG
	as = cH
	fV = b + 112
	goto a4
a5:
	iJ = m.Env.PyList_Append(m, c, N)
	a = m.M
	f0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f0 {
		goto aS
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f1
	if f1 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aS:
	if iJ == 0 {
		B = cE
		r = F
		goto af
	}
	f2 = N
	bK = F
	goto am
}
