//go:build !arm64 && !amd64

package p73

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p72"
	"unsafe"
)

func Fn1023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL + 72838
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aL + 104833
	fK = m.G12
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, aL+104287, b+16)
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
	Fn868(m, cl+72819, 222, cl+2649)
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
	fW = m.G21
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
	g = Fn878(m, ak, cv, cu)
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
	fX = m.G31
	if cA == fX {
		goto aG
	}
	fY = m.G32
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
	gg = m.G21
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
	d = Fn878(m, aq, c6, c7)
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
	Fn868(m, eG+72819, ad, eG+2649)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM + 72838
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM + 104833
	fN = m.G12
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, aM+104287, b+48)
	a = m.M
	goto b
K:
	if l2 != 1 {
		goto aB
	}
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 72838
	fG = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fG
	fH = m.G12
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, bb+96090, b)
	a = m.M
	goto b
L:
	fs = m.G1
	ft = Fn1009(m, l3, l1+l2<<2, b+224, b+192, l2, a9, fs+72838)
	a = m.M
	if ft < 0 {
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bT != 0 {
		bW = bT
		goto aP
	}
	fu = m.G9
	bU = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < bU {
		goto aQ
	}
	fv = m.G9
	*(*int32)(unsafe.Add(a, uint32(fv))) = bU + 1
aQ:
	bV = m.G9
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b8 + 72838
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fC
	fD = m.G12
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_Format(m, fE, b8+96090, b+80)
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
	Fn868(m, e0+72819, ai, e0+2649)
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
	g5 = Fn1018(m)
	a = m.M
	if g5 != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eH
	eK = m.G1
	if D != 0 {
		goto a0
	}
	eL = 21920
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eK + eL
	g6 = m.G22
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_Format(m, g7, eK+45284, b+176)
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
	gy = m.G9
	if o == gy {
		goto af
	}
	gz = m.G10
	if o == gz {
		goto af
	}
	gA = m.G5
	if o != gA {
		goto a4
	}
af:
	gB = m.G9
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
	gD = m.G21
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
	Fn868(m, df+72819, 248, df+2649)
	a = m.M
	C = 0
	goto j
aD:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto bc
	}
	fS = m.G16
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, co, fT)
	a = m.M
	if fU == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cp = Fn871(m, bd)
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
	f1 = m.G22
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, f0+104371, b+144)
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
	cJ = 21920
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cI + cJ
	f4 = m.G22
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_Format(m, f5, cI+45284, b+160)
	a = m.M
	bJ = bh
	bK = cH
	goto E
bk:
	cJ = 104833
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
	f9 = Fn1016(m, f8, 2)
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
	gc = m.G16
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, c0, gd)
	a = m.M
	if ge == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	c1 = Fn871(m, bm)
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
	gh = m.G9
	if d == gh {
		goto ak
	}
	gi = m.G10
	if d == gi {
		goto ak
	}
	gj = m.G5
	if d != gj {
		goto bp
	}
ak:
	gk = m.G9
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
	gn = m.G9
	dn = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < dn {
		goto br
	}
	gp = m.G9
	*(*int32)(unsafe.Add(a, uint32(gp))) = dn + 1
br:
	do = *(*int32)(unsafe.Add(a, uint32(n)))
	gq = m.G9
	if 1073741823 < do {
		f = gq
		goto H
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dp
	gr = m.G9
	if dp != 0 {
		f = gr
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	gs = m.G9
	f = gs
	goto H
a3:
	ds = m.Env.PyErr_Occurred(m)
	a = m.M
	if ds == 0 {
		goto bs
	}
	gv = m.G16
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_GivenExceptionMatches(m, ds, gw)
	a = m.M
	if gx == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	dt = Fn871(m, bp)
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
	gF = m.G31
	if dQ == gF {
		goto bw
	}
	gG = m.G32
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
	g0 = Fn1018(m)
	a = m.M
	if g0 != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz
	g1 = m.G1
	g2 = m.G22
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, g1+45284, b+128)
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
	gK = m.G22
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_Format(m, gL, gJ+104371, b+96)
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
	d0 = 21920
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dZ + d0
	gN = m.G22
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_Format(m, gO, dZ+45284, b+112)
	a = m.M
	G = d
	H = c
	I = e
	J = dY
	K = f
	goto d
bI:
	d0 = 104833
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
		bz = gQ + 21920
		bA = eb
		goto J
	}
	gS = m.G1
	T = m.T0[a0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if T == 0 {
		by = 1
		bz = gS + 104833
		bA = 0
		goto J
	}
	gT = m.G1
	ax = m.T0[a0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ax == 0 {
		by = 2
		bz = gT + 21920
		bA = T
		goto J
	}
	gU = m.T0[a0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	gV = Fn1016(m, gU, 3)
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
	eL = 104833
	goto a1
}
func Fn1747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bL, eX, b, eY, bd, be, bM, eZ, e0, I, aQ, e1, e2, e3, aR, bN int32
	var aj, bf, bO, aS, bP, e4, bQ, bR, ak, e5, aT, e6, e7, e8, bS, bT int32
	var e9, bU, bV, bW, bX, bY, bZ, b0, c, b1, b2, fa, bg, fb, al, b3 int32
	var b4, fc, fd, fe, b5, w, ff, fg, bh, bi, b6, b7, b8, b9, ca, am int32
	var Z, cb, fh, e, cc, cd, ce, cf, fi, fj, fk, fl, cg, ch, ci, J int32
	var cj, fm, fn, ck, an, cl, cm, cn, bj, co, fo, cp, fp, bk, fq, ao int32
	var cq, cr, fr, fs, ft, cs, x, fu, fv, bl, bm, ct, cu, cv, cw, cx int32
	var ap, aa, cy, fw, d, cz, cA, cB, cC, y, cD, fx, bn, fy, aq, cE int32
	var cF, cG, fz, fA, fB, bo, fC, ar, bp, cH, cI, fD, bq, fE, as, cJ int32
	var cK, fF, fG, fH, cL, t, cM, fI, br, fJ, at, cN, cO, fK, fL, fM int32
	var cP, u, aU, ab, au, fN, fO, bs, bt, cQ, cR, cS, cT, ac, av, cU int32
	var cV, bu, cW, cX, cY, cZ, c0, c1, aV, z, fP, c2, c3, c4, fQ, fR int32
	var fS, fT, fU, fV, fW, ad, c5, c6, fX, c7, c8, ae, c9, da, bv, aW int32
	var db, dc, dd, bw, de, df, dg, dh, aX, aY, aZ, di, dj, a0, dk, fY int32
	var dl, dm, K, fZ, f0, dn, do, dp, dq, C, dr, ds, f1, aw, f2, f3 int32
	var f4, f5, f6, r, dt, du, f7, f8, dv, ax, a1, dw, dx, dy, dz, dA int32
	var f9, a2, bx, dB, f, dC, A, ga, gb, gc, gd, ge, by, dD, dE, v int32
	var a3, dF, gf, bz, gg, ay, dG, dH, gh, gi, gj, dI, L, dJ, dK, dL int32
	var dM, dN, dO, gk, bA, gl, az, dP, dQ, gm, gn, gp, dR, D, dS, gq int32
	var gr, af, dT, dU, dV, dW, dX, dY, gs, gt, E, gu, dZ, gv, d0, gw int32
	var gx, s, d1, d2, d3, gy, gz, F, gA, d4, gB, d5, gC, gD, ag, d6 int32
	var d7, gE, gF, bB, bC, d8, d9, ea, eb, ec, ed, bD, aA, ee, ef, eg int32
	var eh, ei, ah, G, ej, gG, gH, gI, a4, ek, gJ, gK, gL, a5, el, em int32
	var en, gM, gN, gO, eo, gP, bE, gQ, gR, bF, ep, gS, gT, gU, gV, B int32
	var gW, gX, bG, bH, eq, er, es, et, eu, aB, ev, ai, ew, ex, ey, ez int32
	var eA, eB, eC, N, O, P, H, Q, R, S, eD, eE, T, U, V, W int32
	var X, Y, eF, eG, aC, aD, aE, aF, aG, a6, a7, a8, a9, ba, eH, eI int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, eJ, eK, bI, bJ, bK, eL, g, h int32
	var i, j, k, eM, l, n, q, o, p, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, bb, eV, eW, aP int32
	var gY, bc int64
	_, _, _, _, _ = e3, e5, e8, fU, fZ
	bL = 0
	eX = m.G0
	b = eX - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	eY = m.G1
	gY = *(*int64)(unsafe.Add(a, uint32(eY)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gY
	if l3 == bL {
		goto y
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bd < 0 {
		goto c
	}
	if bd == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT + 21312
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT + 104833
	e6 = m.G12
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, aT+104287, b+16)
	a = m.M
c:
	b0 = m.G1
	Fn1622(m, b0+21293, 218, b0+2331)
	a = m.M
	aP = 0
e:
	m.G0 = b + 96
	return aP
b:
	if l == 0 {
		goto h
	}
	eN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eN {
		goto h
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eO
	if eO != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	if n == 0 {
		goto i
	}
	eP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eP {
		goto i
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eQ
	if eQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	if o == 0 {
		goto j
	}
	eR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eR {
		goto j
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eS
	if eS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	eT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eT {
		goto A
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eU
	if eU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bb == 0 {
		aP = p
		goto e
	}
	eV = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eV {
		aP = p
		goto e
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eW
	if eW != 0 {
		aP = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	aP = p
	goto e
a:
	eM = m.G1
	Fn1622(m, eM+21293, k, eM+2331)
	a = m.M
	l = g
	n = h
	q = i
	o = j
	p = 0
	goto b
k:
	eL = 0
	g = eL
	h = eL
	i = bI
	j = bJ
	k = bK
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	b1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = b1 + 1
aC:
	b2 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[15])))
	bg = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[16])))
	fb = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fa, bg, fb)
	a = m.M
	if al == 0 {
		goto aD
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < b3 {
		w = al
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = b3 + 1
	w = al
C:
	ff = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fg = m.G21
	if ff == fg {
		goto aE
	}
	ca = b + 76
	am = w
	Z = 0
	cb = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	fh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fh
	e = Fn1628(m, am, ca, cb)
	a = m.M
	if Z == 0 {
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cc {
		goto l
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cd
	if cd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	ce = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ce {
		goto D
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cf
	if cf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
D:
	if e == 0 {
		goto m
	}
	fi = m.G9
	if e == fi {
		goto E
	}
	fj = m.G10
	if e == fj {
		goto E
	}
	fk = m.G5
	if e != fk {
		goto aG
	}
E:
	fl = m.G9
	ci = base.B2i32(e == fl)
aH:
	if ci == 0 {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cj {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cj + 1
aI:
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[17])))
	ck = m.Env.PyObject_HasAttrWithError(m, J, fn)
	a = m.M
	if ck != -1 {
		goto aJ
	}
	an = 0
	N = an
	O = an
	P = an
	H = J
	Q = 229
	R = an
	S = an
d:
	eD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eD {
		goto G
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eE
	if eE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	if P == 0 {
		aC = N
		aD = O
		aE = Q
		aF = R
		aG = S
		goto n
	}
	T = N
	U = O
	V = P
	W = Q
	X = R
	Y = S
f:
	eF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eF {
		aC = T
		aD = U
		aE = W
		aF = X
		aG = Y
		goto n
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eG
	if eG != 0 {
		aC = T
		aD = U
		aE = W
		aF = X
		aG = Y
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	aC = T
	aD = U
	aE = W
	aF = X
	aG = Y
n:
	if aG == 0 {
		aH = aC
		aI = aD
		aJ = aE
		aK = aF
		goto o
	}
	a6 = aC
	a7 = aD
	a8 = aE
	a9 = aF
	ba = aG
aK:
	eH = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eH {
		aH = a6
		aI = a7
		aJ = a8
		aK = a9
		goto o
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eI
	if eI != 0 {
		aH = a6
		aI = a7
		aJ = a8
		aK = a9
		goto o
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	aH = a6
	aI = a7
	aJ = a8
	aK = a9
o:
	if aK == 0 {
		g = e
		h = aH
		i = c
		j = aI
		k = aJ
		goto a
	}
	aL = aH
	aM = aI
	aN = aJ
	aO = aK
H:
	eJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eJ {
		g = e
		h = aL
		i = c
		j = aM
		k = aN
		goto a
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eK
	if eK != 0 {
		g = e
		h = aL
		i = c
		j = aM
		k = aN
		goto a
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	g = e
	h = aL
	i = c
	j = aM
	k = aN
	goto a
I:
	e9 = *(*int32)(unsafe.Add(a, uint32(aS)+152))
	bU = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, aS, 0)
	a = m.M
	if bU != 0 {
		c = bU
		goto B
	}
	bV = 0
	bW = 218
	bX = m.G5
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < bY {
		bI = bX
		bJ = bV
		bK = bW
		goto k
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = bY + 1
	bI = bZ
	bJ = bV
	bK = bW
	goto k
aL:
	if I == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bS {
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bT
	if bT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
p:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	bO = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[13])))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[14])))
	if bP < 1 {
		goto I
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	if e4 != 12 {
		goto I
	}
	bQ = m.G1
	bR = bP + -1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[14]))) = bR
	ak = *(*int32)(unsafe.Add(a, uint32(bQ+885844+bR<<2)+1476))
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ak))) = 0
	e5 = m.Env.PyObject_Init(m, ak, aS)
	a = m.M
	m.Env.PyObject_GC_Track(m, ak)
	a = m.M
	c = ak
	goto B
y:
	if l2 != 1 {
		goto aB
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bN {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bN + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	aj = aR
	goto p
z:
	eZ = m.G1
	e0 = Fn1721(m, l3, l1+l2<<2, b+72, b+68, l2, bd, eZ+21312)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if e0 < 0 {
		goto aL
	}
	if l2 != 0 {
		aj = I
		goto p
	}
	if I != 0 {
		aj = I
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ + 21312
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ + 104833
	e1 = m.G12
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, aQ+104287, b+48)
	a = m.M
	goto c
aA:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bM {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bM + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	goto z
m:
	bI = c
	bJ = 0
	bK = 228
	goto k
aD:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto aO
	}
	fc = m.G16
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, b4, fd)
	a = m.M
	if fe == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	b5 = Fn1634(m, bg)
	a = m.M
	if b5 == 0 {
		goto m
	}
	w = b5
	goto C
aE:
	bh = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < b6 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = b6 + 1
aP:
	b7 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < b7 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = b7 + 1
aQ:
	b8 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b8 {
		goto J
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b9
	if b9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	ca = b + 72
	am = bh
	Z = bi
	cb = 2
	goto aF
aG:
	cg = 0
	ch = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if cg <= ch {
		ci = ch
		goto aH
	}
	g = e
	h = 0
	i = c
	j = cg
	k = 229
	goto a
aR:
	cp = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[15])))
	bk = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[18])))
	fq = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, fp, bk, fq)
	a = m.M
	if ao == 0 {
		goto aS
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cq {
		x = ao
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cq + 1
	x = ao
K:
	fu = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fv = m.G21
	if fu == fv {
		goto aT
	}
	cx = b + 76
	ap = x
	aa = 0
	cy = -2147483647
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	fw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fw
	d = Fn1628(m, ap, cx, cy)
	a = m.M
	if aa == 0 {
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cz {
		goto q
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA
	if cA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
q:
	cB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cB {
		goto L
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cC
	if cC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
L:
	y = 0
	if d == y {
		eC = y
		goto M
	}
	cD = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[15])))
	bn = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[19])))
	fy = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, fx, bn, fy)
	a = m.M
	if aq == 0 {
		goto aV
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cE < 1073741824 {
		goto aW
	}
	if e == aq {
		goto r
	}
N:
	dj = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[20])))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[21])))
	if dk < 1 {
		goto O
	}
	fY = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if fY != 32 {
		goto O
	}
	dl = m.G1
	dm = dk + -1
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[21]))) = dm
	K = *(*int32)(unsafe.Add(a, uint32(dl+885844+dm<<2)+1512))
	bc = 0
	*(*int64)(unsafe.Add(a, uint32(K)+24)) = bc
	*(*int64)(unsafe.Add(a, uint32(K)+16)) = bc
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = bc
	*(*int64)(unsafe.Add(a, uint32(K))) = bc
	fZ = m.Env.PyObject_Init(m, K, a0)
	a = m.M
	m.Env.PyObject_GC_Track(m, K)
	a = m.M
	C = K
aX:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = c
	dr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dr {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dr + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = d
	ds = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ds {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ds + 1
aZ:
	f1 = m.G2
	aw = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[22])))
	f3 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[23])))
	f4 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[24])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[25])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[26])))
	r = Fn1749(m, f2, f1+835, f3, C, f4, f5, f6)
	a = m.M
	if r == 0 {
		ax = C
		goto s
	}
	dt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dt {
		goto P
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = du
	if du != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	f7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f8 = m.G31
	if f7 != f8 {
		goto a0
	}
	dv = *(*int32)(unsafe.Add(a, uint32(r)))
	if dv <= 1073741823 {
		goto a1
	}
	f = r
t:
	dC = 244
	A = m.Env.PyObject_RichCompare(m, f, d, int32(2))
	a = m.M
	if A == 0 {
		g = e
		h = d
		i = c
		j = f
		k = dC
		goto a
	}
	ga = m.G9
	if A == ga {
		goto Q
	}
	gb = m.G10
	if A == gb {
		goto Q
	}
	gc = m.G5
	if A != gc {
		goto a2
	}
Q:
	gd = m.G9
	by = base.B2i32(A == gd)
a3:
	dD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dD {
		goto R
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dE
	if dE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
R:
	if by < 0 {
		g = e
		h = d
		i = c
		j = f
		k = dC
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if by == 0 {
		goto a4
	}
	if 1073741823 < a3 {
		l = e
		n = d
		q = c
		o = f
		p = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a3 + 1
a5:
	gS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = e
	n = d
	q = c
	o = f
	p = gS
	goto b
F:
	cn = 0
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	co = *(*int32)(unsafe.Add(a, uint32(bj)))
	if co <= 1073741823 {
		goto a6
	}
	l = e
	n = 0
	q = c
	o = cn
	p = bj
	goto b
aJ:
	cl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cl {
		goto S
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cm
	if cm != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	if ck != 0 {
		goto aR
	}
	goto F
a6:
	*(*int32)(unsafe.Add(a, uint32(bj))) = co + 1
	fo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = e
	n = 0
	q = c
	o = cn
	p = fo
	goto b
M:
	g = e
	h = 0
	i = c
	j = eC
	k = 232
	goto a
T:
	eC = 0
	goto M
aS:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto a7
	}
	fr = m.G16
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_GivenExceptionMatches(m, cr, fs)
	a = m.M
	if ft == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	cs = Fn1634(m, bk)
	a = m.M
	if cs == 0 {
		goto T
	}
	x = cs
	goto K
aT:
	bl = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ct {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ct + 1
a8:
	cu = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cu {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cu + 1
a9:
	cv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cv {
		goto U
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cw
	if cw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	cx = b + 72
	ap = bl
	aa = bm
	cy = 2
	goto aU
r:
	cI = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[15])))
	bq = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[19])))
	fE = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, fD, bq, fE)
	a = m.M
	if as == 0 {
		goto ba
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cJ {
		t = as
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cJ + 1
	t = as
V:
	cM = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[15])))
	br = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[27])))
	fJ = *(*int32)(unsafe.Add(a, uint32(br)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, fI, br, fJ)
	a = m.M
	if at == 0 {
		goto bb
	}
	cN = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cN {
		u = at
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cN + 1
	u = at
W:
	aU = 0
	ab = 236
	au = Fn1731(m, d, aU, aU)
	a = m.M
	if au == aU {
		aX = ab
		aY = u
		aZ = aU
		goto g
	}
	fN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fO = m.G21
	if fN == fO {
		goto bc
	}
	ac = 0
	av = u
	cU = b + 76
	cV = -2147483647
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	bu = Fn1628(m, av, cU, cV)
	a = m.M
	if ac == 0 {
		goto u
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cW {
		goto u
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cX
	if cX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
u:
	cY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cY {
		goto X
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cZ
	if cZ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
X:
	c0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c0 {
		goto Y
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c1
	if c1 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Y:
	aV = 0
	if bu == aV {
		dg = aV
		goto Z
	}
	z = m.Env.PyList_New(m, int32(1))
	a = m.M
	if z == 0 {
		aX = ab
		aY = aV
		aZ = bu
		goto g
	}
	fP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(fP))) = bu
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+56))
	if c3 == 0 {
		goto be
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	if c4 != 0 {
		goto bf
	}
be:
	fQ = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = fQ
	fR = m.G1
	fS = m.G12
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, fR+61493, b)
	a = m.M
bg:
	c5 = 0
	N = d
	O = c5
	P = z
	H = t
	Q = ab
	R = aV
	S = c5
	goto d
aa:
	if 1073741823 < bp {
		goto ab
	}
	cH = bp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cH
	if cH != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	if e != ar {
		goto N
	}
	goto r
aV:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto ac
	}
	fz = m.G16
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_GivenExceptionMatches(m, cG, fA)
	a = m.M
	if fB != 0 {
		goto bh
	}
	g = e
	h = d
	i = c
	j = y
	k = 235
	goto a
aW:
	cF = cE + 1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cF
	ar = aq
	bp = cF
	goto aa
ac:
	bo = Fn1634(m, bn)
	a = m.M
	if bo != 0 {
		goto bi
	}
	g = e
	h = d
	i = c
	j = y
	k = 235
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bi:
	fC = *(*int32)(unsafe.Add(a, uint32(bo)))
	ar = bo
	bp = fC
	goto aa
ab:
	if e != ar {
		goto N
	}
	goto r
ba:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto ad
	}
	fF = m.G16
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cK, fG)
	a = m.M
	if fH != 0 {
		goto bj
	}
	g = e
	h = d
	i = c
	j = y
	k = 236
	goto a
ad:
	cL = Fn1634(m, bq)
	a = m.M
	if cL != 0 {
		t = cL
		goto V
	}
	g = e
	h = d
	i = c
	j = y
	k = 236
	goto a
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
g:
	di = 0
	N = d
	O = di
	P = di
	H = t
	Q = aX
	R = aY
	S = aZ
	goto d
ae:
	dh = 0
	aX = 236
	aY = dh
	aZ = dh
	goto g
bb:
	cO = m.Env.PyErr_Occurred(m)
	a = m.M
	if cO == 0 {
		goto bk
	}
	fK = m.G16
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, cO, fL)
	a = m.M
	if fM == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cP = Fn1634(m, br)
	a = m.M
	if cP == 0 {
		goto ae
	}
	u = cP
	goto W
bc:
	bs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cQ {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cQ + 1
bl:
	cR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cR {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cR + 1
bm:
	cS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cS {
		goto af
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cT
	if cT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
af:
	ac = bt
	av = bs
	cU = b + 72
	cV = 2
	goto bd
Z:
	aX = ab
	aY = dg
	aZ = 0
	goto g
bn:
	c6 = 0
	fX = m.Env.PyList_Extend(m, z, ad)
	a = m.M
	if c6 <= fX {
		goto bo
	}
	N = d
	O = 0
	P = z
	H = t
	Q = ab
	R = ad
	S = c6
	goto d
bf:
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[28])))
	ad = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, d, fW)
	a = m.M
	if ad != 0 {
		goto bn
	}
	goto bg
bo:
	c7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c7 {
		goto ag
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c8
	if c8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ag:
	ae = m.Env.PyList_AsTuple(m, z)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < c9 {
		goto ah
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = da
	if da != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	bv = 0
	if ae == bv {
		dg = bv
		goto Z
	}
	aW = Fn1629(m, t, ae)
	a = m.M
	if aW == 0 {
		db = 0
		N = d
		O = db
		P = ae
		H = t
		Q = ab
		R = bv
		S = db
		goto d
	}
	dc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dc {
		goto ai
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dd
	if dd != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ai:
	bw = 0
	de = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < de {
		l = e
		n = d
		q = c
		o = bw
		p = aW
		goto b
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = df
	if df != 0 {
		l = e
		n = d
		q = c
		o = bw
		p = aW
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	l = e
	n = d
	q = c
	o = bw
	p = aW
	goto b
aj:
	if 1073741823 < bx {
		f = a2
		goto t
	}
	dB = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dB
	if dB != 0 {
		f = a2
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	f = a2
	goto t
a0:
	dA = m.Env.PySequence_Tuple(m, r)
	a = m.M
	if dA != 0 {
		goto bp
	}
	aL = d
	aM = 0
	aN = 239
	aO = r
	goto H
a1:
	dz = dv + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = dz
	a2 = r
	bx = dz
	goto aj
s:
	a1 = 240
	dw = m.G1
	Fn1622(m, dw+24999, a1, dw+2331)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dx {
		g = e
		h = d
		i = c
		j = y
		k = a1
		goto a
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dy
	if dy != 0 {
		g = e
		h = d
		i = c
		j = y
		k = a1
		goto a
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	g = e
	h = d
	i = c
	j = y
	k = a1
	goto a
O:
	f0 = *(*int32)(unsafe.Add(a, uint32(a0)+152))
	dn = m.T0[f0].(func(*base.Module, int32, int32) int32)(m, a0, 0)
	a = m.M
	if dn != 0 {
		C = dn
		goto aX
	}
	do = m.G5
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < dp {
		ax = do
		goto s
	}
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(dq))) = dp + 1
	ax = dq
	goto s
bp:
	f9 = *(*int32)(unsafe.Add(a, uint32(r)))
	a2 = dA
	bx = f9
	goto aj
a2:
	ge = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	by = ge
	goto a3
ak:
	eB = 0
	T = d
	U = f
	V = v
	W = 246
	X = eB
	Y = eB
	goto f
v:
	gW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gX = m.G21
	if gW == gX {
		goto bq
	}
	eu = b + 76
	aB = B
	ev = -2147483646
	ai = 0
br:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	ew = Fn1628(m, aB, eu, ev)
	a = m.M
	if ai == 0 {
		goto w
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ex {
		goto w
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ey
	if ey != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
w:
	ez = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ez {
		goto al
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eA
	if eA != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
al:
	if ew != 0 {
		l = e
		n = d
		q = c
		o = f
		p = ew
		goto b
	}
	g = e
	h = d
	i = c
	j = f
	k = 247
	goto a
bs:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn1624(m, ah, gT, gU, gV)
	a = m.M
	g = e
	h = d
	i = c
	j = f
	k = 253
	goto a
a4:
	if 1073741823 < a3 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a3 + 1
bt:
	dF = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[15])))
	bz = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[29])))
	gg = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, gf, bz, gg)
	a = m.M
	if ay == 0 {
		goto bu
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dG {
		L = ay
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dG + 1
	L = ay
am:
	dJ = m.Env.PyObject_IsInstance(m, v, L)
	a = m.M
	if dJ != -1 {
		goto bv
	}
	T = d
	U = f
	V = v
	W = 246
	X = L
	Y = 0
	goto f
bu:
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto bw
	}
	gh = m.G16
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_GivenExceptionMatches(m, dH, gi)
	a = m.M
	if gj == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	dI = Fn1634(m, bz)
	a = m.M
	if dI == 0 {
		goto ak
	}
	L = dI
	goto am
bv:
	dK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dK {
		goto an
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dL
	if dL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
an:
	dM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dM {
		goto ao
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dN
	if dN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ao:
	if dJ == 0 {
		goto bx
	}
	dO = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[15])))
	bA = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[29])))
	gl = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, gk, bA, gl)
	a = m.M
	if az == 0 {
		goto by
	}
	dP = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dP {
		B = az
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = dP + 1
	B = az
	goto v
bx:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dS {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = dS + 1
bz:
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[30])))
	af = Fn1625(m, gr)
	a = m.M
	if af != 0 {
		goto bA
	}
	aL = d
	aM = f
	aN = 248
	aO = D
	goto H
by:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto ap
	}
	gm = m.G16
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_GivenExceptionMatches(m, dQ, gn)
	a = m.M
	if gp != 0 {
		goto bB
	}
	g = e
	h = d
	i = c
	j = f
	k = 247
	goto a
ap:
	dR = Fn1634(m, bA)
	a = m.M
	if dR != 0 {
		B = dR
		goto v
	}
	g = e
	h = d
	i = c
	j = f
	k = 247
	goto a
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ap
bA:
	dT = m.Env.PyObject_IsInstance(m, D, af)
	a = m.M
	if dT == -1 {
		dU = 0
		N = d
		O = f
		P = dU
		H = af
		Q = 248
		R = D
		S = dU
		goto d
	}
	dV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dV {
		goto aq
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dW
	if dW != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	dX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dX {
		goto ar
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dY
	if dY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ar:
	if dT == 0 {
		goto bC
	}
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[31])))
	E = Fn1625(m, gt)
	a = m.M
	if E != 0 {
		goto bD
	}
	g = e
	h = d
	i = c
	j = f
	k = 250
	goto a
bC:
	ah = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn1620(m, ah, b+92, b+88, b+84)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ej {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ej + 1
bE:
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[17])))
	gI = m.Env.PyObject_SetAttr(m, G, gH, f)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if gI != -1 {
		goto bF
	}
	if 1073741823 < a4 {
		goto as
	}
	ek = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ek
	if ek != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
as:
	gJ = m.G4
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = Fn1621(m, ah, gK)
	a = m.M
	if gL == 0 {
		goto bs
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	el = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+88)) = el
	if a5 == el {
		goto x
	}
	em = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < em {
		goto x
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = en
	if en != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
x:
	gM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	gN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn1624(m, ah, gM, gN, gO)
	a = m.M
bG:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ep {
		l = e
		n = d
		q = c
		o = f
		p = bF
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ep + 1
	goto a5
bD:
	gu = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[32])))
	gv = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if d0 == 0 {
		goto bH
	}
	gw = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, E, dZ)
	a = m.M
	s = gw
bI:
	if s != 0 {
		goto bJ
	}
	d1 = 0
	T = d
	U = f
	V = E
	W = 250
	X = d1
	Y = d1
	goto f
bH:
	gx = m.Env.PyObject_GetAttr(m, E, dZ)
	a = m.M
	s = gx
	goto bI
bJ:
	d2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d2 {
		goto at
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d3
	if d3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
at:
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[33])))
	F = Fn1625(m, gz)
	a = m.M
	if F == 0 {
		a6 = d
		a7 = f
		a8 = 250
		a9 = 0
		ba = s
		goto aK
	}
	gA = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[34])))
	gB = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if d5 == 0 {
		goto bK
	}
	gC = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, F, d4)
	a = m.M
	ag = gC
bL:
	if ag != 0 {
		goto bM
	}
	T = d
	U = f
	V = F
	W = 250
	X = 0
	Y = s
	goto f
bK:
	gD = m.Env.PyObject_GetAttr(m, F, d4)
	a = m.M
	ag = gD
	goto bL
bM:
	d6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d6 {
		goto au
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d7
	if d7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
au:
	gE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gF = m.G21
	if gE == gF {
		goto bN
	}
	ec = b + 76
	ed = -2147483646
	bD = 0
	aA = s
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	ee = Fn1628(m, aA, ec, ed)
	a = m.M
	Fn1608(m, bD)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ef {
		goto av
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eg
	if eg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
av:
	eh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eh {
		goto aw
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ei
	if ei != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aw:
	if ee != 0 {
		l = e
		n = d
		q = c
		o = f
		p = ee
		goto b
	}
	g = e
	h = d
	i = c
	j = f
	k = 250
	goto a
bN:
	bB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(s)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < d8 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = d8 + 1
bP:
	d9 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < d9 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = d9 + 1
bQ:
	ea = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ea {
		goto ax
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eb
	if eb != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ax:
	ec = b + 72
	ed = 3
	bD = bC
	aA = bB
	goto bO
bF:
	if 1073741823 < a4 {
		goto ay
	}
	eo = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eo
	if eo != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ay:
	gP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn1608(m, gP)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bE
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn1608(m, gQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bE
	gR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn1608(m, gR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE
	goto bG
bq:
	bG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eq = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eq {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eq + 1
bR:
	er = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < er {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = er + 1
bS:
	es = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < es {
		goto az
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = et
	if et != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
az:
	eu = b + 72
	aB = bG
	ev = 3
	ai = bH
	goto br
}
func Fn3319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bT + 47858
	e6 = m.G13
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, bT+57119, b)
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
	Fn3081(m, eZ+45374, g, eZ+843)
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
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[35])))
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
	bU = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[36])))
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
	fg = m.G29
	if ag != fg {
		goto as
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = m.G29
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
	hs = m.G9
	if q == hs {
		goto B
	}
	ht = m.G10
	if q == ht {
		goto B
	}
	hu = m.G5
	if q != hu {
		goto au
	}
B:
	hv = m.G9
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
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = es + 45765
	hw = m.G13
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, es+57119, k+96)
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
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[37])))
	cu = Fn3313(m, c, fR)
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
	fJ = m.G9
	if A == fJ {
		goto F
	}
	fK = m.G10
	if A == fK {
		goto F
	}
	fL = m.G5
	if A != fL {
		goto aD
	}
F:
	fM = m.G9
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
	fk = m.G28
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
	fi = m.G28
	if b8 != fi {
		goto g
	}
	fj = Fn3322(m, l2, c)
	a = m.M
	B = fj
	goto e
aF:
	fv = m.G27
	if ag != fv {
		goto aH
	}
	if l2 == c {
		goto h
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fx = m.G27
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
	fl = m.G28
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
	fo = m.G29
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
	fq = m.G9
	if z == fq {
		goto G
	}
	fr = m.G10
	if z == fr {
		goto G
	}
	fs = m.G5
	if z != fs {
		goto aS
	}
G:
	ft = m.G9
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
	fz = m.G35
	if ag != fz {
		goto aU
	}
	if l2 == c {
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fA = m.G35
	if cn != fA {
		goto aV
	}
	fB = Fn3323(m, l2, c)
	a = m.M
	K = fB
	goto d
aU:
	fE = m.G36
	if ag != fE {
		goto g
	}
	if l2 == c {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fF = m.G36
	if co != fF {
		goto aW
	}
	fG = Fn3325(m, l2, c)
	a = m.M
	K = fG
	goto d
aV:
	fC = m.G36
	if cn != fC {
		goto g
	}
	fD = Fn3324(m, l2, c)
	a = m.M
	K = fD
	goto d
aW:
	fH = m.G35
	if co != fH {
		goto g
	}
	fI = Fn3326(m, l2, c)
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
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cv + 47858
	fS = m.G13
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, cv+57119, b+256)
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
	hp = m.G13
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.Env.PyErr_Format(m, hq, ho+57119, b+240)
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
		em = fV + 69645
		en = D
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = l1
	fW = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[38])))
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = cE + 45704
		fY = m.G13
		fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
		f0 = m.Env.PyErr_Format(m, fZ, cE+57119, b+16)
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
	f2 = m.G29
	if cF != f2 {
		goto a3
	}
	f3 = Fn3322(m, d, E)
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
	hm = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[38])))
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
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[37])))
	dY = Fn3316(m, l2, hf)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cY + 47858
	gh = m.G13
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, cY+57119, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cP + 47858
	gb = m.G13
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, cP+57119, b+224)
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
	f8 = Fn3205(m, f7)
	a = m.M
	br = f8
	goto a4
a3:
	f4 = m.G28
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
	gf = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[38])))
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
	cZ = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[39])))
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
	gp = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[40])))
	bt = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[41])))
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
	x = Fn3312(m, G, L, c5)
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
	gr = m.G16
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_GivenExceptionMatches(m, c3, gs)
	a = m.M
	if gt == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	c4 = Fn3084(m, bt)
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
	gu = m.G9
	if x == gu {
		goto W
	}
	gv = m.G10
	if x == gv {
		goto W
	}
	gw = m.G5
	if x != gw {
		goto bo
	}
W:
	gx = m.G9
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
	gy = m.G13
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = m.Env.PyErr_Format(m, gz, dg+57119, b+192)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = do + 47858
	gI = m.G13
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = m.Env.PyErr_Format(m, gJ, do+57119, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dh + 47858
	gD = m.G13
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_Format(m, gE, dh+57119, b+208)
	a = m.M
	e = d
	f = b
	g = 1201
	h = c
	i = N
	goto a
br:
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[42])))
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
	gG = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[38])))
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
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[43])))
	X = Fn3063(m, gQ)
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
	dp = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[39])))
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
	y = Fn3312(m, H, X, bu)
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
	gR = m.G9
	if y == gR {
		goto ab
	}
	gS = m.G10
	if y == gS {
		goto ab
	}
	gT = m.G5
	if y != gT {
		goto bC
	}
ab:
	gU = m.G9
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
	gV = m.G13
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, dC+57119, b+160)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dK + 47858
	g5 = m.G13
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, dK+57119, b+64)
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
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dD + 47858
	g0 = m.G13
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_Format(m, g1, dD+57119, b+176)
	a = m.M
	e = d
	f = b
	g = 1204
	h = c
	i = P
	goto a
bF:
	gY = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[44])))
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
	g3 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[38])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[45])))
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
	hc = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[47])))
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
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = dZ + 47858
		hg = m.G13
		hh = *(*int32)(unsafe.Add(a, uint32(hg)))
		hi = m.Env.PyErr_Format(m, hh, dZ+57119, b+128)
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
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d2 + 69645
	hj = m.G13
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = m.Env.PyErr_Format(m, hk, d2+57119, b+144)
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
	*(*int32)(unsafe.Add(a, uint32(k)+80)) = eB + 47858
	hH = m.G13
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_Format(m, hI, eB+57119, k+80)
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
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = et + 47858
	hz = m.G13
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = m.Env.PyErr_Format(m, hA, et+57119, k+112)
	a = m.M
	eR = 1213
	eS = 0
	goto ae
ax:
	R = Fn3281(m, v, er)
	a = m.M
	if R != 0 {
		goto bT
	}
	goto ay
bU:
	hC = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[36])))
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
	eC = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[36])))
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
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[48])))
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
func Fn5248(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn5247(m, l0, l1, 0)
	return a
}
func Fn6483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ic = *(*int64)(unsafe.Add(a, uint32(fW)+uint32(_consts[49])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8 + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a8 + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a8 + 104833
	f5 = m.G12
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_Format(m, f6, a8+104287, b+80)
	a = m.M
d:
	fU = m.G1
	Fn6430(m, fU+87520, 31, fU+2892)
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
	Fn6430(m, cD+87520, 32, cD+2892)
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
	cz = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[50])))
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
	fY = Fn6477(m, l3, l1+l2<<2, b+144, bL, b+140, l2, bJ, fX+87816, bL)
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6 + 87816
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a6 + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6 + 104833
	fZ = m.G12
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, a6+104287, b+112)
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
	cE = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[51])))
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
	Fn6430(m, fC+87520, bH, fC+2892)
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
	Fn6430(m, fH+87520, fE, fH+2892)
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
	cJ = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[52])))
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
	gh = m.G32
	if cL == gh {
		goto aL
	}
	gi = m.G31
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
	gl = m.G32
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
	da = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[53])))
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
	gp = m.G23
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = Fn6484(m, c0, gq)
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
		*(*int32)(unsafe.Add(a, uint32(b))) = dc + 16426
		gx = m.G4
		gy = *(*int32)(unsafe.Add(a, uint32(gx)))
		gz = m.Env.PyErr_Format(m, gy, dc+104538, b)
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
	gB = m.G11
	gC = m.G1
	if dd == gB {
		goto a3
	}
	de = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[54])))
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
	hI = m.G27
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
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[55])))
	hY = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hZ = m.G27
	if hY != hZ {
		goto bc
	}
	z = G
bd:
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[56])))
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
	H = Fn6485(m, b+172, 3, h2+h3+1, eO<<(uint(eP)%32)>>(uint(eQ)%32)+int32(uint32(eO)>>(uint(eR)%32))&eS|(eN<<(uint(eP)%32)>>(uint(eQ)%32)+int32(uint32(eN)>>(uint(eR)%32))&eS))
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
	gE = m.G31
	if dj == gE {
		goto ad
	}
	gF = m.G32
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
	Fn6414(m, w)
	a = m.M
	Fn6414(m, ch)
	a = m.M
	Fn6414(m, ci)
	a = m.M
	Fn6414(m, cg)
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
	hV = m.Env.PyErr_Format(m, em, hU+104371, b+64)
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
	m.Env.PyErr_SetString(m, g1, gZ+39568)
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
	dJ = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[57])))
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
	gL = m.G31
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
	gQ = m.G23
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = Fn6484(m, dz, gR)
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
	gN = m.G32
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
	bf = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[58])))
	gX = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[51])))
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
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[59])))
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
	g5 = m.G27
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
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[60])))
	s = hj
bB:
	dZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dZ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = dZ + 1
bC:
	d0 = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[62])))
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
	bi = Fn6485(m, b+144, 4, hm+hn+b8, d2<<(uint(d3)%32)>>(uint(d4)%32)+int32(uint32(d2)>>(uint(b8)%32))&d5|(d1<<(uint(d3)%32)>>(uint(d4)%32)+int32(uint32(d1)>>(uint(b8)%32))&d5))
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
	g6 = m.G28
	if b7 != g6 {
		goto bD
	}
	g7 = m.G28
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
	ha = m.G29
	if b7 == ha {
		hb = m.G29
		hc = *(*int32)(unsafe.Add(a, uint32(hb)+44))
		hd = m.T0[hc].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		bh = hd
		goto ao
	}
	he = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[55])))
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
		hs = m.G12
		ht = *(*int32)(unsafe.Add(a, uint32(hs)))
		m.Env.PyErr_SetString(m, ht, hr+61332)
		a = m.M
		goto c
	}
	hu = m.G22
	em = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1 < uint32(aB) {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	en = m.G1
	if aB == 1 {
		goto bF
	}
	eo = 21920
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = en + eo
	hv = m.Env.PyErr_Format(m, em, en+45284, b+48)
	a = m.M
	goto c
bF:
	eo = 104833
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
	hx = Fn6486(m)
	a = m.M
	if hx != 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = es
	et = m.G1
	if F != 0 {
		goto bK
	}
	eu = 21920
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = et + eu
	hy = m.G22
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = m.Env.PyErr_Format(m, hz, et+45284, b+16)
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
	hC = m.G22
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.Env.PyErr_Format(m, hD, hB+104371, b+32)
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
	eu = 104833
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
	hF = m.G23
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = Fn6484(m, ey, hG)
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
	hJ = m.G28
	if cc != hJ {
		goto bO
	}
	hK = m.G28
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
	hN = m.G29
	if cc == hN {
		hO = m.G29
		hP = *(*int32)(unsafe.Add(a, uint32(hO)+44))
		hQ = m.T0[hP].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		bl = hQ
		goto ar
	}
	hR = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[55])))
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
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[55])))
	h8 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	h9 = m.G27
	if h8 == h9 {
		K = bq
		goto av
	}
	fa = Fn6487(m, bq, h7)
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
func Fn9606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e8 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e8
	gZ = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[64])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 46587
	fl = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aF
	}
	cc = aC + 5130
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
	ce = aC + 21920
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ce
	fm = m.G12
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, aC+104287, b)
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
	Fn9503(m, ch+46577, 428, ch+2801)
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
	Fn9503(m, eG+46577, au, eG+2801)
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
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[65])))
	e = Fn9488(m, ft, bL, bL)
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
	fa = Fn9559(m, l3, l1+l2<<2, b+128, b+112, l2, bF, e9+46587)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb + 46587
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb + 104833
	fe = m.G12
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, bb+104287, b+80)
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
	cc = aC + 5883
	goto aG
aH:
	cd = 1
	goto aI
aJ:
	ce = aC + 104833
	goto aK
aL:
	fu = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[66])))
	ck = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ck {
		r = bM
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = ck + 1
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[66])))
	r = fw
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cl + 1
aX:
	cm = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	fz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aF = Fn9497(m, b+128, 3, fz+17, cn<<25>>31+int32(uint32(cn)>>2)&7)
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
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[69])))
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
	fC = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	fE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aG = Fn9497(m, b+128, 3, fE+21, cu<<25>>31+int32(uint32(cu)>>2)&7)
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
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[69])))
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
	fH = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[69])))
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
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[73])))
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
	gV = Fn9580(m)
	a = m.M
	if gV != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = es
	ev = m.G1
	if X != 0 {
		goto a6
	}
	ew = 21920
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ev + ew
	gW = m.G22
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_Format(m, gX, ev+45284, b+64)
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
	Fn9569(m, aE, ac, ab, ad)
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
	gH = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[74])))
	bW = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[75])))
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
	Fn9480(m, bl)
	a = m.M
	gR = m.G22
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = Fn9566(m, aE, gS)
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
	Fn9569(m, aE, ac, ab, ad)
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
	fL = m.G9
	if c == fL {
		goto ai
	}
	fM = m.G10
	if c == fM {
		goto ai
	}
	fN = m.G5
	if c != fN {
		goto bj
	}
ai:
	fO = m.G9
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
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[76])))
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
	cY = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[77])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[78])))
	f0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(f0)+64))
	if c1 == 0 {
		goto br
	}
	bN = 0
	f1 = m.G1
	f2 = m.Env.Py_EnterRecursiveCall(m, f1+11065)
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
	f5 = m.G19
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	m.Env.PyErr_SetString(m, f6, f4+43629)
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
	fR = m.G9
	if h == fR {
		goto am
	}
	fS = m.G10
	if h == fS {
		goto am
	}
	fT = m.G5
	if h != fT {
		goto bt
	}
am:
	fU = m.G9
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
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[76])))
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
	f7 = m.G31
	if c6 == f7 {
		goto bw
	}
	f8 = m.G32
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
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[79])))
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
	gb = m.G22
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, ga+104371, b+32)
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
	df = 21920
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = de + df
	ge = m.G22
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_Format(m, gf, de+45284, b+48)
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
	df = 104833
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
	gj = Fn9583(m, gi, 2)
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
	gm = m.G9
	if j == gm {
		goto av
	}
	gn = m.G10
	if j == gn {
		goto av
	}
	gp = m.G5
	if j != gp {
		goto bI
	}
av:
	gq = m.G9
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
	gt = m.G9
	if o == gt {
		goto ax
	}
	gu = m.G10
	if o == gu {
		goto ax
	}
	gv = m.G5
	if o != gv {
		goto bJ
	}
ax:
	gw = m.G9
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
	gx = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[77])))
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
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[81])))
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
	gC = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[77])))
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
	gJ = m.G16
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_GivenExceptionMatches(m, d5, gK)
	a = m.M
	if gL == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	d6 = Fn9505(m, bW)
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
		gM = m.G22
		gN = *(*int32)(unsafe.Add(a, uint32(gM)))
		Fn9576(m, gN, ea)
		a = m.M
		bl = ea
		bm = 454
		goto B
	}
	gO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gP = m.G28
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
	ew = 104833
	goto a7
}
func Fn10331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fY = *(*int64)(unsafe.Add(a, uint32(ee)+uint32(_consts[82])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 104833
	em = m.G12
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, ar+104287, b)
	a = m.M
c:
	ec = m.G1
	Fn10080(m, ec+79747, 1577, ec+2360)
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
	Fn10080(m, d9+79747, P, d9+2360)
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
	bp = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[85])))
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
	ep = m.G16
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, bn, eq)
	a = m.M
	if er == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	bo = Fn10099(m, aL)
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
	ek = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[83])))
	aL = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[84])))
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
	eg = Fn10172(m, l3, l1+l2<<2, b+64, aK, b+60, l2, aI, ef+80351, aK)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 104833
	eh = m.G12
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, ap+104287, b+32)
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
	ew = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[83])))
	aN = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[86])))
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
	eC = m.G21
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
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eE
	q = Fn10092(m, T, bB, bC)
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
	eF = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[83])))
	aR = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[88])))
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
	eL = m.G21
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
	J = Fn10092(m, V, bP, bQ)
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
	eN = m.G21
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
	s = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[89])))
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
	ey = m.G16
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
	bw = Fn10099(m, aN)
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
	eH = m.G16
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
	aS = Fn10099(m, aR)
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
	ch = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[90])))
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
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[91])))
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
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[92])))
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
	eX = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[83])))
	aZ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[93])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[94])))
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
	e7 = m.G21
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
	E = Fn10092(m, ac, cI, cJ)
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
	cQ = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[95])))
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
	fc = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[83])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[96])))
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
	fh = m.G9
	if n == fh {
		goto T
	}
	fi = m.G10
	if n == fi {
		goto T
	}
	fj = m.G5
	if n != fj {
		goto bf
	}
T:
	fk = m.G9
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
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[97])))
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
	eZ = m.G16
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
	a0 = Fn10099(m, aZ)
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
	fe = m.G16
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
	a4 = Fn10099(m, a3)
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
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[98])))
	F = Fn10084(m, fo)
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
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[99])))
	e = Fn10247(m, F, fq)
	a = m.M
	if e == ae {
		al = ae
		am = N
		goto f
	}
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[100])))
	o = Fn10247(m, F, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	if o == 0 {
		goto Z
	}
	ft = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fu = m.G21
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
	ag = Fn10092(m, af, de, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	Fn10064(m, a6)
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
	Fn10078(m, aA, b+96, b+92, b+88)
	a = m.M
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[101])))
	O = Fn10084(m, fw)
	a = m.M
	if O == 0 {
		a8 = a7
		goto ad
	}
	fx = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[94])))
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
	Fn10064(m, O)
	a = m.M
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	Fn10064(m, a8)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn10064(m, fC)
	a = m.M
	dp = m.G1
	Fn10080(m, dp+79747, 1586, dp+2360)
	a = m.M
	Fn10081(m, aA, b+104, b+108, b+100)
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
	p = Fn10093(m, e, ah, 0)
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
	fD = m.G9
	if p == fD {
		goto ag
	}
	fE = m.G10
	if p == fE {
		goto ag
	}
	fF = m.G5
	if p != fF {
		goto bu
	}
ag:
	fG = m.G9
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
	Fn10170(m, fN, ba, bb, bc)
	a = m.M
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be
v:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10082(m, aA, fO, fP, fQ)
	a = m.M
	f = 0
	g = a9
	h = N
	goto a
ai:
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[102])))
	v = Fn10084(m, fV)
	a = m.M
	if v != 0 {
		goto bx
	}
	P = 1587
	goto d
bw:
	Fn10064(m, ba)
	a = m.M
	Fn10064(m, bb)
	a = m.M
	Fn10064(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10082(m, aA, fR, fS, fT)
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
	Fn10064(m, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	fI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn10064(m, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn10064(m, fJ)
	a = m.M
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[103])))
	ai = Fn10093(m, e, fL, aB)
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
	fX = m.G21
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
	ak = Fn10092(m, aj, dK, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	Fn10064(m, bf)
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
func Fn10664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eg, b, bB, eh, ar, bC, aN, bD, aO, bE, ei, ej, aP, bF, aQ, bG int32
	var as, ek, el, em, en, eo, bH, aR, aS, bI, ep, bJ, bK, aT, G, H int32
	var eq, er, es, et, bL, bM, l, c, eu, aU, ev, S, bN, bO, ew, ex int32
	var ey, bP, B, at, bQ, bR, bS, ez, aV, eA, T, bT, bU, eB, eC, eD int32
	var bV, C, au, bW, bX, e, bY, eE, aW, eF, U, bZ, b0, eG, eH, eI int32
	var b1, D, b2, eJ, eK, eL, b3, b4, b5, eM, aX, eN, V, b6, b7, eO int32
	var eP, eQ, b8, n, eR, eS, eT, b9, eU, eV, f, ca, cb, cc, eW, aY int32
	var eX, W, cd, ce, eY, eZ, e0, cf, o, e1, e2, e3, cg, e4, e5, i int32
	var ch, ci, cj, e6, e7, e8, ck, aZ, cl, z, cm, cn, co, e9, fa, fb int32
	var cp, cq, cr, a0, cs, ct, fc, a1, fd, X, cu, cv, fe, ff, fg, cw int32
	var p, fh, fi, fj, cx, fk, fl, E, cy, cz, cA, fm, fn, fo, cB, cC int32
	var cD, cE, a2, cF, cG, fp, a3, fq, Y, cH, cI, fr, fs, ft, cJ, q int32
	var fu, fv, fw, cK, fx, fy, F, cL, cM, cN, cO, fz, fA, fB, cP, cQ int32
	var cR, cS, a4, cT, cU, cV, a5, cW, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, fC, d, g, h, cX, fD, bf, fE, Z, cY, cZ, fF, fG, fH, c0 int32
	var j, bg, fI, c1, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, av int32
	var c2, k, bh, fU, c3, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var aw, r, ax, f6, f7, f8, f9, c4, ay, ga, gb, gc, c5, bi, bj, bk int32
	var c6, aa, I, J, K, c7, c8, c9, da, az, db, dc, dd, de, gd, ge int32
	var bl, bm, df, dg, dh, di, L, ab, dj, dk, ac, dl, dm, dn, do, dp int32
	var dq, dr, ad, aA, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, bn, bo, dF, dG, dH, bp, bq, br, bs, dI, s, t, u, v, w int32
	var x, dJ, aB, dK, bt, bu, dL, dM, dN, dO, dP, aC, aD, ae, aE, aF int32
	var aG, dQ, dR, N, O, P, Q, R, dS, dT, aH, af, ag, ah, dU, y int32
	var ai, bv, bw, bx, by, bz, bA, dV, dW, aj, ak, al, am, an, ao, dX int32
	var dY, dZ, d0, d1, d2, d3, d4, d5, d6, A, aI, d7, d8, aJ, d9, ea int32
	var ap, aK, gf, gg, gh, aL, eb, ec, aM, ed, ee, ef, aq int32
	var gi int64
	_, _ = em, gh
	eg = m.G0
	b = eg - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bB = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eh
	gi = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = gi
	if l3 == 0 {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto d
	}
	if ar == 0 {
		goto x
	}
	bC = l1 + l2<<2
	switch l2 {
	case 0:
		goto az
	case 1:
		goto y
	case 2:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 39114
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as + 21920
	ek = m.G12
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, as+104287, b)
	a = m.M
e:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aM == 0 {
		goto j
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ed {
		goto j
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ee
	if ee != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
j:
	ef = m.G1
	Fn10613(m, ef+39081, 116, ef+1106)
	a = m.M
	aq = 0
f:
	m.G0 = b + 112
	return aq
d:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aL == 0 {
		goto e
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eb {
		goto e
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ec
	if ec != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK + 39114
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aK + 21920
	gf = m.G12
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, aK+104287, b+32)
	a = m.M
	goto d
aC:
	ap = G + 2
	goto c
aD:
	ap = G + 3
	goto c
g:
	bM = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	eu = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[106])))
	aU = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[107])))
	ev = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, eu, aU, ev)
	a = m.M
	if S == 0 {
		goto aE
	}
	bN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bN {
		B = S
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bN + 1
	B = S
z:
	at = m.Env.PyObject_HasAttrWithError(m, B, c)
	a = m.M
	if at != -1 {
		goto aF
	}
	bt = 122
	bu = B
A:
	dL = bt
	dM = bu
	dN = 0
	dO = 0
aG:
	dP = 0
	aC = dL
	aD = dP
	ae = dM
	aE = dN
	aF = dO
	aG = dP
B:
	dQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dQ {
		goto C
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dR
	if dR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
C:
	if aE == 0 {
		aH = aC
		af = aD
		ag = aF
		ah = aG
		goto k
	}
	N = aC
	O = aD
	P = aE
	Q = aF
	R = aG
l:
	dS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dS {
		aH = N
		af = O
		ag = Q
		ah = R
		goto k
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dT
	if dT != 0 {
		aH = N
		af = O
		ag = Q
		ah = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aH = N
	af = O
	ag = Q
	ah = R
k:
	dU = m.G1
	Fn10613(m, dU+39081, aH, dU+1106)
	a = m.M
	y = 0
	if af == y {
		aj = y
		ak = y
		al = y
		am = ag
		an = ah
		ao = y
		goto aH
	}
	ai = af
	bv = y
	bw = ag
	bx = ah
	by = y
	bz = y
	bA = y
D:
	dV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dV {
		goto E
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dW
	if dW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
E:
	aj = by
	ak = bv
	al = bz
	am = bw
	an = bx
	ao = bA
aH:
	if an == 0 {
		goto m
	}
	dX = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dX {
		goto m
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dY
	if dY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
m:
	if am == 0 {
		goto n
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dZ {
		goto n
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d0
	if d0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
n:
	if ak == 0 {
		goto o
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d1 {
		goto o
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d2
	if d2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
o:
	if aj == 0 {
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d3 {
		goto p
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d4
	if d4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
p:
	if al == 0 {
		A = ao
		goto h
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d5 {
		A = ao
		goto h
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d6
	if d6 != 0 {
		A = ao
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	A = ao
h:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aI == 0 {
		goto q
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < d7 {
		goto q
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d8
	if d8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
q:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aJ == 0 {
		aq = A
		goto f
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d9 {
		aq = A
		goto f
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ea
	if ea != 0 {
		aq = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aq = A
	goto f
F:
	bH = (2 - l2) & 3
	if bH == 0 {
		aT = l2
		goto aI
	}
	aR = l2
	aS = b + 64 + l2<<2
	bI = bH
aJ:
	ep = *(*int32)(unsafe.Add(a, uint32(aS)))
	if ep == 0 {
		ap = aR
		goto c
	}
	bJ = aR + 1
	bK = bI + -1
	if bK != 0 {
		aR = bJ
		aS = aS + 4
		bI = bK
		goto aJ
	}
	aT = bJ
aI:
	if uint32(l2+1) < 3 {
		goto g
	}
	G = aT
	H = b + 64 + aT<<2
aK:
	eq = *(*int32)(unsafe.Add(a, uint32(H)))
	if eq == 0 {
		ap = G
		goto c
	}
	er = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if er != 0 {
		goto aL
	}
	ap = G + 1
	goto c
az:
	en = m.G1
	eo = Fn10656(m, l3, bC, b+80, b+64, l2, ar, en+39114)
	a = m.M
	if eo < 0 {
		goto d
	}
	goto F
x:
	if l2 != 2 {
		goto aB
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bF {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bF + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bG {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bG + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	goto g
y:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bE = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bE {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bE + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	ei = m.G1
	ej = Fn10656(m, l3, bC, b+80, b+64, l2, ar, ei+39114)
	a = m.M
	if ej < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto F
aA:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bD {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bD + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	goto y
aL:
	es = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if es == 0 {
		goto aC
	}
	et = *(*int32)(unsafe.Add(a, uint32(H+12)))
	if et == 0 {
		goto aD
	}
	bL = G + 4
	if bL != 2 {
		G = bL
		H = H + 16
		goto aK
	}
	goto g
i:
	dK = m.G1
	Fn10613(m, dK+39081, aB, dK+1106)
	a = m.M
	A = 0
	goto h
aE:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aQ
	}
	ew = m.G16
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_GivenExceptionMatches(m, bO, ex)
	a = m.M
	if ey == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bP = Fn10615(m, aU)
	a = m.M
	if bP != 0 {
		B = bP
		goto z
	}
aR:
	aB = 122
	goto i
aF:
	bQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bQ {
		goto G
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bR
	if bR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	bS = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[106])))
	aV = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[108])))
	eA = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aV, eA)
	a = m.M
	if T == 0 {
		goto aS
	}
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bT {
		C = T
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bT + 1
	C = T
H:
	au = m.Env.PyObject_HasAttrWithError(m, C, c)
	a = m.M
	if au != -1 {
		goto aT
	}
	bt = 123
	bu = C
	goto A
aS:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto I
	}
	eB = m.G16
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, bU, eC)
	a = m.M
	if eD != 0 {
		goto aU
	}
	aB = 123
	goto i
I:
	bV = Fn10615(m, aV)
	a = m.M
	if bV != 0 {
		C = bV
		goto H
	}
	aB = 123
	goto i
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		goto J
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		aB = 125
		goto i
	}
	bY = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[106])))
	aW = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[109])))
	eF = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eE, aW, eF)
	a = m.M
	if U == 0 {
		goto aV
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bZ {
		D = U
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bZ + 1
	D = U
K:
	b2 = 0
	eJ = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[109])))
	eL = m.Env.PyDict_SetItem(m, e, eK, D)
	a = m.M
	if b2 <= eL {
		goto aW
	}
	dL = 125
	dM = e
	dN = D
	dO = b2
	goto aG
L:
	bt = 125
	bu = e
	goto A
aV:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto aX
	}
	eG = m.G16
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_GivenExceptionMatches(m, b0, eH)
	a = m.M
	if eI == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b1 = Fn10615(m, aW)
	a = m.M
	if b1 == 0 {
		goto L
	}
	D = b1
	goto K
aW:
	b3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b3 {
		goto M
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b4
	if b4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	if at == 0 {
		goto N
	}
	if au == 0 {
		goto N
	}
	b5 = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[106])))
	aX = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[107])))
	eN = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eM, aX, eN)
	a = m.M
	if V == 0 {
		goto aY
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b6 {
		n = V
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b6 + 1
	n = V
O:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+87)))
	if eS&16 == 0 {
		goto P
	}
	eT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if b9 == 0 {
		goto P
	}
	eU = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, n, c)
	a = m.M
	f = eU
aZ:
	if f != 0 {
		goto a0
	}
	dz = 130
	dA = n
a1:
	dB = dz
	dC = dA
	dD = 0
a2:
	dE = 0
	aC = dB
	aD = e
	ae = dC
	aE = dD
	aF = dE
	aG = dE
	goto B
a:
	dJ = m.G1
	Fn10613(m, dJ+39081, v, dJ+1106)
	a = m.M
	ai = e
	bv = s
	bw = t
	bx = u
	by = w
	bz = x
	bA = 0
	goto D
r:
	dI = 0
	s = bp
	t = bq
	u = br
	v = bs
	w = dI
	x = dI
	goto a
Q:
	bp = 0
	bq = dF
	br = dG
	bs = dH
	goto r
s:
	dF = 0
	dG = bn
	dH = bo
	goto Q
R:
	bn = 0
	bo = 130
	goto s
S:
	dF = 0
	dG = f
	dH = 131
	goto Q
T:
	bn = 0
	bo = 139
	goto s
U:
	bn = 0
	bo = 142
	goto s
b:
	cX = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[106])))
	bf = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[110])))
	fE = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fD, bf, fE)
	a = m.M
	if Z == 0 {
		goto a3
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cY {
		j = Z
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = cY + 1
	j = Z
V:
	bg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fI = m.G27
	if bg != fI {
		goto a4
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c1 {
		k = l
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c1 + 1
	k = l
W:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fU = m.G27
	if bh != fU {
		goto a5
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		r = c
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c3 + 1
	r = c
X:
	ax = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	ay = 7
	ga = *(*int32)(unsafe.Add(a, uint32(k)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(r)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bi = 25
	bj = 31
	bk = 2
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = Fn10657(m, b+80, ay, ga+gb+gc+58, c5<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(c5)>>(uint(bk)%32))&ay|(c4<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(c4)>>(uint(bk)%32))&ay)|(c6<<(uint(bi)%32)>>(uint(bj)%32)+int32(uint32(c6)>>(uint(bk)%32))&ay))
	a = m.M
	if aa != 0 {
		goto a6
	}
	I = r
	J = 147
	K = k
Y:
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c7 {
		goto Z
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c8
	if c8 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	if K == 0 {
		goto t
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c9 {
		goto t
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = da
	if da != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	az = 0
	if I != 0 {
		goto a7
	}
	s = d
	t = g
	u = h
	v = J
	w = az
	x = 0
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb + 1
	fC = *(*int32)(unsafe.Add(a, uint32(be)))
	d = fC
	g = bc
	h = bd
	goto b
N:
	if at == 0 {
		goto aa
	}
	if au != 0 {
		goto aa
	}
	ct = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[106])))
	a1 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[107])))
	fd = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, fc, a1, fd)
	a = m.M
	if X == 0 {
		goto a8
	}
	cu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cu {
		p = X
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cu + 1
	p = X
ab:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+87)))
	if fi&16 == 0 {
		goto ac
	}
	fj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fj)+72))
	if cx == 0 {
		goto ac
	}
	fk = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, p, c)
	a = m.M
	E = fk
a9:
	if E != 0 {
		goto ba
	}
	dz = 139
	dA = p
	goto a1
aY:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto bb
	}
	eO = m.G16
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, b7, eP)
	a = m.M
	if eQ == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	b8 = Fn10615(m, aX)
	a = m.M
	if b8 == 0 {
		goto R
	}
	n = b8
	goto O
P:
	eV = m.Env.PyObject_GetAttr(m, n, c)
	a = m.M
	f = eV
	goto aZ
a0:
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ca {
		goto ad
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cb
	if cb != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	cc = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[106])))
	aY = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[108])))
	eX = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eW, aY, eX)
	a = m.M
	if W == 0 {
		goto bc
	}
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cd {
		o = W
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cd + 1
	o = W
ae:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+87)))
	if e2&16 == 0 {
		goto af
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(e3)+72))
	if cg == 0 {
		goto af
	}
	e4 = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, o, c)
	a = m.M
	i = e4
bd:
	if i != 0 {
		goto be
	}
	N = 131
	O = e
	P = o
	Q = 0
	R = f
	goto l
bc:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto bf
	}
	eY = m.G16
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_GivenExceptionMatches(m, ce, eZ)
	a = m.M
	if e0 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cf = Fn10615(m, aY)
	a = m.M
	if cf == 0 {
		goto S
	}
	o = cf
	goto ae
af:
	e5 = m.Env.PyObject_GetAttr(m, o, c)
	a = m.M
	i = e5
	goto bd
be:
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		goto ag
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	if f != i {
		goto bg
	}
	cj = 0
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[115])))
	e8 = m.Env.PyDict_SetItem(m, e, e7, f)
	a = m.M
	if cj <= e8 {
		goto bh
	}
	bp = cj
	bq = i
	br = f
	bs = 133
	goto r
bg:
	z = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if z != 0 {
		goto bi
	}
	bp = 0
	bq = i
	br = f
	bs = 136
	goto r
bh:
	ck = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[116])))
	cl = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741824 <= cl {
		d = aZ
		g = i
		h = f
		goto b
	}
	ba = aZ
	bb = cl
	bc = i
	bd = f
	be = ck + 966408
	goto u
bi:
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cm + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = f
	cn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cn {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cn + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = i
	co = 0
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[117])))
	fb = m.Env.PyDict_SetItem(m, e, fa, z)
	a = m.M
	if !(co <= fb) {
		aC = 136
		aD = e
		ae = z
		aE = co
		aF = i
		aG = f
		goto B
	}
	cp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cp {
		goto ah
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cq
	if cq != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ah:
	cr = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[118])))
	cs = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741824 <= cs {
		d = a0
		g = i
		h = f
		goto b
	}
	ba = a0
	bb = cs
	bc = i
	bd = f
	be = cr + 966412
	goto u
v:
	ba = a6
	bb = a7
	bc = a8
	bd = 0
	be = a9
	goto u
aa:
	if au == 0 {
		goto ai
	}
	if at != 0 {
		goto ai
	}
	cG = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[106])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[108])))
	fq = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, fp, a3, fq)
	a = m.M
	if Y == 0 {
		goto bl
	}
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cH {
		q = Y
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cH + 1
	q = Y
aj:
	fu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(fu)+87)))
	if fv&16 == 0 {
		goto ak
	}
	fw = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(fw)+72))
	if cK == 0 {
		goto ak
	}
	fx = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, q, c)
	a = m.M
	F = fx
bm:
	if F != 0 {
		goto bn
	}
	cL = 0
	N = 142
	O = e
	P = q
	Q = cL
	R = cL
	goto l
a8:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto bo
	}
	fe = m.G16
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_GivenExceptionMatches(m, cv, ff)
	a = m.M
	if fg == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	cw = Fn10615(m, a1)
	a = m.M
	if cw == 0 {
		goto T
	}
	p = cw
	goto ab
ac:
	fl = m.Env.PyObject_GetAttr(m, p, c)
	a = m.M
	E = fl
	goto a9
ba:
	cy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cy {
		goto al
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cz
	if cz != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
al:
	cA = 0
	fm = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[115])))
	fo = m.Env.PyDict_SetItem(m, e, fn, E)
	a = m.M
	if !(cA <= fo) {
		N = 139
		O = e
		P = E
		Q = cA
		R = 0
		goto l
	}
	cB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cB {
		goto am
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cC
	if cC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	cD = 0
	cE = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[116])))
	cF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if !(cF < 1073741824) {
		d = a2
		g = cD
		h = 0
		goto b
	}
	a6 = a2
	a7 = cF
	a8 = cD
	a9 = cE + 966408
	goto v
ai:
	cU = 0
	cV = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[119])))
	cW = *(*int32)(unsafe.Add(a, uint32(a5)))
	if cW <= 1073741823 {
		goto bp
	}
	d = a5
	g = cU
	h = 0
	goto b
bl:
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI == 0 {
		goto bq
	}
	fr = m.G16
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_GivenExceptionMatches(m, cI, fs)
	a = m.M
	if ft == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bq:
	cJ = Fn10615(m, a3)
	a = m.M
	if cJ == 0 {
		goto U
	}
	q = cJ
	goto aj
ak:
	fy = m.Env.PyObject_GetAttr(m, q, c)
	a = m.M
	F = fy
	goto bm
bn:
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cM {
		goto an
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cN
	if cN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
an:
	cO = 0
	fz = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[115])))
	fB = m.Env.PyDict_SetItem(m, e, fA, F)
	a = m.M
	if !(cO <= fB) {
		dB = 142
		dC = F
		dD = cO
		goto a2
	}
	cP = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cP {
		goto ao
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cQ
	if cQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ao:
	cR = 0
	cS = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[116])))
	cT = *(*int32)(unsafe.Add(a, uint32(a4)))
	if !(cT < 1073741824) {
		d = a4
		g = cR
		h = 0
		goto b
	}
	a6 = a4
	a7 = cT
	a8 = cR
	a9 = cS + 966408
	goto v
bp:
	a6 = a5
	a7 = cW
	a8 = cU
	a9 = cV + 966520
	goto v
ap:
	dy = 0
	s = d
	t = g
	u = h
	v = 147
	w = dy
	x = dy
	goto a
a3:
	cZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cZ == 0 {
		goto br
	}
	fF = m.G16
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = m.Env.PyErr_GivenExceptionMatches(m, cZ, fG)
	a = m.M
	if fH == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
br:
	c0 = Fn10615(m, bf)
	a = m.M
	if c0 == 0 {
		goto ap
	}
	j = c0
	goto V
aq:
	s = d
	t = g
	u = h
	v = dx
	w = ac
	x = ad
	goto a
bs:
	dx = 154
	goto aq
a7:
	dv = *(*int32)(unsafe.Add(a, uint32(I)))
	if dv <= 1073741823 {
		goto bt
	}
	s = d
	t = g
	u = h
	v = J
	w = az
	x = 0
	goto a
a6:
	db = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < db {
		goto ar
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dc
	if dc != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ar:
	dd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dd {
		goto as
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = de
	if de != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
as:
	gd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ge = m.G21
	if gd == ge {
		goto bu
	}
	L = 0
	ab = j
	dj = b + 76
	dk = -2147483647
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	ac = Fn10609(m, ab, dj, dk)
	a = m.M
	if L == 0 {
		goto w
	}
	dl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dl {
		goto w
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dm
	if dm != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
w:
	dn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dn {
		goto at
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = do
	if do != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
at:
	dp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dp {
		goto au
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dq
	if dq != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
au:
	dr = 0
	if ac != 0 {
		goto bw
	}
	s = d
	t = g
	u = h
	v = 147
	w = 0
	x = dr
	goto a
a4:
	fJ = m.G28
	if bg != fJ {
		goto bx
	}
	fK = m.G28
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+44))
	fM = m.T0[fL].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	av = fM
av:
	if av != 0 {
		k = av
		goto W
	}
	c2 = 0
	I = c2
	J = 148
	K = c2
	goto Y
bx:
	fN = m.G29
	if bg == fN {
		fO = m.G29
		fP = *(*int32)(unsafe.Add(a, uint32(fO)+44))
		fQ = m.T0[fP].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		av = fQ
		goto av
	}
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[120])))
	fT = m.Env.PyObject_Format(m, l, fS)
	a = m.M
	av = fT
	goto av
a5:
	fV = m.G28
	if bh != fV {
		goto by
	}
	fW = m.G28
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+44))
	fY = m.T0[fX].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	aw = fY
aw:
	if aw != 0 {
		r = aw
		goto X
	}
	I = 0
	J = 148
	K = k
	goto Y
by:
	fZ = m.G29
	if bh == fZ {
		f0 = m.G29
		f1 = *(*int32)(unsafe.Add(a, uint32(f0)+44))
		f2 = m.T0[f1].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		aw = f2
		goto aw
	}
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[120])))
	f5 = m.Env.PyObject_Format(m, c, f4)
	a = m.M
	aw = f5
	goto aw
bu:
	bl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < df {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = df + 1
bz:
	dg = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dg {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dg + 1
bA:
	dh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dh {
		goto ax
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = di
	if di != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ax:
	L = bm
	ab = bl
	dj = b + 72
	dk = 2
	goto bv
bw:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		s = d
		t = g
		u = h
		v = 152
		w = ac
		x = dr
		goto a
	}
	aA = Fn10658(m, ac, e, ad)
	a = m.M
	if aA == 0 {
		dx = 153
		goto aq
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ds {
		goto ay
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dt
	if dt != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ay:
	du = Fn10659(m, ad, l)
	a = m.M
	if du == 0 {
		goto bs
	}
	ai = e
	bv = d
	bw = g
	bx = h
	by = ac
	bz = ad
	bA = du
	goto D
bt:
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dw
	if dw != 0 {
		s = d
		t = g
		u = h
		v = J
		w = az
		x = 0
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	s = d
	t = g
	u = h
	v = J
	w = az
	x = 0
	goto a
}
func Fn11904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eA, b, bb, eB, aI, aJ, bc, aK, bd, eC, eD, be, eE, bf, eF, bg int32
	var aL, eG, al, eH, eI, eJ, am, bh, bi, an, bj, aM, aN, bk, eK, bl int32
	var eL, bm, w, bn, ao, eM, aO, eN, R, bo, D, eO, bp, bq, br, eP int32
	var eQ, eR, ap, bs, bt, bu, bv, eS, eT, eU, bw, x, bx, by, bz, eV int32
	var bA, eW, aq, eX, g, bB, bC, eY, eZ, e0, bD, bE, bF, e1, e2, e3 int32
	var bG, bH, e4, aP, e5, S, bI, bJ, e6, e7, e8, bK, y, bL, bM, bN int32
	var e9, bO, fa, ar, fb, h, bP, bQ, fc, fd, fe, bR, bS, bT, ff, fg int32
	var fh, bU, bV, fi, aQ, fj, T, bW, bX, fk, fl, fm, bY, z, bZ, b0 int32
	var b1, fn, b2, fo, aR, fp, U, b3, b4, fq, fr, fs, b5, ft, aS, fu int32
	var V, b6, b7, fv, fw, fx, b8, A, b9, ca, cb, cc, fy, aT, fz, W int32
	var cd, ce, fA, fB, fC, cf, cg, ch, ci, i, fD, cj, fE, ck, fF, fG int32
	var j, cl, cm, fH, fI, aU, aV, cn, co, cp, cq, B, cr, E, cs, fJ int32
	var C, ct, cu, cv, cw, cx, cy, cz, cA, k, fK, fL, aW, aX, cB, cC int32
	var cD, cE, F, cF, X, cG, cH, cI, cJ, cK, cL, cM, l, fM, cN, fN int32
	var cO, fO, fP, n, cP, cQ, fQ, fR, aY, aZ, cR, cS, cT, cU, G, cV int32
	var Y, cW, cX, cY, cZ, c0, c1, c2, o, fS, c3, fT, c4, fU, fV, p int32
	var as, at, c5, c6, c7, c8, fW, fX, a0, a1, c9, da, db, dc, Z, dd int32
	var H, de, df, dg, dh, di, dj, q, fY, dk, fZ, dl, f0, f1, d, dm int32
	var dn, do, f2, a2, f3, aa, dp, dq, f4, f5, f6, dr, r, f7, ds, f8 int32
	var dt, f9, ga, s, au, du, dv, dw, gb, a3, gc, ab, dx, dy, gd, ge int32
	var gf, dz, t, gg, dA, gh, dB, gi, gj, I, dC, dD, gk, gl, a4, a5 int32
	var dE, dF, dG, dH, dI, ac, J, dJ, gm, gn, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, ad, ae, af, av, aw, ag, ax, dT, dU, dV, u, gp, dW int32
	var gq, dX, gr, gs, f, dY, dZ, d0, d1, d2, gt, a6, gu, ah, d3, d4 int32
	var gv, gw, gx, d5, v, gy, d6, gz, d7, gA, gB, K, d8, d9, gC, gD int32
	var a7, a8, ea, eb, ec, ed, L, ee, ai, ef, gE, gF, eg, eh, ei, ej int32
	var ek, el, em, aj, ay, az, aA, en, eo, aB, aC, aD, ep, eq, N, O int32
	var aE, aF, er, es, P, Q, et, eu, a9, ba, c, ev, e, aG, ew, ex int32
	var aH, ey, ez, ak int32
	var gG int64
	_, _, _ = eJ, eO, eR
	eA = m.G0
	b = eA - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bb = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eB
	gG = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gG
	if l3 == 0 {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto h
	}
	if aI == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto aB
	default:
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 30168
	eO = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aD
	}
	bp = D + 5130
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	if l2 < 1 {
		goto aF
	}
	bq = 2
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	if l2 < 1 {
		goto aH
	}
	br = D + 21920
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	eP = m.G12
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_Format(m, eQ, D+104287, b)
	a = m.M
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
i:
	bu = m.G1
	Fn11626(m, bu+30160, 863, bu+2932)
	a = m.M
	ak = 0
e:
	m.G0 = b + 80
	return ak
b:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aG == 0 {
		goto j
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ew {
		goto j
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ex
	if ex != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
j:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH == 0 {
		ak = e
		goto e
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ey {
		ak = e
		goto e
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = ez
	if ez != 0 {
		ak = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	ak = e
	goto e
a:
	ev = m.G1
	Fn11626(m, ev+30160, c, ev+2932)
	a = m.M
	e = 0
	goto b
k:
	bx = Fn11801(m, ao, x)
	a = m.M
	if 0 <= bx {
		goto aJ
	}
	P = x
	Q = 864
l:
	et = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < et {
		c = Q
		goto a
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eu
	if eu != 0 {
		c = Q
		goto a
	}
	a9 = P
	ba = Q
y:
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	c = ba
	goto a
aK:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto z
	}
	eS = m.G16
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = m.Env.PyErr_GivenExceptionMatches(m, bv, eT)
	a = m.M
	if eU != 0 {
		goto aL
	}
	c = 864
	goto a
f:
	bn = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eM = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[123])))
	aO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[124])))
	eN = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eM, aO, eN)
	a = m.M
	if R == 0 {
		goto aK
	}
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bo {
		x = R
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bo + 1
	x = R
	goto k
v:
	switch l2 + -1 {
	case 0:
		aM = 0
		goto A
	case 1:
		goto aM
	default:
		goto aC
	}
h:
	am = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if am == 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bh {
		goto d
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bi
	if bi != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto d
w:
	eC = m.G1
	eD = Fn11780(m, l3, l1+l2<<2, b+64, b+56, l2, aI, eC+30168)
	a = m.M
	if eD < 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if be != 0 {
		aL = be
		goto aN
	}
	eE = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < bf {
		goto aO
	}
	eF = m.G5
	*(*int32)(unsafe.Add(a, uint32(eF))) = bf + 1
aO:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	aL = bg
aN:
	if l2 != 0 {
		w = aL
		goto f
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eG != 0 {
		w = aL
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al + 30168
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al + 104833
	eH = m.G12
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, al+104287, b+32)
	a = m.M
	goto h
x:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bd {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bd + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	goto w
aB:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bc {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bc + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	goto x
A:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	bk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bk {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bk + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aN
	if aM != 0 {
		w = aM
		goto f
	}
	eK = m.G5
	bl = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < bl {
		goto aS
	}
	eL = m.G5
	*(*int32)(unsafe.Add(a, uint32(eL))) = bl + 1
aS:
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bm
	w = bm
	goto f
aM:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bj {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bj + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	aM = an
	goto A
aD:
	bp = D + 5883
	goto aE
aF:
	bq = 1
	goto aG
aH:
	br = D + 104833
	goto aI
z:
	bw = Fn11645(m, aO)
	a = m.M
	if bw != 0 {
		x = bw
		goto k
	}
	c = 864
	goto a
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
aJ:
	by = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < by {
		goto B
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bz
	if bz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	if bx == 0 {
		goto aU
	}
	eV = m.G5
	bA = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[123])))
	aq = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[131])))
	eX = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, eW, aq, eX)
	a = m.M
	if w == eV {
		goto aV
	}
	if g == 0 {
		goto aW
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		u = g
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bB + 1
	u = g
C:
	gp = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[132])))
	gq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(gq)+72))
	if dX == 0 {
		goto aX
	}
	gr = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, u, dW)
	a = m.M
	f = gr
aY:
	dY = 866
	if f != 0 {
		goto aZ
	}
	dZ = 0
	aj = u
	ay = dZ
	az = dZ
	aA = dY
D:
	en = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < en {
		goto E
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eo
	if eo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	if az == 0 {
		N = ay
		O = aA
		goto g
	}
	aB = ay
	aC = az
	aD = aA
a0:
	ep = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ep {
		N = aB
		O = aD
		goto g
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eq
	if eq != 0 {
		N = aB
		O = aD
		goto g
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	N = aB
	O = aD
g:
	if N == 0 {
		c = O
		goto a
	}
	aE = N
	aF = O
a1:
	er = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < er {
		c = aF
		goto a
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = es
	if es != 0 {
		c = aF
		goto a
	}
	a9 = aE
	ba = aF
	goto y
F:
	aB = 0
	aC = f
	aD = 866
	goto a0
m:
	dT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dT {
		goto G
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dU
	if dU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
G:
	dV = 0
	if av == dV {
		N = aw
		O = ax
		goto g
	}
	aj = av
	ay = aw
	az = dV
	aA = ax
	goto D
c:
	av = ad
	aw = 0
	ag = ae
	ax = af
	goto m
n:
	fY = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[132])))
	fZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(fZ)+72))
	if dl == 0 {
		goto a2
	}
	f0 = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, q, dk)
	a = m.M
	d = f0
a3:
	if d != 0 {
		goto a4
	}
	aE = q
	aF = 867
	goto a1
aU:
	bH = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[123])))
	aP = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[125])))
	e5 = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, e4, aP, e5)
	a = m.M
	if S == 0 {
		goto a5
	}
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		y = S
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bI + 1
	y = S
H:
	bL = Fn11801(m, ao, y)
	a = m.M
	if 0 <= bL {
		goto a6
	}
	P = y
	Q = 868
	goto l
aV:
	if g == 0 {
		goto a7
	}
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		q = g
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bE + 1
	q = g
	goto n
aW:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto I
	}
	eY = m.G16
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_GivenExceptionMatches(m, bC, eZ)
	a = m.M
	if e0 != 0 {
		goto a8
	}
	c = 866
	goto a
I:
	bD = Fn11645(m, aq)
	a = m.M
	if bD != 0 {
		u = bD
		goto C
	}
	c = 866
	goto a
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
a7:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto J
	}
	e1 = m.G16
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_GivenExceptionMatches(m, bF, e2)
	a = m.M
	if e3 != 0 {
		goto a9
	}
	c = 867
	goto a
J:
	bG = Fn11645(m, aq)
	a = m.M
	if bG != 0 {
		q = bG
		goto n
	}
	c = 867
	goto a
a9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
a5:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto K
	}
	e6 = m.G16
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_GivenExceptionMatches(m, bJ, e7)
	a = m.M
	if e8 != 0 {
		goto ba
	}
	c = 868
	goto a
K:
	bK = Fn11645(m, aP)
	a = m.M
	if bK != 0 {
		y = bK
		goto H
	}
	c = 868
	goto a
ba:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
a6:
	bM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	if bL == 0 {
		goto bb
	}
	e9 = m.G5
	bO = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[123])))
	ar = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[133])))
	fb = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, fa, ar, fb)
	a = m.M
	if w == e9 {
		goto bc
	}
	if h == 0 {
		goto bd
	}
	bP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bP {
		o = h
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bP + 1
	o = h
M:
	fS = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[134])))
	fT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(fT)+72))
	if c4 == 0 {
		goto be
	}
	fU = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, o, c3)
	a = m.M
	p = fU
bf:
	if p != 0 {
		goto bg
	}
	as = o
	at = 870
bh:
	c5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c5 {
		c = at
		goto a
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c6
	if c6 == 0 {
		a9 = as
		ba = at
		goto y
	}
	c = at
	goto a
bg:
	c7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c7 {
		goto N
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c8
	if c8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
N:
	fW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fX = m.G21
	if fW == fX {
		goto bi
	}
	Z = p
	dd = b + 68
	H = 0
	de = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	df = Fn11635(m, Z, dd, de)
	a = m.M
	if H == 0 {
		goto o
	}
	dg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dg {
		goto o
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dh
	if dh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	di = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < di {
		goto O
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dj
	if dj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
O:
	if df != 0 {
		e = df
		goto b
	}
	c = 870
	goto a
p:
	fM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[134])))
	fN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(fN)+72))
	if cO == 0 {
		goto bk
	}
	fO = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, l, cN)
	a = m.M
	n = fO
bl:
	if n != 0 {
		goto bm
	}
	ad = 0
	ae = l
	af = 871
	goto c
bb:
	bV = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[123])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[126])))
	fj = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, fi, aQ, fj)
	a = m.M
	if T == 0 {
		goto bn
	}
	bW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bW {
		z = T
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bW + 1
	z = T
P:
	bZ = Fn11801(m, ao, z)
	a = m.M
	if 0 <= bZ {
		goto bo
	}
	P = z
	Q = 873
	goto l
bc:
	if h == 0 {
		goto bp
	}
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bS {
		l = h
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bS + 1
	l = h
	goto p
bd:
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ == 0 {
		goto Q
	}
	fc = m.G16
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, bQ, fd)
	a = m.M
	if fe != 0 {
		goto bq
	}
	c = 870
	goto a
Q:
	bR = Fn11645(m, ar)
	a = m.M
	if bR != 0 {
		o = bR
		goto M
	}
	c = 870
	goto a
bq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
bp:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto R
	}
	ff = m.G16
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, bT, fg)
	a = m.M
	if fh != 0 {
		goto br
	}
	c = 871
	goto a
R:
	bU = Fn11645(m, ar)
	a = m.M
	if bU != 0 {
		l = bU
		goto p
	}
	c = 871
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
bn:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto S
	}
	fk = m.G16
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, bX, fl)
	a = m.M
	if fm != 0 {
		goto bs
	}
	c = 873
	goto a
S:
	bY = Fn11645(m, aQ)
	a = m.M
	if bY != 0 {
		z = bY
		goto P
	}
	c = 873
	goto a
bs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
bo:
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b0 {
		goto T
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	if b1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	fn = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[123])))
	if bZ == 0 {
		goto bt
	}
	fo = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[135])))
	fp = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, b2, aR, fp)
	a = m.M
	if U == 0 {
		goto bu
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b3 {
		k = U
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b3 + 1
	k = U
U:
	fK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fL = m.G21
	if fK == fL {
		goto bv
	}
	F = 0
	cF = b + 68
	X = k
	cG = -2147483648
bw:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	cI = Fn11635(m, X, cF, cG)
	a = m.M
	if F == cH {
		goto q
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cJ {
		goto q
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cK
	if cK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	cL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cL {
		goto V
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cM
	if cM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
V:
	if cI != 0 {
		e = cI
		goto b
	}
	c = 874
	goto a
bt:
	ft = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[127])))
	fu = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, b2, aS, fu)
	a = m.M
	if V == 0 {
		goto bx
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b6 {
		A = V
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b6 + 1
	A = V
W:
	b9 = Fn11801(m, ao, A)
	a = m.M
	if 0 <= b9 {
		goto by
	}
	P = A
	Q = 875
	goto l
bu:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto X
	}
	fq = m.G16
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_GivenExceptionMatches(m, b4, fr)
	a = m.M
	if fs != 0 {
		goto bz
	}
	c = 874
	goto a
X:
	b5 = Fn11645(m, aR)
	a = m.M
	if b5 != 0 {
		k = b5
		goto U
	}
	c = 874
	goto a
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
bx:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto Y
	}
	fv = m.G16
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, b7, fw)
	a = m.M
	if fx != 0 {
		goto bA
	}
	c = 875
	goto a
Y:
	b8 = Fn11645(m, aS)
	a = m.M
	if b8 != 0 {
		A = b8
		goto W
	}
	c = 875
	goto a
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
by:
	ca = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ca {
		goto Z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cb
	if cb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	if b9 == 0 {
		goto bB
	}
	cc = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[123])))
	aT = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[128])))
	fz = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, fy, aT, fz)
	a = m.M
	if W == 0 {
		goto bC
	}
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cd {
		i = W
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cd + 1
	i = W
aa:
	fD = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[129])))
	fE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if ck == 0 {
		goto bD
	}
	fF = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, i, cj)
	a = m.M
	j = fF
bE:
	if j != 0 {
		goto bF
	}
	as = i
	at = 876
	goto bh
bB:
	cg = m.G5
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ch {
		e = cg
		goto b
	}
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(ci))) = ch + 1
	e = ci
	goto b
bC:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto ab
	}
	fA = m.G16
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, ce, fB)
	a = m.M
	if fC != 0 {
		goto bG
	}
	c = 876
	goto a
ab:
	cf = Fn11645(m, aT)
	a = m.M
	if cf != 0 {
		i = cf
		goto aa
	}
	c = 876
	goto a
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
bD:
	fG = m.Env.PyObject_GetAttr(m, i, cj)
	a = m.M
	j = fG
	goto bE
bF:
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cl {
		goto ac
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cm
	if cm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ac:
	fH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fI = m.G21
	if fH == fI {
		goto bH
	}
	B = 0
	cr = b + 68
	E = j
	cs = -2147483648
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	fJ = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[130])))
	if C == 0 {
		goto bJ
	}
	ct = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ct {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ct + 1
bK:
	cu = m.Env.PyObject_Vectorcall(m, E, cr, cs, C)
	a = m.M
	if B == 0 {
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cv {
		goto r
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cw
	if cw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	cx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cx {
		goto ad
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cy
	if cy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ad:
	cz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cz {
		goto ae
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cA
	if cA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	if cu != 0 {
		e = cu
		goto b
	}
	c = 876
	goto a
bH:
	aU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cn {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cn + 1
bL:
	co = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < co {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = co + 1
bM:
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cp {
		goto af
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cq
	if cq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	B = aV
	cr = b + 64
	E = aU
	cs = 1
	goto bI
bJ:
	ad = B
	ae = E
	af = 876
	goto c
bv:
	aW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cB {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cB + 1
bN:
	cC = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cC {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cC + 1
bO:
	cD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cD {
		goto ag
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cE
	if cE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ag:
	F = aX
	cF = b + 64
	X = aW
	cG = 1
	goto bw
bk:
	fP = m.Env.PyObject_GetAttr(m, l, cN)
	a = m.M
	n = fP
	goto bl
bm:
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cP {
		goto ah
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cQ
	if cQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ah:
	fQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fR = m.G21
	if fQ == fR {
		goto bP
	}
	G = 0
	cV = b + 68
	Y = n
	cW = -2147483648
bQ:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	cY = Fn11635(m, Y, cV, cW)
	a = m.M
	if G == cX {
		goto s
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cZ {
		goto s
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c0
	if c0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c1 {
		goto ai
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c2
	if c2 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ai:
	if cY != 0 {
		e = cY
		goto b
	}
	c = 871
	goto a
bP:
	aY = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cR {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cR + 1
bR:
	cS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cS {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cS + 1
bS:
	cT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cT {
		goto aj
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cU
	if cU != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aj:
	G = aZ
	cV = b + 64
	Y = aY
	cW = 1
	goto bQ
be:
	fV = m.Env.PyObject_GetAttr(m, o, c3)
	a = m.M
	p = fV
	goto bf
bi:
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < c9 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = c9 + 1
bT:
	da = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < da {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = da + 1
bU:
	db = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < db {
		goto ak
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dc
	if dc != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ak:
	Z = a0
	dd = b + 64
	H = a1
	de = 2
	goto bj
a2:
	f1 = m.Env.PyObject_GetAttr(m, q, dk)
	a = m.M
	d = f1
	goto a3
a4:
	dm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dm {
		goto al
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dn
	if dn != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	do = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[123])))
	a2 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[131])))
	f3 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, f2, a2, f3)
	a = m.M
	if aa == 0 {
		goto bV
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dp {
		r = aa
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dp + 1
	r = aa
am:
	f7 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[136])))
	f8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(f8)+72))
	if dt == 0 {
		goto bW
	}
	f9 = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, r, ds)
	a = m.M
	s = f9
bX:
	au = 867
	if s != 0 {
		goto bY
	}
	av = 0
	aw = r
	ag = d
	ax = au
	goto m
an:
	ad = 0
	ae = d
	af = 867
	goto c
bV:
	dq = m.Env.PyErr_Occurred(m)
	a = m.M
	if dq == 0 {
		goto bZ
	}
	f4 = m.G16
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, dq, f5)
	a = m.M
	if f6 == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	dr = Fn11645(m, a2)
	a = m.M
	if dr == 0 {
		goto an
	}
	r = dr
	goto am
bW:
	ga = m.Env.PyObject_GetAttr(m, r, ds)
	a = m.M
	s = ga
	goto bX
bY:
	du = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < du {
		goto ao
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dv
	if dv != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ao:
	dw = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[123])))
	a3 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[131])))
	gc = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gb, a3, gc)
	a = m.M
	if ab == 0 {
		goto b0
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dx {
		t = ab
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dx + 1
	t = ab
ap:
	gg = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[137])))
	gh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gh)+72))
	if dB == 0 {
		goto b1
	}
	gi = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, t, dA)
	a = m.M
	I = gi
b2:
	if I == 0 {
		av = s
		aw = t
		ag = d
		ax = au
		goto m
	}
	dC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dC {
		goto aq
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dD
	if dD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	gk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gl = m.G21
	if gk == gl {
		goto b3
	}
	dI = b + 64 | 4
	ac = d
	J = 0
	dJ = -2147483645
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gn
	dK = Fn11635(m, ac, dI, dJ)
	a = m.M
	if J == 0 {
		goto t
	}
	dL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dL {
		goto t
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dM
	if dM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	dN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dN {
		goto ar
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dO
	if dO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ar:
	dP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dP {
		goto as
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dQ
	if dQ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
as:
	dR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dR {
		goto at
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dS
	if dS != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
at:
	if dK != 0 {
		e = dK
		goto b
	}
	c = 867
	goto a
b0:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto b5
	}
	gd = m.G16
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_GivenExceptionMatches(m, dy, ge)
	a = m.M
	if gf == 0 {
		ad = s
		ae = d
		af = au
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	dz = Fn11645(m, a3)
	a = m.M
	if dz == 0 {
		ad = s
		ae = d
		af = au
		goto c
	}
	t = dz
	goto ap
b1:
	gj = m.Env.PyObject_GetAttr(m, t, dA)
	a = m.M
	I = gj
	goto b2
b3:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < dE {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = dE + 1
b6:
	dF = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dF {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dF + 1
b7:
	dG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dG {
		goto au
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dH
	if dH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
au:
	dI = b + 64
	ac = a4
	J = a5
	dJ = 4
	goto b4
aX:
	gs = m.Env.PyObject_GetAttr(m, u, dW)
	a = m.M
	f = gs
	goto aY
aZ:
	d0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < d0 {
		goto av
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = d1
	if d1 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
av:
	d2 = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[123])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[131])))
	gu = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gt, a6, gu)
	a = m.M
	if ah == 0 {
		goto b8
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d3 {
		v = ah
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = d3 + 1
	v = ah
aw:
	gy = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[137])))
	gz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if d7 == 0 {
		goto b9
	}
	gA = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, v, d6)
	a = m.M
	K = gA
ca:
	if K != 0 {
		goto cb
	}
	aj = v
	ay = 0
	az = f
	aA = dY
	goto D
b8:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto cc
	}
	gv = m.G16
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_GivenExceptionMatches(m, d4, gw)
	a = m.M
	if gx == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	d5 = Fn11645(m, a6)
	a = m.M
	if d5 == 0 {
		goto F
	}
	v = d5
	goto aw
b9:
	gB = m.Env.PyObject_GetAttr(m, v, d6)
	a = m.M
	K = gB
	goto ca
cb:
	d8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d8 {
		goto ax
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d9
	if d9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ax:
	gC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gD = m.G21
	if gC == gD {
		goto cd
	}
	L = 0
	ee = b + 64 | 4
	ai = f
	ef = -2147483645
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gF
	eg = Fn11635(m, ai, ee, ef)
	a = m.M
	if L == 0 {
		goto u
	}
	eh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eh {
		goto u
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ei
	if ei != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
u:
	ej = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ej {
		goto ay
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ek
	if ek != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ay:
	el = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < el {
		goto az
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = em
	if em != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
az:
	if eg != 0 {
		e = eg
		goto b
	}
	c = 866
	goto a
cd:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ea = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ea {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = ea + 1
cf:
	eb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eb {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = eb + 1
cg:
	ec = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ec {
		goto aA
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ed
	if ed != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aA:
	L = a8
	ee = b + 64
	ai = a7
	ef = 4
	goto ce
}
func Fn11923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fg = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fg
	hk = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[140])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 68338
	fs = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ay
	}
	b3 = an + 5130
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
	b5 = an + 21920
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b5
	ft = m.G12
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, an+104287, c)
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
	Fn11626(m, b8+68187, 1089, b8+2932)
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
	Fn11626(m, e4+68187, j, e4+2932)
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
	b1 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[141])))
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
	fi = Fn11780(m, l3, l1+l2<<2, c+80, c+96, l2, bi, fh+68338)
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
	aR = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[142])))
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
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aS + 68338
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aS + 5883
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aS + 104833
	fl = m.G12
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, aS+104287, c+48)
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
	aV = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[142])))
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
	b3 = an + 5883
	goto az
aA:
	b4 = 1
	goto aB
aC:
	b5 = an + 104833
	goto aD
aE:
	fx = m.G9
	if u == fx {
		goto E
	}
	fy = m.G10
	if u == fy {
		goto E
	}
	fz = m.G5
	if u != fz {
		goto aQ
	}
E:
	fA = m.G9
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
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = fC
	aX = 1094
	fD = m.G22
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	aG = Fn11635(m, fE, c+84, -2147483647)
	a = m.M
	if aG == bo {
		j = aX
		k = d
		l = bo
		goto a
	}
	ao = 0
	Fn11676(m, aG, ao, ao, ao)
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
	Fn11626(m, eZ+68187, ab, eZ+2932)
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
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[144])))
	cg = Fn11833(m, d, fH)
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
	hg = m.G12
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_Format(m, hh, hf+61493, c+32)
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
	Fn11626(m, eR+68187, V, eR+2932)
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
	c4 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[145])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[146])))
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
	cj = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[145])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[147])))
	cx = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[146])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[144])))
	cD = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[145])))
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
	cH = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[148])))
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
	f2 = m.G9
	if t == f2 {
		goto Q
	}
	f3 = m.G10
	if t == f3 {
		goto Q
	}
	f4 = m.G5
	if t != f4 {
		goto bg
	}
Q:
	f5 = m.G9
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
	cQ = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[149])))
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
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[150])))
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
	aZ = Fn11827(m, g, aq, 1)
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
	e = Fn11827(m, d, ae, c6)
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
	c9 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[146])))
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
	df = Fn11833(m, e, ar)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[146])))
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
	di = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[145])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[145])))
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
	dK = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[146])))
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
	w = Fn11921(m, e, as, dB)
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
	dM = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[145])))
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
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[147])))
	d1 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[146])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[144])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[145])))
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
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[144])))
	ec = Fn11826(m, w, gT)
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
	ee = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[148])))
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
	gY = m.G9
	if x == gY {
		goto al
	}
	gZ = m.G10
	if x == gZ {
		goto al
	}
	g0 = m.G5
	if x != g0 {
		goto bW
	}
al:
	g1 = m.G9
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
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[150])))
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
	er = Fn11833(m, f, at)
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
	eu = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[146])))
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
	aL = Fn11827(m, h, i, 1)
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
	ex = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[145])))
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
	av = Fn11789(m, i, au, au, au, c+108, au, au, au)
	a = m.M
	if av == 0 {
		by = 1118
		goto v
	}
	eA = Fn11827(m, h, av, 1)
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
	a2 = Fn11921(m, f, aw, 1)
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
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[144])))
	eM = Fn11826(m, a2, hd)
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
func Fn12161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn12032(m, eF+4755, 380, eF+2742)
	a = m.M
	O = D
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ + 4774
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ + 104833
	gr = m.G12
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = m.Env.PyErr_Format(m, gs, aJ+104287, b+80)
	a = m.M
	goto b
K:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	O = eA
	goto d
aB:
	eH = m.G1
	gu = *(*int64)(unsafe.Add(a, uint32(eH)+uint32(_consts[151])))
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
	eJ = Fn12116(m, l3, l1+l2<<2, b+104, d, b+100, bo, aK, eI+4774, 1)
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
	eK = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[152])))
	aM = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[153])))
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
	eT = m.G31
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
	eV = m.G11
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
	eZ = m.Env.Py_EnterRecursiveCall(m, eY+11065)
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
	e4 = m.G31
	if bT == e4 {
		goto aX
	}
	e5 = m.G32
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
	cm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[154])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[155])))
	co = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < co {
		cp = a0
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = co + 1
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[155])))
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
	fu = m.G31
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
	fx = m.G12
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	m.Env.PyErr_SetString(m, fy, fw+56954)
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
	Fn12032(m, el+4755, aD, el+2742)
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
	eP = m.G16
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
	*(*int32)(unsafe.Add(a, uint32(b))) = am + 4774
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am + 104833
	eM = m.G12
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, am+104287, b)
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
	aO = Fn12039(m, aM)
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
	eW = m.G11
	bJ = Fn12026(m, eW, b+108, -2147483647)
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
	e2 = m.G19
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	m.Env.PyErr_SetString(m, e3, e1+43629)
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
	gl = Fn12126(m)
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
	e9 = m.G22
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = m.Env.PyErr_Format(m, fa, e8+104371, b+32)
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
	b4 = 21920
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b3 + b4
	fc = m.G22
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_Format(m, fd, b3+45284, b+48)
	a = m.M
	q = 0
	r = aU
	s = b2
	goto a
bj:
	b4 = 104833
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
		bg = ff + 21920
		goto t
	}
	af = m.T0[ar].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	fh = m.G1
	if af == 0 {
		bf = 1
		bg = fh + 104833
		goto t
	}
	ag = m.T0[ar].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	fi = m.G1
	if ag == 0 {
		bf = 2
		bg = fi + 21920
		goto t
	}
	ce = 0
	fj = m.T0[ar].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	fk = Fn12125(m, fj, 3)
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
	fB = m.G11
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
	fF = m.Env.Py_EnterRecursiveCall(m, fE+11065)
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
	cF = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[156])))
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
	cL = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[157])))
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
	fQ = m.G21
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
	i = Fn12026(m, aj, cU, cV)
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
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[158])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[159])))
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
	fC = m.G11
	a4 = Fn12026(m, fC, b+108, -2147483647)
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
	fI = m.G19
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	m.Env.PyErr_SetString(m, fJ, fH+43629)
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
	ge = m.Env.Py_EnterRecursiveCall(m, gd+11065)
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
	gh = m.G19
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	m.Env.PyErr_SetString(m, gi, gg+43629)
	a = m.M
as:
	Z = 0
	goto ap
bD:
	dm = m.G1
	Fn12032(m, dm+4755, 383, dm+2742)
	a = m.M
	Fn12128(m, ak, b+116, b+124, b+120)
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
	f7 = m.G9
	if o == f7 {
		goto aw
	}
	f8 = m.G10
	if o == f8 {
		goto aw
	}
	f9 = m.G5
	if o != f9 {
		goto bL
	}
aw:
	ga = m.G9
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
	Fn12055(m, gc, V, W, X)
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
	f2 = m.Env.Py_EnterRecursiveCall(m, f1+11065)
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
	f5 = m.G19
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	m.Env.PyErr_SetString(m, f6, f4+43629)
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
	gn = m.G22
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	gq = m.Env.PyErr_Format(m, gp, gm+45284, b+64)
	a = m.M
	q = G
	r = bh
	s = aq
	goto a
}
