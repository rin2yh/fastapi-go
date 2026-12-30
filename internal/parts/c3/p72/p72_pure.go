//go:build !arm64 && !amd64

package p72

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p71"
	"unsafe"
)

func Fn497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 11737
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 21920
	eG = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto aL
	}
	bC = I + 5130
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bC
	if l2 < 4 {
		goto aN
	}
	bD = 5
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bD
	eH = m.G12
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = m.Env.PyErr_Format(m, eI, I+104287, b)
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
	Fn269(m, er+11710, 901, er+2151)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as + 11737
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as + 21920
	gR = m.G12
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = m.Env.PyErr_Format(m, gS, as+104287, b+96)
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
	eM = m.G10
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
	ex = Fn401(m, l3, l1+l2<<2, b+128, aG, b+160, l2, aA, ew+11737, aG)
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
	bC = I + 5883
	goto aM
aN:
	bD = 4
	goto aO
u:
	eN = m.G9
	if D == eN {
		goto ac
	}
	eO = m.G10
	if D == eO {
		goto ac
	}
	eP = m.G5
	if D != eP {
		goto a4
	}
ac:
	eQ = m.G9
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
	Fn269(m, d5+11710, bi, d5+2151)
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
	fs = m.G9
	if g == fs {
		goto am
	}
	ft = m.G10
	if g == ft {
		goto am
	}
	fu = m.G5
	if g != fu {
		goto bl
	}
am:
	fv = m.G9
	cq = base.B2i32(g == fv)
bm:
	if cq != 0 {
		goto bn
	}
	j = c
F:
	gj = m.G9
	if h == gj {
		goto an
	}
	gk = m.G10
	if h == gk {
		goto an
	}
	gl = m.G5
	if h != gl {
		goto bo
	}
an:
	gm = m.G9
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
	e6 = m.G28
	if e5 != e6 {
		goto bs
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e7 = m.G28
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
	fe = m.G37
	ci = m.T0[ch].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	if fe != ci {
		K = ci
		goto j
	}
	ff = m.G37
	cj = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < cj {
		goto k
	}
	fg = m.G37
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = ck
	if ck != 0 {
		goto k
	}
	fh = m.G37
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
	fn = m.G12
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = m.Env.PyErr_Format(m, fo, fm+104678, b+80)
	a = m.M
	goto ar
as:
	fc = m.G28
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
	fy = m.G29
	if cu != fy {
		goto bA
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fz = m.G29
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
	fU = m.G28
	if cu != fU {
		goto bC
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fV = m.G28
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
	fB = m.G28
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
	fG = m.G29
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
	fI = m.G37
	cC = m.T0[cB].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if fI != cC {
		q = cC
		goto b
	}
	fJ = m.G37
	cD = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < cD {
		goto m
	}
	fK = m.G37
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = cE
	if cE != 0 {
		goto m
	}
	fL = m.G37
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
	fR = m.G12
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = m.Env.PyErr_Format(m, fS, fQ+104678, b+48)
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
	f6 = m.G37
	cP = m.T0[cO].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if f6 != cP {
		q = cP
		goto b
	}
	f7 = m.G37
	cQ = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < cQ {
		goto n
	}
	f8 = m.G37
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = cR
	if cR != 0 {
		goto n
	}
	f9 = m.G37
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
	gf = m.G12
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, ge+104678, b+64)
	a = m.M
	goto e
bD:
	f2 = m.G29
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
	f0 = m.G28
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c1 + 16426
	gp = m.G4
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_Format(m, gq, c1+104538, b+32)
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
	gy = Fn413(m, E, de, b+184, b+188, b+180, dd)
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
	gJ = m.G21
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
	gK = Fn255(m, R, dx, dv, dy)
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
	gL = m.G9
	if v == gL {
		goto aD
	}
	gM = m.G10
	if v == gM {
		goto aD
	}
	gN = m.G5
	if v != gN {
		goto bS
	}
aD:
	gO = m.G9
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
	gv = m.G31
	if da == gv {
		goto aF
	}
	gw = m.G32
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
	gs = m.G11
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
	Fn235(m, y)
	a = m.M
	Fn235(m, x)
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
	gB = m.G16
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_GivenExceptionMatches(m, dl, gC)
	a = m.M
	if gD == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	dm = Fn272(m, a5)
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
func Fn511(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+680736)
	return b
}
func Fn2041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f1 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f1
	hx = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[13])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 61878
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = al + 21920
	gb = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto aL
	}
	cN = al + 5130
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	if l2 < 3 {
		goto aN
	}
	cO = 4
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cO
	gc = m.G12
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	ge = m.Env.PyErr_Format(m, gd, al+104287, b)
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
	Fn1817(m, fY+61849, 562, fY+1609)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bA + 61878
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bA + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bA + 21920
	hu = m.G12
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	hw = m.Env.PyErr_Format(m, hv, bA+104287, b+32)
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
	gg = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[14])))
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
	Fn1817(m, fE+61849, ct, fE+1609)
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
	f3 = Fn1956(m, l3, l1+l2<<2, b+64, bL, b+96, l2, bG, f2+61878, bL)
	a = m.M
	if f3 < bL {
		goto n
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cE != 0 {
		ak = cE
		goto aW
	}
	f4 = m.G10
	cF = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < cF {
		goto aX
	}
	f5 = m.G10
	*(*int32)(unsafe.Add(a, uint32(f5))) = cF + 1
aX:
	cG = m.G10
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
	f9 = m.G10
	cL = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < cL {
		goto a6
	}
	ga = m.G10
	*(*int32)(unsafe.Add(a, uint32(ga))) = cL + 1
a6:
	cM = m.G10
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
	cN = al + 5883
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
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[14])))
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
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[15])))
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
	gp = m.G9
	if A == gp {
		goto ab
	}
	gq = m.G10
	if A == gq {
		goto ab
	}
	gr = m.G5
	if A != gr {
		goto bd
	}
ab:
	gs = m.G9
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
	Fn1817(m, fs+61849, bp, fs+1609)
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
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[15])))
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
	gw = m.G9
	if B == gw {
		goto ai
	}
	gx = m.G10
	if B == gx {
		goto ai
	}
	gy = m.G5
	if B != gy {
		goto bl
	}
ai:
	gz = m.G9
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
	gB = m.G10
	gC = m.G9
	dk = base.B2i32(p == gC) | (base.B2i32(p == gB) | base.B2i32(p == gA))
	if dh == 0 {
		goto bn
	}
	if dk == 0 {
		goto bo
	}
	gD = m.G9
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
	gE = m.G9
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
	Fn1787(m, j)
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
	Fn1817(m, er+61849, 593, er+1609)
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
	gV = m.G32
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
	gI = m.G32
	if dx == gI {
		goto bA
	}
	gJ = m.G31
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
	gM = m.G32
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
	gF = m.G32
	if do == gF {
		goto bH
	}
	gG = m.G31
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
	Fn1787(m, E)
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
	gO = m.G23
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = Fn1842(m, dH, gP)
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
	Fn1787(m, G)
	a = m.M
	am = 0
	i = m.Env.PyList_New(m, am)
	a = m.M
	if i == am {
		fg = am
		goto ak
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g0 = m.G32
	if d0 == g0 {
		goto bO
	}
	g1 = m.G31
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
	g4 = m.G32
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
	gX = m.G23
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	gZ = Fn1842(m, dX, gY)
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
	Fn1787(m, I)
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
	g6 = m.G23
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	g8 = Fn1842(m, ea, g7)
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
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[16])))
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
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[16])))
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
	T = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[17])))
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
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[18])))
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
func Fn2070(m *base.Module) int32 {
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
	bD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[21])))
	bG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[22])))
	bH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[23])))
	as = Fn2090(m, b+252, b+256, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[24]))) = as
	if as == 0 {
		goto a
	}
	B = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[21])))
	bL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[26])))
	bM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[27])))
	at = Fn2090(m, b+248, b+256, bK, bL, bM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[28]))) = at
	if at == 0 {
		goto a
	}
	C = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[21])))
	bQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[30])))
	bR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[31])))
	au = Fn2090(m, b+244, b+256, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[32]))) = au
	if au == 0 {
		goto a
	}
	j = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[39])))
	av = Fn2090(m, b+240, b+256, bX, bY, bZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40]))) = av
	if av == 0 {
		goto a
	}
	D = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[21])))
	b3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[42])))
	b4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[43])))
	aw = Fn2090(m, b+236, b+256, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[44]))) = aw
	if aw == 0 {
		goto a
	}
	E = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[21])))
	b8 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[47])))
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[48])))
	ax = Fn2090(m, b+232, b+256, b7, b8, b9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[49]))) = ax
	if ax == 0 {
		goto a
	}
	d = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	ay = Fn2090(m, b+228, b+256, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61]))) = ay
	if ay == 0 {
		goto a
	}
	F = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[21])))
	cq = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[63])))
	cr = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[64])))
	az = Fn2090(m, b+224, b+256, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[65]))) = az
	if az == 0 {
		goto a
	}
	G = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[21])))
	cv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[67])))
	cw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[68])))
	aA = Fn2090(m, b+220, b+256, cu, cv, cw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[69]))) = aA
	if aA == 0 {
		goto a
	}
	H = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[21])))
	cA = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[71])))
	cB = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[72])))
	aB = Fn2090(m, b+216, b+256, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[73]))) = aB
	if aB == 0 {
		goto a
	}
	I = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[21])))
	cF = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[75])))
	cG = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[76])))
	aC = Fn2090(m, b+212, b+256, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[77]))) = aC
	if aC == 0 {
		goto a
	}
	J = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[21])))
	cK = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[79])))
	cL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[80])))
	aD = Fn2090(m, b+208, b+256, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[81]))) = aD
	if aD == 0 {
		goto a
	}
	K = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[21])))
	cP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[83])))
	cQ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[84])))
	aE = Fn2090(m, b+204, b+256, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[85]))) = aE
	if aE == 0 {
		goto a
	}
	L = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[21])))
	cU = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[87])))
	cV = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[88])))
	aF = Fn2090(m, b+200, b+256, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[89]))) = aF
	if aF == 0 {
		goto a
	}
	N = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[21])))
	cZ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[91])))
	c0 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[92])))
	aG = Fn2090(m, b+196, b+256, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[93]))) = aG
	if aG == 0 {
		goto a
	}
	O = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[21])))
	c4 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[95])))
	c5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[96])))
	aH = Fn2090(m, b+192, b+256, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[97]))) = aH
	if aH == 0 {
		goto a
	}
	k = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = da
	db = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101])))
	dd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[102])))
	aI = Fn2090(m, b+188, b+256, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[103]))) = aI
	if aI == 0 {
		goto a
	}
	r = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = de
	hr = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = hr
	df = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[21])))
	di = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
	dj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[107])))
	aJ = Fn2090(m, b+184, b+256, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[108]))) = aJ
	if aJ == 0 {
		goto a
	}
	u = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dk
	hs = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = hs
	dl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[21])))
	dn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[110])))
	do = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[111])))
	aK = Fn2090(m, b+180, b+256, dm, dn, do, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[112]))) = aK
	if aK == 0 {
		goto a
	}
	v = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[21])))
	dt = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[114])))
	du = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[115])))
	aL = Fn2090(m, b+176, b+256, ds, dt, du, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[116]))) = aL
	if aL == 0 {
		goto a
	}
	f = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	dC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121])))
	dD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122])))
	aM = Fn2090(m, b+172, b+256, dB, dC, dD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123]))) = aM
	if aM == 0 {
		goto a
	}
	P = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[21])))
	dH = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[125])))
	dI = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[126])))
	aN = Fn2090(m, b+168, b+256, dG, dH, dI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[127]))) = aN
	if aN == 0 {
		goto a
	}
	Q = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[21])))
	dM = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[129])))
	dN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[130])))
	aO = Fn2090(m, b+164, b+256, dL, dM, dN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[131]))) = aO
	if aO == 0 {
		goto a
	}
	R = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[21])))
	dR = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[133])))
	dS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[130])))
	aP = Fn2090(m, b+160, b+256, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[134]))) = aP
	if aP == 0 {
		goto a
	}
	S = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[21])))
	dW = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[136])))
	dX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[137])))
	aQ = Fn2090(m, b+156, b+256, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[138]))) = aQ
	if aQ == 0 {
		goto a
	}
	T = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[21])))
	d1 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[140])))
	d2 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[141])))
	aR = Fn2090(m, b+152, b+256, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[142]))) = aR
	if aR == 0 {
		goto a
	}
	U = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[21])))
	d6 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[144])))
	d7 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[145])))
	aS = Fn2090(m, b+148, b+256, d5, d6, d7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[146]))) = aS
	if aS == 0 {
		goto a
	}
	V = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[21])))
	eb = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[148])))
	ec = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[149])))
	aT = Fn2090(m, b+144, b+256, ea, eb, ec, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[150]))) = aT
	if aT == 0 {
		goto a
	}
	W = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[21])))
	eg = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[152])))
	eh = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[153])))
	aU = Fn2090(m, b+140, b+256, ef, eg, eh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[154]))) = aU
	if aU == 0 {
		goto a
	}
	X = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[21])))
	el = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[156])))
	em = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[157])))
	aV = Fn2090(m, b+136, b+256, ek, el, em, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[158]))) = aV
	if aV == 0 {
		goto a
	}
	Y = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[21])))
	eq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[160])))
	er = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[149])))
	aW = Fn2090(m, b+132, b+256, ep, eq, er, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[161]))) = aW
	if aW == 0 {
		goto a
	}
	l = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = es
	et = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
	ey = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[164])))
	ez = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[165])))
	aX = Fn2090(m, b+128, b+256, ex, ey, ez, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[166]))) = aX
	if aX == 0 {
		goto a
	}
	s = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[21])))
	eF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[169])))
	eG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[170])))
	aY = Fn2090(m, b+124, b+256, eE, eF, eG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[171]))) = aY
	if aY == 0 {
		goto a
	}
	Z = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[21])))
	eK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[173])))
	eL = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[174])))
	aZ = Fn2090(m, b+120, b+256, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[175]))) = aZ
	if aZ == 0 {
		goto a
	}
	aa = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[21])))
	eP = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[177])))
	eQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[178])))
	a0 = Fn2090(m, b+116, b+256, eO, eP, eQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[179]))) = a0
	if a0 == 0 {
		goto a
	}
	ab = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[21])))
	eU = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[181])))
	eV = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[182])))
	a1 = Fn2090(m, b+112, b+256, eT, eU, eV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[183]))) = a1
	if a1 == 0 {
		goto a
	}
	ac = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[21])))
	eZ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[185])))
	e0 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[182])))
	a2 = Fn2090(m, b+108, b+256, eY, eZ, e0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[186]))) = a2
	if a2 == 0 {
		goto a
	}
	ad = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[21])))
	e4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[188])))
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[189])))
	a3 = Fn2090(m, b+104, b+256, e3, e4, e5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[190]))) = a3
	if a3 == 0 {
		goto a
	}
	ae = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[21])))
	e9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[192])))
	fa = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[189])))
	a4 = Fn2090(m, b+100, b+256, e8, e9, fa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[193]))) = a4
	if a4 == 0 {
		goto a
	}
	af = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[21])))
	fe = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[195])))
	ff = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[196])))
	a5 = Fn2090(m, b+96, b+256, fd, fe, ff, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[197]))) = a5
	if a5 == 0 {
		goto a
	}
	ag = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[21])))
	fj = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[199])))
	fk = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[196])))
	a6 = Fn2090(m, b+92, b+256, fi, fj, fk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[200]))) = a6
	if a6 == 0 {
		goto a
	}
	ah = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[21])))
	fo = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[202])))
	fp = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[203])))
	a7 = Fn2090(m, b+88, b+256, fn, fo, fp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[204]))) = a7
	if a7 == 0 {
		goto a
	}
	ai = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[21])))
	ft = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[206])))
	fu = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[207])))
	a8 = Fn2090(m, b+84, b+256, fs, ft, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[208]))) = a8
	if a8 == 0 {
		goto a
	}
	aj = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[21])))
	fy = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[210])))
	fz = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[211])))
	a9 = Fn2090(m, b+80, b+256, fx, fy, fz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[212]))) = a9
	if a9 == 0 {
		goto a
	}
	ak = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[21])))
	fD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[214])))
	fE = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[215])))
	ba = Fn2090(m, b+76, b+256, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[216]))) = ba
	if ba == 0 {
		goto a
	}
	al = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[21])))
	fI = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[218])))
	fJ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[219])))
	bb = Fn2090(m, b+72, b+256, fH, fI, fJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[220]))) = bb
	if bb == 0 {
		goto a
	}
	g = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fM
	bc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bc
	fN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	fQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[224])))
	fR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[225])))
	bd = Fn2090(m, b+68, b+256, fP, fQ, fR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[226]))) = bd
	if bd == 0 {
		goto a
	}
	e = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228])))
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[229])))
	be = Fn2090(m, b+64, b+256, fZ, f0, f1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[230]))) = be
	if be == 0 {
		goto a
	}
	n = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[21])))
	f8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[233])))
	f9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[234])))
	bf = Fn2090(m, b+60, b+256, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[235]))) = bf
	if bf == 0 {
		goto a
	}
	o = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21])))
	gg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[238])))
	gh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[239])))
	bg = Fn2090(m, b+56, b+256, gf, gg, gh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[240]))) = bg
	if bg == 0 {
		goto a
	}
	p = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21])))
	gp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[243])))
	gq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[244])))
	bh = Fn2090(m, b+52, b+256, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[245]))) = bh
	if bh == 0 {
		goto a
	}
	w = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[21])))
	gv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[247])))
	gw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[248])))
	bi = Fn2090(m, b+48, b+256, gu, gv, gw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[249]))) = bi
	if bi == 0 {
		goto a
	}
	x = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gx
	bj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bj
	gy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[21])))
	gA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[251])))
	gB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[252])))
	bk = Fn2090(m, b+44, b+256, gz, gA, gB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[253]))) = bk
	if bk == 0 {
		goto a
	}
	y = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gC
	bl = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bl
	gD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[21])))
	gF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[255])))
	gG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[256])))
	bm = Fn2090(m, b+40, b+256, gE, gF, gG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[257]))) = bm
	if bm == 0 {
		goto a
	}
	am = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[21])))
	gK = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[259])))
	gL = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[260])))
	bn = Fn2090(m, b+36, b+256, gJ, gK, gL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[261]))) = bn
	if bn == 0 {
		goto a
	}
	an = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[21])))
	gP = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[263])))
	gQ = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[264])))
	bo = Fn2090(m, b+32, b+256, gO, gP, gQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[265]))) = bo
	if bo == 0 {
		goto a
	}
	z = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[21])))
	gV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[268])))
	gW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[269])))
	bp = Fn2090(m, b+28, b+256, gU, gV, gW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[270]))) = bp
	if bp == 0 {
		goto a
	}
	h = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g0
	bq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bq
	g1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[275])))
	g4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[276])))
	br = Fn2090(m, b+24, b+256, g2, g3, g4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[277]))) = br
	if br == 0 {
		goto a
	}
	i = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = g8
	bs = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bs
	g9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	hb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[282])))
	hc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[283])))
	bt = Fn2090(m, b+20, b+256, ha, hb, hc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[284]))) = bt
	if bt == 0 {
		goto a
	}
	q = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[21])))
	hj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[290])))
	hk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[291])))
	bu = Fn2090(m, b+16, b+256, hi, hj, hk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[292]))) = bu
	if bu == 0 {
		goto a
	}
	t = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = hm
	bv = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bv
	hn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[21])))
	hp = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[294])))
	hq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[295])))
	bw = Fn2090(m, b+12, b+256, ho, hp, hq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[296]))) = bw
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
func Fn3340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, ce, b, at, G, au, V, av, W, aw, X, ax, cf, cg, Y, ay int32
	var Z, az, aa, aA, H, ch, ci, cj, ck, cl, aB, aC, ab, ac, cm, ad int32
	var ae, o, p, cn, co, cp, cq, aD, d, cr, aE, cs, ct, cu, aF, aG int32
	var aH, q, cv, aI, aJ, aK, I, aL, aM, aN, aO, cw, cx, cy, cz, aP int32
	var h, cA, cB, e, i, aQ, cC, cD, cE, af, cF, aR, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, t, j, aS, cS, cT, cU, aT, u int32
	var aU, aV, cV, cW, ag, ah, aW, aX, aY, aZ, v, a0, ai, a1, w, a2 int32
	var a3, a4, a5, a6, a7, a8, aj, a9, cX, cY, cZ, c0, ba, c1, ak, c2 int32
	var x, bb, bc, c3, c4, c5, bd, f, k, be, c6, c7, c8, bf, c9, da int32
	var y, bg, bh, db, dc, al, am, bi, bj, bk, bl, r, z, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, J, bw, bx, K, by, dd, de, df, dg int32
	var dh, di, dj, bz, an, dk, bA, ao, A, dl, dm, bB, bC, dn, g, bD int32
	var do, dp, dq, bE, bF, ap, dr, bG, ds, B, dt, C, bH, bI, du, dv int32
	var L, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, D, bS, bT, bU, bV, aq, N, ar, bW, bX, l, n int32
	var bY, bZ, c, b0, s, O, b1, b2, P, b3, b4, Q, b5, b6, E, R int32
	var dG, dH, dI, S, b7, b8, T, b9, ca, U, cb, cc, cd, F int32
	var dJ, dK int64
	_, _, _, _, _, _, _, _, _, _, _ = cj, cu, cy, cE, cZ, c8, df, dq, dA, dF, dI
	as = 0
	ce = m.G0
	b = ce - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 0
	at = m.G1
	dJ = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[298])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dK
	if l3 == as {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto c
	}
	if G == 0 {
		goto p
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = H + 69485
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = H + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = H + 21920
	ch = m.G12
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, H+104287, b+144)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if T == 0 {
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b9 {
		goto h
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ca
	if ca != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if U == 0 {
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cb {
		goto i
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cc
	if cc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	cd = m.G1
	Fn3081(m, cd+69438, 1938, cd+843)
	a = m.M
	F = 0
e:
	m.G0 = b + 256
	return F
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if S == 0 {
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b7 {
		goto d
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b8
	if b8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = R + 69485
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = R + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = R + 21920
	dG = m.G12
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, R+104287, b+176)
	a = m.M
	goto c
S:
	E = p + 2
	goto b
T:
	E = p + 3
	goto b
U:
	E = l2 + ac
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cr != 0 {
		goto V
	}
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 48253
	cs = m.G13
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, aE+57119, b)
	a = m.M
	c = 1940
a:
	b0 = m.G1
	Fn3081(m, b0+69438, c, b0+843)
	a = m.M
	s = 0
s:
	O = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if O == 0 {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b1 {
		goto j
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b2
	if b2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if P == 0 {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b3 {
		goto k
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b4
	if b4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if Q == 0 {
		F = s
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b5 {
		F = s
		goto e
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b6
	if b6 != 0 {
		F = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	F = s
	goto e
t:
	aB = 3
	aC = l2 & aB
	if aC == aB {
		ae = l2
		goto W
	}
	ab = b + 232 + l2<<2
	ac = 0
X:
	cm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cm == 0 {
		goto U
	}
	ad = ac + 1
	if aC^ad != 3 {
		ab = ab + 4
		ac = ad
		goto X
	}
	ae = l2 + ad
W:
	if uint32(l2) < 3 {
		goto f
	}
	o = b + 232 + ae<<2
	p = ae
Y:
	cn = *(*int32)(unsafe.Add(a, uint32(o)))
	if cn == 0 {
		E = p
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if co != 0 {
		goto Z
	}
	E = p + 1
	goto b
P:
	ck = m.G1
	cl = Fn3189(m, l3, au, b+208, b+232, l2, G, ck+69485)
	a = m.M
	if cl < 0 {
		goto c
	}
	goto t
p:
	if l2 != 3 {
		goto R
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aa
	goto f
q:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = X
	cf = m.G1
	cg = Fn3189(m, l3, au, b+208, b+232, l2, G, cf+69485)
	a = m.M
	if cg < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto t
r:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = W
	goto q
Q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = av + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = V
	goto r
Z:
	cp = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cp == 0 {
		goto S
	}
	cq = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if cq == 0 {
		goto T
	}
	aD = p + 4
	if aD != 3 {
		o = o + 16
		p = aD
		goto Y
	}
	goto f
V:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+232))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+236))
	q = Fn3281(m, aG, aH)
	a = m.M
	if q == 0 {
		c = 1940
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = Fn3203(m, cv, q, 1)
	a = m.M
	if aI != 0 {
		goto ag
	}
	aq = 1940
	N = q
	ar = 0
ah:
	bW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bW {
		goto u
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bX
	if bX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	if ar == 0 {
		c = aq
		goto a
	}
	l = aq
	n = ar
g:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		c = l
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	if bZ != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = l
	goto a
ag:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aI
	if I == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if aN == 0 {
		aO = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO + 48249
		cw = m.G13
		cx = *(*int32)(unsafe.Add(a, uint32(cw)))
		cy = m.Env.PyErr_Format(m, cx, aO+57119, b+16)
		a = m.M
		c = 1941
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = Fn3251(m, cz, aN)
	a = m.M
	if !(0 <= aP) {
		c = 1941
		goto a
	}
	if aP == 0 {
		goto ai
	}
	h = 1942
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[299])))
	e = Fn3063(m, cB)
	a = m.M
	if e == 0 {
		c = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if i != 0 {
		goto aj
	}
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ + 48249
	cC = m.G13
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, aQ+57119, b+128)
	a = m.M
ak:
	D = 0
al:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto w
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if D == 0 {
		c = h
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bU {
		c = h
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bV
	if bV != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = h
	goto a
ai:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aj != 0 {
		goto am
	}
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a9 + 47947
	cX = m.G13
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, a9+57119, b+32)
	a = m.M
	c = 1943
	goto a
aj:
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cF = m.G27
	if af != cF {
		goto an
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		j = i
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aR + 1
	cG = *(*int32)(unsafe.Add(a, uint32(d)+48))
	t = cG
m:
	if t == 0 {
		goto ak
	}
	j = t
ao:
	aS = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	cU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	u = Fn3230(m, b+208, 3, cU+38, aT<<25>>31+int32(uint32(aT)>>2)&7)
	a = m.M
	if u == 0 {
		D = j
		goto al
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	cV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = m.G21
	if cV == cW {
		goto ap
	}
	v = e
	a0 = b + 252
	ai = 0
	a1 = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = u
	w = Fn3071(m, v, a0, a1, 0)
	a = m.M
	Fn3049(m, ai)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if w == 0 {
		c = h
		goto a
	}
	a6 = 0
	Fn3118(m, w, a6, a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		c = h
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = h
	goto a
an:
	cH = m.G28
	if af == cH {
		cI = m.G28
		cJ = *(*int32)(unsafe.Add(a, uint32(cI)+44))
		cK = m.T0[cJ].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		t = cK
		goto m
	}
	cL = m.G29
	if af == cL {
		cM = m.G29
		cN = *(*int32)(unsafe.Add(a, uint32(cM)+44))
		cO = m.T0[cN].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		t = cO
		goto m
	}
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[302])))
	cR = m.Env.PyObject_Format(m, i, cQ)
	a = m.M
	t = cR
	goto m
ap:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aW + 1
ar:
	aX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aX {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aX + 1
as:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	v = ag
	a0 = b + 248
	ai = ah
	a1 = 2
	goto aq
am:
	c0 = m.G5
	if aj != c0 {
		g = aj
		goto B
	}
	ba = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[303])))
	ak = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[304])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, c1, ak, c2)
	a = m.M
	if x == 0 {
		goto at
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		f = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bb + 1
	f = x
C:
	k = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if k != 0 {
		goto au
	}
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be + 33051
	c6 = m.G13
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, be+57119, b+48)
	a = m.M
	l = 1944
	n = f
	goto g
D:
	dB = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dB
	dC = m.G1
	dD = m.G12
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, dC+61493, b+112)
	a = m.M
	l = 1946
	n = g
	goto g
E:
	dw = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dw
	dx = m.G1
	dy = m.G12
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, dx+38009, b+80)
	a = m.M
	c = 1945
	goto a
B:
	if g != 0 {
		goto av
	}
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD + 47947
	do = m.G13
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, bD+57119, b+96)
	a = m.M
	c = 1946
	goto a
at:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto F
	}
	c3 = m.G16
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, bc, c4)
	a = m.M
	if c5 != 0 {
		goto aw
	}
	c = 1944
	goto a
F:
	bd = Fn3084(m, ak)
	a = m.M
	if bd != 0 {
		f = bd
		goto C
	}
	c = 1944
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
au:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bf + 1
ax:
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[305])))
	y = m.Env.PyBytes_Join(m, da, k)
	a = m.M
	if y == 0 {
		aq = 1944
		N = k
		ar = f
		goto ah
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	db = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dc = m.G21
	if db == dc {
		goto ay
	}
	r = 0
	z = f
	bm = b + 212
	bn = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = r
	bo = 0
	bp = Fn3071(m, z, bm, bn, bo)
	a = m.M
	if r == bo {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bs {
		goto H
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bt
	if bt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	if bp != 0 {
		goto aA
	}
	c = 1944
	goto a
ay:
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bi {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bi + 1
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bj {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bj + 1
aC:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto J
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	r = am
	z = al
	bm = b + 208
	bn = 2
	goto az
aA:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bp
	if J == 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	K = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if K == 0 {
		by = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = by + 33051
		dd = m.G13
		de = *(*int32)(unsafe.Add(a, uint32(dd)))
		df = m.Env.PyErr_Format(m, de, by+57119, b+64)
		a = m.M
		c = 1945
		goto a
	}
	dg = m.G5
	if K == dg {
		dh = m.G1
		di = m.G12
		dj = *(*int32)(unsafe.Add(a, uint32(di)))
		m.Env.PyErr_SetString(m, dj, dh+61101)
		a = m.M
		c = 1945
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bz)+56))
	if an == 0 {
		goto E
	}
	dk = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if dk == 0 {
		goto E
	}
	bA = 1945
	ao = m.G5
	A = m.Env.PySlice_New(m, ao, ao, ao)
	a = m.M
	if A == 0 {
		c = bA
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(an)+8))
	dm = m.T0[dl].(func(*base.Module, int32, int32, int32) int32)(m, K, A, 0)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	if dm < 0 {
		c = bA
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = dn
	goto B
av:
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bE + 1
aD:
	bF = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bF)+56))
	if ap == 0 {
		goto D
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if dr == 0 {
		goto D
	}
	bG = 1946
	ds = m.G5
	B = m.Env.PySlice_New(m, aH, aG, ds)
	a = m.M
	if B == 0 {
		l = bG
		n = g
		goto g
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	C = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, aF, B)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	if C == 0 {
		l = bG
		n = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = C
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	L = m.Env.PyObject_VectorcallMethod(m, dv, b+208, int32(-2147483646), int32(0))
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	if L == 0 {
		c = 1946
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
O:
	bP = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bQ {
		s = bP
		goto s
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ + 1
	s = bR
	goto s
}
func Fn3963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	h9 = *(*int64)(unsafe.Add(a, uint32(cL)+uint32(_consts[307])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(cL)+uint32(_consts[308])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bt + 10220
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bt + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bt + 21920
	gm = m.G12
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = m.Env.PyErr_Format(m, gn, bt+104287, b)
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
	Fn3858(m, gg+10207, 156, gg+2595)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bN + 10220
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bN + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bN + 21920
	h6 = m.G12
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = m.Env.PyErr_Format(m, h7, bN+104287, b+32)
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
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[309])))
	cZ = Fn3952(m, r, gB)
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
	Fn3858(m, fN+10207, bf, fN+2595)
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
	gr = Fn3913(m, l3, cM, b+64, b+88, l2, bs, gq+10220)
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
	gl = Fn3913(m, l3, cM, b+64, b+88, l2, bs, gk+10220)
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
	b1 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[310])))
	cX = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < cX {
		w = b1
		n = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = cX + 1
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[310])))
	w = gz
	n = b
	goto d
aJ:
	if cZ == 0 {
		goto aW
	}
	gC = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[311])))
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
	gK = m.G28
	gL = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[312])))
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
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[313])))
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
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[314])))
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
	gS = m.G29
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
	gO = m.G28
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
	dc = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[315])))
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
	g0 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[316])))
	b4 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[317])))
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
	g5 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[316])))
	b5 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[318])))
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
	hb = m.G21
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
	aE = Fn3857(m, aT, dq, dr)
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
	dx = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[319])))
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
	g2 = m.G16
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = m.Env.PyErr_GivenExceptionMatches(m, dg, g3)
	a = m.M
	if g4 == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	dh = Fn3865(m, b4)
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
	g7 = m.G16
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = m.Env.PyErr_GivenExceptionMatches(m, dk, g8)
	a = m.M
	if g9 == 0 {
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	dl = Fn3865(m, b5)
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
	hh = m.G21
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
	p = Fn3857(m, aU, dD, dE)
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
	hi = m.G32
	if dN == hi {
		goto bw
	}
	hj = m.G31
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
	hn = m.G32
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
	hL = m.G21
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
	l = Fn3857(m, ac, bE, bD)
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
	hp = m.G23
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = Fn3950(m, d0, hq)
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
	d3 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[319])))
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
	d6 = Fn3953(m, Z, aa)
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
	eb = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[311])))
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
	hC = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[320])))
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
	hA = Fn3956(m, e, ab)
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
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[321])))
	hF = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	hG = m.G27
	if hF == hG {
		A = bB
		goto bU
	}
	el = Fn3940(m, bB, hE)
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
	hH = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	hJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	en = 2
	eo = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ep = Fn3941(m, b+64, 3, hJ+en, eo<<25>>31+int32(uint32(eo)>>(uint(en)%32))&7)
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
		hO = Fn3929(m, aB, i)
		a = m.M
		ad = hO
		goto au
	}
bZ:
	hP = Fn3930(m, aB, i)
	a = m.M
	ad = hP
	goto au
bY:
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hR = m.G21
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
	q = Fn3857(m, ae, bF, bG)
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
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[321])))
	hU = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	hV = m.G27
	if hU == hV {
		s = bH
		goto ax
	}
	e1 = Fn3940(m, bH, hT)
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
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[321])))
	hY = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	hZ = m.G27
	if hY == hZ {
		D = bI
		goto ay
	}
	e3 = Fn3940(m, bI, hX)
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
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[322])))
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
	v = Fn3941(m, b+64, 3, h2+h3+cr, e5<<(uint(e6)%32)>>(uint(e7)%32)+int32(uint32(e5)>>(uint(cr)%32))&e8|(e4<<(uint(e6)%32)>>(uint(e7)%32)+int32(uint32(e4)>>(uint(cr)%32))&e8))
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
func Fn4554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bn, eu, b, Z, bo, aJ, aK, bp, aL, bq, aM, br, aN, bs, aO, bt int32
	var aP, bu, aQ, bv, ev, bw, ew, ex, ey, bx, ez, eA, eB, eC, by, eD int32
	var eE, bz, aa, bA, ab, bB, eF, bC, eG, bD, ac, bE, eH, bF, eI, bG int32
	var ad, eJ, aR, eK, aS, bH, aT, bI, aU, bJ, aV, bK, aW, bL, aX, bM int32
	var aY, bN, eL, eM, bO, eN, eO, eP, eQ, bP, eR, eS, bQ, ae, bR, aZ int32
	var bS, eT, bT, eU, bU, a0, bV, eV, bW, eW, bX, K, eX, bY, bZ, eY int32
	var eZ, e0, L, N, O, e1, e2, b0, a1, a2, b1, e3, a3, e4, P, b2 int32
	var b3, e5, e6, e7, b4, a4, s, e8, b5, e9, b6, fa, fb, k, b7, b8 int32
	var fc, fd, af, a5, b9, ca, cb, cc, cd, ce, cf, Q, fe, ff, cg, fg int32
	var ag, ch, ci, cj, ck, cl, ah, cm, cn, co, cp, fh, a6, fi, R, cq int32
	var cr, fj, fk, fl, cs, a7, t, fm, ct, fn, cu, fo, fp, f, l, cv int32
	var cw, fq, fr, ai, a8, cx, cy, cz, cA, E, cB, cC, S, cD, n, cE int32
	var cF, cG, cH, p, fs, cI, cJ, u, ft, cK, cL, cM, c, fu, cN, cO int32
	var v, cP, cQ, cR, aj, fv, w, cS, fw, ak, a9, cT, cU, cV, cW, T int32
	var F, cX, cY, ba, g, cZ, c0, c1, c2, c3, c4, c5, al, fx, bb, x int32
	var fy, c6, bc, c7, bd, c8, fz, y, z, A, q, c9, be, bf, bg, U int32
	var o, da, db, dc, dd, fA, fB, fC, fD, de, df, dg, dh, di, dj, dk int32
	var fE, dl, fF, dm, fG, fH, bh, dn, do, fI, bi, fJ, fK, dp, fL, fM int32
	var fN, fO, G, dq, dr, ds, dt, fP, fQ, du, dv, dw, dx, fR, bj, fS int32
	var V, dy, dz, fT, fU, fV, bk, fW, fX, r, dA, fY, fZ, f0, f1, f2 int32
	var am, an, dB, dC, dD, dE, H, W, dF, dG, f3, B, dH, dI, dJ, dK int32
	var dL, dM, dN, dO, f4, d, e, h, i, j, ao, dP, dQ, I, J, X int32
	var ap, dR, dS, aq, dT, dU, dV, bl, ar, as, at, dW, dX, C, D, dY int32
	var dZ, au, d0, d1, av, d2, d3, aw, d4, d5, ax, d6, d7, ay, d8, d9 int32
	var az, ea, eb, aA, ec, ed, ee, aB, f5, f6, f7, aC, ef, eg, aD, eh int32
	var ei, aE, ej, ek, aF, el, em, aG, en, eo, aH, ep, eq, aI, er, es int32
	var et, Y int32
	var bm, f8, f9, ga, gb int64
	_, _, _, _ = eX, e0, f0, f7
	bn = 0
	eu = m.G0
	b = eu - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bn
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bm
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bm
	Z = m.G1
	f8 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[324])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = gb
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == bn {
		goto I
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aJ < 0 {
		goto h
	}
	if aJ == 0 {
		goto I
	}
	switch l2 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	case 5:
		goto O
	case 6:
		goto P
	case 7:
		goto av
	default:
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 62333
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 21920
	eX = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ax
	}
	bY = K + 5130
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bY
	if l2 < 2 {
		goto az
	}
	bZ = 7
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	eY = m.G12
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = m.Env.PyErr_Format(m, eZ, K+104287, b)
	a = m.M
d:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aD == 0 {
		goto i
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eh {
		goto i
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ei
	if ei != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
i:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aE == 0 {
		goto j
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ej {
		goto j
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ek
	if ek != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
j:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aF == 0 {
		goto k
	}
	el = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < el {
		goto k
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = em
	if em != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aG == 0 {
		goto l
	}
	en = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < en {
		goto l
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eo
	if eo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
l:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aH == 0 {
		goto m
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ep {
		goto m
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eq
	if eq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
m:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aI == 0 {
		goto n
	}
	er = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < er {
		goto n
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = es
	if es != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
n:
	et = m.G1
	Fn4346(m, et+62326, 611, et+2225)
	a = m.M
	Y = 0
e:
	m.G0 = b + 160
	return Y
h:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aC == 0 {
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ef {
		goto d
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eg
	if eg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto d
Q:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB + 62333
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB + 21920
	f5 = m.G12
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = m.Env.PyErr_Format(m, f6, aB+104287, b+48)
	a = m.M
	goto h
c:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a2
	b1 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[327])))
	a3 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[328])))
	e4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, e3, a3, e4)
	a = m.M
	if P == a2 {
		goto aB
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b2 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b2 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = P
	s = P
aD:
	e8 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[329])))
	e9 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(e9)+72))
	if b6 == 0 {
		goto aE
	}
	fa = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, s, b5)
	a = m.M
	k = fa
aF:
	if k == 0 {
		goto R
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b7 {
		goto S
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b8
	if b8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	fc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fd = m.G21
	if fc == fd {
		goto aG
	}
	cd = 0
	ce = b + 112 | 4
	cf = -2147483645
	Q = k
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	fe = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ff
	cg = 0
	fg = Fn4371(m, Q, ce, cf, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fg
	ag = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ag == cg {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ch {
		goto o
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ci
	if ci != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ck {
		goto T
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cl
	if cl != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ah != 0 {
		goto aI
	}
	I = cj
	J = 0
	X = 651
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ap == 0 {
		goto p
	}
	dR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dR {
		goto p
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dS
	if dS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
p:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aq == 0 {
		goto q
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dT {
		goto q
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dU
	if dU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
q:
	dV = m.G1
	Fn4346(m, dV+62326, X, dV+2225)
	a = m.M
	bl = 0
	if I == bl {
		C = bl
		D = J
		goto r
	}
	ar = bl
	as = I
	at = J
aJ:
	dW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dW {
		C = ar
		D = at
		goto r
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dX
	if dX != 0 {
		C = ar
		D = at
		goto r
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	C = ar
	D = at
r:
	if D == 0 {
		goto s
	}
	dY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dY {
		goto s
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dZ
	if dZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	au = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if au == 0 {
		goto t
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < d0 {
		goto t
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = d1
	if d1 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
t:
	av = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if av == 0 {
		goto u
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < d2 {
		goto u
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = d3
	if d3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aw == 0 {
		goto v
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d4 {
		goto v
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = d5
	if d5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
v:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ax == 0 {
		goto w
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d6 {
		goto w
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = d7
	if d7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
w:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ay == 0 {
		goto x
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d8 {
		goto x
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = d9
	if d9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
x:
	az = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if az == 0 {
		goto y
	}
	ea = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ea {
		goto y
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eb
	if eb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
y:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aA == 0 {
		Y = C
		goto e
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ec {
		Y = C
		goto e
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ed
	if ed != 0 {
		Y = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	Y = C
	goto e
I:
	switch l2 + -2 {
	case 0:
		goto U
	case 1:
		goto V
	case 2:
		goto W
	case 3:
		goto X
	case 4:
		goto Y
	case 5:
		goto aK
	default:
		goto aw
	}
J:
	ev = m.G1
	bw = 0
	ew = Fn4490(m, l3, l1+l2<<2, b+112, b+80, l2, aJ, ev+62333, bw)
	a = m.M
	if ew < bw {
		goto h
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ex != 0 {
		goto aL
	}
	ey = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < bx {
		goto aM
	}
	ez = m.G10
	*(*int32)(unsafe.Add(a, uint32(ez))) = bx + 1
aM:
	eA = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eA
aL:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if eB != 0 {
		goto aN
	}
	eC = m.G5
	by = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < by {
		goto aO
	}
	eD = m.G5
	*(*int32)(unsafe.Add(a, uint32(eD))) = by + 1
aO:
	eE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eE
aN:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bz != 0 {
		ab = bz
		goto aP
	}
	aa = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bA {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bA + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = aa
aP:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bB != 0 {
		ac = bB
		goto aR
	}
	eF = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < bC {
		goto aS
	}
	eG = m.G10
	*(*int32)(unsafe.Add(a, uint32(eG))) = bC + 1
aS:
	bD = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	ac = bD
aR:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bE != 0 {
		ad = bE
		goto aT
	}
	eH = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < bF {
		goto aU
	}
	eI = m.G10
	*(*int32)(unsafe.Add(a, uint32(eI))) = bF + 1
aU:
	bG = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bG
	ad = bG
aT:
	if 1 < uint32(l2) {
		L = ab
		N = ac
		O = ad
		goto c
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if eJ == 0 {
		ee = l2
		goto Q
	}
	aR = l2 + 1
	if aR == 2 {
		L = ab
		N = ac
		O = ad
		goto c
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b+80+aR<<2)))
	if eK == 0 {
		ee = aR
		goto Q
	}
	L = ab
	N = ac
	O = ad
	goto c
K:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bv {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bv + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	goto J
L:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bu {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bu + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	goto K
M:
	aO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bt {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bt + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	goto L
N:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bs {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bs + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	goto M
O:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	br = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < br {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = br + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	goto N
P:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bq {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bq + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aL
	goto O
av:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bp {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bp + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	goto P
U:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bM {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bM + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bN = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < bN {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = bN + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aY
	eL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if eL != 0 {
		goto a4
	}
	eM = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < bO {
		goto a5
	}
	eN = m.G10
	*(*int32)(unsafe.Add(a, uint32(eN))) = bO + 1
a5:
	eO = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eO
a4:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if eP != 0 {
		goto a6
	}
	eQ = m.G5
	bP = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < bP {
		goto a7
	}
	eR = m.G5
	*(*int32)(unsafe.Add(a, uint32(eR))) = bP + 1
a7:
	eS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eS
a6:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bQ != 0 {
		aZ = bQ
		goto a8
	}
	ae = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bR {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bR + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	aZ = ae
a8:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bS != 0 {
		a0 = bS
		goto ba
	}
	eT = m.G10
	bT = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < bT {
		goto bb
	}
	eU = m.G10
	*(*int32)(unsafe.Add(a, uint32(eU))) = bT + 1
bb:
	bU = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bU
	a0 = bU
ba:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bV != 0 {
		L = aZ
		N = a0
		O = bV
		goto c
	}
	eV = m.G10
	bW = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < bW {
		goto bc
	}
	eW = m.G10
	*(*int32)(unsafe.Add(a, uint32(eW))) = bW + 1
bc:
	bX = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	L = aZ
	N = a0
	O = bX
	goto c
V:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bL {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bL + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	goto U
W:
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bK {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bK + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aV
	goto V
X:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bJ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bJ + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aU
	goto W
Y:
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < bI {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = bI + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aT
	goto X
aK:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < bH {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = bH + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	goto Y
ax:
	bY = K + 5883
	goto ay
az:
	bZ = 2
	goto aA
b:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ao == 0 {
		I = h
		J = i
		X = j
		goto f
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dP {
		I = h
		J = i
		X = j
		goto f
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dQ
	if dQ != 0 {
		I = h
		J = i
		X = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	I = h
	J = i
	X = j
	goto f
a:
	h = 0
	i = d
	j = e
	goto b
R:
	d = 0
	e = 651
	goto a
aB:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto Z
	}
	e5 = m.G16
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_GivenExceptionMatches(m, b3, e6)
	a = m.M
	if e7 != 0 {
		goto bi
	}
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b4
	d = b4
	e = 651
	goto a
Z:
	a4 = Fn4370(m, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a4
	if a4 == 0 {
		goto R
	}
	s = a4
	goto aD
bi:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
aE:
	fb = m.Env.PyObject_GetAttr(m, s, b5)
	a = m.M
	k = fb
	goto aF
aG:
	af = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = af
	a5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < b9 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = b9 + 1
bj:
	ca = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ca {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ca + 1
bk:
	cb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cb {
		goto aa
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cc
	if cc != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	cd = af
	ce = b + 112
	cf = 4
	Q = a5
	goto aH
aI:
	cm = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cm {
		goto ab
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cn
	if cn != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ab:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = co
	cp = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[327])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[331])))
	fi = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fh, a6, fi)
	a = m.M
	if R == co {
		goto bl
	}
	cq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cq {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = cq + 1
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = R
	t = R
bn:
	fm = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[332])))
	fn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(fn)+72))
	if cu == 0 {
		goto bo
	}
	fo = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, t, ct)
	a = m.M
	f = fo
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	l = 652
	if f != 0 {
		goto bq
	}
	d = 0
	e = l
	goto a
bl:
	cr = m.Env.PyErr_Occurred(m)
	a = m.M
	if cr == 0 {
		goto ac
	}
	fj = m.G16
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = m.Env.PyErr_GivenExceptionMatches(m, cr, fk)
	a = m.M
	if fl != 0 {
		goto br
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cs
	d = cs
	e = 652
	goto a
ac:
	a7 = Fn4370(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a7
	if a7 != 0 {
		t = a7
		goto bn
	}
	d = 0
	e = 652
	goto a
br:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bo:
	fp = m.Env.PyObject_GetAttr(m, t, ct)
	a = m.M
	f = fp
	goto bp
bq:
	cv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cv {
		goto ad
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cw
	if cw != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fr = m.G21
	if fq == fr {
		goto bs
	}
	E = 0
	cB = b + 116
	cC = -2147483647
	S = f
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	cD = 0
	n = Fn4371(m, S, cB, cC, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = n
	if E == cD {
		goto z
	}
	cE = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cE {
		goto z
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cF
	if cF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	cG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cG {
		goto ae
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cH
	if cH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ae:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = p
	if n == p {
		d = p
		e = l
		goto a
	}
	fs = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[333])))
	u = m.Env.X_PyType_Lookup(m, cI, cJ)
	a = m.M
	if u == 0 {
		goto bu
	}
	ft = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(ft)+136))
	if cK != 0 {
		goto bv
	}
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cL {
		c = u
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = cL + 1
	c = u
af:
	fu = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[334])))
	v = m.Env.X_PyType_Lookup(m, cN, cO)
	a = m.M
	if v == 0 {
		goto bw
	}
	cP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+136))
	if cQ != 0 {
		goto bx
	}
	cR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cR {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cR + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	w = v
	cS = cP
bz:
	fw = m.G21
	if cS == fw {
		goto bA
	}
	T = w
	F = 0
	cX = b + 116
	cY = -2147483648
bB:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	g = Fn4371(m, T, cX, cY, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	if F == ba {
		goto A
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cZ {
		goto A
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c0
	if c0 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	c1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c1 {
		goto ag
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c2
	if c2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ag:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c3
	if g == c3 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c4 {
		goto ah
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c5
	if c5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	al = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(al)+92))
	bb = fx
bC:
	x = *(*int32)(unsafe.Add(a, uint32(bb)))
	if x == 0 {
		goto bD
	}
	fy = m.G5
	if x != fy {
		goto bE
	}
bD:
	c6 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if c6 != 0 {
		bb = c6
		goto bC
	}
	bc = 0
	y = bc
	z = bc
	A = bc
bF:
	q = m.Env.PySequence_List(m, g)
	a = m.M
	if q != 0 {
		goto bG
	}
	c9 = m.G1
	Fn4346(m, c9+62326, 653, c9+2225)
	a = m.M
	Fn4347(m, al, b+152, b+156, b+148)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bg
	U = m.Env.PyTuple_FromArray(m, b+112, int32(3))
	a = m.M
	if U == 0 {
		goto C
	}
	o = Fn4363(m, c, U, 0)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < da {
		goto ai
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = db
	if db != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	dc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dc {
		goto aj
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dd
	if dd != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	if o == 0 {
		goto C
	}
	fA = m.G9
	if o == fA {
		goto ak
	}
	fB = m.G10
	if o == fB {
		goto ak
	}
	fC = m.G5
	if o != fC {
		goto bH
	}
ak:
	fD = m.G9
	bh = base.B2i32(o == fD)
bI:
	dn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dn {
		goto al
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = do
	if do != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	if bh < 0 {
		goto C
	}
	if bh != 0 {
		goto bJ
	}
	fI = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4391(m, fI, be, bf, bg)
	a = m.M
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bi
C:
	Fn4348(m, al, z, A, y)
	a = m.M
	h = g
	i = 0
	j = l
	goto b
bs:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cx {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cx + 1
bK:
	cy = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cy {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cy + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ai
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		goto am
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cA
	if cA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	E = a8
	cB = b + 112
	cC = 2
	S = ai
	goto bt
an:
	if q != 0 {
		goto bM
	}
	dA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dA + 20338
	fY = m.G38
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	f0 = m.Env.PyErr_Format(m, fZ, dA+7505, b+32)
	a = m.M
	h = g
	i = 0
	j = 654
	goto b
bu:
	fW = m.G4
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	m.Env.PyErr_SetObject(m, fX, cJ)
	a = m.M
	d = p
	e = l
	goto a
bv:
	cM = m.T0[cK].(func(*base.Module, int32, int32, int32) int32)(m, u, n, cI)
	a = m.M
	if cM == 0 {
		d = p
		e = l
		goto a
	}
	c = cM
	goto af
g:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dw
	dx = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[327])))
	bj = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[335])))
	fS = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fR, bj, fS)
	a = m.M
	if V == dw {
		goto bN
	}
	dy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dy {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = dy + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = V
	r = V
	goto an
bJ:
	Fn4328(m, be)
	a = m.M
	Fn4328(m, bf)
	a = m.M
	Fn4328(m, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	Fn4348(m, al, z, A, y)
	a = m.M
	goto g
B:
	du = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < du {
		d = p
		e = l
		goto a
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dv
	if dv != 0 {
		d = p
		e = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = p
	e = l
	goto a
bw:
	fP = m.G4
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	m.Env.PyErr_SetObject(m, fQ, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	goto B
bx:
	aj = m.T0[cQ].(func(*base.Module, int32, int32, int32) int32)(m, v, n, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aj
	if aj == 0 {
		goto B
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	w = aj
	cS = fv
	goto bz
bA:
	ak = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cT {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cT + 1
bP:
	cU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cU {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = cU + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ak
	cV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cV {
		goto ao
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cW
	if cW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ao:
	T = ak
	F = a9
	cX = b + 112
	cY = 1
	goto bB
bE:
	c7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c7 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = c7 + 1
bR:
	bd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c8 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = c8 + 1
bS:
	fz = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	y = fz
	z = bd
	A = x
	goto bF
D:
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dq {
		goto ap
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dr
	if dr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	if G == 0 {
		h = g
		i = q
		j = l
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ds {
		goto g
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dt
	if dt != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto g
bT:
	fJ = m.G1
	fK = m.Env.Py_EnterRecursiveCall(m, fJ+11065)
	a = m.M
	if fK != 0 {
		goto aq
	}
	dp = m.T0[dm].(func(*base.Module, int32, int32, int32) int32)(m, c, dl, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dp != 0 {
		G = dp
		goto D
	}
	fL = m.Env.PyErr_Occurred(m)
	a = m.M
	if fL != 0 {
		goto aq
	}
	fM = m.G1
	fN = m.G19
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	m.Env.PyErr_SetString(m, fO, fM+43629)
	a = m.M
aq:
	G = 0
	goto D
bH:
	fH = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	bh = fH
	goto bI
bG:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = de
	if z == de {
		goto E
	}
	df = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < df {
		goto E
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dg
	if dg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	if A == 0 {
		goto F
	}
	dh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dh {
		goto F
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = di
	if di != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if y == 0 {
		goto G
	}
	dj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dj {
		goto G
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dk
	if dk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	fE = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[336])))
	fF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(fF)+64))
	if dm != 0 {
		goto bT
	}
	fG = m.Env.PyObject_Call(m, c, dl, int32(0))
	a = m.M
	G = fG
	goto D
bN:
	dz = m.Env.PyErr_Occurred(m)
	a = m.M
	if dz == 0 {
		goto ar
	}
	fT = m.G16
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = m.Env.PyErr_GivenExceptionMatches(m, dz, fU)
	a = m.M
	if fV != 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	h = g
	i = q
	j = 654
	goto b
ar:
	bk = Fn4370(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bk
	if bk != 0 {
		r = bk
		goto an
	}
	h = g
	i = q
	j = 654
	goto b
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ar
bM:
	f1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	f2 = m.G21
	if f1 == f2 {
		goto bV
	}
	H = 0
	W = r
	dF = -2147483648
	dG = b + 112 | 4
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	f3 = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[337])))
	if B == 0 {
		goto bX
	}
	dH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dH {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dH + 1
bY:
	dI = m.Env.PyObject_Vectorcall(m, W, dG, dF, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dI
	if H == 0 {
		goto H
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dJ {
		goto H
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dK
	if dK != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dL {
		goto as
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dM
	if dM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
as:
	dN = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dN {
		goto at
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dO
	if dO != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if dI != 0 {
		goto bZ
	}
bX:
	h = g
	i = q
	j = 654
	goto b
bV:
	am = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = am
	an = *(*int32)(unsafe.Add(a, uint32(r)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dB {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dB + 1
b0:
	dC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dC {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = dC + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = an
	dD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dD {
		goto au
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dE
	if dE != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
au:
	H = am
	W = an
	dF = 1
	dG = b + 112
	goto bW
bZ:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	ar = f4
	as = g
	at = q
	goto aJ
}
func Fn6054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gc = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gc
	ig = *(*int64)(unsafe.Add(a, uint32(cC)+uint32(_consts[339])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY + 16636
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aY + 21920
	gf = m.G12
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, aY+104287, b+48)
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
	Fn5898(m, ga+16607, 155, ga+1745)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE + 16636
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bE + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bE + 21920
	ic = m.G12
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_Format(m, id, bE+104287, b+80)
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
	gq = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[340])))
	bQ = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[341])))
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
	gw = m.G21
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
	j = Fn5893(m, ak, cW, cX, cY)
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
	gx = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[340])))
	bT = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[342])))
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
	Fn5898(m, fV+16607, bB, fV+1745)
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
	gj = Fn6017(m, l3, cD, b+128, bM, b+112, l2, aX, gi+16636, bM)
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
	ge = Fn6017(m, l3, cD, b+128, bJ, b+112, l2, aX, gd+16636, bJ)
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
	gs = m.G16
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = m.Env.PyErr_GivenExceptionMatches(m, cQ, gt)
	a = m.M
	if gu == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cR = Fn5901(m, bQ)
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
	gz = m.G16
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
	c8 = Fn5901(m, bT)
	a = m.M
	if c8 == 0 {
		cA = aZ
		goto w
	}
	k = c8
	goto S
a9:
	di = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gE = m.G32
	if di == gE {
		goto ba
	}
	gF = m.G31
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
	gJ = m.G32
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
	hP = m.G31
	if eQ == hP {
		goto bh
	}
	hQ = m.G32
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
	h3 = m.G27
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
	h5 = m.G27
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
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[343])))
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
	h8 = Fn6026(m)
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
	gP = m.G21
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
	c = Fn5893(m, R, a6, a5, dH)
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
	gQ = m.G9
	if c == gQ {
		goto ar
	}
	gR = m.G10
	if c == gR {
		goto ar
	}
	gS = m.G5
	if c != gS {
		goto bs
	}
ar:
	gT = m.G9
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
	gL = m.G23
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = Fn5933(m, dw, gM)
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
	dS = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[344])))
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
	gY = m.G9
	if r == gY {
		goto as
	}
	gZ = m.G10
	if r == gZ {
		goto as
	}
	g0 = m.G5
	if r != g0 {
		goto bB
	}
as:
	g1 = m.G9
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
	dZ = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[344])))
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
	g6 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[346])))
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
	g8 = m.G9
	if v == g8 {
		goto av
	}
	g9 = m.G10
	if v == g9 {
		goto av
	}
	ha = m.G5
	if v != ha {
		goto bH
	}
av:
	hb = m.G9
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
	b6 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[345])))
	ee = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741824 <= ee {
		w = b6
		goto ax
	}
	ej = ed + 926608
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
	en = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[344])))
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
	b7 = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[347])))
	ei = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ei {
		w = b7
		goto ax
	}
	ej = eh + 926560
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
	hh = m.G27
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
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[348])))
	u = hw
bQ:
	et = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < et {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = et + 1
bR:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hx = m.G27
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
	ac = Fn6024(m, b+128, 3, hJ+hK+hL, ew<<(uint(cb)%32)>>(uint(cc)%32)+int32(uint32(ew)>>(uint(cd)%32))&ce|(ev<<(uint(cb)%32)>>(uint(cc)%32)+int32(uint32(ev)>>(uint(cd)%32))&ce)|(ex<<(uint(cb)%32)>>(uint(cc)%32)+int32(uint32(ex)>>(uint(cd)%32))&ce))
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
	hi = m.G28
	if b8 != hi {
		goto bU
	}
	hj = m.G28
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
	hm = m.G29
	if b8 == hm {
		hn = m.G29
		ho = *(*int32)(unsafe.Add(a, uint32(hn)+44))
		hp = m.T0[ho].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ba = hp
		goto aB
	}
	hq = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[349])))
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
	hy = m.G28
	if ca != hy {
		goto bW
	}
	hz = m.G28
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
	hC = m.G29
	if ca == hC {
		hD = m.G29
		hE = *(*int32)(unsafe.Add(a, uint32(hD)+44))
		hF = m.T0[hE].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		bc = hF
		goto aC
	}
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[349])))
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
	S = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[350])))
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
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[351])))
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
	hT = m.G22
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, hS+104371, b)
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
	eY = 21920
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eX + eY
	hW = m.G22
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = m.Env.PyErr_Format(m, hX, eX+45284, b+16)
	a = m.M
	bh = cg
	goto l
b5:
	eY = 104833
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
	h1 = Fn6023(m, h0, 2)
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
	fw = 21920
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fv + fw
	h9 = m.G22
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = m.Env.PyErr_Format(m, ia, fv+45284, b+32)
	a = m.M
	co = C
	cp = cn
	cq = 0
	goto E
b8:
	fw = 104833
	goto b9
}
func Fn8722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fv = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fv
	hA = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[353])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aY + 20602
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aY + 21920
	fy = m.G12
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = m.Env.PyErr_Format(m, fz, aY+104287, b+16)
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
	Fn8478(m, ft+20578, 265, ft+2303)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt + 20602
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt + 21920
	hx = m.G12
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_Format(m, hy, bt+104287, b+48)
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
	fI = m.G11
	fJ = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[354])))
	if cm == fI {
		goto aB
	}
	fK = m.G33
	if cm != fK {
		goto aC
	}
aB:
	fL = Fn8720(m, k, cn)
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
	Fn8478(m, e6+20578, aH, e6+2303)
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
	fC = Fn8676(m, l3, cb, b+88, bB, b+80, l2, aX, fB+20602, bB)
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
	fx = Fn8676(m, l3, cb, b+88, by, b+80, l2, aX, fw+20602, by)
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
	aI = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[355])))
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
	ho = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[356])))
	bX = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[357])))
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
	eI = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[358])))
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
	fQ = m.G29
	if bF == fQ {
		goto l
	}
	fR = m.G28
	if bF != fR {
		goto a1
	}
	if l != aI {
		goto l
	}
	aJ = 1
	goto m
a1:
	fS = m.G27
	if bF != fS {
		goto l
	}
	if l != aI {
		goto aY
	}
	aJ = 1
	goto m
aZ:
	fT = m.G9
	if s == fT {
		goto Q
	}
	fU = m.G10
	if s == fU {
		goto Q
	}
	fV = m.G5
	if s != fV {
		goto a2
	}
Q:
	fW = m.G9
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
	fZ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[356])))
	bH = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[359])))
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
	f5 = m.G21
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
	e = Fn8476(m, aL, cG, cF, cH)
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
	cO = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[360])))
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
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[361])))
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
	gc = m.G9
	if c == gc {
		goto U
	}
	gd = m.G10
	if c == gd {
		goto U
	}
	ge = m.G5
	if c != ge {
		goto bf
	}
U:
	gf = m.G9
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
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[362])))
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
	f1 = m.G16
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
	bI = Fn8485(m, bH)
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
		*(*int32)(unsafe.Add(a, uint32(b))) = c2 + 16426
		gj = m.G4
		gk = *(*int32)(unsafe.Add(a, uint32(gj)))
		gl = m.Env.PyErr_Format(m, gk, c2+104538, b)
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
	gn = m.G11
	gp = m.G1
	if c3 == gn {
		goto bo
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[363])))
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
	gu = Fn8723(m, t, dd, b+100, b+108, b+104, de)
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
	dl = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[364])))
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
	gr = m.G31
	if da == gr {
		goto ad
	}
	gs = m.G32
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
		gB = Fn8486(m, q, y)
		a = m.M
		o = gB
		goto ac
	}
bA:
	gC = Fn8487(m, q, y)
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
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[365])))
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
	gG = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[367])))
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
	gI = m.G11
	h = Fn8476(m, gI, b+92, -2147483647, a3)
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
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[368])))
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
	dU = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[369])))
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
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[369])))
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
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[366])))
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
	d1 = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[370])))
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
	gZ = m.G9
	if p == gZ {
		goto an
	}
	g0 = m.G10
	if p == g0 {
		goto an
	}
	g1 = m.G5
	if p != g1 {
		goto bM
	}
an:
	g2 = m.G9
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
	g3 = m.G11
	g4 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[371])))
	if d9 == g3 {
		goto bO
	}
	g5 = m.G33
	if d9 != g5 {
		goto bP
	}
bO:
	g6 = Fn8720(m, k, ea)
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
	eb = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[370])))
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
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[357])))
	B = Fn8475(m, hj)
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
	et = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[372])))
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
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[357])))
	A = Fn8475(m, hd)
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
	en = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[373])))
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
	hq = m.G16
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_GivenExceptionMatches(m, eG, hr)
	a = m.M
	if hs == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	eH = Fn8485(m, bX)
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
func Fn10939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gx = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gx
	ie = *(*int64)(unsafe.Add(a, uint32(cO)+uint32(_consts[375])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bi + 47787
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bi + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi + 104833
	gG = m.G12
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = m.Env.PyErr_Format(m, gH, bi+104287, b+96)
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
	Fn10711(m, c2+47774, 769, c2+2414)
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
	Fn10711(m, f6+47774, bF, f6+2414)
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
	ia = Fn10874(m)
	a = m.M
	if ia != 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fx
	fA = m.G1
	if E != 0 {
		goto aH
	}
	fB = 21920
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fA + fB
	ib = m.G22
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = m.Env.PyErr_Format(m, ic, fA+45284, b+80)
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
	Fn10711(m, fw+47774, cA, fw+2414)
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
	h5 = Fn10874(m)
	a = m.M
	if h5 != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	h6 = m.G1
	h7 = m.G22
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	h9 = m.Env.PyErr_Format(m, h8, h6+45284, b+32)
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
	cj = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[378])))
	eS = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < eS {
		bv = cj
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = eS + 1
	hN = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[378])))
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
	hS = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[376])))
	ck = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[379])))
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
	hY = m.G21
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
	ax = Fn10701(m, aw, e4, e5)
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
	h0 = m.G21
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
	l = Fn10701(m, N, bw, bx)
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
	Fn10711(m, eQ+47774, 776, eQ+2414)
	a = m.M
	bP = k
	bc = 0
	goto N
G:
	gM = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gN = m.G21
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
	f = Fn10701(m, ad, c9, da)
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
	gO = m.G31
	if df == gO {
		goto aU
	}
	gP = m.G32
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
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[380])))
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
	gJ = m.G16
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gL = m.Env.PyErr_GivenExceptionMatches(m, c3, gK)
	a = m.M
	if gL == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	c4 = Fn10718(m, bX)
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
	gE = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[376])))
	bX = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[377])))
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
	gz = Fn10842(m, l3, l1+l2<<2, b+160, bU, b+152, l2, bS, gy+47787, bU)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bf + 47787
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bf + 104833
	gB = m.G12
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	gD = m.Env.PyErr_Format(m, gC, bf+104287, b+128)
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
	gS = m.G22
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = m.Env.PyErr_Format(m, gT, gR+104371, b+48)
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
	do = 21920
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dn + do
	gV = m.G22
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	gX = m.Env.PyErr_Format(m, gW, dn+45284, b+64)
	a = m.M
bd:
	A = dm
	B = f
	C = k
	D = 776
	goto a
be:
	do = 104833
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
	g0 = Fn10872(m, gZ, 2)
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
	g3 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[376])))
	b5 = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[381])))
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
	g9 = m.G21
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
	d = Fn10701(m, aj, dP, dQ)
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
	hH = m.G9
	if o == hH {
		goto at
	}
	hI = m.G10
	if o == hI {
		goto at
	}
	hJ = m.G5
	if o != hJ {
		goto bl
	}
at:
	hK = m.G9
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
	g5 = m.G16
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_GivenExceptionMatches(m, dJ, g6)
	a = m.M
	if g7 == 0 {
		goto Y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bo:
	dK = Fn10718(m, b5)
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
	ha = m.G31
	if dW == ha {
		goto br
	}
	hb = m.G32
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
	hv = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[376])))
	cf = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[382])))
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
	hB = m.G21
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
	eG = Fn10701(m, at, eE, eF)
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
	hh = m.G22
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = m.Env.PyErr_Format(m, hi, hg+104371, b)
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
	d8 = 21920
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d7 + d8
	hk = m.G22
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = m.Env.PyErr_Format(m, hl, d7+45284, b+16)
	a = m.M
	A = c
	B = d
	C = e
	D = d6
	goto a
bH:
	d8 = 104833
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
		aB = hn + 21920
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
		aB = hp + 104833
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
		aB = hq + 21920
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
		aB = hr + 21920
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
		aB = hs + 21920
		U = G
		V = t
		W = R
		goto c
	}
	ht = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	hu = Fn10872(m, ht, 5)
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
	hx = m.G16
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_GivenExceptionMatches(m, ey, hy)
	a = m.M
	if hz == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	ez = Fn10718(m, cf)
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
	hU = m.G16
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = m.Env.PyErr_GivenExceptionMatches(m, eY, hV)
	a = m.M
	if hW == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	eZ = Fn10718(m, ck)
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
	fk = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[383])))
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
	fB = 104833
	goto aI
}
func Fn10963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	gC = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gC
	iF = *(*int64)(unsafe.Add(a, uint32(da)+uint32(_consts[385])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 19220
	gT = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aP
	}
	dn = Y + 5130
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
	dp = Y + 21920
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dp
	gU = m.G12
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	gW = m.Env.PyErr_Format(m, gV, Y+104287, b)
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
	Fn10711(m, ds+19207, 1096, ds+2414)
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
	Fn10711(m, gn+19207, E, gn+2414)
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
	gX = m.G9
	if d == gX {
		goto T
	}
	gY = m.G10
	if d == gY {
		goto T
	}
	gZ = m.G5
	if d != gZ {
		goto aV
	}
T:
	g0 = m.G9
	dy = base.B2i32(d == g0)
aW:
	if dy != 0 {
		goto aX
	}
	g1 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[378])))
	dz = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dz {
		s = cc
		l = b
		w = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dz + 1
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[378])))
	s = g3
	l = b
	w = c
	goto b
aY:
	bh = 0
	Fn10744(m, ay, bh, bh, bh)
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
	gM = m.G36
	if cb == gM {
		goto x
	}
	if gL&134217728 != 0 {
		goto x
	}
	gN = m.G36
	gO = m.Env.PyType_IsSubtype(m, cb, gN)
	a = m.M
	if gO != 0 {
		goto x
	}
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dl
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gQ
	dm = 1102
	gR = m.G12
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	ay = Fn10701(m, gS, b+84, -2147483647)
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
	gE = Fn10842(m, l3, l1+l2<<2, b+80, b7, b+72, l2, b4, gD+19220, b7)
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
	bb = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[387])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bc + 19220
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc + 104833
	gH = m.G12
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	gJ = m.Env.PyErr_Format(m, gI, bc+104287, b+48)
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
	bf = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[387])))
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
	dn = Y + 5883
	goto aQ
aR:
	do = 1
	goto aS
aT:
	dp = Y + 104833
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
	dB = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[388])))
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
	Fn10673(m, aX)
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
	h6 = m.G21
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
	k = Fn10701(m, aL, fc, fb)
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
	hv = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[376])))
	cm = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[389])))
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
	aB = Fn10873(m, G, e)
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
	hg = m.G32
	if dM == hg {
		goto bj
	}
	hh = m.G31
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
	hk = m.G32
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
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[390])))
	d9 = Fn10900(m, o, hr)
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
	dD = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[391])))
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(g9)+64))
	if dE == 0 {
		goto bq
	}
	cd = 1107
	ha = m.G1
	hb = m.Env.Py_EnterRecursiveCall(m, ha+11065)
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
	he = m.G19
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	m.Env.PyErr_SetString(m, hf, hd+43629)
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
	hp = m.G35
	bl = Fn10701(m, hp, b+84, -2147483647)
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
	hm = m.G23
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = Fn10733(m, dX, hn)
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
	hx = m.G16
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = m.Env.PyErr_GivenExceptionMatches(m, ef, hy)
	a = m.M
	if hz == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bu:
	eg = Fn10718(m, cm)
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
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[392])))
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
	hC = m.G9
	if p == hC {
		goto ar
	}
	hD = m.G10
	if p == hD {
		goto ar
	}
	hE = m.G5
	if p != hE {
		goto bv
	}
ar:
	hF = m.G9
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
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[393])))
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
	hI = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[376])))
	cq = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[394])))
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
	hO = m.G21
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
	f = Fn10701(m, aD, eE, eF)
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
	hK = m.G16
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
	ez = Fn10718(m, cq)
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
	bp = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[395])))
	ct = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[396])))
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
	hW = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[376])))
	cu = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[397])))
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
	eV = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[398])))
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
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[378])))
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
	hY = m.G16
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
	eU = Fn10718(m, cu)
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
	h7 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h7
	fk = b + 80 | 4
	h8 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[396])))
	h9 = m.G50
	cA = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	if h8 != cA {
		goto bT
	}
	fl = 24
bU:
	ic = m.G50
	fm = *(*int32)(unsafe.Add(a, uint32(ic+fl)))
	if fm == 0 {
		goto aB
	}
	id = m.G50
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
	ig = m.G50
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
	ij = m.G23
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = Fn10733(m, fw, ik)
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
	Fn10673(m, y)
	a = m.M
	im = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[378])))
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
	iC = m.G12
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	iE = m.Env.PyErr_Format(m, iD, iB+61493, b+32)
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
	ac = Fn10873(m, z, k)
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
	bt = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[395])))
	cC = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[396])))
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
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[378])))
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
