//go:build !arm64 && !amd64

package p51

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p50"
	"unsafe"
)

func Fn942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, eW, b, eX, aW, aX, bs, eY, eZ, z, ao, e0, e1, e2, ap, bt int32
	var aY, bu, aq, A, e3, aZ, B, e4, bv, a0, ar, e5, e6, e7, bw, bx int32
	var by, a1, bz, e8, C, d, e, bA, bB, e9, a2, fa, Z, bC, bD, fb int32
	var fc, fd, bE, q, fe, bF, ff, bG, fg, fh, k, bH, bI, fi, fj, J int32
	var K, bJ, bK, a3, a4, bL, bM, t, D, as, at, bN, L, bO, bP, au int32
	var bQ, bR, bS, fk, bT, bU, E, fl, bV, bW, bX, bY, c, bZ, fm, b0 int32
	var b1, F, a5, b2, b3, a6, fn, u, a7, fo, av, a8, b4, b5, b6, b7 int32
	var b8, aa, b9, ca, cb, fp, aw, cc, cd, ce, cf, ax, cg, ch, a9, ci int32
	var cj, ay, fq, ba, G, fr, ck, bb, cl, bc, cm, fs, H, f, g, cn int32
	var co, ft, bd, fu, ab, cp, cq, fv, fw, fx, cr, fy, fz, be, cs, ct int32
	var fA, fB, l, fC, cu, fD, cv, fE, fF, n, az, cw, fG, fH, aA, aB int32
	var cx, cy, cz, cA, N, ac, cB, cC, fI, fJ, fK, fL, ad, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, fM, fN, O, fO, fP, o, ae, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, fQ, cU, fR, cV, fS, cW, cX, aC, aD, cY, cZ int32
	var p, c0, aE, c1, c2, c3, c4, c5, c6, P, aF, c7, c8, c9, Q, R int32
	var S, T, fT, da, fU, fV, fW, db, fX, fY, fZ, f0, i, dc, dd, de int32
	var df, f1, f2, f3, f4, f5, bf, dg, dh, f6, bg, di, aG, dj, dk, dl int32
	var dm, af, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, aH, dy, dz int32
	var dA, dB, dC, bh, dD, dE, bi, f7, f8, dF, f9, ga, gb, gc, U, dG int32
	var dH, dI, dJ, dK, dL, h, dM, dN, dO, dP, dQ, dR, dS, dT, gd, bj int32
	var ge, ag, dU, dV, gf, gg, gh, bk, v, dW, gi, gj, gk, gl, dX, gm int32
	var dY, gn, gp, V, gq, gr, aI, aJ, dZ, d0, d1, d2, ah, d3, W, d4 int32
	var bl, d5, d6, d7, d8, d9, ea, eb, j, X, w, aK, ec, ed, ee, aL int32
	var ef, eg, eh, ei, ej, aM, ek, el, em, ai, gs, I, x, gt, en, gu int32
	var gv, gw, gx, gy, bm, eo, ep, bn, gz, eq, bo, er, gA, gB, bp, gC int32
	var aN, es, aO, et, eu, gD, ev, gE, ew, aP, ex, ey, ez, eA, gF, eB int32
	var gG, eC, gH, gI, aj, eD, aQ, eE, eF, eG, eH, aR, eI, eJ, r, s int32
	var aS, eK, eL, ak, Y, aT, eM, eN, aU, eO, eP, eQ, bq, al, am, eR int32
	var eS, y, aV, eT, eU, eV, an int32
	var gJ int64
	_, _, _ = e2, e7, gk
	br = 0
	eW = m.G0
	b = eW - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	eX = m.G1
	gJ = *(*int64)(unsafe.Add(a, uint32(eX)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = gJ
	if l3 == br {
		goto X
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aW < 0 {
		goto b
	}
	if aW == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto aJ
	default:
	}
aK:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ar + 16122
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ar + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ar + 95378
	e5 = m.G10
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = m.Env.PyErr_Format(m, e6, ar+94797, b+16)
	a = m.M
b:
	eV = m.G1
	Fn814(m, eV+16099, 198, eV+3294)
	a = m.M
	an = 0
h:
	m.G0 = b + 96
	return an
Z:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bA
	bB = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[1])))
	a2 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[2])))
	fa = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, e9, a2, fa)
	a = m.M
	if Z == bA {
		goto aL
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bC {
		q = Z
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bC + 1
	q = Z
aa:
	fe = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[3])))
	ff = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(ff)+72))
	if bG == 0 {
		goto aM
	}
	fg = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, q, bF)
	a = m.M
	k = fg
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	if k == 0 {
		j = q
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto ab
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ab:
	fi = *(*int32)(unsafe.Add(a, uint32(k)+4))
	fj = m.G21
	if fi == fj {
		goto aO
	}
	t = 0
	D = k
	as = aq
	at = -2147483648
l:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	L = Fn811(m, D, as, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	if t == bN {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bQ {
		goto ac
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bR
	if bR != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ac:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bS
	if L == bS {
		j = au
		goto a
	}
	fk = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[4])))
	E = m.Env.X_PyType_Lookup(m, bT, bU)
	a = m.M
	if E == 0 {
		goto aP
	}
	fl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(fl)+136))
	if bV != 0 {
		goto aQ
	}
	bW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bW {
		c = E
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bW + 1
	c = E
ad:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bZ
	fm = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[5])))
	F = m.Env.X_PyType_Lookup(m, b0, b1)
	a = m.M
	if F == bZ {
		goto aR
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(a5)+136))
	if b2 != 0 {
		goto aS
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		u = F
		a7 = a5
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = b3 + 1
	u = F
	a7 = a5
ae:
	fo = m.G21
	if a7 == fo {
		goto aT
	}
	b8 = 0
	aa = u
	b9 = aq
	ca = -2147483648
aU:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b8
	fp = Fn811(m, aa, b9, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fp
	aw = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aw == cb {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ce {
		goto af
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cf
	if cf != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
af:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax == 0 {
		goto o
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cg {
		goto ag
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ch
	if ch != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ci = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ci {
		goto ah
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = cj
	if cj != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fq = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	ba = fq
aV:
	G = *(*int32)(unsafe.Add(a, uint32(ba)))
	if G == 0 {
		goto aW
	}
	fr = m.G5
	if G != fr {
		goto aX
	}
aW:
	ck = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if ck != 0 {
		ba = ck
		goto aV
	}
	bb = 0
	H = bb
	f = bb
	g = bb
aY:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cn
	co = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[1])))
	bd = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[2])))
	fu = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, ft, bd, fu)
	a = m.M
	if ab == cn {
		goto aZ
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cp {
		l = ab
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cp + 1
	l = ab
ai:
	fC = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[6])))
	fD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(fD)+72))
	if cv == 0 {
		goto a0
	}
	fE = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, l, cu)
	a = m.M
	n = fE
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto a2
	}
	if 1073741823 < az {
		goto aj
	}
	cw = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	if cw != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aj:
	fG = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fH = m.G21
	if fG == fH {
		goto a3
	}
	N = 0
	ac = n
	cB = aq
	cC = -2147483646
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	fI = m.G49
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fJ
	fK = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fL
	ad = Fn811(m, ac, cB, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	if N == 0 {
		goto p
	}
	cD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cD {
		goto p
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cE
	if cE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cF {
		goto ak
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cG
	if cG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cH
	if ad == cH {
		goto a5
	}
	cI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cI {
		goto al
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cJ
	if cJ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
al:
	cK = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[9])))
	O = Fn808(m, fN, b+72, 1)
	a = m.M
	if O != 0 {
		goto a6
	}
	p = 204
c:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aE == c0 {
		P = p
		goto f
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c1 {
		P = p
		goto f
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c2
	if c2 == 0 {
		c5 = aE
		c6 = p
		goto am
	}
	P = p
f:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aF == 0 {
		goto q
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c7 {
		goto q
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c8
	if c8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
q:
	c9 = m.G1
	Fn814(m, c9+16099, P, c9+3294)
	a = m.M
	Fn913(m, ay, b+92, b+88, b+84)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	T = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if T == 0 {
		goto r
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	da = *(*int32)(unsafe.Add(a, uint32(fT)+64))
	if da != 0 {
		goto a7
	}
	fU = m.Env.PyObject_Call(m, c, T, int32(0))
	a = m.M
	i = fU
an:
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dc {
		goto ao
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dd
	if dd != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ao:
	de = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < de {
		goto ap
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = df
	if df != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ap:
	if i == 0 {
		goto r
	}
	f1 = m.G12
	if i == f1 {
		goto aq
	}
	f2 = m.G11
	if i == f2 {
		goto aq
	}
	f3 = m.G5
	if i != f3 {
		goto a8
	}
aq:
	f4 = m.G12
	bf = base.B2i32(i == f4)
a9:
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dg {
		goto ar
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dh
	if dh != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ar:
	if bf < 0 {
		goto r
	}
	if bf != 0 {
		goto ba
	}
	f6 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn839(m, f6, Q, R, S)
	a = m.M
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
r:
	di = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	aG = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(di))) = H
	if aG == 0 {
		goto s
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dj {
		goto s
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dk
	if dk != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
s:
	if g == 0 {
		goto t
	}
	dl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dl {
		goto t
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dm
	if dm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	af = 0
	if f == af {
		j = af
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dn {
		j = af
		goto a
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = do
	if do != 0 {
		j = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = af
a:
	X = j
	w = 0
as:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aK == 0 {
		goto u
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ec {
		goto u
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ed
	if ed != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
u:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ee
	aL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aL == ee {
		goto v
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ef {
		goto v
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eg
	if eg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
v:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eh
	if X == eh {
		goto w
	}
	ei = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ei {
		goto w
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ej
	if ej != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
w:
	aM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aM == 0 {
		goto x
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ek {
		goto x
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = el
	if el != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
x:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = em
	ai = *(*int32)(unsafe.Add(a, uint32(A)+88))
	gs = m.G3
	if ai == em {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	x = *(*int32)(unsafe.Add(a, uint32(gs)))
	if I != x {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = 0
	aO = ai
bc:
	et = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < et {
		goto y
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eu
	if eu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	gD = m.G11
	ev = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < ev {
		goto bd
	}
	gE = m.G11
	*(*int32)(unsafe.Add(a, uint32(gE))) = ev + 1
bd:
	ew = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = C
	if aP == 0 {
		goto z
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ex {
		goto z
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ey
	if ey != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	if d == 0 {
		goto A
	}
	ez = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ez {
		goto A
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eA
	if eA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	gF = m.G11
	if e == 0 {
		aj = gF
		goto B
	}
	eB = *(*int32)(unsafe.Add(a, uint32(e)))
	gG = m.G11
	if 1073741823 < eB {
		aj = gG
		goto B
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eC
	gH = m.G11
	if eC != 0 {
		aj = gH
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	gI = m.G11
	aj = gI
B:
	if w != 0 {
		al = aj
		am = w
		goto C
	}
	y = aj
j:
	aV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aV == 0 {
		an = y
		goto h
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eT {
		an = y
		goto h
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eU
	if eU != 0 {
		an = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	an = y
	goto h
be:
	by = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < by {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = by + 1
bf:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < bz {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = bz + 1
bg:
	e8 = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	C = B
	d = a1
	e = e8
	goto Z
bh:
	if z == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	if bx != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
D:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	aq = b + 76
	A = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aZ = e3
bi:
	B = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if B == 0 {
		goto bj
	}
	e4 = m.G5
	if B != e4 {
		goto be
	}
bj:
	bv = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if bv != 0 {
		aZ = bv
		goto bi
	}
	a0 = 0
	C = a0
	d = a0
	e = a0
	goto Z
X:
	if l2 != 1 {
		goto aK
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	bt = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bt {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bt + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	aY = ap
	goto D
Y:
	eY = m.G1
	eZ = Fn915(m, l3, l1+l2<<2, b+72, b+68, l2, aW, eY+16122)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if eZ < 0 {
		goto bh
	}
	if l2 != 0 {
		aY = z
		goto D
	}
	if z != 0 {
		aY = z
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao + 16122
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao + 95378
	e0 = m.G10
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_Format(m, e1, ao+94797, b+48)
	a = m.M
	goto b
aJ:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)))
	bs = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bs {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bs + 1
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	goto Y
C:
	eR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eR {
		y = al
		goto j
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eS
	if eS != 0 {
		y = al
		goto j
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	y = al
	goto j
g:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aT == 0 {
		goto E
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eM {
		goto E
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eN
	if eN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
E:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aU == 0 {
		goto F
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eO {
		goto F
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eP
	if eP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
F:
	eQ = m.G1
	Fn814(m, eQ+16099, ak, eQ+3294)
	a = m.M
	bq = 0
	if Y == bq {
		y = bq
		goto j
	}
	al = bq
	am = Y
	goto C
d:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aS == 0 {
		ak = r
		Y = s
		goto g
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eK {
		ak = r
		Y = s
		goto g
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eL
	if eL != 0 {
		ak = r
		Y = s
		goto g
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	ak = r
	Y = s
	goto g
at:
	j = 0
	goto a
aL:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto bm
	}
	fb = m.G15
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = m.Env.PyErr_GivenExceptionMatches(m, bD, fc)
	a = m.M
	if fd == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bm:
	bE = Fn817(m, a2)
	a = m.M
	if bE == 0 {
		goto at
	}
	q = bE
	goto aa
aM:
	fh = m.Env.PyObject_GetAttr(m, q, bF)
	a = m.M
	k = fh
	goto aN
aO:
	J = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bJ {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ + 1
bn:
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bK {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bK + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	a3 = 1
	a4 = b + 72
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		t = J
		D = K
		as = a4
		at = a3
		goto l
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		t = J
		D = K
		as = a4
		at = a3
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	t = J
	D = K
	as = a4
	at = a3
	goto l
e:
	if d == 0 {
		goto G
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dM {
		goto G
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dN
	if dN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if C == 0 {
		goto H
	}
	dO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dO {
		goto H
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dP
	if dP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	if e == 0 {
		goto I
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dQ {
		goto I
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dR
	if dR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	dS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dS
	dT = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[1])))
	bj = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[10])))
	ge = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	ag = m.Env.X_PyDict_GetItem_KnownHash(m, gd, bj, ge)
	a = m.M
	if ag == dS {
		goto bp
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dU {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dU + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	v = ag
br:
	if h != 0 {
		goto bs
	}
	dW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = dW + 85429
	gi = m.G37
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_Format(m, gj, dW+9457, b)
	a = m.M
	r = 207
	s = 0
	goto d
au:
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
	h = dK
	goto e
J:
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dG {
		goto av
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dH
	if dH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	if U != 0 {
		goto bt
	}
	X = 0
	w = o
	goto as
bu:
	f7 = m.G1
	f8 = m.Env.Py_EnterRecursiveCall(m, f7+12646)
	a = m.M
	if f8 != 0 {
		goto aw
	}
	dF = m.T0[cV].(func(*base.Module, int32, int32, int32) int32)(m, c, cU, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dF != 0 {
		U = dF
		goto J
	}
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 != 0 {
		goto aw
	}
	ga = m.G1
	gb = m.G14
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	m.Env.PyErr_SetString(m, gc, ga+45831)
	a = m.M
aw:
	U = 0
	goto J
am:
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	P = c6
	goto f
a2:
	if 1073741823 < az {
		P = 203
		goto f
	}
	c3 = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c3
	c4 = 203
	if c3 != 0 {
		P = c4
		goto f
	}
	c5 = l
	c6 = c4
	goto am
aP:
	fA = m.G4
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	m.Env.PyErr_SetObject(m, fB, bU)
	a = m.M
	j = au
	goto a
aQ:
	bX = 0
	bY = m.T0[bV].(func(*base.Module, int32, int32, int32) int32)(m, E, L, bT)
	a = m.M
	if bY == bX {
		X = au
		w = bX
		goto as
	}
	c = bY
	goto ad
o:
	be = 0
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		j = be
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		j = be
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = be
	goto a
aR:
	fy = m.G4
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	m.Env.PyErr_SetObject(m, fz, b1)
	a = m.M
	goto o
aS:
	a6 = m.T0[b2].(func(*base.Module, int32, int32, int32) int32)(m, F, L, b0)
	a = m.M
	if a6 == 0 {
		goto o
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	u = a6
	a7 = fn
	goto ae
aT:
	av = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < b4 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = b4 + 1
bv:
	b5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < b5 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = b5 + 1
bw:
	b6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b6 {
		goto ax
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b7
	if b7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ax:
	b8 = av
	aa = a8
	b9 = b + 72
	ca = 1
	goto aU
aX:
	cl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cl {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = cl + 1
bx:
	bc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cm {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = cm + 1
by:
	fs = m.Env.PyException_GetTraceback(m, G)
	a = m.M
	H = G
	f = fs
	g = bc
	goto aY
aZ:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto ay
	}
	fv = m.G15
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_GivenExceptionMatches(m, cq, fw)
	a = m.M
	if fx != 0 {
		goto bz
	}
	p = 203
	goto c
ay:
	cr = Fn817(m, bd)
	a = m.M
	if cr != 0 {
		l = cr
		goto ai
	}
	p = 203
	goto c
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
a0:
	fF = m.Env.PyObject_GetAttr(m, l, cu)
	a = m.M
	n = fF
	goto a1
a3:
	aA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cx {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cx + 1
bA:
	cy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cy {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cy + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	cz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cz {
		goto az
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cA
	if cA != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
az:
	N = aA
	ac = aB
	cB = b + 72
	cC = 3
	goto a4
aA:
	cY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cY {
		p = aD
		goto c
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cZ
	if cZ != 0 {
		p = aD
		goto c
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	p = aD
	goto c
a5:
	cW = 203
	cX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cX == 0 {
		p = cW
		goto c
	}
	aC = cX
	aD = cW
	goto aA
a6:
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[8])))
	o = Fn809(m, O, fP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	if o == 0 {
		aC = O
		aD = 204
		goto aA
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ae + 1
	if ae == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ae
	if ae != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	cL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cL {
		goto aB
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cM
	if cM != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aB:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cN
	if g == cN {
		goto L
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cO {
		goto L
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cP
	if cP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	if H == 0 {
		goto M
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cQ {
		goto M
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cR
	if cR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	if f == 0 {
		goto N
	}
	cS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cS {
		goto N
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cT
	if cT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	fQ = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[11])))
	fR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(fR)+64))
	if cV != 0 {
		goto bu
	}
	fS = m.Env.PyObject_Call(m, c, cU, int32(0))
	a = m.M
	U = fS
	goto J
ba:
	if Q == 0 {
		goto O
	}
	dp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dp {
		goto O
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dq
	if dq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
O:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dr
	if R == dr {
		goto P
	}
	ds = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ds {
		goto P
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dt
	if dt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
P:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = du
	if S == du {
		goto Q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dv {
		goto Q
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dw
	if dw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	dx = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	aH = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = H
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dy
	if aH == dy {
		goto R
	}
	dz = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dz {
		goto R
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dA
	if dA != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
R:
	if g == 0 {
		goto S
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dB {
		goto S
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dC
	if dC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
S:
	bh = 0
	if f == bh {
		h = bh
		goto e
	}
	dD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dD {
		h = bh
		goto e
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dE
	bi = 0
	if dE == bi {
		dK = bi
		dL = f
		goto au
	}
	h = bi
	goto e
a7:
	fV = m.G1
	fW = m.Env.Py_EnterRecursiveCall(m, fV+12646)
	a = m.M
	if fW != 0 {
		goto aC
	}
	db = m.T0[da].(func(*base.Module, int32, int32, int32) int32)(m, c, T, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if db != 0 {
		i = db
		goto an
	}
	fX = m.Env.PyErr_Occurred(m)
	a = m.M
	if fX != 0 {
		goto aC
	}
	fY = m.G1
	fZ = m.G14
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	m.Env.PyErr_SetString(m, f0, fY+45831)
	a = m.M
aC:
	i = 0
	goto an
a8:
	f5 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	bf = f5
	goto a9
bt:
	dI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dI {
		h = o
		goto e
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dJ
	if dJ != 0 {
		h = o
		goto e
	}
	dK = o
	dL = U
	goto au
T:
	ak = 207
	Y = h
	goto g
bp:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto aD
	}
	gf = m.G15
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_GivenExceptionMatches(m, dV, gg)
	a = m.M
	if gh != 0 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto T
aD:
	bk = Fn817(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk
	if bk == 0 {
		goto T
	}
	v = bk
	goto br
bC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
bs:
	gl = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[12])))
	gm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if dY == 0 {
		goto bD
	}
	gn = m.T0[dY].(func(*base.Module, int32, int32) int32)(m, h, dX)
	a = m.M
	V = gn
bE:
	if V != 0 {
		goto bF
	}
	r = 207
	s = h
	goto d
bD:
	gp = m.Env.PyObject_GetAttr(m, h, dX)
	a = m.M
	V = gp
	goto bE
bF:
	gq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gr = m.G21
	if gq == gr {
		goto bG
	}
	ah = v
	d3 = -2147483646
	W = 0
	d4 = aq
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	bl = Fn811(m, ah, d4, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	if W == 0 {
		goto U
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d5 {
		goto U
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d6
	if d6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	d7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d7 {
		goto aE
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = d8
	if d8 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aE:
	d9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d9 {
		goto aF
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ea
	if ea != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aF:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eb
	if bl == eb {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	al = bl
	am = h
	goto C
bG:
	aI = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dZ {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dZ + 1
bI:
	d0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d0 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aJ
	d1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d1 {
		goto aG
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d2
	if d2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aG:
	ah = aJ
	d3 = 3
	W = aI
	d4 = b + 72
	goto bH
i:
	eD = *(*int32)(unsafe.Add(a, uint32(A)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = C
	if aQ == 0 {
		goto V
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eE {
		goto V
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eF
	if eF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
V:
	if d == 0 {
		goto W
	}
	eG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eG {
		goto W
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eH
	if eH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
W:
	aR = 202
	if e == 0 {
		r = aR
		s = w
		goto d
	}
	eI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eI {
		r = aR
		s = w
		goto d
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eJ
	if eJ != 0 {
		r = aR
		s = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = aR
	s = w
	goto d
bb:
	gt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	en = *(*int32)(unsafe.Add(a, uint32(gt)+84))
	if en&67108864 == 0 {
		goto bK
	}
	gu = Fn922(m, I, x)
	a = m.M
	bp = gu
aH:
	if bp == 0 {
		goto i
	}
	gC = *(*int32)(unsafe.Add(a, uint32(A)+88))
	aN = gC
aI:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(A)+88)) = es
	if aN == es {
		goto y
	}
	aO = aN
	goto bc
bK:
	gv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+84))
	if -1 < gw {
		goto k
	}
	if -1 < en {
		goto k
	}
	gx = *(*int32)(unsafe.Add(a, uint32(I)+84))
	if gx&1073741824 == 0 {
		goto k
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if gy&64 == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)+172))
	if bm == 0 {
		goto bL
	}
	eo = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if eo < 1 {
		goto i
	}
	ep = eo
	bn = bm + 16
bM:
	gz = *(*int32)(unsafe.Add(a, uint32(bn)))
	if gz == x {
		aN = ai
		goto aI
	}
	eq = ep + -1
	if eq == 0 {
		goto i
	}
	ep = eq
	bn = bn + 4
	goto bM
k:
	gB = m.Env.PyErr_GivenExceptionMatches(m, I, x)
	a = m.M
	bp = gB
	goto aH
bL:
	bo = I
bN:
	if bo == 0 {
		goto bO
	}
	er = *(*int32)(unsafe.Add(a, uint32(bo)+128))
	if er != x {
		bo = er
		goto bN
	}
	aN = ai
	goto aI
bO:
	gA = m.G18
	bp = base.B2i32(x == gA)
	goto aH
}
func Fn2079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gZ, b, cW, g0, bR, cX, g1, g2, c, cY, cZ, c0, g3, g4, g5, g6 int32
	var g7, c1, c2, bS, g8, g9, ha, hb, c3, c4, hc, bT, hd, aC, c5, c6 int32
	var he, hf, hg, c7, x, hh, c8, hi, c9, hj, hk, V, a9, da, db, dc int32
	var y, dd, de, df, dg, dh, hl, bU, hm, aD, di, dj, hn, ho, hp, dk int32
	var z, hq, hr, bV, bW, dl, dm, dn, do, au, dp, aE, dq, dr, w, ds int32
	var dt, du, dv, bX, hs, ht, hu, hv, dw, dx, T, ba, hw, hx, hy, dy int32
	var dz, dA, hz, dB, hA, dC, dD, dE, dF, e, dG, hB, bY, hC, aF, dH int32
	var dI, hD, hE, hF, dJ, A, hG, hH, bZ, b0, dK, dL, dM, dN, dO, aG int32
	var av, dP, dQ, f, dR, dS, dT, dU, b1, dV, dW, hI, hJ, dX, dY, bb int32
	var dZ, hK, d0, b2, d1, d2, aH, hL, hM, hN, hO, b3, d3, d4, d5, hP int32
	var hQ, hR, bc, d6, b4, d7, d8, b5, d9, aI, aJ, ea, eb, n, ec, ed int32
	var hS, b6, W, aK, ee, hT, hU, b7, ef, eg, eh, ei, ej, h, g, ek int32
	var hV, b8, hW, aL, el, em, hX, hY, hZ, en, B, h0, eo, h1, ep, h2 int32
	var h3, X, aw, eq, er, es, et, eu, bd, h4, h5, be, h6, h7, aM, ax int32
	var ev, ew, ex, h8, b9, h9, aN, ey, ez, ia, ib, ic, eA, C, id, ie int32
	var ca, cb, eB, eC, eD, eE, aO, ay, eF, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, d, j, k, l, ig, ih, ii, eP, ij, eQ, ik, il, az, eR int32
	var im, in, eS, eT, io, ip, cc, iq, ir, eU, i, eV, is, cd, it, aP int32
	var eW, eX, iu, iv, iw, eY, D, ix, eZ, iy, e0, iz, iA, Y, ce, cf int32
	var cg, ch, ci, cj, ck, cl, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var cm, fb, fc, fd, fe, ff, iB, fg, iC, fh, iD, iE, p, iF, iG, iH int32
	var iI, fi, fj, fk, fl, fm, iJ, fn, iK, fo, iL, iM, Z, iN, fp, fq int32
	var fr, iO, cn, iP, aQ, fs, ft, iQ, iR, iS, fu, o, iT, fv, iU, fw int32
	var iV, iW, E, co, bf, iX, fx, iY, fy, iZ, i0, F, i1, fz, i2, fA int32
	var i3, i4, U, fB, fC, fD, i5, fE, i6, fF, i7, i8, aa, i9, ja, cp int32
	var cq, fG, fH, fI, fJ, ab, fK, aA, fL, jb, ac, fM, fN, fO, fP, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, aB, f2, f3, f4, f5 int32
	var f6, f7, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, bg int32
	var bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, f8, f9, aR, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, ga, gb, gc, cE, cF, gd int32
	var ge, gf, jc, gg, gh, jd, je, jf, cG, gi, gj, gk, gl, gm, gn, gp int32
	var gq, gr, cH, cI, ad, G, H, I, J, K, L, N, O, P, Q, R int32
	var S, gs, gt, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, ae, gu, gv int32
	var cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, gw, gx, af, ag, ah, ai, aj, ak, al, am, an, gy int32
	var gz, gA, gB, gC, gD, ao, ap, aq, ar, as, at, gE, gF, cT, cU, cV int32
	var gG, q, r, s, t, u, v, gH, a3, bN, a4, a5, a6, a7, gI, gJ int32
	var gK, gL, gM, gN, gO, gP, gQ, gR, bO, gS, gT, bP, gU, gV, bQ, gW int32
	var gX, gY, a8 int32
	var jg int64
	_, _, _, _, _, _ = g7, hb, hy, hO, hR, jf
	gZ = m.G0
	b = gZ - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	cW = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g0
	jg = *(*int64)(unsafe.Add(a, uint32(cW)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jg
	if l3 == 0 {
		goto F
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bR < 0 {
		goto d
	}
	if bR == 0 {
		goto F
	}
	if l2 != 0 {
		goto G
	}
	cX = 0
	g1 = m.G1
	g2 = Fn2072(m, l3, l1+l2<<2, b+112, b+104, cX, bR, g1+9716)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if g2 < cX {
		goto aN
	}
	if c != 0 {
		goto aO
	}
	cZ = b + 112
aP:
	c0 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c0 + 9716
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g4
	g5 = m.G10
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = m.Env.PyErr_Format(m, g6, c0+84514, b+48)
	a = m.M
aN:
	if c == 0 {
		goto d
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c1 {
		goto d
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c2
	if c2 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bQ == 0 {
		goto k
	}
	gW = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < gW {
		goto k
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = gX
	if gX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
k:
	gY = m.G1
	Fn1806(m, gY+9689, 171, gY+2056)
	a = m.M
	a8 = 0
f:
	m.G0 = b + 144
	return a8
H:
	if a6 == 0 {
		goto l
	}
	gI = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gI {
		goto l
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gJ
	if gJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
l:
	if a3 == 0 {
		goto m
	}
	gK = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gK {
		goto m
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gL
	if gL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
m:
	if a4 == 0 {
		goto n
	}
	gM = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gM {
		goto n
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gN
	if gN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
n:
	if a7 == 0 {
		goto o
	}
	gO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gO {
		goto o
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gP
	if gP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
o:
	gQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gQ {
		goto I
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gR
	if gR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
I:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bO == 0 {
		goto p
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gS {
		goto p
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gT
	if gT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
p:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bP == 0 {
		a8 = a5
		goto f
	}
	gU = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gU {
		a8 = a5
		goto f
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gV
	if gV != 0 {
		a8 = a5
		goto f
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	a8 = a5
	goto f
a:
	gH = m.G1
	Fn1806(m, gH+9689, t, gH+2056)
	a = m.M
	a3 = q
	bN = r
	a4 = s
	a5 = 0
	a6 = u
	a7 = v
	goto H
q:
	gG = 0
	q = cT
	r = c
	s = gG
	t = cU
	u = cV
	v = gG
	goto a
J:
	gF = 0
	cT = gF
	cU = gE
	cV = gF
	goto q
K:
	gE = 174
	goto J
L:
	gE = 175
	goto J
r:
	cT = bX
	cU = 175
	cV = 0
	goto q
M:
	cT = bX
	cU = 176
	cV = e
	goto q
b:
	q = ar
	r = ao
	s = as
	t = ap
	u = aq
	v = at
	goto a
g:
	if al == 0 {
		goto s
	}
	gy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gy {
		goto s
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gz
	if gz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
s:
	if am == 0 {
		goto t
	}
	gA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gA {
		goto t
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gB
	if gB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
t:
	if an == 0 {
		ao = af
		ap = ag
		aq = ah
		ar = ai
		as = aj
		at = ak
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gC {
		ao = af
		ap = ag
		aq = ah
		ar = ai
		as = aj
		at = ak
		goto b
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gD
	if gD != 0 {
		ao = af
		ap = ag
		aq = ah
		ar = ai
		as = aj
		at = ak
		goto b
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	ao = af
	ap = ag
	aq = ah
	ar = ai
	as = aj
	at = ak
	goto b
N:
	gw = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gw {
		af = bE
		ag = bF
		ah = bG
		ai = bH
		aj = bI
		ak = bJ
		al = bK
		am = bL
		an = bM
		goto g
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = gx
	if gx != 0 {
		af = bE
		ag = bF
		ah = bG
		ai = bH
		aj = bI
		ak = bJ
		al = bK
		am = bL
		an = bM
		goto g
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	af = bE
	ag = bF
	ah = bG
	ai = bH
	aj = bI
	ak = bJ
	al = bK
	am = bL
	an = bM
	goto g
O:
	if cJ == 0 {
		af = cK
		ag = cL
		ah = cM
		ai = cN
		aj = cO
		ak = cP
		al = cQ
		am = cR
		an = cS
		goto g
	}
	bD = cJ
	bE = cK
	bF = cL
	bG = cM
	bH = cN
	bI = cO
	bJ = cP
	bK = cQ
	bL = cR
	bM = cS
	goto N
h:
	if ae == 0 {
		goto u
	}
	gu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gu {
		goto u
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gv
	if gv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
u:
	cJ = bC
	cK = bt
	cL = bu
	cM = bv
	cN = bw
	cO = bx
	cP = by
	cQ = bz
	cR = bA
	cS = bB
	goto O
c:
	gs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gs {
		bt = G
		bu = H
		bv = J
		bw = K
		bx = L
		by = N
		bz = O
		bA = P
		bB = Q
		bC = R
		ae = S
		goto h
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gt
	if gt != 0 {
		bt = G
		bu = H
		bv = J
		bw = K
		bx = L
		by = N
		bz = O
		bA = P
		bB = Q
		bC = R
		ae = S
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	bt = G
	bu = H
	bv = J
	bw = K
	bx = L
	by = N
	bz = O
	bA = P
	bB = Q
	bC = R
	ae = S
	goto h
v:
	ad = 0
	G = c
	H = cH
	I = f
	J = e
	K = ad
	L = ad
	N = ad
	O = cI
	P = ad
	Q = ad
	R = ad
	S = ad
	goto c
P:
	gr = 0
	cJ = gi
	cK = gj
	cL = gk
	cM = gl
	cN = gm
	cO = gn
	cP = gp
	cQ = gr
	cR = gr
	cS = gq
	goto O
Q:
	ge = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ge {
		goto R
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gf
	if gf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	jc = Fn2077(m)
	a = m.M
	if jc != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gd
	gg = m.G1
	if W != 0 {
		goto aR
	}
	gh = 24961
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gg + gh
	jd = m.G24
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	jf = m.Env.PyErr_Format(m, je, gg+48057, b+96)
	a = m.M
aQ:
	cG = 0
	gi = W
	gj = c
	gk = 176
	gl = e
	gm = 0
	gn = cG
	gp = cG
	gq = cG
	goto P
w:
	q = h
	r = c
	s = g
	t = 181
	u = e
	v = 0
	goto a
x:
	q = k
	r = d
	s = l
	t = cE
	u = j
	v = cF
	goto a
y:
	ao = d
	ap = 186
	aq = j
	ar = k
	as = l
	at = i
	goto b
S:
	gc = 0
	bD = ga
	bE = d
	bF = gb
	bG = j
	bH = k
	bI = l
	bJ = i
	bK = 0
	bL = gc
	bM = gc
	goto N
T:
	ao = d
	ap = 188
	aq = j
	ar = k
	as = l
	at = i
	goto b
aT:
	a3 = k
	bN = d
	a4 = l
	a5 = fN
	a6 = j
	a7 = i
	goto H
i:
	if aT == 0 {
		bt = aR
		bu = aS
		bv = aU
		bw = aV
		bx = aW
		by = aX
		bz = aY
		bA = aZ
		bB = a0
		bC = a1
		ae = a2
		goto h
	}
	G = aR
	H = aS
	I = aT
	J = aU
	K = aV
	L = aW
	N = aX
	O = aY
	P = aZ
	Q = a0
	R = a1
	S = a2
	goto c
U:
	f8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < f8 {
		aR = bg
		aS = bi
		aT = bj
		aU = bk
		aV = bl
		aW = bm
		aX = bn
		aY = bo
		aZ = bp
		a0 = bq
		a1 = br
		a2 = bs
		goto i
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f9
	if f9 != 0 {
		aR = bg
		aS = bi
		aT = bj
		aU = bk
		aV = bl
		aW = bm
		aX = bn
		aY = bo
		aZ = bp
		a0 = bq
		a1 = br
		a2 = bs
		goto i
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	aR = bg
	aS = bi
	aT = bj
	aU = bk
	aV = bl
	aW = bm
	aX = bn
	aY = bo
	aZ = bp
	a0 = bq
	a1 = br
	a2 = bs
	goto i
V:
	cD = 0
	if cs == cD {
		aR = cr
		aS = ct
		aT = cu
		aU = cv
		aV = cw
		aW = cx
		aX = cy
		aY = cz
		aZ = cA
		a0 = cB
		a1 = cD
		a2 = cC
		goto i
	}
	bg = cr
	bh = cs
	bi = ct
	bj = cu
	bk = cv
	bl = cw
	bm = cx
	bn = cy
	bo = cz
	bp = cA
	bq = cB
	br = cD
	bs = cC
	goto U
aU:
	fb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fb {
		goto W
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fc
	if fc != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	fd = m.Env.PyObject_IsInstance(m, d, Y)
	a = m.M
	if fd != -1 {
		goto aV
	}
	ga = Y
	gb = 186
	goto S
X:
	cm = 0
	bg = e1
	bh = e2
	bi = e3
	bj = e4
	bk = e5
	bl = e6
	bm = e7
	bn = e8
	bo = cm
	bp = cm
	bq = cm
	br = e9
	bs = fa
	goto U
z:
	cl = 0
	e1 = ce
	e2 = cf
	e3 = cg
	e4 = cl
	e5 = ch
	e6 = ci
	e7 = cj
	e8 = ck
	e9 = cl
	fa = cl
	goto X
Y:
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[16])))
	if ih == 0 {
		goto Z
	}
	ii = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[17])))
	ij = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(ij)+72))
	if eQ == 0 {
		goto aW
	}
	ik = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, d, eP)
	a = m.M
	az = ik
aX:
	eR = 182
	if az != 0 {
		goto aY
	}
	cE = eR
	cF = 0
	goto x
aa:
	dz = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dz {
		goto ab
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dA
	if dA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ab:
	if dy == 0 {
		goto aZ
	}
	hz = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[18])))
	hA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if dC == 0 {
		goto a0
	}
	dD = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, dB)
	a = m.M
	if dD == 0 {
		goto r
	}
	e = dD
A:
	dG = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[19])))
	bY = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[20])))
	hC = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, hB, bY, hC)
	a = m.M
	if aF == 0 {
		goto a1
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dH {
		A = aF
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = dH + 1
	A = aF
ac:
	hG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	hH = m.G21
	if hG == hH {
		goto a2
	}
	dO = b + 116
	aG = A
	av = 0
	dP = -2147483647
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	dQ = 0
	f = Fn1802(m, aG, dO, dP, dQ)
	a = m.M
	if av == dQ {
		goto B
	}
	dR = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dR {
		goto B
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dS
	if dS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
B:
	dT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dT {
		goto ad
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dU
	if dU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ad:
	b1 = 0
	if f != 0 {
		goto a4
	}
	dV = 0
	q = dV
	r = c
	s = dV
	t = 176
	u = e
	v = b1
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ba + 9716
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ba + 24961
	hw = m.G10
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_Format(m, hx, ba+94797, b+16)
	a = m.M
	goto d
a5:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= c3 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c3 + 1
a6:
	c4 = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[19])))
	bT = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[21])))
	hd = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, hc, bT, hd)
	a = m.M
	if aC == 0 {
		goto a7
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c5 {
		x = aC
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = c5 + 1
	x = aC
ae:
	hh = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[22])))
	hi = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(hi)+72))
	if c9 == 0 {
		goto a8
	}
	hj = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, x, c8)
	a = m.M
	V = hj
a9:
	if V != 0 {
		goto ba
	}
	a9 = 0
	ce = c
	cf = x
	cg = 174
	ch = a9
	ci = a9
	cj = a9
	ck = a9
	goto z
F:
	if l2 != 0 {
		goto G
	}
	bS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bS + 9716
	g8 = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g8
	g9 = m.G10
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.Env.PyErr_Format(m, ha, bS+84514, b)
	a = m.M
	goto d
aO:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cY != 0 {
		goto a5
	}
	cZ = b + 112 | 4
	goto aP
a7:
	c6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c6 == 0 {
		goto bb
	}
	he = m.G15
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_GivenExceptionMatches(m, c6, hf)
	a = m.M
	if hg == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bb:
	c7 = Fn1813(m, bT)
	a = m.M
	if c7 == 0 {
		goto K
	}
	x = c7
	goto ae
a8:
	hk = m.Env.PyObject_GetAttr(m, x, c8)
	a = m.M
	V = hk
	goto a9
ba:
	da = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < da {
		goto af
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = db
	if db != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
af:
	dc = m.Env.PyObject_IsInstance(m, c, V)
	a = m.M
	if dc == -1 {
		y = 0
		G = c
		H = 174
		I = V
		J = y
		K = y
		L = y
		N = y
		O = y
		P = y
		Q = y
		R = y
		S = y
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dd {
		goto ag
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = de
	if de != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ag:
	df = 0
	if dc != df {
		dg = 0
		d = c
		j = dg
		k = dg
		l = df
		goto Y
	}
	dh = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[19])))
	bU = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[23])))
	hm = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, hl, bU, hm)
	a = m.M
	if aD == 0 {
		goto bc
	}
	di = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < di {
		z = aD
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = di + 1
	z = aD
ah:
	hq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	hr = m.G21
	if hq == hr {
		goto bd
	}
	au = 0
	dp = b + 116
	aE = z
	dq = -2147483647
be:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	dr = 0
	w = Fn1802(m, aE, dp, dq, dr)
	a = m.M
	if au == dr {
		goto C
	}
	ds = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ds {
		goto C
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dt
	if dt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
C:
	du = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < du {
		goto ai
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dv
	if dv != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ai:
	bX = 0
	if w == bX {
		goto r
	}
	hs = m.G12
	if w == hs {
		goto aj
	}
	ht = m.G11
	if w == ht {
		goto aj
	}
	hu = m.G5
	if w != hu {
		goto bf
	}
aj:
	hv = m.G12
	dy = base.B2i32(w == hv)
	goto aa
bc:
	dj = m.Env.PyErr_Occurred(m)
	a = m.M
	if dj == 0 {
		goto bg
	}
	hn = m.G15
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = m.Env.PyErr_GivenExceptionMatches(m, dj, ho)
	a = m.M
	if hp == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	dk = Fn1813(m, bU)
	a = m.M
	if dk == 0 {
		goto L
	}
	z = dk
	goto ah
bd:
	bV = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dl {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dl + 1
bh:
	dm = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dm {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = dm + 1
bi:
	dn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dn {
		goto ak
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = do
	if do != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ak:
	au = bW
	dp = b + 112
	aE = bV
	dq = 2
	goto be
bf:
	dw = 0
	dx = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if dw <= dx {
		dy = dx
		goto aa
	}
	T = 0
	cr = c
	cs = w
	ct = 175
	cu = T
	cv = T
	cw = T
	cx = T
	cy = T
	cz = dw
	cA = T
	cB = T
	cC = T
	goto V
aZ:
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dF {
		e = c
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dF + 1
	e = c
	goto A
a0:
	dE = m.Env.PyObject_GetAttr(m, c, dB)
	a = m.M
	if dE == 0 {
		goto r
	}
	e = dE
	goto A
a1:
	dI = m.Env.PyErr_Occurred(m)
	a = m.M
	if dI == 0 {
		goto bj
	}
	hD = m.G15
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = m.Env.PyErr_GivenExceptionMatches(m, dI, hE)
	a = m.M
	if hF == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bj:
	dJ = Fn1813(m, bY)
	a = m.M
	if dJ == 0 {
		goto M
	}
	A = dJ
	goto ac
a2:
	bZ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dK = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < dK {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = dK + 1
bk:
	dL = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < dL {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = dL + 1
bl:
	dM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dM {
		goto al
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dN
	if dN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
al:
	dO = b + 112
	aG = bZ
	av = b0
	dP = 2
	goto a3
a4:
	dW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hI = m.G31
	if dW == hI {
		goto bm
	}
	hJ = m.G30
	if dW != hJ {
		goto bn
	}
	dX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dX != 2 {
		aH = dX
		goto am
	}
	dY = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dZ {
		d0 = dY
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dZ + 1
	hK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d0 = hK
bo:
	b2 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if d1 <= 1073741823 {
		d8 = bb
		b5 = b2
		d9 = d1
		goto an
	}
	aI = bb
	aJ = b2
ao:
	ea = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ea {
		h = aI
		g = aJ
		goto j
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eb
	if eb == 0 {
		eh = aI
		ei = aJ
		ej = f
		goto ap
	}
	h = aI
	g = aJ
j:
	ek = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[19])))
	b8 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[21])))
	hW = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, hV, b8, hW)
	a = m.M
	if aL == 0 {
		goto bp
	}
	el = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < el {
		B = aL
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = el + 1
	B = aL
aq:
	h0 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[22])))
	h1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(h1)+72))
	if ep == 0 {
		goto bq
	}
	h2 = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, B, eo)
	a = m.M
	X = h2
br:
	if X != 0 {
		goto bs
	}
	aw = 0
	G = c
	H = 177
	I = B
	J = e
	K = h
	L = g
	N = aw
	O = aw
	P = aw
	Q = aw
	R = aw
	S = aw
	goto c
ap:
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
	h = eh
	g = ei
	goto j
bt:
	ec = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ec {
		goto ar
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ed
	if ed != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ar:
	hS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(hS)+112))
	W = m.T0[b6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if W != 0 {
		goto bu
	}
	gd = 0
	goto Q
as:
	cH = 176
	cI = 0
	goto v
bn:
	n = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if n != 0 {
		goto bt
	}
	goto as
an:
	*(*int32)(unsafe.Add(a, uint32(b5))) = d9 + 1
	aI = d8
	aJ = b5
	goto ao
bv:
	bc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < d6 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = d6 + 1
bw:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	d7 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741824 <= d7 {
		aI = bc
		aJ = b4
		goto ao
	}
	d8 = bc
	b5 = b4
	d9 = d7
	goto an
am:
	if aH < 3 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	hL = m.G1
	hM = m.G24
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = m.Env.PyErr_Format(m, hN, hL+94881, b+64)
	a = m.M
	goto as
bm:
	d2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if d2 == 2 {
		goto bv
	}
	aH = d2
	goto am
bx:
	b3 = 0
	d3 = 176
	if aH < b3 {
		cH = d3
		cI = b3
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aH
	d4 = m.G1
	if aH == 1 {
		goto by
	}
	d5 = 24961
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d4 + d5
	hP = m.G24
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = m.Env.PyErr_Format(m, hQ, d4+48057, b+80)
	a = m.M
	cH = d3
	cI = b3
	goto v
by:
	d5 = 95378
	goto bz
bu:
	aK = m.T0[b6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aK == 0 {
		gd = 1
		goto Q
	}
	ee = 0
	hT = m.T0[b6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	hU = Fn2080(m, hT, 2)
	a = m.M
	if !(ee <= hU) {
		b7 = 0
		e1 = c
		e2 = aK
		e3 = 176
		e4 = b7
		e5 = e
		e6 = ee
		e7 = b7
		e8 = b7
		e9 = W
		fa = n
		goto X
	}
	ef = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ef {
		h = W
		g = aK
		goto j
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eg
	if eg != 0 {
		h = W
		g = aK
		goto j
	}
	eh = W
	ei = aK
	ej = n
	goto ap
bp:
	em = m.Env.PyErr_Occurred(m)
	a = m.M
	if em == 0 {
		goto at
	}
	hX = m.G15
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	hZ = m.Env.PyErr_GivenExceptionMatches(m, em, hY)
	a = m.M
	if hZ != 0 {
		goto bA
	}
	q = h
	r = c
	s = g
	t = 177
	u = e
	v = b1
	goto a
at:
	en = Fn1813(m, b8)
	a = m.M
	if en != 0 {
		B = en
		goto aq
	}
	q = h
	r = c
	s = g
	t = 177
	u = e
	v = b1
	goto a
bA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
bq:
	h3 = m.Env.PyObject_GetAttr(m, B, eo)
	a = m.M
	X = h3
	goto br
bs:
	eq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eq {
		goto au
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = er
	if er != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
au:
	es = m.Env.PyObject_IsInstance(m, g, X)
	a = m.M
	if es == -1 {
		ce = c
		cf = X
		cg = 177
		ch = e
		ci = h
		cj = g
		ck = 0
		goto z
	}
	et = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < et {
		goto av
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eu
	if eu != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
av:
	if es != 0 {
		goto bB
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h5
	be = 178
	h6 = m.G10
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	aM = Fn1802(m, h7, b+116, -2147483647, bd)
	a = m.M
	if aM == bd {
		q = h
		r = c
		s = g
		t = be
		u = e
		v = bd
		goto a
	}
	ax = 0
	Fn1840(m, aM, ax, ax, ax)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ev {
		q = h
		r = c
		s = g
		t = be
		u = e
		v = ax
		goto a
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ew
	if ew != 0 {
		q = h
		r = c
		s = g
		t = be
		u = e
		v = ax
		goto a
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	q = h
	r = c
	s = g
	t = be
	u = e
	v = ax
	goto a
bB:
	ex = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[19])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[25])))
	h9 = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, h8, b9, h9)
	a = m.M
	if aN == 0 {
		goto bC
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ey {
		C = aN
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ey + 1
	C = aN
aw:
	id = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ie = m.G21
	if id == ie {
		goto bD
	}
	aO = C
	ay = 0
	eF = b + 116
	eG = -2147483646
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	eH = 0
	eI = Fn1802(m, aO, eF, eG, eH)
	a = m.M
	if ay == eH {
		goto D
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eJ {
		goto D
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = eK
	if eK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
D:
	eL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eL {
		goto ax
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eM
	if eM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ax:
	if eI == 0 {
		goto w
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eN {
		goto ay
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eO
	if eO != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ay:
	d = eI
	j = e
	k = h
	l = g
	goto Y
bC:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto bF
	}
	ia = m.G15
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = m.Env.PyErr_GivenExceptionMatches(m, ez, ib)
	a = m.M
	if ic == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bF:
	eA = Fn1813(m, b9)
	a = m.M
	if eA == 0 {
		goto w
	}
	C = eA
	goto aw
bD:
	ca = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(C)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eB {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = eB + 1
bG:
	eC = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < eC {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = eC + 1
bH:
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto az
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eE
	if eE != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
az:
	aO = ca
	ay = cb
	eF = b + 112
	eG = 3
	goto bE
Z:
	eU = 0
	i = m.Env.PyList_New(m, eU)
	a = m.M
	if i != 0 {
		goto bI
	}
	cE = 185
	cF = eU
	goto x
aW:
	il = m.Env.PyObject_GetAttr(m, d, eP)
	a = m.M
	az = il
	goto aX
aY:
	im = *(*int32)(unsafe.Add(a, uint32(az)+4))
	in = *(*int32)(unsafe.Add(a, uint32(im)+64))
	eS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eS {
		goto aA
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eT
	if eT != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aA:
	if in != 0 {
		goto Z
	}
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[26])))
	cc = 0
	iq = m.G51
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	Fn1840(m, ir, ip, cc, cc)
	a = m.M
	cE = eR
	cF = cc
	goto x
bI:
	eV = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[19])))
	cd = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[21])))
	it = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, is, cd, it)
	a = m.M
	if aP == 0 {
		goto bJ
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eW {
		D = aP
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eW + 1
	D = aP
aB:
	ix = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[27])))
	iy = *(*int32)(unsafe.Add(a, uint32(D)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(iy)+72))
	if e0 == 0 {
		goto bK
	}
	iz = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, D, eZ)
	a = m.M
	Y = iz
bL:
	if Y != 0 {
		goto aU
	}
	ce = d
	cf = D
	cg = 186
	ch = j
	ci = k
	cj = l
	ck = i
	goto z
bJ:
	eX = m.Env.PyErr_Occurred(m)
	a = m.M
	if eX == 0 {
		goto bM
	}
	iu = m.G15
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = m.Env.PyErr_GivenExceptionMatches(m, eX, iv)
	a = m.M
	if iw == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bM:
	eY = Fn1813(m, cd)
	a = m.M
	if eY == 0 {
		goto y
	}
	D = eY
	goto aB
bK:
	iA = m.Env.PyObject_GetAttr(m, D, eZ)
	a = m.M
	Y = iA
	goto bL
aV:
	fe = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fe {
		goto aC
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ff
	if ff != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aC:
	if fd == 0 {
		goto e
	}
	iB = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[28])))
	iC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(iC)+72))
	if fh == 0 {
		goto bN
	}
	iD = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, d, fg)
	a = m.M
	p = iD
bO:
	if p == 0 {
		goto y
	}
	iF = m.G12
	if p == iF {
		goto aD
	}
	iG = m.G11
	if p == iG {
		goto aD
	}
	iH = m.G5
	if p != iH {
		goto bP
	}
aD:
	iI = m.G12
	fk = base.B2i32(p == iI)
bQ:
	fl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fl {
		goto aE
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fm
	if fm != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aE:
	if fk == 0 {
		goto e
	}
	iJ = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[28])))
	iK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(iK)+72))
	if fo == 0 {
		goto bR
	}
	iL = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, d, fn)
	a = m.M
	Z = iL
bS:
	if Z != 0 {
		goto bT
	}
	ao = d
	ap = 187
	aq = j
	ar = k
	as = l
	at = i
	goto b
e:
	fr = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[19])))
	cn = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[29])))
	iP = *(*int32)(unsafe.Add(a, uint32(cn)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, iO, cn, iP)
	a = m.M
	if aQ == 0 {
		goto bU
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fs {
		o = aQ
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fs + 1
	o = aQ
aF:
	iT = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[17])))
	iU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(iU)+72))
	if fw == 0 {
		goto bV
	}
	iV = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, d, fv)
	a = m.M
	E = iV
bW:
	co = 0
	if E != 0 {
		goto bX
	}
	bf = 0
	G = d
	H = 190
	I = o
	J = j
	K = k
	L = l
	N = i
	O = bf
	P = bf
	Q = co
	R = bf
	S = bf
	goto c
bN:
	iE = m.Env.PyObject_GetAttr(m, d, fg)
	a = m.M
	p = iE
	goto bO
bP:
	fi = 0
	fj = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if fi <= fj {
		fk = fj
		goto bQ
	}
	gi = p
	gj = d
	gk = 186
	gl = j
	gm = k
	gn = l
	gp = i
	gq = fi
	goto P
bR:
	iM = m.Env.PyObject_GetAttr(m, d, fn)
	a = m.M
	Z = iM
	goto bS
bT:
	iN = m.Env.PyList_Extend(m, i, Z)
	a = m.M
	if iN == -1 {
		ga = Z
		gb = 187
		goto S
	}
	fp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fp {
		goto e
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fq
	if fq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto e
bU:
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto bY
	}
	iQ = m.G15
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	iS = m.Env.PyErr_GivenExceptionMatches(m, ft, iR)
	a = m.M
	if iS == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bY:
	fu = Fn1813(m, cn)
	a = m.M
	if fu == 0 {
		goto T
	}
	o = fu
	goto aF
bV:
	iW = m.Env.PyObject_GetAttr(m, d, fv)
	a = m.M
	E = iW
	goto bW
bX:
	iX = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[30])))
	iY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(iY)+72))
	if fy == 0 {
		goto bZ
	}
	iZ = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, d, fx)
	a = m.M
	F = iZ
b0:
	if F != 0 {
		goto b1
	}
	fB = 191
	fC = 0
b2:
	fD = 0
	G = d
	H = fB
	I = o
	J = j
	K = k
	L = l
	N = i
	O = fC
	P = fD
	Q = co
	R = fD
	S = E
	goto c
bZ:
	i0 = m.Env.PyObject_GetAttr(m, d, fx)
	a = m.M
	F = i0
	goto b0
b3:
	i5 = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[31])))
	i6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(i6)+72))
	if fF == 0 {
		goto b4
	}
	i7 = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, d, fE)
	a = m.M
	aa = i7
b5:
	if aa != 0 {
		goto b6
	}
	G = d
	H = 193
	I = o
	J = j
	K = k
	L = l
	N = i
	O = F
	P = U
	Q = co
	R = 0
	S = E
	goto c
b1:
	i1 = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[32])))
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(i2)+72))
	if fA == 0 {
		goto b7
	}
	i3 = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, d, fz)
	a = m.M
	U = i3
b8:
	if U != 0 {
		goto b3
	}
	fB = 192
	fC = F
	goto b2
b7:
	i4 = m.Env.PyObject_GetAttr(m, d, fz)
	a = m.M
	U = i4
	goto b8
b4:
	i8 = m.Env.PyObject_GetAttr(m, d, fE)
	a = m.M
	aa = i8
	goto b5
b6:
	i9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ja = m.G21
	if i9 == ja {
		goto b9
	}
	ab = 0
	fK = b + 112 | 4
	aA = o
	fL = -2147483648
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ab
	jb = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[33])))
	if ac != 0 {
		goto cb
	}
	f2 = ab
	f3 = aA
	f4 = F
	f5 = U
	f6 = aa
	f7 = E
cc:
	cr = d
	cs = f2
	ct = 188
	cu = f3
	cv = j
	cw = k
	cx = l
	cy = i
	cz = f4
	cA = f5
	cB = f6
	cC = f7
	goto V
b9:
	cp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fG {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = fG + 1
cd:
	fH = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fH {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fH + 1
ce:
	fI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fI {
		goto aG
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fJ
	if fJ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aG:
	ab = cq
	fK = b + 112
	aA = cp
	fL = 1
	goto ca
cb:
	fM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fM {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = fM + 1
cf:
	fN = m.Env.PyObject_Vectorcall(m, aA, fK, fL, ac)
	a = m.M
	if ab == 0 {
		goto E
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fO {
		goto E
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fP
	if fP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
E:
	fQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fQ {
		goto aH
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fR
	if fR != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aH:
	fS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fS {
		goto aI
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fT
	if fT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aI:
	fU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fU {
		goto aJ
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fV
	if fV != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aJ:
	fW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fW {
		goto aK
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fX
	if fX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aK:
	fY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fY {
		goto aL
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fZ
	if fZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aL:
	f0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < f0 {
		goto aM
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = f1
	if f1 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aM:
	if fN != 0 {
		goto aT
	}
	aB = 0
	f2 = aB
	f3 = aB
	f4 = aB
	f5 = aB
	f6 = aB
	f7 = aB
	goto cc
aR:
	gh = 95378
	goto aS
}
func Fn3595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, eP, b, c, eQ, eR, a2, bP, eS, eT, eU, eV, bQ, a3, eW, bR int32
	var eX, eY, k, bS, bT, bU, eZ, e0, a4, bV, a5, bW, bX, bY, a6, a7 int32
	var bZ, e1, a8, e2, aa, b0, b1, e3, e4, e5, b2, a9, b3, C, e6, e7 int32
	var aB, aC, b4, b5, b6, b7, b8, ab, P, b9, e8, i, ca, cb, aD, cc int32
	var cd, ce, D, cf, e9, fa, cg, ch, aE, ci, fb, cj, aF, ck, cl, ac int32
	var fc, fd, fe, ff, ba, cm, cn, fg, fh, fi, ad, co, ae, cp, bb, bc int32
	var cq, cr, l, cs, ct, bd, fj, be, Q, af, cu, cv, cw, cx, fk, cy int32
	var cz, fl, fm, fn, cA, fo, fp, cB, cC, aG, aH, cD, ag, fq, fr, fs int32
	var ft, cE, cF, cG, L, cH, aI, fu, fv, p, cI, cJ, cK, bf, fw, ah int32
	var fx, fy, bg, fz, fA, fB, w, fC, fD, fE, fF, fG, bh, cL, cM, cN int32
	var fH, ai, cO, cP, cQ, fI, cR, bi, fJ, cS, fK, fL, q, cT, fM, fN int32
	var fO, fP, cU, cV, cW, fQ, bj, N, fR, cX, bk, cY, bl, cZ, fS, bm int32
	var bn, bo, c0, fT, bp, fU, aj, c1, c2, fV, fW, fX, c3, x, fY, fZ int32
	var bq, br, c4, c5, c6, c7, ak, R, c8, c9, f0, f1, da, db, dc, dd int32
	var E, f2, f3, de, df, f4, bs, f5, bt, dg, dh, di, aJ, dj, dk, f6 int32
	var bu, f7, h, dl, f8, f9, dm, dn, al, do, ga, bv, am, dp, gb, dq int32
	var bw, dr, ds, an, gc, gd, ge, gf, dt, bx, du, dv, dw, gg, gh, gi int32
	var ao, dx, ap, dy, by, dz, dA, dB, bz, dC, bA, bB, bC, dD, dE, aK int32
	var j, dF, dG, dH, gj, aL, aq, gk, ar, gl, gm, as, gn, gp, dI, dJ int32
	var y, aM, aN, dK, gq, gr, gs, gt, dL, dM, dN, aO, dO, bD, gu, gv int32
	var S, aP, T, dP, dQ, gw, gx, z, dR, gy, gz, aQ, bE, dS, dT, dU int32
	var dV, dW, at, aR, dX, gA, gB, gC, F, dY, bF, dZ, d0, d1, d2, d3 int32
	var d4, bG, bH, d5, d6, d7, gD, gE, gF, gG, gH, d8, bI, bJ, A, U int32
	var V, d9, W, ea, G, au, eb, gI, gJ, H, gK, ec, gL, ed, gM, gN int32
	var B, ee, ef, gO, gP, gQ, gR, gS, gT, gU, eg, eh, aS, ei, ej, ek int32
	var bK, el, aT, em, bL, gV, gW, av, en, gX, eo, ep, aw, eq, bM, er int32
	var es, I, gY, gZ, g0, g1, g2, g3, ax, aU, aV, et, eu, ev, aW, ew int32
	var aX, g4, g5, X, aY, Y, ex, ey, Z, O, ez, eA, eB, bN, eC, n int32
	var o, d, e, f, g, aZ, eD, eE, r, s, t, u, a0, eF, eG, ay int32
	var J, az, K, a1, eH, eI, eJ, eK, eL, eM, bO, g6, eN, aA, eO int32
	_, _, _, _, _, _ = ff, fi, fn, gf, gi, gH
	v = 0
	eP = m.G0
	b = eP - 144
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if eQ != 0 {
		eO = v
		goto ag
	}
	eR = m.G5
	if l2 == eR {
		goto ah
	}
	a2 = 0
	bP = 204
	if l2 == a2 {
		n = a2
		o = bP
		goto b
	}
	eS = m.G1
	eT = m.G10
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	m.Env.PyErr_SetString(m, eU, eS+56311)
	a = m.M
	n = a2
	o = bP
b:
	d = l1
	e = n
	f = o
	g = 0
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aZ == 0 {
		r = d
		s = e
		t = f
		u = g
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eD {
		r = d
		s = e
		t = f
		u = g
		goto c
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eE
	if eE != 0 {
		r = d
		s = e
		t = f
		u = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	r = d
	s = e
	t = f
	u = g
c:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a0 == 0 {
		ay = r
		J = s
		az = t
		K = u
		goto e
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eF {
		ay = r
		J = s
		az = t
		K = u
		goto e
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eG
	if eG != 0 {
		ay = r
		J = s
		az = t
		K = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	ay = r
	J = s
	az = t
	K = u
e:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a1 == 0 {
		goto i
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eH {
		goto i
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eI
	if eI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
i:
	if K == 0 {
		goto j
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eJ {
		goto j
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eK
	if eK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	if J == 0 {
		goto k
	}
	eL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eL {
		goto k
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eM
	if eM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	bO = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	if g6 == bO {
		aA = bO
		goto f
	}
	eN = m.G1
	Fn3590(m)
	a = m.M
	Fn3473(m, eN+82336, az, eN+2666)
	a = m.M
	aA = bO
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3485(m, l0)
	a = m.M
	eO = aA
ag:
	m.G0 = b + 144
	return eO
ah:
	eV = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[34])))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	eW = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(eW)+72))
	if bR == 0 {
		goto ai
	}
	eX = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, a3, bQ)
	a = m.M
	k = eX
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = k
	bS = 207
	if k == 0 {
		bN = bS
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bT {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bT + 1
ak:
	bU = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	a4 = m.Env.PyObject_VectorcallMethod(m, e0, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a4
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if bV < 1073741824 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
m:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6
	if a4 == a6 {
		n = a6
		o = bS
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a4
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a7
	bZ = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[37])))
	a8 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[38])))
	e2 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, e1, a8, e2)
	a = m.M
	if aa == a7 {
		goto am
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b0 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aa
	C = aa
ao:
	e6 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	e7 = m.G21
	if e6 == e7 {
		goto ap
	}
	b8 = b + 100
	ab = C
	P = 0
	b9 = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e8
	i = Fn3477(m, ab, b8, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	if P == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ca {
		goto n
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cb
	if cb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aD
	cc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cc {
		goto v
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cd
	if cd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ce
	D = 208
	if i == ce {
		n = aD
		o = D
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e9 = m.G31
	if cf == e9 {
		goto ar
	}
	fa = m.G30
	if cf != fa {
		goto as
	}
	cg = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cg != 2 {
		ac = cg
		goto w
	}
	ch = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ci {
		cj = ch
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = ci + 1
	fb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cj = fb
at:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ck {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ck + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	bb = aE
	bc = aF
x:
	cq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cq {
		goto y
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cr
	if cr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	aG = bb
	aH = bc
o:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aH
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cD
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fq = m.G12
	if ag == fq {
		goto z
	}
	fr = m.G11
	if ag == fr {
		goto z
	}
	fs = m.G5
	if ag != fs {
		goto av
	}
z:
	ft = m.G12
	cG = base.B2i32(ag == ft)
aw:
	if cG == 0 {
		goto ax
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	cH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cH {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cH + 1
ay:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	p = m.Env.PyObject_VectorcallMethod(m, fv, b+96, int32(-2147483647), aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	cI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cI {
		goto A
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cJ
	if cJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
A:
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cK
	bf = 209
	if p == cK {
		n = aI
		o = bf
		goto b
	}
	fw = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[40])))
	fx = m.G5
	if ah != fx {
		goto az
	}
	fy = m.G5
	if p != fy {
		goto g
	}
	ai = 0
h:
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cO {
		goto B
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cP
	if cP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cQ
	if ai == cQ {
		goto aA
	}
ax:
	fI = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[41])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fJ = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(fJ)+72))
	if cS == 0 {
		goto aB
	}
	fK = m.T0[cS].(func(*base.Module, int32, int32) int32)(m, bi, cR)
	a = m.M
	q = fK
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	if q != 0 {
		goto aD
	}
	cT = 0
	r = l1
	s = cT
	t = 210
	u = cT
	goto c
ai:
	eY = m.Env.PyObject_GetAttr(m, a3, bQ)
	a = m.M
	k = eY
	goto aj
l:
	eC = 0
	d = l1
	e = eC
	f = bN
	g = eC
	goto a
al:
	a5 = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 == 0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bX = a5
aF:
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto m
aE:
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto m
	}
	bX = bW
	goto aF
am:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto C
	}
	e3 = m.G15
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = m.Env.PyErr_GivenExceptionMatches(m, b1, e4)
	a = m.M
	if e5 != 0 {
		goto aG
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b2
	b3 = b2
aH:
	d = l1
	e = b3
	f = 208
	g = 0
	goto a
C:
	a9 = Fn3476(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a9
	if a9 != 0 {
		C = a9
		goto ao
	}
	b3 = 0
	goto aH
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ap:
	aB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(C)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < b4 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = b4 + 1
aI:
	b5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < b5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = b5 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aC
	b6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b6 {
		goto D
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b7
	if b7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	b8 = b + 96
	ab = aC
	P = aB
	b9 = 2
	goto aq
as:
	l = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if l == 0 {
		n = aD
		o = D
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		goto E
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ct
	if ct != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bd
	fj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	be = *(*int32)(unsafe.Add(a, uint32(fj)+112))
	Q = m.T0[be].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Q
	if Q == bd {
		cu = bd
		goto aK
	}
	af = m.T0[be].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = af
	if af != 0 {
		goto aL
	}
	cu = 1
aK:
	cv = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cv {
		goto F
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	if cw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	cx = 0
	fk = Fn3589(m)
	a = m.M
	if fk != 0 {
		n = cx
		o = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cu
	cy = m.G1
	if Q != 0 {
		goto aM
	}
	cz = 24961
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cy + cz
	fl = m.G24
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = m.Env.PyErr_Format(m, fm, cy+48057, b+80)
	a = m.M
	d = l1
	e = cx
	f = D
	g = 0
	goto a
aO:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ad
	co = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < co {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = co + 1
aP:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ae
	cp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cp {
		bb = ad
		bc = ae
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = cp + 1
	bb = ad
	bc = ae
	goto x
w:
	if ac < 3 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	fc = m.G1
	fd = m.G24
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = m.Env.PyErr_Format(m, fe, fc+94881, b+48)
	a = m.M
	d = l1
	e = aD
	f = D
	g = 0
	goto a
ar:
	cl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if cl == 2 {
		goto aO
	}
	ac = cl
	goto w
aQ:
	ba = 0
	if ac < ba {
		n = ba
		o = D
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	cm = m.G1
	if ac == 1 {
		goto aR
	}
	cn = 24961
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm + cn
	fg = m.G24
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	fi = m.Env.PyErr_Format(m, fh, cm+48057, b+64)
	a = m.M
	d = l1
	e = ba
	f = D
	g = 0
	goto a
aR:
	cn = 95378
	goto aS
aL:
	cA = 0
	fo = m.T0[be].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	fp = Fn3588(m, fo, 2)
	a = m.M
	if fp < cA {
		d = l1
		e = cA
		f = D
		g = l
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cB {
		aG = Q
		aH = af
		goto o
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cC
	if cC != 0 {
		aG = Q
		aH = af
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aG = Q
	aH = af
	goto o
aM:
	cz = 95378
	goto aN
av:
	cE = 0
	cF = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	if cE <= cF {
		cG = cF
		goto aw
	}
	d = l1
	e = cE
	f = 209
	g = 0
	goto a
aT:
	ez = m.G5
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < eA {
		aA = ez
		goto f
	}
	eB = m.G5
	*(*int32)(unsafe.Add(a, uint32(eB))) = eA + 1
	aA = eB
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = O
	r = l1
	s = 0
	t = Z
	u = O
	goto c
G:
	eu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eu {
		goto H
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ev
	if ev != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
H:
	if et == 0 {
		goto aT
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ew = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ew {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ew + 1
aU:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aW
	g4 = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[42])))
	X = m.Env.PyObject_VectorcallMethod(m, g5, b+96, int32(-2147483647), aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = X
	Fn3455(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aX
	aY = 211
	if X != 0 {
		goto aV
	}
	r = l1
	s = aX
	t = aY
	u = 0
	goto c
aA:
	cW = b + 100
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	bj = fQ
aW:
	N = *(*int32)(unsafe.Add(a, uint32(bj)))
	if N == 0 {
		goto aX
	}
	fR = m.G5
	if N != fR {
		goto aY
	}
aX:
	cX = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if cX != 0 {
		bj = cX
		goto aW
	}
	bk = 0
	bm = bk
	bn = bk
	bo = bk
aZ:
	c0 = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[37])))
	bp = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[43])))
	fU = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, fT, bp, fU)
	a = m.M
	if aj == 0 {
		goto a0
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c1 {
		x = aj
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = c1 + 1
	x = aj
I:
	fY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	fZ = m.G21
	if fY == fZ {
		goto a1
	}
	ak = x
	R = 0
	c8 = cW
	c9 = -2147483647
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f0
	f1 = Fn3477(m, ak, c8, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = f1
	if R == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < da {
		goto p
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = db
	if db != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	dc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dc {
		goto J
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dd
	if dd != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
J:
	E = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if E != 0 {
		goto a3
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bI = f3
	bJ = f2
K:
	Fn3455(m, bI)
	a = m.M
	A = 0
	Fn3455(m, A)
	a = m.M
	Fn3455(m, A)
	a = m.M
	Fn3455(m, bJ)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	if U == A {
		G = A
		au = A
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	d9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < d9 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = d9 + 1
a4:
	W = *(*int32)(unsafe.Add(a, uint32(U)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = W
	if W != 0 {
		goto a5
	}
	G = V
	au = 0
q:
	eb = 216
	gI = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[44])))
	H = Fn3467(m, gJ)
	a = m.M
	if H == 0 {
		ax = l1
		aU = A
		aV = eb
		goto r
	}
	gK = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[45])))
	gL = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(gL)+72))
	if ed == 0 {
		goto a6
	}
	gM = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, H, ec)
	a = m.M
	B = gM
a7:
	if B != 0 {
		goto a8
	}
	ax = l1
	aU = H
	aV = eb
r:
	Fn3597(m, ax, bn, bm, bo)
	a = m.M
	d = ax
	e = aU
	f = aV
	g = 0
	goto a
a9:
	fH = m.Env.PyUnicode_Equal(m, p, ah)
	a = m.M
	ai = base.B2i32(fH == 0)
	goto h
g:
	w = m.Env.PyObject_RichCompare(m, p, ah, int32(3))
	a = m.M
	if w == 0 {
		n = aI
		o = bf
		goto b
	}
	fC = m.G12
	if w == fC {
		goto L
	}
	fD = m.G11
	if w == fD {
		goto L
	}
	fE = m.G5
	if w != fE {
		goto ba
	}
L:
	fF = m.G12
	bh = base.B2i32(w == fF)
bb:
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		goto M
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	cN = 0
	if bh < cN {
		n = cN
		o = bf
		goto b
	}
	ai = bh
	goto h
az:
	bg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	fz = m.G33
	if bg == fz {
		goto g
	}
	fA = m.G34
	if bg != fA {
		goto bc
	}
	if p != ah {
		goto g
	}
	ai = 0
	goto h
bc:
	fB = m.G20
	if bg != fB {
		goto g
	}
	if p != ah {
		goto a9
	}
	ai = 0
	goto h
ba:
	fG = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	bh = fG
	goto bb
aB:
	fL = m.Env.PyObject_GetAttr(m, bi, cR)
	a = m.M
	q = fL
	goto aC
aD:
	fM = m.G12
	if q == fM {
		goto N
	}
	fN = m.G11
	if q == fN {
		goto N
	}
	fO = m.G5
	if q != fO {
		goto bd
	}
N:
	fP = m.G12
	et = base.B2i32(q == fP)
	goto G
bd:
	cU = 0
	cV = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if cU <= cV {
		et = cV
		goto G
	}
	d = l1
	e = cU
	f = 210
	g = 0
	goto a
aY:
	cY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cY {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cY + 1
be:
	bl = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cZ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cZ + 1
bf:
	fS = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	bm = N
	bn = bl
	bo = fS
	goto aZ
O:
	d8 = 0
	bI = d8
	bJ = d8
	goto K
a0:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bg
	}
	fV = m.G15
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = m.Env.PyErr_GivenExceptionMatches(m, c2, fW)
	a = m.M
	if fX == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	c3 = Fn3476(m, bp)
	a = m.M
	if c3 == 0 {
		goto O
	}
	x = c3
	goto I
a1:
	bq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	br = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < c4 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = c4 + 1
bh:
	c5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c5 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = c5 + 1
bi:
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto P
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
P:
	ak = bq
	R = br
	c8 = b + 96
	c9 = 2
	goto a2
a3:
	de = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < de {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = de + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	df = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f4
	bs = 0
	f5 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[47])))
	bt = m.Env.PyObject_VectorcallMethod(m, f5, b+96, int32(-2147483646), bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bt
	Fn3455(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	dg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dg {
		goto Q
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dh
	if dh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Q:
	di = 0
	if bt == di {
		bI = di
		bJ = bs
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bt
	Fn3455(m, bn)
	a = m.M
	Fn3455(m, bm)
	a = m.M
	Fn3455(m, bo)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dj {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dj + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aJ
	dk = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f6
	bu = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[49])))
	h = m.Env.PyObject_VectorcallMethod(m, f7, b+96, int32(-2147483646), bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = h
	Fn3455(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bu
	if h == 0 {
		ay = l1
		J = bu
		az = 218
		K = 0
		goto e
	}
	dl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f8 = m.G31
	if dl == f8 {
		goto bl
	}
	f9 = m.G30
	if dl != f9 {
		goto bm
	}
	dm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dm != 3 {
		an = dm
		goto R
	}
	dn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	al = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < do {
		bv = dn
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = do + 1
	ga = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bv = ga
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	am = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dp {
		dq = bv
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dp + 1
	gb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dq = gb
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	bw = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(bw)))
	if dr <= 1073741823 {
		dA = am
		dB = dr
		bz = bw
		dC = al
		goto S
	}
	bA = am
	bB = bw
	bC = al
T:
	dD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dD {
		goto U
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dE
	if dE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	y = bA
	aM = bB
	aN = bC
s:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dK
	gq = m.G12
	if y == gq {
		goto V
	}
	gr = m.G11
	if y == gr {
		goto V
	}
	gs = m.G5
	if y != gs {
		goto bp
	}
V:
	gt = m.G12
	dN = base.B2i32(y == gt)
bq:
	if dN != 0 {
		goto br
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dO = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dO {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = dO + 1
bs:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	gu = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[42])))
	S = m.Env.PyObject_VectorcallMethod(m, gv, b+96, int32(-2147483647), bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	Fn3455(m, aO)
	a = m.M
	aP = 220
	if S != 0 {
		goto bt
	}
	r = l1
	s = 0
	t = aP
	u = bD
	goto c
t:
	d5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d5 {
		goto W
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d6
	if d6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
W:
	d7 = 0
	gD = Fn3589(m)
	a = m.M
	if gD != 0 {
		n = d7
		o = aK
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bH
	gE = m.G1
	gF = m.G24
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, gE+48057, b+32)
	a = m.M
	d = l1
	e = d7
	f = aK
	g = 0
	goto a
bm:
	aK = 218
	j = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if j == 0 {
		bN = aK
		goto l
	}
	dF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dF {
		goto X
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dG
	if dG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
X:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dH
	gj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(gj)+112))
	aq = m.T0[aL].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aq
	gk = m.G1
	if aq != 0 {
		goto bu
	}
	bG = dH
	bH = gk + 24961
	goto t
S:
	*(*int32)(unsafe.Add(a, uint32(bz))) = dB + 1
	bA = dA
	bB = bz
	bC = dC
	goto T
bv:
	ao = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ao
	dx = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dx {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = dx + 1
bw:
	ap = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	dy = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dy {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dy + 1
bx:
	by = *(*int32)(unsafe.Add(a, uint32(h)+24))
	dz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741824 <= dz {
		bA = ap
		bB = by
		bC = ao
		goto T
	}
	dA = ap
	dB = dz
	bz = by
	dC = ao
	goto S
R:
	if an < 4 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	gc = m.G1
	gd = m.G24
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, gc+94881, b)
	a = m.M
	dt = 0
	d = l1
	e = dt
	f = 218
	g = dt
	goto a
bl:
	ds = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ds == 3 {
		goto bv
	}
	an = ds
	goto R
by:
	bx = 0
	du = 218
	if an < bx {
		n = bx
		o = du
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	dv = m.G1
	if an == 1 {
		goto bz
	}
	dw = 24961
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dv + dw
	gg = m.G24
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_Format(m, gh, dv+48057, b+16)
	a = m.M
	d = l1
	e = bx
	f = du
	g = 0
	goto a
bz:
	dw = 95378
	goto bA
bu:
	ar = m.T0[aL].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	gl = m.G1
	if ar == 0 {
		bG = 1
		bH = gl + 95378
		goto t
	}
	gm = m.G1
	as = m.T0[aL].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if as == 0 {
		bG = 2
		bH = gm + 24961
		goto t
	}
	gn = m.T0[aL].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	gp = Fn3588(m, gn, 3)
	a = m.M
	if gp < 0 {
		d = l1
		e = j
		f = aK
		g = as
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dI {
		y = ar
		aM = as
		aN = aq
		goto s
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dJ
	if dJ != 0 {
		y = ar
		aM = as
		aN = aq
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	y = ar
	aM = as
	aN = aq
	goto s
bp:
	dL = 0
	dM = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if dL <= dM {
		dN = dM
		goto bq
	}
	d = l1
	e = dL
	f = 219
	g = 0
	goto a
br:
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[50])))
	z = Fn3467(m, gx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	dR = 221
	if z == 0 {
		bN = dR
		goto l
	}
	gy = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gz = m.G21
	if gy == gz {
		goto bB
	}
	dW = -2147483648
	at = z
	aR = 0
	dX = cW
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	gA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gB
	gC = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = F
	if F == 0 {
		d4 = aR
		goto bD
	}
	dY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dY {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = dY + 1
bE:
	bF = m.Env.PyObject_Vectorcall(m, at, dX, dW, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bF
	Fn3455(m, aR)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dZ {
		goto Y
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = d0
	if d0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Y:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < d2 {
		goto Z
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = d3
	if d3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if bF != 0 {
		aA = bF
		goto f
	}
	d4 = d1
bD:
	d = l1
	e = 0
	f = dR
	g = d4
	goto a
bt:
	T = 0
	Fn3505(m, S, T, T, T)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dP {
		Z = aP
		O = T
		goto d
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dQ
	if dQ != 0 {
		Z = aP
		O = T
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	Z = aP
	O = T
	goto d
bB:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < dS {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = dS + 1
bF:
	dT = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dT {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dT + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aQ
	dU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dU {
		goto aa
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dV
	if dV != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aa:
	dW = 1
	at = aQ
	aR = bE
	dX = b + 96
	goto bC
a5:
	ea = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ea {
		G = V
		au = W
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ea + 1
	G = V
	au = W
	goto q
a6:
	gN = m.Env.PyObject_GetAttr(m, H, ec)
	a = m.M
	B = gN
	goto a7
a8:
	ee = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ee {
		goto ab
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ef
	if ef != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ab:
	gO = m.G24
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gQ = Fn3506(m, G, gP)
	a = m.M
	if gQ != 0 {
		goto ac
	}
	gR = m.G59
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = Fn3506(m, G, gS)
	a = m.M
	if gT != 0 {
		goto ac
	}
	gU = Fn3506(m, G, B)
	a = m.M
	eg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eg {
		goto ad
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eh
	if eh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ad:
	Fn3501(m, l1, G, U, au)
	a = m.M
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	if gU == 0 {
		ax = l1
		aU = aS
		aV = 215
		goto r
	}
bH:
	ek = m.G1
	Fn3473(m, ek+82264, 215, ek+2666)
	a = m.M
	Fn3591(m, l1, b+132, b+136, b+140)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	el = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < el {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = el + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bK
	aT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	em = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < em {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = em + 1
bJ:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aT
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[42])))
	av = m.Env.PyObject_VectorcallMethod(m, gW, b+96, int32(-2147483647), bL)
	a = m.M
	Fn3455(m, aT)
	a = m.M
	if av == bL {
		goto u
	}
	en = 0
	gX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fn3505(m, av, en, en, gX)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < eo {
		goto u
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ep
	if ep != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
u:
	aw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eq
	Fn3455(m, eq)
	a = m.M
	Fn3596(m, aw, b+116, b+112, b+108)
	a = m.M
	Fn3591(m, aw, b+128, b+124, b+120)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	er = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < er {
		goto ae
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = es
	if es != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ae:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	gY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn3597(m, aw, gY, gZ, g0)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn3501(m, aw, g1, g2, g3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	ax = aw
	aU = I
	aV = 217
	goto r
ac:
	ei = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ei {
		goto af
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ej
	if ej != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
af:
	Fn3501(m, l1, G, U, au)
	a = m.M
	goto bH
aV:
	Y = 0
	Fn3505(m, X, Y, Y, Y)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ex {
		Z = aY
		O = Y
		goto d
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ey
	if ey != 0 {
		Z = aY
		O = Y
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	Z = aY
	O = Y
	goto d
}
func Fn4285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fv, b, bM, fw, bh, bN, fx, fy, g, aN, bO, aO, bP, fz, bQ, bR int32
	var at, fA, bi, fB, fC, fD, fE, bj, fF, bS, bT, bU, bV, bW, aP, fG int32
	var fH, fI, e, bX, bY, fJ, fK, bZ, fL, fM, fN, o, aQ, aR, fO, au int32
	var fP, fQ, bk, fR, fS, fT, b0, F, bl, fU, fV, fW, fX, fY, bm, b1 int32
	var b2, b3, b4, fZ, av, b5, b6, b7, f0, bn, f1, aw, b8, b9, f2, f3 int32
	var f4, ca, G, f5, f6, bo, bp, cb, cc, cd, ce, ax, cf, ai, cg, f7 int32
	var s, ch, ci, cj, ck, f8, f9, ga, gb, cl, cm, R, cn, co, cp, cq int32
	var cr, cs, ct, cu, gc, gd, bq, c, cv, cw, cx, ge, br, gf, ay, cy int32
	var cz, gg, gh, gi, cA, S, cB, cC, cD, cE, cF, gj, cG, gk, cH, gl int32
	var gm, d, aS, cI, aT, cJ, gn, cK, cL, aj, gp, gq, cM, cN, cO, cP int32
	var K, cQ, cR, gr, az, gs, gt, gu, gv, gw, t, cS, cT, gx, gy, bs int32
	var cU, gz, gA, gB, gC, cV, aA, aU, cW, cX, cY, bt, gD, gE, p, cZ int32
	var c0, c1, gF, gG, gH, gI, aV, c2, c3, c4, c5, gJ, gK, aB, c6, aW int32
	var c7, gL, c8, gM, gN, gO, c9, aX, da, db, gP, dc, gQ, dd, gR, gS int32
	var ak, de, df, gT, aC, bu, dg, bv, gU, dh, bw, aD, bx, di, dj, by int32
	var bz, dk, dl, bA, dm, gV, al, dn, gW, do, gX, dp, gY, gZ, q, dq int32
	var g0, g1, g2, g3, dr, ds, aE, bB, dt, du, dv, dw, dx, T, g4, dy int32
	var g5, dz, g6, g7, U, dA, dB, g8, g9, ha, aF, dC, dD, dE, dF, dG int32
	var n, hb, dH, hc, dI, hd, he, f, dJ, dK, hf, hg, dL, hh, hi, hj int32
	var V, aY, dM, hk, hl, dN, dO, dP, dQ, dR, dS, dT, dU, dV, bC, dW int32
	var dX, bD, dY, dZ, d0, d1, hm, r, hn, ho, L, hp, hq, bE, bF, d2 int32
	var d3, d4, d5, aG, d6, d7, bG, H, d8, d9, bH, ea, bI, hr, hs, N int32
	var ht, eb, hu, ec, hv, hw, I, ed, ee, ef, eg, hx, hy, eh, hz, hA int32
	var hB, W, ei, ej, hC, hD, ek, el, em, en, bJ, eo, ep, bK, eq, er int32
	var es, et, hE, X, hF, eu, hG, Y, ev, hH, hI, aZ, ew, ex, ey, ez int32
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, am, eK, eL, eM, eN, eO int32
	var eP, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, bL, eQ, eR, O, P int32
	var eS, eT, eU, aH, aI, aJ, aK, aL, an, u, v, w, x, y, z, A int32
	var B, C, D, E, eV, eW, ba, bb, Z, bc, bd, aa, ab, ac, ad, ae int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, af, ag, ah, e9 int32
	var h, i, j, k, l, fa, ao, ap, aq, ar, as, fb, fc, fd, fe, ff int32
	var fg, J, Q, fh, fi, be, fj, fk, bf, fl, fm, fn, fo, hJ, hK, hL int32
	var hM, hN, fp, fq, bg, fr, fs, ft, aM int32
	var hO, fu int64
	_, _, _, _, _, _ = fA, fE, fI, gp, gE, hN
	fv = m.G0
	b = fv - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bM = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fw
	hO = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hO
	if l3 == 0 {
		goto C
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bh < 0 {
		goto e
	}
	if bh == 0 {
		goto C
	}
	if l2 != 0 {
		goto D
	}
	bN = 0
	fx = m.G1
	fy = Fn4275(m, l3, l1+l2<<2, b+64, b+56, bN, bh, fx+41765)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if fy < bN {
		goto at
	}
	if g != 0 {
		goto au
	}
	fn = b + 64
av:
	fo = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(fn)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fo + 41765
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hK
	hL = m.G10
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = m.Env.PyErr_Format(m, hM, fo+84514, b+48)
	a = m.M
at:
	if g == 0 {
		goto e
	}
	fp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fp {
		goto e
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fq
	if fq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bg == 0 {
		goto o
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fr {
		goto o
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fs
	if fs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
o:
	ft = m.G1
	Fn4144(m, ft+41741, 100, ft+2989)
	a = m.M
	aM = 0
j:
	m.G0 = b + 96
	return aM
f:
	fh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fh {
		goto E
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fi
	if fi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
E:
	be = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if be == 0 {
		goto p
	}
	fj = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fj {
		goto p
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fk
	if fk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
p:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bf == 0 {
		aM = J
		goto j
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fl {
		aM = J
		goto j
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fm
	if fm != 0 {
		aM = J
		goto j
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	aM = J
	goto j
q:
	if ao == 0 {
		goto r
	}
	fb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fb {
		goto r
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fc
	if fc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	if as == 0 {
		goto s
	}
	fd = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fd {
		goto s
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fe
	if fe != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
s:
	if ar == 0 {
		J = ap
		Q = aq
		goto f
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ff {
		J = ap
		Q = aq
		goto f
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fg
	if fg != 0 {
		J = ap
		Q = aq
		goto f
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	J = ap
	Q = aq
	goto f
a:
	fa = m.G1
	Fn4144(m, fa+41741, k, fa+2989)
	a = m.M
	ao = h
	ap = 0
	aq = i
	ar = j
	as = l
	goto q
c:
	e9 = 0
	h = e9
	i = af
	j = ag
	k = ah
	l = e9
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aN
	bX = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bX {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bX + 1
aw:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fJ = m.G9
	fK = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[54])))
	if bY == fJ {
		goto ax
	}
	fL = m.G32
	if bY != fL {
		goto ay
	}
ax:
	fM = Fn4286(m, g, bZ)
	a = m.M
	o = fM
az:
	aQ = 0
	aR = 101
	if o == aQ {
		af = e
		ag = aQ
		ah = aR
		goto c
	}
	fO = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[55])))
	fP = m.G5
	if au != fP {
		goto aA
	}
	fQ = m.G5
	if o != fQ {
		goto k
	}
	av = 1
l:
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b5 {
		goto G
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b6
	if b6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	if av == 0 {
		goto H
	}
	b7 = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[56])))
	bn = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[57])))
	f1 = *(*int32)(unsafe.Add(a, uint32(bn)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, f0, bn, f1)
	a = m.M
	if aw == 0 {
		goto aB
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < b8 {
		G = aw
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = b8 + 1
	G = aw
I:
	f5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f6 = m.G21
	if f5 == f6 {
		goto aC
	}
	ax = G
	cf = b + 68
	ai = 0
	cg = -2147483647
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f7
	s = Fn4143(m, ax, cf, cg)
	a = m.M
	if ai == 0 {
		goto t
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ch {
		goto t
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ci
	if ci != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
t:
	cj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cj {
		goto J
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ck
	if ck != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
J:
	if s != 0 {
		goto aE
	}
	af = e
	ag = 0
	ah = aR
	goto c
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP + 41765
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP + 24961
	fG = m.G10
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = m.Env.PyErr_Format(m, fH, aP+94797, b+16)
	a = m.M
	goto e
K:
	bj = 0
	fF = *(*int32)(unsafe.Add(a, uint32(aO)+152))
	bS = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, aO, bj)
	a = m.M
	if bS != 0 {
		e = bS
		goto F
	}
	bT = 100
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		af = bU
		ag = bj
		ah = bT
		goto c
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	af = bW
	ag = bj
	ah = bT
	goto c
C:
	if l2 != 0 {
		goto D
	}
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bi + 41765
	fB = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fB
	fC = m.G10
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = m.Env.PyErr_Format(m, fD, bi+84514, b)
	a = m.M
	goto e
au:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aN == 0 {
		fn = b + 64 | 4
		goto av
	}
	bO = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[59])))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[60])))
	if bP < 1 {
		goto K
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if fz != 12 {
		goto K
	}
	bQ = m.G1
	bR = bP + -1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[60]))) = bR
	at = *(*int32)(unsafe.Add(a, uint32(bQ+847380+bR<<2)+1768))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(at))) = 0
	fA = m.Env.PyObject_Init(m, at, aO)
	a = m.M
	m.Env.PyObject_GC_Track(m, at)
	a = m.M
	e = at
	goto F
ay:
	fN = m.Env.PyObject_GetItem(m, g, bZ)
	a = m.M
	o = fN
	goto az
L:
	h = c
	i = e
	j = bq
	k = 104
	l = 0
	goto a
m:
	if aa == 0 {
		goto u
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eX {
		goto u
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eY
	if eY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
u:
	if ab == 0 {
		goto v
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eZ {
		goto v
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = e0
	if e0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
v:
	if Z == 0 {
		goto w
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e1 {
		goto w
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e2
	if e2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	if ac == 0 {
		goto x
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e3 {
		goto x
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e4
	if e4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	if ad == 0 {
		goto y
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e5 {
		goto y
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = e6
	if e6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	if ae == 0 {
		goto z
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < e7 {
		goto z
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = e8
	if e8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
z:
	h = ba
	i = e
	j = bb
	k = bd
	l = bc
	goto a
b:
	eV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eV {
		ba = u
		bb = w
		Z = x
		bc = y
		bd = z
		aa = A
		ab = B
		ac = C
		ad = D
		ae = E
		goto m
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eW
	if eW != 0 {
		ba = u
		bb = w
		Z = x
		bc = y
		bd = z
		aa = A
		ab = B
		ac = C
		ad = D
		ae = E
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	ba = u
	bb = w
	Z = x
	bc = y
	bd = z
	aa = A
	ab = B
	ac = C
	ad = D
	ae = E
	goto m
g:
	an = 0
	u = aH
	v = aI
	w = aJ
	x = an
	y = aK
	z = aL
	A = an
	B = an
	C = an
	D = an
	E = an
	goto b
aF:
	fZ = m.Env.PyUnicode_Equal(m, o, au)
	a = m.M
	av = base.B2i32(fZ != 0)
	goto l
k:
	b0 = 101
	F = m.Env.PyObject_RichCompare(m, o, au, int32(2))
	a = m.M
	if F != 0 {
		goto aG
	}
	bl = 0
	aH = bl
	aI = o
	aJ = bl
	aK = bl
	aL = b0
	goto g
aA:
	bk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fR = m.G33
	if bk == fR {
		goto k
	}
	fS = m.G34
	if bk != fS {
		goto aH
	}
	if o != au {
		goto k
	}
	av = 1
	goto l
aH:
	fT = m.G20
	if bk != fT {
		goto k
	}
	if o != au {
		goto aF
	}
	av = 1
	goto l
aG:
	fU = m.G12
	if F == fU {
		goto M
	}
	fV = m.G11
	if F == fV {
		goto M
	}
	fW = m.G5
	if F != fW {
		goto aI
	}
M:
	fX = m.G12
	bm = base.B2i32(F == fX)
aJ:
	b1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b1 {
		goto N
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b2
	if b2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	b3 = 0
	if b3 <= bm {
		av = bm
		goto l
	}
	b4 = 0
	aH = b3
	aI = o
	aJ = b4
	aK = b4
	aL = b0
	goto g
aI:
	fY = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	bm = fY
	goto aJ
d:
	eS = m.G5
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < eT {
		ao = c
		ap = eS
		aq = e
		ar = O
		as = P
		goto q
	}
	eU = m.G5
	*(*int32)(unsafe.Add(a, uint32(eU))) = eT + 1
	ao = c
	ap = eU
	aq = e
	ar = O
	as = P
	goto q
aK:
	eQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eQ {
		O = n
		P = d
		goto d
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eR
	if eR != 0 {
		O = n
		P = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	O = n
	P = d
	goto d
A:
	bL = 0
	if a1 == bL {
		ba = a0
		bb = a2
		Z = a3
		bc = a4
		bd = a5
		aa = a6
		ab = a7
		ac = a8
		ad = a9
		ae = bL
		goto m
	}
	u = a0
	v = a1
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = bL
	goto b
H:
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ct {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ct + 1
aL:
	cu = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	bq = 0
	c = m.Env.PyObject_VectorcallMethod(m, gd, b+64, int32(-2147483646), bq)
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cv {
		goto O
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cw
	if cw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	if c != 0 {
		goto aM
	}
	af = e
	ag = bq
	ah = 103
	goto c
aB:
	b9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b9 == 0 {
		goto aN
	}
	f2 = m.G15
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_GivenExceptionMatches(m, b9, f3)
	a = m.M
	if f4 == 0 {
		af = e
		ag = aQ
		ah = aR
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	ca = Fn4147(m, bn)
	a = m.M
	if ca == 0 {
		af = e
		ag = aQ
		ah = aR
		goto c
	}
	G = ca
	goto I
aC:
	bo = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < cb {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = cb + 1
aO:
	cc = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < cc {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = cc + 1
aP:
	cd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cd {
		goto P
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ce
	if ce != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
P:
	ax = bo
	cf = b + 64
	ai = bp
	cg = 2
	goto aD
aE:
	f8 = m.G12
	if s == f8 {
		goto Q
	}
	f9 = m.G11
	if s == f9 {
		goto Q
	}
	ga = m.G5
	if s != ga {
		goto aQ
	}
Q:
	gb = m.G12
	cn = base.B2i32(s == gb)
aR:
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
	if cn == 0 {
		goto H
	}
	cq = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < cr {
		J = cq
		Q = e
		goto f
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = cr + 1
	J = cs
	Q = e
	goto f
aQ:
	cl = 0
	cm = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if cl <= cm {
		cn = cm
		goto aR
	}
	R = 0
	a0 = R
	a1 = s
	a2 = R
	a3 = R
	a4 = R
	a5 = 101
	a6 = cl
	a7 = R
	a8 = R
	a9 = R
	goto A
aM:
	cx = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[56])))
	br = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[63])))
	gf = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, ge, br, gf)
	a = m.M
	if ay == 0 {
		goto aS
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cy {
		S = ay
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = cy + 1
	S = ay
S:
	cB = m.Env.PyObject_IsInstance(m, c, S)
	a = m.M
	if cB != -1 {
		goto aT
	}
	cC = 0
	aH = c
	aI = S
	aJ = cC
	aK = cC
	aL = 104
	goto g
aS:
	cz = m.Env.PyErr_Occurred(m)
	a = m.M
	if cz == 0 {
		goto aU
	}
	gg = m.G15
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_GivenExceptionMatches(m, cz, gh)
	a = m.M
	if gi == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	cA = Fn4147(m, br)
	a = m.M
	if cA == 0 {
		goto L
	}
	S = cA
	goto S
aT:
	cD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cD {
		goto T
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cE
	if cE != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
T:
	if cB == 0 {
		cF = 0
		O = cF
		P = cF
		goto d
	}
	gj = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[64])))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(gk)+72))
	if cH == 0 {
		goto aV
	}
	gl = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, c, cG)
	a = m.M
	d = gl
aW:
	aS = 0
	if d != 0 {
		goto aX
	}
	h = c
	i = e
	j = aS
	k = 105
	l = 0
	goto a
aV:
	gm = m.Env.PyObject_GetAttr(m, c, cG)
	a = m.M
	d = gm
	goto aW
aX:
	cI = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[65])))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[66])))
	if cJ < 1 {
		goto U
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if gn != 20 {
		goto U
	}
	cK = m.G1
	cL = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[66]))) = cL
	aj = *(*int32)(unsafe.Add(a, uint32(cK+847380+cL<<2)+1804))
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = 0
	fu = 0
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = fu
	*(*int64)(unsafe.Add(a, uint32(aj))) = fu
	gp = m.Env.PyObject_Init(m, aj, aT)
	a = m.M
	m.Env.PyObject_GC_Track(m, aj)
	a = m.M
	K = aj
aY:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = e
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cQ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cQ + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = d
	cR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cR {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cR + 1
a0:
	gr = m.G2
	az = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[67])))
	gt = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[68])))
	gu = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[69])))
	gv = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[70])))
	gw = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[71])))
	t = Fn4288(m, gs, gr+2225, gt, K, gu, gv, gw)
	a = m.M
	if t == 0 {
		aA = K
		goto B
	}
	cS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cS {
		goto V
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cT
	if cT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
V:
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(t)+60)))
	gy = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+60)) = uint8(gy)
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	if gx == bs {
		goto a1
	}
	cU = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[72])))
	gA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gB = m.G24
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	if gA == gz {
		goto a2
	}
	cV = 49784
a3:
	m.Env.PyErr_SetString(m, gC, cU+cV)
	a = m.M
	cZ = bs
a4:
	aH = c
	aI = t
	aJ = cZ
	aK = d
	aL = 106
	goto g
a5:
	c0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < c0 {
		goto W
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c1
	if c1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
W:
	gF = m.G12
	if p == gF {
		goto X
	}
	gG = m.G11
	if p == gG {
		goto X
	}
	gH = m.G5
	if p != gH {
		goto a6
	}
X:
	gI = m.G12
	c3 = base.B2i32(p == gI)
a7:
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c4 {
		goto Y
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c5
	if c5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	if c3 == 0 {
		goto a8
	}
	O = 0
	P = d
	goto d
a1:
	bt = 0
	gD = m.G5
	gE = Fn4165(m, t, gD, b+64, bt)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(t)+60)) = uint8(bt)
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p != 0 {
		goto a5
	}
	cZ = bt
	goto a4
B:
	aU = 106
	cW = m.G1
	Fn4144(m, cW+30470, aU, cW+2989)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cX {
		h = c
		i = e
		j = aS
		k = aU
		l = d
		goto a
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cY
	if cY != 0 {
		h = c
		i = e
		j = aS
		k = aU
		l = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	h = c
	i = e
	j = aS
	k = aU
	l = d
	goto a
U:
	gq = *(*int32)(unsafe.Add(a, uint32(aT)+152))
	cM = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, aT, 0)
	a = m.M
	if cM != 0 {
		K = cM
		goto aY
	}
	cN = m.G5
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < cO {
		aA = cN
		goto B
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = cO + 1
	aA = cP
	goto B
a2:
	cV = 49812
	goto a3
Z:
	dw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dw {
		goto aa
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dx
	if dx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aa:
	if dv == 0 {
		goto a9
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	if T != 0 {
		goto ba
	}
	h = c
	i = e
	j = dq
	k = 110
	l = d
	goto a
bb:
	bB = 106
	dt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dt {
		h = c
		i = e
		j = aV
		k = bB
		l = d
		goto a
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = du
	if du != 0 {
		h = c
		i = e
		j = aV
		k = bB
		l = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = c
	i = e
	j = aV
	k = bB
	l = d
	goto a
a6:
	aV = 0
	c2 = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if c2 < aV {
		goto bb
	}
	c3 = c2
	goto a7
a8:
	gJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gK = m.G30
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if gJ != gK {
		goto bc
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c6 <= aW {
		goto ab
	}
	if aW <= c6>>1 {
		goto ab
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c7 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = c7 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aW + 1
	gL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(gL+aW<<2))) = aB
n:
	gP = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[73])))
	gQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(gQ)+72))
	if dd == 0 {
		goto be
	}
	gR = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	ak = gR
bf:
	if ak != 0 {
		goto bg
	}
	h = c
	i = e
	j = 0
	k = 108
	l = d
	goto a
bc:
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c9 = 0
	aX = m.Env.PyObject_VectorcallMethod(m, gO, b+64, int32(-2147483646), c9)
	a = m.M
	if aX != 0 {
		goto bh
	}
	h = c
	i = e
	j = c9
	k = 107
	l = d
	goto a
ab:
	c8 = 0
	gM = m.Env.PyList_Append(m, d, aB)
	a = m.M
	if c8 <= gM {
		goto n
	}
	h = c
	i = e
	j = c8
	k = 107
	l = d
	goto a
bh:
	da = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < da {
		goto n
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = db
	if db != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto n
be:
	gS = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	ak = gS
	goto bf
bg:
	de = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < de {
		goto ac
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = df
	if df != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ac:
	gT = m.G5
	if ak == gT {
		O = 0
		P = d
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bu {
		bv = bu
		goto bi
	}
	dg = bu + 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dg
	bv = dg
bi:
	gU = m.G15
	dh = 0
	bw = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(gU)))
	if bw == aD {
		al = dh
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+172))
	if bx == 0 {
		goto bj
	}
	di = 1
	dj = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if dj < di {
		al = di
		goto h
	}
	by = bx + 16
	bz = dj + -1
bk:
	dk = *(*int32)(unsafe.Add(a, uint32(by)))
	dl = base.B2i32(dk != aD)
	if dk == aD {
		al = dl
		goto h
	}
	if bz != 0 {
		by = by + 4
		bz = bz + -1
		goto bk
	}
	al = dl
h:
	if 1073741823 < bv {
		goto ad
	}
	dn = bv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dn
	if dn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ad:
	if al == 0 {
		goto bl
	}
	O = 0
	P = d
	goto d
bj:
	bA = bw
bm:
	if bA == 0 {
		goto bn
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bA)+128))
	if dm != aD {
		bA = dm
		goto bm
	}
	al = dh
	goto h
bn:
	gV = m.G18
	al = base.B2i32(aD != gV)
	goto h
bl:
	gW = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[75])))
	gX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if dp == 0 {
		goto bo
	}
	gY = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, c, do)
	a = m.M
	q = gY
bp:
	dq = 0
	if q != 0 {
		goto bq
	}
	h = c
	i = e
	j = dq
	k = 111
	l = d
	goto a
bo:
	gZ = m.Env.PyObject_GetAttr(m, c, do)
	a = m.M
	q = gZ
	goto bp
bq:
	g0 = m.G12
	if q == g0 {
		goto ae
	}
	g1 = m.G11
	if q == g1 {
		goto ae
	}
	g2 = m.G5
	if q != g2 {
		goto br
	}
ae:
	g3 = m.G12
	dv = base.B2i32(q == g3)
	goto Z
br:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if dr <= ds {
		dv = ds
		goto Z
	}
	aE = 0
	a0 = c
	a1 = q
	a2 = aE
	a3 = aE
	a4 = d
	a5 = 111
	a6 = dr
	a7 = aE
	a8 = aE
	a9 = aE
	goto A
i:
	hb = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[73])))
	hc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(hc)+72))
	if dI == 0 {
		goto bs
	}
	hd = m.T0[dI].(func(*base.Module, int32, int32) int32)(m, c, dH)
	a = m.M
	f = hd
bt:
	if f != 0 {
		goto bu
	}
	h = c
	i = e
	j = n
	k = 114
	l = d
	goto a
a9:
	dE = m.G5
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < dF {
		n = dE
		goto i
	}
	dG = m.G5
	*(*int32)(unsafe.Add(a, uint32(dG))) = dF + 1
	n = dG
	goto i
ba:
	g4 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[75])))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(g5)+72))
	if dz == 0 {
		goto bv
	}
	g6 = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	U = g6
bw:
	dA = 110
	if U != 0 {
		goto bx
	}
	aH = c
	aI = T
	aJ = 0
	aK = d
	aL = dA
	goto g
bv:
	g7 = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	U = g7
	goto bw
bx:
	dB = 0
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[76])))
	ha = m.Env.PyDict_SetItem(m, T, g9, U)
	a = m.M
	if !(dB <= ha) {
		aF = 0
		u = c
		v = T
		w = dB
		x = aF
		y = d
		z = dA
		A = U
		B = aF
		C = aF
		D = aF
		E = aF
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(U)))
	if !(dC <= 1073741823) {
		n = T
		goto i
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dD
	if dD != 0 {
		n = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	n = T
	goto i
bs:
	he = m.Env.PyObject_GetAttr(m, c, dH)
	a = m.M
	f = he
	goto bt
bu:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dJ {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = dJ + 1
by:
	dK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hf = m.G9
	hg = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[54])))
	if dK == hf {
		goto bz
	}
	hh = m.G32
	if dK != hh {
		goto bA
	}
bz:
	hi = Fn4286(m, g, dL)
	a = m.M
	V = hi
bB:
	if V != 0 {
		goto bC
	}
	aY = 0
	dP = aY
	dQ = aY
	dR = aY
	dS = aY
bD:
	u = c
	v = f
	w = n
	x = dP
	y = d
	z = 117
	A = f
	B = 0
	C = dQ
	D = dR
	E = dS
	goto b
bA:
	hj = m.Env.PyObject_GetItem(m, g, dL)
	a = m.M
	V = hj
	goto bB
bE:
	dT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dT {
		goto af
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dU
	if dU != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
af:
	if dN == 0 {
		goto bF
	}
	dV = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[77])))
	dW = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741824 <= dW {
		r = bC
		goto ag
	}
	dZ = dW
	d0 = dV + 847804
	d1 = bC
bG:
	*(*int32)(unsafe.Add(a, uint32(d1))) = dZ + 1
	hm = *(*int32)(unsafe.Add(a, uint32(d0)))
	r = hm
ag:
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[78])))
	L = Fn4136(m, ho)
	a = m.M
	if L != 0 {
		goto bH
	}
	ea = 0
bI:
	bI = 0
	u = c
	v = f
	w = n
	x = bI
	y = d
	z = 119
	A = f
	B = r
	C = bI
	D = bI
	E = ea
	goto b
bC:
	dM = 0
	hk = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[55])))
	dN = Fn4280(m, V, hl)
	a = m.M
	if dM <= dN {
		goto bE
	}
	dO = 0
	dP = V
	dQ = dO
	dR = dO
	dS = dM
	goto bD
bF:
	dX = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[79])))
	dY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < dY {
		r = bD
		goto ag
	}
	dZ = dY
	d0 = dX + 847856
	d1 = bD
	goto bG
bJ:
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[80])))
	N = Fn4136(m, hs)
	a = m.M
	if N != 0 {
		goto bK
	}
	ed = 0
bL:
	u = c
	v = f
	w = n
	x = H
	y = d
	z = 120
	A = f
	B = r
	C = 0
	D = ed
	E = bH
	goto b
bH:
	hp = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hq = m.G21
	if hp == hq {
		goto bM
	}
	aG = L
	d6 = b + 68
	d7 = -2147483648
	bG = 0
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	H = Fn4143(m, aG, d6, d7)
	a = m.M
	Fn4120(m, bG)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d8 {
		goto ah
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d9
	if d9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ah:
	bH = 0
	if H != 0 {
		goto bJ
	}
	ea = bH
	goto bI
bM:
	bE = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(L)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < d2 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = d2 + 1
bO:
	d3 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < d3 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = d3 + 1
bP:
	d4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < d4 {
		goto ai
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = d5
	if d5 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ai:
	aG = bE
	d6 = b + 64
	d7 = 1
	bG = bF
	goto bN
bQ:
	ee = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ee {
		goto aj
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ef
	if ef != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	eg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hx = m.G9
	hy = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[54])))
	if eg == hx {
		goto bR
	}
	hz = m.G32
	if eg != hz {
		goto bS
	}
bR:
	hA = Fn4286(m, g, eh)
	a = m.M
	W = hA
bT:
	ei = 123
	if W != 0 {
		goto bU
	}
	u = c
	v = f
	w = n
	x = H
	y = d
	z = ei
	A = f
	B = r
	C = I
	D = 0
	E = bH
	goto b
bK:
	ht = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[81])))
	hu = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(hu)+72))
	if ec == 0 {
		goto bV
	}
	hv = m.T0[ec].(func(*base.Module, int32, int32) int32)(m, N, eb)
	a = m.M
	I = hv
bW:
	if I != 0 {
		goto bQ
	}
	ed = N
	goto bL
bV:
	hw = m.Env.PyObject_GetAttr(m, N, eb)
	a = m.M
	I = hw
	goto bW
bS:
	hB = m.Env.PyObject_GetItem(m, g, eh)
	a = m.M
	W = hB
	goto bT
bU:
	ej = 0
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[55])))
	ek = Fn4280(m, W, hD)
	a = m.M
	if !(ej <= ek) {
		u = c
		v = f
		w = n
		x = H
		y = d
		z = ei
		A = f
		B = r
		C = I
		D = ej
		E = W
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < el {
		goto ak
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = em
	if em != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ak:
	if ek == 0 {
		goto bX
	}
	en = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[82])))
	eo = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741824 <= eo {
		X = bJ
		goto al
	}
	er = en + 847756
	es = eo
	et = bJ
bY:
	*(*int32)(unsafe.Add(a, uint32(et))) = es + 1
	hE = *(*int32)(unsafe.Add(a, uint32(er)))
	X = hE
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	hF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hF
	eu = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hG
	Y = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[83])))
	if Y != 0 {
		goto bZ
	}
	eK = f
	eL = H
	eM = f
	eN = r
	eO = I
	eP = X
b0:
	a0 = c
	a1 = eK
	a2 = n
	a3 = eL
	a4 = d
	a5 = 114
	a6 = eM
	a7 = eN
	a8 = eO
	a9 = eP
	goto A
bX:
	ep = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[84])))
	eq = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eq {
		X = bK
		goto al
	}
	er = ep + 847760
	es = eq
	et = bK
	goto bY
bZ:
	ev = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ev {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ev + 1
b1:
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[85])))
	aZ = m.Env.PyObject_VectorcallMethod(m, hI, b+64, int32(-2147483647), Y)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ew {
		goto am
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ex
	if ex != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
am:
	ey = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ey {
		goto an
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ez
	if ez != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
an:
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eA {
		goto ao
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eB
	if eB != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ao:
	eC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eC {
		goto ap
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eD
	if eD != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ap:
	eE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eE {
		goto aq
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eF
	if eF != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aq:
	eG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eG {
		goto ar
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eH
	if eH != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ar:
	eI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eI {
		goto as
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eJ
	if eJ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	if aZ != 0 {
		goto aK
	}
	am = 0
	eK = am
	eL = am
	eM = am
	eN = am
	eO = am
	eP = am
	goto b0
}
func Fn4835(m *base.Module) int32 {
	a := m.M
	var bf, b, ai, c, L, bg, bh, bi, bj, aj, N, bk, bl, bm, bn, ak int32
	var z, bo, bp, bq, br, bs, al, A, bt, bu, bv, bw, bx, am, p, by int32
	var bz, bA, bB, bC, bD, bE, bF, an, l, bG, bH, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, ao, k, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, ap int32
	var g, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, aq, B int32
	var cd, ce, cf, cg, ch, ar, C, ci, cj, ck, cl, cm, as, u, cn, co int32
	var cp, cq, cr, cs, at, s, ct, cu, cv, cw, cx, cy, cz, au, O, cA int32
	var cB, cC, cD, av, P, cE, cF, cG, cH, aw, f, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, ax, Q, cW, cX, cY, cZ, ay int32
	var R, c0, c1, c2, c3, az, S, c4, c5, c6, c7, aA, T, c8, c9, da int32
	var db, aB, e, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, aC, d, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, d0, af, d1, d2, d3, aD, v, d4, d5 int32
	var d6, d7, d8, d9, aE, q, ea, eb, ec, aF, aG, ed, ee, ef, aH, h int32
	var eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, aI, i, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, aJ, n, eG, eH int32
	var eI, eJ, eK, eL, eM, eN, eO, aK, j, eP, eQ, eR, eS, eT, eU, eV int32
	var eW, eX, eY, eZ, aL, D, e0, e1, e2, e3, e4, aM, r, e5, e6, e7 int32
	var e8, e9, fa, fb, aN, w, fc, fd, fe, ff, fg, aO, t, fh, fi, fj int32
	var fk, fl, fm, fn, aP, x, fo, fp, fq, fr, fs, ft, aQ, U, fu, fv int32
	var fw, fx, aR, V, fy, fz, fA, fB, aS, W, fC, fD, fE, fF, aT, E int32
	var fG, fH, fI, fJ, fK, aU, X, fL, fM, fN, fO, aV, Y, fP, fQ, fR int32
	var fS, aW, Z, fT, fU, fV, fW, aX, o, fX, fY, fZ, f0, f1, f2, f3 int32
	var f4, f5, aY, aa, f6, f7, f8, f9, aZ, F, ga, gb, gc, gd, ge, a0 int32
	var y, gf, gg, gh, gi, gj, gk, a1, G, gl, gm, gn, gp, gq, a2, H int32
	var gr, gs, gt, gu, gv, a3, I, gw, gx, gy, gz, gA, a4, J, gB, gC int32
	var gD, gE, gF, a5, ab, gG, gH, gI, gJ, a6, ac, gK, gL, gM, gN, a7 int32
	var ad, gO, gP, gQ, gR, a8, K, gS, gT, gU, gV, gW, a9, ba, bb, ag int32
	var bc, ah, bd, be, ae int32
	var gX, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int64
	var hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs int64
	var ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI int64
	var hJ, hK, hL, hM, hN, hO, hP, hQ int64
	bf = m.G0
	b = bf - 576
	m.G0 = b
	ai = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ae = ai
		goto b
	}
	L = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bg
	gX = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = gX
	bh = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[88])))
	bi = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[89])))
	bj = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[90])))
	aj = Fn4860(m, b+408, b+416, bh, bi, bj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[91]))) = aj
	if aj == 0 {
		goto a
	}
	N = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bk
	gY = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = gY
	bl = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[88])))
	bm = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[89])))
	bn = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[93])))
	ak = Fn4860(m, b+400, b+416, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[94]))) = ak
	if ak == 0 {
		goto a
	}
	z = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bp
	gZ = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = gZ
	bq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[88])))
	br = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[98])))
	bs = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[99])))
	al = Fn4860(m, b+392, b+416, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[100]))) = al
	if al == 0 {
		goto a
	}
	A = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bu
	g0 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = g0
	bv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[88])))
	bw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[102])))
	bx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[103])))
	am = Fn4860(m, b+384, b+416, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[104]))) = am
	if am == 0 {
		goto a
	}
	p = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bC
	g1 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = g1
	bD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[88])))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[111])))
	bF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[112])))
	an = Fn4860(m, b+376, b+416, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[113]))) = an
	if an == 0 {
		goto a
	}
	l = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[88])))
	bO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[121])))
	bP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[122])))
	g2 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[123])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g2
	ao = Fn4860(m, b+368, b+416, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[124]))) = ao
	if ao == 0 {
		goto a
	}
	k = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = bW
	g3 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = g3
	bX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129])))
	bY = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[130])))
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[88])))
	g4 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g4
	ap = Fn4860(m, b+360, b+416, bZ, bY, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[132]))) = ap
	if ap == 0 {
		goto a
	}
	g = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = b9
	g5 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g5
	ca = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142])))
	aq = Fn4860(m, b+352, b+416, ca, cb, cc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143]))) = aq
	if aq == 0 {
		goto a
	}
	B = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ce
	g6 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g6
	cf = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[88])))
	cg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[146])))
	ch = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[147])))
	ar = Fn4860(m, b+344, b+416, cf, cg, ch, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[148]))) = ar
	if ar == 0 {
		goto a
	}
	C = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cj
	g7 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g7
	ck = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[88])))
	cl = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[151])))
	cm = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[152])))
	as = Fn4860(m, b+336, b+416, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[153]))) = as
	if as == 0 {
		goto a
	}
	u = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cp
	g8 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g8
	cq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[88])))
	cr = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[157])))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[158])))
	at = Fn4860(m, b+328, b+416, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[159]))) = at
	if at == 0 {
		goto a
	}
	s = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cw
	g9 = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = g9
	cx = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[88])))
	cy = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[162])))
	cz = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[163])))
	au = Fn4860(m, b+320, b+416, cx, cy, cz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[164]))) = au
	if au == 0 {
		goto a
	}
	O = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cA
	ha = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ha
	cB = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[88])))
	cC = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[166])))
	cD = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[167])))
	av = Fn4860(m, b+312, b+416, cB, cC, cD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[168]))) = av
	if av == 0 {
		goto a
	}
	P = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cE
	hb = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hb
	cF = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[88])))
	cG = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[170])))
	cH = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[171])))
	aw = Fn4860(m, b+304, b+416, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[172]))) = aw
	if aw == 0 {
		goto a
	}
	f = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = cS
	hc = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hc
	cT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	ax = Fn4860(m, b+296, b+416, cT, cU, cV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183]))) = ax
	if ax == 0 {
		goto a
	}
	Q = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cW
	hd = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hd
	cX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[88])))
	cY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[105])))
	cZ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[185])))
	ay = Fn4860(m, b+288, b+416, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[186]))) = ay
	if ay == 0 {
		goto a
	}
	R = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = c0
	he = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = he
	c1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[88])))
	c2 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[106])))
	c3 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[185])))
	az = Fn4860(m, b+280, b+416, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[188]))) = az
	if az == 0 {
		goto a
	}
	S = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = c4
	hf = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hf
	c5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[88])))
	c6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[190])))
	c7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[191])))
	aA = Fn4860(m, b+272, b+416, c5, c6, c7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[192]))) = aA
	if aA == 0 {
		goto a
	}
	T = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = c8
	hg = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hg
	c9 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[88])))
	da = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[194])))
	db = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[195])))
	aB = Fn4860(m, b+264, b+416, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[196]))) = aB
	if aB == 0 {
		goto a
	}
	e = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = de
	df = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = dp
	hh = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hh
	dq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
	aC = Fn4860(m, b+256, b+416, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210]))) = aC
	if aC == 0 {
		goto a
	}
	d = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = d0
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = af
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[230])))
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[231])))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	hi = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[232])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hi
	aD = Fn4860(m, b+248, b+416, d3, d2, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233]))) = aD
	if aD == 0 {
		goto a
	}
	v = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = d6
	hj = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hj
	d7 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[88])))
	d8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[236])))
	d9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[237])))
	aE = Fn4860(m, b+240, b+416, d7, d8, d9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[238]))) = aE
	if aE == 0 {
		goto a
	}
	q = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ec
	aF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = aG
	hk = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hk
	ed = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[88])))
	ee = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[243])))
	ef = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[244])))
	aH = Fn4860(m, b+232, b+416, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[245]))) = aH
	if aH == 0 {
		goto a
	}
	h = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = el
	em = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = em
	en = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ep
	hl = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = hl
	eq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	er = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[254])))
	es = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[255])))
	aI = Fn4860(m, b+224, b+416, eq, er, es, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[256]))) = aI
	if aI == 0 {
		goto a
	}
	i = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = eC
	hm = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = hm
	eD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
	eE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[258])))
	eF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[255])))
	aJ = Fn4860(m, b+216, b+416, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[259]))) = aJ
	if aJ == 0 {
		goto a
	}
	n = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = eL
	hn = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hn
	eM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[88])))
	eN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[261])))
	eO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[262])))
	ho = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[263])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ho
	aK = Fn4860(m, b+208, b+416, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[264]))) = aK
	if aK == 0 {
		goto a
	}
	j = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = eU
	hp = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = hp
	eV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = eW
	hq = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = hq
	eX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	eY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[266])))
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[267])))
	aL = Fn4860(m, b+200, b+416, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[268]))) = aL
	if aL == 0 {
		goto a
	}
	D = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = e1
	hr = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[269])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = hr
	e2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[88])))
	e3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[270])))
	e4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[271])))
	aM = Fn4860(m, b+192, b+416, e2, e3, e4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[272]))) = aM
	if aM == 0 {
		goto a
	}
	r = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = e6
	hs = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hs
	e7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = e8
	ht = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ht
	e9 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[88])))
	fa = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[276])))
	fb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[277])))
	aN = Fn4860(m, b+184, b+416, e9, fa, fb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[278]))) = aN
	if aN == 0 {
		goto a
	}
	w = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fd
	hu = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hv
	fe = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[88])))
	ff = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[280])))
	fg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[281])))
	aO = Fn4860(m, b+176, b+416, fe, ff, fg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[282]))) = aO
	if aO == 0 {
		goto a
	}
	t = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = fk
	hw = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = hw
	fl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[88])))
	fm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[286])))
	fn = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[287])))
	aP = Fn4860(m, b+168, b+416, fl, fm, fn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[288]))) = aP
	if aP == 0 {
		goto a
	}
	x = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fq
	hx = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = hx
	fr = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[88])))
	fs = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[290])))
	ft = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[291])))
	aQ = Fn4860(m, b+160, b+416, fr, fs, ft, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[292]))) = aQ
	if aQ == 0 {
		goto a
	}
	U = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fu
	hy = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = hy
	fv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[88])))
	fw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[294])))
	fx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[295])))
	aR = Fn4860(m, b+152, b+416, fv, fw, fx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[296]))) = aR
	if aR == 0 {
		goto a
	}
	V = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fy
	hz = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = hz
	fz = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[88])))
	fA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[298])))
	fB = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[299])))
	aS = Fn4860(m, b+144, b+416, fz, fA, fB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[300]))) = aS
	if aS == 0 {
		goto a
	}
	W = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fC
	hA = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = hA
	fD = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[88])))
	fE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[302])))
	fF = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[303])))
	aT = Fn4860(m, b+136, b+416, fD, fE, fF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[304]))) = aT
	if aT == 0 {
		goto a
	}
	E = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fH
	hB = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hB
	fI = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[88])))
	fJ = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[307])))
	fK = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[308])))
	aU = Fn4860(m, b+128, b+416, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[309]))) = aU
	if aU == 0 {
		goto a
	}
	X = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fL
	hC = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = hC
	fM = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[88])))
	fN = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[311])))
	fO = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[312])))
	aV = Fn4860(m, b+120, b+416, fM, fN, fO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[313]))) = aV
	if aV == 0 {
		goto a
	}
	Y = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fP
	hD = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[314])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = hD
	fQ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[88])))
	fR = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[315])))
	fS = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[316])))
	aW = Fn4860(m, b+112, b+416, fQ, fR, fS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[317]))) = aW
	if aW == 0 {
		goto a
	}
	Z = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fT
	hE = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[318])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = hE
	fU = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[88])))
	fV = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[319])))
	fW = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[320])))
	aX = Fn4860(m, b+104, b+416, fU, fV, fW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[321]))) = aX
	if aX == 0 {
		goto a
	}
	o = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = f2
	hF = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = hF
	f3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[88])))
	f4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[327])))
	f5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[328])))
	aY = Fn4860(m, b+96, b+416, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[329]))) = aY
	if aY == 0 {
		goto a
	}
	aa = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = f6
	hG = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[330])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hG
	f7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[88])))
	f8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[331])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[332])))
	aZ = Fn4860(m, b+88, b+416, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[333]))) = aZ
	if aZ == 0 {
		goto a
	}
	F = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gb
	hH = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hH
	gc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[88])))
	gd = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[335])))
	ge = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[336])))
	a0 = Fn4860(m, b+80, b+416, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[337]))) = a0
	if a0 == 0 {
		goto a
	}
	y = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gh
	hI = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[340])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hI
	gi = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[88])))
	gj = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[341])))
	gk = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[342])))
	a1 = Fn4860(m, b+72, b+416, gi, gj, gk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[343]))) = a1
	if a1 == 0 {
		goto a
	}
	G = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gm
	hJ = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[344])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = hJ
	gn = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[88])))
	gp = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[345])))
	gq = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[346])))
	a2 = Fn4860(m, b+64, b+416, gn, gp, gq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[347]))) = a2
	if a2 == 0 {
		goto a
	}
	H = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gr
	gs = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gs
	hK = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hK
	gt = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[88])))
	gu = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[349])))
	gv = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[346])))
	a3 = Fn4860(m, b+56, b+416, gt, gu, gv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[350]))) = a3
	if a3 == 0 {
		goto a
	}
	I = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gx
	hL = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = hL
	gy = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[88])))
	gz = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[352])))
	gA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[346])))
	a4 = Fn4860(m, b+48, b+416, gy, gz, gA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[353]))) = a4
	if a4 == 0 {
		goto a
	}
	J = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gC
	hM = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = hM
	gD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[88])))
	gE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[355])))
	gF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[346])))
	a5 = Fn4860(m, b+40, b+416, gD, gE, gF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[356]))) = a5
	if a5 == 0 {
		goto a
	}
	ab = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gG
	hN = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = hN
	gH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[88])))
	gI = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[358])))
	gJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[359])))
	a6 = Fn4860(m, b+32, b+416, gH, gI, gJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[360]))) = a6
	if a6 == 0 {
		goto a
	}
	ac = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gK
	hO = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = hO
	gL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[88])))
	gM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[362])))
	gN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[363])))
	a7 = Fn4860(m, b+24, b+416, gL, gM, gN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[364]))) = a7
	if a7 == 0 {
		goto a
	}
	ad = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gO
	hP = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hP
	gP = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[88])))
	gQ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[366])))
	gR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[367])))
	a8 = Fn4860(m, b+16, b+416, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[368]))) = a8
	if a8 == 0 {
		goto a
	}
	K = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gT
	hQ = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[370])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hQ
	gU = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[88])))
	gV = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[371])))
	gW = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[367])))
	a9 = Fn4860(m, b+8, b+416, gU, gV, gW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[372]))) = a9
	if a9 == 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		ae = 0
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	ag = 0
	if bb == ag {
		be = ag
		goto c
	}
	ae = ag
b:
	m.G0 = b + 576
	return ae
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ae = be
	goto b
a:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		ae = ai
		goto b
	}
	ah = -1
	bd = bc + ah
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		ae = ah
		goto b
	}
	be = ah
	goto c
}
func Fn6449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d0, b, aU, d1, ar, as, aV, at, aW, au, d2, d3, aX, d4, aY, d5 int32
	var aZ, av, d6, ad, d7, d8, d9, ae, a0, a1, af, a2, aw, ax, a3, ea int32
	var a4, eb, a5, d, c, a6, a7, ec, a8, ed, a9, ee, E, ef, ba, bb int32
	var bc, eg, eh, ei, ag, bd, be, bf, ej, x, bg, bh, ek, el, ay, bi int32
	var em, en, eo, bj, ep, bk, eq, er, n, bl, es, O, et, eu, az, ev int32
	var ew, ex, bm, u, ey, ez, eA, eB, eC, aA, bn, bo, eD, P, bp, bq int32
	var br, aB, eE, eF, Q, bs, bt, bu, bv, eG, aC, bw, eH, eI, eJ, bx int32
	var eK, by, eL, eM, r, eN, eO, eP, eQ, bz, bA, bB, bC, bD, bE, bF int32
	var eR, eS, bG, aD, bH, bI, eT, bJ, eU, eV, bK, eW, bL, eX, bM, eY int32
	var eZ, y, bN, bO, bP, e0, e1, bQ, e2, bR, e3, e4, v, aE, bS, bT int32
	var bU, e5, bV, e6, bW, e7, e8, ah, bX, bY, f, e9, bZ, fa, b0, fb int32
	var fc, o, b1, fd, fe, e, b2, aF, b3, b4, b5, b6, ff, fg, fh, fi int32
	var b7, fj, b8, fk, b9, fl, fm, z, ca, cb, fn, fo, cc, fp, cd, fq int32
	var fr, p, ce, cf, cg, fs, ft, aG, ch, aH, ci, cj, ck, F, fu, aI int32
	var A, fv, cl, aJ, cm, aK, cn, fw, G, H, I, co, fx, cp, fy, cq int32
	var fz, fA, J, fB, fC, aL, cr, cs, ct, cu, aM, cv, cw, cx, cy, cz int32
	var cA, cB, cC, cD, cE, fD, cF, fE, cG, R, aN, cH, K, cI, L, cJ int32
	var S, ai, fF, fG, T, fH, cK, cL, aO, cM, cN, cO, fI, fJ, aj, cP int32
	var cQ, cR, cS, fK, fL, fM, fN, aP, ak, aQ, fO, cT, B, cU, cV, fP int32
	var fQ, U, cW, cX, cY, cZ, c0, c1, c2, fR, fS, fT, fU, c3, c4, c5 int32
	var c6, fV, fW, V, c7, c8, c9, da, db, fX, dc, fY, dd, fZ, f0, C int32
	var de, df, f1, f2, dg, f3, dh, f4, f5, w, di, N, aR, D, dj, dk int32
	var dl, dm, dn, f6, do, f7, dp, f8, f9, dq, dr, ds, ga, dt, gb, du int32
	var gc, gd, s, dv, ge, gf, gg, gh, dw, dx, dy, dz, dA, dB, gi, gj int32
	var W, dC, dD, dE, dF, dG, dH, dI, X, dJ, dK, g, h, i, dL, Y int32
	var Z, aa, ab, dM, dN, k, j, l, al, dO, dP, am, dQ, dR, dS, gk int32
	var aS, an, ao, aT, dT, q, t, dU, dV, ap, dW, dX, aq, dY, dZ, ac int32
	var gl int64
	_, _, _ = d9, ef, ei
	d0 = m.G0
	b = d0 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aU = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d1
	gl = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[374])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = gl
	if l3 == 0 {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ar < 0 {
		goto j
	}
	if ar == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		goto au
	default:
	}
av:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 66375
	ef = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aw
	}
	ba = E + 7248
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ba
	if l2 < 1 {
		goto ay
	}
	bb = 2
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bb
	if l2 < 1 {
		goto aA
	}
	bc = E + 24961
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	eg = m.G10
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = m.Env.PyErr_Format(m, eh, E+94797, b)
	a = m.M
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
k:
	bf = m.G1
	Fn6298(m, bf+66277, 487, bf+1266)
	a = m.M
	ac = 0
f:
	m.G0 = b + 96
	return ac
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	if x != 0 {
		goto aC
	}
	k = d
	j = 0
	l = 489
b:
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if al == 0 {
		goto l
	}
	dO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dO {
		goto l
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dP
	if dP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	am = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if am == 0 {
		goto m
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dQ {
		goto m
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dR
	if dR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	dS = m.G1
	Fn6298(m, dS+66277, l, dS+1266)
	a = m.M
	if j != 0 {
		goto aD
	}
	q = 0
	t = k
c:
	dU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dU {
		goto C
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dV
	if dV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto n
	}
	dW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dW {
		goto n
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dX
	if dX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
n:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		ac = q
		goto f
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dY {
		ac = q
		goto f
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dZ
	if dZ != 0 {
		ac = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ac = q
	goto f
aE:
	ej = m.Env.PyObject_GetAttr(m, c, a8)
	a = m.M
	x = ej
	goto B
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a7 + 1
aF:
	ec = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[375])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if a9 == 0 {
		goto aE
	}
	ee = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a8)
	a = m.M
	x = ee
	goto B
y:
	switch l2 + -1 {
	case 0:
		aw = 0
		goto D
	case 1:
		goto aG
	default:
		goto av
	}
j:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae == 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a0 {
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = a1
	if a1 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto e
z:
	au = 0
	d2 = m.G1
	d3 = Fn6398(m, l3, l1+l2<<2, b+56, au, b+72, l2, ar, d2+66375, au)
	a = m.M
	if d3 < au {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aX != 0 {
		av = aX
		goto aH
	}
	d4 = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < aY {
		goto aI
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = aY + 1
aI:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	av = aZ
aH:
	if l2 != 0 {
		d = av
		goto g
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if d6 != 0 {
		d = av
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ad + 66375
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ad + 95378
	d7 = m.G10
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_Format(m, d8, ad+94797, b+32)
	a = m.M
	goto j
A:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aW {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aW + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	goto z
au:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aV {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aV + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	goto A
D:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a3 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	if aw != 0 {
		d = aw
		goto g
	}
	ea = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < a4 {
		goto aM
	}
	eb = m.G5
	*(*int32)(unsafe.Add(a, uint32(eb))) = a4 + 1
aM:
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
	d = a5
	goto g
aG:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a2 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a2 + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	aw = af
	goto D
aw:
	ba = E + 7675
	goto ax
ay:
	bb = 1
	goto az
aA:
	bc = E + 95378
	goto aB
o:
	if 1073741823 < an {
		goto E
	}
	dT = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dT
	if dT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
E:
	q = aS
	t = aT
	goto c
aC:
	bg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ek = m.G5
	if x != ek {
		goto aO
	}
	el = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[376])))
	bi = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bi {
		q = ay
		t = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bi + 1
	em = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[376])))
	q = en
	t = d
	goto c
aO:
	eo = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[377])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if bk == 0 {
		goto aP
	}
	eq = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, c, bj)
	a = m.M
	n = eq
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	bl = 0
	if n != 0 {
		goto aR
	}
	k = d
	j = bl
	l = 492
	goto b
aP:
	er = m.Env.PyObject_GetAttr(m, c, bj)
	a = m.M
	n = er
	goto aQ
aR:
	es = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[378])))
	et = m.G5
	if O != et {
		goto aS
	}
	eu = m.G5
	if n != eu {
		goto h
	}
	P = 1
i:
	bp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	if P == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	br = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < br {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = br + 1
aU:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, eF, b+56, int32(-2147483647), aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Q
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto H
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if Q != 0 {
		goto aV
	}
	g = d
	h = aB
	i = 493
a:
	dL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dL == 0 {
		k = g
		j = h
		l = i
		goto b
	}
	Y = dL
	Z = g
	aa = h
	ab = i
I:
	dM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dM {
		k = Z
		j = aa
		l = ab
		goto b
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dN
	if dN != 0 {
		k = Z
		j = aa
		l = ab
		goto b
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	k = Z
	j = aa
	l = ab
	goto b
J:
	g = f
	h = 0
	i = 503
	goto a
K:
	g = f
	h = e
	i = 504
	goto a
L:
	if c2 != 0 {
		goto M
	}
	fR = m.G12
	if f == fR {
		goto N
	}
	fS = m.G11
	if f == fS {
		goto N
	}
	fT = m.G5
	if f != fT {
		goto aW
	}
N:
	fU = m.G12
	c4 = base.B2i32(f == fU)
aX:
	if c4 == 0 {
		goto M
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c5 + 1
aY:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c6
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	V = m.Env.PyObject_VectorcallMethod(m, fW, b+56, int32(-2147483647), c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	c7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c7 {
		goto O
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c8
	if c8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if V != 0 {
		goto aZ
	}
	k = f
	j = e
	l = 507
	goto b
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cU {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cU + 1
a0:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cV
	fP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	U = m.Env.PyObject_VectorcallMethod(m, fQ, b+56, int32(-2147483647), cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cW {
		goto Q
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cX
	if cX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if U != 0 {
		goto a1
	}
	g = d
	h = B
	i = 524
	goto a
R:
	if 0 <= cT {
		B = aL
		goto P
	}
	g = d
	h = aL
	i = 523
	goto a
a2:
	fO = m.Env.PyObject_SetAttr(m, c, cE, cD)
	a = m.M
	cT = fO
	goto R
p:
	g = d
	h = 0
	i = aQ
	goto a
a3:
	eD = m.Env.PyUnicode_Equal(m, n, O)
	a = m.M
	P = base.B2i32(eD != 0)
	goto i
h:
	bm = 492
	u = m.Env.PyObject_RichCompare(m, n, O, int32(2))
	a = m.M
	if u == 0 {
		aQ = bm
		goto p
	}
	ey = m.G12
	if u == ey {
		goto S
	}
	ez = m.G11
	if u == ez {
		goto S
	}
	eA = m.G5
	if u != eA {
		goto a4
	}
S:
	eB = m.G12
	aA = base.B2i32(u == eB)
a5:
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bn {
		goto T
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	if bo != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	if 0 <= aA {
		P = aA
		goto i
	}
	aQ = bm
	goto p
aS:
	az = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ev = m.G33
	if az == ev {
		goto h
	}
	ew = m.G34
	if az != ew {
		goto a6
	}
	if n != O {
		goto h
	}
	P = 1
	goto i
a6:
	ex = m.G20
	if az != ex {
		goto h
	}
	if n != O {
		goto a3
	}
	P = 1
	goto i
a4:
	eC = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	aA = eC
	goto a5
aT:
	eJ = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[380])))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(eK)+72))
	if by == 0 {
		goto a7
	}
	eL = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	r = eL
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	if r != 0 {
		goto a9
	}
	k = d
	j = bl
	l = 496
	goto b
aV:
	bu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bu {
		goto U
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bv
	if bv != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	eG = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[376])))
	bw = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bw {
		q = aC
		t = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bw + 1
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[376])))
	q = eI
	t = d
	goto c
a7:
	eM = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	r = eM
	goto a8
a9:
	eN = m.G12
	if r == eN {
		goto V
	}
	eO = m.G11
	if r == eO {
		goto V
	}
	eP = m.G5
	if r != eP {
		goto ba
	}
V:
	eQ = m.G12
	bB = base.B2i32(r == eQ)
bb:
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto W
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
W:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bE
	if bB == bE {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bF {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bF + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	eR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	bG = 0
	aD = m.Env.PyObject_VectorcallMethod(m, eS, b+56, int32(-2147483646), bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto X
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bI
	if bI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if aD != 0 {
		goto be
	}
	g = d
	h = bG
	i = 497
	goto a
ba:
	bz = 0
	bA = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if bz <= bA {
		bB = bA
		goto bb
	}
	g = d
	h = bz
	i = 496
	goto a
bc:
	eT = m.G5
	if d == eT {
		goto Y
	}
	bJ = 0
	eU = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[382])))
	bK = Fn6450(m, d, eV)
	a = m.M
	if bJ <= bK {
		goto bf
	}
	g = d
	h = bJ
	i = 499
	goto a
be:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	q = aD
	t = d
	goto c
Y:
	fj = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[383])))
	fk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(fk)+72))
	if b9 == 0 {
		goto bg
	}
	fl = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, c, b8)
	a = m.M
	z = fl
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	if z != 0 {
		goto bi
	}
	g = d
	h = 0
	i = 515
	goto a
bf:
	if bK == 0 {
		goto Y
	}
	eW = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[383])))
	eX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(eX)+72))
	if bM == 0 {
		goto bj
	}
	eY = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, c, bL)
	a = m.M
	y = eY
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	bN = 500
	if y != 0 {
		goto bl
	}
	k = d
	j = 0
	l = bN
	goto b
bj:
	eZ = m.Env.PyObject_GetAttr(m, c, bL)
	a = m.M
	y = eZ
	goto bk
bl:
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto Z
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	e0 = m.G5
	if y != e0 {
		goto bm
	}
	f = d
aa:
	e9 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[375])))
	fa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if b0 == 0 {
		goto bn
	}
	fb = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	o = fb
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	if o == 0 {
		goto J
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b1 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = b1 + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	e = m.Env.PyObject_VectorcallMethod(m, fe, b+56, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	b2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if b2 < 1073741824 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
q:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	if e == b6 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ff = m.G12
	if e == ff {
		goto ab
	}
	fg = m.G11
	if e == fg {
		goto ab
	}
	fh = m.G5
	if e != fh {
		goto br
	}
ab:
	fi = m.G12
	c2 = base.B2i32(e == fi)
	goto L
bm:
	e1 = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[383])))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(e2)+72))
	if bR == 0 {
		goto bs
	}
	e3 = m.T0[bR].(func(*base.Module, int32, int32) int32)(m, c, bQ)
	a = m.M
	v = e3
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	aE = 0
	if v == aE {
		k = d
		j = aE
		l = bN
		goto b
	}
	bS = Fn6451(m, d, v)
	a = m.M
	if 0 <= bS {
		goto bu
	}
	Y = v
	Z = d
	aa = aE
	ab = 500
	goto I
bs:
	e4 = m.Env.PyObject_GetAttr(m, c, bQ)
	a = m.M
	v = e4
	goto bt
bu:
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bT {
		goto ac
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bU
	if bU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if bS == 0 {
		f = d
		goto aa
	}
	e5 = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[383])))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(e6)+72))
	if bW == 0 {
		goto bv
	}
	e7 = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, c, bV)
	a = m.M
	ah = e7
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	if ah != 0 {
		goto bx
	}
	k = d
	j = 0
	l = 502
	goto b
bv:
	e8 = m.Env.PyObject_GetAttr(m, c, bV)
	a = m.M
	ah = e8
	goto bw
bx:
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		goto ad
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	if bY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	f = ah
	goto aa
bn:
	fc = m.Env.PyObject_GetAttr(m, c, bZ)
	a = m.M
	o = fc
	goto bo
bq:
	aF = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF == 0 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b4 = aF
bz:
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b5
	if b5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto q
by:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto q
	}
	b4 = b3
	goto bz
br:
	b7 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= b7 {
		c2 = b7
		goto L
	}
	goto K
bg:
	fm = m.Env.PyObject_GetAttr(m, c, b8)
	a = m.M
	z = fm
	goto bh
bi:
	ca = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ca {
		goto ae
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cb
	if cb != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	fn = m.G5
	if z != fn {
		goto bA
	}
	fo = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[375])))
	fp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(fp)+72))
	if cd == 0 {
		goto bB
	}
	fq = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, c, cc)
	a = m.M
	p = fq
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	ce = 516
	if p != 0 {
		goto bD
	}
	k = d
	j = 0
	l = ce
	goto b
bA:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(F)+92))
	aI = fu
bE:
	A = *(*int32)(unsafe.Add(a, uint32(aI)))
	if A == 0 {
		goto bF
	}
	fv = m.G5
	if A != fv {
		goto bG
	}
bF:
	cl = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if cl != 0 {
		aI = cl
		goto bE
	}
	aJ = 0
	G = aJ
	H = aJ
	I = aJ
bH:
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < co {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = co + 1
bI:
	fx = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[383])))
	fy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fy)+72))
	if cq == 0 {
		goto bJ
	}
	fz = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, c, cp)
	a = m.M
	J = fz
bK:
	if J == 0 {
		cG = c
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aL = m.Env.PyObject_VectorcallMethod(m, fC, b+56, int32(-2147483646), int32(0))
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cr {
		goto ag
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cs
	if cs != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ct {
		goto ah
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cu
	if cu != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	if aL == aM {
		cG = aM
		goto af
	}
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cv
	if H == cv {
		goto r
	}
	cw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cw {
		goto r
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cx
	if cx != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
r:
	if G == 0 {
		goto s
	}
	cy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cy {
		goto s
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cz
	if cz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	if I == 0 {
		goto t
	}
	cA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cA {
		goto t
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cB
	if cB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[382])))
	cE = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[383])))
	fD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(fD)+76))
	if cF == 0 {
		goto a2
	}
	fE = m.T0[cF].(func(*base.Module, int32, int32, int32) int32)(m, c, cE, cD)
	a = m.M
	cT = fE
	goto R
bB:
	fr = m.Env.PyObject_GetAttr(m, c, cc)
	a = m.M
	p = fr
	goto bC
bD:
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cf {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cf + 1
bL:
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cg
	fs = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	aG = m.Env.PyObject_VectorcallMethod(m, ft, b+56, int32(-2147483647), cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aG
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	if ch < 1073741824 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if aG != 0 {
		B = aG
		goto P
	}
	k = d
	j = 0
	l = ce
	goto b
bM:
	aH = ch + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH == 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cj = aH
bO:
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ck
	if ck != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto u
bN:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto u
	}
	cj = ci
	goto bO
bG:
	cm = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cm {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cm + 1
bP:
	aK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cn {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cn + 1
bQ:
	fw = m.Env.PyException_GetTraceback(m, A)
	a = m.M
	G = A
	H = aK
	I = fw
	goto bH
bJ:
	fA = m.Env.PyObject_GetAttr(m, c, cp)
	a = m.M
	J = fA
	goto bK
af:
	Fn6265(m, cG)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(F)+88))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	if R != 0 {
		goto bR
	}
	cH = 0
	S = cH
	ai = cH
v:
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[386])))
	T = Fn6279(m, fG)
	a = m.M
	if T != 0 {
		goto bS
	}
	ak = 520
w:
	Fn6297(m, F, H, G, I)
	a = m.M
	aQ = ak
	goto p
bR:
	K = *(*int32)(unsafe.Add(a, uint32(R)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	cI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cI {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = cI + 1
bT:
	L = *(*int32)(unsafe.Add(a, uint32(R)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	if L == 0 {
		S = K
		ai = 0
		goto v
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cJ {
		S = K
		ai = L
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = cJ + 1
	S = K
	ai = L
	goto v
bS:
	fH = Fn6326(m, S, T)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cK {
		goto ai
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cL
	if cL != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ai:
	Fn6311(m, F, S, R, ai)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	if fH == 0 {
		ak = 519
		goto w
	}
	cM = m.G1
	Fn6298(m, cM+66277, 519, cM+1266)
	a = m.M
	Fn6399(m, F, b+92, b+84, b+88)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cN {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cN + 1
bU:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cO
	fI = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, fJ, b+56, int32(-2147483647), cO)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cP {
		goto aj
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cQ
	if cQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aj:
	if aj == 0 {
		ak = 521
		goto w
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cR {
		goto ak
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cS
	if cS != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ak:
	fK = m.Env.PyThreadState_Get(m)
	a = m.M
	fL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fM = *(*int32)(unsafe.Add(a, uint32(b)+84))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn6311(m, fK, fL, fM, fN)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	ak = 522
	goto w
a1:
	cY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cY {
		goto al
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cZ
	if cZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(c0 <= 1073741823) {
		q = B
		t = d
		goto c
	}
	c1 = c0 + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = c1
	aS = B
	an = c1
	ao = B
	aT = d
	goto o
x:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if dJ <= 1073741823 {
		goto bV
	}
	q = e
	t = f
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	goto x
am:
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
	X = dH
	goto d
M:
	fX = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[383])))
	fY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if dd == 0 {
		goto bW
	}
	fZ = m.T0[dd].(func(*base.Module, int32, int32) int32)(m, c, dc)
	a = m.M
	C = fZ
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	if C != 0 {
		goto bY
	}
	k = f
	j = e
	l = 508
	goto b
aW:
	c3 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if c3 < 0 {
		goto K
	}
	c4 = c3
	goto aX
aZ:
	c9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if !(c9 <= 1073741823) {
		X = b + 92
		goto d
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = da
	db = b + 92
	if da == 0 {
		dH = db
		dI = V
		goto am
	}
	X = db
	goto d
bW:
	f0 = m.Env.PyObject_GetAttr(m, c, dc)
	a = m.M
	C = f0
	goto bX
bY:
	de = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < de {
		goto an
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = df
	if df != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	f1 = m.G5
	if C == f1 {
		goto x
	}
	f2 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[383])))
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(f3)+72))
	if dh == 0 {
		goto bZ
	}
	f4 = m.T0[dh].(func(*base.Module, int32, int32) int32)(m, c, dg)
	a = m.M
	w = f4
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	if w != 0 {
		goto b1
	}
	k = f
	j = e
	l = 509
	goto b
bZ:
	f5 = m.Env.PyObject_GetAttr(m, c, dg)
	a = m.M
	w = f5
	goto b0
b1:
	di = m.Env.PyObject_Size(m, e)
	a = m.M
	if di == -1 {
		Y = w
		Z = f
		aa = e
		ab = 509
		goto I
	}
	N = m.Env.PyLong_FromSsize_t(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	aR = 509
	if N == 0 {
		g = f
		h = e
		i = aR
		goto a
	}
	D = Fn6452(m, w, N, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	if D == 0 {
		g = f
		h = e
		i = aR
		goto a
	}
	dj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dj {
		goto ao
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dk
	if dk != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dl {
		goto ap
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dm
	if dm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ap:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dn
	f6 = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[383])))
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(f7)+76))
	if dp == dn {
		goto b2
	}
	f8 = m.T0[dp].(func(*base.Module, int32, int32, int32) int32)(m, c, do, D)
	a = m.M
	dq = f8
b3:
	if 0 <= dq {
		goto b4
	}
	g = f
	h = e
	i = aR
	goto a
b2:
	f9 = m.Env.PyObject_SetAttr(m, c, do, D)
	a = m.M
	dq = f9
	goto b3
b4:
	dr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dr {
		goto aq
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ds
	if ds != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aq:
	ga = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[383])))
	gb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = *(*int32)(unsafe.Add(a, uint32(gb)+72))
	if du == 0 {
		goto b5
	}
	gc = m.T0[du].(func(*base.Module, int32, int32) int32)(m, c, dt)
	a = m.M
	s = gc
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	dv = 510
	if s != 0 {
		goto b7
	}
	g = f
	h = e
	i = dv
	goto a
b5:
	gd = m.Env.PyObject_GetAttr(m, c, dt)
	a = m.M
	s = gd
	goto b6
b7:
	ge = m.G12
	if s == ge {
		goto ar
	}
	gf = m.G11
	if s == gf {
		goto ar
	}
	gg = m.G5
	if s != gg {
		goto b8
	}
ar:
	gh = m.G12
	dx = base.B2i32(s == gh)
b9:
	dy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dy {
		goto as
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dz
	if dz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if dx != 0 {
		goto x
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dA {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dA + 1
ca:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dB
	gi = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	W = m.Env.PyObject_VectorcallMethod(m, gj, b+56, int32(-2147483647), dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dC {
		goto at
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dD
	if dD != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if W != 0 {
		goto cb
	}
	g = f
	h = e
	i = 511
	goto a
b8:
	dw = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= dw {
		dx = dw
		goto b9
	}
	g = f
	h = e
	i = dv
	goto a
cb:
	dE = *(*int32)(unsafe.Add(a, uint32(W)))
	if !(dE <= 1073741823) {
		X = b + 88
		goto d
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dF
	dG = b + 88
	if dF != 0 {
		X = dG
		goto d
	}
	dH = dG
	dI = W
	goto am
bV:
	dK = dJ + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = dK
	aS = e
	an = dK
	ao = e
	aT = f
	goto o
aD:
	gk = *(*int32)(unsafe.Add(a, uint32(j)))
	aS = 0
	an = gk
	ao = j
	aT = k
	goto o
}
func Fn6533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cb, f6, b, cc, cd, g, ce, f7, bw, bx, cf, by, cg, ch, ci, f8 int32
	var cj, f9, ck, bz, bA, cl, ga, cm, cn, bB, aa, ab, gb, gc, gd, ge int32
	var co, bC, cp, bD, cq, a3, gf, gg, gh, h, cr, w, cs, gi, ct, gj int32
	var cu, gk, gl, T, cv, gm, bE, gn, aA, cw, cx, gp, gq, gr, cy, U int32
	var cz, cA, cB, cC, cD, cE, cF, gs, gt, C, gu, gv, bF, bG, cG, cH int32
	var cI, cJ, aB, cK, bH, cL, cM, aC, cN, cO, a4, cP, cQ, ac, cR, aD int32
	var gw, gx, gy, cS, cT, gz, gA, cU, cV, cW, cX, cY, cZ, e, c0, gB int32
	var bI, gC, aE, c1, c2, gD, gE, gF, c3, x, gG, gH, bJ, bK, c4, c5 int32
	var c6, c7, aF, c8, ad, c9, da, s, db, dc, dd, de, aG, gI, gJ, gK int32
	var gL, df, dg, dh, di, dj, gM, dk, a5, gN, gO, gP, dl, ae, gQ, gR int32
	var aH, af, dm, dn, bL, gS, gT, aI, do, dp, dq, a6, dr, ds, V, dt int32
	var d, du, dv, gU, bM, dw, gV, gW, a7, dx, gX, gY, dy, dz, dA, dB int32
	var dC, a8, dD, dE, dF, dG, dH, gZ, dI, bN, i, a9, dJ, j, bO, k int32
	var bP, c, bQ, W, bR, g0, g1, dK, g2, bS, dL, bT, dM, dN, bU, bV int32
	var dO, dP, g3, g4, g5, dQ, dR, dS, dT, g6, g7, ag, g8, g9, ah, ba int32
	var bb, dU, dV, dW, dX, dY, ha, hb, bc, dZ, d0, d1, d2, d3, d4, d5 int32
	var d6, f, d7, d8, d9, ea, eb, ec, ed, hc, hd, ai, bW, ee, ef, eg int32
	var he, hf, hg, hh, hi, hj, hk, hl, eh, ei, hm, aj, bd, t, ej, ek int32
	var D, hn, ho, hp, el, em, hq, hr, ak, en, eo, hs, ep, eq, er, ht int32
	var hu, es, et, X, al, eu, ev, ew, hv, ex, ey, ez, eA, eB, hw, bX int32
	var hx, aJ, eC, eD, hy, hz, hA, eE, u, eF, eG, eH, eI, hB, hC, hD int32
	var hE, Y, bY, hF, hG, bZ, b0, eJ, eK, eL, eM, eN, aK, am, eO, eP int32
	var v, eQ, eR, eS, eT, eU, eV, aL, hH, hI, hJ, hK, eW, eX, eY, eZ int32
	var e0, e1, b1, Z, hL, be, hM, hN, hO, e2, an, e3, e4, hP, hQ, aM int32
	var e5, e6, b2, hR, hS, aN, e7, e8, bf, ao, e9, fa, aO, aP, E, F int32
	var G, fb, b3, y, z, A, fc, fd, fe, ff, fg, fh, fi, fj, fk, ap int32
	var bg, bh, bi, bj, bk, bl, bm, fl, fm, aQ, aR, aS, aT, aU, aV, aW int32
	var H, I, J, K, L, B, N, O, P, Q, R, S, fn, fo, bn, fp int32
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, aq, ar, as, at, au, av int32
	var aw, ax, ay, fA, fB, fC, fD, fE, fF, b4, b5, b6, b7, b8, b9, ca int32
	var l, n, o, p, q, r, fG, az, bo, aX, aY, aZ, bp, bq, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, fQ, br, fR, fS, bs, fT, fU, fV, fW int32
	var a0, bt, hT, hU, hV, bu, fX, fY, bv, fZ, f0, f1, f2, f3, a1, a2 int32
	var hW, hX, hY, f4, f5 int64
	var hZ float64
	_, _ = gh, hV
	cb = 0
	f6 = m.G0
	b = f6 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	cc = 2
	if cc < l2 {
		goto aH
	}
	cd = cc
aI:
	g = m.Env.PyTuple_FromArray(m, l1+8, cd+-2)
	a = m.M
	if g == 0 {
		a1 = b
		a2 = cb
		goto h
	}
	ce = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f7
	hW = *(*int64)(unsafe.Add(a, uint32(ce)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = hW
	if l3 == 0 {
		goto E
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bw < 0 {
		goto F
	}
	if bw == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto aJ
	case 1:
		goto aK
	default:
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cf {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cf + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
aK:
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	cg = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < cg {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = cg + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
aJ:
	ch = 2
	if l2 < ch {
		goto aN
	}
	ci = ch
aO:
	f8 = m.G1
	cj = 0
	f9 = Fn6398(m, l3, l1+l2<<2, b+56, 0, b+72, ci, bw, f8+38868, cj)
	a = m.M
	if f9 < cj {
		goto F
	}
	if 1 < l2 {
		goto i
	}
	ck = (2 - l2) & 3
	if ck == 0 {
		bB = l2
		goto aP
	}
	bz = b + 72 + l2<<2
	bA = l2
	cl = ck
aQ:
	ga = *(*int32)(unsafe.Add(a, uint32(bz)))
	if ga == 0 {
		a0 = bA
		goto j
	}
	cm = bA + 1
	cn = cl + -1
	if cn != 0 {
		bz = bz + 4
		bA = cm
		cl = cn
		goto aQ
	}
	bB = cm
aP:
	if uint32(l2+1) < 3 {
		goto i
	}
	aa = b + 72 + bB<<2
	ab = bB
aR:
	gb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if gb == 0 {
		a0 = ab
		goto j
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	if gc != 0 {
		goto aS
	}
	a0 = ab + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bt + 38868
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bt + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bt + 24961
	hT = m.G10
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_Format(m, hU, bt+94797, b+32)
	a = m.M
F:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bu == 0 {
		goto k
	}
	fX = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fX {
		goto k
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fY
	if fY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
k:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bv == 0 {
		goto o
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fZ {
		goto o
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f0
	if f0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
o:
	f1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= f1 {
		goto G
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f2
	if f2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	f3 = m.G1
	Fn6298(m, f3+38841, 1354, f3+1266)
	a = m.M
	a1 = b
	a2 = cb
h:
	m.G0 = a1 + 80
	return a2
aH:
	cd = l2
	goto aI
aT:
	a0 = ab + 2
	goto j
aU:
	a0 = ab + 3
	goto j
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cr {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cr + 1
aV:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cs {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cs + 1
aW:
	gi = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[389])))
	gj = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(gj)+72))
	if cu == 0 {
		goto aX
	}
	gk = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, w, ct)
	a = m.M
	T = gk
aY:
	if T != 0 {
		goto aZ
	}
	y = 0
	z = h
	A = 1359
b:
	fc = 0
	fd = y
	fe = z
	ff = A
a0:
	l = fc
	n = 0
	o = fd
	p = fe
	q = ff
	r = g
a:
	fG = m.G1
	Fn6298(m, fG+38841, q, fG+1266)
	a = m.M
	az = b
	bo = 0
	aX = l
	aY = n
	aZ = o
	bp = p
	bq = r
a1:
	fH = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fH {
		goto H
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fI
	if fI != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
H:
	if aY == 0 {
		goto p
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fJ {
		goto p
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fK
	if fK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
p:
	if aX == 0 {
		goto q
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fL {
		goto q
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fM
	if fM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
q:
	if aZ == 0 {
		goto r
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fN {
		goto r
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fO
	if fO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
r:
	fP = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fP {
		goto I
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fQ
	if fQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
I:
	br = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if br == 0 {
		goto s
	}
	fR = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fR {
		goto s
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fS
	if fS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
s:
	bs = *(*int32)(unsafe.Add(a, uint32(az)+76))
	if bs == 0 {
		goto t
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fT {
		goto t
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fU
	if fU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
t:
	fV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= fV {
		a1 = az
		a2 = bo
		goto h
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fW
	if fW != 0 {
		a1 = az
		a2 = bo
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	a1 = az
	a2 = bo
	goto h
E:
	if l2 < 2 {
		goto a2
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cp {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cp + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cq {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cq + 1
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	goto i
aN:
	ci = l2
	goto aO
aS:
	gd = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	if gd == 0 {
		goto aT
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aa+12)))
	if ge == 0 {
		goto aU
	}
	co = ab + 4
	if co != 2 {
		aa = aa + 16
		ab = co
		goto aR
	}
	goto i
a2:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a3 + 38868
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3 + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3 + 24961
	gf = m.G10
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_Format(m, gg, a3+94797, b)
	a = m.M
	goto k
aX:
	gl = m.Env.PyObject_GetAttr(m, w, ct)
	a = m.M
	T = gl
	goto aY
u:
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	l = b4
	n = b5
	o = b6
	p = b7
	q = b8
	r = ca
	goto a
v:
	if aw == 0 {
		goto w
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fA {
		goto w
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fB
	if fB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
w:
	if aq == 0 {
		goto x
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fC {
		goto x
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fD
	if fD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
x:
	if ax == 0 {
		l = ar
		n = as
		o = at
		p = au
		q = av
		r = ay
		goto a
	}
	fE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fE {
		l = ar
		n = as
		o = at
		p = au
		q = av
		r = ay
		goto a
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fF
	if fF != 0 {
		l = ar
		n = as
		o = at
		p = au
		q = av
		r = ay
		goto a
	}
	b4 = ar
	b5 = as
	b6 = at
	b7 = au
	b8 = av
	b9 = ax
	ca = ay
	goto u
J:
	fy = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fy {
		goto K
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fz
	if fz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
K:
	aq = fp
	ar = fr
	as = fq
	at = fw
	au = fs
	av = ft
	aw = fu
	ax = fx
	ay = fv
	goto v
c:
	fn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fn {
		goto L
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fo
	if fo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	if I == 0 {
		aq = J
		ar = L
		as = K
		at = R
		au = N
		av = O
		aw = P
		ax = S
		ay = Q
		goto v
	}
	bn = I
	fp = J
	fq = K
	fr = L
	fs = N
	ft = O
	fu = P
	fv = Q
	fw = R
	fx = S
	goto J
l:
	H = 0
	if aR == H {
		aq = H
		ar = aQ
		as = aS
		at = H
		au = aT
		av = aU
		aw = aV
		ax = H
		ay = aW
		goto v
	}
	I = H
	J = H
	K = aS
	L = aQ
	B = aR
	N = aT
	O = aU
	P = aV
	Q = aW
	R = H
	S = H
	goto c
m:
	fl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fl {
		goto M
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fm
	if fm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
M:
	aQ = bh
	aR = bi
	aS = bg
	aT = bj
	aU = bk
	aV = bl
	aW = bm
	goto l
N:
	fk = 0
	ap = T
	bg = fk
	bh = fk
	bi = fh
	bj = h
	bk = fi
	bl = fj
	bm = g
	goto m
O:
	fg = 0
	fh = fg
	fi = 1359
	fj = fg
	goto N
aZ:
	cv = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[390])))
	bE = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[391])))
	gn = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, gm, bE, gn)
	a = m.M
	if aA == 0 {
		goto a5
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cw {
		U = aA
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = cw + 1
	U = aA
P:
	cz = 0
	cA = Fn6434(m, T, U)
	a = m.M
	if cz <= cA {
		goto a6
	}
	fh = U
	fi = 1359
	fj = cz
	goto N
a5:
	cx = m.Env.PyErr_Occurred(m)
	a = m.M
	if cx == 0 {
		goto a7
	}
	gp = m.G15
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = m.Env.PyErr_GivenExceptionMatches(m, cx, gq)
	a = m.M
	if gr == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a7:
	cy = Fn6301(m, bE)
	a = m.M
	if cy == 0 {
		goto O
	}
	U = cy
	goto P
a6:
	cB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cB {
		goto Q
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cC
	if cC != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	cD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cD {
		goto R
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cE
	if cE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
R:
	if cA == 0 {
		goto a8
	}
	cF = 1360
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[392])))
	C = Fn6279(m, gt)
	a = m.M
	if C == 0 {
		goto S
	}
	gu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gv = m.G21
	if gu == gv {
		goto a9
	}
	aB = C
	cK = b + 60
	bH = 0
	cL = -2147483648
ba:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bH
	aC = Fn6282(m, aB, cK, cL, cM)
	a = m.M
	Fn6265(m, bH)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cN {
		goto T
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cO
	if cO != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
T:
	if aC == 0 {
		goto S
	}
	a4 = 0
	Fn6335(m, aC, a4, a4, a4)
	a = m.M
	cP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cP {
		y = a4
		z = h
		A = cF
		goto b
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = cQ
	ac = 0
	cR = 1360
	if cQ != 0 {
		l = ac
		n = ac
		o = ac
		p = h
		q = cR
		r = g
		goto a
	}
	b4 = ac
	b5 = ac
	b6 = ac
	b7 = h
	b8 = cR
	b9 = aC
	ca = g
	goto u
S:
	y = 0
	z = h
	A = cF
	goto b
a8:
	aD = 0
	gw = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[393])))
	gy = m.Env.PyObject_HasAttrWithError(m, h, gx)
	a = m.M
	switch gy + 1 {
	case 0:
		l = aD
		n = aD
		o = aD
		p = h
		q = 1362
		r = g
		goto a
	case 1:
		e = h
		goto U
	default:
	}
	cS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cS {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cS + 1
bb:
	cT = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	cU = 0
	cV = m.Env.PyObject_VectorcallMethod(m, gA, b+56, int32(-2147483646), cU)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cW {
		goto V
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cX
	if cX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	if cV != 0 {
		goto bc
	}
	fc = cU
	fd = 0
	fe = h
	ff = 1363
	goto a0
a9:
	bF = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < cG {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = cG + 1
bd:
	cH = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cH {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cH + 1
be:
	cI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cI {
		goto W
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cJ
	if cJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	aB = bF
	cK = b + 56
	bH = bG
	cL = 1
	goto ba
U:
	c0 = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[390])))
	bI = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[395])))
	gC = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	aE = m.Env.X_PyDict_GetItem_KnownHash(m, gB, bI, gC)
	a = m.M
	if aE == 0 {
		goto bf
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c1 {
		x = aE
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = c1 + 1
	x = aE
X:
	gG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gH = m.G21
	if gG == gH {
		goto bg
	}
	aF = x
	c8 = b + 60
	ad = 0
	c9 = -2147483647
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	da = 0
	s = Fn6282(m, aF, c8, c9, da)
	a = m.M
	if ad == da {
		goto y
	}
	db = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < db {
		goto y
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dc
	if dc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	dd = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dd {
		goto Y
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = de
	if de != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Y:
	aG = 0
	if s == aG {
		b3 = aG
		goto z
	}
	gI = m.G12
	if s == gI {
		goto Z
	}
	gJ = m.G11
	if s == gJ {
		goto Z
	}
	gK = m.G5
	if s != gK {
		goto bi
	}
Z:
	gL = m.G12
	dh = base.B2i32(s == gL)
bj:
	di = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < di {
		goto aa
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dj
	if dj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	if dh != 0 {
		goto bk
	}
	gM = m.G1
	dk = 1366
	a5 = m.Env.PyObject_Repr(m, e)
	a = m.M
	if a5 == 0 {
		y = aG
		z = e
		A = dk
		goto b
	}
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[396])))
	gO = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	gP = m.G20
	if gO == gP {
		ae = a5
		goto bl
	}
	dl = Fn6400(m, a5, gN)
	a = m.M
	if dl == 0 {
		y = aG
		z = e
		A = dk
		goto b
	}
	ae = dl
bl:
	gQ = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[397])))
	aH = m.Env.PyUnicode_Concat(m, gR, ae)
	a = m.M
	if aH != 0 {
		goto bm
	}
	af = 0
	bn = ae
	fp = af
	fq = af
	fr = af
	fs = e
	ft = 1366
	fu = af
	fv = g
	fw = af
	fx = af
	goto J
bc:
	cY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cY {
		goto ab
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cZ
	if cZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	e = cV
	goto U
z:
	y = b3
	z = e
	A = 1365
	goto b
bf:
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto bn
	}
	gD = m.G15
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = m.Env.PyErr_GivenExceptionMatches(m, c2, gE)
	a = m.M
	if gF == 0 {
		b3 = aD
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	c3 = Fn6301(m, bI)
	a = m.M
	if c3 == 0 {
		b3 = aD
		goto z
	}
	x = c3
	goto X
bg:
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < c4 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = c4 + 1
bo:
	c5 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < c5 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c5 + 1
bp:
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < c6 {
		goto ac
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = c7
	if c7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ac:
	aF = bJ
	c8 = b + 56
	ad = bK
	c9 = 2
	goto bh
A:
	dJ = 0
	bO = dJ
	bP = dJ
	bQ = a7
	bR = bN
	j = bO
	k = bP
	c = bQ
	W = bR
bq:
	if a9 != 0 {
		goto br
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g1 = m.G30
	dK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if g0 != g1 {
		goto bs
	}
	if dK <= W {
		goto n
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(g2+W<<2)))
	dL = *(*int32)(unsafe.Add(a, uint32(bS)))
	if dL < 1073741824 {
		dN = dL
		bU = bS
		goto ad
	}
	bV = bS
ae:
	f = bV
	d7 = W + 1
bt:
	if k == 0 {
		goto B
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < d8 {
		goto B
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = d9
	if d9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ea {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ea + 1
bu:
	if j == 0 {
		goto C
	}
	eb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eb {
		goto C
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ec
	if ec != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hc = m.G34
	hd = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[398])))
	if ed != hc {
		goto bv
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bW&1 == 0 {
		goto bw
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ee {
		t = ai
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ee + 1
	t = ai
af:
	ej = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ej {
		goto ag
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ek
	if ek != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	D = 0
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[393])))
	hp = m.Env.PyObject_HasAttrWithError(m, f, ho)
	a = m.M
	switch hp + 1 {
	case 0:
		I = D
		J = D
		K = c
		L = f
		B = t
		N = e
		O = 1370
		P = i
		Q = d
		R = D
		S = D
		goto c
	case 1:
		goto bx
	default:
	}
	el = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < el {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = el + 1
by:
	em = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[393])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	ak = m.Env.PyObject_VectorcallMethod(m, hr, b+56, int32(-2147483646), int32(0))
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < en {
		goto ah
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eo
	if eo != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ah:
	if ak != 0 {
		goto bz
	}
	E = 0
	F = 1371
	G = D
d:
	fb = 0
	I = fb
	J = E
	K = c
	L = f
	B = t
	N = e
	O = F
	P = i
	Q = d
	R = fb
	S = G
	goto c
bA:
	gZ = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(gZ)+112))
	if dI != 0 {
		bN = -1
		i = a8
		a9 = dI
		goto A
	}
	aQ = 0
	aR = a7
	aS = dC
	aT = e
	aU = dB
	aV = a8
	aW = d
	goto l
ai:
	dH = 0
	aQ = dH
	aR = dD
	aS = dE
	aT = e
	aU = dF
	aV = dH
	aW = dG
	goto l
bi:
	df = 0
	dg = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if df <= dg {
		dh = dg
		goto bj
	}
	dD = s
	dE = df
	dF = 1365
	dG = g
	goto ai
bk:
	d = m.Env.PySequence_List(m, g)
	a = m.M
	if d != 0 {
		goto bB
	}
	y = aG
	z = e
	A = 1368
	goto b
bm:
	dm = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dm {
		goto aj
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dn
	if dn != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aj:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	gS = m.G24
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	aI = Fn6282(m, gT, b+60, -2147483647, bL)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < do {
		goto ak
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dp
	if dp != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ak:
	dq = 1366
	if aI == 0 {
		y = bL
		z = e
		A = dq
		goto b
	}
	a6 = 0
	Fn6335(m, aI, a6, a6, a6)
	a = m.M
	dr = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dr {
		y = a6
		z = e
		A = dq
		goto b
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ds
	V = 0
	dt = 1366
	if ds == V {
		b4 = V
		b5 = V
		b6 = V
		b7 = e
		b8 = dt
		b9 = aI
		ca = g
		goto u
	}
	l = V
	n = V
	o = V
	p = e
	q = dt
	r = g
	goto a
bB:
	du = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < du {
		goto al
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dv
	if dv != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	gU = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[382])))
	dw = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < dw {
		a7 = bM
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = dw + 1
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[382])))
	a7 = gW
bC:
	dx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gX = m.G30
	if dx == gX {
		goto bD
	}
	gY = m.G31
	if dx != gY {
		goto bE
	}
bD:
	dy = 0
	dz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dz {
		bN = dy
		i = d
		a9 = dy
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dz + 1
	dA = 0
	bN = dA
	i = d
	a9 = dA
	goto A
bE:
	dB = 1369
	dC = 0
	a8 = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if a8 != 0 {
		goto bA
	}
	dD = a7
	dE = dC
	dF = dB
	dG = d
	goto ai
am:
	E = 0
	F = 1375
	G = D
	goto d
f:
	E = aO
	F = aP
	G = 0
	goto d
bF:
	b1 = 1376
	Z = Fn6536(m, d, c)
	a = m.M
	if Z == 0 {
		aO = aL
		aP = b1
		goto f
	}
	hL = m.G1
	be = m.Env.PyObject_Repr(m, Z)
	a = m.M
	if be == 0 {
		E = aL
		F = b1
		G = Z
		goto d
	}
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[396])))
	hN = *(*int32)(unsafe.Add(a, uint32(be)+4))
	hO = m.G20
	if hN == hO {
		an = be
		goto bG
	}
	e2 = Fn6400(m, be, hM)
	a = m.M
	if e2 == 0 {
		E = aL
		F = b1
		G = Z
		goto d
	}
	an = e2
bG:
	e3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < e3 {
		goto an
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e4
	if e4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
an:
	hP = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[400])))
	aM = m.Env.PyUnicode_Concat(m, hQ, an)
	a = m.M
	if aM != 0 {
		goto bH
	}
	ap = an
	bg = c
	bh = f
	bi = t
	bj = e
	bk = 1376
	bl = i
	bm = d
	goto m
n:
	dQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dQ {
		goto ao
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dR
	if dR != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ao:
	dS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dS {
		goto ap
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dT
	if dT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ap:
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[401])))
	ag = m.Env.PyBytes_Join(m, g7, d)
	a = m.M
	if ag != 0 {
		goto bI
	}
	l = k
	n = j
	o = 0
	p = e
	q = 1378
	r = d
	goto a
br:
	dO = m.T0[a9].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if dO != 0 {
		f = dO
		d7 = W
		goto bt
	}
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto n
	}
	g3 = m.G25
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = Fn6326(m, dP, g4)
	a = m.M
	if g5 != 0 {
		goto bJ
	}
	aQ = k
	aR = c
	aS = j
	aT = e
	aU = 1369
	aV = i
	aW = d
	goto l
ad:
	*(*int32)(unsafe.Add(a, uint32(bU))) = dN + 1
	bV = bU
	goto ae
bs:
	if dK <= W {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i+16+W<<2)))
	dM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dM {
		bV = bT
		goto ae
	}
	dN = dM
	bU = bT
	goto ad
bJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
bI:
	g8 = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[402])))
	ah = m.Env.PyNumber_Add(m, e, g9)
	a = m.M
	if ah == 0 {
		l = k
		n = j
		o = ag
		p = e
		q = 1379
		r = d
		goto a
	}
	ba = m.Env.PyNumber_Add(m, ah, ag)
	a = m.M
	if ba == 0 {
		bb = 0
		I = bb
		J = bb
		K = j
		L = k
		B = ah
		N = e
		O = 1379
		P = bb
		Q = d
		R = ag
		S = bb
		goto c
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dU {
		goto aq
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dV
	if dV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aq:
	dW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dW {
		goto ar
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dX
	if dX != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	dY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dY {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = dY + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ba
	ha = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	bc = m.Env.PyObject_VectorcallMethod(m, hb, b+56, int32(-2147483646), int32(0))
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dZ {
		goto as
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d0
	if d0 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
as:
	if bc == 0 {
		l = k
		n = j
		o = ag
		p = ba
		q = 1380
		r = d
		goto a
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < d1 {
		goto at
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = d2
	if d2 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
at:
	d3 = m.G5
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < d4 {
		d6 = d3
		goto bL
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = d4 + 1
	d6 = d5
bL:
	az = b
	bo = d6
	aX = k
	aY = j
	aZ = ag
	bp = ba
	bq = d
	goto a1
g:
	if aj != 0 {
		t = aj
		goto af
	}
	bd = 0
	I = bd
	J = bd
	K = c
	L = f
	B = c
	N = e
	O = 1369
	P = i
	Q = d
	R = bd
	S = bd
	goto c
bM:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ef != 0 {
		goto bN
	}
	ei = eh
bO:
	hm = m.Env.PyLong_FromLong(m, ei+1)
	a = m.M
	aj = hm
	goto g
bv:
	hj = m.G33
	if ed != hj {
		goto bP
	}
	hZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	hk = m.Env.PyFloat_FromDouble(m, base.F64_add(hZ, float64(1)))
	a = m.M
	aj = hk
	goto g
bw:
	ef = bW & 2
	eg = int32(uint32(bW) >> 3)
	if eg == 1 {
		goto bM
	}
	if eg != 2 {
		goto bQ
	}
	hX = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	hY = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	f4 = hX<<30 | hY
	if ef != 0 {
		goto bR
	}
	f5 = f4
bS:
	he = m.Env.PyLong_FromLongLong(m, f5+1)
	a = m.M
	aj = he
	goto g
bQ:
	hf = m.G34
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+48))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	aj = hi
	goto g
bR:
	f5 = 0 - f4
	goto bS
bP:
	hl = m.Env.PyNumber_Add(m, c, ai)
	a = m.M
	aj = hl
	goto g
bN:
	ei = 0 - eh
	goto bO
e:
	eB = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[390])))
	bX = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[404])))
	hx = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, hw, bX, hx)
	a = m.M
	if aJ == 0 {
		goto bT
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eC {
		u = aJ
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eC + 1
	u = aJ
au:
	eF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+52))
	eH = *(*int32)(unsafe.Add(a, uint32(eF)+56))
	if eH == 0 {
		goto av
	}
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	if eI == 0 {
		goto av
	}
	hB = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	Y = hB
aw:
	bY = 1375
	if Y == 0 {
		E = u
		F = bY
		G = D
		goto d
	}
	hF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hG = m.G21
	if hF == hG {
		goto bU
	}
	eN = -2147483647
	aK = u
	am = 0
	eO = b + 60
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	eP = 0
	v = Fn6282(m, aK, eO, eN, eP)
	a = m.M
	if am == eP {
		goto D
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eQ {
		goto D
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eR
	if eR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
D:
	eS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eS {
		goto ax
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eT
	if eT != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ax:
	eU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eU {
		goto ay
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eV
	if eV != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ay:
	aL = 0
	if v == aL {
		aO = aL
		aP = bY
		goto f
	}
	hH = m.G12
	if v == hH {
		goto az
	}
	hI = m.G11
	if v == hI {
		goto az
	}
	hJ = m.G5
	if v != hJ {
		goto bW
	}
az:
	hK = m.G12
	eZ = base.B2i32(v == hK)
bX:
	e0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e0 {
		goto aA
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e1
	if e1 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aA:
	if eZ == 0 {
		bO = c
		bP = f
		bQ = t
		bR = d7
		j = bO
		k = bP
		c = bQ
		W = bR
		goto bq
	}
	goto bF
aB:
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	goto e
bx:
	er = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(er)+87)))
	if ht&1 == 0 {
		goto e
	}
	hu = m.G20
	if er != hu {
		goto bY
	}
	es = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < es {
		X = f
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = es + 1
	X = f
aC:
	al = m.Env.PyUnicode_AsASCIIString(m, X)
	a = m.M
	if al != 0 {
		goto bZ
	}
	ap = X
	bg = c
	bh = f
	bi = t
	bj = e
	bk = 1373
	bl = i
	bm = d
	goto m
bz:
	hs = m.Env.PyObject_SetItem(m, d, c, ak)
	a = m.M
	if !(0 <= hs) {
		ap = ak
		bg = c
		bh = f
		bi = t
		bj = e
		bk = 1371
		bl = i
		bm = d
		goto m
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ep {
		goto e
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eq
	if eq == 0 {
		eA = ak
		goto aB
	}
	goto e
bY:
	et = m.Env.PyObject_Str(m, f)
	a = m.M
	if et != 0 {
		X = et
		goto aC
	}
	E = 0
	F = 1373
	G = D
	goto d
bZ:
	eu = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eu {
		goto aD
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ev
	if ev != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aD:
	ew = 0
	hv = m.Env.PyObject_SetItem(m, d, c, al)
	a = m.M
	if !(ew <= hv) {
		ex = 0
		I = al
		J = ew
		K = c
		L = f
		B = t
		N = e
		O = 1373
		P = i
		Q = d
		R = ex
		S = ex
		goto c
	}
	ey = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ey {
		goto e
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ez
	if ez != 0 {
		goto e
	}
	eA = al
	goto aB
bT:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto b0
	}
	hy = m.G15
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hA = m.Env.PyErr_GivenExceptionMatches(m, eD, hz)
	a = m.M
	if hA == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	eE = Fn6301(m, bX)
	a = m.M
	if eE == 0 {
		goto am
	}
	u = eE
	goto au
av:
	if eG == 0 {
		goto b1
	}
	hC = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	if hC != 0 {
		hD = Fn6534(m, d, c)
		a = m.M
		Y = hD
		goto aw
	}
b1:
	hE = Fn6535(m, d, c)
	a = m.M
	Y = hE
	goto aw
bU:
	bZ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	eJ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < eJ {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = eJ + 1
b2:
	eK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eK {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eK + 1
b3:
	eL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eL {
		goto aE
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eM
	if eM != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aE:
	eN = 2
	aK = bZ
	am = b0
	eO = b + 56
	goto bV
bW:
	eW = 0
	eX = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if eW <= eX {
		eZ = eX
		goto bX
	}
	eY = 0
	I = v
	J = eY
	K = c
	L = f
	B = t
	N = e
	O = bY
	P = i
	Q = d
	R = eY
	S = eW
	goto c
bH:
	e5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e5 {
		goto aF
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e6
	if e6 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aF:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	hR = m.G24
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	aN = Fn6282(m, hS, b+60, -2147483647, b2)
	a = m.M
	e7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e7 {
		goto aG
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = e8
	if e8 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aG:
	bf = 1376
	if aN == 0 {
		aO = b2
		aP = bf
		goto f
	}
	ao = 0
	Fn6335(m, aN, ao, ao, ao)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e9 {
		aO = ao
		aP = bf
		goto f
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fa
	if fa != 0 {
		aO = ao
		aP = bf
		goto f
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	E = ao
	F = bf
	G = 0
	goto d
}
func Fn7251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bn, b, ab, v, ac, K, ad, L, ae, N, af, O, bo, bp, P int32
	var ag, Q, ah, R, ai, w, bq, br, bs, S, bt, bu, aj, ak, T, U int32
	var bv, V, W, j, k, bw, bx, by, bz, al, am, x, X, bA, c, an int32
	var bB, ao, ap, n, bC, bD, aq, ar, as, at, au, d, av, y, bE, bF int32
	var e, aw, ax, ay, z, az, bG, aA, aB, g, bH, bI, aC, aD, aE, aF int32
	var f, aG, aH, bJ, o, bK, bL, bM, bN, bO, p, aI, aJ, aK, aL, bP int32
	var bQ, q, aM, aN, aO, aP, aQ, A, aR, aS, Y, Z, aT, aU, aV, aW int32
	var r, aX, l, aY, aZ, a0, a1, a2, a3, a4, a5, a6, h, i, a7, s int32
	var B, a8, a9, C, ba, bb, D, bc, bd, E, be, bf, t, F, bR, bS int32
	var bT, G, bg, bh, H, bi, bj, I, bk, bl, bm, u int32
	var bU, bV, J int64
	_, _, _, _ = bs, bC, bH, bT
	aa = 0
	bn = m.G0
	b = bn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ab = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	if l3 == aa {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto n
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 33807
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 24961
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, w+94797, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bm = m.G1
	Fn7008(m, bm+33776, 361, bm+4278)
	a = m.M
	u = 0
e:
	m.G0 = b + 96
	return u
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bg {
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bh
	if bh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 33807
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 24961
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, F+94797, b+32)
	a = m.M
	goto c
F:
	t = k + 2
	goto b
G:
	t = k + 3
	goto b
H:
	t = l2 + U
	goto b
f:
	am = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[407])))
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[408])))
	if an < 1 {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if bB != 12 {
		goto q
	}
	ao = m.G1
	ap = an + -1
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[408]))) = ap
	n = *(*int32)(unsafe.Add(a, uint32(ao+889188+ap<<2)+3616))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	bC = m.Env.PyObject_Init(m, n, x)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	d = n
I:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = X
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
J:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	if y == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 2
r:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, bF, b+64, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if e == 0 {
		goto g
	}
	ay = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[410])))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[411])))
	if az < 1 {
		goto t
	}
	bG = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bG != 32 {
		goto t
	}
	aA = m.G1
	aB = az + -1
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[411]))) = aB
	g = *(*int32)(unsafe.Add(a, uint32(aA+889188+aB<<2)+3652))
	J = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(g))) = J
	bH = m.Env.PyObject_Init(m, g, z)
	a = m.M
	m.Env.PyObject_GC_Track(m, g)
	a = m.M
	f = g
K:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
L:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aH + 1
M:
	bJ = m.G2
	o = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[412])))
	bL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[413])))
	bM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[414])))
	bN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[415])))
	bO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[416])))
	p = Fn7207(m, bK, bJ+3797, bL, f, bM, bN, bO)
	a = m.M
	if p == 0 {
		q = f
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G21
	if bP == bQ {
		goto N
	}
	r = c
	aX = b + 68
	l = 0
	aY = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	aZ = 0
	a0 = Fn7000(m, r, aX, aY, aZ)
	a = m.M
	if l == aZ {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	if a4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if a0 != 0 {
		s = a0
		B = d
		goto P
	}
	h = 363
	i = d
a:
	a7 = m.G1
	Fn7008(m, a7+33776, h, a7+4278)
	a = m.M
	s = 0
	B = i
P:
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
y:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto m
	}
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto m
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		u = s
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		u = s
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		u = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	u = s
	goto e
z:
	aj = 3
	ak = l2 & aj
	if ak == aj {
		W = l2
		goto Q
	}
	T = b + 80 + l2<<2
	U = 0
R:
	bv = *(*int32)(unsafe.Add(a, uint32(T)))
	if bv == 0 {
		goto H
	}
	V = U + 1
	if ak^V != 3 {
		T = T + 4
		U = V
		goto R
	}
	W = l2 + V
Q:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + W<<2
	k = W
S:
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	if bw == 0 {
		t = k
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bx != 0 {
		goto T
	}
	t = k + 1
	goto b
C:
	S = 0
	bt = m.G1
	bu = Fn7196(m, l3, ac, b+64, S, b+80, l2, v, bt+33807, S)
	a = m.M
	if bu < S {
		goto c
	}
	goto z
n:
	if l2 != 3 {
		goto E
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	goto f
o:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = 0
	bo = m.G1
	bp = Fn7196(m, l3, ac, b+64, O, b+80, l2, v, bo+33807, O)
	a = m.M
	if bp < O {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto z
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto o
D:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto p
T:
	by = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if by == 0 {
		goto F
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bz == 0 {
		goto G
	}
	al = k + 4
	if al != 3 {
		j = j + 16
		k = al
		goto S
	}
	goto f
q:
	bD = *(*int32)(unsafe.Add(a, uint32(x)+152))
	aq = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, x, 0)
	a = m.M
	if aq != 0 {
		d = aq
		goto I
	}
	ar = 361
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		h = ar
		i = as
		goto a
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	h = ar
	i = au
	goto a
N:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aT {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aT + 1
aa:
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aU {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU + 1
ab:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	r = Y
	aX = b + 64
	l = Z
	aY = 2
	goto O
g:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	A = 363
	if e == 0 {
		h = A
		i = d
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		h = A
		i = d
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		h = A
		i = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = A
	i = d
	goto a
j:
	aM = m.G1
	Fn7008(m, aM+30109, 363, aM+4278)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto g
t:
	bI = *(*int32)(unsafe.Add(a, uint32(z)+152))
	aC = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, z, 0)
	a = m.M
	if aC != 0 {
		f = aC
		goto K
	}
	aD = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		q = aD
		goto j
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	q = aF
	goto j
}
func Fn8403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dX, b, bm, dY, ah, bn, aI, bo, aJ, bp, dZ, d0, aK, bq, aL, br int32
	var ai, d1, d2, d3, d4, d5, bs, aM, aN, bt, d6, bu, bv, aO, D, E int32
	var d7, d8, d9, ea, bw, h, i, bx, P, eb, aP, B, ec, by, aQ, bz int32
	var aR, bA, ed, aS, F, G, ee, bB, ef, bC, eg, eh, s, aT, aU, ei int32
	var bD, ej, bE, ek, el, C, bF, bG, bH, bI, bJ, bK, bL, aV, em, bM int32
	var en, eo, ep, eq, er, es, et, eu, ev, ew, ex, aj, ey, bN, ez, bO int32
	var eA, eB, f, Q, R, eC, bP, eD, bQ, eE, eF, d, S, eG, bR, eH int32
	var eI, eJ, aW, eK, eL, eM, bS, eN, eO, eP, eQ, bT, eR, T, aX, eS int32
	var bU, aY, bV, bW, bX, bY, U, eT, bZ, aZ, a0, a1, eU, eV, a2, b0 int32
	var eW, a3, eX, eY, eZ, b1, e0, e1, e2, e3, e4, e5, b2, e6, e7, e8 int32
	var b3, e9, ak, a4, al, fa, fb, fc, a5, b4, fd, am, fe, b5, ff, fg int32
	var fh, fi, fj, b6, fk, fl, fm, fn, fo, fp, b7, fq, fr, b8, V, fs int32
	var b9, ca, ft, fu, w, cb, c, cc, cd, ce, cf, fv, fw, fx, fy, cg int32
	var ch, ci, an, cj, fz, ck, fA, cl, fB, fC, g, cm, fD, cn, co, fE int32
	var cp, fF, cq, fG, fH, e, a6, cr, W, fI, cs, fJ, fK, fL, a7, fM int32
	var fN, fO, ct, fP, fQ, fR, fS, cu, fT, X, a8, cv, a9, cw, fU, cx int32
	var cy, cz, Y, fV, cA, ba, bb, bc, fW, fX, bd, cB, fY, be, fZ, f0 int32
	var f1, cC, f2, f3, f4, f5, f6, f7, f8, cD, f9, cE, ga, gb, cF, gc int32
	var gd, cG, ge, gf, gg, gh, gi, gj, cH, gk, gl, gm, gn, gp, gq, bf int32
	var Z, gr, cI, cJ, gs, gt, x, cK, j, ao, cL, cM, cN, cO, cP, gu int32
	var aa, cQ, cR, cS, t, cT, ap, aq, cU, cV, cW, cX, cY, cZ, p, bg int32
	var gv, c0, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, ar, u, c1 int32
	var gH, gI, c2, gJ, gK, c3, c4, c5, c6, c7, H, bh, c8, c9, da, db int32
	var bi, gL, gM, I, dc, dd, de, as, df, dg, at, au, dh, av, aw, di int32
	var l, n, k, o, gN, bj, gO, gP, gQ, gR, dj, bk, gS, dk, gT, gU int32
	var gV, gW, gX, gY, gZ, g0, g1, g2, g3, ax, q, bl, g4, dl, g5, g6 int32
	var g7, g8, g9, ha, hb, hc, hd, he, hf, ay, v, dm, hg, hh, dn, do int32
	var hi, hj, dp, dq, dr, ds, dt, ab, du, dv, dw, dx, dy, hk, hl, ac int32
	var dz, dA, J, dB, dC, az, y, ad, z, aA, dD, dE, aB, dF, dG, aC int32
	var dH, dI, dJ, dK, dL, dM, dN, A, r, aD, dO, dP, aE, dQ, dR, ae int32
	var aF, hm, hn, ho, aG, dS, dT, aH, dU, dV, dW, af, ag int32
	var hp int64
	var hq, hr, K, L, hs, ht, N, O float64
	_, _ = d3, ho
	dX = m.G0
	b = dX - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	bm = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dY
	hp = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[418])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hp
	if l3 == 0 {
		goto F
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah < 0 {
		goto l
	}
	if ah == 0 {
		goto F
	}
	bn = l1 + l2<<2
	switch l2 {
	case 0:
		goto an
	case 1:
		goto G
	case 2:
		goto ao
	default:
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai + 50951
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ai + 24961
	d1 = m.G10
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, ai+94797, b)
	a = m.M
m:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aH == 0 {
		goto s
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dU {
		goto s
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dV
	if dV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
s:
	dW = m.G1
	Fn8063(m, dW+50928, 1027, dW+1558)
	a = m.M
	af = 0
	ag = b
n:
	m.G0 = ag + 112
	return af
l:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aG == 0 {
		goto m
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < dS {
		goto m
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = dT
	if dT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF + 50951
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aF + 24961
	hm = m.G10
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_Format(m, hn, aF+94797, b+32)
	a = m.M
	goto l
aq:
	ae = D + 2
	goto h
ar:
	ae = D + 3
	goto h
o:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bx
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(P)+92))
	aP = eb
as:
	B = *(*int32)(unsafe.Add(a, uint32(aP)))
	if B == 0 {
		goto at
	}
	ec = m.G5
	if B != ec {
		goto au
	}
at:
	by = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if by != 0 {
		aP = by
		goto as
	}
	aQ = 0
	aS = aQ
	F = aQ
	G = aQ
av:
	ee = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[419])))
	ef = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bC == 0 {
		goto aw
	}
	eg = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, i, bB)
	a = m.M
	s = eg
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	aT = 1031
	aU = 0
	if s != 0 {
		goto ay
	}
	av = 0
	aw = aT
t:
	di = 0
	l = di
	n = av
	k = aw
	o = di
d:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn8022(m, gN)
	a = m.M
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj
	Fn8022(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bj
	gO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn8022(m, gO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bj
	Fn8022(m, o)
	a = m.M
	Fn8022(m, l)
	a = m.M
	gP = m.G4
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = Fn8262(m, P, gQ)
	a = m.M
	if gR != 0 {
		goto az
	}
	y = 0
	ad = k
	z = aU
p:
	Fn8256(m, P, F, aS, G)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aA == 0 {
		goto u
	}
	dD = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dD {
		goto u
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dE
	if dE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
u:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aB == 0 {
		goto v
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dF {
		goto v
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dG
	if dG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aC == 0 {
		goto w
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dH {
		goto w
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dI
	if dI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
w:
	if y == 0 {
		goto x
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dJ {
		goto x
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dK
	if dK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	if z == 0 {
		goto y
	}
	dL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dL {
		goto y
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dM
	if dM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	dN = m.G1
	Fn8063(m, dN+50928, ad, dN+1558)
	a = m.M
	A = 0
	r = b
q:
	aD = *(*int32)(unsafe.Add(a, uint32(r)+56))
	if aD == 0 {
		goto z
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dO {
		goto z
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dP
	if dP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
z:
	aE = *(*int32)(unsafe.Add(a, uint32(r)+60))
	if aE == 0 {
		af = A
		ag = r
		goto n
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dQ {
		af = A
		ag = r
		goto n
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dR
	if dR != 0 {
		af = A
		ag = r
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	af = A
	ag = r
	goto n
H:
	bs = (2 - l2) & 3
	if bs == 0 {
		aO = l2
		goto aA
	}
	aM = l2
	aN = b + 56 + l2<<2
	bt = bs
aB:
	d6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if d6 == 0 {
		ae = aM
		goto h
	}
	bu = aM + 1
	bv = bt + -1
	if bv != 0 {
		aM = bu
		aN = aN + 4
		bt = bv
		goto aB
	}
	aO = bu
aA:
	if uint32(l2+1) < 3 {
		goto o
	}
	D = aO
	E = b + 56 + aO<<2
aC:
	d7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if d7 == 0 {
		ae = D
		goto h
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if d8 != 0 {
		goto aD
	}
	ae = D + 1
	goto h
an:
	d4 = m.G1
	d5 = Fn8248(m, l3, bn, b+80, b+56, l2, ah, d4+50951)
	a = m.M
	if d5 < 0 {
		goto l
	}
	goto H
F:
	if l2 != 2 {
		goto ap
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bq {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bq + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	br = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < br {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = br + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	goto o
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bp {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bp + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	dZ = m.G1
	d0 = Fn8248(m, l3, bn, b+80, b+56, l2, ah, dZ+50951)
	a = m.M
	if d0 < 0 {
		goto l
	}
	if 1 < uint32(l2) {
		goto o
	}
	goto H
ao:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bo {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bo + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	goto G
aD:
	d9 = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if d9 == 0 {
		goto aq
	}
	ea = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if ea == 0 {
		goto ar
	}
	bw = D + 4
	if bw != 2 {
		D = bw
		E = E + 16
		goto aC
	}
	goto o
au:
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bz {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bz + 1
aI:
	aR = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < bA {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = bA + 1
aJ:
	ed = m.Env.PyException_GetTraceback(m, B)
	a = m.M
	aS = B
	F = aR
	G = ed
	goto av
aw:
	eh = m.Env.PyObject_GetAttr(m, i, bB)
	a = m.M
	s = eh
	goto ax
ay:
	ei = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[419])))
	ej = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(ej)+72))
	if bE == 0 {
		goto aK
	}
	ek = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, h, bD)
	a = m.M
	C = ek
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	if C == 0 {
		av = s
		aw = aT
		goto t
	}
	bF = 0
	bG = Fn8269(m, s, C)
	a = m.M
	if bF <= bG {
		goto aM
	}
	l = 0
	n = s
	k = aT
	o = bF
	goto d
aK:
	el = m.Env.PyObject_GetAttr(m, h, bD)
	a = m.M
	C = el
	goto aL
aM:
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto I
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		goto J
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bK
	if bK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bL
	if bG == bL {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	em = m.G20
	if aV != em {
		goto aO
	}
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		p = i
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bM + 1
	p = i
K:
	bg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	gv = m.G20
	if bg != gv {
		goto aP
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c0 {
		u = h
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c0 + 1
	u = h
L:
	c1 = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gI
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	gJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	gK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	c4 = 25
	c5 = 31
	c6 = 2
	c7 = 7
	H = Fn8292(m, b+80, 4, gJ+gK+33, c3<<(uint(c4)%32)>>(uint(c5)%32)+int32(uint32(c3)>>(uint(c6)%32))&c7|(c2<<(uint(c4)%32)>>(uint(c5)%32)+int32(uint32(c2)>>(uint(c6)%32))&c7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	bh = 1032
	if H != 0 {
		goto aQ
	}
	l = u
	n = 0
	k = bh
	o = p
	goto d
r:
	dh = 0
	l = dh
	n = dh
	k = at
	o = au
	goto d
aN:
	ey = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[422])))
	ez = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(ez)+72))
	if bO == 0 {
		goto aR
	}
	eA = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, h, bN)
	a = m.M
	f = eA
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	Q = 1033
	R = 0
	if f == R {
		at = Q
		au = R
		goto r
	}
	eC = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[422])))
	eD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if bQ == 0 {
		goto aT
	}
	eE = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, i, bP)
	a = m.M
	d = eE
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if d == 0 {
		at = Q
		au = R
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eG = m.G33
	if S != eG {
		goto aV
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eH = m.G33
	if bR != eH {
		goto aW
	}
	hq = *(*float64)(unsafe.Add(a, uint32(d)+8))
	hr = *(*float64)(unsafe.Add(a, uint32(f)+8))
	eI = m.G12
	if base.F64_le(hr, hq) == 0 {
		goto c
	}
	c = eI
a:
	cc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cc {
		goto M
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cd
	if cd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		goto N
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fv = m.G12
	if c == fv {
		goto O
	}
	fw = m.G11
	if c == fw {
		goto O
	}
	fx = m.G5
	if c != fx {
		goto aX
	}
O:
	fy = m.G12
	ci = base.B2i32(c == fy)
aY:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if ci == 0 {
		goto aZ
	}
	if 1073741823 < an {
		goto P
	}
	cj = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	fz = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[423])))
	fA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(fA)+72))
	if cl == 0 {
		goto a0
	}
	fB = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, h, ck)
	a = m.M
	g = fB
a1:
	if g != 0 {
		goto a2
	}
	cm = 0
	fD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	l = cm
	n = fD
	k = 1034
	o = cm
	goto d
aO:
	en = m.G34
	if aV != en {
		goto a3
	}
	eo = m.G34
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+44))
	eq = m.T0[ep].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	aj = eq
Q:
	if aj != 0 {
		p = aj
		goto K
	}
	av = 0
	aw = 1032
	goto t
a3:
	er = m.G33
	if aV == er {
		es = m.G33
		et = *(*int32)(unsafe.Add(a, uint32(es)+44))
		eu = m.T0[et].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		aj = eu
		goto Q
	}
	ev = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[424])))
	ex = m.Env.PyObject_Format(m, i, ew)
	a = m.M
	aj = ex
	goto Q
aR:
	eB = m.Env.PyObject_GetAttr(m, h, bN)
	a = m.M
	f = eB
	goto aS
aT:
	eF = m.Env.PyObject_GetAttr(m, i, bP)
	a = m.M
	d = eF
	goto aU
i:
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cb {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cb + 1
	c = w
	goto a
R:
	fu = m.G11
	w = fu
	goto i
S:
	ft = m.G12
	if ca < 1 {
		w = ft
		goto i
	}
	goto R
A:
	fs = m.G12
	if V == 0 {
		w = fs
		goto i
	}
	if T&2 != 0 {
		goto a4
	}
	b9 = V
a5:
	ca = b9
	goto S
e:
	b8 = m.Env.PyObject_RichCompare(m, f, d, int32(1))
	a = m.M
	if b8 != 0 {
		c = b8
		goto a
	}
	l = 0
	n = d
	k = Q
	o = R
	goto d
a6:
	fq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = fq - fr
	goto A
T:
	fo = m.G11
	fp = m.G12
	if b2 < 1 {
		goto a7
	}
	b7 = fo
a8:
	c = b7
	goto a
a9:
	fi = m.G36
	if S != fi {
		goto e
	}
	fj = m.G12
	if f == d {
		c = fj
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fk = m.G36
	if b6 != fk {
		goto ba
	}
	fl = Fn8405(m, f, d)
	a = m.M
	c = fl
	goto a
bb:
	fg = m.G36
	if b3 != fg {
		goto e
	}
	fh = Fn8404(m, f, d)
	a = m.M
	c = fh
	goto a
c:
	ff = m.G11
	c = ff
	goto a
aV:
	eP = m.G34
	if S != eP {
		goto bc
	}
	eQ = m.G12
	if f == d {
		c = eQ
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eR = m.G34
	if bT != eR {
		goto bd
	}
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if T != aX {
		goto be
	}
	U = int32(uint32(T) >> 3)
bf:
	eT = m.G12
	if U == 0 {
		w = eT
		goto i
	}
	if U == 1 {
		goto a6
	}
	bZ = U<<2 + 8
	aZ = f + bZ
	a0 = U
	a1 = d + bZ
bg:
	eU = *(*int32)(unsafe.Add(a, uint32(aZ)))
	eV = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = eU - eV
	if uint32(a0) < 2 {
		V = a2
		goto A
	}
	b0 = -4
	if a2 == 0 {
		aZ = aZ + b0
		a0 = a0 + -1
		a1 = a1 + b0
		goto bg
	}
	V = a2
	goto A
aW:
	eJ = m.G34
	if bR != eJ {
		goto e
	}
	K = *(*float64)(unsafe.Add(a, uint32(f)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aW) {
		goto bh
	}
	eK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eL = m.G12
	if base.F64_le(K, base.F64_convert_i32_s(eK*(1-aW&3))) == 0 {
		goto c
	}
	c = eL
	goto a
bh:
	if uint64(base.I64_reinterpret_f64(K)<<1) < 18437736874454810624 {
		goto bi
	}
	eM = m.G12
	if base.F64_le(K, float64(0)) == 0 {
		goto c
	}
	c = eM
	goto a
bi:
	bS = aW & 3
	if base.F64_ge(K, float64(0)) == 0 {
		goto bj
	}
	if 1 < uint32(bS) {
		goto c
	}
	eN = m.G12
	if base.F64_lt(K, float64(1.073741824e+09)) == 0 {
		goto e
	}
	c = eN
	goto a
bj:
	eO = m.G12
	if bS == 0 {
		c = eO
		goto a
	}
	if base.F64_gt(K, float64(-1.073741824e+09)) == 0 {
		goto e
	}
	goto c
bc:
	e2 = m.G20
	if S != e2 {
		goto bk
	}
	e3 = m.G12
	if f == d {
		c = e3
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e5 = m.G20
	if e4 != e5 {
		goto e
	}
	b2 = m.Env.PyUnicode_Compare(m, f, d)
	a = m.M
	if b2 != -1 {
		goto T
	}
	e6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e6 == 0 {
		goto T
	}
	l = 0
	n = d
	k = Q
	o = R
	goto d
bd:
	eW = m.G33
	if bT != eW {
		goto e
	}
	L = *(*float64)(unsafe.Add(a, uint32(d)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(a3) {
		goto bl
	}
	eX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eY = m.G12
	if base.F64_ge(L, base.F64_convert_i32_s(eX*(1-a3&3))) == 0 {
		goto c
	}
	c = eY
	goto a
be:
	eS = m.G12
	bU = 3
	aY = T & bU
	bV = aX & bU
	if uint32(bV) < uint32(aY) {
		w = eS
		goto i
	}
	if uint32(aY) < uint32(bV) {
		goto R
	}
	bW = 3
	bX = int32(uint32(T) >> (uint(bW) % 32))
	bY = (bX - int32(uint32(aX)>>(uint(bW)%32))) * (1 - aY)
	if bY != 0 {
		ca = bY
		goto S
	}
	U = bX
	goto bf
bl:
	if uint64(base.I64_reinterpret_f64(L)<<1) < 18437736874454810624 {
		goto bm
	}
	eZ = m.G12
	if base.F64_ge(L, float64(0)) == 0 {
		goto c
	}
	c = eZ
	goto a
bm:
	b1 = a3 & 3
	if base.F64_ge(L, float64(0)) == 0 {
		goto bn
	}
	e0 = m.G12
	if 1 < uint32(b1) {
		c = e0
		goto a
	}
	if base.F64_lt(L, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto e
bn:
	if b1 == 0 {
		goto c
	}
	e1 = m.G12
	if base.F64_gt(L, float64(-1.073741824e+09)) == 0 {
		goto e
	}
	c = e1
	goto a
bk:
	e7 = m.G35
	if S != e7 {
		goto a9
	}
	e8 = m.G12
	if f == d {
		c = e8
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e9 = m.G35
	if b3 != e9 {
		goto bb
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ak < a4 {
		goto bo
	}
	al = a4
bp:
	if al != 0 {
		goto bq
	}
	fa = m.G12
	if ak != 0 {
		goto c
	}
	c = fa
	goto a
bq:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	a5 = fb - fc
	if al < 2 {
		am = a5
		goto U
	}
	if a5 != 0 {
		am = a5
		goto U
	}
	b4 = 16
	fd = m.Env.Memcmp(m, f+b4, d+b4, al)
	a = m.M
	am = fd
U:
	fe = m.G12
	if am != 0 {
		goto br
	}
	b5 = ak - a4
bs:
	if b5 < 1 {
		c = fe
		goto a
	}
	goto c
bo:
	al = ak
	goto bp
br:
	b5 = am
	goto bs
ba:
	fm = m.G35
	if b6 != fm {
		goto e
	}
	fn = Fn8406(m, f, d)
	a = m.M
	c = fn
	goto a
a7:
	b7 = fp
	goto a8
a4:
	b9 = 0 - V
	goto a5
aX:
	cg = 0
	ch = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if cg <= ch {
		ci = ch
		goto aY
	}
	l = c
	n = cg
	k = Q
	o = 0
	goto d
j:
	cT = *(*int32)(unsafe.Add(a, uint32(P)+92))
	ap = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aS
	aq = *(*int32)(unsafe.Add(a, uint32(t)+104))
	if ap == 0 {
		goto B
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cU {
		goto B
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cV
	if cV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
B:
	if F == 0 {
		goto C
	}
	cW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cW {
		goto C
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cX
	if cX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
C:
	if G == 0 {
		A = aq
		r = t
		goto q
	}
	cY = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cY {
		A = aq
		r = t
		goto q
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cZ
	if cZ != 0 {
		A = aq
		r = t
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	A = aq
	r = t
	goto q
V:
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
	t = b
	goto j
a2:
	fE = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[423])))
	fF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(fF)+72))
	if cq == 0 {
		goto bt
	}
	fG = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, i, cp)
	a = m.M
	e = fG
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	a6 = 1034
	cr = 0
	if e != 0 {
		goto bv
	}
	l = g
	n = 0
	k = a6
	o = cr
	goto d
aZ:
	if 1073741823 < an {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cn {
		t = b
		goto j
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = co
	if co == 0 {
		cS = c
		goto V
	}
	t = b
	goto j
a0:
	fC = m.Env.PyObject_GetAttr(m, h, ck)
	a = m.M
	g = fC
	goto a1
bt:
	fH = m.Env.PyObject_GetAttr(m, i, cp)
	a = m.M
	e = fH
	goto bu
bv:
	W = *(*int32)(unsafe.Add(a, uint32(g)+4))
	fI = m.G33
	if W != fI {
		goto bx
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fJ = m.G33
	if cs != fJ {
		goto by
	}
	hs = *(*float64)(unsafe.Add(a, uint32(e)+8))
	ht = *(*float64)(unsafe.Add(a, uint32(g)+8))
	fK = m.G12
	if base.F64_ge(ht, hs) == 0 {
		goto g
	}
	j = fK
b:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	ao = j
bz:
	cL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cL {
		goto W
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	if cM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	cN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cN {
		goto X
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cO
	if cO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cP {
		aa = ao
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cP + 1
	gu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aa = gu
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cQ {
		t = b
		goto j
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cR
	if cR != 0 {
		t = b
		goto j
	}
	cS = aa
	goto V
k:
	cK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cK {
		j = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = cK + 1
	j = x
	goto b
Y:
	gt = m.G11
	x = gt
	goto k
Z:
	gs = m.G12
	if -1 < cJ {
		x = gs
		goto k
	}
	goto Y
D:
	gr = m.G12
	if Z == 0 {
		x = gr
		goto k
	}
	if X&2 != 0 {
		goto bB
	}
	cI = Z
bC:
	cJ = cI
	goto Z
f:
	bf = m.Env.PyObject_RichCompare(m, g, e, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	if bf == 0 {
		l = g
		n = e
		k = a6
		o = cr
		goto d
	}
	ao = bf
	goto bz
bD:
	gp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	gq = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = gp - gq
	goto D
bE:
	f5 = m.G20
	if W != f5 {
		goto bF
	}
	f6 = m.G12
	if g == e {
		j = f6
		goto b
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f8 = m.G20
	if f7 != f8 {
		goto f
	}
	cD = m.Env.PyUnicode_Compare(m, g, e)
	a = m.M
	if cD != -1 {
		goto aa
	}
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto aa
	}
	cE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cE
	l = g
	n = e
	k = a6
	o = cE
	goto d
g:
	f4 = m.G11
	j = f4
	goto b
bx:
	fR = m.G34
	if W != fR {
		goto bE
	}
	fS = m.G12
	if g == e {
		j = fS
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fT = m.G34
	if cu != fT {
		goto bG
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if X != a8 {
		goto bH
	}
	Y = int32(uint32(X) >> 3)
bI:
	fV = m.G12
	if Y == 0 {
		x = fV
		goto k
	}
	if Y == 1 {
		goto bD
	}
	cA = Y<<2 + 8
	ba = g + cA
	bb = Y
	bc = e + cA
bJ:
	fW = *(*int32)(unsafe.Add(a, uint32(ba)))
	fX = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = fW - fX
	if uint32(bb) < 2 {
		Z = bd
		goto D
	}
	cB = -4
	if bd == 0 {
		ba = ba + cB
		bb = bb + -1
		bc = bc + cB
		goto bJ
	}
	Z = bd
	goto D
by:
	fL = m.G34
	if cs != fL {
		goto f
	}
	N = *(*float64)(unsafe.Add(a, uint32(g)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(a7) {
		goto bK
	}
	fM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fN = m.G12
	if base.F64_ge(N, base.F64_convert_i32_s(fM*(1-a7&3))) == 0 {
		goto g
	}
	j = fN
	goto b
bK:
	if uint64(base.I64_reinterpret_f64(N)<<1) < 18437736874454810624 {
		goto bL
	}
	fO = m.G12
	if base.F64_ge(N, float64(0)) == 0 {
		goto g
	}
	j = fO
	goto b
bL:
	ct = a7 & 3
	if base.F64_ge(N, float64(0)) == 0 {
		goto bM
	}
	fP = m.G12
	if 1 < uint32(ct) {
		j = fP
		goto b
	}
	if base.F64_lt(N, float64(1.073741824e+09)) == 0 {
		goto f
	}
	goto g
bM:
	if ct == 0 {
		goto g
	}
	fQ = m.G12
	if base.F64_gt(N, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	j = fQ
	goto b
bG:
	fY = m.G33
	if cu != fY {
		goto f
	}
	O = *(*float64)(unsafe.Add(a, uint32(e)+8))
	be = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(be) {
		goto bN
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	f0 = m.G12
	if base.F64_le(O, base.F64_convert_i32_s(fZ*(1-be&3))) == 0 {
		goto g
	}
	j = f0
	goto b
bH:
	cv = 3
	a9 = X & cv
	cw = a8 & cv
	if uint32(cw) < uint32(a9) {
		goto Y
	}
	fU = m.G12
	if uint32(a9) < uint32(cw) {
		x = fU
		goto k
	}
	cx = 3
	cy = int32(uint32(X) >> (uint(cx) % 32))
	cz = (cy - int32(uint32(a8)>>(uint(cx)%32))) * (1 - a9)
	if cz != 0 {
		cJ = cz
		goto Z
	}
	Y = cy
	goto bI
bN:
	if uint64(base.I64_reinterpret_f64(O)<<1) < 18437736874454810624 {
		goto bO
	}
	f1 = m.G12
	if base.F64_le(O, float64(0)) == 0 {
		goto g
	}
	j = f1
	goto b
bO:
	cC = be & 3
	if base.F64_ge(O, float64(0)) == 0 {
		goto bP
	}
	if 1 < uint32(cC) {
		goto g
	}
	f2 = m.G12
	if base.F64_lt(O, float64(1.073741824e+09)) != 0 {
		j = f2
		goto b
	}
	goto f
bP:
	f3 = m.G12
	if cC == 0 {
		j = f3
		goto b
	}
	if base.F64_gt(O, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	goto g
bF:
	gc = m.G35
	if W != gc {
		goto bQ
	}
	gd = m.G12
	if g == e {
		j = gd
		goto b
	}
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ge = m.G35
	if cG != ge {
		goto bR
	}
	gf = Fn8407(m, g, e)
	a = m.M
	j = gf
	goto b
aa:
	ga = m.G11
	gb = m.G12
	if -1 < cD {
		goto bS
	}
	cF = ga
bT:
	j = cF
	goto b
bS:
	cF = gb
	goto bT
bQ:
	gi = m.G36
	if W != gi {
		goto f
	}
	gj = m.G12
	if g == e {
		j = gj
		goto b
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	gk = m.G36
	if cH != gk {
		goto bU
	}
	gl = Fn8409(m, g, e)
	a = m.M
	j = gl
	goto b
bR:
	gg = m.G36
	if cG != gg {
		goto f
	}
	gh = Fn8408(m, g, e)
	a = m.M
	j = gh
	goto b
bU:
	gm = m.G35
	if cH != gm {
		goto f
	}
	gn = Fn8410(m, g, e)
	a = m.M
	j = gn
	goto b
bB:
	cI = 0 - Z
	goto bC
aP:
	gw = m.G34
	if bg != gw {
		goto bV
	}
	gx = m.G34
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+44))
	gz = m.T0[gy].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ar = gz
ab:
	if ar != 0 {
		u = ar
		goto L
	}
	at = 1032
	au = p
	goto r
bV:
	gA = m.G33
	if bg == gA {
		gB = m.G33
		gC = *(*int32)(unsafe.Add(a, uint32(gB)+44))
		gD = m.T0[gC].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		ar = gD
		goto ab
	}
	gE = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[424])))
	gG = m.Env.PyObject_Format(m, h, gF)
	a = m.M
	ar = gG
	goto ab
aQ:
	c8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c8 {
		goto ac
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c9
	if c9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ac:
	da = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < da {
		goto ad
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = db
	if db != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ad:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	gL = m.G10
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	I = Fn8056(m, gM, b+72, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	dc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dc {
		goto ae
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dd
	if dd != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ae:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = de
	if I == de {
		at = bh
		au = bi
		goto r
	}
	as = 0
	Fn8097(m, I, as, as, as)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < df {
		goto af
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dg
	if dg != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	av = as
	aw = bh
	goto t
az:
	dj = m.G1
	Fn8063(m, dj+50928, k, dj+1558)
	a = m.M
	Fn8261(m, P, b+104, b+76, b+108)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	gS = m.G20
	if bk != gS {
		goto bW
	}
	dk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dk {
		q = i
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = dk + 1
	q = i
ag:
	bl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g4 = m.G20
	if bl != g4 {
		goto bX
	}
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dl {
		v = h
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dl + 1
	v = h
ah:
	dm = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hh
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	dn = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	do = 1036
	hi = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dq = 25
	dr = 31
	ds = 2
	dt = 7
	ab = Fn8292(m, b+80, 4, hi+hj+47, dp<<(uint(dq)%32)>>(uint(dr)%32)+int32(uint32(dp)>>(uint(ds)%32))&dt|(dn<<(uint(dq)%32)>>(uint(dr)%32)+int32(uint32(dn)>>(uint(ds)%32))&dt))
	a = m.M
	if ab != 0 {
		goto bY
	}
	y = q
	ad = do
	z = v
	goto p
bW:
	gT = m.G34
	if bk != gT {
		goto bZ
	}
	gU = m.G34
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+44))
	gW = m.T0[gV].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ax = gW
ai:
	if ax != 0 {
		q = ax
		goto ag
	}
	y = 0
	ad = 1037
	z = aU
	goto p
bZ:
	gX = m.G33
	if bk == gX {
		gY = m.G33
		gZ = *(*int32)(unsafe.Add(a, uint32(gY)+44))
		g0 = m.T0[gZ].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		ax = g0
		goto ai
	}
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[424])))
	g3 = m.Env.PyObject_Format(m, i, g2)
	a = m.M
	ax = g3
	goto ai
bX:
	g5 = m.G34
	if bl != g5 {
		goto b0
	}
	g6 = m.G34
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+44))
	g8 = m.T0[g7].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ay = g8
aj:
	if ay != 0 {
		v = ay
		goto ah
	}
	y = q
	ad = 1037
	z = aU
	goto p
b0:
	g9 = m.G33
	if bl == g9 {
		ha = m.G33
		hb = *(*int32)(unsafe.Add(a, uint32(ha)+44))
		hc = m.T0[hb].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		ay = hc
		goto aj
	}
	hd = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[424])))
	hf = m.Env.PyObject_Format(m, h, he)
	a = m.M
	ay = hf
	goto aj
bY:
	du = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < du {
		goto ak
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dv
	if dv != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ak:
	dw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dw {
		goto al
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dx
	if dx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
al:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	hk = m.G10
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	ac = Fn8056(m, hl, b+72, -2147483647)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dz {
		goto am
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dA
	if dA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
am:
	if ac == 0 {
		az = dy
		goto E
	}
	J = 0
	Fn8097(m, ac, J, J, J)
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dB {
		az = J
		goto E
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dC
	if dC != 0 {
		az = J
		goto E
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	az = J
E:
	y = az
	ad = do
	z = 0
	goto p
}
func Fn8519(m *base.Module, l0 int32) int32 {
	a := m.M
	var dq, d, dr, a1, ds, dt, du, a2, a3, al, aw, a4, a5, a6, a7, a8 int32
	var a9, ax, dv, dw, dx, dy, ay, ba, az, bb, dz, bc, aA, dA, bd, dB int32
	var be, bf, bg, bh, bi, bj, bk, aB, n, U, bl, bm, aC, dC, dD, I int32
	var am, C, dE, dF, bn, bo, dG, bp, bq, aD, V, dH, dI, aE, an, aF int32
	var aG, ao, ap, aH, aq, aI, aJ, dJ, dK, br, bs, ar, dL, as, bt, bu int32
	var dM, bv, bw, dN, J, bx, dO, by, dP, bz, dQ, bA, dR, bB, dS, bC int32
	var bD, bE, aK, at, dT, dU, dV, bF, W, dW, bG, dX, bH, dY, bI, dZ int32
	var d0, bJ, X, bK, bL, bM, bN, d1, d2, bO, d3, d4, d5, d6, aL, d7 int32
	var d8, d9, ea, aM, eb, ec, bP, ed, ee, v, aN, ef, eg, D, eh, Y int32
	var ei, ej, ek, K, bQ, bR, el, em, en, bS, bT, aO, eo, ep, eq, er int32
	var aP, es, et, s, bU, bV, au, bW, L, eu, ev, ew, bX, bY, N, ex int32
	var ey, ez, bZ, b0, b1, b2, aQ, eA, eB, b3, eC, E, b4, eD, b5, O int32
	var eE, eF, eG, b6, b7, b8, b9, Z, eH, eI, P, ca, eJ, eK, eL, cb int32
	var cc, cd, eM, eN, Q, aR, aS, eO, ce, eP, F, cf, R, cg, ch, ci int32
	var cj, ck, cl, eQ, eR, eS, cm, cn, h, co, t, eT, eU, eV, eW, cp int32
	var eX, eY, eZ, e0, cq, e1, e2, e3, e4, cr, e5, e6, e7, e8, cs, e9 int32
	var fa, fb, fc, ct, fd, fe, ff, fg, cu, fh, fi, fj, fk, cv, fl, fm int32
	var fn, fo, aT, fp, fq, fr, fs, aa, ft, fu, fv, fw, w, fx, ab, cw int32
	var fy, fz, fA, cx, cy, i, u, fB, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, ac, gb, gc, gd, ge int32
	var x, gf, ad, cz, cA, gg, gh, gi, cB, cC, cD, gj, gk, ae, S, cE int32
	var cF, cG, cH, gl, gm, gn, cI, cJ, af, gp, gq, gr, gs, G, gt, cK int32
	var cL, gu, gv, gw, cM, cN, j, cO, y, gx, gy, gz, gA, cP, gB, gC int32
	var gD, gE, cQ, gF, gG, gH, gI, cR, gJ, gK, gL, gM, cS, gN, gO, gP int32
	var gQ, cT, gR, gS, gT, gU, aU, gV, gW, gX, gY, ag, gZ, g0, g1, g2 int32
	var z, g3, ah, cU, g4, g5, g6, cV, cW, k, A, g7, g8, g9, ha, hb int32
	var hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int32
	var hs, ht, hu, hv, hw, hx, hy, ai, hz, hA, hB, hC, B, hD, aj, cX int32
	var cY, hE, hF, hG, cZ, c0, ak, hH, hI, hJ, hK, H, hL, c1, c2, hM int32
	var hN, hO, c3, c4, T, c5, c6, hP, hQ, hR, c7, c8, o, p, c9, da int32
	var q, r, db, dc, b, e, c, dd, de, df, dg, l, aV, aW, dh, di int32
	var hS, hT, hU, aX, aY, dj, dk, f, g, hV, dl, hW, hX, aZ, dm, av int32
	var hY, dn, do, hZ, h0, h1, h2, h3, h4, dp, a0 int32
	var h5, h6, h7 int64
	_, _, _, _, _, _, _ = dz, fx, gf, gt, g3, hD, hL
	dq = m.G0
	d = dq - 256
	m.G0 = d
	dr = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[426])))
	if a1 == 0 {
		goto K
	}
	if a1 != l0 {
		goto L
	}
	a0 = 0
m:
	m.G0 = d + 256
	return a0
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < a2 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = a2 + 1
M:
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[426]))) = l0
	al = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[427]))) = al
	aw = 0
	if al != 0 {
		goto N
	}
	f = aw
	g = 1
b:
	hV = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[426])))
	if dl == 0 {
		goto O
	}
	hW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[427])))
	if f^1|base.B2i32(hX == 0) != 0 {
		av = dl
		goto P
	}
	aZ = m.G1
	Fn8530(m, aZ+41402, g, aZ+3810)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[426])))
	if dm == 0 {
		goto f
	}
	av = dm
P:
	hY = m.G1
	*(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[426]))) = 0
	dn = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dn {
		goto f
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = do
	if do != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
f:
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[426])))
	if h4 != 0 {
		goto Q
	}
	dp = -1
R:
	a0 = dp
	goto m
L:
	ds = m.G1
	dt = m.G6
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	m.Env.PyErr_SetString(m, du, ds+91836)
	a = m.M
	a0 = -1
	goto m
N:
	a4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a4 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a4 + 1
S:
	a5 = m.G1
	a6 = m.Env.PyImport_AddModuleRef(m, a5+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[428]))) = a6
	if a6 == 0 {
		f = aw
		g = 1
		goto b
	}
	a7 = m.G1
	a8 = m.Env.PyImport_AddModuleRef(m, a7+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[429]))) = a8
	if a8 == 0 {
		f = aw
		g = 1
		goto b
	}
	a9 = 0
	ax = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[426])))
	dw = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[428])))
	dx = m.Env.PyObject_SetAttrString(m, dv, ax+76223, dw)
	a = m.M
	if !(a9 <= dx) {
		f = a9
		g = 1
		goto b
	}
	dy = m.G7
	ay = *(*int32)(unsafe.Add(a, uint32(dy)))
	if ay&-65536 == 51314688 {
		goto T
	}
	ba = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(ay) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(ay)>>(uint(ba)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	az = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = az + 41407
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = az + 49329
	bb = d + 48
	dz = m.Env.PyOS_snprintf(m, bb, int32(200), az+66380, d+ba)
	a = m.M
	bc = 1
	aA = 0
	dA = m.Env.PyErr_WarnEx(m, aA, bb, bc)
	a = m.M
	if dA < aA {
		f = aA
		g = bc
		goto b
	}
T:
	bd = 0
	dB = m.G1
	be = m.Env.PyTuple_New(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[430]))) = be
	if be == 0 {
		f = bd
		g = 1
		goto b
	}
	bf = 0
	bg = m.G1
	bh = m.Env.PyBytes_FromStringAndSize(m, bg+95378, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[431]))) = bh
	if bh == 0 {
		f = bf
		g = 1
		goto b
	}
	bi = 0
	bj = m.G1
	bk = m.Env.PyUnicode_FromStringAndSize(m, bj+95378, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[432]))) = bk
	if bk == 0 {
		f = bi
		g = 1
		goto b
	}
	aB = 0
	n = m.Env.PyBytes_FromStringAndSize(m, aB, int32(1924))
	a = m.M
	if n == aB {
		f = aB
		g = 1
		goto b
	}
	U = n + 16
	bl = 0
	bm = bl
	aC = bl
U:
	dC = m.G1
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC+462720+aC))))
	I = bm
	am = dD | 65280
	C = aC + 1
V:
	if am&1 == 0 {
		goto W
	}
	dE = m.G1
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(dE+462720+C))))
	*(*uint8)(unsafe.Add(a, uint32(U+I))) = uint8(dF)
	bn = 1
	ao = I + bn
	ap = C + bn
X:
	if 1924 <= uint32(ao) {
		goto Y
	}
	if am&512 == 0 {
		bm = ao
		aC = ap
		goto U
	}
	I = ao
	am = int32(uint32(am) >> 1)
	C = ap
	goto V
Y:
	if ap != 1512 {
		goto Z
	}
	aH = 0
	aq = aH
	aI = aH
	aJ = aH
aa:
	dJ = m.G1
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(dJ+462336+aq))))
	br = dK & 63
	bs = 0
	ar = m.Env.PyUnicode_DecodeUTF8(m, U+aI, br, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ar
	if ar == bs {
		as = ar
		goto n
	}
	if uint32(aJ) < 20 {
		as = ar
		goto n
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(d)+48))
	as = dL
n:
	if as != 0 {
		goto ab
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	f = 0
	g = 1
	goto b
W:
	bo = C + 2
	dG = m.G1
	bp = dG + 462720 + C
	bq = int32(*(*int8)(unsafe.Add(a, uint32(bp))))
	aD = bq & 255
	V = int32(*(*uint8)(unsafe.Add(a, uint32(bp+1))))
	if bq <= -1 {
		goto ac
	}
	aE = bo
	an = V
	aF = aD
p:
	aG = an + 3
	if aG == 0 {
		goto ad
	}
	base.MemoryCopy(m, U+I, U+(I-(aF+an))+-3, aG)
ad:
	ao = aG + I
	ap = aE
	goto X
ac:
	if !(base.I32_extend8_s(V) < 0) {
		aE = bo
		an = V & 31
		aF = V<<2&384 + aD
		goto p
	}
	dH = m.G1
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH+462720+C+2))))
	aE = C + 3
	an = dI
	aF = V<<7&16256 + aD
	goto p
Z:
	hS = m.G1
	hT = m.G6
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	m.Env.PyErr_SetString(m, hU, hS+64509)
	a = m.M
	aX = 0
	aY = 1
	dj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dj {
		f = aX
		g = aY
		goto b
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dk
	if dk != 0 {
		f = aX
		g = aY
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = aX
	g = aY
	goto b
ae:
	dN = m.G1
	J = U + bv
	bx = m.Env.PyBytes_FromStringAndSize(m, J, int32(55))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[433]))) = bx
	if bx == 0 {
		goto h
	}
	dO = m.G1
	by = m.Env.PyBytes_FromStringAndSize(m, J+55, int32(186))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[434]))) = by
	if by == 0 {
		goto h
	}
	dP = m.G1
	bz = m.Env.PyBytes_FromStringAndSize(m, J+241, int32(72))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[435]))) = bz
	if bz == 0 {
		goto h
	}
	dQ = m.G1
	bA = m.Env.PyBytes_FromStringAndSize(m, J+313, int32(332))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[436]))) = bA
	if bA == 0 {
		goto h
	}
	dR = m.G1
	bB = m.Env.PyBytes_FromStringAndSize(m, J+645, int32(172))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[437]))) = bB
	if bB == 0 {
		goto h
	}
	dS = m.G1
	bC = m.Env.PyBytes_FromStringAndSize(m, J+817, int32(189))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[438]))) = bC
	if bC == 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	aK = 120
af:
	at = 1
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT+902180+aK)))
	dV = m.Env.PyObject_Hash(m, dU)
	a = m.M
	if dV == -1 {
		goto ag
	}
	bF = aK + 4
	if bF != 516 {
		aK = bF
		goto af
	}
	W = 0
	dW = m.G1
	bG = m.Env.PyLong_FromLong(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[439]))) = bG
	if bG == W {
		f = W
		g = at
		goto b
	}
	dX = m.G1
	bH = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[440]))) = bH
	if bH == 0 {
		f = W
		g = at
		goto b
	}
	dY = m.G1
	bI = m.Env.PyLong_FromLong(m, int32(20))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[441]))) = bI
	if bI == 0 {
		f = W
		g = at
		goto b
	}
	dZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dZ != 0 {
		goto g
	}
	d0 = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = d0
	bJ = 1
	X = m.Env.PyTuple_Pack(m, bJ, d)
	a = m.M
	if X == 0 {
		goto ah
	}
	bK = m.G1
	bL = Fn8520(m, 0, bK+764576, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[442]))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bM {
		bO = bL
		goto ai
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bN
	if bN != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aj:
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[442])))
	bO = d2
ai:
	if bO != 0 {
		goto ak
	}
ah:
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 != 0 {
		l = bJ
		goto c
	}
ak:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 != 0 {
		goto g
	}
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[443])))
	if d6 == 0 {
		goto al
	}
	aL = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[426])))
	d8 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[444])))
	d9 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[445])))
	ea = m.Env.PyObject_SetAttr(m, d7, d8, d9)
	a = m.M
	if ea < 0 {
		goto g
	}
al:
	aM = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aM == 0 {
		goto g
	}
	eb = m.G1
	ec = m.Env.PyDict_GetItemString(m, aM, eb+41407)
	a = m.M
	if ec != 0 {
		goto am
	}
	bP = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[426])))
	ee = m.Env.PyDict_SetItemString(m, aM, bP+41407, ed)
	a = m.M
	if ee < 0 {
		goto g
	}
am:
	v = m.G1
	aN = m.G9
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[446]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[447]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[448]))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[449]))) = v + 902660
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[450]))) = v + 902620
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[451]))) = v + 902564
	ef = Fn8521(m)
	a = m.M
	if ef < 0 {
		goto g
	}
	eg = Fn8522(m)
	a = m.M
	if eg < 0 {
		goto g
	}
	D = 1
	eh = Fn8523(m)
	a = m.M
	if 0 <= eh {
		goto an
	}
	f = D
	g = 1
	goto b
ab:
	dM = m.G1
	*(*int32)(unsafe.Add(a, uint32(dM+902180+aq+120))) = as
	bv = aI + br
	bw = aJ + 1
	if bw != 93 {
		aq = aq + 4
		aI = bv
		aJ = bw
		goto aa
	}
	goto ae
h:
	aV = 0
	aW = 1
	dh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dh {
		f = aV
		g = aW
		goto b
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = di
	if di != 0 {
		f = aV
		g = aW
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	f = aV
	g = aW
	goto b
c:
	f = 1
	g = l
	goto b
g:
	l = 1
	goto c
a:
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < dd {
		goto r
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = de
	if de != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if c == 0 {
		f = D
		g = b
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < df {
		f = D
		g = b
		goto b
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dg
	if dg != 0 {
		f = D
		g = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = D
	g = b
	goto b
e:
	db = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < db {
		l = q
		goto c
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dc
	if dc != 0 {
		l = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = q
	goto c
ag:
	f = 0
	g = at
	goto b
an:
	Y = m.G1
	h5 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = h6
	ei = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = ek
	K = Fn8524(m, d+48, 7)
	a = m.M
	if K == 0 {
		f = D
		g = 98
		goto b
	}
	bQ = 0
	bR = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[427])))
	em = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[457])))
	en = m.Env.PyDict_SetItem(m, el, em, K)
	a = m.M
	if !(bQ <= en) {
		b = 98
		e = K
		c = bQ
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		goto s
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bT
	if bT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	aO = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[427])))
	ep = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[458])))
	eq = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[459])))
	er = m.Env.PyDict_SetItem(m, eo, ep, eq)
	a = m.M
	if !(0 <= er) {
		f = D
		g = 103
		goto b
	}
	aP = m.G1
	h7 = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[455])))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = base.I64_rotl(h7, int64(32))
	es = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[460])))
	et = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[461])))
	s = Fn8525(m, es, d+48, 2, et, 1)
	a = m.M
	if s == 0 {
		l = 105
		goto c
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[455])))
	au = 105
	bW = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[454])))
	L = Fn8526(m, s, bW)
	a = m.M
	if L == 0 {
		b = au
		e = s
		c = 0
		goto a
	}
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[427])))
	ew = m.Env.PyDict_SetItem(m, ev, bW, L)
	a = m.M
	if ew < 0 {
		b = au
		e = s
		c = L
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		goto t
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	N = Fn8526(m, s, bV)
	a = m.M
	if N == 0 {
		b = au
		e = s
		c = 0
		goto a
	}
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[427])))
	ez = m.Env.PyDict_SetItem(m, ey, bV, N)
	a = m.M
	if ez < 0 {
		b = au
		e = s
		c = N
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bZ {
		goto u
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b0
	if b0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	b1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b1 {
		goto v
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b2
	if b2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	aQ = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[462])))
	b3 = 1
	eC = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[463])))
	E = Fn8525(m, eB, d+48, b3, eC, b3)
	a = m.M
	if E == 0 {
		l = 106
		goto c
	}
	b4 = 106
	eD = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[456])))
	O = Fn8526(m, E, b5)
	a = m.M
	if O == 0 {
		b = b4
		e = E
		c = 0
		goto a
	}
	eE = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[427])))
	eG = m.Env.PyDict_SetItem(m, eF, b5, O)
	a = m.M
	if eG < 0 {
		b = b4
		e = E
		c = O
		goto a
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b6 {
		goto w
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b7
	if b7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	b8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b8 {
		goto x
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b9
	if b9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	Z = 0
	eH = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[464])))
	P = Fn8525(m, eI, Z, Z, Z, Z)
	a = m.M
	if P == 0 {
		l = 107
		goto c
	}
	ca = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[427])))
	eK = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[464])))
	eL = m.Env.PyDict_SetItem(m, eJ, eK, P)
	a = m.M
	if !(0 <= eL) {
		b = 107
		e = P
		c = Z
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cb {
		goto y
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cc
	if cc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
y:
	cd = 109
	eM = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[456])))
	Q = Fn8527(m, eN)
	a = m.M
	if Q == 0 {
		l = cd
		goto c
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aR
	aS = m.G12
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aS
	eO = m.G11
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = eO
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ce
	eP = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[465])))
	if F == ce {
		goto ao
	}
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cf {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = cf + 1
ap:
	R = m.Env.PyObject_Vectorcall(m, Q, d+48|4, int32(-2147483648), F)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cg {
		goto z
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ch
	if ch != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	ci = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ci {
		goto A
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cj
	if cj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	if R == 0 {
		l = cd
		goto c
	}
	ck = 0
	cl = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[427])))
	eR = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[466])))
	eS = m.Env.PyDict_SetItem(m, eQ, eR, R)
	a = m.M
	if ck <= eS {
		goto aq
	}
	b = 109
	e = R
	c = ck
	goto a
d:
	c9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c9 {
		l = o
		goto c
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = da
	if da != 0 {
		l = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = o
	goto c
ao:
	o = 109
	p = Q
	goto d
aq:
	cm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cm {
		goto B
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cn
	if cn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
B:
	h = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if h == 0 {
		l = 119
		goto c
	}
	co = 0
	t = 119
	eT = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[467])))
	eV = m.G11
	eW = m.Env.PyDict_SetItem(m, h, eU, eV)
	a = m.M
	if eW < co {
		b = t
		e = h
		c = co
		goto a
	}
	cp = 0
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[468])))
	eZ = m.G12
	e0 = m.Env.PyDict_SetItem(m, h, eY, eZ)
	a = m.M
	if e0 < cp {
		b = t
		e = h
		c = cp
		goto a
	}
	cq = 0
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[469])))
	e3 = m.G12
	e4 = m.Env.PyDict_SetItem(m, h, e2, e3)
	a = m.M
	if e4 < cq {
		b = t
		e = h
		c = cq
		goto a
	}
	cr = 0
	e5 = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[470])))
	e7 = m.G12
	e8 = m.Env.PyDict_SetItem(m, h, e6, e7)
	a = m.M
	if e8 < cr {
		b = t
		e = h
		c = cr
		goto a
	}
	cs = 0
	e9 = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[471])))
	fb = m.G5
	fc = m.Env.PyDict_SetItem(m, h, fa, fb)
	a = m.M
	if fc < cs {
		b = t
		e = h
		c = cs
		goto a
	}
	ct = 0
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[472])))
	ff = m.G5
	fg = m.Env.PyDict_SetItem(m, h, fe, ff)
	a = m.M
	if fg < ct {
		b = t
		e = h
		c = ct
		goto a
	}
	cu = 0
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[473])))
	fj = m.G5
	fk = m.Env.PyDict_SetItem(m, h, fi, fj)
	a = m.M
	if fk < cu {
		b = t
		e = h
		c = cu
		goto a
	}
	cv = 0
	fl = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[474])))
	fn = m.G5
	fo = m.Env.PyDict_SetItem(m, h, fm, fn)
	a = m.M
	if fo < cv {
		b = t
		e = h
		c = cv
		goto a
	}
	aT = 0
	fp = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[475])))
	fr = m.G11
	fs = m.Env.PyDict_SetItem(m, h, fq, fr)
	a = m.M
	if fs < aT {
		b = t
		e = h
		c = aT
		goto a
	}
	aa = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[452])))
	fu = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[476])))
	fv = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[427])))
	fw = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[477])))
	w = Fn8528(m, aa+764480, ft, fu, fv, fw)
	a = m.M
	if w == 0 {
		b = t
		e = h
		c = aT
		goto a
	}
	fx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+68)) = h
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ab + 1
	if ab == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ab
	if ab != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	cw = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[427])))
	fz = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[452])))
	fA = m.Env.PyDict_SetItem(m, fy, fz, w)
	a = m.M
	if !(0 <= fA) {
		o = 119
		p = w
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cx {
		goto C
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cy
	if cy != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	i = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if i == 0 {
		l = 184
		goto c
	}
	u = 184
	fB = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[467])))
	fD = m.G11
	fE = m.Env.PyDict_SetItem(m, i, fC, fD)
	a = m.M
	if fE < 0 {
		o = u
		p = i
		goto d
	}
	fF = m.G1
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[468])))
	fH = m.G12
	fI = m.Env.PyDict_SetItem(m, i, fG, fH)
	a = m.M
	if fI < 0 {
		o = u
		p = i
		goto d
	}
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[469])))
	fL = m.G12
	fM = m.Env.PyDict_SetItem(m, i, fK, fL)
	a = m.M
	if fM < 0 {
		o = u
		p = i
		goto d
	}
	fN = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[470])))
	fP = m.G12
	fQ = m.Env.PyDict_SetItem(m, i, fO, fP)
	a = m.M
	if fQ < 0 {
		o = u
		p = i
		goto d
	}
	fR = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[471])))
	fT = m.G5
	fU = m.Env.PyDict_SetItem(m, i, fS, fT)
	a = m.M
	if fU < 0 {
		o = u
		p = i
		goto d
	}
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[472])))
	fX = m.G5
	fY = m.Env.PyDict_SetItem(m, i, fW, fX)
	a = m.M
	if fY < 0 {
		o = u
		p = i
		goto d
	}
	fZ = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[473])))
	f1 = m.G5
	f2 = m.Env.PyDict_SetItem(m, i, f0, f1)
	a = m.M
	if f2 < 0 {
		o = u
		p = i
		goto d
	}
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[474])))
	f5 = m.G5
	f6 = m.Env.PyDict_SetItem(m, i, f4, f5)
	a = m.M
	if f6 < 0 {
		o = u
		p = i
		goto d
	}
	f7 = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[475])))
	f9 = m.G11
	ga = m.Env.PyDict_SetItem(m, i, f8, f9)
	a = m.M
	if ga < 0 {
		o = u
		p = i
		goto d
	}
	ac = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[478])))
	gc = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[476])))
	gd = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[427])))
	ge = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[479])))
	x = Fn8528(m, ac+764496, gb, gc, gd, ge)
	a = m.M
	if x == 0 {
		o = u
		p = i
		goto d
	}
	gf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+68)) = i
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ad {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ad + 1
	if ad == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	cz = 0
	cA = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[427])))
	gh = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[478])))
	gi = m.Env.PyDict_SetItem(m, gg, gh, x)
	a = m.M
	if !(cz <= gi) {
		b = 184
		e = x
		c = cz
		goto a
	}
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	cD = 244
	gj = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[454])))
	ae = Fn8527(m, gk)
	a = m.M
	if ae == 0 {
		l = cD
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	S = Fn8529(m, ae, d+52, -2147483648, 0)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cE {
		goto E
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cF
	if cF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
E:
	if S == 0 {
		l = cD
		goto c
	}
	cG = 0
	cH = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[427])))
	gm = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[480])))
	gn = m.Env.PyDict_SetItem(m, gl, gm, S)
	a = m.M
	if !(cG <= gn) {
		b = 244
		e = S
		c = cG
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cI {
		goto F
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cJ
	if cJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	af = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[481])))
	gq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[476])))
	gr = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[427])))
	gs = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[482])))
	G = Fn8528(m, af+764512, gp, gq, gr, gs)
	a = m.M
	if G == 0 {
		l = 247
		goto c
	}
	gt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	cK = 0
	cL = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[427])))
	gv = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[481])))
	gw = m.Env.PyDict_SetItem(m, gu, gv, G)
	a = m.M
	if !(cK <= gw) {
		b = 247
		e = G
		c = cK
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cM {
		goto G
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cN
	if cN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		l = 277
		goto c
	}
	cO = 0
	y = 277
	gx = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[471])))
	gz = m.G5
	gA = m.Env.PyDict_SetItem(m, j, gy, gz)
	a = m.M
	if gA < cO {
		b = y
		e = j
		c = cO
		goto a
	}
	cP = 0
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[483])))
	gD = m.G5
	gE = m.Env.PyDict_SetItem(m, j, gC, gD)
	a = m.M
	if gE < cP {
		b = y
		e = j
		c = cP
		goto a
	}
	cQ = 0
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[484])))
	gH = m.G5
	gI = m.Env.PyDict_SetItem(m, j, gG, gH)
	a = m.M
	if gI < cQ {
		b = y
		e = j
		c = cQ
		goto a
	}
	cR = 0
	gJ = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[485])))
	gL = m.G5
	gM = m.Env.PyDict_SetItem(m, j, gK, gL)
	a = m.M
	if gM < cR {
		b = y
		e = j
		c = cR
		goto a
	}
	cS = 0
	gN = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[486])))
	gP = m.G5
	gQ = m.Env.PyDict_SetItem(m, j, gO, gP)
	a = m.M
	if gQ < cS {
		b = y
		e = j
		c = cS
		goto a
	}
	cT = 0
	gR = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[487])))
	gT = m.G5
	gU = m.Env.PyDict_SetItem(m, j, gS, gT)
	a = m.M
	if gU < cT {
		b = y
		e = j
		c = cT
		goto a
	}
	aU = 0
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[488])))
	gX = m.G5
	gY = m.Env.PyDict_SetItem(m, j, gW, gX)
	a = m.M
	if gY < aU {
		b = y
		e = j
		c = aU
		goto a
	}
	ag = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[453])))
	g0 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[476])))
	g1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[427])))
	g2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[489])))
	z = Fn8528(m, ag+764528, gZ, g0, g1, g2)
	a = m.M
	if z == 0 {
		b = y
		e = j
		c = aU
		goto a
	}
	g3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+68)) = j
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ah + 1
	if ah == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	if ah != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	cU = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[427])))
	g5 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[453])))
	g6 = m.Env.PyDict_SetItem(m, g4, g5, z)
	a = m.M
	if !(0 <= g6) {
		q = 277
		r = z
		goto e
	}
	cV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cV {
		goto H
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cW
	if cW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
H:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		l = 313
		goto c
	}
	A = 313
	g7 = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[471])))
	g9 = m.G5
	ha = m.Env.PyDict_SetItem(m, k, g8, g9)
	a = m.M
	if ha < 0 {
		q = A
		r = k
		goto e
	}
	hb = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[483])))
	hd = m.G5
	he = m.Env.PyDict_SetItem(m, k, hc, hd)
	a = m.M
	if he < 0 {
		q = A
		r = k
		goto e
	}
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[484])))
	hh = m.G5
	hi = m.Env.PyDict_SetItem(m, k, hg, hh)
	a = m.M
	if hi < 0 {
		q = A
		r = k
		goto e
	}
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[485])))
	hl = m.G5
	hm = m.Env.PyDict_SetItem(m, k, hk, hl)
	a = m.M
	if hm < 0 {
		q = A
		r = k
		goto e
	}
	hn = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[486])))
	hp = m.G5
	hq = m.Env.PyDict_SetItem(m, k, ho, hp)
	a = m.M
	if hq < 0 {
		q = A
		r = k
		goto e
	}
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[487])))
	ht = m.G5
	hu = m.Env.PyDict_SetItem(m, k, hs, ht)
	a = m.M
	if hu < 0 {
		q = A
		r = k
		goto e
	}
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[488])))
	hx = m.G5
	hy = m.Env.PyDict_SetItem(m, k, hw, hx)
	a = m.M
	if hy < 0 {
		q = A
		r = k
		goto e
	}
	ai = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[490])))
	hA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[476])))
	hB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[427])))
	hC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[491])))
	B = Fn8528(m, ai+764544, hz, hA, hB, hC)
	a = m.M
	if B == 0 {
		q = A
		r = k
		goto e
	}
	hD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+68)) = k
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aj {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aj + 1
	if aj == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	cX = 0
	cY = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[427])))
	hF = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[490])))
	hG = m.Env.PyDict_SetItem(m, hE, hF, B)
	a = m.M
	if !(cX <= hG) {
		b = 313
		e = B
		c = cX
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cZ {
		goto I
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = c0
	if c0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	ak = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[492])))
	hI = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[476])))
	hJ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[427])))
	hK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[493])))
	H = Fn8528(m, ak+764560, hH, hI, hJ, hK)
	a = m.M
	if H == 0 {
		l = 389
		goto c
	}
	hL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	c1 = 0
	c2 = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[427])))
	hN = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[492])))
	hO = m.Env.PyDict_SetItem(m, hM, hN, H)
	a = m.M
	if !(c1 <= hO) {
		b = 389
		e = H
		c = c1
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c3 {
		goto J
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c4
	if c4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
J:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		goto g
	}
	c5 = 0
	c6 = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[427])))
	hQ = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[494])))
	hR = m.Env.PyDict_SetItem(m, hP, hQ, T)
	a = m.M
	if !(c5 <= hR) {
		b = 1
		e = T
		c = c5
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c7 {
		goto f
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c8
	if c8 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto f
O:
	hZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hZ != 0 {
		goto f
	}
	h0 = m.G1
	h1 = m.G3
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	m.Env.PyErr_SetString(m, h2, h0+41402)
	a = m.M
	goto f
Q:
	dp = 0
	goto R
}
