//go:build !arm64 && !amd64

package p26

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p25"
	"unsafe"
)

func Fn335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, fT, b, cs, ct, bj, bk, cu, bl, cv, bm, cw, bn, fU, fV, cx int32
	var au, cy, av, fW, bo, fX, aw, cz, bp, bq, cA, br, cB, ax, cC, ag int32
	var fY, cD, cE, fZ, f0, f1, f, ah, g, t, c, cF, f2, f3, cG, cH int32
	var cI, cJ, cK, ay, bs, f4, cL, k, bt, az, w, l, f5, f6, cM, f7 int32
	var bu, cN, bv, cO, cP, bw, bx, cQ, cR, f8, f9, ga, cS, cT, cU, cV int32
	var x, gb, by, E, gc, cW, bz, cX, bA, cY, gd, aA, h, i, bB, ge int32
	var gf, u, cZ, c0, c1, c2, gg, c3, gh, gi, gj, aB, aC, c4, c5, aD int32
	var c6, c7, c8, c9, da, db, dc, dd, ai, gk, F, y, gl, de, gm, gn int32
	var gp, gq, gr, bC, df, dg, bD, gs, dh, bE, di, gt, gu, bF, gv, aE int32
	var dj, aF, dk, dl, dm, aG, dn, do, dp, dq, dr, ds, dt, du, aH, bG int32
	var gw, dv, aI, dw, dx, dy, dz, dA, dB, dC, dD, dE, aj, gx, gy, dF int32
	var dG, gz, gA, j, dH, gB, gC, dI, dJ, dK, aJ, ak, gD, dL, dM, gE int32
	var bH, aK, aL, aM, dN, aN, e, al, dO, o, G, p, gF, gG, dP, gH int32
	var bI, dQ, bJ, dR, bK, dS, bL, dT, dU, gI, gJ, gK, dV, dW, dX, dY int32
	var dZ, d, d0, d1, gL, gM, d2, d3, aO, d4, gN, d5, bM, d6, d7, am int32
	var gO, gP, gQ, gR, bN, d8, d9, ea, gS, gT, gU, aP, eb, bO, ec, bP int32
	var ed, ee, an, ao, ef, eg, aQ, n, eh, ei, gV, bQ, z, ap, ej, gW int32
	var gX, ek, el, em, en, eo, r, s, ep, eq, er, es, gY, gZ, et, eu int32
	var ev, g0, bR, aR, ew, N, ex, ey, ez, eA, eB, eC, O, v, P, eD int32
	var eE, eF, eG, eH, eI, g1, eJ, eK, g2, g3, g4, Q, R, S, bS, bT int32
	var bU, bV, bW, bX, T, eL, eM, eN, g5, g6, aq, ar, eO, eP, bY, bZ int32
	var eQ, eR, A, H, aS, aT, eS, I, eT, eU, eV, eW, g7, b0, g8, g9 int32
	var eX, eY, eZ, aU, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, fb, ce, aV, cf int32
	var cg, ch, ci, cj, ck, cl, fc, fd, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, fe, ff, U, V, W, J, X, Y, Z, K, L, fg, fh, fi int32
	var fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy int32
	var aa, ab, ac, ad, ae, af, fz, cm, a6, cn, co, cp, ha, cq, a7, a8 int32
	var cr, a9, ba, fA, B, q, C, D, fB, fC, fD, fE, bb, fF, fG, bc int32
	var fH, fI, bd, fJ, fK, fL, be, hb, hc, hd, bf, fM, fN, bg, fO, fP int32
	var bh, fQ, fR, fS, as, at int32
	var he, hf int64
	_, _, _, _, _, _ = fY, f1, gR, gU, g4, hd
	bi = 0
	fT = m.G0
	b = fT - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	cs = m.G1
	he = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = he
	hf = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hf
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == bi {
		goto T
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto p
	}
	if bj == 0 {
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
		goto aI
	default:
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag + 62094
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ag + 26280
	fY = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aK
	}
	cD = ag + 7019
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cD
	if l2 < 2 {
		goto aM
	}
	cE = 3
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cE
	fZ = m.G26
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = m.Env.PyErr_Format(m, f0, ag+98397, b)
	a = m.M
d:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bg == 0 {
		goto q
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fO {
		goto q
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fP
	if fP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
q:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bh == 0 {
		goto r
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fQ {
		goto r
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fR
	if fR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
r:
	fS = m.G1
	Fn268(m, fS+62089, 180, fS+874)
	a = m.M
	as = b
	at = 0
e:
	m.G0 = as + 144
	return at
p:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bf == 0 {
		goto d
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fM {
		goto d
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fN
	if fN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto d
X:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = fL
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be + 62094
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be + 26280
	hb = m.G26
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, be+98397, b+80)
	a = m.M
	goto p
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	t = 0
	c = m.Env.PyList_New(m, t)
	a = m.M
	if c != 0 {
		goto aO
	}
	e3 = 0
	e4 = 181
aP:
	e5 = 0
	aa = e5
	ab = e3
	ac = e5
	ad = b
	ae = t
	af = e4
c:
	fz = m.G1
	Fn268(m, fz+62089, af, fz+874)
	a = m.M
	cm = aa
	a6 = ab
	cn = ac
	co = ad
	cp = ae
aQ:
	if a6 != 0 {
		goto aR
	}
	B = cm
	q = co
	C = cp
	D = cn
f:
	if D == 0 {
		goto s
	}
	fB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fB {
		goto s
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fC
	if fC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	if B == 0 {
		goto t
	}
	fD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fD {
		goto t
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fE
	if fE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	bb = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if bb == 0 {
		goto u
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fF {
		goto u
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fG
	if fG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
u:
	bc = *(*int32)(unsafe.Add(a, uint32(q)+132))
	if bc == 0 {
		goto v
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fH {
		goto v
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fI
	if fI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
v:
	bd = *(*int32)(unsafe.Add(a, uint32(q)+136))
	if bd == 0 {
		as = q
		at = C
		goto e
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fJ {
		as = q
		at = C
		goto e
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fK
	if fK != 0 {
		as = q
		at = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	as = q
	at = C
	goto e
T:
	switch l2 + -2 {
	case 0:
		bp = bi
		goto Y
	case 1:
		goto aS
	default:
		goto aJ
	}
U:
	bn = 0
	fU = m.G1
	fV = Fn316(m, l3, l1+l2<<2, b+112, bn, b+128, l2, bj, fU+62094, bn)
	a = m.M
	if fV < bn {
		goto p
	}
	cx = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cx != 0 {
		av = cx
		goto aT
	}
	au = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cy {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cy + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = au
	av = au
aT:
	if 1 < uint32(l2) {
		f = av
		goto b
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if fW == 0 {
		fL = l2
		goto X
	}
	bo = l2 + 1
	if bo == 2 {
		f = av
		goto b
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b+128+bo<<2)))
	if fX == 0 {
		fL = bo
		goto X
	}
	f = av
	goto b
V:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cw {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cw + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bm
	goto U
W:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cv {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cv + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bl
	goto V
aI:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cu {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cu + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bk
	goto W
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cA {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cA + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	cB = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cB {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cB + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
	if bp != 0 {
		f = bp
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cC {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cC + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ax
	f = ax
	goto b
aS:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cz {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = cz + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aw
	bp = aw
	goto Y
aK:
	cD = ag + 7679
	goto aL
aM:
	cE = 2
	goto aN
Z:
	if 1073741823 < cq {
		B = a7
		q = a8
		C = a9
		D = ba
		goto f
	}
	fA = cq + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = fA
	if fA != 0 {
		B = a7
		q = a8
		C = a9
		D = ba
		goto f
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
	B = a7
	q = a8
	C = a9
	D = ba
	goto f
aa:
	aa = fw
	ab = ft
	ac = fu
	ad = fv
	ae = fx
	af = fy
	goto c
ab:
	ft = Z
	fu = U
	fv = V
	fw = W
	fx = X
	fy = Y
	goto aa
ac:
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
	ft = fm
	fu = fn
	fv = fo
	fw = fp
	fx = fr
	fy = fs
	goto aa
g:
	if K == 0 {
		goto w
	}
	fg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fg {
		goto w
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fh
	if fh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	if L == 0 {
		goto x
	}
	fi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fi {
		goto x
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fj
	if fj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	if J == 0 {
		goto ab
	}
	fk = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fk {
		goto ab
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fl
	if fl != 0 {
		aa = W
		ab = Z
		ac = U
		ad = V
		ae = X
		af = Y
		goto c
	}
	fm = Z
	fn = U
	fo = V
	fp = W
	fq = J
	fr = X
	fs = Y
	goto ac
ad:
	fe = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fe {
		U = aX
		V = aY
		W = aZ
		J = a0
		X = a1
		Y = a2
		Z = a3
		K = a4
		L = a5
		goto g
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ff
	if ff != 0 {
		U = aX
		V = aY
		W = aZ
		J = a0
		X = a1
		Y = a2
		Z = a3
		K = a4
		L = a5
		goto g
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	U = aX
	V = aY
	W = aZ
	J = a0
	X = a1
	Y = a2
	Z = a3
	K = a4
	L = a5
	goto g
ae:
	fc = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fc {
		goto af
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fd
	if fd != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
af:
	if ce == 0 {
		U = cf
		V = b
		W = cg
		J = ch
		X = t
		Y = ci
		Z = cj
		K = ck
		L = cl
		goto g
	}
	aW = ce
	aX = cf
	aY = b
	aZ = cg
	a0 = ch
	a1 = t
	a2 = ci
	a3 = cj
	a4 = ck
	a5 = cl
	goto ad
y:
	fb = 0
	ce = b7
	aV = b8
	cf = b9
	cg = ca
	ch = fb
	ci = cb
	cj = cc
	ck = cd
	cl = fb
	goto ae
z:
	b7 = b1
	b8 = b2
	b9 = b3
	ca = b4
	cb = b5
	cc = b6
	cd = 0
	goto y
ag:
	fa = 0
	b1 = e7
	b2 = c
	b3 = fa
	b4 = fa
	b5 = e8
	b6 = e9
	goto z
A:
	e6 = 0
	b7 = k
	b8 = c
	b9 = e6
	ca = e6
	cb = 181
	cc = 0
	cd = e0
	goto y
aO:
	cF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	f2 = m.G22
	if cF == f2 {
		goto a2
	}
	f3 = m.G16
	if cF != f3 {
		goto a3
	}
a2:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cH {
		k = g
		bt = cG
		az = cG
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cH + 1
	cI = 0
	k = g
	bt = cI
	az = cI
ah:
	w = bt
	l = 0
ai:
	if az != 0 {
		goto a4
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f6 = m.G22
	cM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if f5 != f6 {
		goto a5
	}
	if cM <= w {
		goto h
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(f7+w<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(bu)))
	if cN < 1073741824 {
		cP = cN
		bw = bu
		goto aj
	}
	bx = bu
ak:
	bX = w + 1
	T = bx
a6:
	if l == 0 {
		goto B
	}
	eL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eL {
		goto B
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eM
	if eM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	eN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eN {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eN + 1
a7:
	g5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g6 = m.G32
	if g5 == g6 {
		goto a8
	}
	A = 0
	H = f
	aS = -2147483646
	aT = b + 116
C:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	eS = 0
	I = Fn270(m, H, aT, aS, eS)
	a = m.M
	if A == eS {
		goto D
	}
	eT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eT {
		goto D
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eU
	if eU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	eV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eV {
		goto al
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eW
	if eW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
al:
	if I == 0 {
		eZ = T
		goto am
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g7 <= b0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b0 + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(g8+b0<<2))) = I
	w = bX
	l = T
	goto ai
a3:
	cJ = 181
	cK = 0
	ay = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if ay == 0 {
		bs = 0
		b1 = bs
		b2 = c
		b3 = bs
		b4 = bs
		b5 = cJ
		b6 = cK
		goto z
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(f4)+112))
	if cL == 0 {
		e7 = ay
		e8 = cJ
		e9 = cK
		goto ag
	}
	k = ay
	bt = -1
	az = cL
	goto ah
an:
	e1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e1 {
		goto A
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e2
	if e2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto A
am:
	aU = eZ
	e0 = 0
	goto an
i:
	cm = da
	a6 = c
	cn = 0
	co = b
	cp = aB
	goto aQ
E:
	b1 = bS
	b2 = bV
	b3 = bT
	b4 = bU
	b5 = bW
	b6 = c
	goto z
a:
	b7 = Q
	b8 = e
	b9 = p
	ca = o
	cb = R
	cc = c
	cd = S
	goto y
ao:
	eG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eG {
		goto ap
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eH
	if eH != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ap:
	eI = 0
	g1 = Fn338(m)
	a = m.M
	if g1 != 0 {
		Q = eI
		R = aQ
		S = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eF
	eJ = m.G1
	if z != 0 {
		goto ba
	}
	eK = 26280
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eJ + eK
	g2 = m.G39
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_Format(m, g3, eJ+49410, b+64)
	a = m.M
	Q = eI
	R = aQ
	S = z
	goto a
bc:
	e7 = k
	e8 = 181
	e9 = c3
	goto ag
j:
	ai = *(*int32)(unsafe.Add(a, uint32(x)+88))
	gk = m.G38
	if ai == 0 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	y = *(*int32)(unsafe.Add(a, uint32(gk)))
	if F != y {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = 0
	aF = ai
be:
	dk = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dk {
		goto F
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dl
	if dl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
F:
	dm = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = aA
	if aG == 0 {
		goto G
	}
	dn = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dn {
		goto G
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = do
	if do != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	if h == 0 {
		goto H
	}
	dp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dp {
		goto H
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dq
	if dq != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	if i == 0 {
		goto I
	}
	dr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dr {
		goto I
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ds
	if ds != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	dt = b + 116
	du = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[2])))
	bG = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[3])))
	if bG != gw {
		goto bf
	}
	dF = 24
bg:
	dG = *(*int32)(unsafe.Add(a, uint32(aH+dF)))
	if dG == 0 {
		goto aq
	}
	gz = m.T0[dG].(func(*base.Module, int32, int32, int32, int32) int32)(m, aH, dt, -2147483646, 0)
	a = m.M
	j = gz
bh:
	if j != 0 {
		goto bi
	}
	e3 = c
	e4 = 188
	goto aP
J:
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if aB == 0 {
		goto bj
	}
	if 1073741823 < aC {
		goto ar
	}
	c4 = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c4
	if c4 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	c5 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = aA
	if aD == 0 {
		goto K
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c6 {
		goto K
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = c7
	if c7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
K:
	if h == 0 {
		goto L
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c8 {
		goto L
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c9
	if c9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	da = 0
	if i == da {
		goto i
	}
	db = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < db {
		goto i
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dc
	if dc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto i
as:
	if c0 == 0 {
		goto at
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	if gh == 0 {
		goto at
	}
	gi = Fn325(m, ah, u)
	a = m.M
	aB = gi
	goto J
bk:
	c3 = 0
	if l == c3 {
		goto bc
	}
	eZ = l
	goto am
h:
	cS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cS {
		goto au
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cT
	if cT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
au:
	if l == 0 {
		goto M
	}
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cU {
		goto M
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cV
	if cV != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(x)+92))
	by = gb
bl:
	E = *(*int32)(unsafe.Add(a, uint32(by)))
	if E == 0 {
		goto bm
	}
	gc = m.G5
	if E != gc {
		goto bn
	}
bm:
	cW = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if cW != 0 {
		by = cW
		goto bl
	}
	bz = 0
	aA = bz
	h = bz
	i = bz
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bB
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[4])))
	u = Fn270(m, gf, b+116, -2147483647, bB)
	a = m.M
	if u == bB {
		goto j
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+52))
	c1 = *(*int32)(unsafe.Add(a, uint32(cZ)+56))
	if c1 == 0 {
		goto as
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if c2 == 0 {
		goto as
	}
	gg = m.T0[c2].(func(*base.Module, int32, int32) int32)(m, ah, u)
	a = m.M
	aB = gg
	goto J
a4:
	cQ = m.T0[az].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cQ != 0 {
		bX = w
		T = cQ
		goto a6
	}
	cR = m.Env.PyErr_Occurred(m)
	a = m.M
	if cR == 0 {
		goto h
	}
	f8 = m.G37
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	ga = Fn332(m, cR, f9)
	a = m.M
	if ga == 0 {
		goto bk
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
aj:
	*(*int32)(unsafe.Add(a, uint32(bw))) = cP + 1
	bx = bw
	goto ak
a5:
	if cM <= w {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(k+16+w<<2)))
	cO = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cO {
		bx = bv
		goto ak
	}
	cP = cO
	bw = bv
	goto aj
bn:
	cX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cX {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cX + 1
bp:
	bA = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cY {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cY + 1
bq:
	gd = m.Env.PyException_GetTraceback(m, E)
	a = m.M
	aA = E
	h = bA
	i = gd
	goto bo
at:
	gj = Fn326(m, ah, u)
	a = m.M
	aB = gj
	goto J
bj:
	if 1073741823 < aC {
		goto j
	}
	dd = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dd
	if dd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto j
aq:
	gA = m.Env.PyObject_VectorcallDict(m, aH, dt, int32(-2147483646), int32(0))
	a = m.M
	j = gA
	goto bh
bf:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+85)))
	if gx&8 == 0 {
		goto aq
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bG)+28))
	dF = gy
	goto bg
k:
	dv = *(*int32)(unsafe.Add(a, uint32(x)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = aA
	if aI == 0 {
		goto N
	}
	dw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dw {
		goto N
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dx
	if dx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
N:
	if h == 0 {
		goto O
	}
	dy = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dy {
		goto O
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dz
	if dz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	dA = 185
	dB = 0
	if i != 0 {
		goto br
	}
	aa = 0
	ab = c
	ac = dB
	ad = b
	ae = t
	af = dA
	goto c
bd:
	gl = *(*int32)(unsafe.Add(a, uint32(y)+4))
	de = *(*int32)(unsafe.Add(a, uint32(gl)+84))
	if de&67108864 == 0 {
		goto bs
	}
	gm = Fn336(m, F, y)
	a = m.M
	bF = gm
av:
	if bF == 0 {
		goto k
	}
	gv = *(*int32)(unsafe.Add(a, uint32(x)+88))
	aE = gv
aw:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(x)+88)) = dj
	if aE == dj {
		goto F
	}
	aF = aE
	goto be
bs:
	gn = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+84))
	if -1 < gp {
		goto l
	}
	if -1 < de {
		goto l
	}
	gq = *(*int32)(unsafe.Add(a, uint32(F)+84))
	if gq&1073741824 == 0 {
		goto l
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if gr&64 == 0 {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)+172))
	if bC == 0 {
		goto bt
	}
	df = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if df < 1 {
		goto k
	}
	dg = df
	bD = bC + 16
bu:
	gs = *(*int32)(unsafe.Add(a, uint32(bD)))
	if gs == y {
		aE = ai
		goto aw
	}
	dh = dg + -1
	if dh == 0 {
		goto k
	}
	dg = dh
	bD = bD + 4
	goto bu
l:
	gu = m.Env.PyErr_GivenExceptionMatches(m, F, y)
	a = m.M
	bF = gu
	goto av
bt:
	bE = F
bv:
	if bE == 0 {
		goto bw
	}
	di = *(*int32)(unsafe.Add(a, uint32(bE)+128))
	if di != y {
		bE = di
		goto bv
	}
	aE = ai
	goto aw
bw:
	gt = m.G30
	bF = base.B2i32(y == gt)
	goto av
br:
	dC = *(*int32)(unsafe.Add(a, uint32(i)))
	if !(dC <= 1073741823) {
		aa = 0
		ab = c
		ac = dB
		ad = b
		ae = t
		af = dA
		goto c
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dD
	dE = 185
	aj = 0
	if dD == aj {
		fm = c
		fn = aj
		fo = b
		fp = aj
		fq = i
		fr = t
		fs = dE
		goto ac
	}
	aa = aj
	ab = c
	ac = aj
	ad = b
	ae = t
	af = dE
	goto c
bi:
	dH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gB = m.G22
	if dH == gB {
		goto bx
	}
	gC = m.G16
	if dH != gC {
		goto by
	}
bx:
	dI = *(*int32)(unsafe.Add(a, uint32(j)))
	if dI <= 1073741823 {
		goto bz
	}
	aN = 0
	e = j
	al = 0
P:
	dO = 0
	o = dO
	G = aN
	p = dO
bA:
	if al != 0 {
		goto bB
	}
	gF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gG = m.G22
	dP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gF != gG {
		goto bC
	}
	if dP <= G {
		goto m
	}
	gH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(gH+G<<2)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if dQ < 1073741824 {
		bK = bI
		dS = dQ
		goto ax
	}
	bL = bI
ay:
	d = bL
	d0 = G + 1
bD:
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gL = m.G16
	if d1 == gL {
		goto bE
	}
	gM = m.G22
	if d1 != gM {
		goto bF
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d2 != 2 {
		am = d2
		goto az
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d4 {
		d5 = d3
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d4 + 1
	gN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d5 = gN
bG:
	bM = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if d6 <= 1073741823 {
		bP = bM
		ed = aO
		ee = d6
		goto aA
	}
	an = bM
	ao = aO
aB:
	ef = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ef {
		r = an
		s = ao
		goto n
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eg
	if eg == 0 {
		em = d
		en = an
		eo = ao
		goto aC
	}
	r = an
	s = ao
n:
	if p == 0 {
		goto Q
	}
	ep = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ep {
		goto Q
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eq
	if eq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	if o == 0 {
		goto R
	}
	er = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < er {
		goto R
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = es
	if es != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	if s == r {
		o = r
		G = d0
		p = s
		goto bA
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gZ = m.G16
	if gY != gZ {
		goto bH
	}
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if et <= 1073741823 {
		goto bI
	}
	N = c
S:
	ex = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ex {
		O = r
		v = N
		P = s
		goto o
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ey
	if ey != 0 {
		O = r
		v = N
		P = s
		goto o
	}
	ez = r
	eA = e
	eB = N
	eC = s
bJ:
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	O = ez
	v = eB
	P = eC
o:
	eD = *(*int32)(unsafe.Add(a, uint32(v)))
	if eD <= 1073741823 {
		goto bK
	}
	B = O
	q = b
	C = v
	D = P
	goto f
aD:
	if 1073741823 < bH {
		aN = aK
		e = aL
		al = aM
		goto P
	}
	dN = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dN
	if dN != 0 {
		aN = aK
		e = aL
		al = aM
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aN = aK
	e = aL
	al = aM
	goto P
by:
	aJ = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if aJ != 0 {
		goto bL
	}
	ak = 0
	aW = j
	aX = ak
	aY = b
	aZ = ak
	a0 = ak
	a1 = t
	a2 = 188
	a3 = c
	a4 = ak
	a5 = ak
	goto ad
bz:
	dJ = dI + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ
	dK = 0
	bH = dJ
	aK = dK
	aL = j
	aM = dK
	goto aD
bL:
	gD = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(gD)+112))
	if dL == 0 {
		dM = 0
		bS = j
		bT = dM
		bU = dM
		bV = aJ
		bW = 188
		goto E
	}
	gE = *(*int32)(unsafe.Add(a, uint32(j)))
	bH = gE
	aK = -1
	aL = aJ
	aM = dL
	goto aD
m:
	dV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dV {
		goto aE
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dW
	if dW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aE:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dX {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dX + 1
bM:
	dY = *(*int32)(unsafe.Add(a, uint32(c)))
	if dY <= 1073741823 {
		goto bN
	}
	O = o
	v = g
	P = p
	goto o
bB:
	dT = m.T0[al].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if dT != 0 {
		d = dT
		d0 = G
		goto bD
	}
	dU = m.Env.PyErr_Occurred(m)
	a = m.M
	if dU == 0 {
		goto m
	}
	gI = m.G37
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = Fn332(m, dU, gJ)
	a = m.M
	if gK != 0 {
		goto bO
	}
	bS = 0
	bT = p
	bU = o
	bV = e
	bW = 188
	goto E
ax:
	*(*int32)(unsafe.Add(a, uint32(bK))) = dS + 1
	bL = bK
	goto ay
bC:
	if dP <= G {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e+16+G<<2)))
	dR = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dR {
		bL = bJ
		goto ay
	}
	bK = bJ
	dS = dR
	goto ax
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
bN:
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dZ
	if dZ != 0 {
		O = o
		v = g
		P = p
		goto o
	}
	ez = o
	eA = c
	eB = g
	eC = p
	goto bJ
aC:
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
	r = en
	s = eo
	goto n
bF:
	aQ = 188
	n = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if n != 0 {
		goto bP
	}
	Q = d
	R = aQ
	S = 0
	goto a
aA:
	*(*int32)(unsafe.Add(a, uint32(bP))) = ee + 1
	an = bP
	ao = ed
	goto aB
bQ:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eb {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eb + 1
bR:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741824 <= ec {
		an = bO
		ao = aP
		goto aB
	}
	bP = bO
	ed = aP
	ee = ec
	goto aA
az:
	if am < 3 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	gO = m.G1
	gP = m.G39
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = m.Env.PyErr_Format(m, gQ, gO+98481, b+32)
	a = m.M
	Q = d
	R = 188
	S = 0
	goto a
bE:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if d7 == 2 {
		goto bQ
	}
	am = d7
	goto az
bS:
	bN = 0
	d8 = 188
	if am < bN {
		Q = d
		R = d8
		S = bN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	d9 = m.G1
	if am == 1 {
		goto bT
	}
	ea = 26280
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d9 + ea
	gS = m.G39
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, d9+49410, b+48)
	a = m.M
	Q = d
	R = d8
	S = bN
	goto a
bT:
	ea = 99017
	goto bU
bP:
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eh {
		goto aF
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ei
	if ei != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aF:
	gV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(gV)+112))
	z = m.T0[bQ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if z == 0 {
		eF = 0
		goto ao
	}
	ap = m.T0[bQ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ap == 0 {
		eF = 1
		goto ao
	}
	ej = 0
	gW = m.T0[bQ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	gX = Fn337(m, gW)
	a = m.M
	if !(ej <= gX) {
		ce = ej
		aV = e
		cf = p
		cg = o
		ch = ap
		ci = aQ
		cj = c
		ck = z
		cl = n
		goto ae
	}
	ek = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ek {
		r = ap
		s = z
		goto n
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = el
	if el != 0 {
		r = ap
		s = z
		goto n
	}
	em = n
	en = ap
	eo = z
	goto aC
aG:
	if 1073741823 < bR {
		N = aR
		goto S
	}
	ew = bR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ew
	if ew != 0 {
		N = aR
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	N = aR
	goto S
bH:
	ev = m.Env.PySequence_Tuple(m, c)
	a = m.M
	if ev != 0 {
		goto bV
	}
	bS = 0
	bT = s
	bU = r
	bV = e
	bW = 190
	goto E
bI:
	eu = et + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = eu
	bR = eu
	aR = c
	goto aG
bV:
	g0 = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = g0
	aR = ev
	goto aG
bK:
	eE = eD + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = eE
	cq = eE
	a7 = O
	a8 = b
	cr = v
	a9 = v
	ba = P
	goto Z
ba:
	eK = 99017
	goto bb
a8:
	aq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eO {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eO + 1
bW:
	eP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eP {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eP + 1
bX:
	bY = 3
	bZ = b + 112
	eQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eQ {
		A = ar
		H = aq
		aS = bY
		aT = bZ
		goto C
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eR
	if eR != 0 {
		A = ar
		H = aq
		aS = bY
		aT = bZ
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	A = ar
	H = aq
	aS = bY
	aT = bZ
	goto C
a9:
	g9 = m.Env.PyList_Append(m, c, I)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eX {
		goto aH
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eY
	if eY != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aH:
	if g9 == 0 {
		w = bX
		l = T
		goto ai
	}
	aU = T
	e0 = I
	goto an
aR:
	ha = *(*int32)(unsafe.Add(a, uint32(a6)))
	cq = ha
	a7 = cm
	a8 = co
	cr = a6
	a9 = cp
	ba = cn
	goto Z
}
func Fn980(m *base.Module) int32 {
	a := m.M
	var e2, b, b6, c, a8, e3, e4, e5, e6, e7, b7, a9, e8, e9, fa, fb int32
	var fc, b8, ba, fd, fe, ff, fg, fh, b9, t, fi, fj, fk, fl, fm, fn int32
	var fo, fp, ca, bb, fq, fr, fs, ft, fu, cb, bc, fv, fw, fx, fy, fz int32
	var cc, bd, fA, fB, fC, fD, fE, cd, be, fF, fG, fH, fI, fJ, ce, bf int32
	var fK, fL, fM, fN, fO, cf, h, fP, cg, fQ, fR, fS, fT, fU, fV, fW int32
	var fX, fY, fZ, f0, f1, f2, f3, ch, bg, f4, f5, f6, f7, f8, ci, bh int32
	var f9, ga, gb, gc, gd, cj, bi, ge, gf, gg, gh, gi, ck, bj, gj, gk int32
	var gl, gm, gn, cl, bk, gp, gq, gr, gs, gt, cm, bl, gu, gv, gw, gx int32
	var gy, cn, av, gz, gA, gB, gC, gD, gE, co, I, gF, gG, gH, gI, gJ int32
	var gK, gL, cp, aw, gM, cq, gN, gO, gP, gQ, cr, bm, gR, gS, gT, gU int32
	var gV, cs, ax, gW, ct, gX, gY, gZ, g0, cu, ay, g1, cv, g2, g3, g4 int32
	var g5, cw, bn, g6, g7, g8, g9, ha, cx, az, hb, cy, hc, hd, he, hf int32
	var cz, J, hg, hh, hi, hj, hk, hl, hm, cA, aA, hn, ho, hp, hq, hr int32
	var hs, cB, aB, ht, hu, hv, hw, hx, hy, cC, aC, hz, hA, hB, hC, hD int32
	var hE, cD, bo, hF, hG, hH, hI, hJ, cE, aD, hK, hL, hM, hN, hO, hP int32
	var cF, aE, hQ, hR, hS, hT, hU, hV, cG, K, hW, hX, hY, hZ, h0, h1 int32
	var h2, cH, aF, h3, h4, h5, h6, h7, h8, cI, aG, h9, cJ, ia, ib, ic int32
	var id, cK, aH, ie, cL, ig, ih, ii, ij, cM, aI, ik, il, im, in, io int32
	var ip, cN, aJ, iq, ir, is, it, iu, iv, cO, aK, iw, cP, ix, iy, iz int32
	var iA, cQ, bp, iB, iC, iD, iE, iF, cR, aL, iG, iH, iI, iJ, iK, iL int32
	var cS, aM, iM, cT, iN, iO, iP, iQ, cU, aN, iR, cV, iS, iT, iU, iV int32
	var cW, bq, iW, iX, iY, iZ, i0, cX, br, i1, i2, i3, i4, i5, cY, bs int32
	var i6, i7, i8, i9, ja, cZ, aO, jb, jc, jd, je, jf, jg, c0, aP, jh int32
	var ji, jj, jk, jl, jm, c1, bt, jn, jo, jp, jq, jr, c2, bu, js, jt int32
	var ju, jv, jw, c3, bv, jx, jy, jz, jA, jB, c4, bw, jC, jD, jE, jF int32
	var jG, c5, bx, jH, jI, jJ, jK, jL, c6, by, jM, jN, jO, jP, jQ, c7 int32
	var bz, jR, jS, jT, jU, jV, c8, bA, jW, jX, jY, jZ, j0, c9, bB, j1 int32
	var j2, j3, j4, j5, da, bC, j6, j7, j8, j9, ka, db, aQ, kb, kc, kd int32
	var ke, kf, kg, dc, aR, kh, ki, kj, kk, kl, km, dd, aS, kn, ko, kp int32
	var kq, kr, ks, de, aT, kt, ku, kv, kw, kx, ky, df, aU, kz, kA, kB int32
	var kC, kD, kE, dg, bD, kF, kG, kH, kI, kJ, dh, bE, kK, kL, kM, kN int32
	var kO, di, bF, kP, kQ, kR, kS, kT, dj, bG, kU, kV, kW, kX, kY, dk int32
	var bH, kZ, k0, k1, k2, k3, dl, bI, k4, k5, k6, k7, k8, dm, bJ, k9 int32
	var la, lb, lc, ld, dn, bK, le, lf, lg, lh, li, do, bL, lj, lk, ll int32
	var lm, ln, dp, bM, lo, lp, lq, lr, ls, dq, L, lt, lu, lv, lw, lx int32
	var ly, lz, dr, aV, lA, lB, lC, lD, lE, lF, ds, o, lG, lH, lI, lJ int32
	var lK, lL, lM, lN, lO, dt, bN, lP, lQ, lR, lS, lT, du, n, lU, lV int32
	var lW, lX, lY, lZ, l0, l1, l2, l3, dv, bO, l4, l5, l6, l7, l8, dw int32
	var aW, l9, ma, mb, mc, md, me, dx, bP, mf, mg, mh, mi, mj, dy, aX int32
	var mk, ml, mm, mn, mo, mp, dz, aY, mq, mr, ms, mt, mu, mv, dA, aZ int32
	var mw, mx, my, mz, mA, mB, dB, u, mC, mD, mE, mF, mG, mH, mI, mJ int32
	var dC, a0, mK, mL, mM, mN, mO, mP, dD, a1, mQ, mR, mS, mT, mU, mV int32
	var dE, a2, mW, mX, mY, mZ, m0, m1, dF, v, m2, m3, m4, m5, m6, m7 int32
	var m8, m9, dG, bQ, na, nb, nc, nd, ne, dH, bR, nf, ng, nh, ni, nj int32
	var dI, bS, nk, nl, nm, nn, no, dJ, a3, np, nq, nr, ns, nt, nu, dK int32
	var bT, nv, nw, nx, ny, nz, dL, bU, nA, nB, nC, nD, nE, dM, a4, nF int32
	var nG, nH, nI, nJ, nK, dN, bV, nL, nM, nN, nO, nP, dO, bW, nQ, nR int32
	var nS, nT, nU, dP, bX, nV, nW, nX, nY, nZ, dQ, bY, n0, n1, n2, n3 int32
	var n4, dR, bZ, n5, n6, n7, n8, n9, dS, b0, oa, ob, oc, od, oe, dT int32
	var b1, of, og, oh, oi, oj, dU, a5, ok, ol, om, on, oo, op, dV, k int32
	var oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA, oB, dW, N, oC, oD int32
	var oE, oF, oG, oH, oI, dX, g, oJ, oK, oL, oM, oN, oO, oP, oQ, oR int32
	var oS, oT, oU, oV, oW, oX, oY, oZ, o0, dY, l, o1, o2, o3, o4, o5 int32
	var o6, o7, o8, o9, pa, pb, pc, dZ, O, pd, pe, pf, pg, ph, pi, pj int32
	var d0, P, pk, pl, pm, pn, po, pp, pq, d1, Q, pr, ps, pt, pu, pv int32
	var pw, px, d2, w, py, pz, pA, pB, pC, pD, pE, pF, d3, R, pG, pH int32
	var pI, pJ, pK, pL, pM, d4, S, pN, pO, pP, pQ, pR, pS, pT, d5, T int32
	var pU, pV, pW, pX, pY, pZ, p0, d6, U, p1, p2, p3, p4, p5, p6, p7 int32
	var d7, V, p8, p9, qa, qb, qc, qd, qe, d8, W, qf, qg, qh, qi, qj int32
	var qk, ql, d9, X, qm, qn, qo, qp, qq, qr, qs, ea, Y, qt, qu, qv int32
	var qw, qx, qy, qz, eb, p, qA, qB, qC, qD, qE, qF, qG, qH, qI, ec int32
	var x, qJ, qK, qL, qM, qN, qO, qP, qQ, ed, Z, qR, qS, qT, qU, qV int32
	var qW, qX, ee, a6, qY, qZ, q0, q1, q2, q3, ef, aa, q4, q5, q6, q7 int32
	var q8, q9, ra, eg, y, rb, rc, rd, re, rf, rg, rh, ri, eh, ab, rj int32
	var rk, rl, rm, rn, ro, rp, ei, ac, rq, rr, rs, rt, ru, rv, rw, ej int32
	var ad, rx, ry, rz, rA, rB, rC, rD, ek, ae, rE, rF, rG, rH, rI, rJ int32
	var rK, el, z, rL, rM, rN, rO, rP, rQ, rR, rS, em, A, rT, rU, rV int32
	var en, rW, rX, rY, rZ, eo, B, r0, r1, r2, r3, r4, r5, r6, r7, ep int32
	var q, r8, r9, sa, sb, sc, sd, se, sf, sg, eq, C, sh, si, sj, sk int32
	var sl, sm, sn, so, er, af, sp, sq, sr, ss, st, su, sv, es, ag, sw int32
	var sx, sy, sz, sA, sB, sC, et, D, sD, sE, sF, sG, sH, sI, sJ, sK int32
	var eu, ah, sL, sM, sN, sO, sP, sQ, sR, ev, ai, sS, sT, sU, sV, sW int32
	var sX, sY, ew, E, sZ, s0, s1, s2, s3, s4, s5, s6, ex, F, s7, s8 int32
	var s9, ta, tb, tc, td, te, ey, G, tf, tg, th, ti, tj, tk, tl, tm int32
	var ez, aj, tn, to, tp, tq, tr, ts, tt, eA, ak, tu, tv, tw, tx, ty int32
	var tz, tA, eB, al, tB, tC, tD, tE, tF, tG, tH, eC, am, tI, tJ, tK int32
	var tL, tM, tN, tO, eD, an, tP, tQ, tR, tS, tT, tU, tV, eE, ao, tW int32
	var tX, tY, tZ, t0, t1, t2, eF, ap, t3, t4, t5, t6, t7, t8, t9, eG int32
	var aq, ua, ub, uc, ud, ue, uf, ug, eH, H, uh, ui, uj, uk, ul, um int32
	var un, uo, eI, i, up, uq, ur, us, ut, uu, uv, uw, ux, uy, uz, uA int32
	var uB, uC, uD, eJ, r, uE, uF, uG, uH, uI, uJ, uK, uL, uM, eK, ar int32
	var uN, uO, uP, uQ, uR, uS, uT, eL, as, uU, uV, uW, uX, uY, uZ, u0 int32
	var eM, at, u1, u2, u3, u4, u5, u6, u7, eN, au, u8, u9, va, vb, vc int32
	var vd, ve, eO, a7, vf, vg, vh, vi, vj, vk, eP, s, vl, vm, vn, vo int32
	var vp, vq, vr, vs, vt, eQ, j, vu, vv, vw, vx, vy, vz, vA, vB, vC int32
	var vD, eR, vE, vF, vG, vH, eS, e, vI, vJ, vK, vL, vM, vN, vO, vP int32
	var vQ, vR, vS, vT, vU, vV, vW, vX, b3, eT, vY, vZ, v0, v1, eU, d int32
	var v2, v3, v4, v5, v6, v7, v8, v9, wa, wb, wc, wd, we, wf, wg, wh int32
	var wi, wj, wk, wl, wm, wn, wo, wp, eV, f, wq, wr, ws, wt, wu, wv int32
	var ww, wx, wy, wz, wA, wB, wC, wD, wE, wF, wG, wH, wI, wJ, wK, eW int32
	var eX, eY, b4, eZ, b5, e0, e1, b2 int32
	var wL int64
	e2 = m.G0
	b = e2 - 752
	m.G0 = b
	b6 = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		b2 = b6
		goto b
	}
	a8 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[7])))
	e6 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[8])))
	e7 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[9])))
	b7 = Fn1010(m, b+652, b+656, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[10]))) = b7
	if b7 == 0 {
		goto a
	}
	a9 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[7])))
	fb = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[8])))
	fc = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[12])))
	b8 = Fn1010(m, b+648, b+656, fa, fb, fc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[13]))) = b8
	if b8 == 0 {
		goto a
	}
	ba = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[7])))
	fg = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[8])))
	fh = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[15])))
	b9 = Fn1010(m, b+644, b+656, ff, fg, fh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[16]))) = b9
	if b9 == 0 {
		goto a
	}
	t = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	fo = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22])))
	fp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[23])))
	ca = Fn1010(m, b+640, b+656, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[24]))) = ca
	if ca == 0 {
		goto a
	}
	bb = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[7])))
	ft = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[8])))
	fu = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[26])))
	cb = Fn1010(m, b+636, b+656, fs, ft, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[27]))) = cb
	if cb == 0 {
		goto a
	}
	bc = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[7])))
	fy = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[8])))
	fz = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[9])))
	cc = Fn1010(m, b+632, b+656, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[29]))) = cc
	if cc == 0 {
		goto a
	}
	bd = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[7])))
	fD = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[8])))
	fE = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[9])))
	cd = Fn1010(m, b+628, b+656, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[31]))) = cd
	if cd == 0 {
		goto a
	}
	be = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[7])))
	fI = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[8])))
	fJ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[15])))
	ce = Fn1010(m, b+624, b+656, fH, fI, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[33]))) = ce
	if ce == 0 {
		goto a
	}
	bf = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[7])))
	fN = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[8])))
	fO = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[15])))
	cf = Fn1010(m, b+620, b+656, fM, fN, fO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[35]))) = cf
	if cf == 0 {
		goto a
	}
	h = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = fP
	cg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cg
	fQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[7])))
	f3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	ch = Fn1010(m, b+616, b+656, f2, cg, f3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49]))) = ch
	if ch == 0 {
		goto a
	}
	bg = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[7])))
	f7 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[8])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[15])))
	ci = Fn1010(m, b+612, b+656, f6, f7, f8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[51]))) = ci
	if ci == 0 {
		goto a
	}
	bh = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[7])))
	gc = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[8])))
	gd = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[53])))
	cj = Fn1010(m, b+608, b+656, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[54]))) = cj
	if cj == 0 {
		goto a
	}
	bi = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[7])))
	gh = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[8])))
	gi = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[53])))
	ck = Fn1010(m, b+604, b+656, gg, gh, gi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[56]))) = ck
	if ck == 0 {
		goto a
	}
	bj = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[7])))
	gm = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[8])))
	gn = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[58])))
	cl = Fn1010(m, b+600, b+656, gl, gm, gn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[59]))) = cl
	if cl == 0 {
		goto a
	}
	bk = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[7])))
	gs = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[61])))
	gt = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[62])))
	cm = Fn1010(m, b+596, b+656, gr, gs, gt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[63]))) = cm
	if cm == 0 {
		goto a
	}
	bl = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[7])))
	gx = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[65])))
	gy = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[66])))
	cn = Fn1010(m, b+592, b+656, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[67]))) = cn
	if cn == 0 {
		goto a
	}
	av = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[7])))
	gD = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[70])))
	gE = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[71])))
	co = Fn1010(m, b+588, b+656, gC, gD, gE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[72]))) = co
	if co == 0 {
		goto a
	}
	I = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[7])))
	gK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[76])))
	gL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[77])))
	cp = Fn1010(m, b+584, b+656, gJ, gK, gL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[78]))) = cp
	if cp == 0 {
		goto a
	}
	aw = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gM
	cq = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cq
	gN = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[7])))
	gP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[80])))
	gQ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[81])))
	cr = Fn1010(m, b+580, b+656, gO, gP, gQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[82]))) = cr
	if cr == 0 {
		goto a
	}
	bm = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[7])))
	gU = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[84])))
	gV = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[85])))
	cs = Fn1010(m, b+576, b+656, gT, gU, gV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[86]))) = cs
	if cs == 0 {
		goto a
	}
	ax = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = gW
	ct = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ct
	gX = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[7])))
	gZ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[45])))
	g0 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[88])))
	cu = Fn1010(m, b+572, b+656, gY, gZ, g0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[89]))) = cu
	if cu == 0 {
		goto a
	}
	ay = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = g1
	cv = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cv
	g2 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[7])))
	g4 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[91])))
	g5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[92])))
	cw = Fn1010(m, b+568, b+656, g3, g4, g5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[93]))) = cw
	if cw == 0 {
		goto a
	}
	bn = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[7])))
	g9 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[95])))
	ha = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[96])))
	cx = Fn1010(m, b+564, b+656, g8, g9, ha, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[97]))) = cx
	if cx == 0 {
		goto a
	}
	az = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hb
	cy = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cy
	hc = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[7])))
	hf = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[100])))
	cz = Fn1010(m, b+560, b+656, he, cy, hf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[101]))) = cz
	if cz == 0 {
		goto a
	}
	J = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[7])))
	hl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[105])))
	hm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[106])))
	cA = Fn1010(m, b+556, b+656, hk, hl, hm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[107]))) = cA
	if cA == 0 {
		goto a
	}
	aA = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[7])))
	hr = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[110])))
	hs = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[111])))
	cB = Fn1010(m, b+552, b+656, hq, hr, hs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[112]))) = cB
	if cB == 0 {
		goto a
	}
	aB = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[7])))
	hx = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[114])))
	hy = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[115])))
	cC = Fn1010(m, b+548, b+656, hw, hx, hy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[116]))) = cC
	if cC == 0 {
		goto a
	}
	aC = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[7])))
	hD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[118])))
	hE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[119])))
	cD = Fn1010(m, b+544, b+656, hC, hD, hE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[120]))) = cD
	if cD == 0 {
		goto a
	}
	bo = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[7])))
	hI = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[45])))
	hJ = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[122])))
	cE = Fn1010(m, b+540, b+656, hH, hI, hJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[123]))) = cE
	if cE == 0 {
		goto a
	}
	aD = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[7])))
	hO = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[98])))
	hP = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[125])))
	cF = Fn1010(m, b+536, b+656, hN, hO, hP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[126]))) = cF
	if cF == 0 {
		goto a
	}
	aE = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[7])))
	hU = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[128])))
	hV = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[129])))
	cG = Fn1010(m, b+532, b+656, hT, hU, hV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[130]))) = cG
	if cG == 0 {
		goto a
	}
	K = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[7])))
	h1 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[133])))
	h2 = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[134])))
	cH = Fn1010(m, b+528, b+656, h0, h1, h2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[135]))) = cH
	if cH == 0 {
		goto a
	}
	aF = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[7])))
	h7 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[137])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[138])))
	cI = Fn1010(m, b+524, b+656, h6, h7, h8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[139]))) = cI
	if cI == 0 {
		goto a
	}
	aG = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = h9
	cJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cJ
	ia = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[7])))
	ic = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[80])))
	id = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[141])))
	cK = Fn1010(m, b+520, b+656, ib, ic, id, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[142]))) = cK
	if cK == 0 {
		goto a
	}
	aH = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ie
	cL = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cL
	ig = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[7])))
	ii = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[45])))
	ij = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[144])))
	cM = Fn1010(m, b+516, b+656, ih, ii, ij, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[145]))) = cM
	if cM == 0 {
		goto a
	}
	aI = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = il
	im = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = im
	in = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[7])))
	io = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[80])))
	ip = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[147])))
	cN = Fn1010(m, b+512, b+656, in, io, ip, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[148]))) = cN
	if cN == 0 {
		goto a
	}
	aJ = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = is
	it = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[7])))
	iu = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[150])))
	iv = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[151])))
	cO = Fn1010(m, b+508, b+656, it, iu, iv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[152]))) = cO
	if cO == 0 {
		goto a
	}
	aK = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iw
	cP = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cP
	ix = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[7])))
	iz = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[128])))
	iA = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[144])))
	cQ = Fn1010(m, b+504, b+656, iy, iz, iA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[154]))) = cQ
	if cQ == 0 {
		goto a
	}
	bp = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[7])))
	iE = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[98])))
	iF = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[156])))
	cR = Fn1010(m, b+500, b+656, iD, iE, iF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[157]))) = cR
	if cR == 0 {
		goto a
	}
	aL = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[7])))
	iK = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[159])))
	iL = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[160])))
	cS = Fn1010(m, b+496, b+656, iJ, iK, iL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[161]))) = cS
	if cS == 0 {
		goto a
	}
	aM = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iM
	cT = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cT
	iN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[7])))
	iP = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[163])))
	iQ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[164])))
	cU = Fn1010(m, b+492, b+656, iO, iP, iQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[165]))) = cU
	if cU == 0 {
		goto a
	}
	aN = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iR
	cV = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = cV
	iS = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[7])))
	iU = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[167])))
	iV = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[164])))
	cW = Fn1010(m, b+488, b+656, iT, iU, iV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[168]))) = cW
	if cW == 0 {
		goto a
	}
	bq = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[7])))
	iZ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[170])))
	i0 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[171])))
	cX = Fn1010(m, b+484, b+656, iY, iZ, i0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[172]))) = cX
	if cX == 0 {
		goto a
	}
	br = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[7])))
	i4 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[163])))
	i5 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[174])))
	cY = Fn1010(m, b+480, b+656, i3, i4, i5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[175]))) = cY
	if cY == 0 {
		goto a
	}
	bs = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[7])))
	i9 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[167])))
	ja = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[177])))
	cZ = Fn1010(m, b+476, b+656, i8, i9, ja, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[178]))) = cZ
	if cZ == 0 {
		goto a
	}
	aO = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[7])))
	jf = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[163])))
	jg = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[160])))
	c0 = Fn1010(m, b+472, b+656, je, jf, jg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[180]))) = c0
	if c0 == 0 {
		goto a
	}
	aP = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[7])))
	jl = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[167])))
	jm = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[182])))
	c1 = Fn1010(m, b+468, b+656, jk, jl, jm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[183]))) = c1
	if c1 == 0 {
		goto a
	}
	bt = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[7])))
	jq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[163])))
	jr = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[185])))
	c2 = Fn1010(m, b+464, b+656, jp, jq, jr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[186]))) = c2
	if c2 == 0 {
		goto a
	}
	bu = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[7])))
	jv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[167])))
	jw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[185])))
	c3 = Fn1010(m, b+460, b+656, ju, jv, jw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[188]))) = c3
	if c3 == 0 {
		goto a
	}
	bv = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[7])))
	jA = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[163])))
	jB = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[190])))
	c4 = Fn1010(m, b+456, b+656, jz, jA, jB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[191]))) = c4
	if c4 == 0 {
		goto a
	}
	bw = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[7])))
	jF = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[167])))
	jG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[190])))
	c5 = Fn1010(m, b+452, b+656, jE, jF, jG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[193]))) = c5
	if c5 == 0 {
		goto a
	}
	bx = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[7])))
	jK = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[170])))
	jL = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[195])))
	c6 = Fn1010(m, b+448, b+656, jJ, jK, jL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[196]))) = c6
	if c6 == 0 {
		goto a
	}
	by = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[7])))
	jP = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[170])))
	jQ = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[198])))
	c7 = Fn1010(m, b+444, b+656, jO, jP, jQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[199]))) = c7
	if c7 == 0 {
		goto a
	}
	bz = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[7])))
	jU = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[201])))
	jV = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[202])))
	c8 = Fn1010(m, b+440, b+656, jT, jU, jV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[203]))) = c8
	if c8 == 0 {
		goto a
	}
	bA = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[7])))
	jZ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[205])))
	j0 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[202])))
	c9 = Fn1010(m, b+436, b+656, jY, jZ, j0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[206]))) = c9
	if c9 == 0 {
		goto a
	}
	bB = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[7])))
	j4 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[208])))
	j5 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[202])))
	da = Fn1010(m, b+432, b+656, j3, j4, j5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[209]))) = da
	if da == 0 {
		goto a
	}
	bC = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[7])))
	j9 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[211])))
	ka = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[202])))
	db = Fn1010(m, b+428, b+656, j8, j9, ka, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[212]))) = db
	if db == 0 {
		goto a
	}
	aQ = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[7])))
	kf = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[201])))
	kg = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[129])))
	dc = Fn1010(m, b+424, b+656, ke, kf, kg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[214]))) = dc
	if dc == 0 {
		goto a
	}
	aR = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[7])))
	kl = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[205])))
	km = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[129])))
	dd = Fn1010(m, b+420, b+656, kk, kl, km, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[216]))) = dd
	if dd == 0 {
		goto a
	}
	aS = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[7])))
	kr = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[208])))
	ks = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[129])))
	de = Fn1010(m, b+416, b+656, kq, kr, ks, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[218]))) = de
	if de == 0 {
		goto a
	}
	aT = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = kv
	kw = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[7])))
	kx = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[211])))
	ky = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[220])))
	df = Fn1010(m, b+412, b+656, kw, kx, ky, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[221]))) = df
	if df == 0 {
		goto a
	}
	aU = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[7])))
	kD = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[223])))
	kE = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[224])))
	dg = Fn1010(m, b+408, b+656, kC, kD, kE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[225]))) = dg
	if dg == 0 {
		goto a
	}
	bD = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[7])))
	kI = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[170])))
	kJ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[171])))
	dh = Fn1010(m, b+404, b+656, kH, kI, kJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[227]))) = dh
	if dh == 0 {
		goto a
	}
	bE = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[7])))
	kN = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[201])))
	kO = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[195])))
	di = Fn1010(m, b+400, b+656, kM, kN, kO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[229]))) = di
	if di == 0 {
		goto a
	}
	bF = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = kP
	kQ = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[7])))
	kS = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[205])))
	kT = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[195])))
	dj = Fn1010(m, b+396, b+656, kR, kS, kT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[231]))) = dj
	if dj == 0 {
		goto a
	}
	bG = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[7])))
	kX = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[208])))
	kY = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[171])))
	dk = Fn1010(m, b+392, b+656, kW, kX, kY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[233]))) = dk
	if dk == 0 {
		goto a
	}
	bH = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[7])))
	k2 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[211])))
	k3 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[195])))
	dl = Fn1010(m, b+388, b+656, k1, k2, k3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[235]))) = dl
	if dl == 0 {
		goto a
	}
	bI = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[7])))
	k7 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[170])))
	k8 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[122])))
	dm = Fn1010(m, b+384, b+656, k6, k7, k8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[237]))) = dm
	if dm == 0 {
		goto a
	}
	bJ = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = la
	lb = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[7])))
	lc = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[205])))
	ld = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[239])))
	dn = Fn1010(m, b+380, b+656, lb, lc, ld, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[240]))) = dn
	if dn == 0 {
		goto a
	}
	bK = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = lf
	lg = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[7])))
	lh = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[201])))
	li = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[195])))
	do = Fn1010(m, b+376, b+656, lg, lh, li, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[242]))) = do
	if do == 0 {
		goto a
	}
	bL = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[7])))
	lm = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[205])))
	ln = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[244])))
	dp = Fn1010(m, b+372, b+656, ll, lm, ln, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[245]))) = dp
	if dp == 0 {
		goto a
	}
	bM = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = lo
	lp = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[7])))
	lr = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[45])))
	ls = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[247])))
	dq = Fn1010(m, b+368, b+656, lq, lr, ls, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[248]))) = dq
	if dq == 0 {
		goto a
	}
	L = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[7])))
	ly = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[211])))
	lz = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[252])))
	dr = Fn1010(m, b+364, b+656, lx, ly, lz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[253]))) = dr
	if dr == 0 {
		goto a
	}
	aV = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = lA
	lB = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[7])))
	lE = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[170])))
	lF = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[255])))
	ds = Fn1010(m, b+360, b+656, lD, lE, lF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[256]))) = ds
	if ds == 0 {
		goto a
	}
	o = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = lG
	lH = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = lL
	lM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	lN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[45])))
	lO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[260])))
	dt = Fn1010(m, b+356, b+656, lM, lN, lO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[261]))) = dt
	if dt == 0 {
		goto a
	}
	bN = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[7])))
	lS = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[45])))
	lT = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[263])))
	du = Fn1010(m, b+352, b+656, lR, lS, lT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[264]))) = du
	if du == 0 {
		goto a
	}
	n = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = lZ
	l0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = l0
	l1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	l2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[201])))
	l3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[270])))
	dv = Fn1010(m, b+348, b+656, l1, l2, l3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[271]))) = dv
	if dv == 0 {
		goto a
	}
	bO = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = l4
	l5 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[7])))
	l7 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[205])))
	l8 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[239])))
	dw = Fn1010(m, b+344, b+656, l6, l7, l8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[273]))) = dw
	if dw == 0 {
		goto a
	}
	aW = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[7])))
	md = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[275])))
	me = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[129])))
	dx = Fn1010(m, b+340, b+656, mc, md, me, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[276]))) = dx
	if dx == 0 {
		goto a
	}
	bP = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = mf
	mg = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = mg
	mh = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[7])))
	mi = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[43])))
	mj = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[278])))
	dy = Fn1010(m, b+336, b+656, mh, mi, mj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[279]))) = dy
	if dy == 0 {
		goto a
	}
	aX = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ml
	mm = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = mm
	mn = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[7])))
	mo = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[281])))
	mp = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[282])))
	dz = Fn1010(m, b+332, b+656, mn, mo, mp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[283]))) = dz
	if dz == 0 {
		goto a
	}
	aY = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = mq
	mr = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[7])))
	mu = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[137])))
	mv = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[285])))
	dA = Fn1010(m, b+328, b+656, mt, mu, mv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[286]))) = dA
	if dA == 0 {
		goto a
	}
	aZ = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[7])))
	mA = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[137])))
	mB = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[288])))
	dB = Fn1010(m, b+324, b+656, mz, mA, mB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[289]))) = dB
	if dB == 0 {
		goto a
	}
	u = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = mD
	mE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	mI = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[80])))
	mJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[291])))
	dC = Fn1010(m, b+320, b+656, mH, mI, mJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[292]))) = dC
	if dC == 0 {
		goto a
	}
	a0 = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = mL
	mM = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[7])))
	mO = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[36])))
	mP = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[294])))
	dD = Fn1010(m, b+316, b+656, mN, mO, mP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[295]))) = dD
	if dD == 0 {
		goto a
	}
	a1 = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = mS
	mT = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[7])))
	mU = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[110])))
	mV = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[297])))
	dE = Fn1010(m, b+312, b+656, mT, mU, mV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[298]))) = dE
	if dE == 0 {
		goto a
	}
	a2 = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = mX
	mY = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[7])))
	m0 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[300])))
	m1 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[160])))
	dF = Fn1010(m, b+308, b+656, mZ, m0, m1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[301]))) = dF
	if dF == 0 {
		goto a
	}
	v = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = m2
	m3 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = m4
	m5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[7])))
	m8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[305])))
	m9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[306])))
	dG = Fn1010(m, b+304, b+656, m7, m8, m9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[307]))) = dG
	if dG == 0 {
		goto a
	}
	bQ = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[7])))
	nd = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[84])))
	ne = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[309])))
	dH = Fn1010(m, b+300, b+656, nc, nd, ne, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[310]))) = dH
	if dH == 0 {
		goto a
	}
	bR = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[7])))
	ni = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[114])))
	nj = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[312])))
	dI = Fn1010(m, b+296, b+656, nh, ni, nj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[313]))) = dI
	if dI == 0 {
		goto a
	}
	bS = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = nk
	nl = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[7])))
	nn = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[91])))
	no = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[315])))
	dJ = Fn1010(m, b+292, b+656, nm, nn, no, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[316]))) = dJ
	if dJ == 0 {
		goto a
	}
	a3 = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = nr
	ns = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[7])))
	nt = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[22])))
	nu = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[318])))
	dK = Fn1010(m, b+288, b+656, ns, nt, nu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[319]))) = dK
	if dK == 0 {
		goto a
	}
	bT = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[7])))
	ny = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[321])))
	nz = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[122])))
	dL = Fn1010(m, b+284, b+656, nx, ny, nz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[322]))) = dL
	if dL == 0 {
		goto a
	}
	bU = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = nB
	nC = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[7])))
	nD = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[98])))
	nE = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[122])))
	dM = Fn1010(m, b+280, b+656, nC, nD, nE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[324]))) = dM
	if dM == 0 {
		goto a
	}
	a4 = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = nF
	nG = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = nG
	nH = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = nH
	nI = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[7])))
	nJ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[105])))
	nK = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[326])))
	dN = Fn1010(m, b+276, b+656, nI, nJ, nK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[327]))) = dN
	if dN == 0 {
		goto a
	}
	bV = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = nL
	nM = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = nM
	nN = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[7])))
	nO = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[329])))
	nP = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[330])))
	dO = Fn1010(m, b+272, b+656, nN, nO, nP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[331]))) = dO
	if dO == 0 {
		goto a
	}
	bW = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = nR
	nS = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[7])))
	nT = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[45])))
	nU = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[122])))
	dP = Fn1010(m, b+268, b+656, nS, nT, nU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[333]))) = dP
	if dP == 0 {
		goto a
	}
	bX = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = nV
	nW = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = nW
	nX = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[7])))
	nY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[95])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[335])))
	dQ = Fn1010(m, b+264, b+656, nX, nY, nZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[336]))) = dQ
	if dQ == 0 {
		goto a
	}
	bY = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = n0
	n1 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = n1
	n2 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[7])))
	n3 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[45])))
	n4 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[122])))
	dR = Fn1010(m, b+260, b+656, n2, n3, n4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[338]))) = dR
	if dR == 0 {
		goto a
	}
	bZ = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = n5
	n6 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = n6
	n7 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[7])))
	n8 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[95])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[340])))
	dS = Fn1010(m, b+256, b+656, n7, n8, n9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[341]))) = dS
	if dS == 0 {
		goto a
	}
	b0 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ob
	oc = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[7])))
	od = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[45])))
	oe = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[122])))
	dT = Fn1010(m, b+252, b+656, oc, od, oe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[343]))) = dT
	if dT == 0 {
		goto a
	}
	b1 = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = of
	og = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = og
	oh = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[7])))
	oi = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[80])))
	oj = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[340])))
	dU = Fn1010(m, b+248, b+656, oh, oi, oj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[345]))) = dU
	if dU == 0 {
		goto a
	}
	a5 = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ok
	ol = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ol
	om = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = om
	on = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[7])))
	oo = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[349])))
	op = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[350])))
	dV = Fn1010(m, b+244, b+656, on, oo, op, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[351]))) = dV
	if dV == 0 {
		goto a
	}
	k = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = or
	os = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = os
	ot = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = ot
	ou = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ou
	ov = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = ov
	ow = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ow
	ox = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = ox
	oy = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[7])))
	oz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[359])))
	oA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[360])))
	oB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = oB
	dW = Fn1010(m, b+240, b+656, oy, oz, oA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[362]))) = dW
	if dW == 0 {
		goto a
	}
	N = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = oC
	oD = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = oD
	oE = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = oE
	oF = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = oF
	oG = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[7])))
	oH = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[366])))
	oI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[367])))
	dX = Fn1010(m, b+236, b+656, oG, oH, oI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[368]))) = dX
	if dX == 0 {
		goto a
	}
	g = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = oJ
	oK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = oK
	oL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = oL
	oM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = oN
	oO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = oO
	oP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = oP
	oQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = oQ
	oR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = oR
	oS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = oS
	oT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = oT
	oU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = oU
	oV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = oV
	oW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = oW
	oX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = oX
	oY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	oZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[379])))
	o0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[380])))
	dY = Fn1010(m, b+232, b+656, oY, oZ, o0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[381]))) = dY
	if dY == 0 {
		goto a
	}
	l = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = o1
	o2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = o2
	o3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = o4
	o5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = o5
	o6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = o6
	o7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = o7
	o8 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = o8
	o9 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[7])))
	pa = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[385])))
	pb = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[386])))
	pc = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = pc
	dZ = Fn1010(m, b+228, b+656, o9, pa, pb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[388]))) = dZ
	if dZ == 0 {
		goto a
	}
	O = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = pd
	pe = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = pe
	pf = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = pf
	pg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = pg
	ph = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	pi = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[392])))
	pj = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[393])))
	d0 = Fn1010(m, b+224, b+656, ph, pi, pj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[394]))) = d0
	if d0 == 0 {
		goto a
	}
	P = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = pk
	pl = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = pl
	pm = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = pm
	pn = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = pn
	po = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	pp = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[396])))
	pq = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[397])))
	d1 = Fn1010(m, b+220, b+656, po, pp, pq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[398]))) = d1
	if d1 == 0 {
		goto a
	}
	Q = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = pr
	ps = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ps
	pt = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = pt
	pu = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = pu
	pv = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[7])))
	pw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[402])))
	px = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[403])))
	d2 = Fn1010(m, b+216, b+656, pv, pw, px, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[404]))) = d2
	if d2 == 0 {
		goto a
	}
	w = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = py
	pz = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = pz
	pA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = pA
	pB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = pB
	pC = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = pC
	pD = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	pE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[407])))
	pF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[408])))
	d3 = Fn1010(m, b+212, b+656, pD, pE, pF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[409]))) = d3
	if d3 == 0 {
		goto a
	}
	R = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = pG
	pH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = pH
	pI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = pI
	pJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = pJ
	pK = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[7])))
	pL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[412])))
	pM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[413])))
	d4 = Fn1010(m, b+208, b+656, pK, pL, pM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[414]))) = d4
	if d4 == 0 {
		goto a
	}
	S = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = pN
	pO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = pO
	pP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = pP
	pQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = pQ
	pR = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[7])))
	pS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[417])))
	pT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[418])))
	d5 = Fn1010(m, b+204, b+656, pR, pS, pT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[419]))) = d5
	if d5 == 0 {
		goto a
	}
	T = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = pU
	pV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = pV
	pW = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = pW
	pX = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = pX
	pY = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[7])))
	pZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[422])))
	p0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[423])))
	d6 = Fn1010(m, b+200, b+656, pY, pZ, p0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[424]))) = d6
	if d6 == 0 {
		goto a
	}
	U = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = p1
	p2 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = p2
	p3 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = p3
	p4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = p4
	p5 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[7])))
	p6 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[427])))
	p7 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[428])))
	d7 = Fn1010(m, b+196, b+656, p5, p6, p7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[429]))) = d7
	if d7 == 0 {
		goto a
	}
	V = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = p8
	p9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = p9
	qa = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = qa
	qb = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qb
	qc = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[7])))
	qd = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[432])))
	qe = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[433])))
	d8 = Fn1010(m, b+192, b+656, qc, qd, qe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[434]))) = d8
	if d8 == 0 {
		goto a
	}
	W = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = qf
	qg = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = qg
	qh = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = qh
	qi = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = qi
	qj = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[7])))
	qk = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[437])))
	ql = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[438])))
	d9 = Fn1010(m, b+188, b+656, qj, qk, ql, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[439]))) = d9
	if d9 == 0 {
		goto a
	}
	X = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = qm
	qn = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = qn
	qo = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = qo
	qp = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = qp
	qq = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[7])))
	qr = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[442])))
	qs = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[443])))
	ea = Fn1010(m, b+184, b+656, qq, qr, qs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[444]))) = ea
	if ea == 0 {
		goto a
	}
	Y = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = qt
	qu = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = qu
	qv = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = qv
	qw = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = qw
	qx = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[7])))
	qy = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[447])))
	qz = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[448])))
	eb = Fn1010(m, b+180, b+656, qx, qy, qz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[449]))) = eb
	if eb == 0 {
		goto a
	}
	p = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = qA
	qB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = qB
	qC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = qC
	qD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = qD
	qE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = qE
	qF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = qF
	qG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[7])))
	qH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[452])))
	qI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[453])))
	ec = Fn1010(m, b+176, b+656, qG, qH, qI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[454]))) = ec
	if ec == 0 {
		goto a
	}
	x = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = qJ
	qK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = qK
	qL = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = qL
	qM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = qM
	qN = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qN
	qO = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	qP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[457])))
	qQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[458])))
	ed = Fn1010(m, b+172, b+656, qO, qP, qQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[459]))) = ed
	if ed == 0 {
		goto a
	}
	Z = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = qR
	qS = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[389])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = qS
	qT = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = qT
	qU = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = qU
	qV = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[7])))
	qW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[461])))
	qX = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[462])))
	ee = Fn1010(m, b+168, b+656, qV, qW, qX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[463]))) = ee
	if ee == 0 {
		goto a
	}
	a6 = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = qY
	qZ = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = qZ
	q0 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = q0
	q1 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[7])))
	q2 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[466])))
	q3 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[467])))
	ef = Fn1010(m, b+164, b+656, q1, q2, q3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[468]))) = ef
	if ef == 0 {
		goto a
	}
	aa = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = q4
	q5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = q5
	q6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = q6
	q7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = q7
	q8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[7])))
	q9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[470])))
	ra = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[471])))
	eg = Fn1010(m, b+160, b+656, q8, q9, ra, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[472]))) = eg
	if eg == 0 {
		goto a
	}
	y = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = rb
	rc = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = rc
	rd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = rd
	re = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = re
	rf = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = rf
	rg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[7])))
	rh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[474])))
	ri = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[475])))
	eh = Fn1010(m, b+156, b+656, rg, rh, ri, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[476]))) = eh
	if eh == 0 {
		goto a
	}
	ab = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = rj
	rk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = rk
	rl = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = rl
	rm = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = rm
	rn = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[7])))
	ro = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[478])))
	rp = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[479])))
	ei = Fn1010(m, b+152, b+656, rn, ro, rp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[480]))) = ei
	if ei == 0 {
		goto a
	}
	ac = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = rq
	rr = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = rr
	rs = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = rs
	rt = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = rt
	ru = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[7])))
	rv = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[483])))
	rw = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[484])))
	ej = Fn1010(m, b+148, b+656, ru, rv, rw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[485]))) = ej
	if ej == 0 {
		goto a
	}
	ad = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = rx
	ry = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ry
	rz = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = rz
	rA = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[487])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = rA
	rB = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[7])))
	rC = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[488])))
	rD = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[489])))
	ek = Fn1010(m, b+144, b+656, rB, rC, rD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[490]))) = ek
	if ek == 0 {
		goto a
	}
	ae = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = rE
	rF = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = rF
	rG = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = rG
	rH = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = rH
	rI = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[7])))
	rJ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[492])))
	rK = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[493])))
	el = Fn1010(m, b+140, b+656, rI, rJ, rK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[494]))) = el
	if el == 0 {
		goto a
	}
	z = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = rL
	rM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[495])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = rM
	rN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = rN
	rO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = rO
	rP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = rP
	rQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[7])))
	rR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[497])))
	rS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[498])))
	em = Fn1010(m, b+136, b+656, rQ, rR, rS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[499]))) = em
	if em == 0 {
		goto a
	}
	A = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = rT
	rU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = rU
	rV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = rV
	en = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = en
	rW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = rW
	rX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	rY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[502])))
	rZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[503])))
	eo = Fn1010(m, b+132, b+656, rX, rY, rZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[504]))) = eo
	if eo == 0 {
		goto a
	}
	B = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = r0
	r1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = r1
	r2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[505])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = r2
	r3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = r3
	r4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r4
	r5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[7])))
	r6 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[507])))
	r7 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[508])))
	ep = Fn1010(m, b+128, b+656, r5, r6, r7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[509]))) = ep
	if ep == 0 {
		goto a
	}
	q = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = r8
	r9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[510])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = r9
	sa = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = sa
	sb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = sb
	sc = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = sc
	sd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[511])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = sd
	se = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7])))
	sf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[512])))
	sg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[513])))
	eq = Fn1010(m, b+124, b+656, se, sf, sg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[514]))) = eq
	if eq == 0 {
		goto a
	}
	C = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = sh
	si = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[515])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = si
	sj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = sj
	sk = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = sk
	sl = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = sl
	sm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7])))
	sn = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[517])))
	so = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[518])))
	er = Fn1010(m, b+120, b+656, sm, sn, so, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[519]))) = er
	if er == 0 {
		goto a
	}
	af = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = sp
	sq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = sq
	sr = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = sr
	ss = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[521])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ss
	st = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[7])))
	su = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[522])))
	sv = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[523])))
	es = Fn1010(m, b+116, b+656, st, su, sv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[524]))) = es
	if es == 0 {
		goto a
	}
	ag = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = sw
	sx = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[525])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = sx
	sy = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = sy
	sz = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[526])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = sz
	sA = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[7])))
	sB = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[527])))
	sC = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[528])))
	et = Fn1010(m, b+112, b+656, sA, sB, sC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[529]))) = et
	if et == 0 {
		goto a
	}
	D = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = sD
	sE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[530])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = sE
	sF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = sF
	sG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = sG
	sH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[531])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = sH
	sI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[7])))
	sJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[532])))
	sK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[533])))
	eu = Fn1010(m, b+108, b+656, sI, sJ, sK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[534]))) = eu
	if eu == 0 {
		goto a
	}
	ah = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = sL
	sM = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[535])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = sM
	sN = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = sN
	sO = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = sO
	sP = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[7])))
	sQ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[537])))
	sR = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[538])))
	ev = Fn1010(m, b+104, b+656, sP, sQ, sR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[539]))) = ev
	if ev == 0 {
		goto a
	}
	ai = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = sS
	sT = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[540])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = sT
	sU = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = sU
	sV = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[541])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = sV
	sW = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[7])))
	sX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[542])))
	sY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[543])))
	ew = Fn1010(m, b+100, b+656, sW, sX, sY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[544]))) = ew
	if ew == 0 {
		goto a
	}
	E = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = sZ
	s0 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[545])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = s0
	s1 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = s1
	s2 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[546])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = s2
	s3 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[547])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s3
	s4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[7])))
	s5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[548])))
	s6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[549])))
	ex = Fn1010(m, b+96, b+656, s4, s5, s6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[550]))) = ex
	if ex == 0 {
		goto a
	}
	F = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = s7
	s8 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = s8
	s9 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = s9
	ta = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[546])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = ta
	tb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = tb
	tc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[7])))
	td = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[553])))
	te = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[554])))
	ey = Fn1010(m, b+92, b+656, tc, td, te, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[555]))) = ey
	if ey == 0 {
		goto a
	}
	G = m.G1
	tf = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = tf
	tg = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[556])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = tg
	th = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = th
	ti = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[557])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = ti
	tj = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[558])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = tj
	tk = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[7])))
	tl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[559])))
	tm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[560])))
	ez = Fn1010(m, b+88, b+656, tk, tl, tm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[561]))) = ez
	if ez == 0 {
		goto a
	}
	aj = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = tn
	to = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = to
	tp = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = tp
	tq = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[563])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = tq
	tr = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[7])))
	ts = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[564])))
	tt = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[565])))
	eA = Fn1010(m, b+84, b+656, tr, ts, tt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[566]))) = eA
	if eA == 0 {
		goto a
	}
	ak = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = tu
	tv = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = tv
	tw = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[567])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = tw
	tx = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[568])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = tx
	ty = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[7])))
	tz = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[569])))
	tA = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[570])))
	eB = Fn1010(m, b+80, b+656, ty, tz, tA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[571]))) = eB
	if eB == 0 {
		goto a
	}
	al = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = tB
	tC = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[572])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = tC
	tD = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = tD
	tE = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[573])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = tE
	tF = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[7])))
	tG = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[574])))
	tH = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[575])))
	eC = Fn1010(m, b+76, b+656, tF, tG, tH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[576]))) = eC
	if eC == 0 {
		goto a
	}
	am = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = tI
	tJ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = tJ
	tK = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[577])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = tK
	tL = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[578])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tL
	tM = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[7])))
	tN = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[579])))
	tO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[580])))
	eD = Fn1010(m, b+72, b+656, tM, tN, tO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[581]))) = eD
	if eD == 0 {
		goto a
	}
	an = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = tP
	tQ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[582])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = tQ
	tR = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = tR
	tS = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[583])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tS
	tT = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[7])))
	tU = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[584])))
	tV = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[585])))
	eE = Fn1010(m, b+68, b+656, tT, tU, tV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[586]))) = eE
	if eE == 0 {
		goto a
	}
	ao = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = tW
	tX = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = tX
	tY = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[577])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = tY
	tZ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[587])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tZ
	t0 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[7])))
	t1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[588])))
	t2 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[589])))
	eF = Fn1010(m, b+64, b+656, t0, t1, t2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[590]))) = eF
	if eF == 0 {
		goto a
	}
	ap = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = t3
	t4 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[582])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = t4
	t5 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = t5
	t6 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[591])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t6
	t7 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[7])))
	t8 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[592])))
	t9 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[593])))
	eG = Fn1010(m, b+60, b+656, t7, t8, t9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[594]))) = eG
	if eG == 0 {
		goto a
	}
	aq = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = ua
	ub = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[595])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ub
	uc = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[557])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = uc
	ud = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[596])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ud
	ue = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[7])))
	uf = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[597])))
	ug = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[598])))
	eH = Fn1010(m, b+56, b+656, ue, uf, ug, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[599]))) = eH
	if eH == 0 {
		goto a
	}
	H = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = uh
	ui = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[600])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = ui
	uj = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = uj
	uk = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = uk
	ul = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[601])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ul
	um = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[7])))
	un = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[602])))
	uo = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[603])))
	eI = Fn1010(m, b+52, b+656, um, un, uo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[604]))) = eI
	if eI == 0 {
		goto a
	}
	i = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = up
	uq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = uq
	ur = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = ur
	us = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = us
	ut = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[605])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = ut
	uu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[606])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = uu
	uv = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[607])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = uv
	uw = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[608])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = uw
	ux = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = ux
	uy = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = uy
	uz = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[600])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = uz
	uA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[609])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uA
	uB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
	uC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[610])))
	uD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[611])))
	eJ = Fn1010(m, b+48, b+656, uB, uC, uD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[612]))) = eJ
	if eJ == 0 {
		goto a
	}
	r = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = uE
	uF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[613])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = uF
	uG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = uG
	uH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = uH
	uI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = uI
	uJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[614])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = uJ
	uK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	uL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[615])))
	uM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[616])))
	eK = Fn1010(m, b+44, b+656, uK, uL, uM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[617]))) = eK
	if eK == 0 {
		goto a
	}
	ar = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[618])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = uN
	uO = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = uO
	uP = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = uP
	uQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[619])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uQ
	uR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[7])))
	uS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[620])))
	uT = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[621])))
	eL = Fn1010(m, b+40, b+656, uR, uS, uT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[622]))) = eL
	if eL == 0 {
		goto a
	}
	as = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = uU
	uV = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[623])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = uV
	uW = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = uW
	uX = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[624])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = uX
	uY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[7])))
	uZ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[625])))
	u0 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[626])))
	eM = Fn1010(m, b+36, b+656, uY, uZ, u0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[627]))) = eM
	if eM == 0 {
		goto a
	}
	at = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = u1
	u2 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[628])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = u2
	u3 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = u3
	u4 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[629])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u4
	u5 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[7])))
	u6 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[630])))
	u7 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[631])))
	eN = Fn1010(m, b+32, b+656, u5, u6, u7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[632]))) = eN
	if eN == 0 {
		goto a
	}
	au = m.G1
	u8 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = u8
	u9 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[633])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = u9
	va = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = va
	vb = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[634])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = vb
	vc = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[7])))
	vd = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[635])))
	ve = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[636])))
	eO = Fn1010(m, b+28, b+656, vc, vd, ve, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[637]))) = eO
	if eO == 0 {
		goto a
	}
	a7 = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[638])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = vf
	vg = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[639])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = vg
	vh = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = vh
	vi = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[7])))
	vj = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[641])))
	vk = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[642])))
	eP = Fn1010(m, b+24, b+656, vi, vj, vk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[643]))) = eP
	if eP == 0 {
		goto a
	}
	s = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[644])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = vl
	vm = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = vm
	vn = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[645])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = vn
	vo = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[646])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = vo
	vp = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[638])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = vp
	vq = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[647])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = vq
	vr = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
	vs = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[648])))
	vt = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[649])))
	eQ = Fn1010(m, b+20, b+656, vr, vs, vt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[650]))) = eQ
	if eQ == 0 {
		goto a
	}
	j = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[644])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = vu
	vv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[638])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = vv
	vw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[645])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = vw
	vx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[646])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = vx
	vy = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = vy
	vz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = vz
	vA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[651])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = vA
	vB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[652])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = vB
	vC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[653])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = vC
	vD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[654])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = vD
	eR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = eR
	vE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[655])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = vE
	vF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	vG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[656])))
	vH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[657])))
	eS = Fn1010(m, b+16, b+656, vF, vG, vH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[658]))) = eS
	if eS == 0 {
		goto a
	}
	e = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[644])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = vI
	vJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[638])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = vJ
	vK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[645])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = vK
	vL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[646])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = vL
	vM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = vM
	vN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[659])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = vN
	vO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[660])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = vO
	vP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[661])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = vP
	vQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[662])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = vQ
	vR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[663])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = vR
	vS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[664])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = vS
	vT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = vT
	vU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[651])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = vU
	vV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[652])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = vV
	vW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = vW
	vX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[665])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = vX
	wL = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[653])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = wL
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+736)) = b3
	eT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[666])))
	*(*int32)(unsafe.Add(a, uint32(b)+744)) = eT
	*(*int32)(unsafe.Add(a, uint32(b)+740)) = eT
	vY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	vZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[667])))
	v0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[668])))
	v1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[669])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v1
	eU = Fn1010(m, b+12, b+656, vY, vZ, v0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[670]))) = eU
	if eU == 0 {
		goto a
	}
	d = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[671])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = v2
	v3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[638])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = v3
	v4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[645])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = v4
	v5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[660])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = v5
	v6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[672])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = v6
	v7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = v7
	v8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[659])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = v8
	v9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[673])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = v9
	wa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[674])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = wa
	wb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[675])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = wb
	wc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[676])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = wc
	wd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[677])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = wd
	we = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[678])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = we
	wf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[679])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = wf
	wg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[680])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = wg
	wh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[681])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = wh
	wi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[653])))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = wi
	wj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(b)+724)) = wj
	wk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[683])))
	*(*int32)(unsafe.Add(a, uint32(b)+728)) = wk
	wl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[684])))
	*(*int32)(unsafe.Add(a, uint32(b)+732)) = wl
	wm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[685])))
	wn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[686])))
	wo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	wp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[687])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = wp
	eV = Fn1010(m, b+8, b+656, wo, wn, wm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[688]))) = eV
	if eV == 0 {
		goto a
	}
	f = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[651])))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = wq
	wr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[638])))
	*(*int32)(unsafe.Add(a, uint32(b)+660)) = wr
	ws = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[645])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = ws
	wt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[646])))
	*(*int32)(unsafe.Add(a, uint32(b)+668)) = wt
	wu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+672)) = wu
	wv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = wv
	ww = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+680)) = ww
	wx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[689])))
	*(*int32)(unsafe.Add(a, uint32(b)+684)) = wx
	wy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[690])))
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = wy
	wz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[691])))
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = wz
	wA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[652])))
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = wA
	wB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[595])))
	*(*int32)(unsafe.Add(a, uint32(b)+700)) = wB
	wC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[692])))
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = wC
	wD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[679])))
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = wD
	wE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[693])))
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = wE
	wF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[694])))
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = wF
	wG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[695])))
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = wG
	wH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	wI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[696])))
	wJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[697])))
	wK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[698])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = wK
	eW = Fn1010(m, b+4, b+656, wH, wI, wJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[699]))) = eW
	if eW == 0 {
		goto a
	}
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eX {
		b2 = 0
		goto b
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eY
	b4 = 0
	if eY == b4 {
		e1 = b4
		goto c
	}
	b2 = b4
b:
	m.G0 = b + 752
	return b2
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b2 = e1
	goto b
a:
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eZ {
		b2 = b6
		goto b
	}
	b5 = -1
	e0 = eZ + b5
	*(*int32)(unsafe.Add(a, uint32(c))) = e0
	if e0 != 0 {
		b2 = b5
		goto b
	}
	e1 = b5
	goto c
}
func Fn1328(m *base.Module, l0 int32) int32 {
	a := m.M
	var fS, pn, b, fT, fU, po, ea, pp, bH, fV, fW, pq, pr, ps, fX, eb int32
	var aC, pt, pu, cU, ec, fY, fZ, f0, f1, f2, bI, bq, f3, f4, e, f5 int32
	var f6, f7, f8, f9, ed, bJ, ah, ee, pv, pw, px, ef, ga, c, E, d int32
	var py, pz, pA, pB, gb, gc, gd, cV, r, br, ge, pC, gf, pD, pE, pF int32
	var pG, bK, eg, gg, gh, pH, gi, pI, pJ, pK, pL, pM, gj, pN, gk, pO int32
	var bL, gl, pP, gm, bM, gn, gp, bN, bs, gq, pQ, eh, pR, bO, gr, gs int32
	var pS, pT, pU, gt, ei, bP, gu, gv, gw, gx, gy, gz, V, s, gA, gB int32
	var pV, gC, pW, pX, pY, pZ, bQ, ej, gD, gE, p0, gF, p1, p2, p3, p4 int32
	var p5, gG, p6, gH, p7, bR, gI, p8, gJ, bS, gK, gL, gM, p9, gN, qa int32
	var gO, qb, qc, x, a1, gP, qd, ek, qe, bT, gQ, gR, qf, qg, qh, gS int32
	var ai, qi, gT, qj, gU, qk, ql, W, gV, gW, qm, qn, cW, el, gX, gY int32
	var gZ, g0, g1, bU, bt, g2, qo, qp, X, g3, g4, g5, g6, em, qq, qr int32
	var g7, cX, g8, qs, g9, qt, qu, qv, en, cY, ha, hb, hc, hd, he, hf int32
	var hg, qw, eo, qx, bV, hh, hi, qy, qz, qA, hj, ep, F, t, hk, hl int32
	var qB, hm, qC, qD, qE, qF, bW, eq, hn, ho, qG, hp, qH, qI, qJ, qK int32
	var qL, hq, qM, hr, qN, bX, hs, qO, ht, bY, hu, hv, hw, hx, hy, qP int32
	var er, qQ, cZ, hz, hA, qR, qS, qT, hB, hC, hD, hE, hF, aD, c0, qU int32
	var hG, qV, hH, qW, qX, G, hI, hJ, qY, bZ, qZ, q0, es, q1, q2, q3 int32
	var aj, q4, q5, q6, q7, q8, et, hK, hL, hM, q9, b0, hN, hO, ra, hP int32
	var rb, hQ, rc, rd, y, a2, hR, re, eu, rf, b1, hS, hT, rg, rh, ri int32
	var hU, ak, rj, hV, rk, hW, rl, rm, Y, hX, hY, hZ, rn, ro, c1, ev int32
	var h0, h1, h2, h3, bu, b2, h4, h5, rp, rq, Z, h6, h7, h8, h9, ew int32
	var rr, rs, ia, c2, ib, rt, ic, ru, rv, rw, ex, c3, id, ie, ig, ih int32
	var ii, ij, aE, rx, ey, a3, ry, ik, ez, il, eA, im, rz, a4, z, H int32
	var in, io, rA, eB, rB, b3, ip, iq, rC, rD, rE, eC, eD, eE, aF, rF int32
	var rG, c4, c5, ir, is, it, iu, b4, iv, bv, iw, v, ix, iy, iz, iA int32
	var c6, iB, rH, rI, iC, iD, c7, iE, rJ, iF, eF, iG, iH, b5, rK, rL int32
	var rM, rN, eG, iI, iJ, rO, rP, rQ, eH, b6, iK, eI, iL, eJ, iM, iN int32
	var iO, I, iP, iQ, eK, rR, eL, al, iR, iS, iT, iU, iV, rS, iW, iX int32
	var rT, rU, rV, rW, rX, iY, iZ, a5, i0, i1, c8, i2, i3, i4, i5, i6 int32
	var i7, i8, eM, i9, ja, eN, jb, jc, jd, c9, rY, rZ, aG, da, r0, je int32
	var r1, jf, r2, r3, R, jg, jh, r4, db, ji, eO, r5, r6, b7, jj, r7 int32
	var r8, jk, r9, sa, sb, sc, sd, se, bw, b8, jl, jm, eP, eQ, jn, jo int32
	var dc, a6, dd, de, sf, sg, eR, jp, jq, jr, js, jt, b9, eS, ju, jv int32
	var ca, aH, df, sh, jw, si, jx, sj, sk, A, jy, jz, sl, cb, sm, sn int32
	var eT, so, sp, sq, am, sr, ss, st, su, sv, eU, jA, jB, jC, sw, cc int32
	var jD, jE, bx, dg, aI, sx, jF, sy, jG, sz, sA, J, jH, jI, sB, cd int32
	var sC, sD, eV, sE, sF, sG, an, sH, sI, sJ, sK, sL, eW, jJ, jK, jL int32
	var sM, ce, jM, jN, eX, jO, dh, aJ, di, sN, jP, sO, jQ, sP, sQ, B int32
	var jR, jS, sR, cf, sS, sT, eY, sU, sV, sW, ao, sX, sY, sZ, s0, s1 int32
	var eZ, jT, jU, jV, s2, cg, jW, jX, s3, jY, s4, jZ, s5, s6, o, a7 int32
	var j0, j1, s7, e0, s8, ch, j2, j3, s9, ta, tb, j4, e1, a8, tc, j5 int32
	var td, j6, te, tf, ap, j7, j8, j9, tg, th, by, ci, ka, kb, e2, e3 int32
	var kc, kd, dj, a9, dk, dl, ti, tj, tk, dm, ke, kf, kg, kh, ki, aq int32
	var tl, tm, kj, dn, kk, tn, kl, to, tp, tq, e4, do, km, kn, ko, kp int32
	var kq, kr, aK, e5, dp, tr, ks, ts, kt, tt, tu, C, ku, kv, tv, cj int32
	var tw, tx, e6, ty, tz, tA, ar, tB, tC, tD, tE, tF, e7, kw, kx, ky int32
	var tG, ck, kz, kA, dq, dr, aL, tH, kB, tI, kC, tJ, tK, K, kD, kE int32
	var tL, cl, tM, tN, e8, tO, tP, tQ, as, tR, tS, tT, tU, tV, e9, kF int32
	var kG, kH, tW, cm, kI, kJ, cn, kK, aM, ds, tX, kL, tY, kM, tZ, t0 int32
	var D, kN, kO, t1, co, t2, t3, fa, t4, t5, t6, at, t7, t8, t9, ua int32
	var ub, fb, kP, kQ, kR, uc, cp, kS, kT, ud, kU, ue, kV, uf, ug, p int32
	var dt, ba, kW, uh, fc, ui, cq, kX, kY, uj, uk, ul, kZ, fd, bb, um int32
	var k0, un, k1, uo, up, aa, k2, k3, k4, uq, ur, bz, cr, k5, k6, fe int32
	var ff, k7, k8, aN, du, bc, dv, us, ut, ab, k9, la, lb, lc, fg, uu int32
	var uv, ld, dw, le, uw, lf, ux, uy, uz, fh, dx, lg, lh, li, lj, lk int32
	var ll, uA, lm, uB, ln, uC, uD, S, lo, uE, uF, uG, uH, lp, lq, lr int32
	var ls, lt, fi, lu, lv, lw, uI, lx, uJ, uK, ly, lz, dy, lA, lB, uL int32
	var fj, lC, bA, bB, T, U, dz, lD, lE, lF, lG, lH, lI, dA, lJ, lK int32
	var aO, fk, lL, bC, lM, bD, lN, au, q, lO, uM, fl, uN, cs, lP, lQ int32
	var uO, uP, uQ, lR, av, uR, lS, uS, lT, uT, uU, u, lU, lV, uV, uW int32
	var uX, uY, lW, uZ, lX, fm, lY, fn, fo, lZ, l1, fp, l2, u0, ct, l3 int32
	var fq, fr, l4, u1, l5, fs, bE, u2, u3, u4, dB, ft, l6, fu, l7, u5 int32
	var l8, fv, l9, u6, ma, cu, fw, u7, dC, mb, mc, u8, u9, dD, md, me int32
	var mf, mg, mh, mi, dE, mj, cv, fx, bd, mk, va, fy, vb, cw, ml, mm int32
	var vc, vd, ve, mn, be, mo, mp, mq, mr, ms, mt, vf, vg, vh, vi, cx int32
	var mu, vj, fz, vk, cy, mv, mw, vl, vm, vn, mx, aw, vo, vp, fA, fB int32
	var my, mz, mA, mB, mC, cz, bF, mD, n, mE, mF, mG, mH, dF, aP, mI int32
	var vq, vr, mJ, mK, dG, mL, vs, mM, fC, mN, mO, cA, vt, vu, vv, vw int32
	var fD, mP, mQ, vx, vy, vz, dH, mR, fE, mS, mT, mU, fF, cB, cC, mV int32
	var mW, L, cD, cE, cF, mX, mY, mZ, vA, fG, aQ, cG, m0, vB, vC, m1 int32
	var m2, m3, m4, m5, aR, aS, m6, m7, m8, m9, dI, na, nb, nc, dJ, nd int32
	var ne, nf, dK, ng, nh, ni, dL, nj, nk, nl, nm, nn, no, np, nq, nr int32
	var ns, cH, cI, cJ, ax, bf, w, vD, vE, nt, dM, nu, vF, nv, vG, vH int32
	var vI, nw, dN, nx, ny, nz, nA, nB, nC, vJ, nD, nE, vK, vL, vM, nF int32
	var nG, nH, nI, nJ, bg, bh, bi, nK, aT, aU, aV, aW, aX, nL, dO, nM int32
	var nN, nO, nP, nQ, nR, dP, dQ, cK, bj, vN, vO, vP, dR, dS, nS, nT int32
	var nU, nV, nW, bG, cL, nX, vQ, vR, ac, nY, nZ, n0, n1, n2, n3, bk int32
	var vS, vT, n4, dT, n5, vU, n6, vV, vW, vX, fH, dU, n7, n8, n9, oa int32
	var ob, oc, od, oe, vY, vZ, v0, v1, v2, of, v3, v4, dV, og, oh, v5 int32
	var oi, v6, oj, v7, v8, fI, ok, v9, fJ, wa, cM, ol, om, wb, wc, wd int32
	var on, fK, bl, we, oo, wf, op, wg, wh, ay, oq, or, os, wi, wj, cN int32
	var cO, ot, ou, fL, fM, ov, ow, aY, bm, dW, dX, wk, wl, wm, ox, oy int32
	var oz, oA, az, ad, wn, wo, oB, dY, oC, wp, oD, wq, wr, ws, fN, dZ int32
	var oE, oF, oG, oH, oI, oJ, oK, bn, fO, aA, wt, wu, oL, d0, oM, wv int32
	var oN, ww, wx, wy, fP, d1, oO, oP, oQ, oR, oS, oT, oU, oV, wz, wA int32
	var wB, wC, wD, oW, wE, wF, fQ, oX, oY, oZ, aZ, a0, j, k, l, o0 int32
	var f, g, h, i, cP, cQ, cR, cS, cT, o1, ae, af, N, O, aB, P int32
	var Q, ag, d2, o2, o3, o4, o5, d3, o6, o7, o8, o9, d4, pa, pb, pc int32
	var pd, pe, pf, pg, fR, d5, d6, d7, d8, ph, pi, bo, d9, bp, pj, pk int32
	var pl, pm int32
	_, _, _, _, _, _, _, _, _, _ = rN, rQ, rV, sc, u9, vw, vz, vM, v2, wD
	fS = 0
	pn = m.G0
	b = pn - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fS
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fT {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fT + 1
cW:
	fU = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[700])))
	ea = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[701])))
	pp = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, po, ea, pp)
	a = m.M
	if bH == 0 {
		goto cX
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fV {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fV + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bH
	aC = bH
cZ:
	pt = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	pu = m.G32
	if pt == pu {
		goto c0
	}
	f2 = b + 140
	bI = aC
	bq = 0
	f3 = -2147483648
c1:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f4
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bq
	e = Fn1001(m, bI, f2, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	if bq == f4 {
		goto U
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f5 {
		goto U
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = f6
	if f6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
U:
	f7 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < f7 {
		goto aR
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = f8
	if f8 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aR:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f9
	if e != 0 {
		goto c2
	}
	ed = f9
aS:
	bJ = 0
	ae = l0
	af = bJ
	N = bJ
	O = ed
	aB = 1532
	P = bJ
	Q = bJ
	ag = bJ
c:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if d2 == 0 {
		goto V
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < o2 {
		goto V
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = o3
	if o3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
V:
	if Q == 0 {
		goto W
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < o4 {
		goto W
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = o5
	if o5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
W:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if d3 == 0 {
		goto X
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < o6 {
		goto X
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = o7
	if o7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
X:
	if N == 0 {
		goto Y
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < o8 {
		goto Y
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = o9
	if o9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Y:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if d4 == 0 {
		goto Z
	}
	pa = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < pa {
		goto Z
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = pb
	if pb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
Z:
	if P == 0 {
		goto aa
	}
	pc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < pc {
		goto aa
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = pd
	if pd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	if O == 0 {
		goto ab
	}
	pe = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < pe {
		goto ab
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = pf
	if pf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ab:
	pg = m.G1
	Fn1009(m, pg+7989, aB, pg+2354)
	a = m.M
	fR = 0
	if af == fR {
		bo = ae
		d9 = fR
		bp = ag
		goto ac
	}
	d5 = ae
	d6 = af
	d7 = fR
	d8 = ag
c3:
	ph = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < ph {
		bo = d5
		d9 = d7
		bp = d8
		goto ac
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = pi
	if pi != 0 {
		bo = d5
		d9 = d7
		bp = d8
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	bo = d5
	d9 = d7
	bp = d8
ac:
	if bp == 0 {
		goto ad
	}
	pj = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < pj {
		goto ad
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = pk
	if pk != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ad:
	if bo == 0 {
		goto ae
	}
	pl = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < pl {
		goto ae
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = pm
	if pm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ae:
	m.G0 = b + 160
	return d9
c2:
	ah = b + 140
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ee
	pv = m.G5
	pw = m.G34
	px = m.G33
	ef = base.B2i32(e == px)
	ga = ef | (base.B2i32(e == pw) | base.B2i32(e == pv))
	c = l0
	E = ee
	d = ee
f:
	py = m.G33
	if c == py {
		goto aT
	}
	pz = m.G34
	if c == pz {
		goto aT
	}
	pA = m.G5
	if c != pA {
		goto c4
	}
aT:
	pB = m.G33
	gd = base.B2i32(c == pB)
c5:
	if gd == 0 {
		goto aU
	}
	cV = 0
	r = Fn1176(m, c, cV, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = r
	br = 1534
	if r == cV {
		f = c
		g = cV
		h = br
		i = d
		goto a
	}
	ge = 1
	pC = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[702])))
	if r == gf {
		bM = ge
		goto r
	}
	pD = m.G5
	if r != pD {
		goto c6
	}
	bM = 0
r:
	gn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gn {
		goto aV
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gp
	if gp != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if bM != 0 {
		goto c7
	}
	bN = 0
	bs = Fn1176(m, c, bN, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bs
	if bs == bN {
		f = c
		g = bN
		h = br
		i = d
		goto a
	}
	gq = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[700])))
	eh = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[703])))
	pR = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	bO = m.Env.X_PyDict_GetItem_KnownHash(m, pQ, eh, pR)
	a = m.M
	if bO == 0 {
		goto c8
	}
	gr = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gr {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = gr + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bO
	bP = bO
da:
	gu = 0
	gv = m.Env.PySequence_Contains(m, bP, bs)
	a = m.M
	if gv < gu {
		f = c
		g = gu
		h = br
		i = d
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gw {
		goto aW
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gx
	if gx != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gy = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gy {
		goto aX
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gz
	if gz != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if gv != 0 {
		goto aU
	}
c7:
	V = 0
	s = Fn1176(m, c, V, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	gA = 1535
	if s == V {
		f = c
		g = V
		h = gA
		i = d
		goto a
	}
	gB = 1
	pV = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[704])))
	if s == gC {
		bS = gB
		goto s
	}
	pW = m.G5
	if s != pW {
		goto db
	}
	bS = 0
s:
	gK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gK {
		goto aY
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gL
	if gL != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aY:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gM
	if bS == gM {
		goto dc
	}
	if E == 0 {
		goto af
	}
	p9 = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[375])))
	qa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(qa)+72))
	if gO == 0 {
		goto dd
	}
	qb = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, e, gN)
	a = m.M
	x = qb
de:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = x
	a1 = 1537
	if x == 0 {
		f = c
		g = V
		h = a1
		i = d
		goto a
	}
	gP = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[700])))
	ek = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[705])))
	qe = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	bT = m.Env.X_PyDict_GetItem_KnownHash(m, qd, ek, qe)
	a = m.M
	if bT == 0 {
		goto df
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gQ {
		ai = bT
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = gQ + 1
	ai = bT
aZ:
	qi = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[706])))
	qj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(qj)+72))
	if gU == 0 {
		goto dg
	}
	qk = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, ai, gT)
	a = m.M
	W = qk
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = W
	if W == 0 {
		j = ai
		k = V
		l = a1
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gV {
		goto a0
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gW
	if gW != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a0:
	qm = *(*int32)(unsafe.Add(a, uint32(W)+4))
	qn = m.G32
	if qm == qn {
		goto di
	}
	g1 = -2147483647
	bU = W
	bt = 0
	g2 = ah
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bt
	qo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[707])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qp
	X = Fn1001(m, bU, g2, g1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = X
	if bt == 0 {
		goto ag
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < g3 {
		goto ag
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = g4
	if g4 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ag:
	g5 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < g5 {
		goto a1
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = g6
	if g6 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
a1:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = em
	if X == em {
		aZ = a1
		a0 = em
		goto d
	}
	qq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	qr = m.G22
	if qq != qr {
		goto dk
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if g7 <= cX {
		goto a2
	}
	if cX <= g7>>1 {
		goto a2
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g8 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = g8 + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cX + 1
	qs = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(qs+cX<<2))) = X
t:
	hc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hc {
		goto a3
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hd
	if hd != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	he = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < he {
		goto af
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hf
	if hf != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
af:
	hg = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[700])))
	eo = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[708])))
	qx = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, qw, eo, qx)
	a = m.M
	if bV == 0 {
		goto dm
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hh {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = hh + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bV
	aA = bV
do:
	wt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	wu = m.G22
	if wt != wu {
		goto dp
	}
	oL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if oL <= d0 {
		goto a4
	}
	if d0 <= oL>>1 {
		goto a4
	}
	oM = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < oM {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = oM + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d0 + 1
	wv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(wv+d0<<2))) = aA
u:
	oQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < oQ {
		goto a5
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = oR
	if oR != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
a5:
	oS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = oS
	oT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+56))
	if oU == oS {
		goto dr
	}
	oV = *(*int32)(unsafe.Add(a, uint32(oU)+4))
	if oV != 0 {
		goto ds
	}
dr:
	wz = *(*int32)(unsafe.Add(a, uint32(oT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = wz
	wA = m.G1
	wB = m.G26
	wC = *(*int32)(unsafe.Add(a, uint32(wB)))
	wD = m.Env.PyErr_Format(m, wC, wA+62991, b+128)
	a = m.M
	oW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = oW
	f = c
	g = oW
	h = 1541
	i = d
a:
	cP = f
	cQ = g
	cR = h
	cS = 0
	cT = i
v:
	o1 = 0
	ae = cP
	af = e
	N = o1
	O = cQ
	aB = cR
	P = cS
	Q = o1
	ag = cT
	goto c
cX:
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto a6
	}
	pq = m.G8
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = m.Env.PyErr_GivenExceptionMatches(m, fW, pr)
	a = m.M
	if ps != 0 {
		goto dt
	}
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fX
	ed = fX
	goto aS
a6:
	eb = Fn1012(m, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eb
	if eb != 0 {
		aC = eb
		goto cZ
	}
	ed = 0
	goto aS
dt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a6
c0:
	cU = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < fY {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = fY + 1
du:
	fZ = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < fZ {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fZ + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cU
	f0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < f0 {
		goto a7
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = f1
	if f1 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a7:
	f2 = b + 136
	bI = cU
	bq = ec
	f3 = 1
	goto c1
b:
	o0 = 0
	ae = c
	af = e
	N = j
	O = k
	aB = l
	P = o0
	Q = o0
	ag = d
	goto c
d:
	cP = c
	cQ = 0
	cR = aZ
	cS = a0
	cT = d
	goto v
dw:
	cP = c
	cQ = 0
	cR = 1539
	cS = oZ
	cT = d
	goto v
c4:
	gb = 0
	gc = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if gb <= gc {
		gd = gc
		goto c5
	}
	f = c
	g = gb
	h = 1534
	i = d
	goto a
a8:
	dP = 0
	dQ = 1544
	cK = Fn1176(m, c, dP, dP)
	a = m.M
	if cK == dP {
		f = c
		g = dP
		h = dQ
		i = d
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	vN = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	vO = m.G32
	if vN == vO {
		goto dx
	}
	vP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	nW = -2147483646
	bG = vP
	cL = bj
	nX = ah
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bG
	vQ = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[709])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = vR
	ac = Fn1001(m, cL, nX, nW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ac
	if bG == 0 {
		goto ah
	}
	nY = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < nY {
		goto ah
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = nZ
	if nZ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	n0 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < n0 {
		goto a9
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = n1
	if n1 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
a9:
	n2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < n2 {
		goto ba
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = n3
	if n3 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
ba:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bk
	if ac == bk {
		f = c
		g = bk
		h = dQ
		i = d
		goto a
	}
	vS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	vT = m.G22
	if vS != vT {
		goto dz
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n4 <= dT {
		goto bb
	}
	if dT <= n4>>1 {
		goto bb
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < n5 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = n5 + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dT + 1
	vU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(vU+dT<<2))) = ac
w:
	n9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < n9 {
		goto bc
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = oa
	if oa != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bc:
	ob = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ob
	oc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	od = *(*int32)(unsafe.Add(a, uint32(oc)+56))
	if od == ob {
		goto dB
	}
	oe = *(*int32)(unsafe.Add(a, uint32(od)+4))
	if oe != 0 {
		goto dC
	}
dB:
	vY = *(*int32)(unsafe.Add(a, uint32(oc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = vY
	vZ = m.G1
	v0 = m.G26
	v1 = *(*int32)(unsafe.Add(a, uint32(v0)))
	v2 = m.Env.PyErr_Format(m, v1, vZ+62991, b+112)
	a = m.M
	of = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = of
	f = c
	g = of
	h = 1546
	i = d
	goto a
l:
	nL = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	dO = *(*int32)(unsafe.Add(a, uint32(nL)))
	*(*int32)(unsafe.Add(a, uint32(nL))) = a4
	if dO == 0 {
		goto ai
	}
	nM = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < nM {
		goto ai
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = nN
	if nN != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
ai:
	if z == 0 {
		goto aj
	}
	nO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < nO {
		goto aj
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = nP
	if nP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aj:
	if H == 0 {
		ae = c
		af = e
		N = aT
		O = aU
		aB = aV
		P = aW
		Q = aX
		ag = d
		goto c
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < nQ {
		ae = c
		af = e
		N = aT
		O = aU
		aB = aV
		P = aW
		Q = aX
		ag = d
		goto c
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = nR
	if nR != 0 {
		ae = c
		af = e
		N = aT
		O = aU
		aB = aV
		P = aW
		Q = aX
		ag = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ae = c
	af = e
	N = aT
	O = aU
	aB = aV
	P = aW
	Q = aX
	ag = d
	goto c
g:
	nK = 0
	aT = nK
	aU = bg
	aV = bh
	aW = bi
	aX = nK
	goto l
bd:
	nJ = 0
	bg = nJ
	bh = 1557
	bi = nJ
	goto g
be:
	bg = nH
	bh = nI
	bi = 0
	goto g
bf:
	nG = 0
	aT = nG
	aU = cv
	aV = fx
	aW = nG
	aX = bd
	goto l
bg:
	nF = 0
	bg = nF
	bh = 1560
	bi = nF
	goto g
bh:
	nA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < nA {
		goto bi
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = nB
	if nB != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bi:
	nC = 0
	vJ = Fn1263(m)
	a = m.M
	if vJ != 0 {
		bg = nC
		bh = aP
		bi = aQ
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nz
	nD = m.G1
	if aQ != 0 {
		goto dD
	}
	nE = 26280
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nD + nE
	vK = m.G39
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	vM = m.Env.PyErr_Format(m, vL, nD+49410, b+48)
	a = m.M
	bg = nC
	bh = aP
	bi = aQ
	goto g
ak:
	vD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	vE = m.G22
	if vD != vE {
		goto dF
	}
	nt = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if nt <= dM {
		goto bj
	}
	if dM <= nt>>1 {
		goto bj
	}
	nu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < nu {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = nu + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dM + 1
	vF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(vF+dM<<2))) = w
	c = ax
	E = bf
	d = w
	goto f
m:
	ax = cJ
	bf = cH
	w = cI
	goto ak
bk:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	cH = nq
	cI = nr
	cJ = ns
	goto m
e:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dz == 0 {
		goto al
	}
	lD = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < lD {
		goto al
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = lE
	if lE != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
al:
	if U == 0 {
		goto am
	}
	lF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lF {
		goto am
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = lG
	if lG != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	if T == 0 {
		goto an
	}
	lH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < lH {
		goto an
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = lI
	if lI != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dA == 0 {
		goto ao
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < lJ {
		goto ao
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = lK
	if lK != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+88)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fk
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aO
	if aO != 0 {
		goto dH
	}
	lL = 0
	au = lL
	q = lL
ap:
	lO = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[700])))
	fl = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[705])))
	uN = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	cs = m.Env.X_PyDict_GetItem_KnownHash(m, uM, fl, uN)
	a = m.M
	if cs == 0 {
		goto dI
	}
	lP = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < lP {
		av = cs
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = lP + 1
	av = cs
bl:
	uR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[710])))
	uS = *(*int32)(unsafe.Add(a, uint32(av)+4))
	lT = *(*int32)(unsafe.Add(a, uint32(uS)+72))
	if lT == 0 {
		goto dJ
	}
	uT = m.T0[lT].(func(*base.Module, int32, int32) int32)(m, av, lS)
	a = m.M
	u = uT
dK:
	if u != 0 {
		goto dL
	}
	cD = av
	cE = 0
	cF = 1557
x:
	mX = 0
	aT = cD
	aU = cE
	aV = cF
	aW = mX
	aX = mX
	goto l
aU:
	if ga != 0 {
		jd = ef
		goto bm
	}
	jb = 0
	jc = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if jb <= jc {
		jd = jc
		goto bm
	}
	f = c
	g = jb
	h = 1562
	i = d
	goto a
c6:
	pE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	pF = m.G15
	if pE != pF {
		goto dM
	}
	pG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if pG != 1 {
		goto dN
	}
	bK = *(*int32)(unsafe.Add(a, uint32(r)+16))
	eg = bK & 32
	gg = int32(uint32(bK)>>2) & 7
	if gg == 1 {
		goto dO
	}
	if gg != 2 {
		goto dP
	}
	if eg == 0 {
		goto dQ
	}
	if bK&64 != 0 {
		goto dR
	}
	gh = 28
dS:
	pH = int32(*(*uint16)(unsafe.Add(a, uint32(r+gh))))
	bL = pH
y:
	if bL == 92 {
		bM = ge
		goto r
	}
dN:
	bM = 0
	goto r
dM:
	gl = 0
	pP = m.Env.PyObject_RichCompare(m, r, gf, int32(2))
	a = m.M
	gm = Fn1191(m, pP)
	a = m.M
	if gm < gl {
		f = c
		g = gl
		h = br
		i = d
		goto a
	}
	bM = gm
	goto r
dP:
	if eg == 0 {
		goto dT
	}
	if bK&64 != 0 {
		goto dU
	}
	gj = 28
dV:
	gk = r + gj
dW:
	pO = *(*int32)(unsafe.Add(a, uint32(gk)))
	bL = pO
	goto y
dQ:
	pL = *(*int32)(unsafe.Add(a, uint32(r)+28))
	pM = int32(*(*uint16)(unsafe.Add(a, uint32(pL))))
	bL = pM
	goto y
dO:
	if eg == 0 {
		goto dX
	}
	if bK&64 != 0 {
		goto dY
	}
	gi = 28
dZ:
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(r+gi))))
	bL = pI
	goto y
dR:
	gh = 20
	goto dS
dX:
	pJ = *(*int32)(unsafe.Add(a, uint32(r)+28))
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(pJ))))
	bL = pK
	goto y
dY:
	gi = 20
	goto dZ
dT:
	pN = *(*int32)(unsafe.Add(a, uint32(r)+28))
	gk = pN
	goto dW
dU:
	gj = 20
	goto dV
c8:
	gs = m.Env.PyErr_Occurred(m)
	a = m.M
	if gs == 0 {
		goto bn
	}
	pS = m.G8
	pT = *(*int32)(unsafe.Add(a, uint32(pS)))
	pU = m.Env.PyErr_GivenExceptionMatches(m, gs, pT)
	a = m.M
	if pU != 0 {
		goto d0
	}
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gt
	f = c
	g = gt
	h = br
	i = d
	goto a
bn:
	ei = Fn1012(m, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ei
	if ei == 0 {
		f = c
		g = bN
		h = br
		i = d
		goto a
	}
	bP = ei
	goto da
d0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bn
db:
	pX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	pY = m.G15
	if pX != pY {
		goto d1
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if pZ != 1 {
		goto d2
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ej = bQ & 32
	gD = int32(uint32(bQ)>>2) & 7
	if gD == 1 {
		goto d3
	}
	if gD != 2 {
		goto d4
	}
	if ej == 0 {
		goto d5
	}
	if bQ&64 != 0 {
		goto d6
	}
	gE = 28
d7:
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(s+gE))))
	bR = p0
z:
	if bR == 46 {
		bS = gB
		goto s
	}
d2:
	bS = 0
	goto s
d1:
	gI = 0
	p8 = m.Env.PyObject_RichCompare(m, s, gC, int32(2))
	a = m.M
	gJ = Fn1191(m, p8)
	a = m.M
	if gJ < gI {
		aZ = gA
		a0 = gI
		goto d
	}
	bS = gJ
	goto s
d4:
	if ej == 0 {
		goto d8
	}
	if bQ&64 != 0 {
		goto d9
	}
	gG = 28
ea:
	gH = s + gG
eb:
	p7 = *(*int32)(unsafe.Add(a, uint32(gH)))
	bR = p7
	goto z
d5:
	p4 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	p5 = int32(*(*uint16)(unsafe.Add(a, uint32(p4))))
	bR = p5
	goto z
d3:
	if ej == 0 {
		goto ec
	}
	if bQ&64 != 0 {
		goto ed
	}
	gF = 28
ee:
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(s+gF))))
	bR = p1
	goto z
d6:
	gE = 20
	goto d7
ec:
	p2 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(p2))))
	bR = p3
	goto z
ed:
	gF = 20
	goto ee
d8:
	p6 = *(*int32)(unsafe.Add(a, uint32(s)+28))
	gH = p6
	goto eb
d9:
	gG = 20
	goto ea
dc:
	F = 0
	t = Fn1176(m, c, F, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = t
	hk = 1543
	if t == F {
		f = c
		g = F
		h = hk
		i = d
		goto a
	}
	hl = 1
	qB = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[702])))
	if t == hm {
		bY = hl
		goto A
	}
	qC = m.G5
	if t != qC {
		goto ef
	}
	bY = 0
A:
	hu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hu {
		goto bo
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hv
	if hv != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bo:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hw
	if bY == hw {
		goto eg
	}
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hx
	hy = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[700])))
	er = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[711])))
	qQ = *(*int32)(unsafe.Add(a, uint32(er)+12))
	cZ = m.Env.X_PyDict_GetItem_KnownHash(m, qP, er, qQ)
	a = m.M
	if cZ == hx {
		goto eh
	}
	hz = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hz {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hz + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cZ
	goto a8
dd:
	qc = m.Env.PyObject_GetAttr(m, e, gN)
	a = m.M
	x = qc
	goto de
df:
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR == 0 {
		goto ej
	}
	qf = m.G8
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = m.Env.PyErr_GivenExceptionMatches(m, gR, qg)
	a = m.M
	if qh == 0 {
		f = c
		g = V
		h = a1
		i = d
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ej:
	gS = Fn1012(m, ek)
	a = m.M
	if gS == 0 {
		f = c
		g = V
		h = a1
		i = d
		goto a
	}
	ai = gS
	goto aZ
dg:
	ql = m.Env.PyObject_GetAttr(m, ai, gT)
	a = m.M
	W = ql
	goto dh
di:
	cW = *(*int32)(unsafe.Add(a, uint32(W)+8))
	el = *(*int32)(unsafe.Add(a, uint32(W)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < gX {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = gX + 1
ek:
	gY = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < gY {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = gY + 1
el:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cW
	gZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gZ {
		goto bp
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g0
	if g0 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bp:
	g1 = 2
	bU = cW
	bt = el
	g2 = b + 136
	goto dj
dk:
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[712])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	en = 0
	cY = m.Env.PyObject_VectorcallMethod(m, qv, b+136, int32(-2147483646), en)
	a = m.M
	if cY == en {
		aZ = a1
		a0 = en
		goto d
	}
	ha = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ha {
		goto t
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = hb
	if hb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
	goto t
a2:
	g9 = 0
	qt = m.Env.PyList_Append(m, x, X)
	a = m.M
	if qt < g9 {
		aZ = a1
		a0 = g9
		goto d
	}
	goto t
dm:
	hi = m.Env.PyErr_Occurred(m)
	a = m.M
	if hi == 0 {
		goto bq
	}
	qy = m.G8
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	qA = m.Env.PyErr_GivenExceptionMatches(m, hi, qz)
	a = m.M
	if qA != 0 {
		goto em
	}
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hj
	f = c
	g = hj
	h = 1539
	i = d
	goto a
bq:
	ep = Fn1012(m, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ep
	if ep != 0 {
		aA = ep
		goto do
	}
	f = c
	g = V
	h = 1539
	i = d
	goto a
em:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bq
ef:
	qD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	qE = m.G15
	if qD != qE {
		goto en
	}
	qF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if qF != 1 {
		goto eo
	}
	bW = *(*int32)(unsafe.Add(a, uint32(t)+16))
	eq = bW & 32
	hn = int32(uint32(bW)>>2) & 7
	if hn == 1 {
		goto ep
	}
	if hn != 2 {
		goto eq
	}
	if eq == 0 {
		goto er
	}
	if bW&64 != 0 {
		goto es
	}
	ho = 28
et:
	qG = int32(*(*uint16)(unsafe.Add(a, uint32(t+ho))))
	bX = qG
B:
	if bX == 92 {
		bY = hl
		goto A
	}
eo:
	bY = 0
	goto A
en:
	hs = 0
	qO = m.Env.PyObject_RichCompare(m, t, hm, int32(2))
	a = m.M
	ht = Fn1191(m, qO)
	a = m.M
	if ht < hs {
		aZ = hk
		a0 = hs
		goto d
	}
	bY = ht
	goto A
eq:
	if eq == 0 {
		goto eu
	}
	if bW&64 != 0 {
		goto ev
	}
	hq = 28
ew:
	hr = t + hq
ex:
	qN = *(*int32)(unsafe.Add(a, uint32(hr)))
	bX = qN
	goto B
er:
	qK = *(*int32)(unsafe.Add(a, uint32(t)+28))
	qL = int32(*(*uint16)(unsafe.Add(a, uint32(qK))))
	bX = qL
	goto B
ep:
	if eq == 0 {
		goto ey
	}
	if bW&64 != 0 {
		goto ez
	}
	hp = 28
eA:
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(t+hp))))
	bX = qH
	goto B
es:
	ho = 20
	goto et
ey:
	qI = *(*int32)(unsafe.Add(a, uint32(t)+28))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(qI))))
	bX = qJ
	goto B
ez:
	hp = 20
	goto eA
eu:
	qM = *(*int32)(unsafe.Add(a, uint32(t)+28))
	hr = qM
	goto ex
ev:
	hq = 20
	goto ew
eg:
	if ga != 0 {
		hF = ef
		goto br
	}
	hD = 0
	hE = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if hD <= hE {
		hF = hE
		goto br
	}
	cP = c
	cQ = 0
	cR = 1551
	cS = hD
	cT = d
	goto v
eh:
	hA = m.Env.PyErr_Occurred(m)
	a = m.M
	if hA == 0 {
		goto bs
	}
	qR = m.G8
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	qT = m.Env.PyErr_GivenExceptionMatches(m, hA, qS)
	a = m.M
	if qT != 0 {
		goto eB
	}
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hB
	f = c
	g = hB
	h = 1544
	i = d
	goto a
bs:
	hC = Fn1012(m, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hC
	if hC != 0 {
		goto a8
	}
	f = c
	g = F
	h = 1544
	i = d
	goto a
eB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bs
br:
	if hF == 0 {
		goto aq
	}
	aD = Fn1176(m, e, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aD
	c0 = 1551
	if aD == 0 {
		f = c
		g = F
		h = c0
		i = d
		goto a
	}
	qU = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[303])))
	qV = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(qV)+72))
	if hH == 0 {
		goto eC
	}
	qW = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, aD, hG)
	a = m.M
	G = qW
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = G
	if G == 0 {
		f = c
		g = F
		h = c0
		i = d
		goto a
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hI {
		goto bt
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hJ
	if hJ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	qY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[713])))
	qZ = m.G5
	if bZ != qZ {
		goto eE
	}
	q0 = m.G5
	if G != q0 {
		goto C
	}
	b0 = 0
D:
	hN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hN {
		goto bu
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hO
	if hO != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bu:
	if b0 == 0 {
		goto aq
	}
	ra = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[375])))
	rb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(rb)+72))
	if hQ == 0 {
		goto eF
	}
	rc = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, e, hP)
	a = m.M
	y = rc
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = y
	a2 = 1552
	if y == 0 {
		f = c
		g = F
		h = a2
		i = d
		goto a
	}
	hR = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[700])))
	eu = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[705])))
	rf = *(*int32)(unsafe.Add(a, uint32(eu)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, re, eu, rf)
	a = m.M
	if b1 == 0 {
		goto eH
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hS {
		ak = b1
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = hS + 1
	ak = b1
bv:
	rj = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[706])))
	rk = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hW = *(*int32)(unsafe.Add(a, uint32(rk)+72))
	if hW == 0 {
		goto eI
	}
	rl = m.T0[hW].(func(*base.Module, int32, int32) int32)(m, ak, hV)
	a = m.M
	Y = rl
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Y
	if Y != 0 {
		goto eK
	}
	hX = 0
	ae = c
	af = e
	N = hX
	O = F
	aB = a2
	P = hX
	Q = ak
	ag = d
	goto c
aq:
	aE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	rx = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	ey = rx
eL:
	a3 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if a3 == 0 {
		goto eM
	}
	ry = m.G5
	if a3 != ry {
		goto eN
	}
eM:
	ik = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	if ik != 0 {
		ey = ik
		goto eL
	}
	ez = 0
	a4 = ez
	z = ez
	H = ez
eO:
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = in
	io = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[700])))
	eB = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[442])))
	rB = *(*int32)(unsafe.Add(a, uint32(eB)+12))
	b3 = m.Env.X_PyDict_GetItem_KnownHash(m, rA, eB, rB)
	a = m.M
	if b3 == in {
		goto eP
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ip {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = ip + 1
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b3
	aF = b3
eR:
	rF = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	rG = m.G32
	if rF == rG {
		goto eS
	}
	b4 = aF
	iv = -2147483647
	bv = 0
	iw = ah
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bv
	v = Fn1001(m, b4, iw, iv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = v
	if bv == 0 {
		goto ar
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ix {
		goto ar
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = iy
	if iy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	iz = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iz {
		goto bw
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iA
	if iA != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bw:
	c6 = 0
	if v == c6 {
		eH = c6
		goto as
	}
	iB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	rH = m.G16
	if iB == rH {
		goto eU
	}
	rI = m.G22
	if iB != rI {
		goto eV
	}
	iC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if iC != 2 {
		b5 = iC
		goto bx
	}
	iD = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < iE {
		iF = iD
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = iE + 1
	rJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	iF = rJ
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c7
	eF = *(*int32)(unsafe.Add(a, uint32(iF)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < iG {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = iG + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eF
	eJ = c7
by:
	iM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iM {
		goto bz
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iN
	if iN != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	a5 = eJ
at:
	if d == 0 {
		goto au
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i0 {
		goto au
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i1
	if i1 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	i2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i2 {
		goto bA
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i3
	if i3 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bA:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i4
	if z == i4 {
		goto av
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < i5 {
		goto av
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = i6
	if i6 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
av:
	if a4 == 0 {
		goto aw
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < i7 {
		goto aw
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = i8
	if i8 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aw:
	eM = 0
	if H == eM {
		cH = eM
		cI = a5
		cJ = c8
		goto m
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < i9 {
		cH = eM
		cI = a5
		cJ = c8
		goto m
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ja
	eN = 0
	if ja == eN {
		nq = eN
		nr = a5
		ns = c8
		goto bk
	}
	ax = c8
	bf = eN
	w = a5
	goto ak
eC:
	qX = m.Env.PyObject_GetAttr(m, aD, hG)
	a = m.M
	G = qX
	goto eD
eY:
	q9 = m.Env.PyUnicode_Equal(m, G, bZ)
	a = m.M
	b0 = base.B2i32(q9 == 0)
	goto D
C:
	aj = m.Env.PyObject_RichCompare(m, G, bZ, int32(3))
	a = m.M
	if aj == 0 {
		f = c
		g = F
		h = c0
		i = d
		goto a
	}
	q4 = m.G33
	if aj == q4 {
		goto bB
	}
	q5 = m.G34
	if aj == q5 {
		goto bB
	}
	q6 = m.G5
	if aj != q6 {
		goto eZ
	}
bB:
	q7 = m.G33
	et = base.B2i32(aj == q7)
e0:
	hK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hK {
		goto bC
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hL
	if hL != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bC:
	hM = 0
	if et < hM {
		aZ = c0
		a0 = hM
		goto d
	}
	b0 = et
	goto D
eE:
	es = *(*int32)(unsafe.Add(a, uint32(G)+4))
	q1 = m.G12
	if es == q1 {
		goto C
	}
	q2 = m.G11
	if es != q2 {
		goto e1
	}
	if G != bZ {
		goto C
	}
	b0 = 0
	goto D
e1:
	q3 = m.G15
	if es != q3 {
		goto C
	}
	if G != bZ {
		goto eY
	}
	b0 = 0
	goto D
eZ:
	q8 = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	et = q8
	goto e0
eF:
	rd = m.Env.PyObject_GetAttr(m, e, hP)
	a = m.M
	y = rd
	goto eG
eH:
	hT = m.Env.PyErr_Occurred(m)
	a = m.M
	if hT == 0 {
		goto e2
	}
	rg = m.G8
	rh = *(*int32)(unsafe.Add(a, uint32(rg)))
	ri = m.Env.PyErr_GivenExceptionMatches(m, hT, rh)
	a = m.M
	if ri == 0 {
		f = c
		g = F
		h = a2
		i = d
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e2:
	hU = Fn1012(m, eu)
	a = m.M
	if hU == 0 {
		f = c
		g = F
		h = a2
		i = d
		goto a
	}
	ak = hU
	goto bv
eI:
	rm = m.Env.PyObject_GetAttr(m, ak, hV)
	a = m.M
	Y = rm
	goto eJ
eK:
	hY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hY {
		goto bD
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hZ
	if hZ != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bD:
	rn = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ro = m.G32
	if rn == ro {
		goto e3
	}
	bu = 0
	b2 = Y
	h4 = -2147483647
	h5 = ah
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[714])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = rq
	Z = Fn1001(m, b2, h5, h4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	if bu == 0 {
		goto ax
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h6 {
		goto ax
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h7
	if h7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ax:
	h8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < h8 {
		goto bE
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = h9
	if h9 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bE:
	ew = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ew
	if Z == ew {
		f = c
		g = ew
		h = a2
		i = d
		goto a
	}
	rr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	rs = m.G22
	if rr != rs {
		goto e5
	}
	ia = *(*int32)(unsafe.Add(a, uint32(y)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ia <= c2 {
		goto bF
	}
	if c2 <= ia>>1 {
		goto bF
	}
	ib = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ib {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ib + 1
e6:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = c2 + 1
	rt = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(rt+c2<<2))) = Z
E:
	ig = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ig {
		goto bG
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ih
	if ih != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bG:
	ii = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ii {
		goto bH
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ij
	if ij != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto aq
e3:
	c1 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < h0 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = h0 + 1
e7:
	h1 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < h1 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = h1 + 1
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c1
	h2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < h2 {
		goto bI
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h3
	if h3 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bI:
	bu = ev
	b2 = c1
	h4 = 2
	h5 = b + 136
	goto e4
e5:
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[712])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	ex = 0
	c3 = m.Env.PyObject_VectorcallMethod(m, rw, b+136, int32(-2147483646), ex)
	a = m.M
	if c3 == ex {
		f = c
		g = ex
		h = a2
		i = d
		goto a
	}
	id = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < id {
		goto E
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = ie
	if ie != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto E
bF:
	ic = 0
	ru = m.Env.PyList_Append(m, y, Z)
	a = m.M
	if ru < ic {
		f = c
		g = ic
		h = a2
		i = d
		goto a
	}
	goto E
eN:
	il = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < il {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = il + 1
e9:
	eA = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	im = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < im {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = im + 1
fa:
	rz = m.Env.PyException_GetTraceback(m, a3)
	a = m.M
	a4 = a3
	z = eA
	H = rz
	goto eO
eP:
	iq = m.Env.PyErr_Occurred(m)
	a = m.M
	if iq == 0 {
		goto bJ
	}
	rC = m.G8
	rD = *(*int32)(unsafe.Add(a, uint32(rC)))
	rE = m.Env.PyErr_GivenExceptionMatches(m, iq, rD)
	a = m.M
	if rE != 0 {
		goto fb
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eC
	T = eC
	U = eC
	goto e
bJ:
	eD = Fn1012(m, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eD
	eE = 0
	if eD == eE {
		T = eE
		U = eE
		goto e
	}
	aF = eD
	goto eR
fb:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bJ
eS:
	c4 = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ir {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = ir + 1
fc:
	is = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < is {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = is + 1
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c5
	it = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < it {
		goto bK
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iu
	if iu != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bK:
	b4 = c5
	iv = 2
	bv = c4
	iw = b + 136
	goto eT
eV:
	iO = 0
	I = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if I == iO {
		T = iO
		U = c6
		goto e
	}
	iP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iP {
		goto bL
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iQ
	if iQ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bL:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eK
	rR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(rR)+112))
	al = m.T0[eL].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = al
	if al == eK {
		iS = eK
		goto fe
	}
	iR = m.T0[eL].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iR
	if iR != 0 {
		goto ff
	}
	iS = 1
fe:
	iT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iT {
		goto bM
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = iU
	if iU != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bM:
	iV = 0
	rS = Fn1263(m)
	a = m.M
	if rS != 0 {
		T = iV
		U = al
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iS
	iW = m.G1
	if al != 0 {
		goto fg
	}
	iX = 26280
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = iW + iX
	rT = m.G39
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	rV = m.Env.PyErr_Format(m, rU, iW+49410, b+96)
	a = m.M
	T = iV
	U = al
	goto e
fi:
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b6
	iK = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iK {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = iK + 1
fj:
	eI = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eI
	iL = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < iL {
		eJ = b6
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = iL + 1
	eJ = b6
	goto by
as:
	T = 0
	U = eH
	goto e
bx:
	if b5 < 3 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	rK = m.G1
	rL = m.G39
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	rN = m.Env.PyErr_Format(m, rM, rK+98481, b+64)
	a = m.M
	T = 0
	U = c6
	goto e
eU:
	iH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if iH == 2 {
		goto fi
	}
	b5 = iH
	goto bx
fk:
	eG = 0
	if b5 < eG {
		eH = eG
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	iI = m.G1
	if b5 == 1 {
		goto fl
	}
	iJ = 26280
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iI + iJ
	rO = m.G39
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	rQ = m.Env.PyErr_Format(m, rP, iI+49410, b+80)
	a = m.M
	eH = eG
	goto as
fl:
	iJ = 99017
	goto fm
ff:
	rW = m.T0[eL].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	rX = Fn1266(m, rW, 2)
	a = m.M
	if 0 <= rX {
		goto fn
	}
	T = I
	U = al
	goto e
fg:
	iX = 99017
	goto fh
fn:
	iY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iY {
		a5 = al
		goto at
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = iZ
	if iZ != 0 {
		a5 = al
		goto at
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	a5 = al
	goto at
bm:
	if jd != 0 {
		goto fo
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c9
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[705])))
	aG = Fn998(m, rZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aG
	da = 1563
	if aG == c9 {
		f = c
		g = c9
		h = da
		i = d
		goto a
	}
	r0 = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[710])))
	r1 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(r1)+72))
	if jf == 0 {
		goto fp
	}
	r2 = m.T0[jf].(func(*base.Module, int32, int32) int32)(m, aG, je)
	a = m.M
	R = r2
fq:
	if R == 0 {
		f = c
		g = c9
		h = da
		i = d
		goto a
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jg {
		goto bN
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jh
	if jh != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bN:
	r4 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[715])))
	ji = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ji {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = ji + 1
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = db
	eO = 0
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[716])))
	b7 = m.Env.PyObject_VectorcallMethod(m, r6, b+136, int32(-2147483646), eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b7
	Fn975(m, db)
	a = m.M
	if b7 != 0 {
		goto fs
	}
	j = R
	k = eO
	l = 1564
	goto b
fo:
	ca = 0
	aH = Fn1176(m, e, ca, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aH
	df = 1565
	if aH == ca {
		f = c
		g = ca
		h = df
		i = d
		goto a
	}
	sh = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[303])))
	si = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	jx = *(*int32)(unsafe.Add(a, uint32(si)+72))
	if jx == 0 {
		goto ft
	}
	sj = m.T0[jx].(func(*base.Module, int32, int32) int32)(m, aH, jw)
	a = m.M
	A = sj
fu:
	if A == 0 {
		f = c
		g = ca
		h = df
		i = d
		goto a
	}
	jy = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jy {
		goto bO
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jz
	if jz != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	sl = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[713])))
	sm = m.G5
	if cb != sm {
		goto fv
	}
	sn = m.G5
	if A != sn {
		goto F
	}
	cc = 1
G:
	jD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jD {
		goto bP
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jE
	if jE != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bP:
	if cc != 0 {
		goto bQ
	}
	bx = 0
	dg = 1566
	aI = Fn1176(m, e, bx, bx)
	a = m.M
	if aI == bx {
		f = c
		g = bx
		h = dg
		i = d
		goto a
	}
	sx = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[303])))
	sy = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(sy)+72))
	if jG == 0 {
		goto fw
	}
	sz = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, aI, jF)
	a = m.M
	J = sz
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	if J == 0 {
		j = aI
		k = bx
		l = dg
		goto b
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jH {
		goto bR
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jI
	if jI != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bR:
	sB = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[415])))
	sC = m.G5
	if cd != sC {
		goto fy
	}
	sD = m.G5
	if J != sD {
		goto H
	}
	ce = 1
I:
	jM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jM {
		goto bS
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jN
	if jN != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bS:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eX
	if ce == eX {
		goto h
	}
	jO = m.Env.PyObject_Size(m, e)
	a = m.M
	if jO != -1 {
		goto fz
	}
	f = c
	g = eX
	h = 1567
	i = d
	goto a
fp:
	r3 = m.Env.PyObject_GetAttr(m, aG, je)
	a = m.M
	R = r3
	goto fq
fs:
	jj = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	r7 = m.G15
	if jj == r7 {
		goto fA
	}
	r8 = m.G5
	if b7 != r8 {
		jk = m.G1
		r9 = *(*int32)(unsafe.Add(a, uint32(jj)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = jk + 26609
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = r9
		sa = m.G26
		sb = *(*int32)(unsafe.Add(a, uint32(sa)))
		sc = m.Env.PyErr_Format(m, sb, jk+26051, b)
		a = m.M
		j = R
		k = eO
		l = 1564
		goto b
	}
fA:
	sd = *(*int32)(unsafe.Add(a, uint32(R)+4))
	se = m.G32
	if sd == se {
		goto fB
	}
	dc = 0
	a6 = R
	dd = -2147483647
	de = ah
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dc
	sf = Fn1001(m, a6, de, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = sf
	sg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn975(m, sg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(b)+152))
	jp = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < jp {
		goto bT
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = jq
	if jq != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
bT:
	jr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < js {
		goto bU
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jt
	if jt != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bU:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b9 == 0 {
		f = c
		g = jr
		h = da
		i = d
		goto a
	}
	eS = 0
	Fn1044(m, b9, eS, eS)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < ju {
		goto bV
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jv
	if jv != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	f = c
	g = eS
	h = da
	i = d
	goto a
fB:
	bw = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bw
	b8 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	jl = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < jl {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = jl + 1
fC:
	jm = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jm {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = jm + 1
fD:
	eP = 2
	eQ = b + 136
	jn = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jn {
		dc = bw
		a6 = b8
		dd = eP
		de = eQ
		goto ay
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jo
	if jo != 0 {
		dc = bw
		a6 = b8
		dd = eP
		de = eQ
		goto ay
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	dc = bw
	a6 = b8
	dd = eP
	de = eQ
	goto ay
ft:
	sk = m.Env.PyObject_GetAttr(m, aH, jw)
	a = m.M
	A = sk
	goto fu
i:
	j = bA
	k = 0
	l = bB
	goto b
fE:
	sw = m.Env.PyUnicode_Equal(m, A, cb)
	a = m.M
	cc = base.B2i32(sw != 0)
	goto G
F:
	am = m.Env.PyObject_RichCompare(m, A, cb, int32(2))
	a = m.M
	if am == 0 {
		bA = A
		bB = df
		goto i
	}
	sr = m.G33
	if am == sr {
		goto bW
	}
	ss = m.G34
	if am == ss {
		goto bW
	}
	st = m.G5
	if am != st {
		goto fF
	}
bW:
	su = m.G33
	eU = base.B2i32(am == su)
fG:
	jA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jA {
		goto bX
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jB
	if jB != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bX:
	jC = 0
	if eU < jC {
		j = A
		k = jC
		l = df
		goto b
	}
	cc = eU
	goto G
fv:
	eT = *(*int32)(unsafe.Add(a, uint32(A)+4))
	so = m.G12
	if eT == so {
		goto F
	}
	sp = m.G11
	if eT != sp {
		goto fH
	}
	if A != cb {
		goto F
	}
	cc = 1
	goto G
fH:
	sq = m.G15
	if eT != sq {
		goto F
	}
	if A != cb {
		goto fE
	}
	cc = 1
	goto G
fF:
	sv = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	eU = sv
	goto fG
bY:
	f = c
	g = 0
	h = lC
	i = d
	goto a
h:
	aK = Fn1176(m, e, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aK
	e5 = 0
	dp = 1571
	if aK == e5 {
		f = c
		g = e5
		h = dp
		i = d
		goto a
	}
	tr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[303])))
	ts = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(ts)+72))
	if kt == 0 {
		goto fI
	}
	tt = m.T0[kt].(func(*base.Module, int32, int32) int32)(m, aK, ks)
	a = m.M
	C = tt
fJ:
	if C == 0 {
		f = c
		g = e5
		h = dp
		i = d
		goto a
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ku {
		goto bZ
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kv
	if kv != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	tv = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[713])))
	tw = m.G5
	if cj != tw {
		goto fK
	}
	tx = m.G5
	if C != tx {
		goto J
	}
	ck = 1
K:
	kz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < kz {
		goto b0
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = kA
	if kA != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
b0:
	if ck != 0 {
		goto b1
	}
	dq = 0
	dr = 1572
	aL = Fn1176(m, e, -1, 1)
	a = m.M
	if aL == dq {
		f = c
		g = dq
		h = dr
		i = d
		goto a
	}
	tH = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[303])))
	tI = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(tI)+72))
	if kC == 0 {
		goto fL
	}
	tJ = m.T0[kC].(func(*base.Module, int32, int32) int32)(m, aL, kB)
	a = m.M
	K = tJ
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = K
	if K == 0 {
		j = aL
		k = dq
		l = dr
		goto b
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kD {
		goto b2
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kE
	if kE != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
b2:
	tL = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[415])))
	tM = m.G5
	if cl != tM {
		goto fN
	}
	tN = m.G5
	if K != tN {
		goto L
	}
	cm = 1
M:
	kI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kI {
		goto b3
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = kJ
	if kJ != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
b3:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cn
	if cm == cn {
		goto j
	}
	kK = m.Env.PyObject_Size(m, e)
	a = m.M
	if kK != -1 {
		goto fO
	}
	f = c
	g = cn
	h = 1573
	i = d
	goto a
bQ:
	s3 = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[375])))
	s4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(s4)+72))
	if jZ == 0 {
		goto fP
	}
	s5 = m.T0[jZ].(func(*base.Module, int32, int32) int32)(m, e, jY)
	a = m.M
	o = s5
fQ:
	a7 = 1569
	if o == 0 {
		lC = a7
		goto bY
	}
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j0
	j1 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[700])))
	e0 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[705])))
	s8 = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, s7, e0, s8)
	a = m.M
	if ch == j0 {
		goto fR
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < j2 {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = j2 + 1
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ch
	a8 = ch
fT:
	tc = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[706])))
	td = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(td)+72))
	if j6 == 0 {
		goto fU
	}
	te = m.T0[j6].(func(*base.Module, int32, int32) int32)(m, a8, j5)
	a = m.M
	ap = te
fV:
	if ap == 0 {
		bA = o
		bB = a7
		goto i
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < j7 {
		goto b4
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = j8
	if j8 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
b4:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j9
	tg = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	th = m.G32
	if tg == th {
		goto fW
	}
	dj = j9
	a9 = ap
	dk = -2147483647
	dl = ah
az:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dj
	ti = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[717])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = tj
	tk = Fn1001(m, a9, dl, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tk
	dm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dm == 0 {
		goto aA
	}
	ke = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ke {
		goto aA
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = kf
	if kf != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
aA:
	kg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kh {
		goto b5
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ki
	if ki != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
b5:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aq == 0 {
		j = o
		k = kg
		l = a7
		goto b
	}
	tl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	tm = m.G22
	if tl != tm {
		goto fX
	}
	kj = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if kj <= dn {
		goto b6
	}
	if dn <= kj>>1 {
		goto b6
	}
	kk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kk {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = kk + 1
fY:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dn + 1
	tn = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(tn+dn<<2))) = aq
N:
	ko = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ko {
		goto b7
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kp
	if kp != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
b7:
	kq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < kq {
		goto h
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = kr
	if kr != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto h
fw:
	sA = m.Env.PyObject_GetAttr(m, aI, jF)
	a = m.M
	J = sA
	goto fx
fZ:
	sM = m.Env.PyUnicode_Equal(m, J, cd)
	a = m.M
	ce = base.B2i32(sM != 0)
	goto I
H:
	an = m.Env.PyObject_RichCompare(m, J, cd, int32(2))
	a = m.M
	if an == 0 {
		f = c
		g = bx
		h = dg
		i = d
		goto a
	}
	sH = m.G33
	if an == sH {
		goto b8
	}
	sI = m.G34
	if an == sI {
		goto b8
	}
	sJ = m.G5
	if an != sJ {
		goto f0
	}
b8:
	sK = m.G33
	eW = base.B2i32(an == sK)
f1:
	jJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jJ {
		goto b9
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jK
	if jK != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
b9:
	jL = 0
	if eW < jL {
		f = c
		g = jL
		h = dg
		i = d
		goto a
	}
	ce = eW
	goto I
fy:
	eV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	sE = m.G12
	if eV == sE {
		goto H
	}
	sF = m.G11
	if eV != sF {
		goto f2
	}
	if J != cd {
		goto H
	}
	ce = 1
	goto I
f2:
	sG = m.G15
	if eV != sG {
		goto H
	}
	if J != cd {
		goto fZ
	}
	ce = 1
	goto I
f0:
	sL = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	eW = sL
	goto f1
fz:
	if jO < 2 {
		goto h
	}
	dh = 0
	aJ = Fn1176(m, e, 1, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aJ
	di = 1568
	if aJ == dh {
		f = c
		g = dh
		h = di
		i = d
		goto a
	}
	sN = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[303])))
	sO = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(sO)+72))
	if jQ == 0 {
		goto f3
	}
	sP = m.T0[jQ].(func(*base.Module, int32, int32) int32)(m, aJ, jP)
	a = m.M
	B = sP
f4:
	if B == 0 {
		f = c
		g = dh
		h = di
		i = d
		goto a
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jR {
		goto ca
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jS
	if jS != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	sR = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[713])))
	sS = m.G5
	if cf != sS {
		goto f5
	}
	sT = m.G5
	if B != sT {
		goto O
	}
	cg = 1
P:
	jW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jW {
		goto cb
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jX
	if jX != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cb:
	if cg == 0 {
		goto h
	}
	goto bQ
f3:
	sQ = m.Env.PyObject_GetAttr(m, aJ, jP)
	a = m.M
	B = sQ
	goto f4
f6:
	s2 = m.Env.PyUnicode_Equal(m, B, cf)
	a = m.M
	cg = base.B2i32(s2 != 0)
	goto P
O:
	ao = m.Env.PyObject_RichCompare(m, B, cf, int32(2))
	a = m.M
	if ao == 0 {
		bA = B
		bB = di
		goto i
	}
	sX = m.G33
	if ao == sX {
		goto cc
	}
	sY = m.G34
	if ao == sY {
		goto cc
	}
	sZ = m.G5
	if ao != sZ {
		goto f7
	}
cc:
	s0 = m.G33
	eZ = base.B2i32(ao == s0)
f8:
	jT = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jT {
		goto cd
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jU
	if jU != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cd:
	jV = 0
	if eZ < jV {
		j = B
		k = jV
		l = di
		goto b
	}
	cg = eZ
	goto P
f5:
	eY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	sU = m.G12
	if eY == sU {
		goto O
	}
	sV = m.G11
	if eY != sV {
		goto f9
	}
	if B != cf {
		goto O
	}
	cg = 1
	goto P
f9:
	sW = m.G15
	if eY != sW {
		goto O
	}
	if B != cf {
		goto f6
	}
	cg = 1
	goto P
f7:
	s1 = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	eZ = s1
	goto f8
fP:
	s6 = m.Env.PyObject_GetAttr(m, e, jY)
	a = m.M
	o = s6
	goto fQ
fR:
	j3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j3 == 0 {
		goto ce
	}
	s9 = m.G8
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	tb = m.Env.PyErr_GivenExceptionMatches(m, j3, ta)
	a = m.M
	if tb != 0 {
		goto ga
	}
	j4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j4
	j = o
	k = j4
	l = a7
	goto b
ce:
	e1 = Fn1012(m, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e1
	if e1 == 0 {
		bA = o
		bB = a7
		goto i
	}
	a8 = e1
	goto fT
ga:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ce
fU:
	tf = m.Env.PyObject_GetAttr(m, a8, j5)
	a = m.M
	ap = tf
	goto fV
fW:
	by = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
	ci = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ka = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ka {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ka + 1
gb:
	kb = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < kb {
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = kb + 1
gc:
	e2 = 2
	e3 = b + 136
	kc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < kc {
		dj = by
		a9 = ci
		dk = e2
		dl = e3
		goto az
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = kd
	if kd != 0 {
		dj = by
		a9 = ci
		dk = e2
		dl = e3
		goto az
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	dj = by
	a9 = ci
	dk = e2
	dl = e3
	goto az
fX:
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[712])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	e4 = 0
	do = m.Env.PyObject_VectorcallMethod(m, tq, b+136, int32(-2147483646), e4)
	a = m.M
	if do == e4 {
		j = o
		k = e4
		l = a7
		goto b
	}
	km = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < km {
		goto N
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = kn
	if kn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	goto N
b6:
	kl = 0
	to = m.Env.PyList_Append(m, o, aq)
	a = m.M
	if to < kl {
		j = o
		k = kl
		l = a7
		goto b
	}
	goto N
fI:
	tu = m.Env.PyObject_GetAttr(m, aK, ks)
	a = m.M
	C = tu
	goto fJ
gd:
	tG = m.Env.PyUnicode_Equal(m, C, cj)
	a = m.M
	ck = base.B2i32(tG != 0)
	goto K
J:
	ar = m.Env.PyObject_RichCompare(m, C, cj, int32(2))
	a = m.M
	if ar == 0 {
		bA = C
		bB = dp
		goto i
	}
	tB = m.G33
	if ar == tB {
		goto cf
	}
	tC = m.G34
	if ar == tC {
		goto cf
	}
	tD = m.G5
	if ar != tD {
		goto ge
	}
cf:
	tE = m.G33
	e7 = base.B2i32(ar == tE)
gf:
	kw = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < kw {
		goto cg
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kx
	if kx != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
cg:
	ky = 0
	if e7 < ky {
		j = C
		k = ky
		l = dp
		goto b
	}
	ck = e7
	goto K
fK:
	e6 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ty = m.G12
	if e6 == ty {
		goto J
	}
	tz = m.G11
	if e6 != tz {
		goto gg
	}
	if C != cj {
		goto J
	}
	ck = 1
	goto K
gg:
	tA = m.G15
	if e6 != tA {
		goto J
	}
	if C != cj {
		goto gd
	}
	ck = 1
	goto K
ge:
	tF = m.Env.PyObject_IsTrue(m, ar)
	a = m.M
	e7 = tF
	goto gf
j:
	uA = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[375])))
	uB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(uB)+72))
	if ln == 0 {
		goto gh
	}
	uC = m.T0[ln].(func(*base.Module, int32, int32) int32)(m, e, lm)
	a = m.M
	S = uC
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
	lo = 1577
	if S == 0 {
		lC = lo
		goto bY
	}
	uE = m.G33
	if S == uE {
		goto ch
	}
	uF = m.G34
	if S == uF {
		goto ch
	}
	uG = m.G5
	if S != uG {
		goto gj
	}
ch:
	uH = m.G33
	lr = base.B2i32(S == uH)
gk:
	ls = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ls {
		goto ci
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = lt
	if lt != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ci:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fi
	if lr == fi {
		goto cj
	}
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[718])))
	lw = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[303])))
	uI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(uI)+76))
	if lx == 0 {
		goto gl
	}
	uJ = m.T0[lx].(func(*base.Module, int32, int32, int32) int32)(m, e, lw, lv)
	a = m.M
	ly = uJ
gm:
	lz = 0
	if lz <= ly {
		goto cj
	}
	f = c
	g = lz
	h = 1578
	i = d
	goto a
b1:
	ud = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[375])))
	ue = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(ue)+72))
	if kV == 0 {
		goto gn
	}
	uf = m.T0[kV].(func(*base.Module, int32, int32) int32)(m, e, kU)
	a = m.M
	p = uf
gp:
	dt = 0
	ba = 1575
	if p == dt {
		f = c
		g = dt
		h = ba
		i = d
		goto a
	}
	kW = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[700])))
	fc = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[705])))
	ui = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, uh, fc, ui)
	a = m.M
	if cq == 0 {
		goto gq
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < kX {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = kX + 1
gr:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cq
	bb = cq
gs:
	um = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[706])))
	un = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	k1 = *(*int32)(unsafe.Add(a, uint32(un)+72))
	if k1 == 0 {
		goto gt
	}
	uo = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, bb, k0)
	a = m.M
	aa = uo
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	if aa == 0 {
		j = p
		k = dt
		l = ba
		goto b
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < k2 {
		goto ck
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = k3
	if k3 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ck:
	k4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k4
	uq = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ur = m.G32
	if uq == ur {
		goto gv
	}
	aN = k4
	du = -2147483647
	bc = aa
	dv = ah
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aN
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[719])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ut
	ab = Fn1001(m, bc, dv, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	if aN == 0 {
		goto aC
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < k9 {
		goto aC
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = la
	if la != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aC:
	lb = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lb {
		goto cl
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lc
	if lc != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cl:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fg
	if ab == fg {
		j = p
		k = fg
		l = ba
		goto b
	}
	uu = *(*int32)(unsafe.Add(a, uint32(p)+4))
	uv = m.G22
	if uu != uv {
		goto gw
	}
	ld = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if ld <= dw {
		goto cm
	}
	if dw <= ld>>1 {
		goto cm
	}
	le = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < le {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = le + 1
gx:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = dw + 1
	uw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(uw+dw<<2))) = ab
Q:
	li = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < li {
		goto cn
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = lj
	if lj != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
cn:
	lk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lk {
		goto j
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ll
	if ll != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto j
fL:
	tK = m.Env.PyObject_GetAttr(m, aL, kB)
	a = m.M
	K = tK
	goto fM
gy:
	tW = m.Env.PyUnicode_Equal(m, K, cl)
	a = m.M
	cm = base.B2i32(tW != 0)
	goto M
L:
	as = m.Env.PyObject_RichCompare(m, K, cl, int32(2))
	a = m.M
	if as == 0 {
		f = c
		g = dq
		h = dr
		i = d
		goto a
	}
	tR = m.G33
	if as == tR {
		goto co
	}
	tS = m.G34
	if as == tS {
		goto co
	}
	tT = m.G5
	if as != tT {
		goto gz
	}
co:
	tU = m.G33
	e9 = base.B2i32(as == tU)
gA:
	kF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kF {
		goto cp
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kG
	if kG != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cp:
	kH = 0
	if e9 < kH {
		f = c
		g = kH
		h = dr
		i = d
		goto a
	}
	cm = e9
	goto M
fN:
	e8 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	tO = m.G12
	if e8 == tO {
		goto L
	}
	tP = m.G11
	if e8 != tP {
		goto gB
	}
	if K != cl {
		goto L
	}
	cm = 1
	goto M
gB:
	tQ = m.G15
	if e8 != tQ {
		goto L
	}
	if K != cl {
		goto gy
	}
	cm = 1
	goto M
gz:
	tV = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	e9 = tV
	goto gA
fO:
	if kK < 2 {
		goto j
	}
	aM = Fn1176(m, e, -2, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aM
	ds = 1574
	if aM == 0 {
		f = c
		g = cn
		h = ds
		i = d
		goto a
	}
	tX = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[303])))
	tY = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(tY)+72))
	if kM == 0 {
		goto gC
	}
	tZ = m.T0[kM].(func(*base.Module, int32, int32) int32)(m, aM, kL)
	a = m.M
	D = tZ
gD:
	if D == 0 {
		f = c
		g = cn
		h = ds
		i = d
		goto a
	}
	kN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kN {
		goto cq
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kO
	if kO != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	t1 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[713])))
	t2 = m.G5
	if co != t2 {
		goto gE
	}
	t3 = m.G5
	if D != t3 {
		goto R
	}
	cp = 1
S:
	kS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kS {
		goto cr
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kT
	if kT != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cr:
	if cp == 0 {
		goto j
	}
	goto b1
gC:
	t0 = m.Env.PyObject_GetAttr(m, aM, kL)
	a = m.M
	D = t0
	goto gD
gF:
	uc = m.Env.PyUnicode_Equal(m, D, co)
	a = m.M
	cp = base.B2i32(uc != 0)
	goto S
R:
	at = m.Env.PyObject_RichCompare(m, D, co, int32(2))
	a = m.M
	if at == 0 {
		bA = D
		bB = ds
		goto i
	}
	t7 = m.G33
	if at == t7 {
		goto cs
	}
	t8 = m.G34
	if at == t8 {
		goto cs
	}
	t9 = m.G5
	if at != t9 {
		goto gG
	}
cs:
	ua = m.G33
	fb = base.B2i32(at == ua)
gH:
	kP = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kP {
		goto ct
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kQ
	if kQ != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ct:
	kR = 0
	if fb < kR {
		j = D
		k = kR
		l = ds
		goto b
	}
	cp = fb
	goto S
gE:
	fa = *(*int32)(unsafe.Add(a, uint32(D)+4))
	t4 = m.G12
	if fa == t4 {
		goto R
	}
	t5 = m.G11
	if fa != t5 {
		goto gI
	}
	if D != co {
		goto R
	}
	cp = 1
	goto S
gI:
	t6 = m.G15
	if fa != t6 {
		goto R
	}
	if D != co {
		goto gF
	}
	cp = 1
	goto S
gG:
	ub = m.Env.PyObject_IsTrue(m, at)
	a = m.M
	fb = ub
	goto gH
gn:
	ug = m.Env.PyObject_GetAttr(m, e, kU)
	a = m.M
	p = ug
	goto gp
gq:
	kY = m.Env.PyErr_Occurred(m)
	a = m.M
	if kY == 0 {
		goto cu
	}
	uj = m.G8
	uk = *(*int32)(unsafe.Add(a, uint32(uj)))
	ul = m.Env.PyErr_GivenExceptionMatches(m, kY, uk)
	a = m.M
	if ul != 0 {
		goto gJ
	}
	kZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = kZ
	j = p
	k = kZ
	l = ba
	goto b
cu:
	fd = Fn1012(m, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fd
	if fd == 0 {
		j = p
		k = dt
		l = ba
		goto b
	}
	bb = fd
	goto gs
gJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cu
gt:
	up = m.Env.PyObject_GetAttr(m, bb, k0)
	a = m.M
	aa = up
	goto gu
gv:
	bz = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	k5 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < k5 {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = k5 + 1
gK:
	k6 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < k6 {
		goto gL
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = k6 + 1
gL:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bz
	fe = 2
	ff = b + 136
	k7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < k7 {
		aN = cr
		du = fe
		bc = bz
		dv = ff
		goto aB
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = k8
	if k8 != 0 {
		aN = cr
		du = fe
		bc = bz
		dv = ff
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	aN = cr
	du = fe
	bc = bz
	dv = ff
	goto aB
gw:
	uy = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[712])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	fh = 0
	dx = m.Env.PyObject_VectorcallMethod(m, uz, b+136, int32(-2147483646), fh)
	a = m.M
	if dx == fh {
		j = p
		k = fh
		l = ba
		goto b
	}
	lg = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < lg {
		goto Q
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = lh
	if lh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
	goto Q
cm:
	lf = 0
	ux = m.Env.PyList_Append(m, p, ab)
	a = m.M
	if ux < lf {
		j = p
		k = lf
		l = ba
		goto b
	}
	goto Q
gh:
	uD = m.Env.PyObject_GetAttr(m, e, lm)
	a = m.M
	S = uD
	goto gi
gj:
	lp = 0
	lq = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if lq < lp {
		f = c
		g = lp
		h = lo
		i = d
		goto a
	}
	lr = lq
	goto gk
cj:
	dy = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dy
	if dy != 0 {
		goto gM
	}
	cP = c
	cQ = 0
	cR = 1579
	cS = fi
	cT = d
	goto v
gl:
	uK = m.Env.PyObject_SetAttr(m, e, lw, lv)
	a = m.M
	ly = uK
	goto gm
gM:
	lA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < lA {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = lA + 1
gN:
	*(*int32)(unsafe.Add(a, uint32(dy)+16)) = e
	lB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lB {
		fj = dy
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lB + 1
	uL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	fj = uL
gO:
	*(*int32)(unsafe.Add(a, uint32(fj)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	d5 = c
	d6 = e
	d7 = fj
	d8 = d
	goto c3
dH:
	bC = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bC
	lM = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < lM {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = lM + 1
gP:
	bD = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bD
	if bD == 0 {
		au = 0
		q = bC
		goto ap
	}
	lN = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < lN {
		au = bD
		q = bC
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = lN + 1
	au = bD
	q = bC
	goto ap
dI:
	lQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lQ == 0 {
		goto gQ
	}
	uO = m.G8
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	uQ = m.Env.PyErr_GivenExceptionMatches(m, lQ, uP)
	a = m.M
	if uQ == 0 {
		goto bd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gQ:
	lR = Fn1012(m, fl)
	a = m.M
	if lR == 0 {
		goto bd
	}
	av = lR
	goto bl
dJ:
	uU = m.Env.PyObject_GetAttr(m, av, lS)
	a = m.M
	u = uU
	goto dK
n:
	if d == 0 {
		goto aD
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m6 {
		goto aD
	}
	m7 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = m7
	if m7 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aD:
	m8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < m8 {
		goto cv
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = m9
	if m9 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cv:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dI == 0 {
		goto aE
	}
	na = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < na {
		goto aE
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = nb
	if nb != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
aE:
	nc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = nc
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dJ == nc {
		goto aF
	}
	nd = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < nd {
		goto aF
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ne
	if ne != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
aF:
	nf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nf
	dK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dK == nf {
		goto aG
	}
	ng = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < ng {
		goto aG
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = nh
	if nh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
aG:
	ni = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	dL = *(*int32)(unsafe.Add(a, uint32(ni)))
	*(*int32)(unsafe.Add(a, uint32(ni))) = a4
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = nj
	if dL == nj {
		goto aH
	}
	nk = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < nk {
		goto aH
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = nl
	if nl != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
aH:
	if z == 0 {
		goto aI
	}
	nm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < nm {
		goto aI
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = nn
	if nn != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aI:
	if H == 0 {
		cH = E
		cI = aR
		cJ = aS
		goto m
	}
	no = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < no {
		cH = E
		cI = aR
		cJ = aS
		goto m
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = np
	if np != 0 {
		ax = aS
		bf = E
		w = aR
		goto ak
	}
	nq = E
	nr = aR
	ns = aS
	goto bk
cw:
	m.Env.X_Py_Dealloc(m, m3)
	a = m.M
	aR = m4
	aS = m5
	goto n
gR:
	mY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mY {
		goto cx
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mZ
	if mZ != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
cx:
	vA = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(vA)+112))
	aQ = m.T0[fG].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if aQ != 0 {
		goto gS
	}
	nz = 0
	goto bh
dL:
	lU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < lU {
		goto cy
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = lV
	if lV != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cy:
	if q == u {
		dC = 1
		goto aJ
	}
	uV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	uW = *(*int32)(unsafe.Add(a, uint32(uV)+84))
	if -1 < uW {
		goto aK
	}
	uX = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if uX&64 == 0 {
		goto aK
	}
	uY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(uY)+84))
	if -1 < lW {
		goto cz
	}
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+87)))
	if uZ&64 == 0 {
		goto cz
	}
	lX = 1
	if q == u {
		ct = lX
		goto o
	}
	fm = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if fm == 0 {
		goto gT
	}
	lY = *(*int32)(unsafe.Add(a, uint32(fm)+8))
	if 1 <= lY {
		goto gU
	}
	l3 = 0
gV:
	dC = l3
aJ:
	mb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < mb {
		goto cA
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = mc
	if mc != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
cA:
	if aO == 0 {
		goto cB
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	if u8 == au {
		goto cB
	}
	u9 = m.Env.PyException_SetTraceback(m, aO, au)
	a = m.M
cB:
	dD = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	*(*int32)(unsafe.Add(a, uint32(aE)+88)) = aO
	if dD == 0 {
		goto aL
	}
	md = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < md {
		goto aL
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = me
	if me != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
aL:
	if q == 0 {
		goto aM
	}
	mf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < mf {
		goto aM
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = mg
	if mg != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aM:
	if au == 0 {
		goto aN
	}
	mh = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mh {
		goto aN
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = mi
	if mi != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aN:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dE
	if dC != 0 {
		goto gW
	}
	bg = dE
	bh = 1555
	bi = 0
	goto g
aK:
	u7 = m.Env.PyErr_GivenExceptionMatches(m, q, u)
	a = m.M
	dC = u7
	goto aJ
cz:
	if lW&67108864 == 0 {
		goto aK
	}
	fq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if 1 <= fq {
		goto gX
	}
	fw = 0
cC:
	dC = fw
	goto aJ
o:
	l3 = ct
	goto gV
gT:
	fp = q
gY:
	if fp == 0 {
		goto gZ
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(fp)+128))
	if l2 != u {
		fp = l2
		goto gY
	}
	ct = lX
	goto o
gU:
	fn = fm + 16
	fo = lY + -1
g0:
	lZ = *(*int32)(unsafe.Add(a, uint32(fn)))
	l1 = base.B2i32(lZ == u)
	if lZ == u {
		ct = l1
		goto o
	}
	if fo != 0 {
		fn = fn + 4
		fo = fo + -1
		goto g0
	}
	ct = l1
	goto o
gZ:
	u0 = m.G30
	ct = base.B2i32(u == u0)
	goto o
gX:
	fr = u + 16
	l4 = fq
g1:
	u1 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if q == u1 {
		goto g2
	}
	l5 = l4 + -1
	if l5 != 0 {
		fr = fr + 4
		l4 = l5
		goto g1
	}
	fs = 0
g3:
	bE = *(*int32)(unsafe.Add(a, uint32(u+16+fs<<2)))
	u2 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	u3 = *(*int32)(unsafe.Add(a, uint32(u2)+84))
	if -1 < u3 {
		goto p
	}
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+87)))
	if u4&64 == 0 {
		goto p
	}
	dB = 1
	if q == bE {
		cu = dB
		goto q
	}
	ft = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if ft == 0 {
		goto g4
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	if l6 < 1 {
		goto p
	}
	fu = ft + 16
	l7 = l6
g5:
	u5 = *(*int32)(unsafe.Add(a, uint32(fu)))
	if u5 == bE {
		cu = dB
		goto q
	}
	l8 = l7 + -1
	if l8 == 0 {
		goto p
	}
	fu = fu + 4
	l7 = l8
	goto g5
g2:
	fw = 1
	goto cC
q:
	fw = cu
	goto cC
g6:
	cu = 0
	goto q
p:
	ma = fs + 1
	if ma != fq {
		fs = ma
		goto g3
	}
	goto g6
g4:
	fv = q
g7:
	if fv == 0 {
		goto g8
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(fv)+128))
	if l9 != bE {
		fv = l9
		goto g7
	}
	cu = dB
	goto q
g8:
	u6 = m.G30
	if bE == u6 {
		cu = dB
		goto q
	}
	goto p
gW:
	mj = m.G1
	Fn1009(m, mj+7989, 1555, mj+2354)
	a = m.M
	Fn1169(m, aE, b+152, b+156, b+148)
	a = m.M
	cv = 0
	fx = 1558
	bd = Fn1176(m, c, cv, cv)
	a = m.M
	if bd == cv {
		nH = cv
		nI = fx
		goto be
	}
	mk = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[700])))
	fy = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[720])))
	vb = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	cw = m.Env.X_PyDict_GetItem_KnownHash(m, va, fy, vb)
	a = m.M
	if cw == 0 {
		goto g9
	}
	ml = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ml {
		be = cw
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = ml + 1
	be = cw
cD:
	mo = 0
	mp = m.Env.PySequence_Contains(m, be, bd)
	a = m.M
	if mo <= mp {
		goto ha
	}
	aT = be
	aU = mo
	aV = fx
	aW = 0
	aX = bd
	goto l
g9:
	mm = m.Env.PyErr_Occurred(m)
	a = m.M
	if mm == 0 {
		goto hb
	}
	vc = m.G8
	vd = *(*int32)(unsafe.Add(a, uint32(vc)))
	ve = m.Env.PyErr_GivenExceptionMatches(m, mm, vd)
	a = m.M
	if ve == 0 {
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hb:
	mn = Fn1012(m, fy)
	a = m.M
	if mn == 0 {
		goto bf
	}
	be = mn
	goto cD
ha:
	mq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < mq {
		goto cE
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = mr
	if mr != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cE:
	ms = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ms {
		goto cF
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = mt
	if mt != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
cF:
	if mp == 0 {
		vf = m.Env.PyThreadState_Get(m)
		a = m.M
		vg = *(*int32)(unsafe.Add(a, uint32(b)+152))
		vh = *(*int32)(unsafe.Add(a, uint32(b)+156))
		vi = *(*int32)(unsafe.Add(a, uint32(b)+148))
		Fn1034(m, vf, vg, vh, vi)
		a = m.M
		cx = 0
		*(*int32)(unsafe.Add(a, uint32(b)+156)) = cx
		*(*int32)(unsafe.Add(a, uint32(b)+152)) = cx
		*(*int32)(unsafe.Add(a, uint32(b)+148)) = cx
		bg = cx
		bh = 1559
		bi = cx
		goto g
	}
	mu = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[700])))
	fz = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[417])))
	vk = *(*int32)(unsafe.Add(a, uint32(fz)+12))
	cy = m.Env.X_PyDict_GetItem_KnownHash(m, vj, fz, vk)
	a = m.M
	if cy == 0 {
		goto hc
	}
	mv = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < mv {
		aw = cy
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = mv + 1
	aw = cy
cG:
	vo = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	vp = m.G32
	if vo == vp {
		goto hd
	}
	mC = -2147483647
	cz = aw
	bF = 0
	mD = ah
he:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bF
	n = Fn1001(m, cz, mD, mC)
	a = m.M
	if bF == 0 {
		goto aO
	}
	mE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < mE {
		goto aO
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = mF
	if mF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aO:
	mG = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < mG {
		goto cH
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = mH
	if mH != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cH:
	dF = 0
	aP = 1560
	if n == dF {
		nH = dF
		nI = aP
		goto be
	}
	mI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	vq = m.G16
	if mI == vq {
		goto hf
	}
	vr = m.G22
	if mI != vr {
		goto hg
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if mJ != 2 {
		cA = mJ
		goto cI
	}
	mK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(mK)))
	mL = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < mL {
		mM = mK
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = mL + 1
	vs = *(*int32)(unsafe.Add(a, uint32(n)+12))
	mM = vs
hh:
	fC = *(*int32)(unsafe.Add(a, uint32(mM)+4))
	mN = *(*int32)(unsafe.Add(a, uint32(fC)))
	if mN <= 1073741823 {
		mT = mN
		mU = dG
		fF = fC
		goto cJ
	}
	cB = dG
	cC = fC
cK:
	mV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mV {
		aR = cB
		aS = cC
		goto n
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mW
	if mW == 0 {
		m3 = n
		m4 = cB
		m5 = cC
		goto cw
	}
	aR = cB
	aS = cC
	goto n
hc:
	mw = m.Env.PyErr_Occurred(m)
	a = m.M
	if mw == 0 {
		goto hi
	}
	vl = m.G8
	vm = *(*int32)(unsafe.Add(a, uint32(vl)))
	vn = m.Env.PyErr_GivenExceptionMatches(m, mw, vm)
	a = m.M
	if vn == 0 {
		goto bg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hi:
	mx = Fn1012(m, fz)
	a = m.M
	if mx == 0 {
		goto bg
	}
	aw = mx
	goto cG
hd:
	fA = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	my = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < my {
		goto hj
	}
	*(*int32)(unsafe.Add(a, uint32(fB))) = my + 1
hj:
	mz = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < mz {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = mz + 1
hk:
	mA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < mA {
		goto cL
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = mB
	if mB != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cL:
	mC = 2
	cz = fA
	bF = fB
	mD = b + 136
	goto he
hg:
	L = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if L != 0 {
		goto gR
	}
	cD = n
	cE = dF
	cF = aP
	goto x
cJ:
	*(*int32)(unsafe.Add(a, uint32(fF))) = mT + 1
	cB = mU
	cC = fF
	goto cK
hl:
	dH = *(*int32)(unsafe.Add(a, uint32(n)+16))
	mR = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < mR {
		goto hm
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = mR + 1
hm:
	fE = *(*int32)(unsafe.Add(a, uint32(n)+20))
	mS = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741824 <= mS {
		cB = dH
		cC = fE
		goto cK
	}
	mT = mS
	mU = dH
	fF = fE
	goto cJ
cI:
	if cA < 3 {
		goto hn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	vt = m.G1
	vu = m.G39
	vv = *(*int32)(unsafe.Add(a, uint32(vu)))
	vw = m.Env.PyErr_Format(m, vv, vt+98481, b+16)
	a = m.M
	cD = n
	cE = dF
	cF = aP
	goto x
hf:
	mO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if mO == 2 {
		goto hl
	}
	cA = mO
	goto cI
hn:
	fD = 0
	if cA < fD {
		cD = n
		cE = fD
		cF = aP
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cA
	mP = m.G1
	if cA == 1 {
		goto ho
	}
	mQ = 26280
hp:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mP + mQ
	vx = m.G39
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	vz = m.Env.PyErr_Format(m, vy, mP+49410, b+32)
	a = m.M
	cD = n
	cE = fD
	cF = aP
	goto x
ho:
	mQ = 99017
	goto hp
gS:
	cG = m.T0[fG].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if cG == 0 {
		nz = 1
		goto bh
	}
	m0 = 0
	vB = m.T0[fG].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	vC = Fn1266(m, vB, 2)
	a = m.M
	if !(m0 <= vC) {
		aT = m0
		aU = L
		aV = aP
		aW = aQ
		aX = cG
		goto l
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < m1 {
		aR = aQ
		aS = cG
		goto n
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = m2
	if m2 != 0 {
		aR = aQ
		aS = cG
		goto n
	}
	m3 = L
	m4 = aQ
	m5 = cG
	goto cw
dF:
	vH = m.G1
	vI = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[712])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	nw = 0
	dN = m.Env.PyObject_VectorcallMethod(m, vI, b+136, int32(-2147483646), nw)
	a = m.M
	if dN != 0 {
		goto hq
	}
	f = ax
	g = nw
	h = 1561
	i = w
	goto a
bj:
	nv = 0
	vG = m.Env.PyList_Append(m, e, w)
	a = m.M
	if nv <= vG {
		c = ax
		E = bf
		d = w
		goto f
	}
	f = ax
	g = nv
	h = 1561
	i = w
	goto a
hq:
	nx = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < nx {
		c = ax
		E = bf
		d = w
		goto f
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = ny
	if ny != 0 {
		c = ax
		E = bf
		d = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	c = ax
	E = bf
	d = w
	goto f
dD:
	nE = 99017
	goto dE
dx:
	dR = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	nS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < nS {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = nS + 1
hr:
	nT = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < nT {
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = nT + 1
hs:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dS
	nU = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < nU {
		goto cM
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = nV
	if nV != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cM:
	nW = 3
	bG = dR
	cL = dS
	nX = b + 136
	goto dy
dz:
	vW = m.G1
	vX = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[712])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	fH = 0
	dU = m.Env.PyObject_VectorcallMethod(m, vX, b+136, int32(-2147483646), fH)
	a = m.M
	if dU == fH {
		aZ = dQ
		a0 = fH
		goto d
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < n7 {
		goto w
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = n8
	if n8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
	goto w
bb:
	n6 = 0
	vV = m.Env.PyList_Append(m, e, ac)
	a = m.M
	if vV < n6 {
		aZ = dQ
		a0 = n6
		goto d
	}
	goto w
dC:
	v3 = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[721])))
	dV = m.T0[oe].(func(*base.Module, int32, int32) int32)(m, c, v4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dV
	if dV == 0 {
		f = c
		g = bk
		h = 1546
		i = d
		goto a
	}
	og = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < og {
		goto cN
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oh
	if oh != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cN:
	v5 = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[375])))
	v6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(v6)+72))
	if oj == 0 {
		goto ht
	}
	v7 = m.T0[oj].(func(*base.Module, int32, int32) int32)(m, e, oi)
	a = m.M
	fI = v7
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fI
	if fI == 0 {
		bn = bk
		goto k
	}
	ok = m.G1
	v9 = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[700])))
	fJ = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[705])))
	wa = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	cM = m.Env.X_PyDict_GetItem_KnownHash(m, v9, fJ, wa)
	a = m.M
	if cM == 0 {
		goto hv
	}
	ol = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ol {
		goto hw
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = ol + 1
hw:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cM
	bl = cM
hx:
	we = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[706])))
	wf = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	op = *(*int32)(unsafe.Add(a, uint32(wf)+72))
	if op == 0 {
		goto hy
	}
	wg = m.T0[op].(func(*base.Module, int32, int32) int32)(m, bl, oo)
	a = m.M
	ay = wg
hz:
	if ay == 0 {
		bn = bk
		goto k
	}
	oq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < oq {
		goto cO
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = or
	if or != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cO:
	os = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = os
	wi = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	wj = m.G32
	if wi == wj {
		goto hA
	}
	aY = os
	bm = ay
	dW = -2147483647
	dX = ah
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aY
	wk = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[722])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = wl
	wm = Fn1001(m, bm, dX, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = wm
	if aY == 0 {
		goto aQ
	}
	ox = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ox {
		goto aQ
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = oy
	if oy != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aQ:
	oz = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < oz {
		goto cP
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = oA
	if oA != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cP:
	az = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if az != 0 {
		goto hB
	}
	bn = 0
k:
	fO = 0
	ae = dV
	af = e
	N = fO
	O = bn
	aB = 1547
	P = fO
	Q = fO
	ag = d
	goto c
ht:
	v8 = m.Env.PyObject_GetAttr(m, e, oi)
	a = m.M
	fI = v8
	goto hu
hv:
	om = m.Env.PyErr_Occurred(m)
	a = m.M
	if om == 0 {
		goto cQ
	}
	wb = m.G8
	wc = *(*int32)(unsafe.Add(a, uint32(wb)))
	wd = m.Env.PyErr_GivenExceptionMatches(m, om, wc)
	a = m.M
	if wd != 0 {
		goto hC
	}
	on = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = on
	bn = on
	goto k
cQ:
	fK = Fn1012(m, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fK
	if fK == 0 {
		bn = bk
		goto k
	}
	bl = fK
	goto hx
hC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cQ
hy:
	wh = m.Env.PyObject_GetAttr(m, bl, oo)
	a = m.M
	ay = wh
	goto hz
hA:
	cN = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	ot = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ot {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = ot + 1
hD:
	ou = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ou {
		goto hE
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = ou + 1
hE:
	fL = 2
	fM = b + 136
	ov = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ov {
		aY = cO
		bm = cN
		dW = fL
		dX = fM
		goto aP
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ow
	if ow != 0 {
		aY = cO
		bm = cN
		dW = fL
		dX = fM
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	aY = cO
	bm = cN
	dW = fL
	dX = fM
	goto aP
hB:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+156))
	wn = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	wo = m.G22
	if wn != wo {
		goto hF
	}
	oB = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if oB <= dY {
		goto cR
	}
	if dY <= oB>>1 {
		goto cR
	}
	oC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < oC {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = oC + 1
hG:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = dY + 1
	wp = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(wp+dY<<2))) = az
T:
	oG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < oG {
		goto cS
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = oH
	if oH != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	oI = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < oI {
		goto cT
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = oJ
	if oJ != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cT:
	oK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = oK
	c = dV
	E = oK
	goto f
hF:
	wr = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[712])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ad
	fN = 0
	dZ = m.Env.PyObject_VectorcallMethod(m, ws, b+136, int32(-2147483646), fN)
	a = m.M
	if dZ == fN {
		bn = fN
		goto k
	}
	oE = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < oE {
		goto T
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = oF
	if oF != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
	goto T
cR:
	oD = 0
	wq = m.Env.PyList_Append(m, ad, az)
	a = m.M
	if wq < oD {
		bn = oD
		goto k
	}
	goto T
cU:
	goto dw
dp:
	wx = m.G1
	wy = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[712])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e
	fP = 0
	d1 = m.Env.PyObject_VectorcallMethod(m, wy, b+136, int32(-2147483646), fP)
	a = m.M
	if d1 == fP {
		oZ = fP
		goto cU
	}
	oO = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < oO {
		goto u
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = oP
	if oP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
	goto u
a4:
	oN = 0
	ww = m.Env.PyList_Append(m, e, aA)
	a = m.M
	if oN <= ww {
		goto u
	}
	oZ = oN
	goto cU
ds:
	wE = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[721])))
	fQ = m.T0[oV].(func(*base.Module, int32, int32) int32)(m, c, wF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fQ
	if fQ == 0 {
		f = c
		g = V
		h = 1541
		i = d
		goto a
	}
	oX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oX {
		goto cV
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oY
	if oY != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	c = fQ
	E = 1
	goto f
}
func Fn4429(m *base.Module, l0 int32) int32 {
	a := m.M
	var ok, c, ol, eZ, om, on, oo, e0, e1, c9, dJ, e2, e3, e4, e5, e6 int32
	var e7, dK, op, oq, or, os, dL, e8, dM, e9, ot, fa, dN, ou, fb, ov int32
	var fc, fd, fe, ff, fg, fh, fi, dO, v, b9, fj, fk, dP, ow, ox, bu int32
	var da, aM, oy, oz, fl, fm, oA, fn, fo, dQ, ca, oB, oC, dR, db, dS int32
	var dT, dc, dd, dU, dV, de, dW, oD, oE, fp, fq, df, oF, dg, fr, fs int32
	var oG, ft, fu, dX, dh, fv, fw, fx, dY, dZ, fy, fz, fA, fB, fC, d0 int32
	var di, dj, oH, oI, oJ, fD, oK, fE, oL, fF, oM, fG, oN, fH, oO, cb int32
	var cc, fI, fJ, fK, fL, fM, oP, fN, oQ, oR, oS, fO, cd, fP, fQ, fR int32
	var fS, oT, oU, fT, oV, oW, d1, oX, fU, oY, oZ, o0, d2, o1, o2, o3 int32
	var o4, d3, o5, o6, fV, o7, o8, o9, pa, pb, pc, pd, pe, dk, pf, pg int32
	var bv, fW, ph, pi, pj, fX, fY, dl, pk, pl, bw, fZ, pm, pn, po, f0 int32
	var f1, f2, pp, ce, pq, aN, f3, pr, f4, bx, f5, ps, pt, pu, f6, f7 int32
	var f8, f9, d4, pv, pw, px, W, ga, gb, dm, gc, by, gd, py, pz, pA int32
	var ge, gf, bz, gg, pB, pC, pD, gh, gi, gj, gk, d5, pE, pF, pG, X int32
	var gl, gm, dn, gn, bA, gp, pH, pI, pJ, gq, gr, bB, gs, pK, pL, pM int32
	var gt, gu, gv, gw, d6, pN, pO, pP, Y, gx, gy, do, gz, bC, gA, pQ int32
	var pR, pS, gB, gC, bD, gD, pT, pU, pV, gE, gF, gG, gH, gI, pW, gJ int32
	var pX, aO, gK, pY, gL, bE, gM, pZ, p0, p1, gN, gO, gP, gQ, gR, p2 int32
	var gS, p3, aP, gT, p4, gU, bF, gV, p5, p6, p7, gW, gX, gY, gZ, g0 int32
	var p8, g1, p9, aQ, g2, qa, g3, bG, g4, qb, qc, qd, g5, g6, g7, g8 int32
	var g9, qe, k, qf, aR, ha, qg, hb, bH, hc, qh, qi, qj, hd, he, hf int32
	var hg, qk, ql, aq, qm, hh, qn, hi, qo, qp, aS, hj, hk, dp, qq, qr int32
	var qs, hl, hm, hn, ho, qt, qu, aT, qv, hp, bI, hq, qw, qx, qy, hr int32
	var hs, ht, hu, hv, qz, qA, aU, qB, hw, bJ, hx, qC, qD, qE, hy, hz int32
	var hA, hB, hC, G, hD, d7, hE, qF, qG, qH, d8, hF, qI, qJ, qK, cf int32
	var qL, qM, qN, qO, ar, qP, cg, hG, hH, qQ, qR, qS, hI, hJ, H, hK int32
	var d9, hL, qT, qU, qV, ea, hM, qW, qX, qY, ch, qZ, q0, q1, q2, as int32
	var q3, ci, eb, hN, q4, q5, q6, hO, hP, hQ, q7, q8, b, f, hR, q int32
	var hS, q9, ra, rb, hT, hU, rc, rd, re, hV, hW, rf, rg, rh, hX, hY int32
	var ri, rj, rk, hZ, h0, rl, rm, rn, h1, h2, ro, rp, rq, h3, h4, rr int32
	var rs, rt, h5, h6, ru, rv, rw, h7, h8, rx, ry, rz, h9, ia, rA, rB int32
	var rC, ib, ic, rD, rE, rF, id, ie, rG, rH, rI, ig, ih, rJ, rK, rL int32
	var ii, ij, rM, rN, rO, ik, il, rP, rQ, rR, im, in, rS, rT, rU, io int32
	var ip, rV, rW, rX, iq, ir, rY, rZ, r0, is, it, r1, r2, r3, iu, iv int32
	var r4, r5, r6, r7, r8, r9, iw, sa, sb, ix, iy, iz, iA, ec, sc, sd int32
	var bK, se, dq, sf, aV, iB, aW, iC, iD, iE, iF, sg, sh, si, iG, sj int32
	var sk, iH, iI, iJ, iK, ed, sl, sm, bL, sn, dr, so, aX, iL, aY, iM int32
	var iN, iO, iP, sp, sq, sr, iQ, ss, st, iR, iS, iT, iU, ee, su, sv int32
	var bM, sw, ds, sx, aZ, iV, a0, iW, iX, iY, iZ, i0, sy, sz, sA, i1 int32
	var sB, sC, i2, i3, i4, i5, ef, sD, sE, bN, sF, dt, sG, a1, i6, a2 int32
	var i7, i8, i9, ja, sH, sI, sJ, jb, sK, sL, jc, jd, je, jf, eg, sM int32
	var sN, bO, sO, du, sP, a3, jg, a4, jh, ji, jj, jk, sQ, sR, sS, jl int32
	var sT, sU, jm, jn, jo, jp, eh, sV, sW, bP, sX, dv, sY, a5, jq, a6 int32
	var jr, js, jt, ju, jv, sZ, s0, s1, jw, s2, s3, jx, jy, jz, jA, s4 int32
	var s5, s6, jB, s7, s8, s9, ta, jC, jD, tb, tc, td, jE, te, tf, tg int32
	var th, jF, jG, ti, tj, tk, jH, tl, tm, tn, to, jI, jJ, tp, tq, tr int32
	var jK, ts, tt, tu, tv, jL, jM, tw, tx, ty, jN, tz, tA, tB, tC, jO int32
	var jP, tD, tE, tF, jQ, tG, tH, tI, tJ, jR, jS, tK, tL, tM, jT, tN int32
	var tO, tP, tQ, jU, jV, tR, tS, tT, jW, tU, tV, tW, tX, jX, jY, tY int32
	var tZ, t0, jZ, t1, t2, t3, t4, j0, j1, t5, t6, t7, j2, t8, t9, ua int32
	var ub, j3, j4, uc, ud, ue, j5, uf, ug, uh, ui, j6, j7, uj, uk, ul int32
	var j8, um, un, uo, up, j9, ka, uq, ur, us, kb, ut, uu, uv, uw, kc int32
	var kd, ux, uy, uz, ke, uA, uB, uC, uD, kf, ei, kg, uE, uF, I, uG int32
	var dw, uH, uI, bQ, kh, uJ, dx, uK, a7, ki, cj, kj, kk, kl, km, kn int32
	var bR, ko, kp, kq, kr, uL, uM, uN, ks, kt, ku, kv, kw, kx, uO, uP int32
	var bS, uQ, bT, ky, kz, uR, bU, kA, kB, uS, bV, kC, kD, uT, bW, kE int32
	var kF, kG, kH, uU, uV, uW, kI, kJ, ej, uX, uY, uZ, u0, kK, u1, u2 int32
	var g, u3, u4, kL, kM, kN, u5, u6, kO, ek, J, kP, el, kQ, u7, u8 int32
	var u9, em, kR, va, vb, vc, ck, vd, ve, vf, vg, ag, vh, cl, vi, vj int32
	var vk, kS, vl, vm, kT, kU, kV, kW, kX, at, kY, kZ, vn, vo, vp, cm int32
	var vq, vr, vs, vt, ah, vu, cn, vv, vw, vx, k0, vy, vz, k1, k2, k3 int32
	var k4, K, k5, en, k6, vA, vB, vC, eo, k7, vD, vE, vF, co, vG, vH int32
	var vI, vJ, ai, vK, cp, vL, vM, vN, k8, vO, vP, k9, la, lb, lc, ld int32
	var le, vQ, vR, a8, vS, lf, lg, vT, vU, vV, lh, li, lj, lk, L, ll int32
	var ep, lm, vW, vX, vY, eq, ln, vZ, v0, v1, cq, v2, v3, v4, v5, au int32
	var v6, cr, lo, lp, v7, v8, v9, lq, lr, Z, ls, wa, wb, wc, wd, N int32
	var lt, lu, we, wf, wg, lv, lw, wh, wi, wj, er, lx, wk, wl, wm, cs int32
	var wn, wo, wp, wq, aj, wr, ly, lz, lA, lB, lC, lD, lE, lF, ws, wt int32
	var wu, lG, lH, w, es, bX, wv, ww, wx, wy, x, lI, lJ, wz, wA, wB int32
	var lK, lL, wC, wD, wE, et, lM, wF, wG, wH, ct, wI, wJ, wK, wL, ak int32
	var wM, lN, lO, lP, lQ, lR, lS, lT, lU, wN, wO, wP, lV, lW, al, lX int32
	var lY, wQ, wR, wS, eu, lZ, wT, wU, wV, cu, wW, wX, wY, wZ, av, w0 int32
	var cv, l1, l2, w1, w2, w3, l3, l4, O, l5, ev, l6, w4, w5, w6, ew int32
	var l7, w7, w8, w9, cw, xa, xb, xc, xd, aw, xe, cx, l8, l9, xf, xg int32
	var xh, ma, mb, xi, xj, a9, xk, xl, bY, ex, xm, ba, mc, bb, md, me int32
	var mf, mg, mh, mi, mj, mk, ml, mm, am, mn, mo, xn, xo, xp, ey, mp int32
	var xq, xr, xs, cy, xt, xu, xv, xw, bc, xx, cz, bZ, mq, mr, ms, mt int32
	var mu, mv, xy, xz, xA, mw, mx, an, my, mz, xB, xC, xD, ez, mA, xE int32
	var xF, xG, cA, xH, xI, xJ, xK, ax, xL, cB, mB, mC, xM, xN, xO, mD int32
	var mE, xP, xQ, bd, xR, xS, b0, eA, xT, be, mF, ao, mG, mH, mI, mJ int32
	var mK, mL, mM, mN, mO, P, mP, eB, mQ, xU, xV, xW, eC, mR, xX, xY int32
	var xZ, cC, x0, x1, x2, x3, bf, x4, cD, b1, mS, mT, mU, mV, mW, mX int32
	var x5, x6, x7, mY, mZ, Q, m0, eD, m1, x8, x9, ya, eE, m2, yb, yc int32
	var yd, cE, ye, yf, yg, yh, ay, yi, cF, m3, yj, yk, yl, m4, m5, ym int32
	var yn, bg, yo, yp, b2, eF, yq, bh, m6, bi, m7, m8, m9, na, nb, nc int32
	var nd, ne, nf, ap, ng, nh, ni, yr, ys, yt, eG, nj, yu, yv, yw, cG int32
	var yx, yy, yz, yA, bj, yB, cH, b3, nk, nl, nm, nn, no, yC, yD, yE int32
	var np, nq, R, eH, nr, yF, yG, yH, ns, yI, yJ, yK, cI, yL, yM, yN int32
	var yO, az, yP, cJ, nt, nu, yQ, yR, yS, nv, nw, aa, nx, ny, nz, yT int32
	var yU, yV, nA, yW, yX, yY, cK, yZ, y0, y1, y2, aA, y3, cL, nB, y4 int32
	var y5, y6, nC, nD, b4, nE, y7, y8, y9, nF, nG, nH, eI, eJ, nI, eK int32
	var nJ, eL, eM, eN, eO, nK, cM, cN, cO, dy, nL, dz, dA, dB, nM, b5 int32
	var b6, b7, nN, nO, nP, l, n, o, p, nQ, nR, eP, eQ, eR, aB, aC int32
	var nS, h, i, j, cP, cQ, cR, cS, ab, ac, ad, ae, af, r, s, t int32
	var u, y, z, A, B, C, S, T, D, E, F, nT, nU, nV, nW, nX int32
	var b8, cT, cU, cV, cW, cX, nY, nZ, eS, dC, dD, dE, dF, dG, dH, n0 int32
	var n1, cY, cZ, c0, c1, c2, bk, bl, bm, bn, bo, n2, n3, aD, aE, aF int32
	var aG, eT, aH, aI, aJ, aK, aL, n4, n5, c3, c4, c5, c6, bp, bq, br int32
	var bs, n6, n7, c7, c8, bt, n8, n9, U, V, eU, oa, ob, oc, za, zb int32
	var zc, eV, eW, od, oe, d, e, zd, of, ze, zf, eX, og, dI, zg, oh int32
	var oi, zh, zi, zj, zk, zl, zm, oj, eY int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ot, qP, q3, uG, vh, vu, vK, vS, v6, wr, wM, w0, xe, xx, xL, x4
	_, _, _, _ = yi, yB, yP, y3
	ok = m.G0
	c = ok - 256
	m.G0 = c
	ol = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[723])))
	if eZ == 0 {
		goto bT
	}
	if eZ != l0 {
		goto bU
	}
	eY = 0
W:
	m.G0 = c + 256
	return eY
bT:
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e0 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e0 + 1
bV:
	e1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[723]))) = l0
	c9 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[724]))) = c9
	dJ = 0
	if c9 != 0 {
		goto bW
	}
	d = dJ
	e = 1
a:
	zd = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(zd)+uint32(_consts[723])))
	if of == 0 {
		goto bX
	}
	ze = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[724])))
	if d^1|base.B2i32(zf == 0) != 0 {
		dI = of
		goto bY
	}
	eX = m.G1
	Fn4446(m, eX+20224, e, eX+2028)
	a = m.M
	og = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[723])))
	if og == 0 {
		goto k
	}
	dI = og
bY:
	zg = m.G1
	*(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[723]))) = 0
	oh = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < oh {
		goto k
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = oi
	if oi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
k:
	zl = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[723])))
	if zm != 0 {
		goto bZ
	}
	oj = -1
b0:
	eY = oj
	goto W
bU:
	om = m.G1
	on = m.G6
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	m.Env.PyErr_SetString(m, oo, om+93730)
	a = m.M
	eY = -1
	goto W
bW:
	e2 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < e2 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = e2 + 1
b1:
	e3 = m.G1
	e4 = m.Env.PyImport_AddModuleRef(m, e3+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[725]))) = e4
	if e4 == 0 {
		d = dJ
		e = 1
		goto a
	}
	e5 = m.G1
	e6 = m.Env.PyImport_AddModuleRef(m, e5+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[726]))) = e6
	if e6 == 0 {
		d = dJ
		e = 1
		goto a
	}
	e7 = 0
	dK = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[723])))
	oq = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[725])))
	or = m.Env.PyObject_SetAttrString(m, op, dK+79331, oq)
	a = m.M
	if !(e7 <= or) {
		d = e7
		e = 1
		goto a
	}
	os = m.G7
	dL = *(*int32)(unsafe.Add(a, uint32(os)))
	if dL&-65536 == 51314688 {
		goto b2
	}
	e8 = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(dL) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(dL)>>(uint(e8)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	dM = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = dM + 20229
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = dM + 50919
	e9 = c + 48
	ot = m.Env.PyOS_snprintf(m, e9, int32(200), dM+70480, c+e8)
	a = m.M
	fa = 1
	dN = 0
	ou = m.Env.PyErr_WarnEx(m, dN, e9, fa)
	a = m.M
	if ou < dN {
		d = dN
		e = fa
		goto a
	}
b2:
	fb = 0
	ov = m.G1
	fc = m.Env.PyTuple_New(m, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[727]))) = fc
	if fc == 0 {
		d = fb
		e = 1
		goto a
	}
	fd = 0
	fe = m.G1
	ff = m.Env.PyBytes_FromStringAndSize(m, fe+99017, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[728]))) = ff
	if ff == 0 {
		d = fd
		e = 1
		goto a
	}
	fg = 0
	fh = m.G1
	fi = m.Env.PyUnicode_FromStringAndSize(m, fh+99017, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[729]))) = fi
	if fi == 0 {
		d = fg
		e = 1
		goto a
	}
	dO = 0
	v = m.Env.PyBytes_FromStringAndSize(m, dO, int32(3120))
	a = m.M
	if v == dO {
		d = dO
		e = 1
		goto a
	}
	b9 = v + 16
	fj = 0
	fk = fj
	dP = fj
b3:
	ow = m.G1
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(ow+293360+dP))))
	bu = fk
	da = ox | 65280
	aM = dP + 1
b4:
	if da&1 == 0 {
		goto b5
	}
	oy = m.G1
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(oy+293360+aM))))
	*(*uint8)(unsafe.Add(a, uint32(b9+bu))) = uint8(oz)
	fl = 1
	dc = bu + fl
	dd = aM + fl
b6:
	if 3120 <= uint32(dc) {
		goto b7
	}
	if da&512 == 0 {
		fk = dc
		dP = dd
		goto b3
	}
	bu = dc
	da = int32(uint32(da) >> 1)
	aM = dd
	goto b4
b7:
	if dd != 1968 {
		goto b8
	}
	dU = 0
	dV = dU
	de = dU
	dW = dU
b9:
	oD = m.G1
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(oD+292672+de))))
	fp = oE & 63
	fq = 0
	df = m.Env.PyUnicode_DecodeUTF8(m, b9+dV, fp, fq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = df
	if df == fq {
		dg = df
		goto X
	}
	if uint32(dW) < 18 {
		dg = df
		goto X
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	oF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dg = oF
X:
	if dg != 0 {
		goto ca
	}
	fr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fr {
		goto Y
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fs
	if fs != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	d = 0
	e = 1
	goto a
b5:
	fm = aM + 2
	oA = m.G1
	fn = oA + 293360 + aM
	fo = int32(*(*int8)(unsafe.Add(a, uint32(fn))))
	dQ = fo & 255
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(fn+1))))
	if fo <= -1 {
		goto cb
	}
	dR = fm
	db = ca
	dS = dQ
Z:
	dT = db + 3
	if dT == 0 {
		goto cc
	}
	base.MemoryCopy(m, b9+bu, b9+(bu-(dS+db))+-3, dT)
cc:
	dc = dT + bu
	dd = dR
	goto b6
cb:
	if !(base.I32_extend8_s(ca) < 0) {
		dR = fm
		db = ca & 31
		dS = ca<<2&384 + dQ
		goto Z
	}
	oB = m.G1
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(oB+293360+aM+2))))
	dR = aM + 3
	db = oC
	dS = ca<<7&16256 + dQ
	goto Z
b8:
	za = m.G1
	zb = m.G6
	zc = *(*int32)(unsafe.Add(a, uint32(zb)))
	m.Env.PyErr_SetString(m, zc, za+69012)
	a = m.M
	eV = 1
	eW = 0
	od = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < od {
		d = eW
		e = eV
		goto a
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = oe
	if oe != 0 {
		d = eW
		e = eV
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = eW
	e = eV
	goto a
cd:
	dX = ft
	dh = -68
ce:
	fv = m.G1
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(fv+293280+dh+68))))
	fx = m.Env.PyBytes_FromStringAndSize(m, b9+dX, fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fv+913428+dh+868))) = fx
	if fx != 0 {
		goto cf
	}
	dY = 1
	dZ = 0
	fy = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fy {
		d = dZ
		e = dY
		goto a
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fz
	if fz != 0 {
		d = dZ
		e = dY
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = dZ
	e = dY
	goto a
ca:
	oG = m.G1
	*(*int32)(unsafe.Add(a, uint32(oG+913428+de+200))) = dg
	ft = dV + fp
	fu = dW + 1
	if fu != 150 {
		dV = ft
		de = de + 4
		dW = fu
		goto b9
	}
	goto cd
cg:
	fB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fB {
		goto aa
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fC
	if fC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	d0 = 200
ch:
	di = 1
	dj = 0
	oH = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(oH+913428+d0)))
	oJ = m.Env.PyObject_Hash(m, oI)
	a = m.M
	if oJ == -1 {
		d = dj
		e = di
		goto a
	}
	fD = d0 + 4
	if fD != 868 {
		d0 = fD
		goto ch
	}
	oK = m.G1
	fE = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[730]))) = fE
	if fE == 0 {
		d = dj
		e = di
		goto a
	}
	oL = m.G1
	fF = m.Env.PyLong_FromLong(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[731]))) = fF
	if fF == 0 {
		d = dj
		e = di
		goto a
	}
	oM = m.G1
	fG = m.Env.PyLong_FromLong(m, int32(4096))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[732]))) = fG
	if fG == 0 {
		d = dj
		e = di
		goto a
	}
	oN = m.Env.PyErr_Occurred(m)
	a = m.M
	if oN != 0 {
		goto e
	}
	fH = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if fH == 0 {
		goto s
	}
	oO = m.G1
	cb = m.Env.PyUnicode_FromStringAndSize(m, oO+86372, int32(9))
	a = m.M
	if cb == 0 {
		goto s
	}
	cc = m.Env.PyObject_GetItem(m, fH, cb)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fI {
		goto ab
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = fJ
	if fJ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ab:
	if cc == 0 {
		goto s
	}
	fK = m.Env.PyObject_IsTrue(m, cc)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fL {
		goto ac
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = fM
	if fM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
ac:
	if fK == -1 {
		goto s
	}
	oP = m.G1
	*(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[733]))) = fK
ci:
	oS = m.G10
	*(*int32)(unsafe.Add(a, uint32(c))) = oS
	fO = 1
	cd = m.Env.PyTuple_Pack(m, fO, c)
	a = m.M
	if cd == 0 {
		goto cj
	}
	fP = m.G1
	fQ = Fn4430(m, 0, fP+753872, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[734]))) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fR {
		fT = fQ
		goto ck
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = fS
	if fS != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
cl:
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[734])))
	fT = oU
ck:
	if fT != 0 {
		goto ad
	}
cj:
	oV = m.Env.PyErr_Occurred(m)
	a = m.M
	if oV == 0 {
		goto ad
	}
	d = fO
	e = 1
	goto a
cf:
	fA = dh + 4
	if fA != 0 {
		dX = dX + fw
		dh = fA
		goto ce
	}
	goto cg
e:
	oc = 1
	d = oc
	e = oc
	goto a
s:
	fN = 1
	oQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[733]))) = fN
	oR = m.Env.PyErr_Occurred(m)
	a = m.M
	if oR == 0 {
		goto ci
	}
	d = fN
	e = 1
	goto a
ad:
	oW = m.Env.PyErr_Occurred(m)
	a = m.M
	if oW != 0 {
		goto e
	}
	d1 = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[734])))
	fU = Fn4430(m, oX, d1+753960, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[735]))) = fU
	if fU != 0 {
		goto cm
	}
	oY = m.Env.PyErr_Occurred(m)
	a = m.M
	if oY != 0 {
		goto e
	}
cm:
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[736])))
	if o0 == 0 {
		goto cn
	}
	d2 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[723])))
	o2 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[737])))
	o3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[738])))
	o4 = m.Env.PyObject_SetAttr(m, o1, o2, o3)
	a = m.M
	if o4 < 0 {
		goto e
	}
cn:
	d3 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if d3 == 0 {
		goto e
	}
	o5 = m.G1
	o6 = m.Env.PyDict_GetItemString(m, d3, o5+20229)
	a = m.M
	if o6 != 0 {
		goto co
	}
	fV = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[723])))
	o8 = m.Env.PyDict_SetItemString(m, d3, fV+20229, o7)
	a = m.M
	if o8 < 0 {
		goto e
	}
co:
	o9 = Fn4431(m)
	a = m.M
	if o9 < 0 {
		goto e
	}
	pa = Fn4432(m)
	a = m.M
	if pa < 0 {
		goto e
	}
	pb = Fn4433(m)
	a = m.M
	if pb < 0 {
		goto e
	}
	pc = Fn4434(m)
	a = m.M
	if pc < 0 {
		goto e
	}
	pd = Fn4435(m)
	a = m.M
	if pd < 0 {
		goto e
	}
	pe = Fn4436(m)
	a = m.M
	if pe < 0 {
		goto e
	}
	dk = 0
	pf = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[739])))
	bv = Fn4437(m, pg, dk, dk)
	a = m.M
	if bv == dk {
		goto e
	}
	fW = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[724])))
	pi = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[739])))
	pj = m.Env.PyDict_SetItem(m, ph, pi, bv)
	a = m.M
	if 0 <= pj {
		goto cp
	}
	D = bv
	E = 1
	F = dk
g:
	nT = D
	nU = E
	nV = F
	nW = 0
cq:
	nX = 0
	b8 = nT
	cT = nU
	cU = nX
	cV = nV
	cW = nW
	cX = nX
w:
	nY = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < nY {
		goto ae
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = nZ
	if nZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ae:
	eS = 0
	if cU == eS {
		cY = cT
		cZ = eS
		c0 = cV
		c1 = cW
		c2 = cX
		goto x
	}
	dC = cT
	dD = cU
	dE = eS
	dF = cV
	dG = cW
	dH = cX
cr:
	n0 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < n0 {
		cY = dC
		cZ = dE
		c0 = dF
		c1 = dG
		c2 = dH
		goto x
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = n1
	if n1 != 0 {
		cY = dC
		cZ = dE
		c0 = dF
		c1 = dG
		c2 = dH
		goto x
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	cY = dC
	cZ = dE
	c0 = dF
	c1 = dG
	c2 = dH
x:
	if c2 == 0 {
		aD = cY
		aE = cZ
		aF = c0
		aG = c1
		goto m
	}
	bk = cY
	bl = cZ
	bm = c0
	bn = c1
	bo = c2
t:
	n2 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < n2 {
		aD = bk
		aE = bl
		aF = bm
		aG = bn
		goto m
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = n3
	if n3 != 0 {
		aD = bk
		aE = bl
		aF = bm
		aG = bn
		goto m
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	aD = bk
	aE = bl
	aF = bm
	aG = bn
m:
	eT = 0
	if aG == eT {
		c3 = aD
		c4 = eT
		c5 = aE
		c6 = aF
		goto y
	}
	aH = aD
	aI = eT
	aJ = aE
	aK = aF
	aL = aG
o:
	n4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < n4 {
		c3 = aH
		c4 = aI
		c5 = aJ
		c6 = aK
		goto y
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = n5
	if n5 != 0 {
		c3 = aH
		c4 = aI
		c5 = aJ
		c6 = aK
		goto y
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	c3 = aH
	c4 = aI
	c5 = aJ
	c6 = aK
y:
	if c5 == 0 {
		c7 = c3
		c8 = c4
		bt = c6
		goto z
	}
	bp = c3
	bq = c4
	br = c5
	bs = c6
u:
	n6 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < n6 {
		c7 = bp
		c8 = bq
		bt = bs
		goto z
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = n7
	if n7 != 0 {
		c7 = bp
		c8 = bq
		bt = bs
		goto z
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	c7 = bp
	c8 = bq
	bt = bs
z:
	if bt == 0 {
		goto A
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < n8 {
		goto A
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = n9
	if n9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
A:
	if c8 != 0 {
		U = c7
		V = c8
		goto j
	}
	d = 1
	e = c7
	goto a
j:
	eU = 1
	oa = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < oa {
		d = eU
		e = U
		goto a
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ob
	if ob != 0 {
		d = eU
		e = U
		goto a
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	d = eU
	e = U
	goto a
cp:
	fX = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fX {
		goto af
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fY
	if fY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
af:
	dl = 0
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[740])))
	bw = Fn4437(m, pl, dl, dl)
	a = m.M
	if bw == 0 {
		d = 1
		e = 2
		goto a
	}
	fZ = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[724])))
	pn = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[740])))
	po = m.Env.PyDict_SetItem(m, pm, pn, bw)
	a = m.M
	if !(0 <= po) {
		D = bw
		E = 2
		F = dl
		goto g
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f0 {
		goto ag
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f1
	if f1 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ag:
	f2 = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[741])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pp
	ce = 1
	pq = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[742])))
	aN = Fn4437(m, pq, c+48, ce)
	a = m.M
	if aN == 0 {
		d = ce
		e = 3
		goto a
	}
	f3 = 3
	pr = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[741])))
	bx = Fn4438(m, aN, f4)
	a = m.M
	if bx == 0 {
		D = aN
		E = f3
		F = dl
		goto g
	}
	f5 = 0
	ps = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[724])))
	pu = m.Env.PyDict_SetItem(m, pt, f4, bx)
	a = m.M
	if pu < f5 {
		l = aN
		n = f3
		o = bx
		p = f5
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < f6 {
		goto ah
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = f7
	if f7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ah:
	f8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < f8 {
		goto ai
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = f9
	if f9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ai:
	d4 = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[743])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pv
	pw = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[744])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = pw
	px = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[745])))
	W = Fn4437(m, px, c+48, 2)
	a = m.M
	if W != 0 {
		goto cs
	}
	d = ce
	e = 4
	goto a
h:
	D = S
	E = T
	F = 0
	goto g
f:
	b8 = y
	cT = z
	cU = A
	cV = B
	cW = C
	cX = 0
	goto w
d:
	y = r
	z = s
	A = t
	B = u
	C = 0
	goto f
i:
	dC = ab
	dD = ac
	dE = ad
	dF = 0
	dG = ae
	dH = af
	goto cr
p:
	ab = cP
	ac = cQ
	ad = 0
	ae = cR
	af = cS
	goto i
b:
	cP = h
	cQ = i
	cR = 0
	cS = j
	goto p
aj:
	h = 36
	i = b
	j = nS
	goto b
l:
	h = aB
	i = aC
	j = 0
	goto b
B:
	ab = eP
	ac = b
	ad = eQ
	ae = 0
	af = eR
	goto i
ak:
	eP = nQ
	eQ = 0
	eR = nR
	goto B
c:
	y = l
	z = n
	A = o
	B = 0
	C = p
	goto f
cs:
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[744])))
	dm = 4
	gc = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[743])))
	by = Fn4438(m, W, gc)
	a = m.M
	if by == 0 {
		S = W
		T = dm
		goto h
	}
	gd = 0
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[724])))
	pA = m.Env.PyDict_SetItem(m, pz, gc, by)
	a = m.M
	if pA < gd {
		r = W
		s = dm
		t = by
		u = gd
		goto d
	}
	ge = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ge {
		goto al
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gf
	if gf != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
al:
	bz = Fn4438(m, W, gb)
	a = m.M
	if bz == 0 {
		S = W
		T = dm
		goto h
	}
	gg = 0
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[724])))
	pD = m.Env.PyDict_SetItem(m, pC, gb, bz)
	a = m.M
	if pD < gg {
		l = W
		n = dm
		o = bz
		p = gg
		goto c
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gh {
		goto am
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gi
	if gi != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
am:
	gj = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gj {
		goto an
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gk
	if gk != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
an:
	d5 = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[746])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pE
	pF = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[747])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = pF
	pG = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[748])))
	X = Fn4437(m, pG, c+48, 2)
	a = m.M
	if X == 0 {
		d = ce
		e = 5
		goto a
	}
	gl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[747])))
	dn = 5
	gn = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[746])))
	bA = Fn4438(m, X, gn)
	a = m.M
	if bA == 0 {
		S = X
		T = dn
		goto h
	}
	gp = 0
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[724])))
	pJ = m.Env.PyDict_SetItem(m, pI, gn, bA)
	a = m.M
	if pJ < gp {
		r = X
		s = dn
		t = bA
		u = gp
		goto d
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gq {
		goto ao
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = gr
	if gr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ao:
	bB = Fn4438(m, X, gm)
	a = m.M
	if bB == 0 {
		S = X
		T = dn
		goto h
	}
	gs = 0
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[724])))
	pM = m.Env.PyDict_SetItem(m, pL, gm, bB)
	a = m.M
	if pM < gs {
		l = X
		n = dn
		o = bB
		p = gs
		goto c
	}
	gt = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gt {
		goto ap
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gu
	if gu != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ap:
	gv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gv {
		goto aq
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gw
	if gw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aq:
	d6 = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[749])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pN
	pO = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[750])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = pO
	pP = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[751])))
	Y = Fn4437(m, pP, c+48, 2)
	a = m.M
	if Y == 0 {
		d = ce
		e = 6
		goto a
	}
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[750])))
	do = 6
	gz = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[749])))
	bC = Fn4438(m, Y, gz)
	a = m.M
	if bC == 0 {
		S = Y
		T = do
		goto h
	}
	gA = 0
	pQ = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[724])))
	pS = m.Env.PyDict_SetItem(m, pR, gz, bC)
	a = m.M
	if pS < gA {
		r = Y
		s = do
		t = bC
		u = gA
		goto d
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gB {
		goto ar
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gC
	if gC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ar:
	bD = Fn4438(m, Y, gy)
	a = m.M
	if bD == 0 {
		S = Y
		T = do
		goto h
	}
	gD = 0
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[724])))
	pV = m.Env.PyDict_SetItem(m, pU, gy, bD)
	a = m.M
	if pV < gD {
		l = Y
		n = do
		o = bD
		p = gD
		goto c
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gE {
		goto as
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gF
	if gF != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
as:
	gG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gG {
		goto at
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gH
	if gH != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
at:
	gI = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[752])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pW
	gJ = 1
	pX = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[753])))
	aO = Fn4437(m, pX, c+48, gJ)
	a = m.M
	if aO == 0 {
		d = gJ
		e = 8
		goto a
	}
	gK = 8
	pY = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[752])))
	bE = Fn4438(m, aO, gL)
	a = m.M
	if bE == 0 {
		S = aO
		T = gK
		goto h
	}
	gM = 0
	pZ = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[724])))
	p1 = m.Env.PyDict_SetItem(m, p0, gL, bE)
	a = m.M
	if p1 < gM {
		l = aO
		n = gK
		o = bE
		p = gM
		goto c
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gN {
		goto au
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gO
	if gO != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
au:
	gP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gP {
		goto av
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gQ
	if gQ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
av:
	gR = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[754])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p2
	gS = 1
	p3 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[755])))
	aP = Fn4437(m, p3, c+48, gS)
	a = m.M
	if aP == 0 {
		d = gS
		e = 9
		goto a
	}
	gT = 9
	p4 = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[754])))
	bF = Fn4438(m, aP, gU)
	a = m.M
	if bF == 0 {
		S = aP
		T = gT
		goto h
	}
	gV = 0
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[724])))
	p7 = m.Env.PyDict_SetItem(m, p6, gU, bF)
	a = m.M
	if p7 < gV {
		l = aP
		n = gT
		o = bF
		p = gV
		goto c
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gW {
		goto aw
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gX
	if gX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aw:
	gY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gY {
		goto ax
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gZ
	if gZ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ax:
	g0 = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[756])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = p8
	g1 = 1
	p9 = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[757])))
	aQ = Fn4437(m, p9, c+48, g1)
	a = m.M
	if aQ == 0 {
		d = g1
		e = 10
		goto a
	}
	g2 = 10
	qa = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[756])))
	bG = Fn4438(m, aQ, g3)
	a = m.M
	if bG == 0 {
		S = aQ
		T = g2
		goto h
	}
	g4 = 0
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[724])))
	qd = m.Env.PyDict_SetItem(m, qc, g3, bG)
	a = m.M
	if qd < g4 {
		l = aQ
		n = g2
		o = bG
		p = g4
		goto c
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < g5 {
		goto ay
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = g6
	if g6 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ay:
	g7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < g7 {
		goto az
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = g8
	if g8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
az:
	g9 = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[758])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = qe
	k = 1
	qf = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[759])))
	aR = Fn4437(m, qf, c+48, k)
	a = m.M
	if aR == 0 {
		d = k
		e = 11
		goto a
	}
	ha = 11
	qg = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[758])))
	bH = Fn4438(m, aR, hb)
	a = m.M
	if bH == 0 {
		S = aR
		T = ha
		goto h
	}
	hc = 0
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[724])))
	qj = m.Env.PyDict_SetItem(m, qi, hb, bH)
	a = m.M
	if qj < hc {
		l = aR
		n = ha
		o = bH
		p = hc
		goto c
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hd {
		goto aA
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = he
	if he != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
aA:
	hf = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hf {
		goto aB
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hg
	if hg != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aB:
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[740])))
	aq = Fn4439(m, ql)
	a = m.M
	if aq == 0 {
		d = k
		e = 13
		goto a
	}
	qm = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[760])))
	qn = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(qn)+72))
	if hi == 0 {
		goto ct
	}
	qo = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, aq, hh)
	a = m.M
	aS = qo
cu:
	if aS != 0 {
		goto cv
	}
	D = aq
	E = 13
	F = 0
	goto g
ct:
	qp = m.Env.PyObject_GetAttr(m, aq, hh)
	a = m.M
	aS = qp
	goto cu
cv:
	hj = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hj {
		goto aC
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hk
	if hk != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aC:
	dp = 0
	qq = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[761])))
	qs = m.Env.PyObject_RichCompare(m, aS, qr, int32(5))
	a = m.M
	hl = Fn4440(m, qs)
	a = m.M
	if !(dp <= hl) {
		h = 13
		i = aS
		j = dp
		goto b
	}
	hm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hm {
		goto aD
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hn
	if hn != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aD:
	if hl == 0 {
		goto cw
	}
	ho = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[762])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = qt
	qu = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[739])))
	aT = Fn4437(m, qu, c+48, 1)
	a = m.M
	if aT != 0 {
		goto cx
	}
	d = 1
	e = 14
	goto a
q:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G != 0 {
		goto cy
	}
	d = k
	e = 22
	goto a
aE:
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
	goto q
cw:
	hv = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[762])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = qz
	qA = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[763])))
	aU = Fn4437(m, qA, c+48, 1)
	a = m.M
	if aU != 0 {
		goto cz
	}
	d = 1
	e = 19
	goto a
cx:
	qv = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[762])))
	bI = Fn4438(m, aT, hp)
	a = m.M
	if bI == 0 {
		h = 14
		i = aT
		j = dp
		goto b
	}
	hq = 0
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[724])))
	qy = m.Env.PyDict_SetItem(m, qx, hp, bI)
	a = m.M
	if !(hq <= qy) {
		y = bI
		z = 14
		A = aT
		B = hq
		C = 0
		goto f
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hr {
		goto aF
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hs
	if hs != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aF:
	ht = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ht {
		goto q
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hu
	if hu == 0 {
		hC = aT
		goto aE
	}
	goto q
cz:
	qB = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[762])))
	bJ = Fn4438(m, aU, hw)
	a = m.M
	if bJ == 0 {
		h = 19
		i = aU
		j = dp
		goto b
	}
	hx = 0
	qC = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[724])))
	qE = m.Env.PyDict_SetItem(m, qD, hw, bJ)
	a = m.M
	if !(hx <= qE) {
		y = bJ
		z = 19
		A = aU
		B = hx
		C = 0
		goto f
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hy {
		goto aG
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hz
	if hz != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
aG:
	hA = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hA {
		goto q
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hB
	if hB != 0 {
		goto q
	}
	hC = aU
	goto aE
cy:
	hD = 0
	d7 = 22
	hE = m.G1
	qF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[764])))
	qG = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[765])))
	qH = m.Env.PyDict_SetItem(m, G, qF, qG)
	a = m.M
	if qH < hD {
		h = d7
		i = G
		j = hD
		goto b
	}
	d8 = 0
	hF = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[766])))
	qJ = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[749])))
	qK = m.Env.PyDict_SetItem(m, G, qI, qJ)
	a = m.M
	if qK < d8 {
		h = d7
		i = G
		j = d8
		goto b
	}
	cf = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[767])))
	qM = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[768])))
	qN = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[724])))
	qO = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[769])))
	ar = Fn4441(m, cf+753600, qL, qM, qN, qO)
	a = m.M
	if ar == 0 {
		h = d7
		i = G
		j = d8
		goto b
	}
	qP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = G
	cg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cg {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cg + 1
	if cg == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cg
	if cg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	hG = 0
	hH = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[724])))
	qR = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[767])))
	qS = m.Env.PyDict_SetItem(m, qQ, qR, ar)
	a = m.M
	if !(hG <= qS) {
		D = ar
		E = 22
		F = hG
		goto g
	}
	hI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hI {
		goto aH
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hJ
	if hJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aH:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		d = k
		e = 29
		goto a
	}
	hK = 0
	d9 = 29
	hL = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[770])))
	qU = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[771])))
	qV = m.Env.PyDict_SetItem(m, H, qT, qU)
	a = m.M
	if qV < hK {
		D = H
		E = d9
		F = hK
		goto g
	}
	ea = 0
	hM = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[766])))
	qX = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[771])))
	qY = m.Env.PyDict_SetItem(m, H, qW, qX)
	a = m.M
	if qY < ea {
		D = H
		E = d9
		F = ea
		goto g
	}
	ch = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[772])))
	q0 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[768])))
	q1 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[724])))
	q2 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[773])))
	as = Fn4441(m, ch+753616, qZ, q0, q1, q2)
	a = m.M
	if as == 0 {
		D = H
		E = d9
		F = ea
		goto g
	}
	q3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+76)) = H
	ci = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ci {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ci + 1
	if ci == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ci
	if ci != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
D:
	eb = 0
	hN = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[724])))
	q5 = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[772])))
	q6 = m.Env.PyDict_SetItem(m, q4, q5, as)
	a = m.M
	if !(eb <= q6) {
		h = 29
		i = as
		j = eb
		goto b
	}
	hO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hO {
		goto aI
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hP
	if hP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aI:
	hQ = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[774])))
	q8 = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[768])))
	b = Fn4442(m, q7, q8)
	a = m.M
	if b == 0 {
		d = k
		e = 36
		goto a
	}
	f = m.Env.X_PyDict_NewPresized(m, int32(20))
	a = m.M
	if f == 0 {
		nS = eb
		goto aj
	}
	hR = 0
	q = 36
	hS = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[775])))
	ra = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[776])))
	rb = m.Env.PyDict_SetItem(m, f, q9, ra)
	a = m.M
	if rb < hR {
		r = f
		s = q
		t = b
		u = hR
		goto d
	}
	hT = 0
	hU = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[777])))
	rd = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[776])))
	re = m.Env.PyDict_SetItem(m, f, rc, rd)
	a = m.M
	if re < hT {
		r = f
		s = q
		t = b
		u = hT
		goto d
	}
	hV = 0
	hW = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[778])))
	rg = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[776])))
	rh = m.Env.PyDict_SetItem(m, f, rf, rg)
	a = m.M
	if rh < hV {
		r = f
		s = q
		t = b
		u = hV
		goto d
	}
	hX = 0
	hY = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[779])))
	rj = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[776])))
	rk = m.Env.PyDict_SetItem(m, f, ri, rj)
	a = m.M
	if rk < hX {
		r = f
		s = q
		t = b
		u = hX
		goto d
	}
	hZ = 0
	h0 = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[780])))
	rm = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[776])))
	rn = m.Env.PyDict_SetItem(m, f, rl, rm)
	a = m.M
	if rn < hZ {
		r = f
		s = q
		t = b
		u = hZ
		goto d
	}
	h1 = 0
	h2 = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[781])))
	rp = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[782])))
	rq = m.Env.PyDict_SetItem(m, f, ro, rp)
	a = m.M
	if rq < h1 {
		r = f
		s = q
		t = b
		u = h1
		goto d
	}
	h3 = 0
	h4 = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[783])))
	rs = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[784])))
	rt = m.Env.PyDict_SetItem(m, f, rr, rs)
	a = m.M
	if rt < h3 {
		r = f
		s = q
		t = b
		u = h3
		goto d
	}
	h5 = 0
	h6 = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[764])))
	rv = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[765])))
	rw = m.Env.PyDict_SetItem(m, f, ru, rv)
	a = m.M
	if rw < h5 {
		r = f
		s = q
		t = b
		u = h5
		goto d
	}
	h7 = 0
	h8 = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[785])))
	ry = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[784])))
	rz = m.Env.PyDict_SetItem(m, f, rx, ry)
	a = m.M
	if rz < h7 {
		r = f
		s = q
		t = b
		u = h7
		goto d
	}
	h9 = 0
	ia = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[786])))
	rB = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[784])))
	rC = m.Env.PyDict_SetItem(m, f, rA, rB)
	a = m.M
	if rC < h9 {
		r = f
		s = q
		t = b
		u = h9
		goto d
	}
	ib = 0
	ic = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[787])))
	rE = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[784])))
	rF = m.Env.PyDict_SetItem(m, f, rD, rE)
	a = m.M
	if rF < ib {
		r = f
		s = q
		t = b
		u = ib
		goto d
	}
	id = 0
	ie = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[788])))
	rH = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[784])))
	rI = m.Env.PyDict_SetItem(m, f, rG, rH)
	a = m.M
	if rI < id {
		r = f
		s = q
		t = b
		u = id
		goto d
	}
	ig = 0
	ih = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[789])))
	rK = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[784])))
	rL = m.Env.PyDict_SetItem(m, f, rJ, rK)
	a = m.M
	if rL < ig {
		r = f
		s = q
		t = b
		u = ig
		goto d
	}
	ii = 0
	ij = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[790])))
	rN = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[784])))
	rO = m.Env.PyDict_SetItem(m, f, rM, rN)
	a = m.M
	if rO < ii {
		r = f
		s = q
		t = b
		u = ii
		goto d
	}
	ik = 0
	il = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[791])))
	rQ = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[792])))
	rR = m.Env.PyDict_SetItem(m, f, rP, rQ)
	a = m.M
	if rR < ik {
		r = f
		s = q
		t = b
		u = ik
		goto d
	}
	im = 0
	in = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[793])))
	rT = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[792])))
	rU = m.Env.PyDict_SetItem(m, f, rS, rT)
	a = m.M
	if rU < im {
		r = f
		s = q
		t = b
		u = im
		goto d
	}
	io = 0
	ip = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[794])))
	rW = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[795])))
	rX = m.Env.PyDict_SetItem(m, f, rV, rW)
	a = m.M
	if rX < io {
		r = f
		s = q
		t = b
		u = io
		goto d
	}
	iq = 0
	ir = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[796])))
	rZ = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[784])))
	r0 = m.Env.PyDict_SetItem(m, f, rY, rZ)
	a = m.M
	if r0 < iq {
		l = f
		n = q
		o = b
		p = iq
		goto c
	}
	is = 0
	it = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[797])))
	r2 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[798])))
	r3 = m.Env.PyDict_SetItem(m, f, r1, r2)
	a = m.M
	if r3 < is {
		l = f
		n = q
		o = b
		p = is
		goto c
	}
	iu = 0
	iv = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[799])))
	r5 = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[800])))
	r6 = m.Env.PyDict_SetItem(m, f, r4, r5)
	a = m.M
	if r6 < iu {
		l = f
		n = q
		o = b
		p = iu
		goto c
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r8 = m.G23
	r9 = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[801])))
	if r7 != r8 {
		goto cA
	}
	sa = m.Env.PyDict_SetItem(m, b, iw, f)
	a = m.M
	ix = sa
cB:
	iy = 0
	if ix < iy {
		l = f
		n = q
		o = b
		p = iy
		goto c
	}
	iz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iz {
		goto aJ
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iA
	if iA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aJ:
	ec = 37
	sc = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[744])))
	bK = Fn4439(m, sd)
	a = m.M
	if bK == 0 {
		aB = ec
		aC = b
		goto l
	}
	se = m.G22
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = se
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dq
	sf = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[802])))
	if aV == dq {
		cP = ec
		cQ = b
		cR = bK
		cS = dq
		goto p
	}
	iB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iB {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = iB + 1
cC:
	aW = m.Env.PyObject_Vectorcall(m, bK, c+52, int32(-2147483648), aV)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iC {
		goto aK
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iD
	if iD != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aK:
	iE = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < iE {
		goto aL
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = iF
	if iF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aL:
	if aW == 0 {
		h = ec
		i = b
		j = dq
		goto b
	}
	sg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sh = m.G23
	si = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[775])))
	if sg != sh {
		goto cD
	}
	sj = m.Env.PyDict_SetItem(m, b, iG, aW)
	a = m.M
	iH = sj
cE:
	iI = 0
	if iI <= iH {
		goto cF
	}
	y = aW
	z = 37
	A = b
	B = iI
	C = 0
	goto f
cA:
	sb = m.Env.PyObject_SetItem(m, b, iw, f)
	a = m.M
	ix = sb
	goto cB
cD:
	sk = m.Env.PyObject_SetItem(m, b, iG, aW)
	a = m.M
	iH = sk
	goto cE
cF:
	iJ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iJ {
		goto aM
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iK
	if iK != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aM:
	ed = 38
	sl = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[744])))
	bL = Fn4439(m, sm)
	a = m.M
	if bL == 0 {
		aB = ed
		aC = b
		goto l
	}
	sn = m.G22
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = sn
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dr
	so = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[802])))
	if aX == dr {
		eP = ed
		eQ = bL
		eR = dr
		goto B
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < iL {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = iL + 1
cG:
	aY = m.Env.PyObject_Vectorcall(m, bL, c+52, int32(-2147483648), aX)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < iM {
		goto aN
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = iN
	if iN != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aN:
	iO = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < iO {
		goto aO
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = iP
	if iP != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aO:
	if aY == 0 {
		nQ = ed
		nR = dr
		goto ak
	}
	sp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sq = m.G23
	sr = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[777])))
	if sp != sq {
		goto cH
	}
	ss = m.Env.PyDict_SetItem(m, b, iQ, aY)
	a = m.M
	iR = ss
cI:
	iS = 0
	if iS <= iR {
		goto cJ
	}
	y = aY
	z = 38
	A = b
	B = iS
	C = 0
	goto f
cH:
	st = m.Env.PyObject_SetItem(m, b, iQ, aY)
	a = m.M
	iR = st
	goto cI
cJ:
	iT = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iT {
		goto aP
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iU
	if iU != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aP:
	ee = 39
	su = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[744])))
	bM = Fn4439(m, sv)
	a = m.M
	if bM == 0 {
		aB = ee
		aC = b
		goto l
	}
	sw = m.G22
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = sw
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ds
	sx = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[802])))
	if aZ == ds {
		cP = ee
		cQ = b
		cR = ds
		cS = bM
		goto p
	}
	iV = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iV {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iV + 1
cK:
	a0 = m.Env.PyObject_Vectorcall(m, bM, c+52, int32(-2147483648), aZ)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iW {
		goto aQ
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iX
	if iX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aQ:
	iY = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < iY {
		goto aR
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = iZ
	if iZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aR:
	if a0 == 0 {
		i0 = 0
		ab = ee
		ac = b
		ad = i0
		ae = ds
		af = i0
		goto i
	}
	sy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sz = m.G23
	sA = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[778])))
	if sy != sz {
		goto cL
	}
	sB = m.Env.PyDict_SetItem(m, b, i1, a0)
	a = m.M
	i2 = sB
cM:
	i3 = 0
	if i3 <= i2 {
		goto cN
	}
	y = a0
	z = 39
	A = b
	B = i3
	C = 0
	goto f
cL:
	sC = m.Env.PyObject_SetItem(m, b, i1, a0)
	a = m.M
	i2 = sC
	goto cM
cN:
	i4 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < i4 {
		goto aS
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = i5
	if i5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aS:
	ef = 40
	sD = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[744])))
	bN = Fn4439(m, sE)
	a = m.M
	if bN == 0 {
		aB = ef
		aC = b
		goto l
	}
	sF = m.G22
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = sF
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dt
	sG = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[802])))
	if a1 == dt {
		cP = ef
		cQ = b
		cR = bN
		cS = dt
		goto p
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < i6 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = i6 + 1
cO:
	a2 = m.Env.PyObject_Vectorcall(m, bN, c+52, int32(-2147483648), a1)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < i7 {
		goto aT
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = i8
	if i8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aT:
	i9 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < i9 {
		goto aU
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ja
	if ja != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aU:
	if a2 == 0 {
		h = ef
		i = b
		j = dt
		goto b
	}
	sH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sI = m.G23
	sJ = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[779])))
	if sH != sI {
		goto cP
	}
	sK = m.Env.PyDict_SetItem(m, b, jb, a2)
	a = m.M
	jc = sK
cQ:
	jd = 0
	if jd <= jc {
		goto cR
	}
	y = a2
	z = 40
	A = b
	B = jd
	C = 0
	goto f
cP:
	sL = m.Env.PyObject_SetItem(m, b, jb, a2)
	a = m.M
	jc = sL
	goto cQ
cR:
	je = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < je {
		goto aV
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jf
	if jf != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aV:
	eg = 41
	sM = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[744])))
	bO = Fn4439(m, sN)
	a = m.M
	if bO == 0 {
		aB = eg
		aC = b
		goto l
	}
	sO = m.G22
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = sO
	du = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = du
	sP = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[802])))
	if a3 == du {
		eP = eg
		eQ = bO
		eR = du
		goto B
	}
	jg = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jg {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = jg + 1
cS:
	a4 = m.Env.PyObject_Vectorcall(m, bO, c+52, int32(-2147483648), a3)
	a = m.M
	jh = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jh {
		goto aW
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ji
	if ji != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aW:
	jj = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < jj {
		goto aX
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = jk
	if jk != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aX:
	if a4 == 0 {
		nQ = eg
		nR = du
		goto ak
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	sR = m.G23
	sS = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[780])))
	if sQ != sR {
		goto cT
	}
	sT = m.Env.PyDict_SetItem(m, b, jl, a4)
	a = m.M
	jm = sT
cU:
	jn = 0
	if jn <= jm {
		goto cV
	}
	y = a4
	z = 41
	A = b
	B = jn
	C = 0
	goto f
cT:
	sU = m.Env.PyObject_SetItem(m, b, jl, a4)
	a = m.M
	jm = sU
	goto cU
cV:
	jo = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jo {
		goto aY
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jp
	if jp != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aY:
	eh = 42
	sV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[744])))
	bP = Fn4439(m, sW)
	a = m.M
	if bP == 0 {
		aB = eh
		aC = b
		goto l
	}
	sX = m.G22
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = sX
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dv
	sY = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[802])))
	if a5 == dv {
		cP = eh
		cQ = b
		cR = dv
		cS = bP
		goto p
	}
	jq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jq {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = jq + 1
cW:
	a6 = m.Env.PyObject_Vectorcall(m, bP, c+52, int32(-2147483648), a5)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jr {
		goto aZ
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = js
	if js != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aZ:
	jt = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jt {
		goto a0
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ju
	if ju != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
a0:
	if a6 == 0 {
		jv = 0
		ab = eh
		ac = b
		ad = jv
		ae = dv
		af = jv
		goto i
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s0 = m.G23
	s1 = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[781])))
	if sZ != s0 {
		goto cX
	}
	s2 = m.Env.PyDict_SetItem(m, b, jw, a6)
	a = m.M
	jx = s2
cY:
	jy = 0
	if jy <= jx {
		goto cZ
	}
	y = a6
	z = 42
	A = b
	B = jy
	C = 0
	goto f
cX:
	s3 = m.Env.PyObject_SetItem(m, b, jw, a6)
	a = m.M
	jx = s3
	goto cY
cZ:
	jz = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jz {
		goto a1
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jA
	if jA != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a1:
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s5 = m.G23
	s6 = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[783])))
	if s4 != s5 {
		goto c0
	}
	s7 = m.G5
	s8 = m.Env.PyDict_SetItem(m, b, jB, s7)
	a = m.M
	jC = s8
c1:
	jD = 0
	if jD <= jC {
		goto c2
	}
	h = 43
	i = b
	j = jD
	goto b
c0:
	s9 = m.G5
	ta = m.Env.PyObject_SetItem(m, b, jB, s9)
	a = m.M
	jC = ta
	goto c1
c2:
	tb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tc = m.G23
	td = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[764])))
	if tb != tc {
		goto c3
	}
	te = m.G5
	tf = m.Env.PyDict_SetItem(m, b, jE, te)
	a = m.M
	jF = tf
c4:
	jG = 0
	if jG <= jF {
		goto c5
	}
	h = 44
	i = b
	j = jG
	goto b
c3:
	tg = m.G5
	th = m.Env.PyObject_SetItem(m, b, jE, tg)
	a = m.M
	jF = th
	goto c4
c5:
	ti = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tj = m.G23
	tk = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[785])))
	if ti != tj {
		goto c6
	}
	tl = m.G5
	tm = m.Env.PyDict_SetItem(m, b, jH, tl)
	a = m.M
	jI = tm
c7:
	jJ = 0
	if jJ <= jI {
		goto c8
	}
	h = 45
	i = b
	j = jJ
	goto b
c6:
	tn = m.G5
	to = m.Env.PyObject_SetItem(m, b, jH, tn)
	a = m.M
	jI = to
	goto c7
c8:
	tp = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tq = m.G23
	tr = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[786])))
	if tp != tq {
		goto c9
	}
	ts = m.G5
	tt = m.Env.PyDict_SetItem(m, b, jK, ts)
	a = m.M
	jL = tt
da:
	jM = 0
	if jM <= jL {
		goto db
	}
	h = 46
	i = b
	j = jM
	goto b
c9:
	tu = m.G5
	tv = m.Env.PyObject_SetItem(m, b, jK, tu)
	a = m.M
	jL = tv
	goto da
db:
	tw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tx = m.G23
	ty = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[787])))
	if tw != tx {
		goto dc
	}
	tz = m.G5
	tA = m.Env.PyDict_SetItem(m, b, jN, tz)
	a = m.M
	jO = tA
dd:
	jP = 0
	if jP <= jO {
		goto de
	}
	h = 47
	i = b
	j = jP
	goto b
dc:
	tB = m.G5
	tC = m.Env.PyObject_SetItem(m, b, jN, tB)
	a = m.M
	jO = tC
	goto dd
de:
	tD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tE = m.G23
	tF = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[788])))
	if tD != tE {
		goto df
	}
	tG = m.G5
	tH = m.Env.PyDict_SetItem(m, b, jQ, tG)
	a = m.M
	jR = tH
dg:
	jS = 0
	if jS <= jR {
		goto dh
	}
	h = 48
	i = b
	j = jS
	goto b
df:
	tI = m.G5
	tJ = m.Env.PyObject_SetItem(m, b, jQ, tI)
	a = m.M
	jR = tJ
	goto dg
dh:
	tK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tL = m.G23
	tM = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[789])))
	if tK != tL {
		goto di
	}
	tN = m.G5
	tO = m.Env.PyDict_SetItem(m, b, jT, tN)
	a = m.M
	jU = tO
dj:
	jV = 0
	if jV <= jU {
		goto dk
	}
	h = 49
	i = b
	j = jV
	goto b
di:
	tP = m.G5
	tQ = m.Env.PyObject_SetItem(m, b, jT, tP)
	a = m.M
	jU = tQ
	goto dj
dk:
	tR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tS = m.G23
	tT = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[790])))
	if tR != tS {
		goto dl
	}
	tU = m.G5
	tV = m.Env.PyDict_SetItem(m, b, jW, tU)
	a = m.M
	jX = tV
dm:
	jY = 0
	if jY <= jX {
		goto dn
	}
	h = 50
	i = b
	j = jY
	goto b
dl:
	tW = m.G5
	tX = m.Env.PyObject_SetItem(m, b, jW, tW)
	a = m.M
	jX = tX
	goto dm
dn:
	tY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	tZ = m.G23
	t0 = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[791])))
	if tY != tZ {
		goto do
	}
	t1 = m.G5
	t2 = m.Env.PyDict_SetItem(m, b, jZ, t1)
	a = m.M
	j0 = t2
dp:
	j1 = 0
	if j1 <= j0 {
		goto dq
	}
	h = 51
	i = b
	j = j1
	goto b
do:
	t3 = m.G5
	t4 = m.Env.PyObject_SetItem(m, b, jZ, t3)
	a = m.M
	j0 = t4
	goto dp
dq:
	t5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t6 = m.G23
	t7 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[793])))
	if t5 != t6 {
		goto dr
	}
	t8 = m.G5
	t9 = m.Env.PyDict_SetItem(m, b, j2, t8)
	a = m.M
	j3 = t9
ds:
	j4 = 0
	if j4 <= j3 {
		goto dt
	}
	h = 52
	i = b
	j = j4
	goto b
dr:
	ua = m.G5
	ub = m.Env.PyObject_SetItem(m, b, j2, ua)
	a = m.M
	j3 = ub
	goto ds
dt:
	uc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ud = m.G23
	ue = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[794])))
	if uc != ud {
		goto du
	}
	uf = m.G33
	ug = m.Env.PyDict_SetItem(m, b, j5, uf)
	a = m.M
	j6 = ug
dv:
	j7 = 0
	if j7 <= j6 {
		goto dw
	}
	h = 53
	i = b
	j = j7
	goto b
du:
	uh = m.G33
	ui = m.Env.PyObject_SetItem(m, b, j5, uh)
	a = m.M
	j6 = ui
	goto dv
dw:
	uj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uk = m.G23
	ul = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[796])))
	if uj != uk {
		goto dx
	}
	um = m.G5
	un = m.Env.PyDict_SetItem(m, b, j8, um)
	a = m.M
	j9 = un
dy:
	ka = 0
	if ka <= j9 {
		goto dz
	}
	h = 54
	i = b
	j = ka
	goto b
dx:
	uo = m.G5
	up = m.Env.PyObject_SetItem(m, b, j8, uo)
	a = m.M
	j9 = up
	goto dy
dz:
	uq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ur = m.G23
	us = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[797])))
	if uq != ur {
		goto dA
	}
	ut = m.G5
	uu = m.Env.PyDict_SetItem(m, b, kb, ut)
	a = m.M
	kc = uu
dB:
	kd = 0
	if kd <= kc {
		goto dC
	}
	h = 55
	i = b
	j = kd
	goto b
dA:
	uv = m.G5
	uw = m.Env.PyObject_SetItem(m, b, kb, uv)
	a = m.M
	kc = uw
	goto dB
dC:
	ux = *(*int32)(unsafe.Add(a, uint32(b)+4))
	uy = m.G23
	uz = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[799])))
	if ux != uy {
		goto dD
	}
	uA = m.G5
	uB = m.Env.PyDict_SetItem(m, b, ke, uA)
	a = m.M
	kf = uB
dE:
	ei = 0
	if ei <= kf {
		goto dF
	}
	h = 56
	i = b
	j = ei
	goto b
dD:
	uC = m.G5
	uD = m.Env.PyObject_SetItem(m, b, ke, uC)
	a = m.M
	kf = uD
	goto dE
dF:
	kg = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[774])))
	uF = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[727])))
	I = Fn4443(m, uE, uF, b)
	a = m.M
	if I == 0 {
		nS = ei
		goto aj
	}
	uG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	dw = 35
	uH = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[743])))
	bQ = Fn4439(m, uI)
	a = m.M
	if bQ == 0 {
		kh = 0
		y = I
		z = dw
		A = b
		B = kh
		C = kh
		goto f
	}
	uJ = m.G33
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = uJ
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dx
	uK = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[803])))
	if a7 == dx {
		y = I
		z = dw
		A = b
		B = bQ
		C = dx
		goto f
	}
	ki = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ki {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ki + 1
dG:
	cj = m.Env.PyObject_Vectorcall(m, bQ, c+52, int32(-2147483648), a7)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kj {
		goto a2
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kk
	if kk != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
a2:
	kl = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kl {
		goto a3
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = km
	if km != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
a3:
	if cj == 0 {
		l = I
		n = dw
		o = b
		p = dx
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = I
	kn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kn
	bR = Fn4444(m, cj, c+52, -2147483647)
	a = m.M
	ko = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ko {
		goto a4
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kp
	if kp != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
a4:
	if bR == 0 {
		l = I
		n = dw
		o = b
		p = kn
		goto c
	}
	kq = 0
	kr = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[724])))
	uM = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[774])))
	uN = m.Env.PyDict_SetItem(m, uL, uM, bR)
	a = m.M
	if !(kq <= uN) {
		b8 = I
		cT = 36
		cU = b
		cV = kq
		cW = 0
		cX = bR
		goto w
	}
	ks = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ks {
		goto a5
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kt
	if kt != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
a5:
	ku = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ku {
		goto a6
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kv
	if kv != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a6:
	kw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < kw {
		goto a7
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = kx
	if kx != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a7:
	uO = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[774])))
	bS = Fn4439(m, uP)
	a = m.M
	if bS == 0 {
		d = k
		e = 59
		goto a
	}
	uQ = m.G13
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = uQ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bS
	bT = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if bT == 0 {
		nP = bS
		goto a8
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ky {
		goto a9
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kz
	if kz != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
a9:
	uR = m.G16
	bU = Fn4445(m, uR, bT)
	a = m.M
	if bU == 0 {
		nO = bT
		goto ba
	}
	kA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kA {
		goto bb
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kB
	if kB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bU
	uS = m.G11
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = uS
	bV = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if bV == 0 {
		nP = bU
		goto a8
	}
	kC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kC {
		goto bc
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = kD
	if kD != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bc:
	uT = m.G23
	bW = Fn4445(m, uT, bV)
	a = m.M
	if bW == 0 {
		nO = bV
		goto ba
	}
	kE = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < kE {
		goto bd
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = kF
	if kF != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bd:
	kG = 0
	kH = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[724])))
	uV = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[804])))
	uW = m.Env.PyDict_SetItem(m, uU, uV, bW)
	a = m.M
	if kG <= uW {
		goto dH
	}
	h = 59
	i = bW
	j = kG
	goto b
a8:
	h = 59
	i = nP
	j = 0
	goto b
ba:
	D = nO
	E = 59
	F = 0
	goto g
dH:
	kI = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < kI {
		goto be
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = kJ
	if kJ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
be:
	ej = m.G1
	uX = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[724])))
	uY = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[805])))
	uZ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[732])))
	u0 = m.Env.PyDict_SetItem(m, uX, uY, uZ)
	a = m.M
	if !(0 <= u0) {
		d = k
		e = 60
		goto a
	}
	kK = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[806])))
	u2 = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[768])))
	g = Fn4442(m, u1, u2)
	a = m.M
	if g == 0 {
		d = k
		e = 63
		goto a
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u4 = m.G23
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[807])))
	kN = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[808])))
	if u3 != u4 {
		goto dI
	}
	u5 = m.Env.PyDict_SetItem(m, g, kN, kM)
	a = m.M
	kO = u5
dJ:
	ek = 0
	if ek <= kO {
		goto dK
	}
	h = 64
	i = g
	j = ek
	goto b
dI:
	u6 = m.Env.PyObject_SetItem(m, g, kN, kM)
	a = m.M
	kO = u6
	goto dJ
dK:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		h = 66
		i = g
		j = ek
		goto b
	}
	kP = 0
	el = 66
	kQ = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[764])))
	u8 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[771])))
	u9 = m.Env.PyDict_SetItem(m, J, u7, u8)
	a = m.M
	if u9 < kP {
		l = J
		n = el
		o = g
		p = kP
		goto c
	}
	em = 0
	kR = m.G1
	va = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[766])))
	vb = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[809])))
	vc = m.Env.PyDict_SetItem(m, J, va, vb)
	a = m.M
	if vc < em {
		l = J
		n = el
		o = g
		p = em
		goto c
	}
	ck = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[810])))
	ve = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[768])))
	vf = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[724])))
	vg = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[811])))
	ag = Fn4441(m, ck+753632, vd, ve, vf, vg)
	a = m.M
	if ag == 0 {
		l = J
		n = el
		o = g
		p = em
		goto c
	}
	vh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = J
	cl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cl {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cl + 1
	if cl == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cl
	if cl != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	vi = *(*int32)(unsafe.Add(a, uint32(g)+4))
	vj = m.G23
	vk = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[812])))
	if vi != vj {
		goto dL
	}
	vl = m.Env.PyDict_SetItem(m, g, kS, ag)
	a = m.M
	kT = vl
dM:
	kU = 0
	if kU <= kT {
		goto dN
	}
	ab = 66
	ac = g
	ad = 0
	ae = kU
	af = ag
	goto i
dL:
	vm = m.Env.PyObject_SetItem(m, g, kS, ag)
	a = m.M
	kT = vm
	goto dM
dN:
	kV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kV {
		goto bf
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kW
	if kW != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bf:
	kX = 69
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		aB = kX
		aC = g
		goto l
	}
	kY = 0
	kZ = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[766])))
	vo = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[813])))
	vp = m.Env.PyDict_SetItem(m, at, vn, vo)
	a = m.M
	if vp < kY {
		goto bg
	}
	cm = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[814])))
	vr = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[768])))
	vs = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[724])))
	vt = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[815])))
	ah = Fn4441(m, cm+753648, vq, vr, vs, vt)
	a = m.M
	if ah == 0 {
		goto bg
	}
	vu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = at
	cn = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cn {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cn + 1
	if cn == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = cn
	if cn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
F:
	vv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	vw = m.G23
	vx = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[816])))
	if vv != vw {
		goto dO
	}
	vy = m.Env.PyDict_SetItem(m, g, k0, ah)
	a = m.M
	k1 = vy
dP:
	k2 = 0
	if k2 <= k1 {
		goto dQ
	}
	y = ah
	z = 69
	A = g
	B = k2
	C = 0
	goto f
bg:
	ab = kX
	ac = g
	ad = 0
	ae = kY
	af = at
	goto i
dO:
	vz = m.Env.PyObject_SetItem(m, g, k0, ah)
	a = m.M
	k1 = vz
	goto dP
dQ:
	k3 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < k3 {
		goto bh
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = k4
	if k4 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bh:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		h = 72
		i = g
		j = 0
		goto b
	}
	k5 = 0
	en = 72
	k6 = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[817])))
	vB = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[818])))
	vC = m.Env.PyDict_SetItem(m, K, vA, vB)
	a = m.M
	if vC < k5 {
		l = K
		n = en
		o = g
		p = k5
		goto c
	}
	eo = 0
	k7 = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[766])))
	vE = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[795])))
	vF = m.Env.PyDict_SetItem(m, K, vD, vE)
	a = m.M
	if vF < eo {
		l = K
		n = en
		o = g
		p = eo
		goto c
	}
	co = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[819])))
	vH = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[768])))
	vI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[724])))
	vJ = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[820])))
	ai = Fn4441(m, co+753664, vG, vH, vI, vJ)
	a = m.M
	if ai == 0 {
		l = K
		n = en
		o = g
		p = eo
		goto c
	}
	vK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = K
	cp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cp {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cp + 1
	if cp == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cp
	if cp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	vL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	vM = m.G23
	vN = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[821])))
	if vL != vM {
		goto dR
	}
	vO = m.Env.PyDict_SetItem(m, g, k8, ai)
	a = m.M
	k9 = vO
dS:
	la = 0
	if la <= k9 {
		goto dT
	}
	ab = 72
	ac = g
	ad = 0
	ae = la
	af = ai
	goto i
dR:
	vP = m.Env.PyObject_SetItem(m, g, k8, ai)
	a = m.M
	k9 = vP
	goto dS
dT:
	lb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < lb {
		goto bi
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = lc
	if lc != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bi:
	ld = 63
	le = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[806])))
	vR = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[727])))
	a8 = Fn4443(m, vQ, vR, g)
	a = m.M
	if a8 == 0 {
		aB = ld
		aC = g
		goto l
	}
	vS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a8)
	a = m.M
	lf = 0
	lg = m.G1
	vT = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[724])))
	vU = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[806])))
	vV = m.Env.PyDict_SetItem(m, vT, vU, a8)
	a = m.M
	if !(lf <= vV) {
		ab = ld
		ac = g
		ad = 0
		ae = lf
		af = a8
		goto i
	}
	lh = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < lh {
		goto bj
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = li
	if li != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bj:
	lj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lj {
		goto bk
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lk
	if lk != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bk:
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		d = k
		e = 76
		goto a
	}
	ll = 0
	ep = 76
	lm = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[822])))
	vX = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[774])))
	vY = m.Env.PyDict_SetItem(m, L, vW, vX)
	a = m.M
	if vY < ll {
		b5 = ep
		b6 = L
		b7 = ll
		goto n
	}
	eq = 0
	ln = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[766])))
	v0 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[823])))
	v1 = m.Env.PyDict_SetItem(m, L, vZ, v0)
	a = m.M
	if v1 < eq {
		b5 = ep
		b6 = L
		b7 = eq
		goto n
	}
	cq = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[824])))
	v3 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[768])))
	v4 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[724])))
	v5 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[825])))
	au = Fn4441(m, cq+753680, v2, v3, v4, v5)
	a = m.M
	if au == 0 {
		b5 = ep
		b6 = L
		b7 = eq
		goto n
	}
	v6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = L
	cr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cr {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cr + 1
	if cr == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cr
	if cr != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
H:
	lo = 0
	lp = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[724])))
	v8 = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[824])))
	v9 = m.Env.PyDict_SetItem(m, v7, v8, au)
	a = m.M
	if lo <= v9 {
		goto dU
	}
	dz = 76
	dA = lo
	dB = au
I:
	nM = 0
	bk = dz
	bl = nM
	bm = dA
	bn = nM
	bo = dB
	goto t
n:
	nN = 0
	ab = b5
	ac = b6
	ad = nN
	ae = b7
	af = nN
	goto i
dU:
	lq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < lq {
		goto bl
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = lr
	if lr != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bl:
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		d = k
		e = 87
		goto a
	}
	ls = 0
	wa = m.G1
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+uint32(_consts[826])))
	wc = m.G5
	wd = m.Env.PyDict_SetItem(m, Z, wb, wc)
	a = m.M
	if wd < ls {
		goto bm
	}
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		goto bm
	}
	lt = 0
	lu = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[822])))
	wf = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[774])))
	wg = m.Env.PyDict_SetItem(m, N, we, wf)
	a = m.M
	if wg < lt {
		dy = lt
		goto v
	}
	lv = 0
	lw = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[826])))
	wi = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[827])))
	wj = m.Env.PyDict_SetItem(m, N, wh, wi)
	a = m.M
	if wj < lv {
		dy = lv
		goto v
	}
	er = 0
	lx = m.G1
	wk = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[766])))
	wl = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[758])))
	wm = m.Env.PyDict_SetItem(m, N, wk, wl)
	a = m.M
	if wm < er {
		dy = er
		goto v
	}
	cs = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[828])))
	wo = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[768])))
	wp = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[724])))
	wq = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[829])))
	aj = Fn4441(m, cs+753696, wn, wo, wp, wq)
	a = m.M
	if aj == 0 {
		dy = er
		goto v
	}
	wr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+68)) = Z
	ly = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ly {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ly + 1
dV:
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = N
	lz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lz {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = lz + 1
dW:
	lA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < lA {
		goto bn
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = lB
	if lB != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bn:
	lC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lC {
		goto bo
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lD
	if lD != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bo:
	lE = 0
	lF = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[724])))
	wt = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[828])))
	wu = m.Env.PyDict_SetItem(m, ws, wt, aj)
	a = m.M
	if lE <= wu {
		goto dX
	}
	D = aj
	E = 87
	F = lE
	goto g
bm:
	nL = 0
	bk = 87
	bl = ls
	bm = nL
	bn = nL
	bo = Z
	goto t
v:
	ab = 87
	ac = N
	ad = 0
	ae = dy
	af = Z
	goto i
dX:
	lG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lG {
		goto bp
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lH
	if lH != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bp:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		d = k
		e = 104
		goto a
	}
	es = 0
	bX = 104
	wv = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[830])))
	wx = m.G5
	wy = m.Env.PyDict_SetItem(m, w, ww, wx)
	a = m.M
	if wy < es {
		cM = w
		cN = bX
		cO = es
		goto r
	}
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		cM = w
		cN = bX
		cO = es
		goto r
	}
	lI = 0
	lJ = m.G1
	wz = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[822])))
	wA = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[774])))
	wB = m.Env.PyDict_SetItem(m, x, wz, wA)
	a = m.M
	if wB < lI {
		l = w
		n = bX
		o = x
		p = lI
		goto c
	}
	lK = 0
	lL = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[830])))
	wD = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[827])))
	wE = m.Env.PyDict_SetItem(m, x, wC, wD)
	a = m.M
	if wE < lK {
		l = w
		n = bX
		o = x
		p = lK
		goto c
	}
	et = 0
	lM = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[766])))
	wG = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[795])))
	wH = m.Env.PyDict_SetItem(m, x, wF, wG)
	a = m.M
	if wH < et {
		l = w
		n = bX
		o = x
		p = et
		goto c
	}
	ct = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[831])))
	wJ = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[768])))
	wK = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[724])))
	wL = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[832])))
	ak = Fn4441(m, ct+753712, wI, wJ, wK, wL)
	a = m.M
	if ak == 0 {
		l = w
		n = bX
		o = x
		p = et
		goto c
	}
	wM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+68)) = w
	lN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < lN {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = lN + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = x
	lO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < lO {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = lO + 1
dZ:
	lP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < lP {
		goto bq
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = lQ
	if lQ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bq:
	lR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < lR {
		goto br
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = lS
	if lS != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
br:
	lT = 0
	lU = m.G1
	wN = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[724])))
	wO = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[831])))
	wP = m.Env.PyDict_SetItem(m, wN, wO, ak)
	a = m.M
	if lT <= wP {
		goto d0
	}
	dz = 104
	dA = lT
	dB = ak
	goto I
r:
	nT = cM
	nU = cN
	nV = 0
	nW = cO
	goto cq
d0:
	lV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lV {
		goto bs
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = lW
	if lW != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bs:
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		d = k
		e = 128
		goto a
	}
	lX = 0
	lY = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[822])))
	wR = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[774])))
	wS = m.Env.PyDict_SetItem(m, al, wQ, wR)
	a = m.M
	if wS < lX {
		eO = lX
		goto J
	}
	eu = 0
	lZ = m.G1
	wT = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[766])))
	wU = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[795])))
	wV = m.Env.PyDict_SetItem(m, al, wT, wU)
	a = m.M
	if wV < eu {
		eO = eu
		goto J
	}
	cu = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[833])))
	wX = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[768])))
	wY = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[724])))
	wZ = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[834])))
	av = Fn4441(m, cu+753728, wW, wX, wY, wZ)
	a = m.M
	if av == 0 {
		eO = eu
		goto J
	}
	w0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = al
	cv = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cv {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cv + 1
	if cv == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cv
	if cv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
K:
	l1 = 0
	l2 = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[724])))
	w2 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[833])))
	w3 = m.Env.PyDict_SetItem(m, w1, w2, av)
	a = m.M
	if l1 <= w3 {
		goto d1
	}
	h = 128
	i = av
	j = l1
	goto b
J:
	nK = 0
	bk = 128
	bl = eO
	bm = nK
	bn = nK
	bo = al
	goto t
d1:
	l3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < l3 {
		goto bt
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = l4
	if l4 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bt:
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		d = k
		e = 135
		goto a
	}
	l5 = 0
	ev = 135
	l6 = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[822])))
	w5 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[774])))
	w6 = m.Env.PyDict_SetItem(m, O, w4, w5)
	a = m.M
	if w6 < l5 {
		b5 = ev
		b6 = O
		b7 = l5
		goto n
	}
	ew = 0
	l7 = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[766])))
	w8 = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[756])))
	w9 = m.Env.PyDict_SetItem(m, O, w7, w8)
	a = m.M
	if w9 < ew {
		b5 = ev
		b6 = O
		b7 = ew
		goto n
	}
	cw = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[835])))
	xb = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[768])))
	xc = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[724])))
	xd = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[836])))
	aw = Fn4441(m, cw+753744, xa, xb, xc, xd)
	a = m.M
	if aw == 0 {
		b5 = ev
		b6 = O
		b7 = ew
		goto n
	}
	xe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+76)) = O
	cx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cx {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cx + 1
	if cx == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cx
	if cx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
L:
	l8 = 0
	l9 = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[724])))
	xg = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[835])))
	xh = m.Env.PyDict_SetItem(m, xf, xg, aw)
	a = m.M
	if !(l8 <= xh) {
		dz = 135
		dA = l8
		dB = aw
		goto I
	}
	ma = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ma {
		goto bu
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = mb
	if mb != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bu:
	xi = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[746])))
	a9 = Fn4439(m, xj)
	a = m.M
	if a9 == 0 {
		d = k
		e = 142
		goto a
	}
	xk = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(xk)+uint32(_consts[805])))
	bY = Fn4439(m, xl)
	a = m.M
	if bY != 0 {
		goto d2
	}
	eL = 142
	eM = a9
bv:
	eN = 0
	aH = eL
	aI = eN
	aJ = eN
	aK = eN
	aL = eM
	goto o
d2:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bY
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ex
	xm = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[837])))
	if ba == ex {
		mk = bY
		ml = a9
		goto d3
	}
	mc = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < mc {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = mc + 1
d4:
	bb = m.Env.PyObject_Vectorcall(m, a9, c+52, int32(-2147483648), ba)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < md {
		goto bw
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = me
	if me != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bw:
	mf = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < mf {
		goto bx
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = mg
	if mg != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bx:
	mh = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < mh {
		goto by
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = mi
	if mi != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
by:
	if bb != 0 {
		goto d5
	}
	mj = 0
	mk = mj
	ml = mj
d3:
	aD = 142
	aE = ex
	aF = mk
	aG = ml
	goto m
d5:
	mm = 142
	am = m.Env.PyDict_New(m)
	a = m.M
	if am == 0 {
		S = bb
		T = mm
		goto h
	}
	mn = 0
	mo = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[838])))
	xo = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[806])))
	xp = m.Env.PyDict_SetItem(m, am, xn, xo)
	a = m.M
	if xp < mn {
		eK = mn
		goto M
	}
	ey = 0
	mp = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[766])))
	xr = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[795])))
	xs = m.Env.PyDict_SetItem(m, am, xq, xr)
	a = m.M
	if xs < ey {
		eK = ey
		goto M
	}
	cy = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[839])))
	xu = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[768])))
	xv = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[724])))
	xw = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[840])))
	bc = Fn4441(m, cy+753760, xt, xu, xv, xw)
	a = m.M
	if bc == 0 {
		eK = ey
		goto M
	}
	xx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+76)) = am
	cz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cz {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cz + 1
	if cz == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cz
	if cz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bc
	bZ = Fn4444(m, bb, c+52, -2147483647)
	a = m.M
	mq = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < mq {
		goto bz
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = mr
	if mr != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bz:
	ms = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < ms {
		goto bA
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = mt
	if mt != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bA:
	if bZ != 0 {
		goto d6
	}
	d = k
	e = 142
	goto a
M:
	nJ = 0
	b8 = bb
	cT = mm
	cU = nJ
	cV = nJ
	cW = am
	cX = eK
	goto w
d6:
	mu = 0
	mv = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[724])))
	xz = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[839])))
	xA = m.Env.PyDict_SetItem(m, xy, xz, bZ)
	a = m.M
	if !(mu <= xA) {
		dz = 142
		dA = mu
		dB = bZ
		goto I
	}
	mw = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < mw {
		goto bB
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = mx
	if mx != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bB:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		d = k
		e = 166
		goto a
	}
	my = 0
	mz = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[764])))
	xC = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[765])))
	xD = m.Env.PyDict_SetItem(m, an, xB, xC)
	a = m.M
	if xD < my {
		eJ = my
		goto O
	}
	ez = 0
	mA = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[766])))
	xF = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[795])))
	xG = m.Env.PyDict_SetItem(m, an, xE, xF)
	a = m.M
	if xG < ez {
		eJ = ez
		goto O
	}
	cA = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[841])))
	xI = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[768])))
	xJ = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[724])))
	xK = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[842])))
	ax = Fn4441(m, cA+753776, xH, xI, xJ, xK)
	a = m.M
	if ax == 0 {
		eJ = ez
		goto O
	}
	xL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+76)) = an
	cB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cB {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cB + 1
	if cB == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cB
	if cB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
P:
	mB = 0
	mC = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[724])))
	xN = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[841])))
	xO = m.Env.PyDict_SetItem(m, xM, xN, ax)
	a = m.M
	if mB <= xO {
		goto d7
	}
	D = ax
	E = 166
	F = mB
	goto g
O:
	nI = 0
	bk = 166
	bl = eJ
	bm = nI
	bn = nI
	bo = an
	goto t
d7:
	mD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < mD {
		goto bC
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = mE
	if mE != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bC:
	xP = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[746])))
	bd = Fn4439(m, xQ)
	a = m.M
	if bd == 0 {
		d = k
		e = 172
		goto a
	}
	xR = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[805])))
	b0 = Fn4439(m, xS)
	a = m.M
	if b0 == 0 {
		eL = 172
		eM = bd
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b0
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eA
	xT = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[837])))
	if be == eA {
		mN = b0
		mO = bd
		goto d8
	}
	mF = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < mF {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = mF + 1
d9:
	ao = m.Env.PyObject_Vectorcall(m, bd, c+52, int32(-2147483648), be)
	a = m.M
	mG = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < mG {
		goto bD
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = mH
	if mH != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bD:
	mI = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < mI {
		goto bE
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = mJ
	if mJ != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bE:
	mK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < mK {
		goto bF
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = mL
	if mL != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bF:
	if ao != 0 {
		goto ea
	}
	mM = 0
	mN = mM
	mO = mM
d8:
	aD = 172
	aE = eA
	aF = mN
	aG = mO
	goto m
ea:
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		U = 172
		V = ao
		goto j
	}
	mP = 0
	eB = 172
	mQ = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[838])))
	xV = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[806])))
	xW = m.Env.PyDict_SetItem(m, P, xU, xV)
	a = m.M
	if !(mP <= xW) {
		aH = eB
		aI = ao
		aJ = mP
		aK = 0
		aL = P
		goto o
	}
	eC = 0
	mR = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[766])))
	xY = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[795])))
	xZ = m.Env.PyDict_SetItem(m, P, xX, xY)
	a = m.M
	if !(eC <= xZ) {
		aH = eB
		aI = ao
		aJ = eC
		aK = 0
		aL = P
		goto o
	}
	cC = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[843])))
	x1 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[768])))
	x2 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[724])))
	x3 = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[844])))
	bf = Fn4441(m, cC+753792, x0, x1, x2, x3)
	a = m.M
	if bf == 0 {
		aH = eB
		aI = ao
		aJ = eC
		aK = 0
		aL = P
		goto o
	}
	x4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+76)) = P
	cD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cD {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cD + 1
	if cD == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cD
	if cD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bf
	b1 = Fn4444(m, ao, c+52, -2147483647)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mS {
		goto bG
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mT
	if mT != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bG:
	mU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < mU {
		goto bH
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = mV
	if mV != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bH:
	if b1 == 0 {
		d = k
		e = 172
		goto a
	}
	mW = 0
	mX = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[724])))
	x6 = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[843])))
	x7 = m.Env.PyDict_SetItem(m, x5, x6, b1)
	a = m.M
	if !(mW <= x7) {
		D = b1
		E = 172
		F = mW
		goto g
	}
	mY = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < mY {
		goto bI
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = mZ
	if mZ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bI:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		d = k
		e = 196
		goto a
	}
	m0 = 0
	eD = 196
	m1 = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[764])))
	x9 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[765])))
	ya = m.Env.PyDict_SetItem(m, Q, x8, x9)
	a = m.M
	if ya < m0 {
		cM = Q
		cN = eD
		cO = m0
		goto r
	}
	eE = 0
	m2 = m.G1
	yb = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[766])))
	yc = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[795])))
	yd = m.Env.PyDict_SetItem(m, Q, yb, yc)
	a = m.M
	if yd < eE {
		cM = Q
		cN = eD
		cO = eE
		goto r
	}
	cE = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[845])))
	yf = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[768])))
	yg = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[724])))
	yh = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[846])))
	ay = Fn4441(m, cE+753808, ye, yf, yg, yh)
	a = m.M
	if ay == 0 {
		cM = Q
		cN = eD
		cO = eE
		goto r
	}
	yi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = Q
	cF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cF {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cF + 1
	if cF == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cF
	if cF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
R:
	m3 = m.G1
	yj = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[724])))
	yk = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[845])))
	yl = m.Env.PyDict_SetItem(m, yj, yk, ay)
	a = m.M
	if !(0 <= yl) {
		U = 196
		V = ay
		goto j
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < m4 {
		goto bJ
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = m5
	if m5 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bJ:
	ym = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[746])))
	bg = Fn4439(m, yn)
	a = m.M
	if bg == 0 {
		d = k
		e = 202
		goto a
	}
	yo = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[805])))
	b2 = Fn4439(m, yp)
	a = m.M
	if b2 == 0 {
		eL = 202
		eM = bg
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b2
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = eF
	yq = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[837])))
	if bh == eF {
		ne = b2
		nf = bg
		goto eb
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < m6 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = m6 + 1
ec:
	bi = m.Env.PyObject_Vectorcall(m, bg, c+52, int32(-2147483648), bh)
	a = m.M
	m7 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < m7 {
		goto bK
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = m8
	if m8 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bK:
	m9 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < m9 {
		goto bL
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = na
	if na != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bL:
	nb = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < nb {
		goto bM
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = nc
	if nc != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bM:
	if bi != 0 {
		goto ed
	}
	nd = 0
	ne = nd
	nf = nd
eb:
	aD = 202
	aE = eF
	aF = ne
	aG = nf
	goto m
ed:
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		ng = 0
		bp = 202
		bq = ng
		br = bi
		bs = ng
		goto u
	}
	nh = 0
	ni = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[838])))
	ys = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[806])))
	yt = m.Env.PyDict_SetItem(m, ap, yr, ys)
	a = m.M
	if yt < nh {
		eI = nh
		goto S
	}
	eG = 0
	nj = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[766])))
	yv = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[795])))
	yw = m.Env.PyDict_SetItem(m, ap, yu, yv)
	a = m.M
	if yw < eG {
		eI = eG
		goto S
	}
	cG = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[847])))
	yy = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[768])))
	yz = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[724])))
	yA = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[848])))
	bj = Fn4441(m, cG+753824, yx, yy, yz, yA)
	a = m.M
	if bj == 0 {
		eI = eG
		goto S
	}
	yB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+76)) = ap
	cH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cH {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cH + 1
	if cH == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = cH
	if cH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bj
	b3 = Fn4444(m, bi, c+52, -2147483647)
	a = m.M
	nk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < nk {
		goto bN
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = nl
	if nl != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bN:
	nm = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < nm {
		goto bO
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = nn
	if nn != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bO:
	if b3 != 0 {
		goto ee
	}
	d = k
	e = 202
	goto a
S:
	aH = 202
	aI = eI
	aJ = bi
	aK = 0
	aL = ap
	goto o
ee:
	no = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[724])))
	yD = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[847])))
	yE = m.Env.PyDict_SetItem(m, yC, yD, b3)
	a = m.M
	if !(0 <= yE) {
		U = 202
		V = b3
		goto j
	}
	np = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < np {
		goto bP
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = nq
	if nq != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bP:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		d = k
		e = 234
		goto a
	}
	eH = 234
	nr = m.G1
	yF = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[764])))
	yG = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[765])))
	yH = m.Env.PyDict_SetItem(m, R, yF, yG)
	a = m.M
	if yH < 0 {
		U = eH
		V = R
		goto j
	}
	ns = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[766])))
	yJ = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[795])))
	yK = m.Env.PyDict_SetItem(m, R, yI, yJ)
	a = m.M
	if yK < 0 {
		U = eH
		V = R
		goto j
	}
	cI = m.G1
	yL = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[849])))
	yM = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[768])))
	yN = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[724])))
	yO = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[850])))
	az = Fn4441(m, cI+753840, yL, yM, yN, yO)
	a = m.M
	if az == 0 {
		U = eH
		V = R
		goto j
	}
	yP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = R
	cJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cJ {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cJ + 1
	if cJ == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cJ
	if cJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
U:
	nt = 0
	nu = m.G1
	yQ = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[724])))
	yR = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[849])))
	yS = m.Env.PyDict_SetItem(m, yQ, yR, az)
	a = m.M
	if !(nt <= yS) {
		bp = 234
		bq = nt
		br = az
		bs = 0
		goto u
	}
	nv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < nv {
		goto bQ
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = nw
	if nw != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bQ:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		d = k
		e = 240
		goto a
	}
	nx = 0
	ny = 240
	nz = m.G1
	yT = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[822])))
	yU = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[774])))
	yV = m.Env.PyDict_SetItem(m, aa, yT, yU)
	a = m.M
	if !(nx <= yV) {
		bp = ny
		bq = nx
		br = aa
		bs = 0
		goto u
	}
	nA = m.G1
	yW = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[766])))
	yX = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[784])))
	yY = m.Env.PyDict_SetItem(m, aa, yW, yX)
	a = m.M
	if yY < 0 {
		goto bR
	}
	cK = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[851])))
	y0 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[768])))
	y1 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[724])))
	y2 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[852])))
	aA = Fn4441(m, cK+753856, yZ, y0, y1, y2)
	a = m.M
	if aA == 0 {
		goto bR
	}
	y3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+76)) = aa
	cL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cL {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cL + 1
	if cL == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cL
	if cL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	nB = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[724])))
	y5 = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[851])))
	y6 = m.Env.PyDict_SetItem(m, y4, y5, aA)
	a = m.M
	if 0 <= y6 {
		goto ef
	}
	U = 240
	V = aA
	goto j
bR:
	nH = 0
	bp = ny
	bq = nH
	br = aa
	bs = nH
	goto u
ef:
	nC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < nC {
		goto bS
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = nD
	if nD != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bS:
	b4 = m.Env.PyDict_New(m)
	a = m.M
	if b4 == 0 {
		goto e
	}
	nE = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[724])))
	y8 = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[853])))
	y9 = m.Env.PyDict_SetItem(m, y7, y8, b4)
	a = m.M
	if !(0 <= y9) {
		U = 1
		V = b4
		goto j
	}
	nF = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < nF {
		goto k
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = nG
	if nG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	goto k
bX:
	zh = m.Env.PyErr_Occurred(m)
	a = m.M
	if zh != 0 {
		goto k
	}
	zi = m.G1
	zj = m.G3
	zk = *(*int32)(unsafe.Add(a, uint32(zj)))
	m.Env.PyErr_SetString(m, zk, zi+20224)
	a = m.M
	goto k
bZ:
	oj = 0
	goto b0
}
