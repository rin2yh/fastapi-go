//go:build !arm64 && !amd64

package p72

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p71"
	"unsafe"
)

func Fn1110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fp, b, aJ, fq, a9, fr, ba, bS, fs, ft, bT, fu, bU, fv, bV, bW int32
	var bX, fw, bY, fx, bZ, b0, b1, aK, b2, b3, b4, fy, b5, fz, b6, o int32
	var fA, b7, b8, fB, fC, fD, fE, fF, bb, fG, fH, fI, fJ, aL, fK, fL int32
	var fM, aM, fN, fO, fP, aN, b9, ca, aO, cb, cc, aP, cd, ce, aQ, cf int32
	var cg, aR, ch, ci, aS, cj, ck, cl, cm, bc, fQ, bd, fR, aj, cn, co int32
	var fS, fT, fU, cp, r, fV, fW, be, bf, cq, cr, cs, ct, cu, ak, P int32
	var cv, g, cw, cx, cy, cz, cA, fX, fY, cB, cC, aT, cD, fZ, cE, bg int32
	var cF, cG, al, f0, f1, f2, f3, bh, cH, cI, cJ, f4, f5, f6, aU, cK int32
	var bi, cL, bj, cM, cN, am, an, cO, cP, l, cQ, cR, f7, bk, D, ao int32
	var cS, f8, f9, bl, cT, cU, cV, cW, cX, n, c, cY, ga, bm, gb, ap int32
	var cZ, c0, gc, gd, ge, c1, s, gf, gg, bn, bo, c2, c3, c4, c5, c6 int32
	var aq, Q, c7, d, c8, c9, da, db, dc, gh, gi, gj, gk, dd, de, df int32
	var dg, dh, gl, gm, di, aV, dj, dk, dl, dm, gn, dn, gp, do, gq, dp int32
	var gr, gs, f, dq, gt, bp, gu, ar, dr, ds, gv, gw, gx, dt, p, gy int32
	var gz, gA, gB, du, dv, dw, dx, bq, t, as, q, gC, gD, br, bs, dy int32
	var dz, dA, dB, R, dC, dD, E, gE, F, dE, e, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, bt, dN, dO, dP, dQ, gF, gG, dR, dS, aW, dT, gH, bu int32
	var aX, dU, gI, dV, bv, dW, dX, at, gJ, gK, gL, gM, dY, dZ, d0, gN int32
	var gO, gP, aY, d1, aZ, d2, bw, d3, d4, d5, d6, bx, au, av, aw, d7 int32
	var d8, k, d9, ea, gQ, gR, a0, S, eb, gS, T, gT, ax, gU, gV, ec int32
	var ed, ee, ef, eg, eh, i, h, j, gW, gX, ei, ay, ej, ek, el, em int32
	var gY, gZ, a1, en, eo, ep, eq, az, er, es, et, aA, by, bz, bA, eu int32
	var ev, g0, g1, g2, g3, g4, bB, bC, bD, bE, ew, ex, ey, U, V, W int32
	var X, Y, Z, aa, ab, ez, eA, eB, eC, eD, eE, bF, bG, bH, bI, eF int32
	var ac, ad, ae, af, ag, ah, eG, eH, eI, eJ, g5, eK, eL, g6, g7, g8 int32
	var a2, v, w, x, y, z, A, B, eM, eN, eO, eP, eQ, eR, bJ, bK int32
	var eS, G, H, I, J, K, eT, eU, eV, eW, eX, eY, eZ, L, N, ai int32
	var O, e0, u, bL, bM, aB, bN, bO, bP, bQ, e1, e2, aC, aD, aE, aF int32
	var aG, aH, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, C, a3, fd, fe int32
	var a4, ff, fg, a5, fh, fi, a6, fj, fk, a7, fl, fm, a8, fn, fo, aI int32
	var bR, g9, ha, hb int64
	_, _, _, _, _, _, _, _, _, _ = fF, fJ, fM, fP, f3, f6, gM, gP, g4, g8
	fp = m.G0
	b = fp - 256
	m.G0 = b
	bR = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = bR
	aJ = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fq
	g9 = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hb
	if l3 == 0 {
		goto K
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a9 < 0 {
		goto b
	}
	if a9 == 0 {
		goto K
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch l2 {
	case 0:
		goto L
	case 1:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL + 71355
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aL + 102944
	fK = m.G15
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, aL+102398, b+16)
	a = m.M
g:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if aO == 0 {
		goto n
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cb {
		goto n
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = cc
	if cc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
n:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if aP == 0 {
		goto o
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cd {
		goto o
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ce
	if ce != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
o:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if aQ == 0 {
		goto p
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cf {
		goto p
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cg
	if cg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
p:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if aR == 0 {
		goto q
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ch {
		goto q
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ci
	if ci != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
q:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if aS == 0 {
		goto r
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cj {
		goto r
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ck
	if ck != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
r:
	cl = m.G1
	Fn956(m, cl+71336, 222, cl+2608)
	a = m.M
	aI = 0
h:
	m.G0 = b + 256
	return aI
aC:
	cm = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(b)+192))
	fQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[5])))
	bd = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[6])))
	fR = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, bd, fR)
	a = m.M
	if aj == 0 {
		goto aD
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cn {
		r = aj
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cn + 1
	r = aj
M:
	fV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fW = m.G28
	if fV == fW {
		goto aE
	}
	cu = -2147483647
	ak = r
	P = 0
	cv = b + 228
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = P
	g = Fn966(m, ak, cv, cu)
	a = m.M
	if P == 0 {
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cw {
		goto s
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cx
	if cx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
s:
	cy = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cy {
		goto N
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cz
	if cz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
N:
	if g == 0 {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fX = m.G29
	if cA == fX {
		goto aG
	}
	fY = m.G12
	if cA != fY {
		goto aH
	}
	cB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cB != 2 {
		al = cB
		goto O
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cD {
		cE = cC
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cD + 1
	fZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cE = fZ
aI:
	bg = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(bg)))
	if cF <= 1073741823 {
		bj = bg
		cM = cF
		cN = aT
		goto P
	}
	am = bg
	an = aT
Q:
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cO {
		n = am
		c = an
		goto i
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cP
	if cP == 0 {
		cV = am
		cW = an
		cX = g
		goto R
	}
	n = am
	c = an
i:
	cY = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[5])))
	bm = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[7])))
	gb = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, ga, bm, gb)
	a = m.M
	if ap == 0 {
		goto aJ
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cZ {
		s = ap
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cZ + 1
	s = ap
S:
	gf = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gg = m.G28
	if gf == gg {
		goto aK
	}
	c6 = b + 228
	aq = s
	Q = 0
	c7 = -2147483647
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Q
	d = Fn966(m, aq, c6, c7)
	a = m.M
	if Q == 0 {
		goto u
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c8 {
		goto u
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c9
	if c9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
u:
	da = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < da {
		goto T
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = db
	if db != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
T:
	dc = 0
	if d != 0 {
		goto aM
	}
	bF = 0
	bG = 250
	bH = dc
	bI = n
U:
	eF = 0
	ac = bF
	ad = bG
	ae = bH
	af = eF
	ag = eF
	ah = bI
c:
	eG = m.G1
	Fn956(m, eG+71336, ad, eG+2608)
	a = m.M
	bL = 0
	bM = ac
	aB = c
	bN = ae
	bO = af
	bP = ag
	bQ = ah
V:
	e1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e1 {
		goto W
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e2
	if e2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
W:
	aC = bO
	aD = bM
	aE = bL
	aF = bN
	aG = bP
	aH = bQ
aN:
	if aH == 0 {
		goto v
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e3 {
		goto v
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e4
	if e4 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
v:
	if aD == 0 {
		goto w
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e5 {
		goto w
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = e6
	if e6 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
w:
	if aF == 0 {
		goto x
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e7 {
		goto x
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = e8
	if e8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
x:
	if aC == 0 {
		goto y
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e9 {
		goto y
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fa
	if fa != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
y:
	if aG == 0 {
		C = aE
		goto j
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fb {
		C = aE
		goto j
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fc
	if fc != 0 {
		C = aE
		goto j
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	C = aE
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if a3 == 0 {
		goto z
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fd {
		goto z
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fe
	if fe != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if a4 == 0 {
		goto A
	}
	ff = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ff {
		goto A
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fg
	if fg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
A:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if a5 == 0 {
		goto B
	}
	fh = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fh {
		goto B
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fi
	if fi != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
B:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if a6 == 0 {
		goto C
	}
	fj = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fj {
		goto C
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fk
	if fk != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if a7 == 0 {
		goto D
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fl {
		goto D
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fm
	if fm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
D:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if a8 == 0 {
		aI = C
		goto h
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fn {
		aI = C
		goto h
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fo
	if fo != 0 {
		aI = C
		goto h
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aI = C
	goto h
b:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if aN == 0 {
		goto g
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < b9 {
		goto g
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ca
	if ca != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto g
aO:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM + 71355
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM + 102944
	fN = m.G15
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, aM+102398, b+48)
	a = m.M
	goto b
K:
	if l2 != 1 {
		goto aB
	}
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 71355
	fG = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fG
	fH = m.G15
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, bb+94253, b)
	a = m.M
	goto b
L:
	fs = m.G1
	ft = Fn1096(m, l3, l1+l2<<2, b+224, b+192, l2, a9, fs+71355)
	a = m.M
	if ft < 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bT != 0 {
		bW = bT
		goto aP
	}
	fu = m.G23
	bU = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < bU {
		goto aQ
	}
	fv = m.G23
	*(*int32)(unsafe.Add(a, uint32(fv))) = bU + 1
aQ:
	bV = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bV
	bW = bV
aP:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if bX != 0 {
		b0 = bX
		goto aR
	}
	fw = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < bY {
		goto aS
	}
	fx = m.G5
	*(*int32)(unsafe.Add(a, uint32(fx))) = bY + 1
aS:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bZ
	b0 = bZ
aR:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if b1 != 0 {
		b3 = b1
		goto aT
	}
	aK = *(*int32)(unsafe.Add(a, uint32(fr)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b2 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b2 + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aK
	b3 = aK
aT:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if b4 != 0 {
		o = b4
		goto aV
	}
	fy = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < b5 {
		goto aW
	}
	fz = m.G5
	*(*int32)(unsafe.Add(a, uint32(fz))) = b5 + 1
aW:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b6
	o = b6
aV:
	if l2 != 0 {
		goto aX
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if fA == 0 {
		goto aO
	}
aX:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if b7 != 0 {
		goto aC
	}
	b8 = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(b)+228))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b8 + 71355
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fC
	fD = m.G15
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_Format(m, fE, b8+94253, b+80)
	a = m.M
	goto b
aA:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bS {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bS + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ba
	goto L
a:
	e0 = m.G1
	Fn956(m, e0+71336, ai, e0+2608)
	a = m.M
	u = 0
	if N == u {
		aC = u
		aD = L
		aE = u
		aF = u
		aG = u
		aH = O
		goto aN
	}
	bL = u
	bM = L
	aB = N
	bN = u
	bO = u
	bP = u
	bQ = O
	goto V
X:
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	L = eV
	N = eW
	ai = eY
	O = eZ
	goto a
d:
	eT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eT {
		L = G
		N = H
		ai = J
		O = K
		goto a
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eU
	if eU != 0 {
		L = G
		N = H
		ai = J
		O = K
		goto a
	}
	eV = G
	eW = H
	eX = I
	eY = J
	eZ = K
	goto X
E:
	eS = 0
	G = eS
	H = bJ
	I = g
	J = bK
	K = eS
	goto d
e:
	if A == 0 {
		goto F
	}
	eM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eM {
		goto F
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eN
	if eN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if z == 0 {
		goto G
	}
	eO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eO {
		goto G
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eP
	if eP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
G:
	if x == 0 {
		L = v
		N = w
		ai = y
		O = B
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eQ {
		L = v
		N = w
		ai = y
		O = B
		goto a
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eR
	if eR == 0 {
		eV = v
		eW = w
		eX = x
		eY = y
		eZ = B
		goto X
	}
	L = v
	N = w
	ai = y
	O = B
	goto a
Y:
	eI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eI {
		goto Z
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eJ
	if eJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	g5 = Fn1105(m)
	a = m.M
	if g5 != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eH
	eK = m.G1
	if D != 0 {
		goto a0
	}
	eL = 21592
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eK + eL
	g6 = m.G35
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_Format(m, g7, eK+44210, b+176)
	a = m.M
aZ:
	a2 = 0
	v = a2
	w = a2
	x = 0
	y = 248
	z = a2
	A = D
	B = a2
	goto e
aa:
	eE = 0
	bF = eE
	bG = 250
	bH = eE
	bI = n
	goto U
ab:
	eD = 0
	ac = d
	ad = eB
	ae = eD
	af = eC
	ag = eD
	ah = n
	goto c
ac:
	bF = d
	bG = 255
	bH = dc
	bI = f
	goto U
k:
	ez = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ez {
		v = V
		w = W
		x = X
		y = Y
		z = Z
		A = aa
		B = ab
		goto e
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eA
	if eA != 0 {
		v = V
		w = W
		x = X
		y = Y
		z = Z
		A = aa
		B = ab
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	v = V
	w = W
	x = X
	y = Y
	z = Z
	A = aa
	B = ab
	goto e
ad:
	if dg != 0 {
		goto a2
	}
	f = n
H:
	dq = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[5])))
	bp = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[8])))
	gu = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, gt, bp, gu)
	a = m.M
	if ar == 0 {
		goto a3
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dr {
		p = ar
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dr + 1
	p = ar
ae:
	gy = m.G23
	if o == gy {
		goto af
	}
	gz = m.G24
	if o == gz {
		goto af
	}
	gA = m.G5
	if o != gA {
		goto a4
	}
af:
	gB = m.G23
	dw = base.B2i32(o == gB)
a5:
	if dw == 0 {
		goto a6
	}
	dx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dx {
		q = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dx + 1
	q = o
f:
	gC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gD = m.G28
	if gC == gD {
		goto a7
	}
	R = p
	dC = b + 224 | 4
	dD = -2147483647
	E = 0
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = E
	gE = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[9])))
	if F != 0 {
		goto a9
	}
	dN = R
	dO = q
	dP = E
ba:
	bB = dN
	bC = 0
	bD = dO
	bE = dP
bb:
	ew = 255
	if bB == 0 {
		v = d
		w = c
		x = bC
		y = ew
		z = bD
		A = bE
		B = f
		goto e
	}
	U = bB
	V = d
	W = c
	X = bC
	Y = ew
	Z = bD
	aa = bE
	ab = f
	goto k
t:
	df = m.G1
	Fn956(m, df+71336, 248, df+2608)
	a = m.M
	C = 0
	goto j
aD:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto bc
	}
	fS = m.G17
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, co, fT)
	a = m.M
	if fU == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cp = Fn959(m, bd)
	a = m.M
	if cp == 0 {
		goto t
	}
	r = cp
	goto M
aE:
	be = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cq {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cq + 1
bd:
	cr = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cr {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cr + 1
be:
	cs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cs {
		goto ag
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ct
	if ct != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ag:
	cu = 2
	ak = be
	P = bf
	cv = b + 224
	goto aF
R:
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	n = cV
	c = cW
	goto i
bf:
	cQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cQ {
		goto ah
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cR
	if cR != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	f7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(f7)+112))
	D = m.T0[bk].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if D != 0 {
		goto bg
	}
	eH = 0
	goto Y
ai:
	bJ = 0
	bK = 248
	goto E
aH:
	l = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if l != 0 {
		goto bf
	}
	goto ai
P:
	*(*int32)(unsafe.Add(a, uint32(bj))) = cM + 1
	am = bj
	an = cN
	goto Q
bh:
	aU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cK = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cK {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = cK + 1
bi:
	bi = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741824 <= cL {
		am = bi
		an = aU
		goto Q
	}
	bj = bi
	cM = cL
	cN = aU
	goto P
O:
	if al < 3 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 2
	f0 = m.G1
	f1 = m.G35
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, f0+102482, b+144)
	a = m.M
	goto ai
aG:
	cG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if cG == 2 {
		goto bh
	}
	al = cG
	goto O
bj:
	bh = 0
	cH = 248
	if al < bh {
		bJ = bh
		bK = cH
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = al
	cI = m.G1
	if al == 1 {
		goto bk
	}
	cJ = 21592
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cI + cJ
	f4 = m.G35
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_Format(m, f5, cI+44210, b+160)
	a = m.M
	bJ = bh
	bK = cH
	goto E
bk:
	cJ = 102944
	goto bl
bg:
	ao = m.T0[bk].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ao == 0 {
		eH = 1
		goto Y
	}
	cS = 0
	f8 = m.T0[bk].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	f9 = Fn1103(m, f8, 2)
	a = m.M
	if !(cS <= f9) {
		bl = 0
		U = ao
		V = bl
		W = bl
		X = cS
		Y = 248
		Z = l
		aa = D
		ab = bl
		goto k
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cT {
		n = ao
		c = D
		goto i
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cU
	if cU != 0 {
		n = ao
		c = D
		goto i
	}
	cV = ao
	cW = D
	cX = l
	goto R
aJ:
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto bm
	}
	gc = m.G17
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, c0, gd)
	a = m.M
	if ge == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	c1 = Fn959(m, bm)
	a = m.M
	if c1 == 0 {
		goto aa
	}
	s = c1
	goto S
aK:
	bn = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < c2 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = c2 + 1
bn:
	c3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < c3 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = c3 + 1
bo:
	c4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c4 {
		goto aj
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c5
	if c5 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aj:
	c6 = b + 224
	aq = bn
	Q = bo
	c7 = 2
	goto aL
aM:
	gh = m.G23
	if d == gh {
		goto ak
	}
	gi = m.G24
	if d == gi {
		goto ak
	}
	gj = m.G5
	if d != gj {
		goto bp
	}
ak:
	gk = m.G23
	dg = base.B2i32(d == gk)
	goto ad
bp:
	dd = 0
	de = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dd <= de {
		dg = de
		goto ad
	}
	eB = 251
	eC = dd
	goto ab
a2:
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dh + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = d
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c
	di = 0
	aV = m.Env.PyObject_VectorcallMethod(m, gm, b+224, int32(-2147483646), di)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dj {
		goto al
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dk
	if dk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	if aV == 0 {
		eB = 252
		eC = di
		goto ab
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dl {
		goto am
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dm
	if dm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
am:
	gn = m.G23
	dn = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < dn {
		goto br
	}
	gp = m.G23
	*(*int32)(unsafe.Add(a, uint32(gp))) = dn + 1
br:
	do = *(*int32)(unsafe.Add(a, uint32(n)))
	gq = m.G23
	if 1073741823 < do {
		f = gq
		goto H
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dp
	gr = m.G23
	if dp != 0 {
		f = gr
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	gs = m.G23
	f = gs
	goto H
a3:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto bs
	}
	gv = m.G17
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_GivenExceptionMatches(m, ds, gw)
	a = m.M
	if gx == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	dt = Fn959(m, bp)
	a = m.M
	if dt == 0 {
		goto ac
	}
	p = dt
	goto ae
an:
	ey = 0
	U = p
	V = d
	W = c
	X = ex
	Y = 262
	Z = ey
	aa = ey
	ab = f
	goto k
a4:
	du = 0
	dv = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if dv < du {
		ex = du
		goto an
	}
	dw = dv
	goto a5
a6:
	bq = 0
	t = m.Env.PySet_New(m, bq)
	a = m.M
	if t == bq {
		ex = bq
		goto an
	}
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		q = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = as + 1
	if as == 1073741823 {
		q = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = as
	if as != 0 {
		q = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	q = t
	goto f
a7:
	br = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dy {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dy + 1
bt:
	dz = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dz {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dz + 1
bu:
	dA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dA {
		goto ao
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dB
	if dB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	R = br
	dC = b + 224
	dD = 2
	E = bs
	goto a8
bv:
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gF = m.G29
	if dQ == gF {
		goto bw
	}
	gG = m.G12
	if dQ != gG {
		goto bx
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dR != 3 {
		at = dR
		goto ap
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dT {
		bu = dS
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dT + 1
	gH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bu = gH
by:
	aX = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dU {
		dV = bu
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = dU + 1
	gI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dV = gI
bz:
	bv = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(bv)))
	if dW <= 1073741823 {
		d4 = dW
		d5 = aW
		d6 = aX
		bx = bv
		goto aq
	}
	au = aW
	av = aX
	aw = bv
ar:
	d7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d7 {
		i = au
		h = av
		j = aw
		goto l
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d8
	if d8 == 0 {
		ee = e
		ef = au
		eg = av
		eh = aw
		goto as
	}
	i = au
	h = av
	j = aw
l:
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[11])))
	ei = m.Env.PySequence_Contains(m, i, gX)
	a = m.M
	if 0 <= ei {
		goto bA
	}
	ac = d
	ad = 266
	ae = i
	af = h
	ag = j
	ah = f
	goto c
a9:
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dE {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dE + 1
bB:
	e = m.Env.PyObject_Vectorcall(m, R, dC, dD, F)
	a = m.M
	if E == 0 {
		goto I
	}
	dF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dF {
		goto I
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dG
	if dG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	dH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dH {
		goto at
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dI
	if dI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	dJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dJ {
		goto au
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dK
	if dK != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
au:
	dL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dL {
		goto av
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dM
	if dM != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
av:
	if e != 0 {
		goto bv
	}
	bt = 0
	dN = bt
	dO = bt
	dP = bt
	goto ba
J:
	eu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eu {
		goto aw
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ev
	if ev != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aw:
	g0 = Fn1105(m)
	a = m.M
	if g0 != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz
	g1 = m.G1
	g2 = m.G35
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, g1+44210, b+128)
	a = m.M
bC:
	bB = S
	bC = bA
	bD = 0
	bE = 0
	goto bb
as:
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
	i = ef
	h = eg
	j = eh
	goto l
bx:
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k != 0 {
		goto bD
	}
	G = d
	H = c
	I = e
	J = 255
	K = f
	goto d
aq:
	*(*int32)(unsafe.Add(a, uint32(bx))) = d4 + 1
	au = d5
	av = d6
	aw = bx
	goto ar
bE:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < d1 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = d1 + 1
bF:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	d2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < d2 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d2 + 1
bG:
	bw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d3 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741824 <= d3 {
		au = aY
		av = aZ
		aw = bw
		goto ar
	}
	d4 = d3
	d5 = aY
	d6 = aZ
	bx = bw
	goto aq
ap:
	if at < 4 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 3
	gJ = m.G1
	gK = m.G35
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_Format(m, gL, gJ+102482, b+96)
	a = m.M
	G = d
	H = c
	I = e
	J = 255
	K = f
	goto d
bw:
	dX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dX == 3 {
		goto bE
	}
	at = dX
	goto ap
bH:
	dY = 255
	if at < 0 {
		G = d
		H = c
		I = e
		J = dY
		K = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	dZ = m.G1
	if at == 1 {
		goto bI
	}
	d0 = 21592
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dZ + d0
	gN = m.G35
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_Format(m, gO, dZ+44210, b+112)
	a = m.M
	G = d
	H = c
	I = e
	J = dY
	K = f
	goto d
bI:
	d0 = 102944
	goto bJ
bD:
	d9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d9 {
		goto ax
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ea
	if ea != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ax:
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(gR)+112))
	S = m.T0[a0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if S == 0 {
		eb = 0
		by = eb
		bz = gQ + 21592
		bA = eb
		goto J
	}
	gS = m.G1
	T = m.T0[a0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if T == 0 {
		by = 1
		bz = gS + 102944
		bA = 0
		goto J
	}
	gT = m.G1
	ax = m.T0[a0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ax == 0 {
		by = 2
		bz = gT + 21592
		bA = T
		goto J
	}
	gU = m.T0[a0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	gV = Fn1103(m, gU, 3)
	a = m.M
	if !(0 <= gV) {
		U = S
		V = d
		W = c
		X = T
		Y = 255
		Z = ax
		aa = k
		ab = f
		goto k
	}
	ec = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ec {
		i = S
		h = T
		j = ax
		goto l
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ed
	if ed != 0 {
		i = S
		h = T
		j = ax
		goto l
	}
	ee = k
	ef = S
	eg = T
	eh = ax
	goto as
bA:
	if ei != 1 {
		goto bK
	}
	ay = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ay != 0 {
		goto bL
	}
	ac = d
	ad = 267
	ae = i
	af = h
	ag = j
	ah = f
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(aA)+24)) = j
	bL = aA
	bM = d
	aB = c
	bN = i
	bO = h
	bP = j
	bQ = f
	goto V
bK:
	em = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < em {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = em + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = i
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c
	a1 = m.Env.PyObject_VectorcallMethod(m, gZ, b+224, int32(-2147483646), int32(0))
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < en {
		goto ay
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eo
	if eo != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	if a1 != 0 {
		goto bN
	}
	ac = d
	ad = 269
	ae = i
	af = h
	ag = j
	ah = f
	goto c
bL:
	ej = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ej {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ej + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = i
	ek = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ek {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ek + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = h
	el = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < el {
		aA = ay
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = el + 1
	aA = ay
	goto m
bN:
	ep = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ep {
		goto az
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eq
	if eq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
az:
	az = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if az == 0 {
		ac = d
		ad = 270
		ae = i
		af = h
		ag = j
		ah = f
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < er {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = er + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = c
	es = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < es {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = es + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = h
	et = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < et {
		aA = az
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = et + 1
	aA = az
	goto m
a0:
	eL = 102944
	goto a1
}
func Fn2154(m *base.Module) int32 {
	a := m.M
	var bC, b, ar, c, A, bD, bE, bF, bG, bH, as, B, bI, bJ, bK, bL int32
	var bM, at, C, bN, bO, bP, bQ, bR, au, j, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, av, D, b0, b1, b2, b3, b4, aw, E, b5, b6, b7, b8, b9 int32
	var ax, d, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, ay int32
	var F, cn, co, cp, cq, cr, az, G, cs, ct, cu, cv, cw, aA, H, cx int32
	var cy, cz, cA, cB, aB, I, cC, cD, cE, cF, cG, aC, J, cH, cI, cJ int32
	var cK, cL, aD, K, cM, cN, cO, cP, cQ, aE, L, cR, cS, cT, cU, cV int32
	var aF, N, cW, cX, cY, cZ, c0, aG, O, c1, c2, c3, c4, c5, aH, k int32
	var c6, c7, c8, c9, da, db, dc, dd, aI, r, de, df, dg, dh, di, dj int32
	var aJ, u, dk, dl, dm, dn, do, aK, v, dp, dq, dr, ds, dt, du, aL int32
	var f, dv, dw, dx, dy, dz, dA, dB, dC, dD, aM, P, dE, dF, dG, dH int32
	var dI, aN, Q, dJ, dK, dL, dM, dN, aO, R, dO, dP, dQ, dR, dS, aP int32
	var S, dT, dU, dV, dW, dX, aQ, T, dY, dZ, d0, d1, d2, aR, U, d3 int32
	var d4, d5, d6, d7, aS, V, d8, d9, ea, eb, ec, aT, W, ed, ee, ef int32
	var eg, eh, aU, X, ei, ej, ek, el, em, aV, Y, en, eo, ep, eq, er int32
	var aW, l, es, et, eu, ev, ew, ex, ey, ez, aX, s, eA, eB, eC, eD int32
	var eE, eF, eG, aY, Z, eH, eI, eJ, eK, eL, aZ, aa, eM, eN, eO, eP int32
	var eQ, a0, ab, eR, eS, eT, eU, eV, a1, ac, eW, eX, eY, eZ, e0, a2 int32
	var ad, e1, e2, e3, e4, e5, a3, ae, e6, e7, e8, e9, fa, a4, af, fb int32
	var fc, fd, fe, ff, a5, ag, fg, fh, fi, fj, fk, a6, ah, fl, fm, fn int32
	var fo, fp, a7, ai, fq, fr, fs, ft, fu, a8, aj, fv, fw, fx, fy, fz int32
	var a9, ak, fA, fB, fC, fD, fE, ba, al, fF, fG, fH, fI, fJ, bb, g int32
	var fK, fL, fM, bc, fN, fO, fP, fQ, fR, bd, e, fS, fT, fU, fV, fW int32
	var fX, fY, fZ, f0, f1, be, n, f2, f3, f4, f5, f6, f7, f8, f9, bf int32
	var o, ga, gb, gc, gd, ge, gf, gg, gh, bg, p, gi, gj, gk, gl, gm int32
	var gn, gp, gq, bh, w, gr, gs, gt, gu, gv, gw, bi, x, gx, bj, gy int32
	var gz, gA, gB, bk, y, gC, bl, gD, gE, gF, gG, bm, am, gH, gI, gJ int32
	var gK, gL, bn, an, gM, gN, gO, gP, gQ, bo, z, gR, gS, gT, gU, gV int32
	var gW, bp, h, gX, gY, gZ, g0, bq, g1, g2, g3, g4, br, i, g5, g6 int32
	var g7, g8, bs, g9, ha, hb, hc, bt, q, hd, he, hf, hg, hh, hi, hj int32
	var hk, bu, t, hl, hm, bv, hn, ho, hp, hq, bw, bx, by, ap, bz, aq int32
	var bA, bB, ao int32
	var hr, hs int64
	bC = m.G0
	b = bC - 304
	m.G0 = b
	ar = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ao = ar
		goto b
	}
	A = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[14])))
	bG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15])))
	bH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[16])))
	as = Fn2174(m, b+252, b+256, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[17]))) = as
	if as == 0 {
		goto a
	}
	B = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14])))
	bL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[19])))
	bM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[20])))
	at = Fn2174(m, b+248, b+256, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[21]))) = at
	if at == 0 {
		goto a
	}
	C = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[14])))
	bQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[23])))
	bR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[24])))
	au = Fn2174(m, b+244, b+256, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[25]))) = au
	if au == 0 {
		goto a
	}
	j = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	av = Fn2174(m, b+240, b+256, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33]))) = av
	if av == 0 {
		goto a
	}
	D = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[14])))
	b3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[35])))
	b4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[36])))
	aw = Fn2174(m, b+236, b+256, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[37]))) = aw
	if aw == 0 {
		goto a
	}
	E = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	b8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[40])))
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[41])))
	ax = Fn2174(m, b+232, b+256, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[42]))) = ax
	if ax == 0 {
		goto a
	}
	d = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	ay = Fn2174(m, b+228, b+256, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54]))) = ay
	if ay == 0 {
		goto a
	}
	F = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[14])))
	cq = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[56])))
	cr = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[57])))
	az = Fn2174(m, b+224, b+256, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[58]))) = az
	if az == 0 {
		goto a
	}
	G = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[14])))
	cv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[60])))
	cw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[61])))
	aA = Fn2174(m, b+220, b+256, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[62]))) = aA
	if aA == 0 {
		goto a
	}
	H = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[14])))
	cA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[64])))
	cB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[65])))
	aB = Fn2174(m, b+216, b+256, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[66]))) = aB
	if aB == 0 {
		goto a
	}
	I = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[14])))
	cF = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[68])))
	cG = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[69])))
	aC = Fn2174(m, b+212, b+256, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[70]))) = aC
	if aC == 0 {
		goto a
	}
	J = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[14])))
	cK = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[72])))
	cL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[73])))
	aD = Fn2174(m, b+208, b+256, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[74]))) = aD
	if aD == 0 {
		goto a
	}
	K = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[14])))
	cP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[76])))
	cQ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[77])))
	aE = Fn2174(m, b+204, b+256, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[78]))) = aE
	if aE == 0 {
		goto a
	}
	L = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[14])))
	cU = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[80])))
	cV = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[81])))
	aF = Fn2174(m, b+200, b+256, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[82]))) = aF
	if aF == 0 {
		goto a
	}
	N = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[14])))
	cZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[84])))
	c0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[85])))
	aG = Fn2174(m, b+196, b+256, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[86]))) = aG
	if aG == 0 {
		goto a
	}
	O = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[14])))
	c4 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[88])))
	c5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[89])))
	aH = Fn2174(m, b+192, b+256, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[90]))) = aH
	if aH == 0 {
		goto a
	}
	k = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = da
	db = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[94])))
	dd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
	aI = Fn2174(m, b+188, b+256, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96]))) = aI
	if aI == 0 {
		goto a
	}
	r = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = de
	hr = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = hr
	df = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	di = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[99])))
	dj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[100])))
	aJ = Fn2174(m, b+184, b+256, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[101]))) = aJ
	if aJ == 0 {
		goto a
	}
	u = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dk
	hs = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = hs
	dl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
	dn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[103])))
	do = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[104])))
	aK = Fn2174(m, b+180, b+256, dm, dn, do, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[105]))) = aK
	if aK == 0 {
		goto a
	}
	v = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14])))
	dt = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[107])))
	du = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[108])))
	aL = Fn2174(m, b+176, b+256, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[109]))) = aL
	if aL == 0 {
		goto a
	}
	f = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	dC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	dD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	aM = Fn2174(m, b+172, b+256, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116]))) = aM
	if aM == 0 {
		goto a
	}
	P = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[14])))
	dH = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[118])))
	dI = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[119])))
	aN = Fn2174(m, b+168, b+256, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[120]))) = aN
	if aN == 0 {
		goto a
	}
	Q = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[14])))
	dM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[122])))
	dN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[123])))
	aO = Fn2174(m, b+164, b+256, dL, dM, dN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[124]))) = aO
	if aO == 0 {
		goto a
	}
	R = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[14])))
	dR = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[126])))
	dS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[123])))
	aP = Fn2174(m, b+160, b+256, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[127]))) = aP
	if aP == 0 {
		goto a
	}
	S = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[14])))
	dW = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[129])))
	dX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[130])))
	aQ = Fn2174(m, b+156, b+256, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[131]))) = aQ
	if aQ == 0 {
		goto a
	}
	T = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[14])))
	d1 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[133])))
	d2 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[134])))
	aR = Fn2174(m, b+152, b+256, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[135]))) = aR
	if aR == 0 {
		goto a
	}
	U = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[14])))
	d6 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[137])))
	d7 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[138])))
	aS = Fn2174(m, b+148, b+256, d5, d6, d7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[139]))) = aS
	if aS == 0 {
		goto a
	}
	V = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[14])))
	eb = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[141])))
	ec = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[142])))
	aT = Fn2174(m, b+144, b+256, ea, eb, ec, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[143]))) = aT
	if aT == 0 {
		goto a
	}
	W = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[14])))
	eg = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[145])))
	eh = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[146])))
	aU = Fn2174(m, b+140, b+256, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[147]))) = aU
	if aU == 0 {
		goto a
	}
	X = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[14])))
	el = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[149])))
	em = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[150])))
	aV = Fn2174(m, b+136, b+256, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[151]))) = aV
	if aV == 0 {
		goto a
	}
	Y = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[14])))
	eq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[153])))
	er = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[142])))
	aW = Fn2174(m, b+132, b+256, ep, eq, er, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[154]))) = aW
	if aW == 0 {
		goto a
	}
	l = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = es
	et = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14])))
	ey = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[157])))
	ez = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[158])))
	aX = Fn2174(m, b+128, b+256, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[159]))) = aX
	if aX == 0 {
		goto a
	}
	s = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
	eF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[162])))
	eG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[163])))
	aY = Fn2174(m, b+124, b+256, eE, eF, eG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[164]))) = aY
	if aY == 0 {
		goto a
	}
	Z = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[14])))
	eK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[166])))
	eL = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[167])))
	aZ = Fn2174(m, b+120, b+256, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[168]))) = aZ
	if aZ == 0 {
		goto a
	}
	aa = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[14])))
	eP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[170])))
	eQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[171])))
	a0 = Fn2174(m, b+116, b+256, eO, eP, eQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[172]))) = a0
	if a0 == 0 {
		goto a
	}
	ab = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[14])))
	eU = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[174])))
	eV = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[175])))
	a1 = Fn2174(m, b+112, b+256, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[176]))) = a1
	if a1 == 0 {
		goto a
	}
	ac = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[14])))
	eZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[178])))
	e0 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[175])))
	a2 = Fn2174(m, b+108, b+256, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[179]))) = a2
	if a2 == 0 {
		goto a
	}
	ad = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[14])))
	e4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[181])))
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[182])))
	a3 = Fn2174(m, b+104, b+256, e3, e4, e5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[183]))) = a3
	if a3 == 0 {
		goto a
	}
	ae = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[14])))
	e9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[185])))
	fa = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[182])))
	a4 = Fn2174(m, b+100, b+256, e8, e9, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[186]))) = a4
	if a4 == 0 {
		goto a
	}
	af = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[14])))
	fe = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[188])))
	ff = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[189])))
	a5 = Fn2174(m, b+96, b+256, fd, fe, ff, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[190]))) = a5
	if a5 == 0 {
		goto a
	}
	ag = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[14])))
	fj = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[192])))
	fk = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[189])))
	a6 = Fn2174(m, b+92, b+256, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[193]))) = a6
	if a6 == 0 {
		goto a
	}
	ah = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[14])))
	fo = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[195])))
	fp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[196])))
	a7 = Fn2174(m, b+88, b+256, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[197]))) = a7
	if a7 == 0 {
		goto a
	}
	ai = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[14])))
	ft = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[199])))
	fu = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[200])))
	a8 = Fn2174(m, b+84, b+256, fs, ft, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[201]))) = a8
	if a8 == 0 {
		goto a
	}
	aj = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[14])))
	fy = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[203])))
	fz = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[204])))
	a9 = Fn2174(m, b+80, b+256, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[205]))) = a9
	if a9 == 0 {
		goto a
	}
	ak = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[14])))
	fD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[207])))
	fE = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[208])))
	ba = Fn2174(m, b+76, b+256, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[209]))) = ba
	if ba == 0 {
		goto a
	}
	al = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[14])))
	fI = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[211])))
	fJ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[212])))
	bb = Fn2174(m, b+72, b+256, fH, fI, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[213]))) = bb
	if bb == 0 {
		goto a
	}
	g = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fM
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bc
	fN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	fQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[217])))
	fR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[218])))
	bd = Fn2174(m, b+68, b+256, fP, fQ, fR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[219]))) = bd
	if bd == 0 {
		goto a
	}
	e = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
	be = Fn2174(m, b+64, b+256, fZ, f0, f1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223]))) = be
	if be == 0 {
		goto a
	}
	n = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14])))
	f8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[226])))
	f9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[227])))
	bf = Fn2174(m, b+60, b+256, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[228]))) = bf
	if bf == 0 {
		goto a
	}
	o = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	gg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[231])))
	gh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[232])))
	bg = Fn2174(m, b+56, b+256, gf, gg, gh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[233]))) = bg
	if bg == 0 {
		goto a
	}
	p = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	gp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[236])))
	gq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[237])))
	bh = Fn2174(m, b+52, b+256, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[238]))) = bh
	if bh == 0 {
		goto a
	}
	w = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[14])))
	gv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[240])))
	gw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[241])))
	bi = Fn2174(m, b+48, b+256, gu, gv, gw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[242]))) = bi
	if bi == 0 {
		goto a
	}
	x = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gx
	bj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bj
	gy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	gA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[244])))
	gB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[245])))
	bk = Fn2174(m, b+44, b+256, gz, gA, gB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[246]))) = bk
	if bk == 0 {
		goto a
	}
	y = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gC
	bl = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bl
	gD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	gF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[248])))
	gG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[249])))
	bm = Fn2174(m, b+40, b+256, gE, gF, gG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[250]))) = bm
	if bm == 0 {
		goto a
	}
	am = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[14])))
	gK = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[252])))
	gL = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[253])))
	bn = Fn2174(m, b+36, b+256, gJ, gK, gL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[254]))) = bn
	if bn == 0 {
		goto a
	}
	an = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[14])))
	gP = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[256])))
	gQ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[257])))
	bo = Fn2174(m, b+32, b+256, gO, gP, gQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[258]))) = bo
	if bo == 0 {
		goto a
	}
	z = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[14])))
	gV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[261])))
	gW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[262])))
	bp = Fn2174(m, b+28, b+256, gU, gV, gW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[263]))) = bp
	if bp == 0 {
		goto a
	}
	h = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g0
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bq
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[268])))
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[269])))
	br = Fn2174(m, b+24, b+256, g2, g3, g4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[270]))) = br
	if br == 0 {
		goto a
	}
	i = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g8
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bs
	g9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	hb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[275])))
	hc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[276])))
	bt = Fn2174(m, b+20, b+256, ha, hb, hc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[277]))) = bt
	if bt == 0 {
		goto a
	}
	q = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[14])))
	hj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[283])))
	hk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[284])))
	bu = Fn2174(m, b+16, b+256, hi, hj, hk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[285]))) = bu
	if bu == 0 {
		goto a
	}
	t = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hm
	bv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bv
	hn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[14])))
	hp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[287])))
	hq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[288])))
	bw = Fn2174(m, b+12, b+256, ho, hp, hq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[289]))) = bw
	if bw == 0 {
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		ao = 0
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	ap = 0
	if by == ap {
		bB = ap
		goto c
	}
	ao = ap
b:
	m.G0 = b + 304
	return ao
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ao = bB
	goto b
a:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		ao = ar
		goto b
	}
	aq = -1
	bA = bz + aq
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		ao = aq
		goto b
	}
	bB = aq
	goto c
}
func Fn3398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e5, b, j, ay, bT, e6, e7, e8, e9, bU, fa, bV, fb, fc, t, bW int32
	var bX, a9, bY, fd, fe, ba, c, bZ, bb, b0, b1, b2, b3, ff, b4, b5 int32
	var bc, b6, b7, ag, fg, b8, fh, fi, fj, fk, J, b9, fl, ah, bd, ca int32
	var be, cb, cc, cd, ce, ai, cf, bf, bg, bh, fm, fn, bi, cg, fo, bj int32
	var ch, fp, ci, cj, z, fq, fr, fs, ft, fu, az, ck, cl, fv, fw, fx int32
	var cm, fy, fz, cn, fA, fB, fC, fD, fE, co, fF, fG, fH, fI, A, fJ int32
	var fK, fL, fM, fN, aA, cp, cq, B, cr, fO, fP, bk, aj, cs, ct, aB int32
	var K, C, fQ, fR, cu, D, cv, fS, fT, fU, cw, fV, cx, fW, fX, cy int32
	var aC, cz, cA, cB, cC, cD, ak, d, E, cE, fY, fZ, f0, f1, cF, f2 int32
	var f3, f4, al, bl, cG, bm, cH, cI, cJ, cK, am, cL, bn, bo, bp, f5 int32
	var f6, bq, cM, f7, f8, br, f9, ga, an, cN, aD, cO, F, cP, gb, gc int32
	var gd, cQ, ge, cR, cS, gf, gg, cT, aE, cU, cV, cW, cX, bs, aF, cY int32
	var gh, gi, gj, gk, cZ, gl, c0, gm, gn, G, c1, gp, bt, gq, ao, c2 int32
	var c3, gr, gs, gt, c4, L, c5, x, c6, c7, c8, c9, gu, gv, gw, gx int32
	var da, db, dc, dd, de, df, dg, gy, gz, gA, gB, gC, N, O, dh, gD int32
	var gE, gF, di, dj, gG, gH, aG, dk, dl, dm, dn, aH, do, gI, gJ, gK int32
	var gL, dp, gM, dq, gN, gO, H, dr, gP, gQ, X, bu, y, ds, dt, du int32
	var dv, gR, gS, gT, gU, dw, dx, dy, dz, dA, dB, dC, gV, gW, gX, gY int32
	var gZ, P, Q, dD, g0, g1, g2, dE, dF, g3, g4, aI, dG, dH, dI, dJ int32
	var aJ, dK, g5, g6, g7, g8, dL, g9, dM, ha, hb, u, dN, dO, dP, hc int32
	var hd, dQ, aK, dR, bv, dS, dT, dU, dV, dW, dX, aL, aM, p, he, hf int32
	var dY, I, dZ, hg, hh, hi, d0, d1, d2, hj, hk, hl, d3, d4, d5, d6 int32
	var hm, hn, aN, d7, d8, d9, ea, eb, ec, ed, bw, bx, by, bz, bA, bB int32
	var bC, bD, ee, ef, eg, eh, ei, ej, ek, el, em, en, ho, hp, hq, hr int32
	var eo, l, s, v, q, k, r, n, o, hs, ht, hu, hv, ep, eq, er int32
	var es, hw, hx, hy, R, aO, et, hz, hA, hB, hC, eu, hD, ev, hE, hF int32
	var S, ew, bE, hG, ex, ey, ez, eA, aP, eB, hH, hI, hJ, hK, eC, hL int32
	var eD, hM, hN, w, eE, eF, hO, hP, hQ, aQ, eG, bF, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, aR, aS, aT, aU, aV, Y, aW, aX int32
	var eT, eU, bG, bH, bI, bJ, bK, bL, bM, Z, aa, ab, ac, ad, ap, ae int32
	var eV, eW, aY, aZ, a0, a1, a2, a3, aq, ar, as, at, au, av, eX, eY int32
	var e, f, g, h, i, eZ, bN, bO, bP, a4, bQ, hR, a5, a6, bR, a7 int32
	var bS, a8, e0, T, U, V, W, e1, e2, e3, e4, aw, ax int32
	var hS, hT, af float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = e8, fU, f0, gd, gj, gA, gF, gK, gX, g2, g7, hi, hl, hr, hy, hB
	_ = hJ
	e5 = m.G0
	b = e5 - 304
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ay = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if ay != 0 {
		goto ah
	}
	bT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bT + 46674
	e6 = m.G18
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, bT+55644, b)
	a = m.M
	bX = 1179
ai:
	a9 = 0
	e = a9
	f = b
	g = bX
	h = a9
	i = a9
a:
	eZ = m.G1
	Fn3161(m, eZ+44300, g, eZ+811)
	a = m.M
	bN = e
	bO = 0
	bP = f
	a4 = h
	bQ = i
aj:
	if a4 == 0 {
		T = bN
		U = bO
		V = bP
		W = bQ
		goto p
	}
	hR = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = bN
	a6 = bO
	bR = hR
	a7 = bP
	bS = a4
	a8 = bQ
ak:
	if 1073741823 < bR {
		T = a5
		U = a6
		V = a7
		W = a8
		goto p
	}
	e0 = bR + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = e0
	if e0 != 0 {
		T = a5
		U = a6
		V = a7
		W = a8
		goto p
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	T = a5
	U = a6
	V = a7
	W = a8
p:
	if T == 0 {
		goto q
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e1 {
		goto q
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e2
	if e2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	if W == 0 {
		aw = U
		ax = V
		goto j
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < e3 {
		aw = U
		ax = V
		goto j
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = e4
	if e4 != 0 {
		aw = U
		ax = V
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aw = U
	ax = V
j:
	m.G0 = ax + 304
	return aw
al:
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bY {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bY + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = t
	ba = 0
	c = m.Env.PyObject_VectorcallMethod(m, fe, b+272, int32(-2147483646), ba)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bZ {
		goto r
	}
	bb = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		b1 = bb
		goto an
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		goto r
	}
	b1 = b0
an:
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b2
	if b2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if c != 0 {
		goto ao
	}
	b3 = 0
	e = b3
	f = b
	g = bW
	h = b3
	i = ba
	goto a
ah:
	e9 = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[291])))
	fa = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if bV == 0 {
		goto ap
	}
	fb = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, ay, bU)
	a = m.M
	t = fb
aq:
	bW = 1179
	if t != 0 {
		goto al
	}
	bX = bW
	goto ai
ap:
	fc = m.Env.PyObject_GetAttr(m, ay, bU)
	a = m.M
	t = fc
	goto aq
ao:
	ff = m.G5
	if c != ff {
		goto ar
	}
	b4 = m.G5
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < b5 {
		aw = b4
		ax = b
		goto j
	}
	bc = m.G5
	b6 = b5 + 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = b6
	b7 = 0
	a5 = b7
	a6 = bc
	bR = b6
	a7 = b
	bS = bc
	a8 = b7
	goto ak
ar:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	fg = m.G22
	if ag != fg {
		goto as
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = m.G22
	if b8 != fh {
		goto at
	}
	hS = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	hT = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_le(hS, hT) == 0 {
		goto f
	}
h:
	eo = 0
	l = eo
	s = l1
	v = l2
	q = l3
	k = b
	r = j
	n = c
	o = eo
b:
	hs = m.G23
	if q == hs {
		goto B
	}
	ht = m.G24
	if q == ht {
		goto B
	}
	hu = m.G5
	if q != hu {
		goto au
	}
B:
	hv = m.G23
	eq = base.B2i32(q == hv)
av:
	if eq == 0 {
		goto aw
	}
	er = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if er != 0 {
		goto ax
	}
	es = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = es + 44691
	hw = m.G18
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, es+55644, k+96)
	a = m.M
ay:
	e = l
	f = k
	g = 1213
	h = n
	i = o
	goto a
s:
	eX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eX {
		e = aq
		f = ar
		g = as
		h = at
		i = au
		goto a
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eY
	if eY != 0 {
		e = aq
		f = ar
		g = as
		h = at
		i = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	e = aq
	f = ar
	g = as
	h = at
	i = au
	goto a
t:
	if a3 == 0 {
		e = aY
		f = aZ
		g = a0
		h = a1
		i = a2
		goto a
	}
	aq = aY
	ar = aZ
	as = a0
	at = a1
	au = a2
	av = a3
	goto s
u:
	eV = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eV {
		aY = Z
		aZ = aa
		a0 = ab
		a1 = ac
		a2 = ad
		a3 = ae
		goto t
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eW
	if eW != 0 {
		aY = Z
		aZ = aa
		a0 = ab
		a1 = ac
		a2 = ad
		a3 = ae
		goto t
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	if ae != 0 {
		aq = Z
		ar = aa
		as = ab
		at = ac
		au = ad
		av = ae
		goto s
	}
	e = Z
	f = aa
	g = ab
	h = ac
	i = ad
	goto a
C:
	if bL == 0 {
		aY = bG
		aZ = bH
		a0 = bI
		a1 = bJ
		a2 = bK
		a3 = bM
		goto t
	}
	Z = bG
	aa = bH
	ab = bI
	ac = bJ
	ad = bK
	ap = bL
	ae = bM
	goto u
k:
	eT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eT {
		goto D
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eU
	if eU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	bG = aR
	bH = aS
	bI = aT
	bJ = aU
	bK = aW
	bL = aV
	bM = aX
	goto C
f:
	C = 0
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[292])))
	cu = Fn3392(m, c, fR)
	a = m.M
	if C <= cu {
		goto az
	}
	e = 0
	f = b
	g = 1188
	h = c
	i = C
	goto a
d:
	if K != 0 {
		goto h
	}
	goto f
l:
	K = base.B2i32(aB < 1)
	goto d
v:
	cs = 0
	if aj == cs {
		l = J
		s = l1
		v = l2
		q = l3
		k = b
		r = j
		n = c
		o = cs
		goto b
	}
	if ah&2 != 0 {
		goto aA
	}
	ct = aj
aB:
	aB = ct
	goto l
w:
	e = 0
	f = b
	g = 1185
	h = c
	i = bk
	goto a
E:
	bk = 0
	goto w
aC:
	fO = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aj = fO - fP
	goto v
e:
	cr = 0
	if B < cr {
		bk = cr
		goto w
	}
	K = B
	goto d
g:
	A = m.Env.PyObject_RichCompare(m, l2, c, int32(1))
	a = m.M
	if A == 0 {
		bk = ba
		goto w
	}
	fJ = m.G23
	if A == fJ {
		goto F
	}
	fK = m.G24
	if A == fK {
		goto F
	}
	fL = m.G5
	if A != fL {
		goto aD
	}
F:
	fM = m.G23
	aA = base.B2i32(A == fM)
aE:
	cp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cp {
		B = aA
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cq
	if cq != 0 {
		B = aA
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	B = aA
	goto e
as:
	fk = m.G25
	if ag != fk {
		goto aF
	}
	J = 0
	if l2 != c {
		goto aG
	}
	l = J
	s = l1
	v = l2
	q = l3
	k = b
	r = j
	n = c
	o = 0
	goto b
at:
	fi = m.G25
	if b8 != fi {
		goto g
	}
	fj = Fn3401(m, l2, c)
	a = m.M
	B = fj
	goto e
aF:
	fv = m.G11
	if ag != fv {
		goto aH
	}
	if l2 == c {
		goto h
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fx = m.G11
	if fw != fx {
		goto g
	}
	cm = m.Env.PyUnicode_Compare(m, l2, c)
	a = m.M
	if cm != -1 {
		goto aI
	}
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy != 0 {
		goto E
	}
aI:
	K = base.B2i32(cm < 1)
	goto d
aG:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fl = m.G25
	if b9 != fl {
		goto aJ
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah != bd {
		goto aK
	}
	ai = int32(uint32(ah) >> 3)
aL:
	if ai != 0 {
		goto aM
	}
	l = J
	s = l1
	v = l2
	q = l3
	k = b
	r = j
	n = c
	o = 0
	goto b
aJ:
	fo = m.G22
	if b9 != fo {
		goto g
	}
	af = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 15 < uint32(bj) {
		goto aN
	}
	ch = 0
	fp = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if base.F64_ge(af, base.F64_convert_i32_s(fp*(1-bj&3))) == ch {
		goto f
	}
	l = J
	s = l1
	v = l2
	q = l3
	k = b
	r = j
	n = c
	o = ch
	goto b
aK:
	ca = 3
	be = ah & ca
	cb = bd & ca
	if !(uint32(be) <= uint32(cb)) {
		aB = -1
		goto l
	}
	if !(uint32(cb) <= uint32(be)) {
		aB = 1
		goto l
	}
	cc = 3
	cd = int32(uint32(ah) >> (uint(cc) % 32))
	ce = (cd - int32(uint32(bd)>>(uint(cc)%32))) * (1 - be)
	if ce != 0 {
		aB = ce
		goto l
	}
	ai = cd
	goto aL
aM:
	if ai == 1 {
		goto aC
	}
	cf = ai<<2 + 8
	bf = l2 + cf
	bg = ai
	bh = c + cf
aO:
	fm = *(*int32)(unsafe.Add(a, uint32(bf)))
	fn = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = fm - fn
	if uint32(bg) < 2 {
		aj = bi
		goto v
	}
	cg = -4
	if bi == 0 {
		bf = bf + cg
		bg = bg + -1
		bh = bh + cg
		goto aO
	}
	aj = bi
	goto v
aN:
	if uint64(base.I64_reinterpret_f64(af)<<1) < 18437736874454810624 {
		goto aP
	}
	ci = 0
	if base.F64_ge(af, float64(0)) == ci {
		goto f
	}
	l = J
	s = l1
	v = l2
	q = l3
	k = b
	r = j
	n = c
	o = ci
	goto b
aP:
	cj = bj & 3
	if base.F64_ge(af, float64(0)) == 0 {
		goto aQ
	}
	if 1 < uint32(cj) {
		l = J
		s = l1
		v = l2
		q = l3
		k = b
		r = j
		n = c
		o = 0
		goto b
	}
	if base.F64_lt(af, float64(1.073741824e+09)) != 0 {
		goto f
	}
aR:
	z = m.Env.PyObject_RichCompare(m, l2, c, int32(1))
	a = m.M
	if z == 0 {
		goto E
	}
	fq = m.G23
	if z == fq {
		goto G
	}
	fr = m.G24
	if z == fr {
		goto G
	}
	fs = m.G5
	if z != fs {
		goto aS
	}
G:
	ft = m.G23
	az = base.B2i32(z == ft)
aT:
	ck = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ck {
		B = az
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cl
	if cl != 0 {
		B = az
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	B = az
	goto e
aQ:
	if cj == 0 {
		goto f
	}
	if base.F64_gt(af, float64(-1.073741824e+09)) != 0 {
		l = J
		s = l1
		v = l2
		q = l3
		k = b
		r = j
		n = c
		o = 0
		goto b
	}
	goto aR
aS:
	fu = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	az = fu
	goto aT
aH:
	fz = m.G10
	if ag != fz {
		goto aU
	}
	if l2 == c {
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fA = m.G10
	if cn != fA {
		goto aV
	}
	fB = Fn3402(m, l2, c)
	a = m.M
	K = fB
	goto d
aU:
	fE = m.G26
	if ag != fE {
		goto g
	}
	if l2 == c {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fF = m.G26
	if co != fF {
		goto aW
	}
	fG = Fn3404(m, l2, c)
	a = m.M
	K = fG
	goto d
aV:
	fC = m.G26
	if cn != fC {
		goto g
	}
	fD = Fn3403(m, l2, c)
	a = m.M
	K = fD
	goto d
aW:
	fH = m.G10
	if co != fH {
		goto g
	}
	fI = Fn3405(m, l2, c)
	a = m.M
	K = fI
	goto d
aD:
	fN = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	aA = fN
	goto aE
aA:
	ct = 0 - aj
	goto aB
az:
	if cu == 0 {
		goto aX
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if D != 0 {
		goto aY
	}
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cv + 46674
	fS = m.G18
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, cv+55644, b+256)
	a = m.M
	cB = C
aZ:
	e = 0
	f = b
	g = 1190
	h = c
	i = cB
	goto a
H:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = em
	ho = m.G1
	hp = m.G18
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, ho+55644, b+240)
	a = m.M
	aq = ek
	ar = b
	as = el
	at = c
	au = 0
	av = en
	goto s
I:
	e = d
	f = b
	g = 1198
	h = c
	i = ej
	goto a
J:
	e = d
	f = b
	g = ei
	h = c
	i = 0
	goto a
K:
	eh = 0
	aR = d
	aS = b
	aT = ee
	aU = c
	aV = eh
	Y = ef
	aW = eh
	aX = eg
	goto k
L:
	ee = 1199
	ef = G
	eg = 0
	goto K
x:
	l = bw
	s = bx
	v = by
	q = bz
	k = bA
	r = bB
	n = bC
	o = bD
	goto b
M:
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	bw = eb
	bx = l1
	by = l2
	bz = l3
	bA = b
	bB = j
	bC = c
	bD = ed
	goto x
aX:
	d = m.Env.PyNumber_Negative(m, c)
	a = m.M
	if d != 0 {
		goto a0
	}
	e = 0
	f = b
	g = 1196
	h = c
	i = C
	goto a
a1:
	cC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cC {
		goto h
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cD
	ak = 0
	if cD == ak {
		eb = ak
		ec = aC
		ed = ak
		goto M
	}
	l = ak
	s = l1
	v = l2
	q = l3
	k = b
	r = j
	n = c
	o = ak
	goto b
aY:
	cw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cw {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cw + 1
a2:
	fV = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if cx == 0 {
		ek = 0
		el = 1190
		em = fV + 68162
		en = D
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = D
	cy = 0
	aC = m.Env.PyObject_VectorcallMethod(m, fX, b+272, int32(-2147483643), cy)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cz {
		goto N
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cA
	if cA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
N:
	if aC != 0 {
		goto a1
	}
	cB = cy
	goto aZ
a0:
	E = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if E == 0 {
		cE = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = cE + 44630
		fY = m.G18
		fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
		f0 = m.Env.PyErr_Format(m, fZ, cE+55644, b+16)
		a = m.M
		e = d
		f = b
		g = 1197
		h = c
		i = C
		goto a
	}
	f1 = m.G5
	if E == f1 {
		goto O
	}
	if d == E {
		goto m
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f2 = m.G22
	if cF != f2 {
		goto a3
	}
	f3 = Fn3401(m, d, E)
	a = m.M
	br = f3
a4:
	if 0 <= br {
		cO = br
		goto P
	}
	ei = 1197
	goto J
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l2
	d6 = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = I
	aN = m.Env.PyObject_VectorcallMethod(m, hn, b+272, int32(-2147483643), int32(0))
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d7 {
		goto Q
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d8
	if d8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	if aN != 0 {
		goto a6
	}
	e = d
	f = b
	g = 1209
	h = c
	i = p
	goto a
R:
	Z = d
	aa = b
	ab = d3
	ac = c
	ad = d4
	ap = d5
	ae = 0
	goto u
c:
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[292])))
	dY = Fn3395(m, l2, hf)
	a = m.M
	if 0 <= dY {
		goto a7
	}
	e = d
	f = b
	g = 1208
	h = c
	i = p
	goto a
n:
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	p = aL
	goto c
a8:
	aF = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if aF != 0 {
		goto a9
	}
	cY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cY + 46674
	gh = m.G18
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, cY+55644, b+32)
	a = m.M
	e = d
	f = b
	g = 1199
	h = c
	i = C
	goto a
m:
	F = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if F != 0 {
		goto ba
	}
	cP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cP + 46674
	gb = m.G18
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, cP+55644, b+224)
	a = m.M
	ej = C
	goto I
P:
	if cO == 0 {
		goto a8
	}
	goto m
o:
	cO = base.B2i32(aD < 1)
	goto P
y:
	if an == 0 {
		goto m
	}
	if al&2 != 0 {
		goto bb
	}
	cN = an
bc:
	aD = cN
	goto o
bd:
	f9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(E)+12))
	an = f9 - ga
	goto y
O:
	f7 = m.Env.PyObject_RichCompare(m, d, E, int32(1))
	a = m.M
	f8 = Fn3284(m, f7)
	a = m.M
	br = f8
	goto a4
a3:
	f4 = m.G25
	if cF != f4 {
		goto O
	}
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if al != bl {
		goto be
	}
	am = int32(uint32(al) >> 3)
bf:
	if am == 0 {
		goto m
	}
	if am == 1 {
		goto bd
	}
	cL = am<<2 + 8
	bn = am
	bo = d + cL
	bp = E + cL
bg:
	f5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	f6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = f5 - f6
	if uint32(bn) < 2 {
		an = bq
		goto y
	}
	cM = -4
	if bq == 0 {
		bn = bn + -1
		bo = bo + cM
		bp = bp + cM
		goto bg
	}
	an = bq
	goto y
be:
	cG = 3
	bm = al & cG
	cH = bl & cG
	if !(uint32(bm) <= uint32(cH)) {
		aD = -1
		goto o
	}
	if !(uint32(cH) <= uint32(bm)) {
		aD = 1
		goto o
	}
	cI = 3
	cJ = int32(uint32(al) >> (uint(cI) % 32))
	cK = (cJ - int32(uint32(bl)>>(uint(cI)%32))) * (1 - bm)
	if cK != 0 {
		aD = cK
		goto o
	}
	am = cJ
	goto bf
bb:
	cN = 0 - an
	goto bc
ba:
	cQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cQ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cQ + 1
bh:
	ge = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cR == 0 {
		ek = d
		el = 1198
		em = ge + 498
		en = F
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d
	cS = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = F
	cT = 0
	aE = m.Env.PyObject_VectorcallMethod(m, gg, b+272, int32(-2147483643), cT)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cU {
		goto S
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cV
	if cV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	if aE == 0 {
		ej = cT
		goto I
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if !(cW <= 1073741823) {
		p = 0
		goto c
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = cX
	bs = 0
	if cX == bs {
		aL = bs
		aM = aE
		goto n
	}
	p = bs
	goto c
a9:
	gk = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[294])))
	gl = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if c0 == 0 {
		goto bi
	}
	gm = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, aF, cZ)
	a = m.M
	G = gm
bj:
	if G != 0 {
		goto bk
	}
	e = d
	f = b
	g = 1199
	h = c
	i = C
	goto a
bi:
	gn = m.Env.PyObject_GetAttr(m, aF, cZ)
	a = m.M
	G = gn
	goto bj
bk:
	c1 = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[295])))
	bt = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[296])))
	gq = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, gp, bt, gq)
	a = m.M
	if ao == 0 {
		goto bl
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c2 {
		L = ao
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = c2 + 1
	L = ao
T:
	c5 = 0
	x = Fn3391(m, G, L, c5)
	a = m.M
	if x != 0 {
		goto bm
	}
	aR = d
	aS = b
	aT = 1199
	aU = c
	aV = c5
	Y = G
	aW = 0
	aX = L
	goto k
bl:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto bn
	}
	gr = m.G17
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_GivenExceptionMatches(m, c3, gs)
	a = m.M
	if gt == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	c4 = Fn3164(m, bt)
	a = m.M
	if c4 == 0 {
		goto L
	}
	L = c4
	goto T
bm:
	c6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < c6 {
		goto U
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c7
	if c7 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	c8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c8 {
		goto V
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c9
	if c9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	gu = m.G23
	if x == gu {
		goto W
	}
	gv = m.G24
	if x == gv {
		goto W
	}
	gw = m.G5
	if x != gw {
		goto bo
	}
W:
	gx = m.G23
	dc = base.B2i32(x == gx)
bp:
	dd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dd {
		goto X
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = de
	if de != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	if dc == 0 {
		goto bq
	}
	df = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if df != 0 {
		goto br
	}
	dg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dg + 498
	gy = m.G18
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_Format(m, gz, dg+55644, b+192)
	a = m.M
bs:
	e = d
	f = b
	g = 1200
	h = c
	i = 0
	goto a
bo:
	da = 0
	db = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if da <= db {
		dc = db
		goto bp
	}
	bG = d
	bH = b
	bI = 1199
	bJ = c
	bK = 0
	bL = x
	bM = da
	goto C
bq:
	aH = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if aH != 0 {
		goto bt
	}
	do = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = do + 46674
	gI = m.G18
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, do+55644, b+48)
	a = m.M
bu:
	e = d
	f = b
	g = 1202
	h = c
	i = 0
	goto a
bv:
	O = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if O != 0 {
		goto bw
	}
	dh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dh + 46674
	gD = m.G18
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_Format(m, gE, dh+55644, b+208)
	a = m.M
	e = d
	f = b
	g = 1201
	h = c
	i = N
	goto a
br:
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[297])))
	N = m.Env.PyNumber_Add(m, df, gC)
	a = m.M
	if N != 0 {
		goto bv
	}
	goto bs
bw:
	di = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < di {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = di + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d
	dj = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = O
	aG = m.Env.PyObject_VectorcallMethod(m, gH, b+272, int32(-2147483643), int32(0))
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dk {
		goto Y
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dl
	if dl != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	if aG == 0 {
		e = d
		f = b
		g = 1201
		h = c
		i = N
		goto a
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dm {
		p = N
		goto c
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dn
	if dn == 0 {
		aL = N
		aM = aG
		goto n
	}
	p = N
	goto c
by:
	dr = 1202
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[298])))
	X = Fn3143(m, gQ)
	a = m.M
	if X != 0 {
		goto bz
	}
	d3 = dr
	d4 = 0
	d5 = H
	goto R
bt:
	gL = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[294])))
	gM = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(gM)+72))
	if dq == 0 {
		goto bA
	}
	gN = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, aH, dp)
	a = m.M
	H = gN
bB:
	if H != 0 {
		goto by
	}
	goto bu
bA:
	gO = m.Env.PyObject_GetAttr(m, aH, dp)
	a = m.M
	H = gO
	goto bB
bz:
	bu = 0
	y = Fn3391(m, H, X, bu)
	a = m.M
	if y == bu {
		Z = d
		aa = b
		ab = dr
		ac = c
		ad = bu
		ap = H
		ae = X
		goto u
	}
	ds = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ds {
		goto Z
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dt
	if dt != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	du = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < du {
		goto aa
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dv
	if dv != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aa:
	gR = m.G23
	if y == gR {
		goto ab
	}
	gS = m.G24
	if y == gS {
		goto ab
	}
	gT = m.G5
	if y != gT {
		goto bC
	}
ab:
	gU = m.G23
	dy = base.B2i32(y == gU)
bD:
	dz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dz {
		goto ac
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dA
	if dA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	if dy == 0 {
		goto bE
	}
	dB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dB != 0 {
		goto bF
	}
	dC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dC + 498
	gV = m.G18
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, dC+55644, b+160)
	a = m.M
bG:
	e = d
	f = b
	g = 1203
	h = c
	i = 0
	goto a
bC:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if dw <= dx {
		dy = dx
		goto bD
	}
	ee = 1202
	ef = y
	eg = dw
	goto K
bE:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if aJ != 0 {
		goto bH
	}
	dK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dK + 46674
	g5 = m.G18
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, dK+55644, b+64)
	a = m.M
	e = d
	f = b
	g = 1206
	h = c
	i = 0
	goto a
bI:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if Q != 0 {
		goto bJ
	}
	dD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dD + 46674
	g0 = m.G18
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_Format(m, g1, dD+55644, b+176)
	a = m.M
	e = d
	f = b
	g = 1204
	h = c
	i = P
	goto a
bF:
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[299])))
	P = m.Env.PyNumber_Add(m, dB, gZ)
	a = m.M
	if P != 0 {
		goto bI
	}
	goto bG
bJ:
	dE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dE {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dE + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = d
	dF = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Q
	aI = m.Env.PyObject_VectorcallMethod(m, g4, b+272, int32(-2147483643), int32(0))
	a = m.M
	dG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dG {
		goto ad
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dH
	if dH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ad:
	if aI == 0 {
		e = d
		f = b
		g = 1204
		h = c
		i = P
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dI {
		p = P
		goto c
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dJ
	if dJ == 0 {
		aL = P
		aM = aI
		goto n
	}
	p = P
	goto c
bH:
	g8 = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[300])))
	g9 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if dM == 0 {
		goto bL
	}
	ha = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, aJ, dL)
	a = m.M
	u = ha
bM:
	dN = 1206
	if u == 0 {
		ei = dN
		goto J
	}
	dO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dO {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dO + 1
bN:
	dP = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = u
	dQ = 0
	aK = m.Env.PyObject_VectorcallMethod(m, hd, b+272, int32(-2147483646), dQ)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dR {
		goto z
	}
	bv = dR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bv
	if bv != 0 {
		dT = bv
		goto bO
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	dS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dS {
		goto z
	}
	dT = dS
bO:
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dU
	if dU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	if aK == 0 {
		e = d
		f = b
		g = dN
		h = c
		i = dQ
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dV <= 1073741823 {
		goto bP
	}
	p = 0
	goto c
bL:
	hb = m.Env.PyObject_GetAttr(m, aJ, dL)
	a = m.M
	u = hb
	goto bM
bP:
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dW
	dX = 0
	if dW != 0 {
		p = dX
		goto c
	}
	aL = dX
	aM = aK
	goto n
a7:
	if dY == 0 {
		bw = d
		bx = l1
		by = l2
		bz = l3
		bA = b
		bB = j
		bC = c
		bD = p
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if I == 0 {
		dZ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = dZ + 46674
		hg = m.G18
		hh = *(*int32)(unsafe.Add(a, uint32(hg)))
		hi = m.Env.PyErr_Format(m, hh, dZ+55644, b+128)
		a = m.M
		e = d
		f = b
		g = 1209
		h = c
		i = p
		goto a
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = d0 + 1
bQ:
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if d1 != 0 {
		goto a5
	}
	d2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d2 + 68162
	hj = m.G18
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_Format(m, hk, d2+55644, b+144)
	a = m.M
	d3 = 1209
	d4 = p
	d5 = I
	goto R
a6:
	d9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d9 {
		bw = d
		bx = l1
		by = l2
		bz = l3
		bA = b
		bB = j
		bC = c
		bD = p
		goto x
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ea
	if ea != 0 {
		l = d
		s = l1
		v = l2
		q = l3
		k = b
		r = j
		n = c
		o = p
		goto b
	}
	eb = d
	ec = aN
	ed = p
	goto M
au:
	ep = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= ep {
		eq = ep
		goto av
	}
	e = l
	f = k
	g = 1212
	h = n
	i = o
	goto a
ae:
	aR = l
	aS = k
	aT = eR
	aU = n
	aV = 0
	Y = R
	aW = o
	aX = eS
	goto k
i:
	eN = m.G5
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < eO {
		eQ = eN
		goto bR
	}
	eP = m.G5
	*(*int32)(unsafe.Add(a, uint32(eP))) = eO + 1
	eQ = eP
bR:
	bN = l
	bO = eQ
	bP = k
	a4 = n
	bQ = o
	goto aj
af:
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
	goto i
aw:
	aP = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if aP != 0 {
		goto bS
	}
	eB = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = eB + 46674
	hH = m.G18
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, eB+55644, k+80)
	a = m.M
	e = l
	f = k
	g = 1215
	h = n
	i = o
	goto a
bT:
	aO = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if aO != 0 {
		goto bU
	}
	et = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = et + 46674
	hz = m.G18
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_Format(m, hA, et+55644, k+112)
	a = m.M
	eR = 1213
	eS = 0
	goto ae
ax:
	R = Fn3360(m, v, er)
	a = m.M
	if R != 0 {
		goto bT
	}
	goto ay
bU:
	hC = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[291])))
	hD = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(hD)+72))
	if ev == 0 {
		goto bV
	}
	hE = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, aO, eu)
	a = m.M
	S = hE
bW:
	ew = 1213
	bE = 0
	if S == bE {
		eR = ew
		eS = bE
		goto ae
	}
	hG = m.Env.PyObject_SetItem(m, S, s, R)
	a = m.M
	if hG < 0 {
		aR = l
		aS = k
		aT = ew
		aU = n
		aV = S
		Y = R
		aW = o
		aX = bE
		goto k
	}
	ex = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ex {
		goto ag
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ey
	if ey != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	ez = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ez {
		goto i
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eA
	if eA == 0 {
		eM = R
		goto af
	}
	goto i
bV:
	hF = m.Env.PyObject_GetAttr(m, aO, eu)
	a = m.M
	S = hF
	goto bW
bS:
	hK = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[291])))
	hL = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(hL)+72))
	if eD == 0 {
		goto bX
	}
	hM = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, aP, eC)
	a = m.M
	w = hM
bY:
	eE = 1215
	if w != 0 {
		goto bZ
	}
	e = l
	f = k
	g = eE
	h = n
	i = o
	goto a
bX:
	hN = m.Env.PyObject_GetAttr(m, aP, eC)
	a = m.M
	w = hN
	goto bY
bZ:
	eF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eF {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = eF + 1
b0:
	hO = m.G5
	*(*int32)(unsafe.Add(a, uint32(k)+280)) = hO
	*(*int32)(unsafe.Add(a, uint32(k)+276)) = s
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(k)+272)) = w
	aQ = m.Env.PyObject_VectorcallMethod(m, hQ, k+272, int32(-2147483645), int32(0))
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eG {
		goto A
	}
	bF = eG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		eI = bF
		goto b1
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eH {
		goto A
	}
	eI = eH
b1:
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eJ
	if eJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	if aQ == 0 {
		e = l
		f = k
		g = eE
		h = n
		i = o
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eK {
		goto i
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eL
	if eL != 0 {
		goto i
	}
	eM = aQ
	goto af
}
func Fn4685(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bf, dZ, b, bg, aL, aM, bh, aN, bi, d0, bj, d1, bk, d2, bl, d3 int32
	var bm, ac, d4, aO, d5, aP, bn, aQ, bo, d6, bp, d7, bq, ad, d8, d9 int32
	var ea, ae, eb, af, p, ec, ed, f, v, ee, aR, q, ef, br, I, bs int32
	var ag, bt, eg, J, A, K, bu, eh, ei, c, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, ej, r, bH, ek, el, L, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, aS, em, en, N, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var s, aT, bY, B, bZ, C, b0, k, d, eo, b1, ep, b2, eq, er, e int32
	var es, et, eu, ev, b3, ew, b4, aU, b5, aV, aW, b6, b7, aX, b8, ex int32
	var O, b9, aY, aZ, ca, ey, cb, a0, D, ez, eA, eB, ah, a1, cc, a2 int32
	var cd, eC, ce, a3, cf, eD, cg, P, a4, eE, ai, ch, ci, eF, eG, aj int32
	var cj, ck, cl, cm, cn, co, E, ak, eH, a5, eI, Q, cp, cq, eJ, eK int32
	var eL, cr, R, F, al, cs, ct, cu, l, a6, eM, cv, cw, cx, a7, cy int32
	var S, cz, a8, cA, n, o, a9, cB, cC, eN, eO, T, cD, cE, cF, cG int32
	var cH, cI, am, cJ, cK, cL, cM, cN, cO, cP, G, an, ao, eP, eQ, ap int32
	var cQ, cR, cS, cT, cU, cV, aq, cW, ar, cX, cY, cZ, c0, c1, c2, as int32
	var c3, c4, c5, at, c6, c7, c8, au, c9, da, db, dc, i, eR, ba, eS int32
	var dd, eT, eU, eV, eW, H, eX, eY, U, V, de, df, bb, bc, dg, dh int32
	var t, w, av, aw, di, W, dj, dk, dl, dm, dn, do, ax, X, bd, dp int32
	var dq, g, h, dr, ay, eZ, az, aA, ds, dt, du, dv, Y, dw, dx, u int32
	var j, x, aB, dy, dz, aC, dA, dB, aD, dC, dD, dE, dF, dG, be, Z int32
	var aa, dH, dI, y, z, dJ, dK, aE, dL, dM, aF, dN, dO, aG, dP, dQ int32
	var dR, aH, e0, e1, e2, aI, dS, dT, aJ, dU, dV, aK, dW, dX, dY, ab int32
	var e3, e4 int64
	_, _, _, _ = ea, eG, eQ, e2
	bf = 0
	dZ = m.G0
	b = dZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	bg = m.G1
	e3 = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e3
	e4 = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e4
	if l3 == bf {
		goto V
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aL < 0 {
		goto i
	}
	if aL == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad + 58233
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad + 21592
	d8 = m.G15
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, ad+102398, b)
	a = m.M
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aJ == 0 {
		goto j
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dU {
		goto j
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dV
	if dV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
j:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aK == 0 {
		goto k
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dW {
		goto k
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dX
	if dX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
k:
	dY = m.G1
	Fn4423(m, dY+58226, 1335, dY+2220)
	a = m.M
	ab = 0
g:
	m.G0 = b + 128
	return ab
i:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aI == 0 {
		goto f
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dS {
		goto f
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dT
	if dT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto f
Y:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 58233
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 21592
	e0 = m.G15
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, aH+102398, b+32)
	a = m.M
	goto i
h:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = p
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[306])))
	f = Fn4420(m, ed, p, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	if f != 0 {
		goto aw
	}
	u = 0
	j = p
	x = 1338
b:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aB == 0 {
		goto l
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dy {
		goto l
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dz
	if dz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
l:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aC == 0 {
		goto m
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dA {
		goto m
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dB
	if dB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD == 0 {
		goto n
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dC {
		goto n
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dD
	if dD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	dE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dE {
		goto o
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dF
	if dF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	dG = m.G1
	Fn4423(m, dG+58226, x, dG+2220)
	a = m.M
	be = 0
	if f == be {
		y = u
		z = be
		goto p
	}
	Z = u
	aa = be
Z:
	dH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dH {
		y = Z
		z = aa
		goto p
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dI
	if dI != 0 {
		y = Z
		z = aa
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	y = Z
	z = aa
p:
	if y == 0 {
		goto q
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dJ {
		goto q
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dK
	if dK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
q:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aE == 0 {
		goto r
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dL {
		goto r
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dM
	if dM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
r:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aF == 0 {
		goto s
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dN {
		goto s
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dO
	if dO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
s:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG == 0 {
		ab = z
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dP {
		ab = z
		goto g
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dQ
	if dQ != 0 {
		ab = z
		goto g
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ab = z
	goto g
V:
	if l2 != 2 {
		goto av
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bn = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bn {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bn + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bo {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bo + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aQ
	d6 = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < bp {
		goto az
	}
	d7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d7))) = bp + 1
az:
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	ae = bq
	goto h
W:
	d0 = m.G1
	bj = 0
	d1 = Fn4566(m, l3, l1+l2<<2, b+64, b+88, l2, aL, d0+58233, bj)
	a = m.M
	if d1 < bj {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bk != 0 {
		ac = bk
		goto aA
	}
	d2 = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < bl {
		goto aB
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = bl + 1
aB:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	ac = bm
aA:
	if 1 < uint32(l2) {
		ae = ac
		goto h
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if d4 == 0 {
		dR = l2
		goto Y
	}
	aO = l2 + 1
	if aO == 2 {
		ae = ac
		goto h
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b+88+aO<<2)))
	if d5 == 0 {
		dR = aO
		goto Y
	}
	ae = ac
	goto h
X:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bi {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bi + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	goto W
au:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bh {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bh + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	goto X
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(v)+92))
	aR = ee
aE:
	q = *(*int32)(unsafe.Add(a, uint32(aR)))
	if q == 0 {
		goto aF
	}
	ef = m.G5
	if q != ef {
		goto aG
	}
aF:
	br = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if br != 0 {
		aR = br
		goto aE
	}
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	J = I
	A = I
	K = I
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bu + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	c = m.Env.PyObject_VectorcallMethod(m, ei, b+64, int32(-2147483646), int32(0))
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto aa
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aa:
	if c == 0 {
		goto aJ
	}
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bx
	if K == bx {
		goto t
	}
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		goto t
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	if bz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bA
	if J == bA {
		goto u
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto u
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
u:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bD
	if A == bD {
		goto v
	}
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bE {
		goto v
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bF
	if bF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bG + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ej = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	if r == 0 {
		R = c
		goto ab
	}
	bH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bH {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bH + 1
aL:
	ek = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[309])))
	L = m.Env.PyObject_VectorcallMethod(m, el, b+64, int32(-2147483646), r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto ac
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ
	if bJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ac:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bL {
		goto ad
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bM
	if bM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	if L == 0 {
		R = bK
		goto ab
	}
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bN {
		goto ae
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bO
	if bO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bP + 1
aM:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	N = m.Env.PyObject_VectorcallMethod(m, en, b+64, int32(-2147483647), aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto af
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
	if N == bS {
		dc = aS
		goto ag
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto ah
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bV = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		Z = c
		aa = bV
		goto Z
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW + 1
	Z = c
	aa = bX
	goto Z
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bs + 1
aN:
	ag = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	bt = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bt {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bt + 1
aO:
	eg = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	J = q
	A = eg
	K = ag
	goto aH
a:
	dr = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dr)))
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(dr))) = eZ
	az = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ay == 0 {
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ds {
		goto w
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dt
	if dt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
w:
	if aA == 0 {
		goto x
	}
	du = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < du {
		goto x
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dv
	if dv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
x:
	Y = 0
	if az == Y {
		u = Y
		j = g
		x = h
		goto b
	}
	dw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dw {
		u = Y
		j = g
		x = h
		goto b
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dx
	if dx != 0 {
		u = Y
		j = g
		x = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	u = Y
	j = g
	x = h
	goto b
y:
	eR = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[311])))
	eS = m.G5
	if ba == eS {
		goto aP
	}
	dd = *(*int32)(unsafe.Add(a, uint32(af)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(dd)+84))
	eU = m.G11
	if dd == eU {
		goto ai
	}
	if eT&268435456 == 0 {
		goto ai
	}
aP:
	eV = m.Env.PyNumber_Remainder(m, ba, af)
	a = m.M
	H = eV
aQ:
	if H != 0 {
		goto aR
	}
	g = i
	h = 1343
	goto a
ag:
	u = c
	j = dc
	x = 1347
	goto b
ab:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
	if R == al {
		goto z
	}
	cs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cs {
		goto z
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ct
	if ct != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	cu = *(*int32)(unsafe.Add(a, uint32(F)+92))
	l = *(*int32)(unsafe.Add(a, uint32(cu)))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(cu))) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	if l == a6 {
		goto aS
	}
	eM = m.G5
	if l != eM {
		goto aT
	}
aS:
	cv = 0
	if l == cv {
		goto A
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cw {
		goto A
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cx
	if cx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	cA = 0
	n = cA
	o = cA
	a9 = cv
aU:
	Fn4424(m, F, b+112, b+116, b+120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cB + 1
aV:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cC
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	T = m.Env.PyObject_VectorcallMethod(m, eO, b+64, int32(-2147483647), cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cD {
		goto aj
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	if cE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cF
	if T == cF {
		goto aW
	}
	cG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cG {
		goto ak
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cH
	if cH != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ak:
	cI = *(*int32)(unsafe.Add(a, uint32(F)+92))
	am = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = a9
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cJ
	if am == cJ {
		goto B
	}
	cK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cK {
		goto B
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cL
	if cL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
B:
	if o == 0 {
		goto C
	}
	cM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cM {
		goto C
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cN
	if cN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if n == 0 {
		goto D
	}
	cO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cO {
		goto D
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cP
	if cP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ao == 0 {
		goto al
	}
	eP = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if eP == G {
		goto al
	}
	eQ = m.Env.PyException_SetTraceback(m, ao, G)
	a = m.M
al:
	ap = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = ao
	if ap == 0 {
		goto E
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cQ {
		goto E
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cR
	if cR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
E:
	if an == 0 {
		goto F
	}
	cS = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cS {
		goto F
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cT
	if cT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	if G == 0 {
		goto G
	}
	cU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cU {
		goto G
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cV
	if cV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aq
	u = c
	j = aq
	x = 1345
	goto b
aJ:
	s = *(*int32)(unsafe.Add(a, uint32(v)+88))
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	if s != 0 {
		goto aX
	}
	bY = 0
	k = bY
	d = bY
H:
	eo = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[312])))
	ep = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if b2 == 0 {
		goto aY
	}
	eq = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, f, b1)
	a = m.M
	e = eq
aZ:
	if e != 0 {
		goto a0
	}
	g = 0
	h = 1341
	goto a
aX:
	B = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = B
	bZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bZ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bZ + 1
a1:
	C = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	if C == 0 {
		k = 0
		d = B
		goto H
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b0 {
		k = C
		d = B
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = b0 + 1
	k = C
	d = B
	goto H
aY:
	er = m.Env.PyObject_GetAttr(m, f, b1)
	a = m.M
	e = er
	goto aZ
a0:
	if d == e {
		ai = 1
		goto I
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)+4))
	et = *(*int32)(unsafe.Add(a, uint32(es)+84))
	if -1 < et {
		goto J
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if eu&64 == 0 {
		goto J
	}
	ev = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ev)+84))
	if -1 < b3 {
		goto am
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ew&64 == 0 {
		goto am
	}
	b4 = 1
	if d == e {
		O = b4
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if aU == 0 {
		goto a2
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if 1 <= b5 {
		goto a3
	}
	b9 = 0
a4:
	ai = b9
I:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		goto an
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	if ci != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
an:
	if s == 0 {
		goto ao
	}
	eF = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if eF == k {
		goto ao
	}
	eG = m.Env.PyException_SetTraceback(m, s, k)
	a = m.M
ao:
	aj = *(*int32)(unsafe.Add(a, uint32(v)+88))
	*(*int32)(unsafe.Add(a, uint32(v)+88)) = s
	if aj == 0 {
		goto K
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cj {
		goto K
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ck
	if ck != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	if d == 0 {
		goto L
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto L
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	if k == 0 {
		goto M
	}
	cn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cn {
		goto M
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = co
	if co != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	if ai != 0 {
		goto a5
	}
	g = E
	h = 1340
	goto a
J:
	eE = m.Env.PyErr_GivenExceptionMatches(m, d, e)
	a = m.M
	ai = eE
	goto I
am:
	if b3&67108864 == 0 {
		goto J
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 1 <= aY {
		goto a6
	}
	a4 = 0
ap:
	ai = a4
	goto I
c:
	b9 = O
	goto a4
a2:
	aX = d
a7:
	if aX == 0 {
		goto a8
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aX)+128))
	if b8 != e {
		aX = b8
		goto a7
	}
	O = b4
	goto c
a3:
	aV = aU + 16
	aW = b5 + -1
a9:
	b6 = *(*int32)(unsafe.Add(a, uint32(aV)))
	b7 = base.B2i32(b6 == e)
	if b6 == e {
		O = b7
		goto c
	}
	if aW != 0 {
		aV = aV + 4
		aW = aW + -1
		goto a9
	}
	O = b7
	goto c
a8:
	ex = m.G20
	O = base.B2i32(e == ex)
	goto c
a6:
	aZ = e + 16
	ca = aY
ba:
	ey = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if d == ey {
		goto bb
	}
	cb = ca + -1
	if cb != 0 {
		aZ = aZ + 4
		ca = cb
		goto ba
	}
	a0 = 0
bc:
	D = *(*int32)(unsafe.Add(a, uint32(e+16+a0<<2)))
	ez = *(*int32)(unsafe.Add(a, uint32(D)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+84))
	if -1 < eA {
		goto d
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if eB&64 == 0 {
		goto d
	}
	ah = 1
	if d == D {
		P = ah
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if a1 == 0 {
		goto bd
	}
	cc = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	if cc < 1 {
		goto d
	}
	a2 = a1 + 16
	cd = cc
be:
	eC = *(*int32)(unsafe.Add(a, uint32(a2)))
	if eC == D {
		P = ah
		goto e
	}
	ce = cd + -1
	if ce == 0 {
		goto d
	}
	a2 = a2 + 4
	cd = ce
	goto be
bb:
	a4 = 1
	goto ap
e:
	a4 = P
	goto ap
bf:
	P = 0
	goto e
d:
	cg = a0 + 1
	if cg != aY {
		a0 = cg
		goto bc
	}
	goto bf
bd:
	a3 = d
bg:
	if a3 == 0 {
		goto bh
	}
	cf = *(*int32)(unsafe.Add(a, uint32(a3)+128))
	if cf != D {
		a3 = cf
		goto bg
	}
	P = ah
	goto e
bh:
	eD = m.G20
	if D == eD {
		P = ah
		goto e
	}
	goto d
a5:
	ak = m.G1
	Fn4423(m, ak+58226, 1340, ak+2220)
	a = m.M
	Fn4424(m, v, b+104, b+108, b+124)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[313])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[314])))
	eI = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eH, a5, eI)
	a = m.M
	if Q == 0 {
		goto bi
	}
	cp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cp {
		i = Q
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cp + 1
	i = Q
	goto y
bi:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto aq
	}
	eJ = m.G17
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, cq, eK)
	a = m.M
	if eL != 0 {
		goto bj
	}
	g = E
	h = 1342
	goto a
aq:
	cr = Fn4447(m, a5)
	a = m.M
	if cr != 0 {
		i = cr
		goto y
	}
	g = E
	h = 1342
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
aT:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cy {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cy + 1
bk:
	S = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if S != 0 {
		goto bl
	}
	a8 = 0
ar:
	n = a8
	o = a7
	a9 = l
	goto aU
bl:
	cz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cz {
		a8 = S
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = cz + 1
	a8 = S
	goto ar
aW:
	cW = *(*int32)(unsafe.Add(a, uint32(F)+92))
	ar = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = a9
	if ar == 0 {
		goto N
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cX {
		goto N
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cY
	if cY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
N:
	if o == 0 {
		goto O
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cZ {
		goto O
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c0
	if c0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
O:
	if n == 0 {
		goto P
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c1 {
		goto P
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	as = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if as == 0 {
		goto Q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c3 {
		goto Q
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c4
	if c4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Q:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c5
	at = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if at == c5 {
		goto R
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c6 {
		goto R
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c7
	if c7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
R:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c8
	au = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if au == c8 {
		goto S
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < c9 {
		goto S
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = da
	if da != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
S:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = db
	dc = db
	goto ag
ai:
	eW = m.Env.PyUnicode_Format(m, ba, af)
	a = m.M
	H = eW
	goto aQ
aR:
	eX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eY = m.G28
	if eX == eY {
		goto bm
	}
	t = 0
	w = i
	av = -2147483647
	aw = b + 68
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	di = 0
	W = Fn4448(m, w, aw, av, di)
	a = m.M
	if t == di {
		goto U
	}
	dj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dj {
		goto U
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dk
	if dk != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	dl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dl {
		goto as
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dm
	if dm != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
as:
	dn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dn {
		goto at
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = do
	if do != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	ax = 1342
	X = 0
	if W == X {
		g = X
		h = ax
		goto a
	}
	bd = 0
	Fn4477(m, W, bd, bd, bd)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dp {
		g = X
		h = ax
		goto a
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dq
	if dq != 0 {
		g = X
		h = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	g = X
	h = ax
	goto a
bm:
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	de = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < de {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = de + 1
bn:
	df = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < df {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = df + 1
bo:
	bb = 2
	bc = b + 64
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dg {
		t = V
		w = U
		av = bb
		aw = bc
		goto T
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dh
	if dh != 0 {
		t = V
		w = U
		av = bb
		aw = bc
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	t = V
	w = U
	av = bb
	aw = bc
	goto T
}
func Fn6373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cw, fV, b, fW, bJ, bK, cx, bL, fX, fY, B, a6, fZ, f0, f1, a7 int32
	var cy, j, f2, cz, f3, cA, f4, a8, f5, f6, f7, cB, cC, f8, u, cD int32
	var f9, cE, ga, cF, gb, gc, e, az, cG, cH, cI, c, bM, gd, cJ, ge int32
	var cK, gf, gg, o, a9, cL, gh, gi, cM, cN, ba, cO, gj, cP, cQ, cR int32
	var cS, bN, k, cT, cU, p, gk, gl, cV, ak, gm, bO, cW, bP, cX, cY int32
	var bQ, gn, bR, bS, cZ, c0, gp, gq, gr, c1, c2, c3, c4, c5, d, c6 int32
	var c7, c8, c9, gs, da, gt, db, gu, gv, h, al, gw, dc, gx, gy, gz int32
	var gA, bT, dd, gB, gC, de, gD, df, dg, dh, di, C, dj, gE, gF, bU int32
	var bV, dk, dl, gG, bb, bc, bW, bd, bX, dm, i, dn, do, dp, dq, q int32
	var r, gH, gI, bY, dr, gJ, bZ, b0, ds, gK, dt, gL, b1, gM, b2, du int32
	var gN, b3, gO, gP, b4, dv, b5, dw, dx, b6, dy, dz, gQ, gR, gS, be int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, gT, dJ, gU, dK, gV, gW, D int32
	var dL, dM, bf, gX, gY, dN, dO, aA, gZ, g0, g1, n, dP, dQ, E, dR int32
	var g2, am, dS, dT, an, bg, dU, dV, g3, g4, y, dW, dX, b7, g5, dY int32
	var g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, bh, v, hh, hi, hj int32
	var s, dZ, d0, hk, hl, d1, hm, hn, b8, d2, d3, d4, d5, bi, d6, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, b9, g, ho, hp, aB, aC int32
	var ei, aD, ej, ek, el, hq, hr, hs, ht, hu, em, en, eo, hv, w, ep int32
	var eq, er, hw, ca, F, aE, es, hx, et, eu, hy, hz, hA, bj, ev, ew int32
	var hB, hC, hD, hE, cb, ex, ey, hF, hG, hH, bk, ez, eA, eB, eC, eD int32
	var f, l, eE, eF, eG, eH, cc, hI, eI, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, hR, hS, hT, bl, cd, hU, hV, t, hW, eJ, G, hX, hY, hZ, eK int32
	var eL, eM, z, h0, h1, eN, h2, h3, eO, eP, eQ, eR, eS, H, eT, eU int32
	var eV, eW, h4, ce, h5, cf, eX, eY, bm, eZ, cg, ch, ci, I, aF, aG int32
	var aH, J, aI, e0, e1, bn, aJ, bo, bp, e2, e3, e4, e5, e6, e7, ao int32
	var e8, e9, h6, bq, h7, h8, h9, fa, K, ia, cj, ib, ck, fb, fc, br int32
	var ap, aq, fd, cl, fe, ff, ar, fg, fh, fi, fj, fk, fl, fm, fn, L int32
	var N, O, P, Q, R, S, as, at, au, av, aw, ax, ay, fo, fp, aK int32
	var aL, aM, aN, aO, aP, T, fq, fr, fs, ft, cm, U, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, fu, fv, cn, co, cp, cq, cr, cs, ct, cu, bs, bt int32
	var bu, bv, bw, bx, by, bz, fw, fx, bA, bB, bC, bD, bE, bF, bG, V int32
	var W, fy, fz, fA, fB, aY, aZ, a0, a1, a2, bH, a3, fC, cv, fD, fE int32
	var fF, fG, fH, X, Y, Z, aa, ab, ac, ad, fI, fJ, ae, af, ag, ah int32
	var ai, aj, fK, fL, fM, fN, fO, fP, fQ, fR, x, A, bI, fS, fT, fU int32
	var a4, a5 int32
	var ic int64
	_, _, _, _, _, _, _ = f1, f7, gz, hv, hA, hE, hV
	cw = 0
	fV = m.G0
	b = fV - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cw
	fW = m.G1
	ic = *(*int64)(unsafe.Add(a, uint32(fW)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ic
	if l3 == cw {
		goto K
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bJ < 0 {
		goto d
	}
	if bJ == 0 {
		goto K
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8 + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a8 + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8 + 102944
	f5 = m.G15
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_Format(m, f6, a8+102398, b+80)
	a = m.M
d:
	fU = m.G1
	Fn6320(m, fU+85903, 31, fU+2851)
	a = m.M
	a4 = b
	a5 = 0
g:
	m.G0 = a4 + 192
	return a5
M:
	if u != 0 {
		goto ay
	}
	cD = m.G1
	Fn6320(m, cD+85903, 32, cD+2851)
	a = m.M
	x = b
	A = 0
h:
	bI = *(*int32)(unsafe.Add(a, uint32(x)+140))
	if bI == 0 {
		a4 = x
		a5 = A
		goto g
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fS {
		a4 = x
		a5 = A
		goto g
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fT
	if fT != 0 {
		a4 = x
		a5 = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	a4 = x
	a5 = A
	goto g
az:
	f8 = m.Env.PyObject_GetAttr(m, j, cz)
	a = m.M
	u = f8
	goto M
aA:
	if B == 0 {
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cB {
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cC
	if cC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
o:
	f2 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[316])))
	f3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if cA == 0 {
		goto az
	}
	f4 = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, j, cz)
	a = m.M
	u = f4
	goto M
K:
	if l2 != 1 {
		goto ax
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	cy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cy {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cy + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a7
	j = a7
	goto o
L:
	bL = 0
	fX = m.G1
	fY = Fn6367(m, l3, l1+l2<<2, b+144, bL, b+140, l2, bJ, fX+86199, bL)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if fY < bL {
		goto aA
	}
	if l2 != 0 {
		j = B
		goto o
	}
	if B != 0 {
		j = B
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6 + 86199
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a6 + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6 + 102944
	fZ = m.G15
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, a6+102398, b+112)
	a = m.M
	goto d
aw:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	cx = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cx {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cx + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bK
	goto L
ay:
	f9 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[317])))
	ga = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	if cF == 0 {
		goto aD
	}
	gb = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, u, cE)
	a = m.M
	e = gb
aE:
	if e != 0 {
		goto aF
	}
	az = 0
	as = az
	at = u
	au = 32
	av = az
	aw = az
	ax = az
	ay = az
p:
	fo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fo {
		aK = as
		aL = au
		aM = av
		aN = aw
		aO = ax
		aP = ay
		goto q
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fp
	if fp != 0 {
		aK = as
		aL = au
		aM = av
		aN = aw
		aO = ax
		aP = ay
		goto q
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	aK = as
	aL = au
	aM = av
	aN = aw
	aO = ax
	aP = ay
q:
	T = 0
	if aK == T {
		cn = T
		co = T
		cp = T
		cq = aL
		cr = aM
		cs = aN
		ct = aO
		cu = aP
		goto aG
	}
	U = aK
	aQ = T
	aR = T
	aS = T
	aT = aL
	aU = aM
	aV = aN
	aW = aO
	aX = aP
i:
	fu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fu {
		goto N
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fv
	if fv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	cn = aR
	co = aQ
	cp = aS
	cq = aT
	cr = aU
	cs = aV
	ct = aW
	cu = aX
aG:
	if ct == 0 {
		bA = cn
		bB = co
		bC = b
		bD = cp
		bE = e
		bF = cq
		bG = cr
		V = cs
		W = cu
		goto r
	}
	bs = cn
	bt = co
	bu = cp
	bv = cq
	bw = cr
	bx = cs
	by = ct
	bz = cu
aH:
	fw = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fw {
		bA = bs
		bB = bt
		bC = b
		bD = bu
		bE = e
		bF = bv
		bG = bw
		V = bx
		W = bz
		goto r
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fx
	if fx != 0 {
		bA = bs
		bB = bt
		bC = b
		bD = bu
		bE = e
		bF = bv
		bG = bw
		V = bx
		W = bz
		goto r
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	bA = bs
	bB = bt
	bC = b
	bD = bu
	bE = e
	bF = bv
	bG = bw
	V = bx
	W = bz
r:
	if W == 0 {
		goto s
	}
	fy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fy {
		goto s
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fz
	if fz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	if V == 0 {
		goto t
	}
	fA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fA {
		goto t
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fB
	if fB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	aY = bA
	aZ = bB
	a0 = bC
	a1 = bD
	a2 = bE
	bH = bF
	a3 = bG
u:
	fC = m.G1
	Fn6320(m, fC+85903, bH, fC+2851)
	a = m.M
	cv = 0
	if a2 == cv {
		ae = aY
		af = aZ
		ag = a0
		ah = a1
		ai = cv
		aj = a3
		goto v
	}
	X = aY
	Y = aZ
	Z = a0
	aa = a1
	ab = cv
	ac = a2
	ad = a3
j:
	fI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fI {
		ae = X
		af = Y
		ag = Z
		ah = aa
		ai = ab
		aj = ad
		goto v
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fJ
	if fJ != 0 {
		ae = X
		af = Y
		ag = Z
		ah = aa
		ai = ab
		aj = ad
		goto v
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	ae = X
	af = Y
	ag = Z
	ah = aa
	ai = ab
	aj = ad
v:
	if aj == 0 {
		goto w
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fK {
		goto w
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fL
	if fL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
w:
	if ae == 0 {
		goto x
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fM {
		goto x
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fN
	if fN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
x:
	if ah == 0 {
		goto y
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fO {
		goto y
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fP
	if fP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
y:
	if af == 0 {
		x = ag
		A = ai
		goto h
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fQ {
		x = ag
		A = ai
		goto h
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fR
	if fR != 0 {
		x = ag
		A = ai
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	x = ag
	A = ai
	goto h
aD:
	gc = m.Env.PyObject_GetAttr(m, u, cE)
	a = m.M
	e = gc
	goto aE
O:
	fH = m.G1
	Fn6320(m, fH+85903, fE, fH+2851)
	a = m.M
	X = fD
	Y = fF
	Z = b
	aa = fG
	ab = cI
	ac = e
	ad = c
	goto j
P:
	cm = 0
	U = c
	aQ = fq
	aR = cm
	aS = cm
	aT = 33
	aU = cm
	aV = fr
	aW = fs
	aX = ft
	goto i
aF:
	cG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cG {
		goto Q
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cH
	if cH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Q:
	cI = 0
	c = m.Env.PyList_New(m, cI)
	a = m.M
	if c == 0 {
		bM = 0
		fD = bM
		fE = 33
		fF = bM
		fG = bM
		goto O
	}
	gd = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[318])))
	ge = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(ge)+72))
	if cK == 0 {
		goto aI
	}
	gf = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, j, cJ)
	a = m.M
	o = gf
aJ:
	if o != 0 {
		goto aK
	}
	a9 = 0
	fq = a9
	fr = a9
	fs = a9
	ft = a9
	goto P
aI:
	gg = m.Env.PyObject_GetAttr(m, j, cJ)
	a = m.M
	o = gg
	goto aJ
aK:
	cL = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gh = m.G12
	if cL == gh {
		goto aL
	}
	gi = m.G29
	if cL != gi {
		goto aM
	}
aL:
	cM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cM {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cM + 1
aN:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cN
	bN = cN
	k = o
aO:
	cT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cT {
		goto R
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cU
	if cU != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	p = 0
aP:
	if bN != 0 {
		goto aQ
	}
	gk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gl = m.G12
	cV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if gk != gl {
		goto aR
	}
	if cV <= ak {
		goto k
	}
	gm = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(gm+ak<<2)))
	cW = *(*int32)(unsafe.Add(a, uint32(bO)))
	if cW < 1073741824 {
		cY = cW
		bQ = bO
		goto S
	}
	bR = ak
	bS = bO
T:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bR + 1
	ao = bS
aS:
	if p == 0 {
		goto z
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e8 {
		goto z
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e9
	if e9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	h6 = m.G1
	bq = m.Env.PyObject_Repr(m, ao)
	a = m.M
	if bq != 0 {
		goto aT
	}
	ap = 0
	aq = ao
A:
	fd = *(*int32)(unsafe.Add(a, uint32(aq)))
	if fd <= 1073741823 {
		goto aU
	}
	cl = 0
	L = c
	N = ap
	O = 33
	P = cl
	Q = cl
	R = k
	S = cl
e:
	if N == 0 {
		aK = L
		aL = O
		aM = P
		aN = Q
		aO = R
		aP = S
		goto q
	}
	as = L
	at = N
	au = O
	av = P
	aw = Q
	ax = R
	ay = S
	goto p
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = -1
	ba = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if ba != 0 {
		goto aV
	}
	cO = 0
	cQ = 33
	cR = cO
	cS = cO
aW:
	as = c
	at = o
	au = cQ
	av = 0
	aw = cR
	ax = cS
	ay = 0
	goto p
aV:
	gj = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(gj)+112))
	if cP != 0 {
		bN = cP
		k = ba
		goto aO
	}
	cQ = 33
	cR = 0
	cS = ba
	goto aW
U:
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
	L = fh
	N = fg
	O = fk
	P = fi
	Q = fn
	R = fl
	S = fm
	goto e
aX:
	ap = K
	aq = ao
	goto A
aY:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c9
	gs = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[319])))
	gt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	db = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	if db == c9 {
		goto aZ
	}
	gu = m.T0[db].(func(*base.Module, int32, int32) int32)(m, j, da)
	a = m.M
	h = gu
a0:
	if h != 0 {
		goto a1
	}
	al = 0
	U = d
	aQ = al
	aR = al
	aS = al
	aT = 34
	aU = c
	aV = al
	aW = al
	aX = al
	goto i
a2:
	c7 = 0
	if p != 0 {
		ap = c7
		aq = p
		goto A
	}
	c8 = 0
	fq = c7
	fr = c8
	fs = k
	ft = c8
	goto P
k:
	c1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c1 {
		goto V
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c2
	if c2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	if p == 0 {
		goto B
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c3 {
		goto B
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c4
	if c4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	c5 = 0
	d = m.Env.PyList_New(m, c5)
	a = m.M
	if d != 0 {
		goto aY
	}
	c6 = 0
	aY = c5
	aZ = c6
	a0 = b
	a1 = c6
	a2 = e
	bH = 34
	a3 = c
	goto u
aQ:
	cZ = m.T0[bN].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cZ != 0 {
		ao = cZ
		goto aS
	}
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 == 0 {
		goto k
	}
	gp = m.G30
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = Fn6374(m, c0, gq)
	a = m.M
	if gr == 0 {
		goto a2
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
S:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cY + 1
	gn = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bR = gn
	bS = bQ
	goto T
aR:
	if cV <= ak {
		goto k
	}
	bP = *(*int32)(unsafe.Add(a, uint32(k+16+ak<<2)))
	cX = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cX {
		bR = ak
		bS = bP
		goto T
	}
	cY = cX
	bQ = bP
	goto S
aZ:
	gv = m.Env.PyObject_GetAttr(m, j, da)
	a = m.M
	h = gv
	goto a0
a1:
	gw = m.G5
	if h == gw {
		dc = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = dc + 16104
		gx = m.G4
		gy = *(*int32)(unsafe.Add(a, uint32(gx)))
		gz = m.Env.PyErr_Format(m, gy, dc+102649, b)
		a = m.M
		gA = m.G5
		bT = 0
		as = d
		at = gA
		au = 34
		av = c
		aw = bT
		ax = bT
		ay = bT
		goto p
	}
	dd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gB = m.G9
	gC = m.G1
	if dd == gB {
		goto a3
	}
	de = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[320])))
	gD = m.G33
	if dd != gD {
		goto a4
	}
a3:
	df = m.Env.PyDict_Size(m, h)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(h)))
	if dg <= 1073741823 {
		goto a5
	}
	bW = 1
	bd = h
	bX = df
W:
	if bd != 0 {
		dm = bW
		i = bd
		dn = bX
		goto X
	}
	e5 = 34
	e6 = 0
a6:
	e7 = 0
	L = d
	N = h
	O = e5
	P = c
	Q = e7
	R = e7
	S = e6
	goto e
X:
	do = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < do {
		goto Y
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dp
	if dp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	dq = 0
	q = dq
	r = dq
a7:
	if dm == 0 {
		goto a8
	}
	gH = m.Env.PyDict_Size(m, i)
	a = m.M
	if dn != gH {
		goto a9
	}
	gI = m.Env.PyDict_Next(m, i, b+184, b+144, b+188)
	a = m.M
	if gI == 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b)+144))
	dr = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dr {
		bZ = bY
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dr + 1
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bZ = gJ
ba:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ds = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ds {
		f = bZ
		l = b0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = ds + 1
	gK = *(*int32)(unsafe.Add(a, uint32(b)+188))
	f = bZ
	l = gK
b:
	if q == 0 {
		goto C
	}
	eE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eE {
		goto C
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eF
	if eF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	if r == 0 {
		goto D
	}
	eG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eG {
		goto D
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eH
	if eH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	cc = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hI = m.G11
	if cc != hI {
		goto bb
	}
	eI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eI {
		t = f
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eI + 1
	t = f
Z:
	hW = m.G1
	eJ = 0
	G = m.Env.PyObject_Repr(m, l)
	a = m.M
	if G == eJ {
		goto aa
	}
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[321])))
	hY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hZ = m.G11
	if hY != hZ {
		goto bc
	}
	z = G
bd:
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h1
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = t
	eN = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = z
	h2 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eO = *(*int32)(unsafe.Add(a, uint32(z)+16))
	eP = 25
	eQ = 31
	eR = 2
	eS = 7
	H = Fn6375(m, b+172, 3, h2+h3+1, eO<<(uint(eP)%32)>>(uint(eQ)%32)+int32(uint32(eO)>>(uint(eR)%32))&eS|(eN<<(uint(eP)%32)>>(uint(eQ)%32)+int32(uint32(eN)>>(uint(eR)%32))&eS))
	a = m.M
	if H != 0 {
		goto be
	}
	aF = t
	aG = l
	aH = z
	J = f
	aI = 0
l:
	e0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e0 {
		goto ab
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e1
	if e1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	bn = aF
	aJ = aG
	bo = aH
	bp = aI
bf:
	if aJ == 0 {
		goto ac
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e2 {
		goto ac
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e3
	e4 = 34
	if e3 == 0 {
		fg = bn
		fh = d
		fi = c
		fj = aJ
		fk = e4
		fl = i
		fm = bo
		fn = bp
		goto U
	}
	L = d
	N = bn
	O = e4
	P = c
	Q = bp
	R = i
	S = bo
	goto e
ad:
	dm = 0
	i = C
	dn = 0
	goto X
a4:
	if de == 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h
	di = 0
	C = m.Env.PyObject_VectorcallMethod(m, de, b+144, int32(-2147483647), di)
	a = m.M
	if C != 0 {
		goto bh
	}
	e5 = 34
	e6 = di
	goto a6
a5:
	dh = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = dg + dh
	bW = dh
	bd = h
	bX = df
	goto W
m:
	bW = 0
	bd = bb
	bX = bc
	goto W
bg:
	gG = m.Env.PyObject_GetIter(m, h)
	a = m.M
	bb = gG
	bc = 0
	goto m
bh:
	dj = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gE = m.G29
	if dj == gE {
		goto ad
	}
	gF = m.G12
	if dj == gF {
		goto ad
	}
	bU = m.Env.PyObject_GetIter(m, C)
	a = m.M
	bV = 0
	dk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dk {
		bb = bU
		bc = bV
		goto m
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dl
	if dl != 0 {
		bb = bU
		bc = bV
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bb = bU
	bc = bV
	goto m
c:
	I = 0
	if q == I {
		bn = I
		aJ = r
		bo = I
		bp = I
		goto bf
	}
	aF = I
	aG = r
	aH = I
	J = q
	aI = I
	goto l
E:
	Fn6304(m, w)
	a = m.M
	Fn6304(m, ch)
	a = m.M
	Fn6304(m, ci)
	a = m.M
	Fn6304(m, cg)
	a = m.M
	goto c
ae:
	cg = 0
	ch = F
	ci = aE
	goto E
aa:
	aF = t
	aG = l
	aH = eJ
	J = f
	aI = 0
	goto l
bi:
	eZ = 0
	aF = eZ
	aG = l
	aH = eZ
	J = f
	aI = H
	goto l
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	hU = m.G1
	hV = m.Env.PyErr_Format(m, em, hU+102482, b+64)
	a = m.M
	goto c
n:
	ho = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(ho)+87)))
	if hp&4 == 0 {
		goto bk
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aB != 2 {
		goto bl
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ei {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ei + 1
bm:
	aD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ej = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ej {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ej + 1
bn:
	ek = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ek {
		f = aC
		l = aD
		goto b
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = el
	if el != 0 {
		f = aC
		l = aD
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = aC
	l = aD
	goto b
F:
	dP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dP {
		goto af
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dQ
	if dQ != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
af:
	E = m.Env.PyList_New(m, int32(1))
	a = m.M
	if E != 0 {
		goto bo
	}
	aY = d
	aZ = dL
	a0 = b
	a1 = n
	a2 = e
	bH = 36
	a3 = c
	goto u
a9:
	gZ = m.G1
	g0 = m.G6
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	m.Env.PyErr_SetString(m, g1, gZ+38869)
	a = m.M
	goto c
a:
	dD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dD {
		goto ag
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dE
	if dE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	if q == 0 {
		goto G
	}
	dF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dF {
		goto G
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dG
	if dG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	if r == 0 {
		goto H
	}
	dH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dH {
		goto H
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dI
	if dI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	gT = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[323])))
	gU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(gU)+72))
	if dK == 0 {
		goto bp
	}
	gV = m.T0[dK].(func(*base.Module, int32, int32) int32)(m, j, dJ)
	a = m.M
	D = gV
bq:
	dL = 0
	if D != 0 {
		goto br
	}
	aY = d
	aZ = dL
	a0 = b
	a1 = 0
	a2 = e
	bH = 35
	a3 = c
	goto u
a8:
	dt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gL = m.G29
	if dt != gL {
		goto bs
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	gM = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gM <= b1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b1 + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(i+16+b1<<2)))
	du = *(*int32)(unsafe.Add(a, uint32(b2)))
	if du < 1073741824 {
		b5 = b2
		dw = du
		goto ah
	}
	g = b2
	goto n
bt:
	dx = m.Env.PyIter_Next(m, i)
	a = m.M
	if dx != 0 {
		g = dx
		goto n
	}
	b6 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(b6)+88))
	if dy == 0 {
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	if dz == 0 {
		goto a
	}
	gQ = m.G30
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = Fn6374(m, dz, gR)
	a = m.M
	if gS == 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(b6)+88))
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b6)+88)) = dA
	if be == dA {
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dB {
		goto a
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dC
	if dC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(b5))) = dw + 1
	g = b5
	goto n
bs:
	gN = m.G12
	if dt != gN {
		goto bt
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	gO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gO <= b3 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b3 + 1
	gP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(gP+b3<<2)))
	dv = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741824 <= dv {
		g = b4
		goto n
	}
	b5 = b4
	dw = dv
	goto ah
bp:
	gW = m.Env.PyObject_GetAttr(m, j, dJ)
	a = m.M
	D = gW
	goto bq
br:
	dM = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[324])))
	gX = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[317])))
	gY = m.Env.PyObject_GetOptionalAttr(m, D, gX, b+144)
	a = m.M
	if gY != 0 {
		goto bu
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dN {
		n = bf
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dN + 1
	n = bf
	goto F
bu:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dO != 0 {
		n = dO
		goto F
	}
	aA = 0
	U = D
	aQ = aA
	aR = d
	aS = aA
	aT = 35
	aU = c
	aV = aA
	aW = aA
	aX = aA
	goto i
bo:
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dR {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = dR + 1
bv:
	g2 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(g2))) = n
	am = m.Env.PyNumber_Add(m, E, c)
	a = m.M
	if am == 0 {
		eh = E
		goto ai
	}
	dS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dS {
		goto aj
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dT
	if dT != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aj:
	an = m.Env.PyNumber_Add(m, am, d)
	a = m.M
	if an != 0 {
		goto bw
	}
	bg = 0
	d7 = am
	d8 = bg
	d9 = 36
	ea = bg
	eb = bg
	ec = bg
bx:
	U = d7
	aQ = d8
	aR = d
	aS = n
	aT = d9
	aU = c
	aV = ea
	aW = eb
	aX = ec
	goto i
ai:
	b9 = 0
	bs = d
	bt = b9
	bu = n
	bv = 36
	bw = c
	bx = b9
	by = eh
	bz = b9
	goto aH
by:
	ed = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ed {
		goto ak
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ee
	if ee != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ak:
	ef = *(*int32)(unsafe.Add(a, uint32(s)))
	if ef <= 1073741823 {
		goto bz
	}
	X = d
	Y = y
	Z = b
	aa = n
	ab = bi
	ac = e
	ad = c
	goto j
bw:
	dU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dU {
		goto al
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dV
	if dV != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
al:
	g3 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[325])))
	y = m.Env.PyUnicode_Join(m, g4, an)
	a = m.M
	if y == 0 {
		eh = an
		goto ai
	}
	dW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dW {
		goto am
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dX
	if dX != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
am:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g5 = m.G11
	if b7 != g5 {
		goto bA
	}
	dY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dY {
		v = e
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dY + 1
	v = e
an:
	hh = m.G5
	if y != hh {
		s = y
		goto bB
	}
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[326])))
	s = hj
bB:
	dZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dZ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dZ + 1
bC:
	d0 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = v
	d1 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	hm = *(*int32)(unsafe.Add(a, uint32(v)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b8 = 2
	d2 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	d3 = 25
	d4 = 31
	d5 = 7
	bi = Fn6375(m, b+144, 4, hm+hn+b8, d2<<(uint(d3)%32)>>(uint(d4)%32)+int32(uint32(d2)>>(uint(b8)%32))&d5|(d1<<(uint(d3)%32)>>(uint(d4)%32)+int32(uint32(d1)>>(uint(b8)%32))&d5))
	a = m.M
	if bi != 0 {
		goto by
	}
	d6 = 0
	d7 = v
	d8 = y
	d9 = 37
	ea = d6
	eb = s
	ec = d6
	goto bx
bA:
	g6 = m.G25
	if b7 != g6 {
		goto bD
	}
	g7 = m.G25
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+44))
	g9 = m.T0[g8].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bh = g9
ao:
	if bh != 0 {
		v = bh
		goto an
	}
	fD = d
	fE = 37
	fF = y
	fG = n
	goto O
bD:
	ha = m.G22
	if b7 == ha {
		hb = m.G22
		hc = *(*int32)(unsafe.Add(a, uint32(hb)+44))
		hd = m.T0[hc].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bh = hd
		goto ao
	}
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[321])))
	hg = m.Env.PyObject_Format(m, e, hf)
	a = m.M
	bh = hg
	goto ao
bz:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eg
	if eg != 0 {
		X = d
		Y = y
		Z = b
		aa = n
		ab = bi
		ac = e
		ad = c
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	X = d
	Y = y
	Z = b
	aa = n
	ab = bi
	ac = e
	ad = c
	goto j
bk:
	w = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if w != 0 {
		goto bE
	}
	ep = 0
	cg = g
	ch = ep
	ci = ep
	goto E
bl:
	if aB < 0 {
		goto c
	}
	hq = m.G5
	if g == hq {
		hr = m.G1
		hs = m.G15
		ht = *(*int32)(unsafe.Add(a, uint32(hs)))
		m.Env.PyErr_SetString(m, ht, hr+59857)
		a = m.M
		goto c
	}
	hu = m.G35
	em = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1 < uint32(aB) {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	en = m.G1
	if aB == 1 {
		goto bF
	}
	eo = 21592
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = en + eo
	hv = m.Env.PyErr_Format(m, em, en+44210, b+48)
	a = m.M
	goto c
bF:
	eo = 102944
	goto bG
bE:
	eq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eq {
		goto ap
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = er
	if er != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ap:
	hw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(hw)+112))
	F = m.T0[ca].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if F != 0 {
		goto bH
	}
	es = 0
bI:
	hx = Fn6376(m)
	a = m.M
	if hx != 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = es
	et = m.G1
	if F != 0 {
		goto bK
	}
	eu = 21592
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = et + eu
	hy = m.G35
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = m.Env.PyErr_Format(m, hz, et+44210, b+16)
	a = m.M
bJ:
	cg = 0
	ch = F
	ci = 0
	goto E
bM:
	bj = m.T0[ca].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if bj == 0 {
		goto bN
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ev {
		goto aq
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ew
	if ew != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	hB = m.G1
	hC = m.G35
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_Format(m, hD, hB+102482, b+32)
	a = m.M
	goto ae
bH:
	aE = m.T0[ca].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if aE != 0 {
		goto bM
	}
	es = 1
	goto bI
bK:
	eu = 102944
	goto bL
bN:
	cb = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(cb)+88))
	if ex == 0 {
		goto f
	}
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	if ey == 0 {
		goto f
	}
	hF = m.G30
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = Fn6374(m, ey, hG)
	a = m.M
	if hH == 0 {
		goto ae
	}
	bk = *(*int32)(unsafe.Add(a, uint32(cb)+88))
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(cb)+88)) = ez
	if bk == ez {
		goto f
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eA {
		goto f
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eB
	if eB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
f:
	eC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eC {
		f = F
		l = aE
		goto b
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eD
	if eD != 0 {
		f = F
		l = aE
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	f = F
	l = aE
	goto b
bb:
	hJ = m.G25
	if cc != hJ {
		goto bO
	}
	hK = m.G25
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+44))
	hM = m.T0[hL].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	bl = hM
ar:
	if bl != 0 {
		t = bl
		goto Z
	}
	cd = 0
	aF = cd
	aG = l
	aH = cd
	J = f
	aI = cd
	goto l
bO:
	hN = m.G22
	if cc == hN {
		hO = m.G22
		hP = *(*int32)(unsafe.Add(a, uint32(hO)+44))
		hQ = m.T0[hP].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		bl = hQ
		goto ar
	}
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[321])))
	hT = m.Env.PyObject_Format(m, f, hS)
	a = m.M
	bl = hT
	goto ar
bc:
	eK = m.Env.PyObject_Format(m, G, hX)
	a = m.M
	eL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eL {
		goto as
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eM
	if eM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
as:
	if eK == 0 {
		goto aa
	}
	z = eK
	goto bd
be:
	eT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eT {
		goto at
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eU
	if eU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
at:
	eV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eV {
		goto au
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eW
	if eW != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
au:
	h4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h4 <= ce {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ce + 1
	h5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(h5+ce<<2))) = H
	bm = 0
I:
	if bm == 0 {
		q = f
		r = l
		goto a7
	}
	goto bi
bP:
	cf = m.Env.PyList_Append(m, d, H)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eX {
		bm = cf
		goto I
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eY
	if eY != 0 {
		bm = cf
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	bm = cf
	goto I
ac:
	L = d
	N = bn
	O = 34
	P = c
	Q = bp
	R = i
	S = bo
	goto e
aT:
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[321])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	h9 = m.G11
	if h8 == h9 {
		K = bq
		goto av
	}
	fa = Fn6377(m, bq, h7)
	a = m.M
	if fa != 0 {
		K = fa
		goto av
	}
	ap = 0
	aq = ao
	goto A
av:
	ia = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ia <= cj {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cj + 1
	ib = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ib+cj<<2))) = K
	br = 0
J:
	if br == 0 {
		p = ao
		goto aP
	}
	goto aX
bQ:
	ck = m.Env.PyList_Append(m, c, K)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fb {
		br = ck
		goto J
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fc
	if fc != 0 {
		br = ck
		goto J
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	br = ck
	goto J
aU:
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fe
	ff = 33
	ar = 0
	if fe != 0 {
		L = c
		N = ap
		O = ff
		P = ar
		Q = ar
		R = k
		S = ar
		goto e
	}
	fg = ap
	fh = c
	fi = ar
	fj = aq
	fk = ff
	fl = k
	fm = ar
	fn = ar
	goto U
}
func Fn9238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e7, b, bZ, e8, bF, bG, b0, bH, b1, e9, fa, b2, fb, b3, fc, b4 int32
	var bI, fd, bb, fe, ff, fg, bc, b5, b6, bd, b7, bJ, bK, b8, fh, b9 int32
	var fi, ca, Y, aB, cb, fj, fk, be, E, aC, fl, cc, cd, ce, fm, fn int32
	var fo, bf, cf, cg, ch, fp, ci, fq, cj, fr, p, bL, fs, ft, e, G int32
	var fu, bM, ck, fv, fw, r, cl, cm, fx, fy, fz, cn, aF, T, fA, fB int32
	var d, co, cp, cq, cr, U, cs, ct, fC, fD, fE, cu, aG, V, fF, fG int32
	var f, cv, cw, cx, cy, Z, cz, cA, fH, fI, cB, g, cC, cD, aH, aI int32
	var cE, cF, k, i, l, cG, cH, W, C, cI, cJ, fJ, fK, c, cK, cL int32
	var cM, cN, fL, fM, fN, fO, cO, cP, cQ, fP, fQ, h, cR, cS, cT, cU int32
	var fR, fS, fT, fU, cV, cW, cX, fV, cY, fW, cZ, fX, fY, H, fZ, c0 int32
	var f0, c1, bN, f1, f2, c2, f3, f4, f5, f6, bO, c3, n, c4, c5, c6 int32
	var f7, f8, c7, c8, bg, c9, f9, da, bP, db, dc, aJ, ga, gb, gc, gd int32
	var dd, de, df, ge, gf, gg, bh, dg, bQ, dh, bR, di, dj, aK, aL, dk int32
	var dl, s, dm, dn, gh, bS, X, aM, gi, gj, do, dp, dq, dr, ds, D int32
	var F, dt, du, dv, dw, dx, gk, gl, j, dy, dz, dA, dB, dC, gm, gn int32
	var gp, gq, dD, dE, gr, gs, o, dF, dG, dH, dI, gt, gu, gv, gw, dJ int32
	var dK, dL, dM, gx, gy, aD, dN, dO, gz, gA, gB, dP, dQ, dR, dS, dT int32
	var dU, dV, gC, gD, bi, dW, dX, dY, dZ, q, aE, gE, bT, aa, gF, d0 int32
	var bU, d1, bV, d2, gG, ab, ac, ad, d3, gH, bW, gI, aN, d4, d5, gJ int32
	var gK, gL, d6, ae, d7, d8, d9, ea, gM, gN, gO, gP, eb, ec, ed, gQ int32
	var bX, bj, ee, bk, ef, eg, eh, ei, ej, ek, bl, bm, gR, gS, gT, bn int32
	var el, em, en, bo, gU, eo, ep, eq, er, es, et, eu, gV, ev, ew, gW int32
	var gX, gY, bY, I, J, K, L, N, O, P, Q, R, S, ex, ey, bp int32
	var bq, br, aO, ez, eA, eB, bs, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var eC, eD, af, ag, ah, ai, aj, ak, al, am, an, eE, eF, t, u, v int32
	var w, x, y, z, A, B, aP, aQ, aR, aS, aT, aU, aV, aW, aX, ao int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az, eG, aY, aZ, bC, aA int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, bD int32
	var e3, e4, bE, e5, e6, a9, ba int32
	var gZ int64
	_, _, _, _, _, _ = fg, fl, fo, gd, gg, gY
	e7 = m.G0
	b = e7 - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	bZ = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e8
	gZ = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gZ
	if l3 == 0 {
		goto M
	}
	bF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bF < 0 {
		goto l
	}
	if bF == 0 {
		goto M
	}
	switch l2 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto aD
	default:
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 45403
	fl = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aF
	}
	cc = aC + 4913
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	if l2 < 1 {
		goto aH
	}
	cd = 2
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cd
	if l2 < 1 {
		goto aJ
	}
	ce = aC + 21592
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ce
	fm = m.G15
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, aC+102398, b)
	a = m.M
d:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bf == 0 {
		goto m
	}
	cf = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cf {
		goto m
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = cg
	if cg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
m:
	ch = m.G1
	Fn9135(m, ch+45393, 428, ch+2760)
	a = m.M
	a9 = b
	ba = 0
e:
	m.G0 = a9 + 144
	return ba
P:
	if a0 == 0 {
		goto n
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eH {
		goto n
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eI
	if eI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
n:
	if a8 == 0 {
		goto o
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eJ {
		goto o
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eK
	if eK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
o:
	if a1 == 0 {
		goto p
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eL {
		goto p
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eM
	if eM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
p:
	if a7 == 0 {
		goto q
	}
	eN = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eN {
		goto q
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eO
	if eO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
q:
	if a6 == 0 {
		goto r
	}
	eP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eP {
		goto r
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eQ
	if eQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
r:
	if aY == 0 {
		goto s
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eR {
		goto s
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eS
	if eS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
s:
	if aZ == 0 {
		goto t
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eT {
		goto t
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eU
	if eU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
t:
	if a5 == 0 {
		goto u
	}
	eV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eV {
		goto u
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eW
	if eW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
u:
	if a4 == 0 {
		goto v
	}
	eX = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eX {
		goto v
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eY
	if eY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
v:
	if a3 == 0 {
		goto w
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eZ {
		goto w
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = e0
	if e0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
w:
	e1 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < e1 {
		goto Q
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = e2
	if e2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
Q:
	bD = *(*int32)(unsafe.Add(a, uint32(aA)+112))
	if bD == 0 {
		goto x
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < e3 {
		goto x
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = e4
	if e4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
x:
	bE = *(*int32)(unsafe.Add(a, uint32(aA)+116))
	if bE == 0 {
		a9 = aA
		ba = a2
		goto e
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < e5 {
		a9 = aA
		ba = a2
		goto e
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = e6
	if e6 != 0 {
		a9 = aA
		ba = a2
		goto e
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	a9 = aA
	ba = a2
	goto e
b:
	eG = m.G1
	Fn9135(m, eG+45393, au, eG+2760)
	a = m.M
	aY = ao
	aZ = ap
	bC = aq
	aA = b
	a0 = ar
	a1 = as
	a2 = 0
	a3 = at
	a4 = av
	a5 = aw
	a6 = ax
	a7 = ay
	a8 = az
	goto P
f:
	bL = 0
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[331])))
	e = Fn9120(m, ft, bL, bL)
	a = m.M
	if e != 0 {
		goto aL
	}
	G = 0
	ao = G
	ap = G
	aq = p
	ar = G
	as = G
	at = bL
	au = 437
	av = G
	aw = G
	ax = G
	ay = G
	az = G
	goto b
aM:
	fp = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < ci {
		p = be
		goto f
	}
	fq = m.G5
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = cj
	if cj != 0 {
		p = be
		goto f
	}
	fr = m.G5
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
	p = be
	goto f
g:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cb {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb + 1
aN:
	fj = m.G5
	if Y != fj {
		p = Y
		goto f
	}
	fk = m.G5
	be = m.Env.PyDict_New(m)
	a = m.M
	if be != 0 {
		goto aM
	}
	E = 0
	ao = E
	ap = E
	aq = fk
	ar = E
	as = E
	at = E
	au = 436
	av = E
	aw = E
	ax = E
	ay = E
	az = E
	goto b
M:
	switch l2 + -1 {
	case 0:
		bJ = 0
		goto R
	case 1:
		goto aO
	default:
		goto aE
	}
l:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bc == 0 {
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < b5 {
		goto d
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = b6
	if b6 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto d
N:
	e9 = m.G1
	fa = Fn9191(m, l3, l1+l2<<2, b+128, b+112, l2, bF, e9+45403)
	a = m.M
	if fa < 0 {
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b2 != 0 {
		bI = b2
		goto aP
	}
	fb = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < b3 {
		goto aQ
	}
	fc = m.G5
	*(*int32)(unsafe.Add(a, uint32(fc))) = b3 + 1
aQ:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b4
	bI = b4
aP:
	if l2 != 0 {
		Y = bI
		goto g
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if fd != 0 {
		Y = bI
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb + 45403
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb + 102944
	fe = m.G15
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, bb+102398, b+80)
	a = m.M
	goto l
O:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < b1 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = b1 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bH
	goto N
aD:
	bG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < b0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = b0 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bG
	goto O
R:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < b8 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = b8 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bK
	if bJ != 0 {
		Y = bJ
		goto g
	}
	fh = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < b9 {
		goto aU
	}
	fi = m.G5
	*(*int32)(unsafe.Add(a, uint32(fi))) = b9 + 1
aU:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ca
	Y = ca
	goto g
aO:
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < b7 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = b7 + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	bJ = bd
	goto R
aF:
	cc = aC + 5666
	goto aG
aH:
	cd = 1
	goto aI
aJ:
	ce = aC + 102944
	goto aK
aL:
	fu = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[332])))
	ck = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ck {
		r = bM
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = ck + 1
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[332])))
	r = fw
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cl + 1
aX:
	cm = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	fz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aF = Fn9129(m, b+128, 3, fz+17, cn<<25>>31+int32(uint32(cn)>>2)&7)
	a = m.M
	if aF != 0 {
		goto aY
	}
	T = 0
	I = T
	J = T
	K = T
	L = T
	N = 439
	O = T
	P = T
	Q = T
	R = T
	S = e
c:
	ex = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ex {
		t = I
		u = J
		v = K
		w = L
		x = N
		y = O
		z = P
		A = Q
		B = R
		goto a
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ey
	if ey != 0 {
		t = I
		u = J
		v = K
		w = L
		x = N
		y = O
		z = P
		A = Q
		B = R
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	t = I
	u = J
	v = K
	w = L
	x = N
	y = O
	z = P
	A = Q
	B = R
a:
	aP = t
	aQ = u
	aR = v
	aS = w
	aT = x
	aU = y
	aV = z
	aW = A
	aX = B
h:
	ao = aQ
	ap = aP
	aq = p
	ar = e
	as = aR
	at = aS
	au = aT
	av = aU
	aw = aV
	ax = aW
	ay = aX
	az = r
	goto b
S:
	t = h
	u = c
	v = d
	w = i
	x = 449
	y = k
	z = l
	A = g
	B = f
	goto a
i:
	if an == 0 {
		t = af
		u = ag
		v = d
		w = ah
		x = ai
		y = aj
		z = ak
		A = al
		B = am
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eE {
		t = af
		u = ag
		v = d
		w = ah
		x = ai
		y = aj
		z = ak
		A = al
		B = am
		goto a
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eF
	if eF != 0 {
		t = af
		u = ag
		v = d
		w = ah
		x = ai
		y = aj
		z = ak
		A = al
		B = am
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	t = af
	u = ag
	v = d
	w = ah
	x = ai
	y = aj
	z = ak
	A = al
	B = am
	goto a
T:
	eC = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < eC {
		af = bs
		ag = bu
		ah = bv
		ai = bw
		aj = bx
		ak = by
		al = bz
		am = bA
		an = bB
		goto i
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = eD
	if eD != 0 {
		af = bs
		ag = bu
		ah = bv
		ai = bw
		aj = bx
		ak = by
		al = bz
		am = bA
		an = bB
		goto i
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	af = bs
	ag = bu
	ah = bv
	ai = bw
	aj = bx
	ak = by
	al = bz
	am = bA
	an = bB
	goto i
y:
	ez = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ez {
		goto U
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eA
	if eA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
U:
	eB = 449
	if bq == 0 {
		af = h
		ag = c
		ah = i
		ai = eB
		aj = k
		ak = l
		al = g
		am = f
		an = br
		goto i
	}
	bs = h
	bt = bq
	bu = c
	bv = i
	bw = eB
	bx = k
	by = l
	bz = g
	bA = f
	bB = br
	goto T
j:
	bq = 0
	br = bp
	aO = H
	goto y
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aF
	fA = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	d = m.Env.PyObject_VectorcallMethod(m, fB, b+120, int32(-2147483646), int32(0))
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < co {
		goto V
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cp
	if cp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	cq = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cq {
		goto W
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cr
	if cr != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
W:
	if d == 0 {
		U = 0
		ao = U
		ap = U
		aq = p
		ar = e
		as = U
		at = U
		au = 439
		av = U
		aw = U
		ax = U
		ay = U
		az = r
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cs + 1
aZ:
	ct = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	fE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aG = Fn9129(m, b+128, 3, fE+21, cu<<25>>31+int32(uint32(cu)>>2)&7)
	a = m.M
	if aG == 0 {
		V = 0
		bs = V
		bt = e
		bu = V
		bv = V
		bw = 440
		bx = V
		by = V
		bz = V
		bA = V
		bB = V
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aG
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	f = m.Env.PyObject_VectorcallMethod(m, fG, b+120, int32(-2147483646), int32(0))
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cv {
		goto X
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cw
	if cw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	cx = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cx {
		goto Y
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cy
	if cy != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
Y:
	if f == 0 {
		Z = 0
		ao = Z
		ap = Z
		aq = p
		ar = e
		as = d
		at = Z
		au = 440
		av = Z
		aw = Z
		ax = Z
		ay = Z
		az = r
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cz + 1
a0:
	cA = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	cB = 0
	g = m.Env.PyObject_VectorcallMethod(m, fI, b+120, int32(-2147483646), cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cC {
		goto Z
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cD
	if cD != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	if g == 0 {
		aH = 0
		ao = aH
		ap = aH
		aq = p
		ar = e
		as = d
		at = cB
		au = 441
		av = aH
		aw = aH
		ax = aH
		ay = f
		az = r
		goto b
	}
	aI = 0
	cE = aI
	cF = aI
	k = aI
	i = aI
	l = aI
a1:
	cG = cE
	cH = cF
a2:
	W = cH
	C = cG
z:
	cI = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cI {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cI + 1
a3:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cJ
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	c = m.Env.PyObject_VectorcallMethod(m, fK, b+120, int32(-2147483647), cJ)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cK {
		goto aa
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cL
	if cL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aa:
	if c != 0 {
		goto a4
	}
	ao = W
	ap = C
	aq = p
	ar = e
	as = d
	at = i
	au = 444
	av = k
	aw = l
	ax = g
	ay = f
	az = r
	goto b
ab:
	et = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < et {
		goto ac
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eu
	if eu != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	gV = Fn9212(m)
	a = m.M
	if gV != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = es
	ev = m.G1
	if X != 0 {
		goto a6
	}
	ew = 21592
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ev + ew
	gW = m.G35
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_Format(m, gX, ev+44210, b+64)
	a = m.M
a5:
	bY = 0
	if X == bY {
		goto S
	}
	bq = bY
	br = bY
	aO = X
	goto y
ad:
	t = h
	u = c
	v = d
	w = eq
	x = er
	y = D
	z = F
	A = g
	B = f
	goto a
ae:
	t = h
	u = c
	v = d
	w = j
	x = eo
	y = ep
	z = F
	A = g
	B = f
	goto a
a8:
	Fn9201(m, aE, ac, ab, ad)
	a = m.M
	eo = bm
	ep = q
	goto ae
a9:
	dS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dS {
		goto af
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dT
	if dT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	if dR != 0 {
		goto ba
	}
	q = D
A:
	aE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gE = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	bT = gE
bb:
	aa = *(*int32)(unsafe.Add(a, uint32(bT)))
	if aa == 0 {
		goto bc
	}
	gF = m.G5
	if aa != gF {
		goto bd
	}
bc:
	d0 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if d0 != 0 {
		bT = d0
		goto bb
	}
	bU = 0
	ab = bU
	ac = bU
	ad = bU
be:
	d3 = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[340])))
	bW = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[341])))
	gI = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, gH, bW, gI)
	a = m.M
	if aN == 0 {
		goto bf
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d4 {
		ae = aN
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = d4 + 1
	ae = aN
ag:
	d7 = m.Env.PySequence_Contains(m, ae, F)
	a = m.M
	if 0 <= d7 {
		goto bg
	}
	bl = ae
	bm = 453
B:
	Fn9112(m, bl)
	a = m.M
	gR = m.G35
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = Fn9198(m, aE, gS)
	a = m.M
	if gT == 0 {
		goto a8
	}
	bn = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	el = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+88)) = el
	if bn == el {
		goto C
	}
	em = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < em {
		goto C
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = en
	if en != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
C:
	Fn9201(m, aE, ac, ab, ad)
	a = m.M
	bo = q
bh:
	gU = m.Env.PyObject_SetItem(m, p, F, bo)
	a = m.M
	if 0 <= gU {
		cE = h
		cF = c
		k = bo
		i = j
		l = F
		goto a1
	}
	eo = 458
	ep = bo
	goto ae
ah:
	goto a9
bi:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	cG = o
	cH = c
	goto a2
a4:
	if W == 0 {
		goto D
	}
	cM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cM {
		goto D
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cN
	if cN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
D:
	fL = m.G23
	if c == fL {
		goto ai
	}
	fM = m.G24
	if c == fM {
		goto ai
	}
	fN = m.G5
	if c != fN {
		goto bj
	}
ai:
	fO = m.G23
	cP = base.B2i32(c == fO)
bk:
	if cP == 0 {
		goto bl
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cQ {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	h = m.Env.PyObject_VectorcallMethod(m, fQ, b+120, int32(-2147483646), int32(0))
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		goto aj
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cS
	if cS != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aj:
	if h != 0 {
		goto bn
	}
	aP = C
	aQ = c
	aR = d
	aS = i
	aT = 447
	aU = k
	aV = l
	aW = g
	aX = f
	goto h
bj:
	cO = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= cO {
		cP = cO
		goto bk
	}
	aP = C
	aQ = c
	aR = d
	aS = i
	aT = 445
	aU = k
	aV = l
	aW = g
	aX = f
	goto h
ak:
	if cX == 0 {
		goto bo
	}
	fV = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[343])))
	fW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cZ == 0 {
		goto bp
	}
	fX = m.T0[cZ].(func(*base.Module, int32, int32) int32)(m, h, cY)
	a = m.M
	H = fX
bq:
	if H == 0 {
		goto S
	}
	fZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[344])))
	f0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(f0)+64))
	if c1 == 0 {
		goto br
	}
	bN = 0
	f1 = m.G1
	f2 = m.Env.Py_EnterRecursiveCall(m, f1+10679)
	a = m.M
	if f2 != 0 {
		bp = bN
		goto j
	}
	c2 = m.T0[c1].(func(*base.Module, int32, int32, int32) int32)(m, H, c0, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c2 != 0 {
		n = c2
		goto al
	}
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 != 0 {
		bp = bN
		goto j
	}
	f4 = m.G1
	f5 = m.G16
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	m.Env.PyErr_SetString(m, f6, f4+42561)
	a = m.M
	bp = bN
	goto j
bl:
	cW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cW {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cW + 1
bs:
	aY = c
	aZ = C
	bC = p
	aA = b
	a0 = e
	a1 = d
	a2 = p
	a3 = i
	a4 = k
	a5 = l
	a6 = g
	a7 = f
	a8 = r
	goto P
bn:
	if C == 0 {
		goto E
	}
	cT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cT {
		goto E
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cU
	if cU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	fR = m.G23
	if h == fR {
		goto am
	}
	fS = m.G24
	if h == fS {
		goto am
	}
	fT = m.G5
	if h != fT {
		goto bt
	}
am:
	fU = m.G23
	cX = base.B2i32(h == fU)
	goto ak
bt:
	cV = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= cV {
		cX = cV
		goto ak
	}
	t = h
	u = c
	v = d
	w = i
	x = 448
	y = k
	z = l
	A = g
	B = f
	goto a
bo:
	dE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dE {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dE + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	o = m.Env.PyObject_VectorcallMethod(m, gs, b+120, int32(-2147483646), int32(0))
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dF {
		goto an
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dG
	if dG != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	if o != 0 {
		goto bv
	}
	t = h
	u = c
	v = d
	w = i
	x = 460
	y = k
	z = l
	A = g
	B = f
	goto a
bp:
	fY = m.Env.PyObject_GetAttr(m, h, cY)
	a = m.M
	H = fY
	goto bq
al:
	c4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c4 {
		goto ao
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c5
	if c5 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ao:
	c6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f7 = m.G29
	if c6 == f7 {
		goto bw
	}
	f8 = m.G12
	if c6 != f8 {
		goto bx
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if c7 != 2 {
		aJ = c7
		goto ap
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c9 {
		da = c8
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c9 + 1
	f9 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	da = f9
by:
	bP = *(*int32)(unsafe.Add(a, uint32(da)+4))
	db = *(*int32)(unsafe.Add(a, uint32(bP)))
	if db <= 1073741823 {
		bR = bP
		di = db
		dj = bg
		goto aq
	}
	aK = bP
	aL = bg
ar:
	dk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dk {
		D = aK
		F = aL
		goto k
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dl
	if dl == 0 {
		dq = aK
		dr = n
		ds = aL
		goto as
	}
	D = aK
	F = aL
k:
	if l == 0 {
		goto F
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dt {
		goto F
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = du
	if du != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	if k == 0 {
		goto G
	}
	dv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dv {
		goto G
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dw
	if dw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	dx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dx {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dx + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = D
	gk = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	j = m.Env.PyObject_VectorcallMethod(m, gl, b+120, int32(-2147483646), int32(0))
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dy {
		goto at
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dz
	if dz != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
at:
	if j != 0 {
		goto bA
	}
	eq = i
	er = 450
	goto ad
br:
	bO = 0
	c3 = m.Env.PyObject_Call(m, H, c0, bO)
	a = m.M
	if c3 == bO {
		bp = bO
		goto j
	}
	n = c3
	goto al
as:
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	D = dq
	F = ds
	goto k
bx:
	s = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if s != 0 {
		goto bB
	}
	I = h
	J = c
	K = d
	L = i
	N = 449
	O = k
	P = l
	Q = g
	R = f
	S = n
	goto c
aq:
	*(*int32)(unsafe.Add(a, uint32(bR))) = di + 1
	aK = bR
	aL = dj
	goto ar
bC:
	bh = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dg {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dg + 1
bD:
	bQ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741824 <= dh {
		aK = bQ
		aL = bh
		goto ar
	}
	bR = bQ
	di = dh
	dj = bh
	goto aq
ap:
	if aJ < 3 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	ga = m.G1
	gb = m.G35
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, ga+102482, b+32)
	a = m.M
	I = h
	J = c
	K = d
	L = i
	N = 449
	O = k
	P = l
	Q = g
	R = f
	S = n
	goto c
bw:
	dc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dc == 2 {
		goto bC
	}
	aJ = dc
	goto ap
bE:
	dd = 449
	if aJ < 0 {
		I = h
		J = c
		K = d
		L = i
		N = dd
		O = k
		P = l
		Q = g
		R = f
		S = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aJ
	de = m.G1
	if aJ == 1 {
		goto bF
	}
	df = 21592
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = de + df
	ge = m.G35
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_Format(m, gf, de+44210, b+48)
	a = m.M
	I = h
	J = c
	K = d
	L = i
	N = dd
	O = k
	P = l
	Q = g
	R = f
	S = n
	goto c
bF:
	df = 102944
	goto bG
bB:
	dm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dm {
		goto au
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dn
	if dn != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	gh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(gh)+112))
	X = m.T0[bS].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if X == 0 {
		es = 0
		goto ab
	}
	aM = m.T0[bS].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aM == 0 {
		es = 1
		goto ab
	}
	gi = m.T0[bS].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	gj = Fn9215(m, gi, 2)
	a = m.M
	if gj < 0 {
		bq = aM
		br = s
		aO = X
		goto y
	}
	do = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < do {
		D = aM
		F = X
		goto k
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dp
	if dp != 0 {
		D = aM
		F = X
		goto k
	}
	dq = aM
	dr = s
	ds = X
	goto as
bA:
	dA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dA {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dA + 1
bH:
	if i == 0 {
		goto H
	}
	dB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dB {
		goto H
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dC
	if dC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	gm = m.G23
	if j == gm {
		goto av
	}
	gn = m.G24
	if j == gn {
		goto av
	}
	gp = m.G5
	if j != gp {
		goto bI
	}
av:
	gq = m.G23
	dR = base.B2i32(j == gq)
	goto ah
bI:
	dD = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= dD {
		dR = dD
		goto ah
	}
	I = h
	J = c
	K = d
	L = j
	N = 450
	O = D
	P = F
	Q = g
	R = f
	S = j
	goto c
bv:
	dH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dH {
		goto aw
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dI
	if dI != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aw:
	gt = m.G23
	if o == gt {
		goto ax
	}
	gu = m.G24
	if o == gu {
		goto ax
	}
	gv = m.G5
	if o != gv {
		goto bJ
	}
ax:
	gw = m.G23
	dK = base.B2i32(o == gw)
bK:
	if dK == 0 {
		W = c
		C = o
		goto z
	}
	dL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dL {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = dL + 1
bL:
	dM = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	aD = m.Env.PyObject_VectorcallMethod(m, gy, b+120, int32(-2147483646), int32(0))
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dN {
		goto ay
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dO
	if dO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ay:
	if aD != 0 {
		goto bM
	}
	aP = o
	aQ = c
	aR = d
	aS = i
	aT = 462
	aU = k
	aV = l
	aW = g
	aX = f
	goto h
bJ:
	dJ = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= dJ {
		dK = dJ
		goto bK
	}
	aP = o
	aQ = c
	aR = d
	aS = i
	aT = 461
	aU = k
	aV = l
	aW = g
	aX = f
	goto h
bM:
	gz = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[347])))
	gB = m.Env.PyObject_SetItem(m, p, aD, gA)
	a = m.M
	if !(0 <= gB) {
		I = o
		J = c
		K = d
		L = i
		N = 462
		O = k
		P = l
		Q = g
		R = f
		S = aD
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dP {
		W = c
		C = o
		goto z
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dQ
	if dQ != 0 {
		W = c
		C = o
		goto z
	}
	goto bi
ba:
	dU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dU {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = dU + 1
bN:
	dV = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	bi = m.Env.PyObject_VectorcallMethod(m, gD, b+120, int32(-2147483646), int32(0))
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dW {
		goto az
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dX
	if dX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
az:
	if bi == 0 {
		eq = j
		er = 451
		goto ad
	}
	dY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dY {
		q = bi
		goto A
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dZ
	if dZ != 0 {
		q = bi
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	q = bi
	goto A
bd:
	d1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d1 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = d1 + 1
bO:
	bV = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < d2 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = d2 + 1
bP:
	gG = m.Env.PyException_GetTraceback(m, aa)
	a = m.M
	ab = aa
	ac = bV
	ad = gG
	goto be
aA:
	bl = 0
	bm = 453
	goto B
bf:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto bQ
	}
	gJ = m.G17
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_GivenExceptionMatches(m, d5, gK)
	a = m.M
	if gL == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	d6 = Fn9137(m, bW)
	a = m.M
	if d6 == 0 {
		goto aA
	}
	ae = d6
	goto ag
bg:
	d8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < d8 {
		goto aB
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = d9
	if d9 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aB:
	if d7 == 1 {
		ea = 0
		gM = m.G35
		gN = *(*int32)(unsafe.Add(a, uint32(gM)))
		Fn9208(m, gN, ea)
		a = m.M
		bl = ea
		bm = 454
		goto B
	}
	gO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gP = m.G25
	if gO != gP {
		goto bR
	}
	eb = *(*int32)(unsafe.Add(a, uint32(q)))
	if eb <= 1073741823 {
		goto bS
	}
	bk = q
I:
	if ac == 0 {
		goto J
	}
	ef = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ef {
		goto J
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eg
	if eg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
J:
	if ab == 0 {
		goto K
	}
	eh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eh {
		goto K
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ei
	if ei != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
K:
	if ad == 0 {
		goto L
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ej {
		goto L
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ek
	if ek != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
L:
	bo = bk
	goto bh
aC:
	if 1073741823 < bX {
		bk = bj
		goto I
	}
	ee = bX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ee
	if ee != 0 {
		bk = bj
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bk = bj
	goto I
bR:
	ed = m.Env.PyNumber_Long(m, q)
	a = m.M
	if ed != 0 {
		goto bT
	}
	bl = 0
	bm = 455
	goto B
bS:
	ec = eb + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ec
	bX = ec
	bj = q
	goto aC
bT:
	gQ = *(*int32)(unsafe.Add(a, uint32(q)))
	bX = gQ
	bj = ed
	goto aC
a6:
	ew = 102944
	goto a7
}
func Fn9961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, ed, b, ee, aI, aJ, bh, aK, ef, eg, A, ap, eh, ei, ej, aq int32
	var bi, c, B, bj, ek, aL, el, R, bk, ar, em, en, eo, bl, bm, bn int32
	var ep, eq, er, bo, k, es, bp, et, bq, eu, ev, aM, G, br, bs, bt int32
	var ew, aN, ex, S, bu, bv, ey, ez, eA, bw, l, eB, eC, aO, aP, bx int32
	var by, bz, bA, T, bB, H, bC, eD, eE, q, bD, bE, bF, bG, aQ, bH int32
	var eF, aR, eG, U, bI, bJ, eH, eI, eJ, bK, aS, r, eK, eL, as, aT int32
	var bL, bM, bN, bO, V, I, bP, bQ, bR, J, bS, bT, bU, bV, aU, C int32
	var eM, eN, at, aV, bW, bX, bY, bZ, D, W, b0, b1, eO, s, b2, X int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, au, ce, cf, cg, eP int32
	var ch, eQ, ci, eR, eS, d, cj, ck, cl, eT, eU, Y, cm, aW, cn, co int32
	var cp, Z, cq, cr, cs, aX, eV, eW, aa, ct, cu, cv, cw, aY, cx, eX int32
	var aZ, eY, ab, cy, cz, eZ, e0, e1, cA, a0, cB, t, e2, cC, e3, cD int32
	var e4, e5, K, a1, e6, e7, av, aw, cE, cF, cG, cH, ac, L, cI, cJ int32
	var E, cK, cL, cM, cN, cO, cP, a2, e8, cQ, e9, cR, fa, fb, cS, ax int32
	var cT, cU, cV, fc, a3, fd, ad, cW, cX, fe, ff, fg, cY, a4, n, fh int32
	var fi, fj, fk, cZ, c0, c1, c2, c3, c4, c5, fl, fm, ay, c6, c7, c8 int32
	var c9, fn, fo, F, ae, N, fp, fq, e, fr, fs, o, ft, fu, az, a5 int32
	var da, db, dc, dd, af, a6, de, df, ag, dg, dh, di, dj, dk, a7, dl int32
	var dm, aA, fv, fw, O, fx, dn, fy, do, fz, fA, u, fB, a8, a9, fC int32
	var dp, ba, bb, bc, ah, p, dq, dr, ds, dt, fD, fE, fF, fG, du, dv int32
	var dw, dx, aB, fH, fI, fJ, fK, fL, ai, dy, dz, dA, dB, fM, bd, dC int32
	var dD, fN, be, fO, fP, fQ, dE, dF, fR, fS, fT, fU, fV, v, fW, fX int32
	var aC, aD, dG, dH, dI, dJ, dK, aj, bf, dL, ak, dM, dN, dO, dP, dQ int32
	var dR, dS, dT, dU, al, am, an, dV, dW, f, g, h, w, x, y, z int32
	var aE, dX, dY, dZ, d0, d1, d2, i, j, aF, d3, d4, d5, d6, P, aG int32
	var d7, d8, d9, Q, aH, ea, eb, ec, ao int32
	var fY int64
	_, _ = ej, eo
	bg = 0
	ed = m.G0
	b = ed - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	ee = m.G1
	fY = *(*int64)(unsafe.Add(a, uint32(ee)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fY
	if l3 == bg {
		goto w
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto c
	}
	if aI == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto ar
	default:
	}
as:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 102944
	em = m.G15
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, ar+102398, b)
	a = m.M
c:
	ec = m.G1
	Fn9710(m, ec+78130, 1577, ec+2355)
	a = m.M
	ao = 0
h:
	m.G0 = b + 112
	return ao
j:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH == 0 {
		ao = Q
		goto h
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ea {
		ao = Q
		goto h
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eb
	if eb != 0 {
		ao = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	ao = Q
	goto h
d:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aG == 0 {
		goto k
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d7 {
		goto k
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d8
	if d8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
k:
	d9 = m.G1
	Fn9710(m, d9+78130, P, d9+2355)
	a = m.M
	Q = 0
	goto j
b:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aF == 0 {
		goto l
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d3 {
		goto l
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d4
	if d4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
l:
	if i == 0 {
		P = j
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d5 {
		P = j
		goto d
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d6
	if d6 != 0 {
		P = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	P = j
	goto d
e:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aE == 0 {
		goto m
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dX {
		goto m
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dY
	if dY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
m:
	if w == 0 {
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dZ {
		goto n
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d0
	if d0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	if x == 0 {
		i = y
		j = z
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d1 {
		i = y
		j = z
		goto b
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = d2
	if d2 != 0 {
		i = y
		j = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	i = y
	j = z
	goto b
a:
	w = 0
	x = f
	y = g
	z = h
	goto e
y:
	dW = 0
	f = dW
	g = dW
	h = 1578
	goto a
o:
	es = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[351])))
	et = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if bq == 0 {
		goto at
	}
	eu = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, k, bp)
	a = m.M
	aM = eu
au:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	G = 1578
	if aM != 0 {
		goto av
	}
	f = k
	g = 0
	h = G
	goto a
aw:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto ax
	}
	ep = m.G17
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, bn, eq)
	a = m.M
	if er == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	bo = Fn9729(m, aL)
	a = m.M
	if bo == 0 {
		goto y
	}
	k = bo
	goto o
ay:
	if A == 0 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bm
	if bm != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
p:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = B
	bj = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[349])))
	aL = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[350])))
	el = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, ek, aL, el)
	a = m.M
	if R == B {
		goto aw
	}
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bk {
		k = R
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bk + 1
	k = R
	goto o
w:
	if l2 != 1 {
		goto as
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bi {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bi + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	c = aq
	goto p
x:
	aK = 0
	ef = m.G1
	eg = Fn9802(m, l3, l1+l2<<2, b+64, aK, b+60, l2, aI, ef+78734, aK)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eg < aK {
		goto ay
	}
	if l2 != 0 {
		c = A
		goto p
	}
	if A != 0 {
		c = A
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 102944
	eh = m.G15
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, ap+102398, b+32)
	a = m.M
	goto c
ar:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bh = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bh {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bh + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	goto x
at:
	ev = m.Env.PyObject_GetAttr(m, k, bp)
	a = m.M
	aM = ev
	goto au
av:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto z
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	bt = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[349])))
	aN = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[352])))
	ex = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ew, aN, ex)
	a = m.M
	if S == 0 {
		goto aB
	}
	bu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bu {
		l = S
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bu + 1
	l = S
A:
	eB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eC = m.G28
	if eB == eC {
		goto aC
	}
	T = l
	bB = b + 68
	H = 0
	bC = -2147483647
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eE
	q = Fn9722(m, T, bB, bC)
	a = m.M
	if H == 0 {
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		goto q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bE
	if bE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bF {
		goto B
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bG
	if bG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	aQ = 0
	if q == aQ {
		al = aQ
		am = G
		goto f
	}
	bH = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[349])))
	aR = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[354])))
	eG = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eF, aR, eG)
	a = m.M
	if U == 0 {
		goto aE
	}
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bI + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	r = U
aG:
	eK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eL = m.G28
	if eK == eL {
		goto aH
	}
	V = r
	I = 0
	bP = b + 68
	bQ = -2147483648
aI:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	J = Fn9722(m, V, bP, bQ)
	a = m.M
	if I == bR {
		goto r
	}
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		goto r
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	bU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bU {
		goto C
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bV
	if bV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	if J == aU {
		dU = aU
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eN = m.G28
	if eM == eN {
		goto aJ
	}
	D = 0
	W = C
	b0 = b + 64 | 4
	b1 = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	eO = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	if s != 0 {
		goto aL
	}
	w = D
	x = q
	y = J
	z = G
	goto e
g:
	dV = 0
	f = dV
	g = dV
	h = an
	goto a
aB:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto aM
	}
	ey = m.G17
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, bv, ez)
	a = m.M
	if eA == 0 {
		an = G
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bw = Fn9729(m, aN)
	a = m.M
	if bw == 0 {
		an = G
		goto g
	}
	l = bw
	goto A
aC:
	aO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bx {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bx + 1
aN:
	by = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < by {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = by + 1
aO:
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto E
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bA
	if bA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	T = aO
	bB = b + 64
	H = aP
	bC = 2
	goto aD
f:
	f = 0
	g = al
	h = am
	goto a
D:
	f = q
	g = dU
	h = 1579
	goto a
aE:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto F
	}
	eH = m.G17
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, bJ, eI)
	a = m.M
	if eJ != 0 {
		goto aP
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bK
	f = q
	g = bK
	h = 1579
	goto a
F:
	aS = Fn9729(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	if aS == 0 {
		dU = aQ
		goto D
	}
	r = aS
	goto aG
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
aH:
	as = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bL {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bL + 1
aQ:
	bM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bM {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bM + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bN {
		goto G
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bO
	if bO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	V = as
	I = aT
	bP = b + 64
	bQ = 1
	goto aI
aJ:
	at = *(*int32)(unsafe.Add(a, uint32(C)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bW {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bW + 1
aS:
	bX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bX {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bX + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	bY = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bY {
		goto H
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bZ
	if bZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	D = aV
	W = at
	b0 = b + 64
	b1 = 2
	goto aK
aL:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b2 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b2 + 1
aU:
	X = m.Env.PyObject_Vectorcall(m, W, b0, b1, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	if D == 0 {
		goto s
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b3 {
		goto s
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b4
	if b4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b5 {
		goto I
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b6
	if b6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	b7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b7 {
		goto J
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b8
	if b8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
J:
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b9 {
		goto K
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	if ca != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cc {
		goto L
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cd
	if cd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
L:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	if X == au {
		w = au
		x = au
		y = cb
		z = G
		goto e
	}
	ce = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ce {
		goto M
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cf
	if cf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
M:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cg
	eP = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[356])))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if ci == cg {
		goto aV
	}
	eR = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, c, ch)
	a = m.M
	d = eR
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	cj = 1580
	if d == 0 {
		an = cj
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ck + 1
aX:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cl
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	Y = m.Env.PyObject_VectorcallMethod(m, eU, b+64, int32(-2147483647), cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	cm = *(*int32)(unsafe.Add(a, uint32(d)))
	if cm < 1073741824 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
t:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	if Y == Z {
		w = Z
		x = Z
		y = Z
		z = cj
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cq {
		goto N
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cr
	if cr != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cs + 1
aZ:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aa = m.Env.PyObject_VectorcallMethod(m, eW, b+64, int32(-2147483647), aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aa
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ct {
		goto O
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cu
	if cu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if aa != 0 {
		goto a0
	}
	f = 0
	g = aX
	h = 1581
	goto a
aV:
	eS = m.Env.PyObject_GetAttr(m, c, ch)
	a = m.M
	d = eS
	goto aW
aY:
	aW = cm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW == 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	co = aW
a2:
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto t
a1:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cn {
		goto t
	}
	co = cn
	goto a2
a0:
	cv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cv {
		goto P
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cw
	if cw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
P:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
	cx = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[349])))
	aZ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[359])))
	eY = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eX, aZ, eY)
	a = m.M
	if ab == aY {
		goto a3
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cy {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cy + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	t = ab
a5:
	e2 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[360])))
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cD == 0 {
		goto a6
	}
	e4 = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, c, cC)
	a = m.M
	K = e4
a7:
	a1 = 1582
	if K == 0 {
		an = a1
		goto g
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e7 = m.G28
	if e6 == e7 {
		goto a8
	}
	ac = t
	L = 0
	cI = b + 68
	cJ = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	E = Fn9722(m, ac, cI, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	if L == 0 {
		goto u
	}
	cK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cK {
		goto u
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cL
	if cL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cM {
		goto Q
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cN
	if cN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	cO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cO {
		goto R
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cP
	if cP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
R:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a2
	if E == a2 {
		al = a2
		am = a1
		goto f
	}
	e8 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[361])))
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(e9)+76))
	if cR == 0 {
		goto ba
	}
	fa = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, c, cQ, E)
	a = m.M
	cS = fa
bb:
	ax = 0
	if cS < ax {
		w = ax
		x = ax
		y = ax
		z = a1
		goto e
	}
	cT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cT {
		goto S
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cU
	if cU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	cV = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[349])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[362])))
	fd = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fc, a3, fd)
	a = m.M
	if ad == 0 {
		goto bc
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cW {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cW + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	n = ad
be:
	fh = m.G23
	if n == fh {
		goto T
	}
	fi = m.G24
	if n == fi {
		goto T
	}
	fj = m.G5
	if n != fj {
		goto bf
	}
T:
	fk = m.G23
	c1 = base.B2i32(n == fk)
bg:
	c2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c2 {
		goto U
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c3
	if c3 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	if c1 == 0 {
		goto i
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c4 + 1
bh:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c5
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ay = m.Env.PyObject_VectorcallMethod(m, fm, b+64, int32(-2147483647), c5)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c6 {
		goto V
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c7
	if c7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if ay != 0 {
		goto bi
	}
	P = 1584
	goto d
a3:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto W
	}
	eZ = m.G17
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, cz, e0)
	a = m.M
	if e1 != 0 {
		goto bj
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cA
	cB = cA
bk:
	f = 0
	g = cB
	h = 1582
	goto a
W:
	a0 = Fn9729(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	if a0 != 0 {
		t = a0
		goto a5
	}
	cB = 0
	goto bk
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
a6:
	e5 = m.Env.PyObject_GetAttr(m, c, cC)
	a = m.M
	K = e5
	goto a7
a8:
	av = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cE {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cE + 1
bl:
	cF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cF {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cF + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	cG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cG {
		goto X
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cH
	if cH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	ac = aw
	L = av
	cI = b + 64
	cJ = 2
	goto a9
ba:
	fb = m.Env.PyObject_SetAttr(m, c, cQ, E)
	a = m.M
	cS = fb
	goto bb
bc:
	cX = m.Env.PyErr_Occurred(m)
	a = m.M
	if cX == 0 {
		goto Y
	}
	fe = m.G17
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, cX, ff)
	a = m.M
	if fg != 0 {
		goto bn
	}
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cY
	i = cY
	j = 1583
	goto b
Y:
	a4 = Fn9729(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a4
	if a4 != 0 {
		n = a4
		goto be
	}
	i = 0
	j = 1583
	goto b
bn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
bf:
	cZ = 0
	c0 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if cZ <= c0 {
		c1 = c0
		goto bg
	}
	f = 0
	g = cZ
	h = 1583
	goto a
i:
	fn = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[364])))
	F = Fn9714(m, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	if F != 0 {
		goto bo
	}
	i = 0
	j = 1585
	goto b
bi:
	c8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c8 {
		goto i
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c9
	if c9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto i
bo:
	ae = 0
	N = 1585
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[365])))
	e = Fn9877(m, F, fq)
	a = m.M
	if e == ae {
		al = ae
		am = N
		goto f
	}
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[366])))
	o = Fn9877(m, F, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	if o == 0 {
		goto Z
	}
	ft = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fu = m.G28
	if ft == fu {
		goto bp
	}
	af = o
	a6 = 0
	de = b + 68
	df = -2147483648
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	ag = Fn9722(m, af, de, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	Fn9694(m, a6)
	a = m.M
	dg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dg {
		goto aa
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dh
	if dh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aa:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = di
	if ag == di {
		goto Z
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dj {
		goto ab
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dk
	if dk != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ab:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a7
	dl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dl {
		goto ac
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dm
	if dm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ac:
	aA = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9708(m, aA, b+96, b+92, b+88)
	a = m.M
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[367])))
	O = Fn9714(m, fw)
	a = m.M
	if O == 0 {
		a8 = a7
		goto ad
	}
	fx = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[360])))
	fy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if do == 0 {
		goto br
	}
	fz = m.T0[do].(func(*base.Module, int32, int32) int32)(m, c, dn)
	a = m.M
	u = fz
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	if u == 0 {
		a8 = a7
		goto ad
	}
	fB = m.Env.PyObject_SetItem(m, O, u, c)
	a = m.M
	if 0 <= fB {
		goto bt
	}
	a8 = u
ad:
	Fn9694(m, O)
	a = m.M
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	Fn9694(m, a8)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn9694(m, fC)
	a = m.M
	dp = m.G1
	Fn9710(m, dp+78130, 1586, dp+2355)
	a = m.M
	Fn9711(m, aA, b+104, b+108, b+100)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	ah = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if ah == a9 {
		goto v
	}
	p = Fn9723(m, e, ah, 0)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dq {
		goto ae
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dr
	if dr != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	ds = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ds {
		goto af
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dt
	if dt != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
af:
	if p == 0 {
		goto v
	}
	fD = m.G23
	if p == fD {
		goto ag
	}
	fE = m.G24
	if p == fE {
		goto ag
	}
	fF = m.G5
	if p != fF {
		goto bu
	}
ag:
	fG = m.G23
	bd = base.B2i32(p == fG)
bv:
	dC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dC {
		goto ah
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dD
	if dD != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ah:
	if bd < 0 {
		goto v
	}
	if bd != 0 {
		goto bw
	}
	fN = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9800(m, fN, ba, bb, bc)
	a = m.M
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be
v:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9712(m, aA, fO, fP, fQ)
	a = m.M
	f = 0
	g = a9
	h = N
	goto a
ai:
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[368])))
	v = Fn9714(m, fV)
	a = m.M
	if v != 0 {
		goto bx
	}
	P = 1587
	goto d
bw:
	Fn9694(m, ba)
	a = m.M
	Fn9694(m, bb)
	a = m.M
	Fn9694(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9712(m, aA, fR, fS, fT)
	a = m.M
	goto ai
Z:
	dE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dE {
		al = ae
		am = N
		goto f
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dF
	if dF != 0 {
		al = ae
		am = N
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = 0
	g = ae
	h = N
	goto a
bp:
	az = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	da = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < da {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = da + 1
by:
	db = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < db {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = db + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	dc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dc {
		goto aj
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dd
	if dd != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aj:
	af = az
	a6 = a5
	de = b + 64
	df = 1
	goto bq
bu:
	fM = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	bd = fM
	goto bv
bt:
	du = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < du {
		goto ak
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dv
	if dv != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dw {
		goto al
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dx
	if dx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
al:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	fH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn9694(m, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	fI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9694(m, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9694(m, fJ)
	a = m.M
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[369])))
	ai = Fn9723(m, e, fL, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	dy = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dy {
		goto am
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dz
	if dz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
am:
	if ai == 0 {
		an = N
		goto g
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dA {
		goto an
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dB
	if dB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto ai
br:
	fA = m.Env.PyObject_GetAttr(m, c, dn)
	a = m.M
	u = fA
	goto bs
bx:
	fW = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fX = m.G28
	if fW == fX {
		goto bA
	}
	dK = b + 68
	aj = v
	bf = 0
	dL = -2147483647
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	ak = Fn9722(m, aj, dK, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	Fn9694(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dM {
		goto ao
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dN
	if dN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ao:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dO
	if ak != 0 {
		goto bC
	}
	f = 0
	g = dO
	h = 1587
	goto a
bA:
	aC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dG {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dG + 1
bD:
	dH = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dH {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dH + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	dI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dI {
		goto ap
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dJ
	if dJ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ap:
	dK = b + 64
	aj = aD
	bf = aC
	dL = 2
	goto bB
bC:
	dP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dP {
		goto aq
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dQ
	if dQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aq:
	dR = m.G5
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < dS {
		Q = dR
		goto j
	}
	dT = m.G5
	*(*int32)(unsafe.Add(a, uint32(dT))) = dS + 1
	Q = dT
	goto j
}
func Fn10567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gw, b, cO, gx, cP, bS, bT, cQ, bU, gy, gz, cR, be, cS, bV, gA int32
	var bf, gB, gC, gD, bg, cT, cU, bW, cV, bh, cW, o, k, cX, cY, gE int32
	var bX, gF, ac, cZ, bi, gG, gH, gI, bj, c0, c1, c2, c3, gJ, gK, gL int32
	var c4, p, gM, gN, bY, bZ, c5, c6, c7, c8, O, ad, c9, da, f, db int32
	var dc, dd, de, df, gO, gP, dg, dh, bk, di, gQ, dj, b0, dk, dl, ae int32
	var gR, gS, gT, gU, dm, dn, do, gV, gW, gX, bl, dp, b1, dq, b2, dr int32
	var ds, af, ag, dt, du, i, dv, dw, gY, b3, E, ah, dx, gZ, g0, b4 int32
	var dy, dz, dA, dB, dC, c, e, dD, dE, dF, g1, g2, dG, dH, g3, b5 int32
	var g4, ai, dI, dJ, g5, g6, g7, dK, q, g8, g9, b6, b7, dL, dM, dN int32
	var dO, P, aj, dP, dQ, d, dR, dS, dT, dU, dV, ak, dW, ha, hb, dX int32
	var dY, bm, dZ, hc, b8, bn, d0, hd, b9, bo, d1, he, ca, bp, d2, hf int32
	var d3, cb, d4, d5, al, hg, hh, hi, hj, d6, d7, d8, hk, hl, hm, bq int32
	var d9, br, ea, bs, eb, bt, ec, cc, ed, cd, ee, ef, eg, eh, ei, am int32
	var an, ao, ap, aq, ej, ek, g, el, em, hn, ho, Q, F, bu, hp, ce int32
	var t, en, hq, G, hr, R, hs, ar, ht, hu, eo, ep, eq, er, es, et int32
	var eu, ev, H, u, v, w, x, ew, hv, cf, hw, as, ex, ey, hx, hy int32
	var hz, ez, r, hA, hB, cg, ch, eA, eB, eC, eD, eE, at, eF, S, hC int32
	var eG, eH, eI, eJ, eK, hD, eL, hE, eM, hF, hG, eN, ci, y, au, I int32
	var J, K, L, hH, hI, hJ, hK, eO, eP, eQ, eR, hL, hM, cj, eS, hN int32
	var hO, bv, hP, eT, hQ, eU, hR, n, eV, eW, hS, ck, hT, av, eX, eY int32
	var hU, hV, hW, eZ, s, hX, hY, cl, cm, e0, e1, e2, e3, aw, e4, T int32
	var e5, ax, e6, e7, e8, e9, hZ, h0, ay, az, fa, fb, cn, co, fc, fd int32
	var bw, bx, z, N, l, fe, ff, fg, fh, fi, fj, h1, fk, h2, fl, h3 int32
	var h4, fm, fn, aA, aB, U, V, W, fo, fp, h5, h6, h7, h8, h9, aC int32
	var fq, cp, cq, cr, cs, ct, aD, cu, cv, cw, fr, fs, A, B, C, D int32
	var ft, aE, fu, j, fv, X, aF, aG, aH, aI, aJ, aK, aL, cx, cy, cz int32
	var cA, cB, cC, cD, cE, fw, fx, fy, fz, ia, fA, fB, ib, ic, id, by int32
	var bz, bA, bB, bC, Y, bD, Z, aa, fC, fD, fE, fF, fG, fH, h, fI int32
	var bE, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3 int32
	var f4, f5, cF, cG, cH, cI, cJ, cK, cL, cM, cN, aW, aX, aY, aZ, a0 int32
	var a1, bF, a2, a3, f6, a4, ab, bG, bH, bI, bJ, bK, bL, bM, bN, bO int32
	var f7, f8, a5, a6, a7, f9, ga, a8, a9, ba, bb, gb, gc, gd, ge, gf int32
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, bP, bc, gq, gr, bQ, gs, gt int32
	var bR, gu, gv, bd int32
	var ie int64
	_, _, _, _, _, _, _, _ = gD, gI, gU, gX, hj, hm, h9, id
	gw = m.G0
	b = gw - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	cO = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gx
	ie = *(*int64)(unsafe.Add(a, uint32(cO)+uint32(_consts[371])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ie
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto L
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bS < 0 {
		goto k
	}
	if bS == 0 {
		goto L
	}
	switch l2 {
	case 0:
		goto M
	case 1:
		goto aE
	default:
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi + 46603
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bi + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi + 102944
	gG = m.G15
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_Format(m, gH, bi+102398, b+96)
	a = m.M
d:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bj == 0 {
		goto l
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < c0 {
		goto l
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = c1
	if c1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
l:
	c2 = m.G1
	Fn10340(m, c2+46590, 769, c2+2409)
	a = m.M
	bd = 0
e:
	m.G0 = b + 192
	return bd
N:
	gq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gq {
		goto O
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gr
	if gr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
O:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bQ == 0 {
		goto m
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gs {
		goto m
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gt
	if gt != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
m:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bR == 0 {
		bd = bc
		goto e
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gu {
		bd = bc
		goto e
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gv
	if gv != 0 {
		bd = bc
		goto e
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	bd = bc
	goto e
P:
	if ba == 0 {
		goto n
	}
	gb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gb {
		goto n
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gc
	if gc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
n:
	if a9 == 0 {
		goto o
	}
	gd = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gd {
		goto o
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ge
	if ge != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
o:
	if a8 == 0 {
		goto p
	}
	gf = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gf {
		goto p
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gg
	if gg != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
p:
	if bb == 0 {
		goto q
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gh {
		goto q
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gi
	if gi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
q:
	if a6 == 0 {
		goto r
	}
	gj = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gj {
		goto r
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gk
	if gk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
r:
	if a5 == 0 {
		goto s
	}
	gl = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gl {
		goto s
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gm
	if gm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
s:
	if a7 == 0 {
		goto t
	}
	gn = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gn {
		goto t
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gp
	if gp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
t:
	bP = ga
	bc = f9
	goto N
f:
	f7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < f7 {
		goto Q
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = f8
	if f8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Q:
	a5 = bG
	a6 = bH
	a7 = bI
	f9 = bN
	ga = bJ
	a8 = bK
	a9 = bL
	ba = bM
	bb = bO
	goto P
g:
	f6 = m.G1
	Fn10340(m, f6+46590, bF, f6+2409)
	a = m.M
	a4 = 0
	if aW == a4 {
		a5 = aX
		a6 = aY
		a7 = a4
		f9 = a4
		ga = aZ
		a8 = a0
		a9 = a1
		ba = a2
		bb = a3
		goto P
	}
	ab = aW
	bG = aX
	bH = aY
	bI = a4
	bJ = aZ
	bK = a0
	bL = a1
	bM = a2
	bN = a4
	bO = a3
	goto f
u:
	aW = cF
	aX = cN
	aY = cG
	aZ = cH
	a0 = cK
	a1 = cL
	bF = cI
	a2 = cJ
	a3 = cM
	goto g
R:
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
	cF = fW
	cG = fY
	cH = fZ
	cI = f0
	cJ = f1
	cK = f2
	cL = f3
	cM = f4
	cN = f5
	goto u
S:
	if aN == 0 {
		cF = aM
		cG = aO
		cH = aP
		cI = aQ
		cJ = aR
		cK = aS
		cL = aT
		cM = aU
		cN = aV
		goto u
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fU {
		cF = aM
		cG = aO
		cH = aP
		cI = aQ
		cJ = aR
		cK = aS
		cL = aT
		cM = aU
		cN = aV
		goto u
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fV
	if fV != 0 {
		aW = aM
		aX = aV
		aY = aO
		aZ = aP
		a0 = aS
		a1 = aT
		bF = aQ
		a2 = aR
		a3 = aU
		goto g
	}
	fW = aM
	fX = aN
	fY = aO
	fZ = aP
	f0 = aQ
	f1 = aR
	f2 = aS
	f3 = aT
	f4 = aU
	f5 = aV
	goto R
T:
	fS = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fS {
		goto U
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fT
	if fT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
U:
	aM = fI
	aN = fK
	aO = fJ
	aP = fL
	aQ = fO
	aR = fR
	aS = fM
	aT = fN
	aU = fP
	aV = fQ
	goto S
v:
	if Z == 0 {
		goto w
	}
	fC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fC {
		goto w
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fD
	if fD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	if Y == 0 {
		goto x
	}
	fE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fE {
		goto x
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fF
	if fF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
x:
	if aa == 0 {
		goto y
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fG {
		goto y
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fH
	if fH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
y:
	h = 0
	if bA == h {
		aM = bz
		aN = bB
		aO = h
		aP = bC
		aQ = bD
		aR = h
		aS = h
		aT = h
		aU = h
		aV = h
		goto S
	}
	fI = bz
	bE = bA
	fJ = h
	fK = bB
	fL = bC
	fM = h
	fN = h
	fO = bD
	fP = h
	fQ = h
	fR = h
	goto T
V:
	fy = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fy {
		goto W
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fz
	if fz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	ia = Fn10502(m)
	a = m.M
	if ia != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fx
	fA = m.G1
	if E != 0 {
		goto aH
	}
	fB = 21592
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fA + fB
	ib = m.G35
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = m.Env.PyErr_Format(m, ic, fA+44210, b+80)
	a = m.M
aG:
	by = 0
	bz = by
	bA = by
	bB = 0
	bC = k
	Y = by
	bD = 776
	Z = E
	aa = by
	goto v
z:
	fw = m.G1
	Fn10340(m, fw+46590, cA, fw+2409)
	a = m.M
	ab = c
	bG = cx
	bH = cy
	bI = cz
	bJ = e
	bK = cB
	bL = cC
	bM = cD
	bN = dF
	bO = cE
	goto f
b:
	cx = aF
	cy = aG
	cz = 0
	cA = aH
	cB = aI
	cC = aJ
	cD = aK
	cE = aL
	goto z
X:
	X = 0
	aF = X
	aG = X
	aH = fv
	aI = X
	aJ = X
	aK = X
	aL = X
	goto b
Y:
	fv = 778
	goto X
a:
	ft = *(*int32)(unsafe.Add(a, uint32(B)))
	if ft <= 1073741823 {
		goto aJ
	}
	aE = 0
	aW = A
	aX = aE
	aY = aE
	aZ = C
	a0 = aE
	a1 = aE
	bF = D
	a2 = 0
	a3 = aE
	goto g
A:
	fr = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fr {
		goto Z
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fs
	if fs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Z:
	bz = cp
	bA = cq
	bB = cr
	bC = cs
	Y = ct
	bD = cu
	Z = cv
	aa = cw
	goto v
c:
	fo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fo {
		goto aa
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fp
	if fp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	h5 = Fn10502(m)
	a = m.M
	if h5 != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	h6 = m.G1
	h7 = m.G35
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, h6+44210, b+32)
	a = m.M
aK:
	aC = 0
	fq = 778
	if V == aC {
		bz = c
		bA = aC
		bB = aC
		bC = e
		Y = U
		bD = fq
		Z = F
		aa = W
		goto v
	}
	cp = c
	cq = aC
	cr = aC
	cs = e
	ct = U
	aD = V
	cu = fq
	cv = F
	cw = W
	goto A
ab:
	aF = dV
	aG = H
	aH = 779
	aI = u
	aJ = v
	aK = w
	aL = x
	goto b
ac:
	hL = m.G5
	if au != hL {
		n = au
		goto h
	}
	if eR != 0 {
		n = au
		goto h
	}
	hM = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[374])))
	eS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < eS {
		bv = cj
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = eS + 1
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[374])))
	bv = hO
aL:
	hP = m.G5
	eT = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < eT {
		n = bv
		goto h
	}
	hQ = m.G5
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = eU
	if eU != 0 {
		n = bv
		goto h
	}
	hR = m.G5
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
	n = bv
h:
	eV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eV {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eV + 1
aM:
	eW = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[372])))
	ck = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[375])))
	hT = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hS, ck, hT)
	a = m.M
	if av == 0 {
		goto aN
	}
	eX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eX {
		s = av
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = eX + 1
	s = av
ad:
	hX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hY = m.G28
	if hX == hY {
		goto aO
	}
	aw = s
	e4 = b + 164
	T = 0
	e5 = -2147483646
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = T
	ax = Fn10330(m, aw, e4, e5)
	a = m.M
	if T == 0 {
		goto B
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e6 {
		goto B
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = e7
	if e7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
B:
	e8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < e8 {
		goto ae
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = e9
	if e9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ae:
	if ax == 0 {
		goto C
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h0 = m.G28
	if hZ == h0 {
		goto aQ
	}
	bw = b + 164
	bx = -2147483647
	z = 0
	N = c
D:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = z
	l = Fn10330(m, N, bw, bx)
	a = m.M
	if z == 0 {
		goto E
	}
	fe = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fe {
		goto E
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ff
	if ff != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	fg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fg {
		goto af
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fh
	if fh != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
af:
	fi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fi {
		goto ag
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fj
	if fj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ag:
	if l != 0 {
		goto aR
	}
	aF = y
	aG = n
	aH = 784
	aI = I
	aJ = J
	aK = K
	aL = L
	goto b
F:
	eQ = m.G1
	Fn10340(m, eQ+46590, 776, eQ+2409)
	a = m.M
	bP = k
	bc = 0
	goto N
G:
	gM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gN = m.G28
	if gM == gN {
		goto aS
	}
	O = 0
	ad = p
	c9 = b + 164
	da = -2147483647
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = O
	f = Fn10330(m, ad, c9, da)
	a = m.M
	if O == 0 {
		goto H
	}
	db = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < db {
		goto H
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dc
	if dc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
H:
	dd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dd {
		goto ah
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = de
	if de != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ah:
	if f == 0 {
		goto F
	}
	df = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gO = m.G29
	if df == gO {
		goto aU
	}
	gP = m.G12
	if df != gP {
		goto aV
	}
	dg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dg != 2 {
		ae = dg
		goto ai
	}
	dh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < di {
		dj = dh
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = di + 1
	gQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dj = gQ
aW:
	b0 = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(b0)))
	if dk <= 1073741823 {
		b2 = b0
		dr = dk
		ds = bk
		goto aj
	}
	af = b0
	ag = bk
ak:
	dt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dt {
		c = af
		e = ag
		goto i
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = du
	if du == 0 {
		dA = af
		dB = f
		dC = ag
		goto al
	}
	c = af
	e = ag
i:
	dD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dD {
		goto am
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dE
	if dE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
am:
	dF = 0
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[376])))
	dG = m.Env.PySequence_Contains(m, e, g2)
	a = m.M
	if dF <= dG {
		goto aX
	}
	fv = 777
	goto X
aY:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto aZ
	}
	gJ = m.G17
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_GivenExceptionMatches(m, c3, gK)
	a = m.M
	if gL == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	c4 = Fn10347(m, bX)
	a = m.M
	if c4 == 0 {
		goto F
	}
	p = c4
	goto G
I:
	k = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cX {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cX + 1
a0:
	cY = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[372])))
	bX = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[373])))
	gF = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, gE, bX, gF)
	a = m.M
	if ac == 0 {
		goto aY
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cZ {
		p = ac
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cZ + 1
	p = ac
	goto G
L:
	if l2 != 1 {
		goto aF
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cV {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cV + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bW
	bh = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cW {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cW + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bh
	o = bh
	goto I
k:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bg == 0 {
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cT {
		goto d
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = cU
	if cU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto d
M:
	bU = 0
	gy = m.G1
	gz = Fn10470(m, l3, l1+l2<<2, b+160, bU, b+152, l2, bS, gy+46603, bU)
	a = m.M
	if gz < bU {
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cR != 0 {
		bV = cR
		goto a3
	}
	be = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cS {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cS + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = be
	bV = be
a3:
	if l2 != 0 {
		o = bV
		goto I
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if gA != 0 {
		o = bV
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bf + 46603
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bf + 102944
	gB = m.G15
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, bf+102398, b+128)
	a = m.M
	goto k
aE:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cQ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cQ + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bT
	goto M
aS:
	bY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < c5 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = c5 + 1
a6:
	c6 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < c6 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = c6 + 1
a7:
	c7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c7 {
		goto an
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c8
	if c8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
an:
	O = bZ
	ad = bY
	c9 = b + 160
	da = 2
	goto aT
al:
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	c = dA
	e = dC
	goto i
a8:
	dv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dv {
		goto ao
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dw
	if dw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	gY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(gY)+112))
	E = m.T0[b3].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if E != 0 {
		goto a9
	}
	fx = 0
	goto V
ap:
	A = 0
	B = f
	C = k
	D = 776
	goto a
aV:
	i = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if i != 0 {
		goto a8
	}
	goto ap
aj:
	*(*int32)(unsafe.Add(a, uint32(b2))) = dr + 1
	af = b2
	ag = ds
	goto ak
ba:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dp {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dp + 1
bb:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dq = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741824 <= dq {
		af = b1
		ag = bl
		goto ak
	}
	b2 = b1
	dr = dq
	ds = bl
	goto aj
ai:
	if ae < 3 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	gR = m.G1
	gS = m.G35
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, gR+102482, b+48)
	a = m.M
	goto ap
aU:
	dl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dl == 2 {
		goto ba
	}
	ae = dl
	goto ai
bc:
	dm = 0
	if ae < dm {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	dn = m.G1
	if ae == 1 {
		goto be
	}
	do = 21592
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dn + do
	gV = m.G35
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, dn+44210, b+64)
	a = m.M
bd:
	A = dm
	B = f
	C = k
	D = 776
	goto a
be:
	do = 102944
	goto bf
a9:
	ah = m.T0[b3].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ah == 0 {
		fx = 1
		goto V
	}
	dx = 0
	gZ = m.T0[b3].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	g0 = Fn10500(m, gZ, 2)
	a = m.M
	if !(dx <= g0) {
		b4 = 0
		cp = b4
		cq = b4
		cr = dx
		cs = k
		ct = i
		aD = ah
		cu = 776
		cv = E
		cw = b4
		goto A
	}
	dy = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(dy <= 1073741823) {
		c = ah
		e = E
		goto i
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dz
	if dz != 0 {
		c = ah
		e = E
		goto i
	}
	dA = ah
	dB = i
	dC = E
	goto al
aX:
	if dG != 1 {
		goto bg
	}
	dH = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[372])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[377])))
	g4 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, g3, b5, g4)
	a = m.M
	if ai == 0 {
		goto bh
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dI {
		q = ai
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dI + 1
	q = ai
aq:
	g8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g9 = m.G28
	if g8 == g9 {
		goto bi
	}
	P = 0
	aj = q
	dP = b + 164
	dQ = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = P
	d = Fn10330(m, aj, dP, dQ)
	a = m.M
	if P == 0 {
		goto J
	}
	dR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dR {
		goto J
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dS
	if dS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
J:
	dT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dT {
		goto ar
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dU
	if dU != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ar:
	dV = 0
	if d != 0 {
		goto bk
	}
	ak = 0
	aF = dV
	aG = ak
	aH = 778
	aI = ak
	aJ = ak
	aK = ak
	aL = ak
	goto b
as:
	hH = m.G23
	if o == hH {
		goto at
	}
	hI = m.G24
	if o == hI {
		goto at
	}
	hJ = m.G5
	if o != hJ {
		goto bl
	}
at:
	hK = m.G23
	eR = base.B2i32(o == hK)
	goto ac
bg:
	hD = m.G5
	eL = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < eL {
		goto bm
	}
	hE = m.G5
	*(*int32)(unsafe.Add(a, uint32(hE))) = eL + 1
bm:
	eM = *(*int32)(unsafe.Add(a, uint32(e)))
	hF = m.G5
	if 1073741823 < eM {
		eN = hF
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eM + 1
	hG = m.G5
	eN = hG
bn:
	ci = 0
	y = e
	au = eN
	I = ci
	J = ci
	K = ci
	L = 0
	goto as
bh:
	dJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dJ == 0 {
		goto bo
	}
	g5 = m.G17
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, dJ, g6)
	a = m.M
	if g7 == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	dK = Fn10347(m, b5)
	a = m.M
	if dK == 0 {
		goto Y
	}
	q = dK
	goto aq
bi:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dL {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dL + 1
bp:
	dM = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dM {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dM + 1
bq:
	dN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dN {
		goto au
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dO
	if dO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
au:
	P = b7
	aj = b6
	dP = b + 160
	dQ = 2
	goto bj
bk:
	dW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ha = m.G29
	if dW == ha {
		goto br
	}
	hb = m.G12
	if dW != hb {
		goto bs
	}
	dX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dX != 5 {
		al = dX
		goto av
	}
	dY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dZ {
		b8 = dY
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dZ + 1
	hc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b8 = hc
bt:
	bn = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < d0 {
		b9 = b8
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = d0 + 1
	hd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b9 = hd
bu:
	bo = *(*int32)(unsafe.Add(a, uint32(b9)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < d1 {
		ca = b9
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = d1 + 1
	he = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ca = he
bv:
	bp = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < d2 {
		d3 = ca
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = d2 + 1
	hf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d3 = hf
bw:
	cb = *(*int32)(unsafe.Add(a, uint32(d3)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if d4 <= 1073741823 {
		cd = cb
		ee = bo
		ef = bn
		eg = bm
		eh = bp
		ei = d4
		goto aw
	}
	am = cb
	an = bo
	ao = bn
	ap = bm
	aq = bp
ax:
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ej {
		H = am
		u = an
		v = ao
		w = ap
		x = aq
		goto j
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ek
	if ek == 0 {
		eq = am
		er = d
		es = an
		et = ao
		eu = ap
		ev = aq
		goto ay
	}
	H = am
	u = an
	v = ao
	w = ap
	x = aq
j:
	ew = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[372])))
	cf = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[378])))
	hw = *(*int32)(unsafe.Add(a, uint32(cf)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hv, cf, hw)
	a = m.M
	if as == 0 {
		goto bx
	}
	ex = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ex {
		r = as
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = ex + 1
	r = as
az:
	hA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hB = m.G28
	if hA == hB {
		goto by
	}
	eE = b + 160 | 4
	at = r
	eF = -2147483643
	S = 0
bz:
	hC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hC
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = S
	eG = Fn10330(m, at, eE, eF)
	a = m.M
	if S == 0 {
		goto K
	}
	eH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eH {
		goto K
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eI
	if eI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
K:
	eJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eJ {
		goto aA
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eK
	if eK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aA:
	if eG != 0 {
		y = eG
		au = H
		I = u
		J = v
		K = w
		L = x
		goto as
	}
	aF = 0
	aG = H
	aH = 779
	aI = u
	aJ = v
	aK = w
	aL = x
	goto b
ay:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	H = eq
	u = es
	v = et
	w = eu
	x = ev
	goto j
bs:
	g = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if g != 0 {
		goto bA
	}
	A = c
	B = d
	C = e
	D = 778
	goto a
aw:
	*(*int32)(unsafe.Add(a, uint32(cd))) = ei + 1
	am = cd
	an = ee
	ao = ef
	ap = eg
	aq = eh
	goto ax
bB:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < d9 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = d9 + 1
bC:
	br = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ea = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ea {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ea + 1
bD:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eb = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < eb {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = eb + 1
bE:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ec = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ec {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ec + 1
bF:
	cc = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ed = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741824 <= ed {
		am = cc
		an = bs
		ao = br
		ap = bq
		aq = bt
		goto ax
	}
	cd = cc
	ee = bs
	ef = br
	eg = bq
	eh = bt
	ei = ed
	goto aw
av:
	if al < 6 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	hg = m.G1
	hh = m.G35
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, hg+102482, b)
	a = m.M
	A = c
	B = d
	C = e
	D = 778
	goto a
br:
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d5 == 5 {
		goto bB
	}
	al = d5
	goto av
bG:
	d6 = 778
	if al < 0 {
		A = c
		B = d
		C = e
		D = d6
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al
	d7 = m.G1
	if al == 1 {
		goto bH
	}
	d8 = 21592
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d7 + d8
	hk = m.G35
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_Format(m, hl, d7+44210, b+16)
	a = m.M
	A = c
	B = d
	C = e
	D = d6
	goto a
bH:
	d8 = 102944
	goto bI
bA:
	el = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < el {
		goto aB
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = em
	if em != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aB:
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(ho)+112))
	F = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if F == 0 {
		bu = 0
		aA = bu
		aB = hn + 21592
		U = bu
		V = bu
		W = bu
		goto c
	}
	hp = m.G1
	ce = 0
	t = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if t == 0 {
		en = 0
		aA = 1
		aB = hp + 102944
		U = en
		V = en
		W = ce
		goto c
	}
	hq = m.G1
	G = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if G == 0 {
		aA = 2
		aB = hq + 21592
		U = 0
		V = t
		W = ce
		goto c
	}
	hr = m.G1
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if R == 0 {
		aA = 3
		aB = hr + 21592
		U = G
		V = t
		W = ce
		goto c
	}
	hs = m.G1
	ar = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if ar == 0 {
		aA = 4
		aB = hs + 21592
		U = G
		V = t
		W = R
		goto c
	}
	ht = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	hu = Fn10500(m, ht, 5)
	a = m.M
	if !(0 <= hu) {
		cp = c
		cq = ar
		cr = g
		cs = e
		ct = G
		aD = t
		cu = 778
		cv = F
		cw = R
		goto A
	}
	eo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eo {
		H = ar
		u = G
		v = t
		w = F
		x = R
		goto j
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ep
	if ep != 0 {
		H = ar
		u = G
		v = t
		w = F
		x = R
		goto j
	}
	eq = ar
	er = g
	es = G
	et = t
	eu = F
	ev = R
	goto ay
bx:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto bJ
	}
	hx = m.G17
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_GivenExceptionMatches(m, ey, hy)
	a = m.M
	if hz == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	ez = Fn10347(m, cf)
	a = m.M
	if ez == 0 {
		goto ab
	}
	r = ez
	goto az
by:
	cg = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(r)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < eA {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = eA + 1
bK:
	eB = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < eB {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = eB + 1
bL:
	eC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eC {
		goto aC
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eD
	if eD != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aC:
	eE = b + 160
	at = cg
	eF = 6
	S = ch
	goto bz
bl:
	eO = 0
	eP = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if eO <= eP {
		eR = eP
		goto ac
	}
	cx = y
	cy = au
	cz = eO
	cA = 783
	cB = I
	cC = J
	cD = K
	cE = L
	goto z
C:
	fI = c
	bE = c
	fJ = n
	fK = 0
	fL = e
	fM = I
	fN = J
	fO = 784
	fP = L
	fQ = y
	fR = K
	goto T
aN:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto bM
	}
	hU = m.G17
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_GivenExceptionMatches(m, eY, hV)
	a = m.M
	if hW == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	eZ = Fn10347(m, ck)
	a = m.M
	if eZ == 0 {
		goto C
	}
	s = eZ
	goto ad
aO:
	cl = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < e0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = e0 + 1
bN:
	e1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < e1 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = e1 + 1
bO:
	e2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e2 {
		goto aD
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = e3
	if e3 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aD:
	aw = cl
	e4 = b + 160
	T = cm
	e5 = 3
	goto aP
aQ:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fa {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = fa + 1
bP:
	fb = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fb {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fb + 1
bQ:
	cn = 2
	co = b + 160
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fc {
		bw = co
		bx = cn
		z = az
		N = ay
		goto D
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fd
	if fd != 0 {
		bw = co
		bx = cn
		z = az
		N = ay
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bw = co
	bx = cn
	z = az
	N = ay
	goto D
aR:
	h1 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[379])))
	h2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(h2)+76))
	if fl == 0 {
		goto bR
	}
	h3 = m.T0[fl].(func(*base.Module, int32, int32, int32) int32)(m, l, fk, o)
	a = m.M
	fm = h3
bS:
	if 0 <= fm {
		goto bT
	}
	cx = y
	cy = n
	cz = l
	cA = 785
	cB = I
	cC = J
	cD = K
	cE = L
	goto z
bR:
	h4 = m.Env.PyObject_SetAttr(m, l, fk, o)
	a = m.M
	fm = h4
	goto bS
bT:
	fn = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(fn <= 1073741823) {
		ab = c
		bG = y
		bH = n
		bI = l
		bJ = e
		bK = I
		bL = J
		bM = K
		bN = l
		bO = L
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fn + 1
	ab = c
	bG = y
	bH = n
	bI = l
	bJ = e
	bK = I
	bL = J
	bM = K
	bN = l
	bO = L
	goto f
aJ:
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fu
	j = 0
	if fu != 0 {
		aW = A
		aX = j
		aY = j
		aZ = C
		a0 = j
		a1 = j
		bF = D
		a2 = j
		a3 = j
		goto g
	}
	fW = A
	fX = B
	fY = j
	fZ = C
	f0 = D
	f1 = j
	f2 = j
	f3 = j
	f4 = j
	f5 = j
	goto R
aH:
	fB = 102944
	goto aI
}
func Fn11548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ff, c, bQ, fg, bi, bj, bR, bk, bS, fh, fi, bT, fj, aR, bU, bl int32
	var fk, aS, fl, fm, fn, aT, bV, bW, aU, bX, bm, bn, bY, fo, aV, bZ int32
	var d, b, b0, fp, b1, fq, b2, fr, an, fs, b3, b4, b5, ft, fu, fv int32
	var aW, b6, b7, b8, fw, u, fx, fy, fz, fA, b9, ca, cb, cc, cd, bo int32
	var fB, fC, aX, fD, fE, aG, ao, ce, cf, fF, bp, fG, fH, cg, fI, ch int32
	var fJ, ci, fK, fL, y, fM, cj, fN, ck, fO, fP, O, cl, cm, bq, fQ int32
	var cn, co, aH, fR, aY, cp, cq, cr, cs, ct, cu, cv, cw, cx, fS, cy int32
	var fT, fU, cz, cA, cB, cC, cD, fV, cE, fW, fX, cF, cG, g, fY, cH int32
	var fZ, cI, f0, f1, t, f2, f3, f4, f5, br, cJ, cK, cL, cM, cN, cO int32
	var cP, f6, cQ, f7, cR, f8, f9, ap, bs, ga, gb, aq, cS, cT, cU, cV int32
	var aZ, cW, cX, cY, cZ, c0, c1, c2, c3, gc, c4, gd, c5, ge, gf, ae int32
	var c6, e, c7, c8, gg, c9, gh, da, gi, gj, af, db, dc, dd, de, ar int32
	var bt, df, dg, dh, gk, a0, gl, a1, gm, gn, v, gp, di, gq, dj, gr int32
	var gs, B, dk, bu, gt, dl, gu, aI, gv, ag, dm, dn, do, dp, dq, dr int32
	var gw, ds, gx, dt, gy, gz, du, dv, dw, dx, gA, gB, ah, dy, dz, dA int32
	var as, dB, w, dC, dD, dE, dF, dG, dH, dI, dJ, gC, dK, gD, dL, gE int32
	var gF, z, gG, dM, gH, dN, gI, gJ, P, dO, dP, dQ, bv, gK, dR, dS int32
	var aJ, gL, aK, dT, dU, dV, dW, dX, dY, dZ, d0, d1, gM, d2, gN, gO int32
	var d3, d4, d5, d6, d7, gP, d8, gQ, gR, d9, ea, eb, bw, gS, gT, ec int32
	var f, ed, h, Q, gU, ee, gV, ef, gW, gX, x, gY, gZ, g0, g1, eg int32
	var eh, ei, ej, ek, g2, g3, i, el, em, en, eo, ep, eq, at, er, es int32
	var et, g4, eu, g5, ev, g6, g7, ew, g8, ex, g9, ey, ha, hb, ez, au int32
	var av, eA, eB, eC, eD, eE, aL, eF, eG, eH, aw, a2, eI, eJ, eK, eL int32
	var hc, hd, eM, ax, bx, eN, eO, by, ay, ai, az, aA, eP, eQ, R, S int32
	var T, U, V, eR, bz, bA, bB, bC, bD, bE, bF, he, hf, hg, hh, hi int32
	var bG, bH, bI, eS, W, X, C, Y, Z, aa, eT, eU, aM, D, aB, E int32
	var F, G, H, I, eV, eW, bJ, bK, bL, bM, bN, bO, n, o, p, q int32
	var r, s, eX, eY, J, K, L, N, ab, eZ, e0, e1, bP, e2, hj, aC int32
	var aN, aD, aE, aO, aF, e3, a3, a4, a5, a6, j, k, l, e4, a7, a8 int32
	var a9, ba, bb, bc, bd, be, bf, e5, e6, aj, ak, al, am, e7, e8, ac int32
	var A, ad, e9, fa, bg, fb, fc, bh, fd, fe, aP, aQ int32
	var hk int64
	_, _, _, _ = fn, fs, fv, hi
	ff = m.G0
	c = ff - 112
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 0
	bQ = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fg
	hk = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = hk
	if l3 == 0 {
		goto y
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bi < 0 {
		goto n
	}
	if bi == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto aw
	default:
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 66863
	fs = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ay
	}
	b3 = an + 4913
az:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b3
	if l2 < 1 {
		goto aA
	}
	b4 = 2
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b4
	if l2 < 1 {
		goto aC
	}
	b5 = an + 21592
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b5
	ft = m.G15
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, an+102398, c)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if aW == 0 {
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < b6 {
		goto o
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = b7
	if b7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
o:
	b8 = m.G1
	Fn11252(m, b8+66712, 1089, b8+2891)
	a = m.M
	aP = 0
	aQ = c
h:
	m.G0 = aQ + 112
	return aP
B:
	if u != 0 {
		goto aE
	}
	j = 1093
	k = d
	l = 0
a:
	e4 = m.G1
	Fn11252(m, e4+66712, j, e4+2891)
	a = m.M
	a7 = 0
	a8 = k
	a9 = 0
	ba = l
C:
	if ba == 0 {
		aj = a7
		ak = c
		al = a8
		am = a9
		goto p
	}
	bb = a7
	bc = c
	bd = a8
	be = a9
	bf = ba
aF:
	e5 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < e5 {
		aj = bb
		ak = bc
		al = bd
		am = be
		goto p
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = e6
	if e6 != 0 {
		aj = bb
		ak = bc
		al = bd
		am = be
		goto p
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	aj = bb
	ak = bc
	al = bd
	am = be
p:
	if am == 0 {
		ac = aj
		A = ak
		ad = al
		goto i
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e7 {
		ac = aj
		A = ak
		ad = al
		goto i
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e8
	if e8 != 0 {
		ac = aj
		A = ak
		ad = al
		goto i
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	ac = aj
	A = ak
	ad = al
i:
	if ad == 0 {
		goto q
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e9 {
		goto q
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fa
	if fa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	bg = *(*int32)(unsafe.Add(a, uint32(A)+96))
	if bg == 0 {
		goto r
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fb {
		goto r
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fc
	if fc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
r:
	bh = *(*int32)(unsafe.Add(a, uint32(A)+100))
	if bh == 0 {
		aP = ac
		aQ = A
		goto h
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fd {
		aP = ac
		aQ = A
		goto h
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fe
	if fe != 0 {
		aP = ac
		aQ = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aP = ac
	aQ = A
	goto h
aG:
	fw = m.Env.PyObject_GetAttr(m, b, b1)
	a = m.M
	u = fw
	goto B
j:
	b = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = d
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b0 + 1
aH:
	fp = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[382])))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if b2 == 0 {
		goto aG
	}
	fr = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, b, b1)
	a = m.M
	u = fr
	goto B
y:
	switch l2 + -1 {
	case 0:
		bm = 0
		goto D
	case 1:
		goto aI
	default:
		goto ax
	}
n:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if aT == 0 {
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bV {
		goto g
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = bW
	if bW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto g
z:
	fh = m.G1
	fi = Fn11405(m, l3, l1+l2<<2, c+80, c+96, l2, bi, fh+66863)
	a = m.M
	if fi < 0 {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if bT != 0 {
		bl = bT
		goto aJ
	}
	fj = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[383])))
	bU = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bU {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bU + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aR
	bl = aR
aJ:
	if l2 != 0 {
		d = bl
		goto j
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if fk != 0 {
		d = bl
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 1
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aS + 66863
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aS + 5666
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aS + 102944
	fl = m.G15
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, aS+102398, c+48)
	a = m.M
	goto n
A:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bS {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bS + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bk
	goto z
aw:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bR {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = bR + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bj
	goto A
D:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	bY = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < bY {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = bY + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bn
	if bm != 0 {
		d = bm
		goto j
	}
	fo = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[383])))
	bZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bZ {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bZ + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aV
	d = aV
	goto j
aI:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bX {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bX + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aU
	bm = aU
	goto D
ay:
	b3 = an + 5666
	goto az
aA:
	b4 = 1
	goto aB
aC:
	b5 = an + 102944
	goto aD
aE:
	fx = m.G23
	if u == fx {
		goto E
	}
	fy = m.G24
	if u == fy {
		goto E
	}
	fz = m.G5
	if u != fz {
		goto aQ
	}
E:
	fA = m.G23
	cb = base.B2i32(u == fA)
aR:
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto F
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if cb == 0 {
		goto aS
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bo
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = fC
	aX = 1094
	fD = m.G35
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	aG = Fn11261(m, fE, c+84, -2147483647)
	a = m.M
	if aG == bo {
		j = aX
		k = d
		l = bo
		goto a
	}
	ao = 0
	Fn11302(m, aG, ao, ao, ao)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ce {
		j = aX
		k = d
		l = ao
		goto a
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cf
	if cf != 0 {
		j = aX
		k = d
		l = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	j = aX
	k = d
	l = ao
	goto a
aT:
	a7 = 0
	a8 = K
	a9 = L
	ba = N
	goto C
k:
	a7 = a3
	a8 = a5
	a9 = a4
	ba = a6
	goto C
l:
	if 1073741823 < aN {
		a3 = aC
		a4 = aD
		a5 = aE
		a6 = aF
		goto k
	}
	e3 = aN + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e3
	if e3 != 0 {
		a3 = aC
		a4 = aD
		a5 = aE
		a6 = aF
		goto k
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	a3 = aC
	a4 = aD
	a5 = aE
	a6 = aF
	goto k
G:
	hj = *(*int32)(unsafe.Add(a, uint32(bP)))
	aC = 0
	aN = hj
	aD = e0
	aE = e1
	aO = bP
	aF = e2
	goto l
c:
	eZ = m.G1
	Fn11252(m, eZ+66712, ab, eZ+2891)
	a = m.M
	if J == 0 {
		goto aT
	}
	e0 = L
	e1 = K
	bP = J
	e2 = N
	goto G
b:
	eX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eX {
		J = n
		K = p
		L = q
		N = r
		ab = s
		goto c
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eY
	if eY != 0 {
		J = n
		K = p
		L = q
		N = r
		ab = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	J = n
	K = p
	L = q
	N = r
	ab = s
	goto c
H:
	if bK == 0 {
		J = bJ
		K = bL
		L = bM
		N = bN
		ab = bO
		goto c
	}
	n = bJ
	o = bK
	p = bL
	q = bM
	r = bN
	s = bO
	goto b
m:
	eV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if eV <= 1073741823 {
		goto aU
	}
	if D != 0 {
		n = F
		o = D
		p = E
		q = G
		r = H
		s = I
		goto b
	}
	J = F
	K = E
	L = G
	N = H
	ab = I
	goto c
e:
	eT = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eT {
		goto I
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eU
	if eU != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	aM = 0
	if X == aM {
		bJ = aM
		bK = W
		bL = Y
		bM = aM
		bN = Z
		bO = aa
		goto H
	}
	D = W
	aB = X
	E = Y
	F = aM
	G = aM
	H = Z
	I = aa
	goto m
s:
	eS = 0
	W = bG
	X = eS
	C = bH
	Y = d
	Z = eS
	aa = bI
	goto e
aQ:
	b9 = 0
	ca = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if b9 <= ca {
		cb = ca
		goto aR
	}
	bG = b9
	bH = u
	bI = 1093
	goto s
aS:
	fF = m.G5
	if d == fF {
		goto J
	}
	bp = 0
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[385])))
	cg = Fn11458(m, d, fH)
	a = m.M
	if bp <= cg {
		goto aV
	}
	j = 1095
	k = d
	l = bp
	goto a
t:
	he = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = he
	hf = m.G1
	hg = m.G15
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_Format(m, hh, hf+60018, c+32)
	a = m.M
	W = bz
	X = bA
	C = bB
	Y = bC
	Z = bE
	aa = bF
	goto e
K:
	bz = cl
	bA = O
	bB = y
	bC = d
	bD = cm
	bE = 0
	bF = 1096
	goto t
L:
	W = cn
	X = O
	C = y
	Y = d
	Z = 0
	aa = 1096
	goto e
d:
	eR = m.G1
	Fn11252(m, eR+66712, V, eR+2891)
	a = m.M
	e0 = R
	e1 = S
	bP = T
	e2 = U
	goto G
M:
	eQ = 0
	R = eQ
	S = d
	T = g
	U = eQ
	V = eP
	goto d
aW:
	gc = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[386])))
	gd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(gd)+72))
	if c5 == 0 {
		goto aX
	}
	ge = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, b, c4)
	a = m.M
	ae = ge
aY:
	if ae != 0 {
		goto aZ
	}
	j = 1103
	k = d
	l = bp
	goto a
J:
	fI = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[387])))
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if ci == 0 {
		goto a0
	}
	fK = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, b, ch)
	a = m.M
	y = fK
a1:
	if y != 0 {
		goto a2
	}
	j = 1096
	k = d
	l = 0
	goto a
aV:
	if cg == 0 {
		goto aW
	}
	goto J
a0:
	fL = m.Env.PyObject_GetAttr(m, b, ch)
	a = m.M
	y = fL
	goto a1
a2:
	fM = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[386])))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if ck == 0 {
		goto a3
	}
	fO = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, b, cj)
	a = m.M
	O = fO
a4:
	if O != 0 {
		goto a5
	}
	bG = 0
	bH = y
	bI = 1096
	goto s
a3:
	fP = m.Env.PyObject_GetAttr(m, b, cj)
	a = m.M
	O = fP
	goto a4
a5:
	cl = 0
	cm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(cm)+56))
	if bq == cl {
		goto K
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if fQ == 0 {
		goto K
	}
	cn = 0
	co = m.G5
	aH = m.Env.PySlice_New(m, O, co, co)
	a = m.M
	if aH == cn {
		goto L
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	aY = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, y, aH)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cp {
		goto N
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = cq
	if cq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
N:
	if aY == 0 {
		goto L
	}
	cr = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cr {
		goto O
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cs
	if cs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	ct = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ct {
		goto P
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cu
	if cu != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
P:
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[388])))
	cx = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[387])))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(fS)+76))
	if cy == 0 {
		goto a6
	}
	fT = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, b, cx, cw)
	a = m.M
	cz = fT
a7:
	cA = 0
	if cA <= cz {
		goto a8
	}
	R = cA
	S = d
	T = aY
	U = 0
	V = 1097
	goto d
a6:
	fU = m.Env.PyObject_SetAttr(m, b, cx, cw)
	a = m.M
	cz = fU
	goto a7
a8:
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[385])))
	cD = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[386])))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(fV)+76))
	if cE == 0 {
		goto a9
	}
	fW = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, b, cD, cC)
	a = m.M
	cF = fW
ba:
	cG = 0
	if cG <= cF {
		goto bb
	}
	R = cG
	S = d
	T = aY
	U = 0
	V = 1098
	goto d
a9:
	fX = m.Env.PyObject_SetAttr(m, b, cD, cC)
	a = m.M
	cF = fX
	goto ba
bb:
	g = aY
u:
	fY = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[389])))
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if cI == 0 {
		goto bc
	}
	f0 = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, b, cH)
	a = m.M
	t = f0
bd:
	if t != 0 {
		goto be
	}
	eP = 1099
	goto M
bf:
	c1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c1 {
		ac = g
		A = c
		ad = d
		goto i
	}
	c2 = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = c2
	c3 = 0
	aC = g
	aN = c2
	aD = c3
	aE = d
	aO = g
	aF = c3
	goto l
bc:
	f1 = m.Env.PyObject_GetAttr(m, b, cH)
	a = m.M
	t = f1
	goto bd
be:
	f2 = m.G23
	if t == f2 {
		goto Q
	}
	f3 = m.G24
	if t == f3 {
		goto Q
	}
	f4 = m.G5
	if t != f4 {
		goto bg
	}
Q:
	f5 = m.G23
	cM = base.B2i32(t == f5)
bh:
	cN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cN {
		goto R
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cO
	if cO != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	if cM != 0 {
		goto bf
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cP {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = cP + 1
bi:
	f6 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[390])))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if cR == 0 {
		goto bj
	}
	f8 = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, b, cQ)
	a = m.M
	ap = f8
bk:
	if ap != 0 {
		goto bl
	}
	bs = 0
	D = bs
	aB = b
	E = d
	F = g
	G = bs
	H = bs
	I = 1100
	goto m
bg:
	br = 0
	cJ = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if br <= cJ {
		cM = cJ
		goto bh
	}
	cK = 1099
	cL = 0
	if t != 0 {
		n = g
		o = t
		p = d
		q = cL
		r = br
		s = cK
		goto b
	}
	J = g
	K = d
	L = cL
	N = br
	ab = cK
	goto c
bj:
	f9 = m.Env.PyObject_GetAttr(m, b, cQ)
	a = m.M
	ap = f9
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ap
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = b
	aq = m.Env.PyObject_VectorcallMethod(m, gb, c+80, int32(-2147483646), int32(0))
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < cS {
		goto S
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = cT
	if cT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
S:
	cU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cU {
		goto T
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cV
	if cV != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
T:
	if aq == 0 {
		eP = 1100
		goto M
	}
	aZ = Fn11452(m, g, aq, 1)
	a = m.M
	if aZ == 0 {
		cW = 0
		n = g
		o = aq
		p = d
		q = cW
		r = cW
		s = 1100
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cX {
		goto U
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cY
	if cY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
U:
	cZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cZ {
		g = aZ
		goto u
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c0
	if c0 != 0 {
		g = aZ
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	g = aZ
	goto u
aX:
	gf = m.Env.PyObject_GetAttr(m, b, c4)
	a = m.M
	ae = gf
	goto aY
aZ:
	c6 = 0
	e = Fn11452(m, d, ae, c6)
	a = m.M
	if e == 0 {
		bG = c6
		bH = ae
		bI = 1103
		goto s
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c7 {
		goto V
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c8
	if c8 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
V:
	gg = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[387])))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	da = *(*int32)(unsafe.Add(a, uint32(gh)+72))
	if da == 0 {
		goto bm
	}
	gi = m.T0[da].(func(*base.Module, int32, int32) int32)(m, b, c9)
	a = m.M
	af = gi
bn:
	if af != 0 {
		goto bo
	}
	j = 1104
	k = d
	l = e
	goto a
bm:
	gj = m.Env.PyObject_GetAttr(m, b, c9)
	a = m.M
	af = gj
	goto bn
bo:
	db = m.Env.PyObject_Size(m, af)
	a = m.M
	if db == -1 {
		dc = 0
		n = dc
		o = af
		p = d
		q = dc
		r = e
		s = 1104
		goto b
	}
	dd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dd {
		goto W
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = de
	if de != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
W:
	ar = m.Env.PyLong_FromSsize_t(m, db)
	a = m.M
	if ar == 0 {
		j = 1104
		k = d
		l = e
		goto a
	}
	bt = 0
	df = Fn11458(m, e, ar)
	a = m.M
	if !(bt <= df) {
		n = bt
		o = ar
		p = d
		q = 0
		r = e
		s = 1104
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dg {
		goto X
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dh
	if dh != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
X:
	gk = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[387])))
	gl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(gl)+72))
	if df == 0 {
		goto bp
	}
	if a1 == 0 {
		goto bq
	}
	gm = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, b, a0)
	a = m.M
	v = gm
br:
	if v != 0 {
		goto bs
	}
	j = 1105
	k = d
	l = e
	goto a
Y:
	bz = v
	bA = 0
	bB = B
	bC = d
	bD = dk
	bE = e
	bF = 1105
	goto t
bp:
	if a1 == 0 {
		goto bt
	}
	gA = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, b, a0)
	a = m.M
	ah = gA
bu:
	if ah != 0 {
		goto bv
	}
	j = 1109
	k = d
	l = e
	goto a
bq:
	gn = m.Env.PyObject_GetAttr(m, b, a0)
	a = m.M
	v = gn
	goto br
bs:
	gp = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[386])))
	gq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(gq)+72))
	if dj == 0 {
		goto bw
	}
	gr = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, b, di)
	a = m.M
	B = gr
bx:
	if B != 0 {
		goto by
	}
	n = bt
	o = v
	p = d
	q = 0
	r = e
	s = 1105
	goto b
bw:
	gs = m.Env.PyObject_GetAttr(m, b, di)
	a = m.M
	B = gs
	goto bx
by:
	dk = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dk)+56))
	if bu == 0 {
		goto Y
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if gt == 0 {
		goto Y
	}
	dl = 1105
	gu = m.G5
	aI = m.Env.PySlice_New(m, B, e, gu)
	a = m.M
	if aI == 0 {
		W = v
		X = 0
		C = B
		Y = d
		Z = e
		aa = dl
		goto e
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	ag = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, v, aI)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dm {
		goto Z
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dn
	if dn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Z:
	if ag == 0 {
		W = v
		X = 0
		C = B
		Y = d
		Z = e
		aa = dl
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < do {
		goto aa
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dp
	if dp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	dq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dq {
		goto ab
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dr
	if dr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	gw = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[386])))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(gx)+76))
	if dt == 0 {
		goto bz
	}
	gy = m.T0[dt].(func(*base.Module, int32, int32, int32) int32)(m, b, ds, e)
	a = m.M
	du = gy
bA:
	dv = 0
	if dv <= du {
		goto bB
	}
	R = dv
	S = d
	T = ag
	U = e
	V = 1106
	goto d
bz:
	gz = m.Env.PyObject_SetAttr(m, b, ds, e)
	a = m.M
	du = gz
	goto bA
bB:
	dw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if !(dw <= 1073741823) {
		bb = ag
		bc = c
		bd = d
		be = 0
		bf = e
		goto aF
	}
	dx = dw + 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dx
	aC = ag
	aN = dx
	aD = 0
	aE = d
	aO = ag
	aF = e
	goto l
bt:
	gB = m.Env.PyObject_GetAttr(m, b, a0)
	a = m.M
	ah = gB
	goto bu
bv:
	dy = m.Env.PyObject_Size(m, ah)
	a = m.M
	if dy != -1 {
		goto bC
	}
	dC = 0
	dD = ah
	dE = 1109
bD:
	dF = 0
	D = dC
	aB = dD
	E = d
	F = dF
	G = dF
	H = e
	I = dE
	goto m
bE:
	dG = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dG {
		goto ac
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dH
	if dH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = w
	dI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dI {
		goto ad
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dJ
	if dJ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	gC = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[387])))
	gD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if dL == 0 {
		goto bF
	}
	gE = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, b, dK)
	a = m.M
	z = gE
bG:
	if z != 0 {
		goto bH
	}
	j = 1110
	k = w
	l = e
	goto a
bC:
	dz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dz {
		goto ae
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dA
	if dA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ae:
	as = m.Env.PyLong_FromSsize_t(m, dy)
	a = m.M
	if as == 0 {
		j = 1109
		k = d
		l = e
		goto a
	}
	dB = 0
	w = Fn11546(m, e, as, dB)
	a = m.M
	if w != 0 {
		goto bE
	}
	dC = dB
	dD = as
	dE = 1109
	goto bD
bF:
	gF = m.Env.PyObject_GetAttr(m, b, dK)
	a = m.M
	z = gF
	goto bG
bH:
	gG = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[386])))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(gH)+72))
	if dN == 0 {
		goto bI
	}
	gI = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, b, dM)
	a = m.M
	P = gI
bJ:
	if P != 0 {
		goto bK
	}
	dO = 0
	W = dO
	X = dO
	C = z
	Y = w
	Z = e
	aa = 1110
	goto e
bI:
	gJ = m.Env.PyObject_GetAttr(m, b, dM)
	a = m.M
	P = gJ
	goto bJ
bK:
	dP = 0
	dQ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dQ)+56))
	if bv == dP {
		goto af
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if gK == 0 {
		goto af
	}
	dR = 0
	dS = m.G5
	aJ = m.Env.PySlice_New(m, P, dS, dS)
	a = m.M
	if aJ == dR {
		goto ag
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	aK = m.T0[gL].(func(*base.Module, int32, int32) int32)(m, z, aJ)
	a = m.M
	dT = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dT {
		goto ah
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dU
	if dU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ah:
	if aK == 0 {
		goto ag
	}
	dV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dV {
		goto ai
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dW
	if dW != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ai:
	dX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dX {
		goto aj
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dY
	if dY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aj:
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[388])))
	d1 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[387])))
	gM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(gM)+76))
	if d2 == 0 {
		goto bL
	}
	gN = m.T0[d2].(func(*base.Module, int32, int32, int32) int32)(m, b, d1, d0)
	a = m.M
	d3 = gN
bM:
	d4 = 0
	if d4 <= d3 {
		goto bN
	}
	R = d4
	S = w
	T = aK
	U = e
	V = 1111
	goto d
af:
	bz = dP
	bA = P
	bB = z
	bC = w
	bD = dQ
	bE = e
	bF = 1110
	goto t
ag:
	W = dR
	X = P
	C = z
	Y = w
	Z = e
	aa = 1110
	goto e
bL:
	gO = m.Env.PyObject_SetAttr(m, b, d1, d0)
	a = m.M
	d3 = gO
	goto bM
bN:
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[385])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[386])))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(gP)+76))
	if d8 == 0 {
		goto bO
	}
	gQ = m.T0[d8].(func(*base.Module, int32, int32, int32) int32)(m, b, d7, d6)
	a = m.M
	d9 = gQ
bP:
	ea = 0
	if ea <= d9 {
		goto bQ
	}
	R = ea
	S = w
	T = aK
	U = e
	V = 1112
	goto d
bO:
	gR = m.Env.PyObject_SetAttr(m, b, d7, d6)
	a = m.M
	d9 = gR
	goto bP
bQ:
	eb = 0
	bw = 1113
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[385])))
	ec = Fn11451(m, w, gT)
	a = m.M
	if eb <= ec {
		goto bR
	}
	ay = eb
	ai = w
	az = aK
	aA = bw
f:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ai
	R = ay
	S = ai
	T = az
	U = e
	V = aA
	goto d
bR:
	f = w
	ed = ec
	h = aK
	Q = 0
bS:
	if ed == 0 {
		goto ak
	}
	gU = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[389])))
	gV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(gV)+72))
	if ef == 0 {
		goto bT
	}
	gW = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, b, ee)
	a = m.M
	x = gW
bU:
	if x == 0 {
		en = bw
		goto bV
	}
	gY = m.G23
	if x == gY {
		goto al
	}
	gZ = m.G24
	if x == gZ {
		goto al
	}
	g0 = m.G5
	if x != g0 {
		goto bW
	}
al:
	g1 = m.G23
	eh = base.B2i32(x == g1)
bX:
	ei = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ei {
		goto am
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ej
	if ej != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	if eh != 0 {
		goto ak
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ek {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ek + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = b
	i = m.Env.PyObject_VectorcallMethod(m, g3, c+80, int32(-2147483646), int32(0))
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < el {
		goto an
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = em
	if em != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
an:
	if i != 0 {
		goto bZ
	}
	en = 1114
bV:
	ay = Q
	ai = f
	az = h
	aA = en
	goto f
ao:
	ay = i
	ai = f
	az = h
	aA = 1115
	goto f
v:
	R = i
	S = f
	T = h
	U = e
	V = by
	goto d
ap:
	eN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eN {
		a3 = ax
		a4 = bx
		a5 = f
		a6 = e
		goto k
	}
	eO = eN + 1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eO
	aC = ax
	aN = eO
	aD = bx
	aE = f
	aO = ax
	aF = e
	goto l
w:
	ax = eA
	bx = i
	goto ap
aq:
	ay = i
	ai = f
	az = aL
	aA = 1121
	goto f
b0:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = f
	n = h
	o = at
	p = f
	q = i
	r = e
	s = 1115
	goto b
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = f
	bJ = h
	bK = x
	bL = f
	bM = Q
	bN = e
	bO = 1113
	goto H
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = f
	D = 0
	aB = aw
	E = f
	F = aL
	G = i
	H = e
	I = 1121
	goto m
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = f
	ax = h
	bx = Q
	goto ap
b3:
	ay = i
	ai = a2
	az = aL
	aA = bw
	goto f
bT:
	gX = m.Env.PyObject_GetAttr(m, b, ee)
	a = m.M
	x = gX
	goto bU
bZ:
	if Q == 0 {
		goto x
	}
	eo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eo {
		goto x
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ep
	if ep != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
x:
	eq = m.Env.PyObject_Size(m, i)
	a = m.M
	if eq == -1 {
		goto ao
	}
	at = m.Env.PyLong_FromSsize_t(m, eq)
	a = m.M
	if at == 0 {
		goto ao
	}
	er = Fn11458(m, f, at)
	a = m.M
	if er < 0 {
		goto b0
	}
	es = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < es {
		goto ar
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = et
	if et != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ar:
	if er == 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = f
	g4 = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[387])))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(g5)+76))
	if ev == 0 {
		goto b5
	}
	g6 = m.T0[ev].(func(*base.Module, int32, int32, int32) int32)(m, b, eu, i)
	a = m.M
	ew = g6
b6:
	if 0 <= ew {
		goto b7
	}
	by = 1116
	goto v
bW:
	eg = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	if eg < 0 {
		goto b1
	}
	eh = eg
	goto bX
b4:
	aL = Fn11452(m, h, i, 1)
	a = m.M
	if aL != 0 {
		goto b8
	}
	ay = i
	ai = f
	az = h
	aA = 1120
	goto f
b5:
	g7 = m.Env.PyObject_SetAttr(m, b, eu, i)
	a = m.M
	ew = g7
	goto b6
b7:
	g8 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[386])))
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(g9)+76))
	if ey == 0 {
		goto b9
	}
	ha = m.T0[ey].(func(*base.Module, int32, int32, int32) int32)(m, b, ex, f)
	a = m.M
	ez = ha
ca:
	if 0 <= ez {
		goto cb
	}
	by = 1117
	goto v
b9:
	hb = m.Env.PyObject_SetAttr(m, b, ex, f)
	a = m.M
	ez = hb
	goto ca
cb:
	au = 0
	av = Fn11414(m, i, au, au, au, c+108, au, au, au)
	a = m.M
	if av == 0 {
		by = 1118
		goto v
	}
	eA = Fn11452(m, h, av, 1)
	a = m.M
	if eA == 0 {
		n = h
		o = av
		p = f
		q = i
		r = e
		s = 1118
		goto b
	}
	eB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eB {
		goto as
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = eC
	if eC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
as:
	eD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eD {
		goto w
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eE
	if eE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto w
b8:
	eF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eF {
		goto at
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eG
	if eG != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
at:
	eH = m.Env.PyObject_Size(m, i)
	a = m.M
	if eH == -1 {
		goto aq
	}
	aw = m.Env.PyLong_FromSsize_t(m, eH)
	a = m.M
	if aw == 0 {
		goto aq
	}
	a2 = Fn11546(m, f, aw, 1)
	a = m.M
	if a2 == 0 {
		goto b2
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eI {
		goto au
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eJ
	if eJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
au:
	eK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eK {
		goto av
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eL
	if eL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
av:
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[385])))
	eM = Fn11451(m, a2, hd)
	a = m.M
	if 0 <= eM {
		f = a2
		ed = eM
		h = aL
		Q = i
		goto bS
	}
	goto b3
aU:
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eW
	if eW == 0 {
		goto cc
	}
	if D != 0 {
		n = F
		o = D
		p = E
		q = G
		r = H
		s = I
		goto b
	}
	J = F
	K = E
	L = G
	N = H
	ab = I
	goto c
cc:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	if D != 0 {
		n = F
		o = D
		p = E
		q = G
		r = H
		s = I
		goto b
	}
	J = F
	K = E
	L = G
	N = H
	ab = I
	goto c
}
func Fn11785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, eG, b, d, bi, bj, e, bk, bl, eH, aK, aL, bm, bn, bo, eI int32
	var eJ, t, bp, bq, br, bs, bt, bu, bv, bw, al, bx, P, by, bz, bA int32
	var bB, eK, aM, eL, ab, bC, am, eM, eN, eO, bD, bE, bF, eP, eQ, eR int32
	var aN, aO, E, eS, eT, bG, aP, Q, eU, eV, bH, bI, eW, bJ, F, eX int32
	var bK, eY, eZ, aQ, e0, e1, e2, e3, bL, aR, bM, f, bN, bO, bP, bQ int32
	var bR, bS, bT, e4, e5, bU, bV, aS, bW, e6, aT, an, bX, e7, bY, ao int32
	var bZ, b0, ac, e8, e9, fa, fb, b1, aU, b2, b3, b4, fc, fd, fe, ap int32
	var b5, ad, b6, ae, b7, aV, aW, aX, b8, b9, aq, k, ca, cb, cc, cd int32
	var ff, fg, ar, G, af, fh, ag, fi, ce, fj, fk, cf, cg, g, c, j int32
	var ch, ci, cj, ck, cl, fl, cm, fm, cn, fn, fo, aY, ah, aZ, as, fp int32
	var a0, co, fq, fr, cp, cq, fs, R, ft, fu, cr, a1, ai, p, cs, ct int32
	var cu, cv, fv, fw, fx, fy, fz, fA, fB, a2, a3, fC, a4, S, T, fD int32
	var cw, fE, fF, a5, fG, fH, fI, fJ, cx, a6, w, cy, cz, cA, cB, cC int32
	var cD, a7, fK, cE, cF, H, fL, cG, cH, fM, fN, cI, cJ, h, fO, cK int32
	var cL, I, cM, cN, cO, at, fP, cP, J, fQ, au, a8, cQ, cR, cS, cT int32
	var U, aj, cU, cV, cW, i, cX, cY, cZ, c0, c1, c2, c3, ak, fR, a9 int32
	var K, fS, c4, ba, c5, bb, c6, fT, av, l, n, c7, c8, fU, fV, aw int32
	var c9, da, db, dc, ax, dd, de, df, dg, dh, di, dj, fW, dk, fX, dl int32
	var fY, dm, V, W, X, Y, fZ, dn, f0, f1, f2, do, f3, f4, f5, f6 int32
	var o, dp, dq, dr, ds, f7, f8, f9, ga, gb, bc, dt, du, gc, bd, dv int32
	var ay, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK int32
	var dL, az, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, gd, ge, dW, gf int32
	var gg, gh, gi, Z, dX, dY, dZ, d0, d1, gj, gk, be, d2, d3, aa, x int32
	var y, z, bf, bg, d4, d5, bh, gl, gm, gn, gp, gq, d6, q, r, s int32
	var d7, d8, d9, ea, L, aA, N, aB, aC, aD, aE, aF, eb, ec, aG, ed int32
	var ee, ef, eg, aH, eh, ei, ej, ek, el, A, B, u, C, v, em, en int32
	var eo, ep, eq, er, es, et, aI, eu, ev, ew, ex, ey, ez, eA, aJ, gr int32
	var gs, gt, eB, eC, eD, eE, eF, O int32
	var gu int64
	_, _, _, _, _ = eO, fb, fe, gq, gt
	D = 0
	eG = m.G0
	b = eG - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == D {
		O = D
		goto d
	}
	bi = 1
	if bi < l2 {
		goto az
	}
	bj = bi
aA:
	e = m.Env.PyTuple_FromArray(m, l1+4, bj+-1)
	a = m.M
	if e != 0 {
		goto aB
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		O = D
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	if bl == 0 {
		eA = D
		goto K
	}
	O = D
d:
	m.G0 = b + 128
	return O
b:
	eB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eB {
		goto L
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eC
	if eC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	eD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eD {
		goto M
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eE
	if eE != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	eF = m.G1
	Fn11657(m, eF+4687, 380, eF+2701)
	a = m.M
	O = D
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ + 4706
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ + 102944
	gr = m.G15
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_Format(m, gs, aJ+102398, b+80)
	a = m.M
	goto b
K:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	O = eA
	goto d
aB:
	eH = m.G1
	gu = *(*int64)(unsafe.Add(a, uint32(eH)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = gu
	if l3 == 0 {
		goto O
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aK < 0 {
		goto b
	}
	if aK == 0 {
		goto O
	}
	if l2 == 0 {
		goto aC
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bm {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bm + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
aC:
	bn = 1
	if l2 < bn {
		goto aE
	}
	bo = bn
aF:
	eI = m.G1
	eJ = Fn11740(m, l3, l1+l2<<2, b+104, d, b+100, bo, aK, eI+4706, 1)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if eJ < 0 {
		goto aG
	}
	if 0 < l2 {
		P = t
		goto g
	}
	bp = (1 - l2) & 7
	if bp == 0 {
		bu = l2
		goto aH
	}
	bq = l2
	br = bp
aI:
	if t == 0 {
		goto N
	}
	bs = bq + 1
	bt = br + -1
	if bt != 0 {
		bq = bs
		br = bt
		goto aI
	}
	bu = bs
aH:
	if uint32(l2+6) < 7 {
		P = t
		goto g
	}
	bv = bu + -1
aJ:
	if t == 0 {
		goto N
	}
	bw = bv + 8
	if bw != 0 {
		bv = bw
		goto aJ
	}
	P = t
g:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bz + 1
aK:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bA {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bA + 1
aL:
	bB = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[393])))
	aM = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[394])))
	eL = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eK, aM, eL)
	a = m.M
	if ab == 0 {
		goto aM
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bC {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bC + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ab
	E = ab
aO:
	eS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eT = m.G29
	if eS != eT {
		goto aP
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bG + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	Q = e
aR:
	eU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eV = m.G9
	if eU != eV {
		goto aS
	}
	bH = m.Env.PyDict_Copy(m, d)
	a = m.M
	if bH == 0 {
		goto h
	}
	F = bH
aT:
	eX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(eX)+64))
	if bK == 0 {
		goto aU
	}
	eY = m.G1
	eZ = m.Env.Py_EnterRecursiveCall(m, eY+10679)
	a = m.M
	if eZ != 0 {
		goto i
	}
	aQ = m.T0[bK].(func(*base.Module, int32, int32, int32) int32)(m, E, Q, F)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aQ == 0 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	f = aQ
aW:
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bN {
		goto P
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bO
	if bO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bR {
		goto R
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bS
	if bS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e4 = m.G29
	if bT == e4 {
		goto aX
	}
	e5 = m.G12
	if bT != e5 {
		goto aY
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bU != 3 {
		ac = bU
		goto S
	}
	bV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bW {
		aT = bV
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bW + 1
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = e6
aZ:
	an = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bX {
		bY = aT
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bX + 1
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bY = e7
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bZ {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bZ + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	aV = an
	aW = ao
	aX = aS
T:
	b8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b8 {
		goto U
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b9
	if b9 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	g = aV
	c = aW
	j = aX
j:
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ch {
		goto V
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ci
	if ci != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto W
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ck != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cl
	fl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[395])))
	fm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if cn == cl {
		goto a2
	}
	fn = m.T0[cn].(func(*base.Module, int32, int32) int32)(m, P, cm)
	a = m.M
	aY = fn
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aY
	ah = 0
	aZ = 382
	if aY == ah {
		aa = ah
		goto e
	}
	as = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	if as == 0 {
		aa = ah
		goto e
	}
	fp = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[396])))
	co = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < co {
		cp = a0
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = co + 1
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[396])))
	cp = fr
a4:
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		R = as
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cq + 1
	fs = *(*int32)(unsafe.Add(a, uint32(b)+124))
	R = fs
a5:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = j
	ft = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fu = m.G29
	if ft != fu {
		goto a6
	}
	cr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cr {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cr + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	ai = g
a8:
	p = m.Env.PyNumber_Add(m, R, ai)
	a = m.M
	if p == 0 {
		aa = ah
		goto e
	}
	cs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cs {
		goto X
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ct
	if ct != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cu {
		goto Y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cv
	if cv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fv = m.G5
	if c != fv {
		goto a9
	}
	fw = m.G1
	fx = m.G15
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	m.Env.PyErr_SetString(m, fy, fw+55479)
	a = m.M
	fz = m.G5
	x = p
	y = 0
	z = fz
c:
	L = x
	aA = g
	N = y
	aB = 0
	aC = z
	aD = aZ
	aE = j
k:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aF == 0 {
		goto l
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eb {
		goto l
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ec
	if ec != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
l:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aG == 0 {
		goto m
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ed {
		goto m
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ee
	if ee != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
m:
	if L == 0 {
		goto n
	}
	ef = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ef {
		goto n
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eg
	if eg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aH == 0 {
		goto o
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eh {
		goto o
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ei
	if ei != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
o:
	if N == 0 {
		goto p
	}
	ej = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ej {
		goto p
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ek
	if ek != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	el = m.G1
	Fn11657(m, el+4687, aD, el+2701)
	a = m.M
	A = aA
	B = 0
	u = aB
	C = aC
	v = aE
f:
	em = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < em {
		goto Z
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = en
	if en != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	eo = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eo {
		goto aa
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ep
	if ep != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aa:
	if v == 0 {
		goto q
	}
	eq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eq {
		goto q
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = er
	if er != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if u == 0 {
		goto r
	}
	es = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < es {
		goto r
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = et
	if et != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aI == 0 {
		goto s
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eu {
		goto s
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ev
	if ev != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
s:
	ew = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ew {
		goto ab
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ex
	if ex != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ab:
	ey = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ey {
		O = B
		goto d
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ez
	if ez != 0 {
		O = B
		goto d
	}
	eA = B
	goto K
az:
	bj = l2
	goto aA
ac:
	L = d7
	aA = e
	N = d8
	aB = d9
	aC = d
	aD = ea
	aE = 0
	goto k
a:
	d7 = q
	d8 = r
	d9 = 0
	ea = s
	goto ac
h:
	d6 = 0
	q = d6
	r = d6
	s = 381
	goto a
aM:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto ad
	}
	eP = m.G17
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_GivenExceptionMatches(m, bF, eQ)
	a = m.M
	if eR != 0 {
		goto ba
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	q = aN
	r = aN
	s = 381
	goto a
aG:
	if t == 0 {
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bD {
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bE
	if bE != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
bb:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 4706
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 102944
	eM = m.G15
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, am+102398, b)
	a = m.M
	goto b
O:
	if l2 < 1 {
		goto bb
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bx {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bx + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	P = al
	goto g
aE:
	bo = l2
	goto aF
ad:
	aO = Fn11664(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aO
	if aO == 0 {
		goto h
	}
	E = aO
	goto aO
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
aP:
	aP = m.Env.PySequence_Tuple(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	if aP == 0 {
		goto h
	}
	Q = aP
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	eW = m.G9
	bJ = Fn11651(m, eW, b+108, -2147483647)
	a = m.M
	if bJ != 0 {
		F = bJ
		goto aT
	}
	q = 0
	r = bI
	s = 381
	goto a
ae:
	q = F
	r = bM
	s = 381
	goto a
aU:
	aR = m.Env.PyObject_Call(m, E, Q, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aR
	if aR != 0 {
		f = aR
		goto aW
	}
	bM = 0
	goto ae
i:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	bM = bL
	goto ae
aV:
	e0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e0 != 0 {
		goto i
	}
	e1 = m.G1
	e2 = m.G16
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	m.Env.PyErr_SetString(m, e3, e1+42561)
	a = m.M
	goto i
t:
	d4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d4 {
		goto af
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d5
	if d5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
af:
	bh = 0
	gl = Fn11750(m)
	a = m.M
	if gl == bh {
		goto bd
	}
	q = G
	r = bh
	s = aq
	goto a
aY:
	aq = 381
	k = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if k != 0 {
		goto be
	}
	ca = 0
	q = ca
	r = ca
	s = aq
	goto a
bf:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < b5 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = b5 + 1
bg:
	ad = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < b6 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = b6 + 1
bh:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	b7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b7 {
		aV = ad
		aW = ae
		aX = ap
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = b7 + 1
	aV = ad
	aW = ae
	aX = ap
	goto T
S:
	if ac < 4 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	e8 = m.G1
	e9 = m.G35
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_Format(m, fa, e8+102482, b+32)
	a = m.M
	b1 = 0
	q = b1
	r = b1
	s = 381
	goto a
aX:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b0 == 3 {
		goto bf
	}
	ac = b0
	goto S
bi:
	aU = 0
	b2 = 381
	if !(aU <= ac) {
		q = 0
		r = aU
		s = b2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	b3 = m.G1
	if ac == 1 {
		goto bj
	}
	b4 = 21592
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b3 + b4
	fc = m.G35
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, b3+44210, b+48)
	a = m.M
	q = 0
	r = aU
	s = b2
	goto a
bj:
	b4 = 102944
	goto bk
be:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		goto ag
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	if cc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ag:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cd
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(fg)+112))
	G = m.T0[ar].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if G == 0 {
		bf = cd
		bg = ff + 21592
		goto t
	}
	af = m.T0[ar].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	fh = m.G1
	if af == 0 {
		bf = 1
		bg = fh + 102944
		goto t
	}
	ag = m.T0[ar].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	fi = m.G1
	if ag == 0 {
		bf = 2
		bg = fi + 21592
		goto t
	}
	ce = 0
	fj = m.T0[ar].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	fk = Fn11749(m, fj, 3)
	a = m.M
	if !(ce <= fk) {
		d7 = G
		d8 = k
		d9 = ce
		ea = aq
		goto ac
	}
	cf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cf {
		g = af
		c = ag
		j = G
		goto j
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cg
	if cg != 0 {
		g = af
		c = ag
		j = G
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = af
	c = ag
	j = G
	goto j
a2:
	fo = m.Env.PyObject_GetAttr(m, P, cm)
	a = m.M
	aY = fo
	goto a3
e:
	x = 0
	y = aa
	z = c
	goto c
a6:
	a1 = m.Env.PySequence_Tuple(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	if a1 == 0 {
		aa = ah
		goto e
	}
	ai = a1
	goto a8
a9:
	fA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fB = m.G9
	if fA != fB {
		goto bl
	}
	a2 = m.Env.PyDict_Copy(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a2
	if a2 != 0 {
		S = a2
		goto ah
	}
bm:
	x = p
	y = 0
	z = c
	goto c
ah:
	T = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fD = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(fD)+64))
	if cw == 0 {
		goto bn
	}
	fE = m.G1
	fF = m.Env.Py_EnterRecursiveCall(m, fE+10679)
	a = m.M
	if fF != 0 {
		goto u
	}
	a5 = m.T0[cw].(func(*base.Module, int32, int32, int32) int32)(m, T, p, S)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a5 == 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	w = a5
bp:
	cy = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cy {
		goto ai
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cz
	if cz != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cA {
		goto aj
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cB
	if cB != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	cC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cC {
		goto ak
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cD
	if cD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ak:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a7
	fK = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[397])))
	H = m.Env.X_PyType_Lookup(m, cE, cF)
	a = m.M
	if H == a7 {
		goto bq
	}
	fL = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(fL)+136))
	if cG != 0 {
		goto br
	}
	cH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cH {
		h = H
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cH + 1
	h = H
al:
	fO = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[398])))
	I = m.Env.X_PyType_Lookup(m, cK, cL)
	a = m.M
	if I == 0 {
		goto bs
	}
	cM = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+136))
	if cN != 0 {
		goto bt
	}
	cO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cO {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cO + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	cP = cM
	J = I
bv:
	fQ = m.G28
	if cP == fQ {
		goto bw
	}
	U = 0
	aj = J
	cU = b + 108
	cV = -2147483648
bx:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	i = Fn11651(m, aj, cU, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	if U == cW {
		goto v
	}
	cX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cX {
		goto v
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cY
	if cY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
v:
	cZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cZ {
		goto am
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c0
	if c0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
am:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c1
	if i == c1 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	c2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < c2 {
		goto an
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = c3
	if c3 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
an:
	ak = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	a9 = fR
by:
	K = *(*int32)(unsafe.Add(a, uint32(a9)))
	if K == 0 {
		goto bz
	}
	fS = m.G5
	if K != fS {
		goto bA
	}
bz:
	c4 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if c4 != 0 {
		a9 = c4
		goto by
	}
	ba = 0
	av = ba
	l = ba
	n = ba
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	c7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c7 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c7 + 1
bC:
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c8
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	aw = m.Env.PyObject_VectorcallMethod(m, fV, b+104, int32(-2147483647), c8)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c9 {
		goto ao
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = da
	if da != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ao:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = db
	if aw == db {
		goto bD
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = av
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dd
	if ax == dd {
		goto x
	}
	de = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < de {
		goto x
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = df
	if df != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
x:
	if l == 0 {
		goto y
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dg {
		goto y
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dh
	if dh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if n == 0 {
		goto z
	}
	di = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < di {
		goto z
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dj
	if dj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	fW = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[400])))
	fX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(fX)+64))
	if dl != 0 {
		goto bE
	}
	fY = m.Env.PyObject_Call(m, h, dk, int32(0))
	a = m.M
	Z = fY
ap:
	dX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dX {
		goto aq
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dY
	if dY != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aq:
	if Z != 0 {
		goto bF
	}
	dZ = 0
	L = dZ
	aA = g
	N = dZ
	aB = i
	aC = c
	aD = aZ
	aE = j
	goto k
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	fC = m.G9
	a4 = Fn11651(m, fC, b+108, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a4
	if a4 == a3 {
		x = p
		y = a3
		z = c
		goto c
	}
	S = a4
	goto ah
bn:
	a6 = m.Env.PyObject_Call(m, T, p, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6
	if a6 == 0 {
		goto bm
	}
	w = a6
	goto bp
u:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cx
	x = p
	y = cx
	z = c
	goto c
bo:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG != 0 {
		goto u
	}
	fH = m.G1
	fI = m.G16
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	m.Env.PyErr_SetString(m, fJ, fH+42561)
	a = m.M
	goto u
br:
	cI = m.T0[cG].(func(*base.Module, int32, int32, int32) int32)(m, H, w, cE)
	a = m.M
	if cI != 0 {
		h = cI
		goto al
	}
	cJ = 0
	x = cJ
	y = cJ
	z = c
	goto c
bq:
	fM = m.G4
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	m.Env.PyErr_SetObject(m, fN, cF)
	a = m.M
	x = 0
	y = a7
	z = c
	goto c
w:
	be = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d2 {
		aa = be
		goto e
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d3
	if d3 != 0 {
		aa = be
		goto e
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	x = 0
	y = be
	z = c
	goto c
bs:
	gj = m.G4
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	m.Env.PyErr_SetObject(m, gk, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto w
bt:
	at = m.T0[cN].(func(*base.Module, int32, int32, int32) int32)(m, I, w, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	if at == 0 {
		goto w
	}
	fP = *(*int32)(unsafe.Add(a, uint32(at)+4))
	cP = fP
	J = at
	goto bv
bw:
	au = *(*int32)(unsafe.Add(a, uint32(J)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cQ {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cQ + 1
bG:
	cR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cR {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cR + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	cS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cS {
		goto ar
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cT
	if cT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ar:
	U = a8
	aj = au
	cU = b + 104
	cV = 1
	goto bx
bA:
	c5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c5 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = c5 + 1
bI:
	bb = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < c6 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = c6 + 1
bJ:
	fT = m.Env.PyException_GetTraceback(m, K)
	a = m.M
	av = K
	l = bb
	n = fT
	goto bB
bE:
	gd = m.G1
	ge = m.Env.Py_EnterRecursiveCall(m, gd+10679)
	a = m.M
	if ge != 0 {
		goto as
	}
	dW = m.T0[dl].(func(*base.Module, int32, int32, int32) int32)(m, h, dk, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dW != 0 {
		Z = dW
		goto ap
	}
	gf = m.Env.PyErr_Occurred(m)
	a = m.M
	if gf != 0 {
		goto as
	}
	gg = m.G1
	gh = m.G16
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	m.Env.PyErr_SetString(m, gi, gg+42561)
	a = m.M
as:
	Z = 0
	goto ap
bD:
	dm = m.G1
	Fn11657(m, dm+4687, 383, dm+2701)
	a = m.M
	Fn11752(m, ak, b+116, b+124, b+120)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	Y = m.Env.PyTuple_FromArray(m, b+104, int32(3))
	a = m.M
	if Y == 0 {
		goto A
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(fZ)+64))
	if dn != 0 {
		goto bK
	}
	f0 = m.Env.PyObject_Call(m, h, Y, int32(0))
	a = m.M
	o = f0
at:
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dp {
		goto au
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dq
	if dq != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
au:
	dr = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dr {
		goto av
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ds
	if ds != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
av:
	if o == 0 {
		goto A
	}
	f7 = m.G23
	if o == f7 {
		goto aw
	}
	f8 = m.G24
	if o == f8 {
		goto aw
	}
	f9 = m.G5
	if o != f9 {
		goto bL
	}
aw:
	ga = m.G23
	bc = base.B2i32(o == ga)
bM:
	dt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dt {
		goto ax
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = du
	if du != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ax:
	if bc < 0 {
		goto A
	}
	if bc != 0 {
		goto bN
	}
	gc = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn11680(m, gc, V, W, X)
	a = m.M
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bd
A:
	dv = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = av
	if ay == 0 {
		goto B
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dw {
		goto B
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dx
	if dx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
B:
	if l == 0 {
		goto C
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dy {
		goto C
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dz
	if dz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	dA = 0
	if n == dA {
		goto D
	}
	dB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dB {
		goto D
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dC
	if dC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	L = 0
	aA = g
	N = dA
	aB = i
	aC = c
	aD = aZ
	aE = j
	goto k
bN:
	if V == 0 {
		goto E
	}
	dD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dD {
		goto E
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dE
	if dE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
E:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dF
	if W == dF {
		goto F
	}
	dG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dG {
		goto F
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dH
	if dH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dI
	if X == dI {
		goto G
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dJ {
		goto G
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dK
	if dK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
G:
	dL = *(*int32)(unsafe.Add(a, uint32(ak)+92))
	az = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = av
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dM
	if az == dM {
		goto H
	}
	dN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dN {
		goto H
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dO
	if dO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
H:
	if l == 0 {
		goto I
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dP {
		goto I
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dQ
	if dQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	if n == 0 {
		goto J
	}
	dR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dR {
		goto J
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dS
	if dS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
J:
	dT = m.G5
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < dU {
		A = g
		B = dT
		u = i
		C = c
		v = j
		goto f
	}
	dV = m.G5
	*(*int32)(unsafe.Add(a, uint32(dV))) = dU + 1
	A = g
	B = dV
	u = i
	C = c
	v = j
	goto f
bK:
	f1 = m.G1
	f2 = m.Env.Py_EnterRecursiveCall(m, f1+10679)
	a = m.M
	if f2 != 0 {
		goto ay
	}
	do = m.T0[dn].(func(*base.Module, int32, int32, int32) int32)(m, h, Y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if do != 0 {
		o = do
		goto at
	}
	f3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f3 != 0 {
		goto ay
	}
	f4 = m.G1
	f5 = m.G16
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	m.Env.PyErr_SetString(m, f6, f4+42561)
	a = m.M
ay:
	o = 0
	goto at
bL:
	gb = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bc = gb
	goto bM
bF:
	d0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d0 {
		A = g
		B = aw
		u = i
		C = c
		v = j
		goto f
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d1
	if d1 != 0 {
		A = g
		B = aw
		u = i
		C = c
		v = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	A = g
	B = aw
	u = i
	C = c
	v = j
	goto f
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	gm = m.G1
	gn = m.G35
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_Format(m, gp, gm+44210, b+64)
	a = m.M
	q = G
	r = bh
	s = aq
	goto a
}
