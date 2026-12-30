//go:build !arm64 && !amd64

package p69

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p68"
	"unsafe"
)

func Fn743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL + 69641
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aL + 100125
	fK = m.G15
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_Format(m, fL, aL+99579, b+16)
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
	Fn589(m, cl+69622, 222, cl+2522)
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
	fW = m.G23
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
	g = Fn599(m, ak, cv, cu)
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
	fX = m.G32
	if cA == fX {
		goto aG
	}
	fY = m.G31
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
	gg = m.G23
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
	d = Fn599(m, aq, c6, c7)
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
	Fn589(m, eG+69622, ad, eG+2522)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM + 69641
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM + 100125
	fN = m.G15
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = m.Env.PyErr_Format(m, fO, aM+99579, b+48)
	a = m.M
	goto b
K:
	if l2 != 1 {
		goto aB
	}
	bb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 69641
	fG = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fG
	fH = m.G15
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = m.Env.PyErr_Format(m, fI, bb+91794, b)
	a = m.M
	goto b
L:
	fs = m.G1
	ft = Fn729(m, l3, l1+l2<<2, b+224, b+192, l2, a9, fs+69641)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b8 + 69641
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fC
	fD = m.G15
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	fF = m.Env.PyErr_Format(m, fE, b8+91794, b+80)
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
	Fn589(m, e0+69622, ai, e0+2522)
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
	g5 = Fn738(m)
	a = m.M
	if g5 != 0 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eH
	eK = m.G1
	if D != 0 {
		goto a0
	}
	eL = 20997
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eK + eL
	g6 = m.G26
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = m.Env.PyErr_Format(m, g7, eK+42843, b+176)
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
	gD = m.G23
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
	Fn589(m, df+69622, 248, df+2522)
	a = m.M
	C = 0
	goto j
aD:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto bc
	}
	fS = m.G18
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, co, fT)
	a = m.M
	if fU == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bc:
	cp = Fn592(m, bd)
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
	f1 = m.G26
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_Format(m, f2, f0+99663, b+144)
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
	cJ = 20997
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cI + cJ
	f4 = m.G26
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_Format(m, f5, cI+42843, b+160)
	a = m.M
	bJ = bh
	bK = cH
	goto E
bk:
	cJ = 100125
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
	f9 = Fn736(m, f8, 2)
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
	gc = m.G18
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_GivenExceptionMatches(m, c0, gd)
	a = m.M
	if ge == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	c1 = Fn592(m, bm)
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
	gv = m.G18
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_GivenExceptionMatches(m, ds, gw)
	a = m.M
	if gx == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	dt = Fn592(m, bp)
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
	gF = m.G32
	if dQ == gF {
		goto bw
	}
	gG = m.G31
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
	g0 = Fn738(m)
	a = m.M
	if g0 != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz
	g1 = m.G1
	g2 = m.G26
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, g1+42843, b+128)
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
	gK = m.G26
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = m.Env.PyErr_Format(m, gL, gJ+99663, b+96)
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
	d0 = 20997
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dZ + d0
	gN = m.G26
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_Format(m, gO, dZ+42843, b+112)
	a = m.M
	G = d
	H = c
	I = e
	J = dY
	K = f
	goto d
bI:
	d0 = 100125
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
		bz = gQ + 20997
		bA = eb
		goto J
	}
	gS = m.G1
	T = m.T0[a0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if T == 0 {
		by = 1
		bz = gS + 100125
		bA = 0
		goto J
	}
	gT = m.G1
	ax = m.T0[a0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ax == 0 {
		by = 2
		bz = gT + 20997
		bA = T
		goto J
	}
	gU = m.T0[a0].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	gV = Fn736(m, gU, 3)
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
	eL = 100125
	goto a1
}
func Fn752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eC, b, bp, eD, aC, bq, aV, br, aW, bs, eE, eF, aX, bt, aY, bu int32
	var aD, eG, eH, eI, eJ, eK, bv, aZ, a0, bw, eL, bx, by, a1, J, K int32
	var eM, eN, eO, eP, bz, bA, a2, s, eQ, eR, L, bB, eS, eT, i, a3 int32
	var ae, bC, bD, bE, d, eU, bF, eV, bG, eW, eX, g, bH, eY, a4, eZ int32
	var af, bI, bJ, e0, e1, e2, bK, k, e3, e4, e5, e6, bL, e7, e8, bM int32
	var ag, e9, fa, a5, a6, bN, bO, bP, bQ, ah, bR, N, bS, l, bT, bU int32
	var bV, bW, bX, bY, fb, fc, fd, fe, bZ, b0, b1, b2, b3, ff, b4, fg int32
	var b5, fh, fi, a7, b6, b7, c, fj, b8, fk, b9, fl, fm, j, aE, fn int32
	var fo, fp, fq, ca, cb, cc, cd, ce, cf, fr, a8, fs, ai, cg, ch, ft int32
	var fu, fv, ci, t, fw, fx, a9, ba, cj, ck, cl, cm, aj, cn, O, co int32
	var n, cp, cq, cr, cs, fy, fz, fA, fB, ct, cu, cv, cw, cx, cy, fC int32
	var bb, fD, ak, cz, cA, fE, fF, fG, cB, cC, fH, bc, fI, al, cD, cE int32
	var fJ, fK, fL, cF, u, fM, fN, bd, be, cG, cH, cI, cJ, cK, am, P int32
	var cL, o, cM, cN, cO, cP, cQ, fO, fP, fQ, fR, cR, cS, cT, cU, cV int32
	var cW, fS, fT, v, fU, fV, bf, bg, cX, cY, cZ, c0, c1, Q, c2, aF int32
	var fW, x, c3, R, c4, c5, c6, c7, c8, c9, da, aG, db, dc, dd, de int32
	var df, fX, bh, fY, an, dg, dh, fZ, f0, f1, di, p, dj, f2, bi, f3 int32
	var ao, dk, dl, f4, f5, f6, dm, S, f7, f8, bj, bk, dn, do, dp, dq int32
	var dr, ap, ds, T, q, dt, du, dv, dw, dx, dy, f9, ga, gb, gc, dz int32
	var dA, dB, dC, dD, dE, gd, ge, aH, dF, dG, dH, dI, dJ, U, V, W int32
	var X, r, gf, dK, gg, dL, gh, gi, y, gj, gk, bl, bm, dM, dN, dO int32
	var dP, Y, dQ, z, dR, gl, A, dS, Z, dT, dU, dV, dW, dX, dY, dZ int32
	var d0, d1, aI, d2, d3, d4, d5, aq, ar, as, at, au, d6, d7, aJ, av int32
	var aw, B, d8, d9, ea, eb, bn, bo, h, ec, aK, aL, aM, aN, ed, ee int32
	var ax, ay, az, aa, ab, ac, ad, ef, eg, aO, aP, C, eh, ei, ej, ek int32
	var el, e, f, em, D, E, F, en, eo, G, H, I, ep, eq, er, es int32
	var w, aQ, et, eu, aR, ev, ew, aA, aS, gm, gn, gp, aT, ex, ey, aU int32
	var ez, eA, eB, aB int32
	var gq int64
	_, _ = eI, gp
	eC = m.G0
	b = eC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bp = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eD
	gq = *(*int64)(unsafe.Add(a, uint32(bp)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gq
	if l3 == 0 {
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto f
	}
	if aC == 0 {
		goto C
	}
	bq = l1 + l2<<2
	switch l2 {
	case 0:
		goto aC
	case 1:
		goto D
	case 2:
		goto aD
	default:
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aD + 63213
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD + 20997
	eG = m.G15
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, aD+99579, b)
	a = m.M
g:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aU == 0 {
		goto n
	}
	ez = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ez {
		goto n
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eA
	if eA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
n:
	eB = m.G1
	Fn589(m, eB+63194, 369, eB+2522)
	a = m.M
	aB = 0
h:
	m.G0 = b + 80
	return aB
f:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aT == 0 {
		goto g
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ex {
		goto g
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ey
	if ey != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aS + 63213
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS + 20997
	gm = m.G15
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, aS+99579, b+32)
	a = m.M
	goto f
aF:
	aA = J + 2
	goto c
aG:
	aA = J + 3
	goto c
i:
	bA = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eQ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[15])))
	L = Fn575(m, eR, b+64, 1)
	a = m.M
	if L != 0 {
		goto aH
	}
	bB = m.G1
	Fn589(m, bB+63194, 381, bB+2522)
	a = m.M
	w = 0
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == 0 {
		goto o
	}
	et = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < et {
		goto o
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eu
	if eu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
o:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR == 0 {
		aB = w
		goto h
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ev {
		aB = w
		goto h
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ew
	if ew != 0 {
		aB = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	aB = w
	goto h
E:
	bv = (2 - l2) & 3
	if bv == 0 {
		a1 = l2
		goto aI
	}
	aZ = l2
	a0 = b + 56 + l2<<2
	bw = bv
aJ:
	eL = *(*int32)(unsafe.Add(a, uint32(a0)))
	if eL == 0 {
		aA = aZ
		goto c
	}
	bx = aZ + 1
	by = bw + -1
	if by != 0 {
		aZ = bx
		a0 = a0 + 4
		bw = by
		goto aJ
	}
	a1 = bx
aI:
	if uint32(l2+1) < 3 {
		goto i
	}
	J = a1
	K = b + 56 + a1<<2
aK:
	eM = *(*int32)(unsafe.Add(a, uint32(K)))
	if eM == 0 {
		aA = J
		goto c
	}
	eN = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if eN != 0 {
		goto aL
	}
	aA = J + 1
	goto c
aC:
	eJ = m.G1
	eK = Fn729(m, l3, bq, b+64, b+56, l2, aC, eJ+63213)
	a = m.M
	if eK < 0 {
		goto f
	}
	goto E
C:
	if l2 != 2 {
		goto aE
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bt {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bt + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bu {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bu + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY
	goto i
D:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bs {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bs + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	eE = m.G1
	eF = Fn729(m, l3, bq, b+64, b+56, l2, aC, eE+63213)
	a = m.M
	if eF < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto E
aD:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < br {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = br + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	goto D
aL:
	eO = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if eO == 0 {
		goto aF
	}
	eP = *(*int32)(unsafe.Add(a, uint32(K+12)))
	if eP == 0 {
		goto aG
	}
	bz = J + 4
	if bz != 2 {
		J = bz
		K = K + 16
		goto aK
	}
	goto i
aH:
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[14])))
	i = Fn576(m, L, eT)
	a = m.M
	if i != 0 {
		goto aQ
	}
	a3 = 0
	aq = 381
	ar = L
	as = a3
	at = a3
	au = a3
F:
	d6 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < d6 {
		aJ = aq
		av = as
		aw = at
		B = au
		goto p
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = d7
	if d7 != 0 {
		aJ = aq
		av = as
		aw = at
		B = au
		goto p
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	aJ = aq
	av = as
	aw = at
	B = au
p:
	if B == 0 {
		goto q
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d8 {
		goto q
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d9
	if d9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
q:
	ea = m.G1
	Fn589(m, ea+63194, aJ, ea+2522)
	a = m.M
	eb = 0
	if i != 0 {
		D = av
		E = eb
		F = aw
		goto d
	}
	G = av
	H = eb
	I = aw
r:
	if I == 0 {
		goto s
	}
	ep = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ep {
		goto s
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eq
	if eq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	if G == 0 {
		w = H
		goto j
	}
	er = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < er {
		w = H
		goto j
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = es
	if es != 0 {
		w = H
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	w = H
	goto j
d:
	en = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < en {
		G = D
		H = E
		I = F
		goto r
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eo
	if eo != 0 {
		G = D
		H = E
		I = F
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	G = D
	H = E
	I = F
	goto r
a:
	em = m.G1
	Fn589(m, em+63194, f, em+2522)
	a = m.M
	D = e
	E = bE
	F = d
	goto d
G:
	e = 0
	f = el
	goto a
H:
	D = ek
	E = 0
	F = d
	goto d
k:
	if C == 0 {
		goto t
	}
	eh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eh {
		goto t
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ei
	if ei != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	ej = m.G1
	Fn589(m, ej+63194, aO, ej+2522)
	a = m.M
	ek = aP
	goto H
l:
	ef = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ef {
		aO = ab
		aP = ac
		C = ad
		goto k
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eg
	if eg != 0 {
		aO = ab
		aP = ac
		C = ad
		goto k
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	aO = ab
	aP = ac
	C = ad
	goto k
m:
	if ax == 0 {
		aO = ay
		aP = c
		C = az
		goto k
	}
	aa = ax
	ab = ay
	ac = c
	ad = az
	goto l
I:
	ed = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ed {
		ax = aK
		ay = aL
		az = aN
		goto m
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ee
	if ee != 0 {
		ax = aK
		ay = aL
		az = aN
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	ax = aK
	ay = aL
	az = aN
	goto m
aR:
	aK = Y
	aL = 390
	aM = y
	aN = z
	goto I
b:
	ec = *(*int32)(unsafe.Add(a, uint32(h)))
	if ec <= 1073741823 {
		goto aS
	}
	D = c
	E = h
	F = h
	goto d
u:
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	h = bo
	goto b
aQ:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
	if ae == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ae
	if ae != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
J:
	bE = 0
	d = m.Env.PySet_New(m, bE)
	a = m.M
	if d == 0 {
		el = 383
		goto G
	}
	eU = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[16])))
	eV = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(eV)+72))
	if bG == 0 {
		goto aT
	}
	eW = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, s, bF)
	a = m.M
	g = eW
aU:
	if g != 0 {
		goto aV
	}
	el = 385
	goto G
aT:
	eX = m.Env.PyObject_GetAttr(m, s, bF)
	a = m.M
	g = eX
	goto aU
aV:
	bH = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[5])))
	a4 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[17])))
	eZ = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, eY, a4, eZ)
	a = m.M
	if af == 0 {
		goto aW
	}
	bI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bI {
		k = af
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bI + 1
	k = af
K:
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[18])))
	e5 = m.Env.PyObject_GetOptionalAttr(m, g, e4, b+64)
	a = m.M
	if e5 != 0 {
		goto aX
	}
	e6 = m.G5
	bL = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < bL {
		goto aY
	}
	e7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e7))) = bL + 1
aY:
	e8 = m.G5
	ag = e8
aZ:
	e9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fa = m.G23
	if e9 == fa {
		goto a0
	}
	ah = k
	bR = b + 68
	N = 0
	bS = -2147483646
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	l = Fn599(m, ah, bR, bS)
	a = m.M
	if N == 0 {
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	bV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bV {
		goto L
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bW
	if bW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
L:
	bX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bX {
		goto M
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bY
	if bY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
M:
	if l != 0 {
		goto a2
	}
	e = g
	f = 386
	goto a
aW:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto N
	}
	e0 = m.G18
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, bJ, e1)
	a = m.M
	if e2 != 0 {
		goto a3
	}
	e = g
	f = 386
	goto a
N:
	bK = Fn592(m, a4)
	a = m.M
	if bK != 0 {
		k = bK
		goto K
	}
	e = g
	f = 386
	goto a
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aX:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bM != 0 {
		ag = bM
		goto aZ
	}
	aa = k
	ab = 386
	ac = g
	ad = 0
	goto l
a0:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bN {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bN + 1
a4:
	bO = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bO {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bO + 1
a5:
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto O
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	ah = a5
	bR = b + 64
	N = a6
	bS = 3
	goto a1
a2:
	fb = m.G9
	if l == fb {
		goto P
	}
	fc = m.G10
	if l == fc {
		goto P
	}
	fd = m.G5
	if l != fd {
		goto a6
	}
P:
	fe = m.G9
	b1 = base.B2i32(l == fe)
a7:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b2 {
		goto Q
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b3
	if b3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	if b1 == 0 {
		c = g
		goto R
	}
	ff = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[18])))
	fg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(fg)+72))
	if b5 == 0 {
		goto a8
	}
	fh = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, g, b4)
	a = m.M
	a7 = fh
a9:
	if a7 != 0 {
		goto ba
	}
	e = g
	f = 387
	goto a
x:
	gf = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[19])))
	gg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gg)+72))
	if dL == 0 {
		goto bb
	}
	gh = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, s, dK)
	a = m.M
	y = gh
bc:
	if y != 0 {
		goto bd
	}
	aa = r
	ab = 390
	ac = c
	ad = 0
	goto l
e:
	if V == 0 {
		aJ = U
		av = W
		aw = d
		B = X
		goto p
	}
	aq = U
	ar = V
	as = W
	at = d
	au = X
	goto F
a6:
	bZ = 0
	b0 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bZ <= b0 {
		b1 = b0
		goto a7
	}
	U = 386
	V = l
	W = g
	X = bZ
	goto e
R:
	fj = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[19])))
	fk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if b9 == 0 {
		goto be
	}
	fl = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, s, b8)
	a = m.M
	j = fl
bf:
	aE = 389
	if j == 0 {
		e = c
		f = aE
		goto a
	}
	fn = m.G9
	if j == fn {
		goto S
	}
	fo = m.G10
	if j == fo {
		goto S
	}
	fp = m.G5
	if j != fp {
		goto bg
	}
S:
	fq = m.G9
	cc = base.B2i32(j == fq)
bh:
	cd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cd {
		goto T
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ce
	if ce != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	if cc == 0 {
		goto U
	}
	cf = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[5])))
	a8 = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[17])))
	fs = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fr, a8, fs)
	a = m.M
	if ai == 0 {
		goto bi
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cg {
		t = ai
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cg + 1
	t = ai
V:
	fw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fx = m.G23
	if fw == fx {
		goto bj
	}
	aj = t
	cn = b + 68
	O = 0
	co = -2147483646
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	n = Fn599(m, aj, cn, co)
	a = m.M
	if O == 0 {
		goto y
	}
	cp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cp {
		goto y
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cq
	if cq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	cr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cr {
		goto W
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cs
	if cs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
W:
	if n == 0 {
		e = c
		f = aE
		goto a
	}
	fy = m.G9
	if n == fy {
		goto X
	}
	fz = m.G10
	if n == fz {
		goto X
	}
	fA = m.G5
	if n != fA {
		goto bl
	}
X:
	fB = m.G9
	cv = base.B2i32(n == fB)
bm:
	cw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cw {
		goto Y
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cx
	if cx != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	if cv != 0 {
		goto U
	}
	cy = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[5])))
	bb = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[20])))
	fD = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fC, bb, fD)
	a = m.M
	if ak == 0 {
		goto bn
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cz {
		r = ak
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cz + 1
	r = ak
	goto x
a8:
	fi = m.Env.PyObject_GetAttr(m, g, b4)
	a = m.M
	a7 = fi
	goto a9
ba:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b6 {
		goto Z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b7
	if b7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Z:
	c = a7
	goto R
be:
	fm = m.Env.PyObject_GetAttr(m, s, b8)
	a = m.M
	j = fm
	goto bf
bg:
	ca = 0
	cb = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if ca <= cb {
		cc = cb
		goto bh
	}
	U = 389
	V = j
	W = c
	X = ca
	goto e
U:
	cC = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[5])))
	bc = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[17])))
	fI = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fH, bc, fI)
	a = m.M
	if al == 0 {
		goto bo
	}
	cD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cD {
		u = al
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cD + 1
	u = al
aa:
	fM = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fN = m.G23
	if fM == fN {
		goto bp
	}
	cK = b + 68
	am = u
	P = 0
	cL = -2147483646
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	o = Fn599(m, am, cK, cL)
	a = m.M
	if P == 0 {
		goto z
	}
	cM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cM {
		goto z
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cN
	if cN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	cO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cO {
		goto ab
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cP
	if cP != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ab:
	cQ = 391
	if o == 0 {
		e = c
		f = cQ
		goto a
	}
	fO = m.G9
	if o == fO {
		goto ac
	}
	fP = m.G10
	if o == fP {
		goto ac
	}
	fQ = m.G5
	if o != fQ {
		goto br
	}
ac:
	fR = m.G9
	cT = base.B2i32(o == fR)
bs:
	cU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cU {
		goto ad
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cV
	if cV != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	if cT == 0 {
		goto ae
	}
	cW = m.Env.PySequence_Contains(m, a2, c)
	a = m.M
	if cW < 0 {
		e = c
		f = cQ
		goto a
	}
	if cW != 0 {
		goto ae
	}
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[21])))
	v = Fn577(m, fT)
	a = m.M
	if v != 0 {
		goto bt
	}
	e = c
	f = 392
	goto a
bi:
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		goto bu
	}
	ft = m.G18
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_GivenExceptionMatches(m, ch, fu)
	a = m.M
	if fv == 0 {
		e = c
		f = aE
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	ci = Fn592(m, a8)
	a = m.M
	if ci == 0 {
		e = c
		f = aE
		goto a
	}
	t = ci
	goto V
bj:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cj {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cj + 1
bv:
	ck = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ck {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ck + 1
bw:
	cl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cl {
		goto af
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cm
	if cm != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
af:
	aj = a9
	cn = b + 64
	O = ba
	co = 3
	goto bk
bl:
	ct = 0
	cu = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if ct <= cu {
		cv = cu
		goto bm
	}
	U = 389
	V = n
	W = c
	X = ct
	goto e
bn:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto ag
	}
	fE = m.G18
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = m.Env.PyErr_GivenExceptionMatches(m, cA, fF)
	a = m.M
	if fG != 0 {
		goto bx
	}
	e = c
	f = 390
	goto a
ag:
	cB = Fn592(m, bb)
	a = m.M
	if cB != 0 {
		r = cB
		goto x
	}
	e = c
	f = 390
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bo:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto ah
	}
	fJ = m.G18
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, cE, fK)
	a = m.M
	if fL != 0 {
		goto by
	}
	e = c
	f = 391
	goto a
ah:
	cF = Fn592(m, bc)
	a = m.M
	if cF != 0 {
		u = cF
		goto aa
	}
	e = c
	f = 391
	goto a
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bp:
	bd = *(*int32)(unsafe.Add(a, uint32(u)+8))
	be = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < cG {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = cG + 1
bz:
	cH = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < cH {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = cH + 1
bA:
	cI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cI {
		goto ai
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cJ
	if cJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ai:
	cK = b + 64
	am = bd
	P = be
	cL = 3
	goto bq
br:
	cR = 0
	cS = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cR <= cS {
		cT = cS
		goto bs
	}
	ax = o
	ay = 391
	az = cR
	goto m
ae:
	df = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[5])))
	bh = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[17])))
	fY = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	an = m.Env.X_PyDict_GetItem_KnownHash(m, fX, bh, fY)
	a = m.M
	if an == 0 {
		goto bB
	}
	dg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dg {
		p = an
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dg + 1
	p = an
aj:
	dj = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[5])))
	bi = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[22])))
	f3 = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, f2, bi, f3)
	a = m.M
	if ao == 0 {
		goto bC
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dk {
		S = ao
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dk + 1
	S = ao
ak:
	f7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f8 = m.G23
	if f7 == f8 {
		goto bD
	}
	dr = b + 68
	ap = p
	ds = -2147483646
	T = 0
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	q = Fn599(m, ap, dr, ds)
	a = m.M
	if T == 0 {
		goto A
	}
	dt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dt {
		goto A
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = du
	if du != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
A:
	dv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dv {
		goto al
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dw
	if dw != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
al:
	dx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dx {
		goto am
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dy
	if dy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
am:
	if q != 0 {
		goto bF
	}
	e = c
	f = 393
	goto a
bt:
	fU = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fV = m.G23
	if fU == fV {
		goto bG
	}
	c1 = b + 68
	Q = v
	c2 = -2147483647
	aF = 0
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	fW = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[23])))
	if x == 0 {
		c9 = Q
		da = aF
		goto bI
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c3 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = c3 + 1
bJ:
	R = m.Env.PyObject_Vectorcall(m, Q, c1, c2, x)
	a = m.M
	Fn557(m, aF)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c4 {
		goto an
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c5
	if c5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
an:
	c6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < c6 {
		goto ao
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = c7
	if c7 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	if R != 0 {
		goto bK
	}
	c8 = 0
	c9 = c8
	da = c8
bI:
	U = 392
	V = c9
	W = c
	X = da
	goto e
bG:
	bf = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < cX {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = cX + 1
bL:
	cY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cY {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cY + 1
bM:
	cZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cZ {
		goto ap
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c0
	if c0 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ap:
	c1 = b + 64
	Q = bf
	c2 = 2
	aF = bg
	goto bH
bK:
	aG = m.Env.PyNumber_InPlaceOr(m, d, R)
	a = m.M
	if aG == 0 {
		aa = R
		ab = 392
		ac = c
		ad = 0
		goto l
	}
	db = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < db {
		goto aq
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dc
	if dc != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aq:
	dd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dd {
		h = aG
		goto b
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = de
	if de == 0 {
		bn = d
		bo = aG
		goto u
	}
	h = aG
	goto b
bB:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh == 0 {
		goto ar
	}
	fZ = m.G18
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_GivenExceptionMatches(m, dh, f0)
	a = m.M
	if f1 != 0 {
		goto bN
	}
	e = c
	f = 393
	goto a
ar:
	di = Fn592(m, bh)
	a = m.M
	if di != 0 {
		p = di
		goto aj
	}
	e = c
	f = 393
	goto a
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
as:
	dJ = 0
	aK = dJ
	aL = 393
	aM = p
	aN = dJ
	goto I
bC:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bO
	}
	f4 = m.G18
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, dl, f5)
	a = m.M
	if f6 == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bO:
	dm = Fn592(m, bi)
	a = m.M
	if dm == 0 {
		goto as
	}
	S = dm
	goto ak
bD:
	bj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dn {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dn + 1
bP:
	do = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < do {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = do + 1
bQ:
	dp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dp {
		goto at
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dq
	if dq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
at:
	dr = b + 64
	ap = bj
	ds = 3
	T = bk
	goto bE
bF:
	f9 = m.G9
	if q == f9 {
		goto au
	}
	ga = m.G10
	if q == ga {
		goto au
	}
	gb = m.G5
	if q != gb {
		goto bR
	}
au:
	gc = m.G9
	dB = base.B2i32(q == gc)
bS:
	dC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dC {
		goto av
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dD
	if dD != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
av:
	if dB != 0 {
		goto bT
	}
	h = d
	goto b
bR:
	dz = 0
	dA = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dz <= dA {
		dB = dA
		goto bS
	}
	U = 393
	V = q
	W = c
	X = dz
	goto e
bT:
	dE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dE {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dE + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	gd = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aH = m.Env.PyObject_VectorcallMethod(m, ge, b+64, int32(-2147483646), int32(0))
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dF {
		goto aw
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dG
	if dG != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aw:
	if aH == 0 {
		e = c
		f = 394
		goto a
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if !(dH <= 1073741823) {
		h = d
		goto b
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dI
	if dI != 0 {
		h = d
		goto b
	}
	bn = aH
	bo = d
	goto u
bb:
	gi = m.Env.PyObject_GetAttr(m, s, dK)
	a = m.M
	y = gi
	goto bc
bd:
	gj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gk = m.G23
	if gj == gk {
		goto bV
	}
	Y = r
	dQ = b + 68
	z = 0
	dR = -2147483647
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	gl = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[23])))
	if A == 0 {
		goto aR
	}
	dS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dS {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dS + 1
bX:
	Z = m.Env.PyObject_Vectorcall(m, Y, dQ, dR, A)
	a = m.M
	if z == 0 {
		goto B
	}
	dT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dT {
		goto B
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dU
	if dU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	dV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dV {
		goto ax
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dW
	if dW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	dX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dX {
		goto ay
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dY
	if dY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ay:
	dZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dZ {
		goto az
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d0
	if d0 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
az:
	if Z != 0 {
		goto bY
	}
	d1 = m.G1
	Fn589(m, d1+63194, 390, d1+2522)
	a = m.M
	ek = c
	goto H
bV:
	bl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dM {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dM + 1
bZ:
	dN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < dN {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = dN + 1
b0:
	dO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dO {
		goto aA
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dP
	if dP != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aA:
	Y = bl
	dQ = b + 64
	z = bm
	dR = 2
	goto bW
bY:
	aI = m.Env.PyNumber_InPlaceOr(m, d, Z)
	a = m.M
	if aI == 0 {
		aq = 390
		ar = Z
		as = c
		at = d
		au = 0
		goto F
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d2 {
		goto aB
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d3
	if d3 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aB:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d4 {
		h = aI
		goto b
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d5
	if d5 == 0 {
		bn = d
		bo = aI
		goto u
	}
	h = aI
	goto b
aS:
	*(*int32)(unsafe.Add(a, uint32(h))) = ec + 1
	D = c
	E = h
	F = h
	goto d
}
func Fn1465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gY = *(*int64)(unsafe.Add(a, uint32(eY)+uint32(_consts[25])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aT + 20395
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aT + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aT + 100125
	e6 = m.G15
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_Format(m, e7, aT+99579, b+16)
	a = m.M
c:
	b0 = m.G1
	Fn1341(m, b0+20376, 218, b0+2240)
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
	Fn1341(m, eM+20376, k, eM+2240)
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
	fa = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[28])))
	bg = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[29])))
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
	fg = m.G23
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
	e = Fn1347(m, am, ca, cb)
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
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[30])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[26])))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[27])))
	if bP < 1 {
		goto I
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	if e4 != 12 {
		goto I
	}
	bQ = m.G1
	bR = bP + -1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[27]))) = bR
	ak = *(*int32)(unsafe.Add(a, uint32(bQ+844772+bR<<2)+1476))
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
	e0 = Fn1439(m, l3, l1+l2<<2, b+72, b+68, l2, bd, eZ+20395)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ + 20395
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ + 100125
	e1 = m.G15
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_Format(m, e2, aQ+99579, b+48)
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
	fc = m.G18
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, b4, fd)
	a = m.M
	if fe == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	b5 = Fn1353(m, bg)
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
	fp = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[28])))
	bk = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[31])))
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
	fv = m.G23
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
	d = Fn1347(m, ap, cx, cy)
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
	fx = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[28])))
	bn = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[32])))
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
	a0 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[33])))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[34])))
	if dk < 1 {
		goto O
	}
	fY = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	if fY != 32 {
		goto O
	}
	dl = m.G1
	dm = dk + -1
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[34]))) = dm
	K = *(*int32)(unsafe.Add(a, uint32(dl+844772+dm<<2)+1512))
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
	f2 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[35])))
	f3 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[36])))
	f4 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[37])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[38])))
	f6 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[39])))
	r = Fn1467(m, f2, f1+677, f3, C, f4, f5, f6)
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
	f8 = m.G32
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
	fr = m.G18
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = m.Env.PyErr_GivenExceptionMatches(m, cr, fs)
	a = m.M
	if ft == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	cs = Fn1353(m, bk)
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
	fD = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[28])))
	bq = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[32])))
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
	fI = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[28])))
	br = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[40])))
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
	au = Fn1449(m, d, aU, aU)
	a = m.M
	if au == aU {
		aX = ab
		aY = u
		aZ = aU
		goto g
	}
	fN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fO = m.G23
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
	bu = Fn1347(m, av, cU, cV)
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
	fS = m.G15
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_Format(m, fT, fR+58385, b)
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
	fz = m.G18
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
	bo = Fn1353(m, bn)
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
	fF = m.G18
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
	cL = Fn1353(m, bq)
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
	fK = m.G18
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	fM = m.Env.PyErr_GivenExceptionMatches(m, cO, fL)
	a = m.M
	if fM == 0 {
		goto ae
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bk:
	cP = Fn1353(m, br)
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
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[41])))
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
	aW = Fn1348(m, t, ae)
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
	Fn1341(m, dw+23938, a1, dw+2240)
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
	gX = m.G23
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
	ew = Fn1347(m, aB, eu, ev)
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
	Fn1343(m, ah, gT, gU, gV)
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
	gf = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[28])))
	bz = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[42])))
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
	gh = m.G18
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_GivenExceptionMatches(m, dH, gi)
	a = m.M
	if gj == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	dI = Fn1353(m, bz)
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
	gk = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[28])))
	bA = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[42])))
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
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[43])))
	af = Fn1344(m, gr)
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
	gm = m.G18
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
	dR = Fn1353(m, bA)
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
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[44])))
	E = Fn1344(m, gt)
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
	Fn1339(m, ah, b+92, b+88, b+84)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ej {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ej + 1
bE:
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[30])))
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
	gL = Fn1340(m, ah, gK)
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
	Fn1343(m, ah, gM, gN, gO)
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
	dZ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[45])))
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
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[46])))
	F = Fn1344(m, gz)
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
	d4 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[47])))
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
	gF = m.G23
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
	ee = Fn1347(m, aA, ec, ed)
	a = m.M
	Fn1327(m, bD)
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
	Fn1327(m, gP)
	a = m.M
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bE
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn1327(m, gQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bE
	gR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn1327(m, gR)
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
func Fn4465(m *base.Module) int32 {
	a := m.M
	var ba, b, ag, c, G, bb, bc, bd, be, bf, ah, H, bg, bh, bi, bj int32
	var bk, ai, I, bl, bm, bn, bo, bp, aj, J, bq, br, bs, bt, bu, ak int32
	var B, bv, bw, bx, by, bz, bA, al, n, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, am, K, bK, bL, bM, bN, bO, an, C, bP, bQ, bR, bS, bT int32
	var bU, ao, o, bV, bW, bX, bY, bZ, b0, b1, b2, b3, ap, L, b4, b5 int32
	var b6, b7, b8, aq, x, b9, ca, cb, cc, cd, ce, cf, ar, r, cg, ch int32
	var ci, cj, ck, cl, cm, cn, as, f, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, cA, cB, cC, cD, cE, at, d, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ int32
	var au, s, c0, c1, c2, c3, c4, c5, c6, c7, av, t, c8, c9, da, db int32
	var dc, dd, de, df, aw, i, dg, dh, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, ds, dt, ax, u, du, dv, dw, dx, dy, dz, dA, dB, ay, v int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, az, N, dK, dL, dM, dN, dO, aA int32
	var D, dP, dQ, dR, dS, dT, dU, aB, O, dV, dW, dX, dY, dZ, aC, P int32
	var d0, d1, d2, d3, d4, aD, Q, d5, d6, d7, d8, d9, aE, R, ea, eb int32
	var ec, ed, ee, aF, S, ef, eg, eh, ei, ej, aG, E, ek, el, em, en int32
	var eo, ep, aH, T, eq, er, es, et, eu, aI, F, ev, ew, ex, ey, ez int32
	var eA, aJ, p, eB, eC, eD, eE, eF, eG, eH, eI, eJ, aK, l, eK, eL int32
	var eM, eN, eO, eP, eQ, eR, eS, eT, aL, h, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, aM, U, e8, e9, fa, fb, fc, aN int32
	var j, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, aO int32
	var q, fr, fs, ft, fu, fv, fw, fx, fy, fz, aP, y, fA, fB, fC, fD int32
	var fE, fF, fG, aQ, z, fH, fI, fJ, fK, fL, fM, fN, aR, A, fO, fP int32
	var fQ, fR, fS, fT, fU, aS, V, fV, fW, fX, fY, fZ, aT, W, f0, f1 int32
	var f2, f3, f4, aU, X, f5, f6, f7, f8, f9, aV, Y, ga, gb, gc, gd int32
	var ge, aW, Z, gf, gg, gh, gi, gj, aX, aa, gk, gl, gm, gn, gp, aY int32
	var ab, gq, gr, gs, gt, gu, aZ, w, gv, gw, gx, gy, gz, gA, gB, gC int32
	var a0, e, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ int32
	var gR, gS, gT, gU, gV, a1, ac, gW, gX, gY, gZ, g0, a2, k, g1, g2 int32
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, a3, g, hd, he, hf, hg int32
	var hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, a4, a5, a6, ae int32
	var a7, af, a8, a9, ad int32
	var ht int64
	ba = m.G0
	b = ba - 288
	m.G0 = b
	ag = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ad = ag
		goto b
	}
	G = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[50])))
	be = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[51])))
	bf = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[52])))
	ah = Fn4494(m, b+204, b+208, bd, be, bf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[53]))) = ah
	if ah == 0 {
		goto a
	}
	H = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[50])))
	bj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[51])))
	bk = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[52])))
	ai = Fn4494(m, b+200, b+208, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[55]))) = ai
	if ai == 0 {
		goto a
	}
	I = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[50])))
	bo = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[51])))
	bp = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[52])))
	aj = Fn4494(m, b+196, b+208, bn, bo, bp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[57]))) = aj
	if aj == 0 {
		goto a
	}
	J = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[50])))
	bt = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[51])))
	bu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[52])))
	ak = Fn4494(m, b+192, b+208, bs, bt, bu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[59]))) = ak
	if ak == 0 {
		goto a
	}
	B = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[50])))
	bz = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[63])))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[64])))
	al = Fn4494(m, b+188, b+208, by, bz, bA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[65]))) = al
	if al == 0 {
		goto a
	}
	n = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[50])))
	bI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[72])))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[73])))
	am = Fn4494(m, b+184, b+208, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[74]))) = am
	if am == 0 {
		goto a
	}
	K = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[50])))
	bN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[76])))
	bO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[77])))
	an = Fn4494(m, b+180, b+208, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[78]))) = an
	if an == 0 {
		goto a
	}
	C = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[50])))
	bT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[81])))
	bU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[82])))
	ao = Fn4494(m, b+176, b+208, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[83]))) = ao
	if ao == 0 {
		goto a
	}
	o = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[50])))
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[89])))
	b3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90])))
	ap = Fn4494(m, b+172, b+208, b1, b2, b3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91]))) = ap
	if ap == 0 {
		goto a
	}
	L = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[50])))
	b7 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[93])))
	b8 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[94])))
	aq = Fn4494(m, b+168, b+208, b6, b7, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[95]))) = aq
	if aq == 0 {
		goto a
	}
	x = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[50])))
	ce = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[99])))
	cf = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[100])))
	ar = Fn4494(m, b+164, b+208, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[101]))) = ar
	if ar == 0 {
		goto a
	}
	r = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[50])))
	cm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[104])))
	cn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	as = Fn4494(m, b+160, b+208, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106]))) = as
	if as == 0 {
		goto a
	}
	f = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	at = Fn4494(m, b+156, b+208, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122]))) = at
	if at == 0 {
		goto a
	}
	d = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	cX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cZ
	au = Fn4494(m, b+152, b+208, cW, cX, cY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141]))) = au
	if au == 0 {
		goto a
	}
	s = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[50])))
	c6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[143])))
	c7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[144])))
	av = Fn4494(m, b+148, b+208, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[145]))) = av
	if av == 0 {
		goto a
	}
	t = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = da
	db = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[50])))
	de = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[143])))
	df = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[147])))
	aw = Fn4494(m, b+144, b+208, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[148]))) = aw
	if aw == 0 {
		goto a
	}
	i = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[50])))
	ds = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	dt = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	ax = Fn4494(m, b+140, b+208, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155]))) = ax
	if ax == 0 {
		goto a
	}
	u = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[50])))
	dA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[157])))
	dB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[158])))
	ay = Fn4494(m, b+136, b+208, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[159]))) = ay
	if ay == 0 {
		goto a
	}
	v = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[50])))
	dI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[161])))
	dJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[162])))
	az = Fn4494(m, b+132, b+208, dH, dI, dJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[163]))) = az
	if az == 0 {
		goto a
	}
	N = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[50])))
	dN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[165])))
	dO = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[166])))
	aA = Fn4494(m, b+128, b+208, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[167]))) = aA
	if aA == 0 {
		goto a
	}
	D = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[50])))
	dT = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[170])))
	dU = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[171])))
	aB = Fn4494(m, b+124, b+208, dS, dT, dU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[172]))) = aB
	if aB == 0 {
		goto a
	}
	O = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[50])))
	dY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[174])))
	dZ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[175])))
	aC = Fn4494(m, b+120, b+208, dX, dY, dZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[176]))) = aC
	if aC == 0 {
		goto a
	}
	P = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[50])))
	d3 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[178])))
	d4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[179])))
	aD = Fn4494(m, b+116, b+208, d2, d3, d4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[180]))) = aD
	if aD == 0 {
		goto a
	}
	Q = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[50])))
	d8 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[67])))
	d9 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[182])))
	aE = Fn4494(m, b+112, b+208, d7, d8, d9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[183]))) = aE
	if aE == 0 {
		goto a
	}
	R = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[50])))
	ed = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[68])))
	ee = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[185])))
	aF = Fn4494(m, b+108, b+208, ec, ed, ee, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[186]))) = aF
	if aF == 0 {
		goto a
	}
	S = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[50])))
	ei = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[188])))
	ej = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[189])))
	aG = Fn4494(m, b+104, b+208, eh, ei, ej, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[190]))) = aG
	if aG == 0 {
		goto a
	}
	E = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = el
	em = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = em
	en = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[50])))
	eo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[193])))
	ep = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[194])))
	aH = Fn4494(m, b+100, b+208, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[195]))) = aH
	if aH == 0 {
		goto a
	}
	T = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = er
	es = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[50])))
	et = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[188])))
	eu = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[197])))
	aI = Fn4494(m, b+96, b+208, es, et, eu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[198]))) = aI
	if aI == 0 {
		goto a
	}
	F = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[50])))
	ez = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[193])))
	eA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[200])))
	aJ = Fn4494(m, b+92, b+208, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[201]))) = aJ
	if aJ == 0 {
		goto a
	}
	p = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[50])))
	eI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[204])))
	eJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[205])))
	aK = Fn4494(m, b+88, b+208, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[206]))) = aK
	if aK == 0 {
		goto a
	}
	l = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[50])))
	eS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[213])))
	eT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[214])))
	aL = Fn4494(m, b+84, b+208, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[215]))) = aL
	if aL == 0 {
		goto a
	}
	h = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = e2
	ht = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+244)) = ht
	e3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	e6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[223])))
	e7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[224])))
	aM = Fn4494(m, b+80, b+208, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[225]))) = aM
	if aM == 0 {
		goto a
	}
	U = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[50])))
	fb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[228])))
	fc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[229])))
	aN = Fn4494(m, b+76, b+208, fa, fb, fc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[230]))) = aN
	if aN == 0 {
		goto a
	}
	j = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	fp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[238])))
	fq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[239])))
	aO = Fn4494(m, b+72, b+208, fo, fp, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[240]))) = aO
	if aO == 0 {
		goto a
	}
	q = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[50])))
	fy = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[244])))
	fz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[245])))
	aP = Fn4494(m, b+68, b+208, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[246]))) = aP
	if aP == 0 {
		goto a
	}
	y = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[50])))
	fF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[72])))
	fG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[248])))
	aQ = Fn4494(m, b+64, b+208, fE, fF, fG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[249]))) = aQ
	if aQ == 0 {
		goto a
	}
	z = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[50])))
	fM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[252])))
	fN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[253])))
	aR = Fn4494(m, b+60, b+208, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[254]))) = aR
	if aR == 0 {
		goto a
	}
	A = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[50])))
	fT = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[256])))
	fU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[257])))
	aS = Fn4494(m, b+56, b+208, fS, fT, fU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[258]))) = aS
	if aS == 0 {
		goto a
	}
	V = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[50])))
	fY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[260])))
	fZ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[261])))
	aT = Fn4494(m, b+52, b+208, fX, fY, fZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[262]))) = aT
	if aT == 0 {
		goto a
	}
	W = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[50])))
	f3 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[264])))
	f4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[261])))
	aU = Fn4494(m, b+48, b+208, f2, f3, f4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[265]))) = aU
	if aU == 0 {
		goto a
	}
	X = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[50])))
	f8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[267])))
	f9 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[268])))
	aV = Fn4494(m, b+44, b+208, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[269]))) = aV
	if aV == 0 {
		goto a
	}
	Y = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[50])))
	gd = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[70])))
	ge = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[271])))
	aW = Fn4494(m, b+40, b+208, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[272]))) = aW
	if aW == 0 {
		goto a
	}
	Z = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[50])))
	gi = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[274])))
	gj = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[275])))
	aX = Fn4494(m, b+36, b+208, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[276]))) = aX
	if aX == 0 {
		goto a
	}
	aa = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[50])))
	gn = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[107])))
	gp = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[278])))
	aY = Fn4494(m, b+32, b+208, gm, gn, gp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[279]))) = aY
	if aY == 0 {
		goto a
	}
	ab = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[50])))
	gt = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[174])))
	gu = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[281])))
	aZ = Fn4494(m, b+28, b+208, gs, gt, gu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[282]))) = aZ
	if aZ == 0 {
		goto a
	}
	w = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[50])))
	gB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[287])))
	gC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[288])))
	a0 = Fn4494(m, b+24, b+208, gA, gB, gC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[289]))) = a0
	if a0 == 0 {
		goto a
	}
	e = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	gU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[300])))
	gV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[301])))
	a1 = Fn4494(m, b+20, b+208, gT, gU, gV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[302]))) = a1
	if a1 == 0 {
		goto a
	}
	ac = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[50])))
	gZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[304])))
	g0 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[305])))
	a2 = Fn4494(m, b+16, b+208, gY, gZ, g0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[306]))) = a2
	if a2 == 0 {
		goto a
	}
	k = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	ha = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[310])))
	hb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[311])))
	hc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hc
	a3 = Fn4494(m, b+12, b+208, g9, ha, hb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[313]))) = a3
	if a3 == 0 {
		goto a
	}
	g = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	hr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[316])))
	hs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[317])))
	a4 = Fn4494(m, b+8, b+208, hq, hr, hs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[318]))) = a4
	if a4 == 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		ad = 0
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	ae = 0
	if a6 == ae {
		a9 = ae
		goto c
	}
	ad = ae
b:
	m.G0 = b + 288
	return ad
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ad = a9
	goto b
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		ad = ag
		goto b
	}
	af = -1
	a8 = a7 + af
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		ad = af
		goto b
	}
	a9 = af
	goto c
}
func Fn7648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ef, b, bm, eg, ab, bn, aE, bo, aF, bp, eh, ei, aG, bq, aH, br int32
	var ac, ej, ek, el, em, en, bs, aI, aJ, bt, eo, bu, bv, aK, K, L int32
	var ep, eq, er, es, bw, t, p, aL, et, bx, eu, by, ev, ew, r, ad int32
	var aM, ex, ey, bz, bA, bB, bC, bD, c, bE, bF, ez, aN, eA, U, bG int32
	var bH, eB, eC, eD, ae, aO, af, eE, bI, eF, bJ, eG, eH, u, aP, bK int32
	var aQ, eI, eJ, aR, V, bL, bM, aS, bN, bO, eK, eL, bP, eM, aT, eN int32
	var bQ, F, W, bR, bS, bT, eO, eP, bU, bV, bW, bX, bY, bZ, aU, b0 int32
	var b1, b2, d, b3, b4, eQ, b5, eR, b6, eS, eT, w, ag, N, eU, eV int32
	var b7, b8, aV, b9, ca, eW, eX, cb, aW, cc, cd, ce, eY, cf, eZ, cg int32
	var e0, e1, v, aX, e2, e3, ch, ci, G, aY, cj, ck, cl, cm, cn, aZ int32
	var co, cp, cq, cr, e, cs, ct, e4, a0, e5, X, cu, cv, e6, e7, e8 int32
	var cw, a1, ah, ai, aj, ak, cx, cy, al, am, an, ao, ap, e9, cz, fa int32
	var cA, fb, fc, h, o, a2, cB, cC, Y, cD, a3, fd, cE, a4, O, fe int32
	var ff, fg, fh, cF, cG, fi, cH, fj, fk, cI, fl, fm, fn, fo, cJ, x int32
	var cK, cL, a5, cM, cN, a6, cO, cP, cQ, fp, cR, fq, cS, fr, fs, a7 int32
	var cT, cU, ft, q, a8, cV, cW, a9, fu, cX, fv, fw, fx, fy, fz, fA int32
	var fB, fC, fD, fE, fF, aq, cY, cZ, ba, fG, c0, fH, c1, c2, s, bb int32
	var c3, c4, c5, fI, c6, fJ, c7, fK, fL, H, c8, c9, fM, da, db, fN int32
	var fO, dc, ar, as, dd, de, bc, df, dg, bd, dh, di, fP, dj, fQ, dk int32
	var fR, fS, I, dl, dm, fT, dn, do, fU, fV, dp, at, au, dq, dr, be int32
	var ds, dt, bf, du, dv, fW, dw, fX, dx, fY, fZ, J, dy, dz, f0, dA int32
	var dB, f1, f2, dC, av, aw, dD, dE, bg, dF, dG, dH, dI, dJ, dK, dL int32
	var dM, bh, bi, bj, bk, bl, dN, y, z, A, B, C, D, E, dO, f int32
	var i, g, j, k, l, n, ax, dP, dQ, ay, dR, dS, dT, dU, dV, dW int32
	var dX, P, Q, R, S, T, dY, dZ, d0, d1, d2, d3, d4, d5, az, d6 int32
	var d7, aA, d8, d9, Z, aB, f3, f4, f5, aC, ea, eb, aD, ec, ed, ee int32
	var aa int32
	var f6 int64
	_, _ = el, f5
	ef = m.G0
	b = ef - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bm = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eg
	f6 = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[320])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f6
	if l3 == 0 {
		goto y
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto e
	}
	if ab == 0 {
		goto y
	}
	bn = l1 + l2<<2
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto z
	case 2:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ac + 14345
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac + 20997
	ej = m.G15
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ac+99579, b)
	a = m.M
f:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aD == 0 {
		goto j
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ec {
		goto j
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ed
	if ed != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
j:
	ee = m.G1
	Fn7374(m, ee+14312, 358, ee+1651)
	a = m.M
	aa = 0
g:
	m.G0 = b + 112
	return aa
e:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aC == 0 {
		goto f
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ea {
		goto f
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eb
	if eb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 14345
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 20997
	f3 = m.G15
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, aB+99579, b+32)
	a = m.M
	goto e
ak:
	Z = K + 2
	goto d
al:
	Z = K + 3
	goto d
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aL
	et = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[321])))
	eu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	by = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if by == aL {
		goto am
	}
	ev = m.T0[by].(func(*base.Module, int32, int32) int32)(m, p, bx)
	a = m.M
	r = ev
an:
	ad = 0
	if r != 0 {
		goto ao
	}
	aM = 0
	A = aM
	B = aM
	C = 359
	D = ad
	E = aM
c:
	dO = 0
	f = dO
	i = A
	g = dO
	j = B
	k = C
	l = D
	n = E
a:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ax == 0 {
		goto k
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dP {
		goto k
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dQ
	if dQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
k:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ay == 0 {
		goto l
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dR {
		goto l
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dS
	if dS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
l:
	if f == 0 {
		goto m
	}
	dT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dT {
		goto m
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dU
	if dU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if g == 0 {
		goto n
	}
	dV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dV {
		goto n
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dW
	if dW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	dX = m.G1
	Fn7374(m, dX+14312, k, dX+1651)
	a = m.M
	P = i
	Q = 0
	R = j
	S = l
	T = n
A:
	if T == 0 {
		goto o
	}
	dY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dY {
		goto o
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dZ
	if dZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	if S == 0 {
		goto p
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d0 {
		goto p
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d1
	if d1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	if P == 0 {
		goto q
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d2 {
		goto q
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d3
	if d3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
q:
	if R == 0 {
		goto r
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d4 {
		goto r
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d5
	if d5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	az = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if az == 0 {
		goto s
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d6 {
		goto s
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = d7
	if d7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
s:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aA == 0 {
		aa = Q
		goto g
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d8 {
		aa = Q
		goto g
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d9
	if d9 != 0 {
		aa = Q
		goto g
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	aa = Q
	goto g
B:
	bs = (2 - l2) & 3
	if bs == 0 {
		aK = l2
		goto ap
	}
	aI = l2
	aJ = b + 64 + l2<<2
	bt = bs
aq:
	eo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if eo == 0 {
		Z = aI
		goto d
	}
	bu = aI + 1
	bv = bt + -1
	if bv != 0 {
		aI = bu
		aJ = aJ + 4
		bt = bv
		goto aq
	}
	aK = bu
ap:
	if uint32(l2+1) < 3 {
		goto h
	}
	K = aK
	L = b + 64 + aK<<2
ar:
	ep = *(*int32)(unsafe.Add(a, uint32(L)))
	if ep == 0 {
		Z = K
		goto d
	}
	eq = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if eq != 0 {
		goto as
	}
	Z = K + 1
	goto d
ah:
	em = m.G1
	en = Fn7584(m, l3, bn, b+88, b+64, l2, ab, em+14345)
	a = m.M
	if en < 0 {
		goto e
	}
	goto B
y:
	if l2 != 2 {
		goto aj
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bq {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bq + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < br {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = br + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	goto h
z:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bp {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bp + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	eh = m.G1
	ei = Fn7584(m, l3, bn, b+88, b+64, l2, ab, eh+14345)
	a = m.M
	if ei < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto B
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bo {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bo + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	goto z
as:
	er = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if er == 0 {
		goto ak
	}
	es = *(*int32)(unsafe.Add(a, uint32(L+12)))
	if es == 0 {
		goto al
	}
	bw = K + 4
	if bw != 2 {
		K = bw
		L = L + 16
		goto ar
	}
	goto h
am:
	ew = m.Env.PyObject_GetAttr(m, p, bx)
	a = m.M
	r = ew
	goto an
ao:
	ex = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ey = m.G14
	if ex != ey {
		goto ax
	}
	bz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bz {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bz + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
az:
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto C
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	c = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE
	bF = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[322])))
	aN = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[323])))
	eA = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, ez, aN, eA)
	a = m.M
	if U == bE {
		goto aA
	}
	bG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bG {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bG + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	af = U
aC:
	eE = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[324])))
	eF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if bJ == 0 {
		goto aD
	}
	eG = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, p, bI)
	a = m.M
	u = eG
aE:
	aP = 360
	if u != 0 {
		goto aF
	}
	bK = aP
aG:
	aQ = 0
	A = aQ
	B = aQ
	C = bK
	D = aQ
	E = c
	goto c
b:
	A = y
	B = 0
	C = z
	D = d
	E = c
	goto c
t:
	dN = 0
	f = bh
	i = bi
	g = dN
	j = dN
	k = bj
	l = bk
	n = bl
	goto a
D:
	e9 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[325])))
	fa = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if cA == 0 {
		goto aH
	}
	fb = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, ap, cz)
	a = m.M
	h = fb
aI:
	o = 362
	if h == 0 {
		y = e
		z = o
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cB = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cB {
		goto E
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = cC
	if cC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
E:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	cD = m.Env.PyUnicode_AsEncodedString(m, e, Y, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cD
	if cD != 0 {
		goto aJ
	}
	f = 0
	i = e
	g = h
	j = Y
	k = o
	l = d
	n = c
	goto a
i:
	bh = al
	bi = 0
	bj = am
	bk = an
	bl = ao
	goto t
aK:
	al = u
	am = aP
	an = 0
	ao = c
	goto i
F:
	cx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cx {
		al = ah
		am = aj
		an = ad
		ao = ak
		goto i
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cy
	if cy != 0 {
		al = ah
		am = aj
		an = ad
		ao = ak
		goto i
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	al = ah
	am = aj
	an = ad
	ao = ak
	goto i
ax:
	bA = m.Env.PyObject_Str(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	if bA != 0 {
		goto az
	}
	bB = 0
	ah = bB
	ai = r
	aj = 359
	ak = bB
	goto F
aF:
	eI = *(*int32)(unsafe.Add(a, uint32(af)+4))
	eJ = m.G23
	if eI != eJ {
		goto aL
	}
	aR = *(*int32)(unsafe.Add(a, uint32(af)+8))
	V = *(*int32)(unsafe.Add(a, uint32(af)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bL {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bL + 1
aM:
	bM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bM {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bM + 1
aN:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	bN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bN {
		goto G
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = bO
	if bO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
G:
	eK = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	eL = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[326])))
	if bP == 0 {
		goto aO
	}
	F = bP
	W = V
	bR = b + 88
	bS = 2
aP:
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bT {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bT + 1
aQ:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eP = m.Env.PyObject_Vectorcall(m, eO, bR, bS, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eP
	if W == 0 {
		goto u
	}
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto u
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	bW = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bW {
		goto H
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bX
	if bX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	bY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bY {
		goto I
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bZ
	if bZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
I:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	b0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < b0 {
		goto J
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = b1
	if b1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
J:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b2
	d = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d != 0 {
		goto aR
	}
	b3 = 0
	A = b2
	B = b3
	C = aP
	D = b3
	E = c
	goto c
aA:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto K
	}
	eB = m.G18
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = m.Env.PyErr_GivenExceptionMatches(m, bH, eC)
	a = m.M
	if eD != 0 {
		goto aS
	}
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	A = ae
	B = ae
	C = 360
	D = ae
	E = c
	goto c
K:
	aO = Fn7381(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aO
	if aO != 0 {
		af = aO
		goto aC
	}
	bK = 360
	goto aG
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aD:
	eH = m.Env.PyObject_GetAttr(m, p, bI)
	a = m.M
	u = eH
	goto aE
aO:
	ah = u
	ai = V
	aj = 360
	ak = c
	goto F
aL:
	eM = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	eN = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[326])))
	if bQ == aT {
		goto aK
	}
	F = bQ
	W = aT
	bR = b + 92
	bS = -2147483647
	goto aP
aR:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
	eQ = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[324])))
	eR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if b6 == b4 {
		goto aT
	}
	eS = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, p, b5)
	a = m.M
	w = eS
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	ag = 0
	N = 361
	if w == ag {
		y = ag
		z = N
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eV = m.G14
	if eU != eV {
		goto aV
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b7 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b7 + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
aX:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b9 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < b9 {
		goto L
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ca
	if ca != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
L:
	eW = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[327])))
	cb = Fn7649(m, b+104, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cb
	if cb == 0 {
		y = ag
		z = N
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cc = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cc {
		goto M
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = cd
	if cd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
M:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ce
	eY = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[321])))
	eZ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(eZ)+72))
	if cg == ce {
		goto aY
	}
	e0 = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, p, cf)
	a = m.M
	v = e0
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	aX = 0
	if v == aX {
		y = aX
		z = N
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e3 = m.G14
	if e2 != e3 {
		goto a0
	}
	ch = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ch {
		G = v
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ch + 1
	G = v
N:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cj = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cj {
		goto O
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ck
	if ck != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
O:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cl
	cm = Fn7649(m, b+108, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cm
	if cm != 0 {
		goto a1
	}
	cn = 0
	f = cn
	i = cl
	g = G
	j = cn
	k = N
	l = d
	n = c
	goto a
aT:
	eT = m.Env.PyObject_GetAttr(m, p, b5)
	a = m.M
	w = eT
	goto aU
aV:
	b8 = m.Env.PyObject_Str(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	if b8 == 0 {
		y = ag
		z = N
		goto b
	}
	goto aX
aY:
	e1 = m.Env.PyObject_GetAttr(m, p, cf)
	a = m.M
	v = e1
	goto aZ
a0:
	ci = m.Env.PyObject_Str(m, v)
	a = m.M
	if ci == 0 {
		y = aX
		z = N
		goto b
	}
	G = ci
	goto N
a1:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	co = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < co {
		goto P
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cp
	if cp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cq {
		goto Q
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cr
	if cr != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	e = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cs
	ct = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[322])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[328])))
	e5 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e4, a0, e5)
	a = m.M
	if X == cs {
		goto a2
	}
	cu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cu {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cu + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	ap = X
	goto D
a2:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto R
	}
	e6 = m.G18
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_GivenExceptionMatches(m, cv, e7)
	a = m.M
	if e8 != 0 {
		goto a4
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	A = e
	B = cw
	C = 362
	D = d
	E = c
	goto c
R:
	a1 = Fn7381(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
	if a1 != 0 {
		ap = a1
		goto D
	}
	A = e
	B = 0
	C = 362
	D = d
	E = c
	goto c
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aH:
	fc = m.Env.PyObject_GetAttr(m, ap, cz)
	a = m.M
	h = fc
	goto aI
aJ:
	a3 = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a3
	if a3 == 0 {
		f = 0
		i = e
		g = h
		j = Y
		k = o
		l = d
		n = c
		goto a
	}
	fd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(a3)+16)) = fd
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cE
	a4 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a4
	if a4 == 0 {
		f = 0
		i = e
		g = h
		j = cE
		k = o
		l = d
		n = c
		goto a
	}
	O = 0
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[329])))
	fg = m.G10
	fh = m.Env.PyDict_SetItem(m, a4, ff, fg)
	a = m.M
	if !(O <= fh) {
		f = 0
		i = e
		g = h
		j = O
		k = o
		l = d
		n = c
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	fi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(fi)+64))
	if cH == 0 {
		goto a5
	}
	fj = m.G1
	fk = m.Env.Py_EnterRecursiveCall(m, fj+10430)
	a = m.M
	if fk == 0 {
		goto a6
	}
	f = 0
	i = e
	g = h
	j = O
	k = o
	l = d
	n = c
	goto a
S:
	cK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cK {
		goto T
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cL
	if cL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cM = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cM {
		goto U
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = cN
	if cN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cO = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cO {
		goto V
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = cP
	if cP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
V:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	fp = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[330])))
	fq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if cS == cQ {
		goto a7
	}
	fr = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, x, cR)
	a = m.M
	a7 = fr
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a7
	if a7 == 0 {
		bh = x
		bi = e
		bj = o
		bk = d
		bl = c
		goto t
	}
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cT {
		goto W
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cU
	if cU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
W:
	ft = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	q = Fn7365(m, ft, b+88|4, -2147483648)
	a = m.M
	if q == 0 {
		y = e
		z = o
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cV {
		goto X
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = cW
	if cW != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fu = m.G14
	if a9 != fu {
		goto a9
	}
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cX {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cX + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
bb:
	cY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cY {
		goto Y
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ
	if cZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ba
	fG = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c0
	fH = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	c1 = 2
	c2 = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	s = Fn7641(m, b+88, 3, fH+c1, c2<<25>>31+int32(uint32(c2)>>(uint(c1)%32))&7)
	a = m.M
	if s == 0 {
		y = e
		z = o
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < c3 {
		goto Z
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = c4
	if c4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
Z:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c5
	fI = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[332])))
	fJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if c7 == c5 {
		goto bc
	}
	fK = m.T0[c7].(func(*base.Module, int32, int32) int32)(m, t, c6)
	a = m.M
	H = fK
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	c8 = 364
	if H == 0 {
		A = e
		B = s
		C = c8
		D = d
		E = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	c9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c9 {
		da = H
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = c9 + 1
	fM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	da = fM
be:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	db = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[334])))
	dc = 0
	ar = m.Env.PyObject_VectorcallMethod(m, fO, b+76, int32(-2147483645), dc)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as == dc {
		goto v
	}
	dd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dd {
		goto v
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = de
	if de != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	df = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < df {
		goto aa
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = dg
	if dg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aa:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd
	if ar != 0 {
		goto bf
	}
	f = 0
	i = e
	g = bd
	j = s
	k = c8
	l = d
	n = c
	goto a
a5:
	cJ = m.Env.PyObject_Call(m, h, cG, cF)
	a = m.M
	if cJ != 0 {
		x = cJ
		goto S
	}
	f = 0
	i = e
	g = h
	j = O
	k = o
	l = d
	n = c
	goto a
a6:
	cI = m.T0[cH].(func(*base.Module, int32, int32, int32) int32)(m, h, cG, cF)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cI != 0 {
		x = cI
		goto S
	}
	fl = m.Env.PyErr_Occurred(m)
	a = m.M
	if fl != 0 {
		f = 0
		i = e
		g = h
		j = O
		k = o
		l = d
		n = c
		goto a
	}
	fm = m.G1
	fn = m.G19
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	m.Env.PyErr_SetString(m, fo, fm+41256)
	a = m.M
	f = 0
	i = e
	g = h
	j = O
	k = o
	l = d
	n = c
	goto a
a7:
	fs = m.Env.PyObject_GetAttr(m, x, cR)
	a = m.M
	a7 = fs
	goto a8
a9:
	fv = m.G12
	if a9 != fv {
		goto bg
	}
	fw = m.G12
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+44))
	fy = m.T0[fx].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	aq = fy
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	if aq == 0 {
		bh = q
		bi = e
		bj = o
		bk = d
		bl = c
		goto t
	}
	goto bb
bg:
	fz = m.G34
	if a9 == fz {
		fA = m.G34
		fB = *(*int32)(unsafe.Add(a, uint32(fA)+44))
		fC = m.T0[fB].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		aq = fC
		goto ab
	}
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[335])))
	fF = m.Env.PyObject_Format(m, q, fE)
	a = m.M
	aq = fF
	goto ab
bc:
	fL = m.Env.PyObject_GetAttr(m, t, c6)
	a = m.M
	H = fL
	goto bd
bf:
	dh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dh {
		goto ac
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = di
	if di != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ac:
	fP = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[332])))
	fQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(fQ)+72))
	if dk == 0 {
		goto bh
	}
	fR = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, t, dj)
	a = m.M
	I = fR
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	dl = 365
	if I != 0 {
		goto bj
	}
	f = 0
	i = e
	g = bd
	j = s
	k = dl
	l = d
	n = c
	goto a
bh:
	fS = m.Env.PyObject_GetAttr(m, t, dj)
	a = m.M
	I = fS
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	dm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dm {
		dn = I
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dm + 1
	fT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dn = fT
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dn
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	do = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[334])))
	dp = 0
	at = m.Env.PyObject_VectorcallMethod(m, fV, b+76, int32(-2147483645), dp)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if au == dp {
		goto w
	}
	dq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dq {
		goto w
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dr
	if dr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	be = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ds = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ds {
		goto ad
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dt
	if dt != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ad:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bf
	if at == 0 {
		f = 0
		i = e
		g = bf
		j = s
		k = dl
		l = d
		n = c
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < du {
		goto ae
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dv
	if dv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ae:
	fW = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[332])))
	fX = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if dx == 0 {
		goto bl
	}
	fY = m.T0[dx].(func(*base.Module, int32, int32) int32)(m, t, dw)
	a = m.M
	J = fY
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	dy = 366
	if J != 0 {
		goto bn
	}
	f = 0
	i = e
	g = bf
	j = s
	k = dy
	l = d
	n = c
	goto a
bl:
	fZ = m.Env.PyObject_GetAttr(m, t, dw)
	a = m.M
	J = fZ
	goto bm
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	dz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dz {
		dA = J
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = dz + 1
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	dA = f0
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s
	dB = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[334])))
	dC = 0
	av = m.Env.PyObject_VectorcallMethod(m, f2, b+76, int32(-2147483645), dC)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aw == dC {
		goto x
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dD {
		goto x
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dE
	if dE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dF = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dF {
		goto af
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dG
	if dG != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
af:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dH
	if av == 0 {
		f = 0
		i = e
		g = dH
		j = s
		k = dy
		l = d
		n = c
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dI {
		goto ag
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dJ
	if dJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ag:
	dK = m.G5
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < dL {
		P = e
		Q = dK
		R = s
		S = d
		T = c
		goto A
	}
	dM = m.G5
	*(*int32)(unsafe.Add(a, uint32(dM))) = dL + 1
	P = e
	Q = dM
	R = s
	S = d
	T = c
	goto A
}
func Fn8871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e8 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e8
	gZ = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[339])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 43999
	fl = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aF
	}
	cc = aC + 4790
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
	ce = aC + 20997
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ce
	fm = m.G15
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, aC+99579, b)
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
	Fn8768(m, ch+43989, 428, ch+2674)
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
	Fn8768(m, eG+43989, au, eG+2674)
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
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[340])))
	e = Fn8753(m, ft, bL, bL)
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
	fa = Fn8824(m, l3, l1+l2<<2, b+128, b+112, l2, bF, e9+43999)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb + 43999
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bb + 100125
	fe = m.G15
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, bb+99579, b+80)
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
	cc = aC + 5543
	goto aG
aH:
	cd = 1
	goto aI
aJ:
	ce = aC + 100125
	goto aK
aL:
	fu = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[341])))
	ck = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ck {
		r = bM
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = ck + 1
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[341])))
	r = fw
aW:
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cl + 1
aX:
	cm = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	fz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aF = Fn8762(m, b+128, 3, fz+17, cn<<25>>31+int32(uint32(cn)>>2)&7)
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
	fB = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[344])))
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
	fC = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r
	fE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aG = Fn8762(m, b+128, 3, fE+21, cu<<25>>31+int32(uint32(cu)>>2)&7)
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
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[344])))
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
	fH = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[344])))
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
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[348])))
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
	gV = Fn8845(m)
	a = m.M
	if gV != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = es
	ev = m.G1
	if X != 0 {
		goto a6
	}
	ew = 20997
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ev + ew
	gW = m.G26
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	gY = m.Env.PyErr_Format(m, gX, ev+42843, b+64)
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
	Fn8834(m, aE, ac, ab, ad)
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
	gH = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[349])))
	bW = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[350])))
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
	Fn8745(m, bl)
	a = m.M
	gR = m.G26
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = Fn8831(m, aE, gS)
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
	Fn8834(m, aE, ac, ab, ad)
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
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[351])))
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
	cY = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[352])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[353])))
	f0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(f0)+64))
	if c1 == 0 {
		goto br
	}
	bN = 0
	f1 = m.G1
	f2 = m.Env.Py_EnterRecursiveCall(m, f1+10430)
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
	m.Env.PyErr_SetString(m, f6, f4+41256)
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
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[351])))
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
	f7 = m.G32
	if c6 == f7 {
		goto bw
	}
	f8 = m.G31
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
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[354])))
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
	gb = m.G26
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, ga+99663, b+32)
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
	df = 20997
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = de + df
	ge = m.G26
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_Format(m, gf, de+42843, b+48)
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
	df = 100125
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
	gj = Fn8848(m, gi, 2)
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
	gx = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[352])))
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
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[356])))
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
	gC = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[352])))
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
	gJ = m.G18
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_GivenExceptionMatches(m, d5, gK)
	a = m.M
	if gL == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	d6 = Fn8770(m, bW)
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
		gM = m.G26
		gN = *(*int32)(unsafe.Add(a, uint32(gM)))
		Fn8841(m, gN, ea)
		a = m.M
		bl = ea
		bm = 454
		goto B
	}
	gO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gP = m.G12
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
	ew = 100125
	goto a7
}
func Fn9594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fY = *(*int64)(unsafe.Add(a, uint32(ee)+uint32(_consts[357])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 100125
	em = m.G15
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, ar+99579, b)
	a = m.M
c:
	ec = m.G1
	Fn9343(m, ec+76237, 1577, ec+2269)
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
	Fn9343(m, d9+76237, P, d9+2269)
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
	bp = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[360])))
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
	ep = m.G18
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_GivenExceptionMatches(m, bn, eq)
	a = m.M
	if er == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	bo = Fn9362(m, aL)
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
	ek = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[358])))
	aL = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[359])))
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
	eg = Fn9435(m, l3, l1+l2<<2, b+64, aK, b+60, l2, aI, ef+76841, aK)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 100125
	eh = m.G15
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, ap+99579, b+32)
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
	ew = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[358])))
	aN = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[361])))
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
	eC = m.G23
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
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eE
	q = Fn9355(m, T, bB, bC)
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
	eF = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[358])))
	aR = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[363])))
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
	eL = m.G23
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
	J = Fn9355(m, V, bP, bQ)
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
	eN = m.G23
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
	s = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[364])))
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
	ey = m.G18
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
	bw = Fn9362(m, aN)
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
	eH = m.G18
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
	aS = Fn9362(m, aR)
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
	ch = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[365])))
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
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[366])))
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
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[367])))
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
	eX = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[358])))
	aZ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[368])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[369])))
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
	e7 = m.G23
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
	E = Fn9355(m, ac, cI, cJ)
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
	cQ = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[370])))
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
	fc = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[358])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[371])))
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
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[372])))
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
	eZ = m.G18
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
	a0 = Fn9362(m, aZ)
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
	fe = m.G18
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
	a4 = Fn9362(m, a3)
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
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[373])))
	F = Fn9347(m, fo)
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
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[374])))
	e = Fn9510(m, F, fq)
	a = m.M
	if e == ae {
		al = ae
		am = N
		goto f
	}
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[375])))
	o = Fn9510(m, F, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = o
	if o == 0 {
		goto Z
	}
	ft = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fu = m.G23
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
	ag = Fn9355(m, af, de, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	Fn9327(m, a6)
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
	Fn9341(m, aA, b+96, b+92, b+88)
	a = m.M
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[376])))
	O = Fn9347(m, fw)
	a = m.M
	if O == 0 {
		a8 = a7
		goto ad
	}
	fx = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[369])))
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
	Fn9327(m, O)
	a = m.M
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a9
	Fn9327(m, a8)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn9327(m, fC)
	a = m.M
	dp = m.G1
	Fn9343(m, dp+76237, 1586, dp+2269)
	a = m.M
	Fn9344(m, aA, b+104, b+108, b+100)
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
	p = Fn9356(m, e, ah, 0)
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
	Fn9433(m, fN, ba, bb, bc)
	a = m.M
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = be
v:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9345(m, aA, fO, fP, fQ)
	a = m.M
	f = 0
	g = a9
	h = N
	goto a
ai:
	fU = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[377])))
	v = Fn9347(m, fV)
	a = m.M
	if v != 0 {
		goto bx
	}
	P = 1587
	goto d
bw:
	Fn9327(m, ba)
	a = m.M
	Fn9327(m, bb)
	a = m.M
	Fn9327(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9345(m, aA, fR, fS, fT)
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
	Fn9327(m, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	fI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9327(m, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn9327(m, fJ)
	a = m.M
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[378])))
	ai = Fn9356(m, e, fL, aB)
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
	fX = m.G23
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
	ak = Fn9355(m, aj, dK, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
	Fn9327(m, bf)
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
func Fn11162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	eB = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eB
	gG = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[380])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 28965
	eO = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aD
	}
	bp = D + 4790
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
	br = D + 20997
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	eP = m.G15
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = m.Env.PyErr_Format(m, eQ, D+99579, b)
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
	Fn10885(m, bu+28957, 863, bu+2805)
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
	Fn10885(m, ev+28957, c, ev+2805)
	a = m.M
	e = 0
	goto b
k:
	bx = Fn11059(m, ao, x)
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
	eS = m.G18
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
	eM = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[381])))
	aO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[382])))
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
	eD = Fn11038(m, l3, l1+l2<<2, b+64, b+56, l2, aI, eC+28965)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al + 28965
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al + 100125
	eH = m.G15
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, al+99579, b+32)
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
	bp = D + 5543
	goto aE
aF:
	bq = 1
	goto aG
aH:
	br = D + 100125
	goto aI
z:
	bw = Fn10904(m, aO)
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
	eW = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[381])))
	aq = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[389])))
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
	dW = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[390])))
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
	dk = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[390])))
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
	e4 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[381])))
	aP = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[383])))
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
	bL = Fn11059(m, ao, y)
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
	eY = m.G18
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_GivenExceptionMatches(m, bC, eZ)
	a = m.M
	if e0 != 0 {
		goto a8
	}
	c = 866
	goto a
I:
	bD = Fn10904(m, aq)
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
	e1 = m.G18
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = m.Env.PyErr_GivenExceptionMatches(m, bF, e2)
	a = m.M
	if e3 != 0 {
		goto a9
	}
	c = 867
	goto a
J:
	bG = Fn10904(m, aq)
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
	e6 = m.G18
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.Env.PyErr_GivenExceptionMatches(m, bJ, e7)
	a = m.M
	if e8 != 0 {
		goto ba
	}
	c = 868
	goto a
K:
	bK = Fn10904(m, aP)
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
	fa = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[381])))
	ar = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[391])))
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
	c3 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[392])))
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
	fX = m.G23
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
	df = Fn10894(m, Z, dd, de)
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
	cN = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[392])))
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
	fi = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[381])))
	aQ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[384])))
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
	bZ = Fn11059(m, ao, z)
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
	fc = m.G18
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = m.Env.PyErr_GivenExceptionMatches(m, bQ, fd)
	a = m.M
	if fe != 0 {
		goto bq
	}
	c = 870
	goto a
Q:
	bR = Fn10904(m, ar)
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
	ff = m.G18
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_GivenExceptionMatches(m, bT, fg)
	a = m.M
	if fh != 0 {
		goto br
	}
	c = 871
	goto a
R:
	bU = Fn10904(m, ar)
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
	fk = m.G18
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_GivenExceptionMatches(m, bX, fl)
	a = m.M
	if fm != 0 {
		goto bs
	}
	c = 873
	goto a
S:
	bY = Fn10904(m, aQ)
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
	b2 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[381])))
	if bZ == 0 {
		goto bt
	}
	fo = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[393])))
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
	fL = m.G23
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
	cI = Fn10894(m, X, cF, cG)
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
	aS = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[385])))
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
	b9 = Fn11059(m, ao, A)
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
	fq = m.G18
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_GivenExceptionMatches(m, b4, fr)
	a = m.M
	if fs != 0 {
		goto bz
	}
	c = 874
	goto a
X:
	b5 = Fn10904(m, aR)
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
	fv = m.G18
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, b7, fw)
	a = m.M
	if fx != 0 {
		goto bA
	}
	c = 875
	goto a
Y:
	b8 = Fn10904(m, aS)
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
	fy = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[381])))
	aT = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[386])))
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
	cj = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[387])))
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
	fA = m.G18
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = m.Env.PyErr_GivenExceptionMatches(m, ce, fB)
	a = m.M
	if fC != 0 {
		goto bG
	}
	c = 876
	goto a
ab:
	cf = Fn10904(m, aT)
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
	fI = m.G23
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
	C = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[388])))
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
	fR = m.G23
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
	cY = Fn10894(m, Y, cV, cW)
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
	f2 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[381])))
	a2 = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[389])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[394])))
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
	f4 = m.G18
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = m.Env.PyErr_GivenExceptionMatches(m, dq, f5)
	a = m.M
	if f6 == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	dr = Fn10904(m, a2)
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
	gb = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[381])))
	a3 = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[389])))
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
	dA = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[395])))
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
	gl = m.G23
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
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gn
	dK = Fn10894(m, ac, dI, dJ)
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
	gd = m.G18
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
	dz = Fn10904(m, a3)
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
	gt = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[381])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[389])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[395])))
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
	gv = m.G18
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = m.Env.PyErr_GivenExceptionMatches(m, d4, gw)
	a = m.M
	if gx == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cc:
	d5 = Fn10904(m, a6)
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
	gD = m.G23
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
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gF
	eg = Fn10894(m, ai, ee, ef)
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
func Fn11181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fg = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = fg
	hk = *(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[398])))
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
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 65149
	fs = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ay
	}
	b3 = an + 4790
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
	b5 = an + 20997
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b5
	ft = m.G15
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = m.Env.PyErr_Format(m, fu, an+99579, c)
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
	Fn10885(m, b8+64998, 1089, b8+2805)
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
	Fn10885(m, e4+64998, j, e4+2805)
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
	b1 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[399])))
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
	fi = Fn11038(m, l3, l1+l2<<2, c+80, c+96, l2, bi, fh+65149)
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
	aR = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[400])))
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
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aS + 65149
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aS + 5543
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aS + 100125
	fl = m.G15
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, aS+99579, c+48)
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
	aV = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[400])))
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
	b3 = an + 5543
	goto az
aA:
	b4 = 1
	goto aB
aC:
	b5 = an + 100125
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
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = fC
	aX = 1094
	fD = m.G26
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	aG = Fn10894(m, fE, c+84, -2147483647)
	a = m.M
	if aG == bo {
		j = aX
		k = d
		l = bo
		goto a
	}
	ao = 0
	Fn10935(m, aG, ao, ao, ao)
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
	Fn10885(m, eZ+64998, ab, eZ+2805)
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
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[402])))
	cg = Fn11091(m, d, fH)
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
	hi = m.Env.PyErr_Format(m, hh, hf+58385, c+32)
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
	Fn10885(m, eR+64998, V, eR+2805)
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
	c4 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[403])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[404])))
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
	cj = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[403])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[405])))
	cx = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[404])))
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
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[402])))
	cD = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[403])))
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
	cH = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[406])))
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
	cQ = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[407])))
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
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[408])))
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
	aZ = Fn11085(m, g, aq, 1)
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
	e = Fn11085(m, d, ae, c6)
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
	c9 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[404])))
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
	df = Fn11091(m, e, ar)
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
	a0 = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[404])))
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
	di = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[403])))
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
	ds = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[403])))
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
	dK = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[404])))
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
	w = Fn11179(m, e, as, dB)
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
	dM = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[403])))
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
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[405])))
	d1 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[404])))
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
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[402])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[403])))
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
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[402])))
	ec = Fn11084(m, w, gT)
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
	ee = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[406])))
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
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[408])))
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
	er = Fn11091(m, f, at)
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
	eu = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[404])))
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
	aL = Fn11085(m, h, i, 1)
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
	ex = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[403])))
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
	av = Fn11047(m, i, au, au, au, c+108, au, au, au)
	a = m.M
	if av == 0 {
		by = 1118
		goto v
	}
	eA = Fn11085(m, h, av, 1)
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
	a2 = Fn11179(m, f, aw, 1)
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
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[402])))
	eM = Fn11084(m, a2, hd)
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
func Fn11221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, e0, b, e1, aO, aP, bt, e2, e3, B, aj, e4, e5, e6, ak, bu int32
	var q, aQ, e7, bv, e8, bw, e9, al, fa, fb, fc, bx, by, fd, r, bz int32
	var bA, fe, ff, bB, bC, bD, bE, bF, am, bG, fg, bH, fh, aR, an, ao int32
	var ap, bI, aq, h, ab, aS, u, e, v, fi, fj, bJ, fk, aT, bK, aU int32
	var bL, bM, aV, ar, aW, bN, fl, fm, fn, bO, bP, bQ, bR, bS, bT, i int32
	var ac, bU, bV, y, fo, aX, C, fp, bW, aY, bX, aZ, bY, fq, D, l int32
	var n, bZ, fr, b0, fs, b1, ft, fu, E, b2, fv, fw, w, b3, b4, b5 int32
	var b6, z, fx, b7, b8, F, fy, b9, ca, cb, f, fz, cc, cd, G, ce int32
	var cf, cg, as, fA, ch, H, fB, at, a0, ci, cj, ck, cl, ad, R, cm int32
	var cn, co, c, cp, cq, cr, cs, ct, cu, cv, au, fC, a1, I, fD, cw int32
	var a2, cx, a3, cy, fE, J, o, p, cz, cA, cB, ae, fF, fG, s, cC int32
	var cD, cE, cF, fH, fI, fJ, fK, cG, cH, cI, cJ, av, cK, cL, cM, cN int32
	var cO, cP, fL, cQ, fM, cR, fN, cS, cT, cU, cV, cW, cX, S, T, U int32
	var V, fO, cY, fP, fQ, fR, cZ, fS, fT, fU, fV, t, c0, c1, c2, c3 int32
	var fW, fX, fY, fZ, f0, a4, c4, c5, f1, a5, c6, aw, c7, c8, c9, da int32
	var ax, db, dc, dd, de, df, dg, dh, di, dj, ay, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, f2, f3, dt, f4, f5, f6, f7, W, du, dv, dw, dx int32
	var dy, f8, f9, dz, dA, ga, gb, j, k, az, dB, dC, aA, dD, dE, dF int32
	var dG, aB, dH, dI, A, a6, dJ, X, dK, Y, dL, x, d, dM, gc, a7 int32
	var gd, af, dN, dO, ge, gf, gg, dP, g, gh, gi, gj, gk, dQ, gl, dR int32
	var a8, dS, a9, ba, dT, dU, bb, dV, gm, ag, dW, bc, bd, dX, gn, dY int32
	var be, Z, gp, gq, gr, aC, bf, dZ, bg, d0, gs, d1, bh, d2, gt, d3 int32
	var ah, bi, gu, aD, d4, d5, gv, gw, aE, d6, d7, d8, d9, ea, eb, bj int32
	var bk, ec, gx, ed, gy, gz, aa, bl, ee, ef, eg, eh, bm, ei, ej, bn int32
	var ek, el, em, aF, en, eo, ep, eq, er, es, et, bo, eu, aG, ev, ew int32
	var ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, aH, aI, aJ, K, aK, eH int32
	var eI, eJ, eK, eL, eM, eN, aL, eO, eP, aM, eQ, eR, eS, bp, bq, br int32
	var L, N, O, eT, eU, P, Q, eV, eW, aN, eX, eY, eZ, ai int32
	var gA int64
	_, _, _ = e6, fc, gw
	bs = 0
	e0 = m.G0
	b = e0 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bs
	e1 = m.G1
	gA = *(*int64)(unsafe.Add(a, uint32(e1)+uint32(_consts[409])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gA
	if l3 == bs {
		goto aa
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aO < 0 {
		goto b
	}
	if aO == 0 {
		goto aa
	}
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto aM
	default:
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 33689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 100125
	fa = m.G15
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = m.Env.PyErr_Format(m, fb, al+99579, b)
	a = m.M
b:
	eZ = m.G1
	Fn10885(m, eZ+33673, 1660, eZ+2805)
	a = m.M
	ai = 0
h:
	m.G0 = b + 80
	return ai
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	if r != 0 {
		goto aO
	}
	bz = 0
	eL = 1666
	eM = bz
	eN = bz
aP:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aL == 0 {
		goto l
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eO {
		goto l
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eP
	if eP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
l:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aM == 0 {
		goto m
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eQ {
		goto m
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eR
	if eR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	eS = m.G1
	Fn10885(m, eS+33673, eL, eS+2805)
	a = m.M
	bp = 0
	bq = eM
	br = eN
aQ:
	if br == 0 {
		P = bp
		Q = bq
		goto n
	}
	L = bp
	N = bq
	O = br
i:
	eT = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eT {
		P = L
		Q = N
		goto n
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eU
	if eU != 0 {
		P = L
		Q = N
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = L
	Q = N
n:
	if Q == 0 {
		goto o
	}
	eV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eV {
		goto o
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eW
	if eW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
o:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aN == 0 {
		ai = P
		goto h
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eX {
		ai = P
		goto h
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eY
	if eY != 0 {
		ai = P
		goto h
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ai = P
	goto h
aR:
	fd = m.Env.PyObject_GetAttr(m, q, bv)
	a = m.M
	r = fd
	goto ac
aS:
	if B == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bx {
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = by
	if by != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
p:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	e7 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[410])))
	e8 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(e8)+72))
	if bw == aQ {
		goto aR
	}
	e9 = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, q, bv)
	a = m.M
	r = e9
	goto ac
aa:
	if l2 != 1 {
		goto aN
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bu {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bu + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	q = ak
	goto p
ab:
	e2 = m.G1
	e3 = Fn11038(m, l3, l1+l2<<2, b+56, b+52, l2, aO, e2+33689)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if e3 < 0 {
		goto aS
	}
	if l2 != 0 {
		q = B
		goto p
	}
	if B != 0 {
		q = B
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 33689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 100125
	e4 = m.G15
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, aj+99579, b+32)
	a = m.M
	goto b
aM:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bt {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bt + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aP
	goto ab
aO:
	bA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fe = m.G31
	if bA == fe {
		goto aV
	}
	ff = m.G32
	if bA != ff {
		goto aW
	}
aV:
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if bB <= 1073741823 {
		goto aX
	}
	aq = 0
	h = r
	ab = 0
q:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	u = aS
	e = aS
	v = aq
j:
	if ab != 0 {
		goto aY
	}
	fi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fj = m.G31
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fi != fj {
		goto aZ
	}
	if bJ <= v {
		goto k
	}
	fk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(fk+v<<2)))
	bK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if bK < 1073741824 {
		bM = bK
		aV = aT
		goto ad
	}
	ar = aT
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	i = ar
	ac = v + 1
a0:
	if u == 0 {
		goto r
	}
	bU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bU {
		goto r
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bV
	if bV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fo = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aX = fo
a1:
	C = *(*int32)(unsafe.Add(a, uint32(aX)))
	if C == 0 {
		goto a2
	}
	fp = m.G5
	if C != fp {
		goto a3
	}
a2:
	bW = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if bW != 0 {
		aX = bW
		goto a1
	}
	aY = 0
	D = aY
	l = aY
	n = aY
a4:
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bZ + 1
a5:
	fr = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[411])))
	fs = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if b1 == 0 {
		goto a6
	}
	ft = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, i, b0)
	a = m.M
	E = ft
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	if E != 0 {
		goto a8
	}
	j = e
	k = q
a:
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if az == 0 {
		goto s
	}
	dB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dB {
		goto s
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dC
	if dC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
s:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aA == 0 {
		goto t
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dD {
		goto t
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dE
	if dE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	if k == 0 {
		goto u
	}
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dF {
		goto u
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dG
	if dG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == 0 {
		goto v
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dH {
		goto v
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dI
	if dI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
v:
	A = *(*int32)(unsafe.Add(a, uint32(y)+88))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	if A != 0 {
		goto a9
	}
	dJ = 0
	x = dJ
	d = dJ
w:
	dM = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[381])))
	a7 = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[412])))
	gd = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gc, a7, gd)
	a = m.M
	if af == 0 {
		goto ba
	}
	dN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dN {
		g = af
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dN + 1
	g = af
af:
	if d == g {
		aD = 1
		goto x
	}
	gh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+84))
	if -1 < gi {
		goto y
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if gj&64 == 0 {
		goto y
	}
	gk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(gk)+84))
	if -1 < dQ {
		goto ag
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if gl&64 == 0 {
		goto ag
	}
	dR = 1
	if d == g {
		ag = dR
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if a8 == 0 {
		goto bb
	}
	dS = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if 1 <= dS {
		goto bc
	}
	dW = 0
bd:
	aD = dW
x:
	d4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d4 {
		goto ah
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d5
	if d5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	if A == 0 {
		goto ai
	}
	gv = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if gv == x {
		goto ai
	}
	gw = m.Env.PyException_SetTraceback(m, A, x)
	a = m.M
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(y)+88))
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = A
	if aE == 0 {
		goto z
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d6 {
		goto z
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d7
	if d7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
z:
	if d == 0 {
		goto A
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d8 {
		goto A
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d9
	if d9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if x == 0 {
		goto B
	}
	ea = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ea {
		goto B
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eb
	if eb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	if aD != 0 {
		goto be
	}
	bo = 1670
aj:
	eu = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = D
	if aG == 0 {
		goto C
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ev {
		goto C
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ew
	if ew != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
C:
	if l == 0 {
		goto D
	}
	ex = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ex {
		goto D
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ey
	if ey != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	if n == 0 {
		goto E
	}
	ez = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ez {
		goto E
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eA
	if eA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	aH = bo
	aI = i
	aJ = j
	K = h
F:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aK == 0 {
		goto G
	}
	eH = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eH {
		goto G
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eI
	if eI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
G:
	if K == 0 {
		goto H
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eJ {
		goto H
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eK
	if eK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	eL = aH
	eM = aJ
	eN = aI
	goto aP
ak:
	if 1073741823 < aR {
		aq = an
		h = ao
		ab = ap
		goto q
	}
	bI = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bI
	if bI != 0 {
		aq = an
		h = ao
		ab = ap
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	aq = an
	h = ao
	ab = ap
	goto q
aW:
	bE = 0
	bF = 1666
	am = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if am != 0 {
		goto bf
	}
	bG = 0
	aH = bF
	aI = bG
	aJ = bE
	K = bG
	goto F
aX:
	bC = bB + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = bC
	bD = 0
	aR = bC
	an = bD
	ao = r
	ap = bD
	goto ak
bf:
	fg = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(fg)+112))
	if bH == 0 {
		aH = bF
		aI = 0
		aJ = bE
		K = am
		goto F
	}
	fh = *(*int32)(unsafe.Add(a, uint32(r)))
	aR = fh
	an = -1
	ao = am
	ap = bH
	goto ak
k:
	bO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bO {
		goto al
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bP
	if bP != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
al:
	bQ = m.G5
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < bR {
		bT = bQ
		goto bg
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = bR + 1
	bT = bS
bg:
	bp = bT
	bq = e
	br = u
	goto aQ
aY:
	aW = m.T0[ab].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW
	if aW != 0 {
		i = aW
		ac = v
		goto a0
	}
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto k
	}
	fl = m.G27
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = Fn10925(m, bN, fm)
	a = m.M
	if fn != 0 {
		goto bh
	}
	aH = 1666
	aI = u
	aJ = e
	K = h
	goto F
ad:
	*(*int32)(unsafe.Add(a, uint32(aV))) = bM + 1
	ar = aV
	goto ae
aZ:
	if bJ <= v {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+16+v<<2)))
	bL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bL {
		ar = aU
		goto ae
	}
	bM = bL
	aV = aU
	goto ad
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
a3:
	bX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bX {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bX + 1
bi:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bY {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bY + 1
bj:
	fq = m.Env.PyException_GetTraceback(m, C)
	a = m.M
	D = C
	l = aZ
	n = fq
	goto a4
a6:
	fu = m.Env.PyObject_GetAttr(m, i, b0)
	a = m.M
	E = fu
	goto a7
c:
	if l == 0 {
		goto I
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eB {
		goto I
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eC
	if eC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	if D == 0 {
		goto J
	}
	eD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eD {
		goto J
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eE
	if eE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	if n == 0 {
		u = i
		e = c
		v = ac
		goto j
	}
	eF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eF {
		u = i
		e = c
		v = ac
		goto j
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eG
	if eG != 0 {
		u = i
		e = c
		v = ac
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	u = i
	e = c
	v = ac
	goto j
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	b2 = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	w = m.Env.PyObject_VectorcallMethod(m, fw, b+56, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	b3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b3 {
		goto am
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b4
	if b4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b5 {
		goto an
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b6
	if b6 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
an:
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if w == z {
		j = e
		k = z
		goto a
	}
	fx = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[415])))
	F = m.Env.X_PyType_Lookup(m, b7, b8)
	a = m.M
	if F == 0 {
		goto bk
	}
	fy = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fy)+136))
	if b9 != 0 {
		goto bl
	}
	ca = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ca {
		f = F
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ca + 1
	f = F
ao:
	fz = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[416])))
	G = m.Env.X_PyType_Lookup(m, cc, cd)
	a = m.M
	if G == 0 {
		goto bm
	}
	ce = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+136))
	if cf != 0 {
		goto bn
	}
	cg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cg {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cg + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	ch = ce
	H = G
bp:
	fB = m.G23
	if ch == fB {
		goto bq
	}
	ad = H
	R = 0
	cm = -2147483648
	cn = b + 60
br:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	c = Fn10894(m, ad, cn, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	if R == co {
		goto K
	}
	cp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cp {
		goto K
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cq
	if cq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
K:
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cr {
		goto ap
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cs
	if cs != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ap:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ct
	if c == ct {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cu {
		goto aq
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cv
	if cv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	au = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(au)+92))
	a1 = fC
bs:
	I = *(*int32)(unsafe.Add(a, uint32(a1)))
	if I == 0 {
		goto bt
	}
	fD = m.G5
	if I != fD {
		goto bu
	}
bt:
	cw = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if cw != 0 {
		a1 = cw
		goto bs
	}
	a2 = 0
	J = a2
	o = a2
	p = a2
bv:
	if e == 0 {
		goto M
	}
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto M
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cA
	if cA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
bw:
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cB {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cB + 1
bx:
	ae = m.Env.PyLong_FromLong(m, int32(1048576))
	a = m.M
	if ae == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	s = m.Env.PyObject_VectorcallMethod(m, fG, b+56, int32(-2147483646), int32(0))
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cC {
		goto ar
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	if cD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cE {
		goto as
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cF
	if cF != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
as:
	if s == 0 {
		goto d
	}
	fH = m.G9
	if s == fH {
		goto at
	}
	fI = m.G10
	if s == fI {
		goto at
	}
	fJ = m.G5
	if s != fJ {
		goto bz
	}
at:
	fK = m.G9
	cH = base.B2i32(s == fK)
bA:
	cI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cI {
		goto au
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cJ
	if cJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
au:
	if cH != 0 {
		goto bw
	}
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	if p == av {
		goto N
	}
	cK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cK {
		goto N
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cL
	if cL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	if J == 0 {
		goto O
	}
	cM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cM {
		goto O
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cN
	if cN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
O:
	if o == 0 {
		goto P
	}
	cO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cO {
		goto P
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cP
	if cP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	fL = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[418])))
	fM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fM)+64))
	if cR != 0 {
		goto bB
	}
	fN = m.Env.PyObject_Call(m, f, cQ, int32(0))
	a = m.M
	W = fN
av:
	du = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < du {
		goto aw
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dv
	if dv != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aw:
	if W != 0 {
		goto bC
	}
	j = c
	k = 0
	goto a
bk:
	ga = m.G4
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	m.Env.PyErr_SetObject(m, gb, b8)
	a = m.M
	j = e
	k = z
	goto a
bl:
	cb = m.T0[b9].(func(*base.Module, int32, int32, int32) int32)(m, F, w, b7)
	a = m.M
	if cb == 0 {
		j = e
		k = z
		goto a
	}
	f = cb
	goto ao
L:
	dz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dz {
		j = e
		k = z
		goto a
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dA
	if dA != 0 {
		j = e
		k = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = e
	k = z
	goto a
bm:
	f8 = m.G4
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	m.Env.PyErr_SetObject(m, f9, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto L
bn:
	as = m.T0[cf].(func(*base.Module, int32, int32, int32) int32)(m, G, w, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	if as == 0 {
		goto L
	}
	fA = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ch = fA
	H = as
	goto bp
bq:
	at = *(*int32)(unsafe.Add(a, uint32(H)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ci {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ci + 1
bD:
	cj = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cj {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cj + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	ck = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ck {
		goto ax
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cl
	if cl != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ax:
	ad = at
	R = a0
	cm = 1
	cn = b + 56
	goto br
bu:
	cx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cx {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cx + 1
bF:
	a3 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cy {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cy + 1
bG:
	fE = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	J = I
	o = fE
	p = a3
	goto bv
ay:
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
	goto c
bB:
	f2 = m.G1
	f3 = m.Env.Py_EnterRecursiveCall(m, f2+10430)
	a = m.M
	if f3 != 0 {
		goto az
	}
	dt = m.T0[cR].(func(*base.Module, int32, int32, int32) int32)(m, f, cQ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dt != 0 {
		W = dt
		goto av
	}
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 != 0 {
		goto az
	}
	f5 = m.G1
	f6 = m.G19
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	m.Env.PyErr_SetString(m, f7, f5+41256)
	a = m.M
az:
	W = 0
	goto av
d:
	cX = m.G1
	Fn10885(m, cX+33673, 1671, cX+2805)
	a = m.M
	Fn10886(m, au, b+68, b+72, b+76)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if V == 0 {
		goto Q
	}
	fO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fO)+64))
	if cY != 0 {
		goto bH
	}
	fP = m.Env.PyObject_Call(m, f, V, int32(0))
	a = m.M
	t = fP
aA:
	c0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c0 {
		goto aB
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c1
	if c1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	c2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c2 {
		goto aC
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c3
	if c3 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aC:
	if t == 0 {
		goto Q
	}
	fW = m.G9
	if t == fW {
		goto aD
	}
	fX = m.G10
	if t == fX {
		goto aD
	}
	fY = m.G5
	if t != fY {
		goto bI
	}
aD:
	fZ = m.G9
	a4 = base.B2i32(t == fZ)
bJ:
	c4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c4 {
		goto aE
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c5
	if c5 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aE:
	if a4 < 0 {
		goto Q
	}
	if a4 != 0 {
		goto bK
	}
	f1 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10926(m, f1, S, T, U)
	a = m.M
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
Q:
	c6 = *(*int32)(unsafe.Add(a, uint32(au)+92))
	aw = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = J
	if aw == 0 {
		goto R
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c7 {
		goto R
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c8
	if c8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
R:
	if p == 0 {
		goto S
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c9 {
		goto S
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = da
	if da != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	ax = 0
	if o != 0 {
		goto bL
	}
	j = c
	k = ax
	goto a
aF:
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	goto d
bM:
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto d
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cV
	if cV != 0 {
		goto d
	}
	cW = s
	goto aF
by:
	cS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cS {
		goto d
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cT
	if cT == 0 {
		cW = c
		goto aF
	}
	goto d
bz:
	cG = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if cG < 0 {
		goto bM
	}
	cH = cG
	goto bA
bL:
	dr = *(*int32)(unsafe.Add(a, uint32(o)))
	if dr <= 1073741823 {
		goto bN
	}
	j = c
	k = ax
	goto a
bK:
	if S == 0 {
		goto T
	}
	db = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < db {
		goto T
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dc
	if dc != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
T:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dd
	if T == dd {
		goto U
	}
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < de {
		goto U
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = df
	if df != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
U:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dg
	if U == dg {
		goto V
	}
	dh = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dh {
		goto V
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = di
	if di != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
V:
	dj = *(*int32)(unsafe.Add(a, uint32(au)+92))
	ay = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = J
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dk
	if ay == dk {
		goto W
	}
	dl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dl {
		goto W
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dm
	if dm != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
W:
	if p == 0 {
		goto X
	}
	dn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dn {
		goto X
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = do
	if do != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	if o == 0 {
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dp {
		goto c
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dq
	if dq == 0 {
		dy = o
		goto ay
	}
	goto c
bH:
	fQ = m.G1
	fR = m.Env.Py_EnterRecursiveCall(m, fQ+10430)
	a = m.M
	if fR != 0 {
		goto aG
	}
	cZ = m.T0[cY].(func(*base.Module, int32, int32, int32) int32)(m, f, V, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cZ != 0 {
		t = cZ
		goto aA
	}
	fS = m.Env.PyErr_Occurred(m)
	a = m.M
	if fS != 0 {
		goto aG
	}
	fT = m.G1
	fU = m.G19
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	m.Env.PyErr_SetString(m, fV, fT+41256)
	a = m.M
aG:
	t = 0
	goto aA
bI:
	f0 = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	a4 = f0
	goto bJ
bN:
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ds
	if ds != 0 {
		j = c
		k = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = c
	k = ax
	goto a
bC:
	dw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dw {
		goto c
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dx
	if dx != 0 {
		goto c
	}
	dy = W
	goto ay
a9:
	X = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	dK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dK {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = dK + 1
bO:
	Y = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	if Y == 0 {
		x = 0
		d = X
		goto w
	}
	dL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dL {
		x = Y
		d = X
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = dL + 1
	x = Y
	d = X
	goto w
ba:
	dO = m.Env.PyErr_Occurred(m)
	a = m.M
	if dO == 0 {
		goto bP
	}
	ge = m.G18
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gg = m.Env.PyErr_GivenExceptionMatches(m, dO, gf)
	a = m.M
	if gg == 0 {
		goto bQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	dP = Fn10904(m, a7)
	a = m.M
	if dP != 0 {
		g = dP
		goto af
	}
bQ:
	bo = 1673
	goto aj
y:
	gu = m.Env.PyErr_GivenExceptionMatches(m, d, g)
	a = m.M
	aD = gu
	goto x
ag:
	if dQ&67108864 == 0 {
		goto y
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= bc {
		goto bR
	}
	bi = 0
aH:
	aD = bi
	goto x
e:
	dW = ag
	goto bd
bb:
	bb = d
bS:
	if bb == 0 {
		goto bT
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bb)+128))
	if dV != g {
		bb = dV
		goto bS
	}
	ag = dR
	goto e
bc:
	a9 = a8 + 16
	ba = dS + -1
bU:
	dT = *(*int32)(unsafe.Add(a, uint32(a9)))
	dU = base.B2i32(dT == g)
	if dT == g {
		ag = dU
		goto e
	}
	if ba != 0 {
		a9 = a9 + 4
		ba = ba + -1
		goto bU
	}
	ag = dU
	goto e
bT:
	gm = m.G21
	ag = base.B2i32(g == gm)
	goto e
bR:
	bd = g + 16
	dX = bc
bV:
	gn = *(*int32)(unsafe.Add(a, uint32(bd)))
	if d == gn {
		goto bW
	}
	dY = dX + -1
	if dY != 0 {
		bd = bd + 4
		dX = dY
		goto bV
	}
	be = 0
bX:
	Z = *(*int32)(unsafe.Add(a, uint32(g+16+be<<2)))
	gp = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+84))
	if -1 < gq {
		goto f
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+87)))
	if gr&64 == 0 {
		goto f
	}
	aC = 1
	if d == Z {
		ah = aC
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if bf == 0 {
		goto bY
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if dZ < 1 {
		goto f
	}
	bg = bf + 16
	d0 = dZ
bZ:
	gs = *(*int32)(unsafe.Add(a, uint32(bg)))
	if gs == Z {
		ah = aC
		goto g
	}
	d1 = d0 + -1
	if d1 == 0 {
		goto f
	}
	bg = bg + 4
	d0 = d1
	goto bZ
bW:
	bi = 1
	goto aH
g:
	bi = ah
	goto aH
b0:
	ah = 0
	goto g
f:
	d3 = be + 1
	if d3 != bc {
		be = d3
		goto bX
	}
	goto b0
bY:
	bh = d
b1:
	if bh == 0 {
		goto b2
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bh)+128))
	if d2 != Z {
		bh = d2
		goto b1
	}
	ah = aC
	goto g
b2:
	gt = m.G21
	if Z == gt {
		ah = aC
		goto g
	}
	goto f
be:
	bk = m.G1
	Fn10885(m, bk+33673, 1670, bk+2805)
	a = m.M
	Fn10886(m, y, b+68, b+72, b+76)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[411])))
	gx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(gx)+72))
	if ed == 0 {
		goto b3
	}
	gy = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, i, ec)
	a = m.M
	aa = gy
b4:
	if aa != 0 {
		goto b5
	}
	bo = 1674
	goto aj
b3:
	gz = m.Env.PyObject_GetAttr(m, i, ec)
	a = m.M
	aa = gz
	goto b4
b5:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ee = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ee {
		goto aI
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ef
	if ef != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eg {
		goto aJ
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eh
	if eh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aJ:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ei = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ei {
		goto aK
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ej
	if ej != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	bn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ek = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ek {
		goto aL
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = el
	if el != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aL:
	em = *(*int32)(unsafe.Add(a, uint32(y)+92))
	aF = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(em))) = D
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = en
	if aF == en {
		goto Y
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eo {
		goto Y
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ep
	if ep != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Y:
	if l == 0 {
		goto Z
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eq {
		goto Z
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = er
	if er != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	if n == 0 {
		L = aa
		N = j
		O = i
		goto i
	}
	es = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < es {
		L = aa
		N = j
		O = i
		goto i
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = et
	if et != 0 {
		L = aa
		N = j
		O = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	L = aa
	N = j
	O = i
	goto i
}
