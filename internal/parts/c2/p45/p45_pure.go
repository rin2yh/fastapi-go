//go:build !arm64 && !amd64

package p45

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p44"
	"unsafe"
)

func Fn3352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var by, jX, b, bc, de, ai, df, dg, X, q, jY, aj, dh, au, jZ, j0 int32
	var j1, di, aP, d, T, cq, c, f, e, U, j2, dj, j3, j4, j5, r int32
	var aQ, bd, dk, j6, j7, dl, dm, bz, dn, j8, do, cr, dp, dq, be, j9 int32
	var ka, kb, kc, cs, dr, ds, kd, ke, kf, bf, dt, ct, du, bg, dv, dw int32
	var D, dx, dy, kg, cu, aR, dz, dA, kh, ki, dB, dC, dD, dE, g, dF int32
	var dG, dH, h, dI, dJ, dK, dL, dM, kj, dN, kk, dO, kl, km, E, cv int32
	var dP, dQ, kn, ko, V, dR, cw, dS, dT, dU, bh, kp, kq, kr, ks, dV int32
	var dW, dX, dY, dZ, d0, kt, cx, ku, bi, d1, d2, kv, kw, kx, cy, cz int32
	var ky, d3, kz, d4, kA, kB, F, cA, d5, d6, kC, kD, W, d7, cB, d8 int32
	var d9, ea, bA, kE, kF, kG, kH, eb, ec, ed, ee, ef, eg, kI, kJ, u int32
	var eh, ei, ej, ek, el, em, en, kK, kL, bB, eo, ep, aS, eq, er, es int32
	var kM, kN, et, eu, ev, ew, bC, kO, ex, ey, ez, kP, cC, kQ, bj, eA int32
	var eB, kR, kS, kT, eC, cD, ak, kU, kV, bD, bE, eD, eE, eF, eG, bk int32
	var aT, eH, eI, eJ, bF, eK, eL, eM, eN, bG, eO, eP, eQ, eR, kW, cE int32
	var kX, bl, eS, eT, kY, kZ, k0, eU, cF, eV, al, k1, k2, bH, bI, eW int32
	var eX, eY, eZ, bm, e0, aU, e1, k3, k4, e2, v, e3, e4, e5, e6, am int32
	var an, k5, e7, e8, av, k6, e9, fa, k7, k8, fb, s, fc, k9, fd, fe int32
	var aw, ff, fg, fh, bJ, la, ax, fi, lb, bK, bL, fj, fk, fl, fm, bn int32
	var aV, fn, fo, cG, w, fp, fq, fr, fs, ft, fu, fv, bM, lc, cH, ay int32
	var ld, fw, cI, fx, cJ, fy, le, x, az, y, fz, fA, fB, fC, lf, cK int32
	var lg, bo, fD, fE, lh, li, lj, cL, ao, lk, ll, bN, cM, fF, fG, fH int32
	var fI, bp, aW, fJ, fK, lm, ln, fL, Y, fM, fN, fO, fP, fQ, lo, fR int32
	var fS, aA, lp, fT, fU, fV, t, lq, fW, fX, aB, fY, fZ, f0, bO, lr int32
	var aC, f1, ls, bP, cN, f2, f3, f4, f5, bq, aX, f6, f7, cO, z, f8 int32
	var f9, ga, gb, gc, gd, ge, bQ, lt, cP, aD, lu, gf, cQ, gg, cR, gh int32
	var lv, A, aE, B, gi, gj, cS, gk, lw, cT, lx, br, gl, gm, ly, lz int32
	var lA, cU, ap, lB, lC, bR, bS, gn, gp, gq, gr, bs, aY, gs, gt, gu int32
	var bt, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, lD int32
	var gJ, lE, gK, lF, bT, gL, gM, bU, gN, gO, gP, aZ, a0, a1, a2, lG int32
	var gQ, lH, lI, lJ, gR, lK, lL, lM, lN, H, gS, gT, gU, gV, lO, lP int32
	var lQ, lR, lS, cV, gW, gX, lT, cW, gY, bV, gZ, g0, g1, g2, g3, g4 int32
	var g5, g6, g7, g8, g9, ha, hb, bW, hc, hd, he, hf, hg, hh, hi, hj int32
	var hk, lU, lV, hl, lW, lX, lY, lZ, a3, hm, hn, ho, hp, hq, l3, l4 int32
	var hr, hs, l5, l6, C, bX, ht, hu, I, bY, hv, hw, bZ, hx, hy, hz int32
	var a4, a5, a6, a7, l7, hA, l8, l9, ma, hB, mb, mc, md, me, J, hC int32
	var hD, hE, hF, mf, mg, mh, mi, mj, cX, hG, hH, mk, cY, hI, b0, hJ int32
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, b1, hW, hX, hY int32
	var hZ, h0, h1, h2, h3, h4, ml, mm, h5, h6, h7, h8, h9, ia, ib, ic int32
	var mn, id, mo, ie, mp, mq, mr, ig, ms, mt, mu, mv, a8, ih, ii, ij int32
	var ik, il, cZ, G, c0, b2, Z, aF, mw, mx, im, my, c1, in, c2, io int32
	var c3, ip, b3, c4, iq, mz, mA, mB, ir, is, aa, it, iu, iv, iw, mC int32
	var ix, mD, iy, mE, mF, aG, mG, mH, c5, iz, iA, iB, iC, iD, K, iE int32
	var iF, b4, iG, mI, mJ, iH, iI, iJ, aH, iK, iL, mK, mL, bu, iM, iN int32
	var bv, mM, mN, mO, a9, bw, iO, iP, c6, c7, iQ, iR, b5, aq, aI, b6 int32
	var iS, ba, iT, iU, iV, iW, iX, iY, bx, mP, iZ, mQ, i0, mR, mS, L int32
	var i1, i2, mT, mU, bb, i3, c8, i4, i5, i6, mV, mW, i7, b7, b8, i8 int32
	var i9, ja, jb, jc, jd, c9, je, jf, b9, ca, cb, cc, cd, N, O, P int32
	var Q, jg, jh, ji, jj, jk, jl, jm, jn, jo, jp, jq, da, db, ar, as int32
	var i, j, k, l, n, o, p, jr, js, jt, ju, mX, jv, jw, mY, mZ int32
	var m0, dc, jx, ab, ac, R, at, S, ad, ae, af, ag, ah, ce, jy, jz int32
	var jA, jB, cf, jC, jD, jE, jF, cg, jG, jH, jI, dd, ch, ci, cj, ck int32
	var cl, cm, cn, co, jJ, jK, aJ, aK, cp, aL, aM, aN, aO, jL, jM, jN int32
	var jO, jP, jQ, jR, jS, jT, jU, jV, jW int32
	_, _, _ = kc, kf, m0
	by = 0
	jX = m.G0
	b = jX - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = by
	bc = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	de = 457
	if bc != 0 {
		goto bE
	}
	ai = 0
	ab = ai
	ac = ai
	R = by
	at = de
	S = ai
	ad = ai
	ae = ai
	af = ai
	ag = ai
	ah = ai
e:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ce == 0 {
		goto k
	}
	jy = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jy {
		goto k
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jz
	if jz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
k:
	if S == 0 {
		goto l
	}
	jA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jA {
		goto l
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jB
	if jB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cf == 0 {
		goto m
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jC {
		goto m
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jD
	if jD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
m:
	if R == 0 {
		goto n
	}
	jE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jE {
		goto n
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jF
	if jF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
n:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cg == 0 {
		goto o
	}
	jG = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jG {
		goto o
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jH
	if jH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
o:
	jI = m.G1
	Fn3186(m, jI+50074, at, jI+2222)
	a = m.M
	dd = 0
	if ah == dd {
		aJ = ab
		aK = ac
		cp = dd
		aL = ad
		aM = ae
		aN = af
		aO = ag
		goto p
	}
	ch = ab
	ci = ac
	cj = dd
	ck = ad
	cl = ae
	cm = af
	cn = ag
	co = ah
bF:
	jJ = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jJ {
		aJ = ch
		aK = ci
		cp = cj
		aL = ck
		aM = cl
		aN = cm
		aO = cn
		goto p
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jK
	if jK != 0 {
		aJ = ch
		aK = ci
		cp = cj
		aL = ck
		aM = cl
		aN = cm
		aO = cn
		goto p
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	aJ = ch
	aK = ci
	cp = cj
	aL = ck
	aM = cl
	aN = cm
	aO = cn
p:
	if aO == 0 {
		goto q
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jL {
		goto q
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jM
	if jM != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
q:
	if aK == 0 {
		goto r
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < jN {
		goto r
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jO
	if jO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
r:
	if aN == 0 {
		goto s
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jP {
		goto s
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jQ
	if jQ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
s:
	if aJ == 0 {
		goto t
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jR {
		goto t
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jS
	if jS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
t:
	if aM == 0 {
		goto u
	}
	jT = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jT {
		goto u
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jU
	if jU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
u:
	if aL == 0 {
		goto v
	}
	jV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jV {
		goto v
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jW
	if jW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
v:
	m.G0 = b + 64
	return cp
bE:
	df = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < df {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = df + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(bc)+16)) = l1
	dg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dg {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dg + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(bc)+20)) = l0
	X = 0
	q = m.Env.PyList_New(m, int32(1))
	a = m.M
	if q == X {
		ab = X
		ac = X
		R = by
		at = de
		S = X
		ad = X
		ae = X
		af = X
		ag = X
		ah = X
		goto e
	}
	jY = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(jY))) = bc
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	dh = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if dh == aj {
		jh = aj
		ji = aj
		jj = aj
		jk = aj
		jl = aj
		jm = aj
		goto aw
	}
	au = b + 44
	jZ = m.G5
	j0 = m.G21
	j1 = m.G22
	di = base.B2i32(l2 == j1)
	aP = 0
	d = aP
	T = aP
	cq = dh
	c = aP
	f = aP
	e = aP
	U = aP
bI:
	j2 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if cq <= j2>>1 {
		goto bJ
	}
	dj = cq + -1
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dj
	j3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3+dj<<2)))
	r = j4
bK:
	aQ = 0
	bd = 459
	if r == aQ {
		jx = aQ
		goto ax
	}
	dk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	j6 = m.G29
	if dk == j6 {
		goto bL
	}
	j7 = m.G28
	if dk != j7 {
		goto bM
	}
	dl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dl != 2 {
		be = dl
		goto ay
	}
	dm = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < dn {
		do = dm
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = dn + 1
	j8 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	do = j8
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bz
	cr = *(*int32)(unsafe.Add(a, uint32(do)+4))
	dp = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dp {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dp + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cr
	bg = bz
az:
	dv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dv {
		g = bg
		goto i
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dw
	if dw == 0 {
		dD = r
		dE = bg
		goto aA
	}
	g = bg
i:
	if U == 0 {
		goto w
	}
	dF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dF {
		goto w
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dG
	if dG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dH
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if T == dH {
		goto x
	}
	dI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dI {
		goto x
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dJ
	if dJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if di|(base.B2i32(l2 == j0)|base.B2i32(l2 == jZ)) != 0 {
		dM = di
		goto aB
	}
	dK = 0
	dL = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if dK <= dL {
		dM = dL
		goto aB
	}
	i = d
	j = 0
	k = 460
	l = dK
	n = c
	o = f
	p = e
a:
	ab = i
	ac = h
	R = j
	at = k
	S = l
	ad = n
	ae = o
	af = p
	ag = g
	ah = q
	goto e
ax:
	ab = d
	ac = T
	R = jx
	at = bd
	S = 0
	ad = c
	ae = f
	af = e
	ag = U
	ah = q
	goto e
y:
	ab = d
	ac = T
	R = dc
	at = bd
	S = r
	ad = c
	ae = f
	af = e
	ag = U
	ah = q
	goto e
aC:
	js = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < js {
		goto aD
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jt
	if jt != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aD:
	ju = 0
	mX = Fn3272(m)
	a = m.M
	if mX != 0 {
		jx = ju
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jr
	jv = m.G1
	if aR != 0 {
		goto bP
	}
	jw = 27185
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jv + jw
	mY = m.G17
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_Format(m, mZ, jv+52540, b+32)
	a = m.M
	ab = d
	ac = T
	R = ju
	at = bd
	S = 0
	ad = c
	ae = f
	af = e
	ag = U
	ah = q
	goto e
d:
	i = d
	j = ar
	k = as
	l = 0
	n = c
	o = f
	p = e
	goto a
z:
	i = d
	j = 0
	k = da
	l = db
	n = c
	o = f
	p = e
	goto a
aw:
	jn = m.G5
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < jo {
		jq = jn
		goto bR
	}
	jp = m.G5
	*(*int32)(unsafe.Add(a, uint32(jp))) = jo + 1
	jq = jp
bR:
	ch = jh
	ci = ji
	cj = jq
	ck = jj
	cl = jk
	cm = jl
	cn = jm
	co = q
	goto bF
bS:
	jh = N
	ji = h
	jj = O
	jk = P
	jl = Q
	jm = g
	goto aw
bJ:
	j5 = Fn3339(m, q)
	a = m.M
	r = j5
	goto bK
aA:
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
	g = dE
	goto i
bM:
	D = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if D == 0 {
		dc = aQ
		goto y
	}
	dx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dx {
		goto aE
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dy
	if dy != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aE:
	kg = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(kg)+112))
	aR = m.T0[cu].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aR
	if aR != 0 {
		goto bT
	}
	jr = 0
	goto aC
bU:
	bf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bf
	dt = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dt {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dt + 1
bV:
	ct = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ct
	du = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < du {
		bg = bf
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = du + 1
	bg = bf
	goto az
ay:
	if be < 3 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	j9 = m.G1
	ka = m.G17
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_Format(m, kb, j9+122329, b)
	a = m.M
	ab = d
	ac = T
	R = aQ
	at = bd
	S = r
	ad = c
	ae = f
	af = e
	ag = U
	ah = q
	goto e
bL:
	dq = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dq == 2 {
		goto bU
	}
	be = dq
	goto ay
bW:
	cs = 0
	if be < cs {
		dc = cs
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = be
	dr = m.G1
	if be != 0 {
		goto bX
	}
	ds = 27185
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dr + ds
	kd = m.G17
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, dr+52540, b+16)
	a = m.M
	dc = cs
	goto y
bX:
	ds = 122704
	goto bY
bT:
	dz = m.T0[cu].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dz
	if dz == 0 {
		jr = 1
		goto aC
	}
	dA = 0
	kh = m.T0[cu].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	ki = Fn3270(m, kh)
	a = m.M
	if !(dA <= ki) {
		ab = d
		ac = T
		R = D
		at = bd
		S = dA
		ad = c
		ae = f
		af = e
		ag = U
		ah = q
		goto e
	}
	dB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dB {
		g = aR
		goto i
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dC
	if dC != 0 {
		g = aR
		goto i
	}
	dD = D
	dE = aR
	goto aA
aB:
	if dM != 0 {
		goto aF
	}
	kj = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[0])))
	kk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(kk)+72))
	if dO == 0 {
		goto bZ
	}
	kl = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, g, dN)
	a = m.M
	E = kl
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	cv = 460
	if E == 0 {
		ar = aQ
		as = cv
		goto d
	}
	dP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dP {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = dP + 1
b1:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dQ
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	V = m.Env.PyObject_VectorcallMethod(m, ko, b+40, int32(-2147483647), dQ)
	a = m.M
	dR = *(*int32)(unsafe.Add(a, uint32(E)))
	if dR < 1073741824 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
A:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	if V == bh {
		da = cv
		db = bh
		goto z
	}
	kp = m.G22
	if V == kp {
		goto aG
	}
	kq = m.G21
	if V == kq {
		goto aG
	}
	kr = m.G5
	if V != kr {
		goto b3
	}
aG:
	ks = m.G22
	dW = base.B2i32(V == ks)
b4:
	dX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dX {
		goto aH
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dY
	if dY != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aH:
	if dW == 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	dZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dZ {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = dZ + 1
b5:
	d0 = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[2])))
	cx = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[3])))
	ku = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, kt, cx, ku)
	a = m.M
	if bi == 0 {
		goto b6
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < d1 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = d1 + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	aH = bi
b8:
	iK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iK {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = iK + 1
b9:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iL
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	bu = m.Env.PyObject_VectorcallMethod(m, mL, b+40, int32(-2147483647), iL)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iM {
		goto aI
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iN
	if iN != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aI:
	bv = 461
	if bu == 0 {
		da = bv
		db = bh
		goto z
	}
	mM = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	mN = m.G27
	if mM == mN {
		goto ca
	}
	mO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b5 = au
	aq = 0
	aI = mO
	b6 = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aq
	iS = 0
	ba = Fn3185(m, aI, b5, b6, iS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ba
	if aq == iS {
		goto C
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iT {
		goto C
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iU
	if iU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
C:
	iV = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < iV {
		goto aJ
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = iW
	if iW != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aJ:
	iX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < iX {
		goto aK
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iY
	if iY != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aK:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bx
	if ba == bx {
		ar = bx
		as = bv
		goto d
	}
	mP = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[0])))
	mQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(mQ)+72))
	if i0 == 0 {
		goto cb
	}
	mR = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, g, iZ)
	a = m.M
	L = mR
cc:
	if L == 0 {
		ar = bx
		as = bv
		goto d
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < i1 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = i1 + 1
cd:
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i2
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	bb = m.Env.PyObject_VectorcallMethod(m, mU, b+40, int32(-2147483647), i2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	i3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < i3 {
		goto D
	}
	c8 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c8
	if c8 != 0 {
		i5 = c8
		goto ce
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	i4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < i4 {
		goto D
	}
	i5 = i4
ce:
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = i6
	if i6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
D:
	if bb == 0 {
		ar = bx
		as = bv
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[6])))
	i7 = 0
	b7 = m.Env.PyObject_VectorcallMethod(m, mW, b+40, int32(-2147483645), i7)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b8 == i7 {
		goto E
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < i8 {
		goto E
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = i9
	if i9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ja = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ja {
		goto aL
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jb
	if jb != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	jc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jc {
		goto aM
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jd
	if jd != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aM:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c9
	if b7 == c9 {
		ar = c9
		as = bv
		goto d
	}
	je = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < je {
		N = d
		O = c
		P = f
		Q = e
		goto b
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jf
	if jf != 0 {
		N = d
		O = c
		P = f
		Q = e
		goto b
	}
	b9 = d
	ca = b7
	cb = c
	cc = f
	cd = e
F:
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	N = b9
	O = cb
	P = cc
	Q = cd
b:
	jg = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if jg != 0 {
		d = N
		T = h
		cq = jg
		c = O
		f = P
		e = Q
		U = g
		goto bI
	}
	goto bS
aF:
	ky = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[0])))
	kz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(kz)+72))
	if d4 == 0 {
		goto cf
	}
	kA = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, g, d3)
	a = m.M
	F = kA
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	cA = 462
	if F == 0 {
		ar = aQ
		as = cA
		goto d
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d5 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = d5 + 1
ch:
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d6
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
	W = m.Env.PyObject_VectorcallMethod(m, kD, b+40, int32(-2147483647), d6)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if d7 < 1073741824 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
G:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bA
	if W == bA {
		ar = bA
		as = cA
		goto d
	}
	kE = m.G22
	if W == kE {
		goto aN
	}
	kF = m.G21
	if W == kF {
		goto aN
	}
	kG = m.G5
	if W != kG {
		goto cj
	}
aN:
	kH = m.G22
	ec = base.B2i32(W == kH)
ck:
	ed = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ed {
		goto aO
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ee
	if ee != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aO:
	if ec == 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	ef = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ef {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ef + 1
cm:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eg
	kI = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	u = m.Env.PyObject_VectorcallMethod(m, kJ, b+40, int32(-2147483647), eg)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eh {
		goto aP
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ei
	if ei != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aP:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ej
	if u != 0 {
		goto cn
	}
	i = d
	j = ej
	k = 463
	l = 0
	n = c
	o = f
	p = e
	goto a
bZ:
	km = m.Env.PyObject_GetAttr(m, g, dN)
	a = m.M
	E = km
	goto b0
b2:
	cw = dR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cw
	if cw == 0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dT = cw
cp:
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dU
	if dU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto A
co:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dS {
		goto A
	}
	dT = dS
	goto cp
b3:
	dV = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if 0 <= dV {
		dW = dV
		goto b4
	}
	i = d
	j = 0
	k = cv
	l = V
	n = c
	o = f
	p = e
	goto a
b6:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto aQ
	}
	kv = m.G13
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = m.Env.PyErr_GivenExceptionMatches(m, d2, kw)
	a = m.M
	if kx != 0 {
		goto cq
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cy
	i = d
	j = cy
	k = 461
	l = cy
	n = c
	o = f
	p = e
	goto a
aQ:
	cz = Fn3193(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cz
	if cz != 0 {
		aH = cz
		goto b8
	}
	i = d
	j = 0
	k = 461
	l = bh
	n = c
	o = f
	p = e
	goto a
cq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aQ
cf:
	kB = m.Env.PyObject_GetAttr(m, g, d3)
	a = m.M
	F = kB
	goto cg
ci:
	cB = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cB
	if cB == 0 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	d9 = cB
cs:
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ea
	if ea != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto G
cr:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < d8 {
		goto G
	}
	d9 = d8
	goto cs
cj:
	eb = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if eb < 0 {
		da = cA
		db = W
		goto z
	}
	ec = eb
	goto ck
H:
	Z = d
	aF = c0
ct:
	if b2 != 0 {
		goto cu
	}
	mw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	mx = m.G28
	im = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if mw != mx {
		goto cv
	}
	if im <= aF {
		goto j
	}
	my = *(*int32)(unsafe.Add(a, uint32(G)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(my+aF<<2)))
	in = *(*int32)(unsafe.Add(a, uint32(c1)))
	if in < 1073741824 {
		c3 = c1
		ip = in
		goto aR
	}
	b3 = c1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b3
	aa = b3
	it = aF + 1
cw:
	if Z == 0 {
		goto I
	}
	iu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iu {
		goto I
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iv
	if iv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	iw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iw {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = iw + 1
cx:
	mC = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[8])))
	mD = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(mD)+72))
	if iy == 0 {
		goto cy
	}
	mE = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, aa, ix)
	a = m.M
	aG = mE
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG
	if aG == 0 {
		iJ = aS
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aG
	mG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	c5 = m.Env.PyObject_VectorcallMethod(m, mH, b+40, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c5
	iz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iz {
		goto aU
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iA
	if iA != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	iB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iB {
		goto aV
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iC
	if iC != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aV:
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iD
	if c5 == iD {
		goto J
	}
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	if K == 0 {
		goto J
	}
	iE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iE {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = iE + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = c5
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	iF = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if iF <= b4 {
		goto aW
	}
	if b4 <= iF>>1 {
		goto aW
	}
	iG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iG {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = iG + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b4 + 1
	mI = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(mI+b4<<2))) = K
cC:
	iH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iH {
		goto aX
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iI
	if iI != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	Z = aa
	aF = it
	goto ct
cl:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ey
	ez = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[2])))
	cC = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[10])))
	kQ = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, kP, cC, kQ)
	a = m.M
	if bj == ey {
		goto cD
	}
	eA = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < eA {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = eA + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bj
	ak = bj
cF:
	kU = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	kV = m.G27
	if kU == kV {
		goto cG
	}
	bk = ak
	aT = 0
	eH = -2147483646
	eI = au
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aT
	eJ = 0
	bF = Fn3185(m, bk, eI, eH, eJ)
	a = m.M
	if aT == eJ {
		goto K
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eK {
		goto K
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eL
	if eL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < eM {
		goto aY
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = eN
	if eN != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aY:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG
	if bF == bG {
		cZ = bG
		goto L
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eO {
		goto aZ
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = eP
	if eP != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
aZ:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eQ
	eR = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[2])))
	cE = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[11])))
	kX = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, kW, cE, kX)
	a = m.M
	if bl == eQ {
		goto cI
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eS {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = eS + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	al = bl
cK:
	k1 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	k2 = m.G27
	if k1 == k2 {
		goto cL
	}
	bm = al
	e0 = -2147483646
	aU = 0
	e1 = au
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aU
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k4
	e2 = 0
	v = Fn3185(m, bm, e1, e0, e2)
	a = m.M
	if aU == e2 {
		goto M
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e3 {
		goto M
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = e4
	if e4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < e5 {
		goto a0
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = e6
	if e6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a0:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	an = 469
	if v == am {
		ar = am
		as = an
		goto d
	}
	k5 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[13])))
	av = m.Env.X_PyType_Lookup(m, e7, e8)
	a = m.M
	if av == 0 {
		goto cN
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(k6)+136))
	if e9 != 0 {
		goto cO
	}
	fa = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fa {
		s = av
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fa + 1
	s = av
a1:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fc
	k9 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[14])))
	aw = m.Env.X_PyType_Lookup(m, fd, fe)
	a = m.M
	if aw == fc {
		goto cP
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+136))
	if fg != 0 {
		goto cQ
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fh {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fh + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	ax = aw
	fi = ff
cS:
	lb = m.G27
	if fi == lb {
		goto cT
	}
	bn = ax
	aV = 0
	fn = -2147483648
	fo = au
cU:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aV
	w = Fn3185(m, bn, fo, fn, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	if aV == cG {
		goto N
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fp {
		goto N
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fq
	if fq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fr {
		goto a2
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fs
	if fs != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
a2:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ft
	if w == ft {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	fu = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fu {
		goto a3
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fv
	if fv != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a3:
	bM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lc = *(*int32)(unsafe.Add(a, uint32(bM)+92))
	cH = lc
cV:
	ay = *(*int32)(unsafe.Add(a, uint32(cH)))
	if ay == 0 {
		goto cW
	}
	ld = m.G5
	if ay != ld {
		goto cX
	}
cW:
	fw = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	if fw != 0 {
		cH = fw
		goto cV
	}
	cI = 0
	x = cI
	az = cI
	y = cI
cY:
	if f == 0 {
		goto P
	}
	fz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fz {
		goto P
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fA
	if fA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fB
	fC = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[2])))
	cK = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[11])))
	lg = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, lf, cK, lg)
	a = m.M
	if bo == fB {
		goto cZ
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fD {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fD + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	ao = bo
c1:
	lk = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	ll = m.G27
	if lk == ll {
		goto c2
	}
	bp = ao
	aW = 0
	fJ = au
	fK = -2147483646
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aW
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ln
	fL = 0
	Y = Fn3185(m, bp, fJ, fK, fL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	if aW == fL {
		goto Q
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fM {
		goto Q
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fN
	if fN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
Q:
	fO = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fO {
		goto a4
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fP
	if fP != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a4:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fQ
	if Y == fQ {
		I = c
		goto f
	}
	lo = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[13])))
	aA = m.Env.X_PyType_Lookup(m, fR, fS)
	a = m.M
	if aA == 0 {
		goto c4
	}
	lp = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(lp)+136))
	if fT != 0 {
		goto c5
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fU {
		t = aA
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fU + 1
	t = aA
a5:
	lq = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[14])))
	aB = m.Env.X_PyType_Lookup(m, fW, fX)
	a = m.M
	if aB == 0 {
		goto c6
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+136))
	if fZ != 0 {
		goto c7
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < f0 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = f0 + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = aB
	f1 = fY
c9:
	ls = m.G27
	if f1 == ls {
		goto da
	}
	bq = aC
	aX = 0
	f6 = -2147483648
	f7 = au
db:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aX
	z = Fn3185(m, bq, f7, f6, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	if aX == cO {
		goto R
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < f8 {
		goto R
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f9
	if f9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
R:
	ga = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ga {
		goto a6
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gb
	if gb != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a6:
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gc
	if z == gc {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	gd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gd {
		goto a7
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ge
	if ge != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	bQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lt = *(*int32)(unsafe.Add(a, uint32(bQ)+92))
	cP = lt
dc:
	aD = *(*int32)(unsafe.Add(a, uint32(cP)))
	if aD == 0 {
		goto dd
	}
	lu = m.G5
	if aD != lu {
		goto de
	}
dd:
	gf = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	if gf != 0 {
		cP = gf
		goto dc
	}
	cQ = 0
	A = cQ
	aE = cQ
	B = cQ
df:
	if c == 0 {
		goto T
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gi {
		goto T
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gj
	if gj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cS
	gk = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[2])))
	cT = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[16])))
	lx = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, lw, cT, lx)
	a = m.M
	if br == cS {
		goto dg
	}
	gl = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gl {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = gl + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = br
	ap = br
di:
	lB = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	lC = m.G27
	if lB == lC {
		goto dj
	}
	bs = ap
	aY = 0
	gs = -2147483646
	gt = au
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aY
	gu = 0
	bt = Fn3185(m, bs, gt, gs, gu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bt
	if aY == gu {
		goto U
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gv {
		goto U
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = gw
	if gw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	gx = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gx {
		goto a8
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gy
	if gy != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a8:
	gz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gz
	if bt == gz {
		goto dl
	}
	gA = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < gA {
		goto a9
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = gB
	if gB != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
a9:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gC
	if B == gC {
		goto V
	}
	gD = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gD {
		goto V
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gE
	if gE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	if aE == 0 {
		goto W
	}
	gF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gF {
		goto W
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gG
	if gG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
W:
	if A == 0 {
		goto X
	}
	gH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gH {
		goto X
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gI
	if gI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
X:
	lD = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[17])))
	lE = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(lE)+64))
	if gK != 0 {
		goto dm
	}
	lF = m.Env.PyObject_Call(m, t, gJ, int32(0))
	a = m.M
	a3 = lF
ba:
	hm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hm {
		goto bb
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hn
	if hn != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bb:
	if a3 != 0 {
		goto dn
	}
	C = z
c:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bX == 0 {
		I = C
		goto f
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ht {
		I = C
		goto f
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hu
	if hu != 0 {
		I = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
	I = C
f:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bY == 0 {
		goto Y
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hv {
		goto Y
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hw
	if hw != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
Y:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bZ == 0 {
		goto Z
	}
	hx = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hx {
		goto Z
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hy
	if hy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
Z:
	hz = m.G1
	Fn3186(m, hz+50074, 470, hz+2222)
	a = m.M
	Fn3294(m, bM, b+52, b+60, b+56)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6
	a7 = m.Env.PyTuple_FromArray(m, b+40, int32(3))
	a = m.M
	if a7 == 0 {
		goto aa
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(l7)+64))
	if hA != 0 {
		goto do
	}
	l8 = m.Env.PyObject_Call(m, s, a7, int32(0))
	a = m.M
	J = l8
bc:
	hC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hC {
		goto bd
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hD
	if hD != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bd:
	hE = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hE {
		goto be
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hF
	if hF != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
be:
	if J == 0 {
		goto aa
	}
	mf = m.G22
	if J == mf {
		goto bf
	}
	mg = m.G21
	if J == mg {
		goto bf
	}
	mh = m.G5
	if J != mh {
		goto dp
	}
bf:
	mi = m.G22
	cX = base.B2i32(J == mi)
dq:
	hG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hG {
		goto bg
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hH
	if hH != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bg:
	if cX < 0 {
		goto aa
	}
	if cX != 0 {
		goto dr
	}
	mk = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3209(m, mk, a4, a5, a6)
	a = m.M
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cY
aa:
	hI = *(*int32)(unsafe.Add(a, uint32(bM)+92))
	b0 = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = az
	if b0 == 0 {
		goto ab
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hJ {
		goto ab
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hK
	if hK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ab:
	if y == 0 {
		goto ac
	}
	hL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hL {
		goto ac
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hM
	if hM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	if x != 0 {
		goto ds
	}
ad:
	i = d
	j = 0
	k = an
	l = 0
	n = I
	o = w
	p = e
	goto a
cn:
	if e == 0 {
		goto ae
	}
	ek = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ek {
		goto ae
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = el
	if el != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	em = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < em {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = em + 1
dt:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = en
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	bB = m.Env.PyObject_VectorcallMethod(m, kL, b+40, int32(-2147483647), en)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eo {
		goto bh
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ep
	if ep != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bh:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	if bB == 0 {
		i = d
		j = aS
		k = 464
		l = 0
		n = c
		o = f
		p = u
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eq {
		goto bi
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = er
	if er != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bi:
	es = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kM = m.G28
	if es == kM {
		goto du
	}
	kN = m.G29
	if es != kN {
		goto dv
	}
du:
	et = 0
	eu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eu {
		G = u
		c0 = et
		b2 = et
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eu + 1
	ev = 0
	G = u
	c0 = ev
	b2 = ev
	goto H
dv:
	ew = 465
	bC = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if bC == 0 {
		i = d
		j = aS
		k = ew
		l = 0
		n = c
		o = f
		p = u
		goto a
	}
	kO = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(kO)+112))
	if ex != 0 {
		G = bC
		c0 = -1
		b2 = ex
		goto H
	}
	i = d
	j = aS
	k = ew
	l = bC
	n = c
	o = f
	p = u
	goto a
L:
	i = d
	j = cZ
	k = 468
	l = 0
	n = c
	o = f
	p = e
	goto a
cD:
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto bj
	}
	kR = m.G13
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.Env.PyErr_GivenExceptionMatches(m, eB, kS)
	a = m.M
	if kT != 0 {
		goto dw
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eC
	cZ = eC
	goto L
bj:
	cD = Fn3193(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cD
	if cD == 0 {
		cZ = bA
		goto L
	}
	ak = cD
	goto cF
dw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bj
cG:
	bD = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eD {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eD + 1
dx:
	eE = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eE {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eE + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bE
	eF = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eF {
		goto bk
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eG
	if eG != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bk:
	bk = bE
	aT = bD
	eH = 3
	eI = b + 40
	goto cH
cI:
	eT = m.Env.PyErr_Occurred(m)
	a = m.M
	if eT == 0 {
		goto bl
	}
	kY = m.G13
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	k0 = m.Env.PyErr_GivenExceptionMatches(m, eT, kZ)
	a = m.M
	if k0 != 0 {
		goto dz
	}
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eU
	eV = eU
dA:
	i = d
	j = eV
	k = 469
	l = 0
	n = c
	o = f
	p = e
	goto a
bl:
	cF = Fn3193(m, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cF
	if cF != 0 {
		al = cF
		goto cK
	}
	eV = bG
	goto dA
dz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bl
cL:
	bH = *(*int32)(unsafe.Add(a, uint32(al)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(al)+8))
	eW = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eW {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eW + 1
dB:
	eX = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eX {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eX + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bI
	eY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eY {
		goto bm
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eZ
	if eZ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bm:
	bm = bI
	e0 = 3
	aU = bH
	e1 = b + 40
	goto cM
cO:
	fb = m.T0[e9].(func(*base.Module, int32, int32, int32) int32)(m, av, v, e7)
	a = m.M
	if fb == 0 {
		i = d
		j = am
		k = an
		l = v
		n = c
		o = f
		p = e
		goto a
	}
	s = fb
	goto a1
cN:
	k7 = m.G4
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	m.Env.PyErr_SetObject(m, k8, e8)
	a = m.M
	i = d
	j = am
	k = an
	l = v
	n = c
	o = f
	p = e
	goto a
g:
	if y == 0 {
		goto af
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h7 {
		goto af
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = h8
	if h8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	if az == 0 {
		goto ag
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h9 {
		goto ag
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ia
	if ia != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ag:
	if x == 0 {
		goto ah
	}
	ib = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ib {
		goto ah
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ic
	if ic != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ah:
	mn = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[17])))
	mo = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(mo)+64))
	if ie != 0 {
		goto dD
	}
	mp = m.Env.PyObject_Call(m, s, id, int32(0))
	a = m.M
	a8 = mp
bn:
	ih = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ih {
		goto bo
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ii
	if ii != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bo:
	if a8 != 0 {
		goto dE
	}
	ij = 0
	i = d
	j = ij
	k = an
	l = ij
	n = z
	o = w
	p = e
	goto a
O:
	h5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < h5 {
		i = d
		j = am
		k = an
		l = v
		n = c
		o = f
		p = e
		goto a
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = h6
	if h6 != 0 {
		i = d
		j = am
		k = an
		l = v
		n = c
		o = f
		p = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = d
	j = am
	k = an
	l = v
	n = c
	o = f
	p = e
	goto a
cP:
	ml = m.G4
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	m.Env.PyErr_SetObject(m, mm, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	goto O
cQ:
	bJ = m.T0[fg].(func(*base.Module, int32, int32, int32) int32)(m, aw, v, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bJ
	if bJ == 0 {
		goto O
	}
	la = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ax = bJ
	fi = la
	goto cS
cT:
	bK = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	fj = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fj {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fj + 1
dF:
	fk = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fk {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fk + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bL
	fl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fl {
		goto bp
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fm
	if fm != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bp:
	bn = bL
	aV = bK
	fn = 1
	fo = b + 40
	goto cU
cX:
	fx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fx {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fx + 1
dH:
	cJ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < fy {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fy + 1
dI:
	le = m.Env.PyException_GetTraceback(m, ay)
	a = m.M
	x = le
	az = ay
	y = cJ
	goto cY
cZ:
	fE = m.Env.PyErr_Occurred(m)
	a = m.M
	if fE == 0 {
		goto dJ
	}
	lh = m.G13
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_GivenExceptionMatches(m, fE, li)
	a = m.M
	if lj == 0 {
		I = c
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dJ:
	cL = Fn3193(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cL
	if cL == 0 {
		I = c
		goto f
	}
	ao = cL
	goto c1
c2:
	bN = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < fF {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = fF + 1
dK:
	fG = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fG {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = fG + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bN
	fH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fH {
		goto bq
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fI
	if fI != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bq:
	bp = bN
	aW = cM
	fJ = b + 40
	fK = 3
	goto c3
c4:
	l5 = m.G4
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	m.Env.PyErr_SetObject(m, l6, fS)
	a = m.M
	C = c
	goto c
c5:
	fV = m.T0[fT].(func(*base.Module, int32, int32, int32) int32)(m, aA, Y, fR)
	a = m.M
	if fV == 0 {
		C = c
		goto c
	}
	t = fV
	goto a5
S:
	hr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hr {
		C = c
		goto c
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hs
	if hs != 0 {
		C = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	C = c
	goto c
c6:
	l3 = m.G4
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	m.Env.PyErr_SetObject(m, l4, fX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	goto S
c7:
	bO = m.T0[fZ].(func(*base.Module, int32, int32, int32) int32)(m, aB, Y, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bO
	if bO == 0 {
		goto S
	}
	lr = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	aC = bO
	f1 = lr
	goto c9
da:
	bP = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < f2 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = f2 + 1
dM:
	f3 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < f3 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = f3 + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bP
	f4 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < f4 {
		goto br
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = f5
	if f5 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
br:
	bq = bP
	aX = cN
	f6 = 1
	f7 = b + 40
	goto db
de:
	gg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gg {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = gg + 1
dO:
	cR = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < gh {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = gh + 1
dP:
	lv = m.Env.PyException_GetTraceback(m, aD)
	a = m.M
	A = lv
	aE = aD
	B = cR
	goto df
bs:
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
	goto g
dm:
	lU = m.G1
	lV = m.Env.Py_EnterRecursiveCall(m, lU+12537)
	a = m.M
	if lV != 0 {
		goto bt
	}
	hl = m.T0[gK].(func(*base.Module, int32, int32, int32) int32)(m, t, gJ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hl != 0 {
		a3 = hl
		goto ba
	}
	lW = m.Env.PyErr_Occurred(m)
	a = m.M
	if lW != 0 {
		goto bt
	}
	lX = m.G1
	lY = m.G16
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	m.Env.PyErr_SetString(m, lZ, lX+50997)
	a = m.M
bt:
	a3 = 0
	goto ba
h:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bU == 0 {
		goto ai
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gN {
		goto ai
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gO
	if gO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ai:
	gP = m.G1
	Fn3186(m, gP+50074, 471, gP+2222)
	a = m.M
	Fn3294(m, bQ, b+56, b+60, b+52)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = m.Env.PyTuple_FromArray(m, b+40, int32(3))
	a = m.M
	if a2 == 0 {
		goto aj
	}
	lG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(lG)+64))
	if gQ != 0 {
		goto dQ
	}
	lH = m.Env.PyObject_Call(m, t, a2, int32(0))
	a = m.M
	H = lH
bu:
	gS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gS {
		goto bv
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gT
	if gT != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bv:
	gU = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gU {
		goto bw
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gV
	if gV != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bw:
	if H == 0 {
		goto aj
	}
	lO = m.G22
	if H == lO {
		goto bx
	}
	lP = m.G21
	if H == lP {
		goto bx
	}
	lQ = m.G5
	if H != lQ {
		goto dR
	}
bx:
	lR = m.G22
	cV = base.B2i32(H == lR)
dS:
	gW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gW {
		goto by
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gX
	if gX != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
by:
	if cV < 0 {
		goto aj
	}
	if cV != 0 {
		goto dT
	}
	lT = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3209(m, lT, aZ, a0, a1)
	a = m.M
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cW
aj:
	gY = *(*int32)(unsafe.Add(a, uint32(bQ)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = aE
	if bV == 0 {
		goto ak
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gZ {
		goto ak
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = g0
	if g0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ak:
	if B == 0 {
		goto al
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g1 {
		goto al
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g2
	if g2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
al:
	if A != 0 {
		goto dU
	}
	C = z
	goto c
dg:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto bz
	}
	ly = m.G13
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_GivenExceptionMatches(m, gm, lz)
	a = m.M
	if lA != 0 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	goto h
bz:
	cU = Fn3193(m, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cU
	if cU == 0 {
		goto h
	}
	ap = cU
	goto di
dV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bz
dj:
	bR = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gn {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = gn + 1
dW:
	gp = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gp {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = gp + 1
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bS
	gq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gq {
		goto bA
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gr
	if gr != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bA:
	bs = bS
	aY = bR
	gs = 3
	gt = b + 40
	goto dk
dl:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bT == 0 {
		goto h
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gL {
		goto h
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gM
	if gM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	goto h
dU:
	hj = *(*int32)(unsafe.Add(a, uint32(A)))
	if hj <= 1073741823 {
		goto dY
	}
	C = z
	goto c
dT:
	if aZ == 0 {
		goto am
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < g3 {
		goto am
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = g4
	if g4 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
am:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g5
	if a0 == g5 {
		goto an
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < g6 {
		goto an
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = g7
	if g7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
an:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g8
	if a1 == g8 {
		goto ao
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < g9 {
		goto ao
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ha
	if ha != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ao:
	hb = *(*int32)(unsafe.Add(a, uint32(bQ)+92))
	bW = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = aE
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hc
	if bW == hc {
		goto ap
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hd {
		goto ap
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = he
	if he != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ap:
	if B == 0 {
		goto aq
	}
	hf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hf {
		goto aq
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hg
	if hg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	if A == 0 {
		goto g
	}
	hh = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hh {
		goto g
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hi
	if hi == 0 {
		hq = A
		goto bs
	}
	goto g
dQ:
	lI = m.G1
	lJ = m.Env.Py_EnterRecursiveCall(m, lI+12537)
	a = m.M
	if lJ != 0 {
		goto bB
	}
	gR = m.T0[gQ].(func(*base.Module, int32, int32, int32) int32)(m, t, a2, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gR != 0 {
		H = gR
		goto bu
	}
	lK = m.Env.PyErr_Occurred(m)
	a = m.M
	if lK != 0 {
		goto bB
	}
	lL = m.G1
	lM = m.G16
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	m.Env.PyErr_SetString(m, lN, lL+50997)
	a = m.M
bB:
	H = 0
	goto bu
dR:
	lS = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	cV = lS
	goto dS
dY:
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hk
	if hk != 0 {
		C = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	C = z
	goto c
dn:
	ho = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ho {
		goto g
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hp
	if hp != 0 {
		goto g
	}
	hq = a3
	goto bs
ds:
	h3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < h3 {
		goto ad
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = h4
	if h4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto ad
dr:
	if a4 == 0 {
		goto ar
	}
	hN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hN {
		goto ar
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hO
	if hO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ar:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hP
	if a5 == hP {
		goto as
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hQ {
		goto as
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hR
	if hR != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
as:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hS
	if a6 == hS {
		goto at
	}
	hT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hT {
		goto at
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hU
	if hU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
at:
	hV = *(*int32)(unsafe.Add(a, uint32(bM)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = az
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hW
	if b1 == hW {
		goto au
	}
	hX = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hX {
		goto au
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hY
	if hY != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
au:
	if y == 0 {
		goto av
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hZ {
		goto av
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = h0
	if h0 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	if x != 0 {
		goto dZ
	}
	N = d
	O = I
	P = w
	Q = e
	goto b
do:
	l9 = m.G1
	ma = m.Env.Py_EnterRecursiveCall(m, l9+12537)
	a = m.M
	if ma != 0 {
		goto bC
	}
	hB = m.T0[hA].(func(*base.Module, int32, int32, int32) int32)(m, s, a7, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hB != 0 {
		J = hB
		goto bc
	}
	mb = m.Env.PyErr_Occurred(m)
	a = m.M
	if mb != 0 {
		goto bC
	}
	mc = m.G1
	md = m.G16
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	m.Env.PyErr_SetString(m, me, mc+50997)
	a = m.M
bC:
	J = 0
	goto bc
dp:
	mj = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	cX = mj
	goto dq
dZ:
	h1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if !(h1 <= 1073741823) {
		N = d
		O = I
		P = w
		Q = e
		goto b
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = h2
	if h2 == 0 {
		b9 = d
		ca = x
		cb = I
		cc = w
		cd = e
		goto F
	}
	N = d
	O = I
	P = w
	Q = e
	goto b
dD:
	mq = m.G1
	mr = m.Env.Py_EnterRecursiveCall(m, mq+12537)
	a = m.M
	if mr != 0 {
		goto bD
	}
	ig = m.T0[ie].(func(*base.Module, int32, int32, int32) int32)(m, s, id, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ig != 0 {
		a8 = ig
		goto bn
	}
	ms = m.Env.PyErr_Occurred(m)
	a = m.M
	if ms != 0 {
		goto bD
	}
	mt = m.G1
	mu = m.G16
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	m.Env.PyErr_SetString(m, mv, mt+50997)
	a = m.M
bD:
	a8 = 0
	goto bn
dE:
	ik = *(*int32)(unsafe.Add(a, uint32(a8)))
	if !(ik <= 1073741823) {
		N = d
		O = z
		P = w
		Q = e
		goto b
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = il
	if il == 0 {
		b9 = d
		ca = a8
		cb = z
		cc = w
		cd = e
		goto F
	}
	N = d
	O = z
	P = w
	Q = e
	goto b
aT:
	i = aa
	j = iJ
	k = 466
	l = G
	n = c
	o = f
	p = u
	goto a
d0:
	iJ = 0
	goto aT
j:
	ir = *(*int32)(unsafe.Add(a, uint32(G)))
	if ir <= 1073741823 {
		goto d1
	}
	N = Z
	O = c
	P = f
	Q = u
	goto b
cu:
	c4 = m.T0[b2].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c4
	if c4 != 0 {
		aa = c4
		it = aF
		goto cw
	}
	iq = m.Env.PyErr_Occurred(m)
	a = m.M
	if iq == 0 {
		goto j
	}
	mz = m.G18
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = Fn3208(m, iq, mA)
	a = m.M
	if mB != 0 {
		goto d2
	}
	i = Z
	j = aS
	k = 465
	l = G
	n = c
	o = f
	p = u
	goto a
aR:
	*(*int32)(unsafe.Add(a, uint32(c3))) = ip + 1
	b3 = c3
	goto aS
cv:
	if im <= aF {
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(G+16+aF<<2)))
	io = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < io {
		b3 = c2
		goto aS
	}
	c3 = c2
	ip = io
	goto aR
d2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
d1:
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = is
	if is != 0 {
		N = Z
		O = c
		P = f
		Q = u
		goto b
	}
	b9 = Z
	ca = G
	cb = c
	cc = f
	cd = u
	goto F
cy:
	mF = m.Env.PyObject_GetAttr(m, aa, ix)
	a = m.M
	aG = mF
	goto cz
J:
	goto d0
aW:
	mJ = m.Env.PyList_Append(m, q, K)
	a = m.M
	if mJ == -1 {
		goto J
	}
	goto cC
ca:
	a9 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	iO = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iO {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = iO + 1
d3:
	iP = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iP {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = iP + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	c6 = 2
	c7 = b + 40
	iQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iQ {
		b5 = c7
		aq = bw
		aI = a9
		b6 = c6
		goto B
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iR
	if iR != 0 {
		b5 = c7
		aq = bw
		aI = a9
		b6 = c6
		goto B
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	b5 = c7
	aq = bw
	aI = a9
	b6 = c6
	goto B
cb:
	mS = m.Env.PyObject_GetAttr(m, g, iZ)
	a = m.M
	L = mS
	goto cc
bP:
	jw = 122704
	goto bQ
}
func Fn3734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d5, jS, b, jT, by, cx, d6, jU, jV, cy, d7, cz, cA, cB, cC, d8 int32
	var cD, d9, cE, jW, ea, eb, ec, cF, ed, cG, ee, ef, jX, aO, eg, eh int32
	var ei, ej, ek, el, em, en, bz, eo, bA, jY, jZ, j0, n, cH, ep, j1 int32
	var cI, j2, aP, eq, er, j3, j4, j5, es, ae, et, eu, ev, ew, ex, j6 int32
	var cJ, j7, aA, ey, j8, j9, Z, cK, ka, ez, cL, bB, eA, P, eB, eC int32
	var eD, eE, kb, cM, kc, aQ, eF, eG, kd, ke, kf, eH, Q, cN, kg, eI int32
	var kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, aR, N, ks, cO, eJ int32
	var cP, aS, aT, bC, aU, eK, eL, cQ, kt, F, af, eM, eN, ku, bD, bE int32
	var cR, S, cS, eO, kv, eP, eQ, cT, kw, aV, cU, eR, kx, eS, eT, ky int32
	var eU, bF, bG, cV, eV, kz, eW, eX, kA, eY, kB, kC, kD, eZ, e0, e1 int32
	var e2, kE, kF, kG, bH, cW, e3, e4, e5, e6, e7, e8, e9, aB, fa, kH int32
	var aW, fb, bI, bJ, fc, fd, fe, ff, cX, fg, fh, fi, fj, fk, fl, fm int32
	var aa, fn, fo, j, fp, kI, cY, kJ, aX, fq, fr, kK, kL, kM, cZ, c0 int32
	var ag, kN, fs, kO, ft, kP, kQ, T, fu, fv, fw, fx, kR, kS, c1, c2 int32
	var fy, fz, fA, fB, aC, aY, fC, fD, h, fE, fF, fG, fH, aZ, kT, fI int32
	var kU, c3, kV, a0, fJ, fK, kW, kX, kY, kZ, k0, fL, U, k1, k2, c4 int32
	var c5, fM, fN, fO, fP, fQ, a1, aD, fR, fS, fT, fU, fV, fW, c6, fX int32
	var ah, fY, k3, k4, fZ, f0, bK, f1, k5, f2, bL, f3, f4, a2, k6, k7 int32
	var k8, k9, c7, f5, f6, f7, la, lb, lc, bM, f8, bN, f9, J, ld, c8 int32
	var a3, c9, ga, le, lf, ai, gb, gc, gd, ge, gf, lg, gg, gh, lh, li int32
	var lj, gi, c, l, lk, a4, ll, lm, da, ln, lo, lp, lq, gj, V, lr int32
	var ls, lt, lu, lv, db, gk, gl, gm, gn, gp, lw, dc, lx, a5, gq, gr int32
	var ly, lz, lA, gs, dd, ab, lB, lC, bO, de, gt, gu, gv, gw, a6, aj int32
	var gx, gy, lD, ac, gz, p, gA, gB, gC, gD, gE, gF, gG, gH, lE, lF int32
	var lG, gI, lH, lI, q, lJ, t, gJ, lK, lL, gK, gL, lM, df, lN, a7 int32
	var gM, gN, lO, lP, lQ, gO, dg, I, lR, gP, lS, lT, lU, gQ, lV, lW int32
	var gR, lX, gS, gT, gU, gV, ak, gW, gX, lY, lZ, dh, di, gY, gZ, l4 int32
	var bP, bQ, a8, dj, dk, o, g0, g1, g2, g3, a9, g4, bR, i, e, f int32
	var l5, l6, l7, l8, l9, dl, g5, ma, g6, dm, g7, mb, g8, g9, mc, dn int32
	var md, do, ha, me, dp, mf, mg, dq, hb, dr, hc, hd, mh, bS, he, hf int32
	var hg, K, mi, mj, hh, ds, hi, dt, hj, hk, hl, du, hm, mk, g, hn int32
	var ho, H, hp, ml, mm, hq, hr, ba, hs, mn, ht, dv, hu, hv, bb, mo int32
	var mp, mq, mr, dw, hw, hx, hy, ms, mt, mu, bc, hz, dx, hA, hB, dy int32
	var hC, dz, dA, hD, hE, dB, L, hF, hG, hH, dC, mv, dD, aE, bd, hI int32
	var hJ, hK, dE, mw, mx, my, hL, hM, d, k, hN, hO, hP, hQ, hR, be int32
	var mz, hS, mA, mB, dF, mC, hT, W, mD, mE, mF, mG, mH, bT, hU, hV int32
	var mI, hW, mJ, bU, dG, hX, hY, hZ, h0, bf, h1, dH, dI, dJ, mK, mL int32
	var h2, h3, mM, dK, mN, h4, X, mO, mP, mQ, mR, mS, bV, h5, h6, mT int32
	var mU, mV, mW, mX, h7, mY, dL, mZ, m0, m1, m2, m3, dM, m4, m5, h8 int32
	var m6, m7, m8, h9, m9, bW, na, ia, nb, ib, nc, nd, ne, bX, nf, ic int32
	var ng, nh, ni, Y, nj, nk, nl, nm, nn, bY, id, ie, dN, dO, ad, ig int32
	var ih, no, np, nq, nr, ns, bZ, ii, nt, dP, nu, bg, ij, ik, nv, nw int32
	var nx, dQ, bh, il, im, in, ny, nz, nA, io, nB, nC, al, ip, nD, iq int32
	var ir, b0, is, it, iu, dR, iv, nE, dS, nF, bi, iw, ix, nG, nH, nI int32
	var iy, R, dT, nJ, iz, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU int32
	var bj, bk, nV, nW, dU, iA, iB, nX, nY, iC, iD, iE, aF, dV, dW, iF int32
	var iG, iH, iI, am, aG, iJ, iK, nZ, bl, iL, an, iM, iN, dX, iO, iP int32
	var dY, iQ, iR, iS, iT, iU, iV, iW, dZ, d0, d1, d2, d3, G, n0, ao int32
	var iX, iY, n1, iZ, i0, i1, b1, i2, b2, b3, i3, bm, bn, b4, i4, i5 int32
	var i6, i7, i8, i9, ja, jb, bo, jc, jd, je, O, aH, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, cg, ch, jf, jg, bp, bq, jh, br, bs int32
	var bt, bu, ji, aI, aJ, aK, aL, aM, aN, d4, ci, cj, ck, cl, cm, cn int32
	var co, cp, cq, cr, u, v, w, r, x, y, z, A, B, C, s, D int32
	var E, cs, jj, jk, jl, jm, ct, jn, jo, jp, jq, jr, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, js, jt, ju, jv, jw, jx, jy, jz, jA int32
	var jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, cu, jM, jN, cv, n2 int32
	var n3, n4, jO, n5, n6, n7, cw, jP, jQ, jR, bv int32
	var n8 int64
	var n9, oa, bw, bx float64
	_, _, _, _, _, _, _, _, _, _ = j0, k9, lc, lj, lU, mr, mu, nq, n4, n7
	d5 = 0
	jS = m.G0
	b = jS - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d5
	jT = m.G1
	n8 = *(*int64)(unsafe.Add(a, uint32(jT)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n8
	if l3 == d5 {
		goto ag
	}
	by = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if by < 0 {
		goto h
	}
	if by == 0 {
		goto ag
	}
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto bs
	default:
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	bA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bA + 95727
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bA + 122704
	jY = m.G10
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_Format(m, jZ, bA+122245, b+112)
	a = m.M
l:
	jR = m.G1
	Fn3695(m, jR+95673, 430, jR+4120)
	a = m.M
	bv = 0
m:
	m.G0 = b + 224
	return bv
h:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cw == 0 {
		goto l
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jP {
		goto l
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = jQ
	if jQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
	goto l
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cC
	jO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jO + 95727
	n5 = m.G10
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = m.Env.PyErr_Format(m, n6, jO+122660, b+176)
	a = m.M
	goto h
ai:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cv + 95727
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cv + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cv + 122704
	n2 = m.G10
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = m.Env.PyErr_Format(m, n3, cv+122245, b+144)
	a = m.M
	goto h
n:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cH
	ep = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[20])))
	cI = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[21])))
	j2 = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, j1, cI, j2)
	a = m.M
	if aP == cH {
		goto bv
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eq {
		ae = aP
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eq + 1
	ae = aP
aj:
	et = 0
	eu = m.Env.PySequence_Contains(m, ae, n)
	a = m.M
	if et <= eu {
		goto bw
	}
	jc = ae
	jd = et
	je = 431
bx:
	O = 0
	aH = jc
	b5 = O
	b6 = O
	b7 = O
	b8 = O
	b9 = O
	ca = jd
	cb = je
	cc = O
	cd = O
	ce = O
	cf = O
	cg = O
	ch = O
y:
	jf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jf {
		goto ak
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jg
	if jg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ak:
	u = cf
	v = cc
	w = b5
	r = b6
	x = b7
	y = cg
	z = ce
	A = b8
	B = ch
	C = b9
	s = cd
	D = ca
	E = cb
c:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cs == 0 {
		goto z
	}
	jj = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jj {
		goto z
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jk
	if jk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
z:
	if s == 0 {
		goto A
	}
	jl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jl {
		goto A
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jm
	if jm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ct == 0 {
		goto B
	}
	jn = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < jn {
		goto B
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = jo
	if jo != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
B:
	if r == 0 {
		goto C
	}
	jp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jp {
		goto C
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jq
	if jq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	jr = m.G1
	Fn3695(m, jr+95673, E, jr+4120)
	a = m.M
	ap = 0
	aq = u
	ar = v
	as = w
	at = x
	au = y
	av = z
	aw = A
	ax = B
	ay = C
	az = D
D:
	if az == 0 {
		goto E
	}
	js = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < js {
		goto E
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jt
	if jt != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
E:
	if at == 0 {
		goto F
	}
	ju = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ju {
		goto F
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jv
	if jv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
F:
	if ay == 0 {
		goto G
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jw {
		goto G
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jx
	if jx != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
G:
	if as == 0 {
		goto H
	}
	jy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jy {
		goto H
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jz
	if jz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
H:
	if aw == 0 {
		goto I
	}
	jA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jA {
		goto I
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jB
	if jB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
I:
	if av == 0 {
		goto J
	}
	jC = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jC {
		goto J
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = jD
	if jD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
J:
	if aq == 0 {
		goto K
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < jE {
		goto K
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = jF
	if jF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
K:
	if ar == 0 {
		goto L
	}
	jG = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jG {
		goto L
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jH
	if jH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
L:
	if au == 0 {
		goto M
	}
	jI = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jI {
		goto M
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jJ
	if jJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
M:
	if ax == 0 {
		goto N
	}
	jK = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jK {
		goto N
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jL
	if jL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
N:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cu == 0 {
		bv = ap
		goto m
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < jM {
		bv = ap
		goto m
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jN
	if jN != 0 {
		bv = ap
		goto m
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	bv = ap
	goto m
ag:
	if l2 != 1 {
		goto bt
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	eo = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eo {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = eo + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bz
	n = bz
	goto n
ah:
	jU = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(jU)+87)))
	if jV&4 == 0 {
		goto bz
	}
	cy = l2 << 2
	d7 = l1 + cy
	cz = b + 192 + cy
	cA = 0
bA:
	cB = cA << 2
	cC = *(*int32)(unsafe.Add(a, uint32(l3+16+cB)))
	d8 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if d8 == 0 {
		goto bB
	}
	cD = cz + 4
	d9 = d8
	cE = b + 188 + cy
bC:
	jW = *(*int32)(unsafe.Add(a, uint32(d9)))
	if jW == cC {
		goto bD
	}
	ea = 4
	eb = *(*int32)(unsafe.Add(a, uint32(cD)))
	if eb != 0 {
		cD = cD + ea
		d9 = eb
		cE = cE + ea
		goto bC
	}
bB:
	ec = Fn3735(m, cC, b+192, cz, b+220)
	a = m.M
	if ec != 1 {
		goto bE
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d7+cB)))
	ed = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ed {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = ed + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cF
bG:
	ef = cA + 1
	if ef != by {
		cA = ef
		goto bA
	}
bH:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if 0 < l2 {
		n = aO
		goto n
	}
	eg = (1 - l2) & 7
	if eg == 0 {
		el = l2
		goto bI
	}
	eh = l2
	ei = eg
bJ:
	if aO == 0 {
		goto ai
	}
	ej = eh + 1
	ek = ei + -1
	if ek != 0 {
		eh = ej
		ei = ek
		goto bJ
	}
	el = ej
bI:
	if uint32(l2+6) < 7 {
		n = aO
		goto n
	}
	em = el + -1
bK:
	if aO == 0 {
		goto ai
	}
	en = em + 8
	if en != 0 {
		em = en
		goto bK
	}
	n = aO
	goto n
bs:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	d6 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < d6 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = d6 + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cx
	goto ah
bE:
	if ec != -1 {
		goto bu
	}
	goto h
bz:
	jX = Fn3736(m, l3, b+192, b+188, l2, by)
	a = m.M
	if jX < 0 {
		goto h
	}
	goto bH
bD:
	cG = *(*int32)(unsafe.Add(a, uint32(d7+cB)))
	ee = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ee {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = ee + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG
	goto bG
o:
	cr = 0
	u = ci
	v = cj
	w = ck
	r = cr
	x = cl
	y = cr
	z = cm
	A = cn
	B = cr
	C = co
	s = cr
	D = cp
	E = cq
	goto c
e:
	d4 = 0
	ci = d4
	cj = d4
	ck = aI
	cl = aJ
	cm = d4
	cn = aK
	co = aL
	cp = aM
	cq = aN
	goto o
i:
	ji = 0
	aI = ji
	aJ = br
	aK = ji
	aL = bs
	aM = bt
	aN = bu
	goto e
j:
	jh = 0
	br = jh
	bs = jh
	bt = bp
	bu = bq
	goto i
al:
	bp = 0
	bq = 431
	goto j
bv:
	er = m.Env.PyErr_Occurred(m)
	a = m.M
	if er == 0 {
		goto bN
	}
	j3 = m.G13
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = m.Env.PyErr_GivenExceptionMatches(m, er, j4)
	a = m.M
	if j5 == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	es = Fn3697(m, cI)
	a = m.M
	if es == 0 {
		goto al
	}
	ae = es
	goto aj
bw:
	ev = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ev {
		goto am
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ew
	if ew != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
am:
	if eu != 1 {
		j = 0
		goto p
	}
	ex = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j6
	cJ = 0
	j7 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[23])))
	aA = Fn3689(m, j7, b+192, 1, cJ, cJ)
	a = m.M
	if aA != 0 {
		goto bO
	}
	bp = cJ
	bq = 432
	goto j
an:
	bp = P
	bq = 434
	goto j
ao:
	bo = 0
	u = bo
	v = bo
	w = i4
	r = bo
	x = i5
	y = bo
	z = i6
	A = i7
	B = bo
	C = i8
	s = i9
	D = ja
	E = jb
	goto c
k:
	b4 = 0
	i4 = b4
	i5 = bm
	i6 = b4
	i7 = b4
	i8 = b4
	i9 = Q
	ja = P
	jb = bn
	goto ao
p:
	fp = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[20])))
	cY = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[24])))
	kJ = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, kI, cY, kJ)
	a = m.M
	if aX == 0 {
		goto bP
	}
	fq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fq {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fq + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aX
	ag = aX
bR:
	kN = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[25])))
	kO = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if ft == 0 {
		goto bS
	}
	kP = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, ag, fs)
	a = m.M
	T = kP
bT:
	fu = 440
	if T == 0 {
		bp = j
		bq = fu
		goto j
	}
	fv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fv {
		goto ap
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fw
	if fw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ap:
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fx
	kR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	kS = m.G27
	if kR == kS {
		goto bU
	}
	aC = fx
	aY = T
	fC = b + 196
	fD = -2147483647
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aC
	h = Fn3692(m, aY, fC, fD)
	a = m.M
	if aC == 0 {
		goto O
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fE {
		goto O
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fF
	if fF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
O:
	fG = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fG {
		goto aq
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fH
	if fH != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aq:
	aZ = 0
	if h != 0 {
		goto bW
	}
	b2 = 0
	b3 = fu
P:
	i3 = 0
	aI = i3
	aJ = b2
	aK = aZ
	aL = i3
	aM = j
	aN = b3
	goto e
bO:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ey
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[22])))
	Z = Fn3690(m, aA, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = Z
	if Z == 0 {
		jc = aA
		jd = ey
		je = 432
		goto bx
	}
	cK = *(*int32)(unsafe.Add(a, uint32(Z)))
	ka = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if ka != 0 {
		cL = cK
		bB = 0
		goto ar
	}
	if cK <= 1073741823 {
		goto bX
	}
	P = Z
Q:
	eB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eB {
		goto as
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eC
	if eC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
as:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eD
	eE = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[20])))
	cM = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[26])))
	kc = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, kb, cM, kc)
	a = m.M
	if aQ == eD {
		goto bY
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eF {
		Q = aQ
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eF + 1
	Q = aQ
at:
	cN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	kg = m.G26
	if cN != kg {
		goto bZ
	}
	eI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eI {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = eI + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = n
	N = n
b1:
	ks = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cO = ks + 103
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cO
	eJ = *(*int32)(unsafe.Add(a, uint32(N)+16))
	cP = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[27])))
	aT = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[28])))
	bC = 435
	aU = 0
	eK = eJ<<25>>31 + int32(uint32(eJ)>>2)&7
	eL = 4
	if eK < eL {
		goto b2
	}
	cQ = eL
b3:
	kt = *(*int32)(unsafe.Add(a, uint32(cP+283488+cQ<<2)))
	F = m.Env.PyUnicode_New(m, cO, kt)
	a = m.M
	if F == 0 {
		bm = aU
		bn = bC
		goto k
	}
	af = cQ >> 1
	eM = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if eM&32 == 0 {
		goto b4
	}
	if eM&64 != 0 {
		goto b5
	}
	eN = 28
b6:
	bD = F + eN
b7:
	bE = int32(base.Ui32(int32(2147483647)) >> (uint(af) % 32))
	if bE < cO {
		goto q
	}
	cR = int32(1) << (uint(af) % 32)
	S = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if S == 0 {
		goto R
	}
	if bE < S {
		goto q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if cS&32 == 0 {
		goto b8
	}
	if cS&64 != 0 {
		goto b9
	}
	eO = 28
ca:
	eP = aT + eO
cb:
	if int32(uint32(cS)>>2)&7 != cR {
		goto cc
	}
	eQ = S << (uint(af) % 32)
	if eQ == 0 {
		goto R
	}
	base.MemoryCopy(m, bD, eP, eQ)
R:
	aV = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if aV == 0 {
		bF = S
		goto au
	}
	if bE-aV < S {
		goto q
	}
	cU = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if cU&32 == 0 {
		goto cd
	}
	if cU&64 != 0 {
		goto ce
	}
	eR = 28
cf:
	eS = N + eR
cg:
	if int32(uint32(cU)>>2)&7 == cR {
		goto ch
	}
	eT = 0
	ky = m.Env.PyUnicode_CopyCharacters(m, F, S, N, eT, aV)
	a = m.M
	if eT <= ky {
		goto S
	}
T:
	eZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eZ {
		bm = aU
		bn = bC
		goto k
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e0
	if e0 != 0 {
		bm = aU
		bn = bC
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	bm = aU
	bn = bC
	goto k
ar:
	if 1073741823 < cL {
		P = bB
		goto Q
	}
	eA = cL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eA
	if eA != 0 {
		P = bB
		goto Q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	P = bB
	goto Q
bX:
	ez = cK + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ez
	cL = ez
	bB = Z
	goto ar
bY:
	eG = m.Env.PyErr_Occurred(m)
	a = m.M
	if eG == 0 {
		goto ci
	}
	kd = m.G13
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_GivenExceptionMatches(m, eG, ke)
	a = m.M
	if kf == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	eH = Fn3697(m, cM)
	a = m.M
	if eH == 0 {
		goto an
	}
	Q = eH
	goto at
bZ:
	kh = m.G24
	if cN != kh {
		goto cj
	}
	ki = m.G24
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+44))
	kk = m.T0[kj].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	aR = kk
av:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aR
	if aR != 0 {
		N = aR
		goto b1
	}
	bm = 0
	bn = 435
	goto k
cj:
	kl = m.G25
	if cN == kl {
		km = m.G25
		kn = *(*int32)(unsafe.Add(a, uint32(km)+44))
		ko = m.T0[kn].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		aR = ko
		goto av
	}
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[29])))
	kr = m.Env.PyObject_Format(m, n, kq)
	a = m.M
	aR = kr
	goto av
b2:
	cQ = eK
	goto b3
b4:
	ku = *(*int32)(unsafe.Add(a, uint32(F)+28))
	bD = ku
	goto b7
b5:
	eN = 20
	goto b6
r:
	e1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e1 {
		goto aw
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e2
	if e2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aw:
	kE = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	kF = m.G27
	if kE == kF {
		goto ck
	}
	kG = *(*int32)(unsafe.Add(a, uint32(b)+212))
	e7 = kG
	e8 = -2147483646
	e9 = b + 192 | 4
	aB = Q
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = e7
	fa = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kH
	aW = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aW
	if aW == 0 {
		fl = F
		fm = aB
		goto cm
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fb {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fb + 1
cn:
	bI = m.Env.PyObject_Vectorcall(m, aB, e9, e8, aW)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bJ == 0 {
		goto U
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fc {
		goto U
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fd
	if fd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	fe = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fe {
		goto ax
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ff
	if ff != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ax:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+208))
	fg = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fg {
		goto ay
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = fh
	if fh != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ay:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fj {
		goto az
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fk
	if fk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
az:
	if bI != 0 {
		goto co
	}
	fl = fi
	fm = 0
cm:
	aa = 0
	u = aa
	v = aa
	w = aa
	r = fl
	x = aU
	y = aa
	z = aa
	A = aa
	B = aa
	C = aa
	s = fm
	D = P
	E = 434
	goto c
q:
	kB = m.G1
	kC = m.G34
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	m.Env.PyErr_SetString(m, kD, kB+54868)
	a = m.M
	goto T
b8:
	kv = *(*int32)(unsafe.Add(a, uint32(aT)+28))
	eP = kv
	goto cb
b9:
	eO = 20
	goto ca
cc:
	cT = 0
	kw = m.Env.PyUnicode_CopyCharacters(m, F, cT, aT, cT, S)
	a = m.M
	if kw < cT {
		goto T
	}
	goto R
au:
	bG = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if bG == 0 {
		goto r
	}
	if bE-bG < bF {
		goto q
	}
	cV = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	if cV&32 == 0 {
		goto cp
	}
	if cV&64 != 0 {
		goto cq
	}
	eV = 28
cr:
	eW = aS + eV
cs:
	if int32(uint32(cV)>>2)&7 == cR {
		goto ct
	}
	eX = 0
	kA = m.Env.PyUnicode_CopyCharacters(m, F, bF, aS, eX, bG)
	a = m.M
	if kA < eX {
		goto T
	}
	goto r
cd:
	kx = *(*int32)(unsafe.Add(a, uint32(N)+28))
	eS = kx
	goto cg
ce:
	eR = 20
	goto cf
S:
	bF = aV + S
	goto au
ch:
	eU = aV << (uint(af) % 32)
	if eU == 0 {
		goto S
	}
	base.MemoryCopy(m, int32(int64(bD)+int64(S<<(uint(af)%32))), eS, eU)
	goto S
cp:
	kz = *(*int32)(unsafe.Add(a, uint32(aS)+28))
	eW = kz
	goto cs
cq:
	eV = 20
	goto cr
ct:
	eY = bG << (uint(af) % 32)
	if eY == 0 {
		goto r
	}
	base.MemoryCopy(m, int32(int64(bD)+int64(bF<<(uint(af)%32))), eW, eY)
	goto r
ck:
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bH
	cW = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < e3 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = e3 + 1
cu:
	e4 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < e4 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = e4 + 1
cv:
	e5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e5 {
		goto aA
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e6
	if e6 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aA:
	e7 = bH
	e8 = 3
	e9 = b + 192
	aB = cW
	goto cl
co:
	fn = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fn {
		j = P
		goto p
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fo
	if fo != 0 {
		j = P
		goto p
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	j = P
	goto p
bP:
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr == 0 {
		goto aB
	}
	kK = m.G13
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = m.Env.PyErr_GivenExceptionMatches(m, fr, kL)
	a = m.M
	if kM != 0 {
		goto cw
	}
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cZ
	br = cZ
	bs = cZ
	bt = j
	bu = 440
	goto i
aB:
	c0 = Fn3697(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c0
	if c0 != 0 {
		ag = c0
		goto bR
	}
	bp = j
	bq = 440
	goto j
cw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
bS:
	kQ = m.Env.PyObject_GetAttr(m, ag, fs)
	a = m.M
	T = kQ
	goto bT
bU:
	c1 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < fy {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = fy + 1
cx:
	fz = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fz {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = fz + 1
cy:
	fA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fA {
		goto aC
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fB
	if fB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aC:
	aC = c2
	aY = c1
	fC = b + 192
	fD = 2
	goto bV
bW:
	kT = m.G5
	if h != kT {
		goto cz
	}
	fI = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[20])))
	c3 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[32])))
	kV = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, kU, c3, kV)
	a = m.M
	if a0 == 0 {
		goto cA
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fJ {
		U = a0
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fJ + 1
	U = a0
aD:
	k1 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	k2 = m.G27
	if k1 == k2 {
		goto cB
	}
	fQ = b + 196
	a1 = U
	aD = 0
	fR = -2147483647
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aD
	fS = Fn3692(m, a1, fQ, fR)
	a = m.M
	if aD == 0 {
		goto V
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fT {
		goto V
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fU
	if fU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
V:
	fV = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fV {
		goto aE
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fW
	if fW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aE:
	c6 = 0
	fX = m.G5
	if fS == c6 {
		goto cD
	}
	ah = 0
	ap = fS
	aq = ah
	ar = ah
	as = ah
	at = fX
	au = ah
	av = ah
	aw = ah
	ax = ah
	ay = c6
	az = j
	goto D
aF:
	b2 = i2
	b3 = 442
	goto P
cz:
	fY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k3 = m.G29
	if fY == k3 {
		goto cE
	}
	k4 = m.G28
	if fY != k4 {
		goto cF
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fZ != 2 {
		a2 = fZ
		goto aG
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < f1 {
		f2 = f0
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = f1 + 1
	k5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	f2 = k5
cG:
	bL = *(*int32)(unsafe.Add(a, uint32(f2)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < f3 {
		c = bL
		l = bK
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = f3 + 1
	c = bL
	l = bK
s:
	lk = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[33])))
	ll = m.G5
	if a4 != ll {
		goto cH
	}
	lm = m.G5
	if c != lm {
		goto t
	}
W:
	iv = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[20])))
	dS = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[34])))
	nF = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, nE, dS, nF)
	a = m.M
	if bi == 0 {
		goto cI
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iw {
		R = bi
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = iw + 1
	R = bi
aH:
	dT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	nJ = m.G26
	if dT != nJ {
		goto cJ
	}
	iz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iz {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = iz + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = n
	bk = n
cL:
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[35])))
	dU = m.Env.PyUnicode_Concat(m, nW, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dU
	if dU == 0 {
		goto aI
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iA {
		goto aJ
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iB
	if iB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aJ:
	nX = *(*int32)(unsafe.Add(a, uint32(R)+4))
	nY = m.G27
	if nX == nY {
		goto cM
	}
	am = 0
	aG = R
	iJ = -2147483647
	iK = b + 196
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = am
	nZ = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bl
	if bl == 0 {
		iV = am
		iW = aG
		goto cO
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iL {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = iL + 1
cP:
	an = m.Env.PyObject_Vectorcall(m, aG, iK, iJ, bl)
	a = m.M
	if am == 0 {
		goto X
	}
	iM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iM {
		goto X
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iN
	if iN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
X:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+212))
	iO = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < iO {
		goto aK
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = iP
	if iP != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	dY = *(*int32)(unsafe.Add(a, uint32(b)+208))
	iQ = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < iQ {
		goto aL
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = iR
	if iR != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	iS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iS {
		goto aM
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iT
	if iT != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aM:
	if an != 0 {
		goto cQ
	}
	iU = 0
	iV = iU
	iW = iU
cO:
	dZ = iV
	d0 = c
	d1 = iW
	d2 = l
	d3 = 447
cR:
	G = 0
	if dZ == G {
		u = G
		v = G
		w = d0
		r = d1
		x = h
		y = G
		z = G
		A = G
		B = G
		C = d2
		s = G
		D = j
		E = d3
		goto c
	}
	aH = dZ
	b5 = d0
	b6 = d1
	b7 = h
	b8 = G
	b9 = d2
	ca = j
	cb = d3
	cc = G
	cd = G
	ce = G
	cf = G
	cg = G
	ch = G
	goto y
cA:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto cS
	}
	kW = m.G13
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.G5
	kZ = m.Env.PyErr_GivenExceptionMatches(m, fK, kX)
	a = m.M
	if kZ == 0 {
		i2 = kY
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	k0 = m.G5
	fL = Fn3697(m, c3)
	a = m.M
	if fL == 0 {
		i2 = k0
		goto aF
	}
	U = fL
	goto aD
cB:
	c4 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < fM {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = fM + 1
cT:
	fN = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < fN {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = fN + 1
cU:
	fO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fO {
		goto aN
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fP
	if fP != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aN:
	fQ = b + 192
	a1 = c4
	aD = c5
	fR = 2
	goto cC
cD:
	br = fX
	bs = c6
	bt = j
	bu = 442
	goto i
aO:
	aI = c
	aJ = h
	aK = aZ
	aL = l
	aM = j
	aN = 447
	goto e
cQ:
	n0 = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[20])))
	iX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iX {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = iX + 1
cV:
	iY = 0
	n1 = m.Env.PyObject_SetItem(m, ao, n, an)
	a = m.M
	if iY <= n1 {
		goto cW
	}
	i4 = c
	i5 = h
	i6 = iY
	i7 = an
	i8 = l
	i9 = ao
	ja = j
	jb = 448
	goto ao
cF:
	J = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if J != 0 {
		goto cX
	}
	b2 = h
	b3 = 444
	goto P
cY:
	bM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	f8 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < f8 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = f8 + 1
cZ:
	bN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	f9 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < f9 {
		c = bN
		l = bM
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = f9 + 1
	c = bN
	l = bM
	goto s
aG:
	if a2 < 3 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	k6 = m.G1
	k7 = m.G17
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, k6+122329, b+64)
	a = m.M
	b2 = h
	b3 = 444
	goto P
cE:
	f4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if f4 == 2 {
		goto cY
	}
	a2 = f4
	goto aG
c0:
	c7 = 0
	f5 = 444
	if a2 < c7 {
		br = h
		bs = c7
		bt = j
		bu = f5
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a2
	f6 = m.G1
	if a2 == 1 {
		goto c1
	}
	f7 = 27185
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f6 + f7
	la = m.G17
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_Format(m, lb, f6+52540, b+80)
	a = m.M
	br = h
	bs = c7
	bt = j
	bu = f5
	goto i
c1:
	f7 = 122704
	goto c2
cX:
	ld = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(ld)+112))
	a3 = m.T0[c8].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if a3 != 0 {
		goto c3
	}
	gd = 0
c4:
	ge = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ge {
		goto aP
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gf
	if gf != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aP:
	lg = Fn3738(m)
	a = m.M
	if lg != 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gd
	gg = m.G1
	if a3 != 0 {
		goto c6
	}
	gh = 27185
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gg + gh
	lh = m.G17
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_Format(m, li, gg+52540, b+96)
	a = m.M
c5:
	gi = 0
	dZ = a3
	d0 = gi
	d1 = 0
	d2 = gi
	d3 = 444
	goto cR
c3:
	c9 = m.T0[c8].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if c9 == 0 {
		gd = 1
		goto c4
	}
	ga = 0
	le = m.T0[c8].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	lf = Fn3737(m, le)
	a = m.M
	if !(ga <= lf) {
		ai = 0
		aH = a3
		b5 = ai
		b6 = J
		b7 = h
		b8 = ai
		b9 = ga
		ca = j
		cb = 444
		cc = ai
		cd = c9
		ce = ai
		cf = ai
		cg = ai
		ch = ai
		goto y
	}
	gb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gb {
		goto aQ
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gc
	if gc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aQ:
	c = c9
	l = a3
	goto s
c6:
	gh = 122704
	goto c7
cM:
	dV = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(R)+12))
	iF = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < iF {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = iF + 1
c8:
	iG = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < iG {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = iG + 1
c9:
	iH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iH {
		goto aR
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iI
	if iI != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aR:
	am = dW
	aG = dV
	iJ = 2
	iK = b + 192
	goto cN
aS:
	aF = 0
	u = aF
	v = aF
	w = c
	r = iC
	x = h
	y = aF
	z = aF
	A = iD
	B = aF
	C = l
	s = aF
	D = j
	E = iE
	goto c
aT:
	dR = 0
	ci = dR
	cj = dR
	ck = c
	cl = h
	cm = it
	cn = dR
	co = l
	cp = j
	cq = iu
	goto o
aU:
	if gn != 0 {
		goto W
	}
	gp = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[20])))
	dc = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[34])))
	lx = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, lw, dc, lx)
	a = m.M
	if a5 == 0 {
		goto da
	}
	gq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gq {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gq + 1
db:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = a5
	ab = a5
dc:
	lB = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	lC = m.G27
	if lB == lC {
		goto dd
	}
	a6 = ab
	aj = 0
	gx = -2147483647
	gy = b + 196
de:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aj
	lD = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ac
	if ac == 0 {
		gH = aj
		goto df
	}
	gz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gz {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = gz + 1
dg:
	p = m.Env.PyObject_Vectorcall(m, a6, gy, gx, ac)
	a = m.M
	if aj == 0 {
		goto Y
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gA {
		goto Y
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gB
	if gB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Y:
	gC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gC {
		goto aV
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gD
	if gD != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aV:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gF {
		goto aW
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gG
	if gG != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	if p != 0 {
		goto dh
	}
	gH = gE
df:
	iC = gH
	iD = 0
	iE = 451
	goto aS
t:
	gj = 446
	V = m.Env.PyObject_RichCompare(m, c, a4, int32(2))
	a = m.M
	if V == 0 {
		aI = c
		aJ = h
		aK = aZ
		aL = l
		aM = j
		aN = gj
		goto e
	}
	lr = m.G22
	if V == lr {
		goto aX
	}
	ls = m.G21
	if V == ls {
		goto aX
	}
	lt = m.G5
	if V != lt {
		goto di
	}
aX:
	lu = m.G22
	db = base.B2i32(V == lu)
dj:
	gk = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gk {
		goto aY
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gl
	if gl != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aY:
	gm = 0
	if db < gm {
		it = gm
		iu = gj
		goto aT
	}
	gn = db
	goto aU
cH:
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ln = m.G25
	if da == ln {
		goto t
	}
	lo = m.G24
	if da != lo {
		goto dk
	}
	if c == a4 {
		goto W
	}
	goto t
dk:
	lp = m.G26
	if da != lp {
		goto t
	}
	if c == a4 {
		goto W
	}
	lq = m.Env.PyUnicode_Equal(m, c, a4)
	a = m.M
	gn = base.B2i32(lq != 0)
	goto aU
di:
	lv = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	db = lv
	goto dj
da:
	gr = m.Env.PyErr_Occurred(m)
	a = m.M
	if gr == 0 {
		goto aZ
	}
	ly = m.G13
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_GivenExceptionMatches(m, gr, lz)
	a = m.M
	if lA != 0 {
		goto dl
	}
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gs
	aI = c
	aJ = h
	aK = gs
	aL = l
	aM = j
	aN = 451
	goto e
aZ:
	dd = Fn3697(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dd
	if dd != 0 {
		ab = dd
		goto dc
	}
	aI = c
	aJ = h
	aK = aZ
	aL = l
	aM = j
	aN = 451
	goto e
dl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
dd:
	bO = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	de = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	gt = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < gt {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = gt + 1
dm:
	gu = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gu {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = gu + 1
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bO
	gv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gv {
		goto a0
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gw
	if gw != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a0:
	a6 = bO
	aj = de
	gx = 2
	gy = b + 192
	goto de
dh:
	lE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(lE)+87)))
	if lF&16 == 0 {
		goto a1
	}
	lG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if gI == 0 {
		goto a1
	}
	lH = m.T0[gI].(func(*base.Module, int32, int32) int32)(m, p, n)
	a = m.M
	q = lH
do:
	if q != 0 {
		goto dp
	}
	it = p
	iu = 452
	goto aT
a1:
	lI = m.Env.PyObject_GetAttr(m, p, n)
	a = m.M
	q = lI
	goto do
dp:
	lJ = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[20])))
	gJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gJ {
		gK = t
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gJ + 1
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[20])))
	gK = lL
dq:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gL
	lM = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[24])))
	lN = *(*int32)(unsafe.Add(a, uint32(df)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, gK, df, lN)
	a = m.M
	if a7 == gL {
		goto dr
	}
	gM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gM {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = gM + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = a7
	I = a7
dt:
	lR = m.G5
	if I != lR {
		goto du
	}
	gP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = gP + 19817
	lS = m.G4
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_Format(m, lT, gP+122409, b)
	a = m.M
a2:
	ci = t
	cj = 0
	ck = c
	cl = h
	cm = p
	cn = q
	co = l
	cp = j
	cq = 454
	goto o
a3:
	ci = t
	cj = is
	ck = c
	cl = h
	cm = p
	cn = q
	co = l
	cp = j
	cq = 454
	goto o
dr:
	gN = m.Env.PyErr_Occurred(m)
	a = m.M
	if gN == 0 {
		goto a4
	}
	lO = m.G13
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = m.Env.PyErr_GivenExceptionMatches(m, gN, lP)
	a = m.M
	if lQ != 0 {
		goto dv
	}
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gO
	is = gO
	goto a3
a4:
	dg = Fn3697(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dg
	if dg == 0 {
		goto a2
	}
	I = dg
	goto dt
dv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
du:
	gQ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	lV = m.G9
	lW = m.G1
	if gQ == lV {
		goto dw
	}
	gR = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[37])))
	lX = m.G33
	if gQ != lX {
		goto dx
	}
dw:
	gS = m.Env.PyDict_Size(m, I)
	a = m.M
	gT = *(*int32)(unsafe.Add(a, uint32(I)))
	if gT <= 1073741823 {
		goto dy
	}
	a8 = I
	dj = 1
	dk = gS
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a8
	if a8 == 0 {
		goto a2
	}
	o = a8
	g0 = dj
	g1 = dk
dz:
	g2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < g2 {
		goto a6
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = g3
	if g3 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a6:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = a9
	g4 = 16
	bR = c + g4
	i = a9
	e = a9
	f = a9
a:
	if g0 == 0 {
		goto dA
	}
	l5 = m.Env.PyDict_Size(m, o)
	a = m.M
	if g1 == l5 {
		goto dB
	}
	l6 = m.G1
	l7 = m.G6
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	m.Env.PyErr_SetString(m, l8, l6+48271)
	a = m.M
	bS = -1
Z:
	switch bS + 1 {
	case 0:
		u = t
		v = i
		w = c
		r = 0
		x = h
		y = e
		z = p
		A = q
		B = f
		C = l
		s = o
		D = j
		E = 454
		goto c
	case 1:
		goto aa
	default:
	}
a7:
	g = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if i == 0 {
		goto ab
	}
	hn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hn {
		goto ab
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ho
	if ho != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(b)+208))
	hp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ml = m.G29
	if hp == ml {
		goto dC
	}
	mm = m.G28
	if hp != mm {
		goto dD
	}
	hq = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if hq != 2 {
		bb = hq
		goto a8
	}
	hr = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(hr)))
	hs = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hs {
		ht = hr
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hs + 1
	mn = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ht = mn
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ba
	dv = *(*int32)(unsafe.Add(a, uint32(ht)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(dv)))
	if hu <= 1073741823 {
		hB = hu
		dy = dv
		hC = ba
		goto a9
	}
	dz = dv
	dA = ba
ba:
	hD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hD {
		goto bb
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hE
	if hE != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	d = dz
	k = dA
ac:
	if e == 0 {
		goto ad
	}
	hN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hN {
		goto ad
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hO
	if hO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ad:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = hP
	if f == hP {
		goto ae
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hQ {
		goto ae
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hR
	if hR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ae:
	be = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mz = m.G25
	if be != mz {
		goto dF
	}
	hS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mA = m.G25
	if hS != mA {
		goto dG
	}
	n9 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	oa = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ne(n9, oa) != 0 {
		i = g
		e = k
		f = d
		goto a
	}
b:
	ii = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[20])))
	dP = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[21])))
	nu = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, nt, dP, nu)
	a = m.M
	if bg == 0 {
		goto dH
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ij {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ij + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bg
	bh = bg
dJ:
	il = m.Env.PySequence_Contains(m, bh, g)
	a = m.M
	if il < 0 {
		goto f
	}
	im = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < im {
		goto bc
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = in
	if in != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	if il != 0 {
		i = g
		e = k
		f = d
		goto a
	}
	ny = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(ny)+87)))
	if nz&16 == 0 {
		goto bd
	}
	nA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	io = *(*int32)(unsafe.Add(a, uint32(nA)+72))
	if io == 0 {
		goto bd
	}
	nB = m.T0[io].(func(*base.Module, int32, int32) int32)(m, p, g)
	a = m.M
	al = nB
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = al
	ip = 456
	if al == 0 {
		b0 = ip
		goto u
	}
	nD = m.Env.PyObject_SetItem(m, t, g, al)
	a = m.M
	if nD < 0 {
		b0 = ip
		goto u
	}
	iq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iq {
		goto be
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ir
	if ir != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	i = g
	e = k
	f = d
	goto a
bf:
	o = ak
	g0 = 0
	g1 = gV
	goto dz
dx:
	if gR == 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = I
	gV = 0
	ak = m.Env.PyObject_VectorcallMethod(m, gR, b+192, int32(-2147483647), gV)
	a = m.M
	if ak != 0 {
		goto dM
	}
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gW
	is = gW
	goto a3
dy:
	gU = 1
	*(*int32)(unsafe.Add(a, uint32(I))) = gT + gU
	a8 = I
	dj = gU
	dk = gS
	goto a5
v:
	a8 = bP
	dj = bQ
	dk = 0
	goto a5
dL:
	l4 = m.Env.PyObject_GetIter(m, I)
	a = m.M
	bP = l4
	bQ = 0
	goto v
dM:
	gX = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	lY = m.G29
	if gX == lY {
		goto bf
	}
	lZ = m.G28
	if gX == lZ {
		goto bf
	}
	dh = m.Env.PyObject_GetIter(m, ak)
	a = m.M
	di = 0
	gY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gY {
		bP = dh
		bQ = di
		goto v
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gZ
	if gZ != 0 {
		bP = dh
		bQ = di
		goto v
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	bP = dh
	bQ = di
	goto v
u:
	u = t
	v = g
	w = c
	r = 0
	x = h
	y = k
	z = p
	A = q
	B = d
	C = l
	s = o
	D = j
	E = b0
	goto c
dN:
	b0 = 455
	goto u
w:
	mi = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(mi)+87)))
	if mj&4 == 0 {
		goto dO
	}
	hh = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if hh != 2 {
		goto dP
	}
	ds = *(*int32)(unsafe.Add(a, uint32(K)+16))
	hi = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < hi {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = hi + 1
dQ:
	dt = *(*int32)(unsafe.Add(a, uint32(K)+20))
	hj = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < hj {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = hj + 1
dR:
	hk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hk {
		goto bg
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hl
	if hl != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ds
	goto a7
aa:
	he = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < he {
		goto bh
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hf
	if hf != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bh:
	hg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hg {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = hg + 1
dS:
	ap = q
	aq = t
	ar = i
	as = c
	at = h
	au = e
	av = p
	aw = q
	ax = f
	ay = l
	az = j
	goto D
dA:
	g9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	mc = m.G29
	if g9 != mc {
		goto dT
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+216))
	md = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if md <= dn {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dn + 1
	do = *(*int32)(unsafe.Add(a, uint32(o+g4+dn<<2)))
	ha = *(*int32)(unsafe.Add(a, uint32(do)))
	if ha < 1073741824 {
		dr = do
		hc = ha
		goto bi
	}
	K = do
	goto w
dB:
	l9 = m.Env.PyDict_Next(m, o, b+216, b+192, b+220)
	a = m.M
	if l9 == 0 {
		bS = 0
		goto Z
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+192))
	g5 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < g5 {
		g6 = dl
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = g5 + 1
	ma = *(*int32)(unsafe.Add(a, uint32(b)+192))
	g6 = ma
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = g6
	dm = *(*int32)(unsafe.Add(a, uint32(b)+220))
	g7 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < g7 {
		g8 = dm
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = g7 + 1
	mb = *(*int32)(unsafe.Add(a, uint32(b)+220))
	g8 = mb
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g8
	bS = 1
	goto Z
dW:
	hd = m.Env.PyIter_Next(m, o)
	a = m.M
	if hd != 0 {
		K = hd
		goto w
	}
	mh = Fn3738(m)
	a = m.M
	bS = mh
	goto Z
bi:
	*(*int32)(unsafe.Add(a, uint32(dr))) = hc + 1
	K = dr
	goto w
dT:
	me = m.G28
	if g9 != me {
		goto dW
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+216))
	mf = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if mf <= dp {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dp + 1
	mg = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(mg+dp<<2)))
	hb = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741824 <= hb {
		K = dq
		goto w
	}
	dr = dq
	hc = hb
	goto bi
dO:
	mk = Fn3740(m, K, b+212, b+208)
	a = m.M
	if mk == 0 {
		goto a7
	}
	u = t
	v = i
	w = c
	r = 0
	x = h
	y = e
	z = p
	A = q
	B = f
	C = l
	s = o
	D = j
	E = 454
	goto c
dP:
	du = 0
	hm = 454
	if hh < du {
		u = t
		v = i
		w = c
		r = du
		x = h
		y = e
		z = p
		A = q
		B = f
		C = l
		s = o
		D = j
		E = hm
		goto c
	}
	Fn3739(m, K)
	a = m.M
	u = t
	v = i
	w = c
	r = du
	x = h
	y = e
	z = p
	A = q
	B = f
	C = l
	s = o
	D = j
	E = hm
	goto c
f:
	goto dN
x:
	if bZ == 0 {
		i = g
		e = k
		f = d
		goto a
	}
	goto b
dX:
	nr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ns = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bZ = base.B2i32(nr-ns == 0)
	goto x
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hI
	ig = m.G1
	if aE != 0 {
		goto dZ
	}
	ih = 27185
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ig + ih
	no = m.G17
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	nq = m.Env.PyErr_Format(m, np, ig+52540, b+48)
	a = m.M
	u = t
	v = g
	w = c
	r = dE
	x = h
	y = e
	z = p
	A = q
	B = f
	C = l
	s = o
	D = j
	E = dB
	goto c
d1:
	hG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hG {
		goto bj
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hH
	if hH != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bj:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dC
	mv = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(mv)+112))
	aE = m.T0[dD].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aE
	if aE == dC {
		hI = dC
		goto d2
	}
	bd = m.T0[dD].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	if bd != 0 {
		goto d3
	}
	hI = 1
d2:
	hJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hJ {
		goto bk
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hK
	if hK != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bk:
	dE = 0
	mw = Fn3738(m)
	a = m.M
	if mw == dE {
		goto dY
	}
	u = t
	v = g
	w = c
	r = dE
	x = h
	y = e
	z = p
	A = q
	B = f
	C = l
	s = o
	D = j
	E = dB
	goto c
bl:
	u = t
	v = g
	w = c
	r = 0
	x = h
	y = e
	z = p
	A = q
	B = f
	C = l
	s = o
	D = j
	E = hF
	goto c
dD:
	dB = 454
	L = m.Env.PyObject_GetIter(m, H)
	a = m.M
	if L != 0 {
		goto d1
	}
	hF = dB
	goto bl
a9:
	*(*int32)(unsafe.Add(a, uint32(dy))) = hB + 1
	dz = dy
	dA = hC
	goto ba
d4:
	bc = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bc
	hz = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hz {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = hz + 1
d5:
	dx = *(*int32)(unsafe.Add(a, uint32(H)+20))
	hA = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741824 <= hA {
		dz = dx
		dA = bc
		goto ba
	}
	hB = hA
	dy = dx
	hC = bc
	goto a9
a8:
	if bb < 3 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	mo = m.G1
	mp = m.G17
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = m.Env.PyErr_Format(m, mq, mo+122329, b+16)
	a = m.M
	hF = 454
	goto bl
dC:
	hv = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if hv == 2 {
		goto d4
	}
	bb = hv
	goto a8
d6:
	dw = 0
	hw = 454
	if !(dw <= bb) {
		u = t
		v = g
		w = c
		r = dw
		x = h
		y = e
		z = p
		A = q
		B = f
		C = l
		s = o
		D = j
		E = hw
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb
	hx = m.G1
	if bb == 1 {
		goto d7
	}
	hy = 27185
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hx + hy
	ms = m.G17
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = m.Env.PyErr_Format(m, mt, hx+52540, b+32)
	a = m.M
	u = t
	v = g
	w = c
	r = dw
	x = h
	y = e
	z = p
	A = q
	B = f
	C = l
	s = o
	D = j
	E = hw
	goto c
d7:
	hy = 122704
	goto d8
d3:
	mx = m.T0[dD].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	my = Fn3737(m, mx)
	a = m.M
	if !(0 <= my) {
		aH = L
		b5 = c
		b6 = bd
		b7 = h
		b8 = q
		b9 = l
		ca = j
		cb = 454
		cc = g
		cd = o
		ce = p
		cf = t
		cg = e
		ch = f
		goto y
	}
	hL = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hL {
		d = bd
		k = aE
		goto ac
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hM
	if hM != 0 {
		d = bd
		k = aE
		goto ac
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	d = bd
	k = aE
	goto ac
d:
	if ad < 0 {
		goto f
	}
	bZ = ad
	goto x
af:
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
	ad = dN
	goto d
g:
	Y = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if Y == 0 {
		goto f
	}
	nj = m.G22
	if Y == nj {
		goto bm
	}
	nk = m.G21
	if Y == nk {
		goto bm
	}
	nl = m.G5
	if Y != nl {
		goto d9
	}
bm:
	nm = m.G22
	bY = base.B2i32(Y == nm)
ea:
	id = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < id {
		ad = bY
		goto d
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ie
	if ie != 0 {
		ad = bY
		goto d
	}
	dN = bY
	dO = Y
	goto af
dF:
	mI = m.G24
	if be != mI {
		goto eb
	}
	if d == c {
		goto b
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mJ = m.G24
	if hW != mJ {
		goto ec
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bU != dG {
		goto ed
	}
	bf = int32(uint32(bU) >> 3)
ee:
	if bf == 0 {
		goto b
	}
	if bf == 1 {
		goto dX
	}
	h1 = bf << 2
	dH = bf
	dI = c + 8 + h1
	dJ = d + h1 + 8
ef:
	mK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	mL = *(*int32)(unsafe.Add(a, uint32(dI)))
	h2 = mK - mL
	if uint32(dH) < 2 {
		goto eg
	}
	h3 = -4
	if h2 == 0 {
		dH = dH + -1
		dI = dI + h3
		dJ = dJ + h3
		goto ef
	}
eg:
	bZ = base.B2i32(h2 == 0)
	goto x
dG:
	mB = m.G24
	if hS != mB {
		goto g
	}
	bw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(dF) {
		goto eh
	}
	mC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(bw, base.F64_convert_i32_s(mC*(1-dF&3))) != 0 {
		i = g
		e = k
		f = d
		goto a
	}
	goto b
eh:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bw)<<1) {
		i = g
		e = k
		f = d
		goto a
	}
	hT = dF & 3
	if base.F64_ge(bw, float64(0)) == 0 {
		goto ei
	}
	if 1 < uint32(hT) {
		i = g
		e = k
		f = d
		goto a
	}
	if base.F64_lt(bw, float64(1.073741824e+09)) != 0 {
		i = g
		e = k
		f = d
		goto a
	}
ej:
	W = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if W == 0 {
		goto f
	}
	mD = m.G22
	if W == mD {
		goto bn
	}
	mE = m.G21
	if W == mE {
		goto bn
	}
	mF = m.G5
	if W != mF {
		goto ek
	}
bn:
	mG = m.G22
	bT = base.B2i32(W == mG)
el:
	hU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hU {
		ad = bT
		goto d
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hV
	if hV == 0 {
		dN = bT
		dO = W
		goto af
	}
	ad = bT
	goto d
ei:
	if hT == 0 {
		i = g
		e = k
		f = d
		goto a
	}
	if base.F64_gt(bw, float64(-1.073741824e+09)) != 0 {
		i = g
		e = k
		f = d
		goto a
	}
	goto ej
ek:
	mH = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	bT = mH
	goto el
eb:
	mT = m.G26
	if be != mT {
		goto em
	}
	if d == c {
		goto b
	}
	mU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mV = m.G26
	if mU != mV {
		goto g
	}
	mW = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	bZ = base.B2i32(mW != 0)
	goto x
ec:
	mM = m.G25
	if hW != mM {
		goto g
	}
	bx = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(dK) {
		goto en
	}
	mN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(bx, base.F64_convert_i32_s(mN*(1-dK&3))) != 0 {
		i = g
		e = k
		f = d
		goto a
	}
	goto b
ed:
	hX = 3
	hY = bU & hX
	if hY != dG&hX {
		i = g
		e = k
		f = d
		goto a
	}
	hZ = 3
	h0 = int32(uint32(bU) >> (uint(hZ) % 32))
	if base.B2i32(h0-int32(uint32(dG)>>(uint(hZ)%32)) != 0)&base.B2i32(hY != 1) != 0 {
		i = g
		e = k
		f = d
		goto a
	}
	bf = h0
	goto ee
en:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bx)<<1) {
		i = g
		e = k
		f = d
		goto a
	}
	h4 = dK & 3
	if base.F64_ge(bx, float64(0)) == 0 {
		goto eo
	}
	if 1 < uint32(h4) {
		i = g
		e = k
		f = d
		goto a
	}
	if base.F64_lt(bx, float64(1.073741824e+09)) != 0 {
		i = g
		e = k
		f = d
		goto a
	}
ep:
	X = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if X == 0 {
		goto f
	}
	mO = m.G22
	if X == mO {
		goto bo
	}
	mP = m.G21
	if X == mP {
		goto bo
	}
	mQ = m.G5
	if X != mQ {
		goto eq
	}
bo:
	mR = m.G22
	bV = base.B2i32(X == mR)
er:
	h5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < h5 {
		ad = bV
		goto d
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = h6
	if h6 == 0 {
		dN = bV
		dO = X
		goto af
	}
	ad = bV
	goto d
eo:
	if h4 == 0 {
		i = g
		e = k
		f = d
		goto a
	}
	if base.F64_gt(bx, float64(-1.073741824e+09)) != 0 {
		i = g
		e = k
		f = d
		goto a
	}
	goto ep
eq:
	mS = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	bV = mS
	goto er
em:
	mX = m.G30
	if be != mX {
		goto es
	}
	if d == c {
		goto b
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mY = m.G30
	if h7 != mY {
		goto et
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dL != mZ {
		i = g
		e = k
		f = d
		goto a
	}
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if m0 != m1 {
		i = g
		e = k
		f = d
		goto a
	}
	if dL == 1 {
		goto b
	}
	m2 = m.Env.Memcmp(m, d+16, bR, dL)
	a = m.M
	if m2 != 0 {
		i = g
		e = k
		f = d
		goto a
	}
	goto b
es:
	m8 = m.G31
	if be != m8 {
		goto g
	}
	if d == c {
		goto b
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m9 = m.G31
	if h9 != m9 {
		goto eu
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	na = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bW != na {
		i = g
		e = k
		f = d
		goto a
	}
	if bW == 0 {
		goto b
	}
	ia = *(*int32)(unsafe.Add(a, uint32(d)+20))
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(ia))))
	ib = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(ib))))
	if nb != nc {
		i = g
		e = k
		f = d
		goto a
	}
	if bW == 1 {
		goto b
	}
	nd = m.Env.Memcmp(m, ia, ib, bW)
	a = m.M
	if nd != 0 {
		i = g
		e = k
		f = d
		goto a
	}
	goto b
et:
	m3 = m.G31
	if h7 != m3 {
		goto g
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	m4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dM != m4 {
		i = g
		e = k
		f = d
		goto a
	}
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(h8))))
	if m5 != m6 {
		i = g
		e = k
		f = d
		goto a
	}
	if dM == 1 {
		goto b
	}
	m7 = m.Env.Memcmp(m, d+16, h8, dM)
	a = m.M
	if m7 != 0 {
		i = g
		e = k
		f = d
		goto a
	}
	goto b
eu:
	ne = m.G30
	if h9 != ne {
		goto g
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	nf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bX != nf {
		i = g
		e = k
		f = d
		goto a
	}
	if bX == 0 {
		goto b
	}
	ic = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(ic))))
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if ng != nh {
		i = g
		e = k
		f = d
		goto a
	}
	if bX == 1 {
		goto b
	}
	ni = m.Env.Memcmp(m, ic, bR, bX)
	a = m.M
	if ni != 0 {
		i = g
		e = k
		f = d
		goto a
	}
	goto b
d9:
	nn = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	bY = nn
	goto ea
dZ:
	ih = 122704
	goto d0
dH:
	ik = m.Env.PyErr_Occurred(m)
	a = m.M
	if ik == 0 {
		goto bp
	}
	nv = m.G13
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = m.Env.PyErr_GivenExceptionMatches(m, ik, nw)
	a = m.M
	if nx != 0 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	b0 = 455
	goto u
bp:
	dQ = Fn3697(m, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dQ
	if dQ == 0 {
		goto f
	}
	bh = dQ
	goto dJ
ev:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bp
bd:
	nC = m.Env.PyObject_GetAttr(m, p, g)
	a = m.M
	al = nC
	goto dK
cI:
	ix = m.Env.PyErr_Occurred(m)
	a = m.M
	if ix == 0 {
		goto ew
	}
	nG = m.G13
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	nI = m.Env.PyErr_GivenExceptionMatches(m, ix, nH)
	a = m.M
	if nI == 0 {
		goto aO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ew:
	iy = Fn3697(m, dS)
	a = m.M
	if iy == 0 {
		goto aO
	}
	R = iy
	goto aH
aI:
	iC = R
	iD = aZ
	iE = 447
	goto aS
cJ:
	nK = m.G24
	if dT != nK {
		goto ex
	}
	nL = m.G24
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+44))
	nN = m.T0[nM].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	bj = nN
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bj
	if bj == 0 {
		goto aI
	}
	bk = bj
	goto cL
ex:
	nO = m.G25
	if dT == nO {
		nP = m.G25
		nQ = *(*int32)(unsafe.Add(a, uint32(nP)+44))
		nR = m.T0[nQ].(func(*base.Module, int32) int32)(m, n)
		a = m.M
		bj = nR
		goto bq
	}
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[29])))
	nU = m.Env.PyObject_Format(m, n, nT)
	a = m.M
	bj = nU
	goto bq
cW:
	iZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iZ {
		goto br
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = i0
	if i0 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
br:
	i1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < i1 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = i1 + 1
ey:
	b1 = 0
	ap = an
	aq = b1
	ar = b1
	as = c
	at = h
	au = b1
	av = b1
	aw = an
	ax = 0
	ay = l
	az = j
	goto D
}
func Fn5263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bU, k3, b, a9, k4, k5, k6, ev, k7, k8, ab, g, cN, k9, la, cO int32
	var lb, E, ba, ew, S, bb, h, cP, i, bc, ex, ey, ez, eA, eB, eC int32
	var lc, ld, le, lf, c, l, eD, lg, lh, eE, j, eF, eG, F, cQ, eH int32
	var li, cR, lj, bd, eI, eJ, lk, ll, lm, eK, T, ln, eL, lo, eM, lp int32
	var lq, U, G, eN, eO, lr, ls, bV, cS, eP, eQ, eR, eS, eT, eU, eV int32
	var be, eW, lt, bW, eX, eY, bX, eZ, e0, bf, lu, e1, e2, au, lv, e3 int32
	var e4, lw, lx, e5, k, e6, ly, e7, e8, av, cT, e9, fa, cU, lz, cV int32
	var ac, lA, bY, cW, fb, fc, fd, fe, ff, bg, fg, fh, fi, bZ, b0, fj int32
	var fk, fl, fm, fn, fo, cX, fp, fq, V, cY, b1, lB, cZ, aw, lC, fr int32
	var c0, fs, c1, ft, lD, ax, ay, b2, fu, lE, c2, lF, bh, fv, fw, lG int32
	var lH, lI, fx, W, lJ, fy, lK, fz, lL, lM, O, az, fA, fB, fC, lN int32
	var c3, lO, bi, fD, fE, lP, lQ, lR, fF, lS, lT, c4, fG, fH, aA, lU int32
	var lV, b3, c5, fI, fJ, fK, fL, bj, fM, fN, aB, fO, lW, ad, fP, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, aC, f0, f1, f2, lX, lY, bk int32
	var f3, f4, f5, bl, f6, f7, f8, lZ, l4, b4, f9, ga, gb, gc, H, I int32
	var aO, b5, gd, ge, ae, af, bm, gf, b6, gg, gh, gi, gj, gk, gl, gm int32
	var gn, c6, c7, c8, aP, l5, gp, l6, l7, l8, gq, l9, ma, mb, mc, K int32
	var gr, gs, gt, gu, md, me, mf, mg, mh, c9, gv, gw, mi, da, gx, b7 int32
	var gy, gz, gA, gB, bn, gC, gD, gE, d, gF, gG, mj, db, mk, bo, gH int32
	var gI, ml, mm, mn, gJ, dc, aD, mo, gK, mp, gL, mq, mr, P, dd, gM int32
	var gN, gO, gP, ms, mt, mu, mv, mw, aQ, bp, gQ, gR, de, df, gS, gT int32
	var b8, ag, b9, ca, mx, my, bq, gU, mz, cb, gV, gW, dg, gX, gY, gZ int32
	var g0, e, g1, cc, dh, mA, g2, mB, cd, g3, br, mC, mD, ah, di, mE int32
	var g4, mF, g5, mG, mH, dj, g6, g7, dk, mI, mJ, ai, mK, g8, mL, g9 int32
	var mM, mN, X, ha, hb, mO, mP, dl, dm, hc, hd, he, hf, dn, hg, bs int32
	var hh, hi, hj, hk, mQ, aR, aE, mR, mS, ce, do, hl, hm, hn, ho, cf int32
	var hp, bt, hq, mT, aF, hr, n, hs, ht, hu, hv, hw, hx, hy, hz, cg int32
	var mU, mV, aj, dp, hA, mW, hB, mX, hC, mY, mZ, aG, hD, hE, hF, hG int32
	var bu, hH, m0, m1, dq, bv, hI, hJ, dr, ds, hK, hL, ch, aH, ci, hM int32
	var hN, hO, hP, hQ, m2, Y, bw, m3, m4, Z, m5, m6, ak, hR, m7, hS int32
	var m8, hT, m9, na, al, hU, hV, hW, hX, nb, nc, am, dt, nd, ne, du int32
	var dv, hY, hZ, h0, h1, aS, h2, cj, h3, nf, aI, h4, aT, h5, h6, h7 int32
	var h8, h9, ia, ib, ic, ng, nh, ck, dw, id, ie, ig, ih, ii, dx, bx int32
	var ij, dy, ik, il, im, in, io, ip, iq, ir, ni, nj, aa, cl, nk, nl int32
	var an, nm, is, nn, it, no, np, aU, dz, iu, iv, nq, nr, aV, aW, iw int32
	var ix, dA, dB, iy, iz, cm, by, aJ, cn, dC, iA, iB, iC, iD, dD, f int32
	var ao, dE, iE, ns, nt, aX, bz, iF, iG, dF, dG, iH, iI, co, bA, aK int32
	var cp, J, iJ, iK, iL, aY, bB, nu, nv, ap, nw, iM, nx, iN, ny, nz int32
	var Q, iO, iP, aq, iQ, iR, iS, nA, iT, nB, nC, cq, dH, iU, iV, iW int32
	var iX, dI, bC, iY, iZ, ar, i0, i1, i2, i3, i4, i5, cr, nD, nE, as int32
	var nF, i6, nG, i7, nH, nI, o, i8, i9, dJ, dK, nJ, nK, at, dL, nL int32
	var ja, nM, jb, nN, nO, R, jc, jd, je, dM, bD, nP, nQ, nR, nS, aZ int32
	var nT, nU, dN, dO, jf, jg, jh, ji, a0, cs, jj, jk, nV, nW, aL, jl int32
	var nX, jm, jn, jo, jp, jq, jr, js, dP, jt, ju, jv, nY, nZ, n0, ct int32
	var dQ, jw, jx, jy, jz, jA, jB, a1, jC, n1, aM, jD, n2, n3, dR, jE int32
	var jF, jG, jH, jI, jJ, dS, jK, jL, n4, dT, dU, dV, cu, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, jM, d6, d7, d8, d9, jN, cv, bE, jO int32
	var cw, cx, cy, cz, ea, eb, ec, ed, ee, ef, eg, eh, bF, bG, cA, jP int32
	var jQ, jR, jS, jT, jU, cB, cC, cD, jV, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, j4, j5, j6, bH, cE, cF, cG, cH, j7, j8, j9, ka, kb, kc, kd int32
	var a2, ke, kf, cI, L, N, cJ, kg, kh, ki, kj, kk, kl, aN, p, q int32
	var r, s, t, u, v, w, x, y, z, A, B, C, D, a3, ei, ej int32
	var ek, a4, a5, el, a6, a7, em, en, eo, ep, eq, er, es, et, eu, cK int32
	var km, kn, cL, ko, kp, kq, kr, ks, kt, cM, ku, kv, kw, kx, ky, kz int32
	var kA, kB, kC, bI, bJ, bK, a8, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS int32
	var kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2 int32
	_ = mu
	bU = 0
	k3 = m.G0
	b = k3 - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bU
	a9 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k6
	ev = 733
	k7 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[41])))
	k8 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[42])))
	ab = Fn4923(m, k7, b+16, 3, k8, 1)
	a = m.M
	if ab != 0 {
		goto bv
	}
	g = 0
	a3 = g
	ei = g
	ej = g
	ek = g
	a4 = bU
	a5 = g
	el = ev
	a6 = g
	a7 = g
	em = g
	en = g
	eo = g
	ep = g
	eq = g
	er = g
	es = g
	et = g
	eu = g
Z:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cK == 0 {
		goto k
	}
	km = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < km {
		goto k
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = kn
	if kn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
k:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cL == 0 {
		goto l
	}
	ko = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ko {
		goto l
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kp
	if kp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
l:
	if a5 == 0 {
		goto m
	}
	kq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kq {
		goto m
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = kr
	if kr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
m:
	if a7 == 0 {
		goto n
	}
	ks = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ks {
		goto n
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kt
	if kt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
n:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cM == 0 {
		goto o
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ku {
		goto o
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kv
	if kv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
o:
	if a3 == 0 {
		goto p
	}
	kw = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kw {
		goto p
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kx
	if kx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
p:
	if a6 == 0 {
		goto q
	}
	ky = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ky {
		goto q
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kz
	if kz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
q:
	if a4 == 0 {
		goto r
	}
	kA = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kA {
		goto r
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kB
	if kB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
r:
	kC = m.G1
	Fn4944(m, kC+80240, el, kC+3579)
	a = m.M
	bI = ei
	bJ = ej
	bK = ek
	a8 = 0
	bL = em
	bM = en
	bN = eo
	bO = ep
	bP = eq
	bQ = er
	bR = es
	bS = et
	bT = eu
bw:
	if bT == 0 {
		goto s
	}
	kD = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kD {
		goto s
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kE
	if kE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
s:
	if bS == 0 {
		goto t
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kF {
		goto t
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kG
	if kG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
t:
	if bR == 0 {
		goto u
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kH {
		goto u
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kI
	if kI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
u:
	if bQ == 0 {
		goto v
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kJ {
		goto v
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kK
	if kK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
v:
	if bJ == 0 {
		goto w
	}
	kL = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < kL {
		goto w
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = kM
	if kM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
w:
	if bP == 0 {
		goto x
	}
	kN = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < kN {
		goto x
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = kO
	if kO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
x:
	if bO == 0 {
		goto y
	}
	kP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kP {
		goto y
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kQ
	if kQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
y:
	if a8 == 0 {
		goto z
	}
	kR = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kR {
		goto z
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kS
	if kS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
z:
	if bN == 0 {
		goto A
	}
	kT = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < kT {
		goto A
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = kU
	if kU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
A:
	if bM == 0 {
		goto B
	}
	kV = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < kV {
		goto B
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = kW
	if kW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
B:
	if bI == 0 {
		goto C
	}
	kX = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < kX {
		goto C
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = kY
	if kY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
C:
	if bK == 0 {
		goto D
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < kZ {
		goto D
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = k0
	if k0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
D:
	if bL == 0 {
		goto E
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < k1 {
		goto E
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = k2
	if k2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
E:
	m.G0 = b + 48
	return a8
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	cN = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[40])))
	la = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[39])))
	cO = 0
	lb = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[38])))
	E = Fn4924(m, ab, lb)
	a = m.M
	if E == cO {
		cP = cO
		goto aa
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ba + 1
	if ba == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	ew = 0
	S = Fn4924(m, ab, la)
	a = m.M
	if S == ew {
		cP = ew
		goto aa
	}
	bb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bb {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bb + 1
	if bb == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bb
	if bb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
G:
	h = Fn4924(m, ab, k9)
	a = m.M
	if h != 0 {
		goto bx
	}
	cP = S
aa:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	a3 = i
	ei = i
	ej = i
	ek = i
	a4 = cO
	a5 = i
	el = ev
	a6 = i
	a7 = i
	em = i
	en = i
	eo = i
	ep = i
	eq = i
	er = i
	es = i
	et = cP
	eu = E
	goto Z
bx:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bc + 1
	if bc == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	if bc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741824 <= ex {
		goto ab
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ey
	if ey != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ab:
	ez = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+52))
	eB = *(*int32)(unsafe.Add(a, uint32(ez)+56))
	if eB == 0 {
		goto ac
	}
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	if eC == 0 {
		goto ac
	}
	lc = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, E, l1)
	a = m.M
	c = lc
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	if c != 0 {
		goto by
	}
	l = 0
	p = l
	q = l
	r = l
	s = l
	t = l
	u = l
	v = 735
	w = l
	x = l
	y = l
	z = l
	A = l
	B = l
	C = l
	D = l
a:
	a3 = p
	ei = q
	ej = r
	ek = s
	a4 = t
	a5 = u
	el = v
	a6 = w
	a7 = x
	em = y
	en = z
	eo = A
	ep = B
	eq = C
	er = D
	es = h
	et = S
	eu = E
	goto Z
ac:
	if eA == 0 {
		goto bz
	}
	ld = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	if ld != 0 {
		le = Fn4948(m, E, l1)
		a = m.M
		c = le
		goto ad
	}
bz:
	lf = Fn4949(m, E, l1)
	a = m.M
	c = lf
	goto ad
by:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	eD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eD {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eD + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	eE = 0
	j = m.Env.PyObject_VectorcallMethod(m, lh, b+16, int32(-2147483646), eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	eF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eF {
		goto ae
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eG
	if eG != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if j == 0 {
		F = 0
		p = F
		q = F
		r = F
		s = F
		t = eE
		u = F
		v = 736
		w = F
		x = F
		y = F
		z = F
		A = F
		B = F
		C = F
		D = c
		goto a
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cQ
	eH = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[44])))
	cR = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[45])))
	lj = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, li, cR, lj)
	a = m.M
	if bd == cQ {
		goto bB
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eI {
		T = bd
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eI + 1
	T = bd
af:
	ln = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[46])))
	lo = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(lo)+72))
	if eM == 0 {
		goto bC
	}
	lp = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, T, eL)
	a = m.M
	U = lp
bD:
	G = 737
	if U == 0 {
		ke = T
		kf = G
		goto ag
	}
	eN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eN {
		goto ah
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eO
	if eO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	lr = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ls = m.G27
	if lr == ls {
		goto bE
	}
	eT = b + 20
	eU = 0
	eV = -2147483648
	be = U
bF:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eU
	lt = Fn4931(m, be, eT, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lt
	bW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bW == eW {
		goto I
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eX {
		goto I
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = eY
	if eY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
I:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bX
	eZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eZ {
		goto ai
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e0
	if e0 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ai:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bf == 0 {
		L = bX
		N = G
		goto b
	}
	lu = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[47])))
	au = m.Env.X_PyType_Lookup(m, e1, e2)
	a = m.M
	if au == 0 {
		goto bG
	}
	lv = *(*int32)(unsafe.Add(a, uint32(au)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(lv)+136))
	if e3 != 0 {
		goto bH
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e4 {
		k = au
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = e4 + 1
	k = au
aj:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e6
	ly = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[48])))
	av = m.Env.X_PyType_Lookup(m, e7, e8)
	a = m.M
	if av == e6 {
		goto bI
	}
	cT = *(*int32)(unsafe.Add(a, uint32(av)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(cT)+136))
	if e9 != 0 {
		goto bJ
	}
	fa = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fa {
		cV = cT
		ac = av
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fa + 1
	cV = cT
	ac = av
ak:
	lA = m.G27
	if cV == lA {
		goto bK
	}
	ff = 0
	bg = ac
	fg = -2147483648
	fh = b + 20
bL:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ff
	bZ = Fn4931(m, bg, fh, fg)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b0 == fi {
		goto J
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fj {
		goto J
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = fk
	if fk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fl {
		goto al
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fm
	if fm != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
al:
	if bZ == 0 {
		goto K
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fn {
		goto am
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fo
	if fo != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
am:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fp = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fp {
		goto an
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = fq
	if fq != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
an:
	V = b + 20
	cY = b + 16 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	b1 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lB = *(*int32)(unsafe.Add(a, uint32(b1)+92))
	cZ = lB
bM:
	aw = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if aw == 0 {
		goto bN
	}
	lC = m.G5
	if aw != lC {
		goto bO
	}
bN:
	fr = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	if fr != 0 {
		cZ = fr
		goto bM
	}
	c0 = 0
	ax = c0
	ay = c0
	b2 = c0
bP:
	fu = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[44])))
	c2 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[45])))
	lF = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, lE, c2, lF)
	a = m.M
	if bh == 0 {
		goto bQ
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fv {
		W = bh
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fv + 1
	W = bh
ao:
	lJ = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[49])))
	lK = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if fz == 0 {
		goto bR
	}
	lL = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, W, fy)
	a = m.M
	O = lL
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	az = 744
	if O == 0 {
		H = W
		I = az
		goto c
	}
	fA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fA {
		goto ap
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fB
	if fB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ap:
	fC = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[44])))
	c3 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[50])))
	lO = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, lN, c3, lO)
	a = m.M
	if bi == 0 {
		goto bT
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fD {
		aA = bi
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fD + 1
	aA = bi
aq:
	lU = *(*int32)(unsafe.Add(a, uint32(O)+4))
	lV = m.G27
	if lU == lV {
		goto bU
	}
	bj = O
	fM = V
	fN = -2147483647
	aB = 0
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aA
	fO = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lW
	ad = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	if ad != 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ae = aA
	af = aB
	bm = 744
e:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gf
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b6 == gf {
		goto L
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gg {
		goto L
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gh
	if gh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
L:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gi
	if ae == gi {
		goto M
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gj {
		goto M
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gk
	if gk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	if af == 0 {
		goto N
	}
	gl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gl {
		goto N
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gm
	if gm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
N:
	gn = m.G1
	Fn4944(m, gn+80240, bm, gn+3579)
	a = m.M
	Fn5254(m, b1, b+44, b+40, b+36)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c8
	aP = m.Env.PyTuple_FromArray(m, b+16, int32(3))
	a = m.M
	if aP == 0 {
		goto O
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(l5)+64))
	if gp != 0 {
		goto bX
	}
	l6 = m.Env.PyObject_Call(m, k, aP, int32(0))
	a = m.M
	K = l6
ar:
	gr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gr {
		goto as
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gs
	if gs != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
as:
	gt = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gt {
		goto at
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gu
	if gu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
at:
	if K == 0 {
		goto O
	}
	md = m.G22
	if K == md {
		goto au
	}
	me = m.G21
	if K == me {
		goto au
	}
	mf = m.G5
	if K != mf {
		goto bY
	}
au:
	mg = m.G22
	c9 = base.B2i32(K == mg)
bZ:
	gv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gv {
		goto av
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gw
	if gw != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
av:
	if c9 < 0 {
		goto O
	}
	if c9 != 0 {
		goto b0
	}
	mi = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn4969(m, mi, c6, c7, c8)
	a = m.M
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = da
O:
	gx = *(*int32)(unsafe.Add(a, uint32(b1)+92))
	b7 = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = b2
	if b7 == 0 {
		goto P
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gy {
		goto P
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gz
	if gz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
P:
	if ay == 0 {
		goto Q
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gA {
		goto Q
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gB
	if gB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Q:
	bn = 0
	if ax == bn {
		L = bn
		N = G
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gC {
		L = bn
		N = G
		goto b
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gD
	if gD != 0 {
		L = bn
		N = G
		goto b
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	L = bn
	N = G
b:
	cJ = 0
	kg = cJ
	kh = L
	ki = cJ
	kj = N
	kk = cJ
	kl = cJ
b1:
	aN = 0
	p = kg
	q = aN
	r = j
	s = aN
	t = kh
	u = ki
	v = kj
	w = kk
	x = kl
	y = aN
	z = aN
	A = aN
	B = aN
	C = aN
	D = c
	goto a
aw:
	L = 0
	N = 737
	goto b
bB:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto b2
	}
	lk = m.G13
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_GivenExceptionMatches(m, eJ, ll)
	a = m.M
	if lm == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	eK = Fn4947(m, cR)
	a = m.M
	if eK == 0 {
		goto aw
	}
	T = eK
	goto af
bC:
	lq = m.Env.PyObject_GetAttr(m, T, eL)
	a = m.M
	U = lq
	goto bD
ag:
	cI = 0
	kg = cI
	kh = cI
	ki = ke
	kj = kf
	kk = cI
	kl = cI
	goto b1
bE:
	bV = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bV
	cS = *(*int32)(unsafe.Add(a, uint32(U)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eP {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = eP + 1
b3:
	eQ = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < eQ {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = eQ + 1
b4:
	eR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eR {
		goto ax
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eS
	if eS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ax:
	eT = b + 16
	eU = bV
	eV = 1
	be = cS
	goto bF
bH:
	e5 = m.T0[e3].(func(*base.Module, int32, int32, int32) int32)(m, au, bf, e1)
	a = m.M
	if e5 == 0 {
		L = bX
		N = G
		goto b
	}
	k = e5
	goto aj
bG:
	lw = m.G4
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	m.Env.PyErr_SetObject(m, lx, e2)
	a = m.M
	L = bX
	N = G
	goto b
ay:
	a2 = 0
	p = j7
	q = a2
	r = j
	s = a2
	t = j8
	u = j9
	v = ka
	w = kb
	x = kc
	y = a2
	z = a2
	A = a2
	B = a2
	C = kd
	D = c
	goto a
f:
	cH = 0
	j7 = cH
	j8 = cE
	j9 = cH
	ka = cF
	kb = cH
	kc = cH
	kd = cG
	goto ay
g:
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gF
	gG = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[44])))
	db = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[53])))
	mk = *(*int32)(unsafe.Add(a, uint32(db)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, mj, db, mk)
	a = m.M
	if bo == gF {
		goto b5
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gH {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gH + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bo
	aD = bo
b7:
	mo = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[54])))
	mp = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(mp)+72))
	if gL == 0 {
		goto b8
	}
	mq = m.T0[gL].(func(*base.Module, int32, int32) int32)(m, aD, gK)
	a = m.M
	P = mq
b9:
	dd = 746
	if P != 0 {
		goto ca
	}
	cE = 0
	cF = dd
	cG = d
	goto f
c:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aO
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b5 == aO {
		ae = H
		af = aO
		bm = I
		goto e
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gd {
		ae = H
		af = aO
		bm = I
		goto e
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ge
	if ge != 0 {
		ae = H
		af = aO
		bm = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	ae = H
	af = aO
	bm = I
	goto e
az:
	H = 0
	I = 744
	goto c
K:
	c4 = 0
	fG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fG {
		L = c4
		N = G
		goto b
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fH
	if fH != 0 {
		L = c4
		N = G
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	L = c4
	N = G
	goto b
bI:
	lS = m.G4
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	m.Env.PyErr_SetObject(m, lT, e8)
	a = m.M
	goto K
bJ:
	cU = m.T0[e9].(func(*base.Module, int32, int32, int32) int32)(m, av, bf, e7)
	a = m.M
	if cU == 0 {
		goto K
	}
	lz = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	cV = lz
	ac = cU
	goto ak
bK:
	bY = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bY
	cW = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fb {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = fb + 1
cb:
	fc = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fc {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = fc + 1
cc:
	fd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fd {
		goto aA
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fe
	if fe != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aA:
	ff = bY
	bg = cW
	fg = 1
	fh = b + 16
	goto bL
bO:
	fs = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fs {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fs + 1
cd:
	c1 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < ft {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = ft + 1
ce:
	lD = m.Env.PyException_GetTraceback(m, aw)
	a = m.M
	ax = lD
	ay = c1
	b2 = aw
	goto bP
bQ:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto cf
	}
	lG = m.G13
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.Env.PyErr_GivenExceptionMatches(m, fw, lH)
	a = m.M
	if lI == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	fx = Fn4947(m, c2)
	a = m.M
	if fx == 0 {
		goto az
	}
	W = fx
	goto ao
bR:
	lM = m.Env.PyObject_GetAttr(m, W, fy)
	a = m.M
	O = lM
	goto bS
bT:
	fE = m.Env.PyErr_Occurred(m)
	a = m.M
	if fE == 0 {
		goto aB
	}
	lP = m.G13
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = m.Env.PyErr_GivenExceptionMatches(m, fE, lQ)
	a = m.M
	if lR != 0 {
		goto cg
	}
	H = 0
	I = az
	goto c
aB:
	fF = Fn4947(m, c3)
	a = m.M
	if fF != 0 {
		aA = fF
		goto aq
	}
	H = 0
	I = az
	goto c
cg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
bU:
	b3 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < fI {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = fI + 1
ch:
	fJ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fJ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fJ + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b3
	fK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fK {
		goto aC
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fL
	if fL != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aC:
	bj = b3
	fM = b + 16
	fN = 2
	aB = c5
	goto bV
bW:
	fP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fP {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = fP + 1
cj:
	fQ = m.Env.PyObject_Vectorcall(m, bj, fM, fN, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fQ
	if aB == 0 {
		goto R
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fR {
		goto R
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fS
	if fS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
R:
	fT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fT {
		goto aD
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fU
	if fU != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aD:
	fV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fV {
		goto aE
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fW
	if fW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fX {
		goto aF
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fY
	if fY != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aF:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fZ
	aC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if fQ == fZ {
		goto ck
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < f0 {
		goto aG
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = f1
	if f1 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f2 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f2 + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	bk = m.Env.PyObject_VectorcallMethod(m, lY, b+16, int32(-2147483646), int32(0))
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f3 {
		goto aH
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f4
	if f4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aH:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f5
	if bk == 0 {
		H = f5
		I = 745
		goto c
	}
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f8
	Fn4894(m, ay)
	a = m.M
	Fn4894(m, b2)
	a = m.M
	Fn4894(m, ax)
	a = m.M
	lZ = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[55])))
	b4 = Fn4980(m, k, l4)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f9 {
		goto aI
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ga
	if ga != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aI:
	if b4 == 0 {
		cE = f8
		cF = G
		cG = bk
		goto f
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gb {
		d = bk
		goto g
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = gc
	if gc != 0 {
		d = bk
		goto g
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	d = bk
	goto g
ck:
	bl = 0
	if aC == bl {
		H = bl
		I = az
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < f6 {
		H = bl
		I = az
		goto c
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = f7
	if f7 != 0 {
		H = bl
		I = az
		goto c
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	H = bl
	I = az
	goto c
b0:
	Fn4894(m, c6)
	a = m.M
	Fn4894(m, c7)
	a = m.M
	Fn4894(m, c8)
	a = m.M
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gE
	Fn5258(m, b1, ay, b2, ax)
	a = m.M
	d = gE
	goto g
bX:
	l7 = m.G1
	l8 = m.Env.Py_EnterRecursiveCall(m, l7+12537)
	a = m.M
	if l8 != 0 {
		goto aJ
	}
	gq = m.T0[gp].(func(*base.Module, int32, int32, int32) int32)(m, k, aP, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gq != 0 {
		K = gq
		goto ar
	}
	l9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l9 != 0 {
		goto aJ
	}
	ma = m.G1
	mb = m.G16
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	m.Env.PyErr_SetString(m, mc, ma+50997)
	a = m.M
aJ:
	K = 0
	goto ar
bY:
	mh = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	c9 = mh
	goto bZ
b5:
	gI = m.Env.PyErr_Occurred(m)
	a = m.M
	if gI == 0 {
		goto aK
	}
	ml = m.G13
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = m.Env.PyErr_GivenExceptionMatches(m, gI, mm)
	a = m.M
	if mn != 0 {
		goto cm
	}
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gJ
	cE = gJ
	cF = 746
	cG = d
	goto f
aK:
	dc = Fn4947(m, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dc
	if dc != 0 {
		aD = dc
		goto b7
	}
	cE = 0
	cF = 746
	cG = d
	goto f
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
b8:
	mr = m.Env.PyObject_GetAttr(m, aD, gK)
	a = m.M
	P = mr
	goto b9
ca:
	gM = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gM {
		goto aL
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gN
	if gN != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aL:
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gO
	if d == 0 {
		gP = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = gP + 76440
		ms = m.G41
		mt = *(*int32)(unsafe.Add(a, uint32(ms)))
		mu = m.Env.PyErr_Format(m, mt, gP+8717, b)
		a = m.M
		ke = P
		kf = dd
		goto ag
	}
	mv = *(*int32)(unsafe.Add(a, uint32(P)+4))
	mw = m.G27
	if mv == mw {
		goto cn
	}
	b8 = gO
	ag = P
	b9 = -2147483646
	ca = cY
S:
	mx = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = mx
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b8
	my = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	if bq != 0 {
		goto co
	}
	g1 = ag
cp:
	cc = 0
	j7 = cc
	j8 = cc
	j9 = g1
	ka = dd
	kb = cc
	kc = cc
	kd = d
	goto ay
cn:
	aQ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aQ
	bp = *(*int32)(unsafe.Add(a, uint32(P)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gQ {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gQ + 1
cq:
	gR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gR {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = gR + 1
cr:
	de = 3
	df = b + 16
	gS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gS {
		b8 = aQ
		ag = bp
		b9 = de
		ca = df
		goto S
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gT
	if gT != 0 {
		b8 = aQ
		ag = bp
		b9 = de
		ca = df
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	b8 = aQ
	ag = bp
	b9 = de
	ca = df
	goto S
cs:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dh
	mA = m.G9
	if c != mA {
		goto ct
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(e)))
	mB = m.G9
	if g2 <= 1073741823 {
		goto cu
	}
	cd = 0
	dZ = 0
	d0 = cd
	d1 = e
	d2 = cd
	d3 = cd
	d4 = cd
	d5 = mB
aM:
	bI = dZ
	bJ = j
	bK = d0
	a8 = d1
	bL = d2
	bM = d3
	bN = d4
	bO = e
	bP = d
	bQ = d5
	bR = h
	bS = S
	bT = E
	goto bw
co:
	gU = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gU {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = gU + 1
cv:
	mz = m.Env.PyObject_Vectorcall(m, ag, ca, b9, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mz
	cb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cb == 0 {
		goto T
	}
	gV = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gV {
		goto T
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = gW
	if gW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gX = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gX {
		goto aN
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = gY
	if gY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gZ {
		goto aO
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = g0
	if g0 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aO:
	e = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if e != 0 {
		goto cs
	}
	g1 = 0
	goto cp
aP:
	bH = 0
	p = j1
	q = bH
	r = j
	s = bH
	t = j2
	u = j3
	v = j4
	w = j5
	x = j6
	y = bH
	z = bH
	A = bH
	B = e
	C = d
	D = c
	goto a
aQ:
	j0 = 0
	j1 = jW
	j2 = jX
	j3 = j0
	j4 = jY
	j5 = jZ
	j6 = j0
	goto aP
h:
	jV = 0
	jW = jV
	jX = cC
	jY = cD
	jZ = jV
	goto aQ
aR:
	cB = 0
	p = jP
	q = cB
	r = j
	s = cB
	t = jQ
	u = jR
	v = jS
	w = jT
	x = jU
	y = cB
	z = cB
	A = n
	B = e
	C = d
	D = c
	goto a
d:
	cA = 0
	jP = cA
	jQ = bF
	jR = cA
	jS = bG
	jT = cA
	jU = cA
	goto aR
U:
	eh = 0
	p = ea
	q = eh
	r = j
	s = eh
	t = eb
	u = ec
	v = ed
	w = ee
	x = ef
	y = eh
	z = eg
	A = n
	B = e
	C = d
	D = c
	goto a
i:
	cz = 0
	ea = cz
	eb = cw
	ec = cz
	ed = cx
	ee = cz
	ef = cz
	eg = cy
	goto U
aS:
	cw = jO
	cx = 758
	cy = Y
	goto i
j:
	bE = 0
	p = bE
	q = f
	r = j
	s = J
	t = cv
	u = bE
	v = 766
	w = bE
	x = bE
	y = bE
	z = ao
	A = n
	B = e
	C = d
	D = c
	goto a
V:
	jN = 0
	p = d6
	q = f
	r = j
	s = J
	t = d7
	u = jN
	v = d8
	w = d9
	x = jN
	y = ar
	z = ao
	A = n
	B = e
	C = d
	D = c
	goto a
aT:
	jM = 0
	d6 = jM
	d7 = cr
	d8 = 768
	d9 = jM
	goto V
aU:
	if 1073741823 < dV {
		dZ = dT
		d0 = dU
		d1 = cu
		d2 = dW
		d3 = dX
		d4 = dY
		d5 = c
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dV + 1
	dZ = dT
	d0 = dU
	d1 = cu
	d2 = dW
	d3 = dX
	d4 = dY
	d5 = c
	goto aM
ct:
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[53])))
	ah = Fn4925(m, mD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
	di = 751
	if ah == 0 {
		cC = dh
		cD = di
		goto h
	}
	mE = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[57])))
	mF = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(mF)+72))
	if g5 == 0 {
		goto cw
	}
	mG = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, ah, g4)
	a = m.M
	dj = mG
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dj
	if dj == 0 {
		cC = dh
		cD = di
		goto h
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g6 {
		goto aV
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = g7
	if g7 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aV:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dk
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[53])))
	ai = Fn4925(m, mJ)
	a = m.M
	if ai != 0 {
		goto cy
	}
	cC = dk
	cD = 753
	goto h
cu:
	g3 = g2 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = g3
	br = 0
	dT = br
	dU = br
	dV = g3
	cu = e
	dW = br
	dX = br
	dY = br
	goto aU
cw:
	mH = m.Env.PyObject_GetAttr(m, ah, g4)
	a = m.M
	dj = mH
	goto cx
cy:
	mK = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[58])))
	mL = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(mL)+72))
	if g9 == 0 {
		goto cz
	}
	mM = m.T0[g9].(func(*base.Module, int32, int32) int32)(m, ai, g8)
	a = m.M
	X = mM
cA:
	if X != 0 {
		goto cB
	}
	jW = ai
	jX = dk
	jY = 753
	jZ = 0
	goto aQ
cz:
	mN = m.Env.PyObject_GetAttr(m, ai, g8)
	a = m.M
	X = mN
	goto cA
cB:
	ha = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ha {
		goto aW
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hb
	if hb != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aW:
	mO = *(*int32)(unsafe.Add(a, uint32(X)+4))
	mP = m.G27
	if mO == mP {
		goto cC
	}
	dn = 0
	hg = -2147483647
	bs = X
	hh = V
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dn
	hi = Fn4931(m, bs, hh, hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hi
	Fn4894(m, dn)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hj {
		aR = hi
		goto cE
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hk
	if hk != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cF:
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aR = mQ
cE:
	if aR != 0 {
		goto cG
	}
	cC = 0
	cD = 753
	goto h
cC:
	dl = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(X)+12))
	hc = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < hc {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = hc + 1
cH:
	hd = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hd {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hd + 1
cI:
	he = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < he {
		goto aX
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hf
	if hf != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aX:
	dn = dm
	hg = 2
	bs = dl
	hh = b + 16
	goto cD
cG:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mR = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	mS = m.G27
	if mR == mS {
		goto cJ
	}
	cf = 0
	hp = -2147483648
	bt = aE
	hq = V
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cf
	mT = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[59])))
	if aF == 0 {
		hz = cf
		goto cL
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hr {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = hr + 1
cM:
	n = m.Env.PyObject_Vectorcall(m, bt, hq, hp, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	Fn4894(m, cf)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hs {
		goto aY
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ht
	if ht != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hu {
		goto aZ
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hv
	if hv != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aZ:
	hw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hw {
		goto a0
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hx
	if hx != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
a0:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hy
	if n != 0 {
		goto cN
	}
	hz = hy
cL:
	cg = 0
	j1 = cg
	j2 = cg
	j3 = hz
	j4 = di
	j5 = cg
	j6 = cg
	goto aP
cJ:
	ce = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	do = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < hl {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = hl + 1
cO:
	hm = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hm {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = hm + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ce
	hn = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hn {
		goto a1
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ho
	if ho != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a1:
	cf = do
	hp = 1
	bt = ce
	hq = b + 16
	goto cK
cN:
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[60])))
	aj = Fn4925(m, mV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj
	dp = 0
	hA = 756
	if aj == dp {
		bF = dp
		bG = hA
		goto d
	}
	mW = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[61])))
	mX = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(mX)+72))
	if hC == 0 {
		goto cQ
	}
	mY = m.T0[hC].(func(*base.Module, int32, int32) int32)(m, aj, hB)
	a = m.M
	aG = mY
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aG
	if aG == 0 {
		bF = dp
		bG = hA
		goto d
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hD {
		goto a2
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hE
	if hE != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a2:
	hF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hF {
		goto a3
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hG
	if hG != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a3:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bu
	if l1 != aG {
		goto cS
	}
	hH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hH {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = hH + 1
cT:
	m0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m1 = m.G27
	if m0 != m1 {
		ch = -2147483647
		aH = h
		ci = V
		goto W
	}
	dq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dq
	bv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < hI {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = hI + 1
cU:
	hJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hJ {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = hJ + 1
cV:
	dr = 2
	ds = b + 16
	hK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hK {
		ch = dr
		aH = bv
		ci = ds
		goto W
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hL
	if hL != 0 {
		ch = dr
		aH = bv
		ci = ds
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ch = dr
	aH = bv
	ci = ds
W:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	hM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hM
	hN = Fn4931(m, aH, ci, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hN
	Fn4894(m, hM)
	a = m.M
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hP {
		Y = hN
		goto cW
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hQ
	if hQ != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cX:
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Y = m2
cW:
	if Y != 0 {
		goto cY
	}
	bF = hO
	bG = 757
	goto d
cQ:
	mZ = m.Env.PyObject_GetAttr(m, aj, hB)
	a = m.M
	aG = mZ
	goto cR
a4:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dE
	iE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iE {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = iE + 1
cZ:
	ns = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nt = m.G27
	if ns != nt {
		co = -2147483647
		bA = dE
		aK = f
		cp = V
		goto X
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX
	bz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < iF {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = iF + 1
c0:
	iG = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iG {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = iG + 1
c1:
	dF = 2
	dG = b + 16
	iH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iH {
		co = dF
		bA = aX
		aK = bz
		cp = dG
		goto X
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iI
	if iI != 0 {
		co = dF
		bA = aX
		aK = bz
		cp = dG
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	co = dF
	bA = aX
	aK = bz
	cp = dG
X:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bA
	J = Fn4931(m, aK, cp, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	Fn4894(m, bA)
	a = m.M
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iK {
		goto a5
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iL
	if iL != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a5:
	if J != 0 {
		goto c2
	}
	aY = 0
	p = aY
	q = f
	r = j
	s = aY
	t = iJ
	u = aY
	v = 765
	w = aY
	x = aY
	y = aY
	z = ao
	A = n
	B = e
	C = d
	D = c
	goto a
cS:
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[62])))
	aa = Fn4925(m, nj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa
	cl = 763
	if aa == 0 {
		bF = bu
		bG = cl
		goto d
	}
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[53])))
	an = Fn4925(m, nl)
	a = m.M
	if an == 0 {
		bF = bu
		bG = cl
		goto d
	}
	nm = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[63])))
	nn = *(*int32)(unsafe.Add(a, uint32(an)+4))
	it = *(*int32)(unsafe.Add(a, uint32(nn)+72))
	if it == 0 {
		goto c3
	}
	no = m.T0[it].(func(*base.Module, int32, int32) int32)(m, an, is)
	a = m.M
	aU = no
c4:
	if aU != 0 {
		goto c5
	}
	dz = 0
	jP = dz
	jQ = bu
	jR = an
	jS = cl
	jT = dz
	jU = dz
	goto aR
cY:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bw
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[62])))
	Z = Fn4925(m, m4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	if Z == bw {
		jO = bw
		goto aS
	}
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[53])))
	ak = Fn4925(m, m6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak
	hR = 759
	if ak == 0 {
		cw = bw
		cx = hR
		cy = Y
		goto i
	}
	m7 = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[64])))
	m8 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(m8)+72))
	if hT == 0 {
		goto c6
	}
	m9 = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, ak, hS)
	a = m.M
	al = m9
c7:
	if al == 0 {
		cw = bw
		cx = hR
		cy = Y
		goto i
	}
	hU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hU {
		goto a6
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hV
	if hV != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a6:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hW
	hX = 760
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[62])))
	am = Fn4925(m, nc)
	a = m.M
	if am != 0 {
		goto c8
	}
	dt = 0
	ea = dt
	eb = hW
	ec = al
	ed = hX
	ee = dt
	ef = dt
	eg = Y
	goto U
c6:
	na = m.Env.PyObject_GetAttr(m, ak, hS)
	a = m.M
	al = na
	goto c7
c8:
	nd = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ne = m.G27
	if nd == ne {
		goto c9
	}
	aS = am
	h2 = -2147483647
	cj = 0
	h3 = V
da:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cj
	nf = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[65])))
	if aI == 0 {
		ia = aS
		ib = cj
		goto db
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < h4 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = h4 + 1
dc:
	aT = m.Env.PyObject_Vectorcall(m, aS, h3, h2, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT
	Fn4894(m, cj)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < h5 {
		goto a7
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = h6
	if h6 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a7:
	h7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < h7 {
		goto a8
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = h8
	if h8 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a8:
	if aT != 0 {
		goto dd
	}
	h9 = 0
	ia = h9
	ib = h9
db:
	ic = 0
	ea = ia
	eb = ic
	ec = al
	ed = hX
	ee = ic
	ef = ib
	eg = Y
	goto U
c9:
	du = *(*int32)(unsafe.Add(a, uint32(am)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(am)+12))
	hY = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < hY {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = hY + 1
de:
	hZ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < hZ {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = hZ + 1
df:
	h0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < h0 {
		goto a9
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = h1
	if h1 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a9:
	aS = du
	h2 = 2
	cj = dv
	h3 = b + 16
	goto da
dd:
	ng = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	nh = m.G27
	if ng == nh {
		goto dg
	}
	ii = -2147483646
	dx = 0
	bx = Z
	ij = V
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	dy = Fn4931(m, bx, ij, ii)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dy
	Fn4894(m, dx)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ik {
		goto ba
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = il
	if il != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ba:
	im = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < im {
		goto bb
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = in
	if in != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bb:
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ip {
		goto bc
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = iq
	if iq != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bc:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ir
	if dy == ir {
		jO = io
		goto aS
	}
	f = dy
	ao = Y
	goto a4
dg:
	ck = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	id = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < id {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = id + 1
di:
	ie = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ie {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ie + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ck
	ig = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ig {
		goto bd
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ih
	if ih != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bd:
	ii = 3
	dx = dw
	bx = ck
	ij = b + 16
	goto dh
c3:
	np = m.Env.PyObject_GetAttr(m, an, is)
	a = m.M
	aU = np
	goto c4
c5:
	iu = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iu {
		goto be
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iv
	if iv != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
be:
	nq = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	nr = m.G27
	if nq == nr {
		goto dk
	}
	cm = -2147483646
	by = 0
	aJ = aa
	cn = V
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU
	dC = Fn4931(m, aJ, cn, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dC
	Fn4894(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	iA = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iA {
		goto bf
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iB
	if iB != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bf:
	iC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iC {
		goto bg
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iD
	if iD != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bg:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dD
	if dC != 0 {
		f = dC
		ao = dD
		goto a4
	}
	cw = 0
	cx = cl
	cy = dD
	goto i
dk:
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iw {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = iw + 1
dl:
	ix = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ix {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ix + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW
	dA = 3
	dB = b + 16
	iy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iy {
		cm = dA
		by = aV
		aJ = aW
		cn = dB
		goto Y
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iz
	if iz != 0 {
		cm = dA
		by = aV
		aJ = aW
		cn = dB
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	cm = dA
	by = aV
	aJ = aW
	cn = dB
	goto Y
c2:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bB
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[53])))
	ap = Fn4925(m, nv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	if ap == bB {
		cv = bB
		goto j
	}
	nw = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[66])))
	nx = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(nx)+72))
	if iN == 0 {
		goto dn
	}
	ny = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, ap, iM)
	a = m.M
	Q = ny
do:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	if Q == 0 {
		cv = bB
		goto j
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iO {
		goto bh
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iP
	if iP != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bh:
	aq = m.Env.PyList_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq
	if aq == 0 {
		cv = bB
		goto j
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iQ {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = iQ + 1
dp:
	iR = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(iR))) = n
	iS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iS {
		iT = iR
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = iS + 1
	nA = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	iT = nA
dq:
	*(*int32)(unsafe.Add(a, uint32(iT)+4)) = J
	nB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	nC = m.G27
	if nB == nC {
		goto dr
	}
	dI = 0
	bC = Q
	iY = -2147483647
	iZ = V
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	ar = Fn4931(m, bC, iZ, iY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	Fn4894(m, dI)
	a = m.M
	i0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < i0 {
		goto bi
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = i1
	if i1 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bi:
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < i3 {
		goto bj
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = i4
	if i4 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bj:
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i5
	if ar == i5 {
		cv = i2
		goto j
	}
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cr
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[53])))
	as = Fn4925(m, nE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as
	if as == cr {
		goto aT
	}
	nF = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[67])))
	nG = *(*int32)(unsafe.Add(a, uint32(as)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(nG)+72))
	if i7 == 0 {
		goto dt
	}
	nH = m.T0[i7].(func(*base.Module, int32, int32) int32)(m, as, i6)
	a = m.M
	o = nH
du:
	if o == 0 {
		goto aT
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < i8 {
		goto bk
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = i9
	if i9 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bk:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dJ
	dK = 771
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[53])))
	at = Fn4925(m, nK)
	a = m.M
	if at != 0 {
		goto dv
	}
	dL = 0
	p = dL
	q = f
	r = j
	s = J
	t = dL
	u = dL
	v = dK
	w = o
	x = dJ
	y = ar
	z = ao
	A = n
	B = e
	C = d
	D = c
	goto a
dn:
	nz = m.Env.PyObject_GetAttr(m, ap, iM)
	a = m.M
	Q = nz
	goto do
dr:
	cq = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	iU = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < iU {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = iU + 1
dw:
	iV = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < iV {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = iV + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cq
	iW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iW {
		goto bl
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iX
	if iX != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bl:
	dI = dH
	bC = cq
	iY = 2
	iZ = b + 16
	goto ds
dt:
	nI = m.Env.PyObject_GetAttr(m, as, i6)
	a = m.M
	o = nI
	goto du
dv:
	nL = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[68])))
	nM = *(*int32)(unsafe.Add(a, uint32(at)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if jb == 0 {
		goto dy
	}
	nN = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, at, ja)
	a = m.M
	R = nN
dz:
	if R != 0 {
		goto dA
	}
	jc = 0
	p = at
	q = f
	r = j
	s = J
	t = jc
	u = jc
	v = dK
	w = o
	x = dJ
	y = ar
	z = ao
	A = n
	B = e
	C = d
	D = c
	goto a
dy:
	nO = m.Env.PyObject_GetAttr(m, at, ja)
	a = m.M
	R = nO
	goto dz
dA:
	jd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jd {
		goto bm
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = je
	if je != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bm:
	dM = 0
	bD = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[69])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[70])))
	nR = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[44])))
	nS = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[71])))
	aZ = Fn4932(m, bD+808388, dM, nP, dM, nQ, nR, nS)
	a = m.M
	if aZ == 0 {
		d6 = dM
		d7 = R
		d8 = 772
		d9 = o
		goto V
	}
	nT = *(*int32)(unsafe.Add(a, uint32(R)+4))
	nU = m.G27
	if nT == nU {
		goto dB
	}
	a0 = R
	cs = 0
	jj = -2147483647
	jk = cY
dC:
	nV = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = nV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cs
	nW = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[72])))
	if aL != 0 {
		goto dD
	}
	jt = aZ
	ju = a0
	jv = cs
dE:
	p = jt
	q = f
	r = j
	s = J
	t = ju
	u = jv
	v = dK
	w = o
	x = 0
	y = ar
	z = ao
	A = n
	B = e
	C = d
	D = c
	goto a
dB:
	dN = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(R)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < jf {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = jf + 1
dF:
	jg = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < jg {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = jg + 1
dG:
	jh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jh {
		goto bn
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ji
	if ji != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bn:
	a0 = dN
	cs = dO
	jj = 2
	jk = b + 16
	goto dC
dH:
	nY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nZ = m.G27
	if nY == nZ {
		goto dI
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jA = -2147483648
	jB = n0
	a1 = o
	jC = cY
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = js
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jB
	n1 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[73])))
	if aM == 0 {
		jK = a1
		goto dK
	}
	jD = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jD {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = jD + 1
dL:
	n2 = m.Env.PyObject_Vectorcall(m, a1, jC, jA, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n2
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn4894(m, n3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jE = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < jE {
		goto bo
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = jF
	if jF != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	jG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jG {
		goto bp
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jH
	if jH != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bp:
	jI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jI {
		goto bq
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jJ
	if jJ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bq:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dS != 0 {
		goto dM
	}
	jK = 0
dK:
	jL = 0
	d6 = jL
	d7 = jL
	d8 = 768
	d9 = jK
	goto V
dD:
	jl = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jl {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = jl + 1
dN:
	nX = m.Env.PyObject_Vectorcall(m, a0, jk, jj, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nX
	Fn4894(m, cs)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jm {
		goto br
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jn
	if jn != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
br:
	jo = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jo {
		goto bs
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jp
	if jp != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bs:
	jq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jq {
		goto bt
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jr
	if jr != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bt:
	js = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if js != 0 {
		goto dH
	}
	dP = 0
	jt = dP
	ju = dP
	jv = dP
	goto dE
dI:
	ct = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ct
	dQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	jw = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < jw {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = jw + 1
dO:
	jx = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < jx {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = jx + 1
dP:
	jy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jy {
		goto bu
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jz
	if jz != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bu:
	jA = 1
	jB = ct
	a1 = dQ
	jC = b + 16
	goto dJ
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	n4 = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = f
	dU = J
	dV = n4
	cu = dS
	dW = ar
	dX = ao
	dY = n
	goto aU
}
func Fn5397(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, jI, b, dE, jJ, dF, jK, dG, jL, jM, C, bM, ao, jN, cw, ap int32
	var jO, dH, cx, dI, cy, dJ, jP, aA, N, O, dK, dL, jQ, cz, jR, aU int32
	var dM, dN, jS, jT, jU, dO, cA, dP, ac, jV, jW, bN, bO, dQ, dR, dS int32
	var dT, aB, dU, dV, aC, jX, ad, dW, dX, dY, dZ, d0, d1, d2, d3, aD int32
	var e, d4, d5, d6, d7, d8, d9, g, F, ea, eb, G, ec, bP, ed, ee int32
	var ef, eg, eh, bQ, ei, ej, ae, cB, ek, aE, el, aF, em, i, P, en int32
	var jY, cC, jZ, aV, eo, ep, j0, j1, j2, cD, eq, er, es, j3, j4, et int32
	var j5, j6, j7, q, bR, bS, j8, eu, j9, ka, kb, cE, kc, kd, ev, ew int32
	var ke, cF, af, ex, kf, ey, ez, eA, eB, kg, kh, cG, cH, eC, eD, ki int32
	var ag, aG, bT, cI, eE, eF, bU, aq, aW, ar, eG, kj, kk, cJ, eH, eI int32
	var eJ, bV, eK, eL, kl, eM, eN, km, cK, kn, aX, eO, eP, ko, kp, kq int32
	var eQ, Q, kr, ks, bW, cL, eR, eS, eT, eU, aY, eV, eW, eX, kt, bX int32
	var eY, eZ, e0, e1, cM, H, ku, aZ, kv, kw, cN, kx, ky, kz, R, kA int32
	var kB, kC, kD, kE, cO, e2, e3, kF, a0, e4, e5, e6, kG, kH, kI, kJ int32
	var e7, e8, e9, l, fa, kK, kL, fb, kM, kN, kO, ah, cP, fc, kP, fd int32
	var kQ, kR, kS, cQ, kT, kU, bY, fe, ff, I, a1, h, n, o, p, cR int32
	var kV, kW, kX, aH, fg, fh, fi, c, fj, fk, kY, fl, fm, kZ, cS, k0 int32
	var a2, fn, fo, k1, k2, k3, fp, S, k4, k5, bZ, cT, fq, fr, fs, ft int32
	var a3, fu, fv, fw, k6, b0, fx, fy, fz, fA, a4, d, fB, fC, fD, k7 int32
	var a5, k8, T, k9, cU, la, lb, lc, U, ld, le, lf, lg, lh, cV, fE int32
	var fF, fG, li, a6, fH, fI, fJ, lj, a7, lk, ll, cW, lm, ln, lo, lp int32
	var fK, fL, fM, lq, lr, fN, ls, lt, lu, D, fO, fP, lv, lw, fQ, fR int32
	var cX, lx, fS, cY, fT, fU, b1, fV, fW, E, J, ai, aj, ly, lz, fX int32
	var b2, lA, cZ, fY, c0, fZ, f0, c1, b3, lB, c2, f1, lC, lD, lE, f2 int32
	var f3, c3, lF, f4, lG, lH, ak, aI, lI, f5, lJ, f6, lK, lL, K, f7 int32
	var f8, c4, aJ, aK, f9, ga, lM, lN, b4, b5, gb, gc, gd, ge, c5, a8 int32
	var gf, gg, lO, as, gh, gi, gj, gk, gl, gm, gn, gp, c6, lP, gq, gr int32
	var a9, gs, f, gt, lQ, lR, gu, lS, lT, lU, V, b6, lV, gv, lW, gw int32
	var lX, lY, at, gx, gy, lZ, l2, au, gz, gA, l3, l4, l5, al, l6, gB int32
	var l7, gC, l8, l9, W, gD, gE, gF, b7, ma, mb, aL, mc, md, me, aM int32
	var ba, gG, gH, c7, c8, gI, gJ, av, b8, bb, b9, bc, gK, gL, gM, gN int32
	var c9, gO, ca, mf, mg, bd, gP, gQ, gR, da, mh, mi, be, gS, gT, gU int32
	var gV, cb, gW, gX, gY, db, X, mj, mk, ml, mm, mn, dc, gZ, g0, g1 int32
	var g2, mo, bf, mp, mq, dd, mr, ms, mt, mu, Y, mv, mw, mx, my, mz int32
	var de, g3, g4, g5, g6, g7, g8, g9, mA, df, mB, bg, ha, cc, mC, mD int32
	var bh, hb, hc, hd, he, cd, mE, mF, bi, mG, mH, hf, bj, hg, hh, hi int32
	var hj, dg, mI, mJ, mK, dh, di, dj, hk, hl, mL, mM, bk, hm, hn, ho int32
	var hp, hq, hr, mN, mO, aN, hs, ht, hu, mP, mQ, bl, hv, hw, hx, hy int32
	var hz, hA, hB, hC, hD, hE, aO, hF, mR, mS, aP, hG, hH, hI, hJ, hK int32
	var mT, hL, hM, hN, hO, dk, dl, dm, dn, mU, aw, ax, ay, ce, cf, cg int32
	var ch, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, do, az, bm int32
	var bn, bo, bp, h1, h2, bq, h3, h4, Z, aa, am, k, mV, mW, mX, mY int32
	var h5, mZ, h6, dp, h7, dq, dr, h8, h9, ds, ia, m0, br, ib, dt, du int32
	var ic, m1, id, dv, aQ, m2, m3, m4, ci, dw, ie, dx, ig, m5, ih, dy int32
	var ii, m6, ij, bs, dz, m7, cj, ik, il, im, m8, m9, ck, in, io, ip int32
	var iq, ir, is, dA, it, aR, iu, iv, na, dB, nb, bt, iw, ix, nc, nd int32
	var ne, iy, bu, iz, iA, iB, bv, iC, ab, cl, nf, iD, iE, dC, iF, bw int32
	var iG, dD, iH, bx, by, iI, iJ, iK, iL, cm, iM, iN, iO, iP, iQ, iR int32
	var aS, cn, co, ng, nh, cp, iS, iT, iU, iV, iW, iX, iY, iZ, i0, aT int32
	var i1, cq, i2, i3, i4, i5, bz, i6, i7, bA, bB, L, j, r, s, t int32
	var u, v, w, x, y, z, A, B, cr, i8, i9, cs, ja, jb, ct, jc int32
	var jd, cu, je, jf, jg, jh, ji, cv, jj, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw int32
	var jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH int32
	_, _, _, _ = kb, kS, m9, nh
	an = 0
	jI = m.G0
	b = jI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	dE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dE {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dE + 1
bN:
	jJ = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[74])))
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if dG == 0 {
		goto bO
	}
	jL = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, l0, dF)
	a = m.M
	C = jL
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	if C != 0 {
		goto bQ
	}
	bA = 0
	bB = 2926
i:
	L = 0
	j = bA
	r = bB
	s = L
	t = L
	u = L
	v = L
	w = L
	x = L
	y = L
	z = L
	A = L
	B = L
a:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cr == 0 {
		goto u
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < i8 {
		goto u
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = i9
	if i9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
u:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cs == 0 {
		goto v
	}
	ja = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ja {
		goto v
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jb
	if jb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
v:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ct == 0 {
		goto w
	}
	jc = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < jc {
		goto w
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = jd
	if jd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
w:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cu == 0 {
		goto x
	}
	je = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < je {
		goto x
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jf
	if jf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
x:
	if j == 0 {
		goto y
	}
	jg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jg {
		goto y
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jh
	if jh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	ji = m.G1
	Fn4944(m, ji+80972, r, ji+3579)
	a = m.M
	cv = l1
	jj = 0
	bC = s
	bD = t
	bE = u
	bF = v
	bG = w
	bH = x
	bI = y
	bJ = z
	bK = A
	bL = B
bR:
	if C == 0 {
		goto z
	}
	jk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jk {
		goto z
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jl
	if jl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	if bC == 0 {
		goto A
	}
	jm = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jm {
		goto A
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = jn
	if jn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
A:
	if bE == 0 {
		goto B
	}
	jo = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jo {
		goto B
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jp
	if jp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
B:
	if bL == 0 {
		goto C
	}
	jq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jq {
		goto C
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = jr
	if jr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
C:
	if bK == 0 {
		goto D
	}
	js = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < js {
		goto D
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = jt
	if jt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
D:
	if bJ == 0 {
		goto E
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ju {
		goto E
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jv
	if jv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
E:
	if bI == 0 {
		goto F
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jw {
		goto F
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jx
	if jx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
F:
	if bF == 0 {
		goto G
	}
	jy = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jy {
		goto G
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jz
	if jz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
G:
	if bG == 0 {
		goto H
	}
	jA = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jA {
		goto H
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = jB
	if jB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
H:
	if bD == 0 {
		goto I
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jC {
		goto I
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jD
	if jD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
I:
	if bH == 0 {
		goto J
	}
	jE = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jE {
		goto J
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jF
	if jF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
J:
	jG = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jG {
		goto ax
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jH
	if jH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ax:
	m.G0 = b + 96
	return jj
bO:
	jM = m.Env.PyObject_GetAttr(m, l0, dF)
	a = m.M
	C = jM
	goto bP
bQ:
	bM = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ao = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	cw = jN
bS:
	ap = *(*int32)(unsafe.Add(a, uint32(cw)))
	if ap == 0 {
		goto bT
	}
	jO = m.G5
	if ap != jO {
		goto bU
	}
bT:
	dH = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if dH != 0 {
		cw = dH
		goto bS
	}
	cx = 0
	aA = cx
	N = cx
	O = cx
bV:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dK
	dL = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[44])))
	cz = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[75])))
	jR = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, jQ, cz, jR)
	a = m.M
	if aU == dK {
		goto bW
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dM {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dM + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	ac = aU
bY:
	jV = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	jW = m.G27
	if jV == jW {
		goto bZ
	}
	aB = ac
	dU = bM
	dV = -2147483647
	aC = 0
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	jX = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	if ad != 0 {
		goto b1
	}
	G = aB
d:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ec
	bP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bP == ec {
		goto K
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ed {
		goto K
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ee
	if ee != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
K:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ef
	if G == ef {
		goto L
	}
	eg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eg {
		goto L
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eh
	if eh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bQ == 0 {
		goto M
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ei {
		goto M
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ej
	if ej != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
M:
	ae = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+88)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	if ae != 0 {
		goto b2
	}
	ek = 0
	i = ek
	P = ek
N:
	en = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[44])))
	cC = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[77])))
	jZ = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, jY, cC, jZ)
	a = m.M
	if aV == 0 {
		goto b3
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eo {
		k = aV
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eo + 1
	k = aV
ay:
	if i == k {
		cj = 1
		goto O
	}
	mV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+84))
	if -1 < mW {
		goto P
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if mX&64 == 0 {
		goto P
	}
	mY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(mY)+84))
	if -1 < h5 {
		goto az
	}
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if mZ&64 == 0 {
		goto az
	}
	h6 = 1
	if i == k {
		br = h6
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if dp == 0 {
		goto b4
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	if 1 <= h7 {
		goto b5
	}
	ib = 0
b6:
	cj = ib
O:
	ik = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ik {
		goto aA
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = il
	if il != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aA:
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = im
	if ae == im {
		goto aB
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if m8 == P {
		goto aB
	}
	m9 = m.Env.PyException_SetTraceback(m, ae, P)
	a = m.M
aB:
	ck = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	*(*int32)(unsafe.Add(a, uint32(ao)+88)) = ae
	if ck == 0 {
		goto Q
	}
	in = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < in {
		goto Q
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = io
	if io != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
Q:
	if i == 0 {
		goto R
	}
	ip = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ip {
		goto R
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iq
	if iq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	if P == 0 {
		goto S
	}
	ir = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ir {
		goto S
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = is
	if is != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA
	if cj != 0 {
		goto b7
	}
	aT = 2928
aC:
	i1 = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	cq = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = aA
	if cq == 0 {
		goto T
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < i2 {
		goto T
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = i3
	if i3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
T:
	if N == 0 {
		goto U
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < i4 {
		goto U
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = i5
	if i5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	bz = 0
	if O == bz {
		bA = bz
		bB = aT
		goto i
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < i6 {
		bA = bz
		bB = aT
		goto i
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = i7
	if i7 != 0 {
		bA = bz
		bB = aT
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	bA = bz
	bB = aT
	goto i
bU:
	dI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dI {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dI + 1
b8:
	cy = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < dJ {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = dJ + 1
b9:
	jP = m.Env.PyException_GetTraceback(m, ap)
	a = m.M
	aA = ap
	N = cy
	O = jP
	goto bV
aD:
	*(*int32)(unsafe.Add(a, uint32(iZ))) = 0
	aT = i0
	goto aC
ca:
	eq = 0
	er = m.Env.PySet_New(m, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = er
	if er != 0 {
		goto cb
	}
	Z = eq
	aa = 2940
b:
	am = 0
	j = Z
	r = aa
	s = e
	t = am
	u = g
	v = am
	w = am
	x = am
	y = am
	z = am
	A = am
	B = am
	goto a
bW:
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto aE
	}
	jS = m.G13
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = m.Env.PyErr_GivenExceptionMatches(m, dN, jT)
	a = m.M
	if jU != 0 {
		goto cc
	}
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dO
	G = dO
	goto d
aE:
	cA = Fn4947(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cA
	dP = 0
	if cA == dP {
		G = dP
		goto d
	}
	ac = cA
	goto bY
cc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
bZ:
	bN = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dQ {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dQ + 1
cd:
	dR = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dR {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = dR + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bO
	dS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dS {
		goto aF
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dT
	if dT != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aF:
	aB = bO
	dU = b + 32
	dV = 2
	aC = bN
	goto b0
b1:
	dW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dW {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dW + 1
cf:
	dX = m.Env.PyObject_Vectorcall(m, aB, dU, dV, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dX
	if aC == 0 {
		goto V
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dY {
		goto V
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dZ
	if dZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d0 {
		goto aG
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d1
	if d1 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d2 {
		goto aH
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d3
	if d3 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aH:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	e = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dX == aD {
		goto cg
	}
	if N == 0 {
		goto W
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d4 {
		goto W
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d5
	if d5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	if aA == 0 {
		goto X
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d6 {
		goto X
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d7
	if d7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
X:
	if O == 0 {
		goto Y
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d8 {
		goto Y
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d9
	if d9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	g = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	if g != 0 {
		goto ca
	}
	F = 0
	j = F
	r = 2935
	s = e
	t = F
	u = F
	v = F
	w = F
	x = F
	y = F
	z = F
	A = F
	B = F
	goto a
cg:
	if e == 0 {
		G = aD
		goto d
	}
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ea {
		G = aD
		goto d
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eb
	if eb != 0 {
		G = aD
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	G = aD
	goto d
b2:
	aE = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	el = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < el {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = el + 1
ch:
	aF = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	if aF == 0 {
		i = aE
		P = 0
		goto N
	}
	em = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < em {
		i = aE
		P = aF
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = em + 1
	i = aE
	P = aF
	goto N
b3:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto aI
	}
	j0 = m.G13
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j2 = m.Env.PyErr_GivenExceptionMatches(m, ep, j1)
	a = m.M
	if j2 != 0 {
		goto ci
	}
	iZ = b + 88
	i0 = 2932
	goto aD
aI:
	cD = Fn4947(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	if cD != 0 {
		k = cD
		goto ay
	}
	aT = 2932
	goto aC
ci:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	es = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j3 = m.G9
	j4 = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[78])))
	if es == j3 {
		goto cj
	}
	j5 = m.G33
	if es != j5 {
		goto ck
	}
cj:
	j6 = Fn4930(m, e, et)
	a = m.M
	q = j6
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	bR = 0
	bS = 2942
	if q == bR {
		Z = bR
		aa = bS
		goto b
	}
	j8 = m.G5
	if q != j8 {
		goto cm
	}
	eu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = eu + 19817
	j9 = m.G4
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = m.Env.PyErr_Format(m, ka, eu+122409, b)
	a = m.M
	Z = bR
	aa = bS
	goto b
ck:
	j7 = m.Env.PyObject_GetItem(m, e, et)
	a = m.M
	q = j7
	goto cl
cm:
	cE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kc = m.G9
	kd = m.G1
	if cE == kc {
		goto cn
	}
	ev = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[79])))
	ew = m.G33
	ke = base.B2i32(cE == ew)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ke
	if cE == ew {
		goto aJ
	}
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cF
	if ev == cF {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	af = m.Env.PyObject_VectorcallMethod(m, ev, b+32, int32(-2147483647), int32(0))
	a = m.M
	if af != 0 {
		goto cp
	}
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ex
	Z = ex
	aa = bS
	goto b
Z:
	eE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eE {
		goto aK
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eF
	if eF != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bT
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bU
	aq = bU
	aW = bT
	ar = bU
	eG = cI
cq:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kk = Fn5161(m, aW, kj, b+60, b+88, b+80, eG)
	a = m.M
	switch kk + 1 {
	case 0:
		bn = aq
		bo = 2942
		bp = ar
		goto cr
	case 1:
		goto cs
	default:
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar == 0 {
		goto aa
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eH {
		goto aa
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eI
	if eI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aa:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eJ
	bV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aq == eJ {
		goto ab
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eK {
		goto ab
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eL
	if eL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	kl = m.G5
	if bV == kl {
		goto ct
	}
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eM
	eN = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[44])))
	cK = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[80])))
	kn = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, km, cK, kn)
	a = m.M
	if aX == eM {
		goto cu
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eO {
		Q = aX
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = eO + 1
	Q = aX
aL:
	kr = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ks = m.G27
	if kr == ks {
		goto cv
	}
	aY = Q
	eV = 0
	eW = bM
	eX = -2147483647
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eV
	kt = Fn4931(m, aY, eW, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kt
	bX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bX == 0 {
		goto ac
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eY {
		goto ac
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = eZ
	if eZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e0 {
		goto aM
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e1
	if e1 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aM:
	cM = 2943
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		bm = cM
		goto j
	}
	ku = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[81])))
	kv = m.G5
	if aZ != kv {
		goto cx
	}
	kw = m.G5
	if H != kw {
		goto k
	}
	a0 = 1
l:
	e4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e4 {
		goto aN
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e5
	if e5 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aN:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e6
	if a0 == e6 {
		goto aO
	}
ct:
	kG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	kH = m.Env.PySet_Add(m, kG, cJ)
	a = m.M
	if kH == 0 {
		goto aO
	}
	bm = 2941
j:
	bn = bV
	bo = bm
	bp = cJ
cr:
	if bn == 0 {
		goto ad
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < h1 {
		goto ad
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = h2
	if h2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ad:
	bq = 0
	if bp == bq {
		Z = bq
		aa = bo
		goto b
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < h3 {
		Z = bq
		aa = bo
		goto b
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = h4
	if h4 != 0 {
		Z = bq
		aa = bo
		goto b
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	Z = bq
	aa = bo
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	if ag == 0 {
		Z = bR
		aa = bS
		goto b
	}
	bT = ag
	cI = aG
	goto Z
co:
	ki = m.Env.PyObject_GetIter(m, q)
	a = m.M
	ag = ki
	aG = cF
	goto e
cp:
	eA = 0
	eB = *(*int32)(unsafe.Add(a, uint32(af)+4))
	kg = m.G29
	if eB != kg {
		goto cy
	}
	bT = af
	cI = eA
	goto Z
aJ:
	kf = m.Env.PyDict_Size(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kf
	ey = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ey {
		ag = q
		aG = 1
		goto e
	}
	ez = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ey + ez
	ag = q
	aG = ez
	goto e
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1
	goto aJ
cy:
	kh = m.G28
	if eB == kh {
		bT = af
		cI = eA
		goto Z
	}
	cG = m.Env.PyObject_GetIter(m, af)
	a = m.M
	cH = 0
	eC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eC {
		ag = cG
		aG = cH
		goto e
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eD
	if eD != 0 {
		ag = cG
		aG = cH
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	ag = cG
	aG = cH
	goto e
aP:
	bm = 2943
	goto j
cs:
	e7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e7 {
		goto aQ
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e8
	if e8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aQ:
	Fn4894(m, aq)
	a = m.M
	Fn4894(m, ar)
	a = m.M
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e9
	l = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kK = m.G9
	kL = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[78])))
	if fa == kK {
		goto cz
	}
	kM = m.G33
	if fa != kM {
		goto cA
	}
cz:
	kN = Fn4930(m, e, fb)
	a = m.M
	ah = kN
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	cP = 0
	fc = 2948
	if ah == cP {
		do = cP
		goto aR
	}
	kP = m.G5
	if ah != kP {
		goto cC
	}
	fd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fd + 19817
	kQ = m.G4
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = m.Env.PyErr_Format(m, kR, fd+122409, b+16)
	a = m.M
	do = cP
aR:
	az = 0
	j = do
	r = fc
	s = e
	t = az
	u = g
	v = az
	w = az
	x = az
	y = az
	z = az
	A = az
	B = l
	goto a
aO:
	kI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aq = bV
	aW = kJ
	ar = cJ
	eG = kI
	goto cq
cu:
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto cD
	}
	ko = m.G13
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.Env.PyErr_GivenExceptionMatches(m, eP, kp)
	a = m.M
	if kq == 0 {
		goto aP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	eQ = Fn4947(m, cK)
	a = m.M
	if eQ == 0 {
		goto aP
	}
	Q = eQ
	goto aL
cv:
	bW = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	cL = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eR {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = eR + 1
cE:
	eS = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < eS {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = eS + 1
cF:
	eT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eT {
		goto aS
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eU
	if eU != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aS:
	aY = cL
	eV = bW
	eW = b + 32
	eX = 2
	goto cw
cG:
	kF = m.Env.PyUnicode_Equal(m, H, aZ)
	a = m.M
	a0 = base.B2i32(kF != 0)
	goto l
k:
	R = m.Env.PyObject_RichCompare(m, H, aZ, int32(2))
	a = m.M
	if R == 0 {
		bm = cM
		goto j
	}
	kA = m.G22
	if R == kA {
		goto aT
	}
	kB = m.G21
	if R == kB {
		goto aT
	}
	kC = m.G5
	if R != kC {
		goto cH
	}
aT:
	kD = m.G22
	cO = base.B2i32(R == kD)
cI:
	e2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e2 {
		goto aU
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e3
	if e3 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aU:
	if cO < 0 {
		bm = cM
		goto j
	}
	a0 = cO
	goto l
cx:
	cN = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kx = m.G25
	if cN == kx {
		goto k
	}
	ky = m.G24
	if cN != ky {
		goto cJ
	}
	if H != aZ {
		goto k
	}
	a0 = 1
	goto l
cJ:
	kz = m.G26
	if cN != kz {
		goto k
	}
	if H != aZ {
		goto cG
	}
	a0 = 1
	goto l
cH:
	kE = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	cO = kE
	goto cI
cA:
	kO = m.Env.PyObject_GetItem(m, e, fb)
	a = m.M
	ah = kO
	goto cB
cC:
	cQ = 0
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[79])))
	bY = Fn5160(m, ah, cQ, kU, b+60, b+76)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	if bY == cQ {
		do = cQ
		goto aR
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fe {
		goto aV
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ff
	if ff != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aV:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	Fn4894(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bY
	a1 = bY
	h = I
	n = I
	o = I
	p = I
cK:
	cR = 0
	kV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	kX = Fn5161(m, a1, kV, b+56, b+80, b+84, kW)
	a = m.M
	switch kX + 1 {
	case 0:
		j = I
		r = fc
		s = e
		t = cR
		u = g
		v = cR
		w = cR
		x = h
		y = n
		z = o
		A = p
		B = l
		goto a
	case 1:
		goto cL
	default:
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto ae
	}
	fg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fg {
		goto ae
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fh
	if fh != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fi
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == fi {
		goto af
	}
	fj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fj {
		goto af
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fk
	if fk != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	kY = m.G5
	if c != kY {
		goto cM
	}
	aO = h
cN:
	hF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hF {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hF + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	aP = m.Env.PyObject_VectorcallMethod(m, mS, b+32, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	hG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hG {
		goto aW
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hH
	if hH != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aW:
	if aP != 0 {
		goto cP
	}
	hI = 2969
	hJ = aO
cQ:
	ce = I
	cf = hI
	cg = 0
	ch = hJ
ag:
	hP = ce
	hQ = cf
	hR = cg
	hS = 0
	hT = ch
cR:
	hU = hP
	hV = hQ
	hW = hR
	hX = 0
	hY = hS
	hZ = hT
	h0 = n
cS:
	j = hU
	r = hV
	s = e
	t = hW
	u = g
	v = hX
	w = hY
	x = hZ
	y = h0
	z = c
	A = aH
	B = l
	goto a
c:
	ce = 0
	cf = ax
	cg = ay
	ch = aw
	goto ag
ah:
	mU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a1 = mU
	h = dm
	n = dn
	o = c
	p = aH
	goto cK
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dm = dl
	dn = n
	goto ah
aj:
	dl = dk
	goto ai
aX:
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
	dk = hN
	goto aj
cP:
	hK = 0
	mT = m.Env.PyDict_SetItem(m, g, aH, aP)
	a = m.M
	if hK <= mT {
		goto cT
	}
	aw = aO
	ax = 2969
	ay = hK
	goto c
aY:
	hI = 2949
	hJ = h
	goto cQ
aZ:
	hE = 0
	hP = hE
	hQ = hC
	hR = hE
	hS = hD
	hT = d
	goto cR
m:
	hk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hk {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hk + 1
cU:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hl
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	bk = m.Env.PyObject_VectorcallMethod(m, mM, b+32, int32(-2147483647), hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hm {
		goto a0
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hn
	if hn != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a0:
	if bk != 0 {
		goto cV
	}
	aw = d
	ax = 2955
	ay = a4
	goto c
a1:
	if g2 != 0 {
		goto m
	}
	mo = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[84])))
	mp = m.G5
	if bf != mp {
		goto cW
	}
	mq = m.G5
	if d != mq {
		goto n
	}
ak:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g8 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g8 + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	g9 = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mA
	df = 0
	mB = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[86])))
	bg = m.Env.PyObject_VectorcallMethod(m, mB, b+32, int32(-2147483646), df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	Fn4894(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = df
	if bg != 0 {
		goto cY
	}
	aw = d
	ax = 2961
	ay = df
	goto c
o:
	X = m.Env.PyObject_RichCompare(m, d, a7, int32(2))
	a = m.M
	if X != 0 {
		goto cZ
	}
	aw = d
	ax = 2950
	ay = a4
	goto c
cL:
	fK = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fK {
		goto a2
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fL
	if fL != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a2:
	fM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lq = m.G9
	lr = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[87])))
	if fM == lq {
		goto c0
	}
	ls = m.G33
	if fM != ls {
		goto c1
	}
c0:
	lt = Fn4930(m, e, fN)
	a = m.M
	D = lt
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	fO = 2971
	if D == 0 {
		goto al
	}
	fP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lv = m.G28
	if fP == lv {
		goto c3
	}
	lw = m.G29
	if fP != lw {
		goto c4
	}
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	fQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fQ {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fQ + 1
c5:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fR
	cY = fR
c6:
	fT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fT {
		goto a3
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fU
	if fU != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a3:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b1
	fV = b1
	fW = b1
	E = b1
c7:
	J = fV
	ai = fW
c8:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cY != 0 {
		goto c9
	}
	ly = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	lz = m.G28
	fX = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ly != lz {
		goto da
	}
	if fX <= b2 {
		goto p
	}
	lA = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(lA+b2<<2)))
	fY = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if fY < 1073741824 {
		f0 = fY
		c1 = cZ
		goto a4
	}
	b3 = cZ
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b3
	lB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lB + 1
	f = b3
db:
	Fn4894(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lQ = m.G9
	lR = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[85])))
	if gt == lQ {
		goto dc
	}
	lS = m.G33
	if gt != lS {
		goto dd
	}
dc:
	lT = Fn4930(m, f, gu)
	a = m.M
	V = lT
de:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	b6 = 0
	if V == b6 {
		goto a6
	}
	lV = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[86])))
	lW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(lW)+72))
	if gw == 0 {
		goto df
	}
	lX = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, V, gv)
	a = m.M
	at = lX
dg:
	if at == 0 {
		goto a6
	}
	gx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gx {
		goto a7
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gy
	if gy != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a7:
	lZ = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[88])))
	au = Fn4980(m, at, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	if au != 0 {
		goto dh
	}
	j = at
	r = 2972
	s = e
	t = E
	u = g
	v = f
	w = J
	x = h
	y = n
	z = o
	A = p
	B = l
	goto a
cM:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fl
	fm = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[44])))
	cS = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[80])))
	k0 = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, kZ, cS, k0)
	a = m.M
	if a2 == fl {
		goto di
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fn {
		S = a2
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fn + 1
	S = a2
a8:
	k4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	k5 = m.G27
	if k4 == k5 {
		goto dj
	}
	a3 = S
	fu = 0
	fv = bM
	fw = -2147483647
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fu
	k6 = Fn4931(m, a3, fv, fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k6
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b0 == 0 {
		goto am
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fx {
		goto am
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = fy
	if fy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	fz = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fz {
		goto a9
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fA
	if fA != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a9:
	a4 = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if d != 0 {
		goto dl
	}
	ce = 0
	cf = 2949
	cg = a4
	ch = h
	goto ag
di:
	fo = m.Env.PyErr_Occurred(m)
	a = m.M
	if fo == 0 {
		goto dm
	}
	k1 = m.G13
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = m.Env.PyErr_GivenExceptionMatches(m, fo, k2)
	a = m.M
	if k3 == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	fp = Fn4947(m, cS)
	a = m.M
	if fp == 0 {
		goto aY
	}
	S = fp
	goto a8
dj:
	bZ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ
	cT = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fq {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fq + 1
dn:
	fr = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fr {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = fr + 1
do:
	fs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fs {
		goto ba
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ft
	if ft != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ba:
	a3 = cT
	fu = bZ
	fv = b + 32
	fw = 2
	goto dk
dl:
	fB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fB {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fB + 1
dp:
	if h == 0 {
		goto an
	}
	fC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fC {
		goto an
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fD
	if fD != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	k7 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[81])))
	k8 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a5 != k8 {
		goto dq
	}
	k9 = m.G5
	if T != k9 {
		goto q
	}
	a6 = 0
r:
	fH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fH {
		goto bb
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fI
	if fI != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bb:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fJ
	if a6 == fJ {
		aO = d
		goto cN
	}
	lj = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[89])))
	lk = m.G5
	if a7 != lk {
		goto dr
	}
	ll = m.G5
	if d != ll {
		goto o
	}
	goto m
ds:
	li = m.Env.PyUnicode_Equal(m, T, a5)
	a = m.M
	a6 = base.B2i32(li == 0)
	goto r
q:
	U = m.Env.PyObject_RichCompare(m, T, a5, int32(3))
	a = m.M
	if U != 0 {
		goto dt
	}
	aw = d
	ax = 2949
	ay = a4
	goto c
dq:
	cU = *(*int32)(unsafe.Add(a, uint32(T)+4))
	la = m.G25
	if cU == la {
		goto q
	}
	lb = m.G24
	if cU != lb {
		goto du
	}
	if T != a5 {
		goto q
	}
	a6 = 0
	goto r
du:
	lc = m.G26
	if cU != lc {
		goto q
	}
	if T != a5 {
		goto ds
	}
	a6 = 0
	goto r
dt:
	ld = m.G22
	if U == ld {
		goto bc
	}
	le = m.G21
	if U == le {
		goto bc
	}
	lf = m.G5
	if U != lf {
		goto dv
	}
bc:
	lg = m.G22
	cV = base.B2i32(U == lg)
dw:
	fE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fE {
		goto bd
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fF
	if fF != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bd:
	fG = 0
	if fG <= cV {
		a6 = cV
		goto r
	}
	hC = 2949
	hD = fG
	goto aZ
dv:
	lh = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	cV = lh
	goto dw
dr:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lm = m.G25
	if cW == lm {
		goto o
	}
	ln = m.G24
	if cW != ln {
		goto dx
	}
	if d == a7 {
		goto m
	}
	goto o
dx:
	lo = m.G26
	if cW != lo {
		goto o
	}
	if d == a7 {
		goto m
	}
	lp = m.Env.PyUnicode_Equal(m, d, a7)
	a = m.M
	g2 = base.B2i32(lp != 0)
	goto a1
c1:
	lu = m.Env.PyObject_GetItem(m, e, fN)
	a = m.M
	D = lu
	goto c2
al:
	db = 0
	j = I
	r = fO
	s = e
	t = db
	u = g
	v = db
	w = db
	x = h
	y = n
	z = o
	A = p
	B = l
	goto a
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = -1
	cX = m.Env.PyObject_GetIter(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cX
	if cX == 0 {
		goto al
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(lx)+112))
	if fS == 0 {
		goto al
	}
	cY = fS
	goto c6
a6:
	j = b6
	r = 2972
	s = e
	t = E
	u = g
	v = f
	w = J
	x = h
	y = n
	z = o
	A = p
	B = l
	goto a
be:
	j = gW
	r = gX
	s = e
	t = gY
	u = g
	v = f
	w = au
	x = h
	y = n
	z = o
	A = p
	B = l
	goto a
s:
	gW = cb
	gX = 2978
	gY = E
	goto be
dy:
	gW = gU
	gX = gV
	gY = bc
	goto be
dz:
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[90])))
	al = Fn4925(m, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	if al == 0 {
		cb = b6
		goto s
	}
	l6 = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[91])))
	l7 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if gC == 0 {
		goto dA
	}
	l8 = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, al, gB)
	a = m.M
	W = l8
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	if W == 0 {
		cb = b6
		goto s
	}
	gD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gD {
		goto bf
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gE
	if gE != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	gF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gF {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gF + 1
dC:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[92])))
	aL = m.Env.PyObject_VectorcallMethod(m, mb, b+32, int32(-2147483647), b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	Fn4894(m, f)
	a = m.M
	if aL == b7 {
		cb = b7
		goto s
	}
	mc = *(*int32)(unsafe.Add(a, uint32(W)+4))
	md = m.G27
	if mc == md {
		goto dD
	}
	me = *(*int32)(unsafe.Add(a, uint32(b)+88))
	av = me
	b8 = b + 32 | 4
	bb = 0
	b9 = -2147483645
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL
	bc = Fn4931(m, av, b8, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	Fn4894(m, bb)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gK {
		goto bg
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gL
	if gL != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	gM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gM {
		goto bh
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gN
	if gN != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bh:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c9
	if bc == c9 {
		cb = c9
		goto s
	}
	Fn4894(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	gO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gO {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gO + 1
dE:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[83])))
	bd = m.Env.PyObject_VectorcallMethod(m, mg, b+32, int32(-2147483647), ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd
	Fn4894(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ca
	if bd != 0 {
		goto dF
	}
	gU = ca
	gV = 2980
dG:
	goto dy
bi:
	gs = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gs {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gs + 1
dH:
	cv = a9
	jj = a9
	bC = e
	bD = E
	bE = g
	bF = ai
	bG = J
	bH = h
	bI = n
	bJ = o
	bK = p
	bL = l
	goto bR
dI:
	lP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gq {
		goto bj
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = gr
	if gr != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	a9 = lP
	goto bi
ap:
	j = 0
	r = c6
	s = e
	t = E
	u = g
	v = ai
	w = J
	x = h
	y = n
	z = o
	A = p
	B = l
	goto a
p:
	f2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f2 {
		goto bk
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f3
	if f3 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bk:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c3
	lF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if lF != 0 {
		goto dJ
	}
	a9 = l1
	goto bi
c9:
	c2 = m.T0[cY].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c2
	if c2 != 0 {
		f = c2
		goto db
	}
	f1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f1 == 0 {
		goto p
	}
	lC = m.G18
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = Fn4968(m, f1, lD)
	a = m.M
	if lE == 0 {
		c6 = fO
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
a4:
	*(*int32)(unsafe.Add(a, uint32(c1))) = f0 + 1
	b3 = c1
	goto a5
da:
	if fX <= b2 {
		goto p
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aj+b2<<2+16)))
	fZ = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < fZ {
		b3 = c0
		goto a5
	}
	f0 = fZ
	c1 = c0
	goto a4
dJ:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f4
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[53])))
	ak = Fn4925(m, lH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	aI = 2984
	if ak == f4 {
		j = c3
		r = aI
		s = e
		t = E
		u = g
		v = ai
		w = J
		x = h
		y = n
		z = o
		A = p
		B = l
		goto a
	}
	lI = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[93])))
	lJ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(lJ)+72))
	if f6 == 0 {
		goto dK
	}
	lK = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, ak, f5)
	a = m.M
	K = lK
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	if K == 0 {
		j = c3
		r = aI
		s = e
		t = E
		u = g
		v = ai
		w = J
		x = h
		y = n
		z = o
		A = p
		B = l
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f7 {
		goto bl
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f8
	if f8 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bl:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c4
	aJ = Fn5398(m, g)
	a = m.M
	if aJ == c4 {
		j = c4
		r = aI
		s = e
		t = E
		u = g
		v = ai
		w = J
		x = h
		y = n
		z = o
		A = p
		B = l
		goto a
	}
	aK = m.Env.PySequence_List(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	if aK != 0 {
		goto dM
	}
	j = aJ
	r = aI
	s = e
	t = E
	u = g
	v = ai
	w = J
	x = h
	y = n
	z = o
	A = p
	B = l
	goto a
dK:
	lL = m.Env.PyObject_GetAttr(m, ak, f5)
	a = m.M
	K = lL
	goto dL
dM:
	f9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f9 {
		goto bm
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ga
	if ga != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bm:
	lM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	lN = m.G27
	if lM == lN {
		goto dN
	}
	c5 = 0
	a8 = K
	gf = bM
	gg = -2147483648
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c5
	lO = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[94])))
	if as == 0 {
		c6 = aI
		goto ap
	}
	gh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gh {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = gh + 1
dP:
	gi = m.Env.PyObject_Vectorcall(m, a8, gf, gg, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gi
	Fn4894(m, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gj {
		goto bn
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gk
	if gk != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	gl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gl {
		goto bo
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gm
	if gm != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bo:
	gn = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gn {
		goto bp
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gp
	if gp != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if gi != 0 {
		goto dI
	}
	c6 = aI
	goto ap
dN:
	b4 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gb {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = gb + 1
dQ:
	gc = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gc {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = gc + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	gd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gd {
		goto bq
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ge
	if ge != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bq:
	c5 = b4
	a8 = b5
	gf = b + 32
	gg = 1
	goto dO
dd:
	lU = m.Env.PyObject_GetItem(m, f, gu)
	a = m.M
	V = lU
	goto de
df:
	lY = m.Env.PyObject_GetAttr(m, V, gv)
	a = m.M
	at = lY
	goto dg
dh:
	gz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gz {
		goto br
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gA
	if gA != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
br:
	Fn4894(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	l3 = m.G5
	if au == l3 {
		J = au
		ai = f
		goto c8
	}
	goto dz
dA:
	l9 = m.Env.PyObject_GetAttr(m, al, gB)
	a = m.M
	W = l9
	goto dB
dD:
	aM = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(W)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gG {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = gG + 1
dS:
	gH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gH {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = gH + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	c7 = 4
	c8 = b + 32
	gI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gI {
		av = aM
		b8 = c8
		bb = ba
		b9 = c7
		goto ao
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gJ
	if gJ != 0 {
		av = aM
		b8 = c8
		bb = ba
		b9 = c7
		goto ao
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	av = aM
	b8 = c8
	bb = ba
	b9 = c7
	goto ao
dF:
	gP = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gP {
		goto bs
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gQ
	if gQ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	gR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gR {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gR + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	da = 0
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[95])))
	be = m.Env.PyObject_VectorcallMethod(m, mi, b+32, int32(-2147483646), da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	Fn4894(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = da
	if be == 0 {
		gU = da
		gV = 2981
		goto dG
	}
	gS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gS {
		goto bt
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gT
	if gT != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fV = au
	fW = f
	E = bc
	goto c7
cZ:
	mj = m.G22
	if X == mj {
		goto bu
	}
	mk = m.G21
	if X == mk {
		goto bu
	}
	ml = m.G5
	if X != ml {
		goto dV
	}
bu:
	mm = m.G22
	dc = base.B2i32(X == mm)
dW:
	gZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gZ {
		goto bv
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g0
	if g0 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bv:
	g1 = 0
	if g1 <= dc {
		g2 = dc
		goto a1
	}
	hC = 2950
	hD = g1
	goto aZ
dV:
	mn = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	dc = mn
	goto dW
bw:
	aw = d
	ax = 2957
	ay = g7
	goto c
bx:
	if g6 != 0 {
		goto ak
	}
	dm = d
	dn = n
	goto ah
n:
	Y = m.Env.PyObject_RichCompare(m, d, bf, int32(2))
	a = m.M
	if Y == 0 {
		g7 = a4
		goto bw
	}
	mv = m.G22
	if Y == mv {
		goto by
	}
	mw = m.G21
	if Y == mw {
		goto by
	}
	mx = m.G5
	if Y != mx {
		goto dX
	}
by:
	my = m.G22
	de = base.B2i32(Y == my)
dY:
	g3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g3 {
		goto bz
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g4
	if g4 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bz:
	g5 = 0
	if de < g5 {
		g7 = g5
		goto bw
	}
	g6 = de
	goto bx
cW:
	dd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mr = m.G25
	if dd == mr {
		goto n
	}
	ms = m.G24
	if dd != ms {
		goto dZ
	}
	if d == bf {
		goto ak
	}
	goto n
dZ:
	mt = m.G26
	if dd != mt {
		goto n
	}
	if d == bf {
		goto ak
	}
	mu = m.Env.PyUnicode_Equal(m, d, bf)
	a = m.M
	g6 = base.B2i32(mu != 0)
	goto bx
dX:
	mz = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	de = mz
	goto dY
cY:
	Fn4894(m, n)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ha {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ha + 1
d0:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[83])))
	bh = m.Env.PyObject_VectorcallMethod(m, mD, b+32, int32(-2147483647), cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	Fn4894(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cc
	if bh != 0 {
		goto d1
	}
	dh = 2962
	di = cc
bA:
	dj = 0
	hU = dj
	hV = dh
	hW = di
	hX = dj
	hY = dj
	hZ = d
	h0 = bg
	goto cS
d1:
	hb = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hb {
		goto bB
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hc
	if hc != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	hd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hd {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hd + 1
d2:
	he = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < he {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = he + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	cd = 0
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[82])))
	bi = m.Env.PyObject_VectorcallMethod(m, mF, b+32, int32(-2147483644), cd)
	a = m.M
	Fn4894(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cd
	if bi == cd {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	mG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	hf = 0
	bj = m.Env.PyObject_VectorcallMethod(m, mH, b+32, int32(-2147483646), hf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	Fn4894(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hg {
		goto bD
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hh
	if hh != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bD:
	if bj == 0 {
		goto bC
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hi {
		goto bE
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hj
	if hj != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bE:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dg
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[85])))
	mK = m.Env.PyObject_SetItem(m, c, mJ, bg)
	a = m.M
	if mK < dg {
		goto d4
	}
	dm = d
	dn = bg
	goto ah
bC:
	dh = 2963
	di = cd
	goto bA
d4:
	dh = 2964
	di = dg
	goto bA
cV:
	ho = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ho {
		goto bF
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hp
	if hp != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	hq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hq {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hq + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0
	hr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hr {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hr + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	aN = m.Env.PyObject_VectorcallMethod(m, mO, b+32, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	hs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hs {
		goto bG
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ht
	if ht != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bG:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hu
	if aN == 0 {
		ce = c
		cf = 2956
		cg = hu
		ch = d
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	bl = m.Env.PyObject_VectorcallMethod(m, mQ, b+32, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	hv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hv {
		goto bH
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hw
	if hw != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bH:
	hx = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hx {
		goto bI
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hy
	if hy != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bI:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hz
	if bl == 0 {
		aw = d
		ax = 2956
		ay = hz
		goto c
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hA {
		dk = d
		goto aj
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hB
	if hB == 0 {
		hN = d
		hO = bl
		goto aX
	}
	dl = d
	goto ai
cT:
	hL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hL {
		dk = aO
		goto aj
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hM
	if hM != 0 {
		dl = aO
		goto ai
	}
	hN = aO
	hO = aP
	goto aX
P:
	m7 = m.Env.PyErr_GivenExceptionMatches(m, i, k)
	a = m.M
	cj = m7
	goto O
az:
	if h5&67108864 == 0 {
		goto P
	}
	dt = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 1 <= dt {
		goto d7
	}
	dz = 0
bJ:
	cj = dz
	goto O
f:
	ib = br
	goto b6
b4:
	ds = i
d8:
	if ds == 0 {
		goto d9
	}
	ia = *(*int32)(unsafe.Add(a, uint32(ds)+128))
	if ia != k {
		ds = ia
		goto d8
	}
	br = h6
	goto f
b5:
	dq = dp + 16
	dr = h7 + -1
ea:
	h8 = *(*int32)(unsafe.Add(a, uint32(dq)))
	h9 = base.B2i32(h8 == k)
	if h8 == k {
		br = h9
		goto f
	}
	if dr != 0 {
		dq = dq + 4
		dr = dr + -1
		goto ea
	}
	br = h9
	goto f
d9:
	m0 = m.G15
	br = base.B2i32(k == m0)
	goto f
d7:
	du = k + 16
	ic = dt
eb:
	m1 = *(*int32)(unsafe.Add(a, uint32(du)))
	if i == m1 {
		goto ec
	}
	id = ic + -1
	if id != 0 {
		du = du + 4
		ic = id
		goto eb
	}
	dv = 0
ed:
	aQ = *(*int32)(unsafe.Add(a, uint32(k+16+dv<<2)))
	m2 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+84))
	if -1 < m3 {
		goto g
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+87)))
	if m4&64 == 0 {
		goto g
	}
	ci = 1
	if i == aQ {
		bs = ci
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if dw == 0 {
		goto ee
	}
	ie = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	if ie < 1 {
		goto g
	}
	dx = dw + 16
	ig = ie
ef:
	m5 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if m5 == aQ {
		bs = ci
		goto h
	}
	ih = ig + -1
	if ih == 0 {
		goto g
	}
	dx = dx + 4
	ig = ih
	goto ef
ec:
	dz = 1
	goto bJ
h:
	dz = bs
	goto bJ
eg:
	bs = 0
	goto h
g:
	ij = dv + 1
	if ij != dt {
		dv = ij
		goto ed
	}
	goto eg
ee:
	dy = i
eh:
	if dy == 0 {
		goto ei
	}
	ii = *(*int32)(unsafe.Add(a, uint32(dy)+128))
	if ii != aQ {
		dy = ii
		goto eh
	}
	bs = ci
	goto h
ei:
	m6 = m.G15
	if aQ == m6 {
		bs = ci
		goto h
	}
	goto g
b7:
	it = m.G1
	Fn4944(m, it+80972, 2928, it+3579)
	a = m.M
	Fn5254(m, ao, b+80, b+84, b+92)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	iu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iu {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = iu + 1
ej:
	iv = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[44])))
	dB = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[96])))
	nb = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, na, dB, nb)
	a = m.M
	if bt == 0 {
		goto ek
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iw {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = iw + 1
el:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	bu = bt
em:
	iz = 0
	Fn4979(m, bu, iz, iz, aR)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < iA {
		goto t
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = iB
	if iB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
t:
	bv = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(bv)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(iC)))
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(iC))) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cl
	if ab == cl {
		goto en
	}
	nf = m.G5
	if ab != nf {
		goto eo
	}
en:
	if ab == 0 {
		goto aq
	}
	iD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iD {
		goto aq
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iE
	if iE != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aq:
	iH = 0
	bx = iH
	by = iH
	iI = cl
ep:
	Fn5254(m, bv, b+72, b+68, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	iJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iJ {
		goto bK
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iK
	if iK != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bK:
	iL = *(*int32)(unsafe.Add(a, uint32(bv)+92))
	cm = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iI
	if cm == 0 {
		goto ar
	}
	iM = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iM {
		goto ar
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = iN
	if iN != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ar:
	if by == 0 {
		goto as
	}
	iO = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iO {
		goto as
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iP
	if iP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
as:
	if bx == 0 {
		goto at
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < iQ {
		goto at
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = iR
	if iR != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
at:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	co = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if co == 0 {
		goto bL
	}
	ng = *(*int32)(unsafe.Add(a, uint32(co)+20))
	if ng == aS {
		goto bL
	}
	nh = m.Env.PyException_SetTraceback(m, co, aS)
	a = m.M
bL:
	cp = *(*int32)(unsafe.Add(a, uint32(bv)+88))
	*(*int32)(unsafe.Add(a, uint32(bv)+88)) = co
	if cp == 0 {
		goto au
	}
	iS = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iS {
		goto au
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = iT
	if iT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
au:
	if cn == 0 {
		goto av
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iU {
		goto av
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iV
	if iV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
av:
	if aS == 0 {
		goto aw
	}
	iW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iW {
		goto aw
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iX
	if iX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aw:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iY
	iZ = b + 64
	i0 = 2933
	goto aD
ek:
	ix = m.Env.PyErr_Occurred(m)
	a = m.M
	if ix == 0 {
		goto eq
	}
	nc = m.G13
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_GivenExceptionMatches(m, ix, nd)
	a = m.M
	if ne == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eq:
	iy = Fn4947(m, dB)
	a = m.M
	if iy == 0 {
		goto t
	}
	bu = iy
	goto em
eo:
	dC = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < iF {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = iF + 1
er:
	bw = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if bw != 0 {
		goto es
	}
	dD = 0
bM:
	bx = dD
	by = dC
	iI = ab
	goto ep
es:
	iG = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iG {
		dD = bw
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = iG + 1
	dD = bw
	goto bM
}
func Fn5473(m *base.Module) int32 {
	a := m.M
	var L, b, s, d, g, N, O, P, Q, R, S, T, t, h, U, V int32
	var W, X, Y, Z, u, i, aa, ab, ac, ad, ae, af, v, j, ag, ah int32
	var ai, aj, ak, al, w, k, am, an, ao, ap, aq, x, l, ar, as, at int32
	var au, av, y, n, aw, ax, ay, az, aA, z, c, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, A, aO, aP, aQ, aR, aS, p, aT int32
	var aU, aV, aW, aX, aY, aZ, B, e, a0, a1, a2, a3, a4, a5, a6, C int32
	var D, a7, a8, a9, ba, E, f, bb, bc, bd, be, bf, bg, bh, bi, bj int32
	var F, G, H, q, I, r, J, K, o int32
	var bk, bl int64
	L = m.G0
	b = L - 160
	m.G0 = b
	s = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		o = s
		goto b
	}
	g = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	t = Fn5489(m, b+44, b+48, R, S, T, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104]))) = t
	if t == 0 {
		goto a
	}
	h = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = W
	bk = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_rotl(bk, int64(32))
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101])))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	u = Fn5489(m, b+40, b+48, X, Y, Z, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111]))) = u
	if u == 0 {
		goto a
	}
	i = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	v = Fn5489(m, b+36, b+48, ad, ae, af, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117]))) = v
	if v == 0 {
		goto a
	}
	j = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[101])))
	ak = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	al = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	w = Fn5489(m, b+32, b+48, aj, ak, al, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120]))) = w
	if w == 0 {
		goto a
	}
	k = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101])))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	x = Fn5489(m, b+28, b+48, ao, ap, aq, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124]))) = x
	if x == 0 {
		goto a
	}
	l = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[101])))
	au = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[126])))
	av = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[127])))
	y = Fn5489(m, b+24, b+48, at, au, av, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[128]))) = y
	if y == 0 {
		goto a
	}
	n = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101])))
	az = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	z = Fn5489(m, b+20, b+48, ay, az, aA, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133]))) = z
	if z == 0 {
		goto a
	}
	c = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = A
	bl = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bl
	aO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = p
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154])))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ
	B = Fn5489(m, b+16, b+48, aY, aX, aW, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156]))) = B
	if B == 0 {
		goto a
	}
	e = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	E = Fn5489(m, b+12, b+48, a8, a9, ba, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163]))) = E
	if E == 0 {
		goto a
	}
	f = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	F = Fn5489(m, b+8, b+48, bh, bi, bj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170]))) = F
	if F == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		o = 0
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	q = 0
	if H == q {
		K = q
		goto c
	}
	o = q
b:
	m.G0 = b + 160
	return o
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = K
	goto b
a:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		o = s
		goto b
	}
	r = -1
	J = I + r
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		o = r
		goto b
	}
	K = r
	goto c
}
func Fn8841(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cu, kl, b, aR, cv, cw, d6, cx, d7, cy, d8, cz, d9, cA, ea, cB int32
	var eb, cC, ec, cD, ed, cE, ee, km, kn, ef, ko, eg, kp, eh, B, kq int32
	var cF, kr, cG, ks, cH, kt, cI, ku, cJ, kv, cK, kw, cL, kx, bk, ei int32
	var cM, cN, ej, cO, ek, cP, el, cQ, em, cR, en, cS, eo, cT, ep, cU int32
	var eq, ky, er, kz, es, aS, kA, et, eu, kB, kC, kD, A, kE, aT, ev int32
	var kF, kG, kH, ew, d, aE, ex, kI, cV, kJ, aU, ey, ez, kK, kL, kM int32
	var eA, cW, S, kN, kO, bl, bm, eB, eC, eD, eE, eF, aF, aV, eG, kP int32
	var X, eH, Y, eI, eJ, eK, eL, eM, eN, eO, kQ, eP, kR, eQ, kS, kT int32
	var eR, bn, cX, eS, eT, eU, c, eV, e, cY, f, eW, kU, kV, eX, eY int32
	var bo, kW, eZ, e0, C, cZ, c0, bp, k, E, g, h, i, kX, kY, e1 int32
	var kZ, c1, e2, c2, e3, e4, c3, bq, c4, e5, k0, k1, k2, e6, e7, e8 int32
	var e9, k3, c5, k4, aW, fa, fb, k5, k6, k7, fc, c6, T, k8, fd, k9 int32
	var fe, la, lb, F, c7, lc, ff, ld, fg, le, lf, aG, fh, fi, fj, lg int32
	var lh, aH, aI, fk, fl, c8, c9, fm, fn, br, U, Z, bs, aa, fo, fp int32
	var fq, fr, fs, ft, fu, li, fv, lj, fw, lk, ll, fx, fy, fz, fA, fB int32
	var lm, da, ln, aX, fC, fD, lo, lp, lq, fE, D, lr, fF, ls, fG, lt int32
	var lu, G, fH, lv, fI, lw, fJ, lx, ly, bt, fK, fL, fM, lz, lA, aJ int32
	var aY, fN, fO, db, dc, fP, fQ, bu, ab, bv, bw, ac, bx, fR, fS, dd int32
	var fT, fU, fV, fW, lB, fX, lC, fY, lD, lE, fZ, f0, f1, lF, lG, H int32
	var by, lH, f2, lI, f3, lJ, lK, I, lL, f4, lM, f5, lN, lO, ad, f6 int32
	var f7, f8, lP, lQ, aK, aZ, f9, ga, de, df, gb, gc, bz, ae, a0, bA int32
	var af, gd, ge, gf, gg, gh, lR, gi, lS, gj, lT, lU, gk, gl, gm, gn int32
	var gp, gq, gr, ag, j, bB, gs, gt, bC, lV, dg, ah, lW, gu, dh, gv int32
	var di, gw, lX, aL, J, K, gx, lY, lZ, l, gy, gz, bD, gA, l4, l5 int32
	var gB, gC, dj, gD, l6, dk, dl, gE, l7, gF, dm, gG, gH, a1, l8, l9 int32
	var ma, mb, dn, gI, gJ, mc, md, me, do, bE, gK, dp, gL, dq, gM, dr int32
	var gN, gO, gP, w, gQ, gR, gS, mf, mg, bF, ai, gT, mh, gU, mi, mj int32
	var mk, gV, gW, x, gX, gY, L, gZ, g0, g1, N, g2, g3, g4, g5, g6 int32
	var g7, g8, g9, ha, ml, hb, bG, hc, mm, mn, mo, hd, bH, he, mp, mq int32
	var mr, hf, bI, hg, ms, mt, ds, dt, du, hh, hi, hj, mu, mv, mw, mx int32
	var my, O, P, bJ, hk, hl, hm, hn, ho, bK, hp, hq, hr, bL, hs, ht int32
	var hu, hv, hw, hx, mz, bM, aj, V, mA, hy, mB, mC, mD, mE, mF, dv int32
	var hz, dw, hA, mG, hB, dx, hC, mH, mI, dy, hD, r, hE, mJ, hF, mK int32
	var hG, mL, mM, s, bN, dz, mN, hH, hI, mO, mP, mQ, mR, mS, mT, mU int32
	var mV, mW, mX, mY, bO, hJ, mZ, dA, bP, hK, n, m0, hL, m1, hM, m2 int32
	var m3, Q, hN, m4, hO, m5, hP, m6, m7, t, hQ, hR, dB, m8, hS, hT int32
	var m9, na, nb, nc, nd, ne, nf, ng, nh, ni, nj, bQ, nk, dC, bR, hU int32
	var u, dD, nl, hV, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw, bS int32
	var y, bT, nx, ny, nz, hW, nA, nB, nC, hX, hY, dE, dF, dG, dH, hZ int32
	var h0, h1, dI, nD, z, bU, h2, h3, nE, h4, h5, h6, aM, dJ, a2, a3 int32
	var dK, h7, nF, h8, h9, ia, nG, ib, ic, id, ie, ig, ih, ii, ij, ik int32
	var nH, nI, a4, il, im, dL, a5, in, io, ak, nJ, nK, nL, ip, iq, ir int32
	var is, it, iu, o, p, q, a6, bV, iv, iw, ix, iy, iz, iA, iB, R int32
	var dM, nM, iC, iD, dN, iE, a7, iF, dO, iG, a8, a9, iH, iI, iJ, iK int32
	var bW, iL, iM, iN, iO, iP, iQ, aN, bX, bY, nN, nO, bZ, iR, iS, iT int32
	var iU, iV, iW, dP, aO, iX, b0, iY, iZ, i0, i1, i2, i3, b1, b2, b3 int32
	var b4, b5, i4, i5, i6, i7, i8, b6, al, am, an, ao, ap, aq, ar, as int32
	var at, i9, ja, au, av, aw, ax, ay, az, aA, aB, aC, aD, dQ, dR, jb int32
	var jc, jd, je, dS, dT, dU, dV, dW, dX, jf, jg, jh, ji, jj, jk, jl int32
	var jm, dY, dZ, aP, d0, d1, d2, aQ, d3, d4, d5, b7, jn, jo, b8, jp int32
	var jq, jr, js, b9, jt, ju, jv, ba, bb, v, bc, bd, be, bf, bg, bh int32
	var jw, jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, ca, jK int32
	var jL, cb, jM, jN, cc, jO, jP, cd, jQ, jR, ce, jS, jT, cf, jU, jV int32
	var cg, jW, jX, ch, jY, jZ, ci, j0, j1, W, cj, nP, nQ, nR, ck, j2 int32
	var j3, cl, j4, j5, cm, j6, j7, cn, j8, j9, co, ka, kb, cp, kc, kd int32
	var cq, ke, kf, cr, kg, kh, cs, ki, kj, kk, bi, bj int32
	var ct, nS, nT, nU, nV, nW int64
	_, _, _, _, _, _, _ = kA, kD, mb, me, my, nO, nR
	cu = 0
	kl = m.G0
	b = kl - 240
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cu
	ct = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ct
	aR = m.G1
	nS = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[172])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = nW
	if l3 == cu {
		goto aF
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cv < 0 {
		goto n
	}
	if cv == 0 {
		goto aF
	}
	switch l2 {
	case 0:
		goto aG
	case 1:
		goto aH
	case 2:
		goto aI
	case 3:
		goto aJ
	case 4:
		goto aK
	case 5:
		goto aL
	case 6:
		goto aM
	case 7:
		goto aN
	case 8:
		goto aO
	case 9:
		goto bL
	default:
	}
bM:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aS + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS + 27185
	kA = base.B2i32(l2 < 8)
	if l2 < 8 {
		goto bN
	}
	et = aS + 6388
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = et
	if l2 < 8 {
		goto bP
	}
	eu = 9
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eu
	kB = m.G10
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = m.Env.PyErr_Format(m, kC, aS+122245, b)
	a = m.M
g:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cl == 0 {
		goto o
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < j4 {
		goto o
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = j5
	if j5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
o:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cm == 0 {
		goto p
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < j6 {
		goto p
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = j7
	if j7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
p:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cn == 0 {
		goto q
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < j8 {
		goto q
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = j9
	if j9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
q:
	co = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if co == 0 {
		goto r
	}
	ka = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ka {
		goto r
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = kb
	if kb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
r:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cp == 0 {
		goto s
	}
	kc = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < kc {
		goto s
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = kd
	if kd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
s:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cq == 0 {
		goto t
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ke {
		goto t
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = kf
	if kf != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
t:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cr == 0 {
		goto u
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < kg {
		goto u
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = kh
	if kh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
u:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cs == 0 {
		goto v
	}
	ki = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ki {
		goto v
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = kj
	if kj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
v:
	kk = m.G1
	Fn8732(m, kk+87481, 61, kk+2464)
	a = m.M
	bi = b
	bj = 0
h:
	m.G0 = bi + 240
	return bj
n:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ck == 0 {
		goto g
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < j2 {
		goto g
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = j3
	if j3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 8
	cj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cj + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cj + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cj + 27185
	nP = m.G10
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = m.Env.PyErr_Format(m, nQ, cj+122245, b+80)
	a = m.M
	goto n
b:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+180))
	kF = *(*int32)(unsafe.Add(a, uint32(b)+176))
	kG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+164))
	d = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aE
	ex = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[176])))
	cV = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[177])))
	kJ = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kI, cV, kJ)
	a = m.M
	if aU == aE {
		goto bR
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ey {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ey + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aU
	S = aU
bT:
	kN = *(*int32)(unsafe.Add(a, uint32(S)+4))
	kO = m.G27
	if kN == kO {
		goto bU
	}
	eF = b + 112 | 4
	aF = 0
	aV = S
	eG = -2147483646
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aF
	kP = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[178])))
	if X == 0 {
		goto w
	}
	eH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eH {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = eH + 1
bW:
	Y = m.Env.PyObject_Vectorcall(m, aV, eF, eG, X)
	a = m.M
	if aF == 0 {
		goto x
	}
	eI = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eI {
		goto x
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eJ
	if eJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	eK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eK {
		goto aP
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eL
	if eL != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aP:
	eM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eM {
		goto aQ
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eN
	if eN != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aQ:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eO
	if Y == eO {
		goto w
	}
	kQ = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[179])))
	kR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(kR)+76))
	if eQ == 0 {
		goto bX
	}
	kS = m.T0[eQ].(func(*base.Module, int32, int32, int32) int32)(m, d, eP, Y)
	a = m.M
	eR = kS
bY:
	bn = 0
	if bn <= eR {
		goto bZ
	}
	cX = 0
	i4 = Y
	i5 = 72
	i6 = cX
	i7 = cX
	i8 = cX
b0:
	b6 = 0
	al = i4
	am = b6
	an = i5
	ao = b6
	ap = i6
	aq = i7
	ar = i8
	as = b6
	at = b6
i:
	i9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < i9 {
		au = b
		av = am
		aw = an
		ax = ao
		ay = bn
		az = ap
		aA = aq
		aB = ar
		aC = as
		aD = at
		goto e
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ja
	if ja != 0 {
		au = b
		av = am
		aw = an
		ax = ao
		ay = bn
		az = ap
		aA = aq
		aB = ar
		aC = as
		aD = at
		goto e
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	au = b
	av = am
	aw = an
	ax = ao
	ay = bn
	az = ap
	aA = aq
	aB = ar
	aC = as
	aD = at
e:
	dY = az
	dZ = aA
	aP = au
	d0 = av
	d1 = aw
	d2 = ax
	aQ = ay
	d3 = aB
	d4 = aC
	d5 = aD
aR:
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)+236))
	if b7 == 0 {
		goto y
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jn {
		goto y
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jo
	if jo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
y:
	b8 = *(*int32)(unsafe.Add(a, uint32(aP)+232))
	if b8 == 0 {
		goto z
	}
	jp = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jp {
		goto z
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jq
	if jq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
z:
	if aQ == 0 {
		goto A
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jr {
		goto A
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = js
	if js != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
A:
	b9 = *(*int32)(unsafe.Add(a, uint32(aP)+228))
	if b9 == 0 {
		goto B
	}
	jt = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jt {
		goto B
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ju
	if ju != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
B:
	jv = m.G1
	Fn8732(m, jv+87481, d1, jv+2464)
	a = m.M
	ba = dY
	bb = dZ
	v = aP
	bc = 0
	bd = d0
	be = d2
	bf = d3
	bg = d4
	bh = d5
b1:
	if ba == 0 {
		goto C
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jw {
		goto C
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jx
	if jx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
C:
	if bb == 0 {
		goto D
	}
	jy = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jy {
		goto D
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jz
	if jz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
D:
	if bf == 0 {
		goto E
	}
	jA = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jA {
		goto E
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = jB
	if jB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
E:
	if bd == 0 {
		goto F
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < jC {
		goto F
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jD
	if jD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
F:
	if be == 0 {
		goto G
	}
	jE = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jE {
		goto G
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = jF
	if jF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
G:
	if bh == 0 {
		goto H
	}
	jG = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jG {
		goto H
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jH
	if jH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
H:
	if bg == 0 {
		goto I
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jI {
		goto I
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = jJ
	if jJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
I:
	ca = *(*int32)(unsafe.Add(a, uint32(v)+160))
	if ca == 0 {
		goto J
	}
	jK = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jK {
		goto J
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jL
	if jL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
J:
	cb = *(*int32)(unsafe.Add(a, uint32(v)+164))
	if cb == 0 {
		goto K
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jM {
		goto K
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jN
	if jN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
K:
	cc = *(*int32)(unsafe.Add(a, uint32(v)+168))
	if cc == 0 {
		goto L
	}
	jO = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jO {
		goto L
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jP
	if jP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
L:
	cd = *(*int32)(unsafe.Add(a, uint32(v)+172))
	if cd == 0 {
		goto M
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jQ {
		goto M
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jR
	if jR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
M:
	ce = *(*int32)(unsafe.Add(a, uint32(v)+176))
	if ce == 0 {
		goto N
	}
	jS = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jS {
		goto N
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jT
	if jT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
N:
	cf = *(*int32)(unsafe.Add(a, uint32(v)+180))
	if cf == 0 {
		goto O
	}
	jU = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jU {
		goto O
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jV
	if jV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
O:
	cg = *(*int32)(unsafe.Add(a, uint32(v)+184))
	if cg == 0 {
		goto P
	}
	jW = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jW {
		goto P
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jX
	if jX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
P:
	ch = *(*int32)(unsafe.Add(a, uint32(v)+188))
	if ch == 0 {
		goto Q
	}
	jY = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < jY {
		goto Q
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jZ
	if jZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
Q:
	ci = *(*int32)(unsafe.Add(a, uint32(v)+192))
	if ci == 0 {
		bi = v
		bj = bc
		goto h
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < j0 {
		bi = v
		bj = bc
		goto h
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = j1
	if j1 != 0 {
		bi = v
		bj = bc
		goto h
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	bi = v
	bj = bc
	goto h
aF:
	switch l2 + -8 {
	case 0:
		cM = cu
		goto aS
	case 1:
		goto b2
	default:
		goto bM
	}
aG:
	km = m.G1
	kn = Fn8836(m, l3, l1+l2<<2, b+112, b+160, l2, cv, km+92332)
	a = m.M
	if kn < 0 {
		goto n
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ef != 0 {
		B = ef
		goto b3
	}
	ko = m.G22
	eg = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < eg {
		goto b4
	}
	kp = m.G22
	*(*int32)(unsafe.Add(a, uint32(kp))) = eg + 1
b4:
	eh = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eh
	B = eh
b3:
	if 7 < uint32(l2) {
		A = B
		goto b
	}
	kq = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if kq != 0 {
		goto b5
	}
	W = l2
	goto c
aH:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	ee = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ee {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = ee + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cE
	goto aG
aI:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ed {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = ed + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cD
	goto aH
aJ:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ec {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = ec + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cC
	goto aI
aK:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < eb {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = eb + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cB
	goto aJ
aL:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ea {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ea + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cA
	goto aK
aM:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d9 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < d9 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = d9 + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cz
	goto aL
aN:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d8 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < d8 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = d8 + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cy
	goto aM
aO:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d7 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < d7 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = d7 + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cx
	goto aN
bL:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d6 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < d6 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = d6 + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cw
	goto aO
b5:
	cF = l2 + 1
	if cF == 8 {
		A = B
		goto b
	}
	kr = *(*int32)(unsafe.Add(a, uint32(b+160+cF<<2)))
	if kr == 0 {
		W = cF
		goto c
	}
	cG = l2 + 2
	if cG == 8 {
		A = B
		goto b
	}
	ks = *(*int32)(unsafe.Add(a, uint32(b+160+cG<<2)))
	if ks == 0 {
		W = cG
		goto c
	}
	cH = l2 + 3
	if cH == 8 {
		A = B
		goto b
	}
	kt = *(*int32)(unsafe.Add(a, uint32(b+160+cH<<2)))
	if kt == 0 {
		W = cH
		goto c
	}
	cI = l2 + 4
	if cI == 8 {
		A = B
		goto b
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b+160+cI<<2)))
	if ku == 0 {
		W = cI
		goto c
	}
	cJ = l2 + 5
	if cJ == 8 {
		A = B
		goto b
	}
	kv = *(*int32)(unsafe.Add(a, uint32(b+160+cJ<<2)))
	if kv == 0 {
		W = cJ
		goto c
	}
	cK = l2 + 6
	if cK == 8 {
		A = B
		goto b
	}
	kw = *(*int32)(unsafe.Add(a, uint32(b+160+cK<<2)))
	if kw == 0 {
		W = cK
		goto c
	}
	cL = l2 + 7
	if cL == 8 {
		A = B
		goto b
	}
	kx = *(*int32)(unsafe.Add(a, uint32(b+160+cL<<2)))
	if kx == 0 {
		W = cL
		goto c
	}
	A = B
	goto b
aS:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ej = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ej {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = ej + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ek = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ek {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = ek + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	el = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < el {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = el + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	em = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < em {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = em + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	en = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < en {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = en + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < eo {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = eo + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ep {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ep + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(l1)))
	eq = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < eq {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = eq + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cU
	if cM != 0 {
		A = cM
		goto b
	}
	ky = m.G22
	er = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < er {
		goto cn
	}
	kz = m.G22
	*(*int32)(unsafe.Add(a, uint32(kz))) = er + 1
cn:
	es = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = es
	A = es
	goto b
b2:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ei = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ei {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ei + 1
co:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bk
	cM = bk
	goto aS
bN:
	et = aS + 6849
	goto bO
bP:
	eu = 8
	goto bQ
aT:
	dY = jf
	dZ = jg
	aP = b
	d0 = jh
	d1 = ji
	d2 = jj
	aQ = 0
	d3 = jk
	d4 = jl
	d5 = jm
	goto aR
R:
	dX = 0
	jf = dS
	jg = dT
	jh = dU
	ji = dV
	jj = dX
	jk = dW
	jl = dX
	jm = dX
	goto aT
aU:
	je = 0
	dS = jb
	dT = jc
	dU = je
	dV = jd
	dW = je
	goto R
S:
	jb = dQ
	jc = 0
	jd = dR
	goto aU
w:
	dQ = 0
	dR = 72
	goto S
bR:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto aV
	}
	kK = m.G13
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = m.Env.PyErr_GivenExceptionMatches(m, ez, kL)
	a = m.M
	if kM != 0 {
		goto cp
	}
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eA
	dQ = eA
	dR = 72
	goto S
aV:
	cW = Fn8735(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cW
	if cW == 0 {
		goto w
	}
	S = cW
	goto bT
cp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aV
bU:
	bl = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(S)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < eB {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = eB + 1
cq:
	eC = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eC {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = eC + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bm
	eD = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eD {
		goto aW
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eE
	if eE != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aW:
	eF = b + 112
	aF = bl
	aV = bm
	eG = 3
	goto bV
bX:
	kT = m.Env.PyObject_SetAttr(m, d, eP, Y)
	a = m.M
	eR = kT
	goto bY
bZ:
	eS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eS {
		goto aX
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eT
	if eT != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aX:
	eU = 0
	c = m.Env.PyList_New(m, eU)
	a = m.M
	if c == 0 {
		dQ = eU
		dR = 74
		goto S
	}
	eV = 0
	e = m.Env.PyList_New(m, eV)
	a = m.M
	if e == 0 {
		jb = c
		jc = eV
		jd = 75
		goto aU
	}
	cY = 0
	f = m.Env.PyList_New(m, cY)
	a = m.M
	if f == 0 {
		dS = c
		dT = e
		dU = cY
		dV = 76
		dW = 0
		goto R
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	kU = m.G28
	if eW == kU {
		goto cs
	}
	kV = m.G29
	if eW != kV {
		goto ct
	}
cs:
	eX = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eX {
		eY = 0
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eX + 1
	eY = 0
cu:
	e0 = 0
	C = aT
	cZ = eY
cv:
	c0 = b + 116
	bp = 0
	k = bp
	E = e0
	g = bp
	h = bp
	i = bp
T:
	if cZ != 0 {
		goto cw
	}
	kX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	kY = m.G28
	e1 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if kX != kY {
		goto cx
	}
	if e1 <= E {
		goto j
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(kZ+E<<2)))
	e2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if e2 < 1073741824 {
		e4 = e2
		c3 = c1
		goto aY
	}
	bq = c1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bq
	j = bq
	bB = E + 1
cy:
	if k == 0 {
		goto U
	}
	gs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gs {
		goto U
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gt
	if gt != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	bC = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lV = *(*int32)(unsafe.Add(a, uint32(bC)+92))
	dg = lV
cz:
	ah = *(*int32)(unsafe.Add(a, uint32(dg)))
	if ah == 0 {
		goto cA
	}
	lW = m.G5
	if ah != lW {
		goto cB
	}
cA:
	gu = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	if gu != 0 {
		dg = gu
		goto cz
	}
	dh = 0
	aL = dh
	J = dh
	K = dh
cC:
	gx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gx {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gx + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = kE
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kF
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kG
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kH
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ew
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	l = m.Env.PyObject_VectorcallMethod(m, lZ, b+112, int32(-2147483641), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = l
	gy = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gy {
		goto a0
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gz
	if gz != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
a0:
	bD = 0
	if l == bD {
		do = bD
		goto V
	}
	gA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	l4 = m.G29
	if gA == l4 {
		goto cE
	}
	l5 = m.G28
	if gA != l5 {
		goto cF
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gB != 3 {
		a1 = gB
		goto a1
	}
	gC = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < gD {
		dk = gC
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = gD + 1
	l6 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dk = l6
cG:
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < gE {
		gF = dk
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = gE + 1
	l7 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gF = l7
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(gF)+8))
	gG = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < gG {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = gG + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dm
	dr = dj
a2:
	gN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gN {
		goto a3
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gO
	if gO != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	x = dr
W:
	if g == 0 {
		goto X
	}
	gX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gX {
		goto X
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gY
	if gY != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	L = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if i == 0 {
		goto Y
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gZ {
		goto Y
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = g0
	if g0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = g1
	N = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if h == g1 {
		goto Z
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g2 {
		goto Z
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g3
	if g3 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = g4
	if J == g4 {
		goto aa
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < g5 {
		goto aa
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = g6
	if g6 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aa:
	if aL == 0 {
		goto ab
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < g7 {
		goto ab
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = g8
	if g8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ab:
	if K == 0 {
		goto ac
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g9 {
		goto ac
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ha
	if ha != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	ml = m.G5
	if x == ml {
		goto a4
	}
	hb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hb <= bG {
		goto a5
	}
	if bG <= hb>>1 {
		goto a5
	}
	hc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hc {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = hc + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bG + 1
	mm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(mm+bG<<2))) = x
a4:
	mo = m.G5
	if L == mo {
		goto a6
	}
	hd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if hd <= bH {
		goto a7
	}
	if bH <= hd>>1 {
		goto a7
	}
	he = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < he {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = he + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bH + 1
	mp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(mp+bH<<2))) = L
a6:
	mr = m.G5
	if N == mr {
		k = j
		E = bB
		g = x
		h = N
		i = L
		goto T
	}
	hf = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if hf <= bI {
		goto a8
	}
	if bI <= hf>>1 {
		goto a8
	}
	hg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hg {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = hg + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bI + 1
	ms = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(ms+bI<<2))) = N
	k = j
	E = bB
	g = x
	h = N
	i = L
	goto T
cM:
	i4 = bo
	i5 = 77
	i6 = c
	i7 = e
	i8 = f
	goto b0
ct:
	bo = m.Env.PyObject_GetIter(m, aT)
	a = m.M
	if bo == 0 {
		dS = c
		dT = e
		dU = cY
		dV = 77
		dW = f
		goto R
	}
	kW = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(kW)+112))
	if eZ == 0 {
		goto cM
	}
	e0 = -1
	C = bo
	cZ = eZ
	goto cv
k:
	al = C
	am = b1
	an = b2
	ao = b3
	ap = c
	aq = e
	ar = f
	as = b4
	at = b5
	goto i
f:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bJ == 0 {
		goto ad
	}
	hk = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hk {
		goto ad
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hl
	if hl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ad:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hm
	if O == hm {
		goto ae
	}
	hn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hn {
		goto ae
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ho
	if ho != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ae:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if bK == 0 {
		goto af
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hp {
		goto af
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hq
	if hq != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
af:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = hr
	bL = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if bL == hr {
		goto ag
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hs {
		goto ag
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = ht
	if ht != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ag:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hu
	if P == hu {
		goto ah
	}
	hv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hv {
		goto ah
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hw
	if hw != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ah:
	hx = *(*int32)(unsafe.Add(a, uint32(bC)+88))
	mz = m.G10
	bM = 79
	if hx == 0 {
		aO = bM
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(hx)+4))
	V = *(*int32)(unsafe.Add(a, uint32(mz)))
	if aj == V {
		goto ai
	}
	mA = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(mA)+84))
	if hy&67108864 == 0 {
		goto cN
	}
	mB = Fn8844(m, aj, V)
	a = m.M
	dy = mB
a9:
	if dy == 0 {
		aO = bM
		goto l
	}
ai:
	hD = m.G1
	Fn8732(m, hD+87481, 79, hD+2464)
	a = m.M
	Fn8845(m, bC, b+232, b+228, b+236)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+228))
	hE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hE {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = hE + 1
cO:
	mJ = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[181])))
	mK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(mK)+72))
	if hG == 0 {
		goto cP
	}
	mL = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, j, hF)
	a = m.M
	s = mL
cQ:
	bN = 0
	if s == bN {
		o = bN
		p = bN
		q = bN
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mN = m.G26
	if dz != mN {
		goto cR
	}
	hH = *(*int32)(unsafe.Add(a, uint32(s)))
	if hH <= 1073741823 {
		goto cS
	}
	n = s
aj:
	m0 = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[182])))
	m1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(m1)+72))
	if hM == 0 {
		goto cT
	}
	m2 = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, j, hL)
	a = m.M
	Q = m2
cU:
	if Q != 0 {
		goto cV
	}
	hN = 0
	o = hN
	p = hN
	q = n
a:
	a6 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bV
	if p == bV {
		goto ak
	}
	iv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iv {
		goto ak
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iw
	if iw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ak:
	if q == 0 {
		goto al
	}
	ix = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ix {
		goto al
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iy
	if iy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
al:
	if o == 0 {
		goto am
	}
	iz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iz {
		goto am
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iA
	if iA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
am:
	iB = *(*int32)(unsafe.Add(a, uint32(a6)+92))
	R = *(*int32)(unsafe.Add(a, uint32(iB)))
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(iB))) = dM
	if R == dM {
		goto cW
	}
	nM = m.G5
	if R != nM {
		goto cX
	}
cW:
	if R == 0 {
		goto an
	}
	iC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iC {
		goto an
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iD
	if iD != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
an:
	iG = 0
	a8 = iG
	a9 = iG
	iH = dM
cY:
	Fn8845(m, a6, b+224, b+220, b+216)
	a = m.M
	iI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iI {
		goto ba
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iJ
	if iJ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ba:
	iK = *(*int32)(unsafe.Add(a, uint32(a6)+92))
	bW = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iH
	if bW == 0 {
		goto ao
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iL {
		goto ao
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iM
	if iM != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ao:
	if a9 == 0 {
		goto ap
	}
	iN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iN {
		goto ap
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iO
	if iO != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ap:
	if a8 == 0 {
		goto aq
	}
	iP = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < iP {
		goto aq
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = iQ
	if iQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aq:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+216))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+224))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if bY == 0 {
		goto bb
	}
	nN = *(*int32)(unsafe.Add(a, uint32(bY)+20))
	if nN == aN {
		goto bb
	}
	nO = m.Env.PyException_SetTraceback(m, bY, aN)
	a = m.M
bb:
	bZ = *(*int32)(unsafe.Add(a, uint32(a6)+88))
	*(*int32)(unsafe.Add(a, uint32(a6)+88)) = bY
	if bZ == 0 {
		goto ar
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iR {
		goto ar
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iS
	if iS != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ar:
	if bX == 0 {
		goto as
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iT {
		goto as
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iU
	if iU != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
as:
	if aN == 0 {
		goto at
	}
	iV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iV {
		goto at
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iW
	if iW != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
at:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dP
	aO = 83
l:
	iX = *(*int32)(unsafe.Add(a, uint32(bC)+92))
	b0 = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = aL
	if b0 == 0 {
		goto au
	}
	iY = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iY {
		goto au
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iZ
	if iZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
au:
	if J == 0 {
		goto av
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < i0 {
		goto av
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = i1
	if i1 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
av:
	if K == 0 {
		goto aw
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < i2 {
		goto aw
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = i3
	if i3 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	b1 = j
	b2 = aO
	b3 = g
	b4 = h
	b5 = i
	goto k
ax:
	hh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hh {
		goto bc
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hi
	if hi != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bc:
	hj = 0
	mu = Fn8843(m)
	a = m.M
	if mu != 0 {
		O = hj
		P = ai
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dt
	mv = m.G1
	mw = m.G17
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = m.Env.PyErr_Format(m, mx, mv+52540, b+64)
	a = m.M
	O = hj
	P = ai
	goto f
ay:
	b1 = j
	b2 = ds
	b3 = x
	b4 = N
	b5 = L
	goto k
cZ:
	ds = 89
	goto ay
j:
	e6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e6 {
		goto bd
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e7
	if e7 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bd:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = e8
	e9 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[176])))
	c5 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[183])))
	k4 = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, k3, c5, k4)
	a = m.M
	if aW == e8 {
		goto c0
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fa {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fa + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aW
	T = aW
c2:
	k8 = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[179])))
	k9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(k9)+72))
	if fe == 0 {
		goto c3
	}
	la = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, d, fd)
	a = m.M
	F = la
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = F
	c7 = 91
	if F == 0 {
		ag = c7
		goto d
	}
	lc = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[184])))
	ld = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(ld)+72))
	if fg == 0 {
		goto c5
	}
	le = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, F, ff)
	a = m.M
	aG = le
c6:
	if aG == 0 {
		ag = c7
		goto d
	}
	fh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fh {
		goto be
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fi
	if fi != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
be:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fj
	lg = *(*int32)(unsafe.Add(a, uint32(T)+4))
	lh = m.G27
	if lg == lh {
		goto c7
	}
	br = -2147483646
	U = fj
	Z = T
	bs = c0
az:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	aa = Fn8727(m, Z, bs, br)
	a = m.M
	if U == 0 {
		goto aA
	}
	fo = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fo {
		goto aA
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fp
	if fp != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	fq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fq {
		goto bf
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fr
	if fr != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bf:
	fs = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fs {
		goto bg
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ft
	if ft != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bg:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fu
	if aa == fu {
		ag = c7
		goto d
	}
	li = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[184])))
	lj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(lj)+76))
	if fw == 0 {
		goto c8
	}
	lk = m.T0[fw].(func(*base.Module, int32, int32, int32) int32)(m, d, fv, aa)
	a = m.M
	fx = lk
c9:
	if 0 <= fx {
		goto da
	}
	al = aa
	am = k
	an = 91
	ao = g
	ap = c
	aq = e
	ar = f
	as = h
	at = i
	goto i
cw:
	c4 = m.T0[cZ].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = c4
	if c4 != 0 {
		j = c4
		bB = E
		goto cy
	}
	e5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e5 == 0 {
		goto j
	}
	k0 = m.G18
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = Fn8756(m, e5, k1)
	a = m.M
	if k2 != 0 {
		goto db
	}
	b1 = k
	b2 = 77
	b3 = g
	b4 = h
	b5 = i
	goto k
aY:
	*(*int32)(unsafe.Add(a, uint32(c3))) = e4 + 1
	bq = c3
	goto aZ
cx:
	if e1 <= E {
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(C+16+E<<2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < e3 {
		bq = c2
		goto aZ
	}
	e4 = e3
	c3 = c2
	goto aY
db:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
c0:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto bh
	}
	k5 = m.G13
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = m.Env.PyErr_GivenExceptionMatches(m, fb, k6)
	a = m.M
	if k7 != 0 {
		goto dc
	}
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fc
	au = b
	av = k
	aw = 91
	ax = g
	ay = fc
	az = c
	aA = e
	aB = f
	aC = h
	aD = i
	goto e
bh:
	c6 = Fn8735(m, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c6
	if c6 != 0 {
		T = c6
		goto c2
	}
	au = b
	av = k
	aw = 91
	ax = g
	ay = 0
	az = c
	aA = e
	aB = f
	aC = h
	aD = i
	goto e
dc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bh
c3:
	lb = m.Env.PyObject_GetAttr(m, d, fd)
	a = m.M
	F = lb
	goto c4
d:
	jf = c
	jg = e
	jh = k
	ji = ag
	jj = g
	jk = f
	jl = h
	jm = i
	goto aT
c5:
	lf = m.Env.PyObject_GetAttr(m, F, ff)
	a = m.M
	aG = lf
	goto c6
c7:
	aH = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(T)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fk {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = fk + 1
dd:
	fl = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fl {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fl + 1
de:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aI
	c8 = 3
	c9 = b + 112
	fm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fm {
		br = c8
		U = aH
		Z = aI
		bs = c9
		goto az
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fn
	if fn != 0 {
		br = c8
		U = aH
		Z = aI
		bs = c9
		goto az
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	br = c8
	U = aH
	Z = aI
	bs = c9
	goto az
c8:
	ll = m.Env.PyObject_SetAttr(m, d, fv, aa)
	a = m.M
	fx = ll
	goto c9
da:
	fy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fy {
		goto bi
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fz
	if fz != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bi:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fA
	fB = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[176])))
	da = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[183])))
	ln = *(*int32)(unsafe.Add(a, uint32(da)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, lm, da, ln)
	a = m.M
	if aX == fA {
		goto df
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fC {
		D = aX
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fC + 1
	D = aX
bj:
	lr = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[179])))
	ls = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(ls)+72))
	if fG == 0 {
		goto dg
	}
	lt = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, d, fF)
	a = m.M
	G = lt
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = G
	fH = 92
	if G == 0 {
		goto bk
	}
	lv = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[185])))
	lw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if fJ == 0 {
		goto di
	}
	lx = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, G, fI)
	a = m.M
	bt = lx
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bt
	if bt == 0 {
		goto bk
	}
	fK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fK {
		goto bl
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fL
	if fL != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bl:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fM
	lz = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lA = m.G27
	if lz == lA {
		goto dk
	}
	bu = fM
	ab = D
	bv = -2147483646
	bw = c0
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bu
	ac = Fn8727(m, ab, bw, bv)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if bx == 0 {
		goto aC
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fR {
		goto aC
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fS
	if fS != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(b)+232))
	fT = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < fT {
		goto bm
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = fU
	if fU != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	fV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fV {
		goto bn
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fW
	if fW != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bn:
	if ac != 0 {
		goto dl
	}
	au = b
	av = k
	aw = fH
	ax = g
	ay = 0
	az = c
	aA = e
	aB = f
	aC = h
	aD = i
	goto e
bo:
	au = b
	av = k
	aw = 92
	ax = g
	ay = 0
	az = c
	aA = e
	aB = f
	aC = h
	aD = i
	goto e
df:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto dm
	}
	lo = m.G13
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = m.Env.PyErr_GivenExceptionMatches(m, fD, lp)
	a = m.M
	if lq == 0 {
		goto bo
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	fE = Fn8735(m, da)
	a = m.M
	if fE == 0 {
		goto bo
	}
	D = fE
	goto bj
dg:
	lu = m.Env.PyObject_GetAttr(m, d, fF)
	a = m.M
	G = lu
	goto dh
bk:
	dY = c
	dZ = e
	aP = b
	d0 = k
	d1 = fH
	d2 = g
	aQ = D
	d3 = f
	d4 = h
	d5 = i
	goto aR
di:
	ly = m.Env.PyObject_GetAttr(m, G, fI)
	a = m.M
	bt = ly
	goto dj
dk:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aJ
	aY = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fN {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fN + 1
dn:
	fO = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fO {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fO + 1
do:
	db = 3
	dc = b + 112
	fP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fP {
		bu = aJ
		ab = aY
		bv = db
		bw = dc
		goto aB
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fQ
	if fQ != 0 {
		bu = aJ
		ab = aY
		bv = db
		bw = dc
		goto aB
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	bu = aJ
	ab = aY
	bv = db
	bw = dc
	goto aB
dl:
	lB = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[185])))
	lC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(lC)+76))
	if fY == 0 {
		goto dp
	}
	lD = m.T0[fY].(func(*base.Module, int32, int32, int32) int32)(m, d, fX, ac)
	a = m.M
	fZ = lD
dq:
	if 0 <= fZ {
		goto dr
	}
	al = ac
	am = k
	an = 92
	ao = g
	ap = c
	aq = e
	ar = f
	as = h
	at = i
	goto i
dp:
	lE = m.Env.PyObject_SetAttr(m, d, fX, ac)
	a = m.M
	fZ = lE
	goto dq
dr:
	f0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < f0 {
		goto bp
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = f1
	if f1 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bp:
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[183])))
	H = Fn8726(m, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = H
	by = 93
	if H == 0 {
		ag = by
		goto d
	}
	lH = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[179])))
	lI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(lI)+72))
	if f3 == 0 {
		goto ds
	}
	lJ = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, d, f2)
	a = m.M
	I = lJ
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = I
	if I == 0 {
		ag = by
		goto d
	}
	lL = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[186])))
	lM = *(*int32)(unsafe.Add(a, uint32(I)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if f5 == 0 {
		goto du
	}
	lN = m.T0[f5].(func(*base.Module, int32, int32) int32)(m, I, f4)
	a = m.M
	ad = lN
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ad
	if ad == 0 {
		ag = by
		goto d
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f6 {
		goto bq
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f7
	if f7 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bq:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = f8
	lP = *(*int32)(unsafe.Add(a, uint32(H)+4))
	lQ = m.G27
	if lP == lQ {
		goto dw
	}
	bz = -2147483646
	ae = H
	a0 = f8
	bA = c0
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad
	af = Fn8727(m, ae, bA, bz)
	a = m.M
	Fn8712(m, a0)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gd {
		goto br
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ge
	if ge != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	gf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gf {
		goto bs
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gg
	if gg != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bs:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gh
	if af == gh {
		ag = by
		goto d
	}
	lR = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[186])))
	lS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(lS)+76))
	if gj == 0 {
		goto dx
	}
	lT = m.T0[gj].(func(*base.Module, int32, int32, int32) int32)(m, d, gi, af)
	a = m.M
	gk = lT
dy:
	if 0 <= gk {
		goto dz
	}
	al = af
	am = k
	an = 93
	ao = g
	ap = c
	aq = e
	ar = f
	as = h
	at = i
	goto i
ds:
	lK = m.Env.PyObject_GetAttr(m, d, f2)
	a = m.M
	I = lK
	goto dt
du:
	lO = m.Env.PyObject_GetAttr(m, I, f4)
	a = m.M
	ad = lO
	goto dv
dw:
	aK = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f9 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f9 + 1
dA:
	ga = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ga {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ga + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aK
	de = 3
	df = b + 112
	gb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gb {
		bz = de
		ae = aK
		a0 = aZ
		bA = df
		goto aD
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gc
	if gc != 0 {
		bz = de
		ae = aK
		a0 = aZ
		bA = df
		goto aD
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	bz = de
	ae = aK
	a0 = aZ
	bA = df
	goto aD
dx:
	lU = m.Env.PyObject_SetAttr(m, d, gi, af)
	a = m.M
	gk = lU
	goto dy
dz:
	gl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gl {
		goto bt
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gm
	if gm != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bt:
	gn = m.G5
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < gp {
		gr = gn
		goto dC
	}
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(gq))) = gp + 1
	gr = gq
dC:
	ba = c
	bb = e
	v = b
	bc = gr
	bd = k
	be = g
	bf = f
	bg = h
	bh = i
	goto b1
cB:
	gv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gv {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = gv + 1
dD:
	di = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < gw {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = gw + 1
dE:
	lX = m.Env.PyException_GetTraceback(m, ah)
	a = m.M
	aL = ah
	J = di
	K = lX
	goto cC
cF:
	gP = 0
	w = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if w == gP {
		O = bD
		P = gP
		goto f
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gQ {
		goto bu
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gR
	if gR != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bu:
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = gS
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(mg)+112))
	ai = m.T0[bF].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if ai != 0 {
		goto dF
	}
	dt = mf + 27185
	du = gS
	goto ax
dG:
	bE = *(*int32)(unsafe.Add(a, uint32(l)+16))
	gK = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gK {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = gK + 1
dH:
	dp = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dp
	gL = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < gL {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = gL + 1
dI:
	dq = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dq
	gM = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < gM {
		dr = bE
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = gM + 1
	dr = bE
	goto a2
V:
	O = do
	P = 0
	goto f
a1:
	if a1 < 4 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	l8 = m.G1
	l9 = m.G17
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = m.Env.PyErr_Format(m, ma, l8+122329, b+32)
	a = m.M
	O = bD
	P = 0
	goto f
cE:
	gH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gH == 3 {
		goto dG
	}
	a1 = gH
	goto a1
dJ:
	dn = 0
	if a1 < dn {
		do = dn
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a1
	gI = m.G1
	if a1 == 1 {
		goto dK
	}
	gJ = 27185
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gI + gJ
	mc = m.G17
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = m.Env.PyErr_Format(m, md, gI+52540, b+48)
	a = m.M
	do = dn
	goto V
dK:
	gJ = 122704
	goto dL
dF:
	gT = m.T0[bF].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gT
	mh = m.G1
	if gT == 0 {
		dt = mh + 122704
		du = 1
		goto ax
	}
	gU = m.T0[bF].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gU
	mi = m.G1
	if gU == 0 {
		dt = mi + 27185
		du = 2
		goto ax
	}
	mj = m.T0[bF].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	mk = Fn8842(m, mj)
	a = m.M
	if !(0 <= mk) {
		O = w
		P = ai
		goto f
	}
	gV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gV {
		x = ai
		goto W
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gW
	if gW != 0 {
		x = ai
		goto W
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	x = ai
	goto W
a5:
	mn = m.Env.PyList_Append(m, c, x)
	a = m.M
	if mn != -1 {
		goto a4
	}
	ds = 85
	goto ay
a7:
	mq = m.Env.PyList_Append(m, e, L)
	a = m.M
	if mq != -1 {
		goto a6
	}
	ds = 87
	goto ay
a8:
	mt = m.Env.PyList_Append(m, f, N)
	a = m.M
	if mt != -1 {
		k = j
		E = bB
		g = x
		h = N
		i = L
		goto T
	}
	goto cZ
cN:
	mC = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+84))
	if -1 < mD {
		goto m
	}
	if -1 < hy {
		goto m
	}
	mE = *(*int32)(unsafe.Add(a, uint32(aj)+84))
	if mE&1073741824 == 0 {
		goto m
	}
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if mF&64 == 0 {
		goto m
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aj)+172))
	if dv == 0 {
		goto dM
	}
	hz = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	if hz < 1 {
		aO = bM
		goto l
	}
	dw = dv + 16
	hA = hz
dN:
	mG = *(*int32)(unsafe.Add(a, uint32(dw)))
	if mG == V {
		goto ai
	}
	hB = hA + -1
	if hB == 0 {
		aO = bM
		goto l
	}
	dw = dw + 4
	hA = hB
	goto dN
m:
	mI = m.Env.PyErr_GivenExceptionMatches(m, aj, V)
	a = m.M
	dy = mI
	goto a9
dM:
	dx = aj
dO:
	if dx == 0 {
		goto dP
	}
	hC = *(*int32)(unsafe.Add(a, uint32(dx)+128))
	if hC != V {
		dx = hC
		goto dO
	}
	goto ai
dP:
	mH = m.G15
	dy = base.B2i32(V == mH)
	goto a9
cP:
	mM = m.Env.PyObject_GetAttr(m, j, hF)
	a = m.M
	s = mM
	goto cQ
bv:
	if 1073741823 < dA {
		n = bP
		goto aj
	}
	hK = dA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hK
	if hK != 0 {
		n = bP
		goto aj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = bP
	goto aj
cR:
	mO = m.G24
	if dz != mO {
		goto dQ
	}
	mP = m.G24
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+44))
	mR = m.T0[mQ].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	bO = mR
bw:
	if bO != 0 {
		goto dR
	}
	hJ = 0
	o = hJ
	p = s
	q = hJ
	goto a
cS:
	hI = hH + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = hI
	dA = hI
	bP = s
	goto bv
dQ:
	mS = m.G25
	if dz == mS {
		mT = m.G25
		mU = *(*int32)(unsafe.Add(a, uint32(mT)+44))
		mV = m.T0[mU].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		bO = mV
		goto bw
	}
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[187])))
	mY = m.Env.PyObject_Format(m, s, mX)
	a = m.M
	bO = mY
	goto bw
dR:
	mZ = *(*int32)(unsafe.Add(a, uint32(s)))
	dA = mZ
	bP = bO
	goto bv
cT:
	m3 = m.Env.PyObject_GetAttr(m, j, hL)
	a = m.M
	Q = m3
	goto cU
cV:
	m4 = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[188])))
	m5 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(m5)+72))
	if hP == 0 {
		goto dS
	}
	m6 = m.T0[hP].(func(*base.Module, int32, int32) int32)(m, Q, hO)
	a = m.M
	t = m6
dT:
	if t != 0 {
		goto dU
	}
	o = 0
	p = Q
	q = n
	goto a
dS:
	m7 = m.Env.PyObject_GetAttr(m, Q, hO)
	a = m.M
	t = m7
	goto dT
dU:
	hQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hQ {
		goto bx
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hR
	if hR != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bx:
	dB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m8 = m.G26
	if dB != m8 {
		goto dV
	}
	hS = *(*int32)(unsafe.Add(a, uint32(t)))
	if hS <= 1073741823 {
		goto dW
	}
	u = t
aE:
	dD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	nl = m.G26
	if dD != nl {
		goto dX
	}
	hV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hV {
		y = r
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = hV + 1
	y = r
by:
	bT = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ny
	nz = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nz
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	hW = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = u
	nA = *(*int32)(unsafe.Add(a, uint32(n)+8))
	nB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	nC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hX = nA + nB + nC + 24
	hY = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dE = 25
	dF = 31
	dG = 2
	dH = 7
	hZ = *(*int32)(unsafe.Add(a, uint32(y)+16))
	h0 = hY<<(uint(dE)%32)>>(uint(dF)%32) + int32(uint32(hY)>>(uint(dG)%32))&dH | (hW<<(uint(dE)%32)>>(uint(dF)%32) + int32(uint32(hW)>>(uint(dG)%32))&dH) | (hZ<<(uint(dE)%32)>>(uint(dF)%32) + int32(uint32(hZ)>>(uint(dG)%32))&dH)
	h1 = 4
	if h0 < h1 {
		goto dY
	}
	dI = h1
dZ:
	nD = *(*int32)(unsafe.Add(a, uint32(bT+609056+dI<<2)))
	z = m.Env.PyUnicode_New(m, hX, nD)
	a = m.M
	if z == 0 {
		o = y
		p = u
		q = n
		goto a
	}
	bU = dI >> 1
	h2 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if h2&32 == 0 {
		goto d0
	}
	if h2&64 != 0 {
		goto d1
	}
	h3 = 28
d2:
	h4 = z + h3
d3:
	h5 = int32(base.Ui32(int32(2147483647)) >> (uint(bU) % 32))
	if h5 < hX {
		goto bz
	}
	h6 = 0
	aM = h6
	dJ = h6
d4:
	a2 = *(*int32)(unsafe.Add(a, uint32(b+112+dJ)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	if a3 == 0 {
		ib = aM
		goto d5
	}
	if h5-a3 < aM {
		goto bz
	}
	dK = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	if dK&32 == 0 {
		goto d6
	}
	if dK&64 != 0 {
		goto d7
	}
	h7 = 28
d8:
	h8 = a2 + h7
d9:
	if int32(uint32(dK)>>2)&7 != int32(1)<<(uint(bU)%32) {
		goto ea
	}
	h9 = a3 << (uint(bU) % 32)
	if h9 == 0 {
		goto bA
	}
	base.MemoryCopy(m, int32(int64(h4)+int64(aM<<(uint(bU)%32))), h8, h9)
bA:
	ib = a3 + aM
d5:
	ic = dJ + 4
	if ic != 24 {
		aM = ib
		dJ = ic
		goto d4
	}
	id = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < id {
		goto bB
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ie
	if ie != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bB:
	ig = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ig {
		goto bC
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ih
	if ih != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bC:
	ii = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ii {
		goto bD
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ij
	if ij != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bD:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ik
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = z
	nH = m.G10
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	a4 = Fn8727(m, nI, b+212, -2147483647)
	a = m.M
	il = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < il {
		goto bE
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = im
	if im != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bE:
	dL = 0
	if a4 == dL {
		o = ik
		p = dL
		q = dL
		goto a
	}
	a5 = 0
	Fn8767(m, a4, a5, a5, r)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < in {
		o = a5
		p = a5
		q = a5
		goto a
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = io
	ak = 0
	if io == ak {
		ir = a4
		is = ak
		it = ak
		iu = ak
		goto bF
	}
	o = ak
	p = ak
	q = ak
	goto a
bG:
	if 1073741823 < dC {
		u = bR
		goto aE
	}
	hU = dC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hU
	if hU != 0 {
		u = bR
		goto aE
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = bR
	goto aE
dV:
	m9 = m.G24
	if dB != m9 {
		goto eb
	}
	na = m.G24
	nb = *(*int32)(unsafe.Add(a, uint32(na)+44))
	nc = m.T0[nb].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	bQ = nc
bH:
	if bQ != 0 {
		goto ec
	}
	o = t
	p = 0
	q = n
	goto a
dW:
	hT = hS + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = hT
	dC = hT
	bR = t
	goto bG
eb:
	nd = m.G25
	if dB == nd {
		ne = m.G25
		nf = *(*int32)(unsafe.Add(a, uint32(ne)+44))
		ng = m.T0[nf].(func(*base.Module, int32) int32)(m, t)
		a = m.M
		bQ = ng
		goto bH
	}
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[187])))
	nj = m.Env.PyObject_Format(m, t, ni)
	a = m.M
	bQ = nj
	goto bH
ec:
	nk = *(*int32)(unsafe.Add(a, uint32(t)))
	dC = nk
	bR = bQ
	goto bG
dX:
	nm = m.G24
	if dD != nm {
		goto ed
	}
	nn = m.G24
	no = *(*int32)(unsafe.Add(a, uint32(nn)+44))
	np = m.T0[no].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	bS = np
bI:
	if bS != 0 {
		y = bS
		goto by
	}
	o = 0
	p = u
	q = n
	goto a
ed:
	nq = m.G25
	if dD == nq {
		nr = m.G25
		ns = *(*int32)(unsafe.Add(a, uint32(nr)+44))
		nt = m.T0[ns].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		bS = nt
		goto bI
	}
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[187])))
	nw = m.Env.PyObject_Format(m, r, nv)
	a = m.M
	bS = nw
	goto bI
dY:
	dI = h0
	goto dZ
d0:
	nE = *(*int32)(unsafe.Add(a, uint32(z)+28))
	h4 = nE
	goto d3
d1:
	h3 = 20
	goto d2
bF:
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
	o = is
	p = it
	q = iu
	goto a
bJ:
	ip = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ip {
		o = y
		p = u
		q = n
		goto a
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iq
	if iq != 0 {
		o = y
		p = u
		q = n
		goto a
	}
	ir = z
	is = y
	it = u
	iu = n
	goto bF
bz:
	nJ = m.G1
	nK = m.G34
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	m.Env.PyErr_SetString(m, nL, nJ+54868)
	a = m.M
	goto bJ
d6:
	nF = *(*int32)(unsafe.Add(a, uint32(a2)+28))
	h8 = nF
	goto d9
d7:
	h7 = 20
	goto d8
ea:
	ia = 0
	nG = m.Env.PyUnicode_CopyCharacters(m, z, aM, a2, ia, a3)
	a = m.M
	if nG < ia {
		goto bJ
	}
	goto bA
cX:
	dN = *(*int32)(unsafe.Add(a, uint32(R)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < iE {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = iE + 1
ee:
	a7 = *(*int32)(unsafe.Add(a, uint32(R)+20))
	if a7 != 0 {
		goto ef
	}
	dO = 0
bK:
	a8 = dO
	a9 = dN
	iH = R
	goto cY
ef:
	iF = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iF {
		dO = a7
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = iF + 1
	dO = a7
	goto bK
aw:
	b1 = j
	b2 = aO
	b3 = g
	b4 = h
	b5 = i
	goto k
}
