//go:build !arm64 && !amd64

package p62

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p61"
	"unsafe"
)

func Fn233(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+676000)
	return b
}
func Fn709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e0, b, bn, e1, aJ, b2, bo, b3, bp, b4, bq, b5, br, b6, bs, e2 int32
	var e3, bt, b7, bu, b8, bv, b9, bw, ca, aK, e4, e5, e6, bx, e7, e8 int32
	var cb, cc, by, cd, bz, e9, ce, cf, bA, O, P, fa, fb, fc, fd, cg int32
	var ch, c, e, ci, bB, fe, ff, d, cj, ck, cl, fg, fh, cm, cn, aL int32
	var co, fi, bC, aM, cp, fj, bD, aN, cq, fk, cr, bE, cs, ct, ah, fl int32
	var fm, fn, fo, cu, cv, fp, fq, fr, aO, cw, aP, cx, aQ, cy, bF, cz int32
	var bG, cA, cB, cC, cD, ai, aj, ak, al, cE, cF, f, cG, cH, fs, ft int32
	var am, Q, bH, fu, cI, x, fv, R, fw, an, cJ, fx, fy, s, cK, cL int32
	var cM, cN, cO, cP, cQ, g, j, k, l, cR, fz, fA, fB, fC, cS, cT int32
	var S, cU, bI, cV, cW, cX, bJ, q, cY, fD, fE, cZ, fF, fG, fH, t int32
	var y, c0, fI, fJ, c1, fK, fL, fM, h, c2, fN, fO, c3, fP, fQ, fR int32
	var i, c4, c5, c6, fS, fT, c7, fU, fV, fW, n, c8, fX, fY, c9, fZ int32
	var f0, f1, r, da, f2, f3, db, f4, f5, f6, u, dc, f7, f8, dd, f9 int32
	var ga, gb, z, gc, gd, bK, bL, de, df, dg, dh, di, T, dj, A, ge int32
	var B, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, o, dI, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, aR, aS, aT, aU, ea, eb, gf, gg, gh, gi int32
	var gj, p, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var ec, ed, U, V, v, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ee, ef, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, eg int32
	var eh, aD, C, D, E, a8, F, G, H, aE, aF, aG, I, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, b1, a9, ba, bb int32
	var bc, bd, ex, ey, J, K, L, N, ez, eA, eB, eC, eD, eE, eF, eG int32
	var eH, w, be, eI, eJ, bf, eK, eL, bg, eM, eN, bh, eO, eP, aH, bi int32
	var gk, gl, gm, bj, eQ, eR, bk, eS, eT, bl, eU, eV, bm, eW, eX, eY int32
	var aI int32
	var eZ, gn, gp int64
	_, _, _, _, _ = e6, fo, fr, gj, gm
	e0 = m.G0
	b = e0 - 176
	m.G0 = b
	eZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = eZ
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eZ
	bn = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e1
	gn = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(bn)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gp
	if l3 == 0 {
		goto F
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto b
	}
	if aJ == 0 {
		goto F
	}
	b2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto I
	case 4:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aK + 42773
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK + 21920
	e4 = m.G12
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = m.Env.PyErr_Format(m, e5, aK+104287, b+48)
	a = m.M
c:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bk == 0 {
		goto l
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eS {
		goto l
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eT
	if eT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
l:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bl == 0 {
		goto m
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eU {
		goto m
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eV
	if eV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
m:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bm == 0 {
		goto n
	}
	eW = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eW {
		goto n
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eX
	if eX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
n:
	eY = m.G1
	Fn543(m, eY+42745, 288, eY+1637)
	a = m.M
	aI = 0
d:
	m.G0 = b + 176
	return aI
b:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bj == 0 {
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eQ {
		goto c
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = eR
	if eR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi + 42773
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bi + 21920
	gk = m.G12
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	gm = m.Env.PyErr_Format(m, gl, bi+104287, b+80)
	a = m.M
	goto b
aj:
	aH = P + 2
	goto a
ak:
	aH = P + 3
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ci + 1
al:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e
	d = m.Env.PyObject_VectorcallMethod(m, ff, b+128, int32(-2147483646), int32(0))
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cj {
		goto J
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ck
	if ck != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
J:
	if d == 0 {
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fg = m.G31
	if cl == fg {
		goto am
	}
	fh = m.G32
	if cl != fh {
		goto an
	}
	cm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cm != 4 {
		ah = cm
		goto K
	}
	cn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < co {
		bC = cn
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = co + 1
	fi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = fi
ao:
	aM = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cp {
		bD = bC
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cp + 1
	fj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = fj
ap:
	aN = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cq {
		cr = bD
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cq + 1
	fk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cr = fk
aq:
	bE = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(bE)))
	if cs <= 1073741823 {
		bG = bE
		cA = cs
		cB = aL
		cC = aM
		cD = aN
		goto L
	}
	ai = bE
	aj = aL
	ak = aM
	al = aN
M:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		g = ai
		j = aj
		k = ak
		l = al
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF == 0 {
		cM = ai
		cN = d
		cO = aj
		cP = ak
		cQ = al
		goto N
	}
	g = ai
	j = aj
	k = ak
	l = al
g:
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cR {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cR + 1
ar:
	fz = m.G9
	if g == fz {
		goto O
	}
	fA = m.G10
	if g == fA {
		goto O
	}
	fB = m.G5
	if g != fB {
		goto as
	}
O:
	fC = m.G9
	cU = base.B2i32(g == fC)
at:
	if cU == 0 {
		goto au
	}
	bI = m.G5
	cV = *(*int32)(unsafe.Add(a, uint32(bI)))
	if cV < 1073741824 {
		cX = cV
		bJ = bI
		goto P
	}
	q = bI
Q:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fD = m.G11
	fE = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[4])))
	if cY == fD {
		goto av
	}
	fF = m.G33
	if cY != fF {
		goto aw
	}
av:
	fG = Fn710(m, c, cZ)
	a = m.M
	t = fG
ax:
	if t != 0 {
		goto ay
	}
	y = 0
	U = k
	V = e
	v = q
	W = y
	X = y
	Y = y
	Z = 298
	aa = y
	ab = y
	ac = y
	ad = g
	ae = l
	af = j
	ag = y
h:
	if v == 0 {
		goto o
	}
	ee = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ee {
		goto o
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ef
	if ef != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	if V == 0 {
		aD = U
		C = W
		D = X
		E = Y
		a8 = Z
		F = aa
		G = ab
		H = ac
		aE = ad
		aF = ae
		aG = af
		I = ag
		goto p
	}
	aV = U
	aW = V
	aX = W
	aY = X
	aZ = Y
	a0 = Z
	a1 = aa
	a2 = ab
	a3 = ac
	a4 = ad
	a5 = ae
	a6 = af
	a7 = ag
az:
	eg = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eg {
		aD = aV
		C = aX
		D = aY
		E = aZ
		a8 = a0
		F = a1
		G = a2
		H = a3
		aE = a4
		aF = a5
		aG = a6
		I = a7
		goto p
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eh
	if eh != 0 {
		aD = aV
		C = aX
		D = aY
		E = aZ
		a8 = a0
		F = a1
		G = a2
		H = a3
		aE = a4
		aF = a5
		aG = a6
		I = a7
		goto p
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	aD = aV
	C = aX
	D = aY
	E = aZ
	a8 = a0
	F = a1
	G = a2
	H = a3
	aE = a4
	aF = a5
	aG = a6
	I = a7
p:
	if I == 0 {
		goto q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ei {
		goto q
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ej
	if ej != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	if C == 0 {
		goto r
	}
	ek = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ek {
		goto r
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = el
	if el != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	if D == 0 {
		goto s
	}
	em = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < em {
		goto s
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = en
	if en != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	if E == 0 {
		goto t
	}
	eo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eo {
		goto t
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ep
	if ep != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	if F == 0 {
		goto u
	}
	eq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eq {
		goto u
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = er
	if er != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
u:
	if G == 0 {
		goto v
	}
	es = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < es {
		goto v
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = et
	if et != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
v:
	if H == 0 {
		goto w
	}
	eu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eu {
		goto w
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ev
	if ev != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	ew = m.G1
	Fn543(m, ew+42745, a8, ew+1637)
	a = m.M
	b1 = 0
	if aG == b1 {
		J = aD
		K = b1
		L = aE
		N = aF
		goto x
	}
	a9 = aD
	ba = b1
	bb = aE
	bc = aF
	bd = aG
aA:
	ex = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ex {
		J = a9
		K = ba
		L = bb
		N = bc
		goto x
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ey
	if ey != 0 {
		J = a9
		K = ba
		L = bb
		N = bc
		goto x
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	J = a9
	K = ba
	L = bb
	N = bc
x:
	if J == 0 {
		goto y
	}
	ez = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ez {
		goto y
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eA
	if eA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	if N == 0 {
		goto z
	}
	eB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eB {
		goto z
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eC
	if eC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
z:
	if L == 0 {
		w = K
		goto i
	}
	eD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eD {
		w = K
		goto i
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eE
	if eE != 0 {
		w = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	w = K
i:
	be = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if be == 0 {
		goto A
	}
	eI = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eI {
		goto A
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = eJ
	if eJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
A:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bf == 0 {
		goto B
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eK {
		goto B
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eL
	if eL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
B:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bg == 0 {
		goto C
	}
	eM = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < eM {
		goto C
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = eN
	if eN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
C:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bh == 0 {
		aI = w
		goto d
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eO {
		aI = w
		goto d
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eP
	if eP != 0 {
		aI = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aI = w
	goto d
R:
	cb = 0
	cc = (cb - l2) & 3
	if cc == cb {
		bA = l2
		goto aB
	}
	by = b + 112 + l2<<2
	cd = cc
	bz = l2
aC:
	e9 = *(*int32)(unsafe.Add(a, uint32(by)))
	if e9 == 0 {
		aH = bz
		goto a
	}
	ce = bz + 1
	cf = cd + -1
	if cf != 0 {
		by = by + 4
		cd = cf
		bz = ce
		goto aC
	}
	bA = ce
aB:
	if uint32(l2+-1) < 3 {
		goto e
	}
	O = b + 112 + bA<<2
	P = bA
aD:
	fa = *(*int32)(unsafe.Add(a, uint32(O)))
	if fa == 0 {
		aH = P
		goto a
	}
	fb = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if fb != 0 {
		goto aE
	}
	aH = P + 1
	goto a
ag:
	bx = 0
	e7 = m.G1
	e8 = Fn672(m, l3, b2, b+128, bx, b+112, l2, aJ, e7+42773, bx)
	a = m.M
	if e8 < bx {
		goto b
	}
	goto R
F:
	if l2 != 4 {
		goto ai
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < b7 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = b7 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < b8 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = b8 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < b9 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = b9 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ca {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ca + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bw
	goto e
G:
	br = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < b6 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = b6 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = br
	bs = 0
	e2 = m.G1
	e3 = Fn672(m, l3, b2, b+128, bs, b+112, l2, aJ, e2+42773, bs)
	a = m.M
	if e3 < bs {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto R
H:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < b5 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = b5 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bq
	goto G
I:
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < b4 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = b4 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	goto H
ah:
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < b3 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = b3 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bo
	goto I
aE:
	fc = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if fc == 0 {
		goto aj
	}
	fd = *(*int32)(unsafe.Add(a, uint32(O+12)))
	if fd == 0 {
		goto ak
	}
	cg = 4
	ch = P + cg
	if ch != cg {
		O = O + 16
		P = ch
		goto aD
	}
	goto e
f:
	eH = m.G1
	Fn543(m, eH+42745, 294, eH+1637)
	a = m.M
	w = 0
	goto i
j:
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		goto f
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eG
	if eG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto f
D:
	ec = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ec {
		U = ao
		V = ap
		v = aq
		W = ar
		X = as
		Y = at
		Z = au
		aa = av
		ab = aw
		ac = ax
		ad = ay
		ae = az
		af = aA
		ag = aB
		goto h
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ed
	if ed != 0 {
		U = ao
		V = ap
		v = aq
		W = ar
		X = as
		Y = at
		Z = au
		aa = av
		ab = aw
		ac = ax
		ad = ay
		ae = az
		af = aA
		ag = aB
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	U = ao
	V = ap
	v = aq
	W = ar
	X = as
	Y = at
	Z = au
	aa = av
	ab = aw
	ac = ax
	ad = ay
	ae = az
	af = aA
	ag = aB
	goto h
S:
	if b0 == 0 {
		U = bM
		V = bN
		v = bO
		W = bP
		X = bQ
		Y = bR
		Z = bS
		aa = bT
		ab = bU
		ac = bV
		ad = bW
		ae = bX
		af = bY
		ag = bZ
		goto h
	}
	ao = bM
	ap = bN
	aq = bO
	ar = bP
	as = bQ
	at = bR
	au = bS
	av = bT
	aw = bU
	ax = bV
	ay = bW
	az = bX
	aA = bY
	aB = bZ
	aC = b0
	goto D
k:
	ea = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ea {
		goto T
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eb
	if eb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
T:
	gf = Fn690(m)
	a = m.M
	if gf != 0 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aT
	gg = m.G1
	gh = m.G22
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	gj = m.Env.PyErr_Format(m, gi, gg+45284, b+32)
	a = m.M
aN:
	p = 0
	bM = p
	bN = aS
	bO = aU
	bP = p
	bQ = p
	bR = p
	bS = 294
	bT = p
	bU = p
	bV = p
	bW = p
	bX = p
	bY = p
	bZ = 0
	b0 = Q
	goto S
N:
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	g = cM
	j = cO
	k = cP
	l = cQ
	goto g
an:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f == 0 {
		goto j
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cG {
		goto U
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(f)+4))
	am = *(*int32)(unsafe.Add(a, uint32(ft)+112))
	Q = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if Q != 0 {
		goto aO
	}
	bH = 0
	aR = bH
	aS = bH
	aT = fs + 21920
	aU = bH
	goto k
L:
	*(*int32)(unsafe.Add(a, uint32(bG))) = cA + 1
	ai = bG
	aj = cB
	ak = cC
	al = cD
	goto M
aP:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cw {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cw + 1
aQ:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < cx {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = cx + 1
aR:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cy {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cy + 1
aS:
	bF = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741824 <= cz {
		ai = bF
		aj = aO
		ak = aP
		al = aQ
		goto M
	}
	bG = bF
	cA = cz
	cB = aO
	cC = aP
	cD = aQ
	goto L
K:
	if ah < 5 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	fl = m.G1
	fm = m.G22
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = m.Env.PyErr_Format(m, fn, fl+104371, b)
	a = m.M
	goto j
am:
	ct = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ct == 4 {
		goto aP
	}
	ah = ct
	goto K
aT:
	if ah < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ah
	cu = m.G1
	if ah == 1 {
		goto aU
	}
	cv = 21920
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cu + cv
	fp = m.G22
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = m.Env.PyErr_Format(m, fq, cu+45284, b+16)
	a = m.M
	goto j
aU:
	cv = 104833
	goto aV
aO:
	fu = m.G1
	cI = 0
	x = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if x == 0 {
		aR = 1
		aS = cI
		aT = fu + 104833
		aU = 0
		goto k
	}
	fv = m.G1
	R = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if R == 0 {
		aR = 2
		aS = cI
		aT = fv + 21920
		aU = x
		goto k
	}
	fw = m.G1
	an = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if an == 0 {
		aR = 3
		aS = R
		aT = fw + 21920
		aU = x
		goto k
	}
	cJ = 0
	fx = m.T0[am].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	fy = Fn693(m, fx, 4)
	a = m.M
	if !(cJ <= fy) {
		s = 0
		ao = s
		ap = R
		aq = x
		ar = f
		as = cJ
		at = s
		au = 294
		av = s
		aw = s
		ax = s
		ay = s
		az = s
		aA = s
		aB = an
		aC = Q
		goto D
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cK {
		g = an
		j = Q
		k = x
		l = R
		goto g
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cL
	if cL != 0 {
		g = an
		j = Q
		k = x
		l = R
		goto g
	}
	cM = an
	cN = f
	cO = Q
	cP = x
	cQ = R
	goto N
as:
	cS = 0
	cT = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if cS <= cT {
		cU = cT
		goto at
	}
	S = 0
	aV = k
	aW = e
	aX = cS
	aY = S
	aZ = S
	a0 = 297
	a1 = S
	a2 = S
	a3 = S
	a4 = g
	a5 = l
	a6 = j
	a7 = S
	goto az
P:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cX + 1
	q = bJ
	goto Q
au:
	cW = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cW {
		q = bB
		goto Q
	}
	cX = cW
	bJ = bB
	goto P
aw:
	fH = m.Env.PyObject_GetItem(m, c, cZ)
	a = m.M
	t = fH
	goto ax
ay:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fI = m.G11
	fJ = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[5])))
	if c0 == fI {
		goto aW
	}
	fK = m.G33
	if c0 != fK {
		goto aX
	}
aW:
	fL = Fn710(m, c, c1)
	a = m.M
	h = fL
aY:
	if h != 0 {
		goto aZ
	}
	c4 = 0
	c5 = 299
a0:
	dS = c4
	dT = 0
	dU = c5
a1:
	dV = dS
	dW = dT
	dX = 0
	dY = dU
a2:
	dZ = dV
	d0 = dW
	d1 = dX
	d2 = dY
	d3 = 0
a3:
	d4 = dZ
	d5 = d0
	d6 = d1
	d7 = d2
	d8 = d3
	d9 = 0
a4:
	ao = k
	ap = e
	aq = q
	ar = d4
	as = d5
	at = d6
	au = d7
	av = d8
	aw = d9
	ax = 0
	ay = g
	az = l
	aA = j
	aB = 0
	aC = t
	goto D
aX:
	fM = m.Env.PyObject_GetItem(m, c, c1)
	a = m.M
	h = fM
	goto aY
a5:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = m.G11
	fT = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[6])))
	if c6 == fS {
		goto a6
	}
	fU = m.G33
	if c6 != fU {
		goto a7
	}
a6:
	fV = Fn710(m, c, c7)
	a = m.M
	n = fV
a8:
	if n != 0 {
		goto a9
	}
	dS = h
	dT = i
	dU = 304
	goto a1
aZ:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fN = m.G11
	fO = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[7])))
	if c2 == fN {
		goto ba
	}
	fP = m.G33
	if c2 != fP {
		goto bb
	}
ba:
	fQ = Fn710(m, c, c3)
	a = m.M
	i = fQ
bc:
	if i != 0 {
		goto a5
	}
	c4 = h
	c5 = 300
	goto a0
bb:
	fR = m.Env.PyObject_GetItem(m, c, c3)
	a = m.M
	i = fR
	goto bc
a7:
	fW = m.Env.PyObject_GetItem(m, c, c7)
	a = m.M
	n = fW
	goto a8
a9:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fX = m.G11
	fY = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[8])))
	if c8 == fX {
		goto bd
	}
	fZ = m.G33
	if c8 != fZ {
		goto be
	}
bd:
	f0 = Fn710(m, c, c9)
	a = m.M
	r = f0
bf:
	if r != 0 {
		goto bg
	}
	dV = h
	dW = i
	dX = n
	dY = 305
	goto a2
be:
	f1 = m.Env.PyObject_GetItem(m, c, c9)
	a = m.M
	r = f1
	goto bf
bg:
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f2 = m.G11
	f3 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[9])))
	if da == f2 {
		goto bh
	}
	f4 = m.G33
	if da != f4 {
		goto bi
	}
bh:
	f5 = Fn710(m, c, db)
	a = m.M
	u = f5
bj:
	if u != 0 {
		goto bk
	}
	dZ = h
	d0 = i
	d1 = n
	d2 = 306
	d3 = r
	goto a3
bi:
	f6 = m.Env.PyObject_GetItem(m, c, db)
	a = m.M
	u = f6
	goto bj
bk:
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f7 = m.G11
	f8 = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[10])))
	if dc == f7 {
		goto bl
	}
	f9 = m.G33
	if dc != f9 {
		goto bm
	}
bl:
	ga = Fn710(m, c, dd)
	a = m.M
	z = ga
bn:
	if z != 0 {
		goto bo
	}
	d4 = h
	d5 = i
	d6 = n
	d7 = 307
	d8 = r
	d9 = u
	goto a4
bm:
	gb = m.Env.PyObject_GetItem(m, c, dd)
	a = m.M
	z = gb
	goto bn
bo:
	gc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gd = m.G21
	if gc == gd {
		goto bp
	}
	di = b + 128 | 4
	T = e
	dj = -2147483647
	A = 0
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = A
	ge = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[11])))
	if B != 0 {
		goto br
	}
	dI = T
	dJ = q
	dK = h
	dL = i
	dM = n
	dN = r
	dO = u
	dP = z
	dQ = A
	dR = t
bs:
	bM = k
	bN = dI
	bO = dJ
	bP = dK
	bQ = dL
	bR = dM
	bS = 296
	bT = dN
	bU = dO
	bV = dP
	bW = g
	bX = l
	bY = j
	bZ = dQ
	b0 = dR
	goto S
bp:
	bK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+12))
	de = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < de {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = de + 1
bt:
	df = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < df {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = df + 1
bu:
	dg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dg {
		goto V
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dh
	if dh != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
V:
	di = b + 128
	T = bK
	dj = 2
	A = bL
	goto bq
bv:
	a9 = k
	ba = dl
	bb = g
	bc = l
	bd = j
	goto aA
br:
	dk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dk {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dk + 1
bw:
	dl = m.Env.PyObject_Vectorcall(m, T, di, dj, B)
	a = m.M
	if A == 0 {
		goto E
	}
	dm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dm {
		goto E
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dn
	if dn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	do = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < do {
		goto W
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dp
	if dp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	dq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dq {
		goto X
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dr
	if dr != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
X:
	ds = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ds {
		goto Y
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dt
	if dt != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	du = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < du {
		goto Z
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dv
	if dv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Z:
	dw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dw {
		goto aa
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dx
	if dx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aa:
	dy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dy {
		goto ab
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dz
	if dz != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ab:
	dA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dA {
		goto ac
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dB
	if dB != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ac:
	dC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dC {
		goto ad
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dD
	if dD != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	dE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dE {
		goto ae
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dF
	if dF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ae:
	dG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dG {
		goto af
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dH
	if dH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
af:
	if dl != 0 {
		goto bv
	}
	o = 0
	dI = o
	dJ = o
	dK = o
	dL = o
	dM = o
	dN = o
	dO = o
	dP = o
	dQ = o
	dR = o
	goto bs
}
func Fn4161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ij, b, dZ, ik, cL, cM, d0, cN, d1, il, im, d2, in, d3, io, d4 int32
	var cO, ip, bX, iq, ir, is, bY, d5, d6, bZ, d7, cP, cQ, d8, it, d9 int32
	var iu, ea, e, F, eb, iv, iw, cR, ec, ix, iy, b0, iz, ed, ee, ef int32
	var a2, iA, eg, eh, ei, iB, iC, iD, b1, ej, ek, el, iE, iF, em, iG int32
	var cS, en, iH, iI, b2, eo, ep, eq, iJ, cT, iK, a9, er, es, iL, iM int32
	var iN, et, G, iO, eu, iP, ev, iQ, iR, C, H, ew, ex, ey, iS, iT int32
	var b3, iU, iV, iW, iX, iY, iZ, U, V, i0, i1, cU, cV, ez, eA, eB int32
	var eC, a3, ba, eD, eE, eF, D, eG, eH, eI, eJ, eK, eL, eM, i2, i3 int32
	var b4, i4, i5, i6, i7, i8, i9, Y, A, eN, eO, eP, eQ, cW, cX, d int32
	var ja, eR, jb, eS, jc, jd, Z, cY, W, eT, eU, c, eV, eW, aa, je int32
	var cZ, ab, jf, eX, c0, eY, c1, eZ, jg, ac, t, u, jh, e0, ji, e1 int32
	var jj, jk, n, e2, bb, jl, jm, g, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, fc, fd, fe, jn, ff, jo, fg, jp, fh, c2, fi, fj, fk, bc, jq int32
	var ad, X, jr, fl, js, jt, ju, jv, jw, c3, fm, fn, c4, jx, fo, c5 int32
	var fp, jy, jz, c6, jA, b5, fq, b6, fr, fs, ft, fu, b7, fv, fw, fx int32
	var fy, fz, fA, fB, fC, b8, fD, fE, fF, fG, fH, fI, fJ, fK, x, jB int32
	var h, fL, fM, jC, jD, fN, fO, fP, b9, jE, fQ, bd, c7, i, ca, cb int32
	var E, v, w, s, j, jF, jG, fR, jH, c8, fS, c9, fT, da, fU, db int32
	var fV, fW, jI, jJ, jK, fX, fY, fZ, o, be, f0, jL, jM, f1, f2, cc int32
	var f3, jN, f4, dc, f5, f6, bf, jO, jP, jQ, jR, dd, f7, f8, f9, jS int32
	var jT, jU, cd, ga, de, gb, gc, gd, df, bg, bh, ge, gf, y, gg, gh int32
	var jV, dg, ae, bi, gi, jW, jX, gj, gk, gl, gm, gn, l, k, gp, gq int32
	var gr, gs, gt, jY, jZ, f, gu, gv, dh, gw, gx, j0, j1, j2, j3, gy int32
	var gz, gA, j4, di, j5, bj, gB, gC, j6, j7, j8, gD, af, gE, p, gF int32
	var gG, gH, j9, ka, kb, kc, gI, gJ, gK, ag, gL, gM, kd, dj, ke, bk int32
	var gN, gO, gP, kf, kg, kh, dk, ki, a4, ah, dl, r, gQ, kj, dm, kk int32
	var bl, gR, gS, kl, km, kn, gT, ai, q, gU, gV, ko, kp, kq, kr, gW int32
	var gX, aj, gY, gZ, ks, dn, kt, bm, g0, g1, g2, ku, kv, kw, do, kx int32
	var a5, ak, dp, z, al, g3, g4, g5, g6, g7, g8, ky, g9, kz, ha, kA int32
	var kB, am, hb, dq, hc, hd, B, he, hf, hg, ce, hh, kC, kD, hi, hj int32
	var dr, ds, hk, hl, hm, hn, ho, dt, hp, hq, hr, kE, hs, ht, kF, kG int32
	var kH, hu, hv, hw, hx, hy, hz, du, dv, hA, dw, dx, dy, dz, dA, bn int32
	var cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, a6, hB, hC int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, hD, hE, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, an, ao, ap, aq, ar, as, at, au int32
	var av, aw, ax, ay, hF, hG, I, J, K, L, N, O, P, Q, R, S int32
	var T, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, hH, hI, aK, aL int32
	var aM, aN, aO, aP, aQ, aR, aS, aT, aU, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, hR, hS, hT, hU, hV, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var bA, bB, bC, bD, bE, bF, bG, cF, bH, bI, hW, dY, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, hX, hY, aV, aW, cG, cH, aX, aY, aZ, cI int32
	var a0, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, a7, a8, ib int32
	var bT, a1, bU, ic, id, cJ, ie, ig, cK, ih, ii, bV, bW int32
	var kI int64
	var kJ, kK, kL, kM float64
	_, _, _, _, _, _ = is, iA, iD, jR, jU, kH
	ij = m.G0
	b = ij - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	dZ = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ik
	kI = *(*int64)(unsafe.Add(a, uint32(dZ)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kI
	if l3 == 0 {
		goto ab
	}
	cL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cL < 0 {
		goto x
	}
	if cL == 0 {
		goto ab
	}
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto a3
	default:
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 10891
	iA = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto a5
	}
	eg = a2 + 5130
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eg
	if l2 < 1 {
		goto a7
	}
	eh = 2
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eh
	if l2 < 1 {
		goto a9
	}
	ei = a2 + 21920
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ei
	iB = m.G12
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	iD = m.Env.PyErr_Format(m, iC, a2+104287, b)
	a = m.M
i:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if b1 == 0 {
		goto y
	}
	ej = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ej {
		goto y
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ek
	if ek != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
y:
	el = m.G1
	Fn4053(m, el+10770, 435, el+1180)
	a = m.M
	bV = 0
	bW = b
j:
	m.G0 = bW + 128
	return bV
ae:
	if bU == 0 {
		goto z
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ic {
		goto z
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = id
	if id != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
z:
	cJ = *(*int32)(unsafe.Add(a, uint32(a1)+104))
	if cJ == 0 {
		goto A
	}
	ie = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < ie {
		goto A
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ig
	if ig != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
A:
	cK = *(*int32)(unsafe.Add(a, uint32(a1)+108))
	if cK == 0 {
		bV = bT
		bW = a1
		goto j
	}
	ih = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ih {
		bV = bT
		bW = a1
		goto j
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = ii
	if ii != 0 {
		bV = bT
		bW = a1
		goto j
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	bV = bT
	bW = a1
	goto j
e:
	ib = m.G1
	Fn4053(m, ib+10770, a7, ib+1180)
	a = m.M
	bT = 0
	a1 = b
	bU = a8
	goto ae
k:
	if a0 == 0 {
		goto B
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hZ {
		goto B
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = h0
	if h0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
B:
	if aV == 0 {
		goto C
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < h1 {
		goto C
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = h2
	if h2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
C:
	if aW == 0 {
		goto D
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < h3 {
		goto D
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = h4
	if h4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
D:
	if aX == 0 {
		goto E
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < h5 {
		goto E
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = h6
	if h6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
E:
	if aY == 0 {
		goto F
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < h7 {
		goto F
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = h8
	if h8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
F:
	if aZ == 0 {
		goto G
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < h9 {
		goto G
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ia
	if ia != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
G:
	bT = cG
	a1 = cH
	bU = cI
	goto ae
H:
	hX = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hX {
		aV = bJ
		aW = bK
		cG = bL
		cH = bM
		aX = bN
		aY = bO
		aZ = bP
		cI = bQ
		a0 = bS
		goto k
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hY
	if hY != 0 {
		aV = bJ
		aW = bK
		cG = bL
		cH = bM
		aX = bN
		aY = bO
		aZ = bP
		cI = bQ
		a0 = bS
		goto k
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	aV = bJ
	aW = bK
	cG = bL
	cH = bM
	aX = bN
	aY = bO
	aZ = bP
	cI = bQ
	a0 = bS
	goto k
l:
	hW = m.G1
	Fn4053(m, hW+10770, cF, hW+1180)
	a = m.M
	dY = 0
	if bH == dY {
		aV = bA
		aW = bB
		cG = dY
		cH = bC
		aX = bD
		aY = bE
		aZ = bF
		cI = bG
		a0 = bI
		goto k
	}
	bJ = bA
	bK = bB
	bL = dY
	bM = bC
	bN = bD
	bO = bE
	bP = bF
	bQ = bG
	bR = bH
	bS = bI
	goto H
I:
	bA = dT
	bB = dU
	bC = dO
	bD = dV
	bE = dW
	bF = dX
	bG = dP
	cF = dQ
	bH = dR
	bI = dS
	goto l
af:
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
	dO = hL
	dP = hM
	dQ = hN
	dR = hO
	dS = hP
	dT = hQ
	dU = hR
	dV = hS
	dW = hT
	dX = hU
	goto I
m:
	if aU == 0 {
		dO = aK
		dP = aL
		dQ = aM
		dR = aN
		dS = aO
		dT = aP
		dU = aQ
		dV = aR
		dW = aS
		dX = aT
		goto I
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hJ {
		dO = aK
		dP = aL
		dQ = aM
		dR = aN
		dS = aO
		dT = aP
		dU = aQ
		dV = aR
		dW = aS
		dX = aT
		goto I
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hK
	if hK != 0 {
		bA = aP
		bB = aQ
		bC = aK
		bD = aR
		bE = aS
		bF = aT
		bG = aL
		cF = aM
		bH = aN
		bI = aO
		goto l
	}
	hL = aK
	hM = aL
	hN = aM
	hO = aN
	hP = aO
	hQ = aP
	hR = aQ
	hS = aR
	hT = aS
	hU = aT
	hV = aU
	goto af
g:
	hH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hH {
		aK = b
		aL = aA
		aM = aB
		aN = aC
		aO = aD
		aP = aE
		aQ = aF
		aR = aG
		aS = aH
		aT = aI
		aU = aJ
		goto m
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hI
	if hI != 0 {
		aK = b
		aL = aA
		aM = aB
		aN = aC
		aO = aD
		aP = aE
		aQ = aF
		aR = aG
		aS = aH
		aT = aI
		aU = aJ
		goto m
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aK = b
	aL = aA
	aM = aB
	aN = aC
	aO = aD
	aP = aE
	aQ = aF
	aR = aG
	aS = aH
	aT = aI
	aU = aJ
	goto m
a:
	if I == 0 {
		aK = b
		aL = J
		aM = K
		aN = L
		aO = N
		aP = O
		aQ = P
		aR = Q
		aS = R
		aT = S
		aU = T
		goto m
	}
	az = I
	aA = J
	aB = K
	aC = L
	aD = N
	aE = O
	aF = P
	aG = Q
	aH = R
	aI = S
	aJ = T
	goto g
h:
	hF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hF {
		I = ao
		J = ap
		K = aq
		L = ar
		N = as
		O = at
		P = au
		Q = av
		R = aw
		S = ax
		T = ay
		goto a
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hG
	if hG != 0 {
		I = ao
		J = ap
		K = aq
		L = ar
		N = as
		O = at
		P = au
		Q = av
		R = aw
		S = ax
		T = ay
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	I = ao
	J = ap
	K = aq
	L = ar
	N = as
	O = at
	P = au
	Q = av
	R = aw
	S = ax
	T = ay
	goto a
n:
	if bo == 0 {
		I = bp
		J = bq
		K = br
		L = bs
		N = bt
		O = bu
		P = bv
		Q = bw
		R = bx
		S = by
		T = bz
		goto a
	}
	an = bo
	ao = bp
	ap = bq
	aq = br
	ar = bs
	as = bt
	at = bu
	au = bv
	av = bw
	aw = bx
	ax = by
	ay = bz
	goto h
ag:
	hD = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < hD {
		bo = cs
		bp = ct
		bq = cu
		br = cv
		bs = cw
		bt = cx
		bu = cy
		bv = cz
		bw = cA
		bx = cB
		by = cC
		bz = cD
		goto n
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = hE
	if hE != 0 {
		bo = cs
		bp = ct
		bq = cu
		br = cv
		bs = cw
		bt = cx
		bu = cy
		bv = cz
		bw = cA
		bx = cB
		by = cC
		bz = cD
		goto n
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
	bo = cs
	bp = ct
	bq = cu
	br = cv
	bs = cw
	bt = cx
	bu = cy
	bv = cz
	bw = cA
	bx = cB
	by = cC
	bz = cD
	goto n
ah:
	if dN == 0 {
		bo = dB
		bp = dC
		bq = dD
		br = dE
		bs = dF
		bt = dG
		bu = dH
		bv = dI
		bw = dJ
		bx = dK
		by = dL
		bz = dM
		goto n
	}
	cs = dB
	ct = dC
	cu = dD
	cv = dE
	cw = dF
	cx = dG
	cy = dH
	cz = dI
	cA = dJ
	cB = dK
	cC = dL
	cD = dM
	cE = dN
	goto ag
o:
	hB = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hB {
		goto ai
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hC
	if hC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ai:
	dB = cg
	dC = ci
	dD = ch
	dE = ck
	dF = cl
	dG = cm
	dH = cf
	dI = cn
	dJ = co
	dK = cp
	dL = cq
	dM = cr
	dN = cj
	goto ah
b:
	ja = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[14])))
	jb = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(jb)+72))
	if eS == 0 {
		goto bb
	}
	jc = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, F, eR)
	a = m.M
	Z = jc
bc:
	if Z != 0 {
		goto bd
	}
	a7 = 448
	a8 = d
	goto e
J:
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	d = cX
	goto b
be:
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[15])))
	em = Fn4157(m, e, iF)
	a = m.M
	if 0 <= em {
		goto bf
	}
	a7 = 438
	a8 = e
	goto e
p:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	eb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eb {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eb + 1
bg:
	iv = m.G5
	if e != iv {
		goto be
	}
	iw = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[16])))
	ec = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ec {
		b0 = cR
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = ec + 1
	ix = m.G1
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[16])))
	b0 = iy
bh:
	iz = m.G5
	ed = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < ed {
		d = b0
		goto b
	}
	ee = m.G5
	ef = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = ef
	if ef == 0 {
		cW = ee
		cX = b0
		goto J
	}
	d = b0
	goto b
ab:
	switch l2 + -1 {
	case 0:
		cP = 0
		goto aj
	case 1:
		goto bi
	default:
		goto a4
	}
x:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bY == 0 {
		goto i
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < d5 {
		goto i
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = d6
	if d6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	goto i
ac:
	il = m.G1
	im = Fn4093(m, l3, l1+l2<<2, b+112, b+104, l2, cL, il+10891)
	a = m.M
	if im < 0 {
		goto x
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if d2 != 0 {
		cO = d2
		goto bj
	}
	in = m.G5
	d3 = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < d3 {
		goto bk
	}
	io = m.G5
	*(*int32)(unsafe.Add(a, uint32(io))) = d3 + 1
bk:
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d4
	cO = d4
bj:
	if l2 != 0 {
		e = cO
		goto p
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ip != 0 {
		e = cO
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bX + 10891
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bX + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bX + 104833
	iq = m.G12
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	is = m.Env.PyErr_Format(m, ir, bX+104287, b+80)
	a = m.M
	goto x
ad:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)))
	d1 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < d1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = d1 + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cN
	goto ac
a3:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < d0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = d0 + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cM
	goto ad
aj:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	d8 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < d8 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = d8 + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	if cP != 0 {
		e = cP
		goto p
	}
	it = m.G5
	d9 = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < d9 {
		goto bo
	}
	iu = m.G5
	*(*int32)(unsafe.Add(a, uint32(iu))) = d9 + 1
bo:
	ea = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ea
	e = ea
	goto p
bi:
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < d7 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = d7 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	cP = bZ
	goto aj
a5:
	eg = a2 + 5883
	goto a6
a7:
	eh = 1
	goto a8
a9:
	ei = a2 + 104833
	goto ba
bf:
	if em == 0 {
		goto bq
	}
	iG = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[15])))
	en = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < en {
		b2 = cS
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = en + 1
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[15])))
	b2 = iI
br:
	eo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eo {
		d = b2
		goto b
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ep
	if ep == 0 {
		cW = e
		cX = b2
		goto J
	}
	d = b2
	goto b
bq:
	eq = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[17])))
	cT = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[18])))
	iK = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, iJ, cT, iK)
	a = m.M
	if a9 == 0 {
		goto bs
	}
	er = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < er {
		G = a9
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = er + 1
	G = a9
ak:
	iO = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[19])))
	iP = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(iP)+72))
	if ev == 0 {
		goto bt
	}
	iQ = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, G, eu)
	a = m.M
	C = iQ
bu:
	if C != 0 {
		goto bv
	}
	H = 0
	an = G
	ao = H
	ap = e
	aq = 443
	ar = H
	as = H
	at = H
	au = H
	av = H
	aw = H
	ax = H
	ay = H
	goto h
bs:
	es = m.Env.PyErr_Occurred(m)
	a = m.M
	if es == 0 {
		goto al
	}
	iL = m.G16
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_GivenExceptionMatches(m, es, iM)
	a = m.M
	if iN != 0 {
		goto bw
	}
	a7 = 443
	a8 = e
	goto e
al:
	et = Fn4059(m, cT)
	a = m.M
	if et != 0 {
		G = et
		goto ak
	}
	a7 = 443
	a8 = e
	goto e
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
bt:
	iR = m.Env.PyObject_GetAttr(m, G, eu)
	a = m.M
	C = iR
	goto bu
bv:
	ew = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ew {
		goto am
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ex
	if ex != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
am:
	ey = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iS = m.G29
	iT = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[20])))
	if ey != iS {
		goto bx
	}
	iU = m.G5
	if b3 == iU {
		goto by
	}
	kJ = *(*float64)(unsafe.Add(a, uint32(b3)+8))
	kK = *(*float64)(unsafe.Add(a, uint32(e)+8))
	iV = m.Env.PyFloat_FromDouble(m, base.F64_mul(kJ, kK))
	a = m.M
	U = iV
K:
	if U != 0 {
		goto bz
	}
	V = 0
	az = C
	aA = e
	aB = 443
	aC = V
	aD = V
	aE = V
	aF = V
	aG = V
	aH = V
	aI = V
	aJ = V
	goto g
bx:
	iX = m.G28
	if ey != iX {
		goto bA
	}
	iY = Fn4159(m, e, b3)
	a = m.M
	U = iY
	goto K
by:
	iW = Fn4158(m, e)
	a = m.M
	U = iW
	goto K
bA:
	iZ = m.Env.PyNumber_Multiply(m, e, b3)
	a = m.M
	U = iZ
	goto K
bz:
	i0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	i1 = m.G21
	if i0 == i1 {
		goto bB
	}
	a3 = 0
	ba = C
	eD = b + 116
	eE = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3
	eF = 0
	D = Fn4046(m, ba, eD, eE, eF)
	a = m.M
	if a3 == eF {
		goto L
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eG {
		goto L
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eH
	if eH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
L:
	eI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eI {
		goto an
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eJ
	if eJ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
an:
	eK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eK {
		goto ao
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eL
	if eL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ao:
	if D != 0 {
		goto bD
	}
	a7 = 443
	a8 = e
	goto e
bB:
	cU = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ez {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = ez + 1
bE:
	eA = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < eA {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = eA + 1
bF:
	eB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eB {
		goto ap
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eC
	if eC != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ap:
	a3 = cV
	ba = cU
	eD = b + 112
	eE = 2
	goto bC
bD:
	eM = *(*int32)(unsafe.Add(a, uint32(D)+4))
	i2 = m.G29
	i3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[21])))
	if eM != i2 {
		goto bG
	}
	i4 = m.G5
	if b4 == i4 {
		goto bH
	}
	kL = *(*float64)(unsafe.Add(a, uint32(b4)+8))
	kM = *(*float64)(unsafe.Add(a, uint32(D)+8))
	i5 = m.Env.PyFloat_FromDouble(m, base.F64_mul(kL, kM))
	a = m.M
	Y = i5
M:
	if Y != 0 {
		goto bI
	}
	A = 0
	cf = A
	cg = A
	ch = e
	ci = A
	cj = A
	ck = 443
	cl = A
	cm = A
	cn = A
	co = A
	cp = A
	cq = A
	cr = A
	a6 = D
	goto o
bG:
	i7 = m.G28
	if eM != i7 {
		goto bJ
	}
	i8 = Fn4159(m, D, b4)
	a = m.M
	Y = i8
	goto M
bH:
	i6 = Fn4158(m, D)
	a = m.M
	Y = i6
	goto M
bJ:
	i9 = m.Env.PyNumber_Multiply(m, D, b4)
	a = m.M
	Y = i9
	goto M
bI:
	eN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eN {
		goto aq
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eO
	if eO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	eP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eP {
		d = Y
		goto b
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eQ
	if eQ != 0 {
		d = Y
		goto b
	}
	cW = e
	cX = Y
	goto J
bb:
	jd = m.Env.PyObject_GetAttr(m, F, eR)
	a = m.M
	Z = jd
	goto bc
bd:
	cY = m.Env.PyObject_Size(m, Z)
	a = m.M
	if cY == -1 {
		W = 0
		az = Z
		aA = d
		aB = 448
		aC = W
		aD = W
		aE = W
		aF = W
		aG = W
		aH = W
		aI = W
		aJ = W
		goto g
	}
	eT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eT {
		goto ar
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eU
	if eU != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	c = m.Env.PyList_New(m, int32(0))
	a = m.M
	if c == 0 {
		a7 = 450
		a8 = d
		goto e
	}
	eV = 1
	if uint32(eV) < uint32(cY) {
		goto bK
	}
	eW = eV
bL:
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	je = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	cZ = je
bM:
	ab = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if ab == 0 {
		goto bN
	}
	jf = m.G5
	if ab != jf {
		goto bO
	}
bN:
	eX = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	if eX != 0 {
		cZ = eX
		goto bM
	}
	c0 = 0
	ac = c0
	t = c0
	u = c0
bP:
	jh = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[22])))
	ji = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if e1 == 0 {
		goto bQ
	}
	jj = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, F, e0)
	a = m.M
	n = jj
bR:
	if n == 0 {
		goto f
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e2 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = e2 + 1
bS:
	bb = m.Env.PyLong_FromSsize_t(m, eW)
	a = m.M
	if bb == 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	g = m.Env.PyObject_VectorcallMethod(m, jm, b+112, int32(-2147483645), int32(0))
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e3 {
		goto as
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e4
	if e4 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
as:
	e5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e5 {
		goto at
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e6
	if e6 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
at:
	e7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e7 {
		goto au
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e8
	if e8 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	if g == 0 {
		goto f
	}
	if t == 0 {
		goto N
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e9 {
		goto N
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fa
	if fa != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
N:
	if ac == 0 {
		goto O
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fb {
		goto O
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fc
	if fc != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
O:
	if u == 0 {
		goto P
	}
	fd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fd {
		goto P
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fe
	if fe != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
P:
	jn = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[14])))
	jo = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(jo)+72))
	if fg == 0 {
		goto bU
	}
	jp = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, F, ff)
	a = m.M
	h = jp
bV:
	fL = 0
	if h != 0 {
		goto bW
	}
	dw = 0
	dx = fL
	dy = 456
	dz = g
av:
	dA = 0
	bA = dw
	bB = dx
	bC = b
	bD = dA
	bE = dA
	bF = dA
	bG = d
	cF = dy
	bH = c
	bI = dz
	goto l
bK:
	eW = cY
	goto bL
bO:
	eY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eY {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = eY + 1
bX:
	c1 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < eZ {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = eZ + 1
bY:
	jg = m.Env.PyException_GetTraceback(m, ab)
	a = m.M
	ac = ab
	t = c1
	u = jg
	goto bP
bQ:
	jk = m.Env.PyObject_GetAttr(m, F, e0)
	a = m.M
	n = jk
	goto bR
q:
	bn = 0
	bJ = bn
	bK = bn
	bL = c
	bM = b
	bN = bn
	bO = bn
	bP = bn
	bQ = d
	bR = c
	bS = fz
	goto H
aw:
	hA = 0
	dw = hA
	dx = hA
	dy = 452
	dz = fH
	goto av
bU:
	jB = m.Env.PyObject_GetAttr(m, F, ff)
	a = m.M
	h = jB
	goto bV
f:
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	jq = m.G61
	if bc == 0 {
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	X = *(*int32)(unsafe.Add(a, uint32(jq)))
	if ad != X {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = 0
	b6 = bc
b0:
	fr = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fr {
		goto Q
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = fs
	if fs != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
Q:
	ft = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ft {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ft + 1
b1:
	fu = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	b7 = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = ac
	if b7 == 0 {
		goto R
	}
	fv = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fv {
		goto R
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = fw
	if fw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
R:
	if t == 0 {
		goto S
	}
	fx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fx {
		goto S
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fy
	if fy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	fz = 0
	if u == fz {
		goto q
	}
	fA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fA {
		goto q
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fB
	if fB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto q
bT:
	fh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fh {
		goto f
	}
	c2 = fh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c2
	if c2 != 0 {
		fj = c2
		goto b2
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fi {
		goto f
	}
	fj = fi
b2:
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fk
	if fk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto f
r:
	fC = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	b8 = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = ac
	if b8 == 0 {
		goto T
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fD {
		goto T
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = fE
	if fE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
T:
	if t == 0 {
		goto U
	}
	fF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fF {
		goto U
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fG
	if fG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	fH = 0
	if u == fH {
		goto aw
	}
	fI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fI {
		goto aw
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fJ
	fK = 452
	x = 0
	if fJ != 0 {
		bA = x
		bB = x
		bC = b
		bD = x
		bE = x
		bF = x
		bG = d
		cF = fK
		bH = c
		bI = x
		goto l
	}
	hL = b
	hM = d
	hN = fK
	hO = c
	hP = x
	hQ = x
	hR = x
	hS = x
	hT = x
	hU = x
	hV = u
	goto af
bZ:
	jr = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(jr)+84))
	if fl&67108864 == 0 {
		goto b3
	}
	js = Fn4094(m, ad, X)
	a = m.M
	c6 = js
ax:
	if c6 == 0 {
		goto r
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	b5 = jA
ay:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+88)) = fq
	if b5 == fq {
		goto Q
	}
	b6 = b5
	goto b0
b3:
	jt = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+84))
	if -1 < ju {
		goto s
	}
	if -1 < fl {
		goto s
	}
	jv = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if jv&1073741824 == 0 {
		goto s
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if jw&64 == 0 {
		goto s
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if c3 == 0 {
		goto b4
	}
	fm = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	if fm < 1 {
		goto r
	}
	fn = fm
	c4 = c3 + 16
b5:
	jx = *(*int32)(unsafe.Add(a, uint32(c4)))
	if jx == X {
		b5 = bc
		goto ay
	}
	fo = fn + -1
	if fo == 0 {
		goto r
	}
	fn = fo
	c4 = c4 + 4
	goto b5
s:
	jz = m.Env.PyErr_GivenExceptionMatches(m, ad, X)
	a = m.M
	c6 = jz
	goto ax
b4:
	c5 = ad
b6:
	if c5 == 0 {
		goto b7
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c5)+128))
	if fp != X {
		c5 = fp
		goto b6
	}
	b5 = bc
	goto ay
b7:
	jy = m.G18
	c6 = base.B2i32(X == jy)
	goto ax
bW:
	fM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jC = m.G32
	if fM == jC {
		goto b8
	}
	jD = m.G31
	if fM != jD {
		goto b9
	}
b8:
	fN = 0
	fO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fO {
		c7 = fN
		i = g
		ca = fN
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fO + 1
	fP = 0
	c7 = fP
	i = g
	ca = fP
az:
	cb = 0
	E = c7
	v = cb
	w = cb
	s = cb
	j = cb
t:
	if ca != 0 {
		goto ca
	}
	jF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	jG = m.G32
	fR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if jF != jG {
		goto cb
	}
	if fR <= E {
		goto u
	}
	jH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(jH+E<<2)))
	fS = *(*int32)(unsafe.Add(a, uint32(c8)))
	if fS < 1073741824 {
		da = c8
		fU = fS
		goto aA
	}
	db = c8
aB:
	o = db
	be = E + 1
cc:
	f0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jL = m.G31
	if f0 == jL {
		goto cd
	}
	jM = m.G32
	if f0 != jM {
		goto ce
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if f1 != 2 {
		bf = f1
		goto aC
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < f3 {
		f4 = f2
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = f3 + 1
	jN = *(*int32)(unsafe.Add(a, uint32(o)+12))
	f4 = jN
cf:
	dc = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if f5 <= 1073741823 {
		gc = f5
		gd = cc
		df = dc
		goto aD
	}
	bg = cc
	bh = dc
aE:
	ge = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ge {
		l = bg
		k = bh
		goto v
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gf
	if gf == 0 {
		gl = o
		gm = bg
		gn = bh
		goto aF
	}
	l = bg
	k = bh
v:
	if v == 0 {
		goto V
	}
	gp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gp {
		goto V
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gq
	if gq != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	if w == 0 {
		goto W
	}
	gr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gr {
		goto W
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gs
	if gs != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
W:
	gt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gt {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = gt + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	f = m.Env.PyObject_VectorcallMethod(m, jZ, b+112, int32(-2147483646), int32(0))
	a = m.M
	gu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gu {
		goto aG
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gv
	if gv != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aG:
	dh = 0
	if f != 0 {
		goto ch
	}
	I = i
	J = d
	K = 458
	L = c
	N = g
	O = h
	P = l
	Q = k
	R = s
	S = j
	T = dh
	goto a
b9:
	b9 = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if b9 == 0 {
		dw = h
		dx = fL
		dy = 457
		dz = g
		goto av
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(jE)+112))
	if fQ != 0 {
		c7 = -1
		i = b9
		ca = fQ
		goto az
	}
	bd = 0
	az = b9
	aA = d
	aB = 457
	aC = c
	aD = g
	aE = h
	aF = bd
	aG = bd
	aH = bd
	aI = bd
	aJ = bd
	goto g
X:
	an = o
	ao = i
	ap = d
	aq = du
	ar = c
	as = g
	at = h
	au = v
	av = w
	aw = s
	ax = j
	ay = dv
	goto h
aH:
	dB = hu
	dC = i
	dD = d
	dE = hv
	dF = c
	dG = g
	dH = h
	dI = hw
	dJ = hx
	dK = hy
	dL = j
	dM = 0
	dN = hz
	goto ah
aI:
	hq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hq {
		goto aJ
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hr
	if hr != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aJ:
	kE = Fn4128(m)
	a = m.M
	if kE != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hp
	hs = m.G1
	if ae != 0 {
		goto cj
	}
	ht = 21920
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hs + ht
	kF = m.G22
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	kH = m.Env.PyErr_Format(m, kG, hs+45284, b+64)
	a = m.M
ci:
	hu = 0
	hv = 457
	hw = v
	hx = w
	hy = s
	hz = ae
	goto aH
Y:
	I = i
	J = d
	K = 460
	L = c
	N = g
	O = h
	P = l
	Q = k
	R = f
	S = j
	T = dt
	goto a
w:
	an = r
	ao = i
	ap = d
	aq = 461
	ar = c
	as = g
	at = h
	au = l
	av = k
	aw = f
	ax = j
	ay = 0
	goto h
aK:
	cs = hk
	ct = i
	cu = d
	cv = hl
	cw = c
	cx = g
	cy = h
	cz = l
	cA = k
	cB = f
	cC = hm
	cD = hn
	cE = ho
	goto ag
cl:
	I = i
	J = d
	K = dr
	L = c
	N = g
	O = h
	P = l
	Q = k
	R = f
	S = al
	T = ds
	goto a
u:
	fX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fX {
		goto aL
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fY
	if fY != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aL:
	fZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fZ {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fZ + 1
cm:
	bJ = h
	bK = v
	bL = c
	bM = b
	bN = w
	bO = s
	bP = j
	bQ = d
	bR = c
	bS = g
	goto H
ca:
	fV = m.T0[ca].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if fV != 0 {
		o = fV
		be = E
		goto cc
	}
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto u
	}
	jI = m.G23
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = Fn4106(m, fW, jJ)
	a = m.M
	if jK != 0 {
		goto cn
	}
	az = i
	aA = d
	aB = 457
	aC = c
	aD = g
	aE = h
	aF = v
	aG = w
	aH = s
	aI = j
	aJ = 0
	goto g
aA:
	*(*int32)(unsafe.Add(a, uint32(da))) = fU + 1
	db = da
	goto aB
cb:
	if fR <= E {
		goto u
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(i+16+E<<2)))
	fT = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fT {
		db = c9
		goto aB
	}
	da = c9
	fU = fT
	goto aA
cn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
aF:
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
	l = gm
	k = gn
	goto v
co:
	gg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gg {
		goto aM
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gh
	if gh != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aM:
	jV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(jV)+112))
	ae = m.T0[dg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if ae != 0 {
		goto cp
	}
	hp = 0
	goto aI
aN:
	du = 457
	dv = 0
	goto X
ce:
	y = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if y != 0 {
		goto co
	}
	goto aN
aD:
	*(*int32)(unsafe.Add(a, uint32(df))) = gc + 1
	bg = gd
	bh = df
	goto aE
cq:
	cd = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ga {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ga + 1
cr:
	de = *(*int32)(unsafe.Add(a, uint32(o)+20))
	gb = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741824 <= gb {
		bg = cd
		bh = de
		goto aE
	}
	gc = gb
	gd = cd
	df = de
	goto aD
aC:
	if bf < 3 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	jO = m.G1
	jP = m.G22
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_Format(m, jQ, jO+104371, b+32)
	a = m.M
	goto aN
cd:
	f6 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if f6 == 2 {
		goto cq
	}
	bf = f6
	goto aC
cs:
	dd = 0
	f7 = 457
	if bf < dd {
		du = f7
		dv = dd
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf
	f8 = m.G1
	if bf == 1 {
		goto ct
	}
	f9 = 21920
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f8 + f9
	jS = m.G22
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = m.Env.PyErr_Format(m, jT, f8+45284, b+48)
	a = m.M
	du = f7
	dv = dd
	goto X
ct:
	f9 = 104833
	goto cu
cp:
	bi = m.T0[dg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bi == 0 {
		hp = 1
		goto aI
	}
	gi = 0
	jW = m.T0[dg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	jX = Fn4130(m, jW, 2)
	a = m.M
	if !(gi <= jX) {
		cf = h
		cg = gi
		ch = d
		ci = i
		cj = ae
		ck = 457
		cl = c
		cm = g
		cn = v
		co = w
		cp = s
		cq = j
		cr = y
		a6 = bi
		goto o
	}
	gj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gj {
		l = ae
		k = bi
		goto v
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gk
	if gk != 0 {
		l = ae
		k = bi
		goto v
	}
	gl = y
	gm = ae
	gn = bi
	goto aF
ch:
	if s == 0 {
		goto Z
	}
	gw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gw {
		goto Z
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gx
	if gx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	j0 = m.G9
	if f == j0 {
		goto aO
	}
	j1 = m.G10
	if f == j1 {
		goto aO
	}
	j2 = m.G5
	if f != j2 {
		goto cv
	}
aO:
	j3 = m.G9
	gz = base.B2i32(f == j3)
cw:
	if gz == 0 {
		E = be
		v = l
		w = k
		s = f
		goto t
	}
	gA = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[17])))
	di = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[25])))
	j5 = *(*int32)(unsafe.Add(a, uint32(di)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, j4, di, j5)
	a = m.M
	if bj == 0 {
		goto cx
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gB {
		af = bj
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gB + 1
	af = bj
aP:
	gE = 0
	p = Fn4133(m, k, af)
	a = m.M
	if p != 0 {
		goto cy
	}
	gF = 0
	cf = h
	cg = gF
	ch = d
	ci = i
	cj = gF
	ck = 460
	cl = c
	cm = g
	cn = l
	co = k
	cp = f
	cq = j
	cr = gE
	a6 = af
	goto o
cv:
	gy = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= gy {
		gz = gy
		goto cw
	}
	I = i
	J = d
	K = 459
	L = c
	N = g
	O = h
	P = l
	Q = k
	R = f
	S = j
	T = 0
	goto a
cx:
	gC = m.Env.PyErr_Occurred(m)
	a = m.M
	if gC == 0 {
		goto cz
	}
	j6 = m.G16
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = m.Env.PyErr_GivenExceptionMatches(m, gC, j7)
	a = m.M
	if j8 == 0 {
		dt = dh
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cz:
	gD = Fn4059(m, di)
	a = m.M
	if gD == 0 {
		dt = dh
		goto Y
	}
	af = gD
	goto aP
cy:
	gG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gG {
		goto aQ
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gH
	if gH != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aQ:
	j9 = m.G9
	if p == j9 {
		goto aR
	}
	ka = m.G10
	if p == ka {
		goto aR
	}
	kb = m.G5
	if p != kb {
		goto cA
	}
aR:
	kc = m.G9
	gK = base.B2i32(p == kc)
cB:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if gK == 0 {
		goto cC
	}
	if 1073741823 < ag {
		goto aS
	}
	gL = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gL
	if gL != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aS:
	gM = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[17])))
	dj = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[26])))
	ke = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bk = m.Env.X_PyDict_GetItem_KnownHash(m, kd, dj, ke)
	a = m.M
	if bk == 0 {
		goto cD
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gN {
		r = bk
		goto c
	}
	gO = gN + 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gO
	a4 = gO
	ah = bk
cE:
	if 1073741823 < a4 {
		r = ah
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a4 + 1
	if a4 == 1073741823 {
		r = ah
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a4
	if a4 != 0 {
		r = ah
		goto c
	}
	dl = ah
cF:
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
	r = dl
c:
	gQ = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[17])))
	dm = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[27])))
	kk = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, kj, dm, kk)
	a = m.M
	if bl == 0 {
		goto cG
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gR {
		ai = bl
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = gR + 1
	ai = bl
aT:
	q = Fn4133(m, k, ai)
	a = m.M
	if q != 0 {
		goto cH
	}
	cf = h
	cg = r
	ch = d
	ci = i
	cj = 0
	ck = 461
	cl = c
	cm = g
	cn = l
	co = k
	cp = f
	cq = j
	cr = gE
	a6 = ai
	goto o
cA:
	gI = 0
	gJ = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if gI <= gJ {
		gK = gJ
		goto cB
	}
	hu = gI
	hv = 460
	hw = l
	hx = k
	hy = f
	hz = p
	goto aH
aU:
	dt = 0
	goto Y
cC:
	if 1073741823 < ag {
		r = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ag + 1
	if ag == 1073741823 {
		r = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ag
	if ag != 0 {
		r = p
		goto c
	}
	dl = p
	goto cF
cD:
	gP = m.Env.PyErr_Occurred(m)
	a = m.M
	if gP == 0 {
		goto cI
	}
	kf = m.G16
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_GivenExceptionMatches(m, gP, kg)
	a = m.M
	if kh == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cI:
	dk = Fn4059(m, dj)
	a = m.M
	if dk == 0 {
		goto aU
	}
	ki = *(*int32)(unsafe.Add(a, uint32(dk)))
	a4 = ki
	ah = dk
	goto cE
cG:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto cJ
	}
	kl = m.G16
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = m.Env.PyErr_GivenExceptionMatches(m, gS, km)
	a = m.M
	if kn == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	gT = Fn4059(m, dm)
	a = m.M
	if gT == 0 {
		goto w
	}
	ai = gT
	goto aT
cH:
	gU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gU {
		goto aV
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gV
	if gV != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aV:
	ko = m.G9
	if q == ko {
		goto aW
	}
	kp = m.G10
	if q == kp {
		goto aW
	}
	kq = m.G5
	if q != kq {
		goto cK
	}
aW:
	kr = m.G9
	gX = base.B2i32(q == kr)
cL:
	aj = *(*int32)(unsafe.Add(a, uint32(q)))
	if gX == 0 {
		goto cM
	}
	if 1073741823 < aj {
		goto aX
	}
	gY = aj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gY
	if gY != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aX:
	gZ = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[17])))
	dn = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[28])))
	kt = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, ks, dn, kt)
	a = m.M
	if bm == 0 {
		goto cN
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < g0 {
		z = bm
		goto d
	}
	g1 = g0 + 1
	*(*int32)(unsafe.Add(a, uint32(bm))) = g1
	a5 = g1
	ak = bm
cO:
	if 1073741823 < a5 {
		z = ak
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a5 + 1
	if a5 == 1073741823 {
		z = ak
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a5
	if a5 != 0 {
		z = ak
		goto d
	}
	dp = ak
cP:
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	z = dp
d:
	al = Fn4132(m, r, z)
	a = m.M
	if al != 0 {
		goto cQ
	}
	hk = r
	hl = 461
	hm = j
	hn = 0
	ho = z
	goto aK
cK:
	gW = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= gW {
		gX = gW
		goto cL
	}
	an = r
	ao = i
	ap = d
	aq = 461
	ar = c
	as = g
	at = h
	au = l
	av = k
	aw = f
	ax = j
	ay = q
	goto h
cM:
	if 1073741823 < aj {
		z = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj + 1
	if aj == 1073741823 {
		z = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		z = q
		goto d
	}
	dp = q
	goto cP
cN:
	g2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g2 == 0 {
		goto cR
	}
	ku = m.G16
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = m.Env.PyErr_GivenExceptionMatches(m, g2, kv)
	a = m.M
	if kw == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cR:
	do = Fn4059(m, dn)
	a = m.M
	if do == 0 {
		goto w
	}
	kx = *(*int32)(unsafe.Add(a, uint32(do)))
	a5 = kx
	ak = do
	goto cO
cQ:
	g3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g3 {
		goto aY
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g4
	if g4 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aY:
	g5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < g5 {
		goto aZ
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = g6
	if g6 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aZ:
	if j == 0 {
		goto aa
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < g7 {
		goto aa
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = g8
	if g8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aa:
	ky = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[29])))
	kz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(kz)+72))
	if ha == 0 {
		goto cS
	}
	kA = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, f, g9)
	a = m.M
	am = kA
cT:
	hb = 462
	if am != 0 {
		goto cU
	}
	dr = hb
	ds = 0
a0:
	goto cl
cS:
	kB = m.Env.PyObject_GetAttr(m, f, g9)
	a = m.M
	am = kB
	goto cT
cU:
	dq = Fn4133(m, al, am)
	a = m.M
	if dq == 0 {
		dr = hb
		ds = am
		goto a0
	}
	hc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hc {
		goto a1
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hd
	if hd != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a1:
	B = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if B == 0 {
		he = 0
		hk = he
		hl = 462
		hm = al
		hn = he
		ho = dq
		goto aK
	}
	hf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hf {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hf + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = dq
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = f
	hg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hg <= ce {
		goto a2
	}
	if ce <= hg>>1 {
		goto a2
	}
	hh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hh {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = hh + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ce + 1
	kC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(kC+ce<<2))) = B
cX:
	hi = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hi {
		E = be
		v = l
		w = k
		s = f
		j = al
		goto t
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hj
	if hj != 0 {
		E = be
		v = l
		w = k
		s = f
		j = al
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	E = be
	v = l
	w = k
	s = f
	j = al
	goto t
a2:
	kD = m.Env.PyList_Append(m, c, B)
	a = m.M
	if kD != -1 {
		goto cX
	}
	dr = 462
	ds = B
	goto a0
cj:
	ht = 104833
	goto ck
}
func Fn4489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b6, gl, b, b7, aI, b8, bl, b9, bm, ca, bn, cb, gm, cc, gn, bo int32
	var cd, bp, ce, bq, cf, aJ, gp, gq, gr, gs, cg, gt, ch, ci, br, bs int32
	var gu, bt, bu, X, Y, gv, gw, gx, gy, cj, gz, g, h, i, ck, aK int32
	var gA, bv, I, gB, cl, bw, cm, bx, cn, gC, Z, k, l, co, cp, gD int32
	var gE, aa, cq, cr, cs, ct, gF, gG, v, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, aL, gH, by, J, gI, cD, bz, cE, bA, cF, gJ, ab, n, o int32
	var cG, cH, gK, bB, gL, ar, cI, cJ, gM, gN, gO, bC, w, gP, cK, gQ int32
	var cL, gR, gS, j, cM, cN, gT, gU, ac, ad, cO, cP, bD, bE, cQ, cR int32
	var x, aM, K, aN, cS, as, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, aO, db, dc, dd, aP, de, df, dg int32
	var aQ, dh, di, dj, aR, dk, dl, dm, dn, gV, aS, L, y, gW, do, gX int32
	var gY, gZ, g0, g1, bF, dp, bG, dq, g2, dr, bH, ds, g3, g4, bI, dt int32
	var c, du, g5, dv, g6, dw, g7, g8, z, dx, g9, dy, ha, dz, hb, hc int32
	var dA, bJ, dB, dC, hd, dD, he, dE, hf, hg, A, dF, hh, dG, hi, dH int32
	var hj, hk, dI, ae, dJ, dK, hl, dL, hm, dM, hn, ho, f, B, dN, hp int32
	var bK, hq, at, dO, dP, hr, hs, ht, dQ, p, hu, dR, hv, dS, hw, hx int32
	var N, dT, dU, dV, dW, dX, dY, bL, hy, hz, C, hA, dZ, hB, d0, hC int32
	var hD, O, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, hE, eb, ec, ed int32
	var hF, bM, hG, au, ee, ef, hH, hI, hJ, eg, q, hK, hL, av, aw, eh int32
	var ei, bN, bO, ej, ek, D, aT, aU, P, el, hM, em, en, eo, ep, eq int32
	var ax, er, aV, es, et, Q, R, d, r, e, ay, S, eu, ev, ew, ex int32
	var aW, ey, ez, eA, s, hN, bP, hO, eB, eC, bQ, eD, az, eE, bR, eF int32
	var bS, af, ag, eG, eH, eI, aX, eJ, eK, eL, eM, eN, eO, ah, aY, aZ int32
	var hP, hQ, a0, eP, eQ, eR, eS, eT, eU, ai, E, eV, a1, eW, eX, eY int32
	var eZ, e0, e1, aj, bT, e2, hR, T, F, hS, e3, hT, hU, hV, hW, hX int32
	var bU, e4, bV, e5, hY, e6, bW, e7, hZ, h0, bX, e8, ak, e9, fa, h1 int32
	var bY, h2, aA, fb, fc, h3, h4, h5, fd, t, h6, h7, aB, aC, fe, ff int32
	var bZ, b0, fg, fh, G, U, a2, a3, fi, h8, fj, fk, fl, fm, aD, b1 int32
	var fn, fo, aE, fp, u, a4, h9, fq, fr, b2, fs, aF, ft, b3, fu, al int32
	var am, b4, fv, fw, fx, a5, fy, fz, fA, fB, fC, fD, an, a6, a7, ia int32
	var ib, a8, fE, fF, fG, fH, fI, fJ, ao, H, fK, a9, fL, fM, fN, fO int32
	var b5, fP, fQ, fR, fS, fT, fU, V, W, ba, fV, fW, bb, fX, fY, bc int32
	var fZ, f0, bd, f1, f2, f3, ap, aq, f4, f5, f6, f7, be, f8, f9, bf int32
	var ga, gb, bg, gc, gd, aG, bh, ic, id, ie, bi, ge, gf, bj, gg, gh int32
	var bk, gi, gj, gk, aH int32
	var ig, ih int64
	_, _, _, _ = gr, hQ, ib, ie
	b6 = 0
	gl = m.G0
	b = gl - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	b7 = m.G1
	ig = *(*int64)(unsafe.Add(a, uint32(b7)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ig
	ih = *(*int64)(unsafe.Add(a, uint32(b7)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ih
	if l3 == b6 {
		goto ak
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aI < 0 {
		goto g
	}
	if aI == 0 {
		goto ak
	}
	b8 = l1 + l2<<2
	switch l2 {
	case 0:
		goto aV
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto aW
	default:
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 59665
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ + 21920
	gp = m.G12
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, aJ+104287, b)
	a = m.M
h:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bj == 0 {
		goto o
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gg {
		goto o
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gh
	if gh != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
o:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bk == 0 {
		goto p
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gi {
		goto p
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gj
	if gj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
p:
	gk = m.G1
	Fn4346(m, gk+59658, 98, gk+2225)
	a = m.M
	aH = 0
i:
	m.G0 = b + 144
	return aH
g:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bi == 0 {
		goto h
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ge {
		goto h
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gf
	if gf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bh + 59665
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bh + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh + 21920
	ic = m.G12
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, bh+104287, b+32)
	a = m.M
	goto g
aY:
	aG = Y + 2
	goto e
aZ:
	aG = Y + 3
	goto e
a0:
	aG = l2 + bs
	goto e
j:
	gz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	ck = b + 84
	aK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	bv = gA
a1:
	I = *(*int32)(unsafe.Add(a, uint32(bv)))
	if I == 0 {
		goto a2
	}
	gB = m.G5
	if I != gB {
		goto a3
	}
a2:
	cl = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if cl != 0 {
		bv = cl
		goto a1
	}
	bw = 0
	Z = bw
	k = bw
	l = bw
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < co {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = co + 1
a5:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cp
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	aa = m.Env.PyObject_VectorcallMethod(m, gE, b+80, int32(-2147483647), cp)
	a = m.M
	cq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cq {
		goto an
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cr
	if cr != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	if aa != 0 {
		goto a6
	}
	aj = 103
a7:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bT
	e2 = *(*int32)(unsafe.Add(a, uint32(aK)+88))
	hR = m.G16
	if e2 == bT {
		H = aj
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	F = *(*int32)(unsafe.Add(a, uint32(hR)))
	if T == F {
		goto q
	}
	hS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(hS)+84))
	if e3&67108864 == 0 {
		goto a8
	}
	hT = Fn4368(m, T, F)
	a = m.M
	bX = hT
ao:
	if bX == 0 {
		H = aj
		goto k
	}
q:
	e8 = m.G1
	Fn4346(m, e8+59658, aj, e8+2225)
	a = m.M
	Fn4347(m, aK, b+140, b+136, b+132)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(b)+136))
	e9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e9 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = e9 + 1
a9:
	fa = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[33])))
	bY = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[34])))
	h2 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, h1, bY, h2)
	a = m.M
	if aA == 0 {
		goto ba
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fb {
		t = aA
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fb + 1
	t = aA
ap:
	h6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h7 = m.G21
	if h6 == h7 {
		goto bb
	}
	G = 0
	U = t
	a2 = -2147483647
	a3 = ck
r:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	fi = 0
	h8 = Fn4371(m, U, a3, a2, fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h8
	if G == fi {
		goto s
	}
	fj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fj {
		goto s
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fk
	if fk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	fl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fl {
		goto aq
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fm
	if fm != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aq:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aD == 0 {
		goto f
	}
	b1 = 0
	Fn4400(m, aD, b1, b1, b1)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fn {
		goto f
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fo
	if fo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
f:
	aE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fp = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	u = *(*int32)(unsafe.Add(a, uint32(fp)))
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(fp))) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a4
	if u == a4 {
		goto bc
	}
	h9 = m.G5
	if u != h9 {
		goto bd
	}
bc:
	if u == 0 {
		goto t
	}
	fq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fq {
		goto t
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fr
	if fr != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	fu = 0
	al = fu
	am = fu
	b4 = a4
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	Fn4347(m, aE, b+124, b+120, b+116)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fv {
		goto ar
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fw
	if fw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ar:
	fx = *(*int32)(unsafe.Add(a, uint32(aE)+92))
	a5 = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = b4
	if a5 == 0 {
		goto u
	}
	fy = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fy {
		goto u
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fz
	if fz != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
u:
	if am == 0 {
		goto v
	}
	fA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fA {
		goto v
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fB
	if fB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	if al == 0 {
		goto w
	}
	fC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fC {
		goto w
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fD
	if fD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
w:
	an = *(*int32)(unsafe.Add(a, uint32(b)+116))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a7 == 0 {
		goto as
	}
	ia = *(*int32)(unsafe.Add(a, uint32(a7)+20))
	if ia == an {
		goto as
	}
	ib = m.Env.PyException_SetTraceback(m, a7, an)
	a = m.M
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(aE)+88))
	*(*int32)(unsafe.Add(a, uint32(aE)+88)) = a7
	if a8 == 0 {
		goto x
	}
	fE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fE {
		goto x
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fF
	if fF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
x:
	if a6 == 0 {
		goto y
	}
	fG = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fG {
		goto y
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fH
	if fH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
y:
	if an == 0 {
		goto z
	}
	fI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fI {
		goto z
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fJ
	if fJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
z:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ao
	H = 106
k:
	fK = *(*int32)(unsafe.Add(a, uint32(aK)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = Z
	if a9 == 0 {
		goto A
	}
	fL = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fL {
		goto A
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fM
	if fM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
A:
	if l == 0 {
		goto B
	}
	fN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fN {
		goto B
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fO
	if fO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	b5 = 0
	if k == b5 {
		V = b5
		W = H
		goto c
	}
	fP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fP {
		V = b5
		W = H
		goto c
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fQ
	fR = 0
	if fQ != 0 {
		V = fR
		W = H
		goto c
	}
	fS = fR
	fT = k
	fU = H
bf:
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
	V = fS
	W = fU
c:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ba == 0 {
		goto C
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fV {
		goto C
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fW
	if fW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
C:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bb == 0 {
		goto D
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fX {
		goto D
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fY
	if fY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
D:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bc == 0 {
		goto E
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fZ {
		goto E
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f0
	if f0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
E:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bd == 0 {
		goto F
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f1 {
		goto F
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f2
	if f2 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
F:
	f3 = m.G1
	Fn4346(m, f3+59658, W, f3+2225)
	a = m.M
	ap = 0
	aq = V
at:
	if aa == 0 {
		goto G
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f4 {
		goto G
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f5
	if f5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
G:
	if aq == 0 {
		goto H
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f6 {
		goto H
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f7
	if f7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
H:
	be = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if be == 0 {
		goto I
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < f8 {
		goto I
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = f9
	if f9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
I:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bf == 0 {
		goto J
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ga {
		goto J
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gb
	if gb != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
J:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bg == 0 {
		aH = ap
		goto i
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gc {
		aH = ap
		goto i
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gd
	if gd != 0 {
		aH = ap
		goto i
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	aH = ap
	goto i
au:
	ch = 3
	ci = l2 & ch
	if ci == ch {
		bu = l2
		goto bg
	}
	br = b + 64 + l2<<2
	bs = 0
bh:
	gu = *(*int32)(unsafe.Add(a, uint32(br)))
	if gu == 0 {
		goto a0
	}
	bt = bs + 1
	if ci^bt != 3 {
		br = br + 4
		bs = bt
		goto bh
	}
	bu = l2 + bt
bg:
	if uint32(l2) < 3 {
		goto j
	}
	X = b + 64 + bu<<2
	Y = bu
bi:
	gv = *(*int32)(unsafe.Add(a, uint32(X)))
	if gv == 0 {
		aG = Y
		goto e
	}
	gw = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if gw != 0 {
		goto bj
	}
	aG = Y + 1
	goto e
aV:
	gs = m.G1
	cg = 0
	gt = Fn4490(m, l3, b8, b+80, b+64, l2, aI, gs+59665, cg)
	a = m.M
	if gt < cg {
		goto g
	}
	goto au
ak:
	if l2 != 3 {
		goto aX
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cd {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cd + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ce {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ce + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cf {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cf + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	goto j
al:
	bn = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cb {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cb + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bn
	gm = m.G1
	cc = 0
	gn = Fn4490(m, l3, b8, b+80, b+64, l2, aI, gm+59665, cc)
	a = m.M
	if gn < cc {
		goto g
	}
	if 2 < uint32(l2) {
		goto j
	}
	goto au
am:
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ca {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = ca + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	goto al
aW:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < b9 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = b9 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	goto am
bj:
	gx = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if gx == 0 {
		goto aY
	}
	gy = *(*int32)(unsafe.Add(a, uint32(X+12)))
	if gy == 0 {
		goto aZ
	}
	cj = Y + 4
	if cj != 3 {
		X = X + 16
		Y = cj
		goto bi
	}
	goto j
a3:
	cm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cm {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = cm + 1
bq:
	bx = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cn {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cn + 1
br:
	gC = m.Env.PyException_GetTraceback(m, I)
	a = m.M
	Z = I
	k = gC
	l = bx
	goto a4
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cs + 1
bs:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ct
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	v = m.Env.PyObject_VectorcallMethod(m, gG, b+80, int32(-2147483647), ct)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto av
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
av:
	if v == 0 {
		aj = 104
		goto a7
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cw
	if l == cw {
		goto K
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cx {
		goto K
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cy
	if cy != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	if Z == 0 {
		goto L
	}
	cz = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cz {
		goto L
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cA
	if cA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
L:
	if k == 0 {
		goto M
	}
	cB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cB {
		goto M
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cC
	if cC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(aL)+92))
	by = gH
bt:
	J = *(*int32)(unsafe.Add(a, uint32(by)))
	if J == 0 {
		goto bu
	}
	gI = m.G5
	if J != gI {
		goto bv
	}
bu:
	cD = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if cD != 0 {
		by = cD
		goto bt
	}
	bz = 0
	ab = bz
	n = bz
	o = bz
bw:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cG
	cH = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[33])))
	bB = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[35])))
	gL = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, gK, bB, gL)
	a = m.M
	if ar == cG {
		goto bx
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cI {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = cI + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ar
	w = ar
bz:
	gP = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[36])))
	gQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if cL == 0 {
		goto bA
	}
	gR = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, w, cK)
	a = m.M
	j = gR
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	if j == 0 {
		aO = w
		goto aw
	}
	cM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cM {
		goto ax
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cN
	if cN != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gU = m.G21
	if gT == gU {
		goto bC
	}
	x = 0
	aM = b + 80 | 4
	K = j
	aN = -2147483645
N:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	cS = 0
	as = Fn4371(m, K, aM, aN, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = as
	if x == cS {
		goto O
	}
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cT {
		goto O
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cU
	if cU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cV {
		goto ay
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cW
	if cW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ay:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cX
	if as == cX {
		goto bD
	}
	cY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cY {
		goto az
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cZ
	if cZ != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
az:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c0
	if o == c0 {
		goto P
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < c1 {
		goto P
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = c2
	if c2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
P:
	if ab == 0 {
		goto Q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < c3 {
		goto Q
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = c4
	if c4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Q:
	if n == 0 {
		goto R
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c5 {
		goto R
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c6
	if c6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	c7 = m.G5
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < c8 {
		ap = c7
		aq = v
		goto at
	}
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c9))) = c8 + 1
	ap = c9
	aq = v
	goto at
bv:
	cE = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cE {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = cE + 1
bE:
	bA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cF {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cF + 1
bF:
	gJ = m.Env.PyException_GetTraceback(m, J)
	a = m.M
	ab = J
	n = gJ
	o = bA
	goto bw
d:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dd
	aP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aP == dd {
		goto S
	}
	de = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < de {
		goto S
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = df
	if df != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
S:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dg
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aQ == dg {
		goto T
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dh {
		goto T
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = di
	if di != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
T:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dj
	aR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if aR == dj {
		goto U
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dk {
		goto U
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dl
	if dl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
U:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	gV = m.G55
	aS = 109
	if dn == dm {
		E = aS
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	y = *(*int32)(unsafe.Add(a, uint32(gV)))
	if L == y {
		goto V
	}
	gW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gW)+84))
	if do&67108864 == 0 {
		goto bG
	}
	gX = Fn4368(m, L, y)
	a = m.M
	bI = gX
aA:
	if bI == 0 {
		E = aS
		goto l
	}
V:
	dt = m.G1
	Fn4346(m, dt+59658, 109, dt+2225)
	a = m.M
	Fn4347(m, aL, b+132, b+128, b+136)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = du + 1
bH:
	g5 = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[37])))
	g6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if dw == 0 {
		goto bI
	}
	g7 = m.T0[dw].(func(*base.Module, int32, int32) int32)(m, h, dv)
	a = m.M
	z = g7
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = z
	dx = 111
	if z == 0 {
		er = dx
		goto aB
	}
	g9 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[38])))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(ha)+76))
	if dz == 0 {
		goto bK
	}
	hb = m.T0[dz].(func(*base.Module, int32, int32, int32) int32)(m, c, dy, z)
	a = m.M
	dA = hb
bL:
	bJ = 0
	if dA < bJ {
		Q = bJ
		R = dx
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dB {
		goto aC
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dC
	if dC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aC:
	hd = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[37])))
	he = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if dE == 0 {
		goto bM
	}
	hf = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, g, dD)
	a = m.M
	A = hf
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	dF = 112
	if A == 0 {
		Q = bJ
		R = dF
		goto b
	}
	hh = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[39])))
	hi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(hi)+76))
	if dH == 0 {
		goto bO
	}
	hj = m.T0[dH].(func(*base.Module, int32, int32, int32) int32)(m, c, dG, A)
	a = m.M
	dI = hj
bP:
	ae = 0
	if ae <= dI {
		goto bQ
	}
	d = 0
	r = dF
	e = ae
a:
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	if e == S {
		goto W
	}
	eu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eu {
		goto W
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ev
	if ev != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	if d == 0 {
		goto X
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ew {
		goto X
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ex
	if ex != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aW == 0 {
		goto Y
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ey {
		goto Y
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ez
	if ez != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
Y:
	eA = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	s = *(*int32)(unsafe.Add(a, uint32(eA)))
	hN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(eA))) = hN
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bP
	if s == bP {
		goto bR
	}
	hO = m.G5
	if s != hO {
		goto bS
	}
bR:
	if s == 0 {
		goto Z
	}
	eB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eB {
		goto Z
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = eC
	if eC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	eF = 0
	bS = bP
	af = eF
	ag = eF
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	Fn4347(m, ay, b+104, b+108, b+112)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eG {
		goto aD
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eH
	if eH != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	eI = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	aX = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bS
	if aX == 0 {
		goto aa
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eJ {
		goto aa
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eK
	if eK != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aa:
	if af == 0 {
		goto ab
	}
	eL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eL {
		goto ab
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eM
	if eM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ab:
	if ag == 0 {
		goto ac
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eN {
		goto ac
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = eO
	if eO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ac:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aZ == 0 {
		goto aE
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	if hP == ah {
		goto aE
	}
	hQ = m.Env.PyException_SetTraceback(m, aZ, ah)
	a = m.M
aE:
	a0 = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	*(*int32)(unsafe.Add(a, uint32(ay)+88)) = aZ
	if a0 == 0 {
		goto ad
	}
	eP = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eP {
		goto ad
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eQ
	if eQ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ad:
	if aY == 0 {
		goto ae
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eR {
		goto ae
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eS
	if eS != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ae:
	if ah == 0 {
		goto af
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eT {
		goto af
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eU
	if eU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
af:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	E = r
l:
	eV = *(*int32)(unsafe.Add(a, uint32(aL)+92))
	a1 = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = ab
	if a1 == 0 {
		goto ag
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eW {
		goto ag
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eX
	if eX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ag:
	if o == 0 {
		goto ah
	}
	eY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eY {
		goto ah
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eZ
	if eZ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	if n == 0 {
		V = v
		W = E
		goto c
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e0 {
		V = v
		W = E
		goto c
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = e1
	if e1 != 0 {
		V = v
		W = E
		goto c
	}
	fS = v
	fT = n
	fU = E
	goto bf
bx:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto bU
	}
	gM = m.G16
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = m.Env.PyErr_GivenExceptionMatches(m, cJ, gN)
	a = m.M
	if gO == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	bC = Fn4370(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bC
	if bC == 0 {
		goto d
	}
	w = bC
	goto bz
bA:
	gS = m.Env.PyObject_GetAttr(m, w, cK)
	a = m.M
	j = gS
	goto bB
aw:
	db = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < db {
		goto d
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dc
	if dc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto d
bC:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cO {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cO + 1
bV:
	cP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cP {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cP + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	bD = 4
	bE = b + 80
	cQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cQ {
		x = ac
		aM = bE
		K = ad
		aN = bD
		goto N
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cR
	if cR != 0 {
		x = ac
		aM = bE
		K = ad
		aN = bD
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	x = ac
	aM = bE
	K = ad
	aN = bD
	goto N
bD:
	da = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if da == 0 {
		goto d
	}
	aO = da
	goto aw
bG:
	gY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+84))
	if -1 < gZ {
		goto m
	}
	if -1 < do {
		goto m
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(L)+84))
	if g0&1073741824 == 0 {
		goto m
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if g1&64 == 0 {
		goto m
	}
	bF = *(*int32)(unsafe.Add(a, uint32(L)+172))
	if bF == 0 {
		goto bX
	}
	dp = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if dp < 1 {
		E = aS
		goto l
	}
	bG = bF + 16
	dq = dp
bY:
	g2 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if g2 == y {
		goto V
	}
	dr = dq + -1
	if dr == 0 {
		E = aS
		goto l
	}
	bG = bG + 4
	dq = dr
	goto bY
m:
	g4 = m.Env.PyErr_GivenExceptionMatches(m, L, y)
	a = m.M
	bI = g4
	goto aA
bX:
	bH = L
bZ:
	if bH == 0 {
		goto b0
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bH)+128))
	if ds != y {
		bH = ds
		goto bZ
	}
	goto V
b0:
	g3 = m.G18
	bI = base.B2i32(y == g3)
	goto aA
bI:
	g8 = m.Env.PyObject_GetAttr(m, h, dv)
	a = m.M
	z = g8
	goto bJ
b:
	d = Q
	r = R
	e = 0
	goto a
aF:
	Q = 0
	R = 114
	goto b
b1:
	aV = 0
	Fn4400(m, ax, aV, aV, aV)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < es {
		goto aG
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = et
	if et != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	Q = aV
	R = eq
	goto b
aB:
	Q = 0
	R = er
	goto b
bK:
	hc = m.Env.PyObject_SetAttr(m, c, dy, z)
	a = m.M
	dA = hc
	goto bL
bM:
	hg = m.Env.PyObject_GetAttr(m, g, dD)
	a = m.M
	A = hg
	goto bN
bO:
	hk = m.Env.PyObject_SetAttr(m, c, dG, A)
	a = m.M
	dI = hk
	goto bP
bQ:
	dJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dJ {
		goto aH
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dK
	if dK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aH:
	hl = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[40])))
	hm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(hm)+72))
	if dM == 0 {
		goto b2
	}
	hn = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, c, dL)
	a = m.M
	f = hn
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	B = 113
	if f != 0 {
		goto b4
	}
	d = 0
	r = B
	e = ae
	goto a
b2:
	ho = m.Env.PyObject_GetAttr(m, c, dL)
	a = m.M
	f = ho
	goto b3
b4:
	dN = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[33])))
	bK = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[40])))
	hq = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	at = m.Env.X_PyDict_GetItem_KnownHash(m, hp, bK, hq)
	a = m.M
	if at == 0 {
		goto b5
	}
	dO = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dO {
		p = at
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dO + 1
	p = at
aI:
	hu = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[41])))
	hv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(hv)+72))
	if dS == 0 {
		goto b6
	}
	hw = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, p, dR)
	a = m.M
	N = hw
b7:
	if N == 0 {
		d = p
		r = B
		e = ae
		goto a
	}
	dT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dT {
		goto aJ
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dU
	if dU != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aJ:
	dV = 0
	dW = Fn4491(m, f, N)
	a = m.M
	if dV <= dW {
		goto b8
	}
	d = dV
	r = B
	e = N
	goto a
b5:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto aK
	}
	hr = m.G16
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = m.Env.PyErr_GivenExceptionMatches(m, dP, hs)
	a = m.M
	if ht != 0 {
		goto b9
	}
	d = 0
	r = B
	e = ae
	goto a
aK:
	dQ = Fn4370(m, bK)
	a = m.M
	if dQ != 0 {
		p = dQ
		goto aI
	}
	d = 0
	r = B
	e = ae
	goto a
b9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
b6:
	hx = m.Env.PyObject_GetAttr(m, p, dR)
	a = m.M
	N = hx
	goto b7
b8:
	dX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dX {
		goto aL
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dY
	if dY != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aL:
	if dW != 0 {
		goto ca
	}
	bL = 0
	hy = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[40])))
	C = Fn4350(m, hz)
	a = m.M
	if C == bL {
		Q = bL
		R = B
		goto b
	}
	hA = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[42])))
	hB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(hB)+72))
	if d0 == 0 {
		goto cb
	}
	hC = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, C, dZ)
	a = m.M
	O = hC
cc:
	if O == 0 {
		d = bL
		r = B
		e = C
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d1 {
		goto aM
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d2
	if d2 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	d3 = 0
	d4 = Fn4491(m, f, O)
	a = m.M
	if d3 <= d4 {
		goto cd
	}
	d = O
	r = B
	e = d3
	goto a
aN:
	ed = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[33])))
	bM = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[34])))
	hG = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, hF, bM, hG)
	a = m.M
	if au == 0 {
		goto ce
	}
	ee = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ee {
		q = au
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = ee + 1
	q = au
aO:
	hK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hL = m.G21
	if hK == hL {
		goto cf
	}
	D = 0
	aT = ck
	aU = -2147483647
	P = q
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	el = 0
	hM = Fn4371(m, P, aT, aU, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hM
	if D == el {
		goto aj
	}
	em = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < em {
		goto aj
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = en
	if en != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	eo = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eo {
		goto aP
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ep
	if ep != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aP:
	eq = 114
	ax = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ax != 0 {
		goto b1
	}
	er = eq
	goto aB
ca:
	eb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eb {
		goto aQ
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ec
	if ec != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto aN
cb:
	hD = m.Env.PyObject_GetAttr(m, C, dZ)
	a = m.M
	O = hD
	goto cc
cd:
	d5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d5 {
		goto aR
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d6
	if d6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aR:
	d7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d7 {
		goto aS
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d8
	if d8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aS:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d9
	if d4 != 0 {
		goto aN
	}
	ea = 0
	hE = m.G5
	Fn4400(m, c, ea, ea, hE)
	a = m.M
	Q = d9
	R = 116
	goto b
ce:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto cg
	}
	hH = m.G16
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	hJ = m.Env.PyErr_GivenExceptionMatches(m, ef, hI)
	a = m.M
	if hJ == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	eg = Fn4370(m, bM)
	a = m.M
	if eg == 0 {
		goto aF
	}
	q = eg
	goto aO
cf:
	av = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eh {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eh + 1
ch:
	ei = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ei {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ei + 1
ci:
	bN = 2
	bO = b + 80
	ej = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ej {
		D = aw
		aT = bO
		aU = bN
		P = av
		goto ai
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ek
	if ek != 0 {
		D = aw
		aT = bO
		aU = bN
		P = av
		goto ai
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	D = aw
	aT = bO
	aU = bN
	P = av
	goto ai
bS:
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < eD {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = eD + 1
cj:
	az = *(*int32)(unsafe.Add(a, uint32(s)+20))
	if az != 0 {
		goto ck
	}
	bR = 0
aT:
	bS = s
	af = bQ
	ag = bR
	goto bT
ck:
	eE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eE {
		bR = az
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eE + 1
	bR = az
	goto aT
a8:
	hU = *(*int32)(unsafe.Add(a, uint32(T)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+84))
	if -1 < hV {
		goto n
	}
	if -1 < e3 {
		goto n
	}
	hW = *(*int32)(unsafe.Add(a, uint32(T)+84))
	if hW&1073741824 == 0 {
		goto n
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(F)+87)))
	if hX&64 == 0 {
		goto n
	}
	bU = *(*int32)(unsafe.Add(a, uint32(T)+172))
	if bU == 0 {
		goto cl
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if e4 < 1 {
		H = aj
		goto k
	}
	bV = bU + 16
	e5 = e4
cm:
	hY = *(*int32)(unsafe.Add(a, uint32(bV)))
	if hY == F {
		goto q
	}
	e6 = e5 + -1
	if e6 == 0 {
		H = aj
		goto k
	}
	bV = bV + 4
	e5 = e6
	goto cm
n:
	h0 = m.Env.PyErr_GivenExceptionMatches(m, T, F)
	a = m.M
	bX = h0
	goto ao
cl:
	bW = T
cn:
	if bW == 0 {
		goto co
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bW)+128))
	if e7 != F {
		bW = e7
		goto cn
	}
	goto q
co:
	hZ = m.G18
	bX = base.B2i32(F == hZ)
	goto ao
ba:
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc == 0 {
		goto cp
	}
	h3 = m.G16
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	h5 = m.Env.PyErr_GivenExceptionMatches(m, fc, h4)
	a = m.M
	if h5 == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	fd = Fn4370(m, bY)
	a = m.M
	if fd == 0 {
		goto f
	}
	t = fd
	goto ap
bb:
	aB = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fe {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = fe + 1
cq:
	ff = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ff {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ff + 1
cr:
	bZ = 2
	b0 = b + 80
	fg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fg {
		G = aC
		U = aB
		a2 = bZ
		a3 = b0
		goto r
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fh
	if fh != 0 {
		G = aC
		U = aB
		a2 = bZ
		a3 = b0
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	G = aC
	U = aB
	a2 = bZ
	a3 = b0
	goto r
bd:
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fs {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fs + 1
cs:
	aF = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if aF != 0 {
		goto ct
	}
	b3 = 0
aU:
	al = b3
	am = b2
	b4 = u
	goto be
ct:
	ft = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ft {
		b3 = aF
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ft + 1
	b3 = aF
	goto aU
}
func Fn6083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, ic, b, d, dj, dk, e, dl, dm, id, cz, cA, dn, do, dp, ie int32
	var ig, G, dq, dr, ds, dt, du, dv, dw, dx, bT, dy, H, ih, cB, ii int32
	var dz, bU, ij, ik, il, dA, dB, im, in, dC, io, ip, bV, dD, dE, dF int32
	var o, iq, dG, ir, cC, is, au, dH, dI, it, iu, iv, dJ, I, iw, ix int32
	var cD, cE, dK, dL, dM, dN, dO, av, af, dP, dQ, B, dR, dS, dT, dU int32
	var dV, dW, cF, iy, iz, J, dX, cG, dY, dZ, d0, d1, iA, cH, iB, aw int32
	var d2, d3, iC, iD, iE, d4, K, iF, iG, cI, cJ, d5, d6, d7, d8, ax int32
	var d9, ea, ag, eb, C, ec, ed, ee, ef, cK, eg, bW, iH, iI, ah, eh int32
	var cL, ei, ej, ek, bX, el, em, en, eo, ep, eq, c, iJ, iK, iL, iM int32
	var er, es, et, cM, eu, N, iN, iO, iP, ev, iQ, cN, iR, ay, ew, ex int32
	var iS, iT, iU, ey, iV, iW, iX, ez, iY, cO, iZ, az, eA, eB, i0, i1 int32
	var i2, eC, eD, i3, cP, i4, aA, eE, eF, i5, i6, i7, eG, L, i8, i9 int32
	var cQ, cR, eH, eI, eJ, eK, ai, aB, eL, eM, ja, jb, eN, bY, eO, eP int32
	var eQ, eR, eS, eT, eU, eV, p, eW, jc, cS, jd, aC, eX, eY, je, jf int32
	var jg, eZ, r, e0, jh, cT, ji, aD, e1, e2, jj, jk, jl, e3, aE, e4 int32
	var jm, cU, jn, aF, e5, e6, jo, jp, jq, e7, bZ, D, cV, e8, e9, fa int32
	var fb, jr, js, jt, ju, P, cW, fc, fd, fe, ff, jv, jw, cX, cY, fg int32
	var fh, fi, fj, aj, fk, fl, aG, fm, s, fn, fo, fp, fq, fr, fs, ft int32
	var fu, fv, cZ, jx, jy, v, fw, fx, jz, jA, jB, fy, fz, fA, jC, c0 int32
	var b0, fB, c1, b1, b2, t, fC, jD, c2, jE, aH, fD, fE, jF, jG, jH int32
	var fF, w, fG, jI, c3, jJ, aI, fH, fI, jK, jL, jM, fJ, b3, fK, jN int32
	var c4, jO, aJ, fL, fM, jP, jQ, jR, fN, b4, fO, E, fP, fQ, fR, fS int32
	var fT, jS, jT, jU, jV, Q, aK, fU, fV, fW, fX, jW, jX, c5, c6, fY int32
	var fZ, f0, f1, aL, ak, f2, f3, f4, u, f5, f6, f7, f8, f9, ga, gb int32
	var gc, gd, c7, jY, jZ, x, ge, gf, j0, j1, j2, gg, gh, gi, c8, j3 int32
	var c9, b5, gj, gk, gl, gm, f, q, F, gn, da, z, A, db, gp, gq int32
	var j4, j5, n, gr, gs, j6, j7, gt, gu, b6, gv, j8, gw, dc, gx, gy int32
	var aM, j9, ka, kb, kc, dd, gz, gA, kd, ke, kf, b7, gB, de, gC, df int32
	var gD, gE, aN, aO, gF, gG, y, gH, gI, kg, dg, R, aP, gJ, kh, ki int32
	var gK, gL, gM, gN, gO, S, T, gP, gQ, gR, gS, kj, b8, gT, gU, gV int32
	var gW, gX, gY, kk, gZ, kl, g0, km, kn, g1, g2, g3, g4, g5, ko, g6 int32
	var kp, g7, kq, kr, g8, g9, ha, hb, hc, hd, he, hf, ks, hg, hh, kt int32
	var ku, kv, hi, b9, hj, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, hk int32
	var hl, aQ, aR, aS, U, aT, hm, hn, dh, ho, di, hp, hq, hr, hs, ht int32
	var aU, aV, aW, aX, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, ck int32
	var aY, al, aZ, a0, a1, a2, a3, a4, a5, a6, hF, hG, a7, a8, a9, ba int32
	var bb, bc, bd, be, bf, hH, hI, bg, bh, bi, bj, bk, bl, bm, bn, am int32
	var an, ao, ap, aq, ar, as, at, hJ, hK, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, bz, bA, bB, hL, hM, bC, bD, bE, bF, bG, bH, cl int32
	var cm, cn, co, cp, cq, cr, cs, ct, hN, hO, V, W, X, Y, Z, aa int32
	var ab, ac, hP, hQ, hR, hS, bI, bJ, bK, bL, bM, bN, bO, bP, g, h int32
	var i, j, k, l, hT, bQ, cu, cv, cw, bR, bS, hU, hV, hW, hX, cx int32
	var hY, hZ, h0, h1, h2, h3, h4, h5, h6, cy, kw, kx, ky, h7, h8, h9 int32
	var ia, ib, ad, ae int32
	var kz int64
	_, _, _, _, _ = il, kc, kf, kv, ky
	O = 0
	ic = m.G0
	b = ic - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == O {
		ad = b
		ae = O
		goto d
	}
	dj = 1
	if dj < l2 {
		goto ba
	}
	dk = dj
bb:
	e = m.Env.PyTuple_FromArray(m, l1+4, dk+-1)
	a = m.M
	if e != 0 {
		goto bc
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dl {
		ad = b
		ae = O
		goto d
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dm
	if dm == 0 {
		h4 = b
		h5 = O
		h6 = d
		goto L
	}
	ad = b
	ae = O
d:
	m.G0 = ad + 128
	return ae
c:
	h7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h7 {
		goto M
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h8
	if h8 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	h9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h9 {
		goto N
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ia
	if ia != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	ib = m.G1
	Fn5898(m, ib+75120, 280, ib+1745)
	a = m.M
	ad = b
	ae = O
	goto d
O:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cy + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cy + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cy + 104833
	kw = m.G12
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	ky = m.Env.PyErr_Format(m, kx, cy+104287, b+80)
	a = m.M
	goto c
L:
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
	ad = h4
	ae = h5
	goto d
bc:
	id = m.G1
	kz = *(*int64)(unsafe.Add(a, uint32(id)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = kz
	if l3 == 0 {
		goto P
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cz < 0 {
		goto c
	}
	if cz == 0 {
		goto P
	}
	if l2 == 0 {
		goto bd
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < dn {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = dn + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cA
bd:
	do = 1
	if l2 < do {
		goto bf
	}
	dp = do
bg:
	ie = m.G1
	ig = Fn6017(m, l3, l1+l2<<2, b+112, d, b+108, dp, cz, ie+80351, 1)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ig < 0 {
		goto bh
	}
	if 0 < l2 {
		H = G
		goto p
	}
	dq = (1 - l2) & 7
	if dq == 0 {
		dv = l2
		goto bi
	}
	dr = l2
	ds = dq
bj:
	if G == 0 {
		goto O
	}
	dt = dr + 1
	du = ds + -1
	if du != 0 {
		dr = dt
		ds = du
		goto bj
	}
	dv = dt
bi:
	if uint32(l2+6) < 7 {
		H = G
		goto p
	}
	dw = dv + -1
bk:
	if G == 0 {
		goto O
	}
	dx = dw + 8
	if dx != 0 {
		dw = dx
		goto bk
	}
	H = G
p:
	ih = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[44])))
	if ii == 0 {
		goto Q
	}
	dz = 287
	if cB != -1 {
		goto bl
	}
	bO = dz
	bP = 0
g:
	g = b
	h = bO
	i = d
	j = e
	k = bP
	l = 0
a:
	hT = m.G1
	Fn5898(m, hT+75120, h, hT+1745)
	a = m.M
	bQ = g
	cu = 0
	cv = i
	cw = j
	bR = k
	bS = l
bm:
	if bR == 0 {
		goto q
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hU {
		goto q
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hV
	if hV != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
q:
	if bS == 0 {
		goto r
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hW {
		goto r
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hX
	if hX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
r:
	cx = *(*int32)(unsafe.Add(a, uint32(bQ)+108))
	if cx == 0 {
		goto s
	}
	hY = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hY {
		goto s
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = hZ
	if hZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
s:
	h0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < h0 {
		goto R
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = h1
	if h1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
R:
	h2 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < h2 {
		ad = bQ
		ae = cu
		goto d
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = h3
	if h3 != 0 {
		ad = bQ
		ae = cu
		goto d
	}
	h4 = bQ
	h5 = cu
	h6 = cv
	goto L
ba:
	dk = l2
	goto bb
Q:
	if cB == 0 {
		goto bn
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dD = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dD {
		o = bV
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dD + 1
	o = bV
S:
	iq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if iq != 0 {
		goto bo
	}
	c = o
t:
	iJ = m.G9
	if c == iJ {
		goto T
	}
	iK = m.G10
	if c == iK {
		goto T
	}
	iL = m.G5
	if c != iL {
		goto bp
	}
T:
	iM = m.G9
	et = base.B2i32(c == iM)
bq:
	if et != 0 {
		goto br
	}
	cM = 0
	eu = m.Env.PyList_New(m, cM)
	a = m.M
	if eu == cM {
		goto bs
	}
	f = eu
	q = c
b:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F != 0 {
		goto bt
	}
	g = b
	h = 305
	i = d
	j = e
	k = q
	l = f
	goto a
bl:
	if cB < 2 {
		goto Q
	}
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[45])))
	dC = 0
	io = m.G40
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	Fn5932(m, ip, in, dC)
	a = m.M
	bO = dz
	bP = dC
	goto g
bh:
	if G == 0 {
		goto c
	}
	dA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dA {
		goto c
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dB
	if dB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
bu:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	bU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bU + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bU + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bU + 104833
	ij = m.G12
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = m.Env.PyErr_Format(m, ik, bU+104287, b)
	a = m.M
	goto c
P:
	if l2 < 1 {
		goto bu
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	dy = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dy {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dy + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bT
	H = bT
	goto p
bf:
	dp = l2
	goto bg
bn:
	dE = 0
	dF = m.Env.PyList_New(m, dE)
	a = m.M
	if dF != 0 {
		o = dF
		goto S
	}
	bO = 289
	bP = dE
	goto g
U:
	g = b
	h = 291
	i = d
	j = e
	k = o
	l = 0
	goto a
e:
	g = bI
	h = bJ
	i = bK
	j = bL
	k = bN
	l = bM
	goto a
h:
	if V == 0 {
		goto u
	}
	hP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hP {
		goto u
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hQ
	if hQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
u:
	if aa == 0 {
		bI = W
		bJ = X
		bK = Y
		bL = Z
		bM = ab
		bN = ac
		goto e
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hR {
		bI = W
		bJ = X
		bK = Y
		bL = Z
		bM = ab
		bN = ac
		goto e
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hS
	if hS != 0 {
		bI = W
		bJ = X
		bK = Y
		bL = Z
		bM = ab
		bN = ac
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	bI = W
	bJ = X
	bK = Y
	bL = Z
	bM = ab
	bN = ac
	goto e
V:
	hN = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < hN {
		V = cl
		W = cn
		X = co
		Y = cp
		Z = cq
		aa = cr
		ab = cs
		ac = ct
		goto h
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = hO
	if hO != 0 {
		V = cl
		W = cn
		X = co
		Y = cp
		Z = cq
		aa = cr
		ab = cs
		ac = ct
		goto h
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	V = cl
	W = cn
	X = co
	Y = cp
	Z = cq
	aa = cr
	ab = cs
	ac = ct
	goto h
i:
	if bD == 0 {
		V = bC
		W = b
		X = bE
		Y = d
		Z = e
		aa = bF
		ab = bG
		ac = bH
		goto h
	}
	cl = bC
	cm = bD
	cn = b
	co = bE
	cp = d
	cq = e
	cr = bF
	cs = bG
	ct = bH
	goto V
v:
	hL = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hL {
		bC = bv
		bD = bw
		bE = bx
		bF = by
		bG = bz
		bH = bA
		goto i
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hM
	if hM != 0 {
		bC = bv
		bD = bw
		bE = bx
		bF = by
		bG = bz
		bH = bA
		goto i
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	bC = bv
	bD = bw
	bE = bx
	bF = by
	bG = bz
	bH = bA
	goto i
j:
	if bu == 0 {
		bC = bo
		bD = bp
		bE = bq
		bF = br
		bG = bs
		bH = bt
		goto i
	}
	bv = bo
	bw = bp
	bx = bq
	by = br
	bz = bs
	bA = bt
	bB = bu
	goto v
k:
	hJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hJ {
		bo = am
		bp = an
		bq = ao
		br = ap
		bs = aq
		bt = ar
		bu = at
		goto j
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hK
	if hK != 0 {
		bo = am
		bp = an
		bq = ao
		br = ap
		bs = aq
		bt = ar
		bu = at
		goto j
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	bo = am
	bp = an
	bq = ao
	br = ap
	bs = aq
	bt = ar
	bu = at
	goto j
l:
	if bm == 0 {
		bo = bg
		bp = bh
		bq = bi
		br = bj
		bs = bk
		bt = bl
		bu = bn
		goto j
	}
	am = bg
	an = bh
	ao = bi
	ap = bj
	aq = bk
	ar = bl
	as = bm
	at = bn
	goto k
w:
	hH = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hH {
		bg = a7
		bh = a8
		bi = a9
		bj = ba
		bk = bb
		bl = bc
		bm = bd
		bn = bf
		goto l
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hI
	if hI != 0 {
		bg = a7
		bh = a8
		bi = a9
		bj = ba
		bk = bb
		bl = bc
		bm = bd
		bn = bf
		goto l
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	bg = a7
	bh = a8
	bi = a9
	bj = ba
	bk = bb
	bl = bc
	bm = bd
	bn = bf
	goto l
m:
	hF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hF {
		goto W
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hG
	if hG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
W:
	if a5 == 0 {
		bg = aY
		bh = aZ
		bi = a0
		bj = a1
		bk = a2
		bl = a3
		bm = a4
		bn = a6
		goto l
	}
	a7 = aY
	a8 = aZ
	a9 = a0
	ba = a1
	bb = a2
	bc = a3
	bd = a4
	be = a5
	bf = a6
	goto w
X:
	ck = 0
	aY = ck
	al = hz
	aZ = ck
	a0 = hA
	a1 = ck
	a2 = hB
	a3 = hC
	a4 = hD
	a5 = hE
	a6 = ck
	goto m
Y:
	hz = hu
	hA = hv
	hB = hw
	hC = hx
	hD = 0
	hE = hy
	goto X
f:
	hu = aU
	hv = aV
	hw = aW
	hx = aX
	hy = 0
	goto Y
Z:
	aU = J
	aV = 291
	aW = 0
	aX = o
	goto f
bo:
	dG = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[46])))
	cC = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[47])))
	is = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, ir, cC, is)
	a = m.M
	if au == 0 {
		goto bw
	}
	dH = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dH {
		I = au
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dH + 1
	I = au
aa:
	iw = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ix = m.G21
	if iw == ix {
		goto bx
	}
	dO = b + 116
	av = I
	af = 0
	dP = -2147483647
by:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	dQ = 0
	B = Fn5893(m, av, dO, dP, dQ)
	a = m.M
	if af == dQ {
		goto x
	}
	dR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dR {
		goto x
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dS
	if dS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	dT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dT {
		goto ab
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dU
	if dU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ab:
	dV = 291
	if B != 0 {
		goto bz
	}
	g = b
	h = dV
	i = d
	j = e
	k = o
	l = 0
	goto a
bw:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto bA
	}
	it = m.G16
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = m.Env.PyErr_GivenExceptionMatches(m, dI, iu)
	a = m.M
	if iv == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bA:
	dJ = Fn5901(m, cC)
	a = m.M
	if dJ == 0 {
		goto U
	}
	I = dJ
	goto aa
bx:
	cD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(I)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < dK {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = dK + 1
bB:
	dL = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < dL {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = dL + 1
bC:
	dM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dM {
		goto ac
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dN
	if dN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ac:
	dO = b + 112
	av = cD
	af = cE
	dP = 2
	goto by
bz:
	dW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dW {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dW + 1
bD:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cF
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	J = m.Env.PyObject_VectorcallMethod(m, iz, b+112, int32(-2147483647), cF)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dX {
		goto y
	}
	cG = dX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cG
	if cG != 0 {
		dZ = cG
		goto bE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dY {
		goto y
	}
	dZ = dY
bE:
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d0
	if d0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	if J == 0 {
		bI = b
		bJ = dV
		bK = d
		bL = e
		bM = cF
		bN = o
		goto e
	}
	d1 = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[46])))
	cH = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[47])))
	iB = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, iA, cH, iB)
	a = m.M
	if aw == 0 {
		goto bF
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d2 {
		K = aw
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = d2 + 1
	K = aw
ad:
	iF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	iG = m.G21
	if iF == iG {
		goto bG
	}
	ax = K
	d9 = b + 116
	ea = -2147483647
	ag = 0
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ag
	eb = 0
	C = Fn5893(m, ax, d9, ea, eb)
	a = m.M
	if ag == eb {
		goto z
	}
	ec = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ec {
		goto z
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ed
	if ed != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	ee = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ee {
		goto ae
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ef
	if ef != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ae:
	cK = 291
	if C != 0 {
		goto bI
	}
	aU = J
	aV = cK
	aW = 0
	aX = o
	goto f
bF:
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 == 0 {
		goto bJ
	}
	iC = m.G16
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_GivenExceptionMatches(m, d3, iD)
	a = m.M
	if iE == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	d4 = Fn5901(m, cH)
	a = m.M
	if d4 == 0 {
		goto Z
	}
	K = d4
	goto ad
bG:
	cI = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < d5 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = d5 + 1
bK:
	d6 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < d6 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = d6 + 1
bL:
	d7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d7 {
		goto af
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d8
	if d8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
af:
	ax = cI
	d9 = b + 112
	ea = 2
	ag = cJ
	goto bH
bI:
	eg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eg {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eg + 1
bM:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bW
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	ah = m.Env.PyObject_VectorcallMethod(m, iI, b+112, int32(-2147483647), bW)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eh {
		goto A
	}
	cL = eh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cL
	if cL != 0 {
		ej = cL
		goto bN
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ei {
		goto A
	}
	ej = ei
bN:
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ek
	if ek != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	if ah == 0 {
		aU = J
		aV = cK
		aW = bW
		aX = o
		goto f
	}
	bX = Fn6084(m, J, ah)
	a = m.M
	if bX == 0 {
		hz = J
		hA = cK
		hB = bW
		hC = o
		hD = ah
		hE = 0
		goto X
	}
	el = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < el {
		goto ag
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = em
	if em != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ag:
	en = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < en {
		goto ah
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eo
	if eo != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ah:
	ep = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ep {
		c = bX
		goto t
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eq
	if eq != 0 {
		c = bX
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	c = bX
	goto t
bp:
	er = 0
	es = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if er <= es {
		et = es
		goto bq
	}
	g = b
	h = 293
	i = d
	j = e
	k = c
	l = er
	goto a
ai:
	aU = t
	aV = 296
	aW = 0
	aX = c
	goto f
aj:
	hu = t
	hv = 296
	hw = 0
	hx = c
	hy = w
	goto Y
ak:
	ht = 0
	aY = b3
	al = t
	aZ = ht
	a0 = hp
	a1 = ht
	a2 = hq
	a3 = c
	a4 = hr
	a5 = w
	a6 = hs
	goto m
al:
	di = 0
	hp = 296
	hq = di
	hr = di
	hs = di
	goto ak
br:
	N = 0
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[48])))
	iP = m.Env.PyObject_HasAttrWithError(m, c, iO)
	a = m.M
	switch iP + 1 {
	case 0:
		g = b
		h = 295
		i = d
		j = e
		k = c
		l = N
		goto a
	case 1:
		goto bO
	default:
	}
	ev = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[46])))
	cN = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[49])))
	iR = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, iQ, cN, iR)
	a = m.M
	if ay == 0 {
		goto bP
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ew {
		t = ay
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ew + 1
	t = ay
am:
	fC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[46])))
	c2 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[47])))
	jE = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, jD, c2, jE)
	a = m.M
	if aH == 0 {
		goto bQ
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fD {
		w = aH
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = fD + 1
	w = aH
an:
	fG = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[46])))
	c3 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[50])))
	jJ = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, jI, c3, jJ)
	a = m.M
	if aI == 0 {
		goto bR
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fH {
		b3 = aI
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fH + 1
	b3 = aI
ao:
	fK = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[46])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[51])))
	jO = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, jN, c4, jO)
	a = m.M
	if aJ == 0 {
		goto bS
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fL {
		b4 = aJ
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fL + 1
	b4 = aJ
ap:
	fO = 296
	E = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if E != 0 {
		goto bT
	}
	fP = 0
	hp = fO
	hq = fP
	hr = fP
	hs = b4
	goto ak
bs:
	g = b
	h = 294
	i = d
	j = e
	k = c
	l = cM
	goto a
aq:
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
	f = gl
	q = gm
	goto b
bO:
	iV = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[52])))
	iX = m.Env.PyObject_HasAttrWithError(m, c, iW)
	a = m.M
	switch iX + 1 {
	case 0:
		g = b
		h = 298
		i = d
		j = e
		k = c
		l = N
		goto a
	case 1:
		goto bU
	default:
	}
	ez = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[46])))
	cO = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[49])))
	iZ = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, iY, cO, iZ)
	a = m.M
	if az == 0 {
		goto bV
	}
	eA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eA {
		p = az
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eA + 1
	p = az
ar:
	eW = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[46])))
	cS = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[53])))
	jd = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, jc, cS, jd)
	a = m.M
	if aC == 0 {
		goto bW
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eX {
		r = aC
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = eX + 1
	r = aC
as:
	e0 = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[46])))
	cT = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[50])))
	ji = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, jh, cT, ji)
	a = m.M
	if aD == 0 {
		goto bX
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < e1 {
		aE = aD
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = e1 + 1
	aE = aD
at:
	e4 = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[46])))
	cU = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[51])))
	jn = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, jm, cU, jn)
	a = m.M
	if aF == 0 {
		goto bY
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < e5 {
		bZ = aF
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = e5 + 1
	bZ = aF
au:
	D = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if D != 0 {
		goto bZ
	}
	cV = 0
	a7 = cV
	a8 = cV
	a9 = 299
	ba = aE
	bb = cV
	bc = c
	bd = r
	be = bZ
	bf = p
	goto w
bP:
	ex = m.Env.PyErr_Occurred(m)
	a = m.M
	if ex == 0 {
		goto av
	}
	iS = m.G16
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	iU = m.Env.PyErr_GivenExceptionMatches(m, ex, iT)
	a = m.M
	if iU != 0 {
		goto b0
	}
	g = b
	h = 296
	i = d
	j = e
	k = c
	l = N
	goto a
av:
	ey = Fn5901(m, cN)
	a = m.M
	if ey != 0 {
		t = ey
		goto am
	}
	g = b
	h = 296
	i = d
	j = e
	k = c
	l = N
	goto a
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto av
bU:
	eD = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[46])))
	cP = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[49])))
	i4 = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, i3, cP, i4)
	a = m.M
	if aA == 0 {
		goto b1
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eE {
		L = aA
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eE + 1
	L = aA
aw:
	i8 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	i9 = m.G21
	if i8 == i9 {
		goto b2
	}
	ai = 0
	aB = L
	eL = b + 116
	eM = -2147483646
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jb
	eN = 0
	bY = Fn5893(m, aB, eL, eM, eN)
	a = m.M
	if ai == eN {
		goto B
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eO {
		goto B
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eP
	if eP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
B:
	eQ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eQ {
		goto ax
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eR
	if eR != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ax:
	eS = 0
	if bY != 0 {
		goto b4
	}
	g = b
	h = 302
	i = d
	j = e
	k = c
	l = eS
	goto a
bV:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto ay
	}
	i0 = m.G16
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	i2 = m.Env.PyErr_GivenExceptionMatches(m, eB, i1)
	a = m.M
	if i2 != 0 {
		goto b5
	}
	g = b
	h = 299
	i = d
	j = e
	k = c
	l = N
	goto a
ay:
	eC = Fn5901(m, cO)
	a = m.M
	if eC != 0 {
		p = eC
		goto ar
	}
	g = b
	h = 299
	i = d
	j = e
	k = c
	l = N
	goto a
b5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
b1:
	eF = m.Env.PyErr_Occurred(m)
	a = m.M
	if eF == 0 {
		goto az
	}
	i5 = m.G16
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	i7 = m.Env.PyErr_GivenExceptionMatches(m, eF, i6)
	a = m.M
	if i7 != 0 {
		goto b6
	}
	g = b
	h = 302
	i = d
	j = e
	k = c
	l = N
	goto a
az:
	eG = Fn5901(m, cP)
	a = m.M
	if eG != 0 {
		L = eG
		goto aw
	}
	g = b
	h = 302
	i = d
	j = e
	k = c
	l = N
	goto a
b6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto az
b2:
	cQ = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(L)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < eH {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = eH + 1
b7:
	eI = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < eI {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = eI + 1
b8:
	eJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eJ {
		goto aA
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eK
	if eK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aA:
	ai = cR
	aB = cQ
	eL = b + 112
	eM = 3
	goto b3
b4:
	eT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eT {
		goto aB
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eU
	if eU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aB:
	eV = m.Env.PySequence_List(m, bY)
	a = m.M
	if eV != 0 {
		f = eV
		q = bY
		goto b
	}
	g = b
	h = 303
	i = d
	j = e
	k = bY
	l = eS
	goto a
aC:
	b2 = 0
	bv = b2
	bw = b2
	bx = 299
	by = b2
	bz = b2
	bA = c
	bB = p
	goto v
bW:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto b9
	}
	je = m.G16
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = m.Env.PyErr_GivenExceptionMatches(m, eY, jf)
	a = m.M
	if jg == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	eZ = Fn5901(m, cS)
	a = m.M
	if eZ == 0 {
		goto aC
	}
	r = eZ
	goto as
aD:
	b1 = 0
	am = b1
	an = b1
	ao = 299
	ap = b1
	aq = b1
	ar = c
	as = r
	at = p
	goto k
bX:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto ca
	}
	jj = m.G16
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	jl = m.Env.PyErr_GivenExceptionMatches(m, e2, jk)
	a = m.M
	if jl == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ca:
	e3 = Fn5901(m, cT)
	a = m.M
	if e3 == 0 {
		goto aD
	}
	aE = e3
	goto at
aE:
	c1 = 0
	am = c1
	an = c1
	ao = 299
	ap = aE
	aq = c1
	ar = c
	as = r
	at = p
	goto k
bY:
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto cb
	}
	jo = m.G16
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = m.Env.PyErr_GivenExceptionMatches(m, e6, jp)
	a = m.M
	if jq == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	e7 = Fn5901(m, cU)
	a = m.M
	if e7 == 0 {
		goto aE
	}
	bZ = e7
	goto au
bZ:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = bZ
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = aE
	e8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+52))
	fa = *(*int32)(unsafe.Add(a, uint32(e8)+56))
	if fa == 0 {
		goto aF
	}
	fb = *(*int32)(unsafe.Add(a, uint32(fa)+4))
	if fb == 0 {
		goto aF
	}
	jr = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, r, D)
	a = m.M
	P = jr
aG:
	if P != 0 {
		goto cc
	}
	cW = 0
	am = D
	an = cW
	ao = 299
	ap = cW
	aq = cW
	ar = c
	as = r
	at = p
	goto k
aF:
	if e9 == 0 {
		goto cd
	}
	js = *(*int32)(unsafe.Add(a, uint32(e9)+12))
	if js != 0 {
		jt = Fn5906(m, r, D)
		a = m.M
		P = jt
		goto aG
	}
cd:
	ju = Fn5907(m, r, D)
	a = m.M
	P = ju
	goto aG
cc:
	fc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fc {
		goto aH
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fd
	if fd != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aH:
	fe = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fe {
		goto aI
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ff
	if ff != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aI:
	jv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jw = m.G21
	if jv == jw {
		goto ce
	}
	aj = 0
	fk = b + 116
	fl = -2147483646
	aG = p
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	fm = 0
	s = Fn5893(m, aG, fk, fl, fm)
	a = m.M
	if aj == fm {
		goto C
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fn {
		goto C
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fo
	if fo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
C:
	fp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fp {
		goto aJ
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fq
	if fq != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aJ:
	fr = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fr {
		goto aK
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fs
	if fs != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aK:
	if s != 0 {
		goto cg
	}
	bO = 299
	bP = c
	goto g
ce:
	cX = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < fg {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = fg + 1
ch:
	fh = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fh {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fh + 1
ci:
	fi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fi {
		goto aL
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fj
	if fj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	aj = cY
	fk = b + 112
	fl = 3
	aG = cX
	goto cf
cg:
	ft = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ft {
		goto aM
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fu
	if fu != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aM:
	fv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fv {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fv + 1
cj:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cZ
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	v = m.Env.PyObject_VectorcallMethod(m, jy, b+112, int32(-2147483647), cZ)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fw {
		goto aN
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fx
	if fx != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aN:
	if v == 0 {
		g = b
		h = 300
		i = d
		j = e
		k = s
		l = cZ
		goto a
	}
	jz = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jA = m.G32
	if jz != jA {
		goto aO
	}
	jB = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, v)
	a = m.M
	if jB == 0 {
		goto aO
	}
	fy = *(*int32)(unsafe.Add(a, uint32(v)))
	if fy <= 1073741823 {
		goto ck
	}
	f = v
	q = s
	goto b
aP:
	if 1073741823 < c0 {
		f = b0
		q = s
		goto b
	}
	fB = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fB
	if fB != 0 {
		f = b0
		q = s
		goto b
	}
	gk = v
	gl = b0
	gm = s
	goto aq
aO:
	fA = m.Env.PySequence_List(m, v)
	a = m.M
	if fA != 0 {
		goto cl
	}
	aU = v
	aV = 300
	aW = 0
	aX = s
	goto f
ck:
	fz = fy + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = fz
	c0 = fz
	b0 = v
	goto aP
cl:
	jC = *(*int32)(unsafe.Add(a, uint32(v)))
	c0 = jC
	b0 = fA
	goto aP
bQ:
	fE = m.Env.PyErr_Occurred(m)
	a = m.M
	if fE == 0 {
		goto cm
	}
	jF = m.G16
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	jH = m.Env.PyErr_GivenExceptionMatches(m, fE, jG)
	a = m.M
	if jH == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	fF = Fn5901(m, c2)
	a = m.M
	if fF == 0 {
		goto ai
	}
	w = fF
	goto an
bR:
	fI = m.Env.PyErr_Occurred(m)
	a = m.M
	if fI == 0 {
		goto cn
	}
	jK = m.G16
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = m.Env.PyErr_GivenExceptionMatches(m, fI, jL)
	a = m.M
	if jM == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cn:
	fJ = Fn5901(m, c3)
	a = m.M
	if fJ == 0 {
		goto aj
	}
	b3 = fJ
	goto ao
bS:
	fM = m.Env.PyErr_Occurred(m)
	a = m.M
	if fM == 0 {
		goto co
	}
	jP = m.G16
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = m.Env.PyErr_GivenExceptionMatches(m, fM, jQ)
	a = m.M
	if jR == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	fN = Fn5901(m, c4)
	a = m.M
	if fN == 0 {
		goto al
	}
	b4 = fN
	goto ap
bT:
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = b4
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = b3
	fQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+52))
	fS = *(*int32)(unsafe.Add(a, uint32(fQ)+56))
	if fS == 0 {
		goto aQ
	}
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	if fT == 0 {
		goto aQ
	}
	jS = m.T0[fT].(func(*base.Module, int32, int32) int32)(m, w, E)
	a = m.M
	Q = jS
aR:
	if Q != 0 {
		goto cp
	}
	aK = 0
	aY = aK
	al = t
	aZ = aK
	a0 = fO
	a1 = E
	a2 = aK
	a3 = c
	a4 = aK
	a5 = w
	a6 = aK
	goto m
aQ:
	if fR == 0 {
		goto cq
	}
	jT = *(*int32)(unsafe.Add(a, uint32(fR)+12))
	if jT != 0 {
		jU = Fn5906(m, w, E)
		a = m.M
		Q = jU
		goto aR
	}
cq:
	jV = Fn5907(m, w, E)
	a = m.M
	Q = jV
	goto aR
cp:
	fU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fU {
		goto aS
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fV
	if fV != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aS:
	fW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fW {
		goto aT
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fX
	if fX != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aT:
	jW = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jX = m.G21
	if jW == jX {
		goto cr
	}
	aL = t
	ak = 0
	f2 = b + 116
	f3 = -2147483646
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ak
	f4 = 0
	u = Fn5893(m, aL, f2, f3, f4)
	a = m.M
	if ak == f4 {
		goto D
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f5 {
		goto D
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f6
	if f6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
D:
	f7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f7 {
		goto aU
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = f8
	if f8 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aU:
	f9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < f9 {
		goto aV
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ga
	if ga != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aV:
	if u != 0 {
		goto ct
	}
	bO = 296
	bP = c
	goto g
cr:
	c5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < fY {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = fY + 1
cu:
	fZ = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < fZ {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = fZ + 1
cv:
	f0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f0 {
		goto aW
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f1
	if f1 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aW:
	aL = c5
	ak = c6
	f2 = b + 112
	f3 = 3
	goto cs
ct:
	gb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gb {
		goto aX
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gc
	if gc != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aX:
	gd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gd {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gd + 1
cw:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c7
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	x = m.Env.PyObject_VectorcallMethod(m, jZ, b+112, int32(-2147483647), c7)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ge {
		goto aY
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gf
	if gf != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aY:
	if x == 0 {
		g = b
		h = 297
		i = d
		j = e
		k = u
		l = c7
		goto a
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	j1 = m.G32
	if j0 != j1 {
		goto aZ
	}
	j2 = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, x)
	a = m.M
	if j2 == 0 {
		goto aZ
	}
	gg = *(*int32)(unsafe.Add(a, uint32(x)))
	if gg <= 1073741823 {
		goto cx
	}
	f = x
	q = u
	goto b
a0:
	if 1073741823 < c9 {
		f = b5
		q = u
		goto b
	}
	gj = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gj
	if gj != 0 {
		f = b5
		q = u
		goto b
	}
	gk = x
	gl = b5
	gm = u
	goto aq
aZ:
	gi = m.Env.PySequence_List(m, x)
	a = m.M
	if gi != 0 {
		goto cy
	}
	c8 = 0
	cl = c8
	cm = x
	cn = b
	co = 297
	cp = d
	cq = e
	cr = c8
	cs = c8
	ct = u
	goto V
cx:
	gh = gg + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = gh
	c9 = gh
	b5 = x
	goto a0
cy:
	j3 = *(*int32)(unsafe.Add(a, uint32(x)))
	c9 = j3
	b5 = gi
	goto a0
bt:
	gn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gn {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gn + 1
cz:
	da = 0
	z = da
	A = da
	db = da
	gp = -1
cA:
	gq = gp + 1
	j4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j4 <= gq {
		goto cB
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = *(*int32)(unsafe.Add(a, uint32(j5+db)))
	gr = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gr {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = gr + 1
cC:
	gs = *(*int32)(unsafe.Add(a, uint32(n)+4))
	j6 = m.G31
	if gs == j6 {
		goto cD
	}
	j7 = m.G32
	if gs != j7 {
		goto cE
	}
	gt = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if gt != 2 {
		aM = gt
		goto a1
	}
	gu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gv {
		gw = gu
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = gv + 1
	j8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gw = j8
cF:
	dc = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(dc)))
	if gx <= 1073741823 {
		df = dc
		gD = b6
		gE = gx
		goto a2
	}
	aN = dc
	aO = b6
a3:
	gF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gF {
		S = aN
		T = aO
		goto n
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gG
	if gG == 0 {
		gM = aN
		gN = n
		gO = aO
		goto a4
	}
	S = aN
	T = aO
n:
	if A == 0 {
		goto E
	}
	gP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gP {
		goto E
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gQ
	if gQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
E:
	if z == 0 {
		goto F
	}
	gR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gR {
		goto F
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gS
	if gS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
F:
	kj = m.Env.PyDict_SetItem(m, F, T, S)
	a = m.M
	if kj == 0 {
		z = S
		A = T
		db = db + 4
		gp = gq
		goto cA
	}
	b8 = 0
	ce = b8
	cf = b8
	cg = b8
	ch = T
	ci = S
	cj = b8
cG:
	hk = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hk {
		aQ = ce
		aR = cf
		aS = cg
		U = ci
		aT = cj
		goto G
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = hl
	if hl != 0 {
		aQ = ce
		aR = cf
		aS = cg
		U = ci
		aT = cj
		goto G
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	aQ = ce
	aR = cf
	aS = cg
	U = ci
	aT = cj
G:
	if U == 0 {
		goto H
	}
	hm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hm {
		goto H
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hn
	if hn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
H:
	dh = 0
	ho = 305
	if aR == dh {
		a7 = aQ
		a8 = aS
		a9 = ho
		ba = dh
		bb = f
		bc = q
		bd = aT
		be = f
		bf = F
		goto w
	}
	aY = aQ
	al = aR
	aZ = aS
	a0 = ho
	a1 = dh
	a2 = f
	a3 = q
	a4 = aT
	a5 = f
	a6 = F
	goto m
I:
	if A == 0 {
		aQ = ca
		aR = cb
		aS = cc
		U = z
		aT = cd
		goto G
	}
	ce = ca
	cf = cb
	cg = cc
	ch = A
	ci = z
	cj = cd
	goto cG
o:
	hj = 0
	ca = b9
	cb = n
	cc = hj
	cd = hj
	goto I
a5:
	he = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < he {
		goto a6
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hf
	if hf != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a6:
	ks = Fn6026(m)
	a = m.M
	if ks != 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hd
	hg = m.G1
	if R != 0 {
		goto cI
	}
	hh = 21920
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hg + hh
	kt = m.G22
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_Format(m, ku, hg+45284, b+64)
	a = m.M
cH:
	hi = 0
	ca = 0
	cb = hi
	cc = R
	cd = hi
	goto I
cB:
	gT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gT {
		goto a7
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gU
	if gU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a7:
	if A == 0 {
		goto J
	}
	gV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gV {
		goto J
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gW
	if gW != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	if z == 0 {
		goto K
	}
	gX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gX {
		goto K
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gY
	if gY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
K:
	kk = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[55])))
	kl = *(*int32)(unsafe.Add(a, uint32(H)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(kl)+76))
	if g0 == 0 {
		goto cK
	}
	km = m.T0[g0].(func(*base.Module, int32, int32, int32) int32)(m, H, gZ, F)
	a = m.M
	g1 = km
cL:
	g2 = 0
	if g2 <= g1 {
		goto cM
	}
	g3 = 0
	bv = g3
	bw = g3
	bx = 305
	by = g2
	bz = f
	bA = q
	bB = F
	goto v
a4:
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
	S = gM
	T = gO
	goto n
cE:
	y = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if y != 0 {
		goto cN
	}
	b9 = 0
	goto o
a2:
	*(*int32)(unsafe.Add(a, uint32(df))) = gE + 1
	aN = df
	aO = gD
	goto a3
cO:
	b7 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	gB = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gB {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = gB + 1
cP:
	de = *(*int32)(unsafe.Add(a, uint32(n)+20))
	gC = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741824 <= gC {
		aN = de
		aO = b7
		goto a3
	}
	df = de
	gD = b7
	gE = gC
	goto a2
a1:
	if aM < 3 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	j9 = m.G1
	ka = m.G22
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_Format(m, kb, j9+104371, b+32)
	a = m.M
	b9 = 0
	goto o
cD:
	gy = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if gy == 2 {
		goto cO
	}
	aM = gy
	goto a1
cQ:
	dd = 0
	if aM < dd {
		b9 = dd
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	gz = m.G1
	if aM == 1 {
		goto cR
	}
	gA = 21920
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gz + gA
	kd = m.G22
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, gz+45284, b+48)
	a = m.M
	b9 = dd
	goto o
cR:
	gA = 104833
	goto cS
cN:
	gH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gH {
		goto a8
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gI
	if gI != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a8:
	kg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(kg)+112))
	R = m.T0[dg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if R == 0 {
		hd = 0
		goto a5
	}
	aP = m.T0[dg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aP == 0 {
		hd = 1
		goto a5
	}
	gJ = 0
	kh = m.T0[dg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	ki = Fn6023(m, kh, 2)
	a = m.M
	if ki < gJ {
		ca = aP
		cb = gJ
		cc = R
		cd = y
		goto I
	}
	gK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gK {
		S = aP
		T = R
		goto n
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gL
	if gL != 0 {
		S = aP
		T = R
		goto n
	}
	gM = aP
	gN = y
	gO = R
	goto a4
cK:
	kn = m.Env.PyObject_SetAttr(m, H, gZ, F)
	a = m.M
	g1 = kn
	goto cL
cM:
	g4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g4 {
		goto a9
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g5
	if g5 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a9:
	ko = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[56])))
	kp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(kp)+76))
	if g7 == 0 {
		goto cT
	}
	kq = m.T0[g7].(func(*base.Module, int32, int32, int32) int32)(m, H, g6, f)
	a = m.M
	g8 = kq
cU:
	if 0 <= g8 {
		goto cV
	}
	g = b
	h = 306
	i = d
	j = e
	k = q
	l = f
	goto a
cT:
	kr = m.Env.PyObject_SetAttr(m, H, g6, f)
	a = m.M
	g8 = kr
	goto cU
cV:
	g9 = m.G5
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < ha {
		hc = g9
		goto cW
	}
	hb = m.G5
	*(*int32)(unsafe.Add(a, uint32(hb))) = ha + 1
	hc = hb
cW:
	bQ = b
	cu = hc
	cv = d
	cw = e
	bR = q
	bS = f
	goto bm
cI:
	hh = 104833
	goto cJ
}
func Fn8322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hh, b, cY, hi, bQ, bR, cZ, bS, c0, hj, hk, c1, hl, c2, hm, c3 int32
	var bT, hn, bq, ho, hp, hq, br, c4, c5, bs, c6, bU, bV, c7, hr, c8 int32
	var hs, c9, x, n, ar, ht, d, as, hu, da, db, dc, hv, hw, hx, bt int32
	var dd, de, df, bW, bX, aO, dg, dh, di, hy, hz, hA, dj, dk, dl, dm int32
	var bY, R, dn, do, hB, hC, bZ, dp, dq, hD, at, b0, o, aP, dr, N int32
	var O, hE, hF, hG, hH, hI, b1, ds, hJ, dt, b2, du, hK, dv, dw, hL int32
	var b3, hM, b4, dx, hN, b5, hO, hP, b6, dy, dz, b7, dA, hQ, bu, dB int32
	var dC, aQ, s, b8, dD, dE, hR, hS, b9, aR, ca, dF, hT, au, dG, dH int32
	var dI, cb, V, hU, cc, hV, hW, dJ, dK, dL, hX, hY, dM, cd, dN, dO int32
	var dP, hZ, h0, dQ, aS, dR, dS, av, h1, h2, aw, dT, dU, h3, h4, dV int32
	var bv, h5, h6, bw, dW, y, h7, h8, dX, ce, dY, cf, dZ, d0, d1, h9 int32
	var cg, t, d2, d3, d4, r, d5, d6, d7, d8, ia, ib, I, d9, ea, ch int32
	var eb, ec, ic, id, ci, ed, cj, ee, ef, eg, eh, ei, ie, ig, ck, ej int32
	var ek, bx, P, ih, cl, ii, ij, el, em, S, ax, ay, en, eo, aT, ep int32
	var eq, er, es, cm, et, eu, ev, f, g, k, ik, il, im, in, ew, io int32
	var ip, l, cn, ex, ey, iq, ir, is, ez, eA, eB, it, eC, iu, eD, iv int32
	var iw, u, ix, W, iy, co, eE, iz, iA, iB, aU, cp, eF, cq, eG, eH int32
	var eI, eJ, aV, eK, cr, cs, ct, iC, iD, cu, eL, iE, iF, cv, eM, iG int32
	var iH, aW, eN, by, aX, eO, eP, iI, eQ, iJ, eR, iK, iL, h, iM, eS int32
	var eT, iN, iO, iP, iQ, eU, iR, eV, cw, iS, eW, eX, iT, iU, iV, eY int32
	var iW, eZ, iX, aY, e0, e1, e2, e3, z, iY, iZ, e4, e5, e6, e7, i0 int32
	var cx, bz, e8, J, cy, T, e9, i1, cz, fa, i2, i3, fb, i4, fc, fd int32
	var cA, fe, ff, fg, fh, i, j, i5, fi, i6, fj, i7, i8, c, fk, i9 int32
	var ja, jb, fl, fm, fn, fo, fp, jc, jd, fq, K, fr, fs, ft, je, jf int32
	var jg, jh, fu, fv, fw, fx, fy, fz, cB, ji, jj, az, fA, fB, fC, jk int32
	var jl, fD, fE, fF, jm, fG, jn, fH, jo, jp, X, jq, jr, e, fI, fJ int32
	var fK, js, bA, jt, ju, jv, fL, jw, fM, fN, jx, jy, jz, jA, fO, fP int32
	var jB, fQ, fR, jC, fS, jD, fT, jE, fU, jF, jG, jH, jI, jJ, jK, jL int32
	var jM, jN, jO, jP, jQ, fV, jR, fW, fX, fY, fZ, jS, f0, f1, jT, jU int32
	var f2, jV, f3, f4, jW, jX, jY, q, jZ, cC, bB, f5, aA, f6, f7, p int32
	var f8, f9, j0, j1, ga, cD, gb, gc, A, gd, j2, cE, ge, j3, j4, gf int32
	var gg, bC, gh, j5, j6, gi, gj, aB, j7, gk, j8, gl, j9, ka, gm, gn int32
	var gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, cF, cG, cH, cI, cJ, cK int32
	var gz, gA, aZ, a0, a1, a2, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int32
	var aC, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, gL, U, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, gM, gN, a3, a4, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, gO, gP, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, gQ, aj, B int32
	var v, C, D, w, L, E, F, G, H, bD, gR, gS, bE, gT, gU, gV int32
	var gW, gX, cW, bF, bG, bH, bI, bJ, bK, bL, bM, bN, gY, gZ, ak, al int32
	var Q, am, an, ao, ap, aq, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9 int32
	var ha, hb, bO, hc, hd, bP, he, hf, bo, bp int32
	var kb int64
	var kc, kd, ke, kf, hg, cX, kg float64
	_, _, _, _ = hq, hu, hx, jN
	hh = m.G0
	b = hh - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	cY = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hi
	kb = *(*int64)(unsafe.Add(a, uint32(cY)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = kb
	if l3 == 0 {
		goto aa
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bQ < 0 {
		goto z
	}
	if bQ == 0 {
		goto aa
	}
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto ac
	case 2:
		goto aQ
	default:
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 15053
	hu = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aS
	}
	da = as + 5130
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = da
	if l2 < 1 {
		goto aU
	}
	db = 2
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = db
	if l2 < 1 {
		goto aW
	}
	dc = as + 21920
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dc
	hv = m.G12
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = m.Env.PyErr_Format(m, hw, as+104287, b)
	a = m.M
i:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bt == 0 {
		goto A
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dd {
		goto A
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = de
	if de != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
A:
	df = m.G1
	Fn8105(m, df+15024, 58, df+1715)
	a = m.M
	bo = 0
	bp = b
j:
	m.G0 = bp + 112
	return bo
k:
	if am == 0 {
		goto B
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g0 {
		goto B
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g1
	if g1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
B:
	if ak == 0 {
		goto C
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < g2 {
		goto C
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = g3
	if g3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
C:
	if an == 0 {
		goto D
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < g4 {
		goto D
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = g5
	if g5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
D:
	if ap == 0 {
		goto E
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < g6 {
		goto E
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = g7
	if g7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
E:
	if ao == 0 {
		goto F
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < g8 {
		goto F
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = g9
	if g9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
F:
	if aq == 0 {
		goto G
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ha {
		goto G
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hb
	if hb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
G:
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	if bO == 0 {
		goto H
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hc {
		goto H
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hd
	if hd != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
H:
	bP = *(*int32)(unsafe.Add(a, uint32(Q)+92))
	if bP == 0 {
		bo = al
		bp = Q
		goto j
	}
	he = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < he {
		bo = al
		bp = Q
		goto j
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hf
	if hf != 0 {
		bo = al
		bp = Q
		goto j
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	bo = al
	bp = Q
	goto j
ad:
	gY = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gY {
		ak = bF
		al = bG
		Q = bH
		am = bI
		an = bK
		ao = bL
		ap = bM
		aq = bN
		goto k
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gZ
	if gZ != 0 {
		ak = bF
		al = bG
		Q = bH
		am = bI
		an = bK
		ao = bL
		ap = bM
		aq = bN
		goto k
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	ak = bF
	al = bG
	Q = bH
	am = bI
	an = bK
	ao = bL
	ap = bM
	aq = bN
	goto k
b:
	bD = *(*int32)(unsafe.Add(a, uint32(v)+100))
	if bD == 0 {
		goto I
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gR {
		goto I
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gS
	if gS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
I:
	bE = *(*int32)(unsafe.Add(a, uint32(v)+96))
	if bE == 0 {
		goto J
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gT {
		goto J
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gU
	if gU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
J:
	if w == 0 {
		goto K
	}
	gV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gV {
		goto K
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gW
	if gW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	gX = m.G1
	Fn8105(m, gX+15024, L, gX+1715)
	a = m.M
	cW = 0
	if D == cW {
		ak = B
		al = cW
		Q = v
		am = C
		an = E
		ao = F
		ap = G
		aq = H
		goto k
	}
	bF = B
	bG = cW
	bH = v
	bI = C
	bJ = D
	bK = E
	bL = F
	bM = G
	bN = H
	goto ad
ae:
	aj = 0
	B = aj
	v = b
	C = aj
	D = aj
	w = ar
	L = gQ
	E = aj
	F = aj
	G = aj
	H = aj
	goto b
d:
	B = be
	v = bg
	C = bh
	D = bf
	w = bi
	L = bj
	E = bk
	F = bl
	G = bm
	H = bn
	goto b
l:
	gO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gO {
		be = aD
		bf = aE
		bg = aF
		bh = aH
		bi = aI
		bj = aJ
		bk = aK
		bl = aL
		bm = aM
		bn = aN
		goto d
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gP
	if gP != 0 {
		be = aD
		bf = aE
		bg = aF
		bh = aH
		bi = aI
		bj = aJ
		bk = aK
		bl = aL
		bm = aM
		bn = aN
		goto d
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	be = aD
	bf = aE
	bg = aF
	bh = aH
	bi = aI
	bj = aJ
	bk = aK
	bl = aL
	bm = aM
	bn = aN
	goto d
m:
	if a5 == 0 {
		B = a3
		v = a4
		C = a6
		D = a7
		w = a8
		L = a9
		E = ba
		F = bb
		G = bc
		H = bd
		goto b
	}
	aD = a3
	aE = a7
	aF = a4
	aG = a5
	aH = a6
	aI = a8
	aJ = a9
	aK = ba
	aL = bb
	aM = bc
	aN = bd
	goto l
e:
	gM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gM {
		a3 = Y
		a4 = b
		a5 = aa
		a6 = ab
		a7 = ac
		a8 = ad
		a9 = ae
		ba = af
		bb = ag
		bc = ah
		bd = ai
		goto m
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gN
	if gN != 0 {
		a3 = Y
		a4 = b
		a5 = aa
		a6 = ab
		a7 = ac
		a8 = ad
		a9 = ae
		ba = af
		bb = ag
		bc = ah
		bd = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	a3 = Y
	a4 = b
	a5 = aa
	a6 = ab
	a7 = ac
	a8 = ad
	a9 = ae
	ba = af
	bb = ag
	bc = ah
	bd = ai
	goto m
af:
	U = 0
	Y = U
	Z = d
	aa = U
	ab = U
	ac = gL
	ad = U
	ae = 64
	af = U
	ag = U
	ah = U
	ai = U
	goto e
ag:
	if cM == 0 {
		a3 = cL
		a4 = b
		a5 = cN
		a6 = cO
		a7 = cP
		a8 = cQ
		a9 = cR
		ba = cS
		bb = cT
		bc = cU
		bd = cV
		goto m
	}
	Y = cL
	Z = cM
	aa = cN
	ab = cO
	ac = cP
	ad = cQ
	ae = cR
	af = cS
	ag = cT
	ah = cU
	ai = cV
	goto e
n:
	aC = 0
	cL = aC
	cM = d
	cN = o
	cO = aC
	cP = aC
	cQ = ep
	cR = 64
	cS = aC
	cT = aC
	cU = aC
	cV = eq
	goto ag
ah:
	cL = gB
	cM = gC
	cN = gD
	cO = gE
	cP = d
	cQ = gF
	cR = gG
	cS = gH
	cT = gI
	cU = gJ
	cV = gK
	goto ag
o:
	ik = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[59])))
	im = m.Env.PyObject_GetOptionalAttr(m, n, il, b+72)
	a = m.M
	if im != 0 {
		goto aY
	}
	in = m.G5
	ew = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < ew {
		goto aZ
	}
	io = m.G5
	*(*int32)(unsafe.Add(a, uint32(io))) = ew + 1
aZ:
	ip = m.G5
	i = 0
	j = ip
c:
	i5 = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[60])))
	i6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if fj == 0 {
		goto a0
	}
	i7 = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, n, fi)
	a = m.M
	c = i7
a1:
	if c != 0 {
		goto a2
	}
	B = f
	v = b
	C = g
	D = d
	w = ar
	L = 78
	E = k
	F = i
	G = j
	H = 0
	goto b
ai:
	*(*int32)(unsafe.Add(a, uint32(cm))) = et + 1
	f = cm
	g = eu
	k = ev
	goto o
a3:
	if d != 0 {
		goto a4
	}
	gQ = 64
	goto ae
a5:
	bW = m.G9
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < bX {
		f = bW
		g = bW
		k = 0
		goto o
	}
	aO = m.G9
	dg = bX + 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dg
	dh = 0
	if bX != 1073741823 {
		cm = aO
		et = dg
		eu = aO
		ev = dh
		goto ai
	}
	f = aO
	g = aO
	k = dh
	goto o
p:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	ht = m.G5
	d = m.Env.PyList_New(m, ar)
	a = m.M
	if x != ht {
		goto a3
	}
	if d != 0 {
		goto a5
	}
	gQ = 60
	goto ae
aa:
	switch l2 + -1 {
	case 0:
		bU = 0
		goto aj
	case 1:
		goto a6
	default:
		goto aR
	}
z:
	br = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if br == 0 {
		goto i
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c4 {
		goto i
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = c5
	if c5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	goto i
ab:
	hj = m.G1
	hk = Fn8316(m, l3, l1+l2<<2, b+72, b+88, l2, bQ, hj+15053)
	a = m.M
	if hk < 0 {
		goto z
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if c1 != 0 {
		bT = c1
		goto a7
	}
	hl = m.G5
	c2 = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < c2 {
		goto a8
	}
	hm = m.G5
	*(*int32)(unsafe.Add(a, uint32(hm))) = c2 + 1
a8:
	c3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c3
	bT = c3
a7:
	if l2 != 0 {
		x = bT
		goto p
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if hn != 0 {
		x = bT
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq + 15053
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq + 104833
	ho = m.G12
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = m.Env.PyErr_Format(m, hp, bq+104287, b+48)
	a = m.M
	goto z
ac:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)))
	c0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < c0 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = c0 + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bS
	goto ab
aQ:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cZ {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cZ + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bR
	goto ac
aj:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < c7 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = c7 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	if bU != 0 {
		x = bU
		goto p
	}
	hr = m.G5
	c8 = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < c8 {
		goto bc
	}
	hs = m.G5
	*(*int32)(unsafe.Add(a, uint32(hs))) = c8 + 1
bc:
	c9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c9
	x = c9
	goto p
a6:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c6 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = c6 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs
	bU = bs
	goto aj
aS:
	da = as + 5883
	goto aT
aU:
	db = 1
	goto aV
aW:
	dc = as + 104833
	goto aX
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hy = m.G33
	hz = m.G11
	hA = m.G1
	dj = base.B2i32(di != hz) & base.B2i32(di != hy)
	if dj != 0 {
		goto be
	}
	dk = m.Env.PyDict_Size(m, x)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dl {
		o = x
		aP = dk
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dl + 1
	o = x
	aP = dk
q:
	dr = 0
	N = dr
	O = dr
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if dj != 0 {
		goto bf
	}
	hE = m.Env.PyDict_Size(m, o)
	a = m.M
	if aP == hE {
		goto bg
	}
	hF = m.G1
	hG = m.G6
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	m.Env.PyErr_SetString(m, hH, hF+39568)
	a = m.M
	bu = -1
L:
	switch bu + 1 {
	case 0:
		goto r
	case 1:
		goto M
	default:
	}
al:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if N == 0 {
		goto N
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d2 {
		goto N
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d3
	if d3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d4
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if O == d4 {
		goto O
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d5 {
		goto O
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d6
	if d6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d7 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = d7 + 1
bh:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d8
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	I = m.Env.PyObject_VectorcallMethod(m, ib, b+72, int32(-2147483647), d8)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d9 {
		goto am
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ea
	if ea != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
am:
	ch = 0
	if I == ch {
		S = t
		ax = r
		ay = ch
		goto f
	}
	eb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eb {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = eb + 1
bi:
	ec = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	ci = m.Env.PyObject_VectorcallMethod(m, id, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ci
	ed = *(*int32)(unsafe.Add(a, uint32(I)))
	if ed < 1073741824 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
P:
	if ci == 0 {
		S = t
		ax = r
		ay = ch
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	eh = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eh {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eh + 1
bk:
	ei = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	ck = m.Env.PyObject_VectorcallMethod(m, ig, b+72, int32(-2147483646), int32(0))
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ej {
		goto an
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ek
	if ek != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bx
	if ck == bx {
		S = t
		ax = r
		ay = bx
		goto f
	}
	P = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	if P != 0 {
		goto bl
	}
	S = t
	ax = r
	ay = ck
f:
	en = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < en {
		goto ao
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eo
	if eo != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ao:
	aT = ax
	ep = ay
bm:
	eq = 0
	if aT == eq {
		goto n
	}
	er = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < er {
		goto n
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = es
	if es != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	goto n
be:
	dm = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[64])))
	if dm == 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	bY = 0
	R = m.Env.PyObject_VectorcallMethod(m, dm, b+72, int32(-2147483647), bY)
	a = m.M
	if R != 0 {
		goto bo
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dn
	gL = dn
	goto af
s:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	b0 = 0
	if at == b0 {
		gL = b0
		goto af
	}
	o = at
	aP = b0
	goto q
bn:
	hD = m.Env.PyObject_GetIter(m, x)
	a = m.M
	at = hD
	goto s
bo:
	do = *(*int32)(unsafe.Add(a, uint32(R)+4))
	hB = m.G31
	if do == hB {
		o = R
		aP = bY
		goto q
	}
	hC = m.G32
	if do == hC {
		o = R
		aP = bY
		goto q
	}
	bZ = m.Env.PyObject_GetIter(m, R)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dp {
		at = bZ
		goto s
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dq
	if dq != 0 {
		at = bZ
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	at = bZ
	goto s
bp:
	S = t
	ax = r
	ay = bx
	goto f
r:
	cg = 0
	if N == cg {
		aT = O
		ep = cg
		goto bm
	}
	S = N
	ax = O
	ay = cg
	goto f
t:
	h7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(h7)+87)))
	if h8&4 == 0 {
		goto bq
	}
	dX = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if dX != 2 {
		goto br
	}
	ce = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dY {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dY + 1
bs:
	cf = *(*int32)(unsafe.Add(a, uint32(y)+20))
	dZ = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dZ {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dZ + 1
bt:
	d0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < d0 {
		goto ap
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = d1
	if d1 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ce
	goto al
M:
	dB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dB {
		goto aq
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dC
	if dC != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aq:
	Fn8067(m, N)
	a = m.M
	Fn8067(m, O)
	a = m.M
	aQ = 0
	s = m.Env.PyList_New(m, aQ)
	a = m.M
	if s == aQ {
		dR = aQ
		dS = aQ
		goto ar
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b8 {
		dE = b8
		goto bu
	}
	dD = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = dD
	dE = dD
bu:
	hR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= hR {
		goto bv
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dM = 0
	cd = dE
	dN = hS
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dN
	if 1073741823 < cd {
		goto as
	}
	dO = cd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dO
	if dO != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
as:
	Fn8067(m, dM)
	a = m.M
	dP = 0
	hZ = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[65])))
	dQ = m.Env.PySequence_Contains(m, s, h0)
	a = m.M
	if dP <= dQ {
		goto bx
	}
	aS = 0
	B = aS
	v = b
	C = aS
	D = d
	w = aS
	L = 66
	E = s
	F = aS
	G = aS
	H = dP
	goto b
bf:
	dw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hL = m.G31
	if dw != hL {
		goto by
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if hM <= b3 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b3 + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(o+16+b3<<2)))
	dx = *(*int32)(unsafe.Add(a, uint32(b4)))
	if dx < 1073741824 {
		dz = dx
		b7 = b4
		goto at
	}
	y = b4
	goto t
bg:
	hI = m.Env.PyDict_Next(m, o, b+104, b+72, b+108)
	a = m.M
	if hI == 0 {
		bu = 0
		goto L
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ds = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ds {
		dt = b1
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = ds + 1
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dt = hJ
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dt
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	du = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < du {
		dv = b2
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = du + 1
	hK = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dv = hK
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dv
	bu = 1
	goto L
bB:
	dA = m.Env.PyIter_Next(m, o)
	a = m.M
	if dA != 0 {
		y = dA
		goto t
	}
	hQ = Fn8323(m)
	a = m.M
	bu = hQ
	goto L
at:
	*(*int32)(unsafe.Add(a, uint32(b7))) = dz + 1
	y = b7
	goto t
by:
	hN = m.G32
	if dw != hN {
		goto bB
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	hO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if hO <= b5 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b5 + 1
	hP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(hP+b5<<2)))
	dy = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741824 <= dy {
		y = b6
		goto t
	}
	dz = dy
	b7 = b6
	goto at
bx:
	h1 = m.G9
	h2 = m.G10
	if dQ != 0 {
		goto bC
	}
	aw = h1
bD:
	dT = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dT {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dT + 1
bE:
	dU = 0
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[66])))
	dV = m.Env.PySequence_Contains(m, s, h4)
	a = m.M
	if dU <= dV {
		goto bF
	}
	bv = 0
	B = bv
	v = b
	C = aw
	D = d
	w = bv
	L = 67
	E = s
	F = bv
	G = bv
	H = dU
	goto b
ar:
	Fn8067(m, dR)
	a = m.M
	av = 0
	gB = av
	gC = s
	gD = dS
	gE = av
	gF = av
	gG = 65
	gH = av
	gI = av
	gJ = av
	gK = aQ
	goto ah
au:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	dR = au
	dS = d
	goto ar
bv:
	b9 = 0
	aR = b9
	ca = b9
	dF = b9
bG:
	hT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(hT+ca)))
	dG = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dG {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dG + 1
bH:
	if aR == 0 {
		goto Q
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dH {
		goto Q
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dI
	if dI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
Q:
	cb = 0
	V = Fn8324(m, au, cb, cb)
	a = m.M
	if V == cb {
		goto au
	}
	hU = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if hU <= cc {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cc + 1
	hV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(hV+cc<<2))) = V
bJ:
	dL = dF + 1
	hX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dL < hX {
		aR = au
		ca = ca + 4
		dF = dL
		goto bG
	}
	hY = *(*int32)(unsafe.Add(a, uint32(d)))
	dM = au
	cd = hY
	dN = 0
	goto bw
bI:
	hW = m.Env.PyList_Append(m, s, V)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dJ {
		goto av
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dK
	if dK != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
av:
	if hW != 0 {
		goto au
	}
	goto bJ
bC:
	aw = h2
	goto bD
bF:
	h5 = m.G9
	h6 = m.G10
	if dV != 0 {
		goto bK
	}
	bw = h5
bL:
	dW = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dW {
		f = bw
		g = aw
		k = s
		goto o
	}
	cm = bw
	et = dW
	eu = aw
	ev = s
	goto ai
bK:
	bw = h6
	goto bL
bq:
	h9 = Fn8326(m, y, b+100, b+96)
	a = m.M
	if h9 == 0 {
		goto al
	}
	goto r
br:
	if dX < 0 {
		goto r
	}
	Fn8325(m, y)
	a = m.M
	goto r
bj:
	cj = ed + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cj
	if cj == 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ef = cj
bN:
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eg
	if eg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto P
bM:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	ee = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ee {
		goto P
	}
	ef = ee
	goto bN
bl:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = ck
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	ih = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(ih <= cl) {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = cl + 1
		ii = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(ii+cl<<2))) = P
		N = t
		O = r
		goto ak
	}
	ij = m.Env.PyList_Append(m, d, P)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < el {
		goto aw
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = em
	if em != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aw:
	if ij == 0 {
		N = t
		O = r
		goto ak
	}
	goto bp
g:
	B = f
	v = b
	C = g
	D = d
	w = 0
	L = aZ
	E = k
	F = a0
	G = a1
	H = a2
	goto b
ax:
	gA = 0
	aZ = 73
	a0 = gA
	a1 = l
	a2 = gA
	goto g
R:
	gz = 0
	Y = f
	Z = cH
	aa = gz
	ab = g
	ac = d
	ad = cI
	ae = cJ
	af = k
	ag = cK
	ah = l
	ai = gz
	goto e
S:
	cH = cF
	cI = 0
	cJ = 73
	cK = cG
	goto R
ay:
	aZ = 75
	a0 = 0
	a1 = l
	a2 = e2
	goto g
aY:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		cn = 0
		B = f
		v = b
		C = g
		D = d
		w = ar
		L = 69
		E = k
		F = cn
		G = cn
		H = cn
		goto b
	}
	ex = 0
	ey = m.G5
	if l == ey {
		i = ex
		j = ey
		goto c
	}
	iq = m.G9
	if g == iq {
		goto bO
	}
	ir = m.G10
	if g != ir {
		goto bP
	}
bO:
	is = m.G9
	eB = base.B2i32(g == is)
bQ:
	if eB == 0 {
		i = ex
		j = l
		goto c
	}
	it = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[67])))
	iu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(iu)+72))
	if eD == 0 {
		goto bR
	}
	iv = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, n, eC)
	a = m.M
	u = iv
bS:
	if u == 0 {
		goto ax
	}
	ix = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[68])))
	iy = m.G5
	if W == iy {
		goto az
	}
	co = 0
	if u == W {
		aX = co
		goto h
	}
	eE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iz = m.G29
	if eE != iz {
		goto bT
	}
	iA = Fn8327(m, u, W)
	a = m.M
	cv = iA
bU:
	eM = 0
	if eM <= cv {
		aX = cv
		goto h
	}
	cF = u
	cG = eM
	goto S
bP:
	ez = 0
	eA = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ez <= eA {
		eB = eA
		goto bQ
	}
	aZ = 72
	a0 = 0
	a1 = l
	a2 = ez
	goto g
bR:
	iw = m.Env.PyObject_GetAttr(m, n, eC)
	a = m.M
	u = iw
	goto bS
h:
	eO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eO {
		goto aA
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eP
	if eP != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aA:
	if aX == 0 {
		goto bV
	}
	i = 0
	j = l
	goto c
u:
	aX = int32(uint32(by) >> 31)
	goto h
T:
	if aW == 0 {
		aX = co
		goto h
	}
	if aU&2 != 0 {
		goto bW
	}
	eN = aW
bX:
	by = eN
	goto u
bY:
	iG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aW = iG - iH
	goto T
az:
	iE = m.Env.PyObject_RichCompare(m, u, W, int32(0))
	a = m.M
	iF = Fn8328(m, iE)
	a = m.M
	cv = iF
	goto bU
bT:
	iB = m.G28
	if eE != iB {
		goto az
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if aU != cp {
		goto bZ
	}
	aV = int32(uint32(aU) >> 3)
b0:
	if aV == 0 {
		aX = co
		goto h
	}
	if aV == 1 {
		goto bY
	}
	eK = aV<<2 + 8
	cr = aV
	cs = u + eK
	ct = W + eK
b1:
	iC = *(*int32)(unsafe.Add(a, uint32(cs)))
	iD = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = iC - iD
	if uint32(cr) < 2 {
		aW = cu
		goto T
	}
	eL = -4
	if cu == 0 {
		cr = cr + -1
		cs = cs + eL
		ct = ct + eL
		goto b1
	}
	aW = cu
	goto T
bZ:
	eF = 3
	cq = aU & eF
	eG = cp & eF
	if !(uint32(cq) <= uint32(eG)) {
		by = -1
		goto u
	}
	if !(uint32(eG) <= uint32(cq)) {
		by = 1
		goto u
	}
	eH = 3
	eI = int32(uint32(aU) >> (uint(eH) % 32))
	eJ = (eI - int32(uint32(cp)>>(uint(eH)%32))) * (1 - cq)
	if eJ != 0 {
		by = eJ
		goto u
	}
	aV = eI
	goto b0
bW:
	eN = 0 - aW
	goto bX
bV:
	iI = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[67])))
	iJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(iJ)+72))
	if eR == 0 {
		goto b2
	}
	iK = m.T0[eR].(func(*base.Module, int32, int32) int32)(m, n, eQ)
	a = m.M
	h = iK
b3:
	if h == 0 {
		goto ax
	}
	iM = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[69])))
	if h == eS {
		goto aB
	}
	eT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iN = m.G28
	if eT != iN {
		goto b4
	}
	iO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if iO&-6 != 8 {
		goto b5
	}
	iP = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cw = base.B2i32(iP == 204)
aC:
	if cw != 0 {
		goto aB
	}
b5:
	iS = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[70])))
	if h != eW {
		goto b6
	}
	aY = 1
v:
	e0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e0 {
		goto aD
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e1
	if e1 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aD:
	if aY == 0 {
		goto b7
	}
	i = 0
	j = l
	goto c
b2:
	iL = m.Env.PyObject_GetAttr(m, n, eQ)
	a = m.M
	h = iL
	goto b3
aE:
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
	i = fh
	j = l
	goto c
aB:
	cA = 0
	fe = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fe {
		i = cA
		j = l
		goto c
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ff
	if ff != 0 {
		i = cA
		j = l
		goto c
	}
	fg = h
	fh = cA
	goto aE
b4:
	iQ = m.G29
	if eT == iQ {
		kc = *(*float64)(unsafe.Add(a, uint32(h)+8))
		cw = base.F64_eq(kc, float64(204))
		goto aC
	}
	eU = 0
	iR = m.Env.PyObject_RichCompare(m, h, eS, int32(2))
	a = m.M
	eV = Fn8328(m, iR)
	a = m.M
	if eV < eU {
		cF = h
		cG = eU
		goto S
	}
	cw = eV
	goto aC
b6:
	eX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iT = m.G28
	if eX != iT {
		goto b8
	}
	iU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if iU&-6 != 8 {
		aY = 0
		goto v
	}
	iX = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aY = base.B2i32(iX == 304)
	goto v
b8:
	iV = m.G29
	if eX == iV {
		kd = *(*float64)(unsafe.Add(a, uint32(h)+8))
		aY = base.F64_eq(kd, float64(304))
		goto v
	}
	eY = 0
	iW = m.Env.PyObject_RichCompare(m, h, eW, int32(2))
	a = m.M
	eZ = Fn8328(m, iW)
	a = m.M
	if eZ < eY {
		cF = h
		cG = eY
		goto S
	}
	aY = eZ
	goto v
b7:
	e2 = 0
	e3 = m.Env.PyObject_Size(m, l)
	a = m.M
	if e3 == -1 {
		goto ay
	}
	z = m.Env.PyLong_FromSsize_t(m, e3)
	a = m.M
	if z == 0 {
		goto ay
	}
	iY = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iZ = m.G27
	if iY != iZ {
		goto b9
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if e4 <= 1073741823 {
		goto ca
	}
	J = z
U:
	cy = m.Env.PyUnicode_AsLatin1String(m, J)
	a = m.M
	if cy != 0 {
		goto cb
	}
	aZ = 76
	a0 = J
	a1 = l
	a2 = e2
	goto g
aF:
	if 1073741823 < cx {
		J = bz
		goto U
	}
	e8 = cx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e8
	if e8 != 0 {
		J = bz
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	J = bz
	goto U
b9:
	e6 = m.Env.PyObject_Str(m, z)
	a = m.M
	if e6 != 0 {
		goto cc
	}
	e7 = 0
	cH = z
	cI = e7
	cJ = 75
	cK = e7
	goto R
ca:
	e5 = e4 + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = e5
	cx = e5
	bz = z
	goto aF
cc:
	i0 = *(*int32)(unsafe.Add(a, uint32(z)))
	cx = i0
	bz = e6
	goto aF
cb:
	T = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if T == 0 {
		e9 = 0
		aD = f
		aE = d
		aF = b
		aG = cy
		aH = g
		aI = e9
		aJ = 76
		aK = k
		aL = J
		aM = l
		aN = e9
		goto l
	}
	i1 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[65])))
	fa = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fa {
		fb = cz
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fa + 1
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[65])))
	fb = i3
cd:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = cy
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = fb
	i4 = Fn8329(m, d, T)
	a = m.M
	if i4 == -1 {
		cH = T
		cI = 0
		cJ = 76
		cK = J
		goto R
	}
	fc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fc {
		i = J
		j = l
		goto c
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fd
	if fd == 0 {
		fg = T
		fh = J
		goto aE
	}
	i = J
	j = l
	goto c
a0:
	i8 = m.Env.PyObject_GetAttr(m, n, fi)
	a = m.M
	c = i8
	goto a1
a2:
	fk = m.G5
	if c == fk {
		aB = fk
		goto w
	}
	i9 = m.G9
	if f == i9 {
		goto ce
	}
	ja = m.G10
	if f != ja {
		goto cf
	}
ce:
	jb = m.G9
	fn = base.B2i32(f == jb)
cg:
	if fn != 0 {
		goto ch
	}
	aB = c
w:
	j7 = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[71])))
	j8 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(j8)+76))
	if gl == 0 {
		goto ci
	}
	j9 = m.T0[gl].(func(*base.Module, int32, int32, int32) int32)(m, n, gk, d)
	a = m.M
	gm = j9
cj:
	gn = 0
	if gn <= gm {
		goto ck
	}
	gt = gn
	gu = 84
	gv = aB
cl:
	B = f
	v = b
	C = g
	D = d
	w = gt
	L = gu
	E = k
	F = i
	G = j
	H = gv
	goto b
aG:
	Y = f
	Z = gw
	aa = 0
	ab = g
	ac = d
	ad = gx
	ae = gy
	af = k
	ag = i
	ah = j
	ai = c
	goto e
V:
	aD = f
	aE = d
	aF = b
	aG = e
	aH = g
	aI = 0
	aJ = 81
	aK = k
	aL = i
	aM = j
	aN = c
	goto l
cf:
	fl = 0
	fm = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if fl <= fm {
		fn = fm
		goto cg
	}
	B = f
	v = b
	C = g
	D = d
	w = fl
	L = 79
	E = k
	F = i
	G = j
	H = c
	goto b
ch:
	fo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fo {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fo + 1
cm:
	fp = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	fq = 0
	K = m.Env.PyObject_VectorcallMethod(m, jd, b+72, int32(-2147483646), fq)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fr {
		goto aH
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fs
	if fs != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aH:
	ft = 80
	if K == 0 {
		be = f
		bf = d
		bg = b
		bh = g
		bi = fq
		bj = ft
		bk = k
		bl = i
		bm = j
		bn = c
		goto d
	}
	je = m.G9
	if K == je {
		goto aI
	}
	jf = m.G10
	if K == jf {
		goto aI
	}
	jg = m.G5
	if K != jg {
		goto cn
	}
aI:
	jh = m.G9
	fw = base.B2i32(K == jh)
co:
	fx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fx {
		goto aJ
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fy
	if fy != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aJ:
	if fw != 0 {
		goto cp
	}
	p = c
x:
	f8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f8 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = f8 + 1
cq:
	f9 = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	ga = 0
	cD = m.Env.PyObject_VectorcallMethod(m, j1, b+72, int32(-2147483646), ga)
	a = m.M
	gb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gb {
		goto aK
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gc
	if gc != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aK:
	if cD != 0 {
		goto cr
	}
	gt = ga
	gu = 82
	gv = p
	goto cl
cn:
	fu = 0
	fv = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if fu <= fv {
		fw = fv
		goto co
	}
	gB = f
	gC = K
	gD = fu
	gE = g
	gF = 0
	gG = 80
	gH = k
	gI = i
	gJ = j
	gK = c
	goto ah
cp:
	fz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fz {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fz + 1
cs:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	az = m.Env.PyObject_VectorcallMethod(m, jj, b+72, int32(-2147483647), cB)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fA {
		goto aL
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fB
	if fB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	if az == 0 {
		be = f
		bf = d
		bg = b
		bh = g
		bi = cB
		bj = ft
		bk = k
		bl = i
		bm = j
		bn = c
		goto d
	}
	fC = 0
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[74])))
	fD = m.Env.PySequence_Contains(m, az, jl)
	a = m.M
	if !(fC <= fD) {
		gw = az
		gx = fC
		gy = 80
		goto aG
	}
	fE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fE {
		goto aM
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fF
	if fF != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aM:
	if fD != 0 {
		p = c
		goto x
	}
	jm = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[75])))
	jn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if fH == 0 {
		goto ct
	}
	jo = m.T0[fH].(func(*base.Module, int32, int32) int32)(m, n, fG)
	a = m.M
	X = jo
cu:
	if X != 0 {
		goto cv
	}
	aZ = 81
	a0 = i
	a1 = j
	a2 = c
	goto g
ct:
	jp = m.Env.PyObject_GetAttr(m, n, fG)
	a = m.M
	X = jp
	goto cu
cv:
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[76])))
	e = m.Env.PyNumber_Add(m, jr, X)
	a = m.M
	if e == 0 {
		gw = X
		gx = 0
		gy = 81
		goto aG
	}
	fI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fI {
		goto aN
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fJ
	if fJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	fK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	js = m.G29
	if fK != js {
		goto cw
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jt = m.G29
	if bA != jt {
		goto cx
	}
	ke = *(*float64)(unsafe.Add(a, uint32(e)+8))
	kf = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ju = m.Env.PyFloat_FromDouble(m, base.F64_add(ke, kf))
	a = m.M
	q = ju
a:
	if q == 0 {
		goto V
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(e)))
	cC = jZ
	bB = q
cy:
	if 1073741823 < cC {
		aA = bB
		goto W
	}
	f5 = cC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = f5
	if f5 != 0 {
		aA = bB
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aA = bB
W:
	f6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f6 {
		p = aA
		goto x
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f7
	if f7 != 0 {
		p = aA
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = aA
	goto x
cw:
	jO = m.G28
	if fK != jO {
		goto cz
	}
	jP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jQ = m.G28
	if jP != jQ {
		goto X
	}
	fV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(fV) {
		goto cA
	}
	jR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fW = jR * (1 - fV&3)
	if fW != 0 {
		goto cB
	}
	fX = *(*int32)(unsafe.Add(a, uint32(e)))
	if fX <= 1073741823 {
		goto cC
	}
	aA = e
	goto W
cx:
	jv = m.G28
	if bA != jv {
		goto cD
	}
	fL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(fL) {
		goto cE
	}
	jw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fM = jw * (1 - fL&3)
	if fM != 0 {
		goto cF
	}
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		q = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fN + 1
	q = c
	goto a
cD:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+87)))
	if jz&1 == 0 {
		goto Y
	}
	jA = m.G29
	fO = *(*int32)(unsafe.Add(a, uint32(jA)+48))
	if fO == 0 {
		goto Y
	}
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	if fP == 0 {
		goto Y
	}
	jB = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	q = jB
	goto a
Z:
	kg = *(*float64)(unsafe.Add(a, uint32(c)+8))
	jy = m.Env.PyFloat_FromDouble(m, base.F64_add(cX, kg))
	a = m.M
	q = jy
	goto a
cF:
	cX = base.F64_convert_i32_s(fM)
	goto Z
cE:
	hg = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(hg, float64(-1)) != 0 {
		cX = hg
		goto Z
	}
	jx = m.Env.PyErr_Occurred(m)
	a = m.M
	if jx == 0 {
		cX = float64(-1)
		goto Z
	}
	goto V
Y:
	fQ = *(*int32)(unsafe.Add(a, uint32(bA)+48))
	if fQ == 0 {
		goto y
	}
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if fR == 0 {
		goto y
	}
	jC = m.G37
	fS = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if jC != fS {
		q = fS
		goto a
	}
	jD = m.G37
	fT = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < fT {
		goto y
	}
	jE = m.G37
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = fU
	if fU != 0 {
		goto y
	}
	jF = m.G37
	m.Env.X_Py_Dealloc(m, jF)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 15659
	jG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+12))
	jI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jJ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jH
	jK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 72
	jL = m.G12
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_Format(m, jM, jK+104678, b+32)
	a = m.M
	goto V
cz:
	jY = m.Env.PyNumber_InPlaceAdd(m, c, e)
	a = m.M
	q = jY
	goto a
X:
	jX = Fn8330(m, c, e, 1)
	a = m.M
	q = jX
	goto a
aO:
	jV = m.G28
	f3 = *(*int32)(unsafe.Add(a, uint32(jV)+48))
	if f3 == 0 {
		goto X
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if f4 == 0 {
		goto X
	}
	jW = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	q = jW
	goto a
cA:
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if jU&1 == 0 {
		goto aO
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f2 {
		q = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f2 + 1
	q = c
	goto a
cB:
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(fZ) {
		goto aO
	}
	jS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f0 = jS * (1 - fZ&3)
	if f0 != 0 {
		goto cG
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f1 {
		q = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f1 + 1
	q = c
	goto a
cC:
	fY = fX + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = fY
	cC = fY
	bB = e
	goto cy
cG:
	jT = m.Env.PyLong_FromSsize_t(m, f0+fW)
	a = m.M
	q = jT
	goto a
cr:
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A == 0 {
		gd = 0
		Y = f
		Z = cD
		aa = gd
		ab = g
		ac = d
		ad = gd
		ae = 82
		af = k
		ag = i
		ah = j
		ai = p
		goto e
	}
	j2 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[66])))
	ge = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ge {
		gf = cE
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = ge + 1
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[66])))
	gf = j4
cH:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = cD
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if gg <= bC {
		goto aP
	}
	if bC <= gg>>1 {
		goto aP
	}
	gh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gh {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gh + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bC + 1
	j5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(j5+bC<<2))) = A
cJ:
	gi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gi {
		aB = p
		goto w
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gj
	if gj != 0 {
		aB = p
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	aB = p
	goto w
aP:
	j6 = m.Env.PyList_Append(m, d, A)
	a = m.M
	if j6 != -1 {
		goto cJ
	}
	aD = f
	aE = d
	aF = b
	aG = A
	aH = g
	aI = 0
	aJ = 82
	aK = k
	aL = i
	aM = j
	aN = p
	goto l
ci:
	ka = m.Env.PyObject_SetAttr(m, n, gk, d)
	a = m.M
	gm = ka
	goto cj
ck:
	gp = m.G5
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < gq {
		gs = gp
		goto cK
	}
	gr = m.G5
	*(*int32)(unsafe.Add(a, uint32(gr))) = gq + 1
	gs = gr
cK:
	bF = f
	bG = gs
	bH = b
	bI = g
	bJ = d
	bK = k
	bL = i
	bM = j
	bN = aB
	goto ad
}
func Fn8394(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bc, gU, b, l, gV, gW, cR, gX, gY, gZ, cS, g0, bG, g1, aT, cT int32
	var cU, g2, g3, g4, cV, cW, y, g5, cX, bH, g6, cY, g7, g8, s, cZ int32
	var c0, g9, ha, hb, c1, c2, c3, hc, bd, bI, c4, R, hd, he, bJ, bK int32
	var c5, c6, c7, c8, az, am, c9, da, hf, an, db, dc, dd, de, df, dg int32
	var dh, di, dj, dk, bL, dl, dm, dn, ao, bM, hg, do, hh, hi, hj, hk int32
	var hl, hm, hn, ho, hp, hq, hr, hs, aU, z, S, dp, ht, hu, dq, bN int32
	var hv, dr, ds, hw, hx, hy, hz, hA, hB, hC, hD, dt, du, hE, o, be int32
	var aV, bO, hF, dv, dw, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ int32
	var bf, hR, bP, bg, dx, A, ap, bQ, hS, dy, hT, hU, hV, hW, hX, hY int32
	var hZ, h0, h1, h2, h3, h4, aW, T, bR, h5, h6, h7, dz, h8, h9, ia int32
	var dA, bS, bT, bU, bV, dB, aA, dC, dD, dE, dF, dG, dH, ib, ic, id int32
	var ie, dI, dJ, ig, ih, B, ii, ij, dK, dL, dM, ik, bh, bW, dN, U int32
	var il, dO, im, in, io, dP, dQ, bX, dR, ip, t, v, dS, bi, dT, iq int32
	var ir, is, bY, dU, it, iu, iv, iw, dV, bZ, ix, dW, iy, iz, aq, dX int32
	var iA, iB, iC, dY, dZ, iD, iE, b0, b1, d0, d1, d2, d3, d4, b2, d5 int32
	var aX, aY, d6, d7, d8, d9, ea, eb, ec, ed, b3, ee, ef, ar, iF, b4 int32
	var eg, iG, w, bj, C, eh, ei, iH, iI, iJ, ej, ek, iK, iL, iM, el int32
	var iN, iO, iP, iQ, iR, iS, b5, b6, em, en, eo, ep, b7, eq, aZ, er int32
	var a0, es, et, eu, ev, ew, ex, ey, ez, b8, eA, eB, eC, iT, iU, iV int32
	var a1, eD, eE, eF, eG, eH, eI, b9, eJ, eK, iW, eL, iX, eM, bk, eN int32
	var eO, ca, cb, h, i, eP, c, k, bl, iY, aB, iZ, i0, i1, i2, eQ int32
	var eR, G, eS, cc, cd, i3, i4, F, i5, eT, ce, i6, eU, i7, i8, D int32
	var eV, eW, eX, eY, i9, eZ, e0, cf, bm, e1, as, e2, e3, ja, jb, a2 int32
	var e4, e5, e6, e7, e8, e9, fa, fb, jc, bn, fc, fd, jd, fe, je, ff int32
	var aC, fg, jf, fh, fi, fj, cg, fk, fl, fm, jg, fn, u, jh, fo, ch int32
	var ji, fp, jj, jk, r, jl, jm, jn, jo, fq, jp, bo, ci, fr, fs, ft int32
	var fu, a3, jq, fv, cj, ck, cl, jr, js, cm, fw, jt, ju, jv, cn, jw int32
	var jx, jy, co, jz, jA, aD, fx, n, fy, fz, fA, fB, jB, jC, jD, jE int32
	var fC, fD, at, fE, p, a4, jF, j, fF, jG, jH, jI, cp, jJ, jK, jL int32
	var fG, jM, jN, jO, fH, jP, a5, cq, jQ, fI, cr, fJ, fK, fL, fM, a6 int32
	var fN, cs, ct, cu, jR, jS, cv, fO, jT, cw, jU, jV, jW, fP, jX, jY int32
	var jZ, j0, j1, fQ, j2, j3, fR, j4, j5, j6, j7, j8, j9, fS, ka, kb int32
	var kc, fT, kd, ke, kf, fU, q, kg, kh, ki, a7, fV, fW, kj, kk, aE int32
	var fX, fY, aF, au, cx, V, cy, fZ, f0, cz, f1, kl, x, bp, E, f2 int32
	var f3, km, kn, ko, f4, kp, kq, kr, ks, f5, kt, ku, kv, kw, kx, ky int32
	var a8, a9, f6, f7, cA, cB, f8, f9, bq, br, W, av, ba, ga, gb, gc int32
	var gd, ge, gf, gg, gh, gi, gj, cC, gk, gl, bs, gm, gn, aG, aw, gp int32
	var gq, kz, gr, gs, gt, gu, gv, gw, X, Y, Z, aa, ab, ac, ad, bt int32
	var bu, bv, bw, bx, gx, gy, gz, gA, gB, gC, gD, cD, cE, cF, cG, cH int32
	var cI, cJ, gE, H, I, J, K, L, N, O, P, Q, gF, gG, by, bz int32
	var bA, bB, bC, bD, ax, bE, gH, gI, cK, cL, cM, cN, cO, cP, cQ, ae int32
	var af, ag, ah, ai, aj, ak, gJ, gK, aH, aI, aJ, aK, aL, al, gL, gM int32
	var aM, aN, aO, aP, aQ, gN, gO, d, f, e, g, kA, gP, bb, bF, ay int32
	var kB, gQ, gR int32
	var kC, kD, gS, gT int64
	var kE, kF, kG, aR, aS float64
	bc = 0
	gU = m.G0
	b = gU - 48
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch gV {
	case 0:
		goto aP
	case 1:
		goto aQ
	case 2:
		goto aR
	case 3:
		goto aS
	case 4:
		goto aT
	case 5:
		goto aU
	default:
		gQ = b
		gR = bc
	}
aV:
	m.G0 = gQ + 48
	return gR
h:
	kB = *(*int32)(unsafe.Add(a, uint32(ay)+44))
	gQ = ay
	gR = kB
	goto aV
n:
	*(*int32)(unsafe.Add(a, uint32(bb)+56)) = -1
	Fn8118(m, bb)
	a = m.M
	ay = bF
	goto h
a:
	kA = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if kA == 0 {
		bb = d
		bF = e
		goto n
	}
	Fn8346(m, 0)
	a = m.M
	gP = m.G1
	Fn8105(m, gP+62088, g, gP+1715)
	a = m.M
	bb = d
	bF = e
	goto n
o:
	gN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gN {
		d = aM
		f = aN
		e = aO
		g = aP
		goto a
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gO
	if gO != 0 {
		d = aM
		f = aN
		e = aO
		g = aP
		goto a
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	d = aM
	f = aN
	e = aO
	g = aP
	goto a
j:
	if al == 0 {
		goto s
	}
	gL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gL {
		goto s
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gM
	if gM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	if aL == 0 {
		d = aH
		f = aI
		e = aJ
		g = aK
		goto a
	}
	aM = aH
	aN = aI
	aO = aJ
	aP = aK
	aQ = aL
	goto o
i:
	gJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gJ {
		aH = ae
		aI = af
		aJ = ag
		aK = ai
		aL = aj
		al = ak
		goto j
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gK
	if gK != 0 {
		aH = ae
		aI = af
		aJ = ag
		aK = ai
		aL = aj
		al = ak
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	aH = ae
	aI = af
	aJ = ag
	aK = ai
	aL = aj
	al = ak
	goto j
P:
	if cN == 0 {
		aH = cK
		aI = cL
		aJ = cM
		aK = cO
		aL = cP
		al = cQ
		goto j
	}
	ae = cK
	af = cL
	ag = cM
	ah = cN
	ai = cO
	aj = cP
	ak = cQ
	goto i
p:
	if ax == 0 {
		goto t
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gH {
		goto t
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gI
	if gI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
t:
	cK = by
	cL = bz
	cM = bA
	cN = bB
	cO = bC
	cP = bD
	cQ = bE
	goto P
e:
	gF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gF {
		by = H
		bz = I
		bA = J
		bB = K
		bC = L
		bD = N
		ax = P
		bE = Q
		goto p
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gG
	if gG != 0 {
		by = H
		bz = I
		bA = J
		bB = K
		bC = L
		bD = N
		ax = P
		bE = Q
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	by = H
	bz = I
	bA = J
	bB = K
	bC = L
	bD = N
	ax = P
	bE = Q
	goto p
u:
	gE = 0
	H = cD
	I = cE
	J = cF
	K = cG
	L = cH
	N = gE
	O = cI
	P = cJ
	Q = gE
	goto e
Q:
	cD = gy
	cE = gz
	cF = gA
	cG = 0
	cH = gB
	cI = gC
	cJ = gD
	goto u
q:
	gx = 0
	H = l0
	I = l1
	J = b
	K = gx
	L = bu
	N = gx
	O = bv
	P = bw
	Q = bx
	goto e
f:
	bt = 0
	if ad == bt {
		cK = X
		cL = Y
		cM = Z
		cN = aa
		cO = ab
		cP = ac
		cQ = bt
		goto P
	}
	H = X
	I = Y
	J = Z
	K = aa
	L = ab
	N = ac
	O = ad
	P = bt
	Q = bt
	goto e
R:
	gw = 0
	X = gr
	Y = gs
	Z = gt
	aa = gw
	ab = gu
	ac = gw
	ad = gv
	goto f
k:
	gp = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw)+44)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < gq {
		bb = aG
		bF = aw
		goto n
	}
	kz = m.G5
	*(*int32)(unsafe.Add(a, uint32(kz))) = gq + 1
	bb = aG
	bF = aw
	goto n
v:
	h = l0
	i = l1
	eP = l2
	c = b
	k = l
	bl = ca
	iY = b + 12
	aB = cb
w:
	switch bl {
	case 0:
		goto aW
	case 1:
		goto aX
	default:
	}
	jw = *(*int32)(unsafe.Add(a, uint32(k)+28))
	bl = 0
	aB = jw
	goto w
aY:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bk == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eN {
		goto x
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eO
	if eO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	ay = b
	goto h
S:
	iW = m.G9
	eL = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < eL {
		goto aZ
	}
	iX = m.G9
	*(*int32)(unsafe.Add(a, uint32(iX))) = eL + 1
aZ:
	eM = m.G9
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = eM
	ca = 0
	cb = eM
	goto v
a0:
	eC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eC {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = eC + 1
a1:
	iT = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = iT
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	a1 = m.Env.PyObject_VectorcallMethod(m, iV, b+8, int32(-2147483646), int32(0))
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eD {
		goto T
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eE
	if eE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
T:
	eF = 491
	if a1 == 0 {
		d = l0
		f = l1
		e = b
		g = eF
		goto a
	}
	eG = Fn8345(m, l0, a1, b+44)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eH {
		goto U
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eI
	if eI != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
U:
	if eG == 1 {
		goto aY
	}
	if eG != 0 {
		d = l0
		f = l1
		e = b
		g = eF
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eJ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < eJ {
		goto V
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = eK
	if eK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto S
a2:
	eh = 0
	ei = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[78])))
	iI = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[79])))
	iJ = m.Env.PyDict_SetItem(m, C, iH, iI)
	a = m.M
	if iJ < eh {
		X = l0
		Y = l1
		Z = b
		aa = eh
		ab = bj
		ac = C
		ad = w
		goto f
	}
	ej = 0
	ek = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[59])))
	iL = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[80])))
	iM = m.Env.PyDict_SetItem(m, C, iK, iL)
	a = m.M
	if iM < ej {
		X = l0
		Y = l1
		Z = b
		aa = ej
		ab = bj
		ac = C
		ad = w
		goto f
	}
	el = 0
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[81])))
	iP = m.G10
	iQ = m.Env.PyDict_SetItem(m, C, iO, iP)
	a = m.M
	if iQ < el {
		X = l0
		Y = l1
		Z = b
		aa = el
		ab = bj
		ac = C
		ad = w
		goto f
	}
	iR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	iS = m.G21
	if iR == iS {
		goto a3
	}
	b7 = 0
	eq = b + 12
	aZ = w
	er = -2147483647
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	a0 = Fn8096(m, aZ, eq, er)
	a = m.M
	Fn8067(m, b7)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < es {
		goto W
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = et
	if et != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	eu = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eu {
		goto X
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ev
	if ev != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
X:
	ew = 489
	if a0 == 0 {
		d = l0
		f = l1
		e = b
		g = ew
		goto a
	}
	ex = Fn8345(m, l0, a0, b+44)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ey {
		goto Y
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ez
	if ez != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
Y:
	if ex == 1 {
		goto a5
	}
	if ex != 0 {
		d = l0
		f = l1
		e = b
		g = ew
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	eA = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < eA {
		aG = l0
		aw = b
		goto k
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = eB
	if eB != 0 {
		aG = l0
		aw = b
		goto k
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	aG = l0
	aw = b
	goto k
a6:
	Fn8129(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ay = b
	goto h
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(l)+16))
	iF = m.G5
	if ar != iF {
		goto a0
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+36))
	eg = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < eg {
		w = b4
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = eg + 1
	iG = *(*int32)(unsafe.Add(a, uint32(l)+36))
	w = iG
a7:
	bj = 489
	C = m.Env.PyDict_New(m)
	a = m.M
	if C != 0 {
		goto a2
	}
	gr = l0
	gs = l1
	gt = b
	gu = bj
	gv = w
	goto R
y:
	g5 = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[71])))
	bH = *(*int32)(unsafe.Add(a, uint32(l)+32))
	g6 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(g6)+72))
	if cY == 0 {
		goto a8
	}
	g7 = m.T0[cY].(func(*base.Module, int32, int32) int32)(m, bH, cX)
	a = m.M
	s = g7
a9:
	cZ = 484
	if s != 0 {
		goto ba
	}
	c0 = 0
	ae = l0
	af = l1
	ag = b
	ah = y
	ai = cZ
	aj = c0
	ak = c0
	goto i
aU:
	if l2 != 0 {
		goto bb
	}
	d = l0
	f = l1
	e = b
	g = 497
	goto a
aT:
	if l2 != 0 {
		goto bc
	}
	d = l0
	f = l1
	e = b
	g = 494
	goto a
aS:
	if l2 != 0 {
		goto S
	}
	d = l0
	f = l1
	e = b
	g = 491
	goto a
aR:
	if l2 != 0 {
		aG = l0
		aw = b
		goto k
	}
	d = l0
	f = l1
	e = b
	g = 489
	goto a
aQ:
	if l2 != 0 {
		goto Z
	}
	d = l0
	f = l1
	e = b
	g = 487
	goto a
aP:
	gW = m.G5
	if l2 == gW {
		goto bd
	}
	cR = 476
	if l2 == 0 {
		d = l0
		f = l1
		e = b
		g = cR
		goto a
	}
	gX = m.G1
	gY = m.G12
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	m.Env.PyErr_SetString(m, gZ, gX+57674)
	a = m.M
	d = l0
	f = l1
	e = b
	g = cR
	goto a
bd:
	cS = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[82])))
	bG = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[83])))
	g1 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, g0, bG, g1)
	a = m.M
	if aT == 0 {
		goto be
	}
	cT = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cT {
		y = aT
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cT + 1
	y = aT
	goto y
be:
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU == 0 {
		goto aa
	}
	g2 = m.G16
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_GivenExceptionMatches(m, cU, g3)
	a = m.M
	if g4 != 0 {
		goto bf
	}
	d = l0
	f = l1
	e = b
	g = 484
	goto a
aa:
	cV = Fn8112(m, bG)
	a = m.M
	if cV != 0 {
		y = cV
		goto y
	}
	d = l0
	f = l1
	e = b
	g = 484
	goto a
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
bc:
	cW = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < cW {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = cW + 1
bg:
	ca = 1
	cb = bc
	goto v
bb:
	ca = 2
	cb = bc
	goto v
a8:
	g8 = m.Env.PyObject_GetAttr(m, bH, cX)
	a = m.M
	s = g8
	goto a9
ba:
	g9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ha = m.G32
	if g9 != ha {
		goto ab
	}
	hb = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, s)
	a = m.M
	if hb == 0 {
		goto ab
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if c1 <= 1073741823 {
		goto bh
	}
	R = s
z:
	hd = *(*int32)(unsafe.Add(a, uint32(y)+4))
	he = m.G21
	if hd == he {
		goto bi
	}
	az = y
	am = 0
	c9 = b + 20
	da = -2147483648
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = am
	hf = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[84])))
	if an == 0 {
		dl = az
		dm = R
		dn = am
		goto bk
	}
	db = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < db {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = db + 1
bl:
	dc = m.Env.PyObject_Vectorcall(m, az, c9, da, an)
	a = m.M
	if am == 0 {
		goto A
	}
	dd = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dd {
		goto A
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = de
	if de != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
A:
	df = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < df {
		goto ac
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dg
	if dg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ac:
	dh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dh {
		goto ad
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = di
	if di != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ad:
	dj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dj {
		goto ae
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dk
	if dk != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ae:
	if dc != 0 {
		goto bm
	}
	bL = 0
	dl = bL
	dm = bL
	dn = bL
bk:
	by = l0
	bz = l1
	bA = b
	bB = dl
	bC = 484
	bD = dm
	ax = dn
	bE = 0
	goto p
af:
	if 1073741823 < bI {
		R = bd
		goto z
	}
	c4 = bI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c4
	if c4 != 0 {
		R = bd
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	R = bd
	goto z
ab:
	c3 = m.Env.PySequence_List(m, s)
	a = m.M
	if c3 != 0 {
		goto bn
	}
	ae = l0
	af = l1
	ag = b
	ah = y
	ai = cZ
	aj = 0
	ak = s
	goto i
bh:
	c2 = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = c2
	bd = s
	bI = c2
	goto af
bn:
	hc = *(*int32)(unsafe.Add(a, uint32(s)))
	bd = c3
	bI = hc
	goto af
bi:
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < c5 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = c5 + 1
bo:
	c6 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < c6 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c6 + 1
bp:
	c7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c7 {
		goto ag
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c8
	if c8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ag:
	az = bJ
	am = bK
	c9 = b + 16
	da = 1
	goto bj
bm:
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = dc
	ao = *(*int32)(unsafe.Add(a, uint32(l)+40))
	bM = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	hg = m.G27
	if bM != hg {
		goto bq
	}
	do = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < do {
		z = ao
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = do + 1
	hh = *(*int32)(unsafe.Add(a, uint32(l)+40))
	aU = hh
B:
	if aU != 0 {
		z = aU
		goto ah
	}
	d = l0
	f = l1
	e = b
	g = 485
	goto a
ah:
	S = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ht = m.G28
	hu = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[85])))
	if dp != ht {
		goto br
	}
	bN = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if bN&1 == 0 {
		goto bs
	}
	hv = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	o = hv
l:
	be = 485
	aV = 0
	if o == aV {
		gy = l0
		gz = l1
		gA = b
		gB = be
		gC = z
		gD = aV
		goto Q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hF = m.G27
	if bO != hF {
		goto bt
	}
	dv = *(*int32)(unsafe.Add(a, uint32(o)))
	if dv <= 1073741823 {
		goto bu
	}
	A = o
C:
	ap = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	hS = m.G27
	if bQ != hS {
		goto bv
	}
	dy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dy {
		T = ap
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dy + 1
	hT = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aW = hT
D:
	if aW == 0 {
		bu = be
		bv = z
		bw = aV
		bx = A
		goto q
	}
	T = aW
bw:
	bR = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	dz = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A
	h8 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bS = 25
	bT = 31
	bU = 2
	bV = 7
	dB = *(*int32)(unsafe.Add(a, uint32(T)+16))
	aA = Fn8373(m, b+16, 6, h8+h9+ia+8, dA<<(uint(bS)%32)>>(uint(bT)%32)+int32(uint32(dA)>>(uint(bU)%32))&bV|(dz<<(uint(bS)%32)>>(uint(bT)%32)+int32(uint32(dz)>>(uint(bU)%32))&bV)|(dB<<(uint(bS)%32)>>(uint(bT)%32)+int32(uint32(dB)>>(uint(bU)%32))&bV))
	a = m.M
	if aA != 0 {
		goto bx
	}
	H = l0
	I = l1
	J = b
	K = T
	L = be
	N = 0
	O = z
	P = aV
	Q = A
	goto e
bq:
	hi = m.G28
	if bM == hi {
		hj = m.G28
		hk = *(*int32)(unsafe.Add(a, uint32(hj)+44))
		hl = m.T0[hk].(func(*base.Module, int32) int32)(m, ao)
		a = m.M
		aU = hl
		goto B
	}
	hm = m.G29
	if bM == hm {
		hn = m.G29
		ho = *(*int32)(unsafe.Add(a, uint32(hn)+44))
		hp = m.T0[ho].(func(*base.Module, int32) int32)(m, ao)
		a = m.M
		aU = hp
		goto B
	}
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[89])))
	hs = m.Env.PyObject_Format(m, ao, hr)
	a = m.M
	aU = hs
	goto B
by:
	dt = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if dr != 0 {
		goto bz
	}
	du = dt
bA:
	hE = m.Env.PyLong_FromLong(m, du+-1)
	a = m.M
	o = hE
	goto l
br:
	hB = m.G29
	if dp != hB {
		goto bB
	}
	kE = *(*float64)(unsafe.Add(a, uint32(S)+8))
	hC = m.Env.PyFloat_FromDouble(m, base.F64_add(kE, float64(-1)))
	a = m.M
	o = hC
	goto l
bs:
	dr = bN & 2
	ds = int32(uint32(bN) >> 3)
	if ds == 1 {
		goto by
	}
	if ds != 2 {
		goto bC
	}
	kC = int64(*(*uint32)(unsafe.Add(a, uint32(S)+16)))
	kD = int64(*(*uint32)(unsafe.Add(a, uint32(S)+12)))
	gS = kC<<30 | kD
	if dr != 0 {
		goto bD
	}
	gT = gS
bE:
	hw = m.Env.PyLong_FromLongLong(m, gT+-1)
	a = m.M
	o = hw
	goto l
bC:
	hx = m.G28
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+48))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	hA = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, S, dq)
	a = m.M
	o = hA
	goto l
bD:
	gT = 0 - gS
	goto bE
bB:
	hD = m.Env.PyNumber_Subtract(m, S, dq)
	a = m.M
	o = hD
	goto l
bz:
	du = 0 - dt
	goto bA
ai:
	if 1073741823 < bP {
		A = bg
		goto C
	}
	dx = bP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dx
	if dx != 0 {
		A = bg
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	A = bg
	goto C
bt:
	hG = m.G28
	if bO != hG {
		goto bF
	}
	hH = m.G28
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+44))
	hJ = m.T0[hI].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	bf = hJ
aj:
	if bf == 0 {
		cD = l0
		cE = l1
		cF = b
		cG = o
		cH = be
		cI = z
		cJ = aV
		goto u
	}
	hR = *(*int32)(unsafe.Add(a, uint32(o)))
	bP = hR
	bg = bf
	goto ai
bu:
	dw = dv + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = dw
	bP = dw
	bg = o
	goto ai
bF:
	hK = m.G29
	if bO == hK {
		hL = m.G29
		hM = *(*int32)(unsafe.Add(a, uint32(hL)+44))
		hN = m.T0[hM].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		bf = hN
		goto aj
	}
	hO = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[89])))
	hQ = m.Env.PyObject_Format(m, o, hP)
	a = m.M
	bf = hQ
	goto aj
bv:
	hU = m.G28
	if bQ == hU {
		hV = m.G28
		hW = *(*int32)(unsafe.Add(a, uint32(hV)+44))
		hX = m.T0[hW].(func(*base.Module, int32) int32)(m, ap)
		a = m.M
		aW = hX
		goto D
	}
	hY = m.G29
	if bQ == hY {
		hZ = m.G29
		h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+44))
		h1 = m.T0[h0].(func(*base.Module, int32) int32)(m, ap)
		a = m.M
		aW = h1
		goto D
	}
	h2 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[89])))
	h4 = m.Env.PyObject_Format(m, ap, h3)
	a = m.M
	aW = h4
	goto D
bx:
	dC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dC {
		goto ak
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dD
	if dD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ak:
	dE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dE {
		goto al
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dF
	if dF != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	dG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dG {
		goto am
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dH
	if dH != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
am:
	ib = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(l)+24))
	id = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[90])))
	ie = m.Env.PyObject_SetItem(m, ic, id, aA)
	a = m.M
	if !(0 <= ie) {
		aM = l0
		aN = l1
		aO = b
		aP = 485
		aQ = aA
		goto o
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dI {
		goto an
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dJ
	if dJ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
an:
	ig = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ih = *(*int32)(unsafe.Add(a, uint32(l)+40))
	B = Fn8395(m, ig, ih)
	a = m.M
	if B == 0 {
		d = l0
		f = l1
		e = b
		g = 486
		goto a
	}
	ii = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ij = m.G27
	if ii != ij {
		goto bG
	}
	dK = *(*int32)(unsafe.Add(a, uint32(B)))
	if dK <= 1073741823 {
		goto bH
	}
	U = B
E:
	il = m.G1
	dO = 0
	im = *(*int32)(unsafe.Add(a, uint32(l)+24))
	in = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[91])))
	io = m.Env.PyObject_SetItem(m, im, in, U)
	a = m.M
	if dO <= io {
		goto bI
	}
	ae = l0
	af = l1
	ag = b
	ah = U
	ai = 486
	aj = 0
	ak = dO
	goto i
ao:
	if 1073741823 < bW {
		U = bh
		goto E
	}
	dN = bW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dN
	if dN != 0 {
		U = bh
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	U = bh
	goto E
bG:
	dM = m.Env.PyObject_Str(m, B)
	a = m.M
	if dM != 0 {
		goto bJ
	}
	aM = l0
	aN = l1
	aO = b
	aP = 486
	aQ = B
	goto o
bH:
	dL = dK + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = dL
	bh = B
	bW = dL
	goto ao
bJ:
	ik = *(*int32)(unsafe.Add(a, uint32(B)))
	bh = dM
	bW = ik
	goto ao
bI:
	dP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dP {
		goto ap
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dQ
	if dQ != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ap:
	bX = *(*int32)(unsafe.Add(a, uint32(l)+36))
	dR = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < dR {
		t = bX
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = dR + 1
	ip = *(*int32)(unsafe.Add(a, uint32(l)+36))
	t = ip
bK:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		aH = l0
		aI = l1
		aJ = b
		aK = 487
		aL = 0
		al = t
		goto j
	}
	dS = 0
	bi = 487
	dT = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[78])))
	ir = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[92])))
	is = m.Env.PyDict_SetItem(m, v, iq, ir)
	a = m.M
	if is < dS {
		bu = bi
		bv = v
		bw = dS
		bx = t
		goto q
	}
	bY = 0
	dU = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[93])))
	iu = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[94])))
	iv = m.Env.PyDict_SetItem(m, v, it, iu)
	a = m.M
	if iv < bY {
		bu = bi
		bv = v
		bw = bY
		bx = t
		goto q
	}
	iw = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[95])))
	bZ = *(*int32)(unsafe.Add(a, uint32(l)+24))
	ix = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(ix)+72))
	if dW == 0 {
		goto bL
	}
	iy = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, bZ, dV)
	a = m.M
	aq = iy
bM:
	if aq == 0 {
		bu = bi
		bv = v
		bw = bY
		bx = t
		goto q
	}
	dX = 0
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[96])))
	iC = m.Env.PyDict_SetItem(m, v, iB, aq)
	a = m.M
	if dX <= iC {
		goto bN
	}
	H = l0
	I = l1
	J = b
	K = dX
	L = bi
	N = 0
	O = v
	P = aq
	Q = t
	goto e
bL:
	iz = m.Env.PyObject_GetAttr(m, bZ, dV)
	a = m.M
	aq = iz
	goto bM
bN:
	dY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dY {
		goto aq
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dZ
	if dZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aq:
	iD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	iE = m.G21
	if iD == iE {
		goto bO
	}
	d4 = b + 12
	b2 = 0
	d5 = -2147483647
	aX = t
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	aY = Fn8096(m, aX, d4, d5)
	a = m.M
	Fn8067(m, b2)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d6 {
		goto ar
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d7
	if d7 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ar:
	d8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < d8 {
		goto as
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = d9
	if d9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
as:
	ea = 487
	if aY == 0 {
		d = l0
		f = l1
		e = b
		g = ea
		goto a
	}
	eb = Fn8345(m, l0, aY, b+44)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ec {
		goto at
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ed
	if ed != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
at:
	if eb == 1 {
		goto a6
	}
	if eb != 0 {
		d = l0
		f = l1
		e = b
		g = ea
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ee = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ee {
		goto au
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = ef
	if ef != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto Z
bO:
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < d0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = d0 + 1
bQ:
	d1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < d1 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = d1 + 1
bR:
	d2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < d2 {
		goto av
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = d3
	if d3 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
av:
	d4 = b + 8
	b2 = b1
	d5 = 2
	aX = b0
	goto bP
a3:
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	em = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < em {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = em + 1
bS:
	en = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < en {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = en + 1
bT:
	eo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eo {
		goto aw
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ep
	if ep != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aw:
	b7 = b6
	eq = b + 8
	aZ = b5
	er = 2
	goto a4
a5:
	Fn8129(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	ay = b
	goto h
bU:
	eP = jc
	bl = 1
	goto w
m:
	fy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fy {
		goto ax
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fz
	if fz != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ax:
	fA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fA {
		goto ay
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fB
	if fB != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ay:
	jB = m.G9
	if n == jB {
		goto az
	}
	jC = m.G10
	if n == jC {
		goto az
	}
	jD = m.G5
	if n != jD {
		goto bV
	}
az:
	jE = m.G9
	fD = base.B2i32(n == jE)
bW:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if fD == 0 {
		goto bX
	}
	if 1073741823 < at {
		goto aA
	}
	fE = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fE
	if fE != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aA:
	p = *(*int32)(unsafe.Add(a, uint32(k)+40))
	a4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	jF = m.G29
	j = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if a4 != jF {
		goto bY
	}
	fF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jG = m.G29
	if fF != jG {
		goto bZ
	}
	kF = *(*float64)(unsafe.Add(a, uint32(j)+8))
	kG = *(*float64)(unsafe.Add(a, uint32(p)+8))
	jH = m.G9
	if base.F64_lt(kG, kF) == 0 {
		goto c
	}
	q = jH
b:
	kg = *(*int32)(unsafe.Add(a, uint32(q)))
	aF = kg
	au = q
b0:
	if 1073741823 < aF {
		V = au
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aF + 1
	if aF == 1073741823 {
		V = au
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aF
	if aF != 0 {
		V = au
		goto g
	}
	cx = au
b1:
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	V = cx
g:
	cy = *(*int32)(unsafe.Add(a, uint32(k)+28))
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = V
	fZ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fZ {
		goto aB
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = f0
	if f0 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aB:
	cz = *(*int32)(unsafe.Add(a, uint32(k)+36))
	f1 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < f1 {
		x = cz
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = f1 + 1
	kl = *(*int32)(unsafe.Add(a, uint32(k)+36))
	x = kl
b2:
	bp = 497
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		gr = h
		gs = i
		gt = c
		gu = bp
		gv = x
		goto R
	}
	f2 = 0
	f3 = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[78])))
	kn = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[79])))
	ko = m.Env.PyDict_SetItem(m, E, km, kn)
	a = m.M
	if ko < f2 {
		X = h
		Y = i
		Z = c
		aa = E
		ab = bp
		ac = f2
		ad = x
		goto f
	}
	f4 = 0
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[59])))
	kr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ks = m.Env.PyDict_SetItem(m, E, kq, kr)
	a = m.M
	if ks < f4 {
		X = h
		Y = i
		Z = c
		aa = E
		ab = bp
		ac = f4
		ad = x
		goto f
	}
	f5 = 0
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[81])))
	kv = *(*int32)(unsafe.Add(a, uint32(k)+28))
	kw = m.Env.PyDict_SetItem(m, E, ku, kv)
	a = m.M
	if kw < f5 {
		X = h
		Y = i
		Z = c
		aa = E
		ab = bp
		ac = f5
		ad = x
		goto f
	}
	kx = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ky = m.G21
	if kx == ky {
		goto b3
	}
	bq = iY
	br = -2147483647
	W = 0
	av = x
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	ba = Fn8096(m, av, bq, br)
	a = m.M
	if W == 0 {
		goto G
	}
	ga = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ga {
		goto G
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gb
	if gb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
G:
	gc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gc {
		goto aC
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gd
	if gd != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aC:
	ge = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ge {
		goto aD
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gf
	if gf != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aD:
	gg = 497
	if ba == 0 {
		d = h
		f = i
		e = c
		g = gg
		goto a
	}
	gh = Fn8345(m, h, ba, c+44)
	a = m.M
	gi = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gi {
		goto aE
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gj
	if gj != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aE:
	if gh == 1 {
		goto b4
	}
	if gh != 0 {
		d = h
		f = i
		e = c
		g = gg
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gk = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gk {
		goto aF
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = gl
	if gl != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	bl = 2
	goto w
H:
	fx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fx {
		n = aD
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fx + 1
	n = aD
	goto m
I:
	jA = m.G10
	aD = jA
	goto H
J:
	jz = m.G9
	if co == 0 {
		aD = jz
		goto H
	}
	goto I
b5:
	jx = *(*int32)(unsafe.Add(a, uint32(u)+12))
	jy = *(*int32)(unsafe.Add(a, uint32(r)+12))
	co = jx - jy
	goto J
aX:
	jd = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = eP
	Fn8067(m, jd)
	a = m.M
	fe = 495
	je = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ff = m.Env.PyObject_Size(m, je)
	a = m.M
	if ff == -1 {
		d = h
		f = i
		e = c
		g = fe
		goto a
	}
	aC = m.Env.PyLong_FromSsize_t(m, ff)
	a = m.M
	if aC == 0 {
		d = h
		f = i
		e = c
		g = fe
		goto a
	}
	fg = 0
	jf = *(*int32)(unsafe.Add(a, uint32(k)+40))
	fh = Fn8397(m, jf, aC, 1)
	a = m.M
	if fh != 0 {
		goto b6
	}
	ae = h
	af = i
	ag = c
	ah = aC
	ai = 495
	aj = 0
	ak = fg
	goto i
aW:
	iZ = m.G9
	if aB == iZ {
		goto aG
	}
	i0 = m.G10
	if aB == i0 {
		goto aG
	}
	i1 = m.G5
	if aB != i1 {
		goto b7
	}
aG:
	i2 = m.G9
	eR = base.B2i32(aB == i2)
b8:
	if eR == 0 {
		aG = h
		aw = c
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(k)+16))
	eS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eS {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = eS + 1
b9:
	cc = 494
	cd = 0
	i3 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	F = Fn8395(m, i3, i4)
	a = m.M
	if F == cd {
		gy = h
		gz = i
		gA = c
		gB = cc
		gC = G
		gD = cd
		goto Q
	}
	i5 = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[97])))
	ce = *(*int32)(unsafe.Add(a, uint32(k)+32))
	i6 = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if eU == 0 {
		goto ca
	}
	i7 = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, ce, eT)
	a = m.M
	D = i7
cb:
	if D != 0 {
		goto cc
	}
	eV = 0
	H = h
	I = i
	J = c
	K = eV
	L = cc
	N = F
	O = G
	P = cd
	Q = eV
	goto e
ca:
	i8 = m.Env.PyObject_GetAttr(m, ce, eT)
	a = m.M
	D = i8
	goto cb
cd:
	d = h
	f = i
	e = c
	g = 493
	goto a
b7:
	eQ = m.Env.PyObject_IsTrue(m, aB)
	a = m.M
	if eQ < 0 {
		goto cd
	}
	eR = eQ
	goto b8
cc:
	eW = 0
	eX = Fn8396(m, F, D)
	a = m.M
	if !(eW <= eX) {
		H = h
		I = i
		J = c
		K = 0
		L = cc
		N = F
		O = G
		P = eW
		Q = D
		goto e
	}
	if eX == 0 {
		goto ce
	}
	eY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eY {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eY + 1
cf:
	i9 = *(*int32)(unsafe.Add(a, uint32(D)))
	cf = i9
	bm = F
cg:
	if 1073741823 < cf {
		as = bm
		goto K
	}
	e1 = cf + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = e1
	if e1 != 0 {
		as = bm
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	as = bm
K:
	e2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < e2 {
		goto aH
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e3
	if e3 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = as
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
	a2 = m.Env.PyObject_VectorcallMethod(m, jb, c+8, int32(-2147483646), int32(0))
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e4 {
		goto aI
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e5
	if e5 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aI:
	e6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e6 {
		goto aJ
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = e7
	if e7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aJ:
	e8 = 494
	if a2 == 0 {
		d = h
		f = i
		e = c
		g = e8
		goto a
	}
	e9 = Fn8345(m, h, a2, c+44)
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fa {
		goto aK
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fb
	if fb != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aK:
	if e9 == 1 {
		goto ch
	}
	if e9 != 0 {
		d = h
		f = i
		e = c
		g = e8
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	goto bU
ce:
	eZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if !(eZ <= 1073741823) {
		as = D
		goto K
	}
	e0 = eZ + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = e0
	cf = e0
	bm = D
	goto cg
ch:
	bn = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bn == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	fc = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fc {
		goto L
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fd
	if fd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 4
	ay = c
	goto h
b6:
	fi = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fi {
		goto aL
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fj
	if fj != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aL:
	cg = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = fh
	fk = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fk {
		goto aM
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = fl
	if fl != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aM:
	fm = 496
	jg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fn = m.Env.PyObject_Size(m, jg)
	a = m.M
	if fn == -1 {
		d = h
		f = i
		e = c
		g = fm
		goto a
	}
	u = m.Env.PyLong_FromSsize_t(m, fn)
	a = m.M
	if u == 0 {
		d = h
		f = i
		e = c
		g = fm
		goto a
	}
	jh = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[97])))
	ch = *(*int32)(unsafe.Add(a, uint32(k)+32))
	ji = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if fp == 0 {
		goto ci
	}
	jj = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, ch, fo)
	a = m.M
	r = jj
cj:
	if r != 0 {
		goto ck
	}
	ae = h
	af = i
	ag = c
	ah = u
	ai = 496
	aj = 0
	ak = fg
	goto i
ci:
	jk = m.Env.PyObject_GetAttr(m, ch, fo)
	a = m.M
	r = jk
	goto cj
ck:
	jl = m.G5
	if u != jl {
		goto cl
	}
	jm = m.G5
	jn = m.G9
	if r == jm {
		n = jn
		goto m
	}
cm:
	ju = m.Env.PyObject_RichCompare(m, u, r, int32(2))
	a = m.M
	cn = ju
cn:
	if cn != 0 {
		n = cn
		goto m
	}
	cD = h
	cE = i
	cF = c
	cG = u
	cH = 496
	cI = r
	cJ = 0
	goto u
co:
	jv = Fn8392(m, u, r)
	a = m.M
	cn = jv
	goto cn
cl:
	jo = m.G9
	if u == r {
		n = jo
		goto m
	}
	fq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	jp = m.G28
	if fq != jp {
		goto cp
	}
	bo = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bo != ci {
		goto cq
	}
	a3 = int32(uint32(bo) >> 3)
cr:
	jq = m.G9
	if a3 == 0 {
		aD = jq
		goto H
	}
	if a3 == 1 {
		goto b5
	}
	fv = a3<<2 + 8
	cj = u + fv
	ck = a3
	cl = r + fv
cs:
	jr = *(*int32)(unsafe.Add(a, uint32(cj)))
	js = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = jr - js
	if uint32(ck) < 2 {
		co = cm
		goto J
	}
	fw = -4
	if cm == 0 {
		cj = cj + fw
		ck = ck + -1
		cl = cl + fw
		goto cs
	}
	co = cm
	goto J
cp:
	jt = m.G29
	if fq == jt {
		goto co
	}
	goto cm
cq:
	fr = 3
	fs = bo & fr
	if fs != ci&fr {
		goto I
	}
	ft = 3
	fu = int32(uint32(bo) >> (uint(ft) % 32))
	if base.B2i32(fu-int32(uint32(ci)>>(uint(ft)%32)) != 0)&base.B2i32(fs != 1) != 0 {
		goto I
	}
	a3 = fu
	goto cr
M:
	fX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fX {
		V = aE
		goto g
	}
	fY = fX + 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fY
	aF = fY
	au = aE
	goto b0
r:
	kk = m.G10
	aE = kk
	goto M
aN:
	kj = m.G9
	if fW < 0 {
		aE = kj
		goto M
	}
	goto r
N:
	if a7 == 0 {
		goto r
	}
	if a5&2 != 0 {
		goto ct
	}
	fV = a7
cu:
	fW = fV
	goto aN
cv:
	kh = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ki = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a7 = kh - ki
	goto N
aO:
	ke = m.G10
	kf = m.G9
	if fQ < 0 {
		goto cw
	}
	fU = ke
cx:
	q = fU
	goto b
bX:
	if 1073741823 < at {
		V = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = at + 1
	if at == 1073741823 {
		V = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	if at == 0 {
		cx = n
		goto b1
	}
	V = n
	goto g
cy:
	kd = Fn8401(m, p, j)
	a = m.M
	q = kd
	goto b
d:
	fT = m.Env.PyObject_RichCompare(m, p, j, int32(0))
	a = m.M
	if fT != 0 {
		q = fT
		goto b
	}
	d = h
	f = i
	e = c
	g = 496
	goto a
cz:
	fS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ka = m.G36
	if fS != ka {
		goto cA
	}
	kb = Fn8400(m, p, j)
	a = m.M
	q = kb
	goto b
c:
	j9 = m.G10
	q = j9
	goto b
bY:
	jO = m.G28
	if a4 != jO {
		goto cB
	}
	if p == j {
		goto c
	}
	fH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jP = m.G28
	if fH != jP {
		goto cC
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if a5 != cq {
		goto cD
	}
	a6 = int32(uint32(a5) >> 3)
cE:
	if a6 == 0 {
		goto r
	}
	if a6 == 1 {
		goto cv
	}
	fN = a6<<2 + 8
	cs = a6
	ct = p + fN
	cu = j + fN
cF:
	jR = *(*int32)(unsafe.Add(a, uint32(ct)))
	jS = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = jR - jS
	if uint32(cs) < 2 {
		a7 = cv
		goto N
	}
	fO = -4
	if cv == 0 {
		cs = cs + -1
		ct = ct + fO
		cu = cu + fO
		goto cF
	}
	a7 = cv
	goto N
bZ:
	jI = m.G28
	if fF != jI {
		goto d
	}
	aR = *(*float64)(unsafe.Add(a, uint32(p)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 15 < uint32(cp) {
		goto cG
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	jK = m.G9
	if base.F64_lt(aR, base.F64_convert_i32_s(jJ*(1-cp&3))) == 0 {
		goto c
	}
	q = jK
	goto b
cH:
	aM = h
	aN = i
	aO = c
	aP = 496
	aQ = n
	goto o
bV:
	fC = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if fC < 0 {
		goto cH
	}
	fD = fC
	goto bW
cG:
	if uint64(base.I64_reinterpret_f64(aR)<<1) < 18437736874454810624 {
		goto cI
	}
	jL = m.G9
	if base.F64_lt(aR, float64(0)) == 0 {
		goto c
	}
	q = jL
	goto b
cI:
	fG = cp & 3
	if base.F64_ge(aR, float64(0)) == 0 {
		goto cJ
	}
	if 1 < uint32(fG) {
		goto c
	}
	jM = m.G9
	if base.F64_lt(aR, float64(1.073741824e+09)) == 0 {
		goto d
	}
	q = jM
	goto b
cJ:
	jN = m.G9
	if fG == 0 {
		q = jN
		goto b
	}
	if base.F64_gt(aR, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto d
cB:
	jZ = m.G27
	if a4 != jZ {
		goto cK
	}
	if p == j {
		goto c
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	j1 = m.G27
	if j0 != j1 {
		goto d
	}
	fQ = m.Env.PyUnicode_Compare(m, p, j)
	a = m.M
	if fQ != -1 {
		goto aO
	}
	j2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j2 == 0 {
		goto aO
	}
	d = h
	f = i
	e = c
	g = 496
	goto a
cC:
	jT = m.G29
	if fH != jT {
		goto d
	}
	aS = *(*float64)(unsafe.Add(a, uint32(j)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 15 < uint32(cw) {
		goto cL
	}
	jU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	jV = m.G9
	if base.F64_gt(aS, base.F64_convert_i32_s(jU*(1-cw&3))) != 0 {
		q = jV
		goto b
	}
	goto c
cD:
	jQ = m.G9
	fI = 3
	cr = a5 & fI
	fJ = cq & fI
	if uint32(fJ) < uint32(cr) {
		aE = jQ
		goto M
	}
	if uint32(cr) < uint32(fJ) {
		goto r
	}
	fK = 3
	fL = int32(uint32(a5) >> (uint(fK) % 32))
	fM = (fL - int32(uint32(cq)>>(uint(fK)%32))) * (1 - cr)
	if fM != 0 {
		fW = fM
		goto aN
	}
	a6 = fL
	goto cE
cL:
	if uint64(base.I64_reinterpret_f64(aS)<<1) < 18437736874454810624 {
		goto cM
	}
	jW = m.G9
	if base.F64_gt(aS, float64(0)) == 0 {
		goto c
	}
	q = jW
	goto b
cM:
	fP = cw & 3
	if base.F64_ge(aS, float64(0)) == 0 {
		goto cN
	}
	jX = m.G9
	if 1 < uint32(fP) {
		q = jX
		goto b
	}
	if base.F64_lt(aS, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto d
cN:
	if fP == 0 {
		goto c
	}
	jY = m.G9
	if base.F64_gt(aS, float64(-1.073741824e+09)) == 0 {
		goto d
	}
	q = jY
	goto b
cK:
	j3 = m.G35
	if a4 != j3 {
		goto cO
	}
	if p == j {
		goto c
	}
	fR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	j4 = m.G35
	if fR != j4 {
		goto cP
	}
	j5 = Fn8398(m, p, j)
	a = m.M
	q = j5
	goto b
cO:
	j8 = m.G36
	if a4 != j8 {
		goto d
	}
	if p != j {
		goto cz
	}
	goto c
cP:
	j6 = m.G36
	if fR != j6 {
		goto d
	}
	j7 = Fn8399(m, p, j)
	a = m.M
	q = j7
	goto b
cA:
	kc = m.G35
	if fS == kc {
		goto cy
	}
	goto d
cw:
	fU = kf
	goto cx
ct:
	fV = 0 - a7
	goto cu
b3:
	a8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < f6 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = f6 + 1
cQ:
	f7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < f7 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = f7 + 1
cR:
	cA = 2
	cB = c + 8
	f8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < f8 {
		bq = cB
		br = cA
		W = a9
		av = a8
		goto F
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = f9
	if f9 != 0 {
		bq = cB
		br = cA
		W = a9
		av = a8
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	bq = cB
	br = cA
	W = a9
	av = a8
	goto F
b4:
	bs = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bs == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	gm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gm {
		goto O
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gn
	if gn != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 5
	ay = c
	goto h
}
func Fn11797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cf, gO, b, gP, bA, bB, cg, gQ, gR, V, a8, gS, gT, gU, a9, ch int32
	var l, bC, G, gV, bD, W, gW, ci, bE, ba, gX, gY, gZ, cj, ck, cl int32
	var bF, cm, g0, H, n, f, cn, g1, bG, g2, aw, co, cp, g3, g4, g5 int32
	var cq, w, g6, g7, bH, bI, cr, cs, ct, cu, cv, ax, ai, cw, c, cx int32
	var cy, cz, cA, g8, g9, ha, hb, cB, cC, cD, cE, hc, bJ, hd, ay, cF int32
	var cG, he, hf, hg, cH, x, cI, cJ, cK, cL, hh, hi, hj, hk, r, cM int32
	var cN, hl, cO, cP, hm, hn, ho, cQ, hp, cR, bb, cS, cT, cU, hq, bK int32
	var hr, az, cV, cW, hs, ht, hu, cX, y, cY, cZ, c0, c1, hv, hw, hx int32
	var hy, s, c2, c3, hz, c4, c5, hA, hB, hC, c6, hD, c7, bc, c8, c9 int32
	var da, hE, bL, hF, aA, db, dc, hG, hH, hI, dd, z, de, df, dg, dh int32
	var hJ, hK, hL, hM, t, di, dj, hN, dk, dl, hO, hP, hQ, dm, hR, dn int32
	var bd, do, dp, be, hS, dq, dr, hT, bM, hU, aB, ds, dt, hV, hW, hX int32
	var du, A, dv, dw, dx, dy, hY, hZ, h0, h1, u, dz, dA, dB, dC, h2 int32
	var bN, h3, aC, dD, dE, h4, h5, h6, dF, B, dG, dH, dI, dJ, h7, h8 int32
	var h9, ia, I, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, ib, bO int32
	var ic, aD, dV, dW, id, ie, ig, dX, C, ih, ii, bP, bQ, dY, dZ, d0 int32
	var d1, aE, aj, d2, d3, aF, d4, d5, d6, d7, d8, bR, ij, ik, aG, d9 int32
	var ea, il, im, bf, eb, ec, ed, ee, ef, eg, eh, ei, in, bS, io, aH int32
	var ej, ek, ip, iq, ir, el, D, em, en, eo, ep, is, it, iu, iv, e int32
	var bg, bh, eq, er, es, iw, bT, ix, aI, et, eu, iy, iz, iA, ev, d int32
	var aJ, iB, ew, iC, iD, iE, iF, ex, ey, iG, aK, bU, ez, bV, eA, eB int32
	var eC, eD, aL, eE, bW, bX, bY, iH, iI, bZ, eF, iJ, iK, iL, iM, iN int32
	var eG, iO, iP, eH, iQ, iR, iS, iT, iU, eI, iV, iW, iX, iY, E, iZ int32
	var i0, i1, i2, i3, bi, eJ, eK, ak, eL, i4, i5, aM, eM, bj, q, eN int32
	var eO, eP, eQ, eR, eS, i6, b0, i7, aN, eT, eU, i8, i9, ja, eV, al int32
	var jb, jc, o, eW, eX, eY, eZ, b1, e0, e1, X, jd, je, am, e2, e3 int32
	var e4, e5, e6, e7, jf, jg, J, jh, e8, ji, e9, jj, jk, v, fa, fb int32
	var jl, jm, aO, fc, jn, jo, b2, b3, fd, fe, ff, fg, b4, aP, fh, fi int32
	var F, fj, fk, fl, fm, jp, jq, an, Y, fn, fo, fp, fq, jr, js, ao int32
	var fr, fs, ft, fu, fv, jt, fw, bk, aQ, bl, bm, fx, fy, fz, fA, fB int32
	var fC, fD, fE, fF, b5, b6, fG, fH, fI, fJ, fK, ju, bn, bo, fL, bp int32
	var fM, fN, fO, fP, jv, fQ, jw, fR, jx, jy, b7, b8, b9, fS, fT, ap int32
	var aq, ar, as, fU, aR, at, aS, aT, aU, aV, fV, fW, Z, aa, ab, ac int32
	var ad, fX, fY, aW, aX, aY, aZ, K, L, N, O, fZ, f0, f1, f2, au int32
	var av, f3, f4, f5, f6, f7, f8, ca, h, i, j, k, g, p, a0, jz int32
	var ae, P, jA, f9, jB, jC, jD, jE, jF, cb, ga, cc, gb, jG, gc, cd int32
	var gd, jH, jI, ce, jJ, bq, ge, br, gf, gg, gh, bs, gi, gj, gk, gl int32
	var gm, gn, gp, bt, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB int32
	var Q, R, S, T, gC, gD, gE, a1, a2, a3, a4, a5, bu, bv, bw, bx int32
	var by, gF, gG, af, U, ag, ah, gH, gI, gJ, gK, bz, gL, gM, gN, a6 int32
	var a7 int32
	var jK int64
	var jL, jM, jN, jO, jP float64
	_, _ = gU, gZ
	cf = 0
	gO = m.G0
	b = gO - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
	gP = m.G1
	jK = *(*int64)(unsafe.Add(a, uint32(gP)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jK
	if l3 == cf {
		goto R
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bA < 0 {
		goto c
	}
	if bA == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto bh
	default:
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ba + 59765
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ba + 104833
	gX = m.G12
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = m.Env.PyErr_Format(m, gY, ba+104287, b)
	a = m.M
c:
	gN = m.G1
	Fn11626(m, gN+59757, 235, gN+2932)
	a = m.M
	a6 = 0
	a7 = b
k:
	m.G0 = a7 + 80
	return a6
T:
	cn = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[100])))
	bG = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[101])))
	g2 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, g1, bG, g2)
	a = m.M
	if aw == 0 {
		goto bj
	}
	co = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < co {
		w = aw
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = co + 1
	w = aw
U:
	g6 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	g7 = m.G21
	if g6 == g7 {
		goto bk
	}
	cv = -2147483647
	ax = w
	ai = 0
	cw = bC
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	c = Fn11635(m, ax, cw, cv)
	a = m.M
	if ai == 0 {
		goto q
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cx {
		goto q
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cy
	if cy != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
q:
	cz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cz {
		goto V
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cA
	if cA != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
V:
	if c == 0 {
		goto r
	}
	g8 = m.G9
	if c == g8 {
		goto W
	}
	g9 = m.G10
	if c == g9 {
		goto W
	}
	ha = m.G5
	if c != ha {
		goto bm
	}
W:
	hb = m.G9
	cD = base.B2i32(c == hb)
bn:
	if cD == 0 {
		goto s
	}
	cE = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[100])))
	bJ = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[102])))
	hd = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bJ, hd)
	a = m.M
	if ay == 0 {
		goto bo
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cF {
		x = ay
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cF + 1
	x = ay
X:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+52))
	cK = *(*int32)(unsafe.Add(a, uint32(cI)+56))
	if cK == 0 {
		goto Y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if cL == 0 {
		goto Y
	}
	hh = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, x)
	a = m.M
	r = hh
Z:
	if r == 0 {
		fS = x
		goto aa
	}
	cM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cM {
		goto ab
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cN
	if cN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ab:
	hl = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[103])))
	if r != cO {
		goto bp
	}
	bb = 1
t:
	cS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cS {
		goto ac
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cT
	if cT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ac:
	if bb == 0 {
		goto u
	}
	cU = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[100])))
	bK = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[104])))
	hr = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, hq, bK, hr)
	a = m.M
	if az == 0 {
		goto bq
	}
	cV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cV {
		y = az
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cV + 1
	y = az
ad:
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+52))
	c0 = *(*int32)(unsafe.Add(a, uint32(cY)+56))
	if c0 == 0 {
		goto ae
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	if c1 == 0 {
		goto ae
	}
	hv = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, c, y)
	a = m.M
	s = hv
af:
	if s != 0 {
		goto br
	}
	b8 = y
	b9 = 0
ag:
	K = b8
	L = b9
	N = 0
	O = 239
h:
	fZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fZ {
		h = c
		i = b
		j = L
		k = N
		g = f
		p = O
		goto a
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f0
	if f0 != 0 {
		h = c
		i = b
		j = L
		k = N
		g = f
		p = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = c
	i = b
	j = L
	k = N
	g = f
	p = O
a:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+88))
	jz = m.G55
	if a0 == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(jz)))
	if ae != P {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = 0
	br = a0
bt:
	gf = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gf {
		goto v
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gg
	if gg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
v:
	gh = *(*int32)(unsafe.Add(a, uint32(G)+92))
	bs = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = H
	if bs == 0 {
		goto w
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gi {
		goto w
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gj
	if gj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
w:
	if n == 0 {
		goto x
	}
	gk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gk {
		goto x
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gl
	if gl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if g == 0 {
		Q = h
		R = i
		S = j
		T = k
		goto d
	}
	gm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gm {
		Q = h
		R = i
		S = j
		T = k
		goto d
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gn
	if gn == 0 {
		gx = h
		gy = i
		gz = j
		gA = k
		gB = g
		goto ah
	}
	Q = h
	R = i
	S = j
	T = k
d:
	gC = m.G10
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < gD {
		a1 = Q
		a2 = gC
		a3 = R
		a4 = S
		a5 = T
		goto y
	}
	gE = m.G10
	*(*int32)(unsafe.Add(a, uint32(gE))) = gD + 1
	a1 = Q
	a2 = gE
	a3 = R
	a4 = S
	a5 = T
y:
	if a1 == 0 {
		af = a2
		U = a3
		ag = a4
		ah = a5
		goto z
	}
	bu = a1
	bv = a2
	bw = a3
	bx = a4
	by = a5
bu:
	gF = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < gF {
		af = bv
		U = bw
		ag = bx
		ah = by
		goto z
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = gG
	if gG != 0 {
		af = bv
		U = bw
		ag = bx
		ah = by
		goto z
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	af = bv
	U = bw
	ag = bx
	ah = by
z:
	if ah == 0 {
		goto A
	}
	gH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gH {
		goto A
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gI
	if gI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
A:
	if ag == 0 {
		goto B
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gJ {
		goto B
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gK
	if gK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
B:
	bz = *(*int32)(unsafe.Add(a, uint32(U)+60))
	if bz == 0 {
		a6 = af
		a7 = U
		goto k
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gL {
		a6 = af
		a7 = U
		goto k
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = gM
	if gM != 0 {
		a6 = af
		a7 = U
		goto k
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	a6 = af
	a7 = U
	goto k
bv:
	cl = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cl {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cl + 1
bw:
	bF = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cm {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cm + 1
bx:
	g0 = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	H = W
	n = bF
	f = g0
	goto T
by:
	if V == 0 {
		goto c
	}
	cj = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cj {
		goto c
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ck
	if ck != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto c
C:
	bC = b + 68
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(G)+92))
	bD = gV
bz:
	W = *(*int32)(unsafe.Add(a, uint32(bD)))
	if W == 0 {
		goto bA
	}
	gW = m.G5
	if W != gW {
		goto bv
	}
bA:
	ci = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if ci != 0 {
		bD = ci
		goto bz
	}
	bE = 0
	H = bE
	n = bE
	f = bE
	goto T
R:
	if l2 != 1 {
		goto bi
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ch {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = ch + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	l = a9
	goto C
S:
	gQ = m.G1
	gR = Fn11780(m, l3, l1+l2<<2, b+64, b+60, l2, bA, gQ+59765)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if gR < 0 {
		goto by
	}
	if l2 != 0 {
		l = V
		goto C
	}
	if V != 0 {
		l = V
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	a8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a8 + 59765
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8 + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a8 + 104833
	gS = m.G12
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, a8+104287, b+32)
	a = m.M
	goto c
bh:
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < cg {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = cg + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bB
	goto S
ah:
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
	Q = gx
	R = gy
	S = gz
	T = gA
	goto d
r:
	ca = 0
	h = ca
	i = b
	j = ca
	k = ca
	g = f
	p = 237
	goto a
bj:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto bD
	}
	g3 = m.G16
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_GivenExceptionMatches(m, cp, g4)
	a = m.M
	if g5 == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bD:
	cq = Fn11645(m, bG)
	a = m.M
	if cq == 0 {
		goto r
	}
	w = cq
	goto U
bk:
	bH = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cr {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cr + 1
bE:
	cs = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cs {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cs + 1
bF:
	ct = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ct {
		goto ai
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cu
	if cu != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	cv = 2
	ax = bH
	ai = bI
	cw = b + 64
	goto bl
bm:
	cB = 0
	cC = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cB <= cC {
		cD = cC
		goto bn
	}
	h = c
	i = b
	j = cB
	k = 0
	g = f
	p = 238
	goto a
D:
	if n == 0 {
		goto E
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f3 {
		goto E
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = f4
	if f4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	if H == 0 {
		goto F
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f5 {
		goto F
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f6
	if f6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	if f == 0 {
		Q = c
		R = b
		S = au
		T = av
		goto d
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f7 {
		Q = c
		R = b
		S = au
		T = av
		goto d
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f8
	if f8 != 0 {
		Q = c
		R = b
		S = au
		T = av
		goto d
	}
	gx = c
	gy = b
	gz = au
	gA = av
	gB = f
	goto ah
s:
	f2 = 0
	au = f2
	av = f2
	goto D
e:
	f1 = 0
	h = c
	i = b
	j = f1
	k = f1
	g = f
	p = 239
	goto a
bo:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto bG
	}
	he = m.G16
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, cG, hf)
	a = m.M
	if hg == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bG:
	cH = Fn11645(m, bJ)
	a = m.M
	if cH == 0 {
		goto e
	}
	x = cH
	goto X
Y:
	if cJ == 0 {
		goto bH
	}
	hi = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	if hi != 0 {
		hj = Fn11798(m, c, x)
		a = m.M
		r = hj
		goto Z
	}
bH:
	hk = Fn11799(m, c, x)
	a = m.M
	r = hk
	goto Z
m:
	if aW == 0 {
		h = c
		i = b
		j = aX
		k = aY
		g = f
		p = aZ
		goto a
	}
	K = aW
	L = aX
	N = aY
	O = aZ
	goto h
i:
	fX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fX {
		aW = Z
		aX = aa
		aY = ab
		aZ = ad
		goto m
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fY
	if fY != 0 {
		aW = Z
		aX = aa
		aY = ab
		aZ = ad
		goto m
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	aW = Z
	aX = aa
	aY = ab
	aZ = ad
	goto m
n:
	fV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fV {
		goto aj
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fW
	if fW != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aj:
	if aU == 0 {
		aW = aR
		aX = aS
		aY = aT
		aZ = aV
		goto m
	}
	Z = aR
	aa = aS
	ab = aT
	ac = aU
	ad = aV
	goto i
f:
	fU = 0
	aR = ap
	at = aq
	aS = fU
	aT = fU
	aU = ar
	aV = as
	goto n
aa:
	fT = 0
	ap = fT
	aq = fS
	ar = fT
	as = 239
	goto f
bp:
	cP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	hm = m.G28
	if cP == hm {
		hn = *(*int32)(unsafe.Add(a, uint32(r)+8))
		bb = hn & 1
		goto t
	}
	ho = m.G29
	if cP == ho {
		jL = *(*float64)(unsafe.Add(a, uint32(r)+8))
		bb = base.F64_eq(jL, float64(0))
		goto t
	}
	cQ = 0
	hp = m.Env.PyObject_RichCompare(m, r, cO, int32(2))
	a = m.M
	cR = Fn11800(m, hp)
	a = m.M
	if cR < cQ {
		b8 = r
		b9 = cQ
		goto ag
	}
	bb = cR
	goto t
G:
	fL = *(*int32)(unsafe.Add(a, uint32(G)+92))
	bp = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = H
	if bp == 0 {
		goto H
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fM {
		goto H
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fN
	if fN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
H:
	if n == 0 {
		goto I
	}
	fO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fO {
		goto I
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fP
	if fP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	jv = m.G9
	if f != 0 {
		goto bI
	}
	bu = c
	bv = jv
	bw = b
	bx = bo
	by = bn
	goto bu
ak:
	ju = m.G9
	*(*int32)(unsafe.Add(a, uint32(ju))) = fI + 1
	bn = fK
	bo = fJ
	goto G
u:
	dr = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[100])))
	bM = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[105])))
	hU = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, hT, bM, hU)
	a = m.M
	if aB == 0 {
		goto bJ
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ds {
		A = aB
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ds + 1
	A = aB
al:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+52))
	dx = *(*int32)(unsafe.Add(a, uint32(dv)+56))
	if dx == 0 {
		goto am
	}
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	if dy == 0 {
		goto am
	}
	hY = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	u = hY
an:
	if u != 0 {
		goto bK
	}
	dz = 0
	K = A
	L = dz
	N = dz
	O = 241
	goto h
bq:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bL
	}
	hs = m.G16
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = m.Env.PyErr_GivenExceptionMatches(m, cW, ht)
	a = m.M
	if hu == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bL:
	cX = Fn11645(m, bK)
	a = m.M
	if cX == 0 {
		goto e
	}
	y = cX
	goto ad
ae:
	if cZ == 0 {
		goto bM
	}
	hw = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	if hw != 0 {
		hx = Fn11798(m, c, y)
		a = m.M
		s = hx
		goto af
	}
bM:
	hy = Fn11799(m, c, y)
	a = m.M
	s = hy
	goto af
br:
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c2 {
		goto ao
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c3
	if c3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ao:
	hz = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[103])))
	if s != c4 {
		goto bN
	}
	bc = 1
J:
	c8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c8 {
		goto ap
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c9
	if c9 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ap:
	if bc == 0 {
		goto u
	}
	da = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[100])))
	bL = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[106])))
	hF = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hE, bL, hF)
	a = m.M
	if aA == 0 {
		goto bO
	}
	db = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < db {
		z = aA
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = db + 1
	z = aA
aq:
	de = *(*int32)(unsafe.Add(a, uint32(c)+4))
	df = *(*int32)(unsafe.Add(a, uint32(de)+52))
	dg = *(*int32)(unsafe.Add(a, uint32(de)+56))
	if dg == 0 {
		goto ar
	}
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	if dh == 0 {
		goto ar
	}
	hJ = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	t = hJ
as:
	if t == 0 {
		fS = z
		goto aa
	}
	di = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < di {
		goto at
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dj
	if dj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
at:
	hN = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[103])))
	if t != dk {
		goto bP
	}
	bd = 1
K:
	do = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < do {
		goto au
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dp
	if dp != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
au:
	if bd == 0 {
		goto u
	}
	be = 0
	hS = m.G9
	dq = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741824 <= dq {
		bn = be
		bo = be
		goto G
	}
	fI = dq
	fJ = be
	fK = be
	goto ak
bN:
	c5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hA = m.G28
	if c5 == hA {
		hB = *(*int32)(unsafe.Add(a, uint32(s)+8))
		bc = hB & 1
		goto J
	}
	hC = m.G29
	if c5 == hC {
		jM = *(*float64)(unsafe.Add(a, uint32(s)+8))
		bc = base.F64_eq(jM, float64(0))
		goto J
	}
	c6 = 0
	hD = m.Env.PyObject_RichCompare(m, s, c4, int32(2))
	a = m.M
	c7 = Fn11800(m, hD)
	a = m.M
	if c6 <= c7 {
		bc = c7
		goto J
	}
	ap = c6
	aq = s
	ar = 0
	as = 239
	goto f
bO:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		goto bQ
	}
	hG = m.G16
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	hI = m.Env.PyErr_GivenExceptionMatches(m, dc, hH)
	a = m.M
	if hI == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	dd = Fn11645(m, bL)
	a = m.M
	if dd == 0 {
		goto e
	}
	z = dd
	goto aq
ar:
	if df == 0 {
		goto bR
	}
	hK = *(*int32)(unsafe.Add(a, uint32(df)+12))
	if hK != 0 {
		hL = Fn11798(m, c, z)
		a = m.M
		t = hL
		goto as
	}
bR:
	hM = Fn11799(m, c, z)
	a = m.M
	t = hM
	goto as
bP:
	dl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hO = m.G28
	if dl == hO {
		hP = *(*int32)(unsafe.Add(a, uint32(t)+8))
		bd = hP & 1
		goto K
	}
	hQ = m.G29
	if dl == hQ {
		jN = *(*float64)(unsafe.Add(a, uint32(t)+8))
		bd = base.F64_eq(jN, float64(0))
		goto K
	}
	dm = 0
	hR = m.Env.PyObject_RichCompare(m, t, dk, int32(2))
	a = m.M
	dn = Fn11800(m, hR)
	a = m.M
	if dn < dm {
		b8 = t
		b9 = dm
		goto ag
	}
	bd = dn
	goto K
av:
	fH = 0
	h = c
	i = b
	j = fH
	k = fH
	g = f
	p = 241
	goto a
bJ:
	dt = m.Env.PyErr_Occurred(m)
	a = m.M
	if dt == 0 {
		goto bS
	}
	hV = m.G16
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.Env.PyErr_GivenExceptionMatches(m, dt, hW)
	a = m.M
	if hX == 0 {
		goto av
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	du = Fn11645(m, bM)
	a = m.M
	if du == 0 {
		goto av
	}
	A = du
	goto al
am:
	if dw == 0 {
		goto bT
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	if hZ != 0 {
		h0 = Fn11798(m, c, A)
		a = m.M
		u = h0
		goto an
	}
bT:
	h1 = Fn11799(m, c, A)
	a = m.M
	u = h1
	goto an
bK:
	dA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dA {
		goto aw
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dB
	if dB != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aw:
	dC = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[100])))
	bN = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[107])))
	h3 = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, h2, bN, h3)
	a = m.M
	if aC == 0 {
		goto bU
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dD {
		B = aC
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = dD + 1
	B = aC
ax:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+52))
	dI = *(*int32)(unsafe.Add(a, uint32(dG)+56))
	if dI == 0 {
		goto ay
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	if dJ == 0 {
		goto ay
	}
	h7 = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	I = h7
az:
	dK = 241
	if I != 0 {
		goto bV
	}
	ap = B
	aq = u
	ar = 0
	as = dK
	goto f
aA:
	fG = 0
	ap = fG
	aq = u
	ar = fG
	as = 241
	goto f
bU:
	dE = m.Env.PyErr_Occurred(m)
	a = m.M
	if dE == 0 {
		goto bW
	}
	h4 = m.G16
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_GivenExceptionMatches(m, dE, h5)
	a = m.M
	if h6 == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	dF = Fn11645(m, bN)
	a = m.M
	if dF == 0 {
		goto aA
	}
	B = dF
	goto ax
ay:
	if dH == 0 {
		goto bX
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	if h8 != 0 {
		h9 = Fn11798(m, c, B)
		a = m.M
		I = h9
		goto az
	}
bX:
	ia = Fn11799(m, c, B)
	a = m.M
	I = ia
	goto az
bV:
	dL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dL {
		goto aB
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dM
	if dM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aB:
	dN = 0
	dO = Fn11801(m, u, I)
	a = m.M
	if dO < dN {
		ap = dN
		aq = u
		ar = I
		as = dK
		goto f
	}
	dP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dP {
		goto aC
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dQ
	if dQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aC:
	dR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dR {
		goto aD
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dS
	if dS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aD:
	if dO == 0 {
		goto s
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dT {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dT + 1
bY:
	dU = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[100])))
	bO = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[108])))
	ic = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, ib, bO, ic)
	a = m.M
	if aD == 0 {
		goto bZ
	}
	dV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dV {
		C = aD
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dV + 1
	C = aD
aE:
	ih = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ii = m.G21
	if ih == ii {
		goto b0
	}
	aE = C
	aj = 0
	d2 = -2147483647
	d3 = bC
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	aF = Fn11635(m, aE, d3, d2)
	a = m.M
	if aj == 0 {
		goto L
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < d4 {
		goto L
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d5
	if d5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
L:
	d6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < d6 {
		goto aF
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = d7
	if d7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aF:
	d8 = 243
	bR = 0
	if aF == bR {
		b5 = bR
		b6 = d8
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ij = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	aG = Fn11635(m, ik, b+68, -2147483647)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d9 {
		goto aG
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ea
	if ea != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aG:
	if aG == 0 {
		b5 = bR
		b6 = d8
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	il = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	bf = m.Env.PyObject_VectorcallMethod(m, im, b+64, int32(-2147483646), int32(0))
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eb {
		goto aH
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ec
	if ec != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aH:
	ed = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ed {
		goto aI
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ee
	if ee != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aI:
	ef = 0
	if bf != 0 {
		goto b2
	}
	h = c
	i = b
	j = ef
	k = 0
	g = f
	p = 243
	goto a
M:
	ap = b5
	aq = l
	ar = 0
	as = b6
	goto f
aJ:
	b5 = 0
	b6 = 243
	goto M
bZ:
	dW = m.Env.PyErr_Occurred(m)
	a = m.M
	if dW == 0 {
		goto b3
	}
	id = m.G16
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	ig = m.Env.PyErr_GivenExceptionMatches(m, dW, ie)
	a = m.M
	if ig == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	dX = Fn11645(m, bO)
	a = m.M
	if dX == 0 {
		goto aJ
	}
	C = dX
	goto aE
b0:
	bP = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dY {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dY + 1
b4:
	dZ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < dZ {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = dZ + 1
b5:
	d0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < d0 {
		goto aK
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d1
	if d1 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aK:
	aE = bP
	aj = bQ
	d2 = 2
	d3 = b + 64
	goto b1
b2:
	eg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eg {
		goto aL
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = eh
	if eh != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aL:
	ei = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[100])))
	bS = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[104])))
	io = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, in, bS, io)
	a = m.M
	if aH == 0 {
		goto b6
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ej {
		D = aH
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ej + 1
	D = aH
aM:
	em = *(*int32)(unsafe.Add(a, uint32(c)+4))
	en = *(*int32)(unsafe.Add(a, uint32(em)+52))
	eo = *(*int32)(unsafe.Add(a, uint32(em)+56))
	if eo == 0 {
		goto aN
	}
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	if ep == 0 {
		goto aN
	}
	is = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, c, D)
	a = m.M
	e = is
aO:
	bg = 244
	bh = 0
	if e == bh {
		fC = bh
		fD = D
		fE = bg
		goto aP
	}
	eq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eq {
		goto aQ
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = er
	if er != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aQ:
	es = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[100])))
	bT = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[111])))
	ix = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, iw, bT, ix)
	a = m.M
	if aI == 0 {
		goto b7
	}
	et = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < et {
		d = aI
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = et + 1
	d = aI
aR:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iB = m.G29
	if aJ != iB {
		goto b8
	}
	ew = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iC = m.G29
	if ew != iC {
		goto b9
	}
	jO = *(*float64)(unsafe.Add(a, uint32(e)+8))
	jP = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_ge(jO, jP) == 0 {
		goto ca
	}
	q = 1
b:
	eN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eN {
		goto aS
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eO
	if eO != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aS:
	eP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eP {
		goto aT
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eQ
	if eQ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aT:
	if q == 0 {
		goto s
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eR {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eR + 1
cb:
	eS = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[100])))
	b0 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[111])))
	i7 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, i6, b0, i7)
	a = m.M
	if aN == 0 {
		goto cc
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eT {
		al = aN
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eT + 1
	al = aN
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	jb = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	o = m.Env.PyObject_VectorcallMethod(m, jc, b+64, int32(-2147483646), int32(0))
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eW {
		goto aV
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eX
	if eX != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aV:
	eY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eY {
		goto aW
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eZ
	if eZ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aW:
	b1 = 0
	if o != 0 {
		goto cd
	}
	h = c
	i = b
	j = b1
	k = 0
	g = f
	p = 245
	goto a
aX:
	h = c
	i = b
	j = ef
	k = 0
	g = f
	p = 244
	goto a
b6:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto ce
	}
	ip = m.G16
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = m.Env.PyErr_GivenExceptionMatches(m, ek, iq)
	a = m.M
	if ir == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ce:
	el = Fn11645(m, bS)
	a = m.M
	if el == 0 {
		goto aX
	}
	D = el
	goto aM
aN:
	if en == 0 {
		goto cf
	}
	it = *(*int32)(unsafe.Add(a, uint32(en)+12))
	if it != 0 {
		iu = Fn11798(m, c, D)
		a = m.M
		e = iu
		goto aO
	}
cf:
	iv = Fn11799(m, c, D)
	a = m.M
	e = iv
	goto aO
aP:
	fF = 0
	Z = fF
	aa = fF
	ab = fC
	ac = fD
	ad = fE
	goto i
aY:
	fB = 0
	K = e
	L = fB
	N = fB
	O = 244
	goto h
b7:
	eu = m.Env.PyErr_Occurred(m)
	a = m.M
	if eu == 0 {
		goto cg
	}
	iy = m.G16
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = m.Env.PyErr_GivenExceptionMatches(m, eu, iz)
	a = m.M
	if iA == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	ev = Fn11645(m, bT)
	a = m.M
	if ev == 0 {
		goto aY
	}
	d = ev
	goto aR
o:
	q = int32(uint32(bj^-1) >> 31)
	goto b
N:
	if aM != 0 {
		goto ch
	}
	q = 1
	goto b
ca:
	q = 0
	goto b
ci:
	i4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = i4 - i5
	goto N
aZ:
	q = int32(uint32(eG^-1) >> 31)
	goto b
j:
	eL = 0
	if eL <= ak {
		q = ak
		goto b
	}
	Z = e
	aa = 0
	ab = eL
	ac = d
	ad = bg
	goto i
g:
	E = m.Env.PyObject_RichCompare(m, e, d, int32(5))
	a = m.M
	if E != 0 {
		goto cj
	}
	Z = e
	aa = 0
	ab = bh
	ac = d
	ad = bg
	goto i
b8:
	iF = m.G28
	if aJ != iF {
		goto ck
	}
	ex = 1
	if e == d {
		q = ex
		goto b
	}
	ey = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iG = m.G28
	if ey != iG {
		goto cl
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aK != bU {
		goto cm
	}
	aL = int32(uint32(aK) >> 3)
cn:
	if aL == 0 {
		q = ex
		goto b
	}
	if aL == 1 {
		goto ci
	}
	eE = aL<<2 + 8
	bW = e + eE
	bX = aL
	bY = d + eE
co:
	iH = *(*int32)(unsafe.Add(a, uint32(bW)))
	iI = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = iH - iI
	if uint32(bX) < 2 {
		aM = bZ
		goto N
	}
	eF = -4
	if bZ == 0 {
		bW = bW + eF
		bX = bX + -1
		bY = bY + eF
		goto co
	}
	aM = bZ
	goto N
b9:
	iD = m.G28
	if ew != iD {
		goto g
	}
	iE = Fn11802(m, e, d)
	a = m.M
	ak = iE
	goto j
ck:
	iL = m.G27
	if aJ != iL {
		goto cp
	}
	if e != d {
		goto cq
	}
	q = 1
	goto b
cl:
	iJ = m.G29
	if ey != iJ {
		goto g
	}
	iK = Fn11803(m, e, d)
	a = m.M
	ak = iK
	goto j
cm:
	ez = 3
	bV = aK & ez
	eA = bU & ez
	if !(uint32(bV) <= uint32(eA)) {
		bj = -1
		goto o
	}
	if !(uint32(eA) <= uint32(bV)) {
		bj = 1
		goto o
	}
	eB = 3
	eC = int32(uint32(aK) >> (uint(eB) % 32))
	eD = (eC - int32(uint32(bU)>>(uint(eB)%32))) * (1 - bV)
	if eD != 0 {
		bj = eD
		goto o
	}
	aL = eC
	goto cn
cp:
	iP = m.G35
	if aJ != iP {
		goto cr
	}
	if e != d {
		goto cs
	}
	q = 1
	goto b
cq:
	iM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iN = m.G27
	if iM != iN {
		goto g
	}
	eG = m.Env.PyUnicode_Compare(m, e, d)
	a = m.M
	if eG != -1 {
		goto aZ
	}
	iO = m.Env.PyErr_Occurred(m)
	a = m.M
	if iO == 0 {
		goto aZ
	}
	Z = e
	aa = 0
	ab = bh
	ac = d
	ad = bg
	goto i
cr:
	iU = m.G36
	if aJ != iU {
		goto g
	}
	if e != d {
		goto ct
	}
	q = 1
	goto b
cs:
	eH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iQ = m.G35
	if eH == iQ {
		iR = Fn11804(m, e, d)
		a = m.M
		q = iR
		goto b
	}
	iS = m.G36
	if eH != iS {
		goto g
	}
	iT = Fn11805(m, e, d)
	a = m.M
	q = iT
	goto b
ct:
	eI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iV = m.G36
	if eI == iV {
		iW = Fn11806(m, e, d)
		a = m.M
		q = iW
		goto b
	}
	iX = m.G35
	if eI != iX {
		goto g
	}
	iY = Fn11807(m, e, d)
	a = m.M
	q = iY
	goto b
cj:
	iZ = m.G9
	if E == iZ {
		goto a0
	}
	i0 = m.G10
	if E == i0 {
		goto a0
	}
	i1 = m.G5
	if E != i1 {
		goto cu
	}
a0:
	i2 = m.G9
	bi = base.B2i32(E == i2)
cv:
	eJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eJ {
		ak = bi
		goto j
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eK
	if eK != 0 {
		ak = bi
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	ak = bi
	goto j
cu:
	i3 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	bi = i3
	goto cv
ch:
	if aK&2 != 0 {
		goto cw
	}
	eM = aM
cx:
	bj = eM
	goto o
cw:
	eM = 0 - aM
	goto cx
a1:
	fA = 0
	K = l
	L = fA
	N = fA
	O = 245
	goto h
cc:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto cy
	}
	i8 = m.G16
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ja = m.Env.PyErr_GivenExceptionMatches(m, eU, i9)
	a = m.M
	if ja == 0 {
		goto a1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	eV = Fn11645(m, b0)
	a = m.M
	if eV == 0 {
		goto a1
	}
	al = eV
	goto aU
cd:
	e0 = 246
	e1 = m.Env.PyObject_Size(m, o)
	a = m.M
	if e1 == -1 {
		h = c
		i = b
		j = b1
		k = o
		g = f
		p = e0
		goto a
	}
	X = m.Env.PyLong_FromSsize_t(m, e1)
	a = m.M
	if X == 0 {
		h = c
		i = b
		j = b1
		k = o
		g = f
		p = e0
		goto a
	}
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[111])))
	am = Fn11624(m, je)
	a = m.M
	if am == 0 {
		fC = o
		fD = X
		fE = 246
		goto aP
	}
	e2 = 0
	e3 = Fn11808(m, X, am)
	a = m.M
	if !(e2 <= e3) {
		aR = e2
		at = am
		aS = 0
		aT = o
		aU = X
		aV = 246
		goto n
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e4 {
		goto a2
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e5
	if e5 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a2:
	e6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e6 {
		goto a3
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e7
	if e7 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a3:
	if e3 == 0 {
		au = 0
		av = o
		goto D
	}
	jf = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[113])))
	J = Fn11624(m, jg)
	a = m.M
	if J == 0 {
		goto a4
	}
	jh = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[114])))
	ji = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if e9 == 0 {
		goto cz
	}
	jj = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, J, e8)
	a = m.M
	v = jj
cA:
	if v != 0 {
		goto cB
	}
	K = J
	L = 0
	N = o
	O = 247
	goto h
a4:
	h = c
	i = b
	j = 0
	k = o
	g = f
	p = 247
	goto a
cz:
	jk = m.Env.PyObject_GetAttr(m, J, e8)
	a = m.M
	v = jk
	goto cA
cB:
	fa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fa {
		goto a5
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fb
	if fb != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a5:
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[115])))
	aO = Fn11624(m, jm)
	a = m.M
	if aO != 0 {
		goto cC
	}
	fc = 0
	bk = fc
	aQ = v
	bl = fc
	bm = 247
a6:
	fx = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fx {
		goto a7
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fy
	if fy != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a7:
	if bk == 0 {
		h = c
		i = b
		j = bl
		k = o
		g = f
		p = bm
		goto a
	}
	fz = 0
	aR = fz
	at = bk
	aS = bl
	aT = o
	aU = fz
	aV = bm
	goto n
cC:
	jn = *(*int32)(unsafe.Add(a, uint32(v)+4))
	jo = m.G21
	if jn == jo {
		goto cD
	}
	b4 = 0
	aP = v
	fh = -2147483646
	fi = bC
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	F = Fn11635(m, aP, fi, fh)
	a = m.M
	Fn11604(m, b4)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fj {
		goto a8
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fk
	if fk != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
a8:
	fl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fl {
		goto a9
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fm
	if fm != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
a9:
	if F == 0 {
		goto a4
	}
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[116])))
	an = Fn11624(m, jq)
	a = m.M
	if an != 0 {
		goto cF
	}
	h = c
	i = b
	j = F
	k = o
	g = f
	p = 248
	goto a
cD:
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fd {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fd + 1
cG:
	fe = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fe {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fe + 1
cH:
	ff = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ff {
		goto ba
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fg
	if fg != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ba:
	b4 = b3
	aP = b2
	fh = 3
	fi = b + 64
	goto cE
cF:
	Y = Fn11809(m, F, an)
	a = m.M
	if Y == 0 {
		fn = 0
		aR = fn
		at = an
		aS = F
		aT = o
		aU = fn
		aV = 248
		goto n
	}
	fo = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fo {
		goto bb
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fp
	if fp != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bb:
	fq = 248
	jr = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[117])))
	ao = Fn11624(m, js)
	a = m.M
	if ao == 0 {
		bk = 0
		aQ = Y
		bl = F
		bm = fq
		goto a6
	}
	fr = Fn11801(m, Y, ao)
	a = m.M
	if fr < 0 {
		bk = ao
		aQ = Y
		bl = F
		bm = fq
		goto a6
	}
	fs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fs {
		goto bc
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ft
	if ft != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bc:
	fu = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fu {
		goto bd
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fv
	if fv != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bd:
	if fr == 0 {
		au = F
		av = o
		goto D
	}
	jt = m.G9
	fw = *(*int32)(unsafe.Add(a, uint32(jt)))
	if fw < 1073741824 {
		fI = fw
		fJ = F
		fK = o
		goto ak
	}
	bn = o
	bo = F
	goto G
bI:
	fQ = *(*int32)(unsafe.Add(a, uint32(f)))
	jw = m.G9
	if 1073741823 < fQ {
		b7 = jw
		goto be
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fR
	jx = m.G9
	if fR != 0 {
		b7 = jx
		goto be
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	jy = m.G9
	b7 = jy
be:
	a1 = c
	a2 = b7
	a3 = b
	a4 = bo
	a5 = bn
	goto y
l:
	gp = *(*int32)(unsafe.Add(a, uint32(G)+92))
	bt = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = H
	if bt == 0 {
		goto O
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gq {
		goto O
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gr
	if gr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
O:
	if n == 0 {
		goto P
	}
	gs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gs {
		goto P
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gt
	if gt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	if g == 0 {
		goto Q
	}
	gu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gu {
		goto Q
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gv
	if gv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	gw = m.G1
	Fn11626(m, gw+59757, p, gw+2932)
	a = m.M
	a1 = h
	a2 = 0
	a3 = i
	a4 = j
	a5 = k
	goto y
bs:
	jA = *(*int32)(unsafe.Add(a, uint32(P)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(jA)+84))
	if f9&67108864 == 0 {
		goto cI
	}
	jB = Fn11646(m, ae, P)
	a = m.M
	ce = jB
bf:
	if ce == 0 {
		goto l
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(G)+88))
	bq = jJ
bg:
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = ge
	if bq == ge {
		goto v
	}
	br = bq
	goto bt
cI:
	jC = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+84))
	if -1 < jD {
		goto p
	}
	if -1 < f9 {
		goto p
	}
	jE = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if jE&1073741824 == 0 {
		goto p
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if jF&64 == 0 {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ae)+172))
	if cb == 0 {
		goto cJ
	}
	ga = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if ga < 1 {
		goto l
	}
	cc = cb + 16
	gb = ga
cK:
	jG = *(*int32)(unsafe.Add(a, uint32(cc)))
	if jG == P {
		bq = a0
		goto bg
	}
	gc = gb + -1
	if gc == 0 {
		goto l
	}
	cc = cc + 4
	gb = gc
	goto cK
p:
	jI = m.Env.PyErr_GivenExceptionMatches(m, ae, P)
	a = m.M
	ce = jI
	goto bf
cJ:
	cd = ae
cL:
	if cd == 0 {
		goto cM
	}
	gd = *(*int32)(unsafe.Add(a, uint32(cd)+128))
	if gd != P {
		cd = gd
		goto cL
	}
	bq = a0
	goto bg
cM:
	jH = m.G18
	ce = base.B2i32(P == jH)
	goto bf
}
func Fn11901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dp, i9, b, ea, dq, dr, eb, ds, ec, dt, ed, ja, jb, ee, jc, b4 int32
	var ef, b5, jd, du, je, b6, eg, dv, dw, eh, dx, ei, jf, b7, ej, aF int32
	var jg, ek, el, jh, ji, jj, aG, c, e, em, jk, en, jl, eo, jm, jn int32
	var Q, f, ep, eq, er, jo, jp, es, jq, et, jr, js, D, R, eu, ev int32
	var ew, ex, jt, ey, ju, ez, jv, jw, eA, eB, eC, eD, jx, eE, jy, eF int32
	var jz, jA, S, eG, eH, eI, jB, dy, eJ, jC, jD, eK, eL, jE, dz, jF int32
	var aH, eM, eN, jG, jH, jI, eO, y, jJ, eP, jK, eQ, jL, jM, u, eR int32
	var eS, eT, jN, eU, jO, eV, jP, jQ, E, aI, eW, eX, eY, jR, jS, jT int32
	var jU, jV, jW, jX, aJ, eZ, e0, e1, e2, aK, e3, e4, jY, jZ, b8, dA int32
	var e5, e6, e7, e8, e9, an, aL, fa, j0, j1, h, fb, fc, fd, fe, ff int32
	var fg, fh, fi, j2, j3, fj, j4, dB, fk, fl, dC, j5, j6, j7, j8, fm int32
	var fn, fo, fp, fq, j9, ka, kb, dD, fr, fs, dE, aM, ft, fu, v, fv int32
	var fw, kc, fx, aN, fy, kd, ke, dF, fz, fA, fB, fC, fD, fE, fF, fG int32
	var fH, fI, fJ, fK, fL, fM, fN, kf, dG, fO, kg, kh, ki, d, kj, fP int32
	var kk, fQ, kl, km, T, fR, fS, fT, fU, r, fV, kn, ko, ao, dH, fW int32
	var fX, fY, kp, kq, kr, ks, kt, ku, kv, kw, fZ, f0, kx, ap, s, ky int32
	var f1, f2, kz, aO, dI, f3, dJ, f4, f5, f6, f7, aP, f8, dK, dL, dM int32
	var kA, kB, dN, f9, kC, kD, kE, kF, dO, ga, aQ, kG, kH, aR, gb, b9 int32
	var aS, gc, gd, ge, gf, gg, kI, dP, gh, kJ, kK, kL, kM, F, kN, gi int32
	var kO, gj, kP, kQ, g, gk, gl, gm, ca, G, kR, kS, H, gn, gp, gq int32
	var gr, gs, kT, gt, kU, gu, kV, kW, p, gv, gw, gx, kX, kY, I, kZ int32
	var gy, k0, gz, k1, k2, q, cb, gA, gB, k3, k4, J, gC, k5, gD, k6 int32
	var gE, k7, k8, z, dQ, gF, gG, k9, gH, la, gI, lb, lc, K, gJ, ld int32
	var le, aq, gK, aT, aU, gL, gM, gN, gO, gP, gQ, lf, lg, dR, dS, gR int32
	var gS, gT, gU, dT, gV, aV, gW, dU, gX, gY, gZ, g0, g1, g2, dV, U int32
	var lh, li, lj, cc, dW, g3, g4, g5, g6, cd, ar, g7, g8, lk, V, g9 int32
	var W, ha, hb, hc, hd, he, hf, hg, hh, hi, ll, hj, lm, hk, ln, lo int32
	var hl, hm, hn, ho, lp, hp, lq, hq, lr, ls, L, lt, lu, as, X, dX int32
	var hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, lv, hD, lw, hE int32
	var lx, ly, hF, hG, A, N, lz, hH, lA, hI, lB, lC, w, hJ, hK, lD int32
	var lE, x, hL, dY, hM, hN, hO, lF, hP, lG, hQ, lH, lI, B, lJ, hR int32
	var lK, hS, lL, lM, O, hT, hU, hV, hW, hX, hY, dZ, hZ, h0, lN, h1 int32
	var lO, h2, lP, lQ, h3, h4, ce, h5, h6, h7, h8, h9, ia, ib, ic, id int32
	var ie, ig, ih, ii, aW, ij, ik, cf, cg, ch, ci, cj, ck, cl, il, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, cm, cn, co, cp, cq, cr, cs, ct int32
	var cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, cM, im, in, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, io, Y, ba, ip, cN, cO, cP, iq, ir, is, it, iu, iv, bb int32
	var bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, iw, ix, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, c1, iy, iz, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, bK, bL, d9, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var aE, iA, iB, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, c2, c3 int32
	var c4, c5, c6, c7, c8, c9, da, db, dc, iC, iD, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, iE, iF, iG, iH, iI, iJ, iK, iL, i, j, k int32
	var l, n, o, iM, dd, de, df, dg, dh, bX, bY, bZ, b0, b1, iN, iO int32
	var aj, ak, al, am, iP, iQ, P, t, C, iR, iS, di, iT, iU, dj, iV int32
	var iW, dk, iX, iY, iZ, dl, lR, lS, lT, dm, i0, i1, dn, i2, i3, do int32
	var i4, i5, i6, b2, b3 int32
	var lU, lV, lW, lX, i7, i8 int64
	var lY float64
	_, _, _, _, _, _, _ = jg, jj, jV, j8, kb, ki, lT
	dp = 0
	i9 = m.G0
	b = i9 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dp
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 0
	ea = m.G1
	lU = *(*int64)(unsafe.Add(a, uint32(ea)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(ea)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = lV
	if l3 == dp {
		goto G
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dq < 0 {
		goto t
	}
	if dq == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aF + 14313
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF + 21920
	jg = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto aW
	}
	ek = aF + 5130
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ek
	if l2 < 2 {
		goto aY
	}
	el = 3
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = el
	jh = m.G12
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = m.Env.PyErr_Format(m, ji, aF+104287, b)
	a = m.M
f:
	dn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dn == 0 {
		goto u
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < i2 {
		goto u
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = i3
	if i3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
u:
	do = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if do == 0 {
		goto v
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < i4 {
		goto v
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = i5
	if i5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
v:
	i6 = m.G1
	Fn11626(m, i6+14288, 798, i6+2932)
	a = m.M
	b2 = b
	b3 = 0
g:
	m.G0 = b2 + 176
	return b3
t:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dm == 0 {
		goto f
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < i0 {
		goto f
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = i1
	if i1 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = iZ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	dl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dl + 14313
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dl + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dl + 21920
	lR = m.G12
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = m.Env.PyErr_Format(m, lS, dl+104287, b+96)
	a = m.M
	goto t
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+152))
	e = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	em = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < em {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = em + 1
a0:
	jk = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[120])))
	jl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(jl)+72))
	if eo == 0 {
		goto a1
	}
	jm = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, c, en)
	a = m.M
	Q = jm
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Q
	f = 0
	if Q != 0 {
		goto a3
	}
	ba = 799
h:
	ip = 0
	i = e
	j = b
	k = ip
	l = f
	n = ba
	o = ip
a:
	iM = m.G1
	Fn11626(m, iM+14288, n, iM+2932)
	a = m.M
	dd = i
	de = j
	df = k
	dg = l
	dh = o
L:
	if dh == 0 {
		aj = dd
		ak = de
		al = df
		am = dg
		goto w
	}
	bX = dd
	bY = de
	bZ = df
	b0 = dg
	b1 = dh
M:
	iN = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iN {
		aj = bX
		ak = bY
		al = bZ
		am = b0
		goto w
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iO
	if iO != 0 {
		aj = bX
		ak = bY
		al = bZ
		am = b0
		goto w
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	aj = bX
	ak = bY
	al = bZ
	am = b0
w:
	if al == 0 {
		P = aj
		t = ak
		C = am
		goto c
	}
	iP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iP {
		P = aj
		t = ak
		C = am
		goto c
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iQ
	if iQ != 0 {
		P = aj
		t = ak
		C = am
		goto c
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	P = aj
	t = ak
	C = am
c:
	iR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iR {
		goto N
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iS
	if iS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
N:
	di = *(*int32)(unsafe.Add(a, uint32(t)+152))
	if di == 0 {
		goto x
	}
	iT = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < iT {
		goto x
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = iU
	if iU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
x:
	dj = *(*int32)(unsafe.Add(a, uint32(t)+156))
	if dj == 0 {
		goto y
	}
	iV = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < iV {
		goto y
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = iW
	if iW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
y:
	dk = *(*int32)(unsafe.Add(a, uint32(t)+160))
	if dk == 0 {
		b2 = t
		b3 = C
		goto g
	}
	iX = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < iX {
		b2 = t
		b3 = C
		goto g
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = iY
	if iY != 0 {
		b2 = t
		b3 = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
	b2 = t
	b3 = C
	goto g
G:
	switch l2 + -2 {
	case 0:
		dv = dp
		goto O
	case 1:
		goto a4
	default:
		goto aV
	}
H:
	ja = m.G1
	jb = Fn11780(m, l3, l1+l2<<2, b+128, b+152, l2, dq, ja+14313)
	a = m.M
	if jb < 0 {
		goto t
	}
	ee = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ee != 0 {
		b5 = ee
		goto a5
	}
	jc = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[121])))
	ef = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ef {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = ef + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b4
	b5 = b4
a5:
	if 1 < uint32(l2) {
		aG = b5
		goto b
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b+152+l2<<2)))
	if jd == 0 {
		iZ = l2
		goto K
	}
	du = l2 + 1
	if du == 2 {
		aG = b5
		goto b
	}
	je = *(*int32)(unsafe.Add(a, uint32(b+152+du<<2)))
	if je == 0 {
		iZ = du
		goto K
	}
	aG = b5
	goto b
I:
	dt = *(*int32)(unsafe.Add(a, uint32(l1)))
	ed = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < ed {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = ed + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dt
	goto H
J:
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ec {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = ec + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ds
	goto I
aU:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < eb {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = eb + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dr
	goto J
O:
	dw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < eh {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = eh + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(l1)))
	ei = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ei {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = ei + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dx
	if dv != 0 {
		aG = dv
		goto b
	}
	jf = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[121])))
	ej = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ej {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = ej + 1
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b7
	aG = b7
	goto b
a4:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eg {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = eg + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b6
	dv = b6
	goto O
aW:
	ek = aF + 5883
	goto aX
aY:
	el = 2
	goto aZ
a1:
	jn = m.Env.PyObject_GetAttr(m, c, en)
	a = m.M
	Q = jn
	goto a2
i:
	if ag == 0 {
		goto z
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iE {
		goto z
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iF
	if iF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	if ah == 0 {
		goto A
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iG {
		goto A
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iH
	if iH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
A:
	if ai == 0 {
		goto B
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iI {
		goto B
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iJ
	if iJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
B:
	if af == 0 {
		i = Z
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		goto a
	}
	iK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iK {
		i = Z
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		goto a
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iL
	if iL != 0 {
		i = Z
		j = aa
		k = ab
		l = ac
		n = ad
		o = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	i = Z
	j = aa
	k = ab
	l = ac
	n = ad
	o = ae
	goto a
P:
	iC = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < iC {
		Z = c2
		aa = c3
		ab = c4
		ac = c5
		ad = c6
		ae = c7
		af = c8
		ag = c9
		ah = da
		ai = db
		goto i
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = iD
	if iD != 0 {
		Z = c2
		aa = c3
		ab = c4
		ac = c5
		ad = c6
		ae = c7
		af = c8
		ag = c9
		ah = da
		ai = db
		goto i
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
	Z = c2
	aa = c3
	ab = c4
	ac = c5
	ad = c6
	ae = c7
	af = c8
	ag = c9
	ah = da
	ai = db
	goto i
j:
	if bW == 0 {
		Z = bM
		aa = bN
		ab = bO
		ac = bP
		ad = bQ
		ae = bR
		af = bS
		ag = bT
		ah = bU
		ai = bV
		goto i
	}
	c2 = bM
	c3 = bN
	c4 = bO
	c5 = bP
	c6 = bQ
	c7 = bR
	c8 = bS
	c9 = bT
	da = bU
	db = bV
	dc = bW
	goto P
k:
	iA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iA {
		bM = at
		bN = au
		bO = av
		bP = ax
		bQ = ay
		bR = az
		bS = aA
		bT = aB
		bU = aC
		bV = aD
		bW = aE
		goto j
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iB
	if iB != 0 {
		bM = at
		bN = au
		bO = av
		bP = ax
		bQ = ay
		bR = az
		bS = aA
		bT = aB
		bU = aC
		bV = aD
		bW = aE
		goto j
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	bM = at
	bN = au
	bO = av
	bP = ax
	bQ = ay
	bR = az
	bS = aA
	bT = aB
	bU = aC
	bV = aD
	bW = aE
	goto j
l:
	d9 = 0
	if bD == d9 {
		bM = bB
		bN = bC
		bO = d9
		bP = bE
		bQ = bF
		bR = bG
		bS = bH
		bT = bI
		bU = bJ
		bV = bK
		bW = bL
		goto j
	}
	at = bB
	au = bC
	av = d9
	aw = bD
	ax = bE
	ay = bF
	az = bG
	aA = bH
	aB = bI
	aC = bJ
	aD = bK
	aE = bL
	goto k
Q:
	iy = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < iy {
		bB = cQ
		bC = cR
		bD = cS
		bE = cT
		bF = cU
		bG = cV
		bH = cW
		bI = cY
		bJ = cZ
		bK = c0
		bL = c1
		goto l
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = iz
	if iz != 0 {
		bB = cQ
		bC = cR
		bD = cS
		bE = cT
		bF = cU
		bG = cV
		bH = cW
		bI = cY
		bJ = cZ
		bK = c0
		bL = c1
		goto l
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	bB = cQ
	bC = cR
	bD = cS
	bE = cT
	bF = cU
	bG = cV
	bH = cW
	bI = cY
	bJ = cZ
	bK = c0
	bL = c1
	goto l
m:
	if bw == 0 {
		bB = bp
		bC = bq
		bD = br
		bE = bs
		bF = bt
		bG = bu
		bH = bv
		bI = bx
		bJ = by
		bK = bz
		bL = bA
		goto l
	}
	cQ = bp
	cR = bq
	cS = br
	cT = bs
	cU = bt
	cV = bu
	cW = bv
	cX = bw
	cY = bx
	cZ = by
	c0 = bz
	c1 = bA
	goto Q
C:
	iw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < iw {
		bp = bd
		bq = be
		br = bf
		bs = bg
		bt = bh
		bu = bi
		bv = bj
		bw = bk
		bx = bl
		by = bm
		bz = bn
		bA = bo
		goto m
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ix
	if ix != 0 {
		bp = bd
		bq = be
		br = bf
		bs = bg
		bt = bh
		bu = bi
		bv = bj
		bw = bk
		bx = bl
		by = bm
		bz = bn
		bA = bo
		goto m
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	bp = bd
	bq = be
	br = bf
	bs = bg
	bt = bh
	bu = bi
	bv = bj
	bw = bk
	bx = bl
	by = bm
	bz = bn
	bA = bo
	goto m
R:
	bb = 0
	bc = ir
	bd = e
	be = b
	bf = bb
	bg = f
	bh = is
	bi = bb
	bj = it
	bk = bb
	bl = iu
	bm = iv
	bn = bb
	bo = bb
	goto C
n:
	iq = 0
	ir = cN
	is = cO
	it = cP
	iu = iq
	iv = iq
	goto R
a3:
	ep = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ep {
		goto S
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eq
	if eq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
S:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = er
	jo = m.G5
	if Q != jo {
		A = e
		N = er
		goto T
	}
	jp = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[122])))
	jq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if et == 0 {
		goto be
	}
	jr = m.T0[et].(func(*base.Module, int32, int32) int32)(m, c, es)
	a = m.M
	D = jr
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = D
	if D != 0 {
		goto bg
	}
	ba = 800
	goto h
U:
	ba = 803
	goto h
V:
	Y = 0
	bc = io
	bd = e
	be = b
	bf = Y
	bg = f
	bh = 804
	bi = d
	bj = Y
	bk = Y
	bl = Y
	bm = Y
	bn = Y
	bo = Y
	goto C
o:
	if aX == 0 {
		bp = aY
		bq = aZ
		br = a0
		bs = a1
		bt = a2
		bu = a3
		bv = a4
		bw = a5
		bx = a6
		by = a7
		bz = a8
		bA = a9
		goto m
	}
	bc = aX
	bd = aY
	be = aZ
	bf = a0
	bg = a1
	bh = a2
	bi = a3
	bj = a4
	bk = a5
	bl = a6
	bm = a7
	bn = a8
	bo = a9
	goto C
W:
	im = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < im {
		aX = cz
		aY = cA
		aZ = cB
		a0 = cD
		a1 = cE
		a2 = cF
		a3 = cG
		a4 = cH
		a5 = cI
		a6 = cJ
		a7 = cK
		a8 = cL
		a9 = cM
		goto o
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = in
	if in != 0 {
		aX = cz
		aY = cA
		aZ = cB
		a0 = cD
		a1 = cE
		a2 = cF
		a3 = cG
		a4 = cH
		a5 = cI
		a6 = cJ
		a7 = cK
		a8 = cL
		a9 = cM
		goto o
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	aX = cz
	aY = cA
	aZ = cB
	a0 = cD
	a1 = cE
	a2 = cF
	a3 = cG
	a4 = cH
	a5 = cI
	a6 = cJ
	a7 = cK
	a8 = cL
	a9 = cM
	goto o
p:
	cz = cm
	cA = cn
	cB = co
	cC = cp
	cD = cq
	cE = cr
	cF = cs
	cG = ct
	cH = 0
	cI = cu
	cJ = cv
	cK = cw
	cL = cx
	cM = cy
	goto W
D:
	cm = d0
	cn = e
	co = b
	cp = d1
	cq = d2
	cr = f
	cs = d3
	ct = d4
	cu = d5
	cv = 0
	cw = d6
	cx = d7
	cy = d8
	goto p
q:
	il = 0
	d0 = cf
	d1 = cg
	d2 = ch
	d3 = ci
	d4 = cj
	d5 = ck
	d6 = il
	d7 = il
	d8 = cl
	goto D
X:
	ik = 0
	cf = ij
	cg = g
	ch = ik
	ci = 808
	cj = d
	ck = p
	cl = ik
	goto q
Y:
	aW = 0
	at = e
	au = b
	av = aW
	aw = ig
	ax = f
	ay = ih
	az = d
	aA = ii
	aB = aW
	aC = aW
	aD = aW
	aE = aW
	goto k
bh:
	i = dX
	j = b
	k = hG
	l = f
	n = 812
	o = d
	goto a
Z:
	d0 = h9
	d1 = ia
	d2 = ib
	d3 = ic
	d4 = d
	d5 = p
	d6 = id
	d7 = 0
	d8 = ie
	goto D
bi:
	h8 = 0
	h9 = cd
	ia = ar
	ib = h8
	ic = ca
	id = U
	ie = h8
	goto Z
bj:
	hZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hZ {
		goto aa
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = h0
	if h0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aa:
	lN = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[123])))
	lO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(lO)+76))
	if h2 == 0 {
		goto bk
	}
	lP = m.T0[h2].(func(*base.Module, int32, int32, int32) int32)(m, c, h1, O)
	a = m.M
	h3 = lP
bl:
	h4 = 0
	if h4 <= h3 {
		goto bm
	}
	ce = 0
	at = A
	au = b
	av = x
	aw = O
	ax = f
	ay = 815
	az = N
	aA = h4
	aB = ce
	aC = ce
	aD = ce
	aE = ce
	goto k
ab:
	dZ = 0
	c2 = hT
	c3 = b
	c4 = hU
	c5 = f
	c6 = hV
	c7 = hW
	c8 = dZ
	c9 = dZ
	da = dZ
	db = hX
	dc = hY
	goto P
T:
	lz = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[120])))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if hI == 0 {
		goto bn
	}
	lB = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, c, hH)
	a = m.M
	w = lB
bo:
	hJ = 814
	if w != 0 {
		goto bp
	}
	i = A
	j = b
	k = 0
	l = f
	n = hJ
	o = N
	goto a
be:
	js = m.Env.PyObject_GetAttr(m, c, es)
	a = m.M
	D = js
	goto bf
bg:
	R = Fn11827(m, D, e, 1)
	a = m.M
	if R != 0 {
		goto bq
	}
	eu = 0
	gn = eu
	gp = D
	gq = 800
	gr = eu
br:
	gs = 0
	hr = gn
	hs = gp
	ht = gs
	hu = gq
	hv = gr
	hw = gs
bs:
	cf = hr
	cg = hs
	ch = ht
	ci = hu
	cj = hv
	ck = hw
	cl = 0
	goto q
bt:
	hx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hx {
		goto ac
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hy
	if hy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ac:
	hz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hz {
		goto ad
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hA
	if hA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hB {
		goto ae
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hC
	if hC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	lv = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[122])))
	lw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(lw)+76))
	if hE == 0 {
		goto bu
	}
	lx = m.T0[hE].(func(*base.Module, int32, int32, int32) int32)(m, c, hD, 0)
	a = m.M
	hF = lx
bv:
	hG = 0
	if hF < hG {
		goto bh
	}
	A = dX
	N = d
	goto T
bw:
	kT = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[124])))
	kU = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(kU)+72))
	if gu == 0 {
		goto bx
	}
	kV = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, H, gt)
	a = m.M
	p = kV
by:
	if p != 0 {
		goto bz
	}
	gv = 0
	cf = G
	cg = g
	ch = gv
	ci = ca
	cj = d
	ck = gv
	cl = H
	goto q
bq:
	ev = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ev {
		goto af
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ew
	if ew != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
af:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ex
	jt = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[122])))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ju)+76))
	if ez == ex {
		goto bA
	}
	jv = m.T0[ez].(func(*base.Module, int32, int32, int32) int32)(m, c, ey, R)
	a = m.M
	eA = jv
bB:
	eB = 0
	if eB <= eA {
		goto bC
	}
	cN = R
	cO = 800
	cP = eB
	goto n
bA:
	jw = m.Env.PyObject_SetAttr(m, c, ey, R)
	a = m.M
	eA = jw
	goto bB
bC:
	eC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eC {
		goto ag
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eD
	if eD != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ag:
	jx = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[122])))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if eF == 0 {
		goto bD
	}
	jz = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, c, eE)
	a = m.M
	S = jz
bE:
	if S != 0 {
		goto bF
	}
	ba = 801
	goto h
bD:
	jA = m.Env.PyObject_GetAttr(m, c, eE)
	a = m.M
	S = jA
	goto bE
bF:
	eG = m.Env.PyObject_Size(m, S)
	a = m.M
	if eG == -1 {
		cN = S
		cO = 801
		cP = 0
		goto n
	}
	eH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eH {
		goto ah
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eI
	if eI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ah:
	if 4 < eG {
		goto bG
	}
	jB = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[125])))
	eJ = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < eJ {
		P = e
		t = b
		C = dy
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = eJ + 1
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[125])))
	P = e
	t = b
	C = jD
	goto c
bG:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eK
	eL = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[100])))
	dz = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[113])))
	jF = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, jE, dz, jF)
	a = m.M
	if aH == eK {
		goto bH
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eM {
		y = aH
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = eM + 1
	y = aH
ai:
	jJ = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[114])))
	jK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if eQ == 0 {
		goto bI
	}
	jL = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, y, eP)
	a = m.M
	u = jL
bJ:
	if u != 0 {
		goto bK
	}
	eR = 0
	eZ = eR
	e0 = 803
	e1 = eR
	e2 = y
bL:
	aK = 0
	cQ = e
	cR = b
	cS = eZ
	cT = f
	cU = e0
	cV = e1
	cW = aK
	cX = e2
	cY = aK
	cZ = aK
	c0 = aK
	c1 = aK
	goto Q
bH:
	eN = m.Env.PyErr_Occurred(m)
	a = m.M
	if eN == 0 {
		goto bM
	}
	jG = m.G16
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_GivenExceptionMatches(m, eN, jH)
	a = m.M
	if jI == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	eO = Fn11645(m, dz)
	a = m.M
	if eO == 0 {
		goto U
	}
	y = eO
	goto ai
bI:
	jM = m.Env.PyObject_GetAttr(m, y, eP)
	a = m.M
	u = jM
	goto bJ
d:
	kj = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[122])))
	kk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(kk)+72))
	if fQ == 0 {
		goto bN
	}
	kl = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, c, fP)
	a = m.M
	T = kl
bO:
	if T != 0 {
		goto bP
	}
	i = e
	j = b
	k = fh
	l = f
	n = 804
	o = d
	goto a
bQ:
	fL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fL {
		goto aj
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fM
	if fM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aj:
	fN = 803
	kf = Fn11788(m)
	a = m.M
	if kf != 0 {
		ba = fN
		goto h
	}
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dG
	fO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fO + 21920
	kg = m.G22
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	ki = m.Env.PyErr_Format(m, kh, fO+45284, b+80)
	a = m.M
	i = e
	j = b
	k = dG
	l = f
	n = fN
	o = dG
	goto a
ak:
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
	d = fK
	goto d
bR:
	fH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fH {
		d = aN
		goto d
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fI
	if fI != 0 {
		d = aN
		goto d
	}
	fJ = v
	fK = aN
	goto ak
al:
	fG = 0
	at = e
	au = b
	av = fG
	aw = fz
	ax = f
	ay = fA
	az = fG
	aA = fB
	aB = fC
	aC = fD
	aD = fE
	aE = fF
	goto k
bS:
	e3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < e3 {
		goto am
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = e4
	if e4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
am:
	jY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jZ = m.G21
	if jY == jZ {
		goto bT
	}
	e9 = b + 132
	an = 0
	aL = u
	fa = -2147483646
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j1
	h = Fn11635(m, aL, e9, fa)
	a = m.M
	if an == 0 {
		goto E
	}
	fb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fb {
		goto E
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fc
	if fc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	fd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fd {
		goto an
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fe
	if fe != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
an:
	ff = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ff {
		goto ao
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fg
	if fg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ao:
	fh = 0
	if h != 0 {
		goto bV
	}
	i = e
	j = b
	k = fh
	l = f
	n = 803
	o = 0
	goto a
bK:
	eS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eS {
		goto ap
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eT
	if eT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ap:
	jN = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[122])))
	jO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(jO)+72))
	if eV == 0 {
		goto bW
	}
	jP = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, c, eU)
	a = m.M
	E = jP
bX:
	if E != 0 {
		goto bY
	}
	aI = 0
	fz = u
	fA = 803
	fB = aI
	fC = aI
	fD = aI
	fE = aI
	fF = aI
	goto al
bW:
	jQ = m.Env.PyObject_GetAttr(m, c, eU)
	a = m.M
	E = jQ
	goto bX
bY:
	eW = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+56))
	if eX == 0 {
		goto bZ
	}
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	if eY != 0 {
		goto b0
	}
bZ:
	jR = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jR
	jS = m.G1
	jT = m.G12
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	jV = m.Env.PyErr_Format(m, jU, jS+61493, b+32)
	a = m.M
b1:
	eZ = u
	e0 = 803
	e1 = 0
	e2 = E
	goto bL
b0:
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[127])))
	aJ = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, E, jX)
	a = m.M
	if aJ != 0 {
		goto bS
	}
	goto b1
bT:
	b8 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b8
	dA = *(*int32)(unsafe.Add(a, uint32(u)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e5 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = e5 + 1
b2:
	e6 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < e6 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = e6 + 1
b3:
	e7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e7 {
		goto aq
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e8
	if e8 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aq:
	e9 = b + 128
	an = b8
	aL = dA
	fa = 3
	goto bU
bV:
	fi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j2 = m.G31
	if fi == j2 {
		goto b4
	}
	j3 = m.G32
	if fi != j3 {
		goto b5
	}
	fj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fj != 1 {
		dC = fj
		goto ar
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(j4)))
	fk = *(*int32)(unsafe.Add(a, uint32(dB)))
	if fk <= 1073741823 {
		fs = fk
		dE = dB
		goto as
	}
	aM = dB
at:
	ft = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ft {
		d = aM
		goto d
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fu
	if fu == 0 {
		fJ = h
		fK = aM
		goto ak
	}
	d = aM
	goto d
b6:
	fv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fv {
		goto au
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fw
	if fw != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
au:
	kc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(kc)+112))
	aN = m.T0[fx].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aN == 0 {
		goto bQ
	}
	fy = 0
	kd = m.T0[fx].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	ke = Fn11787(m, kd, 1)
	a = m.M
	if fy <= ke {
		goto bR
	}
	dF = 0
	fz = aN
	fA = 803
	fB = fy
	fC = dF
	fD = dF
	fE = dF
	fF = v
	goto al
av:
	cN = h
	cO = 803
	cP = 0
	goto n
b5:
	v = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if v != 0 {
		goto b6
	}
	goto av
as:
	*(*int32)(unsafe.Add(a, uint32(dE))) = fs + 1
	aM = dE
	goto at
b7:
	dD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741824 <= fr {
		aM = dD
		goto at
	}
	fs = fr
	dE = dD
	goto as
ar:
	if dC < 2 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 1
	j5 = m.G1
	j6 = m.G22
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = m.Env.PyErr_Format(m, j7, j5+104371, b+48)
	a = m.M
	goto av
b4:
	fl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fl == 1 {
		goto b7
	}
	dC = fl
	goto ar
b8:
	fm = 0
	fn = 803
	if !(fm <= dC) {
		fo = 0
		ir = h
		is = fn
		it = fo
		iu = fo
		iv = fm
		goto R
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fp
	fq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fq + 21920
	j9 = m.G22
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = m.Env.PyErr_Format(m, ka, fq+45284, b+64)
	a = m.M
	cN = h
	cO = fn
	cP = fp
	goto n
bN:
	km = m.Env.PyObject_GetAttr(m, c, fP)
	a = m.M
	T = km
	goto bO
bP:
	fR = m.Env.PyObject_Size(m, T)
	a = m.M
	if fR == -1 {
		io = T
		goto V
	}
	fS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fS {
		goto aw
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fT
	if fT != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aw:
	fU = 0
	r = m.Env.PyLong_FromSsize_t(m, fR)
	a = m.M
	if r == 0 {
		i = e
		j = b
		k = fU
		l = f
		n = 804
		o = d
		goto a
	}
	fV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kn = m.G28
	ko = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[128])))
	if fV != kn {
		goto b9
	}
	dH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dH&1 == 0 {
		goto ca
	}
	fW = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fW {
		s = ao
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = fW + 1
	s = ao
ax:
	ky = m.G5
	if r == ky {
		goto ay
	}
	f1 = 1
	if r == s {
		aS = f1
		goto r
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kz = m.G28
	if f2 != kz {
		goto cb
	}
	aO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aO != dI {
		goto cc
	}
	aP = int32(uint32(aO) >> 3)
cd:
	if aP == 0 {
		aS = f1
		goto r
	}
	if aP == 1 {
		goto ce
	}
	f8 = aP<<2 + 8
	dK = s + f8
	dL = r + f8
	dM = aP
cf:
	kA = *(*int32)(unsafe.Add(a, uint32(dL)))
	kB = *(*int32)(unsafe.Add(a, uint32(dK)))
	dN = kA - kB
	if uint32(dM) < 2 {
		aR = dN
		goto az
	}
	f9 = -4
	if dN == 0 {
		dK = dK + f9
		dL = dL + f9
		dM = dM + -1
		goto cf
	}
	aR = dN
az:
	if aR != 0 {
		goto cg
	}
	aS = 1
r:
	gc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gc {
		goto aA
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gd
	if gd != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aA:
	ge = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ge {
		goto aB
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gf
	if gf != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aB:
	if aS == 0 {
		goto ch
	}
	gg = 0
	kI = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[125])))
	gh = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < gh {
		bX = e
		bY = b
		bZ = gg
		b0 = dP
		b1 = d
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = gh + 1
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[125])))
	bX = e
	bY = b
	bZ = gg
	b0 = kK
	b1 = d
	goto M
e:
	if ap == 0 {
		io = r
		goto V
	}
	s = ap
	goto ax
ci:
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if fX != 0 {
		goto cj
	}
	f0 = fZ
ck:
	kx = m.Env.PyLong_FromLong(m, f0+4)
	a = m.M
	ap = kx
	goto e
b9:
	ku = m.G29
	if fV != ku {
		goto cl
	}
	lY = *(*float64)(unsafe.Add(a, uint32(d)+8))
	kv = m.Env.PyFloat_FromDouble(m, base.F64_add(lY, float64(4)))
	a = m.M
	ap = kv
	goto e
ca:
	fX = dH & 2
	fY = int32(uint32(dH) >> 3)
	if fY == 1 {
		goto ci
	}
	if fY != 2 {
		goto cm
	}
	lW = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	lX = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	i7 = lW<<30 | lX
	if fX != 0 {
		goto cn
	}
	i8 = i7
co:
	kp = m.Env.PyLong_FromLongLong(m, i8+4)
	a = m.M
	ap = kp
	goto e
cm:
	kq = m.G28
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+48))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	kt = m.T0[ks].(func(*base.Module, int32, int32) int32)(m, ao, d)
	a = m.M
	ap = kt
	goto e
cn:
	i8 = 0 - i7
	goto co
cl:
	kw = m.Env.PyNumber_Add(m, ao, d)
	a = m.M
	ap = kw
	goto e
cj:
	f0 = 0 - fZ
	goto ck
s:
	aS = base.B2i32(b9 < 1)
	goto r
ce:
	kG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	kH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aR = kG - kH
	goto az
aC:
	ga = 0
	if ga <= dO {
		aS = dO
		goto r
	}
	aQ = 0
	aX = r
	aY = e
	aZ = b
	a0 = s
	a1 = f
	a2 = 804
	a3 = d
	a4 = aQ
	a5 = ga
	a6 = aQ
	a7 = aQ
	a8 = aQ
	a9 = aQ
	goto o
ay:
	kE = m.Env.PyObject_RichCompare(m, r, s, int32(1))
	a = m.M
	kF = Fn11800(m, kE)
	a = m.M
	dO = kF
	goto aC
cb:
	kC = m.G29
	if f2 != kC {
		goto ay
	}
	kD = Fn11902(m, r, s)
	a = m.M
	dO = kD
	goto aC
cc:
	f3 = 3
	dJ = aO & f3
	f4 = dI & f3
	if !(uint32(dJ) <= uint32(f4)) {
		b9 = -1
		goto s
	}
	if !(uint32(f4) <= uint32(dJ)) {
		b9 = 1
		goto s
	}
	f5 = 3
	f6 = int32(uint32(aO) >> (uint(f5) % 32))
	f7 = (f6 - int32(uint32(dI)>>(uint(f5)%32))) * (1 - dJ)
	if f7 != 0 {
		b9 = f7
		goto s
	}
	aP = f6
	goto cd
cg:
	if aO&2 != 0 {
		goto cp
	}
	gb = aR
cq:
	b9 = gb
	goto s
cp:
	gb = 0 - aR
	goto cq
ch:
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[129])))
	F = Fn11624(m, kM)
	a = m.M
	if F == 0 {
		i = e
		j = b
		k = fU
		l = f
		n = 807
		o = d
		goto a
	}
	kN = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[130])))
	kO = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if gj == 0 {
		goto cr
	}
	kP = m.T0[gj].(func(*base.Module, int32, int32) int32)(m, F, gi)
	a = m.M
	g = kP
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	if g != 0 {
		goto ct
	}
	gk = 0
	hT = e
	hU = gk
	hV = 807
	hW = d
	hX = gk
	hY = F
	goto ab
cr:
	kQ = m.Env.PyObject_GetAttr(m, F, gi)
	a = m.M
	g = kQ
	goto cs
ct:
	gl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gl {
		goto aD
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gm
	if gm != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aD:
	ca = 807
	G = 0
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[129])))
	H = Fn11624(m, kS)
	a = m.M
	if H != 0 {
		goto bw
	}
	gn = G
	gp = g
	gq = ca
	gr = d
	goto br
bx:
	kW = m.Env.PyObject_GetAttr(m, H, gt)
	a = m.M
	p = kW
	goto by
bz:
	gw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gw {
		goto aE
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gx
	if gx != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aE:
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[129])))
	I = Fn11624(m, kY)
	a = m.M
	if I == 0 {
		ij = G
		goto X
	}
	kZ = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[131])))
	k0 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(k0)+72))
	if gz == 0 {
		goto cu
	}
	k1 = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, I, gy)
	a = m.M
	q = k1
cv:
	if q != 0 {
		goto cw
	}
	cb = 0
	cm = G
	cn = e
	co = b
	cp = g
	cq = cb
	cr = f
	cs = 808
	ct = d
	cu = p
	cv = I
	cw = cb
	cx = cb
	cy = cb
	goto p
cu:
	k2 = m.Env.PyObject_GetAttr(m, I, gy)
	a = m.M
	q = k2
	goto cv
cw:
	gA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gA {
		goto aF
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gB
	if gB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aF:
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[129])))
	J = Fn11624(m, k4)
	a = m.M
	if J == 0 {
		gC = 0
		h9 = G
		ia = g
		ib = gC
		ic = 808
		id = q
		ie = gC
		goto Z
	}
	k5 = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[132])))
	k6 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(k6)+72))
	if gE == 0 {
		goto cx
	}
	k7 = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, J, gD)
	a = m.M
	z = k7
cy:
	if z != 0 {
		goto cz
	}
	dQ = 0
	cm = G
	cn = e
	co = b
	cp = g
	cq = dQ
	cr = f
	cs = 808
	ct = d
	cu = p
	cv = J
	cw = q
	cx = dQ
	cy = dQ
	goto p
cx:
	k8 = m.Env.PyObject_GetAttr(m, J, gD)
	a = m.M
	z = k8
	goto cy
cz:
	gF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gF {
		goto aG
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gG
	if gG != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aG:
	k9 = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[122])))
	la = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(la)+72))
	if gI == 0 {
		goto cA
	}
	lb = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, c, gH)
	a = m.M
	K = lb
cB:
	if K != 0 {
		goto cC
	}
	gJ = 0
	d0 = G
	d1 = g
	d2 = gJ
	d3 = 809
	d4 = d
	d5 = p
	d6 = q
	d7 = z
	d8 = gJ
	goto D
cA:
	lc = m.Env.PyObject_GetAttr(m, c, gH)
	a = m.M
	K = lc
	goto cB
cC:
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[128])))
	aq = Fn11790(m, le, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aq
	if aq == 0 {
		gK = 0
		cm = G
		cn = e
		co = b
		cp = g
		cq = gK
		cr = f
		cs = 809
		ct = d
		cu = p
		cv = K
		cw = q
		cx = z
		cy = gK
		goto p
	}
	aT = 0
	aU = Fn11789(m, K, 4, aT, aT, b+168, aT, 1, aT)
	a = m.M
	if aU == 0 {
		gL = 0
		cz = aT
		cA = e
		cB = b
		cC = g
		cD = gL
		cE = f
		cF = 809
		cG = d
		cH = aq
		cI = p
		cJ = K
		cK = q
		cL = z
		cM = gL
		goto W
	}
	gM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gM {
		goto aH
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gN
	if gN != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aH:
	gO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gO {
		goto aI
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gP
	if gP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aI:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gQ
	lf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lg = m.G21
	if lf == lg {
		goto cD
	}
	dT = gQ
	gV = -2147483646
	aV = q
	gW = b + 132
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	dU = Fn11635(m, aV, gW, gV)
	a = m.M
	Fn11604(m, dT)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gX {
		goto aJ
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gY
	if gY != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aJ:
	gZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gZ {
		goto aK
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = g0
	if g0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aK:
	g1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < g1 {
		goto aL
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = g2
	if g2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aL:
	dV = 0
	if dU == dV {
		ij = dV
		goto X
	}
	U = m.Env.PyList_New(m, int32(1))
	a = m.M
	if U != 0 {
		goto cF
	}
	cf = dV
	cg = g
	ch = 0
	ci = ca
	cj = d
	ck = p
	cl = dU
	goto q
cD:
	dR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(q)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < gR {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = gR + 1
cG:
	gS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < gS {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = gS + 1
cH:
	gT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gT {
		goto aM
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gU
	if gU != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aM:
	dT = dS
	gV = 3
	aV = dR
	gW = b + 128
	goto cE
cF:
	lh = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(lh))) = dU
	li = *(*int32)(unsafe.Add(a, uint32(g)+4))
	lj = m.G21
	if li == lj {
		goto cI
	}
	cd = 0
	ar = g
	g7 = b + 132
	g8 = -2147483647
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cd
	lk = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[133])))
	if V == 0 {
		goto bi
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < g9 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = g9 + 1
cK:
	W = m.Env.PyObject_Vectorcall(m, ar, g7, g8, V)
	a = m.M
	Fn11604(m, cd)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ha {
		goto aN
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hb
	if hb != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aN:
	hc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hc {
		goto aO
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hd
	if hd != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aO:
	he = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < he {
		goto aP
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hf
	if hf != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	hg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hg {
		goto aQ
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hh
	if hh != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aQ:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hi
	if W != 0 {
		goto cL
	}
	i = e
	j = b
	k = hi
	l = f
	n = 807
	o = d
	goto a
cI:
	cc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < g3 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = g3 + 1
cM:
	g4 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < g4 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = g4 + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cc
	g5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < g5 {
		goto aR
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = g6
	if g6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aR:
	cd = dW
	ar = cc
	g7 = b + 128
	g8 = 2
	goto cJ
cL:
	ll = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[120])))
	lm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(lm)+76))
	if hk == 0 {
		goto cO
	}
	ln = m.T0[hk].(func(*base.Module, int32, int32, int32) int32)(m, c, hj, W)
	a = m.M
	hl = ln
cP:
	hm = 0
	if hm <= hl {
		goto cQ
	}
	ig = W
	ih = 807
	ii = hm
	goto Y
cO:
	lo = m.Env.PyObject_SetAttr(m, c, hj, W)
	a = m.M
	hl = lo
	goto cP
cQ:
	hn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hn {
		goto aS
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ho
	if ho != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aS:
	lp = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[122])))
	lq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(lq)+72))
	if hq == 0 {
		goto cR
	}
	lr = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, c, hp)
	a = m.M
	L = lr
cS:
	if L != 0 {
		goto cT
	}
	i = e
	j = b
	k = 0
	l = f
	n = 811
	o = d
	goto a
cR:
	ls = m.Env.PyObject_GetAttr(m, c, hp)
	a = m.M
	L = ls
	goto cS
cT:
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[128])))
	as = Fn11790(m, lu, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = as
	if as == 0 {
		ig = L
		ih = 811
		ii = 0
		goto Y
	}
	X = 0
	dX = Fn11789(m, L, X, X, b+172, X, X, X, X)
	a = m.M
	if dX != 0 {
		goto bt
	}
	hr = X
	hs = as
	ht = L
	hu = 811
	hv = d
	hw = 0
	goto bs
bu:
	ly = m.Env.PyObject_SetAttr(m, c, hD, int32(0))
	a = m.M
	hF = ly
	goto bv
bn:
	lC = m.Env.PyObject_GetAttr(m, c, hH)
	a = m.M
	w = lC
	goto bo
bp:
	hK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hK {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hK + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	x = m.Env.PyObject_VectorcallMethod(m, lE, b+128, int32(-2147483645), int32(0))
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(w)))
	if hL < 1073741824 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
F:
	if x != 0 {
		goto cW
	}
	i = A
	j = b
	k = 0
	l = f
	n = hJ
	o = N
	goto a
cV:
	dY = hL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dY
	if dY == 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hN = dY
cY:
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hO
	if hO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto F
cX:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	hM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hM {
		goto F
	}
	hN = hM
	goto cY
cW:
	lF = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[120])))
	lG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if hQ == 0 {
		goto cZ
	}
	lH = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, c, hP)
	a = m.M
	B = lH
c0:
	if B != 0 {
		goto c1
	}
	i = A
	j = b
	k = x
	l = f
	n = 815
	o = N
	goto a
cZ:
	lI = m.Env.PyObject_GetAttr(m, c, hP)
	a = m.M
	B = lI
	goto c0
c1:
	lJ = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[123])))
	lK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if hS == 0 {
		goto c2
	}
	lL = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, B, hR)
	a = m.M
	O = lL
c3:
	if O != 0 {
		goto bj
	}
	hT = A
	hU = x
	hV = 815
	hW = N
	hX = 0
	hY = B
	goto ab
c2:
	lM = m.Env.PyObject_GetAttr(m, B, hR)
	a = m.M
	O = lM
	goto c3
bk:
	lQ = m.Env.PyObject_SetAttr(m, c, h1, O)
	a = m.M
	h3 = lQ
	goto bl
bm:
	h5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < h5 {
		goto aT
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = h6
	if h6 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aT:
	h7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if !(h7 <= 1073741823) {
		dd = A
		de = b
		df = x
		dg = x
		dh = N
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = h7 + 1
	dd = A
	de = b
	df = x
	dg = x
	dh = N
	goto L
}
