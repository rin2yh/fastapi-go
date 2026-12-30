//go:build !arm64 && !amd64

package p80

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p79"
	"unsafe"
)

func Fn407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cn, fI, b, fJ, bb, bc, co, fK, fL, S, fM, bd, cp, fN, be, cq int32
	var T, fO, cr, cs, fP, fQ, fR, ct, cu, bf, cv, bg, az, ac, U, cw int32
	var E, fS, bh, F, fT, cx, bi, cy, bj, cz, fU, i, aA, j, bk, fV int32
	var fW, k, cA, cB, fX, fY, e, cC, cD, z, cE, fZ, f0, cF, cG, aB int32
	var cH, f1, cI, bl, cJ, cK, ad, f2, f3, f4, f5, cL, cM, f6, f7, f8 int32
	var aC, cN, bm, cO, cP, cQ, bn, ae, af, cR, cS, l, cT, cU, f9, bo int32
	var s, ag, ga, gb, cV, cW, cX, cY, cZ, t, u, aD, c0, c1, c2, aE int32
	var c3, c4, c5, c6, c7, c8, c9, bp, da, db, dc, gc, dd, de, gd, ge int32
	var gf, bq, ah, ai, df, dg, dh, di, dj, dk, dl, dm, dn, v, do, gg int32
	var h, gh, G, gi, p, gj, gk, gl, aj, br, bs, dp, dq, bt, bu, dr int32
	var bv, gm, bw, ds, gn, dt, bx, du, by, bz, dv, dw, bA, dx, gp, n int32
	var aF, gq, gr, dy, dz, aG, dA, dB, dC, dD, aH, dE, dF, dG, dH, dI int32
	var dJ, aI, gs, gt, o, dK, gu, dL, gv, dM, gw, gx, w, aJ, gy, dN int32
	var gz, dO, gA, gB, f, bB, dP, dQ, dR, gC, gD, dS, dT, aK, aL, gE int32
	var dU, d, bC, dV, dW, r, q, H, gF, gG, dX, gH, bD, dY, bE, dZ int32
	var d0, bF, bG, d1, d2, gI, gJ, gK, d3, d4, gL, bH, d5, gM, gN, ak int32
	var d6, d7, g, d8, d9, ea, eb, gO, gP, al, am, ec, ed, bI, bJ, ee int32
	var ef, I, aM, A, aN, gQ, c, eg, eh, ei, ej, ek, el, gR, gS, gT int32
	var gU, em, en, gV, an, gW, gX, bK, gY, gZ, g0, g1, eo, ep, x, g2 int32
	var g3, g4, g5, g6, bL, eq, er, es, et, eu, g7, g8, V, ev, ew, ex int32
	var aO, ey, ez, eA, eB, W, eC, eD, eE, eF, eG, J, B, eH, g9, bM int32
	var ha, ao, eI, eJ, hb, hc, hd, eK, y, he, hf, bN, bO, eL, eM, eN int32
	var eO, ap, X, eP, eQ, eR, eS, eT, eU, eV, bP, eW, eX, aP, bQ, bR int32
	var bS, bT, eY, eZ, e0, aq, ar, as, at, Y, Z, aa, ab, e1, e2, e3 int32
	var aQ, au, av, aw, e4, aR, e5, e6, e7, e8, bU, e9, fa, C, fb, fc int32
	var fd, fe, ff, fg, fh, fi, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, fj, fk, fl, fm, fn, fo, fp, b9, ca, cb, cc, cd int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, fq, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, a1, a2, a3, a4, a5, a6, a7, a8, a9, fr, fs, K, D int32
	var L, N, O, P, Q, R, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC int32
	var fD, fE, ba, fF, fG, fH, ax, ay int32
	var hg int64
	_, _, _, _ = fR, f5, f8, gf
	cn = 0
	fI = m.G0
	b = fI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cn
	fJ = m.G1
	hg = *(*int64)(unsafe.Add(a, uint32(fJ)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hg
	if l3 == cn {
		goto P
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bb <= -1 {
		goto d
	}
	if bb == 0 {
		goto P
	}
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto ay
	default:
	}
az:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 65927
	fO = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fO
	if -1 < l2 {
		goto aA
	}
	cr = T + 7219
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cr
	if -1 < l2 {
		goto aC
	}
	cs = T + 27635
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cs
	fP = m.G15
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = m.Env.PyErr_Format(m, fQ, T+124861, b)
	a = m.M
d:
	fH = m.G1
	Fn249(m, fH+65920, 565, fH+3523)
	a = m.M
	ax = b
	ay = 0
f:
	m.G0 = ax + 96
	return ay
R:
	cw = b + 84
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(E)+92))
	bh = fS
aE:
	F = *(*int32)(unsafe.Add(a, uint32(bh)))
	if F == 0 {
		goto aF
	}
	fT = m.G5
	if F != fT {
		goto aG
	}
aF:
	cx = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if cx != 0 {
		bh = cx
		goto aE
	}
	bi = 0
	i = bi
	aA = bi
	j = bi
aH:
	bk = 0
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[1])))
	k = Fn242(m, fW, bk, bk)
	a = m.M
	if k != 0 {
		goto aI
	}
	v = 568
b:
	do = *(*int32)(unsafe.Add(a, uint32(E)+88))
	if do == 0 {
		h = bk
		goto aJ
	}
	gg = *(*int32)(unsafe.Add(a, uint32(do)+4))
	h = gg
aJ:
	gh = m.G3
	G = *(*int32)(unsafe.Add(a, uint32(gh)))
	gi = m.G4
	if h == G {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(gi)))
	if h == p {
		goto g
	}
	gj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+84))
	if -1 < gk {
		goto S
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if gl&64 == 0 {
		goto S
	}
	if G == 0 {
		goto aK
	}
	aj = 1
	if h == G {
		n = aj
		goto a
	}
	if h == p {
		n = aj
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if br != 0 {
		goto aL
	}
	bs = h
aM:
	if bs == 0 {
		goto aN
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bs)+128))
	if dp != G {
		bs = dp
		goto aM
	}
	n = aj
a:
	aF = n
p:
	dy = aF
aO:
	if dy != 0 {
		goto g
	}
	dz = 0
	au = dz
	av = v
	aw = dz
aP:
	e4 = *(*int32)(unsafe.Add(a, uint32(E)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = aA
	if aR == 0 {
		goto q
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e5 {
		goto q
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e6
	if e6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
q:
	if i == 0 {
		goto r
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e7 {
		goto r
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e8
	if e8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	bU = 0
	if j == bU {
		b9 = au
		ca = bU
		cb = av
		cc = aw
		goto s
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e9 {
		b9 = au
		ca = bU
		cb = av
		cc = aw
		goto s
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fa
	C = 0
	if fa != 0 {
		aS = C
		aT = b
		aU = au
		aV = C
		aW = C
		aX = k
		aY = av
		aZ = aw
		a0 = C
		goto t
	}
	fb = C
	fc = C
	fd = au
	fe = j
	ff = C
	fg = av
	fh = aw
	fi = C
aQ:
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
	bV = fb
	bW = fc
	bX = fd
	bY = ff
	bZ = fg
	b0 = fh
	b1 = fi
T:
	b2 = bW
	b3 = bX
	b4 = bV
	b5 = bY
	b6 = bZ
	b7 = b0
	b8 = b1
U:
	fj = b2
	fk = b3
	fl = b4
	fm = b5
	fn = b6
	fo = b7
	fp = b8
aR:
	aS = fj
	aT = b
	aU = fk
	aV = fl
	aW = fm
	aX = k
	aY = fn
	aZ = fo
	a0 = fp
t:
	fq = m.G1
	Fn249(m, fq+65920, aY, fq+3523)
	a = m.M
	ce = aS
	cf = aT
	cg = aU
	ch = aV
	ci = 0
	cj = aW
	ck = aX
	cl = aZ
	cm = a0
aS:
	if ck == 0 {
		K = ce
		D = cf
		L = cg
		N = ch
		O = ci
		P = cj
		Q = cl
		R = cm
		goto u
	}
	a1 = ce
	a2 = cf
	a3 = cg
	a4 = ch
	a5 = ci
	a6 = cj
	a7 = ck
	a8 = cl
	a9 = cm
aT:
	fr = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fr {
		K = a1
		D = a2
		L = a3
		N = a4
		O = a5
		P = a6
		Q = a8
		R = a9
		goto u
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fs
	if fs != 0 {
		K = a1
		D = a2
		L = a3
		N = a4
		O = a5
		P = a6
		Q = a8
		R = a9
		goto u
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	K = a1
	D = a2
	L = a3
	N = a4
	O = a5
	P = a6
	Q = a8
	R = a9
u:
	if L == 0 {
		goto v
	}
	ft = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ft {
		goto v
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fu
	if fu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
v:
	if Q == 0 {
		goto w
	}
	fv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fv {
		goto w
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fw
	if fw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	if R == 0 {
		goto x
	}
	fx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fx {
		goto x
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fy
	if fy != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
x:
	if K == 0 {
		goto y
	}
	fz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fz {
		goto y
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fA
	if fA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	if N == 0 {
		goto z
	}
	fB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fB {
		goto z
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fC
	if fC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
z:
	if P == 0 {
		goto A
	}
	fD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fD {
		goto A
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fE
	if fE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
A:
	ba = *(*int32)(unsafe.Add(a, uint32(D)+76))
	if ba == 0 {
		ax = D
		ay = O
		goto f
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fF {
		ax = D
		ay = O
		goto f
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fG
	if fG != 0 {
		ax = D
		ay = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	ax = D
	ay = O
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	U = ac
	goto R
B:
	*(*int32)(unsafe.Add(a, uint32(az))) = bg + 1
	ac = az
	goto h
aU:
	bf = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741824 <= cv {
		ac = bf
		goto h
	}
	bg = cv
	az = bf
	goto B
aV:
	if S == 0 {
		goto d
	}
	ct = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ct {
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cu
	if cu != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
P:
	switch l2 {
	case 0:
		goto aW
	case 1:
		goto aU
	default:
		goto az
	}
Q:
	fK = m.G1
	fL = Fn346(m, l3, l1+l2<<2, b+80, b+76, l2, bb, fK+65927)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if fL < 0 {
		goto aV
	}
	if S != 0 {
		U = S
		goto R
	}
	fM = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[2])))
	cp = *(*int32)(unsafe.Add(a, uint32(bd)))
	if cp < 1073741824 {
		bg = cp
		az = bd
		goto B
	}
	ac = bd
	goto h
ay:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	co = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < co {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = co + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	goto Q
aW:
	fN = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[2])))
	cq = *(*int32)(unsafe.Add(a, uint32(be)))
	if cq < 1073741824 {
		bg = cq
		az = be
		goto B
	}
	ac = be
	goto h
aA:
	cr = T + 6745
	goto aB
aC:
	cs = T + 125320
	goto aD
aG:
	cy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cy {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cy + 1
aY:
	bj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cz {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cz + 1
aZ:
	fU = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	i = bj
	aA = F
	j = fU
	goto aH
s:
	cd = 0
	aS = cd
	aT = b
	aU = b9
	aV = cd
	aW = ca
	aX = k
	aY = cb
	aZ = cc
	a0 = cd
	goto t
aI:
	cA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cA {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cA + 1
a0:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cB
	fX = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	e = m.Env.PyObject_VectorcallMethod(m, fY, b+80, int32(-2147483647), cB)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cC {
		goto V
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cD
	if cD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	z = 569
	if e == 0 {
		v = z
		goto b
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fZ = m.G13
	if cE == fZ {
		goto a1
	}
	f0 = m.G14
	if cE != f0 {
		goto a2
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cF != 2 {
		ad = cF
		goto W
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cH {
		cI = cG
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cH + 1
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cI = f1
a3:
	bl = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if cJ <= 1073741823 {
		cP = aB
		cQ = cJ
		bn = bl
		goto X
	}
	ae = aB
	af = bl
Y:
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cR {
		t = ae
		u = af
		goto i
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cS
	if cS == 0 {
		cX = e
		cY = ae
		cZ = af
		goto Z
	}
	t = ae
	u = af
i:
	aD = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aD != 0 {
		goto a4
	}
	au = t
	av = 575
	aw = u
	goto aP
aa:
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	v = z
	goto b
j:
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dl {
		v = z
		goto b
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dm
	if dm != 0 {
		v = z
		goto b
	}
	dn = e
	goto aa
ab:
	df = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < df {
		goto ac
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dg
	if dg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	if ai == 0 {
		goto C
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dh {
		goto C
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = di
	if di != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
C:
	if ah == 0 {
		v = z
		goto b
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dj {
		v = z
		goto b
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dk
	if dk != 0 {
		v = z
		goto b
	}
	dn = ah
	goto aa
ad:
	db = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < db {
		goto ae
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dc
	if dc != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	gc = Fn256(m)
	a = m.M
	if gc != 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = da
	dd = m.G1
	if s != 0 {
		goto a6
	}
	de = 27635
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dd + de
	gd = m.G9
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, dd+53039, b+64)
	a = m.M
a5:
	bq = 0
	if s == bq {
		v = z
		goto b
	}
	ah = bq
	ai = bq
	goto ab
Z:
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	t = cY
	u = cZ
	goto i
a2:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l == 0 {
		goto j
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cT {
		goto af
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cU
	if cU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
af:
	f9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(f9)+112))
	s = m.T0[bo].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if s != 0 {
		goto a8
	}
	da = 0
	goto ad
X:
	*(*int32)(unsafe.Add(a, uint32(bn))) = cQ + 1
	ae = cP
	af = bn
	goto Y
a9:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cN {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cN + 1
ba:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741824 <= cO {
		ae = aC
		af = bm
		goto Y
	}
	cP = aC
	cQ = cO
	bn = bm
	goto X
W:
	if ad < 3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	f2 = m.G1
	f3 = m.G9
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = m.Env.PyErr_Format(m, f4, f2+124945, b+32)
	a = m.M
	goto j
a1:
	cK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cK == 2 {
		goto a9
	}
	ad = cK
	goto W
bb:
	if ad < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	cL = m.G1
	if ad == 1 {
		goto bc
	}
	cM = 27635
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cL + cM
	f6 = m.G9
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, cL+53039, b+48)
	a = m.M
	goto j
bc:
	cM = 125320
	goto bd
a8:
	ag = m.T0[bo].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if ag == 0 {
		da = 1
		goto ad
	}
	ga = m.T0[bo].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	gb = Fn257(m, ga, 2)
	a = m.M
	if !(0 <= gb) {
		ah = l
		ai = ag
		goto ab
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cV {
		t = s
		u = ag
		goto i
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cW
	if cW != 0 {
		t = s
		u = ag
		goto i
	}
	cX = l
	cY = s
	cZ = ag
	goto Z
a4:
	c0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c0 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = c0 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = t
	c1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c1 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c1 + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = u
	c2 = *(*int32)(unsafe.Add(a, uint32(E)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aA
	if aE == 0 {
		goto D
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c3 {
		goto D
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c4
	if c4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
D:
	if i == 0 {
		goto E
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c5 {
		goto E
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = c6
	if c6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	c7 = 0
	if j == c7 {
		goto F
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < c8 {
		goto F
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = c9
	if c9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	bp = 0
	a1 = bp
	a2 = b
	a3 = t
	a4 = bp
	a5 = aD
	a6 = bp
	a7 = k
	a8 = u
	a9 = c7
	goto aT
a6:
	de = 125320
	goto a7
g:
	aG = *(*int32)(unsafe.Add(a, uint32(E)+88))
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = dA
	if aG == dA {
		goto G
	}
	dB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dB {
		goto G
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dC
	if dC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
G:
	dD = *(*int32)(unsafe.Add(a, uint32(E)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = aA
	if aH == 0 {
		goto H
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dE {
		goto H
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dF
	if dF != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
H:
	if i == 0 {
		goto I
	}
	dG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dG {
		goto I
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dH
	if dH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	if j == 0 {
		goto J
	}
	dI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dI {
		goto J
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ
	if dJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	aI = 0
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[4])))
	o = Fn242(m, gt, aI, aI)
	a = m.M
	if o != 0 {
		goto bg
	}
	dK = 0
	b9 = aI
	ca = dK
	cb = 578
	cc = dK
	goto s
S:
	gq = m.Env.PyErr_GivenExceptionMatches(m, h, G)
	a = m.M
	if gq != 0 {
		goto g
	}
	gr = m.Env.PyErr_GivenExceptionMatches(m, h, p)
	a = m.M
	dy = gr
	goto aO
aK:
	dt = 1
	if h == p {
		n = dt
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if bx == 0 {
		goto bh
	}
	du = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if 1 <= du {
		goto bi
	}
	aF = 0
	goto p
aN:
	gm = m.G24
	if G == gm {
		n = aj
		goto a
	}
	bw = h
bj:
	if bw == 0 {
		goto bk
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bw)+128))
	if ds != p {
		bw = ds
		goto bj
	}
	n = aj
	goto a
aL:
	dq = *(*int32)(unsafe.Add(a, uint32(br)+8))
	if !(1 <= dq) {
		aF = 0
		goto p
	}
	bt = br + 16
	bu = dq + -1
bl:
	dr = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = base.B2i32(dr == G) | base.B2i32(dr == p)
	if bv != 0 {
		n = bv
		goto a
	}
	if bu != 0 {
		bt = bt + 4
		bu = bu + -1
		goto bl
	}
	n = bv
	goto a
bk:
	gn = m.G24
	aF = base.B2i32(p == gn)
	goto p
bh:
	bA = h
bm:
	if bA == 0 {
		goto bn
	}
	dx = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if dx != p {
		bA = dx
		goto bm
	}
	n = dt
	goto a
bi:
	by = bx + 16
	bz = du + -1
bo:
	dv = *(*int32)(unsafe.Add(a, uint32(by)))
	dw = base.B2i32(dv == p)
	if dv == p {
		n = dw
		goto a
	}
	if bz != 0 {
		by = by + 4
		bz = bz + -1
		goto bo
	}
	n = dw
	goto a
bn:
	gp = m.G24
	n = base.B2i32(p == gp)
	goto a
bg:
	gu = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[5])))
	gv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(gv)+72))
	if dM == 0 {
		goto bp
	}
	gw = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, o, dL)
	a = m.M
	w = gw
bq:
	if w != 0 {
		goto br
	}
	aJ = 0
	fj = aJ
	fk = aI
	fl = aJ
	fm = aJ
	fn = 579
	fo = aJ
	fp = o
	goto aR
bp:
	gx = m.Env.PyObject_GetAttr(m, o, dL)
	a = m.M
	w = gx
	goto bq
br:
	gy = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[6])))
	gz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(gz)+72))
	if dO == 0 {
		goto bs
	}
	gA = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, w, dN)
	a = m.M
	f = gA
bt:
	if f != 0 {
		goto bu
	}
	bB = 0
	aP = w
	bQ = bB
	bR = bB
	bS = bB
	bT = 579
bv:
	eY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eY {
		goto ag
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eZ
	if eZ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ag:
	if bS != 0 {
		aq = bQ
		ar = bR
		as = bS
		at = bT
		goto e
	}
	e0 = 0
	b2 = f
	b3 = e0
	b4 = bR
	b5 = bQ
	b6 = bT
	b7 = e0
	b8 = o
	goto U
bs:
	gB = m.Env.PyObject_GetAttr(m, w, dN)
	a = m.M
	f = gB
	goto bt
k:
	e1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if e1 <= 1073741823 {
		goto bw
	}
	e2 = 0
	bV = Y
	bW = f
	bX = e2
	bY = aa
	bZ = ab
	b0 = e2
	b1 = o
	goto T
e:
	Y = ar
	Z = as
	aa = aq
	ab = at
	goto k
bu:
	dP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dP {
		goto ah
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dQ
	if dQ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	dR = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gC = m.G14
	if dR == gC {
		goto bx
	}
	gD = m.G13
	if dR != gD {
		goto by
	}
bx:
	dS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dS {
		dT = 0
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dS + 1
	dT = 0
bz:
	d = U
	bC = dT
	dV = 0
bA:
	dW = 0
	r = dW
	q = dW
	H = dV
bB:
	if bC != 0 {
		goto bC
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gG = m.G14
	dX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gF != gG {
		goto bD
	}
	if dX <= H {
		goto l
	}
	gH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(gH+H<<2)))
	dY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if dY < 1073741824 {
		d0 = dY
		bF = bD
		goto ai
	}
	bG = bD
aj:
	g = bG
	d8 = H + 1
bE:
	if r == 0 {
		goto K
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d9 {
		goto K
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ea
	if ea != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	eb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eb {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eb + 1
bF:
	gO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gP = m.G12
	if gO == gP {
		goto bG
	}
	I = f
	aM = -2147483646
	A = 0
	aN = cw
L:
	gQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gQ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	c = Fn253(m, I, aN, aM)
	a = m.M
	if A == 0 {
		goto M
	}
	eg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eg {
		goto M
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eh
	if eh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	ei = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ei {
		goto ak
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ej
	if ej != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ak:
	if c != 0 {
		goto bH
	}
	Y = g
	Z = d
	aa = q
	ab = 581
	goto k
c:
	eH = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[7])))
	bM = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[8])))
	ha = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bM, ha)
	a = m.M
	if ao == 0 {
		goto bI
	}
	eI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eI {
		y = ao
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = eI + 1
	y = ao
al:
	he = *(*int32)(unsafe.Add(a, uint32(y)+4))
	hf = m.G12
	if he == hf {
		goto bJ
	}
	ap = y
	X = 0
	eP = -2147483647
	eQ = cw
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	eR = Fn253(m, ap, eQ, eP)
	a = m.M
	if X == 0 {
		goto N
	}
	eS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eS {
		goto N
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eT
	if eT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
N:
	eU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eU {
		goto am
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eV
	if eV != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
am:
	bP = 0
	if eR == bP {
		goto bL
	}
	ce = f
	cf = b
	cg = bP
	ch = J
	ci = eR
	cj = B
	ck = k
	cl = 0
	cm = o
	goto aS
an:
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
	J = eE
	B = eF
	goto c
m:
	eC = *(*int32)(unsafe.Add(a, uint32(d)))
	if eC <= 1073741823 {
		goto bM
	}
	J = g
	B = W
	goto c
n:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = et + 1
bN:
	eu = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	V = m.Env.PyObject_VectorcallMethod(m, g8, b+80, int32(-2147483646), int32(0))
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ev {
		goto ao
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ew
	if ew != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	if V != 0 {
		goto bO
	}
	aq = c
	ar = g
	as = d
	at = 584
	goto e
ap:
	if es != 0 {
		goto n
	}
	W = c
	goto m
o:
	ep = 583
	x = m.Env.PyObject_RichCompare(m, g, an, int32(2))
	a = m.M
	if x == 0 {
		aq = c
		ar = g
		as = d
		at = ep
		goto e
	}
	g2 = m.G18
	if x == g2 {
		goto aq
	}
	g3 = m.G17
	if x == g3 {
		goto aq
	}
	g4 = m.G5
	if x != g4 {
		goto bP
	}
aq:
	g5 = m.G18
	bL = base.B2i32(x == g5)
bQ:
	eq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eq {
		goto ar
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = er
	if er != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ar:
	if bL < 0 {
		aq = c
		ar = g
		as = d
		at = ep
		goto e
	}
	es = bL
	goto ap
bR:
	eo = 0
	Y = eo
	Z = aK
	aa = eo
	ab = 580
	goto k
by:
	aK = m.Env.PyObject_GetIter(m, U)
	a = m.M
	if aK == 0 {
		aL = 0
		b2 = f
		b3 = aL
		b4 = aL
		b5 = aL
		b6 = 580
		b7 = aL
		b8 = o
		goto U
	}
	gE = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(gE)+112))
	if dU == 0 {
		goto bR
	}
	d = aK
	bC = dU
	dV = -1
	goto bA
bS:
	gV = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[11])))
	gW = m.G5
	if an != gW {
		goto bT
	}
	gX = m.G5
	if g != gX {
		goto o
	}
	goto n
l:
	d3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d3 {
		goto as
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = d4
	if d4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	gL = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[12])))
	d5 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < d5 {
		ak = bH
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = d5 + 1
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[12])))
	ak = gN
bU:
	if q == 0 {
		J = r
		B = ak
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d6 {
		J = r
		B = ak
		goto c
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d7
	if d7 == 0 {
		eE = r
		eF = ak
		eG = q
		goto an
	}
	J = r
	B = ak
	goto c
bC:
	d1 = m.T0[bC].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if d1 != 0 {
		g = d1
		d8 = H
		goto bE
	}
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto l
	}
	gI = m.G25
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = Fn270(m, d2, gJ)
	a = m.M
	if gK != 0 {
		goto bV
	}
	Y = r
	Z = d
	aa = q
	ab = 580
	goto k
ai:
	*(*int32)(unsafe.Add(a, uint32(bF))) = d0 + 1
	bG = bF
	goto aj
bD:
	if dX <= H {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d+16+H<<2)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dZ {
		bG = bE
		goto aj
	}
	d0 = dZ
	bF = bE
	goto ai
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
bG:
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ec {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ec + 1
bW:
	ed = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ed {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ed + 1
bX:
	bI = 3
	bJ = b + 80
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ee {
		I = al
		aM = bI
		A = am
		aN = bJ
		goto L
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ef
	if ef != 0 {
		I = al
		aM = bI
		A = am
		aN = bJ
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	I = al
	aM = bI
	A = am
	aN = bJ
	goto L
bH:
	if q == 0 {
		goto O
	}
	ek = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ek {
		goto O
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = el
	if el != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	gR = m.G18
	if c == gR {
		goto at
	}
	gS = m.G17
	if c == gS {
		goto at
	}
	gT = m.G5
	if c != gT {
		goto bY
	}
at:
	gU = m.G18
	en = base.B2i32(c == gU)
bZ:
	if en == 0 {
		r = g
		q = c
		H = d8
		goto bB
	}
	goto bS
bY:
	em = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= em {
		en = em
		goto bZ
	}
	aq = c
	ar = g
	as = d
	at = 582
	goto e
bT:
	bK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gY = m.G10
	if bK == gY {
		goto o
	}
	gZ = m.G26
	if bK != gZ {
		goto b0
	}
	if g == an {
		goto n
	}
	goto o
b0:
	g0 = m.G27
	if bK != g0 {
		goto o
	}
	if g == an {
		goto n
	}
	g1 = m.Env.PyUnicode_Equal(m, g, an)
	a = m.M
	es = base.B2i32(g1 != 0)
	goto ap
bP:
	g6 = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	bL = g6
	goto bQ
bO:
	ex = 0
	aO = Fn378(m, V, ex, ex)
	a = m.M
	if aO == 0 {
		aP = V
		bQ = c
		bR = g
		bS = d
		bT = 584
		goto bv
	}
	ey = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ey {
		goto au
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ez
	if ez != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
au:
	eA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eA {
		W = aO
		goto m
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eB
	if eB != 0 {
		W = aO
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	W = aO
	goto m
bM:
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eD
	if eD != 0 {
		J = g
		B = W
		goto c
	}
	eE = g
	eF = W
	eG = d
	goto an
av:
	bV = J
	bW = f
	bX = eW
	bY = B
	bZ = eX
	b0 = 0
	b1 = o
	goto T
aw:
	eW = 0
	eX = 588
	goto av
bI:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto b1
	}
	hb = m.G22
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_GivenExceptionMatches(m, eJ, hc)
	a = m.M
	if hd == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	eK = Fn269(m, bM)
	a = m.M
	if eK == 0 {
		goto aw
	}
	y = eK
	goto al
bJ:
	bN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < eL {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = eL + 1
b2:
	eM = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eM {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eM + 1
b3:
	eN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eN {
		goto ax
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eO
	if eO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	ap = bN
	X = bO
	eP = 2
	eQ = b + 80
	goto bK
bL:
	eW = bP
	eX = 588
	goto av
bw:
	e3 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e3
	aQ = 0
	if e3 != 0 {
		aS = f
		aT = b
		aU = aQ
		aV = Y
		aW = aa
		aX = k
		aY = ab
		aZ = aQ
		a0 = o
		goto t
	}
	fb = Y
	fc = f
	fd = aQ
	fe = Z
	ff = aa
	fg = ab
	fh = aQ
	fi = o
	goto aQ
}
func Fn1192(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aX, er, b, bs, es, aY, et, Q, bt, bu, eu, ev, ew, aZ, a0, bv int32
	var y, ex, bw, ey, bx, ez, eA, d, by, as, bz, bA, bB, bC, eB, a1 int32
	var eC, R, bD, bE, eD, eE, eF, bF, a2, S, T, U, bG, V, eG, eH int32
	var e, bH, bI, bJ, bK, bL, bM, bN, W, eI, eJ, eK, eL, bO, bP, bQ int32
	var bR, bS, eM, a3, eN, X, bT, bU, eO, eP, eQ, bV, a4, bW, eR, eS int32
	var z, eT, eU, c, a5, Y, bX, bY, at, K, eV, a6, A, eW, bZ, a7 int32
	var b0, a8, b1, eX, au, f, g, b2, b3, eY, eZ, Z, aa, b4, b5, a9 int32
	var ba, b6, b7, i, h, av, aw, b8, e0, B, b9, r, ca, cb, cc, cd int32
	var ce, cf, C, cg, ch, ci, cj, j, ck, cl, cm, cn, e1, e2, n, co int32
	var bb, cp, cq, cr, e3, e4, L, N, cs, ct, bc, bd, cu, cv, s, ax int32
	var D, ay, cw, ab, cx, cy, cz, cA, cB, cC, az, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, e5, e6, e7, e8, e9, E, cP, cQ, aA int32
	var cR, cS, F, aB, cT, cU, cV, cW, fa, aC, G, t, fb, cX, fc, fd int32
	var fe, ff, fg, be, cY, bf, cZ, fh, c0, bg, c1, fi, fj, bh, aD, fk int32
	var bi, fl, ac, c2, c3, fm, fn, fo, c4, o, fp, c5, fq, c6, fr, fs int32
	var p, c7, c8, c9, ft, fu, bj, bk, da, db, dc, dd, O, ad, de, df int32
	var fv, fw, aE, dg, dh, di, dj, aF, dk, dl, dm, fx, bl, fy, ae, dn int32
	var do, fz, fA, fB, dp, q, fC, fD, af, ag, dq, dr, bm, bn, ds, dt int32
	var u, aG, H, aH, du, ah, dv, dw, dx, dy, bo, dz, dA, bp, dB, dC int32
	var bq, dD, dE, dF, aI, dG, dH, dI, dJ, dK, dL, dM, dN, k, l, dO int32
	var aJ, dP, dQ, dR, dS, dT, dU, dV, v, fE, fF, aK, aL, dW, dX, dY int32
	var dZ, d0, ai, d1, P, d2, br, d3, d4, d5, d6, d7, d8, w, x, aj int32
	var ak, d9, al, am, an, ao, ap, ea, aM, aN, aO, aP, aQ, aR, eb, ec int32
	var I, aS, J, aT, aU, ed, ee, aV, ef, eg, aW, eh, ei, ej, ek, el int32
	var em, aq, ar, en, eo, ep, eq int32
	_ = e9
	aX = 0
	er = m.G0
	b = er - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX
	bs = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[13])))
	aY = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[14])))
	et = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, es, aY, et)
	a = m.M
	if Q == aX {
		goto aq
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bt {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bt + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	y = Q
as:
	ex = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[15])))
	ey = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(ey)+72))
	if bx == 0 {
		goto at
	}
	ez = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, y, bw)
	a = m.M
	d = ez
au:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	by = 0
	as = 25
	if d != 0 {
		goto av
	}
	S = 0
	T = by
	U = as
e:
	bG = 0
	al = S
	am = bG
	an = T
	ao = U
	ap = bG
h:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ea == 0 {
		I = al
		aS = am
		J = an
		aT = ao
		aU = ap
		goto i
	}
	aM = al
	aN = am
	aO = an
	aP = ao
	aQ = ap
	aR = ea
aw:
	eb = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eb {
		I = aM
		aS = aN
		J = aO
		aT = aP
		aU = aQ
		goto i
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ec
	if ec != 0 {
		I = aM
		aS = aN
		J = aO
		aT = aP
		aU = aQ
		goto i
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	I = aM
	aS = aN
	J = aO
	aT = aP
	aU = aQ
i:
	if I == 0 {
		goto j
	}
	ed = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ed {
		goto j
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ee
	if ee != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aV == 0 {
		goto k
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ef {
		goto k
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eg
	if eg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
k:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aW == 0 {
		goto l
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eh {
		goto l
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ei
	if ei != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
l:
	if J == 0 {
		goto m
	}
	ej = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ej {
		goto m
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ek
	if ek != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	el = m.G1
	Fn1153(m, el+6266, aT, el+3864)
	a = m.M
	em = 0
	aq = aS
	ar = aU
ax:
	if aq == 0 {
		goto n
	}
	en = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < en {
		goto n
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eo
	if eo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
n:
	if ar == 0 {
		goto o
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ep {
		goto o
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eq
	if eq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
o:
	m.G0 = b + 32
	return em
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	e = m.Env.PyObject_VectorcallMethod(m, eH, b+8, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto K
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	bJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
L:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto M
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	if e == W {
		al = W
		am = W
		an = bL
		ao = as
		ap = W
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	eI = m.G18
	if e == eI {
		goto N
	}
	eJ = m.G17
	if e == eJ {
		goto N
	}
	eK = m.G5
	if e != eK {
		goto ay
	}
N:
	eL = m.G18
	bQ = base.B2i32(e == eL)
az:
	if bQ != 0 {
		goto aA
	}
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bR
	bS = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[13])))
	a3 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[17])))
	eN = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, eM, a3, eN)
	a = m.M
	if X == bR {
		goto aB
	}
	bT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bT {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bT + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	v = X
aD:
	fE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fF = m.G12
	if fE == fF {
		goto aE
	}
	d0 = b + 12
	ai = v
	d1 = -2147483648
	P = 0
aF:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	br = Fn1150(m, ai, d0, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = br
	if P == d2 {
		goto p
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d3 {
		goto p
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d4
	if d4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d6 {
		goto O
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = d7
	if d7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if br != 0 {
		goto aG
	}
	aj = d5
	ak = 27
f:
	d9 = 0
	al = d9
	am = e
	an = aj
	ao = ak
	ap = d9
	goto h
aq:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto P
	}
	eu = m.G22
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = m.Env.PyErr_GivenExceptionMatches(m, bu, ev)
	a = m.M
	if ew != 0 {
		goto aH
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aZ
	S = aZ
	T = aZ
	U = 25
	goto e
P:
	a0 = Fn1155(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a0
	if a0 != 0 {
		y = a0
		goto as
	}
	bv = 0
	S = bv
	T = bv
	U = 25
	goto e
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
at:
	eA = m.Env.PyObject_GetAttr(m, y, bw)
	a = m.M
	d = eA
	goto au
av:
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bz {
		goto Q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bA
	if bA != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bB + 1
aI:
	bC = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[13])))
	a1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[18])))
	eC = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eB, a1, eC)
	a = m.M
	if R == 0 {
		goto aJ
	}
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bD {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bD + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = R
	V = R
	goto J
aJ:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto R
	}
	eD = m.G22
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, bE, eE)
	a = m.M
	if eF != 0 {
		goto aL
	}
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bF
	S = d
	T = bF
	U = as
	goto e
R:
	a2 = Fn1155(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a2
	if a2 != 0 {
		V = a2
		goto J
	}
	S = d
	T = by
	U = as
	goto e
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
ay:
	bO = 0
	bP = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bO <= bP {
		bQ = bP
		goto az
	}
	aj = bO
	ak = 26
	goto f
b:
	em = w
	aq = e
	ar = x
	goto ax
aA:
	bW = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[20])))
	z = Fn1147(m, eS, b+8, 1)
	a = m.M
	if z != 0 {
		goto aM
	}
	aj = 0
	ak = 30
	goto f
aB:
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto S
	}
	eO = m.G22
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, bU, eP)
	a = m.M
	if eQ != 0 {
		goto aN
	}
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bV
	aj = bV
	ak = 27
	goto f
S:
	a4 = Fn1155(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a4
	if a4 != 0 {
		v = a4
		goto aD
	}
	aj = 0
	ak = 27
	goto f
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[19])))
	c = Fn1148(m, z, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	if c == 0 {
		a5 = 0
		aM = a5
		aN = e
		aO = a5
		aP = 30
		aQ = a5
		aR = z
		goto aw
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
	if Y == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	bX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bX {
		goto T
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bY
	if bY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
T:
	at = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(K)+92))
	a6 = eV
aO:
	A = *(*int32)(unsafe.Add(a, uint32(a6)))
	if A == 0 {
		goto aP
	}
	eW = m.G5
	if A != eW {
		goto aQ
	}
aP:
	bZ = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if bZ != 0 {
		a6 = bZ
		goto aO
	}
	a7 = 0
	au = a7
	f = a7
	g = a7
aR:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b3 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b3 + 1
aS:
	eY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eZ = m.G12
	if eY != eZ {
		i = c
		h = b2
		av = at
		aw = -2147483648
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b4 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b4 + 1
aT:
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b5 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b5 + 1
aU:
	a9 = 1
	ba = b + 8
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		i = Z
		h = aa
		av = ba
		aw = a9
		goto r
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		i = Z
		h = aa
		av = ba
		aw = a9
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = Z
	h = aa
	av = ba
	aw = a9
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	b8 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e0
	B = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[22])))
	if B == 0 {
		goto aV
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b9 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b9 + 1
aW:
	r = m.Env.PyObject_Vectorcall(m, i, av, aw, B)
	a = m.M
	if h == 0 {
		goto s
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ca {
		goto s
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cb
	if cb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	cc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cc {
		goto U
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cd
	if cd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
U:
	ce = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ce {
		goto V
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cf
	if cf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	if r != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
c:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aA == 0 {
		goto t
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cR {
		goto t
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cS
	if cS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
t:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aB == F {
		goto u
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cT {
		goto u
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cU
	if cU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
u:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(K)+88))
	fa = m.G22
	aC = 35
	if cW == cV {
		k = F
		l = aC
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	t = *(*int32)(unsafe.Add(a, uint32(fa)))
	if G == t {
		goto v
	}
	fb = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(fb)+84))
	if cX&67108864 == 0 {
		goto aY
	}
	fc = Fn1194(m, G, t)
	a = m.M
	bh = fc
W:
	if bh == 0 {
		k = F
		l = aC
		goto a
	}
v:
	aD = m.G1
	Fn1153(m, aD+6266, 35, aD+3864)
	a = m.M
	Fn1195(m, K, b+28, b+20, b+24)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[13])))
	bi = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[23])))
	fl = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fk, bi, fl)
	a = m.M
	if ac == 0 {
		goto aZ
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c2 {
		o = ac
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = c2 + 1
	o = ac
X:
	fp = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[24])))
	fq = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(fq)+72))
	if c6 == 0 {
		goto a0
	}
	fr = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, o, c5)
	a = m.M
	p = fr
a1:
	c7 = 37
	if p != 0 {
		goto a2
	}
	k = o
	l = c7
a:
	dO = *(*int32)(unsafe.Add(a, uint32(K)+92))
	aJ = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = au
	if aJ == 0 {
		goto w
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dP {
		goto w
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dQ
	if dQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
w:
	if f == 0 {
		goto x
	}
	dR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dR {
		goto x
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dS
	if dS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	dT = 0
	if g == dT {
		goto y
	}
	dU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dU {
		goto y
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dV
	if dV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	al = dT
	am = e
	an = k
	ao = l
	ap = c
	goto h
aQ:
	b0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = b0 + 1
a3:
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b1 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b1 + 1
a4:
	eX = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	au = A
	f = a8
	g = eX
	goto aR
Y:
	k = F
	l = 37
	goto a
Z:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	w = dN
	x = c
	goto b
d:
	cP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cP {
		goto c
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cQ
	if cQ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	E = C
	goto d
a5:
	e5 = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = e5
	e6 = m.G1
	e7 = m.G15
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = m.Env.PyErr_Format(m, e8, e6+36386, b)
	a = m.M
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto c
aV:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cM
	if h == cM {
		E = i
		goto d
	}
	cN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cN {
		E = i
		goto d
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cO
	if cO != 0 {
		E = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	E = i
	goto d
aX:
	C = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if C == 0 {
		goto a6
	}
	cg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cg {
		goto ac
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ch
	if ch != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	ci = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+112))
	if cj == 0 {
		goto a5
	}
	j = m.T0[cj].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if j != 0 {
		goto a7
	}
	Fn1193(m)
	a = m.M
	goto aa
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	cK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cK {
		goto c
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cL
	if cL != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
a7:
	ck = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ad:
	cm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cm {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = cm + 1
a8:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cn
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	n = m.Env.PyObject_VectorcallMethod(m, e2, b+8, int32(-2147483647), cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	co = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < co {
		goto z
	}
	bb = co + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		cq = bb
		goto a9
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cp {
		goto z
	}
	cq = cp
a9:
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if n == 0 {
		goto ab
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e4 = m.G12
	if e3 == e4 {
		goto ba
	}
	s = 0
	ax = -2147483648
	D = n
	ay = at
A:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	ab = Fn1150(m, D, ay, ax)
	a = m.M
	if s == cw {
		goto B
	}
	cx = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cx {
		goto B
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cy
	if cy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cz {
		goto ae
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cA
	if cA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cB
	if ab == cB {
		goto ab
	}
	cC = *(*int32)(unsafe.Add(a, uint32(K)+92))
	az = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = au
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cD
	if az == cD {
		goto C
	}
	cE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cE {
		goto C
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cF
	if cF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if g == 0 {
		w = ab
		x = c
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cI {
		w = ab
		x = c
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cJ
	if cJ == 0 {
		dN = ab
		goto Z
	}
	w = ab
	x = c
	goto b
ba:
	L = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cs {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cs + 1
bb:
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ct {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ct + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	bc = 1
	bd = b + 8
	cu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cu {
		s = L
		ax = bc
		D = N
		ay = bd
		goto A
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cv
	if cv != 0 {
		s = L
		ax = bc
		D = N
		ay = bd
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = L
	ax = bc
	D = N
	ay = bd
	goto A
aY:
	fd = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+84))
	if -1 < fe {
		goto g
	}
	if -1 < cX {
		goto g
	}
	ff = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if ff&1073741824 == 0 {
		goto g
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if fg&64 == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)+172))
	if be == 0 {
		goto bd
	}
	cY = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if cY < 1 {
		k = F
		l = aC
		goto a
	}
	bf = be + 16
	cZ = cY
be:
	fh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if fh == t {
		goto v
	}
	c0 = cZ + -1
	if c0 == 0 {
		k = F
		l = aC
		goto a
	}
	bf = bf + 4
	cZ = c0
	goto be
g:
	fj = m.Env.PyErr_GivenExceptionMatches(m, G, t)
	a = m.M
	bh = fj
	goto W
bd:
	bg = G
bf:
	if bg == 0 {
		goto bg
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bg)+128))
	if c1 != t {
		bg = c1
		goto bf
	}
	goto v
bg:
	fi = m.G24
	bh = base.B2i32(t == fi)
	goto W
aZ:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto bh
	}
	fm = m.G22
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_GivenExceptionMatches(m, c3, fn)
	a = m.M
	if fo == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	c4 = Fn1155(m, bi)
	a = m.M
	if c4 == 0 {
		goto Y
	}
	o = c4
	goto X
a0:
	fs = m.Env.PyObject_GetAttr(m, o, c5)
	a = m.M
	p = fs
	goto a1
a2:
	c8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c8 {
		goto af
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c9
	if c9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	ft = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fu = m.G12
	if ft == fu {
		goto bi
	}
	O = 0
	ad = p
	de = -2147483646
	df = at
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
	fv = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fw
	aE = Fn1150(m, ad, df, de)
	a = m.M
	if O == 0 {
		goto E
	}
	dg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dg {
		goto E
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dh
	if dh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
E:
	di = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < di {
		goto ag
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dj
	if dj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ag:
	aF = 0
	if aE == aF {
		k = aF
		l = c7
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dk {
		goto ah
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dl
	if dl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ah:
	dm = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[13])))
	bl = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[17])))
	fy = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ae = m.Env.X_PyDict_GetItem_KnownHash(m, fx, bl, fy)
	a = m.M
	if ae == 0 {
		goto bk
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dn {
		q = ae
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = dn + 1
	q = ae
ai:
	fC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fD = m.G12
	if fC == fD {
		goto bl
	}
	u = 0
	aG = -2147483648
	H = q
	aH = at
F:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	ah = Fn1150(m, H, aH, aG)
	a = m.M
	if u == du {
		goto G
	}
	dv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dv {
		goto G
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dw
	if dw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	dx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dx {
		goto aj
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dy
	if dy != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aj:
	if ah != 0 {
		goto bm
	}
	k = 0
	l = 41
	goto a
bi:
	bj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(p)+12))
	da = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < da {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = da + 1
bn:
	db = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < db {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = db + 1
bo:
	dc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dc {
		goto ak
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dd
	if dd != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ak:
	O = bk
	ad = bj
	de = 3
	df = b + 8
	goto bj
bk:
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do == 0 {
		goto al
	}
	fz = m.G22
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_GivenExceptionMatches(m, do, fA)
	a = m.M
	if fB != 0 {
		goto bp
	}
	k = aF
	l = 41
	goto a
al:
	dp = Fn1155(m, bl)
	a = m.M
	if dp != 0 {
		q = dp
		goto ai
	}
	k = aF
	l = 41
	goto a
bp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bl:
	af = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dq {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dq + 1
bq:
	dr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dr {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = dr + 1
br:
	bm = 1
	bn = b + 8
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ds {
		u = ag
		aG = bm
		H = af
		aH = bn
		goto F
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dt
	if dt != 0 {
		u = ag
		aG = bm
		H = af
		aH = bn
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	u = ag
	aG = bm
	H = af
	aH = bn
	goto F
bm:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dz = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dz {
		goto am
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = dA
	if dA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dB {
		goto an
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = dC
	if dC != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < dD {
		goto ao
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = dE
	if dE != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ao:
	dF = *(*int32)(unsafe.Add(a, uint32(K)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = au
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dG
	if aI == dG {
		goto H
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dH {
		goto H
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dI
	if dI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
H:
	if f == 0 {
		goto I
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dJ {
		goto I
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dK
	if dK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if g == 0 {
		w = ah
		x = c
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dL {
		w = ah
		x = c
		goto b
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dM
	if dM != 0 {
		w = ah
		x = c
		goto b
	}
	dN = ah
	goto Z
aE:
	aK = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dW {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dW + 1
bs:
	dX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dX {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = dX + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aL
	dY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dY {
		goto ap
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dZ
	if dZ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ap:
	d0 = b + 8
	ai = aL
	d1 = 1
	P = aK
	goto aF
aG:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d8
	w = br
	x = d8
	goto b
}
func Fn3390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, b, at, bC, I, au, X, av, Y, aw, Z, bD, bE, aa, ax, ab int32
	var ay, J, bF, bG, bH, ac, bI, bJ, az, ad, ae, aA, bK, aB, aC, af int32
	var s, t, bL, bM, bN, bO, aD, bP, aE, w, ag, aF, bQ, bR, ah, aG int32
	var bS, bT, aH, aI, K, bU, aJ, aK, aL, d, ai, aM, g, aj, c, ak int32
	var e, al, f, am, bV, bW, aN, bX, an, aO, ao, aP, ap, aQ, aq, aR int32
	var aS, bY, bZ, b0, aT, aU, L, b1, b2, N, b3, b4, x, y, aV, aW int32
	var h, aX, aY, aZ, a0, a1, a2, a3, b5, b6, u, ar, a4, a5, a6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, a7, a8, cf, v, i, a9, ba, bb, bc int32
	var bd, be, bf, bg, j, k, l, n, o, z, A, B, C, D, bh, bi int32
	var p, E, F, O, bj, bk, bl, as, P, Q, R, bm, bn, q, r, bo int32
	var bp, S, bq, br, T, bs, bt, G, U, cg, ch, ci, V, bu, bv, W int32
	var bw, bx, by, H int32
	var cj, ck, cl, bz, bA int64
	var cm float64
	_, _ = bH, ci
	bB = m.G0
	b = bB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	at = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	cj = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cj
	if l3 == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto d
	}
	if I == 0 {
		goto s
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto t
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 58109
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 27635
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, J+124861, b)
	a = m.M
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bw {
		goto i
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bx
	if bx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	by = m.G1
	Fn3199(m, by+58100, 181, by+2677)
	a = m.M
	H = 0
f:
	m.G0 = b + 80
	return H
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bu {
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bv
	if bv != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 58109
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 27635
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, U+124861, b+32)
	a = m.M
	goto d
F:
	G = s + 2
	goto b
G:
	G = s + 3
	goto b
g:
	bP = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[29])))
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		ah = ag
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[29])))
	ah = bR
H:
	aG = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bS = m.G14
	if aG == bS {
		goto I
	}
	bT = m.G13
	if aG != bT {
		goto J
	}
I:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		aI = 0
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + 1
	aI = 0
K:
	aL = 0
	d = w
	ai = aI
L:
	aM = 0
	aj = aL
	ak = ah
	al = aM
	am = aM
	g = aj
	c = ak
	e = al
	f = am
M:
	if ai != 0 {
		goto N
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = m.G14
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bV != bW {
		goto O
	}
	if aN <= g {
		goto h
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = *(*int32)(unsafe.Add(a, uint32(bX+g<<2)))
	aO = *(*int32)(unsafe.Add(a, uint32(an)))
	if aO < 1073741824 {
		ap = an
		aQ = aO
		goto u
	}
	aq = an
v:
	h = aq
	aX = g + 1
P:
	if e == 0 {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
Q:
	if f == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G26
	b6 = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[30])))
	if a3 != b5 {
		goto R
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar&1 == 0 {
		goto S
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		i = u
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a4 + 1
	i = u
w:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto x
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if h == aE {
		goto l
	}
	bb = Fn3377(m, h, aE)
	a = m.M
	if 0 <= bb {
		goto T
	}
	z = i
	A = d
	B = h
	C = c
	D = 184
y:
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		p = A
		E = B
		F = C
		O = D
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bi
	if bi != 0 {
		p = A
		E = B
		F = C
		O = D
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = A
	E = B
	F = C
	O = D
m:
	if p == 0 {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bj {
		goto n
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bk
	if bk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	bl = m.G1
	Fn3199(m, bl+58100, O, bl+2677)
	a = m.M
	as = 0
	if F == as {
		q = as
		r = E
		goto o
	}
	P = as
	Q = E
	R = F
U:
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bm {
		q = P
		r = Q
		goto o
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bn
	if bn != 0 {
		q = P
		r = Q
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	q = P
	r = Q
o:
	if r == 0 {
		goto p
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto p
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bq {
		goto q
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = br
	if br != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
q:
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T == 0 {
		H = q
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		H = q
		goto f
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		H = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	H = q
	goto f
z:
	az = (2 - l2) & 3
	if az == 0 {
		af = l2
		goto V
	}
	ad = l2
	ae = b + 72 + l2<<2
	aA = az
W:
	bK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bK == 0 {
		G = ad
		goto b
	}
	aB = ad + 1
	aC = aA + -1
	if aC != 0 {
		ad = aB
		ae = ae + 4
		aA = aC
		goto W
	}
	af = aB
V:
	if uint32(l2+1) < 3 {
		goto g
	}
	s = af
	t = b + 72 + af<<2
X:
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	if bL == 0 {
		G = s
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if bM != 0 {
		goto Y
	}
	G = s + 1
	goto b
C:
	ac = 0
	bI = m.G1
	bJ = Fn3314(m, l3, au, b+56, ac, b+72, l2, I, bI+58109, ac)
	a = m.M
	if bJ < ac {
		goto d
	}
	goto z
s:
	if l2 != 2 {
		goto E
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	goto g
t:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = 0
	bD = m.G1
	bE = Fn3314(m, l3, au, b+56, Z, b+72, l2, I, bD+58109, Z)
	a = m.M
	if bE < Z {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto z
D:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	goto t
Y:
	bN = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if bN == 0 {
		goto F
	}
	bO = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if bO == 0 {
		goto G
	}
	aD = s + 4
	if aD != 2 {
		s = aD
		t = t + 16
		goto X
	}
	goto g
r:
	P = c
	Q = h
	R = c
	goto U
a:
	if j == 0 {
		p = k
		E = l
		F = n
		O = o
		goto m
	}
	z = j
	A = k
	B = l
	C = n
	D = o
	goto y
J:
	K = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if K != 0 {
		goto ad
	}
	aK = 0
ae:
	j = ah
	k = aK
	l = 0
	n = 0
	o = 183
	goto a
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bU)+112))
	if aJ != 0 {
		aL = -1
		d = K
		ai = aJ
		goto L
	}
	aK = K
	goto ae
af:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bc + 1
ag:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto r
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto r
h:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	N = 187
	b3 = m.G9
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	x = Fn3226(m, b4, b+60, -2147483647, L)
	a = m.M
	if x == L {
		j = c
		k = L
		l = e
		n = f
		o = N
		goto a
	}
	y = 0
	Fn3234(m, x, y, y)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		j = c
		k = y
		l = e
		n = f
		o = N
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		j = c
		k = y
		l = e
		n = f
		o = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = c
	k = y
	l = e
	n = f
	o = N
	goto a
N:
	aR = m.T0[ai].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aR != 0 {
		h = aR
		aX = g
		goto P
	}
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto h
	}
	bY = m.G25
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = Fn3224(m, aS, bZ)
	a = m.M
	if b0 != 0 {
		goto ah
	}
	j = c
	k = d
	l = e
	n = f
	o = 183
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(ap))) = aQ + 1
	aq = ap
	goto v
O:
	if aN <= g {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	aP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aP {
		aq = ao
		goto v
	}
	ap = ao
	aQ = aP
	goto u
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
c:
	if v != 0 {
		i = v
		goto w
	}
	z = c
	A = d
	B = h
	C = c
	D = 183
	goto y
ai:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a5 != 0 {
		goto aj
	}
	a8 = a7
ak:
	cf = m.Env.PyLong_FromLong(m, a8+1)
	a = m.M
	v = cf
	goto c
R:
	cc = m.G10
	if a3 != cc {
		goto al
	}
	cm = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cd = m.Env.PyFloat_FromDouble(m, base.F64_add(cm, float64(1)))
	a = m.M
	v = cd
	goto c
S:
	a5 = ar & 2
	a6 = int32(uint32(ar) >> 3)
	if a6 == 1 {
		goto ai
	}
	if a6 != 2 {
		goto am
	}
	ck = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	cl = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	bz = ck<<30 | cl
	if a5 != 0 {
		goto an
	}
	bA = bz
ao:
	b7 = m.Env.PyLong_FromLongLong(m, bA+1)
	a = m.M
	v = b7
	goto c
am:
	b8 = m.G26
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+48))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, u)
	a = m.M
	v = cb
	goto c
an:
	bA = 0 - bz
	goto ao
al:
	ce = m.Env.PyNumber_Add(m, c, u)
	a = m.M
	v = ce
	goto c
aj:
	a8 = 0 - a7
	goto ak
l:
	goto af
T:
	if bb == 0 {
		aj = aX
		ak = i
		al = h
		am = c
		g = aj
		c = ak
		e = al
		f = am
		goto M
	}
	goto l
	goto l
}
func Fn3923(m *base.Module) int32 {
	a := m.M
	var bb, b, ae, c, N, bc, bd, be, bf, bg, af, d, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, ag, j, bw, bx, by int32
	var bz, bA, bB, bC, ah, v, bD, bE, bF, bG, bH, bI, ai, w, bJ, bK int32
	var bL, bM, bN, bO, aj, x, bP, bQ, bR, bS, bT, bU, ak, y, bV, bW int32
	var bX, bY, bZ, b0, al, z, b1, b2, b3, b4, b5, b6, am, A, b7, b8 int32
	var b9, ca, cb, cc, an, O, cd, ce, cf, cg, ch, ao, P, ci, cj, ck int32
	var cl, cm, ap, B, cn, aq, co, cp, cq, cr, ar, C, cs, ct, cu, cv int32
	var cw, cx, as, Q, cy, cz, cA, cB, cC, at, D, cD, cE, cF, cG, cH int32
	var cI, au, R, cJ, cK, cL, cM, cN, av, S, cO, cP, cQ, cR, cS, aw int32
	var T, cT, cU, cV, cW, cX, ax, U, cY, cZ, c0, c1, c2, ay, k, c3 int32
	var c4, c5, c6, az, c7, c8, c9, aA, V, da, db, dc, dd, de, aB, l int32
	var df, dg, dh, di, dj, dk, dl, dm, aC, r, dn, do, dp, dq, dr, ds int32
	var dt, aD, s, du, dv, dw, dx, dy, dz, dA, aE, E, dB, dC, aF, dD int32
	var dE, dF, aG, F, dG, dH, dI, dJ, dK, dL, aH, G, dM, dN, dO, dP int32
	var dQ, dR, aI, H, dS, dT, dU, dV, dW, dX, aJ, I, dY, dZ, aK, d0 int32
	var d1, d2, aL, n, d3, d4, d5, d6, aM, d7, d8, d9, aN, o, ea, eb int32
	var ec, ed, ee, ef, eg, aO, J, eh, ei, ej, ek, el, em, aP, h, en int32
	var eo, ep, eq, er, es, et, eu, ev, aQ, W, ew, ex, ey, ez, eA, aR int32
	var X, eB, eC, eD, eE, eF, aS, K, eG, eH, eI, eJ, eK, eL, aT, i int32
	var eM, eN, eO, eP, eQ, eR, eS, eT, eU, aU, Y, eV, eW, eX, eY, eZ int32
	var aV, f, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, aW, Z int32
	var fc, fd, fe, ff, fg, aX, t, fh, fi, fj, fk, fl, fm, fn, aY, p int32
	var fo, fp, fq, fr, fs, ft, fu, fv, aZ, u, fw, fx, fy, fz, fA, fB int32
	var fC, a0, aa, fD, fE, fF, fG, fH, a1, L, fI, fJ, fK, fL, fM, fN int32
	var a2, q, fO, fP, fQ, fR, fS, fT, fU, fV, a3, g, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, a4, e, f6, f7, f8, f9, ga, gb, gc, gd int32
	var ge, gf, gg, gh, gi, gj, a5, a6, a7, ac, a8, ad, a9, ba, ab int32
	var gk, gl int64
	bb = m.G0
	b = bb - 240
	m.G0 = b
	ae = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ab = ae
		goto b
	}
	N = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[34])))
	bf = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[35])))
	bg = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[36])))
	af = Fn3937(m, b+188, b+192, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[37]))) = af
	if af == 0 {
		goto a
	}
	d = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	ag = Fn3937(m, b+184, b+192, bt, bu, bv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51]))) = ag
	if ag == 0 {
		goto a
	}
	j = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = by
	gk = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = gk
	bz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	bC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	ah = Fn3937(m, b+180, b+192, bA, bB, bC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58]))) = ah
	if ah == 0 {
		goto a
	}
	v = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[34])))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[52])))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[60])))
	ai = Fn3937(m, b+176, b+192, bG, bH, bI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[61]))) = ai
	if ai == 0 {
		goto a
	}
	w = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[34])))
	bN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[63])))
	bO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[64])))
	aj = Fn3937(m, b+172, b+192, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[65]))) = aj
	if aj == 0 {
		goto a
	}
	x = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[34])))
	bT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[67])))
	bU = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[64])))
	ak = Fn3937(m, b+168, b+192, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[68]))) = ak
	if ak == 0 {
		goto a
	}
	y = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[34])))
	bZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[70])))
	b0 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[71])))
	al = Fn3937(m, b+164, b+192, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[72]))) = al
	if al == 0 {
		goto a
	}
	z = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[34])))
	b5 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[74])))
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[71])))
	am = Fn3937(m, b+160, b+192, b4, b5, b6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[75]))) = am
	if am == 0 {
		goto a
	}
	A = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[34])))
	cb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[77])))
	cc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[78])))
	an = Fn3937(m, b+156, b+192, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[79]))) = an
	if an == 0 {
		goto a
	}
	O = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[34])))
	cg = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[81])))
	ch = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[82])))
	ao = Fn3937(m, b+152, b+192, cf, cg, ch, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[83]))) = ao
	if ao == 0 {
		goto a
	}
	P = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[34])))
	cl = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[85])))
	cm = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[86])))
	ap = Fn3937(m, b+148, b+192, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[87]))) = ap
	if ap == 0 {
		goto a
	}
	B = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cn
	aq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aq
	co = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[34])))
	cq = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[89])))
	cr = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[90])))
	ar = Fn3937(m, b+144, b+192, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[91]))) = ar
	if ar == 0 {
		goto a
	}
	C = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[34])))
	cw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[94])))
	cx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[95])))
	as = Fn3937(m, b+140, b+192, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[96]))) = as
	if as == 0 {
		goto a
	}
	Q = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[34])))
	cB = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[98])))
	cC = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[99])))
	at = Fn3937(m, b+136, b+192, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[100]))) = at
	if at == 0 {
		goto a
	}
	D = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[34])))
	cH = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[103])))
	cI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[99])))
	au = Fn3937(m, b+132, b+192, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[104]))) = au
	if au == 0 {
		goto a
	}
	R = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[34])))
	cM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[106])))
	cN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[107])))
	av = Fn3937(m, b+128, b+192, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[108]))) = av
	if av == 0 {
		goto a
	}
	S = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[34])))
	cR = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[110])))
	cS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[111])))
	aw = Fn3937(m, b+124, b+192, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[112]))) = aw
	if aw == 0 {
		goto a
	}
	T = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[34])))
	cW = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[54])))
	cX = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[114])))
	ax = Fn3937(m, b+120, b+192, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[115]))) = ax
	if ax == 0 {
		goto a
	}
	U = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[34])))
	c1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[117])))
	c2 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[118])))
	ay = Fn3937(m, b+116, b+192, c0, c1, c2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[119]))) = ay
	if ay == 0 {
		goto a
	}
	k = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c6
	az = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = az
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	aA = Fn3937(m, b+112, b+192, c8, az, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124]))) = aA
	if aA == 0 {
		goto a
	}
	V = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = da
	db = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[34])))
	dd = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[120])))
	de = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[126])))
	aB = Fn3937(m, b+108, b+192, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[127]))) = aB
	if aB == 0 {
		goto a
	}
	l = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	dl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[129])))
	dm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[130])))
	aC = Fn3937(m, b+104, b+192, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131]))) = aC
	if aC == 0 {
		goto a
	}
	r = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34])))
	ds = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[133])))
	dt = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[134])))
	aD = Fn3937(m, b+100, b+192, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[135]))) = aD
	if aD == 0 {
		goto a
	}
	s = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34])))
	dz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[137])))
	dA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[138])))
	aE = Fn3937(m, b+96, b+192, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[139]))) = aE
	if aE == 0 {
		goto a
	}
	E = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dC
	aF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aF
	dD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[34])))
	dF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[142])))
	aG = Fn3937(m, b+92, b+192, dE, aF, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[143]))) = aG
	if aG == 0 {
		goto a
	}
	F = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[34])))
	dK = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[145])))
	dL = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[146])))
	aH = Fn3937(m, b+88, b+192, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[147]))) = aH
	if aH == 0 {
		goto a
	}
	G = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[34])))
	dQ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[150])))
	dR = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[151])))
	aI = Fn3937(m, b+84, b+192, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[152]))) = aI
	if aI == 0 {
		goto a
	}
	H = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[34])))
	dW = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[154])))
	dX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[155])))
	aJ = Fn3937(m, b+80, b+192, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[156]))) = aJ
	if aJ == 0 {
		goto a
	}
	I = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dZ
	aK = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aK
	d0 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[34])))
	d2 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[158])))
	aL = Fn3937(m, b+76, b+192, d1, aK, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[159]))) = aL
	if aL == 0 {
		goto a
	}
	n = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = d6
	aM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aM
	d7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	d9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[162])))
	aN = Fn3937(m, b+72, b+192, d8, aM, d9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[163]))) = aN
	if aN == 0 {
		goto a
	}
	o = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ec
	gl = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = gl
	ed = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	ef = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[167])))
	eg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[168])))
	aO = Fn3937(m, b+68, b+192, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[169]))) = aO
	if aO == 0 {
		goto a
	}
	J = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[34])))
	el = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[171])))
	em = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[172])))
	aP = Fn3937(m, b+64, b+192, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[173]))) = aP
	if aP == 0 {
		goto a
	}
	h = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = er
	es = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = es
	et = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	eu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[179])))
	ev = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	aQ = Fn3937(m, b+60, b+192, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181]))) = aQ
	if aQ == 0 {
		goto a
	}
	W = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[34])))
	ez = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[183])))
	eA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[184])))
	aR = Fn3937(m, b+56, b+192, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[185]))) = aR
	if aR == 0 {
		goto a
	}
	X = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[34])))
	eE = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[187])))
	eF = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[99])))
	aS = Fn3937(m, b+52, b+192, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[188]))) = aS
	if aS == 0 {
		goto a
	}
	K = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[34])))
	eK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[191])))
	eL = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[192])))
	aT = Fn3937(m, b+48, b+192, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[193]))) = aT
	if aT == 0 {
		goto a
	}
	i = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	eT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[198])))
	eU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[199])))
	aU = Fn3937(m, b+44, b+192, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[200]))) = aU
	if aU == 0 {
		goto a
	}
	Y = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[34])))
	eY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[202])))
	eZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[184])))
	aV = Fn3937(m, b+40, b+192, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[203]))) = aV
	if aV == 0 {
		goto a
	}
	f = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	e9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
	fa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	fb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fb
	aW = Fn3937(m, b+36, b+192, e8, e9, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209]))) = aW
	if aW == 0 {
		goto a
	}
	Z = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[34])))
	ff = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[211])))
	fg = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[212])))
	aX = Fn3937(m, b+32, b+192, fe, ff, fg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[213]))) = aX
	if aX == 0 {
		goto a
	}
	t = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[34])))
	fm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[217])))
	fn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[218])))
	aY = Fn3937(m, b+28, b+192, fl, fm, fn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[219]))) = aY
	if aY == 0 {
		goto a
	}
	p = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[34])))
	fu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[222])))
	fv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[223])))
	aZ = Fn3937(m, b+24, b+192, ft, fu, fv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[224]))) = aZ
	if aZ == 0 {
		goto a
	}
	u = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[34])))
	fB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[227])))
	fC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[228])))
	a0 = Fn3937(m, b+20, b+192, fA, fB, fC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[229]))) = a0
	if a0 == 0 {
		goto a
	}
	aa = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[34])))
	fG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[231])))
	fH = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[212])))
	a1 = Fn3937(m, b+16, b+192, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[232]))) = a1
	if a1 == 0 {
		goto a
	}
	L = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[34])))
	fM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[235])))
	fN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[99])))
	a2 = Fn3937(m, b+12, b+192, fL, fM, fN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[236]))) = a2
	if a2 == 0 {
		goto a
	}
	q = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[34])))
	fU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[240])))
	fV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[241])))
	a3 = Fn3937(m, b+8, b+192, fT, fU, fV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[242]))) = a3
	if a3 == 0 {
		goto a
	}
	g = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	f4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[244])))
	f5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[245])))
	a4 = Fn3937(m, b+4, b+192, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[246]))) = a4
	if a4 == 0 {
		goto a
	}
	e = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f9
	ga = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b))) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	gi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[255])))
	gj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
	a5 = Fn3937(m, b, b+192, gh, gi, gj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257]))) = a5
	if a5 == 0 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		ab = 0
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	ac = 0
	if a7 == ac {
		ba = ac
		goto c
	}
	ab = ac
b:
	m.G0 = b + 240
	return ab
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ab = ba
	goto b
a:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		ab = ae
		goto b
	}
	ad = -1
	a9 = a8 + ad
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		ab = ad
		goto b
	}
	ba = ad
	goto c
}
func Fn5171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d4, b, bq, d5, aq, br, aK, bs, aL, bt, d6, d7, aM, bu, aN, bv int32
	var ar, d8, d9, ea, eb, ec, bw, aO, aP, bx, ed, by, bz, aQ, x, y int32
	var ee, ef, eg, eh, bA, ei, k, d, ej, ek, el, em, en, bB, eo, aR int32
	var ep, R, bC, bD, eq, er, es, bE, l, et, eu, aS, aT, bF, bG, bH int32
	var bI, bJ, S, z, bK, e, bL, bM, bN, bO, ev, ew, ex, ey, bP, bQ int32
	var bR, bS, as, ez, eA, q, eB, eC, aU, aV, bT, bU, bV, bW, A, bX int32
	var bY, at, aW, eD, eE, t, bZ, T, b0, b1, b2, b3, b4, b5, b6, aX int32
	var b7, b8, b9, ca, eF, aY, eG, U, cb, cc, eH, eI, eJ, cd, ce, cf int32
	var cg, n, eK, eL, aZ, a0, ch, ci, cj, ck, B, V, cl, cm, c, cn int32
	var co, cp, cq, cr, eM, a1, eN, W, cs, ct, eO, eP, eQ, cu, g, cv int32
	var eR, a2, eS, X, cw, cx, eT, eU, eV, cy, o, eW, eX, a3, a4, cz int32
	var cA, cB, cC, Y, C, cD, cE, Z, cF, cG, cH, cI, eY, eZ, a5, a6 int32
	var cJ, cK, cL, cM, aa, D, cN, cO, E, cP, cQ, cR, cS, cT, cU, e0 int32
	var e1, e2, au, e3, h, a7, e4, cV, e5, e6, e7, e8, e9, fa, fb, fc int32
	var fd, fe, ff, av, fg, cW, f, a8, fh, cX, fi, fj, fk, fl, fm, fn int32
	var fo, fp, fq, fr, fs, aw, ft, cY, cZ, c0, c1, i, a9, fu, c2, fv int32
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, ax, fG, c3, c4, c5, c6 int32
	var c7, p, ba, fH, fI, fJ, c8, c9, da, fK, fL, fM, fN, bb, bc, bd int32
	var be, F, db, dc, dd, de, df, dg, fO, fP, bf, bg, dh, di, dj, dk int32
	var ay, dl, dm, G, dn, fQ, u, do, ab, dp, dq, dr, ds, dt, du, bh int32
	var dv, dw, dx, fR, bi, bj, bk, bl, bm, bn, dy, dz, fS, dA, fT, fU int32
	var bo, az, aA, aB, aC, aD, aE, dB, dC, ac, ad, ae, af, ag, bp, H int32
	var I, J, K, L, N, ah, O, dD, dE, dF, dG, dH, dI, dJ, dK, r int32
	var P, Q, ai, dL, dM, dN, dO, aj, ak, dP, al, am, an, dQ, dR, v int32
	var w, dS, dT, j, dU, s, aF, dV, dW, aG, dX, dY, ao, aH, fV, fW int32
	var fX, aI, dZ, d0, aJ, d1, d2, d3, ap int32
	var fY int64
	_, _ = ea, fX
	d4 = m.G0
	b = d4 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bq = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d5
	fY = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fY
	if l3 == 0 {
		goto A
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto e
	}
	if aq == 0 {
		goto A
	}
	br = l1 + l2<<2
	switch l2 {
	case 0:
		goto ap
	case 1:
		goto B
	case 2:
		goto aq
	default:
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar + 39728
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar + 27635
	d8 = m.G15
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_Format(m, d9, ar+124861, b)
	a = m.M
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aJ == 0 {
		goto l
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d1 {
		goto l
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d2
	if d2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
l:
	d3 = m.G1
	Fn5020(m, d3+39697, 690, d3+1555)
	a = m.M
	ap = 0
g:
	m.G0 = b + 112
	return ap
e:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aI == 0 {
		goto f
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dZ {
		goto f
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = d0
	if d0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aH + 39728
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH + 27635
	fV = m.G15
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_Format(m, fW, aH+124861, b+32)
	a = m.M
	goto e
as:
	ao = x + 2
	goto b
at:
	ao = x + 3
	goto b
h:
	ei = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[260])))
	ek = m.Env.PyObject_IsInstance(m, d, ej)
	a = m.M
	if ek != 0 {
		goto m
	}
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[261])))
	en = m.Env.PyObject_IsInstance(m, d, em)
	a = m.M
	if en != 0 {
		goto m
	}
	bB = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[262])))
	aR = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[263])))
	ep = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, eo, aR, ep)
	a = m.M
	if R == 0 {
		goto au
	}
	bC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bC {
		l = R
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bC + 1
	l = R
C:
	et = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eu = m.G12
	if et == eu {
		goto av
	}
	bJ = b + 84
	S = l
	z = 0
	bK = -2147483647
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	e = Fn5014(m, S, bJ, bK)
	a = m.M
	if z == 0 {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	bN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
D:
	if e != 0 {
		goto ax
	}
	j = 702
a:
	dU = m.G1
	Fn5020(m, dU+39697, j, dU+1555)
	a = m.M
ay:
	s = 0
i:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aF == 0 {
		goto o
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dV {
		goto o
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dW
	if dW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
o:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aG == 0 {
		ap = s
		goto g
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dX {
		ap = s
		goto g
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dY
	if dY != 0 {
		ap = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	ap = s
	goto g
E:
	bw = (2 - l2) & 3
	if bw == 0 {
		aQ = l2
		goto az
	}
	aO = l2
	aP = b + 56 + l2<<2
	bx = bw
aA:
	ed = *(*int32)(unsafe.Add(a, uint32(aP)))
	if ed == 0 {
		ao = aO
		goto b
	}
	by = aO + 1
	bz = bx + -1
	if bz != 0 {
		aO = by
		aP = aP + 4
		bx = bz
		goto aA
	}
	aQ = by
az:
	if uint32(l2+1) < 3 {
		goto h
	}
	x = aQ
	y = b + 56 + aQ<<2
aB:
	ee = *(*int32)(unsafe.Add(a, uint32(y)))
	if ee == 0 {
		ao = x
		goto b
	}
	ef = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if ef != 0 {
		goto aC
	}
	ao = x + 1
	goto b
ap:
	eb = m.G1
	ec = Fn5123(m, l3, br, b+80, b+56, l2, aq, eb+39728)
	a = m.M
	if ec < 0 {
		goto e
	}
	goto E
A:
	if l2 != 2 {
		goto ar
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bu {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bu + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bv {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bv + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	goto h
B:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bt {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bt + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	d6 = m.G1
	d7 = Fn5123(m, l3, br, b+80, b+56, l2, aq, d6+39728)
	a = m.M
	if d7 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto E
aq:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bs {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bs + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	goto B
aC:
	eg = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if eg == 0 {
		goto as
	}
	eh = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if eh == 0 {
		goto at
	}
	bA = x + 4
	if bA != 2 {
		x = bA
		y = y + 16
		goto aB
	}
	goto h
j:
	if w == 0 {
		s = v
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dS {
		s = v
		goto i
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dT
	if dT != 0 {
		s = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	s = v
	goto i
p:
	dQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dQ {
		v = al
		w = an
		goto j
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dR
	if dR != 0 {
		v = al
		w = an
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	v = al
	w = an
	goto j
c:
	dP = m.G1
	Fn5020(m, dP+39697, ak, dP+1555)
	a = m.M
	al = 0
	am = c
	an = aj
	goto p
q:
	aj = 0
	ak = 708
	goto c
d:
	if r == 0 {
		goto r
	}
	dL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dL {
		goto r
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dM
	if dM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	dN = m.G1
	Fn5020(m, dN+39697, ai, dN+1555)
	a = m.M
	dO = 0
	if P != 0 {
		al = dO
		am = P
		an = Q
		goto p
	}
	v = dO
	w = Q
	goto j
s:
	dD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dD {
		goto F
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dE
	if dE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
F:
	if I == 0 {
		goto t
	}
	dF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dF {
		goto t
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dG
	if dG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	if H == 0 {
		goto u
	}
	dH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dH {
		goto u
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dI
	if dI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	if N == 0 {
		r = J
		P = K
		Q = L
		ai = O
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dJ {
		r = J
		P = K
		Q = L
		ai = O
		goto d
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dK
	if dK != 0 {
		r = J
		P = K
		Q = L
		ai = O
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	r = J
	P = K
	Q = L
	ai = O
	goto d
k:
	if af == 0 {
		r = ac
		P = ad
		Q = ae
		ai = ag
		goto d
	}
	bp = 0
	H = bp
	I = bp
	J = ac
	K = ad
	L = ae
	N = bp
	ah = af
	O = ag
	goto s
G:
	dB = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dB {
		ac = aA
		ad = aB
		ae = aC
		af = aD
		ag = aE
		goto k
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dC
	if dC != 0 {
		ac = aA
		ad = aB
		ae = aC
		af = aD
		ag = aE
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	ac = aA
	ad = aB
	ae = aC
	af = aD
	ag = aE
	goto k
v:
	bo = 0
	az = g
	aA = bo
	aB = c
	aC = bo
	aD = bo
	aE = 708
	goto G
aH:
	dy = 0
	Fn5055(m, ab, dy, dy)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(ab)))
	fS = m.G5
	if 1073741823 < dz {
		aj = fS
		ak = au
		goto c
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dA
	fT = m.G5
	if dA != 0 {
		aj = fT
		ak = au
		goto c
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	fU = m.G5
	aj = fU
	ak = au
	goto c
H:
	if bi == 0 {
		ac = bj
		ad = bk
		ae = bl
		af = bm
		ag = bn
		goto k
	}
	az = bi
	aA = bj
	aB = bk
	aC = bl
	aD = bm
	aE = bn
	goto G
w:
	eK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eL = m.G12
	if eK == eL {
		goto aI
	}
	B = 0
	V = n
	cl = b + 84
	cm = -2147483647
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	c = Fn5014(m, V, cl, cm)
	a = m.M
	if B == 0 {
		goto x
	}
	cn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cn {
		goto x
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = co
	if co != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	cp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cp {
		goto I
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cq
	if cq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
I:
	if c != 0 {
		goto aK
	}
	j = 707
	goto a
aL:
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ce {
		goto J
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	cg = m.G1
	Fn5020(m, cg+39697, 702, cg+1555)
	a = m.M
	goto ay
aM:
	ca = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[262])))
	aY = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[264])))
	eG = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eF, aY, eG)
	a = m.M
	if U == 0 {
		goto aN
	}
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cb {
		n = U
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cb + 1
	n = U
	goto w
m:
	as = 703
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[265])))
	q = Fn5011(m, eA)
	a = m.M
	if q == 0 {
		j = as
		goto a
	}
	eB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eC = m.G12
	if eB == eC {
		goto aO
	}
	A = q
	bX = b + 84
	bY = -2147483647
	at = 0
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	aW = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eE
	t = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[268])))
	if t == 0 {
		b5 = A
		b6 = at
		goto aQ
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bZ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bZ + 1
aR:
	T = m.Env.PyObject_Vectorcall(m, A, bX, bY, t)
	a = m.M
	Fn4998(m, at)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b0 {
		goto K
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b1
	if b1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	b2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b2 {
		goto L
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b3
	if b3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if T != 0 {
		goto aS
	}
	b4 = 0
	b5 = b4
	b6 = b4
aQ:
	aX = 0
	bi = b5
	bj = aX
	bk = aX
	bl = aX
	bm = b6
	bn = 703
	goto H
au:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto M
	}
	eq = m.G22
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_GivenExceptionMatches(m, bD, er)
	a = m.M
	if es != 0 {
		goto aT
	}
	j = 702
	goto a
M:
	bE = Fn5023(m, aR)
	a = m.M
	if bE != 0 {
		l = bE
		goto C
	}
	j = 702
	goto a
aT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
av:
	aS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bF {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bF + 1
aU:
	bG = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bG {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bG + 1
aV:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	bJ = b + 80
	S = aS
	z = aT
	bK = 2
	goto aw
ax:
	ev = m.G18
	if e == ev {
		goto O
	}
	ew = m.G17
	if e == ew {
		goto O
	}
	ex = m.G5
	if e != ex {
		goto aW
	}
O:
	ey = m.G18
	bQ = base.B2i32(e == ey)
aX:
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	if bQ != 0 {
		goto aM
	}
	goto m
aW:
	bP = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if bP < 0 {
		goto aL
	}
	bQ = bP
	goto aX
aO:
	aU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bT {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bT + 1
aY:
	bU = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bU {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bU + 1
aZ:
	bV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bV {
		goto Q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bW
	if bW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	A = aU
	bX = b + 80
	bY = 2
	at = aV
	goto aP
aS:
	b7 = 0
	Fn5055(m, T, b7, b7)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b8 {
		j = as
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b9
	if b9 != 0 {
		j = as
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	j = as
	goto a
aN:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto R
	}
	eH = m.G22
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_GivenExceptionMatches(m, cc, eI)
	a = m.M
	if eJ != 0 {
		goto a0
	}
	j = 707
	goto a
R:
	cd = Fn5023(m, aY)
	a = m.M
	if cd != 0 {
		n = cd
		goto w
	}
	j = 707
	goto a
a0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aI:
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ch {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ch + 1
a1:
	ci = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ci {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ci + 1
a2:
	cj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cj {
		goto S
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ck
	if ck != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	B = a0
	V = aZ
	cl = b + 80
	cm = 2
	goto aJ
aK:
	cr = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[262])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[269])))
	eN = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eM, a1, eN)
	a = m.M
	if W == 0 {
		goto a3
	}
	cs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cs {
		g = W
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cs + 1
	g = W
T:
	cv = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[262])))
	a2 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[270])))
	eS = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, eR, a2, eS)
	a = m.M
	if X == 0 {
		goto a4
	}
	cw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cw {
		o = X
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cw + 1
	o = X
U:
	eW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eX = m.G12
	if eW == eX {
		goto a5
	}
	Y = o
	C = 0
	cD = b + 84
	cE = -2147483647
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	Z = Fn5014(m, Y, cD, cE)
	a = m.M
	if C == 0 {
		goto y
	}
	cF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cF {
		goto y
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cG
	if cG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	cH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cH {
		goto V
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cI
	if cI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
V:
	if Z == 0 {
		goto v
	}
	eY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eZ = m.G12
	if eY == eZ {
		goto a7
	}
	aa = g
	D = 0
	cN = b + 84
	cO = -2147483646
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	E = Fn5014(m, aa, cN, cO)
	a = m.M
	if D == 0 {
		goto z
	}
	cP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cP {
		goto z
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cQ
	if cQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	cR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cR {
		goto W
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cS
	if cS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	cT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cT {
		goto X
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cU
	if cU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
X:
	if E == 0 {
		goto q
	}
	e0 = m.G5
	if E != e0 {
		goto a9
	}
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[265])))
	au = 710
	e3 = m.G5
	h = Fn5011(m, e2)
	a = m.M
	if h == 0 {
		aj = e3
		ak = au
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e4 = m.G27
	if a7 != e4 {
		goto ba
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cV {
		f = d
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cV + 1
	f = d
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fh = m.G27
	if a8 != fh {
		goto bb
	}
	cX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cX {
		i = k
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cX + 1
	i = k
Z:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fu = m.G27
	if a9 != fu {
		goto bc
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		p = c
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c2 + 1
	p = c
aa:
	ba = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fJ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	c9 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	da = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fN = m.G5
	bb = 25
	bc = 31
	bd = 2
	be = 7
	F = Fn5148(m, b+80, 6, fM+(fL+fK)+67, c9<<(uint(bb)%32)>>(uint(bc)%32)+int32(uint32(c9)>>(uint(bd)%32))&be|(c8<<(uint(bb)%32)>>(uint(bc)%32)+int32(uint32(c8)>>(uint(bd)%32))&be)|(da<<(uint(bb)%32)>>(uint(bc)%32)+int32(uint32(da)>>(uint(bd)%32))&be))
	a = m.M
	if F != 0 {
		goto bd
	}
	H = p
	I = f
	J = 0
	K = c
	L = fN
	N = i
	ah = h
	O = 711
	goto s
a3:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto be
	}
	eO = m.G22
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, ct, eP)
	a = m.M
	if eQ == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
be:
	cu = Fn5023(m, a1)
	a = m.M
	if cu == 0 {
		goto q
	}
	g = cu
	goto T
a4:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto bf
	}
	eT = m.G22
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_GivenExceptionMatches(m, cx, eU)
	a = m.M
	if eV == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bf:
	cy = Fn5023(m, a2)
	a = m.M
	if cy == 0 {
		goto v
	}
	o = cy
	goto U
a5:
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cz {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cz + 1
bg:
	cA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cA {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cA + 1
bh:
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cB {
		goto ab
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cC
	if cC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	Y = a3
	C = a4
	cD = b + 80
	cE = 2
	goto a6
a7:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cJ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = cJ + 1
bi:
	cK = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cK {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cK + 1
bj:
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		goto ac
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ac:
	aa = a5
	D = a6
	cN = b + 80
	cO = 3
	goto a8
ad:
	H = c3
	I = c4
	J = 0
	K = c
	L = c5
	N = c6
	ah = h
	O = c7
	goto s
ae:
	c1 = 0
	c3 = c1
	c4 = cY
	c5 = cZ
	c6 = c1
	c7 = c0
	goto ad
a9:
	cW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cW {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cW + 1
bk:
	al = E
	am = c
	an = E
	goto p
ba:
	e5 = m.G26
	if a7 != e5 {
		goto bl
	}
	e6 = m.G26
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+44))
	e8 = m.T0[e7].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	av = e8
af:
	fg = m.G5
	if av != 0 {
		f = av
		goto Y
	}
	cY = 0
	cZ = fg
	c0 = 711
	goto ae
bl:
	e9 = m.G10
	if a7 == e9 {
		fa = m.G10
		fb = *(*int32)(unsafe.Add(a, uint32(fa)+44))
		fc = m.T0[fb].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		av = fc
		goto af
	}
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[274])))
	ff = m.Env.PyObject_Format(m, d, fe)
	a = m.M
	av = ff
	goto af
bb:
	fi = m.G26
	if a8 != fi {
		goto bm
	}
	fj = m.G26
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+44))
	fl = m.T0[fk].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	aw = fl
ag:
	ft = m.G5
	if aw != 0 {
		i = aw
		goto Z
	}
	cY = f
	cZ = ft
	c0 = 711
	goto ae
bm:
	fm = m.G10
	if a8 == fm {
		fn = m.G10
		fo = *(*int32)(unsafe.Add(a, uint32(fn)+44))
		fp = m.T0[fo].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		aw = fp
		goto ag
	}
	fq = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[274])))
	fs = m.Env.PyObject_Format(m, k, fr)
	a = m.M
	aw = fs
	goto ag
bc:
	fv = m.G26
	if a9 != fv {
		goto bn
	}
	fw = m.G26
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+44))
	fy = m.T0[fx].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ax = fy
ah:
	fG = m.G5
	if ax != 0 {
		p = ax
		goto aa
	}
	c3 = 0
	c4 = f
	c5 = fG
	c6 = i
	c7 = 711
	goto ad
bn:
	fz = m.G10
	if a9 == fz {
		fA = m.G10
		fB = *(*int32)(unsafe.Add(a, uint32(fA)+44))
		fC = m.T0[fB].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ax = fC
		goto ah
	}
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[274])))
	fF = m.Env.PyObject_Format(m, c, fE)
	a = m.M
	ax = fF
	goto ah
bd:
	db = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < db {
		goto ai
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dc
	if dc != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	dd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dd {
		goto aj
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = de
	if de != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	df = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < df {
		goto ak
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dg
	if dg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ak:
	fO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fP = m.G12
	if fO == fP {
		goto bo
	}
	ay = 0
	dl = b + 72
	dm = -2147483647
	G = h
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	dn = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fQ
	u = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[268])))
	if u == 0 {
		dv = ay
		dw = F
		dx = G
		goto bq
	}
	do = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < do {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = do + 1
br:
	ab = m.Env.PyObject_Vectorcall(m, G, dl, dm, u)
	a = m.M
	Fn4998(m, ay)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dp {
		goto al
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dq
	if dq != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
al:
	dr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dr {
		goto am
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ds
	if ds != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
am:
	dt = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dt {
		goto an
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = du
	if du != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
an:
	if ab != 0 {
		goto aH
	}
	bh = 0
	dv = bh
	dw = bh
	dx = bh
bq:
	fR = m.G5
	bi = dv
	bj = dw
	bk = c
	bl = fR
	bm = dx
	bn = 710
	goto H
bo:
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dh {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = dh + 1
bs:
	di = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < di {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = di + 1
bt:
	dj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dj {
		goto ao
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dk
	if dk != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	ay = bg
	dl = b + 68
	dm = 2
	G = bf
	goto bp
}
func Fn5292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, eG, b, bW, bj, bk, bX, bl, bY, bm, bZ, eH, eI, b0, eJ, b1 int32
	var eK, b2, aA, eL, bn, eM, aB, b3, bo, bp, b4, bq, b5, eN, b6, eO int32
	var eP, eQ, eR, Q, eS, b7, b8, eT, eU, eV, R, eW, aC, aD, aE, eX int32
	var b9, ca, aF, br, bs, bt, eY, bu, cb, eZ, e0, e1, e2, e3, cc, cd int32
	var K, e4, e5, aG, L, ce, cf, y, h, S, f, cg, e6, e7, ch, e8 int32
	var e9, fa, j, ci, fb, fc, cj, ck, cl, cm, cn, aH, aI, fd, co, bv int32
	var fe, aJ, bw, aK, aL, cp, aM, g, T, i, z, ff, fg, cq, fh, bx int32
	var cr, by, cs, bz, ct, bA, cu, cv, fi, fj, fk, cw, cx, cy, fl, bB int32
	var fm, U, cz, cA, fn, fo, fp, cB, p, fq, fr, fs, q, cC, ft, cD int32
	var fu, cE, fv, fw, A, bC, bD, bE, fx, aN, fy, fz, fA, cF, v, cG int32
	var cH, fB, fC, cI, fD, fE, cJ, cK, cL, cM, cN, N, cO, cP, cQ, cR int32
	var cS, fF, fG, bF, bG, cT, cU, cV, cW, O, B, cX, cY, cZ, fH, C int32
	var c0, V, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de int32
	var r, df, dg, dh, di, fI, fJ, dj, fK, fL, fM, d, fN, dk, fO, dl int32
	var fP, fQ, c, dm, aO, dn, W, fR, do, fS, fT, bH, dp, fU, dq, s int32
	var fV, fW, fX, fY, fZ, aP, dr, ds, f0, dt, f1, aQ, bI, du, dv, dw int32
	var dx, dy, X, dz, dA, bJ, bK, bL, f2, f3, dB, dC, f4, bM, dD, f5 int32
	var dE, t, f6, f7, f8, f9, ga, aR, dF, dG, gb, gc, gd, ge, gf, dH int32
	var gg, bN, gh, gi, gj, bO, dI, gk, gl, bP, gm, gn, dJ, gp, bQ, gq int32
	var gr, bR, dK, gs, aS, gt, dL, gu, dM, gv, bS, gw, gx, aT, gy, dN int32
	var gz, dO, gA, bT, gB, u, gC, gD, gE, gF, gG, aU, dP, dQ, bU, bV int32
	var w, dR, gH, gI, e, dS, dT, dU, dV, dW, dX, dY, gJ, gK, dZ, d0 int32
	var d1, aV, Y, Z, aa, ab, ac, ad, ae, af, P, ag, ah, ai, aj, ak int32
	var al, d2, d3, aW, aX, aY, aZ, a0, a1, a2, a3, d4, d5, am, an, ao int32
	var ap, aq, ar, as, d6, d7, d8, d9, a4, a5, a6, a7, a8, a9, ba, ea int32
	var eb, D, E, F, G, H, I, J, ec, ed, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, k, l, n, o, en, at, x, au, av, eo, ep, eq, er int32
	var bb, es, et, bc, eu, ev, bd, ew, ex, ey, be, gL, gM, gN, bf, ez int32
	var eA, bg, eB, eC, bh, eD, eE, eF, aw, ax int32
	var gO, gP int64
	var gQ, gR, ay, az float64
	_, _, _ = eS, eV, gN
	bi = 0
	eG = m.G0
	b = eG - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	bW = m.G1
	gO = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[276])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = gP
	if l3 == bi {
		goto C
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bj < 0 {
		goto p
	}
	if bj == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto F
	case 3:
		goto ak
	default:
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q + 68015
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q + 27635
	eS = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto am
	}
	b7 = Q + 6745
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b7
	if l2 < 2 {
		goto ao
	}
	b8 = 3
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b8
	eT = m.G15
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = m.Env.PyErr_Format(m, eU, Q+124861, b)
	a = m.M
h:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bg == 0 {
		goto q
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eB {
		goto q
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eC
	if eC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
q:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bh == 0 {
		goto r
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eD {
		goto r
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eE
	if eE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
r:
	eF = m.G1
	Fn5199(m, eF+67947, 421, eF+3164)
	a = m.M
	aw = 0
	ax = b
i:
	m.G0 = ax + 112
	return aw
p:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bf == 0 {
		goto h
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ez {
		goto h
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eA
	if eA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto h
G:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = be + 68015
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = be + 27635
	gL = m.G15
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, be+124861, b+32)
	a = m.M
	goto p
H:
	if av == 0 {
		goto s
	}
	eo = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eo {
		goto s
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ep
	if ep != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
s:
	if au == 0 {
		goto t
	}
	eq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < eq {
		goto t
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = er
	if er != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
t:
	bb = *(*int32)(unsafe.Add(a, uint32(x)+88))
	if bb == 0 {
		goto u
	}
	es = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < es {
		goto u
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = et
	if et != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
u:
	bc = *(*int32)(unsafe.Add(a, uint32(x)+92))
	if bc == 0 {
		goto v
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eu {
		goto v
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ev
	if ev != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
v:
	bd = *(*int32)(unsafe.Add(a, uint32(x)+96))
	if bd == 0 {
		aw = at
		ax = x
		goto i
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ew {
		aw = at
		ax = x
		goto i
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ex
	if ex != 0 {
		aw = at
		ax = x
		goto i
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	aw = at
	ax = x
	goto i
c:
	en = m.G1
	Fn5199(m, en+67947, n, en+3164)
	a = m.M
	at = 0
	x = k
	au = l
	av = o
	goto H
I:
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
	k = ei
	l = ej
	n = ek
	o = el
	goto c
j:
	if E == 0 {
		goto w
	}
	ec = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ec {
		goto w
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ed
	if ed != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
w:
	if D == 0 {
		goto x
	}
	ee = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ee {
		goto x
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ef
	if ef != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	if J == 0 {
		k = F
		l = G
		n = H
		o = I
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eg {
		k = F
		l = G
		n = H
		o = I
		goto c
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eh
	if eh != 0 {
		k = F
		l = G
		n = H
		o = I
		goto c
	}
	ei = F
	ej = G
	ek = H
	el = I
	em = J
	goto I
J:
	ea = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ea {
		D = a4
		E = a5
		F = b
		G = a7
		H = a8
		I = a9
		J = ba
		goto j
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eb
	if eb != 0 {
		D = a4
		E = a5
		F = b
		G = a7
		H = a8
		I = a9
		J = ba
		goto j
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	D = a4
	E = a5
	F = b
	G = a7
	H = a8
	I = a9
	J = ba
	goto j
K:
	d9 = 0
	a4 = d9
	a5 = d9
	a6 = g
	a7 = d6
	a8 = d7
	a9 = f
	ba = d8
	goto J
k:
	if ao == 0 {
		D = am
		E = an
		F = b
		G = ap
		H = aq
		I = ar
		J = as
		goto j
	}
	a4 = am
	a5 = an
	a6 = ao
	a7 = ap
	a8 = aq
	a9 = ar
	ba = as
	goto J
L:
	d4 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < d4 {
		am = aW
		an = aX
		ao = aZ
		ap = a0
		aq = a1
		ar = a2
		as = a3
		goto k
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = d5
	if d5 != 0 {
		am = aW
		an = aX
		ao = aZ
		ap = a0
		aq = a1
		ar = a2
		as = a3
		goto k
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	am = aW
	an = aX
	ao = aZ
	ap = a0
	aq = a1
	ar = a2
	as = a3
	goto k
f:
	cg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	e6 = m.G16
	e7 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[278])))
	if cg == e6 {
		goto aq
	}
	e8 = m.G35
	if cg != e8 {
		goto ar
	}
aq:
	e9 = Fn5253(m, y, ch)
	a = m.M
	j = e9
as:
	if j != 0 {
		goto at
	}
	k = b
	l = 0
	n = 425
	o = f
	goto c
au:
	e1 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[279])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	e3 = m.G27
	if e2 == e3 {
		K = aF
		goto av
	}
	cc = 0
	cd = Fn5241(m, aF, e1)
	a = m.M
	if cd == cc {
		k = b
		l = b9
		n = ca
		o = cc
		goto c
	}
	K = cd
av:
	e4 = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[280])))
	aG = m.Env.PyUnicode_Concat(m, e5, K)
	a = m.M
	if aG != 0 {
		goto aw
	}
	L = 0
	aW = L
	aX = L
	aY = K
	aZ = L
	a0 = L
	a1 = 424
	a2 = L
	a3 = L
	goto L
M:
	eY = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[281])))
	cb = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < cb {
		y = br
		h = bs
		S = bt
		f = bu
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = cb + 1
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[281])))
	y = br
	h = bs
	S = bt
	f = e0
	goto f
l:
	eW = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aE = b + 104
	if R == eW {
		br = aC
		bs = aD
		bt = aE
		goto M
	}
	eX = m.G1
	b9 = 0
	ca = 424
	aF = m.Env.PyObject_Repr(m, R)
	a = m.M
	if aF != 0 {
		goto au
	}
	k = b
	l = b9
	n = ca
	o = 0
	goto c
C:
	switch l2 + -2 {
	case 0:
		bo = bi
		goto N
	case 1:
		goto ax
	default:
		goto al
	}
D:
	eH = m.G1
	eI = Fn5240(m, l3, l1+l2<<2, b+64, b+88, l2, bj, eH+68015)
	a = m.M
	if eI < 0 {
		goto p
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b0 != 0 {
		aA = b0
		goto ay
	}
	eJ = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < b1 {
		goto az
	}
	eK = m.G5
	*(*int32)(unsafe.Add(a, uint32(eK))) = b1 + 1
az:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b2
	aA = b2
ay:
	if 1 < uint32(l2) {
		R = aA
		goto l
	}
	eL = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if eL == 0 {
		ey = l2
		goto G
	}
	bn = l2 + 1
	if bn == 2 {
		R = aA
		goto l
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b+88+bn<<2)))
	if eM == 0 {
		ey = bn
		goto G
	}
	R = aA
	goto l
E:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < bZ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = bZ + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bm
	goto D
F:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bY {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = bY + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bl
	goto E
ak:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < bX {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = bX + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	goto F
N:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b4 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b4 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)))
	b5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b5 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b5 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	if bo != 0 {
		R = bo
		goto l
	}
	eN = m.G5
	b6 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < b6 {
		goto aF
	}
	eO = m.G5
	*(*int32)(unsafe.Add(a, uint32(eO))) = b6 + 1
aF:
	eP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	eR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	br = eR
	bs = eQ
	bt = b + 104
	goto M
ax:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b3 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b3 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aB
	bo = aB
	goto N
am:
	b7 = Q + 7219
	goto an
ao:
	b8 = 2
	goto ap
aw:
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ce {
		y = aC
		h = aD
		S = aE
		f = aG
		goto f
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cf
	if cf != 0 {
		y = aC
		h = aD
		S = aE
		f = aG
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = aC
	h = aD
	S = aE
	f = aG
	goto f
ar:
	fa = m.Env.PyObject_GetItem(m, y, ch)
	a = m.M
	j = fa
	goto as
at:
	ci = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fb = m.G14
	if ci == fb {
		goto aH
	}
	fc = m.G13
	if ci != fc {
		goto aI
	}
aH:
	cj = *(*int32)(unsafe.Add(a, uint32(j)))
	if cj <= 1073741823 {
		goto aJ
	}
	aM = 0
	g = j
	T = 0
y:
	i = 0
	z = aM
aK:
	if T != 0 {
		goto aL
	}
	ff = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fg = m.G14
	cq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ff != fg {
		goto aM
	}
	if cq <= z {
		goto m
	}
	fh = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(fh+z<<2)))
	cr = *(*int32)(unsafe.Add(a, uint32(bx)))
	if cr < 1073741824 {
		bz = bx
		ct = cr
		goto O
	}
	bA = bx
P:
	r = bA
	df = z + 1
aN:
	if i == 0 {
		goto z
	}
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dg {
		goto z
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dh
	if dh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	di = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fI = m.G16
	fJ = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[282])))
	if di == fI {
		goto aO
	}
	fK = m.G35
	if di != fK {
		goto aP
	}
aO:
	fL = Fn5253(m, r, dj)
	a = m.M
	d = fL
aQ:
	if d != 0 {
		goto aR
	}
	d6 = r
	d7 = 426
	d8 = 0
	goto K
n:
	d2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < d2 {
		goto Q
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = d3
	if d3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Q:
	if ah == 0 {
		am = af
		an = ag
		ao = ai
		ap = aj
		aq = ak
		ar = f
		as = al
		goto k
	}
	aW = af
	aX = ag
	aY = ah
	aZ = ai
	a0 = aj
	a1 = ak
	a2 = f
	a3 = al
	goto L
g:
	af = Y
	P = Z
	ag = 0
	ah = aa
	ai = ab
	aj = ac
	ak = ad
	al = ae
	goto n
R:
	if 1073741823 < bw {
		aM = aJ
		g = aK
		T = aL
		goto y
	}
	cp = bw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cp
	if cp != 0 {
		aM = aJ
		g = aK
		T = aL
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	aM = aJ
	g = aK
	T = aL
	goto y
aI:
	cm = 425
	cn = 0
	aH = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if aH != 0 {
		goto aS
	}
	aI = 0
	Y = aI
	Z = j
	aa = aI
	ab = aI
	ac = cn
	ad = cm
	ae = aI
	goto g
aJ:
	ck = cj + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = ck
	cl = 0
	aJ = cl
	bw = ck
	aK = j
	aL = cl
	goto R
aS:
	fd = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fd)+112))
	if co == 0 {
		bv = 0
		Y = bv
		Z = j
		aa = bv
		ab = aH
		ac = cn
		ad = cm
		ae = bv
		goto g
	}
	fe = *(*int32)(unsafe.Add(a, uint32(j)))
	aJ = -1
	bw = fe
	aK = aH
	aL = co
	goto R
o:
	Y = 0
	Z = d
	aa = c
	ab = g
	ac = r
	ad = dm
	ae = aV
	goto g
aT:
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dW {
		goto S
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dX
	if dX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	dY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dY {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dY + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	dZ = m.Env.PyObject_VectorcallMethod(m, gK, b+100, int32(-2147483645), int32(0))
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < d0 {
		goto T
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d1
	if d1 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	if dZ == 0 {
		goto aV
	}
	at = dZ
	x = b
	au = r
	av = f
	goto H
m:
	cw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cw {
		goto U
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cx
	if cx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	cy = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[284])))
	bB = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[285])))
	fm = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, fl, bB, fm)
	a = m.M
	if U == 0 {
		goto aW
	}
	cz = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cz {
		p = U
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cz + 1
	p = U
V:
	fq = m.G5
	if f != fq {
		q = f
		goto aX
	}
	fr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[286])))
	q = fs
aX:
	cC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cC {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = cC + 1
aY:
	ft = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[287])))
	fu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(fu)+72))
	if cE == 0 {
		goto aZ
	}
	fv = m.T0[cE].(func(*base.Module, int32, int32) int32)(m, h, cD)
	a = m.M
	A = fv
a0:
	bC = 430
	bD = 0
	if A != 0 {
		goto a1
	}
	bE = 0
	af = bE
	P = p
	ag = q
	ah = bD
	ai = bE
	aj = i
	ak = bC
	al = bE
	goto n
aL:
	cu = m.T0[T].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if cu != 0 {
		r = cu
		df = z
		goto aN
	}
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto m
	}
	fi = m.G25
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = Fn5256(m, cv, fj)
	a = m.M
	if fk != 0 {
		goto a2
	}
	d6 = i
	d7 = 425
	d8 = 0
	goto K
O:
	*(*int32)(unsafe.Add(a, uint32(bz))) = ct + 1
	bA = bz
	goto P
aM:
	if cq <= z {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(g+16+z<<2)))
	cs = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cs {
		bA = by
		goto P
	}
	bz = by
	ct = cs
	goto O
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aW:
	cA = m.Env.PyErr_Occurred(m)
	a = m.M
	if cA == 0 {
		goto W
	}
	fn = m.G22
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_GivenExceptionMatches(m, cA, fo)
	a = m.M
	if fp != 0 {
		goto a3
	}
	k = b
	l = i
	n = 429
	o = f
	goto c
W:
	cB = Fn5201(m, bB)
	a = m.M
	if cB != 0 {
		p = cB
		goto V
	}
	k = b
	l = i
	n = 429
	o = f
	goto c
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aZ:
	fw = m.Env.PyObject_GetAttr(m, h, cD)
	a = m.M
	A = fw
	goto a0
a1:
	fx = m.G1
	aN = m.Env.PyObject_Repr(m, A)
	a = m.M
	if aN == 0 {
		goto X
	}
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[279])))
	fz = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	fA = m.G27
	if fz == fA {
		v = aN
		goto a4
	}
	cF = Fn5241(m, aN, fy)
	a = m.M
	if cF == 0 {
		goto X
	}
	v = cF
a4:
	cG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cG {
		goto Y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cH
	if cH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	cI = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	fD = *(*int32)(unsafe.Add(a, uint32(q)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cK = 25
	cL = 31
	cM = 2
	cN = 7
	N = Fn5278(m, b+64, 3, fD+fE+37, cJ<<(uint(cK)%32)>>(uint(cL)%32)+int32(uint32(cJ)>>(uint(cM)%32))&cN|(cI<<(uint(cK)%32)>>(uint(cL)%32)+int32(uint32(cI)>>(uint(cM)%32))&cN))
	a = m.M
	if N != 0 {
		goto a5
	}
	cO = 0
	af = cO
	P = p
	ag = q
	ah = bD
	ai = cO
	aj = i
	ak = bC
	al = v
	goto n
X:
	de = 0
	af = A
	P = p
	ag = q
	ah = bD
	ai = de
	aj = i
	ak = bC
	al = de
	goto n
a5:
	cP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cP {
		goto Z
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cQ
	if cQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	cR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cR {
		goto aa
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cS
	if cS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	fF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fG = m.G12
	if fF == fG {
		goto a6
	}
	O = p
	B = 0
	cX = -2147483647
	cY = S
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	cZ = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fH
	C = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[290])))
	if C == 0 {
		goto a8
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = c0 + 1
a9:
	V = m.Env.PyObject_Vectorcall(m, O, cY, cX, C)
	a = m.M
	if B == 0 {
		goto A
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < c1 {
		goto A
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c2
	if c2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	c3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c3 {
		goto ab
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c4
	if c4 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ab:
	c5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c5 {
		goto ac
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c6
	if c6 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ac:
	c7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c7 {
		goto ad
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c8
	if c8 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ad:
	c9 = 429
	if V == 0 {
		k = b
		l = i
		n = c9
		o = f
		goto c
	}
	Fn5250(m, V)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < da {
		k = b
		l = i
		n = c9
		o = f
		goto c
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = db
	dc = 429
	if db == 0 {
		ei = b
		ej = i
		ek = dc
		el = f
		em = V
		goto I
	}
	k = b
	l = i
	n = dc
	o = f
	goto c
a6:
	bF = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cT {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cT + 1
ba:
	cU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cU {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cU + 1
bb:
	cV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cV {
		goto ae
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cW
	if cW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	O = bF
	B = bG
	cX = 2
	cY = b + 100
	goto a7
a8:
	dd = 0
	Y = N
	Z = O
	aa = B
	ab = dd
	ac = i
	ad = 429
	ae = dd
	goto g
aP:
	fM = m.Env.PyObject_GetItem(m, r, dj)
	a = m.M
	d = fM
	goto aQ
aR:
	fN = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[287])))
	fO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if dl == 0 {
		goto bc
	}
	fP = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, h, dk)
	a = m.M
	c = fP
bd:
	dm = 426
	aO = 0
	if c != 0 {
		goto be
	}
	dn = 0
	Y = dn
	Z = d
	aa = dn
	ab = g
	ac = r
	ad = dm
	ae = aO
	goto g
bc:
	fQ = m.Env.PyObject_GetAttr(m, h, dk)
	a = m.M
	c = fQ
	goto bd
be:
	W = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fR = m.G10
	if W != fR {
		goto bf
	}
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = m.G10
	if do != fS {
		goto bg
	}
	gQ = *(*float64)(unsafe.Add(a, uint32(d)+8))
	gR = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(gQ, gR) != 0 {
		goto a
	}
	e = 1
b:
	dS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dS {
		goto af
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dT
	if dT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		goto ag
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dV
	if dV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	if e == 0 {
		i = r
		z = df
		goto aK
	}
	goto aT
bh:
	gH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = base.B2i32(gH-gI == 0)
	goto b
d:
	dR = 0
	if w < dR {
		aV = dR
		goto o
	}
	e = w
	goto b
B:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	w = bU
	goto d
e:
	u = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if u == 0 {
		aV = aO
		goto o
	}
	gC = m.G18
	if u == gC {
		goto ah
	}
	gD = m.G17
	if u == gD {
		goto ah
	}
	gE = m.G5
	if u != gE {
		goto bi
	}
ah:
	gF = m.G18
	aU = base.B2i32(u == gF)
bj:
	dP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dP {
		w = aU
		goto d
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dQ
	if dQ != 0 {
		w = aU
		goto d
	}
	bU = aU
	bV = u
	goto B
a:
	e = 0
	goto b
bf:
	f0 = m.G26
	if W != f0 {
		goto bk
	}
	if d == c {
		e = 1
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f1 = m.G26
	if dt != f1 {
		goto bl
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ != bI {
		goto bm
	}
	X = int32(uint32(aQ) >> 3)
bn:
	if X == 0 {
		e = 1
		goto b
	}
	if X == 1 {
		goto bh
	}
	dz = X << 2
	dA = 8
	bJ = d + dz + dA
	bK = c + dz + dA
	bL = X
bo:
	f2 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	f3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	dB = f2 - f3
	if uint32(bL) < 2 {
		goto bp
	}
	dC = -4
	if dB == 0 {
		bJ = bJ + dC
		bK = bK + dC
		bL = bL + -1
		goto bo
	}
bp:
	e = base.B2i32(dB == 0)
	goto b
bg:
	fT = m.G26
	if do != fT {
		goto e
	}
	ay = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(bH) {
		goto bq
	}
	dp = 1
	fU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(ay, base.F64_convert_i32_s(fU*(dp-bH&3))) != 0 {
		goto a
	}
	e = dp
	goto b
bq:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(ay)<<1) {
		goto a
	}
	dq = bH & 3
	if base.F64_ge(ay, float64(0)) == 0 {
		goto br
	}
	if 1 < uint32(dq) {
		goto a
	}
	if base.F64_lt(ay, float64(1.073741824e+09)) != 0 {
		goto a
	}
bs:
	s = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if s == 0 {
		aV = aO
		goto o
	}
	fV = m.G18
	if s == fV {
		goto ai
	}
	fW = m.G17
	if s == fW {
		goto ai
	}
	fX = m.G5
	if s != fX {
		goto bt
	}
ai:
	fY = m.G18
	aP = base.B2i32(s == fY)
bu:
	dr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dr {
		w = aP
		goto d
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ds
	if ds == 0 {
		bU = aP
		bV = s
		goto B
	}
	w = aP
	goto d
br:
	if dq == 0 {
		goto a
	}
	if base.F64_gt(ay, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto bs
bt:
	fZ = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	aP = fZ
	goto bu
bk:
	gb = m.G27
	if W != gb {
		goto bv
	}
	if d != c {
		goto bw
	}
	e = 1
	goto b
bl:
	f4 = m.G10
	if dt != f4 {
		goto e
	}
	az = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(bM) {
		goto bx
	}
	dD = 1
	f5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(az, base.F64_convert_i32_s(f5*(dD-bM&3))) != 0 {
		goto a
	}
	e = dD
	goto b
bm:
	du = 3
	dv = aQ & du
	if dv != bI&du {
		e = 0
		goto b
	}
	dw = 0
	dx = 3
	dy = int32(uint32(aQ) >> (uint(dx) % 32))
	if base.B2i32(dy-int32(uint32(bI)>>(uint(dx)%32)) != dw)&base.B2i32(dv != 1) != 0 {
		e = dw
		goto b
	}
	X = dy
	goto bn
bx:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(az)<<1) {
		goto a
	}
	dE = bM & 3
	if base.F64_ge(az, float64(0)) == 0 {
		goto by
	}
	if 1 < uint32(dE) {
		goto a
	}
	if base.F64_lt(az, float64(1.073741824e+09)) != 0 {
		goto a
	}
bz:
	t = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if t == 0 {
		aV = aO
		goto o
	}
	f6 = m.G18
	if t == f6 {
		goto aj
	}
	f7 = m.G17
	if t == f7 {
		goto aj
	}
	f8 = m.G5
	if t != f8 {
		goto bA
	}
aj:
	f9 = m.G18
	aR = base.B2i32(t == f9)
bB:
	dF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dF {
		w = aR
		goto d
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dG
	if dG == 0 {
		bU = aR
		bV = t
		goto B
	}
	w = aR
	goto d
by:
	if dE == 0 {
		goto a
	}
	if base.F64_gt(az, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto bz
bA:
	ga = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	aR = ga
	goto bB
bv:
	gf = m.G31
	if W != gf {
		goto bC
	}
	if d != c {
		goto bD
	}
	e = 1
	goto b
bw:
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gd = m.G27
	if gc != gd {
		goto e
	}
	ge = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	e = base.B2i32(ge != 0)
	goto b
bC:
	gr = m.G32
	if W != gr {
		goto e
	}
	bR = 1
	if d == c {
		e = bR
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gs = m.G32
	if dK != gs {
		goto bE
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aS != gt {
		goto a
	}
	if aS == 0 {
		e = bR
		goto b
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	dM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(dM))))
	if gu != gv {
		goto a
	}
	bS = 1
	if aS == bS {
		e = bS
		goto b
	}
	gw = m.Env.Memcmp(m, dL, dM, aS)
	a = m.M
	if gw != 0 {
		goto a
	}
	e = bS
	goto b
bD:
	dH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gg = m.G31
	if dH != gg {
		goto bF
	}
	bN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bN != gh {
		goto a
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if gi != gj {
		goto a
	}
	bO = 1
	if bN == bO {
		e = bO
		goto b
	}
	dI = 16
	gk = m.Env.Memcmp(m, d+dI, c+dI, bN)
	a = m.M
	if gk != 0 {
		goto a
	}
	e = bO
	goto b
bF:
	gl = m.G32
	if dH != gl {
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bP != gm {
		goto a
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(dJ))))
	if gn != gp {
		goto a
	}
	bQ = 1
	if bP == bQ {
		e = bQ
		goto b
	}
	gq = m.Env.Memcmp(m, d+16, dJ, bP)
	a = m.M
	if gq != 0 {
		goto a
	}
	e = bQ
	goto b
bE:
	gx = m.G31
	if dK != gx {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aT != gy {
		goto a
	}
	if aT == 0 {
		e = bR
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(dN))))
	dO = c + 16
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(dO))))
	if gz != gA {
		goto a
	}
	bT = 1
	if aT == bT {
		e = bT
		goto b
	}
	gB = m.Env.Memcmp(m, dN, dO, aT)
	a = m.M
	if gB == 0 {
		e = bT
		goto b
	}
	goto a
bi:
	gG = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	aU = gG
	goto bj
aV:
	k = b
	l = r
	n = 432
	o = f
	goto c
}
func Fn6060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ew, b, bI, ex, ar, bJ, aU, bK, aV, bL, ey, ez, aW, bM, aX, bN int32
	var as, eA, eB, eC, eD, eE, bO, aY, aZ, bP, eF, bQ, bR, a0, H, I int32
	var eG, eH, eI, eJ, bS, eK, bT, bU, i, eL, bV, eM, eN, w, eO, bW int32
	var eP, bX, eQ, eR, q, a1, bY, bZ, eS, eT, eU, eV, b0, b1, b2, b3 int32
	var b4, b5, b6, eW, a2, eX, V, b7, b8, eY, eZ, e0, b9, x, e1, e2 int32
	var a3, a4, ca, cb, cc, cd, J, W, ce, cf, c, cg, ch, ci, cj, ck int32
	var cl, e3, a5, e4, X, cm, cn, e5, e6, e7, co, K, cp, cq, at, a6 int32
	var e8, e9, fa, cr, cs, fb, fc, L, ct, cu, cv, cw, fd, fe, s, cx int32
	var cy, ff, fg, fh, fi, cz, cA, cB, cC, cD, cE, d, cF, fj, fk, cG int32
	var cH, cI, au, av, fl, cJ, h, a7, aw, cK, r, f, fm, fn, cL, fo int32
	var a8, cM, a9, cN, ba, cO, bb, cP, cQ, fp, fq, fr, cR, cS, cT, cU int32
	var cV, fs, bc, ft, ax, cW, fu, fv, p, ay, bd, fw, fx, y, be, fy int32
	var cX, fz, cY, fA, fB, z, cZ, c0, c1, A, c2, c3, c4, fC, fD, fE int32
	var c5, fF, fG, fH, fI, fJ, bf, bg, c6, c7, c8, c9, bh, da, Y, db int32
	var dc, dd, de, df, dg, dh, di, dj, g, dk, dl, dm, N, dn, do, dp int32
	var fK, fL, fM, bi, fN, fO, fP, dq, e, O, dr, ds, dt, fQ, bj, fR int32
	var Z, du, dv, dw, fS, fT, fU, bk, fV, aa, bl, dx, fW, dy, fX, dz int32
	var fY, fZ, t, bm, dA, dB, dC, dD, f0, f1, f2, f3, u, dE, dF, f4 int32
	var f5, bn, bo, dG, dH, dI, dJ, P, ab, dK, dL, F, dM, dN, dO, dP int32
	var dQ, f6, bp, f7, f8, dR, dS, bq, br, bs, bt, bu, bv, bw, Q, R int32
	var S, bx, dT, dU, T, az, aA, aB, aC, aD, dV, dW, aE, aF, aG, aH int32
	var aI, ac, aJ, U, aK, aL, aM, aN, aO, dX, dY, by, bz, bA, bB, bC int32
	var bD, ad, ae, af, ag, ah, ai, aj, G, ak, dZ, d0, al, am, d1, an int32
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, bE, eb, f9, ga, bF, ec, ed int32
	var ee, bG, bH, ef, j, k, l, n, o, eg, B, C, v, D, E, eh int32
	var ei, ej, ek, el, em, aP, en, eo, aQ, ep, eq, ao, aR, gb, gc, gd int32
	var aS, er, es, aT, et, eu, ev, ap, aq int32
	var ge int64
	_, _ = eC, gd
	ew = m.G0
	b = ew - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bI = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ex
	ge = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ge
	if l3 == 0 {
		goto B
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto d
	}
	if ar == 0 {
		goto B
	}
	bJ = l1 + l2<<2
	switch l2 {
	case 0:
		goto au
	case 1:
		goto C
	case 2:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 79997
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as + 27635
	eA = m.G15
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, as+124861, b)
	a = m.M
e:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aT == 0 {
		goto l
	}
	et = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < et {
		goto l
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eu
	if eu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
l:
	ev = m.G1
	Fn5700(m, ev+79946, 1403, ev+3818)
	a = m.M
	ap = 0
	aq = b
f:
	m.G0 = aq + 80
	return ap
d:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aS == 0 {
		goto e
	}
	er = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < er {
		goto e
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = es
	if es != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR + 79997
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aR + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aR + 27635
	gb = m.G15
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = m.Env.PyErr_Format(m, gc, aR+124861, b+32)
	a = m.M
	goto d
ax:
	ao = H + 2
	goto b
ay:
	ao = H + 3
	goto b
g:
	eK = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[293])))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	eL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if bV == 0 {
		goto az
	}
	eM = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, i, bT)
	a = m.M
	w = eM
aA:
	if w != 0 {
		goto aB
	}
	bG = 0
	bH = 1405
D:
	ef = 0
	j = ef
	k = b
	l = ef
	n = bG
	o = bH
a:
	eg = m.G1
	Fn5700(m, eg+79946, o, eg+3818)
	a = m.M
	B = j
	C = 0
	v = k
	D = l
	E = n
h:
	if D == 0 {
		goto m
	}
	eh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eh {
		goto m
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ei
	if ei != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	if B == 0 {
		goto n
	}
	ej = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ej {
		goto n
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ek
	if ek != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if E == 0 {
		goto o
	}
	el = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < el {
		goto o
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = em
	if em != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	aP = *(*int32)(unsafe.Add(a, uint32(v)+56))
	if aP == 0 {
		goto p
	}
	en = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < en {
		goto p
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eo
	if eo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
p:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+60))
	if aQ == 0 {
		ap = C
		aq = v
		goto f
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ep {
		ap = C
		aq = v
		goto f
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eq
	if eq != 0 {
		ap = C
		aq = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	ap = C
	aq = v
	goto f
E:
	bO = (2 - l2) & 3
	if bO == 0 {
		a0 = l2
		goto aC
	}
	aY = l2
	aZ = b + 56 + l2<<2
	bP = bO
aD:
	eF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if eF == 0 {
		ao = aY
		goto b
	}
	bQ = aY + 1
	bR = bP + -1
	if bR != 0 {
		aY = bQ
		aZ = aZ + 4
		bP = bR
		goto aD
	}
	a0 = bQ
aC:
	if uint32(l2+1) < 3 {
		goto g
	}
	H = a0
	I = b + 56 + a0<<2
aE:
	eG = *(*int32)(unsafe.Add(a, uint32(I)))
	if eG == 0 {
		ao = H
		goto b
	}
	eH = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if eH != 0 {
		goto aF
	}
	ao = H + 1
	goto b
au:
	eD = m.G1
	eE = Fn5903(m, l3, bJ, b+64, b+56, l2, ar, eD+79997)
	a = m.M
	if eE < 0 {
		goto d
	}
	goto E
B:
	if l2 != 2 {
		goto aw
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bM = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bM {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bM + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bN {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bN + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	goto g
C:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)))
	bL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bL {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bL + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	ey = m.G1
	ez = Fn5903(m, l3, bJ, b+64, b+56, l2, ar, ey+79997)
	a = m.M
	if ez < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto E
av:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bK {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bK + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aU
	goto C
aF:
	eI = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if eI == 0 {
		goto ax
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if eJ == 0 {
		goto ay
	}
	bS = H + 4
	if bS != 2 {
		H = bS
		I = I + 16
		goto aE
	}
	goto g
az:
	eN = m.Env.PyObject_GetAttr(m, i, bT)
	a = m.M
	w = eN
	goto aA
aB:
	eO = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[294])))
	eP = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(eP)+72))
	if bX == 0 {
		goto aK
	}
	eQ = m.T0[bX].(func(*base.Module, int32, int32) int32)(m, w, bW)
	a = m.M
	q = eQ
aL:
	if q != 0 {
		goto aM
	}
	a1 = 0
	bq = w
	br = a1
	bs = a1
	bt = 1405
	bu = a1
F:
	T = bq
	az = br
	aA = bs
	aB = 0
	aC = bt
	aD = bu
q:
	dV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dV {
		goto G
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dW
	if dW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
G:
	aE = az
	aF = aA
	aG = aB
	aH = aC
	aI = aD
H:
	ac = 0
	if aE == ac {
		by = aF
		bz = aG
		bA = ac
		bB = aH
		bC = aI
		bD = ac
		goto aN
	}
	aJ = ac
	U = aE
	aK = aF
	aL = aG
	aM = ac
	aN = aH
	aO = aI
r:
	dX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dX {
		goto I
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dY
	if dY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
I:
	by = aK
	bz = aL
	bA = aM
	bB = aN
	bC = aO
	bD = aJ
aN:
	ad = 0
	if bC == ad {
		al = ad
		am = ad
		d1 = by
		an = bz
		d2 = bA
		d3 = bB
		d4 = bD
		goto aO
	}
	ae = ad
	af = ad
	ag = by
	ah = bz
	ai = bA
	aj = bB
	G = bC
	ak = bD
i:
	dZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dZ {
		goto J
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d0
	if d0 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
J:
	al = ae
	am = af
	d1 = ag
	an = ah
	d2 = ai
	d3 = aj
	d4 = ak
aO:
	if an == 0 {
		goto s
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d5 {
		goto s
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d6
	if d6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
s:
	if al == 0 {
		goto t
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < d7 {
		goto t
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = d8
	if d8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
t:
	if am == 0 {
		goto u
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d9 {
		goto u
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ea
	if ea != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
u:
	j = d4
	k = b
	l = d1
	n = d2
	o = d3
	goto a
aK:
	eR = m.Env.PyObject_GetAttr(m, w, bW)
	a = m.M
	q = eR
	goto aL
K:
	eb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eb {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eb + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	f9 = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bF = 0
	ec = m.Env.PyObject_VectorcallMethod(m, ga, b+64, int32(-2147483646), bF)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ed {
		goto L
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ee
	if ee != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	if ec == 0 {
		goto aQ
	}
	B = 0
	C = ec
	v = b
	D = bE
	E = bF
	goto h
M:
	bG = 0
	bH = 1406
	goto D
N:
	j = 0
	k = b
	l = c
	n = ck
	o = 1409
	goto a
j:
	bx = 1410
	dT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dT {
		T = h
		az = d
		aA = c
		aB = R
		aC = bx
		aD = S
		goto q
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dU
	if dU != 0 {
		T = h
		az = d
		aA = c
		aB = R
		aC = bx
		aD = S
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	T = h
	az = d
	aA = c
	aB = R
	aC = bx
	aD = S
	goto q
v:
	Q = bv
	R = 0
	S = bw
	goto j
O:
	bv = e
	bw = 0
	goto v
aM:
	bY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bY {
		goto P
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bZ
	if bZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	eS = m.G18
	if q == eS {
		goto Q
	}
	eT = m.G17
	if q == eT {
		goto Q
	}
	eU = m.G5
	if q != eU {
		goto aR
	}
Q:
	eV = m.G18
	b3 = base.B2i32(q == eV)
aS:
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		goto R
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	if b3 != 0 {
		bE = 0
		goto K
	}
	b6 = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[296])))
	a2 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[297])))
	eX = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eW, a2, eX)
	a = m.M
	if V == 0 {
		goto aT
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b7 {
		x = V
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b7 + 1
	x = V
S:
	e1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e2 = m.G12
	if e1 == e2 {
		goto aU
	}
	J = 0
	W = x
	ce = b + 68
	cf = -2147483647
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	c = Fn5687(m, W, ce, cf)
	a = m.M
	if J == 0 {
		goto w
	}
	cg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cg {
		goto w
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ch
	if ch != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	ci = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ci {
		goto T
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cj
	if cj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
T:
	ck = 0
	if c != 0 {
		goto aW
	}
	bG = ck
	bH = 1406
	goto D
aR:
	b0 = 0
	b1 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if b0 <= b1 {
		b3 = b1
		goto aS
	}
	b2 = 0
	aE = q
	aF = b0
	aG = b2
	aH = 1405
	aI = b2
	goto H
aT:
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 == 0 {
		goto aX
	}
	eY = m.G22
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_GivenExceptionMatches(m, b8, eZ)
	a = m.M
	if e0 == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	b9 = Fn5703(m, a2)
	a = m.M
	if b9 == 0 {
		goto M
	}
	x = b9
	goto S
aU:
	a3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ca {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = ca + 1
aY:
	cb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < cb {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = cb + 1
aZ:
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cc {
		goto U
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cd
	if cd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	J = a4
	W = a3
	ce = b + 64
	cf = 2
	goto aV
aW:
	cl = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[296])))
	a5 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[298])))
	e4 = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e3, a5, e4)
	a = m.M
	if X == 0 {
		goto a0
	}
	cm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cm {
		K = X
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cm + 1
	K = X
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cp = b + 68
	cq = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[299])))
	a6 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[300])))
	if a6 != e8 {
		goto a1
	}
	cr = 24
a2:
	cs = *(*int32)(unsafe.Add(a, uint32(at+cr)))
	if cs == 0 {
		goto W
	}
	fb = m.T0[cs].(func(*base.Module, int32, int32, int32, int32) int32)(m, at, cp, -2147483646, 0)
	a = m.M
	L = fb
a3:
	ct = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ct {
		goto X
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cu
	if cu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
X:
	cv = 1409
	cw = 0
	if L != 0 {
		goto a4
	}
	j = 0
	k = b
	l = c
	n = cw
	o = cv
	goto a
a0:
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto a5
	}
	e5 = m.G22
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, cn, e6)
	a = m.M
	if e7 == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	co = Fn5703(m, a5)
	a = m.M
	if co == 0 {
		goto N
	}
	K = co
	goto V
W:
	fc = m.Env.PyObject_VectorcallDict(m, at, cp, int32(-2147483646), int32(0))
	a = m.M
	L = fc
	goto a3
a1:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+85)))
	if e9&8 == 0 {
		goto W
	}
	fa = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	cr = fa
	goto a2
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	s = Fn5687(m, fe, b+68, -2147483647)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cx {
		goto Y
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cy
	if cy != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	if s == 0 {
		j = 0
		k = b
		l = c
		n = cw
		o = cv
		goto a
	}
	ff = m.G18
	if s == ff {
		goto Z
	}
	fg = m.G17
	if s == fg {
		goto Z
	}
	fh = m.G5
	if s != fh {
		goto a6
	}
Z:
	fi = m.G18
	cB = base.B2i32(s == fi)
a7:
	cC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cC {
		goto aa
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cD
	if cD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	if cB == 0 {
		bE = c
		goto K
	}
	cE = 0
	d = m.Env.PyList_New(m, cE)
	a = m.M
	if d != 0 {
		goto a8
	}
	j = 0
	k = b
	l = c
	n = cE
	o = 1410
	goto a
a6:
	cz = 0
	cA = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if cz <= cA {
		cB = cA
		goto a7
	}
	aE = s
	aF = c
	aG = 0
	aH = 1409
	aI = cz
	goto H
a8:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fj = m.G14
	if cF == fj {
		goto a9
	}
	fk = m.G13
	if cF != fk {
		goto ba
	}
a9:
	cG = 0
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cH {
		h = c
		a7 = cG
		aw = cG
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cH + 1
	cI = 0
	h = c
	a7 = cI
	aw = cI
ab:
	cK = b + 68
	r = a7
	f = 0
c:
	if aw != 0 {
		goto bb
	}
	fm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fn = m.G14
	cL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fm != fn {
		goto bc
	}
	if cL <= r {
		goto k
	}
	fo = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(fo+r<<2)))
	cM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if cM < 1073741824 {
		ba = a8
		cO = cM
		goto ac
	}
	bb = a8
ad:
	e = bb
	O = r + 1
bd:
	if f == 0 {
		goto x
	}
	dr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dr {
		goto x
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ds
	if ds != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	dt = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[296])))
	bj = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[302])))
	fR = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, bj, fR)
	a = m.M
	if Z == 0 {
		goto be
	}
	du = *(*int32)(unsafe.Add(a, uint32(Z)))
	if du < 1073741824 {
		goto bf
	}
	if e == Z {
		r = O
		f = e
		goto c
	}
ae:
	fW = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[303])))
	fX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(fX)+72))
	if dz == 0 {
		goto bg
	}
	fY = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, i, dy)
	a = m.M
	t = fY
bh:
	bm = 0
	if t == bm {
		bv = e
		bw = bm
		goto v
	}
	dA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(dA)+56))
	if dC == 0 {
		goto af
	}
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if dD == 0 {
		goto af
	}
	f0 = m.T0[dD].(func(*base.Module, int32, int32) int32)(m, t, e)
	a = m.M
	u = f0
ag:
	if u == 0 {
		Q = e
		R = t
		S = bm
		goto j
	}
	dE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dE {
		goto ah
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dF
	if dF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ah:
	f4 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f5 = m.G12
	if f4 == f5 {
		goto bi
	}
	P = 0
	ab = u
	dK = -2147483646
	dL = cK
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	F = Fn5687(m, ab, dL, dK)
	a = m.M
	if P == 0 {
		goto y
	}
	dM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dM {
		goto y
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dN
	if dN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
y:
	dO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dO {
		goto ai
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dP
	if dP != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ai:
	dQ = 0
	if F != 0 {
		goto bk
	}
	Q = e
	R = dQ
	S = 0
	goto j
ba:
	au = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if au == 0 {
		av = 0
		aJ = av
		U = d
		aK = c
		aL = av
		aM = av
		aN = 1410
		aO = av
		goto r
	}
	fl = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fl)+112))
	if cJ != 0 {
		h = au
		a7 = -1
		aw = cJ
		goto ab
	}
	bq = au
	br = d
	bs = c
	bt = 1410
	bu = 0
	goto F
z:
	dk = 1415
	dl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dl == -1 {
		j = d
		k = b
		l = c
		n = g
		o = dk
		goto a
	}
	dm = m.Env.PyObject_Size(m, c)
	a = m.M
	if dm == -1 {
		j = d
		k = b
		l = c
		n = g
		o = dk
		goto a
	}
	if dm <= dl {
		goto bl
	}
	N = m.Env.PyDict_New(m)
	a = m.M
	if N != 0 {
		goto bm
	}
	j = d
	k = b
	l = c
	n = g
	o = 1416
	goto a
aj:
	ae = z
	af = A
	ag = c
	ah = 0
	ai = dj
	aj = ay
	G = p
	ak = d
	goto i
bn:
	bq = h
	br = d
	bs = c
	bt = 1410
	bu = bc
	goto F
bo:
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[304])))
	p = Fn5681(m, fv)
	a = m.M
	if p != 0 {
		goto bp
	}
	j = d
	k = b
	l = c
	n = cV
	o = 1414
	goto a
bq:
	ft = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(ft)))
	cW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cW {
		g = ax
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cW + 1
	g = ax
	goto z
br:
	bc = 0
	if f == bc {
		goto bn
	}
	bv = f
	bw = bc
	goto v
k:
	cR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cR {
		goto ak
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cS
	if cS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	if f == 0 {
		goto A
	}
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cT {
		goto A
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cU
	if cU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	cV = 0
	fs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	switch fs + 1 {
	case 0:
		j = d
		k = b
		l = c
		n = cV
		o = 1411
		goto a
	default:
		goto bo
	case 2:
		goto bq
	}
bb:
	cP = m.T0[aw].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if cP != 0 {
		e = cP
		O = r
		goto bd
	}
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto k
	}
	fp = m.G25
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = Fn5724(m, cQ, fq)
	a = m.M
	if fr == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ac:
	*(*int32)(unsafe.Add(a, uint32(ba))) = cO + 1
	bb = ba
	goto ad
bc:
	if cL <= r {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(h+16+r<<2)))
	cN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cN {
		bb = a9
		goto ad
	}
	ba = a9
	cO = cN
	goto ac
bp:
	ay = 1414
	bd = 0
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[305])))
	y = Fn5681(m, fx)
	a = m.M
	if y == 0 {
		be = 0
		ae = be
		af = be
		ag = c
		ah = be
		ai = bd
		aj = ay
		G = p
		ak = d
		goto i
	}
	fy = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[306])))
	fz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(fz)+72))
	if cY == 0 {
		goto bs
	}
	fA = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, y, cX)
	a = m.M
	z = fA
bt:
	if z != 0 {
		goto bu
	}
	cZ = 0
	ae = cZ
	af = y
	ag = c
	ah = cZ
	ai = bd
	aj = ay
	G = p
	ak = d
	goto i
bs:
	fB = m.Env.PyObject_GetAttr(m, y, cX)
	a = m.M
	z = fB
	goto bt
bu:
	c0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c0 {
		goto al
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c1
	if c1 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
al:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		c2 = 0
		ae = z
		af = c2
		ag = c
		ah = c2
		ai = bd
		aj = ay
		G = p
		ak = d
		goto i
	}
	c3 = 0
	c4 = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[307])))
	fD = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[308])))
	fE = m.Env.PyDict_SetItem(m, A, fC, fD)
	a = m.M
	if fE < c3 {
		dj = c3
		goto aj
	}
	c5 = 0
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[309])))
	fH = m.Env.PyDict_SetItem(m, A, fG, d)
	a = m.M
	if fH < c5 {
		dj = c5
		goto aj
	}
	fI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fJ = m.G12
	if fI == fJ {
		goto bv
	}
	bh = 0
	da = -2147483646
	Y = p
	db = cK
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	dc = Fn5687(m, Y, db, da)
	a = m.M
	Fn5650(m, bh)
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dd {
		goto am
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = de
	if de != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
am:
	df = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < df {
		goto an
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dg
	if dg != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
an:
	dh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dh {
		goto ao
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = di
	if di != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ao:
	if dc != 0 {
		g = dc
		goto z
	}
	j = d
	k = b
	l = c
	n = 0
	o = 1414
	goto a
bv:
	bf = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c6 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = c6 + 1
bx:
	c7 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c7 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c7 + 1
by:
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c8 {
		goto ap
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c9
	if c9 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ap:
	bh = bg
	da = 3
	Y = bf
	db = b + 64
	goto bw
bl:
	dq = *(*int32)(unsafe.Add(a, uint32(g)))
	if dq <= 1073741823 {
		goto bz
	}
	B = d
	C = g
	v = b
	D = c
	E = g
	goto h
bm:
	dn = 0
	do = 1416
	dp = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[307])))
	fL = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[310])))
	fM = m.Env.PyDict_SetItem(m, N, fK, fL)
	a = m.M
	if !(dn <= fM) {
		aJ = d
		U = N
		aK = c
		aL = dn
		aM = g
		aN = do
		aO = 0
		goto r
	}
	bi = 0
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[311])))
	fP = m.Env.PyDict_SetItem(m, N, fO, g)
	a = m.M
	if fP < bi {
		aJ = d
		U = N
		aK = c
		aL = bi
		aM = g
		aN = do
		aO = bi
		goto r
	}
	B = d
	C = N
	v = b
	D = c
	E = g
	goto h
bz:
	*(*int32)(unsafe.Add(a, uint32(g))) = dq + 1
	B = d
	C = g
	v = b
	D = c
	E = g
	goto h
aq:
	if 1073741823 < bl {
		goto ar
	}
	dx = bl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dx
	if dx != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	if e == aa {
		r = O
		f = e
		goto c
	}
	goto ae
be:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto bA
	}
	fS = m.G22
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, dw, fT)
	a = m.M
	if fU == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	bk = Fn5703(m, bj)
	a = m.M
	if bk == 0 {
		goto O
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bk)))
	aa = bk
	bl = fV
	goto aq
bf:
	dv = du + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dv
	aa = Z
	bl = dv
	goto aq
ar:
	if e == aa {
		r = O
		f = e
		goto c
	}
	goto ae
bg:
	fZ = m.Env.PyObject_GetAttr(m, i, dy)
	a = m.M
	t = fZ
	goto bh
af:
	if dB == 0 {
		goto bB
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	if f1 != 0 {
		f2 = Fn5704(m, t, e)
		a = m.M
		u = f2
		goto ag
	}
bB:
	f3 = Fn5705(m, t, e)
	a = m.M
	u = f3
	goto ag
bi:
	bn = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dG = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < dG {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = dG + 1
bC:
	dH = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < dH {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = dH + 1
bD:
	dI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dI {
		goto as
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dJ
	if dJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	P = bo
	ab = bn
	dK = 3
	dL = b + 64
	goto bj
bk:
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(f6 <= bp) {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = bp + 1
		f7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(f7+bp<<2))) = F
		r = O
		f = e
		goto c
	}
	f8 = m.Env.PyList_Append(m, d, F)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dR {
		goto at
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dS
	if dS != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
at:
	if f8 == 0 {
		r = O
		f = e
		goto c
	}
	Q = e
	R = dQ
	S = F
	goto j
aQ:
	j = 0
	k = b
	l = bE
	n = bF
	o = 1419
	goto a
}
func Fn6719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bo, eg, b, eh, aW, aX, bp, aY, ei, ej, L, au, ek, el, em, av int32
	var bq, h, aw, en, br, eo, bs, ep, ax, eq, er, es, bt, bu, et, c int32
	var bv, ay, eu, bw, ev, ew, ex, aZ, ey, ez, bx, by, eA, a0, v, bz int32
	var eB, bA, bB, bC, bD, eC, eD, a1, a2, bE, bF, eE, w, N, O, s int32
	var a3, bG, bH, a4, x, l, j, bI, d, g, eF, eG, aa, bJ, bK, bL int32
	var P, bM, bN, eH, bO, eI, bP, eJ, eK, k, bQ, bR, bS, az, bT, bU int32
	var eL, bV, bW, eM, a5, eN, ab, bX, bY, eO, eP, eQ, a6, bZ, b0, b1 int32
	var eR, b2, eS, b3, eT, eU, y, a7, a8, eV, b4, eW, eX, eY, a9, eZ int32
	var e0, n, b5, b6, ba, b7, b8, o, b9, t, u, p, aA, e1, e2, e3 int32
	var z, ca, cb, cc, e, cd, ce, e4, cf, e5, cg, e6, e7, f, ch, ci int32
	var cj, aB, ck, cl, e8, cm, cn, e9, bb, fa, ac, co, cp, fb, fc, fd int32
	var bc, cq, cr, cs, ct, cu, A, fe, cv, ff, cw, fg, fh, Q, bd, fi int32
	var fj, aC, aD, cx, cy, cz, cA, ad, cB, R, cC, cD, S, cE, cF, cG int32
	var cH, cI, cJ, ae, fk, fl, cK, cL, cM, cN, cO, fm, be, fn, af, cP int32
	var cQ, fo, fp, fq, cR, q, fr, cS, fs, cT, ft, fu, aE, cU, fv, fw int32
	var aF, bf, cV, cW, cX, cY, ag, cZ, c0, c1, c2, fx, aG, c3, c4, bg int32
	var c5, c6, c7, c8, bh, r, c9, da, db, fy, fz, ah, dc, dd, de, df int32
	var dg, fA, dh, di, aH, aI, ai, aj, ak, dj, dk, dl, dm, dn, do, dp int32
	var dq, dr, B, fB, fC, aJ, aK, ds, dt, du, dv, dw, al, T, dx, dy int32
	var i, dz, dA, dB, dC, dD, dE, dF, dG, fD, fE, am, dH, dI, dJ, dK int32
	var dL, dM, fF, dN, fG, dO, dP, dQ, dR, bi, bj, bk, bl, bm, C, D int32
	var E, F, G, H, I, J, dS, dT, bn, aL, aM, aN, aO, aP, aQ, aR int32
	var an, ao, ap, aq, ar, as, K, aS, dU, dV, aT, dW, dX, aU, dY, dZ int32
	var d0, d1, d2, U, V, W, X, Y, Z, d3, d4, d5, d6, d7, d8, d9 int32
	var ea, eb, ec, aV, ed, ee, ef, at int32
	var fH int64
	_, _, _, _ = em, es, ex, eY
	bo = 0
	eg = m.G0
	b = eg - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	eh = m.G1
	fH = *(*int64)(unsafe.Add(a, uint32(eh)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fH
	if l3 == bo {
		goto E
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW < 0 {
		goto a
	}
	if aW == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ax + 16890
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ax + 125320
	eq = m.G15
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_Format(m, er, ax+124861, b+32)
	a = m.M
a:
	ef = m.G1
	Fn6546(m, ef+16851, 685, ef+2985)
	a = m.M
	at = 0
d:
	m.G0 = b + 128
	return at
G:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bv = 687
	ay = 0
	if c == ay {
		bn = ay
		goto H
	}
	eu = m.G5
	if c != eu {
		goto aq
	}
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bw + 20102
	ev = m.G4
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = m.Env.PyErr_Format(m, ew, bw+125025, b)
	a = m.M
	bn = ay
H:
	aL = 0
	aM = bn
	aN = aL
	aO = aL
	aP = bv
	aQ = aL
	aR = aL
h:
	an = aM
	ao = aN
	ap = aO
	aq = aP
	ar = aQ
	as = aR
	K = 0
e:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aS == 0 {
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dU {
		goto i
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dV
	if dV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
i:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aT == 0 {
		goto j
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dW {
		goto j
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dX
	if dX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
j:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aU == 0 {
		goto k
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dY {
		goto k
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dZ
	if dZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
k:
	if K == 0 {
		goto l
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d0 {
		goto l
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d1
	if d1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	d2 = m.G1
	Fn6546(m, d2+16851, aq, d2+2985)
	a = m.M
	U = an
	V = ao
	W = 0
	X = ap
	Y = ar
	Z = as
I:
	if U == 0 {
		goto m
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d3 {
		goto m
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d4
	if d4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	if Y == 0 {
		goto n
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d5 {
		goto n
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d6
	if d6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
n:
	if Z == 0 {
		goto o
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d7 {
		goto o
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d8
	if d8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	if V == 0 {
		goto p
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d9 {
		goto p
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ea
	if ea != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	if X == 0 {
		goto q
	}
	eb = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eb {
		goto q
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ec
	if ec != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aV == 0 {
		at = W
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ed {
		at = W
		goto d
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ee
	if ee != 0 {
		at = W
		goto d
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	at = W
	goto d
ar:
	et = m.Env.PyObject_GetAttr(m, h, br)
	a = m.M
	c = et
	goto G
as:
	if L == 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bt {
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bu
	if bu != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto a
r:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	en = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[313])))
	eo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(eo)+72))
	if bs == aw {
		goto ar
	}
	ep = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, h, br)
	a = m.M
	c = ep
	goto G
E:
	if l2 != 1 {
		goto ap
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bq {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bq + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	h = av
	goto r
F:
	aY = 0
	ei = m.G1
	ej = Fn6648(m, l3, l1+l2<<2, b+88, aY, b+84, l2, aW, ei+16890, aY)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ej < aY {
		goto as
	}
	if l2 != 0 {
		h = L
		goto r
	}
	if L != 0 {
		h = L
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au + 16890
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au + 125320
	ek = m.G15
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, au+124861, b+64)
	a = m.M
	goto a
ao:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bp {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bp + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	goto F
aq:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ey = m.G16
	ez = m.G1
	if aZ == ey {
		goto av
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[314])))
	by = m.G35
	eA = base.B2i32(aZ == by)
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eA
	if aZ == by {
		goto J
	}
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a0
	if bx == a0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bx, b+88, int32(-2147483647), int32(0))
	a = m.M
	if v != 0 {
		goto ax
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
	bn = bz
	goto H
s:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	a4 = b + 92
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	l = x
	j = x
	bI = a3
	d = x
	g = x
ay:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	eG = Fn6665(m, s, eF, b+124, b+108, b+112, bI)
	a = m.M
	switch eG + 1 {
	case 0:
		C = l
		D = 0
		E = j
		F = s
		G = 687
		H = d
		I = g
		J = x
		goto c
	case 1:
		goto az
	default:
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if l == 0 {
		goto t
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	P = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if d == bL {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	eH = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[315])))
	eI = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if bP == 0 {
		goto aA
	}
	eJ = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, P, bO)
	a = m.M
	k = eJ
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	if k != 0 {
		goto aC
	}
	dQ = j
	dR = 688
aD:
	bi = 0
	bj = dQ
	bk = dR
	bl = g
	bm = x
L:
	C = aa
	D = bi
	E = bj
	F = s
	G = bk
	H = P
	I = bl
	J = bm
c:
	dS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dS {
		an = C
		ao = D
		ap = E
		aq = G
		ar = H
		as = I
		K = J
		goto e
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dT
	if dT != 0 {
		an = C
		ao = D
		ap = E
		aq = G
		ar = H
		as = I
		K = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	an = C
	ao = D
	ap = E
	aq = G
	ar = H
	as = I
	K = J
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	O = 0
	if w == O {
		an = ay
		ao = O
		ap = O
		aq = bv
		ar = O
		as = O
		K = O
		goto e
	}
	s = w
	a3 = N
	goto s
aw:
	eE = m.Env.PyObject_GetIter(m, c)
	a = m.M
	w = eE
	N = a0
	goto b
ax:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eC = m.G13
	if bD != eC {
		goto aE
	}
	s = v
	a3 = bC
	goto s
J:
	eB = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eB
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		w = c
		N = 1
		goto b
	}
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + bB
	w = c
	N = bB
	goto b
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 1
	goto J
aE:
	eD = m.G14
	if bD == eD {
		s = v
		a3 = bC
		goto s
	}
	a1 = m.Env.PyObject_GetIter(m, v)
	a = m.M
	a2 = 0
	bE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bE {
		w = a1
		N = a2
		goto b
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bF
	if bF != 0 {
		w = a1
		N = a2
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	w = a1
	N = a2
	goto b
M:
	bi = dO
	bj = k
	bk = dP
	bl = i
	bm = 0
	goto L
aF:
	dO = dM
	dP = 691
	goto M
N:
	fG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	l = aa
	j = k
	bI = fG
	d = P
	g = dN
	goto ay
O:
	fB = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fC = m.G12
	if fB == fC {
		goto aG
	}
	dw = -2147483647
	al = B
	T = 0
	dx = a4
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	dy = 0
	i = Fn6537(m, al, dx, dw, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	if T == dy {
		goto v
	}
	dz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dz {
		goto v
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dA
	if dA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dB {
		goto P
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dC
	if dC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
P:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dD
	if i != 0 {
		goto aI
	}
	bi = dD
	bj = k
	bk = 689
	bl = g
	bm = 0
	goto L
Q:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(dn))) = dr
	C = dj
	D = dk
	E = dl
	F = dm
	G = do
	H = dp
	I = dq
	J = dr
	goto c
az:
	bZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bZ {
		goto R
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b0
	if b0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b1
	eR = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[316])))
	eS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if b3 == b1 {
		goto aJ
	}
	eT = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, h, b2)
	a = m.M
	y = eT
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	a7 = 693
	a8 = 0
	if y == a8 {
		aM = l
		aN = a8
		aO = j
		aP = a7
		aQ = d
		aR = g
		goto h
	}
	eV = m.G5
	if y != eV {
		goto aL
	}
	b4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b4 + 20102
	eW = m.G4
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = m.Env.PyErr_Format(m, eX, b4+125025, b+16)
	a = m.M
	aM = l
	aN = a8
	aO = j
	aP = a7
	aQ = d
	aR = g
	goto h
aA:
	eK = m.Env.PyObject_GetAttr(m, P, bO)
	a = m.M
	k = eK
	goto aB
aC:
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ + 1
aM:
	if j == 0 {
		goto w
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto w
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bT {
		goto S
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bU
	if bU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	eL = m.G5
	if az == eL {
		dN = g
		goto N
	}
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	bW = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[317])))
	a5 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[318])))
	eN = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eM, a5, eN)
	a = m.M
	if ab == bV {
		goto aN
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bX {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bX + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	B = ab
	goto O
aN:
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY == 0 {
		goto T
	}
	eO = m.G22
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, bY, eP)
	a = m.M
	if eQ != 0 {
		goto aP
	}
	dj = aa
	dk = 0
	dl = k
	dm = s
	dn = b + 104
	do = 689
	dp = P
	dq = g
	goto Q
T:
	a6 = Fn6549(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a6
	if a6 != 0 {
		B = a6
		goto O
	}
	dQ = k
	dR = 689
	goto aD
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aJ:
	eU = m.Env.PyObject_GetAttr(m, h, b2)
	a = m.M
	y = eU
	goto aK
aL:
	a9 = 0
	eZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[314])))
	n = Fn6664(m, y, a9, e0, b+124, b+116)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	if n == a9 {
		aM = l
		aN = a9
		aO = j
		aP = a7
		aQ = d
		aR = g
		goto h
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b5 {
		goto U
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b6
	if b6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
U:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba
	b7 = j
	b8 = ba
	o = g
	b9 = l
aQ:
	t = b9
	u = b8
	p = b7
V:
	aA = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	e3 = Fn6665(m, n, e1, b+120, b+104, b+112, e2)
	a = m.M
	switch e3 + 1 {
	case 0:
		C = t
		D = u
		E = p
		F = n
		G = 693
		H = d
		I = o
		J = aA
		goto c
	case 1:
		goto aR
	default:
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto x
	}
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ca {
		goto x
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cb
	if cb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cc
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == cc {
		goto y
	}
	cd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cd {
		goto y
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ce
	if ce != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	e4 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[315])))
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(e5)+72))
	if cg == 0 {
		goto aS
	}
	e6 = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, e, cf)
	a = m.M
	f = e6
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	if f != 0 {
		goto aU
	}
	ai = p
	aj = 695
	ak = aA
f:
	C = z
	D = e
	E = ai
	F = n
	G = aj
	H = d
	I = o
	J = ak
	goto c
g:
	ai = f
	aj = aH
	ak = aI
	goto f
W:
	ai = f
	aj = 703
	ak = ae
	goto f
aV:
	C = z
	D = e
	E = f
	F = n
	G = dh
	H = d
	I = r
	J = di
	goto c
aW:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cN
	cO = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[317])))
	be = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[318])))
	fn = *(*int32)(unsafe.Add(a, uint32(be)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, fm, be, fn)
	a = m.M
	if af == cN {
		goto aX
	}
	cP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cP {
		q = af
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cP + 1
	q = af
X:
	fr = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[319])))
	fs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cT == 0 {
		goto aY
	}
	ft = m.T0[cT].(func(*base.Module, int32, int32) int32)(m, e, cS)
	a = m.M
	aE = ft
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	cU = 703
	if aE != 0 {
		goto a0
	}
	ai = f
	aj = cU
	ak = q
	goto f
Y:
	fe = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[319])))
	ff = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if cw == 0 {
		goto a1
	}
	fg = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, e, cv)
	a = m.M
	Q = fg
a2:
	bd = 701
	if Q == 0 {
		aH = bd
		aI = aA
		goto g
	}
	fi = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fj = m.G12
	if fi == fj {
		goto a3
	}
	ad = A
	cB = -2147483647
	R = 0
	cC = a4
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	cD = 0
	S = Fn6537(m, ad, cC, cB, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	if R == cD {
		goto z
	}
	cE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cE {
		goto z
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cF
	if cF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cG {
		goto Z
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cH
	if cH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	cI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cI {
		goto aa
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cJ
	if cJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aa:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	if S == ae {
		aH = bd
		aI = ae
		goto g
	}
	fk = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[320])))
	cK = m.Env.PyObject_HasAttrWithError(m, S, fl)
	a = m.M
	if cK == -1 {
		aH = bd
		aI = ae
		goto g
	}
	cL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cL {
		goto ab
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cM
	if cM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if cK != 0 {
		t = z
		u = e
		p = f
		goto V
	}
	goto aW
aR:
	cq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cq {
		goto ac
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cr
	if cr != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	cs = m.G5
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ct {
		U = t
		V = u
		W = cs
		X = p
		Y = d
		Z = o
		goto I
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = ct + 1
	U = t
	V = u
	W = cu
	X = p
	Y = d
	Z = o
	goto I
aS:
	e7 = m.Env.PyObject_GetAttr(m, e, cf)
	a = m.M
	f = e7
	goto aT
aU:
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ch + 1
a5:
	if p == 0 {
		goto A
	}
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto A
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ck = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ck {
		goto ad
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cl
	if cl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	e8 = m.G5
	if aB == e8 {
		t = z
		u = e
		p = f
		goto V
	}
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cm
	cn = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[317])))
	bb = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[321])))
	fa = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, e9, bb, fa)
	a = m.M
	if ac == cm {
		goto a6
	}
	co = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < co {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = co + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	A = ac
	goto Y
a6:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto ae
	}
	fb = m.G22
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_GivenExceptionMatches(m, cp, fc)
	a = m.M
	if fd != 0 {
		goto a8
	}
	dj = z
	dk = e
	dl = f
	dm = n
	dn = b + 108
	do = 701
	dp = d
	dq = o
	goto Q
ae:
	bc = Fn6549(m, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	if bc != 0 {
		A = bc
		goto Y
	}
	ai = f
	aj = 701
	ak = aA
	goto f
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
a1:
	fh = m.Env.PyObject_GetAttr(m, e, cv)
	a = m.M
	Q = fh
	goto a2
a3:
	aC = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cx {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cx + 1
a9:
	cy = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cy {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cy + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	cz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cz {
		goto af
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cA
	if cA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
af:
	ad = aD
	cB = 2
	R = aC
	cC = b + 88
	goto a4
aX:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto bb
	}
	fo = m.G22
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = m.Env.PyErr_GivenExceptionMatches(m, cQ, fp)
	a = m.M
	if fq == 0 {
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	cR = Fn6549(m, be)
	a = m.M
	if cR == 0 {
		goto W
	}
	q = cR
	goto X
aY:
	fu = m.Env.PyObject_GetAttr(m, e, cS)
	a = m.M
	aE = fu
	goto aZ
a0:
	fv = *(*int32)(unsafe.Add(a, uint32(q)+4))
	fw = m.G12
	if fv == fw {
		goto bc
	}
	ag = q
	cZ = 0
	c0 = -2147483646
	c1 = a4
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cZ
	c2 = 0
	fx = Fn6537(m, ag, c1, c0, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fx
	aG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aG == c2 {
		goto B
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c3 {
		goto B
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = c4
	if c4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	c5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < c5 {
		goto ag
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = c6
	if c6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c7 {
		goto ah
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c8
	if c8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ah:
	bh = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if r == bh {
		aH = cU
		aI = bh
		goto g
	}
	if o == 0 {
		goto C
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c9 {
		goto C
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = da
	if da != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < db {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = db + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = r
	ah = m.Env.PyObject_VectorcallMethod(m, fz, b+88, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	dc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dc {
		goto ai
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dd
	if dd != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	if ah != 0 {
		goto bf
	}
	dh = 704
	di = bh
bg:
	goto aV
bc:
	aF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	bf = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cV {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cV + 1
bh:
	cW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < cW {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = cW + 1
bi:
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cX {
		goto aj
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cY
	if cY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aj:
	ag = bf
	cZ = aF
	c0 = 3
	c1 = b + 88
	goto bd
bf:
	de = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < de {
		goto ak
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = df
	if df != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ak:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dg
	fA = m.Env.PyObject_SetAttr(m, h, z, r)
	a = m.M
	if fA != -1 {
		b7 = f
		b8 = e
		o = r
		b9 = z
		goto aQ
	}
	dh = 705
	di = dg
	goto bg
aG:
	aJ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ds {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ds + 1
bj:
	dt = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dt {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dt + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	du = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < du {
		goto al
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dv
	if dv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
al:
	dw = 2
	al = aK
	T = aJ
	dx = b + 88
	goto aH
aI:
	if g == 0 {
		goto D
	}
	dE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dE {
		goto D
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dF
	if dF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	dG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dG {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dG + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	fD = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	am = m.Env.PyObject_VectorcallMethod(m, fE, b+88, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	dH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dH {
		goto am
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dI
	if dI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
am:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dJ
	if am == 0 {
		dO = dJ
		dP = 690
		goto M
	}
	dK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dK {
		goto an
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dL
	if dL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
an:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dM
	fF = m.Env.PyObject_SetAttr(m, h, aa, i)
	a = m.M
	if fF == -1 {
		goto aF
	}
	dN = i
	goto N
}
func Fn8536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bu, ex, b, bv, ar, bw, aO, bx, aP, by, aQ, bz, aR, ey, ez, aS int32
	var bA, aT, bB, aU, bC, as, eA, eB, eC, aV, eD, eE, bD, bE, aW, aX int32
	var eF, aY, aZ, B, C, eG, eH, eI, eJ, bF, eK, bG, bH, e, c, eL int32
	var bI, eM, eN, D, bJ, bK, bL, bM, eO, eP, bN, eQ, bO, eR, eS, u int32
	var at, bP, eT, eU, bQ, a0, bR, bS, eV, bT, eW, bU, eX, eY, E, bV int32
	var bW, a1, eZ, e0, F, e1, e2, e3, bX, e4, a2, e5, K, bY, bZ, e6 int32
	var e7, e8, e9, fa, b0, v, b1, fb, b2, b3, b4, fc, fd, d, b5, b6 int32
	var fe, b7, ff, fg, b8, b9, au, ca, fh, a3, av, cb, fi, cc, a4, cd int32
	var ce, L, fj, fk, fl, fm, fn, fo, cf, cg, ch, fp, fq, fr, fs, aw int32
	var ci, ax, cj, a5, ck, cl, cm, cn, a6, N, O, P, co, cp, ft, i int32
	var cq, cr, fu, cs, fv, ay, w, fw, G, fx, Q, fy, fz, fA, ct, cu int32
	var cv, cw, cx, cy, p, q, r, fB, cz, fC, a7, cA, cB, cC, fD, a8 int32
	var cD, cE, cF, fE, cG, cH, fF, a9, cI, fG, ba, bb, cJ, cK, cL, cM int32
	var H, R, cN, cO, cP, az, cQ, cR, cS, cT, fH, bc, cU, S, cV, cW int32
	var cX, cY, fI, h, f, g, fJ, cZ, fK, c0, fL, fM, I, c1, c2, c3 int32
	var fN, fO, c4, fP, c5, fQ, fR, x, fS, fT, c6, c7, c8, c9, da, db int32
	var fU, dc, fV, fW, dd, fX, de, fY, df, fZ, f0, j, f1, dg, dh, f2 int32
	var f3, f4, f5, di, f6, T, dj, dk, dl, f7, bd, f8, U, dm, dn, f9 int32
	var ga, gb, do, s, gc, dp, gd, dq, ge, gf, t, dr, ds, gg, gh, be int32
	var bf, dt, du, dv, dw, dx, J, V, dy, dz, y, dA, dB, dC, dD, gi int32
	var dE, gj, dF, gk, gl, dG, dH, dI, W, X, Y, dJ, dK, dL, dM, bg int32
	var bh, Z, bi, bj, aA, dN, dO, gm, gn, gp, gq, gr, aa, dP, dQ, bk int32
	var bl, bm, ab, bn, bo, dR, dS, bp, bq, z, br, ac, dT, dU, dV, aB int32
	var dW, dX, dY, dZ, d0, d1, ad, ae, af, ag, ah, d2, d3, ai, A, aj int32
	var aC, aD, aE, aF, aG, d4, d5, d6, d7, d8, d9, ea, eb, ak, bs, ec int32
	var bt, k, l, n, o, ed, al, am, an, ao, ee, ef, eg, eh, ei, ej int32
	var aH, ek, el, aI, em, en, aJ, eo, ep, ap, aK, gs, gt, gu, aL, eq int32
	var er, aM, es, et, aN, eu, ev, ew, aq int32
	var gv, gw int64
	var gx float64
	_, _, _, _, _ = eC, fm, fr, gr, gu
	bu = 0
	ex = m.G0
	b = ex - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	bv = m.G1
	gv = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gw
	if l3 == bu {
		goto C
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto g
	}
	if ar == 0 {
		goto C
	}
	bw = l1 + l2<<2
	switch l2 {
	case 0:
		goto ak
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto al
	default:
	}
am:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as + 36467
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as + 27635
	eA = m.G15
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, as+124861, b+48)
	a = m.M
h:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aM == 0 {
		goto m
	}
	es = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < es {
		goto m
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = et
	if et != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
m:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aN == 0 {
		goto n
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eu {
		goto n
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ev
	if ev != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
n:
	ew = m.G1
	Fn8325(m, ew+36433, 1795, ew+2515)
	a = m.M
	aq = 0
i:
	m.G0 = b + 144
	return aq
g:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aL == 0 {
		goto h
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eq {
		goto h
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = er
	if er != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK + 36467
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK + 27635
	gs = m.G15
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_Format(m, gt, aK+124861, b+80)
	a = m.M
	goto g
an:
	ap = C + 2
	goto c
ao:
	ap = C + 3
	goto c
ap:
	ap = l2 + aX
	goto c
j:
	eK = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[325])))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	e = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	eL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	if bI == 0 {
		goto aq
	}
	eM = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, c, bG)
	a = m.M
	D = eM
ar:
	bJ = 1806
	bK = 0
	if D == bK {
		ec = bJ
		goto F
	}
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		goto G
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bM
	if bM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	eO = m.G5
	if D == eO {
		goto o
	}
	eP = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[325])))
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(eQ)+72))
	if bO == 0 {
		goto as
	}
	eR = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	u = eR
at:
	at = 0
	if u == at {
		k = at
		l = at
		n = at
		o = bJ
		goto a
	}
	bP = 0
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[326])))
	bQ = Fn8537(m, u, eU)
	a = m.M
	if bP <= bQ {
		goto au
	}
	a0 = 0
	bk = a0
	bl = bP
	bm = 1806
	ab = u
	bn = a0
	bo = a0
H:
	dR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dR {
		goto I
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dS
	if dS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
I:
	bp = bk
	bq = bo
	z = bl
	br = bm
	ac = bn
av:
	if ac == 0 {
		goto p
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dT {
		goto p
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dU
	if dU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	if bq == 0 {
		ad = bp
		ae = z
		af = z
		ag = z
		ah = br
		goto aw
	}
	dV = bp
	aB = bq
	dW = z
	dX = z
	dY = br
	dZ = z
ax:
	d0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d0 {
		goto J
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d1
	if d1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
J:
	ad = dV
	ae = dW
	af = dZ
	ag = dX
	ah = dY
aw:
	if ad == 0 {
		k = ae
		l = af
		n = ag
		o = ah
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d2 {
		k = ae
		l = af
		n = ag
		o = ah
		goto a
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d3
	if d3 != 0 {
		k = ae
		l = af
		n = ag
		o = ah
		goto a
	}
	d6 = ad
	d7 = ae
	d8 = af
	d9 = ag
	ea = ah
ay:
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
	k = d7
	l = d8
	n = d9
	o = ea
a:
	ed = m.G1
	Fn8325(m, ed+36433, o, ed+2515)
	a = m.M
	al = k
	am = l
	an = n
	ao = bK
az:
	if am == 0 {
		goto q
	}
	ee = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ee {
		goto q
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ef
	if ef != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
q:
	if an == 0 {
		goto r
	}
	eg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eg {
		goto r
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eh
	if eh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
r:
	if al == 0 {
		goto s
	}
	ei = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ei {
		goto s
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ej
	if ej != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aH == 0 {
		goto t
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ek {
		goto t
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = el
	if el != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
t:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aI == 0 {
		goto u
	}
	em = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < em {
		goto u
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = en
	if en != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aJ == 0 {
		aq = ao
		goto i
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eo {
		aq = ao
		goto i
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ep
	if ep != 0 {
		aq = ao
		goto i
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	aq = ao
	goto i
K:
	bD = 3
	bE = l2 & bD
	if bE == bD {
		aZ = l2
		goto aA
	}
	aW = b + 128 + l2<<2
	aX = 0
aB:
	eF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if eF == 0 {
		goto ap
	}
	aY = aX + 1
	if bE^aY != 3 {
		aW = aW + 4
		aX = aY
		goto aB
	}
	aZ = l2 + aY
aA:
	if uint32(l2) < 3 {
		goto j
	}
	B = b + 128 + aZ<<2
	C = aZ
aC:
	eG = *(*int32)(unsafe.Add(a, uint32(B)))
	if eG == 0 {
		ap = C
		goto c
	}
	eH = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if eH != 0 {
		goto aD
	}
	ap = C + 1
	goto c
ak:
	aV = 0
	eD = m.G1
	eE = Fn8451(m, l3, bw, b+112, aV, b+128, l2, ar, eD+36467, aV)
	a = m.M
	if eE < aV {
		goto g
	}
	goto K
C:
	if l2 != 3 {
		goto am
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	bA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bA {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bA + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bB {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bB + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bC {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bC + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	goto j
D:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bz {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bz + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ
	aR = 0
	ey = m.G1
	ez = Fn8451(m, l3, bw, b+112, aR, b+128, l2, ar, ey+36467, aR)
	a = m.M
	if ez < aR {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto K
E:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < by {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = by + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	goto D
al:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bx {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bx + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aO
	goto E
aD:
	eI = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if eI == 0 {
		goto an
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if eJ == 0 {
		goto ao
	}
	bF = C + 4
	if bF != 3 {
		B = B + 16
		C = bF
		goto aC
	}
	goto j
aq:
	eN = m.Env.PyObject_GetAttr(m, c, bG)
	a = m.M
	D = eN
	goto ar
F:
	bt = 0
	k = bt
	l = bt
	n = bt
	o = ec
	goto a
v:
	k = ak
	l = ak
	n = ak
	o = bs
	goto a
L:
	ak = eb
	bs = 1809
	goto v
M:
	d4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d4 {
		k = aD
		l = aE
		n = aF
		o = aG
		goto a
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d5
	if d5 != 0 {
		k = aD
		l = aE
		n = aF
		o = aG
		goto a
	}
	d6 = aC
	d7 = aD
	d8 = aE
	d9 = aF
	ea = aG
	goto ay
d:
	aC = ai
	aD = A
	aE = A
	aF = A
	aG = aj
	goto M
w:
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dN {
		goto N
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dO
	if dO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	gm = Fn8461(m)
	a = m.M
	if gm != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	gn = m.G1
	gp = m.G9
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, gn+53039, b+32)
	a = m.M
aK:
	aa = 0
	dP = 1810
	dQ = m.G5
	if aA == aa {
		bp = aa
		bq = aa
		z = dQ
		br = dP
		ac = w
		goto av
	}
	bk = aa
	bl = dQ
	bm = dP
	ab = aA
	bn = w
	bo = aa
	goto H
e:
	k = g
	l = f
	n = h
	o = Z
	goto a
x:
	aC = bg
	aD = g
	aE = f
	aF = h
	aG = bh
	goto M
y:
	Z = 1824
	goto e
f:
	dJ = m.G5
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < dK {
		dM = dJ
		goto aL
	}
	dL = m.G5
	*(*int32)(unsafe.Add(a, uint32(dL))) = dK + 1
	dM = dL
aL:
	al = Y
	am = X
	an = W
	ao = dM
	goto az
o:
	e0 = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < F {
		goto z
	}
	e1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e1))) = F + 1
	if F == 1073741823 {
		goto z
	}
	e2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e2))) = F + 2
	if 1073741821 < F {
		goto z
	}
	e3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(e3))) = F + 3
z:
	bX = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[327])))
	a2 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[328])))
	e5 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, e4, a2, e5)
	a = m.M
	if K == 0 {
		goto aM
	}
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bY {
		v = K
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bY + 1
	v = K
O:
	b1 = m.Env.PyObject_IsInstance(m, e, v)
	a = m.M
	fb = m.G5
	if b1 != -1 {
		goto aN
	}
	ai = v
	A = fb
	aj = 1809
	goto d
as:
	eS = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	u = eS
	goto at
au:
	bR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	if bQ != 0 {
		goto o
	}
	eV = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[329])))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if bU == 0 {
		goto aO
	}
	eX = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	E = eX
aP:
	if E != 0 {
		goto aQ
	}
	ec = 1806
	goto F
aO:
	eY = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	E = eY
	goto aP
aQ:
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bV {
		goto Q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bW
	if bW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	a1 = 0
	eZ = m.G5
	if E != eZ {
		W = a1
		X = a1
		Y = a1
		goto f
	}
	goto o
aM:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto aR
	}
	e6 = m.G22
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = m.G5
	e9 = m.Env.PyErr_GivenExceptionMatches(m, bZ, e7)
	a = m.M
	if e9 == 0 {
		eb = e8
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	fa = m.G5
	b0 = Fn8328(m, a2)
	a = m.M
	if b0 == 0 {
		eb = fa
		goto L
	}
	v = b0
	goto O
aN:
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b2 {
		goto R
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b3
	if b3 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	if b1 == 0 {
		goto aS
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b4 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	d = m.Env.PyObject_VectorcallMethod(m, fd, b+112, int32(-2147483646), int32(0))
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	fe = m.G5
	if d != 0 {
		goto aU
	}
	ak = fe
	bs = 1810
	goto v
b:
	fJ = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[325])))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if c0 == 0 {
		goto aV
	}
	fL = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, c, cZ)
	a = m.M
	I = fL
aW:
	c1 = 1817
	if I == 0 {
		Z = c1
		goto e
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < c2 {
		goto T
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = c3
	if c3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	fN = m.G5
	if I == fN {
		goto U
	}
	fO = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[325])))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(fP)+72))
	if c5 == 0 {
		goto aX
	}
	fQ = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, c, c4)
	a = m.M
	x = fQ
aY:
	if x == 0 {
		Z = c1
		goto e
	}
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[326])))
	c6 = Fn8537(m, x, fT)
	a = m.M
	if 0 <= c6 {
		goto aZ
	}
	bg = x
	bh = 1817
	goto x
V:
	fI = m.G5
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
	h = cW
	f = cX
	g = cY
	goto b
aS:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(cH)+64))
	a9 = m.G5
	if fF == 0 {
		h = a9
		f = a9
		g = a9
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cI {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cI + 1
a0:
	fG = m.G12
	if cH == fG {
		goto a1
	}
	H = 0
	R = e
	cN = b + 116
	cO = -2147483647
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	cP = 0
	az = Fn8310(m, R, cN, cO, cP)
	a = m.M
	if H == cP {
		goto A
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	cS = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cS {
		goto W
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cT
	if cT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
W:
	fH = m.G5
	if az != 0 {
		goto a3
	}
	ak = fH
	bs = 1812
	goto v
aU:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ff = m.G13
	if b7 == ff {
		goto a4
	}
	fg = m.G14
	if b7 != fg {
		goto a5
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b8 != 3 {
		L = b8
		goto X
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ca {
		a3 = b9
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ca + 1
	fh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a3 = fh
a6:
	av = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cb {
		cc = a3
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = cb + 1
	fi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cc = fi
a7:
	a4 = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(a4)))
	if cd <= 1073741823 {
		cl = cd
		cm = av
		cn = au
		a6 = a4
		goto Y
	}
	N = av
	O = au
	P = a4
Z:
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		p = N
		q = O
		r = P
		goto k
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	if cp == 0 {
		cv = d
		cw = N
		cx = O
		cy = P
		goto aa
	}
	p = N
	q = O
	r = P
k:
	fB = m.G5
	cz = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < cz {
		h = p
		f = q
		g = r
		goto b
	}
	fC = m.G5
	a7 = cz + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = a7
	if a7 != 0 {
		cC = a7
		goto a8
	}
	cA = m.G5
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < cB {
		h = p
		f = q
		g = r
		goto b
	}
	cC = cB
a8:
	fD = m.G5
	a8 = cC + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = a8
	if a8 != 0 {
		cF = a8
		goto a9
	}
	cD = m.G5
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < cE {
		h = p
		f = q
		g = r
		goto b
	}
	cF = cE
a9:
	fE = m.G5
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = cG
	if cG == 0 {
		cW = p
		cX = q
		cY = r
		goto V
	}
	h = p
	f = q
	g = r
	goto b
aa:
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	p = cw
	q = cx
	r = cy
	goto k
a5:
	ft = m.G5
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i != 0 {
		goto ba
	}
	ai = d
	A = ft
	aj = 1810
	goto d
Y:
	*(*int32)(unsafe.Add(a, uint32(a6))) = cl + 1
	N = cm
	O = cn
	P = a6
	goto Z
bb:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ci {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ci + 1
bc:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cj {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = cj + 1
bd:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741824 <= ck {
		N = ax
		O = aw
		P = a5
		goto Z
	}
	cl = ck
	cm = ax
	cn = aw
	a6 = a5
	goto Y
X:
	if L < 4 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	fj = m.G1
	fk = m.G9
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, fj+124945, b)
	a = m.M
	fn = m.G5
	ai = d
	A = fn
	aj = 1810
	goto d
a4:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ce == 3 {
		goto bb
	}
	L = ce
	goto X
be:
	fo = m.G5
	cf = 1810
	if L < 0 {
		ai = d
		A = fo
		aj = cf
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	cg = m.G1
	if L == 1 {
		goto bf
	}
	ch = 27635
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg + ch
	fp = m.G9
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, cg+53039, b+16)
	a = m.M
	fs = m.G5
	ai = d
	A = fs
	aj = cf
	goto d
bf:
	ch = 125320
	goto bg
ba:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cq {
		goto ab
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cr
	if cr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	fu = m.G1
	cs = 0
	fv = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(fv)+112))
	w = m.T0[ay].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if w == 0 {
		bi = fu + 27635
		bj = 0
		aA = cs
		goto w
	}
	fw = m.G1
	G = m.T0[ay].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if G == 0 {
		bi = fw + 125320
		bj = 1
		aA = cs
		goto w
	}
	fx = m.G1
	Q = m.T0[ay].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Q == 0 {
		bi = fx + 27635
		bj = 2
		aA = G
		goto w
	}
	fy = m.T0[ay].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	fz = Fn8465(m, fy, 3)
	a = m.M
	fA = m.G5
	if !(0 <= fz) {
		bk = i
		bl = fA
		bm = 1810
		ab = G
		bn = w
		bo = Q
		goto H
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ct {
		p = G
		q = w
		r = Q
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cu
	if cu != 0 {
		p = G
		q = w
		r = Q
		goto k
	}
	cv = i
	cw = G
	cx = w
	cy = Q
	goto aa
a1:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cJ {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = cJ + 1
bh:
	cK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < cK {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = cK + 1
bi:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cL {
		goto ac
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cM
	if cM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ac:
	H = bb
	R = ba
	cN = b + 112
	cO = 2
	goto a2
a3:
	bc = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(bc)))
	if !(cU <= 1073741823) {
		h = bc
		f = az
		g = bc
		goto b
	}
	S = m.G5
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cV
	if cV != 0 {
		h = S
		f = az
		g = S
		goto b
	}
	cW = S
	cX = az
	cY = S
	goto V
aV:
	fM = m.Env.PyObject_GetAttr(m, c, cZ)
	a = m.M
	I = fM
	goto aW
ad:
	fX = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[325])))
	fY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	df = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if df == 0 {
		goto bj
	}
	fZ = m.T0[df].(func(*base.Module, int32, int32) int32)(m, c, de)
	a = m.M
	j = fZ
bk:
	if j != 0 {
		goto bl
	}
	Z = 1823
	goto e
U:
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[326])))
	db = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[325])))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(fU)+76))
	if dc == 0 {
		goto bm
	}
	fV = m.T0[dc].(func(*base.Module, int32, int32, int32) int32)(m, c, db, da)
	a = m.M
	dd = fV
bn:
	if 0 <= dd {
		goto ad
	}
	Z = 1818
	goto e
aX:
	fR = m.Env.PyObject_GetAttr(m, c, c4)
	a = m.M
	x = fR
	goto aY
aZ:
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c7 {
		goto ae
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c8
	if c8 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ae:
	if c6 == 0 {
		goto ad
	}
	goto U
bm:
	fW = m.Env.PyObject_SetAttr(m, c, db, da)
	a = m.M
	dd = fW
	goto bn
bj:
	f0 = m.Env.PyObject_GetAttr(m, c, de)
	a = m.M
	j = f0
	goto bk
bl:
	f1 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[326])))
	if j != dg {
		goto bo
	}
	T = 1
l:
	dj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dj {
		goto af
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dk
	if dk != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
af:
	if T == 0 {
		W = h
		X = f
		Y = g
		goto f
	}
	dl = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[327])))
	bd = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[331])))
	f8 = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, f7, bd, f8)
	a = m.M
	if U == 0 {
		goto bp
	}
	dm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dm {
		s = U
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = dm + 1
	s = U
ag:
	gc = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[332])))
	gd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(gd)+72))
	if dq == 0 {
		goto bq
	}
	ge = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, s, dp)
	a = m.M
	t = ge
br:
	if t != 0 {
		goto bs
	}
	dV = 0
	aB = s
	dW = g
	dX = h
	dY = 1824
	dZ = f
	goto ax
bo:
	dh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f2 = m.G26
	if dh != f2 {
		goto bt
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if f3&-6 != 8 {
		T = 0
		goto l
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	T = base.B2i32(f6 == 1)
	goto l
bt:
	f4 = m.G10
	if dh == f4 {
		gx = *(*float64)(unsafe.Add(a, uint32(j)+8))
		T = base.F64_eq(gx, float64(1))
		goto l
	}
	f5 = m.Env.PyObject_RichCompare(m, j, dg, int32(2))
	a = m.M
	di = Fn8300(m, f5)
	a = m.M
	if 0 <= di {
		T = di
		goto l
	}
	bg = j
	bh = 1823
	goto x
bp:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto bu
	}
	f9 = m.G22
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_GivenExceptionMatches(m, dn, ga)
	a = m.M
	if gb == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	do = Fn8328(m, bd)
	a = m.M
	if do == 0 {
		goto y
	}
	s = do
	goto ag
bq:
	gf = m.Env.PyObject_GetAttr(m, s, dp)
	a = m.M
	t = gf
	goto br
bs:
	dr = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dr {
		goto ah
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ds
	if ds != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ah:
	gg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gh = m.G12
	if gg == gh {
		goto bv
	}
	dx = b + 116
	J = 0
	V = t
	dy = -2147483646
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	dz = 0
	y = Fn8310(m, V, dx, dy, dz)
	a = m.M
	if J == dz {
		goto B
	}
	dA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dA {
		goto B
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dB
	if dB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
B:
	dC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dC {
		goto ai
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dD
	if dD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ai:
	if y == 0 {
		goto y
	}
	gi = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[329])))
	gj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(gj)+76))
	if dF == 0 {
		goto bx
	}
	gk = m.T0[dF].(func(*base.Module, int32, int32, int32) int32)(m, c, dE, y)
	a = m.M
	dG = gk
by:
	if 0 <= dG {
		goto bz
	}
	bg = y
	bh = 1824
	goto x
bv:
	be = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dt {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dt + 1
bA:
	du = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < du {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = du + 1
bB:
	dv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dv {
		goto aj
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dw
	if dw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aj:
	dx = b + 112
	J = bf
	V = be
	dy = 3
	goto bw
bx:
	gl = m.Env.PyObject_SetAttr(m, c, dE, y)
	a = m.M
	dG = gl
	goto by
bz:
	dH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dH {
		W = h
		X = f
		Y = g
		goto f
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dI
	if dI != 0 {
		W = h
		X = f
		Y = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	W = h
	X = f
	Y = g
	goto f
}
func Fn8720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bw, eb, b, ec, a0, a1, bx, ed, ee, D, aJ, ef, eg, eh, aK, by int32
	var i, a2, bz, bA, ei, a3, ej, S, bB, aL, ek, el, em, bC, bD, bE int32
	var en, eo, ep, bF, r, eq, bG, er, bH, es, et, s, a4, bI, bJ, eu int32
	var ev, a5, a6, bK, bL, bM, bN, bO, O, T, bP, c, bQ, bR, bS, bT int32
	var bU, bV, E, bW, ew, ex, ey, ez, U, eA, eB, a7, eC, eD, eE, eF int32
	var bX, t, eG, eH, eI, eJ, eK, a8, bY, bZ, b0, eL, eM, eN, b1, eO int32
	var a9, eP, V, b2, b3, eQ, eR, eS, b4, u, eT, b5, eU, b6, eV, eW int32
	var d, F, b7, b8, b9, eX, ba, eY, W, ca, cb, eZ, e0, e1, cc, g int32
	var cd, e2, bb, e3, X, ce, cf, e4, e5, e6, cg, G, ch, h, ci, cj int32
	var bc, e7, ck, cl, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, aM int32
	var fj, aN, bd, cm, e, cn, be, Y, Z, aO, fk, co, cp, cq, bf, fl int32
	var f, H, cr, cs, fm, aP, aQ, bg, v, bh, ct, fn, cu, cv, bi, fo int32
	var aa, bj, cw, fp, cx, cy, fq, cz, aR, aS, bk, cA, fr, cB, cC, fs int32
	var cD, ft, fu, fv, cE, cF, cG, cH, fw, fx, bl, bm, cI, cJ, cK, cL int32
	var P, cM, I, cN, cO, fy, J, cP, aT, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, fz, bn, fA, ab, c4, c5, fB, fC, fD int32
	var c6, w, fE, c7, fF, c8, fG, fH, j, c9, da, db, fI, dc, fJ, fK int32
	var fL, fM, fN, bo, bp, dd, de, df, dg, Q, dh, K, di, fO, fP, L int32
	var dj, ac, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, fQ, bq, fR int32
	var ad, dv, dw, fS, fT, fU, dx, x, fV, dy, fW, dz, fX, fY, y, dA int32
	var dB, fZ, f0, br, bs, dC, dD, dE, dF, R, ae, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, dO, dP, dQ, dR, k, l, n, o, p, q, dS, dT, af int32
	var ag, ah, ai, aj, bt, ak, al, am, an, ao, ap, dU, dV, aq, ar, as int32
	var at, N, dW, dX, bu, au, av, aw, ax, ay, dY, dZ, az, aA, aB, aC int32
	var aU, aV, aW, aX, d0, d1, aD, aE, aY, d2, bv, aF, aG, aH, d3, d4 int32
	var z, A, d5, B, C, d6, d7, aZ, d8, d9, ea, aI int32
	var f1 int64
	_, _, _, _ = eh, em, ey, fL
	bw = 0
	eb = m.G0
	b = eb - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw
	ec = m.G1
	f1 = *(*int64)(unsafe.Add(a, uint32(ec)+uint32(_consts[333])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f1
	if l3 == bw {
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a0 < 0 {
		goto c
	}
	if a0 == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto ap
	default:
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aL + 74009
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aL + 125320
	ek = m.G15
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, aL+124861, b+32)
	a = m.M
c:
	ea = m.G1
	Fn8573(m, ea+73833, 732, ea+1635)
	a = m.M
	aI = 0
f:
	m.G0 = b + 112
	return aI
d:
	d6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d6 {
		goto E
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d7
	if d7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aZ == 0 {
		aI = B
		goto f
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < d8 {
		aI = B
		goto f
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = d9
	if d9 != 0 {
		aI = B
		goto f
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	aI = B
	goto f
a:
	d5 = m.G1
	Fn8573(m, d5+73833, z, d5+1635)
	a = m.M
	B = 0
	C = A
	goto d
j:
	z = 734
	A = i
	goto a
k:
	eq = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[336])))
	er = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(er)+72))
	if bH == 0 {
		goto ar
	}
	es = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, r, bG)
	a = m.M
	s = es
as:
	if s != 0 {
		goto at
	}
	a4 = 0
	ak = a4
	al = r
	am = a4
	an = i
	ao = 734
	ap = a4
F:
	dU = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dU {
		aq = ak
		ar = am
		as = an
		at = ao
		N = ap
		goto l
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dV
	if dV != 0 {
		aq = ak
		ar = am
		as = an
		at = ao
		N = ap
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	aq = ak
	ar = am
	as = an
	at = ao
	N = ap
l:
	if N == 0 {
		goto m
	}
	dW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dW {
		goto m
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dX
	if dX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	bu = 0
	if ar == bu {
		az = aq
		aA = bu
		aB = as
		aC = at
		goto n
	}
	au = aq
	av = bu
	aw = ar
	ax = as
	ay = at
G:
	dY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dY {
		az = au
		aA = av
		aB = ax
		aC = ay
		goto n
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dZ
	if dZ != 0 {
		az = au
		aA = av
		aB = ax
		aC = ay
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	az = au
	aA = av
	aB = ax
	aC = ay
n:
	if az == 0 {
		aD = aA
		aE = aB
		aY = aC
		goto o
	}
	aU = az
	aV = aA
	aW = aB
	aX = aC
au:
	d0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d0 {
		aD = aV
		aE = aW
		aY = aX
		goto o
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = d1
	if d1 != 0 {
		aD = aV
		aE = aW
		aY = aX
		goto o
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aD = aV
	aE = aW
	aY = aX
o:
	d2 = m.G1
	Fn8573(m, d2+73833, aY, d2+1635)
	a = m.M
	bv = 0
	if aD == bv {
		B = bv
		C = aE
		goto d
	}
	aF = aD
	aG = bv
	aH = aE
H:
	d3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d3 {
		B = aG
		C = aH
		goto d
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d4
	if d4 != 0 {
		B = aG
		C = aH
		goto d
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	B = aG
	C = aH
	goto d
av:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aw
	}
	en = m.G22
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = m.Env.PyErr_GivenExceptionMatches(m, bE, eo)
	a = m.M
	if ep == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	bF = Fn8576(m, a3)
	a = m.M
	if bF == 0 {
		goto j
	}
	r = bF
	goto k
ax:
	if D == 0 {
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bC {
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bD
	if bD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bz {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bz + 1
ay:
	bA = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[334])))
	a3 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[335])))
	ej = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, ei, a3, ej)
	a = m.M
	if S == 0 {
		goto av
	}
	bB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bB {
		r = S
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bB + 1
	r = S
	goto k
C:
	if l2 != 1 {
		goto aq
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	by = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < by {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = by + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	i = aK
	goto p
D:
	ed = m.G1
	ee = Fn8678(m, l3, l1+l2<<2, b+96, b+92, l2, a0, ed+74009)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ee < 0 {
		goto ax
	}
	if l2 != 0 {
		i = D
		goto p
	}
	if D != 0 {
		i = D
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aJ + 74009
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ + 125320
	ef = m.G15
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, aJ+124861, b+64)
	a = m.M
	goto c
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bx = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bx {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bx + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a1
	goto D
ar:
	et = m.Env.PyObject_GetAttr(m, r, bG)
	a = m.M
	s = et
	goto as
at:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto I
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	eu = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ev = m.G12
	if eu == ev {
		goto aB
	}
	bO = b + 100
	O = 0
	T = s
	bP = -2147483647
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	c = Fn8566(m, T, bO, bP)
	a = m.M
	if O == 0 {
		goto q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
q:
	bS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bS {
		goto J
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bT
	if bT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
J:
	if c == 0 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bU {
		goto K
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bV
	if bV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	E = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if E != 0 {
		goto aD
	}
	bW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bW + 66999
	ew = m.G11
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = m.Env.PyErr_Format(m, ex, bW+62705, b)
	a = m.M
	z = 735
	A = c
	goto a
aB:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < bK {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = bK + 1
aE:
	bL = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < bL {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = bL + 1
aF:
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
L:
	bO = b + 96
	O = a6
	T = a5
	bP = 2
	goto aC
aD:
	ez = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[337])))
	eA = m.G5
	if U != eA {
		goto aG
	}
	eB = m.G5
	if E != eB {
		goto g
	}
r:
	eL = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[338])))
	eN = m.Env.PyObject_IsInstance(m, c, eM)
	a = m.M
	switch eN + 1 {
	case 0:
		z = 735
		A = c
		goto a
	case 1:
		goto e
	default:
	}
	b1 = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[334])))
	a9 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[339])))
	eP = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, eO, a9, eP)
	a = m.M
	if V == 0 {
		goto aH
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b2 {
		u = V
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = b2 + 1
	u = V
M:
	eT = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[340])))
	eU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eU)+72))
	if b6 == 0 {
		goto aI
	}
	eV = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, u, b5)
	a = m.M
	d = eV
aJ:
	F = 0
	if d != 0 {
		goto aK
	}
	dO = u
	dP = 0
	dQ = 736
aL:
	dR = 0
	k = dR
	l = dO
	n = dP
	o = dR
	p = dQ
	q = F
b:
	dS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dS {
		af = k
		ag = n
		ah = o
		ai = p
		aj = q
		goto s
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dT
	if dT != 0 {
		af = k
		ag = n
		ah = o
		ai = p
		aj = q
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	af = k
	ag = n
	ah = o
	ai = p
	aj = q
s:
	if ag == 0 {
		aq = af
		ar = ah
		as = c
		at = ai
		N = aj
		goto l
	}
	ak = af
	al = ag
	am = ah
	an = c
	ao = ai
	ap = aj
	goto F
N:
	bt = 0
	ak = bt
	al = d
	am = bt
	an = c
	ao = 737
	ap = bt
	goto F
O:
	dO = g
	dP = d
	dQ = 740
	goto aL
t:
	fE = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[341])))
	fF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if c8 == 0 {
		goto aM
	}
	fG = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, w, c7)
	a = m.M
	j = fG
aN:
	if j != 0 {
		goto aO
	}
	c9 = 0
	au = c9
	av = c9
	aw = w
	ax = c
	ay = 745
	goto G
aP:
	k = f
	l = g
	n = P
	o = 0
	p = 736
	q = I
	goto b
e:
	c3 = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[334])))
	bn = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[335])))
	fA = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, fz, bn, fA)
	a = m.M
	if ab == 0 {
		goto aQ
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c4 {
		w = ab
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = c4 + 1
	w = ab
	goto t
P:
	if b0 == 0 {
		goto e
	}
	goto r
g:
	bX = 735
	t = m.Env.PyObject_RichCompare(m, E, U, int32(2))
	a = m.M
	if t == 0 {
		z = bX
		A = c
		goto a
	}
	eG = m.G18
	if t == eG {
		goto Q
	}
	eH = m.G17
	if t == eH {
		goto Q
	}
	eI = m.G5
	if t != eI {
		goto aR
	}
Q:
	eJ = m.G18
	a8 = base.B2i32(t == eJ)
aS:
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bY {
		goto R
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bZ
	if bZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	if a8 < 0 {
		z = bX
		A = c
		goto a
	}
	b0 = a8
	goto P
aG:
	a7 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eC = m.G10
	if a7 == eC {
		goto g
	}
	eD = m.G26
	if a7 != eD {
		goto aT
	}
	if E == U {
		goto r
	}
	goto g
aT:
	eE = m.G27
	if a7 != eE {
		goto g
	}
	if E == U {
		goto r
	}
	eF = m.Env.PyUnicode_Equal(m, E, U)
	a = m.M
	b0 = base.B2i32(eF != 0)
	goto P
aR:
	eK = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	a8 = eK
	goto aS
aH:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto S
	}
	eQ = m.G22
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = m.Env.PyErr_GivenExceptionMatches(m, b3, eR)
	a = m.M
	if eS != 0 {
		goto aU
	}
	z = 736
	A = c
	goto a
S:
	b4 = Fn8576(m, a9)
	a = m.M
	if b4 != 0 {
		u = b4
		goto M
	}
	z = 736
	A = c
	goto a
aU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aI:
	eW = m.Env.PyObject_GetAttr(m, u, b5)
	a = m.M
	d = eW
	goto aJ
aK:
	b7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b7 {
		goto T
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b8
	if b8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	b9 = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[334])))
	ba = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[342])))
	eY = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eX, ba, eY)
	a = m.M
	if W == 0 {
		goto aV
	}
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		g = W
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ca + 1
	g = W
U:
	cd = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[334])))
	bb = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[343])))
	e3 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, e2, bb, e3)
	a = m.M
	if X == 0 {
		goto aW
	}
	ce = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ce {
		G = X
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ce + 1
	G = X
V:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	ch = 740
	h = Fn8566(m, G, b+96|4, -2147483648)
	a = m.M
	if h != 0 {
		goto aX
	}
	k = 0
	l = g
	n = d
	o = G
	p = ch
	q = F
	goto b
aV:
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb == 0 {
		goto aY
	}
	eZ = m.G22
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = m.Env.PyErr_GivenExceptionMatches(m, cb, e0)
	a = m.M
	if e1 == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	cc = Fn8576(m, ba)
	a = m.M
	if cc == 0 {
		goto N
	}
	g = cc
	goto U
aW:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto aZ
	}
	e4 = m.G22
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_GivenExceptionMatches(m, cf, e5)
	a = m.M
	if e6 == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	cg = Fn8576(m, bb)
	a = m.M
	if cg == 0 {
		goto O
	}
	G = cg
	goto V
aX:
	ci = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ci {
		goto W
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cj
	if cj != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
W:
	bc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e7 = m.G27
	if bc != e7 {
		goto a0
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if ck <= 1073741823 {
		goto a1
	}
	e = h
u:
	cn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	be = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[344])))
	Z = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[345])))
	aO = 739
	fk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	co = fk + 214
	cp = cn<<25>>31 + int32(uint32(cn)>>2)&7
	cq = 4
	if cp < cq {
		goto a2
	}
	bf = cq
a3:
	fl = *(*int32)(unsafe.Add(a, uint32(be+575760+bf<<2)))
	f = m.Env.PyUnicode_New(m, co, fl)
	a = m.M
	if f != 0 {
		goto a4
	}
	k = 0
	l = g
	n = d
	o = e
	p = aO
	q = F
	goto b
X:
	if 1073741823 < bd {
		e = aN
		goto u
	}
	cm = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cm
	if cm != 0 {
		e = aN
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = aN
	goto u
a0:
	e8 = m.G26
	if bc != e8 {
		goto a5
	}
	e9 = m.G26
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+44))
	fb = m.T0[fa].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	aM = fb
Y:
	if aM != 0 {
		goto a6
	}
	k = h
	l = g
	n = d
	o = 0
	p = ch
	q = F
	goto b
a1:
	cl = ck + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cl
	aN = h
	bd = cl
	goto X
a5:
	fc = m.G10
	if bc == fc {
		fd = m.G10
		fe = *(*int32)(unsafe.Add(a, uint32(fd)+44))
		ff = m.T0[fe].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		aM = ff
		goto Y
	}
	fg = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[346])))
	fi = m.Env.PyObject_Format(m, h, fh)
	a = m.M
	aM = fi
	goto Y
a6:
	fj = *(*int32)(unsafe.Add(a, uint32(h)))
	aN = aM
	bd = fj
	goto X
a4:
	H = bf >> 1
	cr = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if cr&32 == 0 {
		goto a7
	}
	if cr&64 != 0 {
		goto a8
	}
	cs = 28
a9:
	aP = f + cs
ba:
	aQ = int32(base.Ui32(int32(2147483647)) >> (uint(H) % 32))
	if aQ < co {
		goto h
	}
	bg = int32(1) << (uint(H) % 32)
	v = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if v == 0 {
		goto v
	}
	if aQ < v {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if bh&32 == 0 {
		goto bb
	}
	if bh&64 != 0 {
		goto bc
	}
	ct = 28
bd:
	cu = Z + ct
be:
	if int32(uint32(bh)>>2)&7 != bg {
		goto bf
	}
	cv = v << (uint(H) % 32)
	if cv == 0 {
		goto v
	}
	base.MemoryCopy(m, aP, cu, cv)
v:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aa == 0 {
		aR = v
		goto Z
	}
	if aQ-aa < v {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bj&32 == 0 {
		goto bg
	}
	if bj&64 != 0 {
		goto bh
	}
	cw = 28
bi:
	cx = e + cw
bj:
	if int32(uint32(bj)>>2)&7 == bg {
		goto bk
	}
	cy = 0
	fq = m.Env.PyUnicode_CopyCharacters(m, f, v, e, cy, aa)
	a = m.M
	if cy <= fq {
		goto w
	}
x:
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	if cE <= 1073741823 {
		goto bl
	}
	k = 0
	l = g
	n = d
	o = e
	p = aO
	q = F
	goto b
a2:
	bf = cp
	goto a3
a7:
	fm = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aP = fm
	goto ba
a8:
	cs = 20
	goto a9
i:
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cG {
		goto aa
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cH
	if cH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	fw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fx = m.G12
	if fw == fx {
		goto bm
	}
	P = d
	cM = b + 96 | 4
	I = 0
	cN = -2147483648
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	cO = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fy
	J = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[348])))
	if J == 0 {
		goto aP
	}
	cP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cP {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cP + 1
bo:
	aT = m.Env.PyObject_Vectorcall(m, P, cM, cN, J)
	a = m.M
	if I == 0 {
		goto y
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cQ {
		goto y
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cR
	if cR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	cS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cS {
		goto ab
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cT
	if cT != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	cU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cU {
		goto ac
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cV
	if cV != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	cW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cW {
		goto ad
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cX
	if cX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ad:
	cY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cY {
		goto ae
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cZ
	if cZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ae:
	if aT != 0 {
		goto bp
	}
	c0 = m.G1
	Fn8573(m, c0+73833, 736, c0+1635)
	a = m.M
	B = 0
	C = c
	goto d
h:
	ft = m.G1
	fu = m.G34
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	m.Env.PyErr_SetString(m, fv, ft+55380)
	a = m.M
	goto x
bb:
	fn = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	cu = fn
	goto be
bc:
	ct = 20
	goto bd
bf:
	bi = 0
	fo = m.Env.PyUnicode_CopyCharacters(m, f, bi, Z, bi, v)
	a = m.M
	if fo < bi {
		goto x
	}
	goto v
Z:
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aS == 0 {
		goto i
	}
	if aQ-aS < aR {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if bk&32 == 0 {
		goto bq
	}
	if bk&64 != 0 {
		goto br
	}
	cA = 28
bs:
	cB = Y + cA
bt:
	if int32(uint32(bk)>>2)&7 == bg {
		goto bu
	}
	cC = 0
	fs = m.Env.PyUnicode_CopyCharacters(m, f, aR, Y, cC, aS)
	a = m.M
	if fs < cC {
		goto x
	}
	goto i
bg:
	fp = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cx = fp
	goto bj
bh:
	cw = 20
	goto bi
w:
	aR = aa + v
	goto Z
bk:
	cz = aa << (uint(H) % 32)
	if cz == 0 {
		goto w
	}
	base.MemoryCopy(m, int32(int64(aP)+int64(v<<(uint(H)%32))), cx, cz)
	goto w
bq:
	fr = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	cB = fr
	goto bt
br:
	cA = 20
	goto bs
bu:
	cD = aS << (uint(H) % 32)
	if cD == 0 {
		goto i
	}
	base.MemoryCopy(m, int32(int64(aP)+int64(aR<<(uint(H)%32))), cB, cD)
	goto i
bl:
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cF
	if cF != 0 {
		k = 0
		l = g
		n = d
		o = e
		p = aO
		q = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = 0
	l = g
	n = d
	o = e
	p = aO
	q = F
	goto b
bm:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cI {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cI + 1
bv:
	cJ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cJ {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cJ + 1
bw:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cK {
		goto af
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	if cL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
af:
	P = bl
	cM = b + 96
	I = bm
	cN = 1
	goto bn
bp:
	c1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < c1 {
		goto e
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = c2
	if c2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto e
aQ:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto ag
	}
	fB = m.G22
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	fD = m.Env.PyErr_GivenExceptionMatches(m, c5, fC)
	a = m.M
	if fD != 0 {
		goto bx
	}
	z = 745
	A = c
	goto a
ag:
	c6 = Fn8576(m, bn)
	a = m.M
	if c6 != 0 {
		w = c6
		goto t
	}
	z = 745
	A = c
	goto a
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
aM:
	fH = m.Env.PyObject_GetAttr(m, w, c7)
	a = m.M
	j = fH
	goto aN
aO:
	da = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < da {
		goto ah
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = db
	if db != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ah:
	fI = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if fI == 0 {
		dc = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = dc + 66999
		fJ = m.G11
		fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
		fL = m.Env.PyErr_Format(m, fK, dc+62705, b+16)
		a = m.M
		aU = j
		aV = 0
		aW = c
		aX = 745
		goto au
	}
	fM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fN = m.G12
	if fM == fN {
		goto by
	}
	Q = j
	dh = b + 100
	K = 0
	di = -2147483648
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	fO = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fO
	fP = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[349])))
	if L == 0 {
		dr = Q
		ds = K
		goto bA
	}
	dj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dj {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = dj + 1
bB:
	ac = m.Env.PyObject_Vectorcall(m, Q, dh, di, L)
	a = m.M
	if K == 0 {
		goto z
	}
	dk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dk {
		goto z
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dl
	if dl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
z:
	dm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dm {
		goto ai
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dn
	if dn != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ai:
	do = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < do {
		goto aj
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dp
	if dp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aj:
	if ac != 0 {
		goto bC
	}
	dq = 0
	dr = dq
	ds = dq
bA:
	dt = 0
	af = dr
	ag = ds
	ah = dt
	ai = 745
	aj = dt
	goto s
by:
	bo = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < dd {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = dd + 1
bD:
	de = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < de {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = de + 1
bE:
	df = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < df {
		goto ak
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dg
	if dg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	Q = bo
	dh = b + 96
	K = bp
	di = 1
	goto bz
bC:
	du = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[334])))
	bq = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[335])))
	fR = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, fQ, bq, fR)
	a = m.M
	if ad == 0 {
		goto bF
	}
	dv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dv {
		x = ad
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dv + 1
	x = ad
al:
	fV = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[350])))
	fW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if dz == 0 {
		goto bG
	}
	fX = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, x, dy)
	a = m.M
	y = fX
bH:
	if y != 0 {
		goto bI
	}
	au = 0
	av = ac
	aw = x
	ax = c
	ay = 746
	goto G
A:
	dN = m.G1
	Fn8573(m, dN+73833, 746, dN+1635)
	a = m.M
	aF = ac
	aG = 0
	aH = c
	goto H
bF:
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto bJ
	}
	fS = m.G22
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = m.Env.PyErr_GivenExceptionMatches(m, dw, fT)
	a = m.M
	if fU == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	dx = Fn8576(m, bq)
	a = m.M
	if dx == 0 {
		goto A
	}
	x = dx
	goto al
bG:
	fY = m.Env.PyObject_GetAttr(m, x, dy)
	a = m.M
	y = fY
	goto bH
bI:
	dA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dA {
		goto am
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dB
	if dB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
am:
	fZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	f0 = m.G12
	if fZ == f0 {
		goto bK
	}
	R = 0
	ae = y
	dG = b + 100
	dH = -2147483646
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	dI = Fn8566(m, ae, dG, dH)
	a = m.M
	if R == 0 {
		goto B
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dJ {
		goto B
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dK
	if dK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	dL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dL {
		goto an
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dM
	if dM != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
an:
	if dI != 0 {
		aF = ac
		aG = dI
		aH = c
		goto H
	}
	goto A
bK:
	br = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < dC {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = dC + 1
bM:
	dD = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < dD {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = dD + 1
bN:
	dE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dE {
		goto ao
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dF
	if dF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ao:
	R = bs
	ae = br
	dG = b + 96
	dH = 3
	goto bL
}
func Fn9065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dj, b, a1, dk, V, a2, ap, a3, aq, a4, dl, dm, ar, a5, as, a6 int32
	var W, dn, do, dp, dq, dr, a7, at, au, a8, ds, a9, ba, av, v, w int32
	var dt, du, dv, dw, bb, d, c, G, dx, dy, aw, dz, dA, dB, dC, ax int32
	var dD, ay, X, x, bc, bd, be, bf, dE, H, dF, y, dG, az, dH, dI int32
	var dJ, dK, g, dL, dM, dN, dO, dP, aA, bg, bh, bi, bj, dQ, I, dR int32
	var z, dS, aB, dT, dU, dV, dW, aC, h, dX, dY, dZ, d0, d1, aD, bk int32
	var bl, J, bm, Y, bn, bo, d2, d3, K, d4, d5, d6, aE, Z, bp, bq int32
	var br, bs, d7, L, d8, A, d9, aF, ea, eb, ec, ed, i, ee, ef, eg int32
	var eh, ei, aG, bt, bu, bv, bw, ej, N, ek, B, el, aH, em, en, eo int32
	var ep, aI, j, eq, er, es, et, eu, aJ, bx, by, aa, bz, ab, bA, bB int32
	var ev, ew, O, ex, ey, ez, aK, ac, eA, bC, bD, bE, bF, f, eB, P int32
	var eC, eD, aL, eE, eF, eG, eH, aM, k, eI, eJ, eK, eL, eM, aN, bG int32
	var bH, aO, bI, bJ, C, bK, bL, bM, r, bN, bO, bP, bQ, eN, eO, bR int32
	var eP, eQ, eR, D, bS, eS, eT, eU, bT, bU, bV, bW, ad, bX, bY, ae int32
	var bZ, b0, b1, b2, eV, aP, eW, Q, b3, b4, eX, eY, eZ, b5, l, e0 int32
	var b6, e1, b7, e2, e3, n, aQ, b8, b9, e4, e5, aR, aS, ca, cb, cc int32
	var cd, R, E, ce, cf, cg, S, ch, ci, cj, ck, e6, e7, e8, cl, cm int32
	var cn, co, af, cp, cq, cr, cs, ct, cu, cv, aT, aU, aV, ag, cw, cx int32
	var cy, cz, e9, fa, aW, cA, cB, fb, o, cC, cD, fc, fd, cE, aX, cF int32
	var cG, fe, F, cH, cI, cJ, aY, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, ah, s, t, ai, u, cX, cY, aj, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, p, q, c8, c9, aZ, a0, e, ak, da, db, al int32
	var dc, dd, T, am, ff, fg, fh, an, de, df, ao, dg, dh, di, U int32
	var fi int64
	_, _ = dp, fh
	dj = m.G0
	b = dj - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a1 = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dk
	fi = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fi
	if l3 == 0 {
		goto M
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto f
	}
	if V == 0 {
		goto M
	}
	a2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto az
	case 1:
		goto N
	case 2:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 78497
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 27635
	dn = m.G15
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, W+124861, b)
	a = m.M
g:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao == 0 {
		goto r
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dg {
		goto r
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dh
	if dh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	di = m.G1
	Fn8765(m, di+78457, 2324, di+3787)
	a = m.M
	U = 0
h:
	m.G0 = b + 96
	return U
f:
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if an == 0 {
		goto g
	}
	de = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < de {
		goto g
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = df
	if df != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 78497
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = am + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = am + 27635
	ff = m.G15
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = m.Env.PyErr_Format(m, fg, am+124861, b+32)
	a = m.M
	goto f
aC:
	T = v + 2
	goto d
aD:
	T = v + 3
	goto d
i:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G < 1073741824 {
		goto aE
	}
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 92
aF:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+84))
	X = dC
	x = c + 4
s:
	if X&64 == 0 {
		goto t
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bc + 1
aG:
	bd = Fn9066(m, c, b+64, b+88)
	a = m.M
	if bd == -1 {
		J = c
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto O
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	if bd == 0 {
		goto t
	}
	dE = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[354])))
	dF = m.G5
	y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if H != dF {
		goto aH
	}
	dG = m.G5
	if y != dG {
		goto j
	}
a:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ag == 0 {
		goto u
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cw {
		goto u
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cx
	if cx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cy + 1
aI:
	cz = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aW = m.Env.PyObject_VectorcallMethod(m, fa, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cA {
		o = aW
		goto P
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cB
	if cB != 0 {
		o = aW
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	o = fb
P:
	if o != 0 {
		goto aJ
	}
	aY = 2338
Q:
	cK = aY
	cL = 0
aK:
	cM = 0
	cN = cK
	cO = cL
aL:
	cP = 0
	ah = cP
	s = cM
	t = cP
	ai = cN
	u = cO
v:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cX {
		goto R
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cY
	if cY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aj == 0 {
		goto w
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cZ {
		goto w
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c0
	if c0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
w:
	if t == 0 {
		goto x
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c1 {
		goto x
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c2
	if c2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if u == 0 {
		goto y
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c3 {
		goto y
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c4
	if c4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	if s == 0 {
		goto z
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c5 {
		goto z
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c6
	if c6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	c7 = m.G1
	Fn8765(m, c7+78457, ai, c7+3787)
	a = m.M
	p = ah
	q = 0
k:
	if p == 0 {
		e = q
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c8 {
		e = q
		goto b
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c9
	if c9 != 0 {
		e = q
		goto b
	}
	aZ = p
	a0 = q
S:
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	e = a0
b:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak == 0 {
		goto A
	}
	da = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < da {
		goto A
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = db
	if db != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
A:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		U = e
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dc {
		U = e
		goto h
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dd
	if dd != 0 {
		U = e
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	U = e
	goto h
T:
	a7 = (2 - l2) & 3
	if a7 == 0 {
		av = l2
		goto aM
	}
	at = l2
	au = b + 80 + l2<<2
	a8 = a7
aN:
	ds = *(*int32)(unsafe.Add(a, uint32(au)))
	if ds == 0 {
		T = at
		goto d
	}
	a9 = at + 1
	ba = a8 + -1
	if ba != 0 {
		at = a9
		au = au + 4
		a8 = ba
		goto aN
	}
	av = a9
aM:
	if uint32(l2+1) < 3 {
		goto i
	}
	v = av
	w = b + 80 + av<<2
aO:
	dt = *(*int32)(unsafe.Add(a, uint32(w)))
	if dt == 0 {
		T = v
		goto d
	}
	du = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if du != 0 {
		goto aP
	}
	T = v + 1
	goto d
az:
	dq = m.G1
	dr = Fn8903(m, l3, a2, b+64, b+80, l2, V, dq+78497)
	a = m.M
	if dr < 0 {
		goto f
	}
	goto T
M:
	if l2 != 2 {
		goto aB
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a5 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a5 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < a6 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = a6 + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	goto i
N:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a4 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	dl = m.G1
	dm = Fn8903(m, l3, a2, b+64, b+80, l2, V, dl+78497)
	a = m.M
	if dm < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto T
aA:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a3 + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	goto N
aP:
	dv = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if dv == 0 {
		goto aC
	}
	dw = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if dw == 0 {
		goto aD
	}
	bb = v + 4
	if bb != 2 {
		v = bb
		w = w + 16
		goto aO
	}
	goto i
aU:
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 2
	ax = c + 4
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(dD)+84))
	if 1073741821 < G {
		X = ay
		x = ax
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		X = ay
		x = ax
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	X = ay
	x = ax
	goto s
aE:
	aw = G + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 92
	if G != 1073741823 {
		goto aU
	}
	goto aF
U:
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		goto V
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cS
	if cS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	cT = m.G5
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < cU {
		cW = cT
		goto aV
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = cU + 1
	cW = cV
aV:
	p = cQ
	q = cW
	goto k
B:
	aV = 0
	ah = aV
	s = aV
	t = aT
	ai = aU
	u = aV
	goto v
t:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Y == 0 {
		goto C
	}
	bn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bn {
		goto C
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bo
	if bo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	d2 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d3
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 92
	if K < 1073741824 {
		goto aW
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(x)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+84))
	Z = d5
D:
	if Z&64 == 0 {
		goto E
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 1
aX:
	bq = Fn9066(m, c, b+64, b+88)
	a = m.M
	if bq == -1 {
		aa = c
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto W
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bs
	if bs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	if bq == 0 {
		goto E
	}
	d7 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[357])))
	d8 = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if L != d8 {
		goto aY
	}
	d9 = m.G5
	if A != d9 {
		goto m
	}
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ae == 0 {
		goto F
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bZ {
		goto F
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b0
	if b0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b1 + 1
aZ:
	b2 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[358])))
	aP = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[359])))
	eW = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, eV, aP, eW)
	a = m.M
	if Q == 0 {
		goto a0
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b3 {
		l = Q
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = b3 + 1
	l = Q
X:
	e0 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[360])))
	e1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(e1)+72))
	if b7 == 0 {
		goto a1
	}
	e2 = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, l, b6)
	a = m.M
	n = e2
a2:
	aQ = 2343
	if n != 0 {
		goto a3
	}
	ct = l
	cu = aQ
	cv = 0
a4:
	ah = 0
	s = ct
	t = d
	ai = cu
	u = cv
	goto v
Y:
	if bm != 0 {
		goto a
	}
	goto t
e:
	aT = J
	aU = 2336
	goto B
Z:
	if bj != 0 {
		goto a
	}
	dQ = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[361])))
	dR = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if I != dR {
		goto a5
	}
	dS = m.G5
	if z != dS {
		goto n
	}
	goto a
j:
	g = m.Env.PyObject_RichCompare(m, y, H, int32(2))
	a = m.M
	if g != 0 {
		goto a6
	}
	J = 0
	goto e
aH:
	az = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dH = m.G10
	if az == dH {
		goto j
	}
	dI = m.G26
	if az != dI {
		goto a7
	}
	if y == H {
		goto a
	}
	goto j
a7:
	dJ = m.G27
	if az != dJ {
		goto j
	}
	if y == H {
		goto a
	}
	dK = m.Env.PyUnicode_Equal(m, y, H)
	a = m.M
	bj = base.B2i32(dK != 0)
	goto Z
a6:
	dL = m.G18
	if g == dL {
		goto aa
	}
	dM = m.G17
	if g == dM {
		goto aa
	}
	dN = m.G5
	if g != dN {
		goto a8
	}
aa:
	dO = m.G18
	aA = base.B2i32(g == dO)
a9:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto ab
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	bi = 0
	if aA < bi {
		J = bi
		goto e
	}
	bj = aA
	goto Z
a8:
	dP = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	aA = dP
	goto a9
n:
	aC = 0
	h = m.Env.PyObject_RichCompare(m, z, I, int32(2))
	a = m.M
	if h == aC {
		J = aC
		goto e
	}
	dX = m.G18
	if h == dX {
		goto ac
	}
	dY = m.G17
	if h == dY {
		goto ac
	}
	dZ = m.G5
	if h != dZ {
		goto ba
	}
ac:
	d0 = m.G18
	aD = base.B2i32(h == d0)
bb:
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto ad
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ad:
	if -1 < aD {
		bm = aD
		goto Y
	}
	J = aC
	goto e
a5:
	aB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dT = m.G10
	if aB == dT {
		goto n
	}
	dU = m.G26
	if aB != dU {
		goto bc
	}
	if z == I {
		goto a
	}
	goto n
bc:
	dV = m.G27
	if aB != dV {
		goto n
	}
	if z == I {
		goto a
	}
	dW = m.Env.PyUnicode_Equal(m, z, I)
	a = m.M
	bm = base.B2i32(dW != 0)
	goto Y
ba:
	d1 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aD = d1
	goto bb
aW:
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(d6)+84))
	if K == 1073741823 {
		Z = aE
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		Z = aE
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Z = aE
	goto D
E:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ab == 0 {
		goto G
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bA {
		goto G
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bB
	if bB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ew
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b + 92
	if O < 1073741824 {
		goto bd
	}
	ex = *(*int32)(unsafe.Add(a, uint32(x)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+84))
	ac = ey
H:
	if ac&64 != 0 {
		goto be
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	C = eA
ae:
	if C == 0 {
		goto I
	}
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		goto I
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bL
	if bL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bM
	cQ = bM
	goto U
af:
	if bz != 0 {
		goto c
	}
	goto E
l:
	aT = aa
	aU = 2341
	goto B
ag:
	if bw != 0 {
		goto c
	}
	ej = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[362])))
	ek = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if N != ek {
		goto bf
	}
	el = m.G5
	if B != el {
		goto o
	}
	goto c
m:
	i = m.Env.PyObject_RichCompare(m, A, L, int32(2))
	a = m.M
	if i != 0 {
		goto bg
	}
	aT = 0
	aU = 2341
	goto B
aY:
	aF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ea = m.G10
	if aF == ea {
		goto m
	}
	eb = m.G26
	if aF != eb {
		goto bh
	}
	if A == L {
		goto c
	}
	goto m
bh:
	ec = m.G27
	if aF != ec {
		goto m
	}
	if A == L {
		goto c
	}
	ed = m.Env.PyUnicode_Equal(m, A, L)
	a = m.M
	bw = base.B2i32(ed != 0)
	goto ag
bg:
	ee = m.G18
	if i == ee {
		goto ah
	}
	ef = m.G17
	if i == ef {
		goto ah
	}
	eg = m.G5
	if i != eg {
		goto bi
	}
ah:
	eh = m.G18
	aG = base.B2i32(i == eh)
bj:
	bt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bt {
		goto ai
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	if bu != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ai:
	bv = 0
	if aG < bv {
		aa = bv
		goto l
	}
	bw = aG
	goto ag
bi:
	ei = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	aG = ei
	goto bj
o:
	aI = 0
	j = m.Env.PyObject_RichCompare(m, B, N, int32(2))
	a = m.M
	if j == aI {
		aa = aI
		goto l
	}
	eq = m.G18
	if j == eq {
		goto aj
	}
	er = m.G17
	if j == er {
		goto aj
	}
	es = m.G5
	if j != es {
		goto bk
	}
aj:
	et = m.G18
	aJ = base.B2i32(j == et)
bl:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto ak
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ak:
	if -1 < aJ {
		bz = aJ
		goto af
	}
	aa = aI
	goto l
bf:
	aH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	em = m.G10
	if aH == em {
		goto o
	}
	en = m.G26
	if aH != en {
		goto bm
	}
	if B == N {
		goto c
	}
	goto o
bm:
	eo = m.G27
	if aH != eo {
		goto o
	}
	if B == N {
		goto c
	}
	ep = m.Env.PyUnicode_Equal(m, B, N)
	a = m.M
	bz = base.B2i32(ep != 0)
	goto af
bk:
	eu = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	aJ = eu
	goto bl
bd:
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ez)+84))
	if O == 1073741823 {
		ac = aK
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		ac = aK
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ac = aK
	goto H
p:
	if r == 0 {
		goto J
	}
	bN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bN {
		goto J
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bO
	if bO != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bP {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bP + 1
bn:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	eN = m.G16
	eO = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[363])))
	if bQ == eN {
		goto bo
	}
	eP = m.G35
	if bQ != eP {
		goto bp
	}
bo:
	eQ = Fn8924(m, c, bR)
	a = m.M
	D = eQ
bq:
	bS = 2346
	if D != 0 {
		goto br
	}
	cM = 0
	cN = bS
	cO = d
	goto aL
be:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
bs:
	bD = Fn9066(m, c, b+64, b+88)
	a = m.M
	if bD == -1 {
		aO = c
		goto K
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto al
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	f = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bD == 0 {
		C = f
		goto ae
	}
	eB = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[364])))
	eC = m.G5
	if P != eC {
		goto bt
	}
	eD = m.G5
	if f != eD {
		goto q
	}
	r = f
	goto p
am:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bI != 0 {
		r = bJ
		goto p
	}
	C = bJ
	goto ae
K:
	cK = 2344
	cL = aO
	goto aK
q:
	aM = 0
	k = m.Env.PyObject_RichCompare(m, f, P, int32(2))
	a = m.M
	if k == aM {
		aO = aM
		goto K
	}
	eI = m.G18
	if k == eI {
		goto an
	}
	eJ = m.G17
	if k == eJ {
		goto an
	}
	eK = m.G5
	if k != eK {
		goto bu
	}
an:
	eL = m.G18
	aN = base.B2i32(k == eL)
bv:
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto ao
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ao:
	if -1 < aN {
		bI = aN
		goto am
	}
	aO = aM
	goto K
bt:
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eE = m.G10
	if aL == eE {
		goto q
	}
	eF = m.G26
	if aL != eF {
		goto bw
	}
	if f == P {
		r = f
		goto p
	}
	goto q
bw:
	eG = m.G27
	if aL != eG {
		goto q
	}
	if f == P {
		r = f
		goto p
	}
	eH = m.Env.PyUnicode_Equal(m, f, P)
	a = m.M
	bI = base.B2i32(eH != 0)
	goto am
bu:
	eM = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	aN = eM
	goto bv
bp:
	eR = m.Env.PyObject_GetItem(m, c, bR)
	a = m.M
	D = eR
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	eU = m.Env.PyObject_VectorcallMethod(m, eT, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eU
	bT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bT {
		goto ap
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bU
	if bU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	bV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bV {
		goto aq
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bW
	if bW != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		aY = bS
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bX {
		e = ad
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bY
	if bY != 0 {
		e = ad
		goto b
	}
	aZ = c
	a0 = ad
	goto S
ar:
	cs = 0
	ct = cs
	cu = cr
	cv = cs
	goto a4
as:
	cr = 2343
	goto ar
a0:
	b4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b4 == 0 {
		goto bx
	}
	eX = m.G22
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_GivenExceptionMatches(m, b4, eY)
	a = m.M
	if eZ == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bx:
	b5 = Fn8768(m, aP)
	a = m.M
	if b5 == 0 {
		goto as
	}
	l = b5
	goto X
a1:
	e3 = m.Env.PyObject_GetAttr(m, l, b6)
	a = m.M
	n = e3
	goto a2
a3:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		goto at
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
at:
	e4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	e5 = m.G12
	if e4 == e5 {
		goto by
	}
	R = n
	E = 0
	ce = b + 68
	cf = -2147483648
bz:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	S = Fn8758(m, R, ce, cf)
	a = m.M
	if E == cg {
		goto L
	}
	ch = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ch {
		goto L
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ci
	if ci != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	cj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cj {
		goto au
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ck
	if ck != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
au:
	if S == 0 {
		cr = aQ
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e8 = m.Env.PyObject_VectorcallMethod(m, e7, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e8
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		goto av
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cm
	if cm != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
av:
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cn {
		goto aw
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = co
	if co != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aw:
	af = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if af == 0 {
		aY = aQ
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cp {
		e = af
		goto b
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cq
	if cq == 0 {
		aZ = c
		a0 = af
		goto S
	}
	e = af
	goto b
by:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ca {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ca + 1
bA:
	cb = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cb {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cb + 1
bB:
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		goto ax
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ax:
	R = aR
	E = aS
	ce = b + 64
	cf = 1
	goto bz
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cC = m.G5
	if o == cC {
		cQ = cC
		goto U
	}
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cD {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cD + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	fc = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	cE = 0
	aX = m.Env.PyObject_VectorcallMethod(m, fd, b+64, int32(-2147483646), cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aX
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cF {
		F = aX
		goto ay
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cG
	if cG != 0 {
		F = aX
		goto ay
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(b)+92))
	F = fe
ay:
	if F == 0 {
		cH = 0
		ah = o
		s = cH
		t = cH
		ai = 2340
		u = cE
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cI {
		p = o
		q = F
		goto k
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cJ
	if cJ != 0 {
		p = o
		q = F
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = o
	q = F
	goto k
}
func Fn9773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var eB, b, d, eC, eD, br, eE, eF, eG, eH, bs, aE, eI, bt, eJ, eK int32
	var G, bu, bv, eL, bw, eM, aF, eN, Z, bx, by, eO, eP, eQ, bz, eR int32
	var bA, aG, eS, bB, eT, eU, H, bC, bD, eV, bE, eW, aH, eX, aa, bF int32
	var bG, eY, eZ, e0, bH, e1, bI, aI, e2, bJ, e3, e4, I, bK, bL, e5 int32
	var bM, e6, aJ, e7, ab, bN, bO, e8, e9, fa, bP, fb, bQ, aK, fc, bR int32
	var fd, fe, J, bS, bT, ff, fg, bU, aL, fh, bV, fi, fj, K, bW, bX int32
	var fk, fl, bY, aM, fm, bZ, fn, fo, L, b0, b1, fp, fq, b2, aN, fr int32
	var b3, fs, ft, N, b4, b5, fu, fv, b6, aO, fw, b7, fx, fy, O, b8 int32
	var b9, fz, ca, fA, aP, fB, ac, cb, cc, fC, fD, fE, cd, ce, cf, cg int32
	var o, fF, ch, fG, ci, fH, fI, e, cj, ck, fJ, cl, aQ, fK, cm, fL int32
	var fM, i, fN, cn, aR, fO, co, fP, fQ, h, fR, cp, aS, fS, cq, fT int32
	var fU, j, cr, cs, fV, ct, aT, fW, cu, fX, fY, p, fZ, cv, aU, f0 int32
	var cw, f1, f2, q, f3, f4, aV, aW, cx, cy, cz, cA, cB, cC, s, r int32
	var f5, t, cD, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, aq, cV, cW, cX, cY, cZ, c0, c1, k, f6, c2, aX int32
	var f7, c3, f8, f9, P, Q, ga, gb, aY, aZ, c4, c5, c6, c7, R, c8 int32
	var c9, ad, da, db, dc, dd, de, df, dg, ar, dh, di, a0, a1, a2, as int32
	var a3, a4, a5, a6, dj, dk, l, gc, dl, a7, gd, dm, ge, gf, S, dn int32
	var do, dp, a8, gg, gh, a9, ba, dq, dr, ds, dt, T, du, ae, dv, dw int32
	var dx, dy, dz, dA, dB, dC, at, dD, dE, n, gi, dF, bb, gj, dG, gk int32
	var gl, U, dH, dI, af, gm, gn, bc, bd, dJ, dK, dL, dM, ag, dN, V int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, au, dW, dX, u, v, w, x, y int32
	var z, A, dY, dZ, ah, ai, aj, ak, al, am, av, aw, ax, ay, az, aA int32
	var d0, d1, B, C, D, E, F, d2, d3, d4, d5, d6, d7, d8, d9, c int32
	var gp, ea, eb, gq, f, gr, g, gs, gt, gu, gv, ec, gw, ed, be, ee int32
	var bf, bg, ef, eg, bh, eh, gx, an, ei, bi, bj, ej, gy, ek, bk, W int32
	var gz, gA, gB, aB, bl, el, bm, em, gC, en, bn, eo, gD, ep, ao, bo int32
	var gE, bp, aC, eq, er, aD, es, et, eu, gF, gG, X, ap, ev, ew, gH int32
	var gI, ex, ey, ez, eA, bq, Y int32
	eB = m.G0
	b = eB - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch eC {
	case 0:
		goto au
	case 1:
		goto av
	case 2:
		goto aw
	case 3:
		goto ax
	case 4:
		goto ay
	default:
		Y = 0
	}
c:
	m.G0 = b + 48
	return Y
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9676(m, l0)
	a = m.M
	Y = bq
	goto c
a:
	gp = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if gp == 0 {
		goto az
	}
	ea = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+88))
	if eb != 0 {
		goto aA
	}
	f = 0
aB:
	gr = m.G25
	g = *(*int32)(unsafe.Add(a, uint32(gr)))
	if f == g {
		goto aC
	}
	gs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+84))
	if -1 < gt {
		goto l
	}
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if gu&64 == 0 {
		goto l
	}
	gv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(gv)+84))
	if -1 < ec {
		goto D
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if gw&64 == 0 {
		goto D
	}
	ed = 1
	if f == g {
		an = ed
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if be == 0 {
		goto aD
	}
	ee = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if 1 <= ee {
		goto aE
	}
	ei = 0
aF:
	bp = ei
E:
	if bp == 0 {
		goto b
	}
aC:
	Fn9774(m, ea, b+16, b+44, b+40)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aC == 0 {
		goto m
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eq {
		goto m
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = er
	if er != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
m:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aD == 0 {
		goto n
	}
	es = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < es {
		goto n
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = et
	if et != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
n:
	eu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = eu + 48752
	gF = m.G6
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	X = m.Env.PyObject_CallFunction(m, gG, eu+27635, b)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if X != 0 {
		goto aG
	}
	if ap == 0 {
		goto b
	}
	ev = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ev {
		goto b
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ew
	if ew == 0 {
		ez = ap
		goto F
	}
b:
	eA = m.G1
	Fn9657(m, eA+100421, c, eA+2429)
	a = m.M
az:
	bq = 0
	goto k
i:
	if D == 0 {
		goto o
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d2 {
		goto o
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d3
	if d3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	if E == 0 {
		goto p
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d4 {
		goto p
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d5
	if d5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	if F == 0 {
		goto q
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d6 {
		goto q
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d7
	if d7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	if C == 0 {
		c = B
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d8 {
		c = B
		goto a
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d9
	if d9 != 0 {
		c = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	c = B
	goto a
G:
	d0 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d0 {
		B = av
		C = ax
		D = ay
		E = az
		F = aA
		goto i
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d1
	if d1 != 0 {
		B = av
		C = ax
		D = ay
		E = az
		F = aA
		goto i
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	B = av
	C = ax
	D = ay
	E = az
	F = aA
	goto i
j:
	if ai == 0 {
		B = ah
		C = aj
		D = ak
		E = al
		F = am
		goto i
	}
	av = ah
	aw = ai
	ax = aj
	ay = ak
	az = al
	aA = am
	goto G
e:
	dY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dY {
		ah = v
		ai = w
		aj = x
		ak = y
		al = z
		am = A
		goto j
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dZ
	if dZ != 0 {
		ah = v
		ai = w
		aj = x
		ak = y
		al = z
		am = A
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	ah = v
	ai = w
	aj = x
	ak = y
	al = z
	am = A
	goto j
aH:
	gm = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gn = m.G12
	if gm == gn {
		goto aI
	}
	ag = n
	dN = b + 20
	V = 0
	dO = -2147483647
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	dP = Fn9643(m, ag, dN, dO)
	a = m.M
	if V == 0 {
		goto r
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dQ {
		goto r
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dR
	if dR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
r:
	dS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dS {
		goto H
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dT
	if dT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	dU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dU {
		goto I
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dV
	if dV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
I:
	if dP != 0 {
		goto aK
	}
	c = 738
	goto a
J:
	af = 0
	u = dH
	v = dI
	w = af
	x = af
	y = af
	z = af
	A = af
	goto e
s:
	gi = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[366])))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(gj)+72))
	if dG == 0 {
		goto aL
	}
	gk = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, bb, dF)
	a = m.M
	U = gk
aM:
	if U != 0 {
		goto aH
	}
	dH = n
	dI = 738
	goto J
aN:
	gg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gh = m.G12
	if gg == gh {
		goto aO
	}
	T = 0
	du = b + 20
	ae = l
	dv = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	dw = Fn9643(m, ae, du, dv)
	a = m.M
	if T == 0 {
		goto t
	}
	dx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dx {
		goto t
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dy
	if dy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	dz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dz {
		goto K
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dA
	if dA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
K:
	dB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dB {
		goto L
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dC
	if dC != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
L:
	if dw != 0 {
		goto aQ
	}
	c = 740
	goto a
M:
	a8 = 0
	av = dn
	aw = do
	ax = dp
	ay = a8
	az = a8
	aA = a8
	goto G
u:
	gc = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[367])))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gd)+72))
	if dm == 0 {
		goto aR
	}
	ge = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, a7, dl)
	a = m.M
	S = ge
aS:
	if S != 0 {
		goto aN
	}
	dn = 740
	do = l
	dp = 0
	goto M
N:
	dj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dj {
		goto O
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dk
	if dk != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
O:
	if a0 == 0 {
		ah = a1
		ai = a2
		aj = a3
		ak = a4
		al = a5
		am = a6
		goto j
	}
	u = a0
	v = a1
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	goto e
v:
	f6 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[368])))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f7 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if c3 == 0 {
		goto aT
	}
	f8 = m.T0[c3].(func(*base.Module, int32, int32) int32)(m, aX, c2)
	a = m.M
	P = f8
aU:
	if P != 0 {
		goto aV
	}
	Q = 0
	a0 = Q
	a1 = 742
	a2 = Q
	as = k
	a3 = Q
	a4 = Q
	a5 = Q
	a6 = Q
	goto N
w:
	fF = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[369])))
	fG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(fG)+72))
	if ci == 0 {
		goto aW
	}
	fH = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, o, ch)
	a = m.M
	e = fH
aX:
	if e != 0 {
		goto aY
	}
	dH = o
	dI = 750
	goto J
P:
	ce = m.G5
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < cf {
		bq = ce
		goto k
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = cf + 1
	bq = cg
	goto k
ay:
	if l2 != 0 {
		goto P
	}
	c = 750
	goto a
Q:
	fb = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[370])))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(fc)+72))
	if bR == 0 {
		goto aZ
	}
	fd = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, aK, bQ)
	a = m.M
	J = fd
a0:
	if J != 0 {
		goto a1
	}
	c = 744
	goto a
ax:
	if l2 != 0 {
		goto Q
	}
	c = 742
	goto a
R:
	e1 = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[368])))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if bJ == 0 {
		goto a2
	}
	e3 = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, aI, bI)
	a = m.M
	I = e3
a3:
	if I != 0 {
		goto a4
	}
	c = 741
	goto a
aw:
	if l2 != 0 {
		goto R
	}
	c = 740
	goto a
S:
	eR = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[367])))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if bB == 0 {
		goto a5
	}
	eT = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, aG, bA)
	a = m.M
	H = eT
a6:
	if H != 0 {
		goto a7
	}
	c = 739
	goto a
av:
	if l2 != 0 {
		goto S
	}
	c = 738
	goto a
au:
	eD = m.G5
	if l2 == eD {
		goto a8
	}
	br = 736
	if l2 == 0 {
		c = br
		goto a
	}
	eE = m.G1
	eF = m.G15
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	m.Env.PyErr_SetString(m, eG, eE+36591)
	a = m.M
	c = br
	goto a
a8:
	eH = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[366])))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(eI)+72))
	if bt == 0 {
		goto a9
	}
	eJ = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, aE, bs)
	a = m.M
	G = eJ
ba:
	if G != 0 {
		goto bb
	}
	c = 737
	goto a
a9:
	eK = m.Env.PyObject_GetAttr(m, aE, bs)
	a = m.M
	G = eK
	goto ba
bb:
	bu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bu {
		goto T
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bv
	if bv != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
T:
	eL = m.G5
	if G == eL {
		goto S
	}
	bw = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[371])))
	aF = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[372])))
	eN = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eM, aF, eN)
	a = m.M
	if Z == 0 {
		goto bc
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bx {
		n = Z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bx + 1
	n = Z
	goto s
bc:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto U
	}
	eO = m.G22
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, by, eP)
	a = m.M
	if eQ != 0 {
		goto bd
	}
	c = 738
	goto a
U:
	bz = Fn9660(m, aF)
	a = m.M
	if bz != 0 {
		n = bz
		goto s
	}
	c = 738
	goto a
bd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
a5:
	eU = m.Env.PyObject_GetAttr(m, aG, bA)
	a = m.M
	H = eU
	goto a6
a7:
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto V
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	eV = m.G5
	if H == eV {
		goto R
	}
	bE = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[371])))
	aH = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[373])))
	eX = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, eW, aH, eX)
	a = m.M
	if aa == 0 {
		goto be
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bF {
		l = aa
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bF + 1
	l = aa
	goto u
be:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto W
	}
	eY = m.G22
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_GivenExceptionMatches(m, bG, eZ)
	a = m.M
	if e0 != 0 {
		goto bf
	}
	c = 740
	goto a
W:
	bH = Fn9660(m, aH)
	a = m.M
	if bH != 0 {
		l = bH
		goto u
	}
	c = 740
	goto a
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
a2:
	e4 = m.Env.PyObject_GetAttr(m, aI, bI)
	a = m.M
	I = e4
	goto a3
a4:
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		goto X
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bL
	if bL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
X:
	e5 = m.G5
	if I == e5 {
		goto Q
	}
	bM = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[371])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[374])))
	e7 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, e6, aJ, e7)
	a = m.M
	if ab == 0 {
		goto bg
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bN {
		k = ab
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bN + 1
	k = ab
	goto v
bg:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto Y
	}
	e8 = m.G22
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	fa = m.Env.PyErr_GivenExceptionMatches(m, bO, e9)
	a = m.M
	if fa != 0 {
		goto bh
	}
	c = 742
	goto a
Y:
	bP = Fn9660(m, aJ)
	a = m.M
	if bP != 0 {
		k = bP
		goto v
	}
	c = 742
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aZ:
	fe = m.Env.PyObject_GetAttr(m, aK, bQ)
	a = m.M
	J = fe
	goto a0
a1:
	bS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bS {
		goto Z
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bT
	if bT != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Z:
	ff = m.G5
	if J != ff {
		goto f
	}
	fg = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[375])))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(fh)+72))
	if bV == 0 {
		goto bi
	}
	fi = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, aL, bU)
	a = m.M
	K = fi
bj:
	if K != 0 {
		goto bk
	}
	c = 745
	goto a
f:
	ca = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[371])))
	aP = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[376])))
	fB = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, fA, aP, fB)
	a = m.M
	if ac == 0 {
		goto bl
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cb {
		o = ac
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cb + 1
	o = ac
	goto w
bi:
	fj = m.Env.PyObject_GetAttr(m, aL, bU)
	a = m.M
	K = fj
	goto bj
bk:
	bW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bW {
		goto aa
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bX
	if bX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aa:
	fk = m.G5
	if K != fk {
		goto f
	}
	fl = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[377])))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if bZ == 0 {
		goto bm
	}
	fn = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, aM, bY)
	a = m.M
	L = fn
bn:
	if L != 0 {
		goto bo
	}
	c = 746
	goto a
bm:
	fo = m.Env.PyObject_GetAttr(m, aM, bY)
	a = m.M
	L = fo
	goto bn
bo:
	b0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b0 {
		goto ab
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b1
	if b1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ab:
	fp = m.G5
	if L != fp {
		goto f
	}
	fq = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[378])))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if b3 == 0 {
		goto bp
	}
	fs = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, aN, b2)
	a = m.M
	N = fs
bq:
	if N != 0 {
		goto br
	}
	c = 747
	goto a
bp:
	ft = m.Env.PyObject_GetAttr(m, aN, b2)
	a = m.M
	N = ft
	goto bq
br:
	b4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b4 {
		goto ac
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b5
	if b5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ac:
	fu = m.G5
	if N != fu {
		goto f
	}
	fv = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[379])))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(fw)+72))
	if b7 == 0 {
		goto bs
	}
	fx = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, aO, b6)
	a = m.M
	O = fx
bt:
	if O != 0 {
		goto bu
	}
	c = 748
	goto a
bs:
	fy = m.Env.PyObject_GetAttr(m, aO, b6)
	a = m.M
	O = fy
	goto bt
bu:
	b8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b8 {
		goto ad
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b9
	if b9 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ad:
	fz = m.G5
	if O == fz {
		goto P
	}
	goto f
bl:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto ae
	}
	fC = m.G22
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_GivenExceptionMatches(m, cc, fD)
	a = m.M
	if fE != 0 {
		goto bv
	}
	c = 750
	goto a
ae:
	cd = Fn9660(m, aP)
	a = m.M
	if cd != 0 {
		o = cd
		goto w
	}
	c = 750
	goto a
bv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
aW:
	fI = m.Env.PyObject_GetAttr(m, o, ch)
	a = m.M
	e = fI
	goto aX
aY:
	cj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cj {
		goto af
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ck
	if ck != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	fJ = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[370])))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(fK)+72))
	if cm == 0 {
		goto bw
	}
	fL = m.T0[cm].(func(*base.Module, int32, int32) int32)(m, aQ, cl)
	a = m.M
	i = fL
bx:
	if i != 0 {
		goto by
	}
	dn = 751
	do = e
	dp = 0
	goto M
bw:
	fM = m.Env.PyObject_GetAttr(m, aQ, cl)
	a = m.M
	i = fM
	goto bx
by:
	fN = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[378])))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fO)+72))
	if co == 0 {
		goto bz
	}
	fP = m.T0[co].(func(*base.Module, int32, int32) int32)(m, aR, cn)
	a = m.M
	h = fP
bA:
	if h != 0 {
		goto bB
	}
	cr = 752
	cs = 0
bC:
	cY = cr
	cZ = cs
	c0 = 0
bD:
	c1 = 0
	u = i
	v = cY
	w = e
	x = c1
	y = cZ
	z = c0
	A = c1
	goto e
bz:
	fQ = m.Env.PyObject_GetAttr(m, aR, cn)
	a = m.M
	h = fQ
	goto bA
bE:
	fV = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[375])))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fW)+72))
	if cu == 0 {
		goto bF
	}
	fX = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, aT, ct)
	a = m.M
	p = fX
bG:
	if p != 0 {
		goto bH
	}
	cY = 754
	cZ = h
	c0 = j
	goto bD
bB:
	fR = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[377])))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fS)+72))
	if cq == 0 {
		goto bI
	}
	fT = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, aS, cp)
	a = m.M
	j = fT
bJ:
	if j != 0 {
		goto bE
	}
	cr = 753
	cs = h
	goto bC
bI:
	fU = m.Env.PyObject_GetAttr(m, aS, cp)
	a = m.M
	j = fU
	goto bJ
bF:
	fY = m.Env.PyObject_GetAttr(m, aT, ct)
	a = m.M
	p = fY
	goto bG
bH:
	fZ = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[379])))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(f0)+72))
	if cw == 0 {
		goto bK
	}
	f1 = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, aU, cv)
	a = m.M
	q = f1
bL:
	if q != 0 {
		goto bM
	}
	u = i
	v = 755
	w = e
	x = 0
	y = h
	z = j
	A = p
	goto e
bK:
	f2 = m.Env.PyObject_GetAttr(m, aU, cv)
	a = m.M
	q = f2
	goto bL
bM:
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f4 = m.G12
	if f3 == f4 {
		goto bN
	}
	cB = b + 16 | 4
	cC = -2147483648
	s = e
	r = 0
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	f5 = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[380])))
	if t == 0 {
		goto bP
	}
	cD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cD {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cD + 1
bQ:
	cE = m.Env.PyObject_Vectorcall(m, s, cB, cC, t)
	a = m.M
	if r == 0 {
		goto x
	}
	cF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cF {
		goto x
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cG
	if cG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	cH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cH {
		goto ag
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cI
	if cI != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ag:
	cJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cJ {
		goto ah
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cK
	if cK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cL {
		goto ai
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cM
	if cM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ai:
	cN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cN {
		goto aj
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cO
	if cO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aj:
	cP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cP {
		goto ak
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cQ
	if cQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ak:
	cR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cR {
		goto al
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cS
	if cS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
al:
	cT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cT {
		goto am
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cU
	if cU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
am:
	if cE != 0 {
		goto bR
	}
	c = 750
	goto a
bN:
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cx {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cx + 1
bS:
	cy = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cy {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cy + 1
bT:
	cz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cz {
		goto an
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cA
	if cA != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
an:
	cB = b + 16
	cC = 1
	s = aV
	r = aW
	goto bO
bP:
	cX = 750
	if r == 0 {
		u = i
		v = cX
		w = s
		x = q
		y = h
		z = j
		A = p
		goto e
	}
	a0 = i
	a1 = cX
	a2 = s
	as = r
	a3 = q
	a4 = h
	a5 = j
	a6 = p
	goto N
bR:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aq == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cV {
		goto y
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cW
	if cW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	Y = cE
	goto c
aT:
	f9 = m.Env.PyObject_GetAttr(m, aX, c2)
	a = m.M
	P = f9
	goto aU
aV:
	ga = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gb = m.G12
	if ga == gb {
		goto bU
	}
	R = 0
	c8 = b + 20
	c9 = -2147483647
	ad = k
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	da = Fn9643(m, ad, c8, c9)
	a = m.M
	if R == 0 {
		goto z
	}
	db = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < db {
		goto z
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dc
	if dc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
z:
	dd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dd {
		goto ao
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = de
	if de != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ao:
	df = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < df {
		goto ap
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dg
	if dg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ap:
	if da != 0 {
		goto bW
	}
	c = 742
	goto a
bU:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c4 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c4 + 1
bX:
	c5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < c5 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = c5 + 1
bY:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c6 {
		goto aq
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c7
	if c7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aq:
	R = aZ
	c8 = b + 16
	c9 = 2
	ad = aY
	goto bV
bW:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ar == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dh {
		goto A
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = di
	if di != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	Y = da
	goto c
aR:
	gf = m.Env.PyObject_GetAttr(m, a7, dl)
	a = m.M
	S = gf
	goto aS
aO:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dq {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dq + 1
bZ:
	dr = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dr {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = dr + 1
b0:
	ds = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ds {
		goto ar
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dt
	if dt != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	T = ba
	du = b + 16
	ae = a9
	dv = 2
	goto aP
aQ:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if at == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dD {
		goto B
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dE
	if dE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	Y = dw
	goto c
aL:
	gl = m.Env.PyObject_GetAttr(m, bb, dF)
	a = m.M
	U = gl
	goto aM
aI:
	bc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < dJ {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = dJ + 1
b1:
	dK = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < dK {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = dK + 1
b2:
	dL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dL {
		goto as
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dM
	if dM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
as:
	ag = bc
	dN = b + 16
	V = bd
	dO = 2
	goto aJ
aK:
	au = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if au == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dW {
		goto C
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dX
	if dX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Y = dP
	goto c
aA:
	gq = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	f = gq
	goto aB
l:
	gE = m.Env.PyErr_GivenExceptionMatches(m, f, g)
	a = m.M
	bp = gE
	goto E
D:
	if ec&67108864 == 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 1 <= bi {
		goto b3
	}
	bo = 0
at:
	bp = bo
	goto E
d:
	ei = an
	goto aF
aD:
	bh = f
b4:
	if bh == 0 {
		goto b5
	}
	eh = *(*int32)(unsafe.Add(a, uint32(bh)+128))
	if eh != g {
		bh = eh
		goto b4
	}
	an = ed
	goto d
aE:
	bf = be + 16
	bg = ee + -1
b6:
	ef = *(*int32)(unsafe.Add(a, uint32(bf)))
	eg = base.B2i32(ef == g)
	if ef == g {
		an = eg
		goto d
	}
	if bg != 0 {
		bf = bf + 4
		bg = bg + -1
		goto b6
	}
	an = eg
	goto d
b5:
	gx = m.G24
	an = base.B2i32(g == gx)
	goto d
b3:
	bj = g + 16
	ej = bi
b7:
	gy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if f == gy {
		goto b8
	}
	ek = ej + -1
	if ek != 0 {
		bj = bj + 4
		ej = ek
		goto b7
	}
	bk = 0
b9:
	W = *(*int32)(unsafe.Add(a, uint32(g+16+bk<<2)))
	gz = *(*int32)(unsafe.Add(a, uint32(W)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+84))
	if -1 < gA {
		goto g
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(W)+87)))
	if gB&64 == 0 {
		goto g
	}
	aB = 1
	if f == W {
		ao = aB
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)+172))
	if bl == 0 {
		goto ca
	}
	el = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if el < 1 {
		goto g
	}
	bm = bl + 16
	em = el
cb:
	gC = *(*int32)(unsafe.Add(a, uint32(bm)))
	if gC == W {
		ao = aB
		goto h
	}
	en = em + -1
	if en == 0 {
		goto g
	}
	bm = bm + 4
	em = en
	goto cb
b8:
	bo = 1
	goto at
h:
	bo = ao
	goto at
cc:
	ao = 0
	goto h
g:
	ep = bk + 1
	if ep != bi {
		bk = ep
		goto b9
	}
	goto cc
ca:
	bn = f
cd:
	if bn == 0 {
		goto ce
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bn)+128))
	if eo != W {
		bn = eo
		goto cd
	}
	ao = aB
	goto h
ce:
	gD = m.G24
	if W == gD {
		ao = aB
		goto h
	}
	goto g
F:
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
	goto b
aG:
	m.Env.PyException_SetCause(m, X, ap)
	a = m.M
	gH = m.G6
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	m.Env.PyErr_SetObject(m, gI, X)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ex {
		goto b
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ey
	if ey != 0 {
		goto b
	}
	ez = X
	goto F
}
