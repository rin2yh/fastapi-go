//go:build !arm64 && !amd64

package p71

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p70"
	"unsafe"
)

func Fn586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, ev, b, az, aA, aB, bn, aC, bo, aD, bp, aE, bq, aF, br, aG int32
	var ew, ex, bs, ey, bt, ez, bu, C, eA, aH, eB, aI, eC, aJ, eD, V int32
	var bv, aK, aL, bw, aM, bx, aN, by, aO, bz, eE, bA, eF, bB, I, eG int32
	var bC, bD, eH, eI, eJ, g, D, h, J, w, bE, eK, eL, eM, bF, bG int32
	var bH, eN, eO, eP, eQ, bI, bJ, bK, eR, W, eS, bL, eT, eU, k, bM int32
	var bN, bO, aP, eV, eW, bP, bQ, aQ, bR, bS, bT, bU, eX, bV, eY, eZ int32
	var l, bW, bX, e0, e1, bY, bZ, aR, b0, b1, b2, f, e2, b3, aS, e3 int32
	var e4, e, b4, b5, e5, e6, b6, e7, b7, e8, b8, b9, ca, e9, cb, cc int32
	var fa, fb, cd, fc, ce, cf, fd, cg, ch, fe, ci, ff, cj, fg, ck, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, K, aT, aU, fr, aV, X, cl int32
	var L, cm, cn, c, fs, ft, fu, fv, co, cp, cq, cr, aW, fw, fx, d int32
	var cs, ct, cu, fy, Y, fz, fA, fB, cv, fC, cw, cx, fD, fE, fF, fG int32
	var cy, cz, fH, cA, cB, fI, cC, fJ, cD, fK, cE, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, aX, fV, cF, cG, fW, cH, cI, fX, fY, fZ, cJ int32
	var f0, cK, cL, f1, f2, cM, f3, f4, f5, cN, cO, f6, cP, f7, cQ, f8 int32
	var cR, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, q, aY, A, cS, cT int32
	var cU, cV, j, gj, gk, gl, gm, cW, cX, cY, cZ, s, c0, gn, c1, gp int32
	var gq, gr, c2, gs, gt, c3, gu, c4, c5, c6, c7, B, c8, c9, da, gv int32
	var gw, aZ, a0, db, dc, gx, Z, aa, N, a1, a2, E, dd, de, a3, x int32
	var y, gy, O, df, dg, P, dh, di, a4, dj, gz, a5, gA, Q, dk, dl int32
	var gB, gC, gD, dm, t, gE, dn, gF, do, gG, gH, u, dp, dq, gI, gJ int32
	var ab, a6, dr, ds, dt, du, dv, R, dw, dx, dy, gK, ac, dz, dA, dB int32
	var dC, a7, v, gL, gM, gN, gO, dD, dE, dF, dG, dH, gP, dI, dJ, ad int32
	var dK, dL, dM, dN, z, dO, dP, a8, a9, F, G, dQ, dR, dS, dT, ba int32
	var bb, bc, bd, ae, be, bf, bg, bh, dU, dV, af, ag, ah, ai, dW, dX int32
	var dY, n, o, p, aj, dZ, d0, H, S, bi, ak, d1, d2, d3, d4, d5 int32
	var gQ, al, bj, bk, d6, r, i, am, d7, d8, an, d9, ea, ao, eb, ec int32
	var ap, ed, ee, aq, ef, eg, ar, as, gR, gS, gT, at, eh, ei, au, ej int32
	var ek, av, el, em, aw, en, eo, ax, ep, eq, er, T, U int32
	var es, gU, gV, gW int64
	var gX, gY, et, bl, gZ, eu, bm, g0 float64
	_, _, _, _, _, _, _ = eG, eJ, fp, fT, gh, gr, gT
	ay = 0
	ev = m.G0
	b = ev - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ay
	es = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = es
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = es
	az = m.G1
	gU = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = gW
	if l3 == ay {
		goto V
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aA < 0 {
		goto p
	}
	if aA == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 11415
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 21592
	eG = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto aL
	}
	bC = I + 4913
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	if l2 < 4 {
		goto aN
	}
	bD = 5
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bD
	eH = m.G15
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, I+102398, b)
	a = m.M
f:
	au = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if au == 0 {
		goto q
	}
	ej = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ej {
		goto q
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ek
	if ek != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
q:
	av = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if av == 0 {
		goto r
	}
	el = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < el {
		goto r
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = em
	if em != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
r:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aw == 0 {
		goto s
	}
	en = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < en {
		goto s
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eo
	if eo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
s:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ax == 0 {
		goto t
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ep {
		goto t
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eq
	if eq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
t:
	er = m.G1
	Fn359(m, er+11388, 901, er+2146)
	a = m.M
	T = 0
	U = b
g:
	m.G0 = U + 192
	return T
p:
	at = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if at == 0 {
		goto f
	}
	eh = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < eh {
		goto f
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ei
	if ei != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 4
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as + 11415
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as + 21592
	gR = m.G15
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, as+102398, b+96)
	a = m.M
	goto p
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+172))
	h = *(*int32)(unsafe.Add(a, uint32(b)+168))
	J = *(*int32)(unsafe.Add(a, uint32(b)+160))
	w = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bE
	eK = m.G5
	if w != eK {
		goto u
	}
	eL = m.G5
	if h != eL {
		goto u
	}
	eM = m.G24
	if D != eM {
		goto u
	}
	bF = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < bG {
		r = bF
		i = b
		goto d
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = bG + 1
	r = bH
	i = b
d:
	am = *(*int32)(unsafe.Add(a, uint32(i)+160))
	if am == 0 {
		goto v
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < d7 {
		goto v
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = d8
	if d8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	an = *(*int32)(unsafe.Add(a, uint32(i)+164))
	if an == 0 {
		goto w
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d9 {
		goto w
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ea
	if ea != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	ao = *(*int32)(unsafe.Add(a, uint32(i)+168))
	if ao == 0 {
		goto x
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < eb {
		goto x
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ec
	if ec != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
x:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if ap == 0 {
		goto y
	}
	ed = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ed {
		goto y
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ee
	if ee != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
y:
	aq = *(*int32)(unsafe.Add(a, uint32(i)+176))
	if aq == 0 {
		T = r
		U = i
		goto g
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ef {
		T = r
		U = i
		goto g
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eg
	if eg != 0 {
		T = r
		U = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	T = r
	U = i
	goto g
V:
	switch l2 + -4 {
	case 0:
		aK = ay
		goto ab
	case 1:
		goto aP
	default:
		goto aK
	}
W:
	aG = 0
	ew = m.G1
	ex = Fn490(m, l3, l1+l2<<2, b+128, aG, b+160, l2, aA, ew+11415, aG)
	a = m.M
	if ex < aG {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bs != 0 {
		C = bs
		goto aQ
	}
	ey = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < bt {
		goto aR
	}
	ez = m.G5
	*(*int32)(unsafe.Add(a, uint32(ez))) = bt + 1
aR:
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bu
	C = bu
aQ:
	if 3 < uint32(l2) {
		g = C
		goto c
	}
	eA = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if eA != 0 {
		goto aS
	}
	ar = l2
	goto h
X:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	br = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < br {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = br + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aF
	goto W
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bq {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bq + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aE
	goto X
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bp {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bp + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aD
	goto Y
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bo {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bo + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aC
	goto Z
aJ:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bn {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bn + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aB
	goto aa
aS:
	aH = l2 + 1
	if aH == 4 {
		g = C
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(b+160+aH<<2)))
	if eB == 0 {
		ar = aH
		goto h
	}
	aI = l2 + 2
	if aI == 4 {
		g = C
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b+160+aI<<2)))
	if eC == 0 {
		ar = aI
		goto h
	}
	aJ = l2 + 3
	if aJ == 4 {
		g = C
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(b+160+aJ<<2)))
	if eD == 0 {
		ar = aJ
		goto h
	}
	g = C
	goto c
ab:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bw {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bw + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bx {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bx + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < by {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = by + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l1)))
	bz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bz {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bz + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aO
	if aK != 0 {
		g = aK
		goto c
	}
	eE = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < bA {
		goto a2
	}
	eF = m.G5
	*(*int32)(unsafe.Add(a, uint32(eF))) = bA + 1
a2:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bB
	g = bB
	goto c
aP:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bv {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bv + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = V
	aK = V
	goto ab
aL:
	bC = I + 5666
	goto aM
aN:
	bD = 4
	goto aO
u:
	eN = m.G23
	if D == eN {
		goto ac
	}
	eO = m.G24
	if D == eO {
		goto ac
	}
	eP = m.G5
	if D != eP {
		goto a4
	}
ac:
	eQ = m.G23
	bK = base.B2i32(D == eQ)
a5:
	eR = *(*int32)(unsafe.Add(a, uint32(J)+4))
	W = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if bK == 0 {
		goto a6
	}
	eS = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[3])))
	if W == 0 {
		goto a7
	}
	eT = m.T0[W].(func(*base.Module, int32, int32) int32)(m, J, bL)
	a = m.M
	k = eT
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = k
	bM = 913
	if k != 0 {
		goto a9
	}
	bN = 0
	H = bN
	S = bN
	bi = bM
ad:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ak == 0 {
		goto z
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < d1 {
		goto z
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = d2
	if d2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
z:
	if H == 0 {
		goto A
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d3 {
		goto A
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d4
	if d4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
A:
	d5 = m.G1
	Fn359(m, d5+11388, bi, d5+2146)
	a = m.M
	if S != 0 {
		goto ba
	}
	r = 0
	i = b
	goto d
ae:
	if 1073741823 < bj {
		r = al
		i = b
		goto d
	}
	d6 = bj + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = d6
	if d6 != 0 {
		r = al
		i = b
		goto d
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	r = al
	i = b
	goto d
a:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aj == 0 {
		goto B
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dZ {
		goto B
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = d0
	if d0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
B:
	H = n
	S = o
	bi = p
	goto ad
a4:
	bI = 0
	bJ = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if bI <= bJ {
		bK = bJ
		goto a5
	}
	n = bI
	o = 0
	p = 912
	goto a
af:
	dY = 0
	n = dY
	o = dY
	p = 915
	goto a
ag:
	e2 = m.G5
	if w == e2 {
		c = f
		goto ah
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b3 + 1
bb:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	e = m.Env.PyObject_VectorcallMethod(m, e4, b+128, int32(-2147483647), aS)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b4 {
		goto ai
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	if e != 0 {
		goto bc
	}
	n = aS
	o = f
	p = 918
	goto a
a6:
	eX = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[5])))
	if W == 0 {
		goto bd
	}
	eY = m.T0[W].(func(*base.Module, int32, int32) int32)(m, J, bV)
	a = m.M
	l = eY
be:
	if l == 0 {
		goto af
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bW {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bW + 1
bf:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bX
	e0 = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l
	bY = m.Env.PyObject_VectorcallMethod(m, e1, b+128, int32(-2147483647), bX)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if bZ < 1073741824 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
C:
	if bY == 0 {
		goto af
	}
	f = bY
	goto ag
a7:
	eU = m.Env.PyObject_GetAttr(m, J, bL)
	a = m.M
	k = eU
	goto a8
a9:
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bO + 1
bh:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	bP = m.Env.PyObject_VectorcallMethod(m, eW, b+128, int32(-2147483647), aP)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bQ {
		goto D
	}
	aQ = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		bS = aQ
		goto bi
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bR {
		goto D
	}
	bS = bR
bi:
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bT
	if bT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bU
	if bP != 0 {
		f = bP
		goto ag
	}
	H = bU
	S = aP
	bi = bM
	goto ad
bd:
	eZ = m.Env.PyObject_GetAttr(m, J, bV)
	a = m.M
	l = eZ
	goto be
bg:
	aR = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR == 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	b1 = aR
bk:
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b2
	if b2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto C
bj:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b0 {
		goto C
	}
	b1 = b0
	goto bk
aj:
	dW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dW {
		n = af
		o = ah
		p = ai
		goto a
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = dX
	if dX != 0 {
		n = af
		o = ah
		p = ai
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	n = af
	o = ah
	p = ai
	goto a
ak:
	dU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dU {
		goto al
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dV
	if dV != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	if bf == 0 {
		n = be
		o = bg
		p = bh
		goto a
	}
	af = be
	ag = bf
	ah = bg
	ai = bh
	goto aj
E:
	ae = ba
	be = 0
	bf = bb
	bg = bc
	bh = bd
	goto ak
ah:
	fs = m.G23
	if g == fs {
		goto am
	}
	ft = m.G24
	if g == ft {
		goto am
	}
	fu = m.G5
	if g != fu {
		goto bl
	}
am:
	fv = m.G23
	cq = base.B2i32(g == fv)
bm:
	if cq != 0 {
		goto bn
	}
	j = c
F:
	gj = m.G23
	if h == gj {
		goto an
	}
	gk = m.G24
	if h == gk {
		goto an
	}
	gl = m.G5
	if h != gl {
		goto bo
	}
an:
	gm = m.G23
	cY = base.B2i32(h == gm)
bp:
	if cY != 0 {
		goto bq
	}
	z = j
G:
	dO = *(*int32)(unsafe.Add(a, uint32(z)))
	if dO <= 1073741823 {
		goto br
	}
	r = z
	i = b
	goto d
bc:
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e6 = m.G25
	if e5 != e6 {
		goto bs
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e7 = m.G25
	if b6 != e7 {
		goto H
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(b7) {
		goto bt
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b8 = e8 * (1 - b7&3)
	if b8 != 0 {
		goto bu
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b9 {
		aU = f
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b9 + 1
	aU = f
ao:
	fr = *(*int32)(unsafe.Add(a, uint32(e)))
	aV = fr
	X = aU
bv:
	if 1073741823 < aV {
		L = X
		goto i
	}
	cl = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cl
	if cl != 0 {
		L = X
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	L = X
i:
	cm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cm {
		goto ap
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cn
	if cn != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	c = L
	goto ah
aq:
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	aV = aT
	X = e
	goto bv
ar:
	ba = e
	bb = 0
	bc = f
	bd = 918
	goto E
j:
	if K != 0 {
		aU = K
		goto ao
	}
	goto ar
bs:
	fq = m.Env.PyNumber_InPlaceAnd(m, f, e)
	a = m.M
	K = fq
	goto j
H:
	cg = *(*int32)(unsafe.Add(a, uint32(b6)+48))
	if cg == 0 {
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+52))
	if ch == 0 {
		goto k
	}
	fe = m.G42
	ci = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	if fe != ci {
		K = ci
		goto j
	}
	ff = m.G42
	cj = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < cj {
		goto k
	}
	fg = m.G42
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = ck
	if ck != 0 {
		goto k
	}
	fh = m.G42
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 15654
	fi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)+12))
	fk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fj
	fm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b + 128
	fn = m.G15
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, fm+102789, b+80)
	a = m.M
	goto ar
as:
	fc = m.G25
	ce = *(*int32)(unsafe.Add(a, uint32(fc)+48))
	if ce == 0 {
		goto H
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+52))
	if cf == 0 {
		goto H
	}
	fd = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	K = fd
	goto j
bt:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if fb&1 == 0 {
		goto as
	}
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	if cd <= 1073741823 {
		goto bw
	}
	L = e
	goto i
bu:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(ca) {
		goto as
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cb = e9 * (1 - ca&3)
	if cb != 0 {
		goto bx
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e)))
	if cc <= 1073741823 {
		goto by
	}
	L = e
	goto i
bx:
	fa = m.Env.PyLong_FromSsize_t(m, cb&b8)
	a = m.M
	K = fa
	goto j
by:
	aT = cc + 1
	goto aq
bw:
	aT = cd + 1
	goto aq
bl:
	co = 0
	cp = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if co <= cp {
		cq = cp
		goto bm
	}
	n = co
	o = c
	p = 920
	goto a
e:
	af = 0
	ag = d
	ah = c
	ai = 921
	goto aj
bn:
	cr = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cr {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cr + 1
bz:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW
	fw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	d = m.Env.PyObject_VectorcallMethod(m, fx, b+128, int32(-2147483647), aW)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		goto at
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	if ct != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
at:
	if d == 0 {
		n = aW
		o = c
		p = 921
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = m.G22
	if cu != fy {
		goto bA
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fz = m.G22
	if Y != fz {
		goto bB
	}
	gX = *(*float64)(unsafe.Add(a, uint32(c)+8))
	gY = *(*float64)(unsafe.Add(a, uint32(d)+8))
	fA = m.Env.PyFloat_FromDouble(m, base.F64_sub(gX, gY))
	a = m.M
	q = fA
b:
	if q == 0 {
		goto e
	}
	A = q
l:
	cS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cS {
		goto au
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cT
	if cT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
au:
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		j = A
		goto F
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cV
	if cV != 0 {
		j = A
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = A
	goto F
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = aY + 1
	A = c
	goto l
bA:
	fU = m.G25
	if cu != fU {
		goto bC
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fV = m.G25
	if aX != fV {
		goto bD
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cF) {
		goto bE
	}
	cG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cG) {
		goto av
	}
	fW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cH = fW * (1 - cG&3)
	if cH != 0 {
		goto bF
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= cI {
		A = c
		goto l
	}
	aY = cI
	goto I
bB:
	fB = m.G25
	if Y != fB {
		goto bG
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(cv) {
		goto bH
	}
	fC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cw = fC * (1 - cv&3)
	if cw != 0 {
		goto bI
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if cx < 1073741824 {
		aY = cx
		goto I
	}
	A = c
	goto l
bG:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+87)))
	if fF&1 == 0 {
		goto J
	}
	fG = m.G22
	cy = *(*int32)(unsafe.Add(a, uint32(fG)+48))
	if cy == 0 {
		goto J
	}
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cz == 0 {
		goto J
	}
	fH = m.T0[cz].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	q = fH
	goto b
K:
	gZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	fE = m.Env.PyFloat_FromDouble(m, base.F64_sub(gZ, bl))
	a = m.M
	q = fE
	goto b
bI:
	bl = base.F64_convert_i32_s(cw)
	goto K
bH:
	et = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(et, float64(-1)) != 0 {
		bl = et
		goto K
	}
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		bl = float64(-1)
		goto K
	}
	goto e
J:
	cA = *(*int32)(unsafe.Add(a, uint32(Y)+48))
	if cA == 0 {
		goto m
	}
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if cB == 0 {
		goto m
	}
	fI = m.G42
	cC = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if fI != cC {
		q = cC
		goto b
	}
	fJ = m.G42
	cD = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < cD {
		goto m
	}
	fK = m.G42
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = cE
	if cE != 0 {
		goto m
	}
	fL = m.G42
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 15661
	fM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fP
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fN
	fQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 128
	fR = m.G15
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, fQ+102789, b+48)
	a = m.M
	goto e
bC:
	gi = m.Env.PyNumber_InPlaceSubtract(m, c, d)
	a = m.M
	q = gi
	goto b
L:
	cN = *(*int32)(unsafe.Add(a, uint32(aX)+48))
	if cN == 0 {
		goto n
	}
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if cO == 0 {
		goto n
	}
	f6 = m.G42
	cP = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if f6 != cP {
		q = cP
		goto b
	}
	f7 = m.G42
	cQ = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < cQ {
		goto n
	}
	f8 = m.G42
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = cR
	if cR != 0 {
		goto n
	}
	f9 = m.G42
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 15661
	ga = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gd
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gb
	ge = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 128
	gf = m.G15
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, ge+102789, b+64)
	a = m.M
	goto e
bD:
	f2 = m.G22
	if aX != f2 {
		goto L
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(cM) {
		goto bJ
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bm = base.F64_convert_i32_s(f3 * (1 - cM&3))
aw:
	g0 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	f5 = m.Env.PyFloat_FromDouble(m, base.F64_sub(bm, g0))
	a = m.M
	q = f5
	goto b
av:
	f0 = m.G25
	cK = *(*int32)(unsafe.Add(a, uint32(f0)+48))
	if cK == 0 {
		goto L
	}
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if cL == 0 {
		goto L
	}
	f1 = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	q = f1
	goto b
bE:
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if fZ&1 == 0 {
		goto av
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if cJ < 1073741824 {
		aY = cJ
		goto I
	}
	A = c
	goto l
bF:
	fX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fY = m.Env.PyLong_FromSsize_t(m, fX*(1-cF&3)-cH)
	a = m.M
	q = fY
	goto b
bJ:
	eu = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(eu, float64(-1)) != 0 {
		bm = eu
		goto aw
	}
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 != 0 {
		goto e
	}
	bm = float64(-1)
	goto aw
bo:
	cW = 0
	cX = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if cW <= cX {
		cY = cX
		goto bp
	}
	n = cW
	o = j
	p = 923
	goto a
ax:
	ba = s
	bb = 0
	bc = j
	bd = 924
	goto E
M:
	if G == 0 {
		goto N
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dQ {
		goto N
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dR
	if dR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	if F == 0 {
		goto O
	}
	dS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dS {
		goto O
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dT
	if dT != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	ae = s
	be = a9
	bf = E
	bg = j
	bh = 924
	goto ak
P:
	a9 = a8
	F = P
	G = O
	goto M
Q:
	a8 = 0
	goto P
bq:
	cZ = 0
	s = m.Env.PySet_New(m, cZ)
	a = m.M
	if s == 0 {
		n = cZ
		o = j
		p = 924
		goto a
	}
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c0
	gn = m.G5
	if h != gn {
		goto bK
	}
	c1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c1 + 16104
	gp = m.G4
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, c1+102649, b+32)
	a = m.M
	c9 = c0
bL:
	ba = s
	bb = c9
	bc = j
	bd = 924
	goto E
ay:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a3
	x = a3
	y = a3
az:
	gy = Fn502(m, E, de, b+184, b+188, b+180, dd)
	a = m.M
	switch gy + 1 {
	case 0:
		a9 = 0
		F = x
		G = y
		goto M
	case 1:
		goto bM
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if y == 0 {
		goto R
	}
	df = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < df {
		goto R
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dg
	if dg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
R:
	P = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if x == 0 {
		goto S
	}
	dh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dh {
		goto S
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = di
	if di != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a4
	dj = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[7])))
	a5 = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[8])))
	gA = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, gz, a5, gA)
	a = m.M
	if Q == a4 {
		goto bN
	}
	dk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dk {
		t = Q
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = dk + 1
	t = Q
aA:
	gE = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[9])))
	gF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	do = *(*int32)(unsafe.Add(a, uint32(gF)+72))
	if do == 0 {
		goto bO
	}
	gG = m.T0[do].(func(*base.Module, int32, int32) int32)(m, t, dn)
	a = m.M
	u = gG
bP:
	if u == 0 {
		a8 = t
		goto P
	}
	dp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dp {
		goto aB
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dq
	if dq != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aB:
	gI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gJ = m.G28
	if gI == gJ {
		goto bQ
	}
	dv = -2147483647
	R = u
	dw = 0
	dx = b + 132
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dw
	dy = 0
	gK = Fn345(m, R, dx, dv, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gK
	ac = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ac == dy {
		goto T
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dz {
		goto T
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dA
	if dA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	dB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dB {
		goto aC
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dC
	if dC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aC:
	a7 = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if v == a7 {
		a8 = a7
		goto P
	}
	gL = m.G23
	if v == gL {
		goto aD
	}
	gM = m.G24
	if v == gM {
		goto aD
	}
	gN = m.G5
	if v != gN {
		goto bS
	}
aD:
	gO = m.G23
	dE = base.B2i32(v == gO)
bT:
	dF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dF {
		goto aE
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dG
	if dG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aE:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dH
	if dE == dH {
		x = P
		y = O
		goto az
	}
	gP = m.Env.PySet_Add(m, s, O)
	a = m.M
	if gP == 0 {
		x = P
		y = O
		goto az
	}
	a9 = a7
	F = P
	G = O
	goto M
aF:
	E = B
	dd = c7
	de = 0
	goto ay
U:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = N
	if N != 0 {
		E = N
		dd = a1
		de = a2
		goto ay
	}
	goto ax
o:
	N = Z
	a1 = 0
	a2 = aa
	goto U
bU:
	gx = m.Env.PyObject_GetIter(m, h)
	a = m.M
	Z = gx
	aa = 0
	goto o
bV:
	da = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gv = m.G29
	if da == gv {
		goto aF
	}
	gw = m.G12
	if da == gw {
		goto aF
	}
	aZ = m.Env.PyObject_GetIter(m, B)
	a = m.M
	a0 = 0
	db = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < db {
		Z = aZ
		aa = a0
		goto o
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dc
	if dc != 0 {
		Z = aZ
		aa = a0
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	Z = aZ
	aa = a0
	goto o
bK:
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gs = m.G9
	gt = m.G1
	if c2 == gs {
		goto bW
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[10])))
	gu = m.G33
	if c2 != gu {
		goto bX
	}
bW:
	c4 = m.Env.PyDict_Size(m, h)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c5 {
		N = h
		a1 = 1
		a2 = c4
		goto U
	}
	c6 = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = c5 + c6
	N = h
	a1 = c6
	a2 = c4
	goto U
bX:
	if c3 == 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	c7 = 0
	B = m.Env.PyObject_VectorcallMethod(m, c3, b+128, int32(-2147483647), c7)
	a = m.M
	if B != 0 {
		goto bV
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c8
	c9 = c8
	goto bL
bM:
	dI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dI {
		goto aG
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dJ
	if dJ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aG:
	Fn325(m, y)
	a = m.M
	Fn325(m, x)
	a = m.M
	ad = m.Env.PyNumber_InPlaceSubtract(m, j, s)
	a = m.M
	if ad == 0 {
		goto ax
	}
	dK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dK {
		goto aH
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dL
	if dL != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aH:
	dM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dM {
		z = ad
		goto G
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dN
	if dN != 0 {
		z = ad
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	z = ad
	goto G
bN:
	dl = m.Env.PyErr_Occurred(m)
	a = m.M
	if dl == 0 {
		goto bY
	}
	gB = m.G17
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_GivenExceptionMatches(m, dl, gC)
	a = m.M
	if gD == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	dm = Fn362(m, a5)
	a = m.M
	if dm == 0 {
		goto Q
	}
	t = dm
	goto aA
bO:
	gH = m.Env.PyObject_GetAttr(m, t, dn)
	a = m.M
	u = gH
	goto bP
bQ:
	ab = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ab
	a6 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dr {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dr + 1
bZ:
	ds = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ds {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ds + 1
b0:
	dt = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dt {
		goto aI
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = du
	if du != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aI:
	dv = 2
	R = a6
	dw = ab
	dx = b + 128
	goto bR
bS:
	dD = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if dD < 0 {
		goto Q
	}
	dE = dD
	goto bT
br:
	dP = dO + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = dP
	al = z
	bj = dP
	bk = z
	goto ae
ba:
	gQ = *(*int32)(unsafe.Add(a, uint32(S)))
	al = 0
	bj = gQ
	bk = S
	goto ae
}
func Fn1153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, fq, b, fr, bf, bg, b3, fs, ft, G, aS, fu, fv, fw, aT, b4 int32
	var f, bh, b5, b6, fx, fy, U, bi, aU, fz, fA, fB, b7, b8, fC, fD int32
	var H, b9, bj, fE, ca, bk, aV, cb, d, cc, cd, ah, fF, ce, fG, bl int32
	var fH, ai, cf, cg, fI, fJ, fK, ch, bm, A, fL, fM, aW, bn, ci, cj int32
	var ck, cl, aj, cm, V, cn, o, co, cp, cq, cr, cs, ct, fN, fO, fP int32
	var fQ, cu, cv, cw, cx, cy, cz, cA, fR, bo, fS, ak, cB, cC, fT, fU int32
	var fV, cD, p, cE, fW, bp, fX, al, cF, cG, fY, fZ, f0, cH, t, f1 int32
	var f2, bq, br, cI, cJ, cK, cL, W, am, cM, cN, f3, cO, cP, cQ, cR int32
	var cS, f4, f5, f6, aX, bs, cT, cU, cV, cW, cX, cY, cZ, an, f7, f8 int32
	var c0, aY, c1, c2, bt, c3, c4, c5, c6, c7, c8, c, f9, ga, q, c9 int32
	var gb, da, gc, gd, ge, gf, db, gg, gh, dc, gi, dd, de, df, dg, I int32
	var dh, di, gj, gk, bu, bv, dj, dk, gl, aZ, a0, ao, bw, bx, dl, gm int32
	var by, gn, ap, dm, dn, gp, gq, gr, do, J, dp, dq, dr, gs, ds, gt int32
	var dt, gu, gv, bz, bA, gw, gx, gy, gz, du, dv, dw, gA, dx, dy, gB int32
	var gC, e, dz, g, gD, gE, u, dA, gF, gG, a1, bB, dB, dC, dD, dE int32
	var aq, bC, dF, dG, r, dH, dI, bD, gH, gI, gJ, gK, dJ, dK, gL, dL int32
	var dM, dN, dO, gM, gN, B, gO, gP, bE, bF, dP, dQ, dR, dS, bG, dT int32
	var ar, dU, dV, dW, dX, bH, dY, dZ, d0, gQ, gR, d1, d2, d3, gS, gT int32
	var as, at, d4, d5, bI, bJ, d6, d7, a2, K, a3, au, d8, d9, ea, gU int32
	var bK, L, eb, av, ec, ed, a4, v, ee, ef, eg, X, w, x, gV, aw int32
	var eh, ei, ax, ej, ek, bL, el, gW, bM, gX, ay, em, en, gY, gZ, g0 int32
	var eo, y, g1, g2, a5, bN, ep, eq, er, es, az, et, eu, ev, g3, a6 int32
	var ew, ex, ey, ez, g4, eA, eB, g5, bO, g6, aA, eC, eD, g7, g8, g9 int32
	var eE, z, ha, hb, a7, bP, eF, eG, eH, eI, aB, eJ, eK, eL, Y, a8 int32
	var eM, eN, eO, eP, a9, hc, eQ, eR, eS, eT, eU, eV, bQ, eW, ba, aC int32
	var aD, aE, eX, eY, bb, eZ, e0, Z, aa, ab, ac, ad, N, aF, aG, aH int32
	var aI, aJ, e1, e2, e3, bR, bS, bT, bU, bV, bW, bX, bY, aK, aL, aM int32
	var aN, aO, aP, aQ, e4, e5, ae, af, ag, e6, h, i, j, k, l, n int32
	var bc, e7, e8, bZ, b0, b1, e9, O, P, s, Q, R, S, bd, fa, fb int32
	var fc, fd, fe, C, D, T, E, F, ff, fg, fh, fi, fj, fk, fl, fm int32
	var be, fn, fo, fp, aR int32
	var hd int64
	_, _, _ = fw, fB, ge
	b2 = 0
	fq = m.G0
	b = fq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b2
	fr = m.G1
	hd = *(*int64)(unsafe.Add(a, uint32(fr)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hd
	if l3 == b2 {
		goto I
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bf < 0 {
		goto c
	}
	if bf == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto aA
	default:
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aU + 7929
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU + 102944
	fz = m.G15
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = m.Env.PyErr_Format(m, fA, aU+102398, b+16)
	a = m.M
c:
	fp = m.G1
	Fn956(m, fp+7910, 976, fp+2608)
	a = m.M
	aR = 0
g:
	m.G0 = b + 96
	return aR
e:
	if E == 0 {
		goto l
	}
	ff = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ff {
		goto l
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fg
	if fg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	if C == 0 {
		goto m
	}
	fh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fh {
		goto m
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fi
	if fi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if F == 0 {
		goto n
	}
	fj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fj {
		goto n
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fk
	if fk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	fl = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fl {
		goto K
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fm
	if fm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
K:
	be = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if be == 0 {
		aR = D
		goto g
	}
	fn = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fn {
		aR = D
		goto g
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fo
	if fo != 0 {
		aR = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	aR = D
	goto g
b:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bd == 0 {
		goto o
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fa {
		goto o
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fb
	if fb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
o:
	if s == 0 {
		goto p
	}
	fc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fc {
		goto p
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fd
	if fd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	fe = m.G1
	Fn956(m, fe+7910, S, fe+2608)
	a = m.M
	C = O
	D = 0
	T = P
	E = Q
	F = R
	goto e
q:
	e9 = 0
	O = bZ
	P = b0
	s = e9
	Q = d
	R = e9
	S = b1
	goto b
a:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bc == 0 {
		O = h
		P = i
		s = j
		Q = k
		R = l
		S = n
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e7 {
		O = h
		P = i
		s = j
		Q = k
		R = l
		S = n
		goto b
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e8
	if e8 != 0 {
		O = h
		P = i
		s = j
		Q = k
		R = l
		S = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	O = h
	P = i
	s = j
	Q = k
	R = l
	S = n
	goto b
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[12])))
	H = Fn943(m, U, fD)
	a = m.M
	if H != 0 {
		goto aD
	}
	b9 = 0
	Z = U
	aa = f
	ab = b9
	ac = 977
	ad = b9
f:
	N = Z
	aF = aa
	aG = 0
	aH = ab
	aI = ac
	aJ = ad
h:
	e1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e1 {
		goto L
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e2
	if e2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
L:
	e3 = 0
	bR = e3
	bS = aF
	bT = aG
	bU = aH
	bV = e3
	bW = aI
	bX = aJ
aE:
	if bX == 0 {
		h = bR
		i = bS
		j = bT
		k = bU
		l = bV
		n = bW
		goto a
	}
	aK = bR
	aL = bS
	aM = bT
	aN = bU
	aO = bV
	aP = bW
	aQ = bX
M:
	e4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e4 {
		h = aK
		i = aL
		j = aM
		k = aN
		l = aO
		n = aP
		goto a
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e5
	if e5 != 0 {
		h = aK
		i = aL
		j = aM
		k = aN
		l = aO
		n = aP
		goto a
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	h = aK
	i = aL
	j = aM
	k = aN
	l = aO
	n = aP
	goto a
aF:
	if G == 0 {
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b7 {
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	if b8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
r:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	b5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b5 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = b5 + 1
aG:
	b6 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[13])))
	U = Fn942(m, fy, b+72, 1)
	a = m.M
	if U != 0 {
		goto aC
	}
	bi = 0
	h = bi
	i = f
	j = bh
	k = bi
	l = bi
	n = 977
	goto a
I:
	if l2 != 1 {
		goto aB
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l1)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < b4 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = b4 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aT
	f = aT
	goto r
J:
	fs = m.G1
	ft = Fn1096(m, l3, l1+l2<<2, b+72, b+68, l2, bf, fs+7929)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ft < 0 {
		goto aF
	}
	if l2 != 0 {
		f = G
		goto r
	}
	if G != 0 {
		f = G
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS + 7929
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS + 102944
	fu = m.G15
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = m.Env.PyErr_Format(m, fv, aS+102398, b+48)
	a = m.M
	goto c
aA:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < b3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = b3 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	goto J
d:
	e6 = 0
	h = e6
	i = ae
	j = af
	k = d
	l = e6
	n = ag
	goto a
s:
	ae = f
	af = 0
	ag = 980
	goto d
t:
	bY = 0
	aK = bY
	aL = f
	aM = bY
	aN = d
	aO = bY
	aP = 980
	aQ = p
	goto M
aD:
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if fE != 0 {
		bk = bj
		aV = 0
		goto N
	}
	if bj <= 1073741823 {
		goto aJ
	}
	d = H
u:
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cc {
		goto O
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cd
	if cd != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
O:
	ah = 0
	fF = m.Env.PyObject_IsInstance(m, f, d)
	a = m.M
	switch fF + 1 {
	case 0:
		h = ah
		i = f
		j = ah
		k = d
		l = ah
		n = 979
		goto a
	case 1:
		goto aK
	default:
	}
aL:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cz
	cA = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[14])))
	bo = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[15])))
	fS = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	ak = m.Env.X_PyDict_GetItem_KnownHash(m, fR, bo, fS)
	a = m.M
	if ak == cz {
		goto aM
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cB {
		p = ak
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cB + 1
	p = ak
P:
	cE = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[14])))
	bp = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[16])))
	fX = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, fW, bp, fX)
	a = m.M
	if al == 0 {
		goto aN
	}
	cF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cF {
		t = al
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cF + 1
	t = al
Q:
	f1 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	f2 = m.G28
	if f1 == f2 {
		goto aO
	}
	W = 0
	am = t
	cM = b + 76
	cN = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	f3 = Fn966(m, am, cM, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f3
	if W == 0 {
		goto v
	}
	cO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cO {
		goto v
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cP
	if cP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
v:
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cQ {
		goto R
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cR
	if cR != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
R:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cS == 0 {
		goto t
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f5 = m.G28
	if f4 == f5 {
		goto aQ
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cX = f6
	cY = b + 76
	cZ = -2147483646
	an = p
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cS
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f8
	c0 = Fn966(m, an, cY, cZ)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aY == 0 {
		goto w
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < c1 {
		goto w
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = c2
	if c2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < c3 {
		goto S
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = c4
	if c4 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c5 {
		goto T
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c6
	if c6 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
T:
	if c0 == 0 {
		goto s
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < c7 {
		goto U
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = c8
	if c8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
U:
	c = c0
aS:
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(f9)+87)))
	if ga&32 == 0 {
		goto aT
	}
	q = m.Env.PyDict_New(m)
	a = m.M
	if q != 0 {
		goto aU
	}
	ae = c
	af = ah
	ag = 983
	goto d
N:
	if 1073741823 < bk {
		d = aV
		goto u
	}
	cb = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cb
	if cb != 0 {
		d = aV
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	d = aV
	goto u
aJ:
	ca = bj + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = ca
	bk = ca
	aV = H
	goto N
aK:
	ce = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[14])))
	bl = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[18])))
	fH = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, fG, bl, fH)
	a = m.M
	if ai == 0 {
		goto aV
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cf {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cf + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	A = ai
aX:
	fL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fM = m.G28
	if fL == fM {
		goto aY
	}
	aj = A
	cm = b + 76
	V = 0
	cn = -2147483647
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	o = Fn966(m, aj, cm, cn)
	a = m.M
	if V == 0 {
		goto x
	}
	co = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < co {
		goto x
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cp
	if cp != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
x:
	cq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cq {
		goto V
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cr
	if cr != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
V:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cs
	if o != 0 {
		goto a0
	}
	ct = cs
a1:
	bZ = ct
	b0 = f
	b1 = 979
	goto q
a0:
	fN = m.G23
	if o == fN {
		goto W
	}
	fO = m.G24
	if o == fO {
		goto W
	}
	fP = m.G5
	if o != fP {
		goto a2
	}
W:
	fQ = m.G23
	cw = base.B2i32(o == fQ)
a3:
	cx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cx {
		goto X
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cy
	if cy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	if cw == 0 {
		c = f
		goto aS
	}
	goto aL
aV:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto Y
	}
	fI = m.G17
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_GivenExceptionMatches(m, cg, fJ)
	a = m.M
	if fK != 0 {
		goto a4
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ch
	ct = ch
	goto a1
Y:
	bm = Fn959(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bm
	if bm != 0 {
		A = bm
		goto aX
	}
	bZ = 0
	b0 = f
	b1 = 979
	goto q
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Y
aY:
	aW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ci {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ci + 1
a5:
	cj = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cj {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cj + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	ck = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ck {
		goto Z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cl
	if cl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Z:
	aj = aW
	cm = b + 72
	V = bn
	cn = 2
	goto aZ
a2:
	cu = 0
	cv = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if cu <= cv {
		cw = cv
		goto a3
	}
	Z = o
	aa = f
	ab = d
	ac = 979
	ad = cu
	goto f
aM:
	cC = m.Env.PyErr_Occurred(m)
	a = m.M
	if cC == 0 {
		goto a7
	}
	fT = m.G17
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, cC, fU)
	a = m.M
	if fV == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	cD = Fn959(m, bo)
	a = m.M
	if cD == 0 {
		goto s
	}
	p = cD
	goto P
aN:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto a8
	}
	fY = m.G17
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_GivenExceptionMatches(m, cG, fZ)
	a = m.M
	if f0 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	cH = Fn959(m, bp)
	a = m.M
	if cH == 0 {
		goto t
	}
	t = cH
	goto Q
aO:
	bq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	br = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cI {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cI + 1
a9:
	cJ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cJ {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cJ + 1
ba:
	cK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cK {
		goto aa
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cL
	if cL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aa:
	W = br
	am = bq
	cM = b + 72
	cN = 2
	goto aP
aQ:
	aX = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	bs = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cT {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cT + 1
bb:
	cU = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cU {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cU + 1
bc:
	cV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cV {
		goto ab
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cW
	if cW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	cX = aX
	cY = b + 72
	cZ = 3
	an = bs
	goto aR
ac:
	if aE == 0 {
		goto y
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eX {
		goto y
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eY
	if eY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
y:
	bb = 983
	if aC == 0 {
		N = q
		aF = c
		aG = aD
		aH = d
		aI = bb
		aJ = v
		goto h
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eZ {
		N = q
		aF = c
		aG = aD
		aH = d
		aI = bb
		aJ = v
		goto h
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = e0
	if e0 != 0 {
		N = q
		aF = c
		aG = aD
		aH = d
		aI = bb
		aJ = v
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	N = q
	aF = c
	aG = aD
	aH = d
	aI = bb
	aJ = v
	goto h
i:
	aC = ax
	aD = ba
	aE = aw
	goto ac
z:
	eW = 0
	C = eW
	D = bQ
	T = c
	E = d
	F = eW
	goto e
ad:
	eg = b + 76
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	w = X
	x = X
A:
	gV = Fn1114(m, v, ef, b+92, b+84, b+88, ee)
	a = m.M
	switch gV + 1 {
	case 0:
		aC = w
		aD = X
		aE = x
		goto ac
	case 1:
		goto bd
	default:
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto B
	}
	eh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eh {
		goto B
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ei
	if ei != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto C
	}
	ej = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ej {
		goto C
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ek
	if ek != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bL
	el = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[14])))
	bM = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[19])))
	gX = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, gW, bM, gX)
	a = m.M
	if ay == bL {
		goto be
	}
	em = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < em {
		y = ay
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = em + 1
	y = ay
ae:
	g1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	g2 = m.G28
	if g1 == g2 {
		goto bf
	}
	az = y
	et = 0
	eu = -2147483647
	ev = eg
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = et
	g3 = Fn966(m, az, ev, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g3
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a6 == 0 {
		goto D
	}
	ew = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ew {
		goto D
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ex
	if ex != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ey = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ey {
		goto af
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ez
	if ez != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
af:
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if g4 == 0 {
		goto E
	}
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eA
	eB = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[14])))
	bO = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[19])))
	g6 = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, g5, bO, g6)
	a = m.M
	if aA == eA {
		goto bh
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eC {
		z = aA
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eC + 1
	z = aA
ag:
	ha = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hb = m.G28
	if ha == hb {
		goto bi
	}
	aB = z
	eJ = 0
	eK = -2147483647
	eL = eg
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eJ
	Y = Fn966(m, aB, eL, eK)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a8 == 0 {
		goto F
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eM {
		goto F
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eN
	if eN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eO {
		goto ah
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eP
	if eP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ah:
	if Y != 0 {
		goto bk
	}
E:
	ba = 0
	goto i
ai:
	v = I
	ee = dg
	ef = 0
	goto ad
aT:
	dl = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[14])))
	by = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[20])))
	gn = *(*int32)(unsafe.Add(a, uint32(by)+12))
	ap = m.Env.X_PyDict_GetItem_KnownHash(m, gm, by, gn)
	a = m.M
	if ap == 0 {
		goto bl
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dm {
		J = ap
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dm + 1
	J = ap
aj:
	dp = m.Env.PyObject_IsInstance(m, c, J)
	a = m.M
	if dp != -1 {
		goto bm
	}
	Z = J
	aa = c
	ab = d
	ac = 984
	ad = 0
	goto f
aU:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c9
	gb = m.G5
	if c == gb {
		da = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = da + 16104
		gc = m.G4
		gd = *(*int32)(unsafe.Add(a, uint32(gc)))
		ge = m.Env.PyErr_Format(m, gd, da+102649, b)
		a = m.M
		gf = m.G5
		Z = q
		aa = gf
		ab = d
		ac = 983
		ad = c9
		goto f
	}
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gg = m.G9
	gh = m.G1
	if db == gg {
		goto bn
	}
	dc = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[21])))
	gi = m.G33
	if db != gi {
		goto bo
	}
bn:
	dd = m.Env.PyDict_Size(m, c)
	a = m.M
	de = *(*int32)(unsafe.Add(a, uint32(c)))
	if de <= 1073741823 {
		goto bp
	}
	ao = c
	bw = 1
	bx = dd
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	if ao != 0 {
		v = ao
		ee = bw
		ef = bx
		goto ad
	}
	Z = q
	aa = c
	ab = d
	ac = 983
	ad = 0
	goto f
bo:
	if dc == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	dg = 0
	I = m.Env.PyObject_VectorcallMethod(m, dc, b+72, int32(-2147483647), dg)
	a = m.M
	if I != 0 {
		goto br
	}
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dh
	Z = q
	aa = c
	ab = d
	ac = 983
	ad = dh
	goto f
bp:
	df = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = de + df
	ao = c
	bw = df
	bx = dd
	goto ak
j:
	ao = aZ
	bw = 0
	bx = a0
	goto ak
bq:
	gl = m.Env.PyObject_GetIter(m, c)
	a = m.M
	aZ = gl
	a0 = 0
	goto j
br:
	di = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gj = m.G29
	if di == gj {
		goto ai
	}
	gk = m.G12
	if di == gk {
		goto ai
	}
	bu = m.Env.PyObject_GetIter(m, I)
	a = m.M
	bv = 0
	dj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dj {
		aZ = bu
		a0 = bv
		goto j
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dk
	if dk != 0 {
		aZ = bu
		a0 = bv
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aZ = bu
	a0 = bv
	goto j
al:
	ae = c
	af = ah
	ag = 984
	goto d
bl:
	dn = m.Env.PyErr_Occurred(m)
	a = m.M
	if dn == 0 {
		goto bs
	}
	gp = m.G17
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_GivenExceptionMatches(m, dn, gq)
	a = m.M
	if gr == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	do = Fn959(m, by)
	a = m.M
	if do == 0 {
		goto al
	}
	J = do
	goto aj
bm:
	dq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dq {
		goto am
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dr
	if dr != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
am:
	if dp == 0 {
		goto bt
	}
	gs = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[22])))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(gt)+72))
	if dt == 0 {
		goto bu
	}
	gu = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, c, ds)
	a = m.M
	bz = gu
bv:
	if bz != 0 {
		bQ = bz
		goto z
	}
	ae = c
	af = 0
	ag = 985
	goto d
bt:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(bA)+84))
	gx = m.G22
	if bA == gx {
		goto G
	}
	if gw&16777216 != 0 {
		goto G
	}
	gy = m.G22
	gz = m.Env.PyType_IsSubtype(m, bA, gy)
	a = m.M
	if gz != 0 {
		goto G
	}
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(du)+84))
	if dv&268435456 == 0 {
		goto bw
	}
G:
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dw + 1
bx:
	C = 0
	D = c
	T = c
	E = d
	F = 0
	goto e
bu:
	gv = m.Env.PyObject_GetAttr(m, c, ds)
	a = m.M
	bz = gv
	goto bv
bw:
	if dv&100663296 == 0 {
		goto by
	}
	gA = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[23])))
	dy = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if dy == 0 {
		goto bz
	}
	gB = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, c, dx)
	a = m.M
	e = gB
bA:
	dz = 0
	if e != 0 {
		goto bB
	}
	ae = c
	af = dz
	ag = 989
	goto d
an:
	dZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dZ {
		goto ao
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = d0
	if d0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ao:
	if dY == 0 {
		goto bC
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gR = m.G29
	if gQ != gR {
		goto bD
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d1 {
		L = g
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d1 + 1
	L = g
ap:
	eb = 0
	av = Fn986(m, e, L, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	if av != 0 {
		goto bE
	}
	aK = e
	aL = c
	aM = eb
	aN = d
	aO = g
	aP = 991
	aQ = L
	goto M
by:
	gL = m.G5
	if c != gL {
		goto bF
	}
	dL = m.G5
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < dM {
		bH = dL
		goto bG
	}
	dN = m.G5
	*(*int32)(unsafe.Add(a, uint32(dN))) = dM + 1
	bH = dN
bG:
	C = 0
	D = bH
	T = bH
	E = d
	F = 0
	goto e
bz:
	gC = m.Env.PyObject_GetAttr(m, c, dx)
	a = m.M
	e = gC
	goto bA
bB:
	g = Fn1154(m, c)
	a = m.M
	if g == 0 {
		h = e
		i = c
		j = dz
		k = d
		l = 0
		n = 990
		goto a
	}
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[24])))
	u = Fn944(m, gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	dA = 991
	if u == 0 {
		O = e
		P = c
		s = 0
		Q = d
		R = g
		S = dA
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gG = m.G28
	if gF == gG {
		goto bH
	}
	aq = u
	bC = 0
	dF = b + 76
	dG = -2147483647
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	r = Fn966(m, aq, dF, dG)
	a = m.M
	Fn924(m, bC)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dH {
		goto aq
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dI
	if dI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aq:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bD
	if r == bD {
		O = e
		P = c
		s = bD
		Q = d
		R = g
		S = dA
		goto b
	}
	gH = m.G23
	if r == gH {
		goto ar
	}
	gI = m.G24
	if r == gI {
		goto ar
	}
	gJ = m.G5
	if r != gJ {
		goto bJ
	}
ar:
	gK = m.G23
	dY = base.B2i32(r == gK)
	goto an
bH:
	a1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < dB {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = dB + 1
bK:
	dC = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < dC {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = dC + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a1
	dD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dD {
		goto as
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dE
	if dE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
as:
	aq = a1
	bC = bB
	dF = b + 72
	dG = 2
	goto bI
bJ:
	dJ = 0
	dK = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if dJ <= dK {
		dY = dK
		goto an
	}
	bR = e
	bS = c
	bT = dJ
	bU = d
	bV = g
	bW = 991
	bX = r
	goto aE
bF:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dO
	gM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[16])))
	B = Fn944(m, gN)
	a = m.M
	if B == 0 {
		bZ = dO
		b0 = c
		b1 = 995
		goto q
	}
	gO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	gP = m.G28
	if gO == gP {
		goto bM
	}
	bG = 0
	dT = b + 76
	ar = B
	dU = -2147483647
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	dV = Fn966(m, ar, dT, dU)
	a = m.M
	Fn924(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dW {
		goto at
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dX
	if dX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
at:
	if dV != 0 {
		bQ = dV
		goto z
	}
	ae = c
	af = 0
	ag = 995
	goto d
bM:
	bE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < dP {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = dP + 1
bO:
	dQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dQ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dQ + 1
bP:
	dR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dR {
		goto au
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dS
	if dS != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	bG = bF
	dT = b + 72
	ar = bE
	dU = 2
	goto bN
k:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	C = e
	D = a4
	T = c
	E = d
	F = g
	goto e
av:
	h = e
	i = c
	j = 0
	k = d
	l = g
	n = 991
	goto a
bC:
	d3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d3 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d3 + 1
bQ:
	gS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gT = m.G28
	if gS == gT {
		goto bR
	}
	a2 = b + 76
	K = e
	a3 = -2147483647
	au = 0
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	d8 = Fn966(m, K, a2, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d8
	Fn924(m, au)
	a = m.M
	d9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d9 {
		bK = d8
		goto bS
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ea
	if ea != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bT:
	gU = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bK = gU
bS:
	if bK != 0 {
		a4 = bK
		goto k
	}
	goto av
bD:
	d2 = m.Env.PySequence_Tuple(m, g)
	a = m.M
	if d2 != 0 {
		L = d2
		goto ap
	}
	goto av
bR:
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d4 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = d4 + 1
bU:
	d5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < d5 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = d5 + 1
bV:
	bI = 2
	bJ = b + 72
	d6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d6 {
		a2 = bJ
		K = as
		a3 = bI
		au = at
		goto H
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = d7
	if d7 != 0 {
		a2 = bJ
		K = as
		a3 = bI
		au = at
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	a2 = bJ
	K = as
	a3 = bI
	au = at
	goto H
bE:
	ec = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ec {
		a4 = av
		goto k
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ed
	if ed != 0 {
		a4 = av
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	a4 = av
	goto k
bd:
	eU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eU {
		goto aw
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eV
	if eV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aw:
	Fn924(m, x)
	a = m.M
	Fn924(m, w)
	a = m.M
	bQ = q
	goto z
be:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto bW
	}
	gY = m.G17
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = m.Env.PyErr_GivenExceptionMatches(m, en, gZ)
	a = m.M
	if g0 == 0 {
		ba = X
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bW:
	eo = Fn959(m, bM)
	a = m.M
	if eo == 0 {
		ba = X
		goto i
	}
	y = eo
	goto ae
bf:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	bN = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ep {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ep + 1
bX:
	eq = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < eq {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = eq + 1
bY:
	er = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < er {
		goto ax
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = es
	if es != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ax:
	az = bN
	et = a5
	eu = 2
	ev = b + 72
	goto bg
bk:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	hc = m.Env.PyDict_SetItem(m, q, a9, Y)
	a = m.M
	if hc == 0 {
		goto bZ
	}
	ba = Y
	goto i
bh:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto b0
	}
	g7 = m.G17
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_GivenExceptionMatches(m, eD, g8)
	a = m.M
	if g9 == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	eE = Fn959(m, bO)
	a = m.M
	if eE == 0 {
		goto E
	}
	z = eE
	goto ag
bi:
	a7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	bP = *(*int32)(unsafe.Add(a, uint32(z)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eF {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = eF + 1
b1:
	eG = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < eG {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = eG + 1
b2:
	eH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eH {
		goto ay
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eI
	if eI != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ay:
	aB = bP
	eJ = a7
	eK = 2
	eL = b + 72
	goto bj
bZ:
	eQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eQ {
		goto az
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eR
	if eR != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	eS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eS {
		w = ax
		x = aw
		goto A
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eT
	if eT != 0 {
		w = ax
		x = aw
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	w = ax
	x = aw
	goto A
}
func Fn2039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, eC, b, eD, a7, a8, bI, a9, eE, eF, D, ax, eG, eH, eI, ay int32
	var bJ, g, j, bK, eJ, eK, E, ba, az, eL, eM, eN, bL, bM, eO, eP int32
	var c, aA, ab, bN, bO, aB, eQ, bb, F, eR, bP, bc, bQ, bd, bR, eS int32
	var L, n, o, bS, bT, eT, eU, p, bU, bV, bW, eV, bX, eW, bY, eX int32
	var eY, q, bZ, b0, eZ, b1, e0, b2, e1, e2, b3, be, e3, e4, e5, e6 int32
	var b4, bf, bg, e, b5, b6, b7, e7, e8, b8, b9, aC, ca, e9, cb, aD int32
	var cc, cd, ac, fa, fb, fc, fd, ce, cf, fe, ff, fg, ad, cg, ae, ch int32
	var bh, bi, ci, cj, h, ck, cl, fh, bj, N, af, fi, fj, cm, cn, d int32
	var f, co, cp, cq, cr, cs, ct, cu, cv, fk, fl, O, P, cw, cx, bk int32
	var bl, cy, cz, aE, G, v, aF, cA, k, cB, cC, cD, cE, ag, fm, bm int32
	var H, fn, cF, bn, cG, bo, cH, fo, Q, bp, R, fp, fq, fr, cI, fs int32
	var ft, S, bq, fu, fv, fw, cJ, aG, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var T, cS, br, fx, cT, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var aH, l, bs, fJ, cU, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU int32
	var aI, r, bt, fV, fW, fX, cV, fY, fZ, cW, cX, cY, cZ, c0, ah, c1 int32
	var c2, c3, c4, bu, f0, f1, ai, c5, c6, c7, aj, c8, c9, ak, bv, bw int32
	var aJ, U, da, db, f2, f3, f4, f5, f6, f7, V, dc, dd, de, df, dg int32
	var f8, dh, di, f9, ga, gb, I, bx, dj, dk, i, dl, aK, dm, dn, w int32
	var do, aL, dp, dq, dr, ds, dt, du, gc, aM, J, x, gd, dv, ge, gf int32
	var gg, gh, gi, by, dw, bz, dx, gj, dy, bA, dz, gk, gl, bB, dA, W int32
	var dB, bC, gm, dC, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, aN int32
	var dD, s, dE, gz, gA, gB, dF, al, dG, dH, bD, gC, gD, am, dI, dJ int32
	var an, dK, dL, t, ao, K, dM, dN, dO, u, gE, gF, dP, dQ, dR, bE int32
	var dS, ap, dT, bF, dU, X, Y, bG, dV, dW, dX, aO, dY, dZ, d0, d1 int32
	var d2, d3, Z, aP, aQ, gG, gH, aR, d4, d5, d6, d7, d8, d9, aa, aq int32
	var ea, aS, eb, ec, ed, ee, ef, eg, eh, ei, aT, aU, aV, aW, aX, ej int32
	var aY, aZ, a0, a1, a2, a3, ek, el, ar, as, at, au, av, a4, em, en int32
	var a5, eo, ep, eq, y, z, A, B, C, er, es, et, eu, ev, ew, ex int32
	var ey, a6, ez, eA, eB, aw int32
	var gI int64
	_, _, _, _, _, _ = eI, eN, fd, fg, gb, gH
	bH = 0
	eC = m.G0
	b = eC - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	eD = m.G1
	gI = *(*int64)(unsafe.Add(a, uint32(eD)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gI
	if l3 == bH {
		goto R
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a7 < 0 {
		goto b
	}
	if a7 == 0 {
		goto R
	}
	switch l2 {
	case 0:
		goto S
	case 1:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = az + 45646
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az + 102944
	eL = m.G15
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = m.Env.PyErr_Format(m, eM, az+102398, b+48)
	a = m.M
b:
	eB = m.G1
	Fn1902(m, eB+45628, 122, eB+1577)
	a = m.M
	aw = 0
g:
	m.G0 = b + 176
	return aw
c:
	if z == 0 {
		goto l
	}
	er = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < er {
		goto l
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = es
	if es != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if C == 0 {
		goto m
	}
	et = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < et {
		goto m
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eu
	if eu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if B == 0 {
		goto n
	}
	ev = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ev {
		goto n
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ew
	if ew != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	if A == 0 {
		goto o
	}
	ex = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ex {
		goto o
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ey
	if ey != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a6 == 0 {
		aw = y
		goto g
	}
	ez = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ez {
		aw = y
		goto g
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eA
	if eA != 0 {
		aw = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	aw = y
	goto g
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if a4 == 0 {
		goto p
	}
	em = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < em {
		goto p
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = en
	if en != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if a5 == 0 {
		goto q
	}
	eo = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eo {
		goto q
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ep
	if ep != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
q:
	eq = m.G1
	Fn1902(m, eq+45628, au, eq+1577)
	a = m.M
	y = 0
	z = ar
	A = as
	B = at
	C = av
	goto c
T:
	ek = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ek {
		ar = aZ
		as = a0
		at = a1
		au = a2
		av = a3
		goto d
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = el
	if el != 0 {
		ar = aZ
		as = a0
		at = a1
		au = a2
		av = a3
		goto d
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	ar = aZ
	as = a0
	at = a1
	au = a2
	av = a3
	goto d
r:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ej == 0 {
		ar = aT
		as = aU
		at = aV
		au = aW
		av = aX
		goto d
	}
	aY = ej
	aZ = aT
	a0 = aU
	a1 = aV
	a2 = aW
	a3 = aX
	goto T
az:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = E
	eO = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[26])))
	c = Fn1891(m, E, eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	if c != 0 {
		goto aA
	}
	aA = 0
	aY = E
	aZ = aA
	a0 = aA
	a1 = aA
	a2 = 127
	a3 = aA
	goto T
aB:
	if D == 0 {
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		goto b
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bM
	if bM != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto b
s:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	bK = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[27])))
	E = Fn1890(m, eK, b+112, 1)
	a = m.M
	if E != 0 {
		goto az
	}
	ba = 0
	aT = ba
	aU = j
	aV = ba
	aW = 127
	aX = ba
	goto r
R:
	if l2 != 1 {
		goto ay
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bJ {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bJ + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	g = ay
	goto s
S:
	a9 = 0
	eE = m.G1
	eF = Fn2040(m, l3, l1+l2<<2, b+112, a9, b+100, l2, a7, eE+45646, a9)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if eF < a9 {
		goto aB
	}
	if l2 != 0 {
		g = D
		goto s
	}
	if D != 0 {
		g = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax + 45646
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax + 102944
	eG = m.G15
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_Format(m, eH, ax+102398, b+80)
	a = m.M
	goto b
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	bI = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < bI {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = bI + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8
	goto S
aA:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
	if ab == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bN {
		goto U
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bO
	if bO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
U:
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bb = eQ
aE:
	F = *(*int32)(unsafe.Add(a, uint32(bb)))
	if F == 0 {
		goto aF
	}
	eR = m.G5
	if F != eR {
		goto aG
	}
aF:
	bP = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if bP != 0 {
		bb = bP
		goto aE
	}
	bc = 0
	L = bc
	n = bc
	o = bc
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bS {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bS + 1
aI:
	bT = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	p = m.Env.PyObject_VectorcallMethod(m, eU, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = p
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bU {
		goto V
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	if bV != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	if p != 0 {
		goto aJ
	}
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bW
	w = bW
h:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = do
	aL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aL == do {
		goto u
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dp {
		goto u
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dq
	if dq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
u:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dr
	if w == dr {
		goto v
	}
	ds = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ds {
		goto v
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dt
	if dt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	du = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	gc = m.G35
	aM = 130
	if du == 0 {
		aq = aM
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(du)+4))
	x = *(*int32)(unsafe.Add(a, uint32(gc)))
	if J == x {
		goto w
	}
	gd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(gd)+84))
	if dv&67108864 == 0 {
		goto aK
	}
	ge = Fn2048(m, J, x)
	a = m.M
	bB = ge
W:
	if bB == 0 {
		aq = aM
		goto i
	}
w:
	dA = m.G1
	Fn1902(m, dA+45628, 130, dA+1577)
	a = m.M
	Fn2043(m, aB, b+172, b+164, b+168)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dB {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dB + 1
aL:
	bC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	gm = m.G11
	if bC != gm {
		goto aM
	}
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dC {
		s = g
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dC + 1
	s = g
X:
	dE = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	gB = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(s)+16))
	al = Fn2044(m, b+112, 3, gB+34, dF<<25>>31+int32(uint32(dF)>>2)&7)
	a = m.M
	if al != 0 {
		goto aN
	}
	t = s
e:
	ao = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	if t == K {
		goto x
	}
	dM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dM {
		goto x
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dN
	if dN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	dO = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	u = *(*int32)(unsafe.Add(a, uint32(dO)))
	gE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(dO))) = gE
	if u == 0 {
		goto aO
	}
	gF = m.G5
	if u != gF {
		goto aP
	}
aO:
	dP = 0
	if u == dP {
		goto y
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dQ {
		goto y
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dR
	if dR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	dU = 0
	X = dU
	Y = dU
	bG = dP
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = X
	Fn2043(m, ao, b+160, b+156, b+152)
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dV {
		goto Y
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dW
	if dW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Y:
	dX = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	aO = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = bG
	if aO == 0 {
		goto z
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dY {
		goto z
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dZ
	if dZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
z:
	if Y == 0 {
		goto A
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < d0 {
		goto A
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d1
	if d1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
A:
	if X == 0 {
		goto B
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d2 {
		goto B
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = d3
	if d3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
B:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aQ == 0 {
		goto Z
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aQ)+20))
	if gG == Z {
		goto Z
	}
	gH = m.Env.PyException_SetTraceback(m, aQ, Z)
	a = m.M
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	*(*int32)(unsafe.Add(a, uint32(ao)+88)) = aQ
	if aR == 0 {
		goto C
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d4 {
		goto C
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = d5
	if d5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
C:
	if aP == 0 {
		goto D
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d6 {
		goto D
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d7
	if d7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
D:
	if Z == 0 {
		goto E
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d8 {
		goto E
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d9
	if d9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
E:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aa
	aq = 132
i:
	ea = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = L
	if aS == 0 {
		goto F
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eb {
		goto F
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ec
	if ec != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
F:
	if n == 0 {
		goto G
	}
	ed = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ed {
		goto G
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ee
	if ee != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	ef = 0
	if o == ef {
		goto H
	}
	eg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eg {
		goto H
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eh
	if eh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	ei = 0
	aT = c
	aU = ef
	aV = ei
	aW = aq
	aX = ei
	goto r
aG:
	bQ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bQ {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bQ + 1
aR:
	bd = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bR {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bR + 1
aS:
	eS = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	L = F
	n = bd
	o = eS
	goto aH
aJ:
	eV = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[32])))
	eW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if bY == 0 {
		goto aT
	}
	eX = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, p, bX)
	a = m.M
	q = eX
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = q
	if q == 0 {
		I = p
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bZ {
		goto aa
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b0
	if b0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	eZ = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[33])))
	e0 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(e0)+64))
	if b2 == 0 {
		goto aV
	}
	e1 = m.G1
	e2 = m.Env.Py_EnterRecursiveCall(m, e1+10679)
	a = m.M
	if e2 != 0 {
		goto I
	}
	b3 = 0
	be = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, q, b1, b3)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if be == b3 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = be
	e = be
aX:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b5 {
		goto ab
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b6
	if b6 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e7 = m.G29
	if b7 == e7 {
		goto aY
	}
	e8 = m.G12
	if b7 != e8 {
		goto aZ
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b8 != 2 {
		ac = b8
		goto ac
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ca {
		cb = b9
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ca + 1
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cb = e9
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cc {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cc + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aD
	bh = aD
	bi = aC
ad:
	ci = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ci {
		goto ae
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cj
	if cj != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	d = bh
	f = bi
J:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = co
	if n == co {
		goto K
	}
	cp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cp {
		goto K
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cq
	if cq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	if L == 0 {
		goto L
	}
	cr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cr {
		goto L
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cs
	if cs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	if o == 0 {
		goto M
	}
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		goto M
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cv + 1
a2:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fl = m.G28
	if fk != fl {
		aE = -2147483647
		G = c
		v = 0
		aF = b + 116
		goto N
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = O
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cw {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cw + 1
a3:
	cx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cx {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cx + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = P
	bk = 2
	bl = b + 112
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cy {
		aE = bk
		G = P
		v = O
		aF = bl
		goto N
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cz
	if cz != 0 {
		aE = bk
		G = P
		v = O
		aF = bl
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aE = bk
	G = P
	v = O
	aF = bl
N:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	cA = 0
	k = Fn1895(m, G, aF, aE, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k
	if v == cA {
		goto O
	}
	cB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cB {
		goto O
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cC
	if cC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cD {
		goto af
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cE
	if cE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if k != 0 {
		goto a5
	}
	ar = c
	as = 0
	at = d
	au = 134
	av = f
	goto d
aT:
	eY = m.Env.PyObject_GetAttr(m, p, bX)
	a = m.M
	q = eY
	goto aU
a:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dl
	aK = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aK == dl {
		w = i
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dm {
		w = i
		goto h
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dn
	if dn != 0 {
		w = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	w = i
	goto h
f:
	bx = 0
	dj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dj {
		i = bx
		goto a
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dk
	if dk != 0 {
		i = bx
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	i = bx
	goto a
aV:
	bf = 0
	bg = m.Env.PyObject_Call(m, q, b1, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bg
	if bg == bf {
		i = bf
		goto a
	}
	e = bg
	goto aX
I:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b4
	i = b4
	goto a
aW:
	e3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e3 != 0 {
		goto I
	}
	e4 = m.G1
	e5 = m.G16
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	m.Env.PyErr_SetString(m, e6, e4+42561)
	a = m.M
	goto I
ag:
	de = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < de {
		goto ah
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = df
	if df != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ah:
	dg = 0
	f8 = Fn2047(m)
	a = m.M
	if f8 != 0 {
		i = dg
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dd
	dh = m.G1
	if N != 0 {
		goto a6
	}
	di = 21592
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dh + di
	f9 = m.G35
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = m.Env.PyErr_Format(m, ga, dh+44210, b+32)
	a = m.M
	i = dg
	goto a
aZ:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h == 0 {
		I = e
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ck {
		goto ai
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cl
	if cl != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ai:
	fh = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(fh)+112))
	N = m.T0[bj].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = N
	if N != 0 {
		goto a8
	}
	dd = 0
	goto ag
a9:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ad
	cg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cg {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cg + 1
ba:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ae
	ch = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ch {
		bh = ae
		bi = ad
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ch + 1
	bh = ae
	bi = ad
	goto ad
ac:
	if ac < 3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	fa = m.G1
	fb = m.G35
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_Format(m, fc, fa+102482, b)
	a = m.M
	I = e
	goto f
aY:
	cd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cd == 2 {
		goto a9
	}
	ac = cd
	goto ac
bb:
	if ac < 0 {
		I = e
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	ce = m.G1
	if ac == 1 {
		goto bc
	}
	cf = 21592
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ce + cf
	fe = m.G35
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = m.Env.PyErr_Format(m, ff, ce+44210, b+16)
	a = m.M
	I = e
	goto f
bc:
	cf = 102944
	goto bd
a8:
	af = m.T0[bj].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = af
	if af == 0 {
		dd = 1
		goto ag
	}
	fi = m.T0[bj].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	fj = Fn2041(m, fi)
	a = m.M
	if fj < 0 {
		i = h
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cm {
		d = af
		f = N
		goto J
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cn
	if cn != 0 {
		d = af
		f = N
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = af
	f = N
	goto J
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	bm = fm
be:
	H = *(*int32)(unsafe.Add(a, uint32(bm)))
	if H == 0 {
		goto bf
	}
	fn = m.G5
	if H != fn {
		goto bg
	}
bf:
	cF = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if cF != 0 {
		bm = cF
		goto be
	}
	bn = 0
	Q = bn
	bp = bn
	R = bn
bh:
	fp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(fp)+87)))
	if fq&16 == 0 {
		goto aj
	}
	fr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(fr)+72))
	if cI == 0 {
		goto aj
	}
	fs = m.T0[cI].(func(*base.Module, int32, int32) int32)(m, k, d)
	a = m.M
	S = fs
bi:
	if S != 0 {
		goto bj
	}
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bq
	fu = m.G4
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = Fn2042(m, ag, fv)
	a = m.M
	if fw != 0 {
		goto bk
	}
	dc = 136
bl:
	Fn2046(m, ag, Q, bp, R)
	a = m.M
	aT = c
	aU = k
	aV = d
	aW = dc
	aX = f
	goto r
bg:
	cG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cG {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cG + 1
bm:
	bo = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cH {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cH + 1
bn:
	fo = m.Env.PyException_GetTraceback(m, H)
	a = m.M
	Q = bo
	bp = H
	R = fo
	goto bh
aj:
	ft = m.Env.PyObject_GetAttr(m, k, d)
	a = m.M
	S = ft
	goto bi
bk:
	cR = m.G1
	Fn1902(m, cR+45628, 136, cR+1577)
	a = m.M
	Fn2043(m, ag, b+168, b+172, b+164)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cS {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = cS + 1
bo:
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fx = m.G11
	if br != fx {
		goto bp
	}
	cT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cT {
		l = f
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cT + 1
	l = f
ak:
	bs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fJ = m.G11
	if bs != fJ {
		goto bq
	}
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cU {
		r = d
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cU + 1
	r = d
al:
	bt = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fX
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	cV = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = r
	fY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cX = 25
	cY = 31
	cZ = 2
	c0 = 7
	ah = Fn2044(m, b+112, 5, fY+fZ+40, cW<<(uint(cX)%32)>>(uint(cY)%32)+int32(uint32(cW)>>(uint(cZ)%32))&c0|(cV<<(uint(cX)%32)>>(uint(cY)%32)+int32(uint32(cV)>>(uint(cZ)%32))&c0))
	a = m.M
	if ah == 0 {
		bv = l
		bw = r
		goto am
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c1 {
		goto an
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c2
	if c2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
an:
	c3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c3 {
		goto ao
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c4
	if c4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ao:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	f0 = m.G3
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	ai = Fn1895(m, f1, b+108, -2147483647, bu)
	a = m.M
	c5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c5 {
		goto ap
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = c6
	if c6 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ap:
	c7 = 0
	if ai == c7 {
		bv = bu
		bw = c7
		goto am
	}
	aj = 0
	Fn1938(m, ai, aj, aj, T)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c8 {
		ak = aj
		goto j
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c9
	if c9 != 0 {
		ak = aj
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	ak = aj
j:
	bv = ak
	bw = 0
am:
	aJ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = U
	Fn1872(m, bv)
	a = m.M
	Fn1872(m, bw)
	a = m.M
	Fn2045(m, aJ, b+152, b+156, b+160)
	a = m.M
	Fn2043(m, aJ, b+140, b+144, b+148)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < da {
		goto aq
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = db
	if db != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aq:
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn2046(m, aJ, f2, f3, f4)
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn1928(m, aJ, f5, f6, f7)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = V
	dc = 138
	goto bl
bj:
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = bp
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cK
	if aG == cK {
		goto P
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cL {
		goto P
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cM
	if cM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
P:
	if Q == 0 {
		goto Q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cN {
		goto Q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cO
	if cO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Q:
	if R == 0 {
		y = S
		z = c
		A = k
		B = d
		C = f
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cP {
		y = S
		z = c
		A = k
		B = d
		C = f
		goto c
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cQ
	if cQ != 0 {
		y = S
		z = c
		A = k
		B = d
		C = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	y = S
	z = c
	A = k
	B = d
	C = f
	goto c
bp:
	fy = m.G25
	if br != fy {
		goto br
	}
	fz = m.G25
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+44))
	fB = m.T0[fA].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	aH = fB
ar:
	if aH != 0 {
		l = aH
		goto ak
	}
	ak = 0
	goto j
br:
	fC = m.G22
	if br == fC {
		fD = m.G22
		fE = *(*int32)(unsafe.Add(a, uint32(fD)+44))
		fF = m.T0[fE].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		aH = fF
		goto ar
	}
	fG = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[37])))
	fI = m.Env.PyObject_Format(m, f, fH)
	a = m.M
	aH = fI
	goto ar
bq:
	fK = m.G25
	if bs != fK {
		goto bs
	}
	fL = m.G25
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+44))
	fN = m.T0[fM].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	aI = fN
as:
	if aI == 0 {
		ak = l
		goto j
	}
	r = aI
	goto al
bs:
	fO = m.G22
	if bs == fO {
		fP = m.G22
		fQ = *(*int32)(unsafe.Add(a, uint32(fP)+44))
		fR = m.T0[fQ].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		aI = fR
		goto as
	}
	fS = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[37])))
	fU = m.Env.PyObject_Format(m, d, fT)
	a = m.M
	aI = fU
	goto as
a6:
	di = 102944
	goto a7
aK:
	gf = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+84))
	if -1 < gg {
		goto k
	}
	if -1 < dv {
		goto k
	}
	gh = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if gh&1073741824 == 0 {
		goto k
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if gi&64 == 0 {
		goto k
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)+172))
	if by == 0 {
		goto bt
	}
	dw = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if dw < 1 {
		aq = aM
		goto i
	}
	bz = by + 16
	dx = dw
bu:
	gj = *(*int32)(unsafe.Add(a, uint32(bz)))
	if gj == x {
		goto w
	}
	dy = dx + -1
	if dy == 0 {
		aq = aM
		goto i
	}
	bz = bz + 4
	dx = dy
	goto bu
k:
	gl = m.Env.PyErr_GivenExceptionMatches(m, J, x)
	a = m.M
	bB = gl
	goto W
bt:
	bA = J
bv:
	if bA == 0 {
		goto bw
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if dz != x {
		bA = dz
		goto bv
	}
	goto w
bw:
	gk = m.G20
	bB = base.B2i32(x == gk)
	goto W
aM:
	gn = m.G25
	if bC != gn {
		goto bx
	}
	gp = m.G25
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+44))
	gr = m.T0[gq].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	aN = gr
at:
	dD = 0
	if aN == dD {
		t = dD
		goto e
	}
	s = aN
	goto X
bx:
	gs = m.G22
	if bC == gs {
		gt = m.G22
		gu = *(*int32)(unsafe.Add(a, uint32(gt)+44))
		gv = m.T0[gu].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		aN = gv
		goto at
	}
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[37])))
	gy = m.Env.PyObject_Format(m, g, gx)
	a = m.M
	aN = gy
	goto at
aN:
	dG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dG {
		goto au
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dH
	if dH != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
au:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	gC = m.G3
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	am = Fn1895(m, gD, b+108, -2147483647, bD)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dI {
		goto av
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dJ
	if dJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
av:
	if am == 0 {
		t = bD
		goto e
	}
	an = 0
	Fn1938(m, am, an, an, W)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dK {
		t = an
		goto e
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dL
	if dL != 0 {
		t = an
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	t = an
	goto e
aP:
	bE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dS {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dS + 1
by:
	ap = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if ap != 0 {
		goto bz
	}
	bF = 0
aw:
	X = bF
	Y = bE
	bG = u
	goto aQ
bz:
	dT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dT {
		bF = ap
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dT + 1
	bF = ap
	goto aw
}
func Fn2125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f0, b, bF, f1, bG, bH, cA, bI, cB, bJ, cC, bK, cD, bL, f2, f3 int32
	var cE, f4, cF, f5, cG, ak, f6, bM, f7, bN, f8, aM, cH, bO, bP, cI int32
	var bQ, cJ, bR, cK, f9, cL, ga, cM, al, gb, cN, cO, gc, gd, ge, p int32
	var R, K, cP, e, cQ, cR, gf, gg, c, cS, cT, cU, cV, cW, gh, gi int32
	var d, cX, cY, cZ, c0, gj, c1, gk, c2, gl, c3, gm, gn, A, c4, c5 int32
	var gp, gq, gr, gs, c6, c7, c8, c9, da, gt, db, dc, gu, gv, B, dd int32
	var de, gw, gx, gy, gz, df, dg, dh, di, dj, gA, gB, gC, dk, gD, dl int32
	var gE, dm, dn, D, aN, g, do, gF, gG, dp, dq, dr, aO, gH, ds, u int32
	var af, aP, h, dt, du, dv, dw, dx, gI, gJ, dy, dz, dA, aQ, gK, dB int32
	var q, bS, aR, E, F, gL, gM, dC, gN, bT, dD, bU, dE, bV, dF, bW int32
	var dG, dH, gO, gP, gQ, dI, dJ, aS, ag, dK, dL, dM, dN, v, aT, dO int32
	var dP, dQ, gR, bX, dR, gS, gT, r, aU, bY, G, H, gU, gV, dS, gW int32
	var bZ, dT, b0, dU, b1, dV, b2, dW, dX, gX, gY, gZ, dY, dZ, am, i int32
	var d0, g0, g1, d1, d2, d3, aV, g2, d4, s, b3, aW, I, J, g3, g4 int32
	var d5, g5, b4, d6, b5, d7, b6, d8, b7, d9, ea, g6, g7, g8, eb, ec int32
	var aX, aY, ed, ee, ef, eg, w, aZ, eh, ei, ej, g9, b8, ek, ha, hb int32
	var x, a0, el, em, b9, en, hc, ca, eo, hd, he, ep, eq, f, C, er int32
	var a1, cb, es, et, hf, eu, a2, an, cc, L, ev, hg, y, ew, ex, ey int32
	var ez, eA, hh, hi, S, eB, eC, cd, ce, eD, hj, hk, ah, eE, eF, hl int32
	var T, eG, hm, hn, ai, eH, eI, eJ, eK, eL, eM, eN, eO, cf, eP, eQ int32
	var eR, eS, eT, ho, eU, hp, eV, hq, hr, eW, cg, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, ch, ci int32
	var fg, fh, j, k, l, n, o, a3, a4, a5, a6, t, a7, aj, a8, a9 int32
	var ba, bb, bc, bd, be, bf, fi, fj, cj, ck, cl, cm, cn, co, cp, cq int32
	var cr, bg, bh, bi, bj, bk, bl, bm, bn, bo, fk, fl, ao, ap, aq, ar int32
	var as, U, bp, at, au, V, W, fm, fn, fo, fp, fq, fr, fs, cs, av int32
	var aw, ax, ay, az, aA, aB, aC, ft, fu, X, Y, Z, aa, ab, ac, ad int32
	var fv, fw, fx, fy, fz, fA, fB, fC, fD, N, O, P, Q, hs, aD, ct int32
	var cu, cv, fE, cw, cx, bq, cy, ht, br, aE, aF, bs, aG, fF, aH, aI int32
	var aJ, bt, bu, bv, fG, fH, z, ae, bw, fI, fJ, bx, fK, fL, by, fM int32
	var fN, bz, fO, fP, cz, bA, hu, hv, hw, bB, fQ, fR, bC, fS, fT, bD int32
	var fU, fV, bE, fW, fX, fY, aK, aL int32
	var fZ, hx, hy int64
	_, _, _ = gb, ge, hw
	f0 = m.G0
	b = f0 - 112
	m.G0 = b
	fZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fZ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fZ
	bF = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f1
	hx = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hy
	if l3 == 0 {
		goto O
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bG < 0 {
		goto n
	}
	if bG == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto S
	case 4:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 60403
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 21592
	gb = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto aL
	}
	cN = al + 4913
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	if l2 < 3 {
		goto aN
	}
	cO = 4
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cO
	gc = m.G15
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, al+102398, b)
	a = m.M
e:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bC == 0 {
		goto o
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fS {
		goto o
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fT
	if fT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
o:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bD == 0 {
		goto p
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fU {
		goto p
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fV
	if fV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
p:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bE == 0 {
		goto q
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fW {
		goto q
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = fX
	if fX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
q:
	fY = m.G1
	Fn1902(m, fY+60374, 562, fY+1577)
	a = m.M
	aK = b
	aL = 0
f:
	m.G0 = aK + 112
	return aL
n:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bB == 0 {
		goto e
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fQ {
		goto e
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fR
	if fR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bA + 60403
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bA + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bA + 21592
	hu = m.G15
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, bA+102398, b+32)
	a = m.M
	goto n
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cP {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cP + 1
aP:
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cQ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cQ + 1
aQ:
	cR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cR {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cR + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	gf = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = m.Env.PyObject_VectorcallMethod(m, gg, b+64, int32(-2147483646), int32(0))
	a = m.M
	cS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cS {
		goto T
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cT
	if cT != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	if c != 0 {
		goto aS
	}
	ct = 578
	cu = R
	cv = K
U:
	fE = m.G1
	Fn1902(m, fE+60374, ct, fE+1577)
	a = m.M
	cw = cu
	cx = b
	bq = cv
	cy = 0
aT:
	if bq == 0 {
		aH = cw
		aI = cx
		aJ = cy
		goto s
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = ht
	aE = cw
	aF = cx
	bs = bq
	aG = cy
V:
	if 1073741823 < br {
		aH = aE
		aI = aF
		aJ = aG
		goto s
	}
	fF = br + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fF
	if fF != 0 {
		aH = aE
		aI = aF
		aJ = aG
		goto s
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	aH = aE
	aI = aF
	aJ = aG
s:
	if aH == 0 {
		z = aI
		ae = aJ
		goto t
	}
	bt = aH
	bu = aI
	bv = aJ
aU:
	fG = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fG {
		z = bu
		ae = bv
		goto t
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fH
	if fH != 0 {
		z = bu
		ae = bv
		goto t
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	z = bu
	ae = bv
t:
	bw = *(*int32)(unsafe.Add(a, uint32(z)+96))
	if bw == 0 {
		goto u
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fI {
		goto u
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fJ
	if fJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
u:
	bx = *(*int32)(unsafe.Add(a, uint32(z)+100))
	if bx == 0 {
		goto v
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fK {
		goto v
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fL
	if fL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
v:
	by = *(*int32)(unsafe.Add(a, uint32(z)+104))
	if by == 0 {
		goto w
	}
	fM = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fM {
		goto w
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fN
	if fN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
w:
	bz = *(*int32)(unsafe.Add(a, uint32(z)+108))
	if bz == 0 {
		aK = z
		aL = ae
		goto f
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fO {
		aK = z
		aL = ae
		goto f
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fP
	if fP != 0 {
		aK = z
		aL = ae
		goto f
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	aK = z
	aL = ae
	goto f
O:
	switch l2 + -3 {
	case 0:
		bO = 0
		goto W
	case 1:
		goto aV
	default:
		goto aK
	}
P:
	bL = 0
	f2 = m.G1
	f3 = Fn2040(m, l3, l1+l2<<2, b+64, bL, b+96, l2, bG, f2+60403, bL)
	a = m.M
	if f3 < bL {
		goto n
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cE != 0 {
		ak = cE
		goto aW
	}
	f4 = m.G24
	cF = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < cF {
		goto aX
	}
	f5 = m.G24
	*(*int32)(unsafe.Add(a, uint32(f5))) = cF + 1
aX:
	cG = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cG
	ak = cG
aW:
	if 2 < uint32(l2) {
		p = ak
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if f6 != 0 {
		goto aY
	}
	cz = l2
	goto r
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cD {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cD + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bK
	goto P
R:
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < cC {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cC + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	goto Q
S:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cB {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cB + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	goto R
aJ:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cA {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cA + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bH
	goto S
aY:
	bM = l2 + 1
	if bM == 3 {
		p = ak
		goto c
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(b+96+bM<<2)))
	if f7 == 0 {
		cz = bM
		goto r
	}
	bN = l2 + 2
	if bN == 3 {
		p = ak
		goto c
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(b+96+bN<<2)))
	if f8 == 0 {
		cz = bN
		goto r
	}
	p = ak
	goto c
W:
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cI {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cI + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < cJ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = cJ + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cK {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cK + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bR
	if bO != 0 {
		p = bO
		goto c
	}
	f9 = m.G24
	cL = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < cL {
		goto a6
	}
	ga = m.G24
	*(*int32)(unsafe.Add(a, uint32(ga))) = cL + 1
a6:
	cM = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cM
	p = cM
	goto c
aV:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cH {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cH + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	bO = aM
	goto W
aL:
	cN = al + 5666
	goto aM
aN:
	cO = 3
	goto aO
aS:
	cU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cU {
		goto X
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cV
	if cV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	cW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cW {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cW + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	gh = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	d = m.Env.PyObject_VectorcallMethod(m, gi, b+64, int32(-2147483646), int32(0))
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cX {
		goto Y
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cY
	if cY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Y:
	if d == 0 {
		ct = 579
		cu = c
		cv = K
		goto U
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cZ {
		goto Z
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c0
	if c0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Z:
	gj = m.G5
	if c != gj {
		goto a9
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	gk = m.G5
	if c1 <= 1073741823 {
		goto ba
	}
	bt = gk
	bu = b
	bv = d
	goto aU
a9:
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c3 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c3 + 1
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	A = m.Env.PyObject_VectorcallMethod(m, gn, b+64, int32(-2147483646), int32(0))
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < c4 {
		goto aa
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = c5
	if c5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aa:
	if A != 0 {
		goto bc
	}
	aD = 582
g:
	ct = aD
	cu = c
	cv = d
	goto U
ba:
	c2 = c1 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = c2
	gl = m.G5
	br = c2
	aE = gl
	aF = b
	bs = d
	aG = d
	goto V
bc:
	gp = m.G23
	if A == gp {
		goto ab
	}
	gq = m.G24
	if A == gq {
		goto ab
	}
	gr = m.G5
	if A != gr {
		goto bd
	}
ab:
	gs = m.G23
	c8 = base.B2i32(A == gs)
be:
	c9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < c9 {
		goto ac
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = da
	if da != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ac:
	if c8 != 0 {
		goto bf
	}
	gt = m.G5
	if d != gt {
		goto bg
	}
bf:
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < db {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = db + 1
bh:
	hs = *(*int32)(unsafe.Add(a, uint32(d)))
	br = hs
	aE = c
	aF = b
	bs = d
	aG = c
	goto V
b:
	cw = N
	cx = O
	bq = P
	cy = Q
	goto aT
ad:
	if fB == 0 {
		goto bi
	}
	fC = *(*int32)(unsafe.Add(a, uint32(d)))
	if fC <= 1073741823 {
		goto bj
	}
	N = c
	O = b
	P = d
	Q = d
	goto b
h:
	if X == 0 {
		goto x
	}
	fv = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fv {
		goto x
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fw
	if fw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	if aa == 0 {
		goto y
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fx {
		goto y
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fy
	if fy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
y:
	if ad == 0 {
		N = Y
		O = Z
		P = ab
		Q = ac
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fz {
		N = Y
		O = Z
		P = ab
		Q = ac
		goto b
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fA
	if fA != 0 {
		N = Y
		O = Z
		P = ab
		Q = ac
		goto b
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	N = Y
	O = Z
	P = ab
	Q = ac
	goto b
z:
	ft = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ft {
		X = av
		Y = aw
		Z = ax
		aa = ay
		ab = az
		ac = aA
		ad = aB
		goto h
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fu
	if fu != 0 {
		X = av
		Y = aw
		Z = ax
		aa = ay
		ab = az
		ac = aA
		ad = aB
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	X = av
	Y = aw
	Z = ax
	aa = ay
	ab = az
	ac = aA
	ad = aB
	goto h
i:
	if U == 0 {
		goto A
	}
	fm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fm {
		goto A
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fn
	if fn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
A:
	if W == 0 {
		goto B
	}
	fo = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fo {
		goto B
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fp
	if fp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	if V == 0 {
		goto C
	}
	fq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fq {
		goto C
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fr
	if fr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
C:
	fs = m.G1
	Fn1902(m, fs+60374, bp, fs+1577)
	a = m.M
	cs = 0
	if au == cs {
		X = ao
		Y = ap
		Z = aq
		aa = ar
		ab = as
		ac = cs
		ad = at
		goto h
	}
	av = ao
	aw = ap
	ax = aq
	ay = ar
	az = as
	aA = cs
	aB = at
	aC = au
	goto z
ae:
	fk = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fk {
		ao = bg
		ap = c
		aq = b
		ar = bh
		as = d
		U = bi
		bp = bj
		at = bl
		au = bm
		V = bn
		W = bo
		goto i
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fl
	if fl != 0 {
		ao = bg
		ap = c
		aq = b
		ar = bh
		as = d
		U = bi
		bp = bj
		at = bl
		au = bm
		V = bn
		W = bo
		goto i
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	ao = bg
	ap = c
	aq = b
	ar = bh
	as = d
	U = bi
	bp = bj
	at = bl
	au = bm
	V = bn
	W = bo
	goto i
af:
	if cn == 0 {
		ao = cj
		ap = c
		aq = b
		ar = ck
		as = d
		U = cl
		bp = cm
		at = co
		au = cp
		V = cq
		W = cr
		goto i
	}
	bg = cj
	bh = ck
	bi = cl
	bj = cm
	bk = cn
	bl = co
	bm = cp
	bn = cq
	bo = cr
	goto ae
j:
	fi = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fi {
		goto ag
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fj
	if fj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ag:
	cj = a8
	ck = a7
	cl = a9
	cm = ba
	cn = bb
	co = bd
	cp = be
	cq = bc
	cr = bf
	goto af
D:
	t = 0
	if a3 == t {
		cj = t
		ck = t
		cl = a4
		cm = a5
		cn = a6
		co = t
		cp = t
		cq = t
		cr = t
		goto af
	}
	a7 = t
	aj = a3
	a8 = t
	a9 = a4
	ba = a5
	bb = a6
	bc = t
	bd = t
	be = t
	bf = t
	goto j
bd:
	c6 = 0
	c7 = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if c6 <= c7 {
		c8 = c7
		goto be
	}
	a3 = A
	a4 = c6
	a5 = 582
	a6 = 0
	goto D
bg:
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dc {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = dc + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	B = m.Env.PyObject_VectorcallMethod(m, gv, b+64, int32(-2147483646), int32(0))
	a = m.M
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dd {
		goto ah
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	if de != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	if B == 0 {
		aD = 584
		goto g
	}
	gw = m.G23
	if B == gw {
		goto ai
	}
	gx = m.G24
	if B == gx {
		goto ai
	}
	gy = m.G5
	if B != gy {
		goto bl
	}
ai:
	gz = m.G23
	dh = base.B2i32(B == gz)
bm:
	di = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < di {
		goto aj
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dj
	if dj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aj:
	gA = m.G5
	gB = m.G24
	gC = m.G23
	dk = base.B2i32(p == gC) | (base.B2i32(p == gB) | base.B2i32(p == gA))
	if dh == 0 {
		goto bn
	}
	if dk == 0 {
		goto bo
	}
	gD = m.G23
	fB = base.B2i32(p == gD)
	goto ad
bl:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if df <= dg {
		dh = dg
		goto bm
	}
	a3 = B
	a4 = df
	a5 = 584
	a6 = 0
	goto D
bn:
	if dk == 0 {
		goto bp
	}
	gE = m.G23
	dn = base.B2i32(p == gE)
bq:
	if dn == 0 {
		goto br
	}
	D = 589
	aN = 0
	g = m.Env.PyList_New(m, aN)
	a = m.M
	if g != 0 {
		goto bs
	}
	dt = aN
	du = 0
	dv = D
bt:
	dw = 0
	j = dt
	k = dw
	l = du
	n = dv
	o = dw
a:
	Fn1872(m, j)
	a = m.M
	a3 = k
	a4 = l
	a5 = n
	a6 = o
	goto D
bo:
	dl = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= dl {
		fB = dl
		goto ad
	}
	aD = 585
	goto g
bp:
	dm = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= dm {
		dn = dm
		goto bq
	}
	aD = 588
	goto g
ak:
	fh = 0
	j = fg
	k = g
	l = fh
	n = D
	o = fh
	goto a
E:
	j = ch
	k = g
	l = 0
	n = D
	o = ci
	goto a
al:
	ff = 0
	a7 = e7
	aj = e8
	a8 = e9
	a9 = fa
	ba = fb
	bb = fc
	bc = ff
	bd = fd
	be = fe
	bf = ff
	goto j
am:
	e7 = e0
	e8 = e1
	e9 = e2
	fa = 0
	fb = e3
	fc = e4
	fd = e5
	fe = e6
	goto al
d:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C != 0 {
		goto bu
	}
	er = m.G1
	Fn1902(m, er+60374, 593, er+1577)
	a = m.M
	a1 = 0
	av = a1
	aw = c
	ax = b
	ay = a1
	az = d
	aA = a1
	aB = a1
	aC = f
	goto z
an:
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
	f = eq
	goto d
F:
	G = 0
	H = bY
G:
	if aU != 0 {
		goto bv
	}
	gU = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gV = m.G12
	dS = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if gU != gV {
		goto bw
	}
	if dS <= H {
		goto k
	}
	gW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(gW+H<<2)))
	dT = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if dT < 1073741824 {
		b1 = bZ
		dV = dT
		goto ao
	}
	b2 = bZ
ap:
	x = b2
	a0 = H + 1
bx:
	if G == 0 {
		goto H
	}
	el = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < el {
		goto H
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = em
	if em != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	b9 = 0
	en = m.Env.PySequence_Contains(m, c, x)
	a = m.M
	if b9 <= en {
		goto by
	}
	j = x
	k = g
	l = b9
	n = D
	o = r
	goto a
bz:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gI = m.G12
	if dx == gI {
		goto bA
	}
	gJ = m.G29
	if dx != gJ {
		goto bB
	}
bA:
	dy = 0
	dz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dz {
		q = c
		bS = dy
		aR = dy
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dz + 1
	dA = 0
	q = c
	bS = dA
	aR = dA
aq:
	E = 0
	F = bS
I:
	if aR != 0 {
		goto bC
	}
	gL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gM = m.G12
	dC = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if gL != gM {
		goto bD
	}
	if dC <= F {
		goto l
	}
	gN = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(gN+F<<2)))
	dD = *(*int32)(unsafe.Add(a, uint32(bT)))
	if dD < 1073741824 {
		bV = bT
		dF = dD
		goto ar
	}
	bW = bT
as:
	v = bW
	aT = F + 1
bE:
	if E == 0 {
		goto J
	}
	dO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dO {
		goto J
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dP
	if dP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	dQ = m.Env.PySequence_Contains(m, d, v)
	a = m.M
	if 0 <= dQ {
		goto bF
	}
	j = v
	k = q
	l = u
	n = af
	o = h
	goto a
br:
	u = m.Env.PySequence_List(m, d)
	a = m.M
	if u != 0 {
		goto bG
	}
	aD = 591
	goto g
bs:
	do = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gF = m.G12
	if do == gF {
		goto bH
	}
	gG = m.G29
	if do != gG {
		goto bI
	}
bH:
	dp = 0
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dq {
		r = d
		aU = dp
		bY = dp
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dq + 1
	dr = 0
	r = d
	aU = dr
	bY = dr
	goto F
bI:
	aO = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aO == 0 {
		fg = aN
		goto ak
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(gH)+112))
	if ds != 0 {
		r = aO
		aU = ds
		bY = -1
		goto F
	}
	ch = aN
	ci = aO
	goto E
bG:
	af = 591
	aP = 0
	h = m.Env.PyList_New(m, aP)
	a = m.M
	if h != 0 {
		goto bz
	}
	dt = aP
	du = u
	dv = af
	goto bt
bB:
	aQ = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aQ == 0 {
		j = aP
		k = 0
		l = u
		n = af
		o = h
		goto a
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(gK)+112))
	if dB == 0 {
		j = aP
		k = aQ
		l = u
		n = af
		o = h
		goto a
	}
	q = aQ
	bS = -1
	aR = dB
	goto aq
bJ:
	j = v
	k = q
	l = u
	n = af
	o = h
	goto a
l:
	dI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dI {
		goto at
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dJ
	if dJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
at:
	Fn1872(m, E)
	a = m.M
	aS = m.Env.PyNumber_Add(m, u, h)
	a = m.M
	if aS != 0 {
		goto bK
	}
	ag = 0
	bg = ag
	bh = ag
	bi = u
	bj = 591
	bk = h
	bl = ag
	bm = ag
	bn = ag
	bo = ag
	goto ae
bC:
	dG = m.T0[aR].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if dG != 0 {
		v = dG
		aT = F
		goto bE
	}
	dH = m.Env.PyErr_Occurred(m)
	a = m.M
	if dH == 0 {
		goto l
	}
	gO = m.G30
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = Fn1927(m, dH, gP)
	a = m.M
	if gQ == 0 {
		j = E
		k = q
		l = u
		n = af
		o = h
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
ar:
	*(*int32)(unsafe.Add(a, uint32(bV))) = dF + 1
	bW = bV
	goto as
bD:
	if dC <= F {
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(q+16+F<<2)))
	dE = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dE {
		bW = bU
		goto as
	}
	bV = bU
	dF = dE
	goto ar
bK:
	dK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dK {
		goto au
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dL
	if dL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
au:
	dM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dM {
		f = aS
		goto d
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dN
	if dN != 0 {
		f = aS
		goto d
	}
	ep = h
	eq = aS
	goto an
bF:
	if dQ != 0 {
		E = v
		F = aT
		goto I
	}
	gR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gR <= bX {
		goto bL
	}
	dR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dR {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = dR + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bX + 1
	gS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(gS+bX<<2))) = v
	E = v
	F = aT
	goto I
bL:
	gT = m.Env.PyList_Append(m, h, v)
	a = m.M
	if gT == 0 {
		E = v
		F = aT
		goto I
	}
	goto bJ
bN:
	j = x
	k = g
	l = b9
	n = D
	o = r
	goto a
k:
	dY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dY {
		goto av
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dZ
	if dZ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
av:
	Fn1872(m, G)
	a = m.M
	am = 0
	i = m.Env.PyList_New(m, am)
	a = m.M
	if i == am {
		fg = am
		goto ak
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g0 = m.G12
	if d0 == g0 {
		goto bO
	}
	g1 = m.G29
	if d0 != g1 {
		goto bP
	}
bO:
	d1 = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d2 {
		s = c
		b3 = d1
		aW = d1
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d2 + 1
	d3 = 0
	s = c
	b3 = d3
	aW = d3
aw:
	I = 0
	J = b3
K:
	if aW != 0 {
		goto bQ
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	g4 = m.G12
	d5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if g3 != g4 {
		goto bR
	}
	if d5 <= J {
		goto m
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(g5+J<<2)))
	d6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if d6 < 1073741824 {
		b6 = b4
		d8 = d6
		goto ax
	}
	b7 = b4
ay:
	w = b7
	aZ = J + 1
bS:
	if I == 0 {
		goto L
	}
	eh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eh {
		goto L
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ei
	if ei != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
L:
	ej = m.Env.PySequence_Contains(m, d, w)
	a = m.M
	if 0 <= ej {
		goto bT
	}
	j = w
	k = g
	l = s
	n = D
	o = i
	goto a
bv:
	dW = m.T0[aU].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if dW != 0 {
		x = dW
		a0 = H
		goto bx
	}
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto k
	}
	gX = m.G30
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = Fn1927(m, dX, gY)
	a = m.M
	if gZ == 0 {
		ch = G
		ci = r
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
ao:
	*(*int32)(unsafe.Add(a, uint32(b1))) = dV + 1
	b2 = b1
	goto ap
bw:
	if dS <= H {
		goto k
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(r+16+H<<2)))
	dU = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dU {
		b2 = b0
		goto ap
	}
	b1 = b0
	dV = dU
	goto ao
bP:
	aV = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if aV == 0 {
		ch = am
		ci = i
		goto E
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(g2)+112))
	if d4 == 0 {
		j = am
		k = g
		l = aV
		n = D
		o = i
		goto a
	}
	s = aV
	b3 = -1
	aW = d4
	goto aw
bU:
	j = w
	k = g
	l = s
	n = D
	o = i
	goto a
m:
	eb = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eb {
		goto az
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ec
	if ec != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	Fn1872(m, I)
	a = m.M
	aX = m.Env.PyNumber_Add(m, g, i)
	a = m.M
	if aX != 0 {
		goto bV
	}
	aY = 0
	e0 = aY
	e1 = g
	e2 = aY
	e3 = 589
	e4 = i
	e5 = aY
	e6 = aY
	goto am
bQ:
	d9 = m.T0[aW].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if d9 != 0 {
		w = d9
		aZ = J
		goto bS
	}
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea == 0 {
		goto m
	}
	g6 = m.G30
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = Fn1927(m, ea, g7)
	a = m.M
	if g8 == 0 {
		j = I
		k = g
		l = s
		n = D
		o = i
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
ax:
	*(*int32)(unsafe.Add(a, uint32(b6))) = d8 + 1
	b7 = b6
	goto ay
bR:
	if d5 <= J {
		goto m
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(s+16+J<<2)))
	d7 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < d7 {
		b7 = b5
		goto ay
	}
	b6 = b5
	d8 = d7
	goto ax
bV:
	ed = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ed {
		goto aA
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ee
	if ee != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aA:
	ef = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ef {
		f = aX
		goto d
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eg
	if eg == 0 {
		ep = i
		eq = aX
		goto an
	}
	f = aX
	goto d
bT:
	if ej != 1 {
		I = w
		J = aZ
		goto K
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if g9 <= b8 {
		goto bW
	}
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ek {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ek + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b8 + 1
	ha = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(ha+b8<<2))) = w
	I = w
	J = aZ
	goto K
bW:
	hb = m.Env.PyList_Append(m, i, w)
	a = m.M
	if hb == 0 {
		I = w
		J = aZ
		goto K
	}
	goto bU
by:
	if en != 1 {
		G = x
		H = a0
		goto G
	}
	hc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hc <= ca {
		goto bY
	}
	eo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eo {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = eo + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ca + 1
	hd = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(hd+ca<<2))) = x
	G = x
	H = a0
	goto G
bY:
	he = m.Env.PyList_Append(m, g, x)
	a = m.M
	if he == 0 {
		G = x
		H = a0
		goto G
	}
	goto bN
bu:
	cb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cb {
		et = cb
		goto b0
	}
	es = cb + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = es
	et = es
b0:
	hf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= hf {
		goto b1
	}
	eu = 0
	eW = eu
	cg = et
	eX = eu
b2:
	if 1073741823 < cg {
		goto aB
	}
	eY = cg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eY
	if eY != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	eZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eZ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eZ + 1
b3:
	av = C
	aw = c
	ax = b
	ay = eW
	az = d
	aA = C
	aB = eX
	aC = f
	goto z
b1:
	a2 = 0
	an = a2
	cc = a2
	L = a2
	ev = a2
b4:
	hg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	y = *(*int32)(unsafe.Add(a, uint32(hg+cc)))
	ew = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ew {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ew + 1
b5:
	if an == 0 {
		goto M
	}
	ex = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ex {
		goto M
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ey
	if ey != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
M:
	ez = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ez {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ez + 1
b6:
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eA {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eA + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	hh = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	S = m.Env.PyObject_VectorcallMethod(m, hi, b+64, int32(-2147483646), int32(0))
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eB {
		goto aC
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eC
	if eC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aC:
	cd = 595
	ce = 0
	if S != 0 {
		goto b8
	}
	e7 = y
	e8 = f
	e9 = C
	fa = e
	fb = cd
	fc = ce
	fd = L
	fe = f
	goto al
b9:
	hr = *(*int32)(unsafe.Add(a, uint32(f)))
	eW = y
	cg = hr
	eX = ai
	goto b2
b8:
	eD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eD {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eD + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, hk, b+64, int32(-2147483646), int32(0))
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eE {
		goto aD
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eF
	if eF != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	if ah == 0 {
		a7 = y
		aj = f
		a8 = C
		a9 = e
		ba = cd
		bb = ce
		bc = 0
		bd = L
		be = f
		bf = S
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	hl = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[44])))
	if T != 0 {
		goto cb
	}
	eP = e
	eQ = ah
	eR = S
cc:
	a7 = y
	aj = f
	a8 = C
	a9 = eP
	ba = cd
	bb = ce
	bc = eQ
	bd = L
	be = f
	bf = eR
	goto j
cd:
	if L == 0 {
		goto N
	}
	eS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eS {
		goto N
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eT
	if eT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	ho = m.G5
	if ai == ho {
		goto aE
	}
	eU = 0
	hp = m.Env.PyDict_SetItem(m, C, y, ai)
	a = m.M
	if eU <= hp {
		goto aE
	}
	e0 = y
	e1 = f
	e2 = C
	e3 = 597
	e4 = eU
	e5 = ai
	e6 = f
	goto am
cb:
	eG = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eG {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = eG + 1
ce:
	hm = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[45])))
	ai = m.Env.PyObject_VectorcallMethod(m, hn, b+64, int32(-2147483645), T)
	a = m.M
	eH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eH {
		goto aF
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eI
	if eI != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aF:
	eJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eJ {
		goto aG
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eK
	if eK != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aG:
	eL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eL {
		goto aH
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eM
	if eM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aH:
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
	if ai != 0 {
		goto cd
	}
	cf = 0
	eP = cf
	eQ = cf
	eR = cf
	goto cc
aE:
	eV = ev + 1
	hq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if eV < hq {
		an = y
		cc = cc + 4
		L = ai
		ev = eV
		goto b4
	}
	goto b9
bi:
	fD = *(*int32)(unsafe.Add(a, uint32(c)))
	if fD <= 1073741823 {
		goto cf
	}
	N = c
	O = b
	P = d
	Q = c
	goto b
bj:
	*(*int32)(unsafe.Add(a, uint32(d))) = fC + 1
	N = c
	O = b
	P = d
	Q = d
	goto b
cf:
	*(*int32)(unsafe.Add(a, uint32(c))) = fD + 1
	N = c
	O = b
	P = d
	Q = c
	goto b
}
func Fn4041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cK, gj, b, cL, bs, cM, bR, cN, bS, cO, bT, cP, gk, gl, bU, cQ int32
	var bV, cR, bW, cS, bt, gm, gn, gp, gq, gr, cT, cU, bX, bY, gs, bZ int32
	var b0, az, aA, gt, gu, gv, gw, cV, r, f, x, aB, cW, gx, b1, cX int32
	var gy, gz, cY, gA, gB, cZ, gC, c0, gD, c1, gE, gF, Y, gG, gH, aC int32
	var y, c2, c3, gI, gJ, bu, z, c4, c5, c6, gK, gL, c7, b2, gM, c8 int32
	var c9, gN, gO, gP, gQ, gR, gS, gT, gU, da, db, gV, d, gW, dc, gX int32
	var dd, gY, gZ, c, b3, e, de, g0, b4, g1, aR, df, dg, g2, g3, g4 int32
	var dh, o, di, g5, b5, g6, aS, dj, dk, g7, g8, g9, dl, t, ha, hb int32
	var b6, b7, dm, dn, do, dp, aD, aT, dq, dr, aE, ds, dt, du, dv, dw int32
	var b8, hc, dx, hd, dy, he, hf, aF, bv, hg, hh, b9, ca, dz, dA, dB int32
	var dC, aG, dD, dE, aU, p, dF, dG, dH, dI, dJ, dK, dL, dM, dN, hi int32
	var hj, dO, dP, dQ, bw, hk, dR, dS, cb, hl, cc, bx, by, bz, dT, g int32
	var bA, aV, dU, cd, k, j, h, u, hm, hn, dV, ho, ce, dW, cf, dX int32
	var dY, cg, ch, dZ, d0, hp, hq, hr, d1, d2, Z, hs, d3, ht, d4, hu int32
	var hv, aa, d5, d6, d7, d8, d9, ea, hw, eb, hx, ec, hy, hz, ab, hA int32
	var ed, ee, ef, eg, hB, hC, eh, aH, ei, ej, hD, ek, bB, hE, hF, hG int32
	var el, A, em, hH, hI, hJ, en, eo, ep, eq, er, ci, cj, ck, cl, es int32
	var i, bC, et, eu, ev, hK, hL, aW, aX, ew, ex, cm, cn, ey, ez, B int32
	var ac, bD, bE, l, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL int32
	var hM, hN, hO, hP, ad, eM, hQ, hR, aY, aZ, eN, eO, co, cp, eP, eQ int32
	var ae, C, bF, bG, q, eR, eS, eT, eU, eV, eW, eX, eY, hS, eZ, e0 int32
	var bH, hT, hU, hV, e1, s, hW, e2, cq, bI, hX, hY, hZ, e3, D, h0 int32
	var h1, e4, h2, h3, cr, e5, e6, e7, e8, v, e9, fa, fb, fc, fd, bJ int32
	var fe, h4, h5, ff, fg, fh, fi, fj, cs, ct, cu, cv, cw, cx, cy, cz int32
	var cA, cB, cC, fk, fl, fm, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var fn, fo, fp, af, ag, ah, ai, aj, ak, al, am, an, ao, fq, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, E, F, G, H, I int32
	var J, K, L, N, O, ap, aq, ar, as, at, au, av, aw, aI, ax, ay int32
	var fE, fF, fG, fH, P, Q, R, S, T, U, V, W, X, fI, fJ, aJ int32
	var aK, aL, aM, aN, aO, aP, aQ, cD, fK, fL, fM, cE, cF, cG, cH, cI int32
	var cJ, ba, bb, bc, bd, be, bf, bg, bh, fN, bi, bj, fO, bk, bl, bm int32
	var fP, bn, bo, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2 int32
	var f3, w, n, bK, f4, f5, bL, f6, f7, bM, f8, f9, bp, bN, h6, h7 int32
	var h8, bO, ga, gb, bP, gc, gd, bQ, ge, gf, gg, bq, br int32
	var h9, ia, ib, ic, gh, gi int64
	var id float64
	_, _ = gp, h8
	cK = 0
	gj = m.G0
	b = gj - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cK
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	cL = m.G1
	h9 = *(*int64)(unsafe.Add(a, uint32(cL)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(cL)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ia
	if l3 == cK {
		goto O
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bs < 0 {
		goto h
	}
	if bs == 0 {
		goto O
	}
	cM = l1 + l2<<2
	switch l2 {
	case 0:
		goto aC
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto aD
	default:
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bt + 9989
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt + 21592
	gm = m.G15
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, bt+102398, b)
	a = m.M
i:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bP == 0 {
		goto p
	}
	gc = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gc {
		goto p
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gd
	if gd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
p:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bQ == 0 {
		goto q
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ge {
		goto q
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gf
	if gf != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
q:
	gg = m.G1
	Fn3936(m, gg+9976, 156, gg+2554)
	a = m.M
	bq = 0
	br = b
j:
	m.G0 = br + 112
	return bq
h:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bO == 0 {
		goto i
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ga {
		goto i
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gb
	if gb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	goto i
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	bN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bN + 9989
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bN + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bN + 21592
	h6 = m.G15
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_Format(m, h7, bN+102398, b+32)
	a = m.M
	goto h
aF:
	bp = aA + 2
	goto c
aG:
	bp = aA + 3
	goto c
aH:
	bp = l2 + bY
	goto c
k:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	x = 0
	aB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cW = m.Env.PyObject_Size(m, aB)
	a = m.M
	switch cW + 1 {
	case 0:
		ba = x
		bb = x
		bc = x
		bd = x
		be = x
		bf = 157
		bg = x
		bh = x
		goto l
	case 1:
		goto aI
	default:
	}
	cY = 0
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[48])))
	cZ = Fn4030(m, r, gB)
	a = m.M
	if cY <= cZ {
		goto aJ
	}
	cD = 160
R:
	fK = cD
	fL = 0
aK:
	fM = 0
	cE = fM
	cF = fM
	cG = fK
	cH = fL
	cI = cY
S:
	cJ = 0
	ba = cE
	bb = cJ
	bc = cJ
	bd = cJ
	be = cF
	bf = cG
	bg = cH
	bh = cI
l:
	fN = m.G1
	Fn3936(m, fN+9976, bf, fN+2554)
	a = m.M
	bi = ba
	bj = bb
	fO = b
	bk = bc
	bl = bd
	bm = be
	fP = x
	bn = bg
	bo = bh
aL:
	if bn == 0 {
		goto r
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fQ {
		goto r
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fR
	if fR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
r:
	if bo == 0 {
		goto s
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fS {
		goto s
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fT
	if fT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
s:
	if bm == 0 {
		goto t
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fU {
		goto t
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fV
	if fV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
t:
	if bi == 0 {
		goto u
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fW {
		goto u
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fX
	if fX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
u:
	if bk == 0 {
		goto v
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fY {
		goto v
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fZ
	if fZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
v:
	if bl == 0 {
		goto w
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f0 {
		goto w
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = f1
	if f1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
w:
	if bj == 0 {
		goto x
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < f2 {
		goto x
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = f3
	if f3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
x:
	w = fP
	n = fO
d:
	bK = *(*int32)(unsafe.Add(a, uint32(n)+88))
	if bK == 0 {
		goto y
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < f4 {
		goto y
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = f5
	if f5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
y:
	bL = *(*int32)(unsafe.Add(a, uint32(n)+92))
	if bL == 0 {
		goto z
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < f6 {
		goto z
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = f7
	if f7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
z:
	bM = *(*int32)(unsafe.Add(a, uint32(n)+96))
	if bM == 0 {
		bq = w
		br = n
		goto j
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < f8 {
		bq = w
		br = n
		goto j
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = f9
	if f9 != 0 {
		bq = w
		br = n
		goto j
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	bq = w
	br = n
	goto j
T:
	cT = 3
	cU = l2 & cT
	if cU == cT {
		b0 = l2
		goto aM
	}
	bX = b + 88 + l2<<2
	bY = 0
aN:
	gs = *(*int32)(unsafe.Add(a, uint32(bX)))
	if gs == 0 {
		goto aH
	}
	bZ = bY + 1
	if cU^bZ != 3 {
		bX = bX + 4
		bY = bZ
		goto aN
	}
	b0 = l2 + bZ
aM:
	if uint32(l2) < 3 {
		goto k
	}
	az = b + 88 + b0<<2
	aA = b0
aO:
	gt = *(*int32)(unsafe.Add(a, uint32(az)))
	if gt == 0 {
		bp = aA
		goto c
	}
	gu = *(*int32)(unsafe.Add(a, uint32(az+4)))
	if gu != 0 {
		goto aP
	}
	bp = aA + 1
	goto c
aC:
	gq = m.G1
	gr = Fn3991(m, l3, cM, b+64, b+88, l2, bs, gq+9989)
	a = m.M
	if gr < 0 {
		goto h
	}
	goto T
O:
	if l2 != 3 {
		goto aE
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l1)))
	cQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < cQ {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = cQ + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < cR {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = cR + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < cS {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = cS + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bW
	goto k
P:
	bT = *(*int32)(unsafe.Add(a, uint32(l1)))
	cP = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < cP {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = cP + 1
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bT
	gk = m.G1
	gl = Fn3991(m, l3, cM, b+64, b+88, l2, bs, gk+9989)
	a = m.M
	if gl < 0 {
		goto h
	}
	if 2 < uint32(l2) {
		goto k
	}
	goto T
Q:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cO {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cO + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bS
	goto P
aD:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cN {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cN + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bR
	goto Q
aP:
	gv = *(*int32)(unsafe.Add(a, uint32(az+8)))
	if gv == 0 {
		goto aF
	}
	gw = *(*int32)(unsafe.Add(a, uint32(az+12)))
	if gw == 0 {
		goto aG
	}
	cV = aA + 4
	if cV != 3 {
		az = az + 16
		aA = cV
		goto aO
	}
	goto k
aI:
	gx = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[49])))
	cX = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < cX {
		w = b1
		n = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = cX + 1
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[49])))
	w = gz
	n = b
	goto d
aJ:
	if cZ == 0 {
		goto aW
	}
	gC = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[50])))
	gD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(gD)+72))
	if c1 == 0 {
		goto aX
	}
	gE = m.T0[c1].(func(*base.Module, int32, int32) int32)(m, f, c0)
	a = m.M
	Y = gE
aY:
	if Y != 0 {
		goto aZ
	}
	cD = 161
	goto R
b:
	ba = aK
	bb = aQ
	bc = aL
	bd = aM
	be = aN
	bf = aO
	bg = aP
	bh = aJ
	goto l
e:
	if W == 0 {
		aJ = P
		aK = Q
		aL = R
		aM = S
		aN = T
		aO = U
		aP = V
		aQ = X
		goto b
	}
	fI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fI {
		aJ = P
		aK = Q
		aL = R
		aM = S
		aN = T
		aO = U
		aP = V
		aQ = X
		goto b
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fJ
	if fJ != 0 {
		aJ = P
		aK = Q
		aL = R
		aM = S
		aN = T
		aO = U
		aP = V
		aQ = X
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aJ = P
	aK = Q
	aL = R
	aM = S
	aN = T
	aO = U
	aP = V
	aQ = X
	goto b
m:
	fE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fE {
		goto U
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fF
	if fF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
U:
	if ay == 0 {
		P = ap
		Q = aq
		R = ar
		S = as
		T = at
		U = au
		V = av
		W = aw
		X = ax
		goto e
	}
	fG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fG {
		P = ap
		Q = aq
		R = ar
		S = as
		T = at
		U = au
		V = av
		W = aw
		X = ax
		goto e
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fH
	if fH != 0 {
		P = ap
		Q = aq
		R = ar
		S = as
		T = at
		U = au
		V = av
		W = aw
		X = ax
		goto e
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	P = ap
	Q = aq
	R = ar
	S = as
	T = at
	U = au
	V = av
	W = aw
	X = ax
	goto e
a:
	if K != 0 {
		goto a0
	}
	P = E
	Q = I
	R = N
	S = L
	T = F
	U = G
	V = H
	W = J
	X = O
	goto e
V:
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
	E = ft
	F = fv
	G = fw
	H = fx
	I = fy
	J = fz
	K = fA
	L = fB
	N = fC
	O = fD
	goto a
f:
	fq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if fq <= 1073741823 {
		goto a1
	}
	E = af
	F = ah
	G = ai
	H = aj
	I = ak
	J = al
	K = am
	L = an
	N = ao
	O = 0
	goto a
A:
	fn = *(*int32)(unsafe.Add(a, uint32(a1)))
	if fn <= 1073741823 {
		goto a2
	}
	E = a0
	F = a2
	G = a3
	H = a4
	I = a5
	J = 0
	K = a6
	L = a7
	N = a8
	O = a9
	goto a
aW:
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gK = m.G25
	gL = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[51])))
	if c6 != gK {
		goto a3
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if b2&1 == 0 {
		goto a4
	}
	gM = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	d = gM
g:
	if d != 0 {
		goto a5
	}
	cD = 162
	goto R
aX:
	gF = m.Env.PyObject_GetAttr(m, f, c0)
	a = m.M
	Y = gF
	goto aY
aZ:
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[52])))
	aC = m.Env.PyNumber_Add(m, gH, Y)
	a = m.M
	if aC == 0 {
		y = 0
		af = y
		ag = Y
		ah = y
		ai = 161
		aj = y
		ak = y
		al = y
		am = y
		an = y
		ao = y
		goto f
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < c2 {
		goto W
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c3
	if c3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
W:
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[53])))
	bu = m.Env.PyNumber_Add(m, aC, gJ)
	a = m.M
	if bu == 0 {
		z = 0
		a0 = z
		a1 = aC
		a2 = z
		a3 = 161
		a4 = z
		a5 = z
		a6 = z
		a7 = z
		a8 = z
		a9 = z
		goto A
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c4 {
		w = bu
		n = b
		goto d
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c5
	if c5 != 0 {
		w = bu
		n = b
		goto d
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	w = bu
	n = b
	goto d
a6:
	da = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if c8 != 0 {
		goto a7
	}
	db = da
a8:
	gV = m.Env.PyLong_FromLong(m, db+-1)
	a = m.M
	d = gV
	goto g
a3:
	gS = m.G22
	if c6 != gS {
		goto a9
	}
	id = *(*float64)(unsafe.Add(a, uint32(r)+8))
	gT = m.Env.PyFloat_FromDouble(m, base.F64_add(id, float64(-1)))
	a = m.M
	d = gT
	goto g
a4:
	c8 = b2 & 2
	c9 = int32(uint32(b2) >> 3)
	if c9 == 1 {
		goto a6
	}
	if c9 != 2 {
		goto ba
	}
	ib = int64(*(*uint32)(unsafe.Add(a, uint32(r)+16)))
	ic = int64(*(*uint32)(unsafe.Add(a, uint32(r)+12)))
	gh = ib<<30 | ic
	if c8 != 0 {
		goto bb
	}
	gi = gh
bc:
	gN = m.Env.PyLong_FromLongLong(m, gi+-1)
	a = m.M
	d = gN
	goto g
ba:
	gO = m.G25
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+48))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+4))
	gR = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, r, c7)
	a = m.M
	d = gR
	goto g
bb:
	gi = 0 - gh
	goto bc
a9:
	gU = m.Env.PyNumber_Subtract(m, r, c7)
	a = m.M
	d = gU
	goto g
a7:
	db = 0 - da
	goto a8
a5:
	gW = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[54])))
	gX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if dd == 0 {
		goto bd
	}
	gY = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, f, dc)
	a = m.M
	c = gY
be:
	if c != 0 {
		goto bf
	}
	fK = 163
	fL = d
	goto aK
bd:
	gZ = m.Env.PyObject_GetAttr(m, f, dc)
	a = m.M
	c = gZ
	goto be
bf:
	b3 = 0
	e = m.Env.PyList_New(m, b3)
	a = m.M
	if e == 0 {
		cE = b3
		cF = 0
		cG = 164
		cH = d
		cI = c
		goto S
	}
	de = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[55])))
	b4 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[56])))
	g1 = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, g0, b4, g1)
	a = m.M
	if aR == 0 {
		goto bg
	}
	df = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < df {
		o = aR
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = df + 1
	o = aR
X:
	di = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[55])))
	b5 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[57])))
	g6 = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, g5, b5, g6)
	a = m.M
	if aS == 0 {
		goto bh
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dj {
		t = aS
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dj + 1
	t = aS
Y:
	ha = *(*int32)(unsafe.Add(a, uint32(t)+4))
	hb = m.G28
	if ha == hb {
		goto bi
	}
	aD = 0
	aT = t
	dq = b + 68
	dr = -2147483647
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = Fn3935(m, aT, dq, dr)
	a = m.M
	if aD == 0 {
		goto B
	}
	ds = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ds {
		goto B
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dt
	if dt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
B:
	du = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < du {
		goto Z
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dv
	if dv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
Z:
	dw = 165
	b8 = 0
	if aE == b8 {
		fh = b8
		fi = dw
		goto aa
	}
	hc = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[58])))
	hd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(hd)+72))
	if dy == 0 {
		goto bk
	}
	he = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, f, dx)
	a = m.M
	aF = he
bl:
	if aF != 0 {
		goto bm
	}
	bv = 0
	ap = c
	aq = b8
	ar = bv
	as = bv
	at = e
	au = dw
	av = d
	aw = bv
	aI = o
	ax = bv
	ay = aE
	goto m
ab:
	cE = fl
	cF = e
	cG = fm
	cH = d
	cI = c
	goto S
ac:
	fl = b3
	fm = 165
	goto ab
bg:
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg == 0 {
		goto bn
	}
	g2 = m.G17
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_GivenExceptionMatches(m, dg, g3)
	a = m.M
	if g4 == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	dh = Fn3943(m, b4)
	a = m.M
	if dh == 0 {
		goto ac
	}
	o = dh
	goto X
C:
	fk = 0
	ap = c
	aq = cx
	ar = cy
	as = cz
	at = e
	au = cA
	av = d
	aw = fk
	aI = cB
	ax = cC
	ay = fk
	goto m
D:
	cx = cs
	cy = ct
	cz = cu
	cA = cv
	cB = cw
	cC = 0
	goto C
aa:
	fj = 0
	cs = fh
	ct = fj
	cu = fj
	cv = fi
	cw = o
	goto D
ad:
	fh = 0
	fi = 165
	goto aa
bh:
	dk = m.Env.PyErr_Occurred(m)
	a = m.M
	if dk == 0 {
		goto bo
	}
	g7 = m.G17
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_GivenExceptionMatches(m, dk, g8)
	a = m.M
	if g9 == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	dl = Fn3943(m, b5)
	a = m.M
	if dl == 0 {
		goto ad
	}
	t = dl
	goto Y
bi:
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dm {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dm + 1
bp:
	dn = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dn {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dn + 1
bq:
	do = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < do {
		goto ae
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dp
	if dp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	aD = b7
	aT = b6
	dq = b + 64
	dr = 2
	goto bj
bk:
	hf = m.Env.PyObject_GetAttr(m, f, dx)
	a = m.M
	aF = hf
	goto bl
bm:
	hg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hh = m.G28
	if hg == hh {
		goto br
	}
	aG = 0
	dD = b + 68
	dE = -2147483646
	aU = o
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aG
	p = Fn3935(m, aU, dD, dE)
	a = m.M
	if aG == 0 {
		goto E
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dF {
		goto E
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dG
	if dG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
E:
	dH = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dH {
		goto af
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dI
	if dI != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
af:
	dJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dJ {
		goto ag
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dK
	if dK != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ag:
	dL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dL {
		goto ah
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dM
	if dM != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ah:
	if p != 0 {
		goto bt
	}
	fl = 0
	fm = 165
	goto ab
br:
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dz {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dz + 1
bu:
	dA = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < dA {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = dA + 1
bv:
	dB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dB {
		goto ai
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dC
	if dC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ai:
	aG = ca
	dD = b + 64
	dE = 3
	aU = b9
	goto bs
bt:
	dN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hi = m.G12
	if dN == hi {
		goto bw
	}
	hj = m.G29
	if dN != hj {
		goto bx
	}
bw:
	dO = *(*int32)(unsafe.Add(a, uint32(p)))
	if dO <= 1073741823 {
		goto by
	}
	g = p
	bA = 0
	aV = 0
F:
	dU = b + 104
	cd = 0
	k = cd
	j = cd
	h = cd
	u = bA
G:
	if aV != 0 {
		goto bz
	}
	hm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hn = m.G12
	dV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hm != hn {
		goto bA
	}
	if dV <= u {
		goto n
	}
	ho = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(ho+u<<2)))
	dW = *(*int32)(unsafe.Add(a, uint32(ce)))
	if dW < 1073741824 {
		dY = dW
		cg = ce
		goto aj
	}
	ch = ce
ak:
	i = ch
	bC = u + 1
bB:
	if k == 0 {
		goto H
	}
	et = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < et {
		goto H
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eu
	if eu != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	ev = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ev {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ev + 1
bC:
	hK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hL = m.G28
	if hK == hL {
		goto bD
	}
	B = 0
	ac = c
	bD = -2147483646
	bE = dU
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	l = Fn3935(m, ac, bE, bD)
	a = m.M
	if B == 0 {
		goto J
	}
	eA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eA {
		goto J
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eB
	if eB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	eC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eC {
		goto al
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eD
	if eD != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
al:
	eE = 0
	if l != 0 {
		goto bE
	}
	cx = i
	cy = j
	cz = h
	cA = 166
	cB = g
	cC = eE
	goto C
am:
	if 1073741823 < cc {
		g = bx
		bA = by
		aV = bz
		goto F
	}
	dT = cc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dT
	if dT != 0 {
		g = bx
		bA = by
		aV = bz
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = bx
	bA = by
	aV = bz
	goto F
bx:
	bw = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if bw != 0 {
		goto bF
	}
	dS = 0
bG:
	cb = 0
	af = c
	ag = p
	ah = e
	ai = 165
	aj = d
	ak = cb
	al = 0
	am = dS
	an = cb
	ao = cb
	goto f
by:
	dP = dO + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = dP
	dQ = 0
	cc = dP
	bx = p
	by = dQ
	bz = dQ
	goto am
bH:
	hl = *(*int32)(unsafe.Add(a, uint32(p)))
	cc = hl
	bx = bw
	by = -1
	bz = dR
	goto am
bF:
	hk = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(hk)+112))
	if dR != 0 {
		goto bH
	}
	dS = bw
	goto bG
n:
	d1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d1 {
		goto an
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = d2
	if d2 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
an:
	Z = m.Env.PyLong_FromSsize_t(m, cW)
	a = m.M
	if Z != 0 {
		goto bI
	}
	es = 169
bJ:
	ba = k
	bb = 0
	bc = j
	bd = h
	be = e
	bf = es
	bg = d
	bh = c
	goto l
bz:
	dZ = m.T0[aV].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if dZ != 0 {
		i = dZ
		bC = u
		goto bB
	}
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto n
	}
	hp = m.G30
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = Fn4028(m, d0, hq)
	a = m.M
	if hr != 0 {
		goto bK
	}
	cs = k
	ct = j
	cu = h
	cv = 165
	cw = g
	goto D
aj:
	*(*int32)(unsafe.Add(a, uint32(cg))) = dY + 1
	ch = cg
	goto ak
bA:
	if dV <= u {
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(g+16+u<<2)))
	dX = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dX {
		ch = cf
		goto ak
	}
	dY = dX
	cg = cf
	goto aj
bK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
bI:
	hs = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[58])))
	ht = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(ht)+72))
	if d4 == 0 {
		goto bL
	}
	hu = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, f, d3)
	a = m.M
	aa = hu
bM:
	if aa != 0 {
		goto bN
	}
	cs = k
	ct = j
	cu = h
	cv = 169
	cw = Z
	goto D
bL:
	hv = m.Env.PyObject_GetAttr(m, f, d3)
	a = m.M
	aa = hv
	goto bM
bN:
	d5 = 0
	d6 = Fn4031(m, Z, aa)
	a = m.M
	if d5 <= d6 {
		goto bO
	}
	ci = aa
	cj = 169
	ck = Z
	cl = d5
ao:
	a0 = c
	a1 = ci
	a2 = e
	a3 = cj
	a4 = d
	a5 = k
	a6 = ck
	a7 = h
	a8 = j
	a9 = cl
	goto A
bO:
	d7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d7 {
		goto ap
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d8
	if d8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ap:
	d9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < d9 {
		goto aq
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ea
	if ea != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aq:
	if d6 == 0 {
		goto o
	}
	hw = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[50])))
	hx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hx)+72))
	if ec == 0 {
		goto bP
	}
	hy = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, f, eb)
	a = m.M
	ab = hy
bQ:
	if ab != 0 {
		goto bR
	}
	es = 170
	goto bJ
o:
	eg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eg {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = eg + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	hB = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	eh = 0
	aH = m.Env.PyObject_VectorcallMethod(m, hC, b+100, int32(-2147483645), eh)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ei {
		goto ar
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ej
	if ej != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ar:
	if aH != 0 {
		goto bT
	}
	ba = k
	bb = eh
	bc = j
	bd = h
	be = e
	bf = 171
	bg = d
	bh = c
	goto l
bP:
	hz = m.Env.PyObject_GetAttr(m, f, eb)
	a = m.M
	ab = hz
	goto bQ
bR:
	hA = Fn4034(m, e, ab)
	a = m.M
	if hA == -1 {
		ed = 0
		ci = ab
		cj = 170
		ck = ed
		cl = ed
		goto ao
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ee {
		goto o
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ef
	if ef != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto o
bT:
	hD = m.G1
	ek = 172
	bB = m.Env.PyObject_Str(m, aH)
	a = m.M
	if bB == 0 {
		aJ = c
		aK = k
		aL = j
		aM = h
		aN = e
		aO = ek
		aP = d
		aQ = aH
		goto b
	}
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[60])))
	hF = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	hG = m.G11
	if hF == hG {
		A = bB
		goto bU
	}
	el = Fn4018(m, bB, hE)
	a = m.M
	if el == 0 {
		aJ = c
		aK = k
		aL = j
		aM = h
		aN = e
		aO = ek
		aP = d
		aQ = aH
		goto b
	}
	A = el
bU:
	em = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	hJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	en = 2
	eo = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ep = Fn4019(m, b+64, 3, hJ+en, eo<<25>>31+int32(uint32(eo)>>(uint(en)%32))&7)
	a = m.M
	if ep == 0 {
		ci = A
		cj = 172
		ck = 0
		cl = aH
		goto ao
	}
	eq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eq {
		goto as
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = er
	if er != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
as:
	bi = k
	bj = aH
	fO = b
	bk = j
	bl = h
	bm = e
	fP = ep
	bn = d
	bo = c
	goto aL
bD:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ew {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = ew + 1
bV:
	ex = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ex {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ex + 1
bW:
	cm = 3
	cn = b + 100
	ey = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ey {
		B = aX
		ac = aW
		bD = cm
		bE = cn
		goto I
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ez
	if ez != 0 {
		B = aX
		ac = aW
		bD = cm
		bE = cn
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = aX
	ac = aW
	bD = cm
	bE = cn
	goto I
bE:
	if j == 0 {
		goto K
	}
	eF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eF {
		goto K
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eG
	if eG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	eH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eH {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eH + 1
bX:
	eI = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+52))
	eK = *(*int32)(unsafe.Add(a, uint32(eI)+56))
	if eK == 0 {
		goto at
	}
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	if eL == 0 {
		goto at
	}
	hM = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, aB, i)
	a = m.M
	ad = hM
au:
	eM = 167
	if ad != 0 {
		goto bY
	}
	ap = c
	aq = i
	ar = l
	as = h
	at = e
	au = eM
	av = d
	aw = c
	aI = g
	ax = eE
	ay = 0
	goto m
at:
	if eJ == 0 {
		goto bZ
	}
	hN = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	if hN != 0 {
		hO = Fn4007(m, aB, i)
		a = m.M
		ad = hO
		goto au
	}
bZ:
	hP = Fn4008(m, aB, i)
	a = m.M
	ad = hP
	goto au
bY:
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hR = m.G28
	if hQ == hR {
		goto b0
	}
	ae = c
	C = 0
	bF = dU
	bG = -2147483646
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	q = Fn3935(m, ae, bF, bG)
	a = m.M
	if C == 0 {
		goto M
	}
	eR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eR {
		goto M
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eS
	if eS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	eT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eT {
		goto av
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eU
	if eU != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
av:
	eV = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eV {
		goto aw
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eW
	if eW != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aw:
	if q != 0 {
		goto b1
	}
	cx = i
	cy = l
	cz = h
	cA = eM
	cB = g
	cC = 0
	goto C
b0:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eN {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eN + 1
b2:
	eO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eO {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eO + 1
b3:
	co = 3
	cp = b + 100
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eP {
		ae = aY
		C = aZ
		bF = cp
		bG = co
		goto L
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ
	if eQ != 0 {
		ae = aY
		C = aZ
		bF = cp
		bG = co
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = aY
	C = aZ
	bF = cp
	bG = co
	goto L
b1:
	if h == 0 {
		goto N
	}
	eX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eX {
		goto N
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = eY
	if eY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	hS = m.G1
	eZ = 0
	e0 = 168
	bH = m.Env.PyObject_Str(m, l)
	a = m.M
	if bH == 0 {
		E = c
		F = e
		G = e0
		H = d
		I = i
		J = eZ
		K = g
		L = q
		N = l
		O = 0
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[60])))
	hU = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	hV = m.G11
	if hU == hV {
		s = bH
		goto ax
	}
	e1 = Fn4018(m, bH, hT)
	a = m.M
	if e1 != 0 {
		s = e1
		goto ax
	}
	E = c
	F = e
	G = e0
	H = d
	I = i
	J = eZ
	K = g
	L = q
	N = l
	O = 0
	goto a
ax:
	hW = m.G1
	e2 = 0
	cq = 168
	bI = m.Env.PyObject_Str(m, q)
	a = m.M
	if bI == 0 {
		af = c
		ag = s
		ah = e
		ai = cq
		aj = d
		ak = i
		al = e2
		am = g
		an = q
		ao = l
		goto f
	}
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[60])))
	hY = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	hZ = m.G11
	if hY == hZ {
		D = bI
		goto ay
	}
	e3 = Fn4018(m, bI, hX)
	a = m.M
	if e3 != 0 {
		D = e3
		goto ay
	}
	af = c
	ag = s
	ah = e
	ai = cq
	aj = d
	ak = i
	al = e2
	am = g
	an = q
	ao = l
	goto f
ay:
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	e4 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	h2 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cr = 2
	e5 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	e6 = 25
	e7 = 31
	e8 = 7
	v = Fn4019(m, b+64, 3, h2+h3+cr, e5<<(uint(e6)%32)>>(uint(e7)%32)+int32(uint32(e5)>>(uint(cr)%32))&e8|(e4<<(uint(e6)%32)>>(uint(e7)%32)+int32(uint32(e4)>>(uint(cr)%32))&e8))
	a = m.M
	if v == 0 {
		af = c
		ag = s
		ah = e
		ai = cq
		aj = d
		ak = i
		al = D
		am = g
		an = q
		ao = l
		goto f
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < e9 {
		goto az
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fa
	if fa != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
az:
	fb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fb {
		goto aA
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fc
	if fc != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aA:
	fd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fd <= bJ {
		goto aB
	}
	if bJ <= fd>>1 {
		goto aB
	}
	fe = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fe {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = fe + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bJ + 1
	h4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(h4+bJ<<2))) = v
b5:
	ff = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ff {
		k = i
		j = l
		h = q
		u = bC
		goto G
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fg
	if fg != 0 {
		k = i
		j = l
		h = q
		u = bC
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	k = i
	j = l
	h = q
	u = bC
	goto G
aB:
	h5 = m.Env.PyList_Append(m, e, v)
	a = m.M
	if h5 != -1 {
		goto b5
	}
	a0 = c
	a1 = v
	a2 = e
	a3 = 168
	a4 = d
	a5 = i
	a6 = g
	a7 = q
	a8 = l
	a9 = 0
	goto A
a2:
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fo
	fp = 0
	if fo != 0 {
		E = a0
		F = a2
		G = a3
		H = a4
		I = a5
		J = fp
		K = a6
		L = a7
		N = a8
		O = a9
		goto a
	}
	ft = a0
	fu = a1
	fv = a2
	fw = a3
	fx = a4
	fy = a5
	fz = fp
	fA = a6
	fB = a7
	fC = a8
	fD = a9
	goto V
a1:
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fr
	fs = 0
	if fr != 0 {
		E = af
		F = ah
		G = ai
		H = aj
		I = ak
		J = al
		K = am
		L = an
		N = ao
		O = fs
		goto a
	}
	ft = af
	fu = ag
	fv = ah
	fw = ai
	fx = aj
	fy = ak
	fz = al
	fA = am
	fB = an
	fC = ao
	fD = fs
	goto V
a0:
	ap = E
	aq = I
	ar = N
	as = L
	at = F
	au = G
	av = H
	aw = J
	aI = K
	ax = O
	ay = 0
	goto m
}
func Fn5945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gb, b, cC, gc, aX, cD, bH, cE, bI, cF, bJ, gd, ge, bK, cG, bL int32
	var cH, aY, gf, gg, gh, bM, gi, gj, cI, bN, bO, cJ, gk, cK, cL, bP int32
	var Y, Z, gl, gm, gn, gp, cM, P, cN, d, cO, gq, bQ, gr, aj, cP int32
	var cQ, gs, gt, gu, cR, y, gv, gw, bR, bS, cS, cT, cU, cV, cW, ak int32
	var aa, cX, cY, j, cZ, c0, c1, c2, aZ, c3, c4, c5, gx, bT, gy, al int32
	var c6, c7, gz, gA, gB, c8, k, bU, c9, f, bV, da, am, gC, gD, l int32
	var db, dc, dd, de, df, dg, dh, di, gE, gF, dj, dk, dl, a0, dm, gG int32
	var dn, do, gH, bW, a1, a2, a3, dp, a4, n, an, dq, p, q, Q, gI int32
	var gJ, dr, gK, bX, ds, bY, dt, du, bZ, b0, dv, dw, gL, gM, gN, b1 int32
	var dx, dy, dz, dA, dB, dC, gO, gP, ao, ap, dD, dE, b2, b3, dF, dG int32
	var R, B, a5, a6, dH, c, dI, dJ, dK, dL, dM, dN, a7, gQ, gR, gS int32
	var gT, dO, dP, dQ, dR, gU, dS, gV, dT, gW, gX, r, b4, gY, gZ, g0 int32
	var g1, dU, dV, dW, dX, dY, g2, dZ, g3, d0, g4, g5, s, d1, d2, g6 int32
	var g7, d3, v, d4, b5, d5, d6, d7, g8, g9, ha, hb, d8, d9, ea, eb int32
	var ec, ed, b6, ee, ef, eg, ab, eh, b7, ei, ej, ek, el, hc, w, em int32
	var hd, en, he, eo, hf, hg, g, a8, a9, ep, b8, hh, eq, er, hi, hj int32
	var hk, hl, hm, hn, ho, hp, hq, hr, hs, ba, ht, b9, bb, es, t, hu int32
	var hv, hw, u, et, ca, hx, eu, hy, hz, hA, hB, hC, hD, hE, hF, hG int32
	var hH, hI, bc, z, ev, ew, hJ, hK, hL, cb, cc, cd, ce, ex, ac, ey int32
	var ez, eA, eB, eC, eD, hM, S, eE, hN, hO, eF, eG, eH, eI, eJ, eK int32
	var eL, eM, eN, eO, aq, e, eP, eQ, hP, hQ, eR, eS, bd, eT, hR, eU int32
	var cf, eV, eW, ar, hS, hT, hU, hV, cg, eX, eY, hW, hX, hY, be, eZ int32
	var ch, e0, e1, ci, e2, as, at, e3, e4, o, e5, e6, hZ, cj, C, au int32
	var e7, h0, h1, e8, e9, fa, fb, fc, h, i, fd, fe, ff, fg, h2, h3 int32
	var fh, fi, fj, av, h4, h5, fk, fl, ck, bf, A, fm, h6, cl, h7, cm int32
	var fn, fo, bg, fp, fq, fr, fs, ft, fu, cn, h8, fv, fw, h9, ia, ib int32
	var bh, fx, co, cp, cq, bi, bj, bk, bl, ad, ae, af, ag, ah, ai, fy int32
	var fz, bm, bn, T, bo, bp, fA, fB, fC, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, fD, aw, ax, ay, az, aA, aB, aC, cr, cs, ct, cu, cv int32
	var cw, cx, cy, cz, aD, aE, aF, aG, aH, aI, aJ, bA, aK, aL, aM, fE int32
	var fF, fG, fH, D, E, F, G, H, I, J, K, L, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, U, V, W, cA, fU, aN, aO, aP int32
	var bB, fV, cB, aQ, aR, aS, aT, fW, fX, X, x, N, O, fY, fZ, f0 int32
	var f1, bC, f2, f3, bD, f4, f5, aU, bE, ic, id, ie, bF, f6, f7, bG int32
	var f8, f9, ga, aV, aW int32
	var ig int64
	_, _, _, _, _ = gh, hV, hY, ib, ie
	gb = m.G0
	b = gb - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	cC = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gc
	ig = *(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ig
	if l3 == 0 {
		goto M
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto c
	}
	if aX == 0 {
		goto M
	}
	cD = l1 + l2<<2
	switch l2 {
	case 0:
		goto aK
	case 1:
		goto N
	case 2:
		goto aL
	default:
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY + 16314
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY + 21592
	gf = m.G15
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, aY+102398, b+48)
	a = m.M
d:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bG == 0 {
		goto m
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < f8 {
		goto m
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = f9
	if f9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
m:
	ga = m.G1
	Fn5790(m, ga+16285, 155, ga+1713)
	a = m.M
	aV = b
	aW = 0
e:
	m.G0 = aV + 144
	return aW
c:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bF == 0 {
		goto d
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < f6 {
		goto d
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = f7
	if f7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	bE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE + 16314
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bE + 21592
	ic = m.G15
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, bE+102398, b+80)
	a = m.M
	goto c
aN:
	aU = Y + 2
	goto b
aO:
	aU = Y + 3
	goto b
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cN {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cN + 1
aP:
	d = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cO = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[64])))
	bQ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[65])))
	gr = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gq, bQ, gr)
	a = m.M
	if aj == 0 {
		goto aQ
	}
	cP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cP {
		y = aj
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = cP + 1
	y = aj
O:
	gv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	gw = m.G28
	if gv == gw {
		goto aR
	}
	cW = b + 132
	ak = y
	aa = 0
	cX = -2147483647
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	cY = 0
	j = Fn5785(m, ak, cW, cX, cY)
	a = m.M
	if aa == cY {
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cZ {
		goto n
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c0
	if c0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	c1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c1 {
		goto P
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c2
	if c2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
P:
	aZ = 0
	if j == aZ {
		fU = aZ
		goto Q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < c3 {
		goto R
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = c4
	if c4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	c5 = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[64])))
	bT = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[66])))
	gy = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, gx, bT, gy)
	a = m.M
	if al == 0 {
		goto aT
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c6 {
		k = al
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = c6 + 1
	k = al
S:
	bU = 157
	c9 = 0
	f = m.Env.PyList_New(m, c9)
	a = m.M
	if f != 0 {
		goto aU
	}
	bV = 0
	de = bV
	df = c9
	dg = bV
	dh = bV
aV:
	aw = de
	ax = 0
	ay = df
	az = dg
	aA = bU
	aB = k
	aC = dh
g:
	cr = aw
	cs = ax
	ct = ay
	cu = az
	cv = aA
	cw = 0
	cx = aB
	cy = aC
T:
	cz = 0
	aD = cz
	aE = cr
	aF = cs
	aG = ct
	aH = cu
	aI = cv
	aJ = cw
	bA = cx
	aK = cy
	aL = cz
	aM = cz
aW:
	fE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fE {
		goto U
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fF
	if fF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
U:
	if aK == 0 {
		D = aD
		E = aE
		F = aF
		G = aG
		H = aH
		I = aI
		J = aJ
		K = aL
		L = aM
		goto h
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fG {
		D = aD
		E = aE
		F = aF
		G = aG
		H = aH
		I = aI
		J = aJ
		K = aL
		L = aM
		goto h
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fH
	if fH != 0 {
		D = aD
		E = aE
		F = aF
		G = aG
		H = aH
		I = aI
		J = aJ
		K = aL
		L = aM
		goto h
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	D = aD
	E = aE
	F = aF
	G = aG
	H = aH
	I = aI
	J = aJ
	K = aL
	L = aM
h:
	if E == 0 {
		goto o
	}
	fI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fI {
		goto o
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fJ
	if fJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
o:
	if F == 0 {
		goto p
	}
	fK = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fK {
		goto p
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fL
	if fL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	if J == 0 {
		goto q
	}
	fM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fM {
		goto q
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fN
	if fN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	if D == 0 {
		goto r
	}
	fO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fO {
		goto r
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fP
	if fP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	if K == 0 {
		goto s
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fQ {
		goto s
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fR
	if fR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	if L == 0 {
		U = G
		V = H
		W = I
		goto a
	}
	fS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fS {
		U = G
		V = H
		W = I
		goto a
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fT
	if fT != 0 {
		U = G
		V = H
		W = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	U = G
	V = H
	W = I
a:
	aN = j
	aO = U
	aP = V
	bB = W
t:
	fV = m.G1
	Fn5790(m, fV+16285, bB, fV+1713)
	a = m.M
	cB = 0
	if aO == cB {
		X = aN
		x = b
		N = aP
		O = cB
		goto i
	}
	aQ = aN
	aR = aO
	aS = aP
	aT = cB
V:
	fW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fW {
		X = aQ
		x = b
		N = aS
		O = aT
		goto i
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fX
	if fX != 0 {
		X = aQ
		x = b
		N = aS
		O = aT
		goto i
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	X = aQ
	x = b
	N = aS
	O = aT
i:
	if N == 0 {
		goto u
	}
	fY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fY {
		goto u
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fZ
	if fZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	f0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < f0 {
		goto W
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f1
	if f1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
W:
	bC = *(*int32)(unsafe.Add(a, uint32(x)+112))
	if bC == 0 {
		goto v
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < f2 {
		goto v
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = f3
	if f3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
v:
	bD = *(*int32)(unsafe.Add(a, uint32(x)+116))
	if bD == 0 {
		aV = x
		aW = O
		goto e
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < f4 {
		aV = x
		aW = O
		goto e
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = f5
	if f5 != 0 {
		aV = x
		aW = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	aV = x
	aW = O
	goto e
X:
	cI = (2 - l2) & 3
	if cI == 0 {
		bP = l2
		goto aX
	}
	bN = l2
	bO = b + 112 + l2<<2
	cJ = cI
aY:
	gk = *(*int32)(unsafe.Add(a, uint32(bO)))
	if gk == 0 {
		aU = bN
		goto b
	}
	cK = bN + 1
	cL = cJ + -1
	if cL != 0 {
		bN = cK
		bO = bO + 4
		cJ = cL
		goto aY
	}
	bP = cK
aX:
	if uint32(l2+1) < 3 {
		goto f
	}
	Y = bP
	Z = b + 112 + bP<<2
aZ:
	gl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if gl == 0 {
		aU = Y
		goto b
	}
	gm = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if gm != 0 {
		goto a0
	}
	aU = Y + 1
	goto b
aK:
	bM = 0
	gi = m.G1
	gj = Fn5908(m, l3, cD, b+128, bM, b+112, l2, aX, gi+16314, bM)
	a = m.M
	if gj < bM {
		goto c
	}
	goto X
M:
	if l2 != 2 {
		goto aM
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l1)))
	cG = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < cG {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = cG + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cH {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cH + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bL
	goto f
N:
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	cF = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < cF {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = cF + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bI
	bJ = 0
	gd = m.G1
	ge = Fn5908(m, l3, cD, b+128, bJ, b+112, l2, aX, gd+16314, bJ)
	a = m.M
	if ge < bJ {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto X
aL:
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < cE {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = cE + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	goto N
a0:
	gn = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if gn == 0 {
		goto aN
	}
	gp = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	if gp == 0 {
		goto aO
	}
	cM = Y + 4
	if cM != 2 {
		Y = cM
		Z = Z + 16
		goto aZ
	}
	goto f
Q:
	aN = P
	aO = 0
	aP = fU
	bB = 156
	goto t
Y:
	fU = 0
	goto Q
aQ:
	cQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cQ == 0 {
		goto a5
	}
	gs = m.G17
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_GivenExceptionMatches(m, cQ, gt)
	a = m.M
	if gu == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cR = Fn5793(m, bQ)
	a = m.M
	if cR == 0 {
		goto Y
	}
	y = cR
	goto O
aR:
	bR = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cS {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cS + 1
a6:
	cT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < cT {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cT + 1
a7:
	cU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cU {
		goto Z
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cV
	if cV != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	cW = b + 128
	ak = bR
	aa = bS
	cX = 2
	goto aS
w:
	aN = j
	aO = 0
	aP = cA
	bB = 157
	goto t
aT:
	c7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c7 == 0 {
		goto a8
	}
	gz = m.G17
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_GivenExceptionMatches(m, c7, gA)
	a = m.M
	if gB == 0 {
		cA = aZ
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a8:
	c8 = Fn5793(m, bT)
	a = m.M
	if c8 == 0 {
		cA = aZ
		goto w
	}
	k = c8
	goto S
a9:
	di = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gE = m.G12
	if di == gE {
		goto ba
	}
	gF = m.G29
	if di != gF {
		goto bb
	}
ba:
	dj = *(*int32)(unsafe.Add(a, uint32(l)))
	if dj <= 1073741823 {
		goto bc
	}
	a4 = 0
	n = l
	an = 0
x:
	dq = 0
	p = dq
	q = dq
	Q = a4
bd:
	if an != 0 {
		goto be
	}
	gI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gJ = m.G12
	dr = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if gI != gJ {
		goto bf
	}
	if dr <= Q {
		goto j
	}
	gK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(gK+Q<<2)))
	ds = *(*int32)(unsafe.Add(a, uint32(bX)))
	if ds < 1073741824 {
		du = ds
		bZ = bX
		goto aa
	}
	b0 = bX
ab:
	e = b0
	eP = Q + 1
bg:
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hP = m.G29
	if eQ == hP {
		goto bh
	}
	hQ = m.G12
	if eQ != hQ {
		goto bi
	}
	eR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eR != 2 {
		ar = eR
		goto ac
	}
	eS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eT {
		eU = eS
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eT + 1
	hR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	eU = hR
bj:
	cf = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(cf)))
	if eV <= 1073741823 {
		e1 = bd
		ci = cf
		e2 = eV
		goto ad
	}
	as = bd
	at = cf
ae:
	e3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e3 {
		h = as
		i = at
		goto k
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e4
	if e4 == 0 {
		fa = as
		fb = e
		fc = at
		goto af
	}
	h = as
	i = at
k:
	if p == 0 {
		goto y
	}
	fd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fd {
		goto y
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fe
	if fe != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	if q == 0 {
		goto z
	}
	ff = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ff {
		goto z
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fg
	if fg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
z:
	h2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h3 = m.G11
	if h2 != h3 {
		goto bk
	}
	fh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fh {
		av = h
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fh + 1
	av = h
ag:
	h4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	h5 = m.G11
	if h4 != h5 {
		goto bl
	}
	fk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fk {
		bf = i
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fk + 1
	bf = i
ah:
	A = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if A != 0 {
		goto bm
	}
	fm = 0
	ad = fm
	ae = av
	af = i
	ag = h
	ah = bf
	ai = fm
A:
	fy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fy {
		bm = ad
		bn = ae
		T = af
		bo = ah
		bp = ai
		goto B
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fz
	if fz != 0 {
		bm = ad
		bn = ae
		T = af
		bo = ah
		bp = ai
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	bm = ad
	bn = ae
	T = af
	bo = ah
	bp = ai
B:
	fA = 0
	if T == fA {
		goto C
	}
	fB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fB {
		goto C
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fC
	if fC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
C:
	bq = bm
	br = f
	bs = bn
	bt = 0
	bu = fA
	bv = 157
	bw = n
	bx = k
	by = bo
	bz = bp
ai:
	fD = 0
	if bx == fD {
		D = bq
		E = br
		F = bs
		G = bt
		H = bu
		I = bv
		J = bw
		K = by
		L = bz
		goto h
	}
	aD = bq
	aE = br
	aF = bs
	aG = bt
	aH = bu
	aI = bv
	aJ = bw
	bA = bx
	aK = fD
	aL = by
	aM = bz
	goto aW
aU:
	da = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < da {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = da + 1
bn:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	l = m.Env.PyObject_VectorcallMethod(m, gD, b+128, int32(-2147483647), am)
	a = m.M
	db = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < db {
		goto aj
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dc
	if dc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aj:
	if l != 0 {
		goto a9
	}
	dd = 0
	de = f
	df = am
	dg = dd
	dh = dd
	goto aV
ak:
	if 1073741823 < bW {
		a4 = a1
		n = a2
		an = a3
		goto x
	}
	dp = bW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dp
	if dp != 0 {
		a4 = a1
		n = a2
		an = a3
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	a4 = a1
	n = a2
	an = a3
	goto x
bb:
	a0 = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if a0 != 0 {
		goto bo
	}
	dm = 0
	aw = f
	ax = l
	ay = am
	az = dm
	aA = bU
	aB = k
	aC = dm
	goto g
bc:
	dk = dj + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = dk
	dl = 0
	bW = dk
	a1 = dl
	a2 = l
	a3 = dl
	goto ak
bo:
	gG = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(gG)+112))
	if dn == 0 {
		do = 0
		cr = f
		cs = l
		ct = am
		cu = do
		cv = bU
		cw = a0
		cx = k
		cy = do
		goto T
	}
	gH = *(*int32)(unsafe.Add(a, uint32(l)))
	bW = gH
	a1 = -1
	a2 = a0
	a3 = dn
	goto ak
D:
	if p == 0 {
		bm = bi
		bn = bj
		T = q
		bo = bk
		bp = bl
		goto B
	}
	ad = bi
	ae = bj
	af = q
	ag = p
	ah = bk
	ai = bl
	goto A
E:
	bi = co
	bj = 0
	bk = cp
	bl = cq
	goto D
l:
	fx = 0
	bi = fx
	bj = e
	bk = bh
	bl = fx
	goto D
al:
	ft = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ft {
		goto am
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fu
	if fu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
am:
	cn = 0
	h8 = Fn5917(m)
	a = m.M
	if h8 == cn {
		goto bp
	}
	co = C
	cp = cn
	cq = 0
	goto E
an:
	fr = 0
	ad = fp
	ae = fq
	af = i
	ag = h
	ah = fr
	ai = fr
	goto A
bq:
	fp = A
	fq = 0
	goto an
j:
	dx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dx {
		goto ao
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dy
	if dy != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ao:
	if p == 0 {
		goto F
	}
	dz = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dz {
		goto F
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dA
	if dA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if q == 0 {
		goto G
	}
	dB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dB {
		goto G
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dC
	if dC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	gO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gP = m.G28
	if gO == gP {
		goto br
	}
	R = k
	B = 0
	a5 = -2147483647
	a6 = b + 132
H:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	dH = 0
	c = Fn5785(m, R, a6, a5, dH)
	a = m.M
	if B == dH {
		goto I
	}
	dI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dI {
		goto I
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dJ
	if dJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	dK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dK {
		goto ap
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dL
	if dL != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ap:
	dM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dM {
		goto aq
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dN
	if dN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aq:
	a7 = 0
	if c == a7 {
		cA = a7
		goto w
	}
	gQ = m.G23
	if c == gQ {
		goto ar
	}
	gR = m.G24
	if c == gR {
		goto ar
	}
	gS = m.G5
	if c != gS {
		goto bs
	}
ar:
	gT = m.G23
	dP = base.B2i32(c == gT)
bt:
	if dP != 0 {
		goto bu
	}
	dQ = 0
	dR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dR {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dR + 1
bv:
	if c != 0 {
		aQ = j
		aR = c
		aS = dQ
		aT = d
		goto V
	}
	X = j
	x = b
	N = dQ
	O = d
	goto i
be:
	dv = m.T0[an].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if dv != 0 {
		e = dv
		eP = Q
		goto bg
	}
	dw = m.Env.PyErr_Occurred(m)
	a = m.M
	if dw == 0 {
		goto j
	}
	gL = m.G30
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = Fn5825(m, dw, gM)
	a = m.M
	if gN != 0 {
		goto bw
	}
	b1 = 0
	co = b1
	cp = b1
	cq = b1
	goto E
aa:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = du + 1
	b0 = bZ
	goto ab
bf:
	if dr <= Q {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(n+16+Q<<2)))
	dt = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dt {
		b0 = bY
		goto ab
	}
	du = dt
	bZ = bY
	goto aa
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
br:
	ao = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dD {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dD + 1
bx:
	dE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dE {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dE + 1
by:
	b2 = 2
	b3 = b + 128
	dF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dF {
		R = ao
		B = ap
		a5 = b2
		a6 = b3
		goto H
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dG
	if dG != 0 {
		R = ao
		B = ap
		a5 = b2
		a6 = b3
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	R = ao
	B = ap
	a5 = b2
	a6 = b3
	goto H
bs:
	dO = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= dO {
		dP = dO
		goto bt
	}
	aN = j
	aO = c
	aP = 0
	bB = 158
	goto t
bu:
	gU = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[68])))
	gV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(gV)+72))
	if dT == 0 {
		goto bz
	}
	gW = m.T0[dT].(func(*base.Module, int32, int32) int32)(m, d, dS)
	a = m.M
	r = gW
bA:
	b4 = 160
	if r == 0 {
		U = c
		V = a7
		W = b4
		goto a
	}
	gY = m.G23
	if r == gY {
		goto as
	}
	gZ = m.G24
	if r == gZ {
		goto as
	}
	g0 = m.G5
	if r != g0 {
		goto bB
	}
as:
	g1 = m.G23
	dW = base.B2i32(r == g1)
bC:
	dX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dX {
		goto at
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dY
	if dY != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
at:
	if dW == 0 {
		goto au
	}
	g2 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[68])))
	g3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(g3)+72))
	if d0 == 0 {
		goto bD
	}
	g4 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, d, dZ)
	a = m.M
	s = g4
bE:
	if s == 0 {
		U = c
		V = a7
		W = b4
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d1 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d1 + 1
bF:
	d2 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	d3 = 0
	v = m.Env.PyObject_VectorcallMethod(m, g7, b+128, int32(-2147483646), d3)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d4 {
		goto J
	}
	b5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b5
	if b5 != 0 {
		d6 = b5
		goto bG
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d5 {
		goto J
	}
	d6 = d5
bG:
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = d7
	if d7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	if v == 0 {
		U = c
		V = d3
		W = b4
		goto a
	}
	g8 = m.G23
	if v == g8 {
		goto av
	}
	g9 = m.G24
	if v == g9 {
		goto av
	}
	ha = m.G5
	if v != ha {
		goto bH
	}
av:
	hb = m.G23
	ea = base.B2i32(v == hb)
bI:
	eb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eb {
		goto aw
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ec
	if ec != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aw:
	if ea != 0 {
		goto au
	}
	ed = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[69])))
	ee = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741824 <= ee {
		w = b6
		goto ax
	}
	ej = ed + 913792
	ek = ee
	el = b6
bJ:
	*(*int32)(unsafe.Add(a, uint32(el))) = ek + 1
	hc = *(*int32)(unsafe.Add(a, uint32(ej)))
	w = hc
ax:
	em = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < em {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = em + 1
bK:
	hd = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[68])))
	he = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(he)+72))
	if eo == 0 {
		goto bL
	}
	hf = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, d, en)
	a = m.M
	g = hf
bM:
	a8 = 161
	a9 = 0
	if g != 0 {
		goto bN
	}
	ep = 0
	aw = ep
	ax = a9
	ay = c
	az = w
	aA = a8
	aB = d
	aC = ep
	goto g
bz:
	gX = m.Env.PyObject_GetAttr(m, d, dS)
	a = m.M
	r = gX
	goto bA
au:
	eh = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[71])))
	ei = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ei {
		w = b7
		goto ax
	}
	ej = eh + 913744
	ek = ei
	el = b7
	goto bJ
ay:
	ab = 0
	bq = ab
	br = ab
	bs = ab
	bt = c
	bu = ab
	bv = 160
	bw = ab
	bx = ef
	by = eg
	bz = ab
	goto ai
bB:
	dU = 0
	dV = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if dV < dU {
		ef = r
		eg = dU
		goto ay
	}
	dW = dV
	goto bC
bD:
	g5 = m.Env.PyObject_GetAttr(m, d, dZ)
	a = m.M
	s = g5
	goto bE
bH:
	d8 = 0
	d9 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if d9 < d8 {
		ef = v
		eg = d8
		goto ay
	}
	ea = d9
	goto bI
bL:
	hg = m.Env.PyObject_GetAttr(m, d, en)
	a = m.M
	g = hg
	goto bM
bN:
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hh = m.G11
	if b8 != hh {
		goto bO
	}
	eq = *(*int32)(unsafe.Add(a, uint32(g)))
	if eq <= 1073741823 {
		goto bP
	}
	t = g
K:
	hu = m.G5
	if w != hu {
		u = w
		goto bQ
	}
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[72])))
	u = hw
bQ:
	et = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < et {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = et + 1
bR:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hx = m.G11
	if ca != hx {
		goto bS
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eu {
		z = c
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eu + 1
	z = c
az:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t
	ev = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
	ew = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	hJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cb = 25
	cc = 31
	cd = 2
	ce = 7
	ex = *(*int32)(unsafe.Add(a, uint32(z)+16))
	ac = Fn5915(m, b+128, 3, hJ+hK+hL, ew<<(uint(cb)%32)>>(uint(cc)%32)+int32(uint32(ew)>>(uint(cd)%32))&ce|(ev<<(uint(cb)%32)>>(uint(cc)%32)+int32(uint32(ev)>>(uint(cd)%32))&ce)|(ex<<(uint(cb)%32)>>(uint(cc)%32)+int32(uint32(ex)>>(uint(cd)%32))&ce))
	a = m.M
	if ac != 0 {
		goto bT
	}
	cr = t
	cs = a9
	ct = c
	cu = w
	cv = a8
	cw = z
	cx = d
	cy = u
	goto T
aA:
	if 1073741823 < b9 {
		t = bb
		goto K
	}
	es = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = es
	if es != 0 {
		t = bb
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = bb
	goto K
bO:
	hi = m.G25
	if b8 != hi {
		goto bU
	}
	hj = m.G25
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+44))
	hl = m.T0[hk].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ba = hl
aB:
	if ba != 0 {
		goto bV
	}
	aw = 0
	ax = a9
	ay = c
	az = w
	aA = a8
	aB = d
	aC = g
	goto g
bP:
	er = eq + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = er
	b9 = er
	bb = g
	goto aA
bU:
	hm = m.G22
	if b8 == hm {
		hn = m.G22
		ho = *(*int32)(unsafe.Add(a, uint32(hn)+44))
		hp = m.T0[ho].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ba = hp
		goto aB
	}
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[73])))
	hs = m.Env.PyObject_Format(m, g, hr)
	a = m.M
	ba = hs
	goto aB
bV:
	ht = *(*int32)(unsafe.Add(a, uint32(g)))
	b9 = ht
	bb = ba
	goto aA
bS:
	hy = m.G25
	if ca != hy {
		goto bW
	}
	hz = m.G25
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+44))
	hB = m.T0[hA].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	bc = hB
aC:
	if bc != 0 {
		z = bc
		goto az
	}
	aw = t
	ax = a9
	ay = c
	az = w
	aA = a8
	aB = d
	aC = u
	goto g
bW:
	hC = m.G22
	if ca == hC {
		hD = m.G22
		hE = *(*int32)(unsafe.Add(a, uint32(hD)+44))
		hF = m.T0[hE].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bc = hF
		goto aC
	}
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[73])))
	hI = m.Env.PyObject_Format(m, c, hH)
	a = m.M
	bc = hI
	goto aC
bT:
	ey = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ey {
		goto aD
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ez
	if ez != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aD:
	eA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eA {
		goto aE
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eB
	if eB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	eC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eC {
		goto aF
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eD
	if eD != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	hM = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[74])))
	if S != 0 {
		goto bX
	}
	eN = ac
	eO = d
bY:
	aq = 0
	bq = eN
	br = aq
	bs = aq
	bt = c
	bu = w
	bv = 161
	bw = aq
	bx = eO
	by = aq
	bz = aq
	goto ai
bZ:
	aQ = j
	aR = c
	aS = w
	aT = eF
	goto V
bX:
	eE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eE {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = eE + 1
b0:
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[75])))
	eF = m.Env.PyObject_VectorcallMethod(m, hO, b+120, int32(-2147483647), S)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eG {
		goto aG
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eH
	if eH != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aG:
	eI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eI {
		goto aH
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eJ
	if eJ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aH:
	eK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eK {
		goto aI
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eL
	if eL != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aI:
	if eF != 0 {
		goto bZ
	}
	eM = 0
	eN = eM
	eO = eM
	goto bY
af:
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
	h = fa
	i = fc
	goto k
bi:
	o = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if o != 0 {
		goto b1
	}
	bh = 0
	goto l
ad:
	*(*int32)(unsafe.Add(a, uint32(ci))) = e2 + 1
	as = e1
	at = ci
	goto ae
b2:
	be = *(*int32)(unsafe.Add(a, uint32(e)+16))
	eZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eZ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = eZ + 1
b3:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+20))
	e0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741824 <= e0 {
		as = be
		at = ch
		goto ae
	}
	e1 = be
	ci = ch
	e2 = e0
	goto ad
ac:
	if ar < 3 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	hS = m.G1
	hT = m.G35
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, hS+102482, b)
	a = m.M
	bh = 0
	goto l
bh:
	eW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eW == 2 {
		goto b2
	}
	ar = eW
	goto ac
b4:
	cg = 0
	if ar < cg {
		bh = cg
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar
	eX = m.G1
	if ar == 1 {
		goto b5
	}
	eY = 21592
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eX + eY
	hW = m.G35
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_Format(m, hX, eX+44210, b+16)
	a = m.M
	bh = cg
	goto l
b5:
	eY = 102944
	goto b6
b1:
	e5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < e5 {
		goto aJ
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = e6
	if e6 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aJ:
	hZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(hZ)+112))
	C = m.T0[cj].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if C == 0 {
		fs = 0
		goto al
	}
	au = m.T0[cj].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if au == 0 {
		fs = 1
		goto al
	}
	e7 = 0
	h0 = m.T0[cj].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	h1 = Fn5914(m, h0, 2)
	a = m.M
	if !(e7 <= h1) {
		bi = C
		bj = e7
		bk = au
		bl = o
		goto D
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e8 {
		h = C
		i = au
		goto k
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = e9
	if e9 != 0 {
		h = C
		i = au
		goto k
	}
	fa = C
	fb = o
	fc = au
	goto af
bk:
	fi = m.Env.PyObject_Str(m, h)
	a = m.M
	if fi != 0 {
		av = fi
		goto ag
	}
	fj = 0
	fp = fj
	fq = fj
	goto an
bl:
	fl = m.Env.PyObject_Str(m, i)
	a = m.M
	if fl != 0 {
		bf = fl
		goto ah
	}
	ck = 0
	ad = ck
	ae = av
	af = i
	ag = h
	ah = ck
	ai = ck
	goto A
bm:
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = av
	h6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if h6 <= cl {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cl + 1
	h7 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(h7+cl<<2))) = A
	bg = 0
L:
	if bg == 0 {
		p = h
		q = i
		Q = eP
		goto bd
	}
	goto bq
b7:
	cm = m.Env.PyList_Append(m, f, A)
	a = m.M
	fn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fn {
		bg = cm
		goto L
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fo
	if fo != 0 {
		bg = cm
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	bg = cm
	goto L
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fs
	fv = m.G1
	if C != 0 {
		goto b8
	}
	fw = 21592
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fv + fw
	h9 = m.G35
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_Format(m, ia, fv+44210, b+32)
	a = m.M
	co = C
	cp = cn
	cq = 0
	goto E
b8:
	fw = 102944
	goto b9
}
func Fn8356(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fu, b, ca, fv, aX, cb, bw, cc, bx, cd, by, fw, fx, bz, ce, bA int32
	var cf, aY, fy, fz, fA, bB, fB, fC, cg, bC, bD, ch, fD, ci, cj, bE int32
	var aw, ax, fE, fF, fG, fH, ck, j, k, cl, cm, fI, fJ, cn, fK, fL int32
	var fM, l, fN, aI, fO, fP, bF, fQ, fR, fS, s, fT, fU, fV, fW, fX int32
	var bG, co, cp, cq, cr, cs, fY, aJ, ct, cu, cv, cw, cx, fZ, bH, f0 int32
	var aK, cy, cz, f1, f2, f3, cA, bI, x, f4, f5, aZ, a0, cB, cC, cD int32
	var cE, ay, cF, aL, cG, cH, e, cI, cJ, bJ, cK, cL, cM, cN, f6, cO int32
	var f7, cP, f8, f9, n, cQ, ga, gb, c, cR, bK, cS, cT, cU, bL, gc int32
	var gd, ge, gf, cV, cW, cX, cY, bM, gg, gh, d, cZ, c0, c1, gi, c2 int32
	var gj, gk, gl, gm, c3, gn, gp, c4, gq, c5, c6, c7, c8, U, c9, da int32
	var gr, gs, bN, bO, db, dc, gt, a1, a2, aM, bP, bQ, t, dd, de, az int32
	var f, g, bR, gu, y, df, dg, dh, aN, di, dj, dk, gv, dl, gw, dm int32
	var gx, gy, q, bS, dn, do, dp, dq, gz, gA, gB, gC, o, dr, ds, dt int32
	var du, gD, gE, aA, dv, bT, dw, dx, dy, dz, gF, dA, dB, dC, dD, dE int32
	var dF, dG, bU, aO, dH, gG, gH, aP, dI, dJ, dK, dL, dM, a3, gI, h int32
	var dN, dO, dP, gJ, gK, bV, a4, dQ, dR, dS, dT, i, gL, dU, gM, dV int32
	var gN, gO, V, bW, dW, dX, gP, gQ, gR, dY, dZ, d0, gS, gT, gU, gV int32
	var d1, gW, d2, gX, gY, p, d3, gZ, g0, g1, g2, d4, d5, d6, d7, d8 int32
	var d9, g3, g4, ea, g5, g6, g7, z, g8, eb, g9, ec, ha, hb, W, ed int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, hc, hd, A, he, en, hf, eo int32
	var hg, hh, a5, ep, eq, a6, er, es, hi, hj, B, hk, et, hl, eu, hm int32
	var hn, a7, ev, ew, a8, ex, ey, ez, eA, eB, a9, eC, eD, aB, aC, eE int32
	var ho, bX, hp, aQ, eF, eG, hq, hr, hs, eH, u, ht, eI, hu, eJ, hv int32
	var hw, aR, ba, eK, eL, eM, eN, bY, eO, eP, eQ, eR, eS, aS, aT, bb int32
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, C, D, r, E, F, G int32
	var H, I, J, K, L, eT, eU, aU, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var eV, eW, b7, aD, aE, aF, aG, bc, bd, be, bf, bg, b8, ah, ai, aj int32
	var ak, al, am, an, ao, eX, v, ap, aq, ar, as, at, aH, au, av, w int32
	var bh, eY, eZ, bi, e0, e1, e2, e3, e4, e5, e6, b9, bj, bk, bl, bm int32
	var bn, bo, bp, bq, e7, e8, N, O, P, Q, R, S, T, e9, fa, fb int32
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, br, fl, fm, bs, fn, fo, aV int32
	var bt, hx, hy, hz, bu, fp, fq, bv, fr, fs, ft, aW int32
	var hA int64
	_, _, _ = fA, gl, hz
	fu = m.G0
	b = fu - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ca = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fv
	hA = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hA
	if l3 == 0 {
		goto H
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aX < 0 {
		goto g
	}
	if aX == 0 {
		goto H
	}
	cb = l1 + l2<<2
	switch l2 {
	case 0:
		goto aw
	case 1:
		goto I
	case 2:
		goto ax
	default:
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aY + 20280
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aY + 21592
	fy = m.G15
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_Format(m, fz, aY+102398, b+16)
	a = m.M
h:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bv == 0 {
		goto o
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fr {
		goto o
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fs
	if fs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
o:
	ft = m.G1
	Fn8113(m, ft+20256, 265, ft+2298)
	a = m.M
	aW = 0
i:
	m.G0 = b + 112
	return aW
g:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bu == 0 {
		goto h
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fp {
		goto h
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fq
	if fq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt + 20280
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt + 21592
	hx = m.G15
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_Format(m, hy, bt+102398, b+48)
	a = m.M
	goto g
az:
	aV = aw + 2
	goto d
aA:
	aV = aw + 3
	goto d
j:
	j = *(*int32)(unsafe.Add(a, uint32(b)+80))
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fI = m.G9
	fJ = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[78])))
	if cm == fI {
		goto aB
	}
	fK = m.G33
	if cm != fK {
		goto aC
	}
aB:
	fL = Fn8354(m, k, cn)
	a = m.M
	l = fL
aD:
	if l != 0 {
		goto aE
	}
	eW = 267
aF:
	b7 = 0
	aD = b7
	aE = b7
	aF = b7
	aG = eW
e:
	bc = aD
	bd = aE
	be = 0
	bf = aF
	bg = aG
p:
	b8 = 0
	ah = bc
	ai = b8
	aj = bd
	ak = be
	al = bf
	am = bg
	an = b8
	ao = b8
c:
	eX = 0
	v = eX
	ap = ah
	aq = ai
	ar = aj
	as = ak
	at = al
	aH = am
	au = an
	av = ao
	w = eX
f:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bh == 0 {
		goto q
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eY {
		goto q
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = eZ
	if eZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
q:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bi == 0 {
		goto r
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < e0 {
		goto r
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = e1
	if e1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
r:
	if w == 0 {
		goto s
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < e2 {
		goto s
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = e3
	if e3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if v == 0 {
		goto t
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e4 {
		goto t
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e5
	if e5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	e6 = m.G1
	Fn8113(m, e6+20256, aH, e6+2298)
	a = m.M
	b9 = 0
	if at == b9 {
		N = ap
		O = aq
		P = ar
		Q = b9
		R = as
		S = au
		T = av
		goto k
	}
	bj = ap
	bk = aq
	bl = ar
	bm = b9
	bn = as
	bo = at
	bp = au
	bq = av
aG:
	e7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < e7 {
		N = bj
		O = bk
		P = bl
		Q = bm
		R = bn
		S = bp
		T = bq
		goto k
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = e8
	if e8 != 0 {
		N = bj
		O = bk
		P = bl
		Q = bm
		R = bn
		S = bp
		T = bq
		goto k
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	N = bj
	O = bk
	P = bl
	Q = bm
	R = bn
	S = bp
	T = bq
k:
	if N == 0 {
		goto u
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e9 {
		goto u
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fa
	if fa != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	if P == 0 {
		goto v
	}
	fb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fb {
		goto v
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fc
	if fc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
v:
	if R == 0 {
		goto w
	}
	fd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fd {
		goto w
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fe
	if fe != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
w:
	if T == 0 {
		goto x
	}
	ff = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ff {
		goto x
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fg
	if fg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	if S == 0 {
		goto y
	}
	fh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fh {
		goto y
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fi
	if fi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	if O == 0 {
		goto z
	}
	fj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fj {
		goto z
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fk
	if fk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	br = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if br == 0 {
		goto A
	}
	fl = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fl {
		goto A
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fm
	if fm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
A:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bs == 0 {
		aW = Q
		goto i
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fn {
		aW = Q
		goto i
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fo
	if fo != 0 {
		aW = Q
		goto i
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	aW = Q
	goto i
J:
	cg = (2 - l2) & 3
	if cg == 0 {
		bE = l2
		goto aH
	}
	bC = l2
	bD = b + 80 + l2<<2
	ch = cg
aI:
	fD = *(*int32)(unsafe.Add(a, uint32(bD)))
	if fD == 0 {
		aV = bC
		goto d
	}
	ci = bC + 1
	cj = ch + -1
	if cj != 0 {
		bC = ci
		bD = bD + 4
		ch = cj
		goto aI
	}
	bE = ci
aH:
	if uint32(l2+1) < 3 {
		goto j
	}
	aw = bE
	ax = b + 80 + bE<<2
aJ:
	fE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if fE == 0 {
		aV = aw
		goto d
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if fF != 0 {
		goto aK
	}
	aV = aw + 1
	goto d
aw:
	bB = 0
	fB = m.G1
	fC = Fn8310(m, l3, cb, b+88, bB, b+80, l2, aX, fB+20280, bB)
	a = m.M
	if fC < bB {
		goto g
	}
	goto J
H:
	if l2 != 2 {
		goto ay
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	ce = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ce {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ce + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < cf {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = cf + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	goto j
I:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cd {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cd + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx
	by = 0
	fw = m.G1
	fx = Fn8310(m, l3, cb, b+88, by, b+80, l2, aX, fw+20280, by)
	a = m.M
	if fx < by {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto J
ax:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < cc {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = cc + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw
	goto I
aK:
	fG = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if fG == 0 {
		goto az
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	if fH == 0 {
		goto aA
	}
	ck = aw + 4
	if ck != 2 {
		aw = ck
		ax = ax + 16
		goto aJ
	}
	goto j
aC:
	fM = m.Env.PyObject_GetItem(m, k, cn)
	a = m.M
	l = fM
	goto aD
aE:
	fN = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[79])))
	fO = m.G5
	if aI != fO {
		goto aP
	}
	fP = m.G5
	if l != fP {
		goto l
	}
	aJ = 1
m:
	ct = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ct {
		goto K
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cu
	if cu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	if aJ != 0 {
		goto aQ
	}
	cv = 0
	aB = cv
	aC = cv
aR:
	eE = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[80])))
	bX = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[81])))
	hp = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, ho, bX, hp)
	a = m.M
	if aQ == 0 {
		goto aS
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eF {
		u = aQ
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eF + 1
	u = aQ
L:
	ht = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[82])))
	hu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(hu)+72))
	if eJ == 0 {
		goto aT
	}
	hv = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, u, eI)
	a = m.M
	aR = hv
aU:
	if aR != 0 {
		goto aV
	}
	ba = 0
	bZ = u
	b0 = aB
	b1 = aC
	b2 = ba
	b3 = ba
	b4 = 281
	b5 = ba
	b6 = ba
M:
	eV = 0
	v = bZ
	ap = b0
	aq = eV
	ar = b1
	as = b2
	at = b3
	aH = b4
	au = b5
	av = b6
	w = eV
	goto f
N:
	aD = aB
	aE = aC
	aF = 0
	aG = 281
	goto e
aW:
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = bY
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = aR
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	N = aB
	O = aU
	P = aC
	Q = aT
	R = aU
	S = aU
	T = aU
	goto k
a:
	eT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eT {
		goto O
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eU
	if eU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	v = C
	ap = D
	aq = K
	ar = E
	as = F
	at = G
	aH = H
	au = I
	av = J
	w = L
	goto f
b:
	C = X
	D = Y
	r = Z
	E = aa
	F = ab
	G = ac
	H = ad
	I = ae
	J = af
	K = ag
	L = 0
	goto a
aX:
	aT = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	if aT != 0 {
		goto aW
	}
	bb = 0
	X = bY
	Y = aB
	Z = aR
	aa = aC
	ab = bb
	ac = eN
	ad = eM
	ae = bb
	af = bb
	ag = bb
	goto b
P:
	aS = 0
	X = aS
	Y = eO
	Z = eP
	aa = eQ
	ab = aS
	ac = eR
	ad = eS
	ae = aS
	af = aS
	ag = aS
	goto b
aY:
	fY = m.Env.PyUnicode_Equal(m, l, aI)
	a = m.M
	aJ = base.B2i32(fY != 0)
	goto m
l:
	s = m.Env.PyObject_RichCompare(m, l, aI, int32(2))
	a = m.M
	if s != 0 {
		goto aZ
	}
	cr = 0
a0:
	cs = 0
	eO = cs
	eP = l
	eQ = cs
	eR = cr
	eS = 267
	goto P
aP:
	bF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	fQ = m.G22
	if bF == fQ {
		goto l
	}
	fR = m.G25
	if bF != fR {
		goto a1
	}
	if l != aI {
		goto l
	}
	aJ = 1
	goto m
a1:
	fS = m.G11
	if bF != fS {
		goto l
	}
	if l != aI {
		goto aY
	}
	aJ = 1
	goto m
aZ:
	fT = m.G23
	if s == fT {
		goto Q
	}
	fU = m.G24
	if s == fU {
		goto Q
	}
	fV = m.G5
	if s != fV {
		goto a2
	}
Q:
	fW = m.G23
	bG = base.B2i32(s == fW)
a3:
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < co {
		goto R
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cp
	if cp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	cq = 0
	if cq <= bG {
		aJ = bG
		goto m
	}
	cr = cq
	goto a0
a2:
	fX = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	bG = fX
	goto a3
aQ:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cw
	cx = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[80])))
	bH = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[83])))
	f0 = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, fZ, bH, f0)
	a = m.M
	if aK == cw {
		goto a4
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cy {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cy + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	x = aK
a6:
	f4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	f5 = m.G28
	if f4 == f5 {
		goto a7
	}
	ay = 0
	cF = -2147483647
	aL = x
	cG = b + 92
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ay
	cH = 0
	e = Fn8111(m, aL, cG, cF, cH)
	a = m.M
	if ay == cH {
		goto B
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cI {
		goto B
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cJ
	if cJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
B:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bJ
	cK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < cK {
		goto S
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = cL
	if cL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if e != 0 {
		goto a9
	}
	cM = bJ
ba:
	cN = 0
	aD = cN
	aE = cN
	aF = cM
	aG = 268
	goto e
a9:
	f6 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[84])))
	f7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(f7)+72))
	if cP == 0 {
		goto bb
	}
	f8 = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, j, cO)
	a = m.M
	n = f8
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = n
	if n == 0 {
		eD = bJ
		goto T
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cQ {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cQ + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	ga = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	c = m.Env.PyObject_VectorcallMethod(m, gb, b+88, int32(-2147483646), int32(0))
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(n)))
	if cR < 1073741824 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
C:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	if c == bL {
		eD = bL
		goto T
	}
	gc = m.G23
	if c == gc {
		goto U
	}
	gd = m.G24
	if c == gd {
		goto U
	}
	ge = m.G5
	if c != ge {
		goto bf
	}
U:
	gf = m.G23
	cX = base.B2i32(c == gf)
bg:
	if cX == 0 {
		aB = e
		aC = c
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cY + 1
bh:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bM
	gg = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	d = m.Env.PyObject_VectorcallMethod(m, gh, b+88, int32(-2147483647), bM)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cZ {
		goto V
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c0
	if c0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if d != 0 {
		goto bi
	}
	aD = e
	aE = c
	aF = bM
	aG = 271
	goto e
a4:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto W
	}
	f1 = m.G17
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = m.Env.PyErr_GivenExceptionMatches(m, cz, f2)
	a = m.M
	if f3 != 0 {
		goto bj
	}
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cA
	cM = cA
	goto ba
W:
	bI = Fn8120(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	if bI != 0 {
		x = bI
		goto a6
	}
	eW = 268
	goto aF
bj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
a7:
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cB {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cB + 1
bk:
	cC = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cC {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cC + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a0
	cD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cD {
		goto X
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cE
	if cE != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
X:
	ay = aZ
	cF = 2
	aL = a0
	cG = b + 88
	goto a8
bb:
	f9 = m.Env.PyObject_GetAttr(m, j, cO)
	a = m.M
	n = f9
	goto bc
T:
	aD = e
	aE = 0
	aF = eD
	aG = 269
	goto e
be:
	bK = cR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cT = bK
bn:
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cU
	if cU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto C
bm:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cS {
		goto C
	}
	cT = cS
	goto bn
bf:
	cV = 0
	cW = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cV <= cW {
		cX = cW
		goto bg
	}
	aD = e
	aE = c
	aF = cV
	aG = 270
	goto e
bi:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c1
	gi = m.G5
	if d == gi {
		c2 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = c2 + 16104
		gj = m.G4
		gk = *(*int32)(unsafe.Add(a, uint32(gj)))
		gl = m.Env.PyErr_Format(m, gk, c2+102649, b)
		a = m.M
		gm = m.G5
		bc = e
		bd = c
		be = gm
		bf = c1
		bg = 272
		goto p
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gn = m.G9
	gp = m.G1
	if c3 == gn {
		goto bo
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[87])))
	gq = m.G33
	if c3 != gq {
		goto bp
	}
bo:
	c5 = m.Env.PyDict_Size(m, d)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c6 <= 1073741823 {
		goto bq
	}
	aM = d
	bP = c5
	bQ = 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	if aM != 0 {
		t = aM
		dd = bP
		de = bQ
		goto Z
	}
	bc = e
	bd = c
	be = d
	bf = 0
	bg = 272
	goto p
Z:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	f = az
	g = az
br:
	bR = 0
	gu = Fn8357(m, t, dd, b+100, b+108, b+104, de)
	a = m.M
	switch gu + 1 {
	case 0:
		C = bR
		D = e
		r = t
		E = c
		F = d
		G = az
		H = 272
		I = f
		J = g
		K = bR
		L = bR
		goto a
	case 1:
		goto bs
	default:
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if g == 0 {
		goto D
	}
	df = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < df {
		goto D
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dg
	if dg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dh
	aN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if f == dh {
		goto E
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < di {
		goto E
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dj
	if dj != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dk
	gv = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[88])))
	gw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(gw)+72))
	if dm == dk {
		goto bt
	}
	gx = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, j, dl)
	a = m.M
	q = gx
bu:
	bS = 273
	if q == 0 {
		goto aa
	}
	dn = *(*int32)(unsafe.Add(a, uint32(q)+4))
	do = *(*int32)(unsafe.Add(a, uint32(dn)+52))
	dp = *(*int32)(unsafe.Add(a, uint32(dn)+56))
	if dp == 0 {
		goto ab
	}
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	if dq == 0 {
		goto ab
	}
	gz = m.T0[dq].(func(*base.Module, int32, int32) int32)(m, q, y)
	a = m.M
	o = gz
ac:
	if o != 0 {
		goto bv
	}
	dr = 0
	C = dr
	D = e
	r = t
	E = c
	F = d
	G = az
	H = bS
	I = aN
	J = y
	K = dr
	L = q
	goto a
ad:
	t = U
	dd = 0
	de = c8
	goto Z
bp:
	if c4 == 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	c8 = 0
	U = m.Env.PyObject_VectorcallMethod(m, c4, b+88, int32(-2147483647), c8)
	a = m.M
	if U != 0 {
		goto bx
	}
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c9
	bc = e
	bd = c
	be = d
	bf = c9
	bg = 272
	goto p
bq:
	c7 = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = c6 + c7
	aM = d
	bP = c5
	bQ = c7
	goto Y
n:
	aM = a1
	bP = a2
	bQ = 0
	goto Y
bw:
	gt = m.Env.PyObject_GetIter(m, d)
	a = m.M
	a1 = gt
	a2 = 0
	goto n
bx:
	da = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gr = m.G29
	if da == gr {
		goto ad
	}
	gs = m.G12
	if da == gs {
		goto ad
	}
	bN = m.Env.PyObject_GetIter(m, U)
	a = m.M
	bO = 0
	db = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < db {
		a1 = bN
		a2 = bO
		goto n
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dc
	if dc != 0 {
		a1 = bN
		a2 = bO
		goto n
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	a1 = bN
	a2 = bO
	goto n
aa:
	eC = 0
	X = eC
	Y = e
	Z = t
	aa = c
	ab = d
	ac = az
	ad = bS
	ae = aN
	af = y
	ag = eC
	goto b
bs:
	dD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dD {
		goto ae
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dE
	if dE != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ae:
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	dG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dG {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = dG + 1
by:
	bU = 274
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO != 0 {
		goto bz
	}
	ah = e
	ai = 0
	aj = c
	ak = d
	al = dF
	am = bU
	an = f
	ao = g
	goto c
bt:
	gy = m.Env.PyObject_GetAttr(m, j, dl)
	a = m.M
	q = gy
	goto bu
ab:
	if do == 0 {
		goto bA
	}
	gA = *(*int32)(unsafe.Add(a, uint32(do)+12))
	if gA != 0 {
		gB = Fn8121(m, q, y)
		a = m.M
		o = gB
		goto ac
	}
bA:
	gC = Fn8122(m, q, y)
	a = m.M
	o = gC
	goto ac
bv:
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ds {
		goto af
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dt
	if dt != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
af:
	du = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < du {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = du + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	aA = m.Env.PyObject_VectorcallMethod(m, gE, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	dv = *(*int32)(unsafe.Add(a, uint32(o)))
	if dv < 1073741824 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
F:
	if aA == 0 {
		goto aa
	}
	dz = 0
	gF = m.Env.PyObject_SetItem(m, d, y, aA)
	a = m.M
	if dz <= gF {
		goto bD
	}
	dA = 0
	X = dA
	Y = e
	Z = t
	aa = c
	ab = d
	ac = dA
	ad = bS
	ae = aN
	af = y
	ag = dz
	goto b
bC:
	bT = dv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bT
	if bT == 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dx = bT
bF:
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dy
	if dy != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto F
bE:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dw {
		goto F
	}
	dx = dw
	goto bF
bD:
	dB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dB {
		goto ag
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dC
	if dC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	f = aN
	g = y
	goto br
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	dH = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	aP = m.Env.PyObject_VectorcallMethod(m, gH, b+88, int32(-2147483645), int32(0))
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dI {
		goto ah
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dJ
	if dJ != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dK = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dK {
		goto ai
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dL
	if dL != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ai:
	if aP == 0 {
		dM = 0
		ah = e
		ai = dM
		aj = c
		ak = d
		al = dM
		am = bU
		an = f
		ao = g
		goto c
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	gI = m.G9
	h = Fn8111(m, gI, b+92, -2147483647, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	dN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dN {
		goto aj
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dO
	if dO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aj:
	if h == 0 {
		ah = e
		ai = a3
		aj = c
		ak = d
		al = 0
		am = bU
		an = f
		ao = g
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dP {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dP + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	bV = 0
	a4 = m.Env.PyObject_VectorcallMethod(m, gK, b+88, int32(-2147483646), bV)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dQ {
		goto ak
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dR
	if dR != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ak:
	if a4 == 0 {
		bZ = bV
		b0 = e
		b1 = c
		b2 = d
		b3 = h
		b4 = 275
		b5 = f
		b6 = g
		goto M
	}
	dS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dS {
		goto al
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = dT
	if dT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
al:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		bZ = bV
		b0 = e
		b1 = c
		b2 = d
		b3 = h
		b4 = 276
		b5 = f
		b6 = g
		goto M
	}
	gL = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[93])))
	gM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(gM)+72))
	if dV == 0 {
		goto bH
	}
	gN = m.T0[dV].(func(*base.Module, int32, int32) int32)(m, j, dU)
	a = m.M
	V = gN
bI:
	bW = 276
	if V != 0 {
		goto bJ
	}
	dW = 0
	X = dW
	Y = e
	Z = i
	aa = c
	ab = d
	ac = h
	ad = bW
	ae = f
	af = g
	ag = dW
	goto b
bH:
	gO = m.Env.PyObject_GetAttr(m, j, dU)
	a = m.M
	V = gO
	goto bI
bJ:
	dX = 0
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[93])))
	gR = m.Env.PyDict_SetItem(m, i, gQ, V)
	a = m.M
	if gR < dX {
		X = V
		Y = e
		Z = i
		aa = c
		ab = d
		ac = h
		ad = bW
		ae = f
		af = g
		ag = dX
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dY {
		goto am
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dZ
	if dZ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
am:
	d0 = 0
	gS = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[90])))
	gU = m.Env.PyDict_SetItem(m, i, gT, h)
	a = m.M
	if !(d0 <= gU) {
		X = 0
		Y = e
		Z = i
		aa = c
		ab = d
		ac = h
		ad = bW
		ae = f
		af = g
		ag = d0
		goto b
	}
	gV = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[94])))
	gW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d2 = *(*int32)(unsafe.Add(a, uint32(gW)+72))
	if d2 == 0 {
		goto bK
	}
	gX = m.T0[d2].(func(*base.Module, int32, int32) int32)(m, j, d1)
	a = m.M
	p = gX
bL:
	d3 = 277
	if p == 0 {
		ah = e
		ai = i
		aj = c
		ak = d
		al = h
		am = d3
		an = f
		ao = g
		goto c
	}
	gZ = m.G23
	if p == gZ {
		goto an
	}
	g0 = m.G24
	if p == g0 {
		goto an
	}
	g1 = m.G5
	if p != g1 {
		goto bM
	}
an:
	g2 = m.G23
	d6 = base.B2i32(p == g2)
bN:
	d7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d7 {
		goto ao
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = d8
	if d8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ao:
	if d6 == 0 {
		goto ap
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	g3 = m.G9
	g4 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[95])))
	if d9 == g3 {
		goto bO
	}
	g5 = m.G33
	if d9 != g5 {
		goto bP
	}
bO:
	g6 = Fn8354(m, k, ea)
	a = m.M
	z = g6
bQ:
	if z == 0 {
		ah = e
		ai = i
		aj = c
		ak = d
		al = h
		am = d3
		an = f
		ao = g
		goto c
	}
	g8 = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[94])))
	g9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(g9)+72))
	if ec == 0 {
		goto bR
	}
	ha = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, j, eb)
	a = m.M
	W = ha
bS:
	ed = 277
	if W != 0 {
		goto bT
	}
	ee = 0
	C = ee
	D = e
	r = z
	E = c
	F = d
	G = h
	H = ed
	I = f
	J = g
	K = i
	L = ee
	goto a
bK:
	gY = m.Env.PyObject_GetAttr(m, j, d1)
	a = m.M
	p = gY
	goto bL
bM:
	d4 = 0
	d5 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if d4 <= d5 {
		d6 = d5
		goto bN
	}
	C = d4
	D = e
	r = p
	E = c
	F = d
	G = h
	H = 277
	I = f
	J = g
	K = i
	L = 0
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(a9)+20)) = i
	bj = e
	bk = i
	bl = c
	bm = a9
	bn = d
	bo = h
	bp = f
	bq = g
	goto aG
aq:
	*(*int32)(unsafe.Add(a, uint32(i))) = eA + 1
	a9 = eB
	goto G
bU:
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = a5
	ez = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= ez {
		a9 = a6
		goto G
	}
	eA = ez
	eB = a6
	goto aq
ap:
	es = 280
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[81])))
	B = Fn8110(m, hj)
	a = m.M
	if B == 0 {
		ah = e
		ai = i
		aj = c
		ak = d
		al = h
		am = es
		an = f
		ao = g
		goto c
	}
	hk = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[96])))
	hl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(hl)+72))
	if eu == 0 {
		goto bV
	}
	hm = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, B, et)
	a = m.M
	a7 = hm
bW:
	if a7 != 0 {
		goto bX
	}
	v = B
	ap = e
	aq = i
	ar = c
	as = d
	at = h
	aH = es
	au = f
	av = g
	w = 0
	goto f
bP:
	g7 = m.Env.PyObject_GetItem(m, k, ea)
	a = m.M
	z = g7
	goto bQ
bR:
	hb = m.Env.PyObject_GetAttr(m, j, eb)
	a = m.M
	W = hb
	goto bS
bT:
	ef = 0
	eg = m.Env.PySequence_Contains(m, W, z)
	a = m.M
	if !(ef <= eg) {
		C = W
		D = e
		r = z
		E = c
		F = d
		G = h
		H = ed
		I = f
		J = g
		K = i
		L = ef
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eh {
		goto ar
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ei
	if ei != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ar:
	ej = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ej {
		goto as
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ek
	if ek != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
as:
	if eg != 0 {
		goto ap
	}
	el = 0
	em = 278
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[81])))
	A = Fn8110(m, hd)
	a = m.M
	if A == 0 {
		v = 0
		ap = e
		aq = i
		ar = c
		as = d
		at = h
		aH = em
		au = f
		av = g
		w = el
		goto f
	}
	he = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[97])))
	hf = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(hf)+72))
	if eo == 0 {
		goto bY
	}
	hg = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, A, en)
	a = m.M
	a5 = hg
bZ:
	if a5 == 0 {
		v = A
		ap = e
		aq = i
		ar = c
		as = d
		at = h
		aH = em
		au = f
		av = g
		w = el
		goto f
	}
	ep = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ep {
		goto at
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eq
	if eq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
at:
	a6 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a6 != 0 {
		goto bU
	}
	er = 0
	C = er
	D = e
	r = a5
	E = c
	F = d
	G = h
	H = 278
	I = f
	J = g
	K = i
	L = er
	goto a
bY:
	hh = m.Env.PyObject_GetAttr(m, A, en)
	a = m.M
	a5 = hh
	goto bZ
bV:
	hn = m.Env.PyObject_GetAttr(m, B, et)
	a = m.M
	a7 = hn
	goto bW
bX:
	ev = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ev {
		goto au
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ew
	if ew != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	a8 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if a8 == 0 {
		ex = 0
		C = ex
		D = e
		r = a7
		E = c
		F = d
		G = h
		H = 280
		I = f
		J = g
		K = i
		L = ex
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+16)) = a7
	ey = *(*int32)(unsafe.Add(a, uint32(i)))
	if ey < 1073741824 {
		eA = ey
		eB = a8
		goto aq
	}
	a9 = a8
	goto G
aS:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto b0
	}
	hq = m.G17
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_GivenExceptionMatches(m, eG, hr)
	a = m.M
	if hs == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	eH = Fn8120(m, bX)
	a = m.M
	if eH == 0 {
		goto N
	}
	u = eH
	goto L
aT:
	hw = m.Env.PyObject_GetAttr(m, u, eI)
	a = m.M
	aR = hw
	goto aU
aV:
	eK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eK {
		goto av
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eL
	if eL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
av:
	eM = 281
	eN = 0
	bY = m.Env.PyDict_New(m)
	a = m.M
	if bY != 0 {
		goto aX
	}
	eO = aB
	eP = aR
	eQ = aC
	eR = eN
	eS = eM
	goto P
}
func Fn9081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, bO, b, bP, S, T, an, U, bQ, bR, p, E, bS, bT, bU, F int32
	var ao, c, V, ap, aq, bV, bW, d, ar, as, W, X, bX, bY, bZ, b0 int32
	var G, b1, b2, b3, at, au, av, aw, ax, q, ay, az, aA, b4, b5, aB int32
	var i, aC, aD, aE, z, Y, e, aF, b6, r, b7, Z, s, b8, aG, aa int32
	var aH, ab, aI, b9, A, l, n, B, aJ, ca, cb, cc, aK, aL, aM, aN int32
	var cd, ce, cf, cg, f, ch, ci, aO, aP, ac, cj, ad, H, aQ, t, aR int32
	var I, ae, aS, aT, aU, aV, aW, aX, aY, aZ, ck, cl, w, a0, a1, cm int32
	var a2, a3, cn, J, a4, co, cp, cq, cr, cs, a5, ct, a6, cu, cv, K int32
	var cw, a7, a8, cx, cy, x, a9, ba, cz, bb, bc, cA, bd, be, cB, cC int32
	var af, bf, bg, cD, L, bh, cE, cF, cG, cH, cI, bi, cJ, bj, cK, cL int32
	var u, cM, bk, cN, cO, cP, cQ, y, bl, bm, cR, bn, bo, cS, bp, cT int32
	var bq, ag, cU, cV, cW, cX, cY, br, bs, bt, cZ, c0, ah, bu, bv, v int32
	var bw, bx, ai, by, bz, aj, bA, bB, N, bC, bD, C, g, h, O, bE int32
	var bF, P, ak, Q, bG, bH, bI, al, j, k, bJ, bK, o, R, bL, bM int32
	var bN, D int32
	var c1 int64
	_, _, _, _, _ = bU, b3, cc, cq, cG
	am = 0
	bO = m.G0
	b = bO - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	bP = m.G1
	c1 = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c1
	if l3 == am {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto c
	}
	if S == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 6313
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 102944
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, G+102398, b+48)
	a = m.M
c:
	bN = m.G1
	Fn8996(m, bN+6246, 155, bN+2734)
	a = m.M
	D = 0
f:
	m.G0 = b + 128
	return D
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if R == 0 {
		D = o
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bL {
		D = o
		goto f
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bM
	if bM != 0 {
		D = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	D = o
	goto f
b:
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		o = k
		goto e
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		o = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = k
	goto e
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Q == 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bG {
		goto i
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bH
	if bH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	bI = m.G1
	Fn8996(m, bI+6246, ak, bI+2734)
	a = m.M
	al = 0
	if P == al {
		o = al
		goto e
	}
	j = P
	k = al
	goto b
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if O == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	P = g
	ak = h
	goto h
q:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax != 0 {
		goto N
	}
	if 1073741823 < q {
		goto r
	}
	ay = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
O:
	aA = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	aB = 0
	i = m.Env.PyObject_VectorcallMethod(m, b5, b+104, int32(-2147483646), aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	if i == aE {
		g = aB
		h = X
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		e = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
	if z == 1073741823 {
		e = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z == 0 {
		Y = i
		goto t
	}
	e = i
d:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	b6 = m.G5
	if e == b6 {
		goto P
	}
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	Z = b7
Q:
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	if s == 0 {
		goto R
	}
	b8 = m.G5
	if s != b8 {
		goto S
	}
R:
	aG = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aG != 0 {
		Z = aG
		goto Q
	}
	aa = 0
	A = aa
	l = aa
	n = aa
T:
	B = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if B != 0 {
		goto U
	}
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ + 46039
	ca = m.G18
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, aJ+55644, b+32)
	a = m.M
V:
	bq = 0
W:
	Fn8974(m, bq)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	cU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn8974(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	cV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn8974(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	cW = m.G31
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = Fn9082(m, r, cX)
	a = m.M
	if cY != 0 {
		goto X
	}
	Fn9083(m, r, l, A, n)
	a = m.M
	C = 159
g:
	g = e
	h = C
	goto a
Y:
	av = 0
	aw = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aw < av {
		g = av
		h = X
		goto a
	}
	ax = aw
	goto q
Z:
	if p == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	V = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
aa:
	aq = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bW, b+104, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	X = 156
	if d == W {
		g = W
		h = X
		goto a
	}
	bX = m.G23
	if d == bX {
		goto v
	}
	bY = m.G24
	if d == bY {
		goto v
	}
	bZ = m.G5
	if d != bZ {
		goto Y
	}
v:
	b0 = m.G23
	ax = base.B2i32(d == b0)
	goto q
o:
	if l2 != 1 {
		goto M
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ao + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	c = F
	goto k
p:
	U = 0
	bQ = m.G1
	bR = Fn9058(m, l3, l1+l2<<2, b+104, U, b+100, l2, S, bQ+6313, U)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bR < U {
		goto Z
	}
	if l2 != 0 {
		c = p
		goto k
	}
	if p != 0 {
		c = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E + 6313
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E + 102944
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, E+102398, b+80)
	a = m.M
	goto c
L:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	goto p
t:
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	e = Y
	goto d
N:
	if !(q < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
		e = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	if q == 1073741823 {
		e = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		e = d
		goto d
	}
	Y = d
	goto t
P:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aY + 1
ad:
	aZ = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	w = m.Env.PyObject_VectorcallMethod(m, cl, b+104, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cm = m.G5
	if w != 0 {
		goto ae
	}
	g = cm
	h = 162
	goto a
S:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aH + 1
af:
	ab = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI + 1
ag:
	b9 = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	A = s
	l = ab
	n = b9
	goto T
U:
	aK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+52))
	aM = *(*int32)(unsafe.Add(a, uint32(aK)+56))
	if aM == 0 {
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if aN == 0 {
		goto x
	}
	cd = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, B, e)
	a = m.M
	f = cd
y:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	if f == 0 {
		goto V
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ci = m.G11
	if ch != ci {
		goto ah
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO <= 1073741823 {
		goto ai
	}
	t = f
l:
	aR = *(*int32)(unsafe.Add(a, uint32(r)+92))
	I = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = A
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	if I == ae {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if n == 0 {
		j = e
		k = t
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		j = e
		k = t
		goto b
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	if aX != 0 {
		j = e
		k = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = e
	k = t
	goto b
x:
	if aL == 0 {
		goto aj
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if ce != 0 {
		cf = Fn9075(m, B, e)
		a = m.M
		f = cf
		goto y
	}
aj:
	cg = Fn9076(m, B, e)
	a = m.M
	f = cg
	goto y
z:
	if 1073741823 < ad {
		t = H
		goto l
	}
	aQ = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		t = H
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	t = H
	goto l
ah:
	ac = m.Env.PyObject_Str(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	if ac == 0 {
		bq = f
		goto W
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = cj
	H = ac
	goto z
ai:
	aP = aO + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	ad = aP
	H = f
	goto z
ae:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		goto A
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a3
	if a3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cn = m.G5
	if w == cn {
		goto ak
	}
	J = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if J != 0 {
		goto al
	}
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4 + 46674
	co = m.G18
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, a4+55644, b+16)
	a = m.M
	cr = m.G5
	g = cr
	h = 163
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cT = m.G5
	j = cT
	k = bp
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
am:
	a8 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	x = m.Env.PyObject_VectorcallMethod(m, cy, b+104, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto C
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cz = m.G5
	if x != 0 {
		goto an
	}
	g = cz
	h = 164
	goto a
al:
	cs = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[104])))
	ct = *(*int32)(unsafe.Add(a, uint32(J)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if a6 == 0 {
		goto ao
	}
	cu = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, J, a5)
	a = m.M
	K = cu
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	cw = m.G5
	if K != 0 {
		bp = K
		goto B
	}
	g = cw
	h = 163
	goto a
ao:
	cv = m.Env.PyObject_GetAttr(m, J, a5)
	a = m.M
	K = cv
	goto ap
an:
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto D
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cA = m.G5
	if x == cA {
		goto aq
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
ar:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	af = m.Env.PyObject_VectorcallMethod(m, cC, b+104, int32(-2147483647), be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cD = m.G5
	if af != 0 {
		bp = af
		goto B
	}
	g = cD
	h = 165
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if L == 0 {
		bh = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bh + 46674
		cE = m.G18
		cF = *(*int32)(unsafe.Add(a, uint32(cE)))
		cG = m.Env.PyErr_Format(m, cF, bh+55644, b)
		a = m.M
		cH = m.G5
		g = cH
		h = 167
		goto a
	}
	cI = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[105])))
	cJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if bj == 0 {
		goto as
	}
	cK = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, L, bi)
	a = m.M
	u = cK
at:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	cM = m.G5
	if u != 0 {
		goto au
	}
	P = cM
	ak = 167
	goto h
as:
	cL = m.Env.PyObject_GetAttr(m, L, bi)
	a = m.M
	u = cL
	goto at
au:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	cP = m.G35
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	y = Fn8991(m, cQ, b+108, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bl {
		goto F
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cR = m.G5
	if y == 0 {
		P = cR
		ak = 166
		goto h
	}
	Fn9071(m, y)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto G
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	if bo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cS = m.G5
	g = cS
	h = 166
	goto a
X:
	br = m.G1
	Fn8996(m, br+6246, 159, br+2734)
	a = m.M
	Fn9084(m, r, b+120, b+124, b+116)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bs + 1
av:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, c0, b+104, int32(-2147483647), bt)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ah == 0 {
		goto aw
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+120))
	by = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < by {
		goto J
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bz
	if bz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	Fn9083(m, r, l, A, n)
	a = m.M
	if e != 0 {
		j = e
		k = ah
		goto b
	}
	o = ah
	goto e
aw:
	Fn9083(m, r, l, A, n)
	a = m.M
	N = 161
	if v == 0 {
		C = N
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		C = N
		goto g
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	if bD != 0 {
		C = N
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	C = N
	goto g
}
func Fn10591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gB, b, da, gC, b4, b5, db, b6, dc, b7, gD, gE, dd, gF, bb, de int32
	var b8, gG, bc, gH, gI, gJ, bd, df, dg, be, dh, b9, ca, di, gK, bf int32
	var dj, c, d, dk, cb, gL, gM, gN, gO, dl, gP, gQ, dm, gR, gS, ay int32
	var Y, gT, dn, do, dp, gU, gV, gW, bg, dq, dr, ds, bh, dt, du, Z int32
	var dv, gX, gY, gZ, g0, dw, dx, dy, g1, cc, dz, g2, g3, dA, g4, g5 int32
	var dB, dC, g6, g7, h, g8, dD, g9, dE, cd, ha, hb, ce, dF, hc, hd int32
	var he, hf, dG, dH, bi, dI, dJ, dK, dL, az, n, dM, hg, hh, dN, dO int32
	var dP, cf, bj, dQ, hi, dR, cg, i, bk, j, t, hj, hk, dS, hl, ch int32
	var dT, ci, dU, cj, dV, ck, dW, dX, hm, hn, ho, dY, dZ, d0, d1, d2 int32
	var hp, bl, d3, d4, d5, d6, o, bm, d7, d8, hq, hr, d9, hs, cl, ea int32
	var ht, hu, eb, e, ec, ed, hv, cm, hw, aA, ee, ef, hx, hy, hz, eg int32
	var G, aB, cn, eh, ei, hA, hB, p, ej, ek, el, em, co, hC, hD, hE int32
	var hF, en, eo, bn, ep, eq, er, es, cp, hG, hH, et, eu, ev, ew, hI int32
	var cq, hJ, aC, ex, ey, hK, hL, hM, ez, u, hN, hO, cr, cs, eA, eB int32
	var eC, eD, eE, aD, aa, eF, f, eG, eH, eI, eJ, aE, bo, eK, eL, bp int32
	var ct, hP, hQ, hR, eM, eN, hS, hT, H, hU, hV, eO, bq, eP, eQ, eR int32
	var hW, cu, hX, aF, eS, eT, hY, hZ, h0, eU, v, h1, eV, h2, eW, h3 int32
	var h4, q, cv, eX, eY, aG, aH, aI, aJ, aK, cw, eZ, e0, e1, e2, e3 int32
	var e4, e5, e6, h5, h6, cx, cy, e7, e8, e9, fa, ab, aL, fb, fc, k int32
	var fd, fe, ff, fg, fh, fi, cz, g, aM, fj, h7, fk, h8, h9, cA, ia int32
	var ib, fl, ic, fm, id, ie, ig, ih, x, fn, fo, fp, fq, r, fr, ii int32
	var fs, ft, fu, fv, y, z, fw, ij, ik, il, fx, fy, im, in, fz, fA int32
	var fB, br, bs, ac, fC, cB, io, ip, aN, iq, aO, fD, fE, fF, fG, fH int32
	var bt, cC, ir, is, it, fI, fJ, iu, iv, I, fK, fL, iw, ix, J, fM int32
	var fN, iy, cD, iz, cE, fO, fP, bu, fQ, fR, cF, fS, iA, iB, iC, iD int32
	var iE, fT, fU, ad, K, ae, af, ag, fV, fW, ah, ai, aj, ak, al, am int32
	var an, ao, ap, fX, fY, aP, aQ, aR, aS, aT, aU, aV, aW, aq, ar, as int32
	var at, au, av, aw, ax, cG, fZ, f0, bv, bw, bx, by, bz, bA, bB, bC int32
	var bD, cH, cI, cJ, cK, cL, cM, f1, cN, f2, f3, f4, f5, f6, f7, aX int32
	var aY, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, f8, f9, aZ, a0, a1, a2, a3, a4, a5, a6, bN, bO int32
	var bP, bQ, bR, bS, bT, bU, ga, gb, L, N, O, P, Q, R, S, gc int32
	var gd, bV, ge, gf, gg, gh, gi, gj, gk, gl, cY, cZ, c0, c1, c2, c3 int32
	var a7, a8, gm, A, B, C, D, E, F, gn, c4, c5, c6, c7, c8, c9 int32
	var bW, bX, bY, bZ, b0, b1, gp, gq, T, U, V, W, X, gr, gs, gt int32
	var gu, s, l, w, gv, gw, b2, gx, gy, b3, gz, gA, a9, ba int32
	var iF int64
	_, _, _, _ = gJ, gT, gW, iE
	gB = m.G0
	b = gB - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	da = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gC
	iF = *(*int64)(unsafe.Add(a, uint32(da)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = iF
	if l3 == 0 {
		goto M
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b4 < 0 {
		goto s
	}
	if b4 == 0 {
		goto M
	}
	switch l2 {
	case 0:
		goto N
	case 1:
		goto O
	case 2:
		goto aN
	default:
	}
aO:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 18898
	gT = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aP
	}
	dn = Y + 4913
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dn
	if l2 < 1 {
		goto aR
	}
	do = 2
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = do
	if l2 < 1 {
		goto aT
	}
	dp = Y + 21592
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dp
	gU = m.G15
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, Y+102398, b)
	a = m.M
h:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bg == 0 {
		goto t
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < dq {
		goto t
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = dr
	if dr != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
t:
	ds = m.G1
	Fn10340(m, ds+18885, 1096, ds+2409)
	a = m.M
	a9 = 0
	ba = b
i:
	m.G0 = ba + 96
	return a9
b:
	gv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gv {
		goto P
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gw
	if gw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
P:
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+72))
	if b2 == 0 {
		goto u
	}
	gx = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gx {
		goto u
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gy
	if gy != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
u:
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+76))
	if b3 == 0 {
		a9 = s
		ba = l
		goto i
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gz {
		a9 = s
		ba = l
		goto i
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gA
	if gA != 0 {
		a9 = s
		ba = l
		goto i
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	a9 = s
	ba = l
	goto i
j:
	if X == 0 {
		goto v
	}
	gr = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gr {
		goto v
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gs
	if gs != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
v:
	if T == 0 {
		s = U
		l = V
		w = W
		goto b
	}
	gt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gt {
		s = U
		l = V
		w = W
		goto b
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gu
	if gu != 0 {
		s = U
		l = V
		w = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	s = U
	l = V
	w = W
	goto b
Q:
	gp = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gp {
		T = bW
		U = bX
		V = bY
		W = b0
		X = b1
		goto j
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gq
	if gq != 0 {
		T = bW
		U = bX
		V = bY
		W = b0
		X = b1
		goto j
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	T = bW
	U = bX
	V = bY
	W = b0
	X = b1
	goto j
R:
	if c7 == 0 {
		T = c4
		U = c5
		V = c6
		W = c8
		X = c9
		goto j
	}
	bW = c4
	bX = c5
	bY = c6
	bZ = c7
	b0 = c8
	b1 = c9
	goto Q
a:
	gn = m.G1
	Fn10340(m, gn+18885, E, gn+2409)
	a = m.M
	c4 = A
	c5 = 0
	c6 = B
	c7 = C
	c8 = D
	c9 = F
	goto R
c:
	gm = 0
	A = a7
	B = b
	C = gm
	D = c
	E = a8
	F = gm
	goto a
w:
	A = cY
	B = c0
	C = cZ
	D = c1
	E = c2
	F = c3
	goto a
S:
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
	cY = 0
	cZ = gg
	c0 = gh
	c1 = gi
	c2 = gj
	c3 = gl
	goto w
x:
	gX = m.G23
	if d == gX {
		goto T
	}
	gY = m.G24
	if d == gY {
		goto T
	}
	gZ = m.G5
	if d != gZ {
		goto aV
	}
T:
	g0 = m.G23
	dy = base.B2i32(d == g0)
aW:
	if dy != 0 {
		goto aX
	}
	g1 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[109])))
	dz = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dz {
		s = cc
		l = b
		w = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dz + 1
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[109])))
	s = g3
	l = b
	w = c
	goto b
aY:
	bh = 0
	Fn10373(m, ay, bh, bh, bh)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dt {
		a7 = bh
		a8 = dm
		goto c
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = du
	Z = 0
	dv = 1102
	if du == Z {
		gg = Z
		gh = b
		gi = c
		gj = dv
		gk = ay
		gl = Z
		goto S
	}
	A = Z
	B = b
	C = Z
	D = c
	E = dv
	F = Z
	goto a
k:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dk + 1
aZ:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(cb)+84))
	gM = m.G26
	if cb == gM {
		goto x
	}
	if gL&134217728 != 0 {
		goto x
	}
	gN = m.G26
	gO = m.Env.PyType_IsSubtype(m, cb, gN)
	a = m.M
	if gO != 0 {
		goto x
	}
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dl
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gQ
	dm = 1102
	gR = m.G15
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	ay = Fn10330(m, gS, b+84, -2147483647)
	a = m.M
	if ay != 0 {
		goto aY
	}
	a7 = dl
	a8 = dm
	goto c
M:
	switch l2 + -1 {
	case 0:
		b9 = 0
		goto U
	case 1:
		goto a0
	default:
		goto aO
	}
s:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bd == 0 {
		goto h
	}
	df = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < df {
		goto h
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dg
	if dg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto h
N:
	b7 = 0
	gD = m.G1
	gE = Fn10470(m, l3, l1+l2<<2, b+80, b7, b+72, l2, b4, gD+18898, b7)
	a = m.M
	if gE < b7 {
		goto s
	}
	dd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dd != 0 {
		b8 = dd
		goto a1
	}
	gF = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[111])))
	de = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < de {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = de + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bb
	b8 = bb
a1:
	if l2 != 0 {
		c = b8
		goto k
	}
	gG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if gG != 0 {
		c = b8
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc + 18898
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc + 102944
	gH = m.G15
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_Format(m, gI, bc+102398, b+48)
	a = m.M
	goto s
O:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dc = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < dc {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = dc + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b6
	goto N
aN:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	db = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < db {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = db + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b5
	goto O
U:
	ca = *(*int32)(unsafe.Add(a, uint32(l1)))
	di = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < di {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = di + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ca
	if b9 != 0 {
		c = b9
		goto k
	}
	gK = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[111])))
	dj = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dj {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dj + 1
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	c = bf
	goto k
a0:
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dh {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = dh + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = be
	b9 = be
	goto U
aP:
	dn = Y + 5666
	goto aQ
aR:
	do = 1
	goto aS
aT:
	dp = Y + 102944
	goto aU
aV:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if dw <= dx {
		dy = dx
		goto aW
	}
	a7 = dw
	a8 = 1103
	goto c
aX:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+87)))
	if g4&16 == 0 {
		goto a8
	}
	g5 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[112])))
	dC = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if dC == 0 {
		goto a9
	}
	g6 = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, dB)
	a = m.M
	h = g6
ba:
	if h != 0 {
		goto bb
	}
	a7 = 0
	a8 = 1107
	goto c
l:
	if S == 0 {
		goto y
	}
	gc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gc {
		goto y
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gd
	if gd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
y:
	bV = 0
	if Q == bV {
		cY = bV
		cZ = L
		c0 = N
		c1 = O
		c2 = P
		c3 = R
		goto w
	}
	ge = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ge {
		cY = bV
		cZ = L
		c0 = N
		c1 = O
		c2 = P
		c3 = R
		goto w
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gf
	if gf != 0 {
		A = bV
		B = N
		C = L
		D = O
		E = P
		F = R
		goto a
	}
	gg = L
	gh = N
	gi = O
	gj = P
	gk = Q
	gl = R
	goto S
V:
	ga = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ga {
		L = bN
		N = bO
		O = bP
		P = bQ
		Q = bR
		R = bS
		S = bT
		goto l
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gb
	if gb != 0 {
		L = bN
		N = bO
		O = bP
		P = bQ
		Q = bR
		R = bS
		S = bT
		goto l
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	L = bN
	N = bO
	O = bP
	P = bQ
	Q = bR
	R = bS
	S = bT
	goto l
m:
	if a6 == 0 {
		L = aZ
		N = a0
		O = a1
		P = a2
		Q = a3
		R = a4
		S = a5
		goto l
	}
	bN = aZ
	bO = a0
	bP = a1
	bQ = a2
	bR = a3
	bS = a4
	bT = a5
	bU = a6
	goto V
W:
	f8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < f8 {
		aZ = bE
		a0 = bF
		a1 = bH
		a2 = bI
		a3 = bJ
		a4 = bK
		a5 = bL
		a6 = bM
		goto m
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = f9
	if f9 != 0 {
		aZ = bE
		a0 = bF
		a1 = bH
		a2 = bI
		a3 = bJ
		a4 = bK
		a5 = bL
		a6 = bM
		goto m
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	aZ = bE
	a0 = bF
	a1 = bH
	a2 = bI
	a3 = bJ
	a4 = bK
	a5 = bL
	a6 = bM
	goto m
X:
	if cR == 0 {
		aZ = cP
		a0 = cQ
		a1 = cS
		a2 = cT
		a3 = cU
		a4 = cV
		a5 = cW
		a6 = cX
		goto m
	}
	bE = cP
	bF = cQ
	bG = cR
	bH = cS
	bI = cT
	bJ = cU
	bK = cV
	bL = cW
	bM = cX
	goto W
d:
	Fn10302(m, aX)
	a = m.M
	cO = 0
	cP = cO
	cQ = b
	cR = n
	cS = c
	cT = 1110
	cU = cO
	cV = cO
	cW = az
	cX = aY
	goto X
Y:
	aX = o
	aY = i
	goto d
Z:
	f7 = 0
	bE = f2
	bF = b
	bG = f3
	bH = e
	bI = f4
	bJ = f7
	bK = f5
	bL = f7
	bM = f6
	goto W
aa:
	cN = 0
	f2 = cN
	f3 = d
	f4 = 1111
	f5 = cN
	f6 = cN
	goto Z
z:
	f1 = 0
	A = cL
	B = b
	C = f1
	D = e
	E = cM
	F = f1
	goto a
A:
	cL = cK
	cM = 1113
	goto z
B:
	A = cI
	B = b
	C = f
	D = e
	E = cJ
	F = 0
	goto a
C:
	bW = 0
	bX = eO
	bY = b
	bZ = f
	b0 = e
	b1 = 0
	goto Q
D:
	cI = cH
	cJ = 1118
	goto B
ab:
	f2 = f
	f3 = g
	f4 = 1120
	f5 = k
	f6 = 0
	goto Z
n:
	cP = bw
	cQ = bv
	cR = bx
	cS = by
	cT = bz
	cU = bA
	cV = bB
	cW = bC
	cX = bD
	goto X
o:
	cG = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fZ {
		bv = b
		bw = ar
		bx = as
		by = at
		bz = au
		bA = av
		bB = aw
		bC = ax
		bD = cG
		goto n
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f0
	if f0 != 0 {
		bv = b
		bw = ar
		bx = as
		by = at
		bz = au
		bA = av
		bB = aw
		bC = ax
		bD = cG
		goto n
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	bv = b
	bw = ar
	bx = as
	by = at
	bz = au
	bA = av
	bB = aw
	bC = ax
	bD = cG
	goto n
p:
	if aP != 0 {
		aq = aP
		ar = aQ
		as = aR
		at = aS
		au = aT
		av = aU
		aw = aV
		ax = aW
		goto o
	}
	bv = b
	bw = aQ
	bx = aR
	by = aS
	bz = aT
	bA = aU
	bB = aV
	bC = aW
	bD = 0
	goto n
q:
	fX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fX {
		aP = ai
		aQ = aj
		aR = ak
		aS = al
		aT = am
		aU = an
		aV = ao
		aW = ap
		goto p
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fY
	if fY != 0 {
		aP = ai
		aQ = aj
		aR = ak
		aS = al
		aT = am
		aU = an
		aV = ao
		aW = ap
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	aP = ai
	aQ = aj
	aR = ak
	aS = al
	aT = am
	aU = an
	aV = ao
	aW = ap
	goto p
bc:
	h5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h6 = m.G28
	if h5 == h6 {
		goto bd
	}
	ab = 0
	aL = q
	fb = -2147483647
	fc = b + 84
be:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	k = Fn10330(m, aL, fc, fb)
	a = m.M
	if ab == 0 {
		goto E
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fd {
		goto E
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fe
	if fe != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	ff = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ff {
		goto ac
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fg
	if fg != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ac:
	fh = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fh {
		goto ad
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fi
	if fi != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ad:
	cz = 0
	if k == cz {
		cH = cz
		goto D
	}
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto bf
	}
	A = cz
	B = b
	C = f
	D = e
	E = 1119
	F = k
	goto a
ae:
	e6 = 0
	ah = eZ
	ai = e0
	aj = e1
	ak = e2
	al = e3
	am = e4
	an = e6
	ao = e5
	ap = e6
	goto q
e:
	cw = 0
	eZ = aH
	e0 = cw
	e1 = aI
	e2 = cw
	e3 = aJ
	e4 = aK
	e5 = cw
	goto ae
f:
	ec = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ec {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ec + 1
bg:
	ed = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[113])))
	cm = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[114])))
	hw = *(*int32)(unsafe.Add(a, uint32(cm)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, hv, cm, hw)
	a = m.M
	if aA == 0 {
		goto bh
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ee {
		G = aA
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ee + 1
	G = aA
af:
	aB = Fn10501(m, G, e)
	a = m.M
	if aB != 0 {
		goto bi
	}
	cn = 0
	eZ = G
	e0 = cn
	e1 = cn
	e2 = d
	e3 = e
	e4 = 1111
	e5 = cn
	goto ae
ag:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = eb
	goto f
a8:
	az = 0
	n = m.Env.PyList_New(m, az)
	a = m.M
	if n == az {
		aX = az
		aY = az
		goto d
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hg = m.G12
	if dM == hg {
		goto bj
	}
	hh = m.G29
	if dM != hh {
		goto bk
	}
bj:
	dN = 0
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dO {
		cg = dN
		i = c
		bk = dN
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dO + 1
	dP = 0
	cg = dP
	i = c
	bk = dP
ah:
	j = 0
	t = cg
F:
	if bk != 0 {
		goto bl
	}
	hj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hk = m.G12
	dS = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hj != hk {
		goto bm
	}
	if dS <= t {
		goto r
	}
	hl = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(hl+t<<2)))
	dT = *(*int32)(unsafe.Add(a, uint32(ch)))
	if dT < 1073741824 {
		cj = ch
		dV = dT
		goto ai
	}
	ck = ch
aj:
	o = ck
	bm = t + 1
bn:
	if j == 0 {
		goto G
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d7 {
		goto G
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d8
	if d8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[115])))
	d9 = Fn10528(m, o, hr)
	a = m.M
	if d9 < 0 {
		goto Y
	}
	if d9 == 0 {
		j = o
		t = bm
		goto F
	}
	hs = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if hs <= cl {
		goto bo
	}
	ea = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ea {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ea + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cl + 1
	ht = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(ht+cl<<2))) = o
	j = o
	t = bm
	goto F
a9:
	g7 = m.Env.PyObject_GetAttr(m, c, dB)
	a = m.M
	h = g7
	goto ba
bb:
	g8 = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[116])))
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(g9)+64))
	if dE == 0 {
		goto bq
	}
	cd = 1107
	ha = m.G1
	hb = m.Env.Py_EnterRecursiveCall(m, ha+10679)
	a = m.M
	if hb == 0 {
		goto br
	}
	aH = h
	aI = 0
	aJ = c
	aK = cd
	goto e
ak:
	dI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dI {
		goto al
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dJ
	if dJ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
al:
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dK {
		e = bi
		goto f
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dL
	if dL == 0 {
		eb = bi
		goto ag
	}
	e = bi
	goto f
bq:
	dG = 0
	dH = m.Env.PyObject_Call(m, h, dD, dG)
	a = m.M
	if dH != 0 {
		bi = dH
		goto ak
	}
	aH = h
	aI = dG
	aJ = c
	aK = 1107
	goto e
br:
	ce = 0
	dF = m.T0[dE].(func(*base.Module, int32, int32, int32) int32)(m, h, dD, ce)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dF != 0 {
		bi = dF
		goto ak
	}
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc != 0 {
		aH = h
		aI = ce
		aJ = c
		aK = cd
		goto e
	}
	hd = m.G1
	he = m.G16
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	m.Env.PyErr_SetString(m, hf, hd+42561)
	a = m.M
	aH = h
	aI = ce
	aJ = c
	aK = cd
	goto e
bk:
	cf = 0
	bj = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if bj == cf {
		aX = cf
		aY = cf
		goto d
	}
	dQ = 0
	hi = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(hi)+112))
	if dR == dQ {
		aX = dQ
		aY = bj
		goto d
	}
	cg = -1
	i = bj
	bk = dR
	goto ah
r:
	dY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dY {
		goto am
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dZ
	if dZ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
am:
	if j == 0 {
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
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	hp = m.G10
	bl = Fn10330(m, hp, b+84, -2147483647)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d3 {
		goto an
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d4
	if d4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	if bl != 0 {
		goto bs
	}
	a7 = d2
	a8 = 1110
	goto c
bl:
	dW = m.T0[bk].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if dW != 0 {
		o = dW
		bm = t
		goto bn
	}
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto r
	}
	hm = m.G30
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = Fn10362(m, dX, hn)
	a = m.M
	if ho != 0 {
		goto bt
	}
	aX = j
	aY = i
	goto d
ai:
	*(*int32)(unsafe.Add(a, uint32(cj))) = dV + 1
	ck = cj
	goto aj
bm:
	if dS <= t {
		goto r
	}
	ci = *(*int32)(unsafe.Add(a, uint32(i+16+t<<2)))
	dU = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dU {
		ck = ci
		goto aj
	}
	cj = ci
	dV = dU
	goto ai
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
bs:
	d5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d5 {
		e = bl
		goto f
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d6
	if d6 != 0 {
		e = bl
		goto f
	}
	eb = bl
	goto ag
bo:
	hu = m.Env.PyList_Append(m, n, o)
	a = m.M
	if hu == 0 {
		j = o
		t = bm
		goto F
	}
	goto Y
bh:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto bu
	}
	hx = m.G17
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_GivenExceptionMatches(m, ef, hy)
	a = m.M
	if hz == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	eg = Fn10347(m, cm)
	a = m.M
	if eg == 0 {
		goto aa
	}
	G = eg
	goto af
bi:
	eh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eh {
		goto ao
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ei
	if ei != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	p = m.Env.PyObject_VectorcallMethod(m, hB, b+80, int32(-2147483646), int32(0))
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ej {
		goto ap
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ek
	if ek != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	el = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < el {
		goto aq
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = em
	if em != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aq:
	co = 0
	if p == 0 {
		cL = co
		cM = 1111
		goto z
	}
	hC = m.G23
	if p == hC {
		goto ar
	}
	hD = m.G24
	if p == hD {
		goto ar
	}
	hE = m.G5
	if p != hE {
		goto bv
	}
ar:
	hF = m.G23
	ep = base.B2i32(p == hF)
bw:
	eq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eq {
		goto as
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = er
	if er != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
as:
	if ep != 0 {
		goto bx
	}
	es = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < es {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = es + 1
by:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cp
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	et = m.Env.PyObject_VectorcallMethod(m, hH, b+80, int32(-2147483647), cp)
	a = m.M
	eu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eu {
		goto at
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ev
	if ev != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
at:
	if et == 0 {
		goto bz
	}
	s = et
	l = b
	w = e
	goto b
bv:
	en = 0
	eo = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if en <= eo {
		ep = eo
		goto bw
	}
	bn = 0
	aP = p
	aQ = en
	aR = bn
	aS = e
	aT = 1111
	aU = bn
	aV = bn
	aW = bn
	goto p
bx:
	ew = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[113])))
	cq = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[119])))
	hJ = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hI, cq, hJ)
	a = m.M
	if aC == 0 {
		goto bA
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ex {
		u = aC
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ex + 1
	u = aC
au:
	hN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hO = m.G28
	if hN == hO {
		goto bB
	}
	eE = b + 84
	aD = u
	aa = 0
	eF = -2147483647
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	f = Fn10330(m, aD, eE, eF)
	a = m.M
	if aa == 0 {
		goto I
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eG {
		goto I
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eH
	if eH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
I:
	eI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eI {
		goto av
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eJ
	if eJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
av:
	aE = 0
	if f == aE {
		cK = aE
		goto A
	}
	bo = m.Env.PyObject_Size(m, d)
	a = m.M
	if bo != -1 {
		goto bD
	}
	cI = aE
	cJ = 1114
	goto B
bz:
	cL = cp
	cM = 1112
	goto z
bA:
	ey = m.Env.PyErr_Occurred(m)
	a = m.M
	if ey == 0 {
		goto bE
	}
	hK = m.G17
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	hM = m.Env.PyErr_GivenExceptionMatches(m, ey, hL)
	a = m.M
	if hM == 0 {
		cK = co
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bE:
	ez = Fn10347(m, cq)
	a = m.M
	if ez == 0 {
		cK = co
		goto A
	}
	u = ez
	goto au
bB:
	cr = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < eA {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = eA + 1
bF:
	eB = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < eB {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = eB + 1
bG:
	eC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eC {
		goto aw
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eD
	if eD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aw:
	eE = b + 80
	aD = cr
	aa = cs
	eF = 2
	goto bC
bD:
	if 199999 < bo {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	eK = b + 84
	eL = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[120])))
	ct = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[121])))
	if ct != hP {
		goto bI
	}
	eM = 24
bJ:
	eN = *(*int32)(unsafe.Add(a, uint32(bp+eM)))
	if eN == 0 {
		goto ax
	}
	hS = m.T0[eN].(func(*base.Module, int32, int32, int32, int32) int32)(m, bp, eK, -2147483646, 0)
	a = m.M
	H = hS
bK:
	if H != 0 {
		goto bL
	}
	cI = 0
	cJ = 1115
	goto B
bH:
	eR = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[113])))
	cu = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[122])))
	hX = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, hW, cu, hX)
	a = m.M
	if aF == 0 {
		goto bM
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eS {
		v = aF
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = eS + 1
	v = aF
ay:
	h1 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[123])))
	h2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(h2)+72))
	if eW == 0 {
		goto bN
	}
	h3 = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, v, eV)
	a = m.M
	q = h3
bO:
	if q != 0 {
		goto bP
	}
	cv = 0
	bN = f
	bO = b
	bP = e
	bQ = 1118
	bR = cv
	bS = cv
	bT = cv
	bU = v
	goto V
ax:
	hT = m.Env.PyObject_VectorcallDict(m, bp, eK, int32(-2147483646), int32(0))
	a = m.M
	H = hT
	goto bK
bI:
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+85)))
	if hQ&8 == 0 {
		goto ax
	}
	hR = *(*int32)(unsafe.Add(a, uint32(ct)+28))
	eM = hR
	goto bJ
bL:
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[109])))
	eO = m.Env.PyUnicode_Join(m, hV, H)
	a = m.M
	if eO == 0 {
		bq = 0
		aq = H
		ar = f
		as = bq
		at = e
		au = 1115
		av = bq
		aw = bq
		ax = bq
		goto o
	}
	eP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eP {
		goto C
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eQ
	if eQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto C
bM:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT == 0 {
		goto bQ
	}
	hY = m.G17
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	h0 = m.Env.PyErr_GivenExceptionMatches(m, eT, hZ)
	a = m.M
	if h0 == 0 {
		cH = aE
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bQ:
	eU = Fn10347(m, cu)
	a = m.M
	if eU == 0 {
		cH = aE
		goto D
	}
	v = eU
	goto ay
bN:
	h4 = m.Env.PyObject_GetAttr(m, v, eV)
	a = m.M
	q = h4
	goto bO
bP:
	eX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eX {
		goto az
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eY
	if eY != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
az:
	aG = m.Env.PyLong_FromSsize_t(m, bo)
	a = m.M
	if aG != 0 {
		goto bc
	}
	aH = q
	aI = f
	aJ = e
	aK = 1118
	goto e
bd:
	cx = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(q)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < e7 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = e7 + 1
bR:
	e8 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < e8 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = e8 + 1
bS:
	e9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < e9 {
		goto aA
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fa
	if fa != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aA:
	ab = cy
	aL = cx
	fb = 2
	fc = b + 80
	goto be
bf:
	aM = m.Env.PyLong_FromSsize_t(m, bo)
	a = m.M
	if aM == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	fj = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h7
	fk = b + 80 | 4
	h8 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[121])))
	h9 = m.G51
	cA = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	if h8 != cA {
		goto bT
	}
	fl = 24
bU:
	ic = m.G51
	fm = *(*int32)(unsafe.Add(a, uint32(ic+fl)))
	if fm == 0 {
		goto aB
	}
	id = m.G51
	ie = m.T0[fm].(func(*base.Module, int32, int32, int32, int32) int32)(m, id, fk, -2147483645, 0)
	a = m.M
	x = ie
bV:
	fn = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fn {
		goto aC
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fo
	if fo != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aC:
	if x == 0 {
		goto ab
	}
	fp = 1120
	fq = 0
	r = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if r != 0 {
		goto bW
	}
	fr = 0
	ah = x
	ai = fr
	aj = f
	ak = g
	al = e
	am = fp
	an = fq
	ao = k
	ap = fr
	goto q
aB:
	ig = m.G51
	ih = m.Env.PyObject_VectorcallDict(m, ig, fk, int32(-2147483645), int32(0))
	a = m.M
	x = ih
	goto bV
bT:
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+85)))
	if ia&8 == 0 {
		goto aB
	}
	ib = *(*int32)(unsafe.Add(a, uint32(cA)+28))
	fl = ib
	goto bU
bW:
	ii = *(*int32)(unsafe.Add(a, uint32(r)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(ii)+112))
	if fs == 0 {
		ah = x
		ai = r
		aj = f
		ak = g
		al = e
		am = fp
		an = fq
		ao = k
		ap = 0
		goto q
	}
	ft = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ft {
		goto aD
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fu
	if fu != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aD:
	fv = b + 84
	y = 0
bX:
	z = m.T0[fs].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if z != 0 {
		goto bY
	}
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto bZ
	}
	ij = m.G30
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = Fn10362(m, fw, ik)
	a = m.M
	if il == 0 {
		goto b0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bZ:
	fx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fx {
		goto aE
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fy
	if fy != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aE:
	Fn10302(m, y)
	a = m.M
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[109])))
	fz = m.Env.PyUnicode_Join(m, in, g)
	a = m.M
	if fz == 0 {
		goto b1
	}
	c4 = g
	c5 = fz
	c6 = b
	c7 = f
	c8 = e
	c9 = k
	goto R
g:
	fV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fV {
		goto aF
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fW
	if fW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aF:
	if ad == 0 {
		aq = r
		ar = f
		as = g
		at = e
		au = ae
		av = af
		aw = k
		ax = ag
		goto o
	}
	ah = ad
	ai = r
	aj = f
	ak = g
	al = e
	am = ae
	an = af
	ao = k
	ap = ag
	goto q
aG:
	fU = 0
	ad = fU
	K = z
	ae = br
	af = fU
	ag = bs
	goto g
J:
	fT = 0
	ad = fT
	K = z
	ae = br
	af = fT
	ag = ac
	goto g
aH:
	iA = *(*int32)(unsafe.Add(a, uint32(fC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iA
	iB = m.G1
	iC = m.G15
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_Format(m, iD, iB+60018, b+32)
	a = m.M
	goto J
b0:
	fR = 1120
	cF = 0
	if y != 0 {
		ad = cF
		K = y
		ae = fR
		af = cF
		ag = cF
		goto g
	}
	fS = 0
	aq = r
	ar = f
	as = g
	at = e
	au = fR
	av = fS
	aw = k
	ax = fS
	goto o
b1:
	A = g
	B = b
	C = f
	D = e
	E = 1121
	F = k
	goto a
bY:
	if y == 0 {
		goto K
	}
	fA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fA {
		goto K
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fB
	if fB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	br = 1119
	bs = 0
	ac = Fn10501(m, z, k)
	a = m.M
	if ac == bs {
		goto aG
	}
	fC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(fC)+56))
	if cB == 0 {
		goto aH
	}
	io = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	if io == 0 {
		goto aH
	}
	ip = m.G5
	aN = m.Env.PySlice_New(m, z, ac, ip)
	a = m.M
	if aN == 0 {
		goto J
	}
	iq = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	aO = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, d, aN)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fD {
		goto aI
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fE
	if fE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aI:
	if aO == 0 {
		goto J
	}
	fF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fF {
		goto aJ
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fG
	if fG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	fH = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[120])))
	cC = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[121])))
	if cC != ir {
		goto b2
	}
	fI = 24
b3:
	fJ = *(*int32)(unsafe.Add(a, uint32(bt+fI)))
	if fJ == 0 {
		goto aK
	}
	iu = m.T0[fJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, bt, fv, -2147483646, 0)
	a = m.M
	I = iu
b4:
	fK = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fK {
		goto aL
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fL
	if fL != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aL:
	if I == 0 {
		goto aG
	}
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[109])))
	J = m.Env.PyUnicode_Join(m, ix, I)
	a = m.M
	if J != 0 {
		goto b5
	}
	ad = I
	K = z
	ae = br
	af = 0
	ag = bs
	goto g
aK:
	iv = m.Env.PyObject_VectorcallDict(m, bt, fv, int32(-2147483646), int32(0))
	a = m.M
	I = iv
	goto b4
b2:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+85)))
	if is&8 == 0 {
		goto aK
	}
	it = *(*int32)(unsafe.Add(a, uint32(cC)+28))
	fI = it
	goto b3
b5:
	fM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fM {
		goto aM
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fN
	if fN != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aM:
	iy = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if iy <= cD {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cD + 1
	iz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(iz+cD<<2))) = J
	bu = 0
L:
	fQ = 0
	if bu == fQ {
		y = z
		goto bX
	}
	ad = fQ
	K = z
	ae = br
	af = J
	ag = bs
	goto g
b6:
	cE = m.Env.PyList_Append(m, g, J)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fO {
		bu = cE
		goto L
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fP
	if fP != 0 {
		bu = cE
		goto L
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	bu = cE
	goto L
}
func Fn11876(m *base.Module, l0 int32) int32 {
	a := m.M
	var eg, k, eh, bg, ei, ej, ek, bh, bi, ar, aF, bj, bk, bl, bm, bn int32
	var bo, aG, el, em, en, eo, aH, bp, aI, bq, ep, br, aJ, eq, bs, er int32
	var bt, bu, bv, bw, bx, by, bz, aK, n, T, bA, bB, aL, es, et, N int32
	var as, G, eu, ev, bC, bD, ew, bE, bF, aM, U, ex, ey, aN, at, aO int32
	var aP, au, av, aQ, aR, aw, aS, ez, eA, bG, bH, ax, eB, ay, bI, bJ int32
	var eC, bK, bL, aT, az, bM, eD, bN, bO, aU, aV, bP, bQ, bR, bS, bT int32
	var aW, bU, eE, eF, eG, bV, aX, eH, bW, bX, eI, V, W, bY, bZ, b0 int32
	var b1, b2, eJ, b3, eK, eL, eM, b4, X, b5, b6, b7, b8, eN, eO, b9 int32
	var eP, eQ, aY, eR, ca, eS, eT, eU, aZ, eV, eW, eX, eY, a0, eZ, e0 int32
	var cb, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, O, cc, cd, fb, fc int32
	var fd, ce, cf, aA, fe, ff, P, a1, cg, fg, fh, fi, ch, ci, fj, fk int32
	var v, fl, cj, fm, ck, fn, fo, q, cl, cm, fp, fq, w, cn, fr, co int32
	var fs, cp, ft, fu, o, a2, aB, cq, cr, fv, fw, cs, ct, cu, fx, aC int32
	var a3, cv, r, fy, fz, x, fA, cw, fB, cx, fC, fD, s, cy, cz, fE int32
	var fF, fG, fH, cA, cB, cC, cD, cE, fI, fJ, y, cF, Q, cG, cH, cI int32
	var cJ, R, cK, cL, cM, cN, cO, fK, fL, fM, cP, cQ, a4, fN, fO, fP int32
	var b, u, cR, cS, fQ, fR, fS, fT, fU, fV, cT, fW, fX, cU, cV, cW int32
	var t, cX, cY, fY, fZ, f0, Y, f1, f2, f3, f4, l, f5, f6, f7, cZ int32
	var c0, a5, f8, f9, c1, ga, gb, Z, gc, gd, ge, c2, gf, gg, c3, c4 int32
	var c5, c6, aa, gh, gi, gj, gk, z, gl, gm, gn, gp, c7, gq, gr, c8 int32
	var c9, da, db, ab, gs, gt, gu, gv, A, gw, gx, gy, gz, dc, gA, gB int32
	var dd, de, df, dg, ac, gC, gD, gE, gF, B, gG, gH, gI, gJ, dh, gK int32
	var gL, di, dj, dk, dl, ad, gM, gN, gO, gP, C, gQ, gR, gS, gT, dm int32
	var gU, gV, dn, do, dp, dq, ae, gW, gX, gY, gZ, D, g0, g1, g2, g3 int32
	var dr, g4, g5, ds, dt, du, dv, af, g6, g7, g8, g9, E, ha, hb, hc int32
	var hd, dw, he, hf, dx, dy, dz, dA, ag, hg, hh, hi, hj, F, hk, hl int32
	var hm, hn, dB, ho, hp, dC, dD, dE, dF, dG, hq, hr, H, hs, dH, dI int32
	var ht, hu, hv, dJ, dK, dL, dM, ah, hw, hx, hy, hz, I, hA, dN, hB int32
	var hC, hD, dO, dP, p, aD, dQ, hE, hF, hG, dR, hH, hI, hJ, dS, hK int32
	var hL, hM, dT, hN, hO, hP, dU, dV, dW, a6, a7, a8, a9, ba, dX, ai int32
	var S, aj, ak, al, dY, dZ, g, h, i, j, d0, d1, am, an, ao, J int32
	var K, L, d2, d3, ap, aq, e, f, bb, d4, d5, d6, hQ, hR, hS, bc int32
	var bd, d7, d8, d9, ea, c, d, hT, eb, hU, hV, be, ec, aE, hW, ed int32
	var ee, hX, hY, hZ, h0, h1, h2, ef, bf int32
	_, _, _, _, _, _, _, _, _, _, _ = ep, f5, gl, gw, gG, gQ, g0, ha, hk, hs, hA
	eg = m.G0
	k = eg - 256
	m.G0 = k
	eh = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[125])))
	if bg == 0 {
		goto Y
	}
	if bg != l0 {
		goto Z
	}
	bf = 0
n:
	m.G0 = k + 256
	return bf
Y:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < bh {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = bh + 1
aa:
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[125]))) = l0
	ar = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[126]))) = ar
	aF = 0
	if ar != 0 {
		goto ab
	}
	c = aF
	d = 1
a:
	hT = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[125])))
	if eb == 0 {
		goto ac
	}
	hU = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[126])))
	if c^1|base.B2i32(hV == 0) != 0 {
		aE = eb
		goto ad
	}
	be = m.G1
	Fn11890(m, be+67473, d, be+2525)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[125])))
	if ec == 0 {
		goto e
	}
	aE = ec
ad:
	hW = m.G1
	*(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[125]))) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ed {
		goto e
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ee
	if ee != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
e:
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[125])))
	if h2 != 0 {
		goto ae
	}
	ef = -1
af:
	bf = ef
	goto n
Z:
	ei = m.G1
	ej = m.G6
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	m.Env.PyErr_SetString(m, ek, ei+101990)
	a = m.M
	bf = -1
	goto n
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bj {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bj + 1
ag:
	bk = m.G1
	bl = m.Env.PyImport_AddModuleRef(m, bk+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[127]))) = bl
	if bl == 0 {
		c = aF
		d = 1
		goto a
	}
	bm = m.G1
	bn = m.Env.PyImport_AddModuleRef(m, bm+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[128]))) = bn
	if bn == 0 {
		c = aF
		d = 1
		goto a
	}
	bo = 0
	aG = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[125])))
	em = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[127])))
	en = m.Env.PyObject_SetAttrString(m, el, aG+82552, em)
	a = m.M
	if !(bo <= en) {
		c = bo
		d = 1
		goto a
	}
	eo = m.G7
	aH = *(*int32)(unsafe.Add(a, uint32(eo)))
	if aH&-65536 == 51314688 {
		goto ah
	}
	bp = 16
	*(*int32)(unsafe.Add(a, uint32(k+32))) = int32(uint32(aH) >> 24)
	*(*int32)(unsafe.Add(a, uint32(k+36))) = int32(uint32(aH)>>(uint(bp)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 64424509443
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aI + 67478
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aI + 45249
	bq = k + 48
	ep = m.Env.PyOS_snprintf(m, bq, int32(200), aI+66868, k+bp)
	a = m.M
	br = 1
	aJ = 0
	eq = m.Env.PyErr_WarnEx(m, aJ, bq, br)
	a = m.M
	if eq < aJ {
		c = aJ
		d = br
		goto a
	}
ah:
	bs = 0
	er = m.G1
	bt = m.Env.PyTuple_New(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[129]))) = bt
	if bt == 0 {
		c = bs
		d = 1
		goto a
	}
	bu = 0
	bv = m.G1
	bw = m.Env.PyBytes_FromStringAndSize(m, bv+102944, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[130]))) = bw
	if bw == 0 {
		c = bu
		d = 1
		goto a
	}
	bx = 0
	by = m.G1
	bz = m.Env.PyUnicode_FromStringAndSize(m, by+102944, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[131]))) = bz
	if bz == 0 {
		c = bx
		d = 1
		goto a
	}
	aK = 0
	n = m.Env.PyBytes_FromStringAndSize(m, aK, int32(2373))
	a = m.M
	if n == aK {
		c = aK
		d = 1
		goto a
	}
	T = n + 16
	bA = 0
	bB = bA
	aL = bA
ai:
	es = m.G1
	et = int32(*(*uint8)(unsafe.Add(a, uint32(es+662896+aL))))
	N = bB
	as = et | 65280
	G = aL + 1
aj:
	if as&1 == 0 {
		goto ak
	}
	eu = m.G1
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(eu+662896+G))))
	*(*uint8)(unsafe.Add(a, uint32(T+N))) = uint8(ev)
	bC = 1
	au = N + bC
	av = G + bC
al:
	if 2373 <= uint32(au) {
		goto am
	}
	if as&512 == 0 {
		bB = au
		aL = av
		goto ai
	}
	N = au
	as = int32(uint32(as) >> 1)
	G = av
	goto aj
am:
	if av != 1431 {
		goto an
	}
	aQ = 0
	aR = aQ
	aw = aQ
	aS = aQ
ao:
	ez = m.G1
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(ez+662448+aw))))
	bG = eA & 511
	bH = 0
	ax = m.Env.PyUnicode_DecodeUTF8(m, T+aR, bG, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = ax
	if ax == bH {
		ay = ax
		goto o
	}
	if uint32(aS) < 32 {
		ay = ax
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, k+48)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(k)+48))
	ay = eB
o:
	if ay != 0 {
		goto ap
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	c = 0
	d = 1
	goto a
ak:
	bD = G + 2
	ew = m.G1
	bE = ew + 662896 + G
	bF = int32(*(*int8)(unsafe.Add(a, uint32(bE))))
	aM = bF & 255
	U = int32(*(*uint8)(unsafe.Add(a, uint32(bE+1))))
	if bF <= -1 {
		goto aq
	}
	aN = bD
	at = U
	aO = aM
q:
	aP = at + 3
	if aP == 0 {
		goto ar
	}
	base.MemoryCopy(m, T+N, T+(N-(aO+at))+-3, aP)
ar:
	au = aP + N
	av = aN
	goto al
aq:
	if !(base.I32_extend8_s(U) < 0) {
		aN = bD
		at = U & 31
		aO = U<<2&384 + aM
		goto q
	}
	ex = m.G1
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(ex+662896+G+2))))
	aN = G + 3
	at = ey
	aO = U<<7&16256 + aM
	goto q
r:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = d9
	d = ea
	goto a
an:
	hQ = m.G1
	hR = m.G6
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	m.Env.PyErr_SetString(m, hS, hQ+66037)
	a = m.M
	bc = 0
	bd = 1
	d7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d7 {
		c = bc
		d = bd
		goto a
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d8
	if d8 != 0 {
		c = bc
		d = bd
		goto a
	}
	d9 = bc
	ea = bd
	goto r
as:
	aT = bK
	az = -44
at:
	bM = m.G1
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(bM+662848+az+44))))
	bN = eD & 127
	bO = m.Env.PyBytes_FromStringAndSize(m, T+aT, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM+968372+az+596))) = bO
	if bO != 0 {
		goto au
	}
	aU = 0
	aV = 1
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		c = aU
		d = aV
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ == 0 {
		d9 = aU
		ea = aV
		goto r
	}
	c = aU
	d = aV
	goto a
ap:
	eC = m.G1
	*(*int32)(unsafe.Add(a, uint32(eC+968372+aw+152))) = ay
	bK = aR + bG
	bL = aS + 1
	if bL != 100 {
		aR = bK
		aw = aw + 4
		aS = bL
		goto ao
	}
	goto as
av:
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto s
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	if bT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	aW = 152
aw:
	bU = 1
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE+968372+aW)))
	eG = m.Env.PyObject_Hash(m, eF)
	a = m.M
	if eG == -1 {
		goto ax
	}
	bV = aW + 4
	if bV == 596 {
		goto ay
	}
	aW = bV
	goto aw
au:
	bR = az + 4
	if bR != 0 {
		aT = aT + bN
		az = bR
		goto at
	}
	goto av
ay:
	aX = 0
	eH = m.G1
	bW = m.Env.PyLong_FromLong(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[132]))) = bW
	if bW == aX {
		c = aX
		d = bU
		goto a
	}
	bX = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if bX == 0 {
		goto f
	}
	eI = m.G1
	V = m.Env.PyUnicode_FromStringAndSize(m, eI+92420, int32(9))
	a = m.M
	if V == 0 {
		goto f
	}
	W = m.Env.PyObject_GetItem(m, bX, V)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bZ
	if bZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
t:
	if W == 0 {
		goto f
	}
	b0 = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b1 {
		goto u
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b2
	if b2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
u:
	if b0 == -1 {
		goto f
	}
	eJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[133]))) = b0
az:
	eM = m.G8
	*(*int32)(unsafe.Add(a, uint32(k))) = eM
	b4 = 1
	X = m.Env.PyTuple_Pack(m, b4, k)
	a = m.M
	if X == 0 {
		goto aA
	}
	b5 = m.G1
	b6 = Fn11877(m, 0, b5+853760, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[134]))) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b7 {
		b9 = b6
		goto aB
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b8
	if b8 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aC:
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[134])))
	b9 = eO
aB:
	if b9 != 0 {
		goto v
	}
aA:
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto v
	}
	c = 1
	d = b4
	goto a
ax:
	c = 0
	d = bU
	goto a
f:
	b3 = 1
	eK = m.G1
	*(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[133]))) = b3
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto az
	}
	c = 1
	d = b3
	goto a
v:
	eQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eQ != 0 {
		goto c
	}
	aY = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[134])))
	ca = Fn11877(m, eR, aY+853848, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[135]))) = ca
	if ca != 0 {
		goto aD
	}
	eS = m.Env.PyErr_Occurred(m)
	a = m.M
	if eS != 0 {
		goto c
	}
aD:
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[136])))
	if eU == 0 {
		goto aE
	}
	aZ = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[125])))
	eW = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[137])))
	eX = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[138])))
	eY = m.Env.PyObject_SetAttr(m, eV, eW, eX)
	a = m.M
	if eY < 0 {
		goto c
	}
aE:
	a0 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if a0 == 0 {
		goto c
	}
	eZ = m.G1
	e0 = m.Env.PyDict_GetItemString(m, a0, eZ+67478)
	a = m.M
	if e0 != 0 {
		goto aF
	}
	cb = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[125])))
	e2 = m.Env.PyDict_SetItemString(m, a0, cb+67478, e1)
	a = m.M
	if e2 < 0 {
		goto c
	}
aF:
	e3 = Fn11878(m)
	a = m.M
	if e3 < 0 {
		goto c
	}
	e4 = Fn11879(m)
	a = m.M
	if e4 < 0 {
		goto c
	}
	e5 = Fn11880(m)
	a = m.M
	if e5 < 0 {
		goto c
	}
	e6 = Fn11881(m)
	a = m.M
	if e6 < 0 {
		goto c
	}
	e7 = Fn11882(m)
	a = m.M
	if e7 < 0 {
		goto c
	}
	e8 = Fn11883(m)
	a = m.M
	if e8 < 0 {
		goto c
	}
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[139])))
	O = Fn11884(m, fa)
	a = m.M
	if O == 0 {
		goto c
	}
	cc = 0
	cd = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[126])))
	fc = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[139])))
	fd = m.Env.PyDict_SetItem(m, fb, fc, O)
	a = m.M
	if cc <= fd {
		goto aG
	}
	a8 = 1
	a9 = O
	ba = cc
w:
	dX = 0
	ai = a8
	S = a9
	aj = dX
	ak = dX
	al = ba
h:
	dY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dY {
		goto x
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dZ
	if dZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
x:
	if al == 0 {
		am = ai
		an = aj
		ao = ak
		goto i
	}
	g = ai
	h = aj
	i = ak
	j = al
d:
	d0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d0 {
		am = g
		an = h
		ao = i
		goto i
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d1
	if d1 != 0 {
		am = g
		an = h
		ao = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = g
	an = h
	ao = i
i:
	if an == 0 {
		ap = am
		aq = ao
		goto j
	}
	J = am
	K = an
	L = ao
g:
	d2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < d2 {
		ap = J
		aq = L
		goto j
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = d3
	if d3 != 0 {
		ap = J
		aq = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	ap = J
	aq = L
j:
	if aq != 0 {
		e = ap
		f = aq
		goto b
	}
	c = 1
	d = ap
	goto a
c:
	d6 = 1
	c = d6
	d = d6
	goto a
b:
	bb = 1
	d4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < d4 {
		c = bb
		d = e
		goto a
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = d5
	if d5 != 0 {
		c = bb
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = bb
	d = e
	goto a
aG:
	ce = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ce {
		goto y
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cf
	if cf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
y:
	aA = 1
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[140])))
	P = Fn11884(m, ff)
	a = m.M
	if P == 0 {
		c = aA
		d = 2
		goto a
	}
	a1 = 0
	cg = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[126])))
	fh = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[140])))
	fi = m.Env.PyDict_SetItem(m, fg, fh, P)
	a = m.M
	if !(a1 <= fi) {
		a8 = 2
		a9 = P
		ba = a1
		goto w
	}
	ch = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ch {
		goto z
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ci
	if ci != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
z:
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[139])))
	v = Fn11885(m, fk)
	a = m.M
	if v == 0 {
		c = aA
		d = 4
		goto a
	}
	fl = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[141])))
	fm = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(fm)+72))
	if ck == 0 {
		goto aH
	}
	fn = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, v, cj)
	a = m.M
	q = fn
aI:
	if q != 0 {
		goto aJ
	}
	a8 = 4
	a9 = v
	ba = a1
	goto w
aH:
	fo = m.Env.PyObject_GetAttr(m, v, cj)
	a = m.M
	q = fo
	goto aI
aJ:
	cl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cl {
		goto A
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cm
	if cm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[139])))
	w = Fn11885(m, fq)
	a = m.M
	if w == 0 {
		cn = 0
		g = 4
		h = cn
		i = cn
		j = q
		goto d
	}
	fr = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[142])))
	fs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(fs)+72))
	if cp == 0 {
		goto aK
	}
	ft = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, w, co)
	a = m.M
	o = ft
aL:
	a2 = 4
	aB = 0
	if o == aB {
		a6 = w
		a7 = aB
		goto k
	}
	cq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cq {
		goto B
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cr
	if cr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	fv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fw = m.G11
	if fv != fw {
		goto aM
	}
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	if cs <= 1073741823 {
		goto aN
	}
	r = o
l:
	fy = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[139])))
	x = Fn11885(m, fz)
	a = m.M
	if x == 0 {
		a6 = r
		a7 = aB
		goto k
	}
	fA = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[142])))
	fB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(fB)+72))
	if cx == 0 {
		goto aO
	}
	fC = m.T0[cx].(func(*base.Module, int32, int32) int32)(m, x, cw)
	a = m.M
	s = fC
aP:
	if s != 0 {
		goto aQ
	}
	ai = a2
	S = r
	aj = x
	ak = aB
	al = q
	goto h
aK:
	fu = m.Env.PyObject_GetAttr(m, w, co)
	a = m.M
	o = fu
	goto aL
k:
	ai = a2
	S = a6
	aj = 0
	ak = a7
	al = q
	goto h
C:
	g = 4
	h = dW
	i = 0
	j = q
	goto d
D:
	if 1073741823 < a3 {
		r = aC
		goto l
	}
	cv = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cv
	if cv != 0 {
		r = aC
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	r = aC
	goto l
aM:
	cu = m.Env.PyObject_Str(m, o)
	a = m.M
	if cu == 0 {
		dW = o
		goto C
	}
	fx = *(*int32)(unsafe.Add(a, uint32(o)))
	aC = cu
	a3 = fx
	goto D
aN:
	ct = cs + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = ct
	aC = o
	a3 = ct
	goto D
aO:
	fD = m.Env.PyObject_GetAttr(m, x, cw)
	a = m.M
	s = fD
	goto aP
aQ:
	cy = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cy {
		goto E
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cz
	if cz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	fE = m.G23
	if s == fE {
		goto F
	}
	fF = m.G24
	if s == fF {
		goto F
	}
	fG = m.G5
	if s != fG {
		goto aR
	}
F:
	fH = m.G23
	cC = base.B2i32(s == fH)
aS:
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cD {
		goto G
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cE
	if cE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	fI = m.G24
	fJ = m.G23
	if cC != 0 {
		goto aT
	}
	y = fI
aU:
	cF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cF {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cF + 1
aV:
	Q = m.Env.PyNumber_Multiply(m, r, y)
	a = m.M
	if Q == 0 {
		a6 = r
		a7 = y
		goto k
	}
	cG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cG {
		goto H
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cH
	if cH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	cI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cI {
		goto I
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cJ
	if cJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
I:
	R = m.Env.PyNumber_Add(m, q, Q)
	a = m.M
	if R == 0 {
		dW = Q
		goto C
	}
	cK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cK {
		goto J
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cL
	if cL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	cM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cM {
		goto K
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cN
	if cN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
K:
	cO = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[126])))
	fL = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[143])))
	fM = m.Env.PyDict_SetItem(m, fK, fL, R)
	a = m.M
	if 0 <= fM {
		goto aW
	}
	e = 4
	f = R
	goto b
aR:
	cA = 0
	cB = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if cA <= cB {
		cC = cB
		goto aS
	}
	ai = a2
	S = r
	aj = cA
	ak = s
	al = q
	goto h
aT:
	y = fJ
	goto aU
aW:
	cP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cP {
		goto L
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cQ
	if cQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
L:
	a4 = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[144])))
	fO = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[145])))
	fP = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[146])))
	b = Fn11886(m, fN, fO, fP)
	a = m.M
	if b == 0 {
		c = aA
		d = 7
		goto a
	}
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		e = 7
		f = b
		goto b
	}
	cR = 7
	cS = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[147])))
	fR = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[148])))
	fS = m.Env.PyDict_SetItem(m, u, fQ, fR)
	a = m.M
	if fS < 0 {
		J = cR
		K = u
		L = b
		goto g
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fU = m.G9
	fV = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[149])))
	if fT != fU {
		goto aX
	}
	fW = m.Env.PyDict_SetItem(m, b, cT, u)
	a = m.M
	cU = fW
aY:
	if cU < 0 {
		J = cR
		K = u
		L = b
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cV {
		goto M
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cW
	if cW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t != 0 {
		goto aZ
	}
	e = 22
	f = b
	goto b
aX:
	fX = m.Env.PyObject_SetItem(m, b, cT, u)
	a = m.M
	cU = fX
	goto aY
aZ:
	cX = 22
	cY = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[147])))
	fZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[148])))
	f0 = m.Env.PyDict_SetItem(m, t, fY, fZ)
	a = m.M
	if f0 < 0 {
		J = cX
		K = t
		L = b
		goto g
	}
	Y = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[150])))
	f2 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[145])))
	f3 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[126])))
	f4 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[151])))
	l = Fn11887(m, Y+853616, f1, f2, f3, f4)
	a = m.M
	if l == 0 {
		J = cX
		K = t
		L = b
		goto g
	}
	f5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l)
	a = m.M
	f6 = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[152])))
	cZ = 0
	c0 = m.Env.PyObject_CallObject(m, f7, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = c0
	a5 = 22
	if c0 == cZ {
		g = a5
		h = t
		i = b
		j = l
		goto d
	}
	f8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[143])))
	c1 = Fn11885(m, f9)
	a = m.M
	if c1 == 0 {
		g = a5
		h = t
		i = b
		j = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = t
	ga = *(*int32)(unsafe.Add(a, uint32(l)+56))
	*(*int32)(unsafe.Add(a, uint32(ga)+8)) = c1
	gb = m.G2
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = gb + 6612
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Z {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Z + 1
	if Z == 1073741823 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	gc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gd = m.G9
	ge = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[153])))
	if gc != gd {
		goto a0
	}
	gf = m.Env.PyDict_SetItem(m, b, c2, l)
	a = m.M
	c3 = gf
a1:
	c4 = 0
	if c3 < c4 {
		g = a5
		h = c4
		i = b
		j = l
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c5 {
		goto N
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c6
	if c6 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	aa = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[154])))
	gi = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[145])))
	gj = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[126])))
	gk = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[155])))
	z = Fn11887(m, aa+853632, gh, gi, gj, gk)
	a = m.M
	if z != 0 {
		goto a2
	}
	e = 26
	f = b
	goto b
a0:
	gg = m.Env.PyObject_SetItem(m, b, c2, l)
	a = m.M
	c3 = gg
	goto a1
a2:
	gl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	gm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gn = m.G9
	gp = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[156])))
	if gm != gn {
		goto a3
	}
	gq = m.Env.PyDict_SetItem(m, b, c7, z)
	a = m.M
	c8 = gq
a4:
	c9 = 0
	if c9 <= c8 {
		goto a5
	}
	g = 26
	h = c9
	i = b
	j = z
	goto d
a3:
	gr = m.Env.PyObject_SetItem(m, b, c7, z)
	a = m.M
	c8 = gr
	goto a4
a5:
	da = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < da {
		goto O
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = db
	if db != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
O:
	ab = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[157])))
	gt = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[145])))
	gu = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[126])))
	gv = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[158])))
	A = Fn11887(m, ab+853648, gs, gt, gu, gv)
	a = m.M
	if A == 0 {
		e = 32
		f = b
		goto b
	}
	gw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gy = m.G9
	gz = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[159])))
	if gx != gy {
		goto a6
	}
	gA = m.Env.PyDict_SetItem(m, b, dc, A)
	a = m.M
	dd = gA
a7:
	de = 0
	if de <= dd {
		goto a8
	}
	g = 32
	h = de
	i = b
	j = A
	goto d
a6:
	gB = m.Env.PyObject_SetItem(m, b, dc, A)
	a = m.M
	dd = gB
	goto a7
a8:
	df = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < df {
		goto P
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dg
	if dg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	ac = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[160])))
	gD = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[145])))
	gE = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[126])))
	gF = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[161])))
	B = Fn11887(m, ac+853664, gC, gD, gE, gF)
	a = m.M
	if B == 0 {
		e = 43
		f = b
		goto b
	}
	gG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gI = m.G9
	gJ = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[162])))
	if gH != gI {
		goto a9
	}
	gK = m.Env.PyDict_SetItem(m, b, dh, B)
	a = m.M
	di = gK
ba:
	dj = 0
	if dj <= di {
		goto bb
	}
	g = 43
	h = dj
	i = b
	j = B
	goto d
a9:
	gL = m.Env.PyObject_SetItem(m, b, dh, B)
	a = m.M
	di = gL
	goto ba
bb:
	dk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dk {
		goto Q
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dl
	if dl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	ad = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[163])))
	gN = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[145])))
	gO = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[126])))
	gP = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[164])))
	C = Fn11887(m, ad+853680, gM, gN, gO, gP)
	a = m.M
	if C == 0 {
		e = 51
		f = b
		goto b
	}
	gQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gS = m.G9
	gT = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(gT)+uint32(_consts[165])))
	if gR != gS {
		goto bc
	}
	gU = m.Env.PyDict_SetItem(m, b, dm, C)
	a = m.M
	dn = gU
bd:
	do = 0
	if do <= dn {
		goto be
	}
	g = 51
	h = do
	i = b
	j = C
	goto d
bc:
	gV = m.Env.PyObject_SetItem(m, b, dm, C)
	a = m.M
	dn = gV
	goto bd
be:
	dp = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dp {
		goto R
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dq
	if dq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
R:
	ae = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[166])))
	gX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[145])))
	gY = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[126])))
	gZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[167])))
	D = Fn11887(m, ae+853696, gW, gX, gY, gZ)
	a = m.M
	if D == 0 {
		e = 66
		f = b
		goto b
	}
	g0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g2 = m.G9
	g3 = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[168])))
	if g1 != g2 {
		goto bf
	}
	g4 = m.Env.PyDict_SetItem(m, b, dr, D)
	a = m.M
	ds = g4
bg:
	dt = 0
	if dt <= ds {
		goto bh
	}
	g = 66
	h = dt
	i = b
	j = D
	goto d
bf:
	g5 = m.Env.PyObject_SetItem(m, b, dr, D)
	a = m.M
	ds = g5
	goto bg
bh:
	du = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < du {
		goto S
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dv
	if dv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	af = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[169])))
	g7 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[145])))
	g8 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[126])))
	g9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[170])))
	E = Fn11887(m, af+853712, g6, g7, g8, g9)
	a = m.M
	if E == 0 {
		e = 77
		f = b
		goto b
	}
	ha = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, E)
	a = m.M
	hb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hc = m.G9
	hd = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[171])))
	if hb != hc {
		goto bi
	}
	he = m.Env.PyDict_SetItem(m, b, dw, E)
	a = m.M
	dx = he
bj:
	dy = 0
	if dy <= dx {
		goto bk
	}
	g = 77
	h = dy
	i = b
	j = E
	goto d
bi:
	hf = m.Env.PyObject_SetItem(m, b, dw, E)
	a = m.M
	dx = hf
	goto bj
bk:
	dz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dz {
		goto T
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dA
	if dA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	ag = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[172])))
	hh = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[145])))
	hi = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[126])))
	hj = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[173])))
	F = Fn11887(m, ag+853728, hg, hh, hi, hj)
	a = m.M
	if F == 0 {
		e = 91
		f = b
		goto b
	}
	hk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hm = m.G9
	hn = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[174])))
	if hl != hm {
		goto bl
	}
	ho = m.Env.PyDict_SetItem(m, b, dB, F)
	a = m.M
	dC = ho
bm:
	dD = 0
	if dD <= dC {
		goto bn
	}
	g = 91
	h = dD
	i = b
	j = F
	goto d
bl:
	hp = m.Env.PyObject_SetItem(m, b, dB, F)
	a = m.M
	dC = hp
	goto bm
bn:
	dE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dE {
		goto U
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dF
	if dF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
U:
	dG = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[144])))
	hr = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[129])))
	H = Fn11889(m, hq, hr, b)
	a = m.M
	if H == 0 {
		e = 7
		f = b
		goto b
	}
	hs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	dH = 0
	dI = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[126])))
	hu = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[144])))
	hv = m.Env.PyDict_SetItem(m, ht, hu, H)
	a = m.M
	if !(dH <= hv) {
		g = 7
		h = dH
		i = b
		j = H
		goto d
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dJ {
		goto V
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dK
	if dK != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
V:
	dL = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < dL {
		goto W
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = dM
	if dM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
W:
	ah = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[175])))
	hx = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[145])))
	hy = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[126])))
	hz = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[176])))
	I = Fn11887(m, ah+853744, hw, hx, hy, hz)
	a = m.M
	if I == 0 {
		c = aA
		d = 104
		goto a
	}
	hA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	dN = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[126])))
	hC = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[175])))
	hD = m.Env.PyDict_SetItem(m, hB, hC, I)
	a = m.M
	if !(0 <= hD) {
		e = 104
		f = I
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dO {
		goto X
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dP
	if dP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
X:
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		goto c
	}
	aD = 1
	dQ = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[177])))
	hF = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[178])))
	hG = m.Env.PyDict_SetItem(m, p, hE, hF)
	a = m.M
	if hG < 0 {
		e = aD
		f = p
		goto b
	}
	dR = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[179])))
	hI = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[180])))
	hJ = m.Env.PyDict_SetItem(m, p, hH, hI)
	a = m.M
	if hJ < 0 {
		e = aD
		f = p
		goto b
	}
	dS = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[181])))
	hL = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[182])))
	hM = m.Env.PyDict_SetItem(m, p, hK, hL)
	a = m.M
	if hM < 0 {
		e = aD
		f = p
		goto b
	}
	dT = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[126])))
	hO = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[183])))
	hP = m.Env.PyDict_SetItem(m, hN, hO, p)
	a = m.M
	if hP < 0 {
		e = aD
		f = p
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dU {
		goto e
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dV
	if dV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto e
ac:
	hX = m.Env.PyErr_Occurred(m)
	a = m.M
	if hX != 0 {
		goto e
	}
	hY = m.G1
	hZ = m.G3
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	m.Env.PyErr_SetString(m, h0, hY+67473)
	a = m.M
	goto e
ae:
	ef = 0
	goto af
}
