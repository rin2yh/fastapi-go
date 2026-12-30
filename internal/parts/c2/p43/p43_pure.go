//go:build !arm64 && !amd64

package p43

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p42"
	"unsafe"
)

func Fn868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn702(m, jI+39523, at, jI+1578)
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
	j0 = m.G11
	j1 = m.G12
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
	j6 = m.G32
	if dk == j6 {
		goto bL
	}
	j7 = m.G37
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
	mX = Fn788(m)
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
	jw = 21106
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = jv + jw
	mY = m.G26
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	m0 = m.Env.PyErr_Format(m, mZ, jv+41674, b+32)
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
	j5 = Fn855(m, q)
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
	ka = m.G26
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_Format(m, kb, j9+104471, b)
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
	ds = 21106
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dr + ds
	kd = m.G26
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, dr+41674, b+16)
	a = m.M
	dc = cs
	goto y
bX:
	ds = 104795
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
	ki = Fn786(m, kh)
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
	kp = m.G12
	if V == kp {
		goto aG
	}
	kq = m.G11
	if V == kq {
		goto aG
	}
	kr = m.G5
	if V != kr {
		goto b3
	}
aG:
	ks = m.G12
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
	mN = m.G22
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
	ba = Fn701(m, aI, b5, b6, iS)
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
	kE = m.G12
	if W == kE {
		goto aN
	}
	kF = m.G11
	if W == kF {
		goto aN
	}
	kG = m.G5
	if W != kG {
		goto cj
	}
aN:
	kH = m.G12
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
	kv = m.G17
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
	cz = Fn709(m, cx)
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
	mx = m.G37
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
	kV = m.G22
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
	bF = Fn701(m, bk, eI, eH, eJ)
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
	k2 = m.G22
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
	v = Fn701(m, bm, e1, e0, e2)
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
	lb = m.G22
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
	w = Fn701(m, bn, fo, fn, cG)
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
	ll = m.G22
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
	Y = Fn701(m, bp, fJ, fK, fL)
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
	ls = m.G22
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
	z = Fn701(m, bq, f7, f6, cO)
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
	lC = m.G22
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
	bt = Fn701(m, bs, gt, gs, gu)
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
	Fn702(m, hz+39523, 470, hz+1578)
	a = m.M
	Fn810(m, bM, b+52, b+60, b+56)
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
	mf = m.G12
	if J == mf {
		goto bf
	}
	mg = m.G11
	if J == mg {
		goto bf
	}
	mh = m.G5
	if J != mh {
		goto dp
	}
bf:
	mi = m.G12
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
	Fn725(m, mk, a4, a5, a6)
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
	kM = m.G37
	if es == kM {
		goto du
	}
	kN = m.G32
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
	kR = m.G17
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
	cD = Fn709(m, cC)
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
	kY = m.G17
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
	cF = Fn709(m, cE)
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
	lh = m.G17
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
	cL = Fn709(m, cK)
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
	lV = m.Env.Py_EnterRecursiveCall(m, lU+8445)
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
	lY = m.G18
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	m.Env.PyErr_SetString(m, lZ, lX+40250)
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
	Fn702(m, gP+39523, 471, gP+1578)
	a = m.M
	Fn810(m, bQ, b+56, b+60, b+52)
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
	lO = m.G12
	if H == lO {
		goto bx
	}
	lP = m.G11
	if H == lP {
		goto bx
	}
	lQ = m.G5
	if H != lQ {
		goto dR
	}
bx:
	lR = m.G12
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
	Fn725(m, lT, aZ, a0, a1)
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
	ly = m.G17
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_GivenExceptionMatches(m, gm, lz)
	a = m.M
	if lA != 0 {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	goto h
bz:
	cU = Fn709(m, cT)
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
	lJ = m.Env.Py_EnterRecursiveCall(m, lI+8445)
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
	lM = m.G18
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	m.Env.PyErr_SetString(m, lN, lL+40250)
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
	ma = m.Env.Py_EnterRecursiveCall(m, l9+8445)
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
	md = m.G18
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	m.Env.PyErr_SetString(m, me, mc+40250)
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
	mr = m.Env.Py_EnterRecursiveCall(m, mq+8445)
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
	mu = m.G18
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	m.Env.PyErr_SetString(m, mv, mt+40250)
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
	mz = m.G27
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	mB = Fn724(m, iq, mA)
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
	jw = 104795
	goto bQ
}
func Fn1250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bA + 80589
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bA + 104795
	jY = m.G13
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	j0 = m.Env.PyErr_Format(m, jZ, bA+104387, b+112)
	a = m.M
l:
	jR = m.G1
	Fn1211(m, jR+80535, 430, jR+2800)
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
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jO + 80589
	n5 = m.G13
	n6 = *(*int32)(unsafe.Add(a, uint32(n5)))
	n7 = m.Env.PyErr_Format(m, n6, jO+104751, b+176)
	a = m.M
	goto h
ai:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cv + 80589
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cv + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cv + 104795
	n2 = m.G13
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	n4 = m.Env.PyErr_Format(m, n3, cv+104387, b+144)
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
	Fn1211(m, jr+80535, E, jr+2800)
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
	ec = Fn1251(m, cC, b+192, cz, b+220)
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
	jX = Fn1252(m, l3, b+192, b+188, l2, by)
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
	j3 = m.G17
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = m.Env.PyErr_GivenExceptionMatches(m, er, j4)
	a = m.M
	if j5 == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bN:
	es = Fn1213(m, cI)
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
	aA = Fn1205(m, j7, b+192, 1, cJ, cJ)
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
	kS = m.G22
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
	h = Fn1208(m, aY, fC, fD)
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
	Z = Fn1206(m, aA, j9)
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
	kg = m.G25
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
	kt = *(*int32)(unsafe.Add(a, uint32(cP+165376+cQ<<2)))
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
	kd = m.G17
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_GivenExceptionMatches(m, eG, ke)
	a = m.M
	if kf == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ci:
	eH = Fn1213(m, cM)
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
	kl = m.G23
	if cN == kl {
		km = m.G23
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
	kF = m.G22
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
	kC = m.G36
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	m.Env.PyErr_SetString(m, kD, kB+43593)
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
	kK = m.G17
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
	c0 = Fn1213(m, cY)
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
	k2 = m.G22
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
	fS = Fn1208(m, a1, fQ, fR)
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
	k3 = m.G32
	if fY == k3 {
		goto cE
	}
	k4 = m.G37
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
	nJ = m.G25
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
	nY = m.G22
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
	kW = m.G17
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
	fL = Fn1213(m, c3)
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
	k7 = m.G26
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, k6+104471, b+64)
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
	f7 = 21106
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f6 + f7
	la = m.G26
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_Format(m, lb, f6+41674, b+80)
	a = m.M
	br = h
	bs = c7
	bt = j
	bu = f5
	goto i
c1:
	f7 = 104795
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
	lg = Fn1254(m)
	a = m.M
	if lg != 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gd
	gg = m.G1
	if a3 != 0 {
		goto c6
	}
	gh = 21106
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gg + gh
	lh = m.G26
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_Format(m, li, gg+41674, b+96)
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
	lf = Fn1253(m, le)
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
	gh = 104795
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
	lC = m.G22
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
	lr = m.G12
	if V == lr {
		goto aX
	}
	ls = m.G11
	if V == ls {
		goto aX
	}
	lt = m.G5
	if V != lt {
		goto di
	}
aX:
	lu = m.G12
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
	ln = m.G23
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
	lp = m.G25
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
	ly = m.G17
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
	dd = Fn1213(m, dc)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = gP + 14935
	lS = m.G4
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_Format(m, lT, gP+104551, b)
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
	lO = m.G17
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
	dg = Fn1213(m, df)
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
	lV = m.G10
	lW = m.G1
	if gQ == lV {
		goto dw
	}
	gR = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[37])))
	lX = m.G38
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
	m.Env.PyErr_SetString(m, l8, l6+38454)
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
	ml = m.G32
	if hp == ml {
		goto dC
	}
	mm = m.G37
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
	mz = m.G23
	if be != mz {
		goto dF
	}
	hS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mA = m.G23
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
	lY = m.G32
	if gX == lY {
		goto bf
	}
	lZ = m.G37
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
	mc = m.G32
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
	mh = Fn1254(m)
	a = m.M
	bS = mh
	goto Z
bi:
	*(*int32)(unsafe.Add(a, uint32(dr))) = hc + 1
	K = dr
	goto w
dT:
	me = m.G37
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
	mk = Fn1256(m, K, b+212, b+208)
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
	Fn1255(m, K)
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
	ih = 21106
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ig + ih
	no = m.G26
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	nq = m.Env.PyErr_Format(m, np, ig+41674, b+48)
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
	mw = Fn1254(m)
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
	mp = m.G26
	mq = *(*int32)(unsafe.Add(a, uint32(mp)))
	mr = m.Env.PyErr_Format(m, mq, mo+104471, b+16)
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
	hy = 21106
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hx + hy
	ms = m.G26
	mt = *(*int32)(unsafe.Add(a, uint32(ms)))
	mu = m.Env.PyErr_Format(m, mt, hx+41674, b+32)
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
	hy = 104795
	goto d8
d3:
	mx = m.T0[dD].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	my = Fn1253(m, mx)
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
	nj = m.G12
	if Y == nj {
		goto bm
	}
	nk = m.G11
	if Y == nk {
		goto bm
	}
	nl = m.G5
	if Y != nl {
		goto d9
	}
bm:
	nm = m.G12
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
	mD = m.G12
	if W == mD {
		goto bn
	}
	mE = m.G11
	if W == mE {
		goto bn
	}
	mF = m.G5
	if W != mF {
		goto ek
	}
bn:
	mG = m.G12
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
	mT = m.G25
	if be != mT {
		goto em
	}
	if d == c {
		goto b
	}
	mU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mV = m.G25
	if mU != mV {
		goto g
	}
	mW = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	bZ = base.B2i32(mW != 0)
	goto x
ec:
	mM = m.G23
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
	mO = m.G12
	if X == mO {
		goto bo
	}
	mP = m.G11
	if X == mP {
		goto bo
	}
	mQ = m.G5
	if X != mQ {
		goto eq
	}
bo:
	mR = m.G12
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
	mX = m.G39
	if be != mX {
		goto es
	}
	if d == c {
		goto b
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mY = m.G39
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
	m8 = m.G40
	if be != m8 {
		goto g
	}
	if d == c {
		goto b
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m9 = m.G40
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
	m3 = m.G40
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
	ne = m.G39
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
	ih = 104795
	goto d0
dH:
	ik = m.Env.PyErr_Occurred(m)
	a = m.M
	if ik == 0 {
		goto bp
	}
	nv = m.G17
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
	dQ = Fn1213(m, dP)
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
	nG = m.G17
	nH = *(*int32)(unsafe.Add(a, uint32(nG)))
	nI = m.Env.PyErr_GivenExceptionMatches(m, ix, nH)
	a = m.M
	if nI == 0 {
		goto aO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ew:
	iy = Fn1213(m, dS)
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
	nO = m.G23
	if dT == nO {
		nP = m.G23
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
func Fn2661(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, S, b, T, q, r, u, U, V, d, n, W, X, Y, o, v int32
	var c, Z, w, x, aa, y, ab, p, ac, ad, ae, z, A, af, ag, B int32
	var C, D, E, ah, s, ai, h, F, G, aj, ak, al, H, e, I, J int32
	var K, am, an, i, L, N, O, ao, f, g, j, k, P, Q, R, l int32
	var ap int64
	_, _ = Y, ae
	t = 0
	S = m.G0
	b = S - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	T = m.G1
	ap = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	if l3 == t {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto k
	default:
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 49665
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104795
	ac = m.G13
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, p+104387, b)
	a = m.M
a:
	R = m.G1
	Fn2460(m, R+49629, 171, R+2690)
	a = m.M
	l = 0
b:
	m.G0 = b + 80
	return l
d:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		l = j
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		l = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = j
	goto b
m:
	af = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = m.G8
	if af == ag {
		goto n
	}
	B = m.G11
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < C {
		f = B
		g = c
		goto c
	}
	D = m.G11
	*(*int32)(unsafe.Add(a, uint32(D))) = C + 1
	f = D
	g = c
c:
	if g == 0 {
		l = f
		goto b
	}
	j = f
	k = g
	goto d
o:
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	Z = m.G5
	if c != Z {
		goto m
	}
	w = m.G12
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	aa = m.G5
	if 1073741823 < x {
		j = w
		k = aa
		goto d
	}
	y = m.G12
	*(*int32)(unsafe.Add(a, uint32(y))) = x + 1
	ab = m.G5
	j = y
	k = ab
	goto d
f:
	if l2 != 1 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	c = o
	goto e
g:
	U = m.G1
	V = Fn2662(m, l3, l1+l2<<2, b+64, b+76, l2, q, U+49665)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V < 0 {
		goto o
	}
	if l2 != 0 {
		c = d
		goto e
	}
	if d != 0 {
		c = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 49665
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104795
	W = m.G13
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, n+104387, b+32)
	a = m.M
	goto a
k:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < u {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = u + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto g
n:
	E = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[39])))
	s = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[40])))
	ai = *(*int32)(unsafe.Add(a, uint32(s)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, ah, s, ai)
	a = m.M
	if h == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		e = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = F + 1
	e = h
h:
	I = m.Env.PySequence_Contains(m, e, c)
	a = m.M
	if I < 0 {
		N = e
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	am = m.G11
	an = m.G12
	if I == 1 {
		goto s
	}
	i = am
t:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		f = i
		g = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = L + 1
	f = i
	g = c
	goto c
i:
	Fn2410(m, N)
	a = m.M
	O = m.G1
	Fn2460(m, O+49629, 172, O+2690)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = 0
	g = ao
	goto c
r:
	G = m.Env.PyErr_Occurred(m)
	a = m.M
	if G == 0 {
		goto u
	}
	aj = m.G17
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_GivenExceptionMatches(m, G, ak)
	a = m.M
	if al == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
u:
	H = Fn2463(m, s)
	a = m.M
	if H != 0 {
		e = H
		goto h
	}
v:
	N = 0
	goto i
s:
	i = an
	goto t
}
func Fn3490(m *base.Module, l0 int32) int32 {
	a := m.M
	var j2, b, j3, d2, j4, j5, j6, d3, d4, b9, cH, d5, d6, d7, d8, d9 int32
	var ea, cI, j7, j8, j9, ka, cJ, eb, cK, ec, kb, ed, cL, kc, ee, kd int32
	var ef, eg, eh, ei, ej, ek, el, cM, q, bC, em, en, cN, ke, kf, aX int32
	var ca, al, kg, kh, eo, ep, ki, eq, er, cO, bD, kj, kk, cP, cb, cQ int32
	var cR, cc, cd, cS, ce, cT, cU, kl, km, es, et, cf, kn, cg, eu, ev int32
	var ko, ew, ex, kp, v, ey, kq, ez, kr, eA, ks, eB, kt, eC, ku, eD int32
	var kv, eE, kw, eF, kx, eG, ky, eH, kz, eI, eJ, eK, cV, kA, kB, kC int32
	var eL, kD, kE, eM, bE, eN, eO, eP, eQ, kF, kG, eR, kH, kI, cW, kJ int32
	var eS, kK, kL, kM, cX, kN, kO, kP, kQ, cY, kR, kS, eT, kT, kU, kV int32
	var kW, kX, kY, am, kZ, k0, k1, ch, aY, eU, eV, k2, k3, k4, eW, eX int32
	var ci, k5, k6, cj, eY, k7, l, ck, eZ, e0, e1, ac, e2, aZ, e3, k8 int32
	var k9, la, e4, e5, a0, e6, lb, lc, ld, e7, e8, a1, e9, le, lf, lg int32
	var fa, fb, a2, fc, lh, li, lj, fd, fe, ff, fg, fh, lk, cZ, ll, an int32
	var fi, lm, fj, a3, fk, ln, lo, lp, fl, fm, fn, fo, fp, lq, c0, lr int32
	var ao, fq, ls, fr, a4, fs, lt, lu, lv, ft, fu, fv, fw, bF, lw, lx int32
	var ly, lz, c1, lA, n, cl, fx, fy, fz, ad, fA, a5, fB, lB, lC, lD int32
	var fC, fD, a6, fE, lE, lF, lG, fF, fG, a7, fH, lH, lI, lJ, fI, fJ int32
	var a8, fK, lK, lL, lM, fL, fM, fN, fO, cm, lN, lO, lP, c2, lQ, r int32
	var c3, fP, fQ, a9, fR, ba, fS, lR, lS, lT, fT, fU, bb, fV, lU, lV int32
	var lW, fW, fX, bc, fY, lX, lY, lZ, fZ, f0, f1, f2, c4, l1, l2, f3 int32
	var l3, ap, f4, l4, f5, bd, f6, l5, l6, l7, f7, f8, f9, ga, c5, l8 int32
	var l9, ma, mb, mc, md, ae, cn, c6, me, mf, be, mg, bf, gb, gc, bg int32
	var gd, ge, gf, gg, gh, gi, mh, mi, mj, gj, gk, c7, mk, ml, mm, mn int32
	var mo, mp, bh, gl, c8, i, gm, gn, gp, j, gq, gr, c9, I, p, da int32
	var gs, mq, mr, o, gt, ms, mt, gu, gv, w, gw, gx, mu, mv, mw, gy int32
	var gz, mx, my, mz, mA, mB, mC, gA, mD, mE, gB, gC, gD, gE, mF, mG int32
	var aq, mH, gF, gG, mI, mJ, mK, gH, gI, gJ, gK, gL, gM, gN, gO, x int32
	var gP, db, gQ, mL, mM, mN, dc, gR, mO, mP, mQ, bG, mR, mS, mT, mU int32
	var af, mV, bH, dd, gS, mW, mX, mY, gT, gU, mZ, m0, ag, m1, m2, bi int32
	var m3, bj, gV, gW, bk, gX, gY, gZ, g0, de, g1, k, g2, g3, g4, g int32
	var bI, g5, g6, h, co, df, g7, m4, m5, e, g8, m6, m7, g9, ha, J int32
	var hb, hc, m8, m9, na, dg, hd, nb, nc, nd, bJ, ne, nf, ng, nh, K int32
	var ni, bK, nj, nk, nl, he, nm, nn, hf, hg, hh, hi, hj, no, np, ar int32
	var ah, hk, hl, nq, nr, ns, bL, nt, nu, nv, nw, as, nx, bM, at, hm int32
	var hn, ho, hp, ny, nz, nA, hq, nB, nC, hr, hs, ht, hu, ai, hv, hw int32
	var nD, nE, nF, bN, nG, nH, nI, nJ, L, nK, bO, nL, nM, nN, hx, nO int32
	var nP, hy, hz, hA, hB, N, hC, hD, nQ, nR, nS, dh, hE, nT, nU, nV int32
	var bP, nW, nX, nY, nZ, O, n0, bQ, n1, n2, n3, hF, n4, n5, hG, hH int32
	var hI, hJ, P, hK, hL, n6, n7, n8, di, hM, n9, oa, ob, bR, oc, od int32
	var oe, of, Q, og, bS, oh, oi, oj, hN, ok, ol, hO, hP, hQ, hR, aj int32
	var hS, hT, om, on, oo, bT, op, oq, or, os, R, ot, bU, ou, ov, ow int32
	var hU, ox, oy, hV, hW, hX, hY, oz, oA, au, av, aw, dj, dk, dl, dm int32
	var dn, do, oB, hZ, h0, oC, oD, oE, h1, h2, h3, h4, h5, h6, h7, h8 int32
	var y, h9, ia, oF, oG, oH, ib, ic, oI, oJ, oK, dp, id, oL, oM, oN int32
	var bV, oO, oP, oQ, oR, S, oS, oT, dq, ie, bW, ig, ih, oU, oV, oW int32
	var ii, ij, ik, cp, oX, il, oY, oZ, f, bl, s, im, in, o0, o1, o2 int32
	var io, ip, o3, o4, o5, dr, iq, o6, o7, o8, bX, o9, pa, pb, pc, z int32
	var pd, pe, ds, ir, bY, pf, pg, ph, is, pi, pj, it, iu, iv, iw, dt int32
	var bZ, pk, pl, ax, ak, ix, iy, iz, pm, pn, po, b0, pp, pq, pr, ps int32
	var ay, pt, b1, az, iA, iB, iC, iD, pu, pv, pw, iE, px, py, iF, iG int32
	var iH, iI, du, b2, pz, pA, aA, T, iJ, iK, pB, pC, pD, dv, iL, pE int32
	var pF, pG, b3, pH, pI, pJ, pK, aB, pL, b4, aC, iM, iN, iO, iP, pM int32
	var pN, pO, iQ, pP, pQ, iR, iS, iT, iU, iV, pR, pS, iW, pT, aD, pU int32
	var iX, iY, pV, pW, pX, iZ, i0, i1, i2, bm, i3, i4, pY, pZ, p0, i5 int32
	var i6, dw, bn, bo, bp, bq, cq, dx, dy, br, bs, bt, bu, bv, bw, bx int32
	var i7, aE, aF, aG, dz, i8, dA, i9, ja, aH, aI, aJ, dB, dC, dD, dE int32
	var cr, aK, aL, aM, aN, aO, aP, dF, b5, b6, b7, b8, jb, jc, jd, je int32
	var jf, cs, jg, jh, ji, by, bz, bA, bB, ct, cu, cv, cw, cx, jj, t int32
	var u, A, B, C, D, dG, dH, dI, dJ, dK, jk, jl, jm, jn, jo, jp int32
	var jq, jr, js, jt, ju, jv, jw, jx, jy, E, F, G, dL, dM, dN, dO int32
	var jz, dP, dQ, dR, dS, dT, dU, dV, U, H, V, W, X, Y, Z, aa int32
	var ab, jA, jB, cy, cz, cA, cB, cC, cD, cE, cF, jC, jD, aQ, aR, aS int32
	var aT, aU, aV, aW, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP int32
	var jQ, dW, dX, jR, jS, p1, p2, p3, dY, dZ, jT, jU, jV, jW, c, d int32
	var p4, jX, p5, p6, d0, jY, cG, p7, jZ, j0, p8, p9, qa, qb, qc, qd int32
	var j1, d1 int32
	var qe int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kb, mH, mV, ni, nx, nK, n0, og, ot, oB, oS, pd, pt, pL, pU
	j2 = m.G0
	b = j2 - 256
	m.G0 = b
	j3 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[41])))
	if d2 == 0 {
		goto bj
	}
	if d2 != l0 {
		goto bk
	}
	d1 = 0
Q:
	m.G0 = b + 256
	return d1
bj:
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d3 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d3 + 1
bl:
	d4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[41]))) = l0
	b9 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[42]))) = b9
	cH = 0
	if b9 != 0 {
		goto bm
	}
	c = cH
	d = 1
a:
	p4 = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(p4)+uint32(_consts[41])))
	if jX == 0 {
		goto bn
	}
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[42])))
	if c^1|base.B2i32(p6 == 0) != 0 {
		cG = jX
		goto bo
	}
	d0 = m.G1
	Fn3507(m, d0+15445, d, d0+1196)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[41])))
	if jY == 0 {
		goto g
	}
	cG = jY
bo:
	p7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[41]))) = 0
	jZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jZ {
		goto g
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = j0
	if j0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
g:
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[41])))
	if qd != 0 {
		goto bp
	}
	j1 = -1
bq:
	d1 = j1
	goto Q
bk:
	j4 = m.G1
	j5 = m.G6
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	m.Env.PyErr_SetString(m, j6, j4+100750)
	a = m.M
	d1 = -1
	goto Q
bm:
	d5 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < d5 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = d5 + 1
br:
	d6 = m.G1
	d7 = m.Env.PyImport_AddModuleRef(m, d6+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[43]))) = d7
	if d7 == 0 {
		c = cH
		d = 1
		goto a
	}
	d8 = m.G1
	d9 = m.Env.PyImport_AddModuleRef(m, d8+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[44]))) = d9
	if d9 == 0 {
		c = cH
		d = 1
		goto a
	}
	ea = 0
	cI = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[41])))
	j8 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[43])))
	j9 = m.Env.PyObject_SetAttrString(m, j7, cI+79008, j8)
	a = m.M
	if !(ea <= j9) {
		c = ea
		d = 1
		goto a
	}
	ka = m.G7
	cJ = *(*int32)(unsafe.Add(a, uint32(ka)))
	if cJ&-65536 == 51314688 {
		goto bs
	}
	eb = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cJ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cJ)>>(uint(eb)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cK + 15450
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cK + 43003
	ec = b + 48
	kb = m.Env.PyOS_snprintf(m, ec, int32(200), cK+57353, b+eb)
	a = m.M
	ed = 1
	cL = 0
	kc = m.Env.PyErr_WarnEx(m, cL, ec, ed)
	a = m.M
	if kc < cL {
		c = cL
		d = ed
		goto a
	}
bs:
	ee = 0
	kd = m.G1
	ef = m.Env.PyTuple_New(m, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[45]))) = ef
	if ef == 0 {
		c = ee
		d = 1
		goto a
	}
	eg = 0
	eh = m.G1
	ei = m.Env.PyBytes_FromStringAndSize(m, eh+104795, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[46]))) = ei
	if ei == 0 {
		c = eg
		d = 1
		goto a
	}
	ej = 0
	ek = m.G1
	el = m.Env.PyUnicode_FromStringAndSize(m, ek+104795, ej)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[47]))) = el
	if el == 0 {
		c = ej
		d = 1
		goto a
	}
	cM = 0
	q = m.Env.PyBytes_FromStringAndSize(m, cM, int32(6784))
	a = m.M
	if q == cM {
		c = cM
		d = 1
		goto a
	}
	bC = q + 16
	em = 0
	en = em
	cN = em
bt:
	ke = m.G1
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(ke+293360+cN))))
	aX = en
	ca = kf | 65280
	al = cN + 1
bu:
	if ca&1 == 0 {
		goto bv
	}
	kg = m.G1
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(kg+293360+al))))
	*(*uint8)(unsafe.Add(a, uint32(bC+aX))) = uint8(kh)
	eo = 1
	cc = aX + eo
	cd = al + eo
bw:
	if 6784 <= uint32(cc) {
		goto bx
	}
	if ca&512 == 0 {
		en = cc
		cN = cd
		goto bt
	}
	aX = cc
	ca = int32(uint32(ca) >> 1)
	al = cd
	goto bu
bx:
	if cd != 3838 {
		goto by
	}
	cS = 0
	ce = cS
	cT = cS
	cU = cS
bz:
	kl = m.G1
	km = int32(*(*uint16)(unsafe.Add(a, uint32(kl+292848+ce))))
	es = km & 4095
	et = 0
	cf = m.Env.PyUnicode_DecodeUTF8(m, bC+cT, es, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cf
	if cf == et {
		cg = cf
		goto R
	}
	if uint32(cU) < 19 {
		cg = cf
		goto R
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cg = kn
R:
	if cg != 0 {
		goto bA
	}
	eu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eu {
		goto s
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ev
	if ev != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	c = 0
	d = 1
	goto a
bv:
	ep = al + 2
	ki = m.G1
	eq = ki + 293360 + al
	er = int32(*(*int8)(unsafe.Add(a, uint32(eq))))
	cO = er & 255
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(eq+1))))
	if er <= -1 {
		goto bB
	}
	cP = ep
	cb = bD
	cQ = cO
S:
	cR = cb + 3
	if cR == 0 {
		goto bC
	}
	base.MemoryCopy(m, bC+aX, bC+(aX-(cQ+cb))+-3, cR)
bC:
	cc = cR + aX
	cd = cP
	goto bw
bB:
	if !(base.I32_extend8_s(bD) < 0) {
		cP = ep
		cb = bD & 31
		cQ = bD<<2&384 + cO
		goto S
	}
	kj = m.G1
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(kj+293360+al+2))))
	cP = al + 3
	cb = kk
	cQ = bD<<7&16256 + cO
	goto S
T:
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = jV
	d = jW
	goto a
by:
	p1 = m.G1
	p2 = m.G6
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	m.Env.PyErr_SetString(m, p3, p1+56996)
	a = m.M
	dY = 0
	dZ = 1
	jT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jT {
		c = dY
		d = dZ
		goto a
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jU
	if jU != 0 {
		c = dY
		d = dZ
		goto a
	}
	jV = dY
	jW = dZ
	goto T
bD:
	kp = m.G1
	v = bC + ew
	ey = m.Env.PyBytes_FromStringAndSize(m, v, int32(59))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[48]))) = ey
	if ey == 0 {
		goto c
	}
	kq = m.G1
	ez = m.Env.PyBytes_FromStringAndSize(m, v+59, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[49]))) = ez
	if ez == 0 {
		goto c
	}
	kr = m.G1
	eA = m.Env.PyBytes_FromStringAndSize(m, v+66, int32(214))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[50]))) = eA
	if eA == 0 {
		goto c
	}
	ks = m.G1
	eB = m.Env.PyBytes_FromStringAndSize(m, v+280, int32(49))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[51]))) = eB
	if eB == 0 {
		goto c
	}
	kt = m.G1
	eC = m.Env.PyBytes_FromStringAndSize(m, v+329, int32(133))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[52]))) = eC
	if eC == 0 {
		goto c
	}
	ku = m.G1
	eD = m.Env.PyBytes_FromStringAndSize(m, v+462, int32(56))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[53]))) = eD
	if eD == 0 {
		goto c
	}
	kv = m.G1
	eE = m.Env.PyBytes_FromStringAndSize(m, v+518, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[54]))) = eE
	if eE == 0 {
		goto c
	}
	kw = m.G1
	eF = m.Env.PyBytes_FromStringAndSize(m, v+534, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[55]))) = eF
	if eF == 0 {
		goto c
	}
	kx = m.G1
	eG = m.Env.PyBytes_FromStringAndSize(m, v+550, int32(18))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[56]))) = eG
	if eG == 0 {
		goto c
	}
	ky = m.G1
	eH = m.Env.PyBytes_FromStringAndSize(m, v+568, int32(18))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[57]))) = eH
	if eH == 0 {
		goto c
	}
	kz = m.G1
	eI = m.Env.PyBytes_FromStringAndSize(m, v+586, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[58]))) = eI
	if eI == 0 {
		goto c
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eJ {
		goto U
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eK
	if eK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	cV = 172
bE:
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA+819460+cV)))
	kC = m.Env.PyObject_Hash(m, kB)
	a = m.M
	if kC == -1 {
		goto s
	}
	eL = cV + 4
	if eL != 724 {
		cV = eL
		goto bE
	}
	kD = m.Env.PyErr_Occurred(m)
	a = m.M
	if kD != 0 {
		goto d
	}
	kE = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = kE
	eM = 1
	bE = m.Env.PyTuple_Pack(m, eM, b)
	a = m.M
	if bE == 0 {
		goto bF
	}
	eN = m.G1
	eO = Fn3491(m, 0, eN+692192, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[59]))) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eP {
		eR = eO
		goto bG
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = eQ
	if eQ != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bH:
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[59])))
	eR = kG
bG:
	if eR != 0 {
		goto V
	}
bF:
	kH = m.Env.PyErr_Occurred(m)
	a = m.M
	if kH == 0 {
		goto V
	}
	c = 1
	d = eM
	goto a
bA:
	ko = m.G1
	*(*int32)(unsafe.Add(a, uint32(ko+819460+ce+172))) = cg
	ew = cT + es
	ex = cU + 1
	if ex != 127 {
		ce = ce + 4
		cT = ew
		cU = ex
		goto bz
	}
	goto bD
c:
	dW = 0
	dX = 1
	jR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jR {
		c = dW
		d = dX
		goto a
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jS
	if jS == 0 {
		jV = dW
		jW = dX
		goto T
	}
	c = dW
	d = dX
	goto a
d:
	jQ = 1
	c = jQ
	d = jQ
	goto a
V:
	kI = m.Env.PyErr_Occurred(m)
	a = m.M
	if kI != 0 {
		goto d
	}
	cW = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[59])))
	eS = Fn3491(m, kJ, cW+692280, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[60]))) = eS
	if eS != 0 {
		goto bI
	}
	kK = m.Env.PyErr_Occurred(m)
	a = m.M
	if kK != 0 {
		goto d
	}
bI:
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[61])))
	if kM == 0 {
		goto bJ
	}
	cX = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[41])))
	kO = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[62])))
	kP = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[63])))
	kQ = m.Env.PyObject_SetAttr(m, kN, kO, kP)
	a = m.M
	if kQ < 0 {
		goto d
	}
bJ:
	cY = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cY == 0 {
		goto d
	}
	kR = m.G1
	kS = m.Env.PyDict_GetItemString(m, cY, kR+15450)
	a = m.M
	if kS != 0 {
		goto bK
	}
	eT = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[41])))
	kU = m.Env.PyDict_SetItemString(m, cY, eT+15450, kT)
	a = m.M
	if kU < 0 {
		goto d
	}
bK:
	kV = Fn3492(m)
	a = m.M
	if kV < 0 {
		goto d
	}
	kW = Fn3493(m)
	a = m.M
	if kW < 0 {
		goto d
	}
	kX = Fn3494(m)
	a = m.M
	if kX < 0 {
		goto d
	}
	kY = Fn3495(m)
	a = m.M
	if kY < 0 {
		goto d
	}
	am = 1
	kZ = Fn3496(m)
	a = m.M
	if !(0 <= kZ) {
		c = am
		d = 1
		goto a
	}
	k0 = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[64])))
	ch = 0
	aY = Fn3497(m, k1, ch, ch, ch, ch)
	a = m.M
	if aY == 0 {
		c = am
		d = 3
		goto a
	}
	eU = 0
	eV = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[42])))
	k3 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[64])))
	k4 = m.Env.PyDict_SetItem(m, k2, k3, aY)
	a = m.M
	if eU <= k4 {
		goto bL
	}
	E = 3
	F = aY
	G = eU
f:
	dL = E
	dM = F
	dN = G
	dO = 0
W:
	jz = 0
	dP = dL
	dQ = dM
	dR = dN
	dS = dO
	dT = jz
	dU = jz
X:
	dV = 0
	U = dP
	H = dQ
	V = dV
	W = dR
	X = dV
	Y = dV
	Z = dS
	aa = dT
	ab = dU
h:
	jA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jA {
		goto Y
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jB
	if jB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Y:
	if Y == 0 {
		aQ = U
		aR = V
		aS = W
		aT = X
		aU = Z
		aV = aa
		aW = ab
		goto t
	}
	cy = U
	cz = V
	cA = W
	cB = X
	cC = Y
	cD = Z
	cE = aa
	cF = ab
bM:
	jC = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jC {
		aQ = cy
		aR = cz
		aS = cA
		aT = cB
		aU = cD
		aV = cE
		aW = cF
		goto t
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jD
	if jD != 0 {
		aQ = cy
		aR = cz
		aS = cA
		aT = cB
		aU = cD
		aV = cE
		aW = cF
		goto t
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	aQ = cy
	aR = cz
	aS = cA
	aT = cB
	aU = cD
	aV = cE
	aW = cF
t:
	if aT == 0 {
		goto u
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jE {
		goto u
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jF
	if jF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
u:
	if aR == 0 {
		goto v
	}
	jG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jG {
		goto v
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jH
	if jH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
v:
	if aW == 0 {
		goto w
	}
	jI = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jI {
		goto w
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jJ
	if jJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
w:
	if aV == 0 {
		goto x
	}
	jK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jK {
		goto x
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jL
	if jL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
x:
	if aU == 0 {
		goto y
	}
	jM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jM {
		goto y
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = jN
	if jN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
y:
	if aS == 0 {
		c = am
		d = aQ
		goto a
	}
	jO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jO {
		c = am
		d = aQ
		goto a
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jP
	if jP != 0 {
		c = am
		d = aQ
		goto a
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	c = am
	d = aQ
	goto a
bL:
	eW = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eW {
		goto Z
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eX
	if eX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
Z:
	ci = m.G1
	qe = *(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = qe
	k5 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k6
	cj = 0
	eY = 4
	k7 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[68])))
	l = Fn3497(m, k7, b+48, eY, cj, cj)
	a = m.M
	if l == cj {
		c = am
		d = eY
		goto a
	}
	ck = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[67])))
	e0 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[66])))
	e1 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[69])))
	ac = 4
	e2 = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[65])))
	aZ = Fn3498(m, l, e2)
	a = m.M
	if aZ == 0 {
		E = ac
		F = l
		G = cj
		goto f
	}
	e3 = 0
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[42])))
	la = m.Env.PyDict_SetItem(m, k9, e2, aZ)
	a = m.M
	if la < e3 {
		A = ac
		B = l
		C = e3
		D = aZ
		goto e
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e4 {
		goto aa
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = e5
	if e5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aa:
	a0 = Fn3498(m, l, e1)
	a = m.M
	if a0 == 0 {
		t = ac
		u = l
		goto b
	}
	e6 = 0
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[42])))
	ld = m.Env.PyDict_SetItem(m, lc, e1, a0)
	a = m.M
	if ld < e6 {
		A = ac
		B = l
		C = e6
		D = a0
		goto e
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < e7 {
		goto ab
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = e8
	if e8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ab:
	a1 = Fn3498(m, l, e0)
	a = m.M
	if a1 == 0 {
		t = ac
		u = l
		goto b
	}
	e9 = 0
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[42])))
	lg = m.Env.PyDict_SetItem(m, lf, e0, a1)
	a = m.M
	if lg < e9 {
		A = ac
		B = l
		C = e9
		D = a1
		goto e
	}
	fa = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fa {
		goto ac
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fb
	if fb != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ac:
	a2 = Fn3498(m, l, eZ)
	a = m.M
	if a2 == 0 {
		t = ac
		u = l
		goto b
	}
	fc = 0
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[42])))
	lj = m.Env.PyDict_SetItem(m, li, eZ, a2)
	a = m.M
	if lj < fc {
		bn = ac
		bo = l
		bp = a2
		bq = fc
		goto l
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fd {
		goto ad
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fe
	if fe != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ad:
	ff = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ff {
		goto ae
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fg
	if fg != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ae:
	fh = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lk
	cZ = 0
	ll = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[71])))
	an = Fn3497(m, ll, b+48, 1, cZ, cZ)
	a = m.M
	if an != 0 {
		goto bN
	}
	c = 1
	d = 5
	goto a
af:
	U = jr
	H = js
	V = jt
	W = ju
	X = 0
	Y = jv
	Z = jw
	aa = jx
	ab = jy
	goto h
ag:
	jq = 0
	jr = jk
	js = jl
	jt = jq
	ju = jm
	jv = jn
	jw = jo
	jx = jp
	jy = jq
	goto af
z:
	jk = dG
	jl = dH
	jm = dI
	jn = dJ
	jo = dK
	jp = 0
	goto ag
e:
	dG = A
	dH = B
	dI = C
	dJ = D
	dK = 0
	goto z
b:
	E = t
	F = u
	G = 0
	goto f
q:
	jj = 0
	jk = cu
	jl = cv
	jm = jj
	jn = cw
	jo = jj
	jp = cx
	goto ag
m:
	ct = 0
	cy = by
	cz = bz
	cA = ct
	cB = bA
	cC = bB
	cD = ct
	cE = ct
	cF = ct
	goto bM
ah:
	by = jg
	bz = jh
	bA = 0
	bB = ji
	goto m
ai:
	cs = 0
	U = jb
	H = jc
	V = cs
	W = jd
	X = je
	Y = cs
	Z = jf
	aa = cs
	ab = cs
	goto h
p:
	jb = b5
	jc = b6
	jd = 0
	je = b7
	jf = b8
	goto ai
i:
	dF = 0
	U = aK
	H = aL
	V = aM
	W = dF
	X = aN
	Y = aO
	Z = aP
	aa = dF
	ab = dF
	goto h
A:
	cr = 0
	jr = dB
	js = dC
	jt = dD
	ju = cr
	jv = dE
	jw = cr
	jx = cr
	jy = cr
	goto af
j:
	dL = aH
	dM = aI
	dN = 0
	dO = aJ
	goto W
aj:
	jg = 68
	jh = i9
	ji = ja
	goto ah
B:
	aK = 88
	aL = h
	aM = J
	aN = e
	aO = g
	aP = dA
	goto i
ak:
	i8 = 0
	U = 91
	H = h
	V = i8
	W = i8
	X = e
	Y = g
	Z = ah
	aa = ar
	ab = hk
	goto h
k:
	dz = 0
	U = aE
	H = h
	V = dz
	W = dz
	X = e
	Y = g
	Z = aF
	aa = dz
	ab = aG
	goto h
al:
	aE = 100
	aF = hv
	aG = ai
	goto k
n:
	i7 = 0
	U = br
	H = bs
	V = i7
	W = bt
	X = bu
	Y = bv
	Z = bw
	aa = bx
	ab = i7
	goto h
C:
	br = 103
	bs = h
	bt = 0
	bu = e
	bv = g
	bw = dy
	bx = N
	goto n
D:
	aE = 106
	aF = dx
	aG = P
	goto k
am:
	br = 109
	bs = h
	bt = 0
	bu = e
	bv = g
	bw = hS
	bx = aj
	goto n
r:
	by = 113
	bz = 0
	bA = cq
	bB = y
	goto m
l:
	dG = bn
	dH = bo
	dI = 0
	dJ = bp
	dK = bq
	goto z
bN:
	fi = 5
	lm = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[70])))
	a3 = Fn3498(m, an, fj)
	a = m.M
	if a3 == 0 {
		E = fi
		F = an
		G = cZ
		goto f
	}
	fk = 0
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[42])))
	lp = m.Env.PyDict_SetItem(m, lo, fj, a3)
	a = m.M
	if lp < fk {
		bn = fi
		bo = an
		bp = a3
		bq = fk
		goto l
	}
	fl = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fl {
		goto an
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fm
	if fm != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
an:
	fn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fn {
		goto ao
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fo
	if fo != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ao:
	fp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lq
	c0 = 0
	lr = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[73])))
	ao = Fn3497(m, lr, b+48, 1, c0, c0)
	a = m.M
	if ao == 0 {
		c = 1
		d = 6
		goto a
	}
	fq = 6
	ls = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[72])))
	a4 = Fn3498(m, ao, fr)
	a = m.M
	if a4 == 0 {
		E = fq
		F = ao
		G = c0
		goto f
	}
	fs = 0
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[42])))
	lv = m.Env.PyDict_SetItem(m, lu, fr, a4)
	a = m.M
	if lv < fs {
		cu = fq
		cv = ao
		cw = a4
		cx = fs
		goto q
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ft {
		goto ap
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fu
	if fu != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ap:
	fv = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fv {
		goto aq
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fw
	if fw != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aq:
	bF = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ly
	lz = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lz
	c1 = 0
	lA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[78])))
	n = Fn3497(m, lA, b+48, 4, c1, c1)
	a = m.M
	if n == 0 {
		c = 1
		d = 7
		goto a
	}
	cl = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[77])))
	fy = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[76])))
	fz = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[75])))
	ad = 7
	fA = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[74])))
	a5 = Fn3498(m, n, fA)
	a = m.M
	if a5 == 0 {
		E = ad
		F = n
		G = c1
		goto f
	}
	fB = 0
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[42])))
	lD = m.Env.PyDict_SetItem(m, lC, fA, a5)
	a = m.M
	if lD < fB {
		A = ad
		B = n
		C = fB
		D = a5
		goto e
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fC {
		goto ar
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fD
	if fD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ar:
	a6 = Fn3498(m, n, fz)
	a = m.M
	if a6 == 0 {
		t = ad
		u = n
		goto b
	}
	fE = 0
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[42])))
	lG = m.Env.PyDict_SetItem(m, lF, fz, a6)
	a = m.M
	if lG < fE {
		A = ad
		B = n
		C = fE
		D = a6
		goto e
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fF {
		goto as
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fG
	if fG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
as:
	a7 = Fn3498(m, n, fy)
	a = m.M
	if a7 == 0 {
		t = ad
		u = n
		goto b
	}
	fH = 0
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[42])))
	lJ = m.Env.PyDict_SetItem(m, lI, fy, a7)
	a = m.M
	if lJ < fH {
		A = ad
		B = n
		C = fH
		D = a7
		goto e
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fI {
		goto at
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fJ
	if fJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
at:
	a8 = Fn3498(m, n, fx)
	a = m.M
	if a8 == 0 {
		t = ad
		u = n
		goto b
	}
	fK = 0
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[42])))
	lM = m.Env.PyDict_SetItem(m, lL, fx, a8)
	a = m.M
	if lM < fK {
		cu = ad
		cv = n
		cw = a8
		cx = fK
		goto q
	}
	fL = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fL {
		goto au
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fM
	if fM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
au:
	fN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fN {
		goto av
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fO
	if fO != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
av:
	cm = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lP
	c2 = 0
	lQ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[82])))
	r = Fn3497(m, lQ, b+48, 3, c2, c2)
	a = m.M
	if r == 0 {
		c = 1
		d = 9
		goto a
	}
	c3 = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[81])))
	fQ = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[80])))
	a9 = 9
	fR = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[79])))
	ba = Fn3498(m, r, fR)
	a = m.M
	if ba == 0 {
		E = a9
		F = r
		G = c2
		goto f
	}
	fS = 0
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[42])))
	lT = m.Env.PyDict_SetItem(m, lS, fR, ba)
	a = m.M
	if lT < fS {
		A = a9
		B = r
		C = fS
		D = ba
		goto e
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fT {
		goto aw
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fU
	if fU != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aw:
	bb = Fn3498(m, r, fQ)
	a = m.M
	if bb == 0 {
		t = a9
		u = r
		goto b
	}
	fV = 0
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[42])))
	lW = m.Env.PyDict_SetItem(m, lV, fQ, bb)
	a = m.M
	if lW < fV {
		A = a9
		B = r
		C = fV
		D = bb
		goto e
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fW {
		goto ax
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fX
	if fX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ax:
	bc = Fn3498(m, r, fP)
	a = m.M
	if bc == 0 {
		t = a9
		u = r
		goto b
	}
	fY = 0
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[42])))
	lZ = m.Env.PyDict_SetItem(m, lY, fP, bc)
	a = m.M
	if lZ < fY {
		cu = a9
		cv = r
		cw = bc
		cx = fY
		goto q
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fZ {
		goto ay
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = f0
	if f0 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ay:
	f1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f1 {
		goto az
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f2
	if f2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
az:
	c4 = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	l2 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[84])))
	f3 = 1
	l3 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[85])))
	ap = Fn3497(m, l2, b+48, f3, l3, f3)
	a = m.M
	if ap == 0 {
		c = 1
		d = 11
		goto a
	}
	f4 = 11
	l4 = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[83])))
	bd = Fn3498(m, ap, f5)
	a = m.M
	if bd == 0 {
		t = f4
		u = ap
		goto b
	}
	f6 = 0
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[42])))
	l7 = m.Env.PyDict_SetItem(m, l6, f5, bd)
	a = m.M
	if l7 < f6 {
		cu = f4
		cv = ap
		cw = bd
		cx = f6
		goto q
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f7 {
		goto aA
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = f8
	if f8 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aA:
	f9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f9 {
		goto aB
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ga
	if ga != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aB:
	c5 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[42])))
	l9 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[86])))
	ma = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[87])))
	mb = m.Env.PyDict_SetItem(m, l8, l9, ma)
	a = m.M
	if !(0 <= mb) {
		c = 1
		d = 13
		goto a
	}
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[67])))
	ae = Fn3499(m, md)
	a = m.M
	if ae == 0 {
		c = 1
		d = 20
		goto a
	}
	cn = 0
	c6 = 20
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[74])))
	be = Fn3499(m, mf)
	a = m.M
	if be == cn {
		E = c6
		F = ae
		G = cn
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = be
	mg = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mg
	bf = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bf == 0 {
		A = c6
		B = ae
		C = cn
		D = be
		goto e
	}
	gb = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gb {
		goto aC
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gc
	if gc != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aC:
	bg = Fn3500(m, ae, bf)
	a = m.M
	if bg == 0 {
		jb = c6
		jc = ae
		jd = cn
		je = bf
		jf = 0
		goto ai
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gd {
		goto aD
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ge
	if ge != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aD:
	gf = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gf {
		goto aE
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gg
	if gg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aE:
	gh = 0
	gi = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[42])))
	mi = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[88])))
	mj = m.Env.PyDict_SetItem(m, mh, mi, bg)
	a = m.M
	if !(gh <= mj) {
		by = 20
		bz = 0
		bA = gh
		bB = bg
		goto m
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gj {
		goto aF
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gk
	if gk != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aF:
	c7 = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[42])))
	ml = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[89])))
	mm = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[90])))
	mn = m.Env.PyDict_SetItem(m, mk, ml, mm)
	a = m.M
	if !(0 <= mn) {
		c = 1
		d = 29
		goto a
	}
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[75])))
	bh = Fn3499(m, mp)
	a = m.M
	if bh == 0 {
		c = 1
		d = 32
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bh
	gl = 32
	c8 = 0
	i = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if i == c8 {
		jg = gl
		jh = c8
		ji = bh
		goto ah
	}
	gm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gm {
		goto aG
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gn
	if gn != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aG:
	gp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gp {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gp + 1
bO:
	j = Fn3501(m, i)
	a = m.M
	if j == 0 {
		by = gl
		bz = c8
		bA = i
		bB = i
		goto m
	}
	gq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gq {
		goto aH
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gr
	if gr != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aH:
	c9 = 0
	I = 32
	p = Fn3502(m, j)
	a = m.M
	if p == c9 {
		b5 = I
		b6 = j
		b7 = i
		b8 = c9
		goto p
	}
	da = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[91])))
	mq = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[92])))
	mr = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[93])))
	o = Fn3503(m, p, j, gs, gs, mq, mr)
	a = m.M
	if o != 0 {
		goto bP
	}
	dj = I
	dk = j
	dl = 0
	dm = i
	dn = p
	do = c9
aI:
	br = dj
	bs = dk
	bt = dl
	bu = dm
	bv = dn
	bw = do
	bx = 0
	goto n
bQ:
	oB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	hZ = 0
	h0 = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[42])))
	oD = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[94])))
	oE = m.Env.PyDict_SetItem(m, oC, oD, au)
	a = m.M
	if oE < hZ {
		aE = co
		aF = hZ
		aG = au
		goto k
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < h1 {
		goto aJ
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = h2
	if h2 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aJ:
	h3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h3 {
		goto aK
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h4
	if h4 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aK:
	h5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < h5 {
		goto aL
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = h6
	if h6 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aL:
	h7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h7 {
		goto aM
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h8
	if h8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aM:
	y = m.Env.PyDict_New(m)
	a = m.M
	if y != 0 {
		goto bR
	}
	c = 1
	d = 113
	goto a
bP:
	if j == i {
		goto bS
	}
	gt = 0
	ms = m.G1
	mt = m.Env.PyDict_SetItemString(m, o, ms+79956, i)
	a = m.M
	if mt < gt {
		aK = I
		aL = j
		aM = o
		aN = i
		aO = p
		aP = gt
		goto i
	}
bS:
	gu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gu {
		goto aN
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gv
	if gv != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aN:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		dB = I
		dC = j
		dD = o
		dE = p
		goto A
	}
	gw = 0
	gx = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[95])))
	mv = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[86])))
	mw = m.Env.PyDict_SetItem(m, w, mu, mv)
	a = m.M
	if mw < gw {
		aK = I
		aL = j
		aM = o
		aN = w
		aO = p
		aP = gw
		goto i
	}
	gy = 0
	gz = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[96])))
	my = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[88])))
	mz = m.Env.PyDict_SetItem(m, w, mx, my)
	a = m.M
	if mz < gy {
		aK = I
		aL = j
		aM = o
		aN = w
		aO = p
		aP = gy
		goto i
	}
	mA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	mB = m.G10
	mC = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[97])))
	if mA != mB {
		goto bT
	}
	mD = m.Env.PyDict_SetItem(m, o, gA, w)
	a = m.M
	gB = mD
bU:
	gC = 0
	if gB < gC {
		aK = I
		aL = j
		aM = o
		aN = w
		aO = p
		aP = gC
		goto i
	}
	gD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gD {
		goto aO
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gE
	if gE != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[91])))
	aq = Fn3504(m, p, mG, j, o)
	a = m.M
	if aq == 0 {
		dB = I
		dC = j
		dD = o
		dE = p
		goto A
	}
	mH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	gF = 0
	gG = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[42])))
	mJ = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[91])))
	mK = m.Env.PyDict_SetItem(m, mI, mJ, aq)
	a = m.M
	if mK < gF {
		aK = I
		aL = j
		aM = o
		aN = aq
		aO = p
		aP = gF
		goto i
	}
	gH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gH {
		goto aP
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gI
	if gI != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aP:
	gJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gJ {
		goto aQ
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gK
	if gK != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aQ:
	gL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gL {
		goto aR
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gM
	if gM != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aR:
	gN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gN {
		goto aS
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gO
	if gO != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aS:
	x = m.Env.PyDict_New(m)
	a = m.M
	if x != 0 {
		goto bV
	}
	c = 1
	d = 50
	goto a
bT:
	mE = m.Env.PyObject_SetItem(m, o, gA, w)
	a = m.M
	gB = mE
	goto bU
bV:
	gP = 0
	db = 50
	gQ = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[98])))
	mM = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[74])))
	mN = m.Env.PyDict_SetItem(m, x, mL, mM)
	a = m.M
	if mN < gP {
		aH = db
		aI = x
		aJ = gP
		goto j
	}
	dc = 0
	gR = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[99])))
	mP = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[87])))
	mQ = m.Env.PyDict_SetItem(m, x, mO, mP)
	a = m.M
	if mQ < dc {
		aH = db
		aI = x
		aJ = dc
		goto j
	}
	bG = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[100])))
	mS = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[92])))
	mT = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[42])))
	mU = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[101])))
	af = Fn3505(m, bG+692016, mR, mS, mT, mU)
	a = m.M
	if af == 0 {
		aH = db
		aI = x
		aJ = dc
		goto j
	}
	mV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = x
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bH + 1
	if bH == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bH
	if bH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	dd = 0
	gS = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[42])))
	mX = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[100])))
	mY = m.Env.PyDict_SetItem(m, mW, mX, af)
	a = m.M
	if !(dd <= mY) {
		by = 50
		bz = 0
		bA = dd
		bB = af
		goto m
	}
	gT = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gT {
		goto aT
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gU
	if gU != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aT:
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[67])))
	ag = Fn3499(m, m0)
	a = m.M
	if ag == 0 {
		c = 1
		d = 68
		goto a
	}
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[74])))
	bi = Fn3499(m, m2)
	a = m.M
	if bi == 0 {
		by = 68
		bz = 0
		bA = dd
		bB = ag
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	m3 = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m3
	bj = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bj == 0 {
		A = 68
		B = bi
		C = 0
		D = ag
		goto e
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gV {
		goto aU
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gW
	if gW != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aU:
	bk = Fn3500(m, ag, bj)
	a = m.M
	if bk == 0 {
		i9 = bj
		ja = ag
		goto aj
	}
	gX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gX {
		goto aV
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gY
	if gY != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aV:
	gZ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gZ {
		goto aW
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = g0
	if g0 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bk
	de = 0
	g1 = 68
	k = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if k == de {
		aH = g1
		aI = bk
		aJ = de
		goto j
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < g2 {
		goto aX
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = g3
	if g3 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aX:
	g4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g4 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = g4 + 1
bW:
	g = Fn3501(m, k)
	a = m.M
	if g == 0 {
		bI = 0
		U = g1
		H = k
		V = k
		W = bI
		X = bI
		Y = bI
		Z = de
		aa = bI
		ab = bI
		goto h
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g5 {
		goto aY
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = g6
	if g6 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aY:
	h = Fn3502(m, g)
	a = m.M
	if h == 0 {
		i9 = k
		ja = g
		goto aj
	}
	co = 68
	df = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[94])))
	m4 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[92])))
	m5 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[102])))
	e = Fn3503(m, h, g, g7, g7, m4, m5)
	a = m.M
	if e == 0 {
		dB = co
		dC = h
		dD = k
		dE = g
		goto A
	}
	if g == k {
		goto bX
	}
	g8 = 0
	m6 = m.G1
	m7 = m.Env.PyDict_SetItemString(m, e, m6+79956, k)
	a = m.M
	if m7 < g8 {
		aK = co
		aL = h
		aM = k
		aN = e
		aO = g
		aP = g8
		goto i
	}
bX:
	g9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < g9 {
		goto aZ
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ha
	if ha != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aZ:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J != 0 {
		goto bY
	}
	av = 88
	aw = 0
o:
	dj = av
	dk = h
	dl = aw
	dm = e
	dn = g
	do = 0
	goto aI
bY:
	hb = 0
	hc = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[103])))
	m9 = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[88])))
	na = m.Env.PyDict_SetItem(m, J, m8, m9)
	a = m.M
	if na < hb {
		dA = hb
		goto B
	}
	dg = 0
	hd = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[99])))
	nc = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[104])))
	nd = m.Env.PyDict_SetItem(m, J, nb, nc)
	a = m.M
	if nd < dg {
		dA = dg
		goto B
	}
	bJ = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[105])))
	nf = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[92])))
	ng = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[42])))
	nh = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[106])))
	K = Fn3505(m, bJ+692032, ne, nf, ng, nh)
	a = m.M
	if K == 0 {
		dA = dg
		goto B
	}
	ni = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = J
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bK + 1
	if bK == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bK
	if bK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
F:
	nj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nk = m.G10
	nl = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[107])))
	if nj != nk {
		goto bZ
	}
	nm = m.Env.PyDict_SetItem(m, e, he, K)
	a = m.M
	hf = nm
b0:
	hg = 0
	if hg <= hf {
		goto b1
	}
	aE = 88
	aF = hg
	aG = K
	goto k
bZ:
	nn = m.Env.PyObject_SetItem(m, e, he, K)
	a = m.M
	hf = nn
	goto b0
b1:
	hh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hh {
		goto a0
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hi
	if hi != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a0:
	hj = 0
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[70])))
	ar = Fn3499(m, np)
	a = m.M
	if ar == 0 {
		dj = 91
		dk = h
		dl = 0
		dm = e
		dn = g
		do = hj
		goto aI
	}
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		br = 91
		bs = h
		bt = 0
		bu = e
		bv = g
		bw = hj
		bx = ar
		goto n
	}
	hk = 0
	hl = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[99])))
	nr = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[87])))
	ns = m.Env.PyDict_SetItem(m, ah, nq, nr)
	a = m.M
	if ns < hk {
		goto ak
	}
	bL = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[108])))
	nu = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[92])))
	nv = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[42])))
	nw = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[109])))
	as = Fn3505(m, bL+692048, nt, nu, nv, nw)
	a = m.M
	if as == 0 {
		goto ak
	}
	nx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+76)) = ah
	bM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bM {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bM + 1
	if bM == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bM
	if bM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	at = Fn3506(m, ar, b+52, -2147483647)
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hm {
		goto a1
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hn
	if hn != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a1:
	ho = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ho {
		goto a2
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hp
	if hp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a2:
	if at == 0 {
		av = 91
		aw = 0
		goto o
	}
	ny = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nz = m.G10
	nA = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[110])))
	if ny != nz {
		goto b2
	}
	nB = m.Env.PyDict_SetItem(m, e, hq, at)
	a = m.M
	hr = nB
b3:
	hs = 0
	if hs <= hr {
		goto b4
	}
	aE = 91
	aF = hs
	aG = at
	goto k
b2:
	nC = m.Env.PyObject_SetItem(m, e, hq, at)
	a = m.M
	hr = nC
	goto b3
b4:
	ht = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ht {
		goto a3
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hu
	if hu != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a3:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		av = 100
		aw = 0
		goto o
	}
	hv = 0
	hw = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[99])))
	nE = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[111])))
	nF = m.Env.PyDict_SetItem(m, ai, nD, nE)
	a = m.M
	if nF < hv {
		goto al
	}
	bN = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[112])))
	nH = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[92])))
	nI = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[42])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[113])))
	L = Fn3505(m, bN+692064, nG, nH, nI, nJ)
	a = m.M
	if L == 0 {
		goto al
	}
	nK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+76)) = ai
	bO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bO {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bO + 1
	if bO == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bO
	if bO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
H:
	nL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	nM = m.G10
	nN = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[114])))
	if nL != nM {
		goto b5
	}
	nO = m.Env.PyDict_SetItem(m, e, hx, L)
	a = m.M
	hy = nO
b6:
	hz = 0
	if hz <= hy {
		goto b7
	}
	br = 100
	bs = h
	bt = 0
	bu = e
	bv = g
	bw = hz
	bx = L
	goto n
b5:
	nP = m.Env.PyObject_SetItem(m, e, hx, L)
	a = m.M
	hy = nP
	goto b6
b7:
	hA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hA {
		goto a4
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hB
	if hB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a4:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		av = 103
		aw = 0
		goto o
	}
	hC = 0
	hD = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[115])))
	nR = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[116])))
	nS = m.Env.PyDict_SetItem(m, N, nQ, nR)
	a = m.M
	if nS < hC {
		dy = hC
		goto C
	}
	dh = 0
	hE = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[99])))
	nU = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[74])))
	nV = m.Env.PyDict_SetItem(m, N, nT, nU)
	a = m.M
	if nV < dh {
		dy = dh
		goto C
	}
	bP = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[117])))
	nX = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[92])))
	nY = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[42])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[118])))
	O = Fn3505(m, bP+692080, nW, nX, nY, nZ)
	a = m.M
	if O == 0 {
		dy = dh
		goto C
	}
	n0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = N
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bQ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bQ + 1
	if bQ == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bQ
	if bQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
I:
	n1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n2 = m.G10
	n3 = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[119])))
	if n1 != n2 {
		goto b8
	}
	n4 = m.Env.PyDict_SetItem(m, e, hF, O)
	a = m.M
	hG = n4
b9:
	hH = 0
	if hH <= hG {
		goto ca
	}
	aE = 103
	aF = hH
	aG = O
	goto k
b8:
	n5 = m.Env.PyObject_SetItem(m, e, hF, O)
	a = m.M
	hG = n5
	goto b9
ca:
	hI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hI {
		goto a5
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hJ
	if hJ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a5:
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		av = 106
		aw = 0
		goto o
	}
	hK = 0
	hL = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[115])))
	n7 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[120])))
	n8 = m.Env.PyDict_SetItem(m, P, n6, n7)
	a = m.M
	if n8 < hK {
		dx = hK
		goto D
	}
	di = 0
	hM = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[99])))
	oa = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[121])))
	ob = m.Env.PyDict_SetItem(m, P, n9, oa)
	a = m.M
	if ob < di {
		dx = di
		goto D
	}
	bR = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[122])))
	od = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[92])))
	oe = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[42])))
	of = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[123])))
	Q = Fn3505(m, bR+692096, oc, od, oe, of)
	a = m.M
	if Q == 0 {
		dx = di
		goto D
	}
	og = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = P
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bS + 1
	if bS == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
J:
	oh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oi = m.G10
	oj = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[124])))
	if oh != oi {
		goto cb
	}
	ok = m.Env.PyDict_SetItem(m, e, hN, Q)
	a = m.M
	hO = ok
cc:
	hP = 0
	if hP <= hO {
		goto cd
	}
	br = 106
	bs = h
	bt = 0
	bu = e
	bv = g
	bw = hP
	bx = Q
	goto n
cb:
	ol = m.Env.PyObject_SetItem(m, e, hN, Q)
	a = m.M
	hO = ol
	goto cc
cd:
	hQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hQ {
		goto a6
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hR
	if hR != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a6:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		av = 109
		aw = 0
		goto o
	}
	hS = 0
	hT = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[99])))
	on = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[125])))
	oo = m.Env.PyDict_SetItem(m, aj, om, on)
	a = m.M
	if oo < hS {
		goto am
	}
	bT = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[126])))
	oq = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[92])))
	or = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[42])))
	os = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[127])))
	R = Fn3505(m, bT+692112, op, oq, or, os)
	a = m.M
	if R == 0 {
		goto am
	}
	ot = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = aj
	bU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bU {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bU + 1
	if bU == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	ou = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ov = m.G10
	ow = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[128])))
	if ou != ov {
		goto ce
	}
	ox = m.Env.PyDict_SetItem(m, e, hU, R)
	a = m.M
	hV = ox
cf:
	hW = 0
	if hW <= hV {
		goto cg
	}
	aE = 109
	aF = hW
	aG = R
	goto k
ce:
	oy = m.Env.PyObject_SetItem(m, e, hU, R)
	a = m.M
	hV = oy
	goto cf
cg:
	hX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hX {
		goto a7
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hY
	if hY != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a7:
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[94])))
	au = Fn3504(m, h, oA, g, e)
	a = m.M
	if au != 0 {
		goto bQ
	}
	av = co
	aw = 0
	goto o
bR:
	h9 = 0
	ia = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[98])))
	oG = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[129])))
	oH = m.Env.PyDict_SetItem(m, y, oF, oG)
	a = m.M
	if oH < h9 {
		cq = h9
		goto r
	}
	ib = 0
	ic = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[130])))
	oJ = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[131])))
	oK = m.Env.PyDict_SetItem(m, y, oI, oJ)
	a = m.M
	if oK < ib {
		cq = ib
		goto r
	}
	dp = 0
	id = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[99])))
	oM = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[91])))
	oN = m.Env.PyDict_SetItem(m, y, oL, oM)
	a = m.M
	if oN < dp {
		cq = dp
		goto r
	}
	bV = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[132])))
	oP = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[92])))
	oQ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[42])))
	oR = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[133])))
	S = Fn3505(m, bV+692128, oO, oP, oQ, oR)
	a = m.M
	if S == 0 {
		cq = dp
		goto r
	}
	oS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	oT = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = dq
	ie = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < ie {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = ie + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = y
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bW {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bW + 1
	if bW == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bW
	if bW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	ig = 0
	ih = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[42])))
	oV = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[132])))
	oW = m.Env.PyDict_SetItem(m, oU, oV, S)
	a = m.M
	if !(ig <= oW) {
		E = 113
		F = S
		G = ig
		goto f
	}
	ii = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ii {
		goto a8
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ij
	if ij != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a8:
	ik = 0
	cp = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[45])))
	il = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[135])))
	oY = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[92])))
	oZ = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[136])))
	f = Fn3503(m, ik, oX, il, il, oY, oZ)
	a = m.M
	if f == 0 {
		c = 1
		d = 150
		goto a
	}
	bl = 230
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		aH = bl
		aI = f
		aJ = ik
		goto j
	}
	im = 0
	in = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[137])))
	o1 = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[138])))
	o2 = m.Env.PyDict_SetItem(m, s, o0, o1)
	a = m.M
	if o2 < im {
		bn = bl
		bo = f
		bp = s
		bq = im
		goto l
	}
	io = 0
	ip = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[130])))
	o4 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[131])))
	o5 = m.Env.PyDict_SetItem(m, s, o3, o4)
	a = m.M
	if o5 < io {
		bn = bl
		bo = f
		bp = s
		bq = io
		goto l
	}
	dr = 0
	iq = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[99])))
	o7 = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[104])))
	o8 = m.Env.PyDict_SetItem(m, s, o6, o7)
	a = m.M
	if o8 < dr {
		bn = bl
		bo = f
		bp = s
		bq = dr
		goto l
	}
	bX = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[139])))
	pa = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[92])))
	pb = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[42])))
	pc = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[140])))
	z = Fn3505(m, bX+692144, o9, pa, pb, pc)
	a = m.M
	if z == 0 {
		bn = bl
		bo = f
		bp = s
		bq = dr
		goto l
	}
	pd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	pe = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(z)+64)) = ds
	ir = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ir {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = ir + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(z)+76)) = s
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bY {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bY + 1
	if bY == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	pf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	pg = m.G10
	ph = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[107])))
	if pf != pg {
		goto cj
	}
	pi = m.Env.PyDict_SetItem(m, f, is, z)
	a = m.M
	it = pi
ck:
	iu = 0
	if it < iu {
		b5 = bl
		b6 = f
		b7 = z
		b8 = iu
		goto p
	}
	iv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iv {
		goto a9
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iw
	if iw != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a9:
	dt = 0
	bZ = 239
	pk = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[70])))
	ax = Fn3499(m, pl)
	a = m.M
	if ax == dt {
		aH = bZ
		aI = f
		aJ = dt
		goto j
	}
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak != 0 {
		goto cl
	}
	ix = 0
	dP = bZ
	dQ = f
	dR = ix
	dS = dt
	dT = ix
	dU = ax
	goto X
cj:
	pj = m.Env.PyObject_SetItem(m, f, is, z)
	a = m.M
	it = pj
	goto ck
cl:
	iy = 0
	iz = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[99])))
	pn = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[91])))
	po = m.Env.PyDict_SetItem(m, ak, pm, pn)
	a = m.M
	if po < iy {
		goto ba
	}
	b0 = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[142])))
	pq = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[92])))
	pr = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[42])))
	ps = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[143])))
	ay = Fn3505(m, b0+692160, pp, pq, pr, ps)
	a = m.M
	if ay == 0 {
		goto ba
	}
	pt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = ak
	b1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b1 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = b1 + 1
	if b1 == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = b1
	if b1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	az = Fn3506(m, ax, b+52, -2147483647)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iA {
		goto bb
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iB
	if iB != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bb:
	iC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iC {
		goto bc
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iD
	if iD != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bc:
	if az == 0 {
		t = bZ
		u = f
		goto b
	}
	pu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	pv = m.G10
	pw = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[144])))
	if pu != pv {
		goto cm
	}
	px = m.Env.PyDict_SetItem(m, f, iE, az)
	a = m.M
	iF = px
cn:
	iG = 0
	if iF < iG {
		b5 = bZ
		b6 = f
		b7 = az
		b8 = iG
		goto p
	}
	iH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iH {
		goto bd
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iI
	if iI != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bd:
	du = 0
	b2 = 290
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[83])))
	aA = Fn3499(m, pA)
	a = m.M
	if aA == du {
		aH = b2
		aI = f
		aJ = du
		goto j
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	if T != 0 {
		goto co
	}
	dL = b2
	dM = f
	dN = aA
	dO = du
	goto W
ba:
	dP = bZ
	dQ = f
	dR = 0
	dS = iy
	dT = ak
	dU = ax
	goto X
cm:
	py = m.Env.PyObject_SetItem(m, f, iE, az)
	a = m.M
	iF = py
	goto cn
co:
	iJ = 0
	iK = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[145])))
	pC = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[146])))
	pD = m.Env.PyDict_SetItem(m, T, pB, pC)
	a = m.M
	if pD < iJ {
		dw = iJ
		goto O
	}
	dv = 0
	iL = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[99])))
	pF = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[147])))
	pG = m.Env.PyDict_SetItem(m, T, pE, pF)
	a = m.M
	if pG < dv {
		dw = dv
		goto O
	}
	b3 = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[148])))
	pI = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[92])))
	pJ = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[42])))
	pK = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[149])))
	aB = Fn3505(m, b3+692176, pH, pI, pJ, pK)
	a = m.M
	if aB == 0 {
		dw = dv
		goto O
	}
	pL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = T
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b4 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = b4 + 1
	if b4 == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = b4
	if b4 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	aC = Fn3506(m, aA, b+52, -2147483647)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < iM {
		goto be
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = iN
	if iN != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
be:
	iO = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < iO {
		goto bf
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = iP
	if iP != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bf:
	if aC == 0 {
		t = b2
		u = f
		goto b
	}
	pM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	pN = m.G10
	pO = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[150])))
	if pM != pN {
		goto cp
	}
	pP = m.Env.PyDict_SetItem(m, f, iQ, aC)
	a = m.M
	iR = pP
cq:
	iS = 0
	if iR < iS {
		b5 = b2
		b6 = f
		b7 = aC
		b8 = iS
		goto p
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iT {
		goto bg
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iU
	if iU != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bg:
	iV = m.G1
	pR = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[45])))
	pS = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[135])))
	iW = 150
	pT = m.G8
	aD = Fn3504(m, pT, pS, pR, f)
	a = m.M
	if aD == 0 {
		t = iW
		u = f
		goto b
	}
	pU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	iX = 0
	iY = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[42])))
	pW = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[135])))
	pX = m.Env.PyDict_SetItem(m, pV, pW, aD)
	a = m.M
	if pX < iX {
		b5 = iW
		b6 = f
		b7 = aD
		b8 = iX
		goto p
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iZ {
		goto bh
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = i0
	if i0 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bh:
	i1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i1 {
		goto bi
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = i2
	if i2 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bi:
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm == 0 {
		goto d
	}
	i3 = 0
	i4 = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[42])))
	pZ = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[151])))
	p0 = m.Env.PyDict_SetItem(m, pY, pZ, bm)
	a = m.M
	if i3 <= p0 {
		goto cr
	}
	E = 1
	F = bm
	G = i3
	goto f
O:
	dG = b2
	dH = f
	dI = aA
	dJ = T
	dK = dw
	goto z
cp:
	pQ = m.Env.PyObject_SetItem(m, f, iQ, aC)
	a = m.M
	iR = pQ
	goto cq
cr:
	i5 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < i5 {
		goto g
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = i6
	if i6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto g
bn:
	p8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if p8 != 0 {
		goto g
	}
	p9 = m.G1
	qa = m.G3
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	m.Env.PyErr_SetString(m, qb, p9+15445)
	a = m.M
	goto g
bp:
	j1 = 0
	goto bq
}
func Fn6357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	nS = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = nT
	nU = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[156])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aS + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aS + 21106
	kA = base.B2i32(l2 < 8)
	if l2 < 8 {
		goto bN
	}
	et = aS + 4536
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = et
	if l2 < 8 {
		goto bP
	}
	eu = 9
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eu
	kB = m.G13
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = m.Env.PyErr_Format(m, kC, aS+104387, b)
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
	Fn6248(m, kk+73335, 61, kk+1761)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cj + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cj + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cj + 21106
	nP = m.G13
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = m.Env.PyErr_Format(m, nQ, cj+104387, b+80)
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
	kI = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[157])))
	cV = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[158])))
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
	kO = m.G22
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
	X = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[159])))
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
	eP = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[160])))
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
	Fn6248(m, jv+73335, d1, jv+1761)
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
	kn = Fn6352(m, l3, l1+l2<<2, b+112, b+160, l2, cv, km+77019)
	a = m.M
	if kn < 0 {
		goto n
	}
	ef = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ef != 0 {
		B = ef
		goto b3
	}
	ko = m.G12
	eg = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < eg {
		goto b4
	}
	kp = m.G12
	*(*int32)(unsafe.Add(a, uint32(kp))) = eg + 1
b4:
	eh = m.G12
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
	ky = m.G12
	er = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < er {
		goto cn
	}
	kz = m.G12
	*(*int32)(unsafe.Add(a, uint32(kz))) = er + 1
cn:
	es = m.G12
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
	et = aS + 5039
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
	kK = m.G17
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
	cW = Fn6251(m, cV)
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
	kU = m.G37
	if eW == kU {
		goto cs
	}
	kV = m.G32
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
	kY = m.G37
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
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[161])))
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
	l4 = m.G32
	if gA == l4 {
		goto cE
	}
	l5 = m.G37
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
	mz = m.G13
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
	mB = Fn6360(m, aj, V)
	a = m.M
	dy = mB
a9:
	if dy == 0 {
		aO = bM
		goto l
	}
ai:
	hD = m.G1
	Fn6248(m, hD+73335, 79, hD+1761)
	a = m.M
	Fn6361(m, bC, b+232, b+228, b+236)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+228))
	hE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hE {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = hE + 1
cO:
	mJ = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[162])))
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
	mN = m.G25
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
	hL = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[163])))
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
	Fn6361(m, a6, b+224, b+220, b+216)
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
	mu = Fn6359(m)
	a = m.M
	if mu != 0 {
		O = hj
		P = ai
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dt
	mv = m.G1
	mw = m.G26
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = m.Env.PyErr_Format(m, mx, mv+41674, b+64)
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
	k3 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[157])))
	c5 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[164])))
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
	fd = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[160])))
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
	ff = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[165])))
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
	lh = m.G22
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
	aa = Fn6243(m, Z, bs, br)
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
	fv = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[165])))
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
	k0 = m.G27
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = Fn6272(m, e5, k1)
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
	k5 = m.G17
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
	c6 = Fn6251(m, c5)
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
	lm = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[157])))
	da = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[164])))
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
	fF = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[160])))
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
	fI = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[166])))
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
	lA = m.G22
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
	ac = Fn6243(m, ab, bw, bv)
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
	lo = m.G17
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	lq = m.Env.PyErr_GivenExceptionMatches(m, fD, lp)
	a = m.M
	if lq == 0 {
		goto bo
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	fE = Fn6251(m, da)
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
	fX = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[166])))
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
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[164])))
	H = Fn6242(m, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = H
	by = 93
	if H == 0 {
		ag = by
		goto d
	}
	lH = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[160])))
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
	f4 = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[167])))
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
	lQ = m.G22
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
	af = Fn6243(m, ae, bA, bz)
	a = m.M
	Fn6228(m, a0)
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
	gi = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[167])))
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
	dt = mf + 21106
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
	l9 = m.G26
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = m.Env.PyErr_Format(m, ma, l8+104471, b+32)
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
	gJ = 21106
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gI + gJ
	mc = m.G26
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = m.Env.PyErr_Format(m, md, gI+41674, b+48)
	a = m.M
	do = dn
	goto V
dK:
	gJ = 104795
	goto dL
dF:
	gT = m.T0[bF].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = gT
	mh = m.G1
	if gT == 0 {
		dt = mh + 104795
		du = 1
		goto ax
	}
	gU = m.T0[bF].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gU
	mi = m.G1
	if gU == 0 {
		dt = mi + 21106
		du = 2
		goto ax
	}
	mj = m.T0[bF].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	mk = Fn6358(m, mj)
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
	mH = m.G19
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
	mS = m.G23
	if dz == mS {
		mT = m.G23
		mU = *(*int32)(unsafe.Add(a, uint32(mT)+44))
		mV = m.T0[mU].(func(*base.Module, int32) int32)(m, s)
		a = m.M
		bO = mV
		goto bw
	}
	mW = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[168])))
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
	hO = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[169])))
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
	m8 = m.G25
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
	nl = m.G25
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
	nx = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ny
	nz = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[172])))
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
	nD = *(*int32)(unsafe.Add(a, uint32(bT+490944+dI<<2)))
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
	nH = m.G13
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	a4 = Fn6243(m, nI, b+212, -2147483647)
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
	Fn6283(m, a4, a5, a5, r)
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
	nd = m.G23
	if dB == nd {
		ne = m.G23
		nf = *(*int32)(unsafe.Add(a, uint32(ne)+44))
		ng = m.T0[nf].(func(*base.Module, int32) int32)(m, t)
		a = m.M
		bQ = ng
		goto bH
	}
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[168])))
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
	nq = m.G23
	if dD == nq {
		nr = m.G23
		ns = *(*int32)(unsafe.Add(a, uint32(nr)+44))
		nt = m.T0[ns].(func(*base.Module, int32) int32)(m, r)
		a = m.M
		bS = nt
		goto bI
	}
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[168])))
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
	nK = m.G36
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	m.Env.PyErr_SetString(m, nL, nJ+43593)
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
func Fn6383(m *base.Module) int32 {
	a := m.M
	var c8, b, bd, c, aA, c9, da, db, dc, be, J, dd, de, df, dg, dh int32
	var di, bf, aB, dj, dk, dl, dm, bg, K, dn, do, dp, dq, dr, ds, bh int32
	var L, dt, du, dv, dw, dx, dy, bi, aC, dz, dA, dB, bj, aD, dC, dD int32
	var dE, dF, bk, l, dG, dH, dI, dJ, dK, dL, dM, dN, dO, bl, aE, dP int32
	var dQ, dR, dS, bm, j, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, bn int32
	var N, d3, d4, d5, d6, d7, d8, bo, g, d9, ea, eb, ec, ed, ee, ef int32
	var eg, eh, ei, ej, bp, O, ek, el, em, en, eo, ep, bq, P, eq, er int32
	var es, et, eu, ev, br, s, ew, ex, ey, ez, eA, eB, eC, bs, ab, eD int32
	var eE, eF, eG, eH, bt, t, eI, eJ, eK, eL, eM, eN, eO, bu, Q, eP int32
	var eQ, eR, eS, eT, eU, bv, aF, eV, eW, eX, eY, bw, aG, eZ, e0, e1 int32
	var e2, bx, e, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, by int32
	var u, ff, fg, fh, fi, fj, fk, fl, bz, v, fm, fn, fo, fp, fq, fr int32
	var fs, bA, aH, ft, fu, fv, fw, bB, n, fx, fy, fz, fA, fB, fC, fD int32
	var fE, bC, w, fF, fG, fH, fI, fJ, fK, fL, bD, ac, fM, fN, fO, fP int32
	var fQ, bE, ad, fR, fS, fT, fU, fV, bF, ae, fW, fX, fY, fZ, f0, bG int32
	var af, f1, f2, f3, f4, f5, bH, aI, f6, f7, f8, f9, bI, ag, ga, gb int32
	var gc, gd, ge, bJ, R, gf, gg, gh, gi, gj, gk, bK, aJ, gl, gm, gn int32
	var gp, bL, aK, gq, gr, gs, gt, bM, ah, gu, gv, gw, gx, gy, bN, ai int32
	var gz, gA, gB, gC, gD, bO, aL, gE, gF, gG, gH, bP, aj, gI, gJ, gK int32
	var gL, gM, bQ, aM, gN, gO, gP, gQ, bR, aN, gR, gS, gT, gU, bS, aO int32
	var gV, gW, gX, gY, bT, aP, gZ, g0, g1, g2, bU, ak, g3, g4, g5, g6 int32
	var g7, bV, aQ, g8, g9, ha, hb, bW, f, hc, hd, he, hf, hg, hh, hi int32
	var hj, bX, hk, hl, hm, bY, aR, hn, ho, hp, hq, bZ, al, hr, hs, ht int32
	var hu, hv, b0, o, hw, hx, hy, b1, b2, hz, hA, hB, b3, aS, hC, hD int32
	var hE, hF, b4, aT, hG, hH, hI, hJ, b5, am, hK, hL, hM, hN, hO, b6 int32
	var aU, hP, hQ, hR, hS, b7, aV, hT, hU, hV, hW, b8, aW, hX, hY, hZ int32
	var h0, b9, an, h1, h2, h3, h4, h5, ca, aX, h6, h7, h8, h9, cb, aY int32
	var ia, ib, ic, id, cc, ao, ie, ig, ih, ii, ij, cd, S, ik, il, im int32
	var in, io, ip, ce, T, iq, ir, is, it, iu, iv, cf, ap, iw, ix, iy int32
	var iz, iA, cg, aq, iB, iC, iD, iE, iF, ch, h, iG, iH, iI, iJ, iK int32
	var iL, iM, iN, iO, iP, iQ, ci, x, iR, iS, iT, iU, iV, iW, iX, cj int32
	var U, iY, iZ, i0, i1, i2, i3, ck, k, i4, i5, i6, i7, i8, i9, ja int32
	var jb, jc, jd, cl, i, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, jo int32
	var cm, ar, jp, jq, jr, js, cn, V, jt, ju, jv, jw, jx, jy, co, y int32
	var jz, jA, jB, jC, jD, jE, jF, cp, aZ, jG, jH, jI, jJ, cq, z, jK int32
	var jL, jM, jN, jO, jP, jQ, cr, a0, jR, jS, jT, jU, cs, p, jV, jW int32
	var jX, jY, jZ, j0, j1, j2, ct, A, j3, j4, j5, j6, j7, j8, j9, cu int32
	var a1, ka, kb, kc, kd, cv, B, ke, kf, kg, kh, ki, kj, kk, cw, a2 int32
	var kl, km, kn, ko, cx, C, kp, kq, kr, ks, kt, ku, kv, cy, a3, kw int32
	var kx, ky, kz, cz, D, kA, kB, kC, kD, kE, kF, kG, cA, a4, kH, kI int32
	var kJ, kK, cB, as, kL, kM, kN, kO, kP, cC, at, kQ, kR, kS, kT, kU int32
	var cD, a5, kV, kW, kX, kY, cE, W, kZ, k0, k1, k2, k3, k4, cF, au int32
	var k5, k6, k7, k8, k9, cG, a6, la, lb, lc, ld, cH, X, le, lf, lg int32
	var lh, li, lj, cI, av, lk, ll, lm, ln, lo, cJ, a7, lp, lq, lr, ls int32
	var cK, E, lt, lu, lv, lw, lx, ly, lz, cL, F, lA, lB, lC, lD, lE int32
	var lF, lG, cM, Y, lH, lI, lJ, lK, lL, lM, cN, aw, lN, lO, lP, lQ int32
	var lR, cO, a8, lS, lT, lU, lV, cP, G, lW, lX, lY, lZ, l0, l1, l2 int32
	var cQ, H, l3, l4, l5, l6, l7, l8, l9, cR, Z, ma, mb, mc, md, me int32
	var mf, cS, ax, mg, mh, mi, mj, mk, cT, a9, ml, mm, mn, mo, cU, ay int32
	var mp, mq, mr, ms, mt, cV, q, mu, mv, mw, mx, my, mz, mA, mB, cW int32
	var r, mC, mD, mE, mF, mG, mH, mI, mJ, cX, d, mK, mL, mM, mN, cY int32
	var mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mY, cZ, az, mZ, m0, m1 int32
	var m2, m3, c0, I, m4, m5, m6, m7, m8, m9, na, c1, aa, nb, nc, nd int32
	var ne, nf, ng, c2, c3, c4, bb, c5, bc, c6, c7, ba int32
	var nh, ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, nu, nv, nw int64
	var nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM int64
	var nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, n1, n2 int64
	var n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe, of, og, oh, oi int64
	var oj, ok, ol, om, on, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy int64
	var oz, oA, oB, oC, oD, oE, oF, oG, oH, oI, oJ, oK, oL, oM, oN, oO int64
	var oP, oQ, oR, oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4 int64
	c8 = m.G0
	b = c8 - 944
	m.G0 = b
	bd = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		ba = bd
		goto b
	}
	aA = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = c9
	nh = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+872)) = nh
	da = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[175])))
	db = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[176])))
	dc = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[177])))
	be = Fn6407(m, b+872, b+880, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[178]))) = be
	if be == 0 {
		goto a
	}
	J = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = de
	df = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = df
	ni = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+864)) = ni
	dg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[175])))
	dh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[183])))
	di = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[184])))
	bf = Fn6407(m, b+864, b+880, dg, dh, di, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[185]))) = bf
	if bf == 0 {
		goto a
	}
	aB = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = dj
	nj = *(*int64)(unsafe.Add(a, uint32(aB)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+856)) = nj
	dk = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[175])))
	dl = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[188])))
	dm = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[189])))
	bg = Fn6407(m, b+856, b+880, dk, dl, dm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[190]))) = bg
	if bg == 0 {
		goto a
	}
	K = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = dp
	nk = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+848)) = nk
	dq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[175])))
	dr = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[194])))
	ds = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[195])))
	bh = Fn6407(m, b+848, b+880, dq, dr, ds, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[196]))) = bh
	if bh == 0 {
		goto a
	}
	L = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = dv
	nl = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+840)) = nl
	dw = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[175])))
	dx = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[200])))
	dy = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[201])))
	bi = Fn6407(m, b+840, b+880, dw, dx, dy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[202]))) = bi
	if bi == 0 {
		goto a
	}
	aC = m.G1
	nm = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+880)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(aC)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+832)) = nn
	dz = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[175])))
	dA = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[205])))
	dB = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[206])))
	bj = Fn6407(m, b+832, b+880, dz, dA, dB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[207]))) = bj
	if bj == 0 {
		goto a
	}
	aD = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = dC
	no = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+824)) = no
	dD = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[175])))
	dE = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[209])))
	dF = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[210])))
	bk = Fn6407(m, b+824, b+880, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[211]))) = bk
	if bk == 0 {
		goto a
	}
	l = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = dL
	np = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[217])))
	*(*int64)(unsafe.Add(a, uint32(b)+816)) = np
	dM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[175])))
	dN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[218])))
	dO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[219])))
	bl = Fn6407(m, b+816, b+880, dM, dN, dO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[220]))) = bl
	if bl == 0 {
		goto a
	}
	aE = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = dP
	nq = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+808)) = nq
	dQ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[175])))
	dR = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[209])))
	dS = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[210])))
	bm = Fn6407(m, b+808, b+880, dQ, dR, dS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[222]))) = bm
	if bm == 0 {
		goto a
	}
	j = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175])))
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[224])))
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[225])))
	nr = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[226])))
	*(*int64)(unsafe.Add(a, uint32(b)+800)) = nr
	bn = Fn6407(m, b+800, b+880, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[227]))) = bn
	if bn == 0 {
		goto a
	}
	N = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = d5
	ns = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+792)) = ns
	d6 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[175])))
	d7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[231])))
	d8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[232])))
	bo = Fn6407(m, b+792, b+880, d6, d7, d8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[233]))) = bo
	if bo == 0 {
		goto a
	}
	g = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175])))
	ei = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[239])))
	ej = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[240])))
	nt = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[241])))
	*(*int64)(unsafe.Add(a, uint32(b)+784)) = nt
	bp = Fn6407(m, b+784, b+880, eh, ei, ej, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[242]))) = bp
	if bp == 0 {
		goto a
	}
	O = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = el
	em = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = em
	nu = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+776)) = nu
	en = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[175])))
	eo = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[245])))
	ep = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[246])))
	bq = Fn6407(m, b+776, b+880, en, eo, ep, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[247]))) = bq
	if bq == 0 {
		goto a
	}
	P = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = er
	es = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = es
	nv = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+768)) = nv
	et = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[175])))
	eu = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[249])))
	ev = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[250])))
	br = Fn6407(m, b+768, b+880, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[251]))) = br
	if br == 0 {
		goto a
	}
	s = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = ez
	nw = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[253])))
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = nw
	eA = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[175])))
	eB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[254])))
	eC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[255])))
	bs = Fn6407(m, b+760, b+880, eA, eB, eC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[256]))) = bs
	if bs == 0 {
		goto a
	}
	ab = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = eE
	nx = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = nx
	eF = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[175])))
	eG = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[260])))
	eH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[261])))
	bt = Fn6407(m, b+752, b+880, eF, eG, eH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[262]))) = bt
	if bt == 0 {
		goto a
	}
	t = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = eL
	ny = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ny
	eM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[175])))
	eN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[266])))
	eO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[267])))
	bu = Fn6407(m, b+744, b+880, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[268]))) = bu
	if bu == 0 {
		goto a
	}
	Q = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = eR
	nz = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = nz
	eS = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[175])))
	eT = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[271])))
	eU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[272])))
	bv = Fn6407(m, b+736, b+880, eS, eT, eU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[273]))) = bv
	if bv == 0 {
		goto a
	}
	aF = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = eV
	nA = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[275])))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = nA
	eW = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[175])))
	eX = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[276])))
	eY = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[277])))
	bw = Fn6407(m, b+728, b+880, eW, eX, eY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[278]))) = bw
	if bw == 0 {
		goto a
	}
	aG = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = eZ
	nB = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = nB
	e0 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[175])))
	e1 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[280])))
	e2 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[281])))
	bx = Fn6407(m, b+720, b+880, e0, e1, e2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[282]))) = bx
	if bx == 0 {
		goto a
	}
	e = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = fb
	nC = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = nC
	fc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	fd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
	fe = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287])))
	by = Fn6407(m, b+712, b+880, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288]))) = by
	if by == 0 {
		goto a
	}
	u = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = fi
	nD = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[291])))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = nD
	fj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[175])))
	fk = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[271])))
	fl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[292])))
	bz = Fn6407(m, b+704, b+880, fj, fk, fl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[293]))) = bz
	if bz == 0 {
		goto a
	}
	v = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = fp
	nE = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = nE
	fq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[175])))
	fr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[266])))
	fs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[295])))
	bA = Fn6407(m, b+696, b+880, fq, fr, fs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[296]))) = bA
	if bA == 0 {
		goto a
	}
	aH = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ft
	nF = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = nF
	fu = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[175])))
	fv = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[209])))
	fw = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[210])))
	bB = Fn6407(m, b+688, b+880, fu, fv, fw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[298]))) = bB
	if bB == 0 {
		goto a
	}
	n = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = fB
	nG = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = nG
	fC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[175])))
	fD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[271])))
	fE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[301])))
	bC = Fn6407(m, b+680, b+880, fC, fD, fE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[302]))) = bC
	if bC == 0 {
		goto a
	}
	w = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = fI
	nH = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = nH
	fJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[175])))
	fK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[266])))
	fL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[305])))
	bD = Fn6407(m, b+672, b+880, fJ, fK, fL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[306]))) = bD
	if bD == 0 {
		goto a
	}
	ac = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = fN
	nI = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[309])))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = nI
	fO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[175])))
	fP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[310])))
	fQ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[311])))
	bE = Fn6407(m, b+664, b+880, fO, fP, fQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[312]))) = bE
	if bE == 0 {
		goto a
	}
	ad = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = fS
	nJ = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = nJ
	fT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[175])))
	fU = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[314])))
	fV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[315])))
	bF = Fn6407(m, b+656, b+880, fT, fU, fV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[316]))) = bF
	if bF == 0 {
		goto a
	}
	ae = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = fX
	nK = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[317])))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = nK
	fY = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[175])))
	fZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[318])))
	f0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[319])))
	bG = Fn6407(m, b+648, b+880, fY, fZ, f0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[320]))) = bG
	if bG == 0 {
		goto a
	}
	af = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = f2
	nL = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = nL
	f3 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[175])))
	f4 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[322])))
	f5 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[323])))
	bH = Fn6407(m, b+640, b+880, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[324]))) = bH
	if bH == 0 {
		goto a
	}
	aI = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = f6
	nM = *(*int64)(unsafe.Add(a, uint32(aI)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = nM
	f7 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[175])))
	f8 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[209])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[210])))
	bI = Fn6407(m, b+632, b+880, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[326]))) = bI
	if bI == 0 {
		goto a
	}
	ag = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = gb
	nN = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = nN
	gc = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[175])))
	gd = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[260])))
	ge = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[261])))
	bJ = Fn6407(m, b+624, b+880, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[328]))) = bJ
	if bJ == 0 {
		goto a
	}
	R = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = gh
	nO = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[329])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = nO
	gi = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[175])))
	gj = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[266])))
	gk = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[330])))
	bK = Fn6407(m, b+616, b+880, gi, gj, gk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[331]))) = bK
	if bK == 0 {
		goto a
	}
	aJ = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gl
	nP = *(*int64)(unsafe.Add(a, uint32(aJ)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = nP
	gm = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[175])))
	gn = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[280])))
	gp = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[281])))
	bL = Fn6407(m, b+608, b+880, gm, gn, gp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[333]))) = bL
	if bL == 0 {
		goto a
	}
	aK = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gq
	nQ = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = nQ
	gr = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[175])))
	gs = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[209])))
	gt = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[335])))
	bM = Fn6407(m, b+600, b+880, gr, gs, gt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[336]))) = bM
	if bM == 0 {
		goto a
	}
	ah = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = gv
	nR = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = nR
	gw = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[175])))
	gx = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[339])))
	gy = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[340])))
	bN = Fn6407(m, b+592, b+880, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[341]))) = bN
	if bN == 0 {
		goto a
	}
	ai = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = gA
	nS = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = nS
	gB = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[175])))
	gC = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[344])))
	gD = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[345])))
	bO = Fn6407(m, b+584, b+880, gB, gC, gD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[346]))) = bO
	if bO == 0 {
		goto a
	}
	aL = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gE
	nT = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = nT
	gF = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[175])))
	gG = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[348])))
	gH = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[349])))
	bP = Fn6407(m, b+576, b+880, gF, gG, gH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[350]))) = bP
	if bP == 0 {
		goto a
	}
	aj = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = gJ
	nU = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = nU
	gK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[175])))
	gL = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[339])))
	gM = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[352])))
	bQ = Fn6407(m, b+568, b+880, gK, gL, gM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[353]))) = bQ
	if bQ == 0 {
		goto a
	}
	aM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gN
	nV = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = nV
	gO = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[175])))
	gP = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[209])))
	gQ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[355])))
	bR = Fn6407(m, b+560, b+880, gO, gP, gQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[356]))) = bR
	if bR == 0 {
		goto a
	}
	aN = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gR
	nW = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = nW
	gS = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[175])))
	gT = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[358])))
	gU = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[359])))
	bS = Fn6407(m, b+552, b+880, gS, gT, gU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[360]))) = bS
	if bS == 0 {
		goto a
	}
	aO = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gV
	nX = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[361])))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = nX
	gW = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[175])))
	gX = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[280])))
	gY = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[362])))
	bT = Fn6407(m, b+544, b+880, gW, gX, gY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[363]))) = bT
	if bT == 0 {
		goto a
	}
	aP = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = gZ
	nY = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[364])))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = nY
	g0 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[175])))
	g1 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[365])))
	g2 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[366])))
	bU = Fn6407(m, b+536, b+880, g0, g1, g2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[367]))) = bU
	if bU == 0 {
		goto a
	}
	ak = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = g4
	nZ = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[369])))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = nZ
	g5 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[175])))
	g6 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[370])))
	g7 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[371])))
	bV = Fn6407(m, b+528, b+880, g5, g6, g7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[372]))) = bV
	if bV == 0 {
		goto a
	}
	aQ = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = g8
	n0 = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[373])))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = n0
	g9 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[175])))
	ha = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[365])))
	hb = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[374])))
	bW = Fn6407(m, b+520, b+880, g9, ha, hb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[375]))) = bW
	if bW == 0 {
		goto a
	}
	f = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = hj
	bX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+916)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = bX
	n1 = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[380])))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = n1
	hk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	hl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[266])))
	hm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[381])))
	bY = Fn6407(m, b+512, b+880, hk, hl, hm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[382]))) = bY
	if bY == 0 {
		goto a
	}
	aR = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = hn
	n2 = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[383])))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = n2
	ho = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[175])))
	hp = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[384])))
	hq = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[385])))
	bZ = Fn6407(m, b+504, b+880, ho, hp, hq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[386]))) = bZ
	if bZ == 0 {
		goto a
	}
	al = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = hs
	n3 = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = n3
	ht = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[175])))
	hu = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[388])))
	hv = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[389])))
	b0 = Fn6407(m, b+496, b+880, ht, hu, hv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[390]))) = b0
	if b0 == 0 {
		goto a
	}
	o = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = hy
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = b2
	n4 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[391])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = n4
	hz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	hA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[266])))
	hB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[392])))
	b3 = Fn6407(m, b+488, b+880, hz, hA, hB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[393]))) = b3
	if b3 == 0 {
		goto a
	}
	aS = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = hC
	n5 = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[394])))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = n5
	hD = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[175])))
	hE = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[395])))
	hF = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[396])))
	b4 = Fn6407(m, b+480, b+880, hD, hE, hF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[397]))) = b4
	if b4 == 0 {
		goto a
	}
	aT = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = hG
	n6 = *(*int64)(unsafe.Add(a, uint32(aT)+uint32(_consts[398])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = n6
	hH = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[175])))
	hI = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[209])))
	hJ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[355])))
	b5 = Fn6407(m, b+472, b+880, hH, hI, hJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[399]))) = b5
	if b5 == 0 {
		goto a
	}
	am = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = hL
	n7 = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[400])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = n7
	hM = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[175])))
	hN = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[339])))
	hO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[401])))
	b6 = Fn6407(m, b+464, b+880, hM, hN, hO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[402]))) = b6
	if b6 == 0 {
		goto a
	}
	aU = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = hP
	n8 = *(*int64)(unsafe.Add(a, uint32(aU)+uint32(_consts[403])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = n8
	hQ = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[175])))
	hR = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[365])))
	hS = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[404])))
	b7 = Fn6407(m, b+456, b+880, hQ, hR, hS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[405]))) = b7
	if b7 == 0 {
		goto a
	}
	aV = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = hT
	n9 = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[406])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = n9
	hU = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[175])))
	hV = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[395])))
	hW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[396])))
	b8 = Fn6407(m, b+448, b+880, hU, hV, hW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[407]))) = b8
	if b8 == 0 {
		goto a
	}
	aW = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = hX
	oa = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[408])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = oa
	hY = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[175])))
	hZ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[209])))
	h0 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[355])))
	b9 = Fn6407(m, b+440, b+880, hY, hZ, h0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[409]))) = b9
	if b9 == 0 {
		goto a
	}
	an = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = h2
	ob = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[410])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = ob
	h3 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[175])))
	h4 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[339])))
	h5 = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[411])))
	ca = Fn6407(m, b+432, b+880, h3, h4, h5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[412]))) = ca
	if ca == 0 {
		goto a
	}
	aX = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = h6
	oc = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[413])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = oc
	h7 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[175])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[365])))
	h9 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[414])))
	cb = Fn6407(m, b+424, b+880, h7, h8, h9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[415]))) = cb
	if cb == 0 {
		goto a
	}
	aY = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ia
	od = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[416])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = od
	ib = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[175])))
	ic = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[358])))
	id = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[417])))
	cc = Fn6407(m, b+416, b+880, ib, ic, id, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[418]))) = cc
	if cc == 0 {
		goto a
	}
	ao = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = ig
	oe = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[420])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = oe
	ih = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[175])))
	ii = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[344])))
	ij = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[421])))
	cd = Fn6407(m, b+408, b+880, ih, ii, ij, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[422]))) = cd
	if cd == 0 {
		goto a
	}
	S = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = il
	im = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = im
	of = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[423])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = of
	in = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[175])))
	io = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[266])))
	ip = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[424])))
	ce = Fn6407(m, b+400, b+880, in, io, ip, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[425]))) = ce
	if ce == 0 {
		goto a
	}
	T = m.G1
	iq = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = is
	og = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[427])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = og
	it = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[175])))
	iu = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[428])))
	iv = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[429])))
	cf = Fn6407(m, b+392, b+880, it, iu, iv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[430]))) = cf
	if cf == 0 {
		goto a
	}
	ap = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = ix
	oh = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[432])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = oh
	iy = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[175])))
	iz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[433])))
	iA = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[434])))
	cg = Fn6407(m, b+384, b+880, iy, iz, iA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[435]))) = cg
	if cg == 0 {
		goto a
	}
	aq = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = iC
	oi = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[436])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = oi
	iD = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[175])))
	iE = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[437])))
	iF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[438])))
	ch = Fn6407(m, b+376, b+880, iD, iE, iF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[439]))) = ch
	if ch == 0 {
		goto a
	}
	h = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = iH
	iI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = iI
	iJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[175])))
	iP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[446])))
	iQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[447])))
	oj = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = oj
	ci = Fn6407(m, b+368, b+880, iO, iP, iQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[449]))) = ci
	if ci == 0 {
		goto a
	}
	x = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = iU
	ok = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[452])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = ok
	iV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[175])))
	iW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[453])))
	iX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[454])))
	cj = Fn6407(m, b+360, b+880, iV, iW, iX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[455]))) = cj
	if cj == 0 {
		goto a
	}
	U = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = i0
	ol = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[456])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = ol
	i1 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[175])))
	i2 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[266])))
	i3 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[457])))
	ck = Fn6407(m, b+352, b+880, i1, i2, i3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[458]))) = ck
	if ck == 0 {
		goto a
	}
	k = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[175])))
	jc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[463])))
	jd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[464])))
	om = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[465])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = om
	cl = Fn6407(m, b+344, b+880, jb, jc, jd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[466]))) = cl
	if cl == 0 {
		goto a
	}
	i = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = jk
	jl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = jl
	jm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[175])))
	jn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[473])))
	jo = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[474])))
	on = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[475])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = on
	cm = Fn6407(m, b+336, b+880, jm, jn, jo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[476]))) = cm
	if cm == 0 {
		goto a
	}
	ar = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = jp
	oo = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[461])))
	*(*int64)(unsafe.Add(a, uint32(b)+884)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[477])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = op
	jq = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[175])))
	jr = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[478])))
	js = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[479])))
	cn = Fn6407(m, b+328, b+880, jq, jr, js, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[480]))) = cn
	if cn == 0 {
		goto a
	}
	V = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[481])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = jv
	oq = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = oq
	jw = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[175])))
	jx = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[485])))
	jy = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[486])))
	co = Fn6407(m, b+320, b+880, jw, jx, jy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[487]))) = co
	if co == 0 {
		goto a
	}
	y = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = jC
	or = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[488])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = or
	jD = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[175])))
	jE = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[266])))
	jF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[489])))
	cp = Fn6407(m, b+312, b+880, jD, jE, jF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[490]))) = cp
	if cp == 0 {
		goto a
	}
	aZ = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = jG
	os = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[491])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = os
	jH = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[175])))
	jI = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[280])))
	jJ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[281])))
	cq = Fn6407(m, b+304, b+880, jH, jI, jJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[492]))) = cq
	if cq == 0 {
		goto a
	}
	z = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = jK
	jL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = jM
	jN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = jN
	ot = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[493])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ot
	jO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[175])))
	jP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[266])))
	jQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[489])))
	cr = Fn6407(m, b+296, b+880, jO, jP, jQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[494]))) = cr
	if cr == 0 {
		goto a
	}
	a0 = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = jR
	ou = *(*int64)(unsafe.Add(a, uint32(a0)+uint32(_consts[495])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ou
	jS = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[175])))
	jT = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[280])))
	jU = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[281])))
	cs = Fn6407(m, b+288, b+880, jS, jT, jU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[496]))) = cs
	if cs == 0 {
		goto a
	}
	p = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = jZ
	ov = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ov
	j0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[175])))
	j1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[498])))
	j2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[499])))
	ct = Fn6407(m, b+280, b+880, j0, j1, j2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[500]))) = ct
	if ct == 0 {
		goto a
	}
	A = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = j6
	ow = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[501])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ow
	j7 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[175])))
	j8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[266])))
	j9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[502])))
	cu = Fn6407(m, b+272, b+880, j7, j8, j9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[503]))) = cu
	if cu == 0 {
		goto a
	}
	a1 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ka
	ox = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[504])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ox
	kb = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[175])))
	kc = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[280])))
	kd = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[281])))
	cv = Fn6407(m, b+264, b+880, kb, kc, kd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[505]))) = cv
	if cv == 0 {
		goto a
	}
	B = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = kh
	oy = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[506])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = oy
	ki = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[175])))
	kj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[266])))
	kk = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[502])))
	cw = Fn6407(m, b+256, b+880, ki, kj, kk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[507]))) = cw
	if cw == 0 {
		goto a
	}
	a2 = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = kl
	oz = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[508])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = oz
	km = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[175])))
	kn = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[280])))
	ko = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[281])))
	cx = Fn6407(m, b+248, b+880, km, kn, ko, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[509]))) = cx
	if cx == 0 {
		goto a
	}
	C = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = kq
	kr = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = ks
	oA = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[510])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = oA
	kt = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[175])))
	ku = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[266])))
	kv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[511])))
	cy = Fn6407(m, b+240, b+880, kt, ku, kv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[512]))) = cy
	if cy == 0 {
		goto a
	}
	a3 = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = kw
	oB = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[513])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = oB
	kx = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[175])))
	ky = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[280])))
	kz = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[281])))
	cz = Fn6407(m, b+232, b+880, kx, ky, kz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[514]))) = cz
	if cz == 0 {
		goto a
	}
	D = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = kD
	oC = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[515])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = oC
	kE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[175])))
	kF = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[266])))
	kG = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[511])))
	cA = Fn6407(m, b+224, b+880, kE, kF, kG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[516]))) = cA
	if cA == 0 {
		goto a
	}
	a4 = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = kH
	oD = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[517])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = oD
	kI = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[175])))
	kJ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[280])))
	kK = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[281])))
	cB = Fn6407(m, b+216, b+880, kI, kJ, kK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[518]))) = cB
	if cB == 0 {
		goto a
	}
	as = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = kM
	oE = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[520])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = oE
	kN = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[175])))
	kO = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[521])))
	kP = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[522])))
	cC = Fn6407(m, b+208, b+880, kN, kO, kP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[523]))) = cC
	if cC == 0 {
		goto a
	}
	at = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = kR
	oF = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[524])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = oF
	kS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[175])))
	kT = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[525])))
	kU = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[526])))
	cD = Fn6407(m, b+200, b+880, kS, kT, kU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[527]))) = cD
	if cD == 0 {
		goto a
	}
	a5 = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = kV
	oG = *(*int64)(unsafe.Add(a, uint32(a5)+uint32(_consts[528])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = oG
	kW = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[175])))
	kX = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[529])))
	kY = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[530])))
	cE = Fn6407(m, b+192, b+880, kW, kX, kY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[531]))) = cE
	if cE == 0 {
		goto a
	}
	W = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = k1
	oH = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[533])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = oH
	k2 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[175])))
	k3 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[521])))
	k4 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[534])))
	cF = Fn6407(m, b+184, b+880, k2, k3, k4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[535]))) = cF
	if cF == 0 {
		goto a
	}
	au = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = k6
	oI = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[536])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = oI
	k7 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[175])))
	k8 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[525])))
	k9 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[537])))
	cG = Fn6407(m, b+176, b+880, k7, k8, k9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[538]))) = cG
	if cG == 0 {
		goto a
	}
	a6 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = la
	oJ = *(*int64)(unsafe.Add(a, uint32(a6)+uint32(_consts[539])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = oJ
	lb = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[175])))
	lc = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[529])))
	ld = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[540])))
	cH = Fn6407(m, b+168, b+880, lb, lc, ld, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[541]))) = cH
	if cH == 0 {
		goto a
	}
	X = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = lf
	lg = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = lg
	oK = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = oK
	lh = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[175])))
	li = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[521])))
	lj = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[543])))
	cI = Fn6407(m, b+160, b+880, lh, li, lj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[544]))) = cI
	if cI == 0 {
		goto a
	}
	av = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = ll
	oL = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[545])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = oL
	lm = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[175])))
	ln = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[525])))
	lo = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[546])))
	cJ = Fn6407(m, b+152, b+880, lm, ln, lo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[547]))) = cJ
	if cJ == 0 {
		goto a
	}
	a7 = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = lp
	oM = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[548])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = oM
	lq = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[175])))
	lr = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[529])))
	ls = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[540])))
	cK = Fn6407(m, b+144, b+880, lq, lr, ls, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[549]))) = cK
	if cK == 0 {
		goto a
	}
	E = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = lw
	oN = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[550])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = oN
	lx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[175])))
	ly = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[271])))
	lz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[551])))
	cL = Fn6407(m, b+136, b+880, lx, ly, lz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[552]))) = cL
	if cL == 0 {
		goto a
	}
	F = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = lA
	lB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = lD
	oO = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[553])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = oO
	lE = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[175])))
	lF = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[266])))
	lG = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[554])))
	cM = Fn6407(m, b+128, b+880, lE, lF, lG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[555]))) = cM
	if cM == 0 {
		goto a
	}
	Y = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = lJ
	oP = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[556])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = oP
	lK = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[175])))
	lL = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[521])))
	lM = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[557])))
	cN = Fn6407(m, b+120, b+880, lK, lL, lM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[558]))) = cN
	if cN == 0 {
		goto a
	}
	aw = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = lO
	oQ = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[559])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oQ
	lP = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[175])))
	lQ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[525])))
	lR = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[560])))
	cO = Fn6407(m, b+112, b+880, lP, lQ, lR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[561]))) = cO
	if cO == 0 {
		goto a
	}
	a8 = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = lS
	oR = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[562])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = oR
	lT = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[175])))
	lU = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[209])))
	lV = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[210])))
	cP = Fn6407(m, b+104, b+880, lT, lU, lV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[563]))) = cP
	if cP == 0 {
		goto a
	}
	G = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = lZ
	oS = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = oS
	l0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[175])))
	l1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[271])))
	l2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[551])))
	cQ = Fn6407(m, b+96, b+880, l0, l1, l2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[565]))) = cQ
	if cQ == 0 {
		goto a
	}
	H = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = l4
	l5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = l6
	oT = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[566])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oT
	l7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[175])))
	l8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[266])))
	l9 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[567])))
	cR = Fn6407(m, b+88, b+880, l7, l8, l9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[568]))) = cR
	if cR == 0 {
		goto a
	}
	Z = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[519])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = mc
	oU = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[569])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oU
	md = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[175])))
	me = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[570])))
	mf = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[571])))
	cS = Fn6407(m, b+80, b+880, md, me, mf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[572]))) = cS
	if cS == 0 {
		goto a
	}
	ax = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = mg
	mh = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = mh
	oV = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[573])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = oV
	mi = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[175])))
	mj = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[574])))
	mk = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[575])))
	cT = Fn6407(m, b+72, b+880, mi, mj, mk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[576]))) = cT
	if cT == 0 {
		goto a
	}
	a9 = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = ml
	oW = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[577])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = oW
	mm = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[175])))
	mn = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[209])))
	mo = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[210])))
	cU = Fn6407(m, b+64, b+880, mm, mn, mo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[578]))) = cU
	if cU == 0 {
		goto a
	}
	ay = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = mp
	mq = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = mq
	oX = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[579])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = oX
	mr = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[175])))
	ms = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[580])))
	mt = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[581])))
	cV = Fn6407(m, b+56, b+880, mr, ms, mt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[582]))) = cV
	if cV == 0 {
		goto a
	}
	q = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[583])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[584])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = my
	oY = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[585])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = oY
	mz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[175])))
	mA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[266])))
	mB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[586])))
	cW = Fn6407(m, b+48, b+880, mz, mA, mB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[587]))) = cW
	if cW == 0 {
		goto a
	}
	r = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[583])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = mD
	mE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[588])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[589])))
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = mG
	oZ = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[590])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = oZ
	mH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[175])))
	mI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[266])))
	mJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[591])))
	cX = Fn6407(m, b+40, b+880, mH, mI, mJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[592]))) = cX
	if cX == 0 {
		goto a
	}
	d = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[589])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = mL
	mM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[593])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = mN
	cY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+900)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+896)) = cY
	mO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+904)) = mO
	mP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[595])))
	*(*int32)(unsafe.Add(a, uint32(b)+908)) = mP
	mQ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[596])))
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[597])))
	*(*int32)(unsafe.Add(a, uint32(b)+916)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[598])))
	*(*int32)(unsafe.Add(a, uint32(b)+920)) = mS
	mT = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[584])))
	*(*int32)(unsafe.Add(a, uint32(b)+924)) = mT
	mU = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[599])))
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[600])))
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = mV
	o0 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[601])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o0
	o1 = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[602])))
	*(*int64)(unsafe.Add(a, uint32(b)+936)) = base.I64_rotl(o1, int64(32))
	mW = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	mX = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[603])))
	mY = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[604])))
	cZ = Fn6407(m, b+32, b+880, mW, mX, mY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[605]))) = cZ
	if cZ == 0 {
		goto a
	}
	az = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[606])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = m0
	o2 = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[607])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o2
	m1 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[175])))
	m2 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[608])))
	m3 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[609])))
	c0 = Fn6407(m, b+24, b+880, m1, m2, m3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[610]))) = c0
	if c0 == 0 {
		goto a
	}
	I = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = m4
	m5 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[583])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[611])))
	*(*int32)(unsafe.Add(a, uint32(b)+892)) = m7
	o3 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[612])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o3
	m8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[175])))
	m9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[266])))
	na = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[613])))
	c1 = Fn6407(m, b+16, b+880, m8, m9, na, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[614]))) = c1
	if c1 == 0 {
		goto a
	}
	aa = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[583])))
	*(*int32)(unsafe.Add(a, uint32(b)+884)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+888)) = nd
	o4 = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[615])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o4
	ne = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[175])))
	nf = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[266])))
	ng = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[616])))
	c2 = Fn6407(m, b+8, b+880, ne, nf, ng, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[617]))) = c2
	if c2 == 0 {
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c3 {
		ba = 0
		goto b
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c4
	bb = 0
	if c4 == bb {
		c7 = bb
		goto c
	}
	ba = bb
b:
	m.G0 = b + 944
	return ba
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ba = c7
	goto b
a:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c5 {
		ba = bd
		goto b
	}
	bc = -1
	c6 = c5 + bc
	*(*int32)(unsafe.Add(a, uint32(c))) = c6
	if c6 != 0 {
		ba = bc
		goto b
	}
	c7 = bc
	goto c
}
