//go:build !arm64 && !amd64

package p19

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p18"
	"unsafe"
)

func Fn1629(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aS, dA, b, ab, dB, dC, dD, aT, dE, q, aU, ac, n, I, ad, dF int32
	var L, dG, dH, dI, dJ, dK, N, aV, dL, aW, f, dM, dN, dO, dP, dQ int32
	var dR, dS, aX, ae, dT, dU, dV, aY, dW, dX, dY, af, dZ, d0, d1, o int32
	var d2, aZ, ag, a0, d3, O, d4, a1, a2, a3, a4, d5, d6, d7, J, B int32
	var d8, a5, a6, a7, d9, ea, eb, ec, ed, ee, ef, ah, eg, r, a8, a9 int32
	var eh, ba, bb, bc, bd, ei, ej, C, ai, ek, el, P, em, be, en, eo int32
	var ep, bf, bg, bh, bi, eq, er, es, et, D, w, A, aj, eu, ev, ew int32
	var bj, ex, d, Q, ey, ez, eA, eB, eC, R, bk, eD, bl, g, eE, ak int32
	var eF, eG, eH, bm, eI, e, al, eJ, eK, eL, bn, eM, h, bo, bp, bq int32
	var br, eN, bs, S, eO, eP, bt, bu, bv, bw, bx, am, by, bz, T, eQ int32
	var eR, eS, bA, bB, eT, eU, eV, eW, bC, bD, bE, bF, bG, bH, bI, eX int32
	var bJ, eY, bK, eZ, bL, an, e0, e1, e2, bM, bN, bO, bP, bQ, e3, e4 int32
	var e5, e6, e7, e8, e9, bR, bS, bT, bU, bV, bW, bX, bY, bZ, K, ao int32
	var b0, b1, b2, b3, b4, b5, b6, b7, ap, aq, b8, b9, i, ca, cb, fa int32
	var cc, cd, ce, fb, fc, cf, cg, ch, ci, fd, ar, fe, ff, fg, cj, as int32
	var fh, fi, fj, ck, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, cl, fu int32
	var cm, cn, at, fv, co, fw, fx, fy, cp, au, fz, fA, fB, cq, fC, fD int32
	var fE, fF, fG, fH, fI, fJ, fK, fL, cr, fM, cs, ct, av, fN, cu, fO int32
	var fP, fQ, cv, aw, fR, fS, fT, cw, fU, fV, fW, ax, fX, fY, fZ, f0 int32
	var ay, az, f1, f2, f3, cx, aA, f4, f5, f6, cy, f7, f8, f9, aB, ga int32
	var gb, gc, aC, aD, gd, ge, gf, cz, aE, gg, gh, gi, cA, gj, gk, gl int32
	var aF, gm, gn, gp, U, s, V, gq, E, gr, gs, cB, cC, gt, t, gu int32
	var gv, cD, gw, gx, gy, gz, gA, gB, gC, gD, W, cE, u, gE, F, gF int32
	var gG, cF, cG, gH, v, gI, gJ, cH, gK, gL, gM, gN, gO, gP, gQ, gR int32
	var cI, G, gS, c, aG, gT, gU, gV, cJ, gW, cK, gX, cL, gY, gZ, g0 int32
	var X, cM, cN, cO, g1, g2, g3, g4, g5, cP, cQ, aH, aI, aJ, aK, aL int32
	var g6, aM, g7, p, g8, g9, ha, cR, cS, hb, aN, hc, hd, he, aO, hf int32
	var hg, cT, hh, cU, cV, hi, hj, H, hk, hl, hm, cW, hn, cX, cY, ho int32
	var hp, aP, hq, hr, hs, ht, Y, hu, cZ, c0, c1, hv, hw, hx, hy, Z int32
	var hz, c2, c3, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, c4 int32
	var hM, hN, j, k, l, c5, hO, hP, hQ, aa, hR, c6, c7, c8, c9, hS int32
	var hT, hU, hV, da, db, dc, dd, x, y, z, de int32
	var hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib int64
	var ic, id, ie, ig, ih, ii, ij, ik, df, il, im, in, io, ip, iq, ir int64
	var is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH int64
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX int64
	var iY, iZ, i0, i1, aQ, dg, dh, di, i2, i3, i4, i5, i6, i7, i8, i9 int64
	var dj, dk, ja, jb, dl, dm, dn, do, dp, jc, jd, je, jf, jg, jh, ji int64
	var jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy int64
	var jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO int64
	var jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4 int64
	var j5, j6, j7, j8, j9, ka, dq, dr, ds, kb, kc, kd, ke, kf, kg, kh int64
	var ki, kj, kk, kl, aR, dt, du, dv, km, kn, ko, kp, kq, kr, ks, kt int64
	var ku, kv, kw, kx, dw, dx, dy, dz int64
	aS = 0
	dA = m.G0
	b = dA - 800
	m.G0 = b
	ab = m.G1
	hW = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = hW
	dB = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if dB != 2 {
		goto W
	}
	aT = ab + 501532
X:
	dE = *(*int32)(unsafe.Add(a, uint32(aT)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = aU
	ac = m.Env.PyDict_GetItemRef(m, q, dE, b+752)
	a = m.M
	if ac < aU {
		goto Y
	}
	if ac == 0 {
		goto Z
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+752))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 1
	if I == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	if I != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	ad = m.G1
	hX = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = hX
	dF = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if dF != 2 {
		goto aa
	}
	aX = ad + 499096
ab:
	ae = m.G1
	h4 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = h4
	dT = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if dT != 2 {
		goto ac
	}
	aY = ae + 499112
ad:
	dW = *(*int32)(unsafe.Add(a, uint32(aY)))
	dX = *(*int32)(unsafe.Add(a, uint32(aX)))
	Fn961(m, b+752, q, dX)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(b)+752))
	if dY != 1 {
		goto ae
	}
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = h8
af:
	ks = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kv
j:
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		goto r
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c9
	if c9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	kw = *(*int64)(unsafe.Add(a, uint32(b)+260))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = kw
	kx = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = kx
	hS = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(b)+248))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+252))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+256))
	da = hT
	db = hU
	dc = hV
ag:
	dw = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = dx
	dd = *(*int32)(unsafe.Add(a, uint32(b)+232))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dd
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dw
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dd
	x = da
	y = db
	z = dc
c:
	dy = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dz
	de = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = de
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = de
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = dz
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = dy
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 800
	return
W:
	dC = m.G1
	dD = Fn272(m, dC+501528, b+752)
	a = m.M
	aT = dD
	goto X
g:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cf
	jf = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = jf
	fd = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ci
	ar = m.G1
	jg = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = jg
	fe = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if fe != 2 {
		goto ah
	}
	cj = ar + 501708
ai:
	as = m.G1
	jh = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = jh
	fh = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if fh != 2 {
		goto aj
	}
	ck = as + 501548
ak:
	fk = *(*int32)(unsafe.Add(a, uint32(ck)))
	fl = *(*int32)(unsafe.Add(a, uint32(cj)))
	Fn1123(m, b+752, q, fl)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(b)+752))
	if fm != 1 {
		goto al
	}
	ji = *(*int64)(unsafe.Add(a, uint32(b)+764))
	*(*int64)(unsafe.Add(a, uint32(b)+724)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+772))
	*(*int64)(unsafe.Add(a, uint32(b)+732)) = jj
	jk = *(*int64)(unsafe.Add(a, uint32(b)+780))
	*(*int64)(unsafe.Add(a, uint32(b)+740)) = jk
	fn = *(*int32)(unsafe.Add(a, uint32(b)+788))
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(b)+760))
	cl = fo
am:
	jl = *(*int64)(unsafe.Add(a, uint32(b)+732))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jl
	jm = *(*int64)(unsafe.Add(a, uint32(b)+740))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jm
	fu = *(*int32)(unsafe.Add(a, uint32(b)+748))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fu
	c4 = cl
an:
	hM = *(*int32)(unsafe.Add(a, uint32(b)+728))
	hN = *(*int32)(unsafe.Add(a, uint32(b)+724))
	j = c4
	k = hN
	l = hM
e:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if c5 == -1 {
		x = j
		y = k
		z = l
		goto c
	}
	if c5 == 0 {
		goto ao
	}
	hO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	m.Env.Free(m, hO)
	a = m.M
ao:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if hP == 0 {
		goto ap
	}
	Fn1408(m, b+152)
	a = m.M
	x = j
	y = k
	z = l
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = n
	d5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+87)))
	*(*int32)(unsafe.Add(a, uint32(b)+656)) = b + 604
	if d6&16 != 0 {
		goto aq
	}
	d7 = m.G1
	J = m.Env.PyUnicode_FromStringAndSize(m, d7+210584, int32(7))
	a = m.M
	if J == 0 {
		goto ar
	}
	B = m.Env.PyObject_GetAttr(m, n, J)
	a = m.M
	if B != 0 {
		goto u
	}
	Fn286(m, b+752)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+752))
	if d8 == 0 {
		goto as
	}
	ic = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+624)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = ig
u:
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ba {
		goto v
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bb
	if bb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	if B != 0 {
		goto at
	}
	il = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = io
au:
	ej = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b)+744))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+740))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = base.I64_extend_i32_u(ej+123)<<32 | base.I64_extend_i32_u(b+656)
	el = m.G1
	Fn214(m, b+752, el+2778, b+680)
	a = m.M
	P = m.Env.Malloc(m, int32(12))
	a = m.M
	if P == 0 {
		goto av
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+760))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = em
	ip = *(*int64)(unsafe.Add(a, uint32(b)+752))
	*(*int64)(unsafe.Add(a, uint32(P))) = ip
	if ek == 0 {
		goto f
	}
	if ai == 0 {
		goto aw
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if be == 0 {
		goto ax
	}
	m.T0[be].(func(*base.Module, int32))(m, ai)
	a = m.M
ax:
	en = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if en == 0 {
		goto f
	}
	m.Env.Free(m, ai)
	a = m.M
f:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+276)) = uint8(bh)
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = P
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bi
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bi
	eq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = eq + 493424
h:
	ap = 1
	aq = *(*int32)(unsafe.Add(a, uint32(b)+604))
	b8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < b8 {
		i = ap
		goto b
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = b9
	if b9 != 0 {
		i = ap
		goto b
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	i = ap
b:
	if o == 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ca {
		goto k
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cb
	if cb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	jc = *(*int64)(unsafe.Add(a, uint32(b)+260))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jc
	jd = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jd
	fa = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fa
	cc = *(*int32)(unsafe.Add(a, uint32(b)+248))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if i != 0 {
		da = cc
		db = cd
		dc = ce
		goto ag
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+244))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fc
	je = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = je
	cf = cc
	cg = cd
	ch = ce
	ci = fb
	goto s
ay:
	Fn239(m, b+568)
	a = m.M
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+568))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d3
	O = b + 572
	h9 = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = h9
	ia = *(*int64)(unsafe.Add(a, uint32(O)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(O)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = ib
	d4 = *(*int32)(unsafe.Add(a, uint32(O)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d4
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto j
az:
	Fn193(m, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	cf = ac
	cg = aS
	ch = aS
	ci = -1
	goto s
aa:
	dR = m.G1
	dS = Fn272(m, dR+499092, b+752)
	a = m.M
	aX = dS
	goto ab
Y:
	L = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if L == 0 {
		goto aA
	}
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[2])))
	if dI == 2 {
		goto aB
	}
	Fn187(m, b+799)
	a = m.M
aB:
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[3])))
	if dH == dK {
		goto az
	}
	N = b + 528
	aV = 0
	dL = m.G0
	aW = 48
	f = dL - aW
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(aV)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(aV)
	dM = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(dM)
	Fn3039(m, f+36, f+47)
	a = m.M
	hY = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(N)+24)) = hY
	hZ = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(N)+16)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(N))) = h1
	m.G0 = f + aW
aC:
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+540))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+548))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h3
	dN = *(*int32)(unsafe.Add(a, uint32(b)+556))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(b)+528))
	dP = *(*int32)(unsafe.Add(a, uint32(b)+532))
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+536))
	x = dO
	y = dP
	z = dQ
	goto c
aA:
	Fn189(m, b+528)
	a = m.M
	goto aC
ac:
	dU = m.G1
	dV = Fn272(m, dU+499108, b+752)
	a = m.M
	aY = dV
	goto ad
ae:
	af = *(*int32)(unsafe.Add(a, uint32(b)+756))
	if l2 == 0 {
		o = af
		goto w
	}
	if af != 0 {
		o = af
		goto w
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn961(m, b+712, dZ, dW)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if d0 != 0 {
		goto af
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+716))
	o = d1
w:
	d2 = m.G1
	if o == 0 {
		a3 = d2 + 42959
		a4 = 10
		goto t
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = aZ
	ag = m.Env.PyUnicode_AsUTF8AndSize(m, o, b+752)
	a = m.M
	if ag == aZ {
		goto ay
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+752))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = 0
	a3 = ag
	a4 = a0
	goto t
l:
	m.Env.Free(m, w)
	a = m.M
	goto h
m:
	b2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b2 {
		goto x
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b3
	if b3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b6 {
		goto z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b7
	if b7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if A == 0 {
		goto h
	}
	goto l
A:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto B
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		goto C
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	if bX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		goto D
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	K = 0
	if bR == K {
		i = K
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+604))
	b0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < b0 {
		i = K
		goto b
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = b1
	if b1 != 0 {
		i = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	i = K
	goto b
aD:
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+692))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = e5
	jb = *(*int64)(unsafe.Add(a, uint32(b)+684))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = jb
	e6 = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = base.I64_extend_i32_u(e6+291)<<32 | base.I64_extend_i32_u(b+656)
	e7 = m.G1
	Fn973(m, b+616, e7+3861, b+672)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+656))
	if e8 < 1 {
		goto aE
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+660))
	m.Env.Free(m, e9)
	a = m.M
aE:
	dl = *(*int64)(unsafe.Add(a, uint32(b)+616))
	*(*int64)(unsafe.Add(a, uint32(b)+716)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(b)+624))
	*(*int64)(unsafe.Add(a, uint32(b)+724)) = dm
	dn = *(*int64)(unsafe.Add(a, uint32(b)+632))
	*(*int64)(unsafe.Add(a, uint32(b)+732)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(b)+640))
	*(*int64)(unsafe.Add(a, uint32(b)+740)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = do
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 1
	goto m
aF:
	Fn193(m, Q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn2746(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aj = m.G1
	iq = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = iq
	eu = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if eu != 2 {
		goto aG
	}
	bj = aj + 501876
aH:
	ex = *(*int32)(unsafe.Add(a, uint32(bj)))
	d = m.Env.PyImport_Import(m, ex)
	a = m.M
	if d != 0 {
		goto aI
	}
	Q = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if Q == 0 {
		goto aJ
	}
	ey = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[2])))
	if eA == 2 {
		goto aK
	}
	Fn187(m, b+799)
	a = m.M
aK:
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[3])))
	if ez == eC {
		goto aF
	}
	R = b + 760
	bk = 0
	eD = m.G0
	bl = 48
	g = eD - bl
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(bk)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(bk)
	eE = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(eE)
	Fn3039(m, g+36, g+47)
	a = m.M
	ir = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(R)+24)) = ir
	is = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = is
	it = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = it
	iu = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(R))) = iu
	m.G0 = g + bl
	iv = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = iv
	iw = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = iw
	ix = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ix
	iy = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = iy
aL:
	iz = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iz
	iA = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iA
	iB = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iB
	iC = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iC
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 1
	if A != 0 {
		goto l
	}
	goto h
aM:
	ah = m.G1
	eg = m.G0
	r = eg - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(r))) = ah + 461777
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ah + 495332
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b + 799
	a8 = m.G2
	df = 32
	a9 = 8
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = base.I64_extend_i32_u(a8+28)<<(uint(df)%64) | base.I64_extend_i32_u(r+a9)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = base.I64_extend_i32_u(a8+a9)<<(uint(df)%64) | base.I64_extend_i32_u(r)
	eh = m.G1
	Fn217(m, eh+3518, r+16, ah+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn189(m, b+616)
	a = m.M
	goto u
ar:
	ef = m.G1
	Fn167(m, ef+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = 4294967296
	a6 = m.Env.PyObject_Str(m, n)
	a = m.M
	if a6 != 0 {
		goto aN
	}
	Fn239(m, b+760)
	a = m.M
	ih = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = ik
	a7 = 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = a7
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(b)+604))
	eb = Fn422(m, ea, b+712, b+680, d9+517956)
	a = m.M
	if eb != 0 {
		goto aM
	}
	ec = *(*int32)(unsafe.Add(a, uint32(b)+688))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+684))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+680))
	D = ec
	w = ed
	A = ee
	goto E
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+716)) = a6
	a7 = a5
	goto aO
aP:
	er = *(*int32)(unsafe.Add(a, uint32(b)+724))
	es = *(*int32)(unsafe.Add(a, uint32(b)+720))
	et = *(*int32)(unsafe.Add(a, uint32(b)+716))
	D = er
	w = es
	A = et
	goto E
at:
	Fn431(m, b+712, B)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if ei != 1 {
		goto aP
	}
	goto au
aw:
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[14])))
	if !(0 < ep) {
		Fn224(m, C)
		a = m.M
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto f
aG:
	ev = m.G1
	ew = Fn272(m, ev+501872, b+752)
	a = m.M
	bj = ew
	goto aH
aI:
	ak = m.G1
	iD = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = iD
	eF = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if eF != 2 {
		goto aQ
	}
	bm = ak + 501908
aR:
	eI = *(*int32)(unsafe.Add(a, uint32(bm)))
	e = m.Env.PyObject_GetAttr(m, d, eI)
	a = m.M
	if e != 0 {
		goto aS
	}
	Fn286(m, b+752)
	a = m.M
	iE = *(*int64)(unsafe.Add(a, uint32(b)+752))
	if iE != 1 {
		goto aT
	}
	iF = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = iF
	iG = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = iG
	iH = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iH
	iI = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = iI
aU:
	iJ = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iJ
	iK = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iK
	iL = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iL
	iM = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iM
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 1
n:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto G
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if A != 0 {
		goto l
	}
	goto h
aJ:
	Fn189(m, b+712)
	a = m.M
	goto aL
aQ:
	eG = m.G1
	eH = Fn272(m, eG+501904, b+752)
	a = m.M
	bm = eH
	goto aR
aV:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+604))
	bs = m.Env.PyObject_IsInstance(m, eN, h)
	a = m.M
	if -1 < bs {
		goto aW
	}
	Fn286(m, b+752)
	a = m.M
	iX = *(*int64)(unsafe.Add(a, uint32(b)+752))
	if iX != 1 {
		goto aX
	}
	iY = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = iY
	iZ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+696)) = iZ
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = i0
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = i1
aY:
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+734)) = aQ
	dg = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+622)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+630)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+638)) = aQ
	di = *(*int64)(unsafe.Add(a, uint32(b)+704))
	*(*int64)(unsafe.Add(a, uint32(b)+646)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aQ
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = dh
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 1
	goto m
aS:
	al = m.G1
	iN = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = iN
	eJ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if eJ != 2 {
		goto aZ
	}
	bn = al + 501892
a0:
	eM = *(*int32)(unsafe.Add(a, uint32(bn)))
	h = m.Env.PyObject_GetAttr(m, d, eM)
	a = m.M
	if h != 0 {
		goto aV
	}
	Fn286(m, b+752)
	a = m.M
	iO = *(*int64)(unsafe.Add(a, uint32(b)+752))
	if iO != 1 {
		goto a1
	}
	iP = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = iP
	iQ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = iQ
	iR = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = iR
	iS = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = iS
a2:
	iT = *(*int64)(unsafe.Add(a, uint32(b)+712))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = iT
	iU = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = iU
	iV = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = iV
	iW = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = iW
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 1
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto n
aT:
	Fn189(m, b+712)
	a = m.M
	goto aU
aZ:
	eK = m.G1
	eL = Fn272(m, eK+501888, b+752)
	a = m.M
	bn = eL
	goto a0
a1:
	Fn189(m, b+712)
	a = m.M
	goto a2
aW:
	if bs == 1 {
		goto a3
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+608))
	eO = *(*int32)(unsafe.Add(a, uint32(b)+612))
	switch eO + -9 {
	case 0:
		goto a4
	case 1:
		goto a5
	default:
	}
H:
	eT = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = base.I64_extend_i32_u(eT+8)<<32 | base.I64_extend_i32_u(b+608)
	eU = m.G1
	Fn973(m, b+248, eU+2975, b+752)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 1
	goto m
aX:
	Fn189(m, b+680)
	a = m.M
	goto aY
I:
	e3 = m.G1
	e4 = 0
	*(*uint8)(unsafe.Add(a, uint32(e3)+uint32(_consts[19]))) = uint8(e4)
	ja = *(*int64)(unsafe.Add(a, uint32(bO)+8))
	bR = 1
	dp = ja
	bS = bP
	bT = bQ
	goto A
a6:
	eY = m.G1
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(eY)+uint32(_consts[19]))) = uint8(bK)
	Fn1716(m, b+680, w, D)
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+680))
	if eZ == bK {
		goto aD
	}
	dj = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+712)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+760)) = dk
	*(*int64)(unsafe.Add(a, uint32(b)+752)) = dj
	Fn1713(m)
	a = m.M
	bL = b + 712
	Fn1289(m, bL, w, D)
	a = m.M
	an = Fn1717(m, bL, b+752)
	a = m.M
	e0 = *(*int32)(unsafe.Add(a, uint32(an)))
	Fn1715(m, b+8, e0)
	a = m.M
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(an)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN + 1
	if bN <= -1 {
		goto g
	}
	bO = an
	bP = e1
	bQ = e2
	goto I
a7:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+604))
	Fn400(m, b+752, eV, e)
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(b)+752))
	if eW != 1 {
		goto a8
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i9
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 1
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto J
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bE {
		goto K
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bF
	if bF != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		goto L
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	bI = 1
	if A == 0 {
		i = bI
		goto b
	}
	m.Env.Free(m, w)
	a = m.M
	i = bI
	goto b
a4:
	i4 = *(*int64)(unsafe.Add(a, uint32(S)))
	i5 = int64(*(*uint8)(unsafe.Add(a, uint32(S+8))))
	if i4^8227353519048653168|(i5^101) == 0 {
		goto a7
	}
	goto H
a5:
	i2 = *(*int64)(unsafe.Add(a, uint32(S)))
	i3 = int64(*(*uint16)(unsafe.Add(a, uint32(S+8))))
	if i2^7450486698107172210|(i3^30821) != 0 {
		goto H
	}
	Fn1713(m)
	a = m.M
	T = Fn1714(m, w, D)
	a = m.M
	if T == 0 {
		goto a6
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(T)))
	Fn1715(m, b+16, eQ)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB + 1
	if 0 <= bB {
		bO = T
		bP = eR
		bQ = eS
		goto I
	}
	goto g
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = A
	eP = *(*int32)(unsafe.Add(a, uint32(b)+604))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = eP
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto M
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	am = 0
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		i = am
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		i = am
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = am
	goto b
a8:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+756))
	bJ = 0
	bR = bJ
	dp = 0
	bS = eX
	bT = bJ
	goto A
ah:
	ff = m.G1
	fg = Fn272(m, ff+501704, b+752)
	a = m.M
	cj = fg
	goto ai
aj:
	fi = m.G1
	fj = Fn272(m, fi+501544, b+752)
	a = m.M
	ck = fj
	goto ak
O:
	at = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(b)+720))
	co = *(*int32)(unsafe.Add(a, uint32(b)+716))
	jn = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = jn
	fw = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if fw != 2 {
		goto a9
	}
	cp = at + 501564
ba:
	au = m.G1
	jo = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = jo
	fz = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if fz != 2 {
		goto bb
	}
	cq = au + 501580
bc:
	fC = *(*int32)(unsafe.Add(a, uint32(cq)))
	fD = *(*int32)(unsafe.Add(a, uint32(cp)))
	Fn1123(m, b+752, q, fD)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(b)+752))
	if fE != 1 {
		goto bd
	}
	jp = *(*int64)(unsafe.Add(a, uint32(b)+764))
	*(*int64)(unsafe.Add(a, uint32(b)+724)) = jp
	jq = *(*int64)(unsafe.Add(a, uint32(b)+772))
	*(*int64)(unsafe.Add(a, uint32(b)+732)) = jq
	jr = *(*int64)(unsafe.Add(a, uint32(b)+780))
	*(*int64)(unsafe.Add(a, uint32(b)+740)) = jr
	fF = *(*int32)(unsafe.Add(a, uint32(b)+788))
	*(*int32)(unsafe.Add(a, uint32(b)+748)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(b)+760))
	cr = fG
be:
	js = *(*int64)(unsafe.Add(a, uint32(b)+732))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = js
	jt = *(*int64)(unsafe.Add(a, uint32(b)+740))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jt
	fM = *(*int32)(unsafe.Add(a, uint32(b)+748))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fM
	c4 = cr
	goto an
P:
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	goto O
al:
	fp = *(*int32)(unsafe.Add(a, uint32(b)+756))
	if fp == 1 {
		fq = *(*int32)(unsafe.Add(a, uint32(b)+760))
		*(*int32)(unsafe.Add(a, uint32(b)+716)) = 1
		cm = b + 720
		cn = fq
		goto P
	}
	if l2 == 0 {
		cm = b + 712 | 4
		cn = 0
		goto P
	}
	fr = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1123(m, b+712, fr, fk)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if fs != 1 {
		goto O
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+720))
	cl = ft
	goto am
a9:
	fx = m.G1
	fy = Fn272(m, fx+501560, b+752)
	a = m.M
	cp = fy
	goto ba
bb:
	fA = m.G1
	fB = Fn272(m, fA+501576, b+752)
	a = m.M
	cq = fB
	goto bc
Q:
	av = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(b)+720))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+716))
	ju = *(*int64)(unsafe.Add(a, uint32(av)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = ju
	fO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if fO != 2 {
		goto bf
	}
	cv = av + 501596
bg:
	aw = m.G1
	jv = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = jv
	fR = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if fR != 2 {
		goto bh
	}
	cw = aw + 501612
bi:
	fU = *(*int32)(unsafe.Add(a, uint32(cw)))
	fV = *(*int32)(unsafe.Add(a, uint32(cv)))
	Fn971(m, b+752, q, fV)
	a = m.M
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+752)))
	if fW != 1 {
		goto bj
	}
	jw = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jw
	jx = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = jx
	jy = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jy
	jz = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jz
bk:
	kq = *(*int64)(unsafe.Add(a, uint32(b)+300))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(b)+308))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kr
	hI = *(*int32)(unsafe.Add(a, uint32(b)+316))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	hK = *(*int32)(unsafe.Add(a, uint32(b)+292))
	hL = *(*int32)(unsafe.Add(a, uint32(b)+288))
	j = hL
	k = hK
	l = hJ
	goto e
R:
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	goto Q
bd:
	fH = *(*int32)(unsafe.Add(a, uint32(b)+756))
	if fH == 1 {
		fI = *(*int32)(unsafe.Add(a, uint32(b)+760))
		*(*int32)(unsafe.Add(a, uint32(b)+716)) = 1
		cs = b + 720
		ct = fI
		goto R
	}
	if l2 == 0 {
		cs = b + 712 | 4
		ct = 0
		goto R
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn1123(m, b+712, fJ, fC)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(b)+712))
	if fK != 1 {
		goto Q
	}
	fL = *(*int32)(unsafe.Add(a, uint32(b)+720))
	cr = fL
	goto be
bf:
	fP = m.G1
	fQ = Fn272(m, fP+501592, b+752)
	a = m.M
	cv = fQ
	goto bg
bh:
	fS = m.G1
	fT = Fn272(m, fS+501608, b+752)
	a = m.M
	cw = fT
	goto bi
bj:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+753)))
	if l2 == 0 {
		goto bl
	}
	if ax&255 == 2 {
		goto bm
	}
bl:
	fX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+280)) = uint8(fX)
	*(*uint8)(unsafe.Add(a, uint32(b)+281)) = uint8(ax)
	ay = ax
bn:
	az = m.G1
	jA = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = jA
	f1 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if f1 != 2 {
		goto bo
	}
	cx = az + 501628
bp:
	aA = m.G1
	jB = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = jB
	f4 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if f4 != 2 {
		goto bq
	}
	cy = aA + 501644
br:
	f7 = *(*int32)(unsafe.Add(a, uint32(cy)))
	f8 = *(*int32)(unsafe.Add(a, uint32(cx)))
	Fn971(m, b+752, q, f8)
	a = m.M
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+752)))
	if f9 != 1 {
		goto bs
	}
	jC = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jC
	jD = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jD
	jE = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jE
	jF = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jF
bt:
	ko = *(*int64)(unsafe.Add(a, uint32(b)+340))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+348))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kp
	hE = *(*int32)(unsafe.Add(a, uint32(b)+356))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(b)+336))
	hG = *(*int32)(unsafe.Add(a, uint32(b)+332))
	hH = *(*int32)(unsafe.Add(a, uint32(b)+328))
	j = hH
	k = hG
	l = hF
	goto e
bm:
	fY = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, b+280, fY, fU)
	a = m.M
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+280)))
	if fZ != 0 {
		goto bk
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+281)))
	ay = f0
	goto bn
bo:
	f2 = m.G1
	f3 = Fn272(m, f2+501624, b+752)
	a = m.M
	cx = f3
	goto bp
bq:
	f5 = m.G1
	f6 = Fn272(m, f5+501640, b+752)
	a = m.M
	cy = f6
	goto br
bs:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+753)))
	if l2 == 0 {
		goto bu
	}
	if aB&255 == 2 {
		goto bv
	}
bu:
	*(*uint8)(unsafe.Add(a, uint32(b)+321)) = uint8(aB)
	aC = aB
bw:
	aD = m.G1
	jG = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = jG
	gd = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if gd != 2 {
		goto bx
	}
	cz = aD + 501660
by:
	aE = m.G1
	jH = *(*int64)(unsafe.Add(a, uint32(aE)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = jH
	gg = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if gg != 2 {
		goto bz
	}
	cA = aE + 501676
bA:
	gj = *(*int32)(unsafe.Add(a, uint32(cA)))
	gk = *(*int32)(unsafe.Add(a, uint32(cz)))
	Fn971(m, b+752, q, gk)
	a = m.M
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(b)+752)))
	if gl != 1 {
		goto bB
	}
	jI = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jI
	jJ = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jJ
	jK = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jK
	jL = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jL
bC:
	km = *(*int64)(unsafe.Add(a, uint32(b)+380))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+388))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = kn
	hA = *(*int32)(unsafe.Add(a, uint32(b)+396))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(b)+376))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+372))
	hD = *(*int32)(unsafe.Add(a, uint32(b)+368))
	j = hD
	k = hC
	l = hB
	goto e
bv:
	ga = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, b+320, ga, f7)
	a = m.M
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+320)))
	if gb != 0 {
		goto bt
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+321)))
	aC = gc
	goto bw
bx:
	ge = m.G1
	gf = Fn272(m, ge+501656, b+752)
	a = m.M
	cz = gf
	goto by
bz:
	gh = m.G1
	gi = Fn272(m, gh+501672, b+752)
	a = m.M
	cA = gi
	goto bA
bB:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+753)))
	if l2 == 0 {
		U = aF
		goto S
	}
	if aF&255 != 2 {
		U = aF
		goto S
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, b+360, gm, gj)
	a = m.M
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+360)))
	if gn != 0 {
		goto bC
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+361)))
	U = gp
S:
	s = b + 400
	V = m.G1
	gq = m.G0
	E = gq - 16
	m.G0 = E
	jM = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(E)+4)) = jM
	gr = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(E))) = E + 15
	if gr != 2 {
		goto bD
	}
	cB = V + 501692
bE:
	m.G0 = E + 16
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	gt = m.G0
	t = gt - 48
	m.G0 = t
	Fn971(m, t+8, q, cC)
	a = m.M
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(t)+8)))
	if gu != 1 {
		goto bF
	}
	jN = *(*int64)(unsafe.Add(a, uint32(t)+40))
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = jN
	jO = *(*int64)(unsafe.Add(a, uint32(t)+32))
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = jO
	jP = *(*int64)(unsafe.Add(a, uint32(t)+24))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = jP
	jQ = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = jQ
	gv = 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(gv)
o:
	m.G0 = t + 48
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+400)))
	if gz != 1 {
		goto bG
	}
	jR = *(*int64)(unsafe.Add(a, uint32(b)+420))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jR
	jS = *(*int64)(unsafe.Add(a, uint32(b)+428))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jS
	gA = *(*int32)(unsafe.Add(a, uint32(b)+436))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(b)+416))
	gC = *(*int32)(unsafe.Add(a, uint32(b)+412))
	gD = *(*int32)(unsafe.Add(a, uint32(b)+408))
	j = gD
	k = gC
	l = gB
	goto e
bD:
	gs = Fn272(m, V+501688, E)
	a = m.M
	cB = gs
	goto bE
bF:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if cD != 2 {
		gw = 0
		*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(gw)
		*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(cD)
		goto o
	}
	if l2 != 0 {
		gx = *(*int32)(unsafe.Add(a, uint32(l2)))
		Fn971(m, s, gx, cC)
		a = m.M
		goto o
	}
	gy = 512
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(gy)
	goto o
bG:
	W = m.G1
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+401)))
	u = b + 440
	gE = m.G0
	F = gE - 16
	m.G0 = F
	jT = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = jT
	gF = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(F))) = F + 15
	if gF != 2 {
		goto bH
	}
	cF = W + 501724
bI:
	m.G0 = F + 16
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	gH = m.G0
	v = gH - 48
	m.G0 = v
	Fn971(m, v+8, q, cG)
	a = m.M
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if gI != 1 {
		goto bJ
	}
	jU = *(*int64)(unsafe.Add(a, uint32(v)+40))
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = jU
	jV = *(*int64)(unsafe.Add(a, uint32(v)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = jV
	jW = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = jW
	jX = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = jX
	gJ = 1
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(gJ)
p:
	m.G0 = v + 48
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+440)))
	if gN != 1 {
		goto bK
	}
	jY = *(*int64)(unsafe.Add(a, uint32(b)+460))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = jY
	jZ = *(*int64)(unsafe.Add(a, uint32(b)+468))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = jZ
	gO = *(*int32)(unsafe.Add(a, uint32(b)+476))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(b)+456))
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+452))
	gR = *(*int32)(unsafe.Add(a, uint32(b)+448))
	j = gR
	k = gQ
	l = gP
	goto e
bH:
	gG = Fn272(m, W+501720, F)
	a = m.M
	cF = gG
	goto bI
bJ:
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if cH != 2 {
		gK = 0
		*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(gK)
		*(*uint8)(unsafe.Add(a, uint32(u)+1)) = uint8(cH)
		goto p
	}
	if l2 != 0 {
		gL = *(*int32)(unsafe.Add(a, uint32(l2)))
		Fn971(m, u, gL, cG)
		a = m.M
		goto p
	}
	gM = 512
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(gM)
	goto p
bK:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+441)))
	G = b + 480
	gS = m.G0
	c = gS - 96
	m.G0 = c
	aG = m.G1
	j0 = *(*int64)(unsafe.Add(a, uint32(aG)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = j0
	gT = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c + 95
	if gT != 2 {
		goto bL
	}
	cJ = aG + 502348
bM:
	gW = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	Fn971(m, c+48, gW, cK)
	a = m.M
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if gX != 1 {
		goto bN
	}
	j1 = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = j1
	j2 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j2
	j3 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j3
	j4 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j4
bO:
	j5 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(G)+32)) = j5
	j6 = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = j6
	j7 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = j7
	j8 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = j8
	cO = 1
bP:
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(cO)
	m.G0 = c + 96
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+480)))
	if g1 != 1 {
		goto bQ
	}
	j9 = *(*int64)(unsafe.Add(a, uint32(b)+500))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j9
	ka = *(*int64)(unsafe.Add(a, uint32(b)+508))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ka
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+516))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+488))
	j = g5
	k = g4
	l = g3
	goto e
bL:
	gU = m.G1
	gV = Fn272(m, gU+502344, c+48)
	a = m.M
	cJ = gV
	goto bM
bN:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if cL != 2 {
		X = cL
		goto T
	}
	if l2 == 0 {
		X = 2
		goto T
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, c+8, gY, cK)
	a = m.M
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if gZ != 0 {
		goto bO
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	X = g0
T:
	cM = 0
	if X&255 == 2 {
		goto bR
	}
	cN = X
bS:
	*(*uint8)(unsafe.Add(a, uint32(G)+1)) = uint8(cN)
	cO = cM
	goto bP
bR:
	cN = cM
	goto bS
bQ:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+140))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(b)+148))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(b)+156))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ds
	cP = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cP
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+481)))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cP
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ds
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dr
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dq
	if cI&255 == 2 {
		goto bT
	}
	aH = cI
bU:
	*(*uint8)(unsafe.Add(a, uint32(b)+137)) = uint8(aH)
	if cE == 2 {
		goto bV
	}
	aI = cE
bW:
	*(*uint8)(unsafe.Add(a, uint32(b)+136)) = uint8(aI)
	if U&255 == 2 {
		goto bX
	}
	aJ = U
bY:
	*(*uint8)(unsafe.Add(a, uint32(b)+135)) = uint8(aJ)
	if aC&255 == 2 {
		goto bZ
	}
	aK = aC
b0:
	*(*uint8)(unsafe.Add(a, uint32(b)+134)) = uint8(aK)
	if ay&255 == 2 {
		goto b1
	}
	aL = ay
b2:
	*(*uint8)(unsafe.Add(a, uint32(b)+133)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint32(b)+132)) = uint8(cQ)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fv
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fN
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cu
	if cu != 0 {
		goto d
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if g6 != -1 {
		goto d
	}
	if co != 0 {
		goto d
	}
	if aL&1 != 0 {
		goto d
	}
	if aK&1 != 0 {
		goto d
	}
	if aJ&1 != 0 {
		goto d
	}
	if aH&1 != 0 {
		goto d
	}
	if aI&1 != 0 {
		goto b3
	}
	aM = m.G1
	kb = *(*int64)(unsafe.Add(a, uint32(aM)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+756)) = kb
	g7 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = b + 799
	if g7 != 2 {
		goto b4
	}
	cR = aM + 502348
b5:
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	Fn971(m, b+752, q, cS)
	a = m.M
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+752)))
	if hb != 1 {
		goto b6
	}
	ki = *(*int64)(unsafe.Add(a, uint32(b)+784))
	*(*int64)(unsafe.Add(a, uint32(b)+744)) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(b)+776))
	*(*int64)(unsafe.Add(a, uint32(b)+736)) = kj
	kk = *(*int64)(unsafe.Add(a, uint32(b)+768))
	*(*int64)(unsafe.Add(a, uint32(b)+728)) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(b)+760))
	*(*int64)(unsafe.Add(a, uint32(b)+720)) = kl
b7:
	aR = *(*int64)(unsafe.Add(a, uint32(b)+744))
	*(*int64)(unsafe.Add(a, uint32(b)+590)) = aR
	dt = *(*int64)(unsafe.Add(a, uint32(b)+720))
	*(*int64)(unsafe.Add(a, uint32(b)+486)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(b)+728))
	*(*int64)(unsafe.Add(a, uint32(b)+494)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(b)+736))
	*(*int64)(unsafe.Add(a, uint32(b)+502)) = dv
	*(*int64)(unsafe.Add(a, uint32(b)+510)) = aR
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aR
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = dv
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = du
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = dt
	c1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = c1
	hv = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch hv + c1 {
	case 0:
		goto a
	case 1:
		goto b8
	default:
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m.Env.Free(m, hw)
	a = m.M
b8:
	hx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if hx == 0 {
		goto b9
	}
	Fn1408(m, b+116)
	a = m.M
	goto a
bT:
	aH = 0
	goto bU
bV:
	aI = 0
	goto bW
bX:
	aJ = 0
	goto bY
bZ:
	aK = 0
	goto b0
b1:
	aL = 0
	goto b2
U:
	hs = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if hs == 0 {
		goto ca
	}
	Fn1408(m, b+116)
	a = m.M
	goto a
cb:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m.Env.Free(m, hr)
	a = m.M
	goto U
cc:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	Fn2746(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aP
	hq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	switch hq + 1 {
	case 0:
		goto a
	case 1:
		goto U
	default:
		goto cb
	}
ce:
	hl = m.G1
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(hl)+uint32(_consts[42]))))
	if hm == 3 {
		goto cf
	}
	cW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = cW + 500064
	Fn1056(m, cW+500068, b+752)
	a = m.M
cf:
	hn = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[43])))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cY + 1
	if cY < 0 {
		goto g
	}
	ho = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[43])))
	aP = hp
	goto q
b3:
	H = m.Env.Malloc(m, int32(112))
	a = m.M
	if H == 0 {
		goto cc
	}
	hk = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+13)) = uint8(hk)
	*(*uint8)(unsafe.Add(a, uint32(H)+12)) = uint8(cQ)
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 12
	*(*int64)(unsafe.Add(a, uint32(H))) = 4294967297
	aP = H
	goto q
b4:
	g9 = m.G1
	ha = Fn272(m, g9+502344, b+752)
	a = m.M
	cR = ha
	goto b5
d:
	p = m.Env.Malloc(m, int32(112))
	a = m.M
	if p == 0 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 13
	*(*int64)(unsafe.Add(a, uint32(p))) = 4294967297
	kc = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = kc
	kd = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(p)+20)) = kd
	ke = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(p)+28)) = ke
	kf = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(p)+36)) = kf
	kg = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(p)+44)) = kg
	kh = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(p)+52)) = kh
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(p)+60)) = g8
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
b6:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+753)))
	if l2 == 0 {
		aO = aN
		goto V
	}
	if aN&255 != 2 {
		aO = aN
		goto V
	}
	hc = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, b+712, hc, cS)
	a = m.M
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+712)))
	if hd != 0 {
		goto b7
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(b)+713)))
	aO = he
V:
	if aO&1 != 0 {
		goto ce
	}
	hf = m.G1
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+uint32(_consts[44]))))
	if hg == 3 {
		goto cg
	}
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = cT + 500056
	Fn1056(m, cT+500060, b+752)
	a = m.M
cg:
	hh = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[45])))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cV + 1
	if cV < 0 {
		goto g
	}
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[45])))
	aP = hj
	goto q
ca:
	ht = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[14])))
	if !(0 < hu) {
		Fn224(m, Y)
		a = m.M
		goto a
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cZ {
		goto a
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0
	if c0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto a
b9:
	hy = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[14])))
	if !(0 < hz) {
		Fn224(m, Z)
		a = m.M
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c2 {
		goto a
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c3
	if c3 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto a
ap:
	hQ = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+156))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[14])))
	if !(0 < hR) {
		Fn224(m, aa)
		a = m.M
		x = j
		y = k
		z = l
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < c6 {
		x = j
		y = k
		z = l
		goto c
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = c7
	if c7 != 0 {
		x = j
		y = k
		z = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	x = j
	y = k
	z = l
	goto c
}
func Fn1834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aO, dZ, b, ct, aP, d0, aQ, cu, aR, d1, d2, aT, cv, bb, cw, bC int32
	var bc, bD, aU, bd, cx, d3, d4, d5, cy, bE, d6, aJ, bF, cz, bG, cA int32
	var d7, cB, bH, bI, d8, d9, ea, eb, bJ, ec, be, ed, ee, cC, cD, bf int32
	var bK, aV, bg, bL, bh, cE, ef, cF, bM, eg, aK, bN, cG, bO, cH, eh int32
	var cI, bP, bQ, ei, ej, ek, el, cJ, bR, em, bi, en, eo, cK, bS, aW int32
	var aX, aY, ep, cL, aL, bj, cM, cN, cO, cP, eq, cQ, er, bT, es, et int32
	var eu, cR, ev, aM, cS, bU, cT, cU, cV, ew, ex, cW, ey, cX, cY, ez int32
	var bV, bW, cZ, bX, bY, bZ, c0, c1, c2, bk, aZ, b0, c3, b1, eA, b2 int32
	var eB, b3, c4, eC, c5, eD, b4, b5, b6, b7, bl, b8, c6, c7, c8, a0 int32
	var eE, c9, eF, b9, eG, eH, eI, da, eJ, aN, db, eK, eL, dc, eM, ca int32
	var eN, cb, cc, bm, bn, cd, ce, dd, de, df, bo, a1, bp, dg, cf, eO int32
	var aS, dh, di, eP, eQ, eR, a2, dj, ag, a3, dk, a4, dl, dm, dn, do int32
	var eS, bq, dp, dq, eT, dr, a5, ds, dt, eU, du, eV, dv, dw, dx, dy int32
	var dz, cg, ch, ci, dA, dB, dC, dD, cj, br, eW, eX, dE, eY, eZ int32
	var dF, e0, e1, e2, ck, dG, e3, a6, a7, c, d, e, f, g, h, i int64
	var H, ah, I, bs, dH, J, ai, dI, K, aj, r, L, bt, ak, bu, dJ int64
	var N, al, dK, O, am, s, an, P, ao, Q, ap, t, aq, R, ar, S int64
	var as, u, at, cl, e4, dL, dM, bv, e5, e6, cm, e7, e8, e9, cn, fa int64
	var dN, fb, a8, a9, j, k, l, n, o, p, q, T, au, U, bw, dO int64
	var V, av, dP, W, aw, v, X, bx, ax, by, dQ, Y, ay, dR, Z, az int64
	var w, aA, aa, aB, ab, aC, x, aD, ac, aE, ad, aF, y, aG, bz, fc int64
	var dS, dT, bA, co, fd, fe, cp, ff, fg, fh, ae, z, A, B, C, D int64
	var E, F, aH, G, af, aI, dU, dV, cq, dW, ba, fi, cr, fj, cs, fk int64
	var dX, dY, bB, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw int64
	_, _, _, _ = d2, ez, eN, eR
	aO = 0
	dZ = m.G0
	b = dZ - 624
	m.G0 = b
	ct = *(*int32)(unsafe.Add(a, uint32(l3)))
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	if aP|d0 == aO {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = ct + 1
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+100))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	dF = *(*int64)(unsafe.Add(a, uint32(l1)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = d1
	d2 = base.B2i32(1 < uint32(aR))
	if 1 < uint32(aR) {
		goto j
	}
	aT = aR
k:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aT
	if 1 < uint32(aR) {
		goto l
	}
	cv = cu
m:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cv
	if 1 < uint32(aR) {
		goto n
	}
	bb = 0
o:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bb
	cw = base.I32_wrap_i64(dF)
	if aT == 0 {
		aW = aQ
		aX = aO
		aY = aO
		goto a
	}
	if uint32(bb) < 2 {
		goto p
	}
	bC = aQ * 12
	bc = 0
	bD = aT + -1
	aU = aQ
q:
	bd = cw + bc
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bd+8))))
	if cx == 0 {
		aW = aU
		aX = bC
		aY = aO
		goto a
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(bd)))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(bd+11))))
	*(*uint8)(unsafe.Add(a, uint32(b)+98)) = uint8(d3)
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(bd+9))))
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(d4)
	d5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aU != d5 {
		goto c
	}
	cy = bD + 1
	if cy != 0 {
		goto r
	}
	bE = -1
s:
	d6 = m.G0
	aJ = d6 - 16
	m.G0 = aJ
	bF = bE + aU
	if uint32(bE) <= uint32(bF) {
		goto t
	}
	cz = 0
	Fn257(m, cz, cz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aT = cu
	goto k
l:
	cv = 0
	goto m
n:
	bb = aR
	goto o
a:
	if uint32(bb) < 2 {
		cL = aW
		goto u
	}
	m.Env.Free(m, cw)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cL = ep
u:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bj != 0 {
		goto v
	}
	cN = 0
	cO = aX
	cP = aY
w:
	e2 = *(*int64)(unsafe.Add(a, uint32(aL)))
	eq = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[46])))
	if cQ != 0 {
		bT = cQ
		goto x
	}
	er = Fn267(m)
	a = m.M
	bT = er
x:
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(bT)))
	cR = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[47])))
	if cR != 0 {
		aM = cR
		goto y
	}
	ev = Fn268(m)
	a = m.M
	aM = ev
y:
	cS = 8
	bU = aL + cS
	cT = 1
	cU = aL + bj + cT
	ck = (e2 ^ -1) & -9187201950435737472
	cV = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(et)+12))
	ex = m.T0[ew].(func(*base.Module, int32) int32)(m, eu)
	a = m.M
	dG = *(*int64)(unsafe.Add(a, uint32(cV)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dG
	e3 = *(*int64)(unsafe.Add(a, uint32(cV)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b))) = e3
	a6 = *(*int64)(unsafe.Add(a, uint32(aM+cS)))
	a7 = a6 ^ base.I64_extend_i32_u(ex)
	c = 56
	d = 65280
	e = 40
	f = 16711680
	g = 24
	h = 4278190080
	i = 8
	H = -6364136223846793006
	ah = (a7<<(uint(c)%64) | a7&d<<(uint(e)%64) | (a7&f<<(uint(g)%64) | a7&h<<(uint(i)%64)) | (int64(uint64(a6)>>(uint(i)%64))&h | int64(uint64(a6)>>(uint(g)%64))&f | (int64(uint64(a6)>>(uint(e)%64))&d | int64(uint64(a6)>>(uint(c)%64))))) * H
	I = 3278503208170049880
	bs = ah<<(uint(c)%64) | ah&d<<(uint(e)%64) | (ah&f<<(uint(g)%64) | ah&h<<(uint(i)%64)) | (int64(uint64(ah)>>(uint(i)%64))&h | int64(uint64(ah)>>(uint(g)%64))&f | (int64(uint64(ah)>>(uint(e)%64))&d | int64(uint64(ah)>>(uint(c)%64)))) ^ a7*I
	dH = *(*int64)(unsafe.Add(a, uint32(aM)+56))
	J = bs ^ dH
	ai = (J<<(uint(c)%64) | J&d<<(uint(e)%64) | (J&f<<(uint(g)%64) | J&h<<(uint(i)%64)) | (int64(uint64(J)>>(uint(i)%64))&h | int64(uint64(J)>>(uint(g)%64))&f | (int64(uint64(J)>>(uint(e)%64))&d | int64(uint64(J)>>(uint(c)%64))))) * H
	dI = *(*int64)(unsafe.Add(a, uint32(aM)+32))
	K = J*I ^ (ai<<(uint(c)%64) | ai&d<<(uint(e)%64) | (ai&f<<(uint(g)%64) | ai&h<<(uint(i)%64)) | (int64(uint64(ai)>>(uint(i)%64))&h | int64(uint64(ai)>>(uint(g)%64))&f | (int64(uint64(ai)>>(uint(e)%64))&d | int64(uint64(ai)>>(uint(c)%64))))) ^ dI
	aj = (K<<(uint(c)%64) | K&d<<(uint(e)%64) | (K&f<<(uint(g)%64) | K&h<<(uint(i)%64)) | (int64(uint64(K)>>(uint(i)%64))&h | int64(uint64(K)>>(uint(g)%64))&f | (int64(uint64(K)>>(uint(e)%64))&d | int64(uint64(K)>>(uint(c)%64))))) * H
	r = aj<<(uint(c)%64) | aj&d<<(uint(e)%64) | (aj&f<<(uint(g)%64) | aj&h<<(uint(i)%64)) | (int64(uint64(aj)>>(uint(i)%64))&h | int64(uint64(aj)>>(uint(g)%64))&f | (int64(uint64(aj)>>(uint(e)%64))&d | int64(uint64(aj)>>(uint(c)%64)))) ^ K*I
	L = *(*int64)(unsafe.Add(a, uint32(aM)))
	bt = L ^ -1
	ak = (r<<(uint(c)%64) | r&d<<(uint(e)%64) | (r&f<<(uint(g)%64) | r&h<<(uint(i)%64)) | (int64(uint64(r)>>(uint(i)%64))&h | int64(uint64(r)>>(uint(g)%64))&f | (int64(uint64(r)>>(uint(e)%64))&d | int64(uint64(r)>>(uint(c)%64))))) * bt
	bu = L<<(uint(c)%64) | L&d<<(uint(e)%64) | (L&f<<(uint(g)%64) | L&h<<(uint(i)%64)) | (int64(uint64(L)>>(uint(i)%64))&h | int64(uint64(L)>>(uint(g)%64))&f | (int64(uint64(L)>>(uint(e)%64))&d | int64(uint64(L)>>(uint(c)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_rotl(ak<<(uint(c)%64)|ak&d<<(uint(e)%64)|(ak&f<<(uint(g)%64)|ak&h<<(uint(i)%64))|(int64(uint64(ak)>>(uint(i)%64))&h|int64(uint64(ak)>>(uint(g)%64))&f|(int64(uint64(ak)>>(uint(e)%64))&d|int64(uint64(ak)>>(uint(c)%64))))^r*bu, r)
	dJ = *(*int64)(unsafe.Add(a, uint32(aM)+48))
	N = bs ^ dJ
	al = (N<<(uint(c)%64) | N&d<<(uint(e)%64) | (N&f<<(uint(g)%64) | N&h<<(uint(i)%64)) | (int64(uint64(N)>>(uint(i)%64))&h | int64(uint64(N)>>(uint(g)%64))&f | (int64(uint64(N)>>(uint(e)%64))&d | int64(uint64(N)>>(uint(c)%64))))) * H
	dK = *(*int64)(unsafe.Add(a, uint32(aM)+40))
	O = N*I ^ (al<<(uint(c)%64) | al&d<<(uint(e)%64) | (al&f<<(uint(g)%64) | al&h<<(uint(i)%64)) | (int64(uint64(al)>>(uint(i)%64))&h | int64(uint64(al)>>(uint(g)%64))&f | (int64(uint64(al)>>(uint(e)%64))&d | int64(uint64(al)>>(uint(c)%64))))) ^ dK
	am = (O<<(uint(c)%64) | O&d<<(uint(e)%64) | (O&f<<(uint(g)%64) | O&h<<(uint(i)%64)) | (int64(uint64(O)>>(uint(i)%64))&h | int64(uint64(O)>>(uint(g)%64))&f | (int64(uint64(O)>>(uint(e)%64))&d | int64(uint64(O)>>(uint(c)%64))))) * H
	s = am<<(uint(c)%64) | am&d<<(uint(e)%64) | (am&f<<(uint(g)%64) | am&h<<(uint(i)%64)) | (int64(uint64(am)>>(uint(i)%64))&h | int64(uint64(am)>>(uint(g)%64))&f | (int64(uint64(am)>>(uint(e)%64))&d | int64(uint64(am)>>(uint(c)%64)))) ^ O*I
	an = (s<<(uint(c)%64) | s&d<<(uint(e)%64) | (s&f<<(uint(g)%64) | s&h<<(uint(i)%64)) | (int64(uint64(s)>>(uint(i)%64))&h | int64(uint64(s)>>(uint(g)%64))&f | (int64(uint64(s)>>(uint(e)%64))&d | int64(uint64(s)>>(uint(c)%64))))) * bt
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_rotl(an<<(uint(c)%64)|an&d<<(uint(e)%64)|(an&f<<(uint(g)%64)|an&h<<(uint(i)%64))|(int64(uint64(an)>>(uint(i)%64))&h|int64(uint64(an)>>(uint(g)%64))&f|(int64(uint64(an)>>(uint(e)%64))&d|int64(uint64(an)>>(uint(c)%64))))^s*bu, s)
	P = bs ^ dK
	ao = (P<<(uint(c)%64) | P&d<<(uint(e)%64) | (P&f<<(uint(g)%64) | P&h<<(uint(i)%64)) | (int64(uint64(P)>>(uint(i)%64))&h | int64(uint64(P)>>(uint(g)%64))&f | (int64(uint64(P)>>(uint(e)%64))&d | int64(uint64(P)>>(uint(c)%64))))) * H
	Q = dH ^ (P*I ^ (ao<<(uint(c)%64) | ao&d<<(uint(e)%64) | (ao&f<<(uint(g)%64) | ao&h<<(uint(i)%64)) | (int64(uint64(ao)>>(uint(i)%64))&h | int64(uint64(ao)>>(uint(g)%64))&f | (int64(uint64(ao)>>(uint(e)%64))&d | int64(uint64(ao)>>(uint(c)%64))))))
	ap = (Q<<(uint(c)%64) | Q&d<<(uint(e)%64) | (Q&f<<(uint(g)%64) | Q&h<<(uint(i)%64)) | (int64(uint64(Q)>>(uint(i)%64))&h | int64(uint64(Q)>>(uint(g)%64))&f | (int64(uint64(Q)>>(uint(e)%64))&d | int64(uint64(Q)>>(uint(c)%64))))) * H
	t = ap<<(uint(c)%64) | ap&d<<(uint(e)%64) | (ap&f<<(uint(g)%64) | ap&h<<(uint(i)%64)) | (int64(uint64(ap)>>(uint(i)%64))&h | int64(uint64(ap)>>(uint(g)%64))&f | (int64(uint64(ap)>>(uint(e)%64))&d | int64(uint64(ap)>>(uint(c)%64)))) ^ Q*I
	aq = (t<<(uint(c)%64) | t&d<<(uint(e)%64) | (t&f<<(uint(g)%64) | t&h<<(uint(i)%64)) | (int64(uint64(t)>>(uint(i)%64))&h | int64(uint64(t)>>(uint(g)%64))&f | (int64(uint64(t)>>(uint(e)%64))&d | int64(uint64(t)>>(uint(c)%64))))) * bt
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(aq<<(uint(c)%64)|aq&d<<(uint(e)%64)|(aq&f<<(uint(g)%64)|aq&h<<(uint(i)%64))|(int64(uint64(aq)>>(uint(i)%64))&h|int64(uint64(aq)>>(uint(g)%64))&f|(int64(uint64(aq)>>(uint(e)%64))&d|int64(uint64(aq)>>(uint(c)%64))))^t*bu, t)
	R = bs ^ dI
	ar = (R<<(uint(c)%64) | R&d<<(uint(e)%64) | (R&f<<(uint(g)%64) | R&h<<(uint(i)%64)) | (int64(uint64(R)>>(uint(i)%64))&h | int64(uint64(R)>>(uint(g)%64))&f | (int64(uint64(R)>>(uint(e)%64))&d | int64(uint64(R)>>(uint(c)%64))))) * H
	S = dJ ^ (R*I ^ (ar<<(uint(c)%64) | ar&d<<(uint(e)%64) | (ar&f<<(uint(g)%64) | ar&h<<(uint(i)%64)) | (int64(uint64(ar)>>(uint(i)%64))&h | int64(uint64(ar)>>(uint(g)%64))&f | (int64(uint64(ar)>>(uint(e)%64))&d | int64(uint64(ar)>>(uint(c)%64))))))
	as = (S<<(uint(c)%64) | S&d<<(uint(e)%64) | (S&f<<(uint(g)%64) | S&h<<(uint(i)%64)) | (int64(uint64(S)>>(uint(i)%64))&h | int64(uint64(S)>>(uint(g)%64))&f | (int64(uint64(S)>>(uint(e)%64))&d | int64(uint64(S)>>(uint(c)%64))))) * H
	u = as<<(uint(c)%64) | as&d<<(uint(e)%64) | (as&f<<(uint(g)%64) | as&h<<(uint(i)%64)) | (int64(uint64(as)>>(uint(i)%64))&h | int64(uint64(as)>>(uint(g)%64))&f | (int64(uint64(as)>>(uint(e)%64))&d | int64(uint64(as)>>(uint(c)%64)))) ^ S*I
	at = (u<<(uint(c)%64) | u&d<<(uint(e)%64) | (u&f<<(uint(g)%64) | u&h<<(uint(i)%64)) | (int64(uint64(u)>>(uint(i)%64))&h | int64(uint64(u)>>(uint(g)%64))&f | (int64(uint64(u)>>(uint(e)%64))&d | int64(uint64(u)>>(uint(c)%64))))) * bt
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_rotl(at<<(uint(c)%64)|at&d<<(uint(e)%64)|(at&f<<(uint(g)%64)|at&h<<(uint(i)%64))|(int64(uint64(at)>>(uint(i)%64))&h|int64(uint64(at)>>(uint(g)%64))&f|(int64(uint64(at)>>(uint(e)%64))&d|int64(uint64(at)>>(uint(c)%64))))^u*bu, u)
	cW = 0
	ey = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ey != 0 {
		goto z
	}
	cX = cW
A:
	cY = aP - cX
	if uint32(cY) <= uint32(base.I32_wrap_i64(dG)) {
		goto B
	}
	ez = Fn1833(m, b, cY, b+16)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ck
	if aP == 0 {
		b4 = bU
		b5 = aL
		b6 = cW
		cn = ck
		b7 = cU
		goto d
	}
	bV = b + 112
	bW = b + 604
	cZ = aP
	bX = bU
	bY = aL
	cl = ck
C:
	if cl != 0 {
		bk = bX
		aZ = bY
		bv = cl
		goto D
	}
	bZ = bX
	c0 = bY
E:
	c1 = bZ + 8
	c2 = c0 + -1088
	e4 = *(*int64)(unsafe.Add(a, uint32(bZ)))
	dL = -9187201950435737472
	dM = e4 & dL
	if dM == dL {
		bZ = c1
		c0 = c2
		goto E
	}
	bk = c1
	aZ = c2
	bv = dM ^ -9187201950435737472
D:
	b0 = aZ + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(bv)))>>3))*136
	base.MemoryCopy(m, b+368, b0+-136, int32(112))
	c3 = *(*int32)(unsafe.Add(a, uint32(b0+-24)))
	b1 = b0 + -20
	eA = *(*int32)(unsafe.Add(a, uint32(b1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eA
	e5 = *(*int64)(unsafe.Add(a, uint32(b1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b1)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e6
	b2 = cZ + -1
	cm = (bv + -1) & bv
	if c3 != 2 {
		goto F
	}
	b4 = bk
	b5 = aZ
	b6 = b2
	cn = cm
	b7 = bV
d:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b4
	Fn1836(m, b+48)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if b8 != 0 {
		goto G
	}
	c7 = 1
	c8 = aO
H:
	fa = *(*int64)(unsafe.Add(a, uint32(bl)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	eE = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[46])))
	if c9 != 0 {
		b9 = c9
		goto I
	}
	eF = Fn267(m)
	a = m.M
	b9 = eF
I:
	eG = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(b9)))
	da = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[47])))
	if da != 0 {
		aN = da
		goto J
	}
	eJ = Fn268(m)
	a = m.M
	aN = eJ
J:
	db = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	eL = m.T0[eK].(func(*base.Module, int32) int32)(m, eI)
	a = m.M
	dN = *(*int64)(unsafe.Add(a, uint32(db)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dN
	fb = *(*int64)(unsafe.Add(a, uint32(db)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fb
	a8 = *(*int64)(unsafe.Add(a, uint32(aN+8)))
	a9 = a8 ^ base.I64_extend_i32_u(eL)
	j = 56
	k = 65280
	l = 40
	n = 16711680
	o = 24
	p = 4278190080
	q = 8
	T = -6364136223846793006
	au = (a9<<(uint(j)%64) | a9&k<<(uint(l)%64) | (a9&n<<(uint(o)%64) | a9&p<<(uint(q)%64)) | (int64(uint64(a8)>>(uint(q)%64))&p | int64(uint64(a8)>>(uint(o)%64))&n | (int64(uint64(a8)>>(uint(l)%64))&k | int64(uint64(a8)>>(uint(j)%64))))) * T
	U = 3278503208170049880
	bw = au<<(uint(j)%64) | au&k<<(uint(l)%64) | (au&n<<(uint(o)%64) | au&p<<(uint(q)%64)) | (int64(uint64(au)>>(uint(q)%64))&p | int64(uint64(au)>>(uint(o)%64))&n | (int64(uint64(au)>>(uint(l)%64))&k | int64(uint64(au)>>(uint(j)%64)))) ^ a9*U
	dO = *(*int64)(unsafe.Add(a, uint32(aN)+56))
	V = bw ^ dO
	av = (V<<(uint(j)%64) | V&k<<(uint(l)%64) | (V&n<<(uint(o)%64) | V&p<<(uint(q)%64)) | (int64(uint64(V)>>(uint(q)%64))&p | int64(uint64(V)>>(uint(o)%64))&n | (int64(uint64(V)>>(uint(l)%64))&k | int64(uint64(V)>>(uint(j)%64))))) * T
	dP = *(*int64)(unsafe.Add(a, uint32(aN)+32))
	W = V*U ^ (av<<(uint(j)%64) | av&k<<(uint(l)%64) | (av&n<<(uint(o)%64) | av&p<<(uint(q)%64)) | (int64(uint64(av)>>(uint(q)%64))&p | int64(uint64(av)>>(uint(o)%64))&n | (int64(uint64(av)>>(uint(l)%64))&k | int64(uint64(av)>>(uint(j)%64))))) ^ dP
	aw = (W<<(uint(j)%64) | W&k<<(uint(l)%64) | (W&n<<(uint(o)%64) | W&p<<(uint(q)%64)) | (int64(uint64(W)>>(uint(q)%64))&p | int64(uint64(W)>>(uint(o)%64))&n | (int64(uint64(W)>>(uint(l)%64))&k | int64(uint64(W)>>(uint(j)%64))))) * T
	v = aw<<(uint(j)%64) | aw&k<<(uint(l)%64) | (aw&n<<(uint(o)%64) | aw&p<<(uint(q)%64)) | (int64(uint64(aw)>>(uint(q)%64))&p | int64(uint64(aw)>>(uint(o)%64))&n | (int64(uint64(aw)>>(uint(l)%64))&k | int64(uint64(aw)>>(uint(j)%64)))) ^ W*U
	X = *(*int64)(unsafe.Add(a, uint32(aN)))
	bx = X ^ -1
	ax = (v<<(uint(j)%64) | v&k<<(uint(l)%64) | (v&n<<(uint(o)%64) | v&p<<(uint(q)%64)) | (int64(uint64(v)>>(uint(q)%64))&p | int64(uint64(v)>>(uint(o)%64))&n | (int64(uint64(v)>>(uint(l)%64))&k | int64(uint64(v)>>(uint(j)%64))))) * bx
	by = X<<(uint(j)%64) | X&k<<(uint(l)%64) | (X&n<<(uint(o)%64) | X&p<<(uint(q)%64)) | (int64(uint64(X)>>(uint(q)%64))&p | int64(uint64(X)>>(uint(o)%64))&n | (int64(uint64(X)>>(uint(l)%64))&k | int64(uint64(X)>>(uint(j)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_rotl(ax<<(uint(j)%64)|ax&k<<(uint(l)%64)|(ax&n<<(uint(o)%64)|ax&p<<(uint(q)%64))|(int64(uint64(ax)>>(uint(q)%64))&p|int64(uint64(ax)>>(uint(o)%64))&n|(int64(uint64(ax)>>(uint(l)%64))&k|int64(uint64(ax)>>(uint(j)%64))))^v*by, v)
	dQ = *(*int64)(unsafe.Add(a, uint32(aN)+48))
	Y = bw ^ dQ
	ay = (Y<<(uint(j)%64) | Y&k<<(uint(l)%64) | (Y&n<<(uint(o)%64) | Y&p<<(uint(q)%64)) | (int64(uint64(Y)>>(uint(q)%64))&p | int64(uint64(Y)>>(uint(o)%64))&n | (int64(uint64(Y)>>(uint(l)%64))&k | int64(uint64(Y)>>(uint(j)%64))))) * T
	dR = *(*int64)(unsafe.Add(a, uint32(aN)+40))
	Z = Y*U ^ (ay<<(uint(j)%64) | ay&k<<(uint(l)%64) | (ay&n<<(uint(o)%64) | ay&p<<(uint(q)%64)) | (int64(uint64(ay)>>(uint(q)%64))&p | int64(uint64(ay)>>(uint(o)%64))&n | (int64(uint64(ay)>>(uint(l)%64))&k | int64(uint64(ay)>>(uint(j)%64))))) ^ dR
	az = (Z<<(uint(j)%64) | Z&k<<(uint(l)%64) | (Z&n<<(uint(o)%64) | Z&p<<(uint(q)%64)) | (int64(uint64(Z)>>(uint(q)%64))&p | int64(uint64(Z)>>(uint(o)%64))&n | (int64(uint64(Z)>>(uint(l)%64))&k | int64(uint64(Z)>>(uint(j)%64))))) * T
	w = az<<(uint(j)%64) | az&k<<(uint(l)%64) | (az&n<<(uint(o)%64) | az&p<<(uint(q)%64)) | (int64(uint64(az)>>(uint(q)%64))&p | int64(uint64(az)>>(uint(o)%64))&n | (int64(uint64(az)>>(uint(l)%64))&k | int64(uint64(az)>>(uint(j)%64)))) ^ Z*U
	aA = (w<<(uint(j)%64) | w&k<<(uint(l)%64) | (w&n<<(uint(o)%64) | w&p<<(uint(q)%64)) | (int64(uint64(w)>>(uint(q)%64))&p | int64(uint64(w)>>(uint(o)%64))&n | (int64(uint64(w)>>(uint(l)%64))&k | int64(uint64(w)>>(uint(j)%64))))) * bx
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_rotl(aA<<(uint(j)%64)|aA&k<<(uint(l)%64)|(aA&n<<(uint(o)%64)|aA&p<<(uint(q)%64))|(int64(uint64(aA)>>(uint(q)%64))&p|int64(uint64(aA)>>(uint(o)%64))&n|(int64(uint64(aA)>>(uint(l)%64))&k|int64(uint64(aA)>>(uint(j)%64))))^w*by, w)
	aa = bw ^ dR
	aB = (aa<<(uint(j)%64) | aa&k<<(uint(l)%64) | (aa&n<<(uint(o)%64) | aa&p<<(uint(q)%64)) | (int64(uint64(aa)>>(uint(q)%64))&p | int64(uint64(aa)>>(uint(o)%64))&n | (int64(uint64(aa)>>(uint(l)%64))&k | int64(uint64(aa)>>(uint(j)%64))))) * T
	ab = dO ^ (aa*U ^ (aB<<(uint(j)%64) | aB&k<<(uint(l)%64) | (aB&n<<(uint(o)%64) | aB&p<<(uint(q)%64)) | (int64(uint64(aB)>>(uint(q)%64))&p | int64(uint64(aB)>>(uint(o)%64))&n | (int64(uint64(aB)>>(uint(l)%64))&k | int64(uint64(aB)>>(uint(j)%64))))))
	aC = (ab<<(uint(j)%64) | ab&k<<(uint(l)%64) | (ab&n<<(uint(o)%64) | ab&p<<(uint(q)%64)) | (int64(uint64(ab)>>(uint(q)%64))&p | int64(uint64(ab)>>(uint(o)%64))&n | (int64(uint64(ab)>>(uint(l)%64))&k | int64(uint64(ab)>>(uint(j)%64))))) * T
	x = aC<<(uint(j)%64) | aC&k<<(uint(l)%64) | (aC&n<<(uint(o)%64) | aC&p<<(uint(q)%64)) | (int64(uint64(aC)>>(uint(q)%64))&p | int64(uint64(aC)>>(uint(o)%64))&n | (int64(uint64(aC)>>(uint(l)%64))&k | int64(uint64(aC)>>(uint(j)%64)))) ^ ab*U
	aD = (x<<(uint(j)%64) | x&k<<(uint(l)%64) | (x&n<<(uint(o)%64) | x&p<<(uint(q)%64)) | (int64(uint64(x)>>(uint(q)%64))&p | int64(uint64(x)>>(uint(o)%64))&n | (int64(uint64(x)>>(uint(l)%64))&k | int64(uint64(x)>>(uint(j)%64))))) * bx
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_rotl(aD<<(uint(j)%64)|aD&k<<(uint(l)%64)|(aD&n<<(uint(o)%64)|aD&p<<(uint(q)%64))|(int64(uint64(aD)>>(uint(q)%64))&p|int64(uint64(aD)>>(uint(o)%64))&n|(int64(uint64(aD)>>(uint(l)%64))&k|int64(uint64(aD)>>(uint(j)%64))))^x*by, x)
	ac = bw ^ dP
	aE = (ac<<(uint(j)%64) | ac&k<<(uint(l)%64) | (ac&n<<(uint(o)%64) | ac&p<<(uint(q)%64)) | (int64(uint64(ac)>>(uint(q)%64))&p | int64(uint64(ac)>>(uint(o)%64))&n | (int64(uint64(ac)>>(uint(l)%64))&k | int64(uint64(ac)>>(uint(j)%64))))) * T
	ad = dQ ^ (ac*U ^ (aE<<(uint(j)%64) | aE&k<<(uint(l)%64) | (aE&n<<(uint(o)%64) | aE&p<<(uint(q)%64)) | (int64(uint64(aE)>>(uint(q)%64))&p | int64(uint64(aE)>>(uint(o)%64))&n | (int64(uint64(aE)>>(uint(l)%64))&k | int64(uint64(aE)>>(uint(j)%64))))))
	aF = (ad<<(uint(j)%64) | ad&k<<(uint(l)%64) | (ad&n<<(uint(o)%64) | ad&p<<(uint(q)%64)) | (int64(uint64(ad)>>(uint(q)%64))&p | int64(uint64(ad)>>(uint(o)%64))&n | (int64(uint64(ad)>>(uint(l)%64))&k | int64(uint64(ad)>>(uint(j)%64))))) * T
	y = aF<<(uint(j)%64) | aF&k<<(uint(l)%64) | (aF&n<<(uint(o)%64) | aF&p<<(uint(q)%64)) | (int64(uint64(aF)>>(uint(q)%64))&p | int64(uint64(aF)>>(uint(o)%64))&n | (int64(uint64(aF)>>(uint(l)%64))&k | int64(uint64(aF)>>(uint(j)%64)))) ^ ad*U
	aG = (y<<(uint(j)%64) | y&k<<(uint(l)%64) | (y&n<<(uint(o)%64) | y&p<<(uint(q)%64)) | (int64(uint64(y)>>(uint(q)%64))&p | int64(uint64(y)>>(uint(o)%64))&n | (int64(uint64(y)>>(uint(l)%64))&k | int64(uint64(y)>>(uint(j)%64))))) * bx
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_rotl(aG<<(uint(j)%64)|aG&k<<(uint(l)%64)|(aG&n<<(uint(o)%64)|aG&p<<(uint(q)%64))|(int64(uint64(aG)>>(uint(q)%64))&p|int64(uint64(aG)>>(uint(o)%64))&n|(int64(uint64(aG)>>(uint(l)%64))&k|int64(uint64(aG)>>(uint(j)%64))))^y*by, y)
	dc = 1
	eM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if eM != 0 {
		goto K
	}
	ca = a0
L:
	if uint32(ca) <= uint32(base.I32_wrap_i64(dN)) {
		goto M
	}
	eN = Fn1845(m, b+48, ca, b+64)
	a = m.M
M:
	if a0 == 0 {
		goto b
	}
	cb = b + 332
	cc = a0
	bm = bl + 8
	bn = bl
	cd = b7
	bz = (fa ^ -1) & -9187201950435737472
e:
	if bz != 0 {
		bo = bm
		a1 = bn
		bA = bz
		goto N
	}
	ce = bm
	dd = bn
O:
	de = ce + 8
	df = dd + -1024
	fc = *(*int64)(unsafe.Add(a, uint32(ce)))
	dS = -9187201950435737472
	dT = fc & dS
	if dT == dS {
		ce = de
		dd = df
		goto O
	}
	bo = de
	a1 = df
	bA = dT ^ -9187201950435737472
N:
	bp = a1 - base.I32_wrap_i64(base.I64_ctz(bA))<<4&1920
	co = *(*int64)(unsafe.Add(a, uint32(bp+-128)))
	base.MemoryCopy(m, b+504, bp+-120, int32(96))
	dg = *(*int32)(unsafe.Add(a, uint32(bp+-24)))
	cf = bp + -20
	eO = *(*int32)(unsafe.Add(a, uint32(cf)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eO
	fd = *(*int64)(unsafe.Add(a, uint32(cf)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(cf)))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fe
	aS = cc + -1
	cp = (bA + -1) & bA
	if dg == 2 {
		goto P
	}
	dh = b + 232
	di = 96
	base.MemoryCopy(m, dh, b+504, di)
	eP = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(cb)+16)) = eP
	ff = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(cb)+8)) = ff
	fg = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(cb))) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dg
	Fn1834(m, b+di, dh, l2, l3)
	a = m.M
	fh = *(*int64)(unsafe.Add(a, uint32(b)+72))
	ae = fh ^ co
	z = 56
	A = 65280
	B = 40
	C = 16711680
	D = 24
	E = 4278190080
	F = 8
	aH = (ae<<(uint(z)%64) | ae&A<<(uint(B)%64) | (ae&C<<(uint(D)%64) | ae&E<<(uint(F)%64)) | (int64(uint64(ae)>>(uint(F)%64))&E | int64(uint64(ae)>>(uint(D)%64))&C | (int64(uint64(ae)>>(uint(B)%64))&A | int64(uint64(ae)>>(uint(z)%64))))) * -6364136223846793006
	G = aH<<(uint(z)%64) | aH&A<<(uint(B)%64) | (aH&C<<(uint(D)%64) | aH&E<<(uint(F)%64)) | (int64(uint64(aH)>>(uint(F)%64))&E | int64(uint64(aH)>>(uint(D)%64))&C | (int64(uint64(aH)>>(uint(B)%64))&A | int64(uint64(aH)>>(uint(z)%64)))) ^ ae*3278503208170049880
	af = *(*int64)(unsafe.Add(a, uint32(b)+64))
	aI = (G<<(uint(z)%64) | G&A<<(uint(B)%64) | (G&C<<(uint(D)%64) | G&E<<(uint(F)%64)) | (int64(uint64(G)>>(uint(F)%64))&E | int64(uint64(G)>>(uint(D)%64))&C | (int64(uint64(G)>>(uint(B)%64))&A | int64(uint64(G)>>(uint(z)%64))))) * (af ^ -1)
	dU = base.I64_rotl(aI<<(uint(z)%64)|aI&A<<(uint(B)%64)|(aI&C<<(uint(D)%64)|aI&E<<(uint(F)%64))|(int64(uint64(aI)>>(uint(F)%64))&E|int64(uint64(aI)>>(uint(D)%64))&C|(int64(uint64(aI)>>(uint(B)%64))&A|int64(uint64(aI)>>(uint(z)%64))))^G*(af<<(uint(z)%64)|af&A<<(uint(B)%64)|(af&C<<(uint(D)%64)|af&E<<(uint(F)%64))|(int64(uint64(af)>>(uint(F)%64))&E|int64(uint64(af)>>(uint(D)%64))&C|(int64(uint64(af)>>(uint(B)%64))&A|int64(uint64(af)>>(uint(z)%64))))), G)
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if eQ != 0 {
		goto Q
	}
	eR = Fn1845(m, b+48, 1, b+64)
	a = m.M
Q:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dV = int64(uint64(dU) >> 25)
	dj = 0
	ag = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a3 = a2 & base.I32_wrap_i64(dU)
	dk = dj
	a4 = cd
	dl = dj
R:
	cq = *(*int64)(unsafe.Add(a, uint32(ag+a3)))
	dW = cq ^ dV&127*72340172838076673
	ba = (dW ^ -1) & (dW + -72340172838076673) & -9187201950435737472
S:
	if ba == 0 {
		goto T
	}
	dm = ag - (int32(uint32(base.I32_wrap_i64(base.I64_ctz(ba)))>>3)+a3)&a2<<7
	fi = *(*int64)(unsafe.Add(a, uint32(dm+-128)))
	if co != fi {
		ba = (ba + -1) & ba
		goto S
	}
	dn = dm + -120
	do = 120
	base.MemoryCopy(m, b+232, dn, do)
	base.MemoryCopy(m, dn, b+96, do)
	eS = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if eS == 0 {
		dv = a4
		goto f
	}
	Fn1420(m, b+232)
	a = m.M
	Fn1421(m, b+280)
	a = m.M
	if aS != 0 {
		cc = aS
		bm = bo
		bn = a1
		cd = a4
		bz = cp
		goto e
	}
b:
	if c7 != 0 {
		goto U
	}
	m.Env.Free(m, c8)
	a = m.M
U:
	fl = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = fq
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = cL
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ct
	eY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = eZ
	fr = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = fw
	m.G0 = b + 624
	return
p:
	bf = 0
	bK = 1
	aV = aQ
	bg = aT + -1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bK
	bL = b + 232 + bf
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(bL+12))))
	if bh == 0 {
		aW = aV
		aX = bg
		aY = bh
		goto a
	}
	cE = bL + 13
	e1 = *(*int64)(unsafe.Add(a, uint32(bL+4)))
	ef = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aV != ef {
		goto g
	}
	cF = bg + 1
	if cF != 0 {
		goto W
	}
	bM = -1
X:
	eg = m.G0
	aK = eg - 16
	m.G0 = aK
	bN = bM + aV
	if uint32(bM) <= uint32(bN) {
		goto Y
	}
	cG = 0
	Fn257(m, cG, cG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bJ = aU + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bJ
	ec = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	be = ec + bC + bc
	*(*int64)(unsafe.Add(a, uint32(be))) = e0
	*(*uint8)(unsafe.Add(a, uint32(be+8))) = uint8(cx)
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(b)+96)))
	*(*uint16)(unsafe.Add(a, uint32(be+9))) = uint16(ed)
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(b)+98)))
	*(*uint8)(unsafe.Add(a, uint32(be+11))) = uint8(ee)
	cC = -1
	cD = bD + cC
	if cD != cC {
		bc = bc + 12
		bD = cD
		aU = bJ
		goto q
	}
	aW = bJ
	aX = bC
	aY = aO
	goto a
r:
	bE = cy
	goto s
t:
	bG = 4
	cA = *(*int32)(unsafe.Add(a, uint32(l2)))
	d7 = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cB = cA << 1
	if uint32(bF) < uint32(cB) {
		goto Z
	}
	bH = bF
aa:
	if uint32(bH) < uint32(bG) {
		goto ab
	}
	bI = bH
ac:
	Fn259(m, aJ+bG, cA, d7, bI, 4, 12)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if d8 != 1 {
		goto ad
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	Fn257(m, d9, ea)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bH = cB
	goto aa
ab:
	bI = bG
	goto ac
ad:
	eb = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bI
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = eb
	m.G0 = aJ + 16
	goto c
ae:
	aW = bR
	aX = bS
	aY = bh
	goto a
g:
	cJ = 1
	bR = aV + cJ
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = bR
	em = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	bi = em + aQ*12 + bf
	*(*int64)(unsafe.Add(a, uint32(bi))) = e1
	*(*uint8)(unsafe.Add(a, uint32(bi+8))) = uint8(bh)
	en = int32(*(*uint16)(unsafe.Add(a, uint32(cE))))
	*(*uint16)(unsafe.Add(a, uint32(bi+9))) = uint16(en)
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+2)))
	*(*uint8)(unsafe.Add(a, uint32(bi+11))) = uint8(eo)
	cK = -1
	bS = bg + cK
	if bS != cK {
		bf = bf + 12
		bK = bK + cJ
		aV = bR
		bg = bS
		goto V
	}
	goto ae
W:
	bM = cF
	goto X
Y:
	bO = 4
	cH = *(*int32)(unsafe.Add(a, uint32(l2)))
	eh = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cI = cH << 1
	if uint32(bN) < uint32(cI) {
		goto af
	}
	bP = bN
ag:
	if uint32(bP) < uint32(bO) {
		goto ah
	}
	bQ = bP
ai:
	Fn259(m, aK+bO, cH, eh, bQ, 4, 12)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if ei != 1 {
		goto aj
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	Fn257(m, ej, ek)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bP = cI
	goto ag
ah:
	bQ = bO
	goto ai
aj:
	el = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = bQ
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = el
	m.G0 = aK + 16
	goto g
v:
	cM = bj * 136
	cN = 8
	cO = cM + bj + 145
	cP = aL - cM + -136
	goto w
z:
	cX = int32(uint32(aP) >> (uint(cT) % 32))
	goto A
ak:
	b4 = bk
	b5 = aZ
	b6 = 0
	cn = cm
	b7 = bV
	goto d
F:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(bW)+16)) = eB
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(bW)+8)) = e7
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(bW))) = e8
	b3 = b + 504
	c4 = 96
	base.MemoryCopy(m, b3, b+384, c4)
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = c3
	Fn1834(m, b+248, b3, l2, l3)
	a = m.M
	eC = *(*int32)(unsafe.Add(a, uint32(b)+376))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eC
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e9
	c5 = b + 232
	base.MemoryCopy(m, b+c4, c5, int32(136))
	Fn1835(m, b3, b, c5, bV)
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if eD == 0 {
		goto al
	}
	Fn1420(m, b+504)
	a = m.M
	Fn1421(m, b+552)
	a = m.M
al:
	if b2 != 0 {
		cZ = b2
		bX = bk
		bY = aZ
		cl = cm
		goto C
	}
	goto ak
G:
	c6 = b8 << 7
	c7 = base.B2i32(c6+b8 == -137)
	c8 = bl - c6 + -128
	goto H
K:
	ca = int32(uint32(a0)>>(uint(dc)%32)) + a0&dc
	goto L
P:
	if aS == 0 {
		goto b
	}
	dz = aS
	cg = bo
	ch = a1
	cs = cp
am:
	if cs != 0 {
		dD = cg
		cj = ch
		bB = cs
		goto an
	}
	ci = cg
	dA = ch
ao:
	dB = ci + 8
	dC = dA + -1024
	fk = *(*int64)(unsafe.Add(a, uint32(ci)))
	dX = -9187201950435737472
	dY = fk & dX
	if dY == dX {
		ci = dB
		dA = dC
		goto ao
	}
	dD = dB
	cj = dC
	bB = dY ^ -9187201950435737472
an:
	br = cj - base.I32_wrap_i64(base.I64_ctz(bB))<<4&1920
	eW = *(*int32)(unsafe.Add(a, uint32(br+-8)))
	if uint32(eW) < 2 {
		goto ap
	}
	eX = *(*int32)(unsafe.Add(a, uint32(br+-16)))
	m.Env.Free(m, eX)
	a = m.M
ap:
	Fn1846(m, br+-120)
	a = m.M
	Fn1847(m, br+-72)
	a = m.M
	dE = dz + -1
	if dE != 0 {
		dz = dE
		cg = dD
		ch = cj
		cs = (bB + -1) & bB
		goto am
	}
	goto b
h:
	dy = dk + 8
	a3 = (dy + a3) & a2
	dk = dy
	a4 = dw
	dl = dx
	goto R
aq:
	dw = a4
	dx = 0
	goto h
f:
	if aS != 0 {
		cc = aS
		bm = bo
		bn = a1
		cd = dv
		bz = cp
		goto e
	}
	goto b
T:
	cr = cq & -9187201950435737472
	if dl == 1 {
		bq = a4
		goto ar
	}
	if cr == 0 {
		goto aq
	}
	bq = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(cr)))>>3) + a3) & a2
ar:
	if cr&(cq<<1) == 0 {
		dw = bq
		dx = 1
		goto h
	}
	dp = int32(*(*int8)(unsafe.Add(a, uint32(ag+bq))))
	if dp < 0 {
		dr = dp
		a5 = bq
		goto as
	}
	fj = *(*int64)(unsafe.Add(a, uint32(ag)))
	dq = int32(uint32(base.I32_wrap_i64(base.I64_ctz(fj&-9187201950435737472))) >> 3)
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(ag+dq))))
	dr = eT
	a5 = dq
as:
	ds = base.I32_wrap_i64(dV) & 127
	*(*uint8)(unsafe.Add(a, uint32(ag+a5))) = uint8(ds)
	*(*uint8)(unsafe.Add(a, uint32(ag+(a5+-8)&a2+8))) = uint8(ds)
	dt = ag - a5<<7
	*(*int64)(unsafe.Add(a, uint32(dt+-128))) = co
	eU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	du = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eU + du
	eV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eV - dr&du
	base.MemoryCopy(m, dt+-120, b+96, int32(120))
	dv = a5
	goto f
}
func Fn2125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var V, hb, b, dM, cb, hc, dN, hd, he, dO, cc, dP, ax, dQ, dR, dS int32
	var bd, cd, dT, aM, be, r, bf, ay, az, ce, dU, aN, aA, hf, W, dV int32
	var dW, cf, dX, cg, hg, bg, hh, ak, ch, dY, hi, dZ, ci, d0, hj, hk int32
	var hl, hm, hn, d1, bh, aO, ho, bi, hp, al, cj, d2, hq, d3, ck, hr int32
	var hs, ht, hu, hv, cl, s, d4, d5, d6, d7, cm, d8, hw, d9, ea, hx int32
	var aP, hy, cn, hz, bj, hA, am, co, eb, hB, ec, cp, ed, hC, hD, hE int32
	var hF, hG, hH, ee, aQ, hI, bk, hJ, an, cq, ef, cr, eg, hK, eh, cs int32
	var ct, hL, hM, hN, hO, hP, hQ, cu, cv, ei, cw, ej, cx, ek, el, cy int32
	var hR, ao, cz, em, hS, en, cA, hT, hU, hV, hW, hX, eo, bl, ep, bm int32
	var eq, er, es, cB, et, aR, aS, bn, bo, eu, ev, bp, bq, ew, ex, aT int32
	var aU, aB, aC, aV, ey, hY, ez, eA, eB, eC, cC, hZ, br, h0, eD, eE int32
	var eF, cD, h1, eG, eH, aW, cE, eI, eJ, aD, eK, eL, eM, eN, h2, eO int32
	var h3, cF, h4, h5, h6, eP, h7, ap, h8, h9, eQ, ia, eR, cG, ib, eS int32
	var cH, eT, bs, cI, eU, eV, bt, cJ, eW, eX, eY, bu, bv, aX, n, c int32
	var aE, l, aF, aY, ic, eZ, cK, id, e0, ie, e1, e2, aZ, e3, cL, e4 int32
	var e5, e6, e7, ig, e8, e9, fa, cM, bw, cN, bx, fb, ih, by, bz, o int32
	var fc, cO, bA, cP, cQ, ii, ij, ik, fd, fe, ff, fg, cR, y, z, X int32
	var aG, fh, fi, il, im, fj, cS, cT, fk, cU, cV, in, io, ip, fl, fm int32
	var fn, iq, fo, ir, is, bB, bC, bD, fp, A, B, a0, C, D, E, F int32
	var it, iu, cW, fq, iv, iw, cX, cY, aH, cZ, c0, aI, c1, c2, fr, ix int32
	var fs, ft, iy, iz, fu, iA, iB, iC, fv, fw, c3, iD, bE, iE, aq, c4 int32
	var fx, iF, fy, c5, fz, iG, iH, iI, iJ, iK, fA, iL, iM, fB, fC, iN int32
	var fD, aJ, iO, bF, bG, iP, ar, c6, fE, c7, fF, iQ, fG, c8, c9, iR int32
	var iS, iT, iU, iV, bH, fH, iW, da, iX, iY, iZ, i0, i1, i2, i3, db int32
	var i4, bI, i5, as, dc, fI, i6, fJ, dd, fK, i7, i8, i9, ja, jb, fL int32
	var fM, a1, jc, bJ, bK, jd, at, de, fN, df, fO, je, fP, dg, dh, jf int32
	var jg, jh, ji, jj, jk, jl, fQ, di, fR, dj, fS, dk, fT, fU, bL, fV int32
	var fW, jm, jn, fX, fY, fZ, a2, bM, f0, f1, jo, jp, jq, jr, js, jt int32
	var ju, jv, jw, jx, jy, jz, jA, jB, f2, f3, a3, jC, dl, jD, bN, jE int32
	var au, dm, f4, jF, f5, dn, jG, jH, jI, jJ, jK, f6, G, H, I, do int32
	var f7, f8, a4, f9, av, jL, bO, dp, dq, ga, gb, a5, bP, bQ, bR, p int32
	var a6, bS, bT, bU, a7, bV, dr, gc, jM, gd, ge, ds, gf, jN, bW, jO int32
	var gg, gh, gi, jP, dt, gj, gk, gl, k, gm, gn, gp, gq, du, gr, jQ int32
	var gs, a8, gt, gu, jR, jS, dv, jT, bX, jU, aw, dw, gv, jV, gw, dx int32
	var jW, jX, jY, jZ, j0, gx, gy, dy, gz, j1, j2, j3, gA, gB, dz, gC int32
	var j4, bY, j5, gD, gE, gF, j6, q, bZ, gG, gH, gI, gJ, gK, gL, j7 int32
	var j8, j9, gM, gN, gO, dA, a9, gP, ka, kb, kc, b0, gQ, b1, gR, kd int32
	var dB, gS, gT, dC, dD, dE, dF, dG, gU, gV, gW, dH, ke, b2, kf, gX int32
	var gY, gZ, kg, dI, b3, b4, kh, ki, kj, dJ int32
	var aK, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky int64
	var kz, kA, kB, kC, kD, kE, kF, kG, b5, aL, g0, kH, kI, kJ, kK, kL int64
	var ba, bb, d, e, f, g, h, i, j, J, Y, K, b6, g1, L, Z int64
	var g2, N, aa, t, O, b7, ab, b8, g3, P, ac, g4, Q, ad, u, ae int64
	var R, af, S, ag, v, ah, T, ai, U, aj, w, x, kM, kN, kO, kP int64
	var kQ, kR, g5, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4 int64
	var k5, k6, k7, k8, k9, bc, b9, g6, la, lb, lc, ld, le, lf, lg, g7 int64
	var g8, lh, g9, li, lj, ca, dK, dL, ha, lk, ll, lm int64
	V = 0
	hb = m.G0
	b = hb - 416
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(V)
	dM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dM == -2147483642 {
		goto Z
	}
	cb = m.Env.Malloc(m, int32(72))
	a = m.M
	if cb != 0 {
		goto aa
	}
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = dJ + 416
	return
i:
	ha = dL | base.I64_extend_i32_u(dI)
	if b4 == -1 {
		goto ab
	}
	lk = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = lk
	ll = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ll
	lm = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = lm
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ha
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(l0))) = b4
	dJ = b
	goto h
r:
	Fn1266(m, b+192)
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	gV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if gV == 0 {
		goto ac
	}
	gW = gV
	dH = gU
ad:
	ke = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(dH)))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[14])))
	if 0 < kf {
		goto ae
	}
	Fn224(m, b2)
	a = m.M
j:
	gZ = gW + -1
	if gZ != 0 {
		gW = gZ
		dH = dH + 4
		goto ad
	}
ac:
	kg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if kg == 0 {
		dI = dE
		dL = dK
		b3 = dF
		b4 = dG
		goto i
	}
	m.Env.Free(m, gU)
	a = m.M
	dI = dE
	dL = dK
	b3 = dF
	b4 = dG
	goto i
af:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dI = base.I32_wrap_i64(ca)
	dL = ca & -4294967296
	b3 = dC
	b4 = dD
	goto i
s:
	b1 = m.Env.Malloc(m, int32(10))
	a = m.M
	if b1 == 0 {
		goto ag
	}
	gR = m.G1
	kd = int32(*(*uint16)(unsafe.Add(a, uint32(gR)+uint32(_consts[50]))))
	*(*uint16)(unsafe.Add(a, uint32(b1)+8)) = uint16(kd)
	lj = *(*int64)(unsafe.Add(a, uint32(gR)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b1))) = lj
	dB = m.Env.Malloc(m, int32(72))
	a = m.M
	if dB == 0 {
		goto af
	}
	gS = b + 272
	Fn2181(m, gS, l2)
	a = m.M
	gT = b + 344
	Fn2182(m, gT, gS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 6442450970
	base.MemoryCopy(m, dB, gT, int32(72))
	dE = dB
	dK = 4294967296
	dF = 1
	dG = 0
	goto r
t:
	li = *(*int64)(unsafe.Add(a, uint32(b)+68))
	Fn1266(m, b+192)
	a = m.M
	dC = gQ
	dD = -1
	ca = li
	goto k
ah:
	if cc != 0 {
		goto s
	}
	gQ = 0
	goto t
aa:
	eG = b + 272
	Fn2181(m, eG, l2)
	a = m.M
	eH = b + 344
	Fn2182(m, eH, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = -1
	aW = m.G1
	kH = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = kH
	kI = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = kI
	kJ = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = kJ
	kK = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = kK
	kL = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = kL
	base.MemoryCopy(m, cb, eH, int32(72))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	if dM == -2147483641 {
		goto ai
	}
	cE = m.Env.Malloc(m, int32(72))
	a = m.M
	if cE != 0 {
		goto aj
	}
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	hc = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(hc)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	dN = l2 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dN
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if hd != 2 {
		goto ak
	}
	he = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(he)
ak:
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	cc = *(*int32)(unsafe.Add(a, uint32(dO)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ax == 0 {
		dS = 4
		goto al
	}
	dQ = ax << 2
	dR = m.Env.Malloc(m, dQ)
	a = m.M
	if dR == 0 {
		goto am
	}
	dS = dR
al:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bd
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 34359738368
	if ax == bd {
		goto ah
	}
	cd = dP + cc<<4
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = b + 360
	be = b + 400
	r = bd
	bf = dP
	ay = dT
	aK = 0
	az = 8
an:
	if bf != cd {
		goto ao
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ay)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aK
	dU = 2
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dU
	aN = b + 344
	aA = b + 272
	hf = m.G0
	W = hf - 32
	m.G0 = W
	dV = *(*int32)(unsafe.Add(a, uint32(ce+8)))
	if dU < dV {
		goto ap
	}
	dW = 44
aq:
	switch dW {
	default:
	case 2, 12:
		goto ar
	case 52:
		goto as
	case 58, 59:
		goto at
	case 61:
		goto au
	}
	Fn2375(m, aN, aA)
	a = m.M
d:
	m.G0 = W + 32
	cf = *(*int32)(unsafe.Add(a, uint32(b)+348))
	dX = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if dX == -1 {
		goto av
	}
	km = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kn
	ko = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(b)+352))
	aT = cf
	aU = dX
	aL = kp
e:
	dE = base.I32_wrap_i64(aL)
	dK = aL & -4294967296
	dF = aT
	dG = aU
	goto r
am:
	Fn194(m, 4, dQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	if aC != cd {
		goto s
	}
	if aB != 0 {
		goto ax
	}
	hY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gQ = hY
	goto t
c:
	ey = ay + 72
	if ey != dT+ax*72 {
		r = aB
		bf = aC
		ay = ey
		aK = aK + 1
		az = aV
		goto an
	}
	goto aw
ay:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	cm = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	d8 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < d8 {
		d9 = cm
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = d8 + 1
	hw = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	d9 = hw
aA:
	ea = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = d9
	hx = *(*int32)(unsafe.Add(a, uint32(ay)+68))
	Fn1871(m, b+144, hx+8, bf, l3)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	switch aP + 1 {
	case 0:
		goto aB
	case 1:
		goto aC
	default:
	}
	kE = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = kE
	kF = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = kF
	kG = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = kG
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bq = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = ea
	if bq == 0 {
		aT = bp
		aU = aP
		aL = b5
		goto e
	}
	ew = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ew {
		aT = bp
		aU = aP
		aL = b5
		goto e
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ex
	if ex != 0 {
		aT = bp
		aU = aP
		aL = b5
		goto e
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	aT = bp
	aU = aP
	aL = b5
	goto e
au:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = l3
	kk = *(*int64)(unsafe.Add(a, uint32(aA)))
	*(*int64)(unsafe.Add(a, uint32(W))) = kk
	kl = *(*int64)(unsafe.Add(a, uint32(aA)+8))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = kl
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = W + 31
	Fn2374(m, aN, ce+12, W)
	a = m.M
	goto d
at:
	Fn2372(m, aN, aA)
	a = m.M
	goto d
as:
	Fn2373(m, aN, ce+12, aA, l3)
	a = m.M
	goto d
ar:
	Fn2372(m, aN, aA)
	a = m.M
	goto d
ap:
	dW = dV + -3
	goto aq
av:
	if cf == 0 {
		goto aD
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cg != hg {
		goto u
	}
	bg = b + 64
	hh = m.G0
	ak = hh - 16
	m.G0 = ak
	ch = 4
	dY = *(*int32)(unsafe.Add(a, uint32(bg)))
	hi = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	dZ = dY << 1
	if uint32(ch) < uint32(dZ) {
		goto aE
	}
	ci = ch
aF:
	d0 = 4
	Fn3040(m, ak+ch, dY, hi, ci, d0, d0)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if hj != 1 {
		goto aG
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	Fn257(m, hk, hl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aB = d6
	aC = cd
	aV = d7
	goto c
aD:
	d1 = b + 272
	Fn2181(m, d1, l2)
	a = m.M
	Fn2182(m, b+144, d1)
	a = m.M
	bh = m.Env.Malloc(m, int32(48))
	a = m.M
	if bh == 0 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(bh))) = 2
	aO = m.G1
	kq = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(aM))) = kq
	kr = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(aM)+24)) = kt
	ku = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(aM)+32)) = ku
	kv = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = kv
	kw = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = kw
	ho = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if r != ho {
		cl = az
		goto w
	}
	bi = b + 192
	hp = m.G0
	al = hp - 16
	m.G0 = al
	cj = 4
	d2 = *(*int32)(unsafe.Add(a, uint32(bi)))
	hq = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	d3 = d2 << 1
	if uint32(cj) < uint32(d3) {
		goto aH
	}
	ck = cj
aI:
	Fn259(m, al+cj, d2, hq, ck, 8, 72)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if hr != 1 {
		goto aJ
	}
	hs = *(*int32)(unsafe.Add(a, uint32(al)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(al)+12))
	Fn257(m, hs, ht)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(hn+cg<<2))) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cg + 1
	d6 = r
	d7 = az
	goto v
aE:
	ci = dZ
	goto aF
aG:
	hm = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	*(*int32)(unsafe.Add(a, uint32(bg))) = ci
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = hm
	m.G0 = ak + 16
	goto u
w:
	s = cl + r*72
	kx = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(s))) = kx
	ky = *(*int64)(unsafe.Add(a, uint32(b)+352))
	kz = *(*int64)(unsafe.Add(a, uint32(b)+360))
	kA = *(*int64)(unsafe.Add(a, uint32(b)+368))
	kB = *(*int64)(unsafe.Add(a, uint32(b)+376))
	kC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	kD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	d4 = 1
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = d4
	*(*int32)(unsafe.Add(a, uint32(s)+60)) = bh
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = 3
	*(*int64)(unsafe.Add(a, uint32(s)+48)) = kD
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = kC
	*(*int64)(unsafe.Add(a, uint32(s)+32)) = kB
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = kA
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = kz
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = ky
	d5 = r + d4
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d5
	d6 = d5
	d7 = cl
	goto v
aK:
	hv = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cl = hv
	goto w
aH:
	ck = d3
	goto aI
aJ:
	hu = *(*int32)(unsafe.Add(a, uint32(al)+8))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ck
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = hu
	m.G0 = al + 16
	goto aK
x:
	bn = bf + 16
	bo = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = ea
	if bo == 0 {
		aB = aR
		aC = bn
		aV = aS
		goto c
	}
	eu = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eu {
		aB = aR
		aC = bn
		aV = aS
		goto c
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ev
	if ev != 0 {
		aB = aR
		aC = bn
		aV = aS
		goto c
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	aB = aR
	aC = bn
	aV = aS
	goto c
aC:
	hH = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if uint32(aQ) <= uint32(hI-r) {
		goto aL
	}
	bk = b + 192
	hJ = m.G0
	an = hJ - 16
	m.G0 = an
	cq = aQ + r
	if uint32(aQ) <= uint32(cq) {
		goto aM
	}
	ef = 0
	Fn257(m, ef, ef)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	hy = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cn != hz {
		goto y
	}
	bj = b + 64
	hA = m.G0
	am = hA - 16
	m.G0 = am
	co = 4
	eb = *(*int32)(unsafe.Add(a, uint32(bj)))
	hB = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	ec = eb << 1
	if uint32(co) < uint32(ec) {
		goto aN
	}
	cp = co
aO:
	ed = 4
	Fn3040(m, am+co, eb, hB, cp, ed, ed)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if hC != 1 {
		goto aP
	}
	hD = *(*int32)(unsafe.Add(a, uint32(am)+8))
	hE = *(*int32)(unsafe.Add(a, uint32(am)+12))
	Fn257(m, hD, hE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(hG+cn<<2))) = hy
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cn + 1
	aR = r
	aS = az
	goto x
aN:
	cp = ec
	goto aO
aP:
	hF = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int32)(unsafe.Add(a, uint32(bj))) = cp
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = hF
	m.G0 = am + 16
	goto y
z:
	if hH == 0 {
		goto aQ
	}
	m.Env.Free(m, ee)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cB
	aR = cB
	aS = et
	goto x
A:
	ei = 72
	cw = cv + cu*ei
	ej = cu
	cx = ee
	ek = aQ * ei
aR:
	base.MemoryCopy(m, b+344, cx, int32(72))
	el = *(*int32)(unsafe.Add(a, uint32(b)+400))
	if el == -1 {
		goto aS
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if cy != el {
		goto B
	}
	hR = m.G0
	ao = hR - 16
	m.G0 = ao
	cz = 4
	em = *(*int32)(unsafe.Add(a, uint32(be)))
	hS = *(*int32)(unsafe.Add(a, uint32(be)+4))
	en = em << 1
	if uint32(cz) < uint32(en) {
		goto aT
	}
	cA = cz
aU:
	Fn259(m, ao+cz, em, hS, cA, 8, 16)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if hT != 1 {
		goto aV
	}
	hU = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	Fn257(m, hU, hV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	if aQ == 0 {
		cB = r
		et = az
		goto z
	}
	cu = r
	cv = az
	goto A
aW:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+196))
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	cu = hQ
	cv = hP
	goto A
aM:
	cr = 4
	eg = *(*int32)(unsafe.Add(a, uint32(bk)))
	hK = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	eh = eg << 1
	if uint32(cq) < uint32(eh) {
		goto aX
	}
	cs = cq
aY:
	if uint32(cs) < uint32(cr) {
		goto aZ
	}
	ct = cs
a0:
	Fn259(m, an+cr, eg, hK, ct, 8, 72)
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(an)+4))
	if hL != 1 {
		goto a1
	}
	hM = *(*int32)(unsafe.Add(a, uint32(an)+8))
	hN = *(*int32)(unsafe.Add(a, uint32(an)+12))
	Fn257(m, hM, hN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	cs = eh
	goto aY
aZ:
	ct = cr
	goto a0
a1:
	hO = *(*int32)(unsafe.Add(a, uint32(an)+8))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ct
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = hO
	m.G0 = an + 16
	goto aW
a2:
	cB = er
	et = cv
	goto z
C:
	bm = 72
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ep
	eq = b + 272
	base.MemoryCopy(m, eq, b+344, bm)
	base.MemoryCopy(m, cw, eq, bm)
	er = ej + 1
	es = ek + -72
	if es != 0 {
		cw = cw + bm
		ej = er
		cx = cx + bm
		ek = es
		goto aR
	}
	goto a2
aS:
	bl = m.Env.Malloc(m, int32(48))
	a = m.M
	if bl == 0 {
		goto ay
	}
	*(*int64)(unsafe.Add(a, uint32(bl)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(bl))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = 3
	ep = 1
	goto C
B:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+404))
	eo = hX + cy<<4
	*(*int64)(unsafe.Add(a, uint32(eo)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(eo))) = 2
	ep = cy + 1
	goto C
aT:
	cA = en
	goto aU
aV:
	hW = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int32)(unsafe.Add(a, uint32(be))) = cA
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = hW
	m.G0 = ao + 16
	goto B
ax:
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+196))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+192))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if eB == 0 {
		goto a3
	}
	eC = eB
	cC = eA
a4:
	hZ = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cC)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[14])))
	if 0 < h0 {
		goto a5
	}
	Fn224(m, br)
	a = m.M
l:
	eF = eC + -1
	if eF != 0 {
		eC = eF
		cC = cC + 4
		goto a4
	}
a3:
	cD = 0
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if h1 == cD {
		dC = ez
		dD = cD
		ca = g0
		goto k
	}
	m.Env.Free(m, eA)
	a = m.M
	dC = ez
	dD = cD
	ca = g0
	goto k
a5:
	eD = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eD {
		goto l
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = eE
	if eE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	goto l
m:
	Fn1259(m, b0+8)
	a = m.M
	dJ = b0
	goto h
D:
	*(*int64)(unsafe.Add(a, uint32(a9)+112)) = g9
	*(*int32)(unsafe.Add(a, uint32(a9)+108)) = gP
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+38)))
	if ka != 2 {
		goto a6
	}
	kb = 1
	*(*uint8)(unsafe.Add(a, uint32(dA)+38)) = uint8(kb)
a6:
	kc = *(*int32)(unsafe.Add(a, uint32(gN)+24))
	Fn2200(m, gM, kc, gO, a9+108)
	a = m.M
	b0 = a9
	goto m
a7:
	lh = *(*int64)(unsafe.Add(a, uint32(k)+124))
	j9 = *(*int32)(unsafe.Add(a, uint32(k)+120))
	Fn1266(m, k+132)
	a = m.M
	gM = dt
	gN = gj
	gO = gk
	dA = gl
	a9 = k
	gP = j9
	g9 = lh
	goto D
E:
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+106)))
	*(*uint8)(unsafe.Add(a, uint32(q)+39)) = uint8(j7)
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ)+104)))
	*(*uint16)(unsafe.Add(a, uint32(q)+37)) = uint16(j8)
	*(*uint8)(unsafe.Add(a, uint32(q)+36)) = uint8(gI)
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = gH
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = gJ
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = gL
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = g8
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = g7
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = gG
	*(*int32)(unsafe.Add(a, uint32(q))) = gK
	b0 = bZ
	goto m
F:
	la = *(*int64)(unsafe.Add(a, uint32(k)+184))
	*(*int64)(unsafe.Add(a, uint32(k)+312)) = la
	lb = *(*int64)(unsafe.Add(a, uint32(k)+176))
	*(*int64)(unsafe.Add(a, uint32(k)+304)) = lb
	lc = *(*int64)(unsafe.Add(a, uint32(k)+168))
	*(*int64)(unsafe.Add(a, uint32(k)+296)) = lc
	ld = *(*int64)(unsafe.Add(a, uint32(k)+160))
	*(*int64)(unsafe.Add(a, uint32(k)+288)) = ld
	le = *(*int64)(unsafe.Add(a, uint32(k)+152))
	*(*int64)(unsafe.Add(a, uint32(k)+280)) = le
	lf = *(*int64)(unsafe.Add(a, uint32(k)+144))
	*(*int64)(unsafe.Add(a, uint32(k)+272)) = lf
	gr = *(*int32)(unsafe.Add(a, uint32(du)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+320)) = k + 132
	if gr == 0 {
		goto G
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(du)+12))
	gs = gr << 5
	a8 = jQ + 16
a8:
	gt = *(*int32)(unsafe.Add(a, uint32(a8+-12)))
	gu = *(*int32)(unsafe.Add(a, uint32(a8+-8)))
	jR = Fn1966(m, k+272, gt, gu)
	a = m.M
	if jR != 0 {
		goto H
	}
	jS = m.G1
	Fn2186(m, k+344, jS+39664, a8, gt, gu)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(k)+140))
	jT = *(*int32)(unsafe.Add(a, uint32(k)+132))
	if dv != jT {
		goto I
	}
	bX = k + 132
	jU = m.G0
	aw = jU - 16
	m.G0 = aw
	dw = 4
	gv = *(*int32)(unsafe.Add(a, uint32(bX)))
	jV = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	gw = gv << 1
	if uint32(dw) < uint32(gw) {
		goto a9
	}
	dx = dw
ba:
	Fn259(m, aw+dw, gv, jV, dx, 8, 72)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if jW != 1 {
		goto bb
	}
	jX = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	Fn257(m, jX, jY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dr = *(*int32)(unsafe.Add(a, uint32(p)+148))
	if dr == 0 {
		goto J
	}
	gc = dr << 3
	if gc+dr == -17 {
		goto J
	}
	jM = *(*int32)(unsafe.Add(a, uint32(p)+144))
	m.Env.Free(m, jM-gc+-8)
	a = m.M
J:
	Fn1266(m, p+132)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(p)+124))
	ge = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if ge == 0 {
		goto bc
	}
	ds = gd
	gf = ge
bd:
	jN = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ds)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[14])))
	if 0 < jO {
		goto be
	}
	Fn224(m, bW)
	a = m.M
n:
	gi = gf + -1
	if gi != 0 {
		ds = ds + 4
		gf = gi
		goto bd
	}
bc:
	jP = *(*int32)(unsafe.Add(a, uint32(p)+120))
	if jP == 0 {
		goto bf
	}
	m.Env.Free(m, gd)
	a = m.M
bf:
	if a7 != -1 {
		q = a5
		bZ = p
		gG = a6
		gH = bS
		gI = bT
		gJ = bU
		g7 = bc
		gK = a7
		g8 = b9
		gL = bV
		goto E
	}
	gM = a5
	gN = bP
	gO = bQ
	dA = bR
	a9 = p
	gP = a6
	g9 = bc
	goto D
aj:
	f7 = b + 272
	Fn2181(m, f7, l2)
	a = m.M
	f8 = b + 344
	Fn2182(m, f8, f7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = -1
	a4 = m.G1
	k5 = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k5
	k6 = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = k6
	k7 = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k7
	k8 = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = k8
	k9 = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = k9
	base.MemoryCopy(m, cE, f8, int32(72))
	f9 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cE
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	av = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if av == 0 {
		dp = f9
		goto K
	}
	jL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	bO = m.Env.Malloc(m, av)
	a = m.M
	if bO == 0 {
		goto bg
	}
	if av == 0 {
		dp = bO
		goto K
	}
	base.MemoryCopy(m, bO, jL, av)
	dp = bO
K:
	dq = m.Env.Malloc(m, int32(72))
	a = m.M
	if dq == 0 {
		goto bh
	}
	ga = b + 272
	Fn2181(m, ga, l2)
	a = m.M
	gb = b + 344
	Fn2182(m, gb, ga)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = -2147483632
	base.MemoryCopy(m, dq, gb, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dq
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	Fn1259(m, b+64)
	a = m.M
	b0 = b
	goto m
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	eI = 4
	eJ = l2 + eI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eJ
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aD == 0 {
		eM = eI
		goto bi
	}
	eK = aD << 2
	eL = m.Env.Malloc(m, eK)
	a = m.M
	if eL == 0 {
		goto bj
	}
	eM = eL
bi:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eN
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = 34359738368
	h2 = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[46])))
	if eO != 0 {
		cF = eO
		goto bk
	}
	h3 = Fn267(m)
	a = m.M
	cF = h3
bk:
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(cF)))
	eP = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[47])))
	if eP != 0 {
		ap = eP
		goto bl
	}
	h7 = Fn268(m)
	a = m.M
	ap = h7
bl:
	h8 = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	h9 = m.T0[h8].(func(*base.Module, int32) int32)(m, h6)
	a = m.M
	eQ = 8
	ba = *(*int64)(unsafe.Add(a, uint32(ap+eQ)))
	bb = ba ^ base.I64_extend_i32_u(h9)
	d = 56
	e = 65280
	f = 40
	g = 16711680
	h = 24
	i = 4278190080
	j = 8
	J = -6364136223846793006
	Y = (bb<<(uint(d)%64) | bb&e<<(uint(f)%64) | (bb&g<<(uint(h)%64) | bb&i<<(uint(j)%64)) | (int64(uint64(ba)>>(uint(j)%64))&i | int64(uint64(ba)>>(uint(h)%64))&g | (int64(uint64(ba)>>(uint(f)%64))&e | int64(uint64(ba)>>(uint(d)%64))))) * J
	K = 3278503208170049880
	b6 = Y<<(uint(d)%64) | Y&e<<(uint(f)%64) | (Y&g<<(uint(h)%64) | Y&i<<(uint(j)%64)) | (int64(uint64(Y)>>(uint(j)%64))&i | int64(uint64(Y)>>(uint(h)%64))&g | (int64(uint64(Y)>>(uint(f)%64))&e | int64(uint64(Y)>>(uint(d)%64)))) ^ bb*K
	g1 = *(*int64)(unsafe.Add(a, uint32(ap)+56))
	L = b6 ^ g1
	Z = (L<<(uint(d)%64) | L&e<<(uint(f)%64) | (L&g<<(uint(h)%64) | L&i<<(uint(j)%64)) | (int64(uint64(L)>>(uint(j)%64))&i | int64(uint64(L)>>(uint(h)%64))&g | (int64(uint64(L)>>(uint(f)%64))&e | int64(uint64(L)>>(uint(d)%64))))) * J
	g2 = *(*int64)(unsafe.Add(a, uint32(ap)+32))
	N = L*K ^ (Z<<(uint(d)%64) | Z&e<<(uint(f)%64) | (Z&g<<(uint(h)%64) | Z&i<<(uint(j)%64)) | (int64(uint64(Z)>>(uint(j)%64))&i | int64(uint64(Z)>>(uint(h)%64))&g | (int64(uint64(Z)>>(uint(f)%64))&e | int64(uint64(Z)>>(uint(d)%64))))) ^ g2
	aa = (N<<(uint(d)%64) | N&e<<(uint(f)%64) | (N&g<<(uint(h)%64) | N&i<<(uint(j)%64)) | (int64(uint64(N)>>(uint(j)%64))&i | int64(uint64(N)>>(uint(h)%64))&g | (int64(uint64(N)>>(uint(f)%64))&e | int64(uint64(N)>>(uint(d)%64))))) * J
	t = aa<<(uint(d)%64) | aa&e<<(uint(f)%64) | (aa&g<<(uint(h)%64) | aa&i<<(uint(j)%64)) | (int64(uint64(aa)>>(uint(j)%64))&i | int64(uint64(aa)>>(uint(h)%64))&g | (int64(uint64(aa)>>(uint(f)%64))&e | int64(uint64(aa)>>(uint(d)%64)))) ^ N*K
	O = *(*int64)(unsafe.Add(a, uint32(ap)))
	b7 = O ^ -1
	ab = (t<<(uint(d)%64) | t&e<<(uint(f)%64) | (t&g<<(uint(h)%64) | t&i<<(uint(j)%64)) | (int64(uint64(t)>>(uint(j)%64))&i | int64(uint64(t)>>(uint(h)%64))&g | (int64(uint64(t)>>(uint(f)%64))&e | int64(uint64(t)>>(uint(d)%64))))) * b7
	b8 = O<<(uint(d)%64) | O&e<<(uint(f)%64) | (O&g<<(uint(h)%64) | O&i<<(uint(j)%64)) | (int64(uint64(O)>>(uint(j)%64))&i | int64(uint64(O)>>(uint(h)%64))&g | (int64(uint64(O)>>(uint(f)%64))&e | int64(uint64(O)>>(uint(d)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = base.I64_rotl(ab<<(uint(d)%64)|ab&e<<(uint(f)%64)|(ab&g<<(uint(h)%64)|ab&i<<(uint(j)%64))|(int64(uint64(ab)>>(uint(j)%64))&i|int64(uint64(ab)>>(uint(h)%64))&g|(int64(uint64(ab)>>(uint(f)%64))&e|int64(uint64(ab)>>(uint(d)%64))))^t*b8, t)
	g3 = *(*int64)(unsafe.Add(a, uint32(ap)+48))
	P = b6 ^ g3
	ac = (P<<(uint(d)%64) | P&e<<(uint(f)%64) | (P&g<<(uint(h)%64) | P&i<<(uint(j)%64)) | (int64(uint64(P)>>(uint(j)%64))&i | int64(uint64(P)>>(uint(h)%64))&g | (int64(uint64(P)>>(uint(f)%64))&e | int64(uint64(P)>>(uint(d)%64))))) * J
	g4 = *(*int64)(unsafe.Add(a, uint32(ap)+40))
	Q = P*K ^ (ac<<(uint(d)%64) | ac&e<<(uint(f)%64) | (ac&g<<(uint(h)%64) | ac&i<<(uint(j)%64)) | (int64(uint64(ac)>>(uint(j)%64))&i | int64(uint64(ac)>>(uint(h)%64))&g | (int64(uint64(ac)>>(uint(f)%64))&e | int64(uint64(ac)>>(uint(d)%64))))) ^ g4
	ad = (Q<<(uint(d)%64) | Q&e<<(uint(f)%64) | (Q&g<<(uint(h)%64) | Q&i<<(uint(j)%64)) | (int64(uint64(Q)>>(uint(j)%64))&i | int64(uint64(Q)>>(uint(h)%64))&g | (int64(uint64(Q)>>(uint(f)%64))&e | int64(uint64(Q)>>(uint(d)%64))))) * J
	u = ad<<(uint(d)%64) | ad&e<<(uint(f)%64) | (ad&g<<(uint(h)%64) | ad&i<<(uint(j)%64)) | (int64(uint64(ad)>>(uint(j)%64))&i | int64(uint64(ad)>>(uint(h)%64))&g | (int64(uint64(ad)>>(uint(f)%64))&e | int64(uint64(ad)>>(uint(d)%64)))) ^ Q*K
	ae = (u<<(uint(d)%64) | u&e<<(uint(f)%64) | (u&g<<(uint(h)%64) | u&i<<(uint(j)%64)) | (int64(uint64(u)>>(uint(j)%64))&i | int64(uint64(u)>>(uint(h)%64))&g | (int64(uint64(u)>>(uint(f)%64))&e | int64(uint64(u)>>(uint(d)%64))))) * b7
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = base.I64_rotl(ae<<(uint(d)%64)|ae&e<<(uint(f)%64)|(ae&g<<(uint(h)%64)|ae&i<<(uint(j)%64))|(int64(uint64(ae)>>(uint(j)%64))&i|int64(uint64(ae)>>(uint(h)%64))&g|(int64(uint64(ae)>>(uint(f)%64))&e|int64(uint64(ae)>>(uint(d)%64))))^u*b8, u)
	R = b6 ^ g4
	af = (R<<(uint(d)%64) | R&e<<(uint(f)%64) | (R&g<<(uint(h)%64) | R&i<<(uint(j)%64)) | (int64(uint64(R)>>(uint(j)%64))&i | int64(uint64(R)>>(uint(h)%64))&g | (int64(uint64(R)>>(uint(f)%64))&e | int64(uint64(R)>>(uint(d)%64))))) * J
	S = g1 ^ (R*K ^ (af<<(uint(d)%64) | af&e<<(uint(f)%64) | (af&g<<(uint(h)%64) | af&i<<(uint(j)%64)) | (int64(uint64(af)>>(uint(j)%64))&i | int64(uint64(af)>>(uint(h)%64))&g | (int64(uint64(af)>>(uint(f)%64))&e | int64(uint64(af)>>(uint(d)%64))))))
	ag = (S<<(uint(d)%64) | S&e<<(uint(f)%64) | (S&g<<(uint(h)%64) | S&i<<(uint(j)%64)) | (int64(uint64(S)>>(uint(j)%64))&i | int64(uint64(S)>>(uint(h)%64))&g | (int64(uint64(S)>>(uint(f)%64))&e | int64(uint64(S)>>(uint(d)%64))))) * J
	v = ag<<(uint(d)%64) | ag&e<<(uint(f)%64) | (ag&g<<(uint(h)%64) | ag&i<<(uint(j)%64)) | (int64(uint64(ag)>>(uint(j)%64))&i | int64(uint64(ag)>>(uint(h)%64))&g | (int64(uint64(ag)>>(uint(f)%64))&e | int64(uint64(ag)>>(uint(d)%64)))) ^ S*K
	ah = (v<<(uint(d)%64) | v&e<<(uint(f)%64) | (v&g<<(uint(h)%64) | v&i<<(uint(j)%64)) | (int64(uint64(v)>>(uint(j)%64))&i | int64(uint64(v)>>(uint(h)%64))&g | (int64(uint64(v)>>(uint(f)%64))&e | int64(uint64(v)>>(uint(d)%64))))) * b7
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = base.I64_rotl(ah<<(uint(d)%64)|ah&e<<(uint(f)%64)|(ah&g<<(uint(h)%64)|ah&i<<(uint(j)%64))|(int64(uint64(ah)>>(uint(j)%64))&i|int64(uint64(ah)>>(uint(h)%64))&g|(int64(uint64(ah)>>(uint(f)%64))&e|int64(uint64(ah)>>(uint(d)%64))))^v*b8, v)
	T = b6 ^ g2
	ai = (T<<(uint(d)%64) | T&e<<(uint(f)%64) | (T&g<<(uint(h)%64) | T&i<<(uint(j)%64)) | (int64(uint64(T)>>(uint(j)%64))&i | int64(uint64(T)>>(uint(h)%64))&g | (int64(uint64(T)>>(uint(f)%64))&e | int64(uint64(T)>>(uint(d)%64))))) * J
	U = g3 ^ (T*K ^ (ai<<(uint(d)%64) | ai&e<<(uint(f)%64) | (ai&g<<(uint(h)%64) | ai&i<<(uint(j)%64)) | (int64(uint64(ai)>>(uint(j)%64))&i | int64(uint64(ai)>>(uint(h)%64))&g | (int64(uint64(ai)>>(uint(f)%64))&e | int64(uint64(ai)>>(uint(d)%64))))))
	aj = (U<<(uint(d)%64) | U&e<<(uint(f)%64) | (U&g<<(uint(h)%64) | U&i<<(uint(j)%64)) | (int64(uint64(U)>>(uint(j)%64))&i | int64(uint64(U)>>(uint(h)%64))&g | (int64(uint64(U)>>(uint(f)%64))&e | int64(uint64(U)>>(uint(d)%64))))) * J
	w = aj<<(uint(d)%64) | aj&e<<(uint(f)%64) | (aj&g<<(uint(h)%64) | aj&i<<(uint(j)%64)) | (int64(uint64(aj)>>(uint(j)%64))&i | int64(uint64(aj)>>(uint(h)%64))&g | (int64(uint64(aj)>>(uint(f)%64))&e | int64(uint64(aj)>>(uint(d)%64)))) ^ U*K
	x = (w<<(uint(d)%64) | w&e<<(uint(f)%64) | (w&g<<(uint(h)%64) | w&i<<(uint(j)%64)) | (int64(uint64(w)>>(uint(j)%64))&i | int64(uint64(w)>>(uint(h)%64))&g | (int64(uint64(w)>>(uint(f)%64))&e | int64(uint64(w)>>(uint(d)%64))))) * b7
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = base.I64_rotl(x<<(uint(d)%64)|x&e<<(uint(f)%64)|(x&g<<(uint(h)%64)|x&i<<(uint(j)%64))|(int64(uint64(x)>>(uint(j)%64))&i|int64(uint64(x)>>(uint(h)%64))&g|(int64(uint64(x)>>(uint(f)%64))&e|int64(uint64(x)>>(uint(d)%64))))^w*b8, w)
	Fn293(m, b+344, eQ, aD)
	a = m.M
	kM = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = kM
	kN = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = kN
	kO = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = kO
	kP = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = kP
	kQ = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = kQ
	kR = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = kR
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if eR == 2 {
		goto bm
	}
	cG = eR
bn:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if eS == 2 {
		goto bo
	}
	cH = eS
bp:
	if cH&3 == 2 {
		goto L
	}
	eT = 1
	if cH&eT != 0 {
		goto L
	}
	if cG&1 != 0 {
		bt = eT
		goto M
	}
	bs = m.Env.Malloc(m, int32(8))
	a = m.M
	if bs == 0 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = 73
	cI = m.G1
	*(*int32)(unsafe.Add(a, uint32(bs))) = cI + 52914
	eU = 1
	g5 = 0
	a5 = l0
	bP = l1
	bQ = l2
	bR = l3
	p = b
	a6 = cI
	bS = cI + 493488
	bT = 0
	bU = bs
	bc = g5
	a7 = eU
	b9 = g5
	bV = eU
	goto f
bj:
	Fn194(m, 4, eK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	cG = ia
	goto bn
bq:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
M:
	cJ = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if aD == 0 {
		dt = l0
		gj = l1
		gk = l2
		gl = l3
		k = b
		gm = V
		gn = V
		gp = V
		g6 = x
		gq = V
		du = cJ
		goto F
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eX = 1
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	bu = l0
	bv = l1
	aX = l2
	n = l3
	c = b
	aE = V
	l = eW
	aF = V
	kS = x
	aY = V
	ic = eY
	eZ = bt
	cK = cJ
	id = eW + aD*72
	e0 = bt & eX
	ie = base.B2i32(uint32(eX) < uint32(bt)) & eY
	e1 = b + 381
	e2 = b + 400
	aZ = b + 360
	e3 = cJ + 12
br:
	cL = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if uint32(cL) < 2 {
		goto bs
	}
	e4 = l + 32
	e5 = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e7 = base.B2i32(e0 == e5) & base.B2i32(e6 != e5)
	if uint32(eZ) < 2 {
		a0 = e7
		C = aE
		D = aF
		E = aY
		F = e4
		goto g
	}
	ig = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cM = e6
	bw = e7
	cN = ig
	bx = e4
bt:
	if cM == 0 {
		a0 = bw
		C = aE
		D = aF
		E = aY
		F = bx
		goto g
	}
	fb = *(*int32)(unsafe.Add(a, uint32(cK+16)))
	if fb == 0 {
		a0 = bw
		C = aE
		D = aF
		E = aY
		F = bx
		goto g
	}
	ih = *(*int32)(unsafe.Add(a, uint32(e3)))
	by = aE
	bz = aF
	o = cN
bu:
	fc = o + 24
	cO = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cP = fb << 5
bv:
	cQ = ih + cP
	ii = *(*int32)(unsafe.Add(a, uint32(cQ+-24)))
	if ii != bA {
		goto bw
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cQ+-28)))
	ik = m.Env.Memcmp(m, ij, cO, bA)
	a = m.M
	if ik == 0 {
		goto bx
	}
bw:
	fd = cP + -32
	if fd != 0 {
		cP = fd
		goto bv
	}
	A = by
	B = bz
b:
	if fc != cN+cM*24 {
		by = A
		bz = B
		o = fc
		goto bu
	}
	a0 = bw
	C = A
	D = B
	E = o
	F = bx
g:
	if a0 != 0 {
		goto N
	}
	it = *(*int32)(unsafe.Add(a, uint32(e3)))
	iu = *(*int32)(unsafe.Add(a, uint32(cK+16)))
	Fn2183(m, c+344, F, it, iu)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(c)+348))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if fq != -1 {
		goto by
	}
	if cW == 0 {
		goto N
	}
	iv = *(*int32)(unsafe.Add(a, uint32(F+20)))
	iw = *(*int32)(unsafe.Add(a, uint32(F+16)))
	cX = iv
	cY = cW
	aH = C
	cZ = D
	c0 = iw
	aI = E
	c1 = F
O:
	Fn1958(m, c+144, c0, cX)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(l)+56))
	fr = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < fr {
		fs = c2
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = fr + 1
	ix = *(*int32)(unsafe.Add(a, uint32(l)+56))
	fs = ix
bz:
	ft = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = fs
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = ft
	iy = m.G2
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = iy + 296
	iz = *(*int32)(unsafe.Add(a, uint32(l)+68))
	Fn1871(m, c+192, iz+8, cY, n)
	a = m.M
	fu = *(*int32)(unsafe.Add(a, uint32(c)+192))
	switch fu + 1 {
	case 0:
		goto bA
	case 1:
		goto bB
	default:
	}
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(c)+229)))
	*(*uint16)(unsafe.Add(a, uint32(c)+104)) = uint16(jv)
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+231)))
	*(*uint8)(unsafe.Add(a, uint32(c)+106)) = uint8(jw)
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+228)))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+224))
	jz = *(*int32)(unsafe.Add(a, uint32(c)+220))
	jA = *(*int32)(unsafe.Add(a, uint32(c)+216))
	kX = *(*int64)(unsafe.Add(a, uint32(c)+208))
	kY = *(*int64)(unsafe.Add(a, uint32(c)+200))
	jB = *(*int32)(unsafe.Add(a, uint32(c)+196))
	Fn1962(m, c+236)
	a = m.M
	a5 = bu
	bP = bv
	bQ = aX
	bR = n
	p = c
	a6 = jB
	bS = jy
	bT = jx
	bU = jz
	bc = kY
	a7 = fu
	b9 = kX
	bV = jA
	goto f
L:
	if cG&1 != 0 {
		goto bC
	}
	eV = 2
bD:
	bt = eV
	goto M
bo:
	cH = ib
	goto bp
bC:
	eV = 3
	goto bD
a:
	do = l + 72
	if do != id {
		aE = G
		l = do
		aF = H
		aY = I
		goto br
	}
	dt = bu
	gj = bv
	gk = aX
	gl = n
	k = c
	gm = G
	gn = do
	gp = H
	g6 = kS
	gq = I
	du = cK
	goto F
P:
	Fn1964(m, c+236, f2)
	a = m.M
	f3 = c + 192
	Fn2181(m, f3, aX)
	a = m.M
	a3 = m.G1
	Fn2182(m, c+344, f3)
	a = m.M
	kZ = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(aZ)+32)) = kZ
	k0 = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(aZ)+24)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(aZ)+16)) = k1
	k2 = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = k3
	k4 = *(*int64)(unsafe.Add(a, uint32(c)+236))
	*(*int64)(unsafe.Add(a, uint32(e2))) = k4
	jC = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(e2)+8)) = jC
	dl = *(*int32)(unsafe.Add(a, uint32(c)+140))
	jD = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if dl != jD {
		goto Q
	}
	bN = c + 132
	jE = m.G0
	au = jE - 16
	m.G0 = au
	dm = 4
	f4 = *(*int32)(unsafe.Add(a, uint32(bN)))
	jF = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	f5 = f4 << 1
	if uint32(dm) < uint32(f5) {
		goto bE
	}
	dn = dm
bF:
	Fn259(m, au+dm, f4, jF, dn, 8, 72)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if jG != 1 {
		goto bG
	}
	jH = *(*int32)(unsafe.Add(a, uint32(au)+8))
	jI = *(*int32)(unsafe.Add(a, uint32(au)+12))
	Fn257(m, jH, jI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	f2 = F
	goto P
bH:
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(c)+309)))
	*(*uint16)(unsafe.Add(a, uint32(c)+104)) = uint16(jo)
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+311)))
	*(*uint8)(unsafe.Add(a, uint32(c)+106)) = uint8(jp)
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+308)))
	jr = *(*int32)(unsafe.Add(a, uint32(c)+304))
	js = *(*int32)(unsafe.Add(a, uint32(c)+300))
	jt = *(*int32)(unsafe.Add(a, uint32(c)+296))
	kV = *(*int64)(unsafe.Add(a, uint32(c)+288))
	kW = *(*int64)(unsafe.Add(a, uint32(c)+280))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+276))
	a5 = bu
	bP = bv
	bQ = aX
	bR = n
	p = c
	a6 = ju
	bS = jr
	bT = jq
	bU = js
	bc = kW
	a7 = fv
	b9 = kV
	bV = jt
	goto f
S:
	bM = *(*int32)(unsafe.Add(a, uint32(n)+24))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ft
	if bM == 0 {
		G = aH
		H = a2
		I = aI
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < f0 {
		G = aH
		H = a2
		I = aI
		goto a
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = f1
	if f1 != 0 {
		G = aH
		H = a2
		I = aI
		goto a
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	G = aH
	H = a2
	I = aI
	goto a
bB:
	fL = *(*int32)(unsafe.Add(a, uint32(c)+196))
	fM = *(*int32)(unsafe.Add(a, uint32(c)+200))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	jc = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uint32(a1) <= uint32(jc-bJ) {
		goto bI
	}
	bK = c + 132
	jd = m.G0
	at = jd - 16
	m.G0 = at
	de = a1 + bJ
	if uint32(a1) <= uint32(de) {
		goto bJ
	}
	fN = 0
	Fn257(m, fN, fN)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	db = *(*int32)(unsafe.Add(a, uint32(c)+128))
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if db != i4 {
		goto T
	}
	bI = c + 120
	i5 = m.G0
	as = i5 - 16
	m.G0 = as
	dc = 4
	fI = *(*int32)(unsafe.Add(a, uint32(bI)))
	i6 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	fJ = fI << 1
	if uint32(dc) < uint32(fJ) {
		goto bK
	}
	dd = dc
bL:
	fK = 4
	Fn3040(m, as+dc, fI, i6, dd, fK, fK)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if i7 != 1 {
		goto bM
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	Fn257(m, i8, i9)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
by:
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(e1))))
	*(*uint16)(unsafe.Add(a, uint32(c)+104)) = uint16(iX)
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+106)) = uint8(iY)
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+380)))
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+376))
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+372))
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+368))
	kT = *(*int64)(unsafe.Add(a, uint32(c)+360))
	kU = *(*int64)(unsafe.Add(a, uint32(c)+352))
	a5 = bu
	bP = bv
	bQ = aX
	bR = n
	p = c
	a6 = cW
	bS = i0
	bT = iZ
	bU = i1
	bc = kU
	a7 = fq
	b9 = kT
	bV = i2
	goto f
N:
	iA = *(*int32)(unsafe.Add(a, uint32(l)+68))
	iB = *(*int32)(unsafe.Add(a, uint32(l)+60))
	iC = *(*int32)(unsafe.Add(a, uint32(l)+64))
	Fn1963(m, c+272, iA+8, iB, iC, n)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(c)+272))
	switch fv + 1 {
	case 0:
		goto bN
	case 1:
		goto bO
	default:
		goto bH
	}
bs:
	e8 = l + 32
	e9 = 0
	fa = base.B2i32(e0 == e9) & base.B2i32(cL != e9)
	if uint32(eZ) < 2 {
		a0 = fa
		C = aE
		D = aF
		E = aY
		F = e8
		goto g
	}
	cM = cL
	bw = fa
	cN = l + 4
	bx = e8
	goto bt
bx:
	fe = cQ + -16
	ff = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ff == 0 {
		cX = bA
		cY = fe
		aH = by
		cZ = bz
		c0 = cO
		aI = o
		c1 = o
		goto O
	}
	fg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cR = fe
	y = by
	z = bz
	X = fg
bP:
	aG = *(*int32)(unsafe.Add(a, uint32(cR+4)))
	fh = *(*int32)(unsafe.Add(a, uint32(cR)))
	if fh < 0 {
		goto bQ
	}
	fi = 3
bR:
	switch fi + -6 {
	case 0:
		goto bS
	case 1:
		goto bT
	default:
		A = y
		B = z
		goto b
	}
bU:
	cX = bA
	cY = bB
	aH = bC
	cZ = bD
	c0 = cO
	aI = o
	c1 = o
	goto O
o:
	fp = X + 16
	if fp != fg+ff<<4 {
		cR = bB
		y = bC
		z = bD
		X = fp
		goto bP
	}
	goto bU
bV:
	fo = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ir = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	if uint32(ir) <= uint32(fo) {
		A = y
		B = z
		goto b
	}
	is = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	bB = is + fo<<4
	bC = y
	bD = z
	goto o
bW:
	fm = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	if uint32(fn) <= uint32(fm+-1) {
		A = y
		B = z
		goto b
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	bB = iq + (fn-fm)<<4
	bC = y
	bD = z
	goto o
bT:
	im = *(*int32)(unsafe.Add(a, uint32(X)))
	if im != 0 {
		A = y
		B = z
		goto b
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aG)+16))
	if fj == 0 {
		A = y
		B = z
		goto b
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(X)+12))
	cU = fj << 5
bX:
	cV = cS + cU
	in = *(*int32)(unsafe.Add(a, uint32(cV+-24)))
	if in != fk {
		goto bY
	}
	io = *(*int32)(unsafe.Add(a, uint32(cV+-28)))
	ip = m.Env.Memcmp(m, io, cT, fk)
	a = m.M
	if ip == 0 {
		goto bZ
	}
bY:
	fl = cU + -32
	if fl != 0 {
		cU = fl
		goto bX
	}
	A = cT
	B = cS
	goto b
bS:
	il = *(*int32)(unsafe.Add(a, uint32(X)))
	switch il {
	default:
		A = y
		B = z
		goto b
	case 1:
		goto bV
	case 2:
		goto bW
	}
bQ:
	fi = fh ^ -2147483648
	goto bR
bZ:
	bB = cV + -16
	bC = cT
	bD = cS
	goto o
bO:
	iN = *(*int32)(unsafe.Add(a, uint32(c)+276))
	fD = *(*int32)(unsafe.Add(a, uint32(c)+280))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+284))
	iO = *(*int32)(unsafe.Add(a, uint32(c)+132))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if uint32(aJ) <= uint32(iO-bF) {
		goto b0
	}
	bG = c + 132
	iP = m.G0
	ar = iP - 16
	m.G0 = ar
	c6 = aJ + bF
	if uint32(aJ) <= uint32(c6) {
		goto b1
	}
	fE = 0
	Fn257(m, fE, fE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if fw == 0 {
		goto b2
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	iD = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if c3 != iD {
		goto U
	}
	bE = c + 120
	iE = m.G0
	aq = iE - 16
	m.G0 = aq
	c4 = 4
	fx = *(*int32)(unsafe.Add(a, uint32(bE)))
	iF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	fy = fx << 1
	if uint32(c4) < uint32(fy) {
		goto b3
	}
	c5 = c4
b4:
	fz = 4
	Fn3040(m, aq+c4, fx, iF, c5, fz, fz)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if iG != 1 {
		goto b5
	}
	iH = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	iI = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	Fn257(m, iH, iI)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	if ie == 0 {
		goto R
	}
	fA = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if uint32(fA) < 2 {
		goto b6
	}
	iL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fB = iL
	fC = iM
b7:
	if fB == 0 {
		goto R
	}
	f2 = fC
	goto P
U:
	iK = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(iK+c3<<2))) = fw
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = c3 + 1
	G = C
	H = D
	I = E
	goto a
b3:
	c5 = fy
	goto b4
b5:
	iJ = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	*(*int32)(unsafe.Add(a, uint32(bE))) = c5
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = iJ
	m.G0 = aq + 16
	goto U
b6:
	fB = fA
	fC = l + 4
	goto b7
p:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = da + aJ
	if iN == 0 {
		G = C
		H = D
		I = E
		goto a
	}
	m.Env.Free(m, fD)
	a = m.M
	G = C
	H = D
	I = E
	goto a
V:
	fH = aJ * 72
	if fH == 0 {
		da = bH
		goto p
	}
	iW = *(*int32)(unsafe.Add(a, uint32(c)+136))
	base.MemoryCopy(m, iW+bH*72, fD, fH)
	da = bH
	goto p
b0:
	if aJ == 0 {
		da = bF
		goto p
	}
	bH = bF
	goto V
b8:
	iV = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bH = iV
	goto V
b1:
	c7 = 4
	fF = *(*int32)(unsafe.Add(a, uint32(bG)))
	iQ = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	fG = fF << 1
	if uint32(c6) < uint32(fG) {
		goto b9
	}
	c8 = c6
ca:
	if uint32(c8) < uint32(c7) {
		goto cb
	}
	c9 = c8
cc:
	Fn259(m, ar+c7, fF, iQ, c9, 8, 72)
	a = m.M
	iR = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if iR != 1 {
		goto cd
	}
	iS = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	iT = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	Fn257(m, iS, iT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	c8 = fG
	goto ca
cb:
	c9 = c7
	goto cc
cd:
	iU = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	*(*int32)(unsafe.Add(a, uint32(bG))) = c9
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = iU
	m.G0 = ar + 16
	goto b8
T:
	jb = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(jb+db<<2))) = i3
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = db + 1
	a2 = cZ
	goto S
bK:
	dd = fJ
	goto bL
bM:
	ja = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(bI))) = dd
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = ja
	m.G0 = as + 16
	goto T
W:
	if fL == 0 {
		goto ce
	}
	m.Env.Free(m, fM)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = fZ
	a2 = fL
	goto S
X:
	fR = 72
	dj = fM
	fS = di
	dk = fQ + di*fR
	fT = a1 * fR
cf:
	fU = c + 344
	bL = 72
	base.MemoryCopy(m, fU, dj, bL)
	fV = c + 272
	fW = 1
	jm = *(*int32)(unsafe.Add(a, uint32(l)+60))
	jn = *(*int32)(unsafe.Add(a, uint32(l)+64))
	Fn1961(m, fV, c1, fU, ic&fW, jm, jn)
	a = m.M
	base.MemoryCopy(m, dk, fV, bL)
	fX = fS + fW
	fY = fT + -72
	if fY != 0 {
		dj = dj + bL
		fS = fX
		dk = dk + bL
		fT = fY
		goto cf
	}
	fZ = fX
	goto W
bI:
	if a1 == 0 {
		fZ = bJ
		goto W
	}
	jl = *(*int32)(unsafe.Add(a, uint32(c)+136))
	fQ = jl
	di = bJ
	goto X
cg:
	jj = *(*int32)(unsafe.Add(a, uint32(c)+136))
	jk = *(*int32)(unsafe.Add(a, uint32(c)+140))
	fQ = jj
	di = jk
	goto X
bJ:
	df = 4
	fO = *(*int32)(unsafe.Add(a, uint32(bK)))
	je = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	fP = fO << 1
	if uint32(de) < uint32(fP) {
		goto ch
	}
	dg = de
ci:
	if uint32(dg) < uint32(df) {
		goto cj
	}
	dh = dg
ck:
	Fn259(m, at+df, fO, je, dh, 8, 72)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if jf != 1 {
		goto cl
	}
	jg = *(*int32)(unsafe.Add(a, uint32(at)+8))
	jh = *(*int32)(unsafe.Add(a, uint32(at)+12))
	Fn257(m, jg, jh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	dg = fP
	goto ci
cj:
	dh = df
	goto ck
cl:
	ji = *(*int32)(unsafe.Add(a, uint32(at)+8))
	*(*int32)(unsafe.Add(a, uint32(bK))) = dh
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = ji
	m.G0 = at + 16
	goto cg
Q:
	jK = *(*int32)(unsafe.Add(a, uint32(c)+136))
	f6 = 72
	base.MemoryCopy(m, jK+dl*f6, c+344, f6)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = dl + 1
	G = C
	H = D
	I = E
	goto a
bE:
	dn = f5
	goto bF
bG:
	jJ = *(*int32)(unsafe.Add(a, uint32(au)+8))
	*(*int32)(unsafe.Add(a, uint32(bN))) = dn
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = jJ
	m.G0 = au + 16
	goto Q
bh:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	Fn194(m, 1, av)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	gg = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gg {
		goto n
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gh
	if gh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	goto n
G:
	dy = *(*int32)(unsafe.Add(a, uint32(k)+276))
	if dy == 0 {
		goto Y
	}
	gz = dy << 3
	if gz+dy == -17 {
		goto Y
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(k)+272))
	m.Env.Free(m, j1-gz+-8)
	a = m.M
Y:
	j2 = *(*int32)(unsafe.Add(a, uint32(k)+140))
	if j2 == 0 {
		goto a7
	}
	lg = *(*int64)(unsafe.Add(a, uint32(k)+136))
	j3 = *(*int32)(unsafe.Add(a, uint32(k)+132))
	gA = *(*int32)(unsafe.Add(a, uint32(k)+124))
	gB = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if gB == 0 {
		goto cm
	}
	dz = gA
	gC = gB
cn:
	j4 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(dz)))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[14])))
	if 0 < j5 {
		goto co
	}
	Fn224(m, bY)
	a = m.M
q:
	gF = gC + -1
	if gF != 0 {
		dz = dz + 4
		gC = gF
		goto cn
	}
cm:
	j6 = *(*int32)(unsafe.Add(a, uint32(k)+120))
	if j6 == 0 {
		goto cp
	}
	m.Env.Free(m, gA)
	a = m.M
cp:
	q = dt
	bZ = k
	gG = j3
	gH = gm
	gI = gn
	gJ = gp
	g7 = lg
	gK = 0
	g8 = g6
	gL = gq
	goto E
H:
	gy = gs + -32
	if gy != 0 {
		gs = gy
		a8 = a8 + 32
		goto a8
	}
	goto G
I:
	j0 = *(*int32)(unsafe.Add(a, uint32(k)+136))
	gx = 72
	base.MemoryCopy(m, j0+dv*gx, k+344, gx)
	*(*int32)(unsafe.Add(a, uint32(k)+140)) = dv + 1
	goto H
a9:
	dx = gw
	goto ba
bb:
	jZ = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(bX))) = dx
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = jZ
	m.G0 = aw + 16
	goto I
co:
	gD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gD {
		goto q
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gE
	if gE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	goto q
ae:
	gX = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gX {
		goto j
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gY
	if gY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	goto j
ab:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ha
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b3
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if kh != 2 {
		goto cq
	}
	ki = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(ki)
cq:
	kj = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn2200(m, l0, kj, l2, b+52)
	a = m.M
	dJ = b
	goto h
}
func Fn2139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, cr, b, cs, aI, ct, cu, bj, aJ, R, cv, bk, cw, bl, cx, p int32
	var bm, cy, cz, bn, bo, bp, bq, br, ao, bs, aK, bt, aL, E, x, c int32
	var j, n, k, s, q, l, o, y, z, A, bu, cA, cB, B, C, f int32
	var g, h, bv, cC, bw, cD, cE, cF, bx, ap, cG, by, bz, bA, aq, ar int32
	var aM, aN, r, as, cH, X, bB, cI, cJ, aO, at, cK, F, aP, bC, cL int32
	var bD, aQ, cM, cN, cO, cP, cQ, aR, Y, bE, au, av, bF, aS, cR, G int32
	var aT, bG, cS, bH, aU, cT, cU, cV, cW, cX, aw, S, bI, cY, ax, cZ int32
	var H, aV, bJ, c0, bK, aW, c1, c2, c3, c4, bL, aX, ay, bM, Z, bN int32
	var c5, az, bO, c6, aY, bP, bQ, aZ, a0, a1, a2, a3, d, a4, i, D int32
	var e, bR, bS, c7, c8, bT, bU, T, U, c9, bV, bW, bX, bY, I, aa int32
	var da, db, dc, dd, de, bZ, b0, df, aA, b1, dg, a5, dh, b2, aB, b3 int32
	var b4, J, a6, b5, di, ab, dj, aC, dk, K, a7, b6, a8, b7, dl, b8 int32
	var a9, ba, dm, dn, do, dp, dq, dr, bb, bc, b9, bd, ca, be, cb, aD int32
	var aE, cc, bf, ds, L, bg, cd, dt, ce, bh, du, dv, dw, dx, dy, aF int32
	var V, cf, aG, cg, ch, ci, aH, bi, ac, ad, ae, dz, dA, cj, ck, N int32
	var O, P, Q, dB, dC, cl, cm, af, ag, ah, ai, dD, cn, co, aj, t int32
	var u, v, w, cp, cq, ak, al, am, an int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT int64
	var dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4 int64
	W = 0
	cr = m.G0
	b = cr - 320
	m.G0 = b
	cs = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cs == -2147483641 {
		goto y
	}
	aI = m.Env.Malloc(m, int32(72))
	a = m.M
	if aI != 0 {
		goto z
	}
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = b + 320
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(l0))) = ak
	d2 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = d2
	d3 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = d3
	d4 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = d4
	goto h
a:
	Fn1266(m, b+36)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(p)))
	if cp <= 1073741823 {
		goto A
	}
	ak = t
	al = v
	am = u
	an = w
	goto d
z:
	cn = b + 176
	Fn2181(m, cn, l2)
	a = m.M
	co = b + 248
	Fn2182(m, co, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = -1
	aj = m.G1
	dX = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = dX
	dY = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = dY
	dZ = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = dZ
	d0 = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d0
	d1 = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d1
	base.MemoryCopy(m, aI, co, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aI
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto h
y:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	R = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 34359738368
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	if aJ != 0 {
		goto C
	}
	bn = -2
	bo = aJ
	bp = R
	bq = W
	br = W
D:
	ao = 8
	bs = ct + ao
	aK = R + aJ<<5
	bt = b + 164
	aL = 0
	E = b + 304
	x = bn
	c = bo
	j = aL
	n = aL
	k = bp
	s = bq
	q = br
	l = ao
	o = ao
	y = W
	z = W
	A = W
b:
	bu = base.B2i32(k == aK)
	if bu == 0 {
		goto E
	}
	B = aK
	C = -2
	f = y
	g = z
	h = A
F:
	if x != -2 {
		goto G
	}
	if j != 0 {
		T = j
		U = l
		goto c
	}
	if cx == 0 {
		goto H
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(bv) < uint32(bl) {
		goto I
	}
H:
	Fn1266(m, b+36)
	a = m.M
	ak = -1
	al = j
	am = p
	an = l
	goto d
B:
	dD = m.G1
	Fn167(m, dD+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	cy = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bn = -1
	bo = cz
	bp = R + 32
	bq = R + 16
	br = cy
	goto D
E:
	cA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	B = k + 32
	C = -1
	f = k + 16
	g = cA
	h = cB
	goto F
e:
	x = C
	c = h
	j = af
	n = ag
	k = B
	s = f
	q = g
	l = ah
	o = ai
	y = f
	z = g
	A = h
	goto b
i:
	switch J {
	case 0:
		goto J
	default:
	case 2:
		goto K
	}
	dU = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dU
	dV = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dV
	dW = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dW
	ac = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if e == 0 {
		t = J
		u = ae
		v = ac
		w = ad
		goto a
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[14])))
	if 0 < dA {
		goto L
	}
	Fn224(m, e)
	a = m.M
	t = J
	u = ae
	v = ac
	w = ad
	goto a
j:
	b4 = 1
	t = 0
	u = b4
	v = b4
	w = b3
	goto a
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if e == 0 {
		goto M
	}
	Fn544(m, b+248, p, e, aa)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if da == 0 {
		goto N
	}
	dQ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dR
	dS = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dS
	db = *(*int32)(unsafe.Add(a, uint32(b)+260))
	dc = *(*int32)(unsafe.Add(a, uint32(b)+256))
	t = 1
	u = c
	v = db
	w = dc
	goto a
O:
	Fn1871(m, b+104, bs, s, l3)
	a = m.M
	bX = 0
	bY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bY != -1 {
		J = bY
		a6 = bX
		goto i
	}
	I = bX
	goto k
c:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bV {
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bW
	if bW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	ak = 0
	al = T
	am = c9
	an = U
	goto d
m:
	if k == aK {
		goto P
	}
	bR = 0
Q:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(bR)
	if cv&1 != 0 {
		goto R
	}
	Fn1871(m, b+104, bs, s, l3)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bS == -1 {
		I = a4
		goto k
	}
	J = bS
	a6 = a4
	goto i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a3
	Fn1885(m, b+88)
	a = m.M
	d = aZ
	a4 = a0
	i = a1
	D = a2
	e = 0
	goto m
S:
	aZ = bA
	a0 = ar
	a1 = aM
	a2 = aN
	a3 = r + 72
	goto f
T:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn1259(m, b+48)
	a = m.M
	af = j
	ag = n
	ah = l
	ai = o
	goto e
I:
	az = m.Env.Malloc(m, int32(10))
	a = m.M
	if az == 0 {
		goto U
	}
	bO = m.G1
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(bO)+uint32(_consts[67]))))
	*(*uint16)(unsafe.Add(a, uint32(az)+8)) = uint16(c6)
	dP = *(*int64)(unsafe.Add(a, uint32(bO)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(az))) = dP
	aY = m.Env.Malloc(m, int32(72))
	a = m.M
	if aY == 0 {
		goto T
	}
	bP = b + 176
	Fn2181(m, bP, l2)
	a = m.M
	bQ = b + 248
	Fn2182(m, bQ, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 45097156633
	base.MemoryCopy(m, aY, bQ, int32(72))
	b3 = aY
	goto j
G:
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(cC)
	Fn2214(m, b+48, cu+ao, q, c, l3)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	switch bw + 1 {
	case 0:
		goto aa
	case 1:
		goto ab
	default:
	case 3:
		goto Z
	}
	dE = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dE
	dF = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dG
	cD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	t = bw
	u = cF
	v = cD
	w = cE
	goto a
aa:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = j
	a4 = n
	i = l
	D = o
	e = c5
	goto m
ab:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ap
	by = bx * 72
	bz = ap + by
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	if bx == 0 {
		aZ = j
		a0 = n
		a1 = l
		a2 = o
		a3 = ap
		goto f
	}
	bA = j
	aq = 0
	ar = n
	aM = l
	aN = o
ac:
	r = ap + aq
	as = *(*int32)(unsafe.Add(a, uint32(r+56)))
	if as == -2 {
		goto S
	}
	dH = *(*int64)(unsafe.Add(a, uint32(r+60)))
	*(*int64)(unsafe.Add(a, uint32(bt))) = dH
	cH = *(*int32)(unsafe.Add(a, uint32(r+68)))
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = as
	dI = *(*int64)(unsafe.Add(a, uint32(r)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dI
	dJ = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(r)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dK
	dL = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dL
	dM = *(*int64)(unsafe.Add(a, uint32(r)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dM
	dN = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dN
	dO = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dO
	X = m.Env.Malloc(m, int32(5))
	a = m.M
	if X == 0 {
		goto Y
	}
	bB = m.G1
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+uint32(_consts[69]))))
	*(*uint8)(unsafe.Add(a, uint32(X)+4)) = uint8(cI)
	cJ = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ
	if as == -1 {
		goto ad
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aO != as {
		goto n
	}
	at = b + 160
	cK = m.G0
	F = cK - 16
	m.G0 = F
	aP = 4
	bC = *(*int32)(unsafe.Add(a, uint32(at)))
	cL = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bD = bC << 1
	if uint32(aP) < uint32(bD) {
		goto ae
	}
	aQ = aP
af:
	Fn259(m, F+aP, bC, cL, aQ, 8, 16)
	a = m.M
	cM = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if cM != 1 {
		goto ag
	}
	cN = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn257(m, cN, cO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	aZ = Z
	a0 = Z
	a1 = aX
	a2 = ay
	a3 = bz
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bE
	base.MemoryCopy(m, b+248, b+104, int32(72))
	if c != 0 {
		goto ai
	}
	av = 1
p:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if bF == -1 {
		goto aj
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if aS != bF {
		goto q
	}
	cR = m.G0
	G = cR - 16
	m.G0 = G
	aT = 4
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	cS = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bH = bG << 1
	if uint32(aT) < uint32(bH) {
		goto ak
	}
	aU = aT
al:
	Fn259(m, G+aT, bG, cS, aU, 8, 16)
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if cT != 1 {
		goto am
	}
	cU = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Fn257(m, cU, cV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	Y = m.Env.Malloc(m, int32(48))
	a = m.M
	if Y == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(Y))) = 21474836480
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 3
	bE = 1
	goto o
n:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aR = cQ + aO<<4
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = 5
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = X
	*(*int64)(unsafe.Add(a, uint32(aR))) = 21474836480
	bE = aO + 1
	goto o
ae:
	aQ = bD
	goto af
ag:
	cP = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(at))) = aQ
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = cP
	m.G0 = F + 16
	goto n
ai:
	au = m.Env.Malloc(m, c)
	a = m.M
	if au == 0 {
		goto W
	}
	if c == 0 {
		av = au
		goto p
	}
	base.MemoryCopy(m, au, q, c)
	av = au
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bI
	base.MemoryCopy(m, b+176, b+248, int32(72))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ar != cY {
		aX = aM
		ay = aN
		goto s
	}
	ax = b + 36
	cZ = m.G0
	H = cZ - 16
	m.G0 = H
	aV = 4
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	c0 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bK = bJ << 1
	if uint32(aV) < uint32(bK) {
		goto an
	}
	aW = aV
ao:
	Fn259(m, H+aV, bJ, c0, aW, 8, 72)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if c1 != 1 {
		goto ap
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn257(m, c2, c3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	S = m.Env.Malloc(m, int32(48))
	a = m.M
	if S == 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 3
	bI = 1
	goto r
q:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+308))
	aw = cX + aS<<4
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	bI = aS + 1
	goto r
ak:
	aU = bH
	goto al
am:
	cW = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = aU
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cW
	m.G0 = G + 16
	goto q
s:
	bM = 72
	base.MemoryCopy(m, ay+n*72+aq, b+176, bM)
	Z = ar + 1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	bN = aq + bM
	if by != bN {
		bA = Z
		aq = bN
		ar = Z
		aM = aX
		aN = ay
		goto ac
	}
	goto ah
aq:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aX = bL
	ay = bL
	goto s
an:
	aW = bK
	goto ao
ap:
	c4 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(ax))) = aW
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = c4
	m.G0 = H + 16
	goto aq
P:
	bR = bm
	goto Q
R:
	if d == 0 {
		goto O
	}
	if e == 0 {
		T = d
		U = i
		goto c
	}
	c7 = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[14])))
	if !(0 < c8) {
		Fn224(m, e)
		a = m.M
		T = d
		U = i
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		T = d
		U = i
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU != 0 {
		T = d
		U = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	T = d
	U = i
	goto c
N:
	if cw == 0 {
		x = C
		c = h
		j = d
		n = I
		k = B
		s = f
		q = g
		l = i
		o = D
		y = f
		z = g
		A = h
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(df) <= uint32(bk) {
		x = C
		c = h
		j = d
		n = I
		k = B
		s = f
		q = g
		l = i
		o = D
		y = f
		z = g
		A = h
		goto b
	}
	aA = m.Env.Malloc(m, int32(10))
	a = m.M
	if aA == 0 {
		goto ar
	}
	b1 = m.G1
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(b1)+uint32(_consts[67]))))
	*(*uint16)(unsafe.Add(a, uint32(aA)+8)) = uint16(dg)
	dT = *(*int64)(unsafe.Add(a, uint32(b1)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(aA))) = dT
	a5 = m.Env.Malloc(m, int32(72))
	a = m.M
	if a5 == 0 {
		goto as
	}
	dh = m.G0
	b2 = 16
	aB = dh - b2
	m.G0 = aB
	Fn2181(m, aB, l2)
	a = m.M
	Fn2182(m, b+248, aB)
	a = m.M
	m.G0 = aB + b2
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+284)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 10
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 2147483674
	base.MemoryCopy(m, a5, b+248, int32(72))
	b3 = a5
	goto j
M:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[14])))
	if !(0 < de) {
		Fn224(m, aa)
		a = m.M
		af = d
		ag = I
		ah = i
		ai = D
		goto e
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bZ {
		x = C
		c = h
		j = d
		n = I
		k = B
		s = f
		q = g
		l = i
		o = D
		y = f
		z = g
		A = h
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b0
	if b0 != 0 {
		x = C
		c = h
		j = d
		n = I
		k = B
		s = f
		q = g
		l = i
		o = D
		y = f
		z = g
		A = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	af = d
	ag = I
	ah = i
	ai = D
	goto e
as:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if e == 0 {
		x = C
		c = h
		j = N
		n = O
		k = B
		s = f
		q = g
		l = P
		o = Q
		y = f
		z = g
		A = h
		goto b
	}
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[14])))
	if 0 < dC {
		goto at
	}
	Fn224(m, e)
	a = m.M
	af = N
	ag = O
	ah = P
	ai = Q
	goto e
au:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	Fn1259(m, b+104)
	a = m.M
	N = d
	O = a6
	P = i
	Q = D
	goto g
J:
	if base.B2i32(bm&255 != aL)&bu != 0 {
		goto aw
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	di = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+116))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(ab) <= uint32(dj-d) {
		goto ax
	}
	aC = b + 36
	dk = m.G0
	K = dk - 16
	m.G0 = K
	a7 = ab + d
	if uint32(ab) <= uint32(a7) {
		goto ay
	}
	b6 = 0
	Fn257(m, b6, b6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	Fn1266(m, b+104|4)
	a = m.M
	N = d
	O = a6
	P = i
	Q = D
	goto g
t:
	if di == 0 {
		goto az
	}
	m.Env.Free(m, b5)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH
	N = aH
	O = aH
	P = bi
	Q = bi
	goto g
u:
	b9 = 72
	bd = b5
	ca = bb
	be = bc + bb*b9
	cb = ab * b9
aA:
	base.MemoryCopy(m, b+248, bd, int32(72))
	if c != 0 {
		goto aB
	}
	aE = 1
v:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cc == -1 {
		goto aC
	}
	bf = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if bf != cc {
		goto w
	}
	ds = m.G0
	L = ds - 16
	m.G0 = L
	bg = 4
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	dt = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ce = cd << 1
	if uint32(bg) < uint32(ce) {
		goto aD
	}
	bh = bg
aE:
	Fn259(m, L+bg, cd, dt, bh, 8, 16)
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if du != 1 {
		goto aF
	}
	dv = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn257(m, dv, dw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	if ab == 0 {
		aH = d
		bi = i
		goto t
	}
	bb = d
	bc = i
	goto u
aG:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bb = dr
	bc = dq
	goto u
ay:
	a8 = 4
	b7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	dl = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	b8 = b7 << 1
	if uint32(a7) < uint32(b8) {
		goto aH
	}
	a9 = a7
aI:
	if uint32(a9) < uint32(a8) {
		goto aJ
	}
	ba = a9
aK:
	Fn259(m, K+a8, b7, dl, ba, 8, 72)
	a = m.M
	dm = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if dm != 1 {
		goto aL
	}
	dn = *(*int32)(unsafe.Add(a, uint32(K)+8))
	do = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn257(m, dn, do)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	a9 = b8
	goto aI
aJ:
	ba = a8
	goto aK
aL:
	dp = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ba
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = dp
	m.G0 = K + 16
	goto aG
aM:
	aH = ch
	bi = bc
	goto t
aB:
	aD = m.Env.Malloc(m, c)
	a = m.M
	if aD == 0 {
		goto av
	}
	if c == 0 {
		aE = aD
		goto v
	}
	base.MemoryCopy(m, aD, q, c)
	aE = aD
	goto v
x:
	aG = 72
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cf
	cg = b + 176
	base.MemoryCopy(m, cg, b+248, aG)
	base.MemoryCopy(m, be, cg, aG)
	ch = ca + 1
	ci = cb + -72
	if ci != 0 {
		bd = bd + aG
		ca = ch
		be = be + aG
		cb = ci
		goto aA
	}
	goto aM
aC:
	V = m.Env.Malloc(m, int32(48))
	a = m.M
	if V == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 3
	cf = 1
	goto x
w:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+308))
	aF = dy + bf<<4
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	cf = bf + 1
	goto x
aD:
	bh = ce
	goto aE
aF:
	dx = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = dx
	m.G0 = L + 16
	goto w
L:
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cj {
		t = J
		u = ae
		v = ac
		w = ad
		goto a
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ck
	if ck != 0 {
		t = J
		u = ae
		v = ac
		w = ad
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	t = J
	u = ae
	v = ac
	w = ad
	goto a
at:
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		x = C
		c = h
		j = N
		n = O
		k = B
		s = f
		q = g
		l = P
		o = Q
		y = f
		z = g
		A = h
		goto b
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cm
	if cm != 0 {
		x = C
		c = h
		j = N
		n = O
		k = B
		s = f
		q = g
		l = P
		o = Q
		y = f
		z = g
		A = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	af = N
	ag = O
	ah = P
	ai = Q
	goto e
A:
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cq
	if cq != 0 {
		ak = t
		al = v
		am = u
		an = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	ak = t
	al = v
	am = u
	an = w
	goto d
}
func Fn2293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var au, cl, b, F, av, aa, cm, cn, co, cp, cq, aw, cr, ax, K, cs int32
	var ct, cu, cv, cw, L, ay, cx, az, h, cy, ab, cz, cA, cB, cC, cD int32
	var aA, cE, cF, cG, q, r, s, cH, u, ac, aB, cI, cJ, cK, aC, aD int32
	var cL, cM, aE, cN, v, aF, cO, aG, aH, cP, cQ, w, aI, cR, cS, cT int32
	var cU, aJ, cV, x, aK, cW, aL, aM, aN, aO, cX, y, c, p, N, ad int32
	var O, cY, z, ae, aP, cZ, G, c0, c1, aQ, aR, c2, c3, c4, aS, aT int32
	var c5, c6, e, f, g, A, d, af, aU, aV, aW, c7, c8, c9, aX, aY int32
	var da, ag, db, dc, dd, aZ, B, a0, n, P, de, df, dg, dh, di, Q int32
	var a1, dj, a2, i, dk, a3, a4, dl, dm, dn, a5, a6, R, do, a7, l int32
	var S, ah, H, a8, dp, dq, a9, I, T, dr, ds, dt, du, dv, U, ba int32
	var dw, bb, j, dx, J, ai, V, dy, dz, dA, dB, dC, W, bc, dD, bd int32
	var k, dE, dF, be, bf, bg, bh, aj, dG, dH, dI, dJ, dK, bi, dL, dM int32
	var dN, t, bj, bk, dO, dP, bl, bm, dQ, bn, bo, dR, dS, bp, dT, C int32
	var bq, dU, br, bs, X, dV, dW, D, ak, bt, dX, dY, dZ, bu, bv, d0 int32
	var d1, d2, E, al, bw, d3, d4, d5, bx, by, d6, bz, bA, bB, bC, bD int32
	var bE, bF, d7, d8, bG, d9, ea, bH, bI, eb, ec, ed, am, ee, o, bJ int32
	var bK, ef, eg, eh, an, ei, ej, ek, el, em, en, eo, ep, eq, er, ao int32
	var es, et, eu, ev, ew, ex, ey, ez, eA, eB, ap, eC, eD, eE, eF, eG int32
	var eH, eI, eJ, eK, eL, aq, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV int32
	var bL, bM int32
	var eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int64
	var fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr int64
	var fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH int64
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, ar, bN, as, bO, bP int64
	var at, Y, bQ, bR, bS, bT, Z, bU, bV, fT, fU, fV, fW, fX, fY, fZ int64
	var f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf int64
	var gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw int64
	var gx, bW, bX, bY, bZ, gy, gz, gA, gB, gC, gD, gE, gF, b0, b1, b2 int64
	var b3, gG, gH, gI, gJ, b4, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT int64
	var gU, gV, gW, gX, gY, gZ, b5, b6, b7, b8, g0, g1, g2, g3, g4, g5 int64
	var g6, g7, g8, g9, ha, hb, hc, hd, b9, ca, cb, cc, he, hf, hg, hh int64
	var hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx int64
	var hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, cd, ce, cf, cg, hI, hJ int64
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, ch, ci, cj, ck int64
	var hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9 int64
	au = 0
	cl = m.G0
	b = cl - 608
	m.G0 = b
	F = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if F == au {
		goto J
	}
	av = 7
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa + 202844
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = aa + 202851
	cm = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b + 496
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = b + 607
	if cm != 2 {
		goto K
	}
	cn = m.G1
	aw = cn + 604220
L:
	cr = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = m.Env.PyObject_CallOneArg(m, cr, F)
	a = m.M
	if ax == 0 {
		goto M
	}
	A = 0
	d = ax
	af = -1
	aU = au
N:
	aV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aV {
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aW
	if aW != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	if af == -1 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aU
	fm = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = fn
	fo = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = fo
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = af
	c7 = int32(uint32(A) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0+11))) = uint8(c7)
	c8 = int32(uint32(A) >> 8)
	*(*uint16)(unsafe.Add(a, uint32(l0)+9)) = uint16(c8)
e:
	m.G0 = b + 608
	return
b:
	A = e
	d = 1
	af = f
	aU = g
	goto N
P:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	fj = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fj
	fk = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fl
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+500))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	e = c6
	f = 1
	g = c5
	goto b
g:
	aT = m.G1
	Fn217(m, aT+211140, 81, aT+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aS = m.G1
	Fn217(m, aS+211140, 81, aS+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn193(m, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
T:
	fg = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fg
	fh = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fh
	fi = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fi
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+572))
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+568))
	e = c4
	f = 1
	g = c3
	goto b
J:
	c2 = m.G1
	Fn167(m, c2+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	co = m.G1
	Fn446(m, b+560, co+604216, b+456)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if cp != 0 {
		goto T
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+564))
	aw = cq
	goto L
M:
	K = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if K == 0 {
		goto U
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[2])))
	if cu == 2 {
		goto V
	}
	Fn187(m, b+607)
	a = m.M
V:
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[3])))
	if ct == cw {
		goto S
	}
	L = b + 568
	ay = 0
	cx = m.G0
	az = 48
	h = cx - az
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(ay)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(ay)
	cy = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(cy)
	Fn3039(m, h+36, h+47)
	a = m.M
	eW = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = eW
	eX = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = eX
	eY = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = eY
	eZ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(L))) = eZ
	m.G0 = h + az
	e0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = e0
	e1 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = e1
	e2 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e2
	e3 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e3
W:
	e4 = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = e4
	e5 = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = e5
	e6 = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = e6
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ab + 54480
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ab + 202844
	cz = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = b + 552
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = b + 607
	if cz != 2 {
		goto X
	}
	cA = m.G1
	aA = cA + 604228
Y:
	cE = *(*int32)(unsafe.Add(a, uint32(aA)))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+524)))
	if cF == 3 {
		goto Z
	}
	cG = Fn612(m, b+496)
	a = m.M
	aE = cG
aa:
	cN = *(*int32)(unsafe.Add(a, uint32(aE)))
	v = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aF + 1
ab:
	cO = m.Env.PyErr_GivenExceptionMatches(m, v, cE)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto i
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	cP = m.G1
	if cO == 0 {
		goto ac
	}
	y = cP + 41456
ad:
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto Q
	}
	p = 1
	if l3 == 0 {
		ad = p
		goto j
	}
	N = m.Env.Malloc(m, l3)
	a = m.M
	if N == 0 {
		goto P
	}
	if l3 == 0 {
		ad = N
		goto j
	}
	base.MemoryCopy(m, N, l2, l3)
	ad = N
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	fb = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fb
	fc = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fc
	fd = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fd
	fe = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = fe
	ff = *(*int64)(unsafe.Add(a, uint32(y)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ff
	O = 0
	cY = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if cY == O {
		e = c
		f = O
		g = p
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+520))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+516))
	if ae == 0 {
		goto ae
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if aP == 0 {
		goto af
	}
	m.T0[aP].(func(*base.Module, int32))(m, ae)
	a = m.M
af:
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if cZ == 0 {
		e = c
		f = O
		g = p
		goto b
	}
	m.Env.Free(m, ae)
	a = m.M
	e = c
	f = O
	g = p
	goto b
U:
	Fn189(m, b+456)
	a = m.M
	goto W
Z:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if cL != 1 {
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b)+516))
	if cM != 0 {
		goto h
	}
	aE = b + 520
	goto aa
ag:
	e8 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = e8
	e9 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = e9
	fa = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fa
	q = *(*int32)(unsafe.Add(a, uint32(b)+572))
	r = *(*int32)(unsafe.Add(a, uint32(b)+568))
	s = 1
	cH = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if cH == 0 {
		e = r
		f = s
		g = q
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+520))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+516))
	if ac == 0 {
		goto ah
	}
	aB = *(*int32)(unsafe.Add(a, uint32(u)))
	if aB == 0 {
		goto ai
	}
	m.T0[aB].(func(*base.Module, int32))(m, ac)
	a = m.M
ai:
	cI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if cI == 0 {
		e = r
		f = s
		g = q
		goto b
	}
	m.Env.Free(m, ac)
	a = m.M
	e = r
	f = s
	g = q
	goto b
X:
	cB = m.G1
	Fn446(m, b+560, cB+604224, b+456)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if cC != 0 {
		goto ag
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+564))
	aA = cD
	goto Y
ah:
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[14])))
	if !(0 < cK) {
		Fn224(m, u)
		a = m.M
		e = r
		f = s
		g = q
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		e = r
		f = s
		g = q
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		e = r
		f = s
		g = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e = r
	f = s
	g = q
	goto b
ac:
	cQ = m.G7
	w = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aI + 1
aj:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+524)))
	if cR == 3 {
		goto ak
	}
	cS = Fn612(m, b+496)
	a = m.M
	aJ = cS
al:
	cV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	x = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aK + 1
am:
	cW = m.Env.PyErr_GivenExceptionMatches(m, x, w)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	cX = m.G1
	if cW == 0 {
		goto R
	}
	y = cX + 41416
	goto ad
ak:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+512))
	if cT != 1 {
		goto g
	}
	cU = *(*int32)(unsafe.Add(a, uint32(b)+516))
	if cU != 0 {
		goto g
	}
	aJ = b + 520
	goto al
ae:
	G = 0
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[14])))
	if !(G < c1) {
		Fn224(m, z)
		a = m.M
		e = c
		f = G
		g = p
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		e = c
		f = G
		g = p
		goto b
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		e = c
		f = G
		g = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	e = c
	f = G
	g = p
	goto b
O:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch c9 {
	default:
	case 1:
		goto an
	case 2:
		aX = A
		goto m
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if da != 1 {
		goto ao
	}
	if aY&1 == 0 {
		goto d
	}
ao:
	ag = m.G1
	fp = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = fp
	db = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = b + 607
	if db != 2 {
		goto ap
	}
	aZ = ag + 510796
aq:
	B = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a0 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = d
	n = m.Env.PyObject_VectorcallMethod(m, B, b+560, int32(-2147483647), int32(0))
	a = m.M
	if n != 0 {
		goto o
	}
	P = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if P == 0 {
		goto as
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[2])))
	if dg == 2 {
		goto at
	}
	Fn187(m, b+607)
	a = m.M
at:
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[3])))
	if df == di {
		goto au
	}
	Q = b + 568
	a1 = 0
	dj = m.G0
	a2 = 48
	i = dj - a2
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(a1)
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(a1)
	dk = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(dk)
	Fn3039(m, i+36, i+47)
	a = m.M
	fq = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = fr
	fs = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(Q))) = ft
	m.G0 = i + a2
	fu = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fv
	fw = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = fx
o:
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	if n != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fy = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = fy
	fz = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = fC
	fD = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fD
	fE = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = fE
	fF = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fF
	dl = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dl
a:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		goto e
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto e
m:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(aX)
	goto n
an:
	if A&255 != 0 {
		goto n
	}
	aX = 0
	goto m
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if a9 == 0 {
		goto q
	}
	I = m.Env.PyNumber_TrueDivide(m, d, a9)
	a = m.M
	if I != 0 {
		goto aw
	}
	T = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if T == 0 {
		goto ax
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[2])))
	if dt == 2 {
		goto ay
	}
	Fn187(m, b+607)
	a = m.M
ay:
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[3])))
	if ds == dv {
		goto az
	}
	U = b + 568
	ba = 0
	dw = m.G0
	bb = 48
	j = dw - bb
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = T
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(ba)
	dx = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+47)) = uint8(dx)
	Fn3039(m, j+36, j+47)
	a = m.M
	fT = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(U)+24)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(U)+16)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(U)+8)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(U))) = fW
	m.G0 = j + bb
	fX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = fX
	fY = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = f0
aA:
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = f4
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = 7
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = aj + 202844
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj + 54480
	dG = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = b + 552
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = b + 607
	if dG != 2 {
		goto aC
	}
	dH = m.G1
	bi = dH + 604228
aD:
	dL = *(*int32)(unsafe.Add(a, uint32(bi)))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+492)))
	if dM == 3 {
		goto aE
	}
	dN = Fn612(m, b+464)
	a = m.M
	bp = dN
aF:
	dT = *(*int32)(unsafe.Add(a, uint32(bp)))
	C = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bq + 1
aG:
	dU = m.Env.PyErr_GivenExceptionMatches(m, C, dL)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < br {
		goto r
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	if dU != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	X = b + 464
	gq = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gx
	dV = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dV
	goto a
ap:
	dc = m.G1
	dd = Fn272(m, dc+510792, b+560)
	a = m.M
	aZ = dd
	goto aq
au:
	Fn193(m, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	Fn189(m, b+424)
	a = m.M
	goto o
av:
	Fn310(m, b+24, n)
	a = m.M
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if dm != 1 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fG = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fN
	dn = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dn
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
aI:
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(b)+25)))
	if do != 0 {
		goto aJ
	}
	if 1073741823 < R {
		goto s
	}
	a7 = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	l = m.Env.Malloc(m, int32(72))
	a = m.M
	if l == 0 {
		goto aK
	}
	if l3 == 0 {
		ah = 1
		goto t
	}
	S = Fn252(m, l3, 1)
	a = m.M
	if S == 0 {
		goto aL
	}
	if l3 == 0 {
		ah = S
		goto t
	}
	base.MemoryCopy(m, S, l2, l3)
	ah = S
t:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	H = m.G1
	fO = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = fS
	goto a
aL:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	if 1073741823 < R {
		goto u
	}
	a8 = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if aY&1 == 0 {
		goto d
	}
	Fn2008(m, b+456, b+4)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if dp != -1 {
		Fn1259(m, b+456)
		a = m.M
		goto d
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+488))
	bN = *(*int64)(unsafe.Add(a, uint32(b)+480))
	as = *(*int64)(unsafe.Add(a, uint32(b)+472))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+464))
	bP = *(*int64)(unsafe.Add(a, uint32(l1)))
	if bP != 1 {
		goto v
	}
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(as) <= uint64(at) {
		goto v
	}
	if uint64(at) < uint64(ar) {
		goto aM
	}
v:
	dq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dq == 0 {
		goto d
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if uint64(bO) <= uint64(Y) {
		goto aN
	}
	if uint64(Y) < uint64(bN) {
		goto aO
	}
aN:
	if base.I32_wrap_i64(bP) != 0 {
		goto aP
	}
	goto d
aM:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = -2147483542
	Fn2345(m, l0, b+560, l2, l3)
	a = m.M
	goto a
aP:
	bQ = as - bO
	if uint64(as) < uint64(bQ) {
		goto aQ
	}
	bR = bQ
aR:
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bT = bS - Y
	if uint64(bS) < uint64(bT) {
		goto aS
	}
	Z = bT
aT:
	if uint64(bR) <= uint64(Z) {
		goto d
	}
	bU = ar - bN
	if uint64(ar) < uint64(bU) {
		goto aU
	}
	bV = bU
aV:
	if uint64(bV) <= uint64(Z) {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = -2147483540
	Fn2345(m, l0, b+560, l2, l3)
	a = m.M
	goto a
aO:
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = -2147483541
	Fn2345(m, l0, b+560, l2, l3)
	a = m.M
	goto a
aQ:
	bR = 0
	goto aR
aS:
	Z = 0
	goto aT
aU:
	bV = 0
	goto aV
q:
	eh = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+552)) = uint8(eh)
	an = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if an == 0 {
		goto w
	}
	Fn2011(m, b+104, b+552, d)
	a = m.M
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if ei == 0 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gK = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gL
	gM = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = gM
	gN = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gR
	ej = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ej
	goto a
c:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = bA
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = 4294967296
	bB = Fn439(m)
	a = m.M
	bC = l1 + 32
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyObject_Str(m, bD)
	a = m.M
	if bE != 0 {
		goto aX
	}
	Fn239(m, b+568)
	a = m.M
	gC = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gD
	gE = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gF
	bF = 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = bF
	d7 = m.G1
	d8 = Fn422(m, bD, b+456, b+496, d7+517956)
	a = m.M
	if bB == 2 {
		goto aZ
	}
	m.Env.PyGILState_Release(m, bB)
	a = m.M
aZ:
	bG = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[14]))) = d9 + -1
	if d8 != 0 {
		goto a0
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+504))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+500))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = 11
	eb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = eb + 42389
	Fn2010(m, b+560, b+456)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if ec == 0 {
		goto a1
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = b1
	b2 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = b3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = b3
	gG = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gG
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = b2
	gH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = b1
	gI = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gI
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = b0
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gJ
	ed = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ed
	if bI == 0 {
		goto a
	}
	m.Env.Free(m, bH)
	a = m.M
	goto a
x:
	bz = m.G1
	Fn217(m, bz+211140, 81, bz+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	d6 = m.G1
	Fn167(m, d6+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	bW = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = bZ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = bZ
	gy = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gy
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = bY
	gz = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gz
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = bX
	gA = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gA
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = bW
	gB = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gB
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if d1 == 0 {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if d2 == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+488))
	al = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if al == 0 {
		goto a4
	}
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if bw == 0 {
		goto a5
	}
	m.T0[bw].(func(*base.Module, int32))(m, al)
	a = m.M
a5:
	d3 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if d3 == 0 {
		goto a
	}
	m.Env.Free(m, al)
	a = m.M
	goto a
aE:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if dR != 1 {
		goto x
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if dS != 0 {
		goto x
	}
	bp = b + 488
	goto aF
a6:
	t = *(*int32)(unsafe.Add(a, uint32(b)+460))
	bj = 0
	bk = m.Env.PyLong_FromLong(m, bj)
	a = m.M
	if bk == bj {
		goto a2
	}
	Fn2009(m, b+64, t, bk)
	a = m.M
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if dO != 1 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gh = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gi
	gj = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gm
	gn = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gp
	dP = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dP
	bl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bl {
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bm
	if bm != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto a
y:
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto z
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
A:
	if ai != 0 {
		goto a6
	}
	goto aB
a8:
	Fn193(m, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	dF = m.G1
	Fn167(m, dF+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
az:
	Fn193(m, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	J = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if J == 0 {
		goto a9
	}
	ai = m.Env.PyNumber_Remainder(m, I, J)
	a = m.M
	if ai == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = ai
	goto y
ax:
	Fn189(m, b+496)
	a = m.M
	goto aA
ba:
	V = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if V == 0 {
		goto bb
	}
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[2])))
	if dA == 2 {
		goto bc
	}
	Fn187(m, b+607)
	a = m.M
bc:
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[3])))
	if dz == dC {
		goto a8
	}
	W = b + 568
	bc = 0
	dD = m.G0
	bd = 48
	k = dD - bd
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(bc)
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+47)) = uint8(dE)
	Fn3039(m, k+36, k+47)
	a = m.M
	f5 = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = f5
	f6 = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(W))) = f8
	m.G0 = k + bd
	f9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gc
bd:
	gd = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ge
	gf = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = 1
	goto y
bb:
	Fn189(m, b+496)
	a = m.M
	goto bd
aC:
	dI = m.G1
	Fn446(m, b+560, dI+604224, b+496)
	a = m.M
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if dJ != 0 {
		goto a3
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+564))
	bi = dK
	goto aD
a7:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+65)))
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto B
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	if dQ&1 != 0 {
		goto q
	}
	goto c
aH:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+480))
	if dW == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+488))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+484))
	if ak == 0 {
		goto be
	}
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if bt == 0 {
		goto bf
	}
	m.T0[bt].(func(*base.Module, int32))(m, ak)
	a = m.M
bf:
	dX = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if dX == 0 {
		goto c
	}
	m.Env.Free(m, ak)
	a = m.M
	goto c
be:
	dY = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[14])))
	if !(0 < dZ) {
		Fn224(m, D)
		a = m.M
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	if bv != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
a4:
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[14])))
	if !(0 < d5) {
		Fn224(m, E)
		a = m.M
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bx {
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = by
	if by != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto a
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = bE
	bF = bA
	goto aY
a1:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+564))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = -2147483625
	Fn2345(m, l0, b+456, l2, l3)
	a = m.M
	goto a
a0:
	am = m.G1
	ee = m.G0
	o = ee - 32
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 461777
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = am + 495332
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = b + 607
	bJ = m.G2
	b4 = 32
	bK = 8
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = base.I64_extend_i32_u(bJ+28)<<(uint(b4)%64) | base.I64_extend_i32_u(o+bK)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = base.I64_extend_i32_u(bJ+bK)<<(uint(b4)%64) | base.I64_extend_i32_u(o)
	ef = m.G1
	Fn217(m, ef+3518, o+16, am+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if ao == 0 {
		goto C
	}
	Fn2011(m, b+184, b+552, d)
	a = m.M
	es = int32(*(*uint8)(unsafe.Add(a, uint32(b)+184)))
	if es != 0 {
		goto bg
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(b)+185)))
	if et != 0 {
		goto D
	}
	Fn2014(m, b+224, d, ao)
	a = m.M
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+224)))
	if eu != 1 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hd
	ev = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ev
	goto a
aW:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if ek != 0 {
		goto E
	}
	Fn2012(m, b+144, d, an)
	a = m.M
	el = int32(*(*uint8)(unsafe.Add(a, uint32(b)+144)))
	if el != 1 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gS = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gT
	gU = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = gU
	gV = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gX
	gY = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gZ
	em = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = em
	goto a
E:
	Fn2013(m, b+8|4, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = l1 + 36
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 2
	eo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eo + 330745
	Fn2010(m, b+560, b+496)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if ep != 1 {
		goto bj
	}
	b5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = b8
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = b8
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = g0
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = b7
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = g1
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = b6
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = g2
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = b5
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = g3
	eq = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eq
	Fn982(m, b+8)
	a = m.M
	goto a
bi:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(b)+145)))
	if en != 0 {
		goto w
	}
	goto E
bj:
	er = *(*int32)(unsafe.Add(a, uint32(b)+564))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = er
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = g5
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = -2147483626
	Fn2345(m, l0, b+456, l2, l3)
	a = m.M
	goto a
C:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ap == 0 {
		goto F
	}
	Fn2011(m, b+264, b+552, d)
	a = m.M
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+264)))
	if eC == 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hs = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hx
	hy = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hz
	eD = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eD
	goto a
bg:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hk = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hr
	eB = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eB
	goto a
D:
	Fn2013(m, b+8|4, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = l1 + 40
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 2
	ex = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ex + 326518
	Fn2010(m, b+560, b+496)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if ey != 1 {
		goto bl
	}
	b9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cc
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = cc
	he = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = cb
	hf = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = ca
	hg = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = b9
	hh = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hh
	ez = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ez
	Fn982(m, b+8)
	a = m.M
	goto a
bh:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(b)+225)))
	if ew != 0 {
		goto C
	}
	goto D
bl:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+564))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eA
	hi = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = -2147483627
	Fn2345(m, l0, b+456, l2, l3)
	a = m.M
	goto a
F:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if aq == 0 {
		goto G
	}
	Fn2011(m, b+344, b+552, d)
	a = m.M
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+344)))
	if eM != 0 {
		goto bm
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+345)))
	if eN != 0 {
		goto H
	}
	Fn2016(m, b+384, d, aq)
	a = m.M
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+384)))
	if eO != 1 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hO = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hV
	eP = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eP
	goto a
bk:
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+265)))
	if eE != 0 {
		goto I
	}
	Fn2015(m, b+304, d, ap)
	a = m.M
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+304)))
	if eF != 1 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hA = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hF
	hG = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hH
	eG = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eG
	goto a
I:
	Fn2013(m, b+8|4, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = l1 + 44
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 2
	eI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eI + 42400
	Fn2010(m, b+560, b+496)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if eJ != 1 {
		goto bp
	}
	cd = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = cg
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = cg
	hI = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hI
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = cf
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hJ
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = ce
	hK = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hK
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = cd
	hL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hL
	eK = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eK
	Fn982(m, b+8)
	a = m.M
	goto a
bo:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+305)))
	if eH != 0 {
		goto F
	}
	goto I
bp:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+564))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hN
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = -2147483628
	Fn2345(m, l0, b+456, l2, l3)
	a = m.M
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	goto e
bm:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = h9
	eV = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eV
	goto a
H:
	Fn2013(m, b+8|4, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 2
	eR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eR + 42402
	Fn2010(m, b+560, b+496)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(b)+560))
	if eS != 1 {
		goto bq
	}
	ch = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = ci
	cj = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = ck
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+564)) = ck
	hW = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = cj
	hX = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = ci
	hY = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = ch
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hZ
	eT = *(*int32)(unsafe.Add(a, uint32(b)+592))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eT
	Fn982(m, b+8)
	a = m.M
	goto a
bn:
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+385)))
	if eQ != 0 {
		goto G
	}
	goto H
bq:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+564))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eU
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h1
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = -2147483629
	Fn2345(m, l0, b+456, l2, l3)
	a = m.M
	goto a
}
func Fn2471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var cK, b, k, at, au, H, av, ac, cL, cM, cN, cO, cP, aw, cQ, f int32
	var P, cR, cS, cT, cU, cV, Q, ax, cW, ay, g, cX, az, ad, cY, cZ int32
	var c0, c1, c2, aA, c3, c4, c5, t, u, v, c6, y, ae, aB, c7, c8 int32
	var c9, aC, aD, da, db, aE, dc, z, aF, dd, aG, aH, de, A, aI, df int32
	var dg, l, aJ, aK, I, dh, di, aL, dj, B, aM, dk, aN, aO, aP, aQ int32
	var dl, dm, n, aR, aS, J, s, w, R, dn, C, af, aT, do, K, dp int32
	var dq, aU, aV, dr, ds, aW, dt, ag, du, dv, dw, aX, D, aY, o, S int32
	var dx, dy, dz, dA, dB, T, aZ, dC, a0, h, dD, dE, dF, a1, a2, a3 int32
	var a4, dG, dH, dI, a5, a6, U, dJ, a7, p, a8, a9, L, ba, dK, dL int32
	var bb, N, V, dM, dN, dO, dP, dQ, W, bc, dR, bd, i, dS, O, ah int32
	var X, dT, dU, dV, dW, dX, Y, be, dY, bf, j, dZ, d0, bg, bh, bi int32
	var bj, bk, ai, d1, d2, d3, d4, d5, bl, d6, d7, d8, x, bm, bn, d9 int32
	var ea, bo, bp, eb, bq, br, ec, ed, bs, ee, E, bt, ef, bu, bv, Z int32
	var eg, eh, F, aj, bw, ei, ej, ek, bx, by, el, em, en, G, ak, bz int32
	var eo, ep, eq, bA, bB, er, bC, bD, bE, bF, bG, bH, bI, es, et, bJ int32
	var eu, ev, bK, bL, ew, ex, ey, ez, q, bM, bN, al, eA, r, bO, bP int32
	var eB, eC, am, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, an, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, ao, eX, eY, eZ, e0, e1, e2, e3 int32
	var e4, e5, e6, ap, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, bQ, bR int32
	var c, d, e, fh, fi int32
	var fj, bS, bT, bU, bV, bW, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft int64
	var fu, fv, fw, fx, fy, fz, bX, bY, bZ, b0, b1, fA, fB, fC, fD, b2 int64
	var b3, b4, b5, b6, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP int64
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int64
	var f6, b7, b8, b9, ca, cb, aq, cc, ar, cd, ce, as, aa, cf, cg, ch int64
	var ci, ab, cj, ck, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int64
	var gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz int64
	var gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, cl, cm, cn, co int64
	var gM, gN, gO, gP, gQ, gR, gS, gT, cp, cq, cr, cs, gU, gV, gW, gX int64
	var ct, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc int64
	var hd, cu, cv, cw, cx, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho int64
	var hp, hq, hr, cy, cz, cA, cB, hs, ht, hu, hv, hw, hx, hy, hz, hA int64
	var hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ int64
	var hR, hS, hT, hU, hV, cC, cD, cE, cF, hW, hX, hY, hZ, h0, h1, h2 int64
	var h3, h4, h5, h6, h7, h8, h9, cG, cH, cI, cJ, ia, ib, ic, id, ie int64
	var ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir int64
	cK = m.G0
	b = cK - 624
	m.G0 = b
	if l2 != 1 {
		goto F
	}
	k = m.Env.Malloc(m, int32(72))
	a = m.M
	if k == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < at {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = at + 1
H:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = l3
	au = -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	fj = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = fj
	H = m.G1
	bS = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = bW
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bU
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bT
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bS
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = au
	c = k
	d = 1
	e = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	ip = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ip
	iq = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = iq
	ir = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ir
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	fh = int32(uint32(c) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l0+11))) = uint8(fh)
	fi = int32(uint32(c) >> 8)
	*(*uint16)(unsafe.Add(a, uint32(l0)+9)) = uint16(fi)
e:
	m.G0 = b + 624
	return
a:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bQ {
		goto e
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bR
	if bR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto e
d:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if bb == 0 {
		goto g
	}
	N = m.Env.PyNumber_TrueDivide(m, f, bb)
	a = m.M
	if N != 0 {
		goto I
	}
	V = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if V == 0 {
		goto J
	}
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[2])))
	if dO == 2 {
		goto K
	}
	Fn187(m, b+623)
	a = m.M
K:
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[3])))
	if dN == dQ {
		goto L
	}
	W = b + 576
	bc = 0
	dR = m.G0
	bd = 48
	i = dR - bd
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = V
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(i)+36)) = uint8(bc)
	dS = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+47)) = uint8(dS)
	Fn3039(m, i+36, i+47)
	a = m.M
	f7 = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = f7
	f8 = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(W))) = ga
	m.G0 = i + bd
	gb = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gb
	gc = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gc
	gd = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = ge
M:
	gf = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gi
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 1
N:
	bk = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = 7
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ai + 202844
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ai + 54480
	d1 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = b + bk
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = b + 560
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = b + 623
	if d1 != 2 {
		goto O
	}
	d2 = m.G1
	bl = d2 + 604228
P:
	d6 = *(*int32)(unsafe.Add(a, uint32(bl)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+500)))
	if d7 == 3 {
		goto Q
	}
	d8 = Fn612(m, b+472)
	a = m.M
	bs = d8
R:
	ee = *(*int32)(unsafe.Add(a, uint32(bs)))
	E = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bt {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bt + 1
S:
	ef = m.Env.PyErr_GivenExceptionMatches(m, E, d6)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto h
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	if ef != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Z = b + 472
	gE = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = gE
	gF = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = gG
	gH = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(Z)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(Z)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+596)) = gK
	gL = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gL
	eg = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eg
	goto a
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	if o != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fQ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fR
	fS = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = fS
	fT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = fU
	fV = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = fV
	fW = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+596)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = fX
	dG = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dG
	goto a
V:
	Fn193(m, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Fn189(m, b+432)
	a = m.M
	goto f
X:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a2 = m.G1
	Fn217(m, a2+211140, 81, a2+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a1 = m.G1
	Fn217(m, a1+211140, 81, a1+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	Fn193(m, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	fN = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fN
	fO = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fP
	dE = *(*int32)(unsafe.Add(a, uint32(b)+580))
	dF = *(*int32)(unsafe.Add(a, uint32(b)+576))
	c = dF
	d = dE
	e = 1
	goto b
G:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	av = 7
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = av
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac + 202844
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ac + 202851
	cL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = b + 504
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b + 623
	if cL != 2 {
		goto ab
	}
	cM = m.G1
	aw = cM + 604220
ac:
	cQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	f = m.Env.PyObject_CallOneArg(m, cQ, l3)
	a = m.M
	if f != 0 {
		goto ad
	}
	P = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if P == 0 {
		goto ae
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[2])))
	if cT == 2 {
		goto af
	}
	Fn187(m, b+623)
	a = m.M
af:
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[3])))
	if cS == cV {
		goto Z
	}
	Q = b + 576
	ax = 0
	cW = m.G0
	ay = 48
	g = cW - ay
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(ax)
	cX = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(cX)
	Fn3039(m, g+36, g+47)
	a = m.M
	fk = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(Q)+24)) = fk
	fl = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(Q)+16)) = fl
	fm = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = fm
	fn = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(Q))) = fn
	m.G0 = g + ay
	fo = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = fo
	fp = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = fp
	fq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = fq
	fr = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = fr
ag:
	fs = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = fs
	ft = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = ft
	fu = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = fu
	fv = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = fv
	az = 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad + 54480
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = ad + 202844
	cY = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = b + az
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = b + 560
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = b + 623
	if cY != 2 {
		goto ah
	}
	cZ = m.G1
	aA = cZ + 604228
ai:
	c3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+532)))
	if c4 == 3 {
		goto aj
	}
	c5 = Fn612(m, b+504)
	a = m.M
	aE = c5
ak:
	dc = *(*int32)(unsafe.Add(a, uint32(aE)))
	z = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aF + 1
al:
	dd = m.Env.PyErr_GivenExceptionMatches(m, z, c3)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if dd != 0 {
		goto am
	}
	de = m.G7
	A = *(*int32)(unsafe.Add(a, uint32(de)))
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741824 <= aI {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aI + 1
an:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(b)+532)))
	if df == 3 {
		goto ao
	}
	dg = Fn612(m, b+504)
	a = m.M
	aL = dg
ap:
	dj = *(*int32)(unsafe.Add(a, uint32(aL)))
	B = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aM + 1
aq:
	dk = m.Env.PyErr_GivenExceptionMatches(m, B, A)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto n
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	if dk != 0 {
		goto ar
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fA
	fB = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fB
	fC = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fC
	dl = *(*int32)(unsafe.Add(a, uint32(b)+508))
	dm = *(*int32)(unsafe.Add(a, uint32(b)+504))
	c = dm
	d = dl
	e = 1
	goto b
ab:
	cN = m.G1
	Fn446(m, b+568, cN+604216, b+464)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if cO != 0 {
		goto aa
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+572))
	aw = cP
	goto ac
ad:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if dr != 2 {
		goto as
	}
	ds = 1
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(ds)
as:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+54)))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+53)))
	if dt != 1 {
		goto at
	}
	if aW&1 == 0 {
		goto d
	}
at:
	ag = m.G1
	fE = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = fE
	du = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = b + 623
	if du != 2 {
		goto au
	}
	aX = ag + 510796
av:
	D = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aY {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aY + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = f
	o = m.Env.PyObject_VectorcallMethod(m, D, b+568, int32(-2147483647), int32(0))
	a = m.M
	if o != 0 {
		goto f
	}
	S = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if S == 0 {
		goto W
	}
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[2])))
	if dz == 2 {
		goto ax
	}
	Fn187(m, b+623)
	a = m.M
ax:
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[3])))
	if dy == dB {
		goto V
	}
	T = b + 576
	aZ = 0
	dC = m.G0
	a0 = 48
	h = dC - a0
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = S
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(aZ)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(aZ)
	dD = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(dD)
	Fn3039(m, h+36, h+47)
	a = m.M
	fF = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(T)+24)) = fF
	fG = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(T)+16)) = fG
	fH = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(T))) = fI
	m.G0 = h + a0
	fJ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = fK
	fL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = fL
	fM = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = fM
	goto f
ae:
	Fn189(m, b+464)
	a = m.M
	goto ag
aj:
	da = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if da != 1 {
		goto k
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+524))
	if db != 0 {
		goto k
	}
	aE = b + 528
	goto ak
ay:
	fw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = fw
	fx = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = fy
	t = *(*int32)(unsafe.Add(a, uint32(b)+580))
	u = *(*int32)(unsafe.Add(a, uint32(b)+576))
	v = 1
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if c6 == 0 {
		c = u
		d = t
		e = v
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+528))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+524))
	if ae == 0 {
		goto az
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if aB == 0 {
		goto aA
	}
	m.T0[aB].(func(*base.Module, int32))(m, ae)
	a = m.M
aA:
	c7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if c7 == 0 {
		c = u
		d = t
		e = v
		goto b
	}
	m.Env.Free(m, ae)
	a = m.M
	c = u
	d = t
	e = v
	goto b
ah:
	c0 = m.G1
	Fn446(m, b+568, c0+604224, b+464)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if c1 != 0 {
		goto ay
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+572))
	aA = c2
	goto ai
az:
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[14])))
	if !(0 < c9) {
		Fn224(m, y)
		a = m.M
		c = u
		d = t
		e = v
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		c = u
		d = t
		e = v
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		c = u
		d = t
		e = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = u
	d = t
	e = v
	goto b
o:
	w = 1
	R = 0
	dn = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if dn == R {
		c = s
		d = w
		e = R
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+528))
	af = *(*int32)(unsafe.Add(a, uint32(b)+524))
	if af == 0 {
		goto aB
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	if aT == 0 {
		goto aC
	}
	m.T0[aT].(func(*base.Module, int32))(m, af)
	a = m.M
aC:
	do = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if do == 0 {
		c = s
		d = w
		e = R
		goto b
	}
	m.Env.Free(m, af)
	a = m.M
	c = s
	d = w
	e = R
	goto b
ao:
	dh = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if dh != 1 {
		goto j
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+524))
	if di != 0 {
		goto j
	}
	aL = b + 528
	goto ap
am:
	l = m.Env.Malloc(m, int32(72))
	a = m.M
	if l == 0 {
		goto Y
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < aJ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aJ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l3
	aK = -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	fz = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = fz
	I = m.G1
	bX = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = b0
	b1 = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = bZ
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = bY
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = bX
	*(*int32)(unsafe.Add(a, uint32(l)+56)) = aK
	s = l
	goto o
ar:
	n = m.Env.Malloc(m, int32(72))
	a = m.M
	if n == 0 {
		goto X
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < aR {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = aR + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l3
	aS = -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aS
	fD = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = fD
	J = m.G1
	b2 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = b2
	b3 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(n)+40)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = b6
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b4
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b2
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = aS
	s = n
	goto o
aB:
	K = 0
	dp = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[14])))
	if !(K < dq) {
		Fn224(m, C)
		a = m.M
		c = s
		d = w
		e = K
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aU {
		c = s
		d = w
		e = K
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	if aV != 0 {
		c = s
		d = w
		e = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	c = s
	d = w
	e = K
	goto b
au:
	dv = m.G1
	dw = Fn272(m, dv+510792, b+568)
	a = m.M
	aX = dw
	goto av
U:
	Fn310(m, b+32, o)
	a = m.M
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if dH != 1 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	fY = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = f1
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = f2
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+596)) = f4
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = f5
	dI = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dI
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
aF:
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+33)))
	if dJ != 0 {
		goto aG
	}
	if 1073741823 < U {
		goto p
	}
	a7 = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	p = m.Env.Malloc(m, int32(72))
	a = m.M
	if p == 0 {
		goto aH
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < a8 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = a8 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = l3
	a9 = -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = f6
	L = m.G1
	b7 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(p)+40)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = ca
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = b9
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = b8
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = b7
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = a9
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
aH:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	if 1073741823 < U {
		goto q
	}
	ba = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ba
	if ba != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	if aW&1 == 0 {
		goto d
	}
	Fn2008(m, b+464, b+12)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if dK != -1 {
		Fn1259(m, b+464)
		a = m.M
		goto d
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+496))
	cc = *(*int64)(unsafe.Add(a, uint32(b)+488))
	ar = *(*int64)(unsafe.Add(a, uint32(b)+480))
	cd = *(*int64)(unsafe.Add(a, uint32(b)+472))
	ce = *(*int64)(unsafe.Add(a, uint32(l1)))
	if ce != 1 {
		goto r
	}
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if uint64(ar) <= uint64(as) {
		goto r
	}
	if uint64(as) < uint64(aq) {
		goto aJ
	}
r:
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if dL == 0 {
		goto d
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if uint64(cd) <= uint64(aa) {
		goto aK
	}
	if uint64(aa) < uint64(cc) {
		goto aL
	}
aK:
	if base.I32_wrap_i64(ce) != 0 {
		goto aM
	}
	goto d
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = -2147483542
	Fn1265(m, l0, b+568, l3)
	a = m.M
	goto a
aM:
	cf = ar - cd
	if uint64(ar) < uint64(cf) {
		goto aN
	}
	cg = cf
aO:
	ch = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ci = ch - aa
	if uint64(ch) < uint64(ci) {
		goto aP
	}
	ab = ci
aQ:
	if uint64(cg) <= uint64(ab) {
		goto d
	}
	cj = aq - cc
	if uint64(aq) < uint64(cj) {
		goto aR
	}
	ck = cj
aS:
	if uint64(ck) <= uint64(ab) {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = -2147483540
	Fn1265(m, l0, b+568, l3)
	a = m.M
	goto a
aL:
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = -2147483541
	Fn1265(m, l0, b+568, l3)
	a = m.M
	goto a
aN:
	cg = 0
	goto aO
aP:
	ab = 0
	goto aQ
aR:
	ck = 0
	goto aS
g:
	eC = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+560)) = uint8(eC)
	am = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if am == 0 {
		goto s
	}
	Fn2011(m, b+112, b+560, f)
	a = m.M
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+112)))
	if eD == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gY = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = gY
	gZ = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gZ
	g0 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = g0
	g1 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = g1
	g2 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = g3
	g4 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+596)) = g4
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = g5
	eE = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eE
	goto a
c:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = bD
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = 4294967296
	bE = Fn439(m)
	a = m.M
	bF = l1 + 32
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyObject_Str(m, bG)
	a = m.M
	if bH != 0 {
		goto aU
	}
	Fn239(m, b+576)
	a = m.M
	gQ = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gR
	gS = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gS
	gT = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gT
	bI = 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = bI
	es = m.G1
	et = Fn422(m, bG, b+464, b+504, es+517956)
	a = m.M
	if bE == 2 {
		goto aW
	}
	m.Env.PyGILState_Release(m, bE)
	a = m.M
aW:
	bJ = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[14]))) = eu + -1
	if et != 0 {
		goto aX
	}
	ev = *(*int32)(unsafe.Add(a, uint32(b)+512))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+508))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+504))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = 11
	ew = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ew + 42389
	Fn2010(m, b+568, b+464)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if ex == 0 {
		goto aY
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cq
	cr = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = cr
	cs = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = cs
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = cs
	gU = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gU
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = cr
	gV = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gV
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = cq
	gW = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gW
	*(*int64)(unsafe.Add(a, uint32(b)+596)) = cp
	gX = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gX
	ey = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ey
	if bL == 0 {
		goto a
	}
	m.Env.Free(m, bK)
	a = m.M
	goto a
t:
	bC = m.G1
	Fn217(m, bC+211140, 81, bC+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	er = m.G1
	Fn167(m, er+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	cl = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = co
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = co
	gM = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gM
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = cn
	gN = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gN
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = cm
	gO = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gO
	*(*int64)(unsafe.Add(a, uint32(b)+596)) = cl
	gP = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gP
	el = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = el
	em = *(*int32)(unsafe.Add(a, uint32(b)+464))
	if em == 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if en == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+496))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if ak == 0 {
		goto a1
	}
	bz = *(*int32)(unsafe.Add(a, uint32(G)))
	if bz == 0 {
		goto a2
	}
	m.T0[bz].(func(*base.Module, int32))(m, ak)
	a = m.M
a2:
	eo = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if eo == 0 {
		goto a
	}
	m.Env.Free(m, ak)
	a = m.M
	goto a
Q:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if ec != 1 {
		goto t
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if ed != 0 {
		goto t
	}
	bs = b + 496
	goto R
a3:
	x = *(*int32)(unsafe.Add(a, uint32(b)+468))
	bm = 0
	bn = m.Env.PyLong_FromLong(m, bm)
	a = m.M
	if bn == bm {
		goto aZ
	}
	Fn2009(m, b+72, x, bn)
	a = m.M
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if d9 != 1 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gw = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = gw
	gx = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = gx
	gy = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = gz
	gA = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+596)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = gD
	ea = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ea
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	if bp != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto a
u:
	bg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	if ah != 0 {
		goto a3
	}
	goto N
a5:
	Fn193(m, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	d0 = m.G1
	Fn167(m, d0+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	Fn193(m, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	O = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if O == 0 {
		goto a6
	}
	ah = m.Env.PyNumber_Remainder(m, N, O)
	a = m.M
	if ah == 0 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ah
	goto u
J:
	Fn189(m, b+504)
	a = m.M
	goto M
a7:
	X = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if X == 0 {
		goto a8
	}
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[2])))
	if dV == 2 {
		goto a9
	}
	Fn187(m, b+623)
	a = m.M
a9:
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[3])))
	if dU == dX {
		goto a5
	}
	Y = b + 576
	be = 0
	dY = m.G0
	bf = 48
	j = dY - bf
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = X
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(be)
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(be)
	dZ = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+47)) = uint8(dZ)
	Fn3039(m, j+36, j+47)
	a = m.M
	gj = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(Y)+24)) = gj
	gk = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(Y)+16)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(Y)+8)) = gl
	gm = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(Y))) = gm
	m.G0 = j + bf
	gn = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = gp
	gq = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = gr
ba:
	gs = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(b)+512))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = gt
	gu = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = gu
	gv = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = gv
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = 1
	goto u
a8:
	Fn189(m, b+504)
	a = m.M
	goto ba
O:
	d3 = m.G1
	Fn446(m, b+568, d3+604224, b+504)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if d4 != 0 {
		goto a0
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+572))
	bl = d5
	goto P
a4:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+73)))
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		goto x
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	if eb&1 != 0 {
		goto g
	}
	goto c
T:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+488))
	if eh == 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+496))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if aj == 0 {
		goto bb
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if bw == 0 {
		goto bc
	}
	m.T0[bw].(func(*base.Module, int32))(m, aj)
	a = m.M
bc:
	ei = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ei == 0 {
		goto c
	}
	m.Env.Free(m, aj)
	a = m.M
	goto c
bb:
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[14])))
	if !(0 < ek) {
		Fn224(m, F)
		a = m.M
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bx {
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = by
	if by != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
a1:
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[14])))
	if !(0 < eq) {
		Fn224(m, G)
		a = m.M
		goto a
	}
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto a
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bB
	if bB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto a
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = bH
	bI = bD
	goto aV
bd:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	al = m.G1
	eA = m.G0
	r = eA - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 461777
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = al + 495332
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b + 623
	bO = m.G2
	ct = 32
	bP = 8
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = base.I64_extend_i32_u(bO+28)<<(uint(ct)%64) | base.I64_extend_i32_u(r+bP)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = base.I64_extend_i32_u(bO+bP)<<(uint(ct)%64) | base.I64_extend_i32_u(r)
	eB = m.G1
	Fn217(m, eB+3518, r+16, al+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+572))
	q = m.Env.Malloc(m, int32(72))
	a = m.M
	if q == 0 {
		goto bd
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < bM {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = bM + 1
be:
	bN = -1
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = bN
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = ez
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = ev
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = bK
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = bL
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = -2147483625
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(q))) = bN
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto a
s:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if an == 0 {
		goto y
	}
	Fn2011(m, b+192, b+560, f)
	a = m.M
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+192)))
	if eN != 0 {
		goto bf
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+193)))
	if eO != 0 {
		goto z
	}
	Fn2014(m, b+232, f, an)
	a = m.M
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+232)))
	if eP != 1 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hk = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = hk
	hl = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hl
	hm = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = hm
	hn = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hn
	ho = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = ho
	hp = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+596)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hr
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eQ
	goto a
aT:
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+113)))
	if eF != 0 {
		goto A
	}
	Fn2012(m, b+152, f, am)
	a = m.M
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if eG != 1 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = g6
	g7 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = g7
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = g9
	ha = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = ha
	hb = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hb
	hc = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+596)) = hc
	hd = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hd
	eH = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eH
	goto a
A:
	Fn2013(m, b+16|4, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = l1 + 36
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 2
	eJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eJ + 330745
	Fn2010(m, b+568, b+504)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if eK != 1 {
		goto bi
	}
	cu = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cx
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = cx
	he = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = he
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = cw
	hf = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hf
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = cv
	hg = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hg
	*(*int64)(unsafe.Add(a, uint32(b)+596)) = cu
	hh = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hh
	eL = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eL
	Fn982(m, b+16)
	a = m.M
	goto a
bh:
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+153)))
	if eI != 0 {
		goto s
	}
	goto A
bi:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+572))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = eM
	hi = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hi
	hj = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = -2147483626
	Fn1265(m, l0, b+464, l3)
	a = m.M
	goto a
y:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if ao == 0 {
		goto B
	}
	Fn2011(m, b+272, b+560, f)
	a = m.M
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+272)))
	if eX == 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hG = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = hG
	hH = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hH
	hI = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = hI
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hJ
	hK = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = hK
	hL = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hL
	hM = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+596)) = hM
	hN = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hN
	eY = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eY
	goto a
bf:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hy = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = hy
	hz = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hz
	hA = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = hA
	hB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hB
	hC = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = hC
	hD = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hD
	hE = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+596)) = hE
	hF = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hF
	eW = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eW
	goto a
z:
	Fn2013(m, b+16|4, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = l1 + 40
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 2
	eS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eS + 326518
	Fn2010(m, b+568, b+504)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if eT != 1 {
		goto bk
	}
	cy = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = cB
	hs = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = cA
	ht = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = cz
	hu = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hu
	*(*int64)(unsafe.Add(a, uint32(b)+596)) = cy
	hv = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hv
	eU = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eU
	Fn982(m, b+16)
	a = m.M
	goto a
bg:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+233)))
	if eR != 0 {
		goto y
	}
	goto z
bk:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+572))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = eV
	hw = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = hx
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = -2147483627
	Fn1265(m, l0, b+464, l3)
	a = m.M
	goto a
B:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if ap == 0 {
		goto C
	}
	Fn2011(m, b+352, b+560, f)
	a = m.M
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+352)))
	if e7 != 0 {
		goto bl
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+353)))
	if e8 != 0 {
		goto D
	}
	Fn2016(m, b+392, f, ap)
	a = m.M
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+392)))
	if e9 != 1 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = h4
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = h6
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+596)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = h9
	fa = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fa
	goto a
bj:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+273)))
	if eZ != 0 {
		goto E
	}
	Fn2015(m, b+312, f, ao)
	a = m.M
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+312)))
	if e0 != 1 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	hO = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = hO
	hP = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hP
	hQ = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = hQ
	hR = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hR
	hS = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hT
	hU = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+596)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hV
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e1
	goto a
E:
	Fn2013(m, b+16|4, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = l1 + 44
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 2
	e3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = e3 + 42400
	Fn2010(m, b+568, b+504)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if e4 != 1 {
		goto bo
	}
	cC = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cD
	cE = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cF
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = cF
	hW = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = hW
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = cE
	hX = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = hX
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = cD
	hY = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = hY
	*(*int64)(unsafe.Add(a, uint32(b)+596)) = cC
	hZ = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = hZ
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e5
	Fn982(m, b+16)
	a = m.M
	goto a
bn:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+313)))
	if e2 != 0 {
		goto B
	}
	goto E
bo:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+572))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = e6
	h0 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = h0
	h1 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = h1
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = -2147483628
	Fn1265(m, l0, b+464, l3)
	a = m.M
	goto a
C:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	goto e
bl:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	ih = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = ih
	ii = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ii
	ij = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = ij
	ik = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ik
	il = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = il
	im = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = im
	in = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+596)) = in
	io = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = io
	fg = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fg
	goto a
D:
	Fn2013(m, b+16|4, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483645
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = l1 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = 2
	fc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fc + 42402
	Fn2010(m, b+568, b+504)
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(b)+568))
	if fd != 1 {
		goto bp
	}
	cG = *(*int64)(unsafe.Add(a, uint32(b)+600))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = cI
	cJ = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = cJ
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+572)) = cJ
	ia = *(*int64)(unsafe.Add(a, uint32(b)+568))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ia
	*(*int64)(unsafe.Add(a, uint32(b)+580)) = cI
	ib = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ib
	*(*int64)(unsafe.Add(a, uint32(b)+588)) = cH
	ic = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = ic
	*(*int64)(unsafe.Add(a, uint32(b)+596)) = cG
	id = *(*int64)(unsafe.Add(a, uint32(b)+592))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = id
	fe = *(*int32)(unsafe.Add(a, uint32(b)+600))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fe
	Fn982(m, b+16)
	a = m.M
	goto a
bm:
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+393)))
	if fb != 0 {
		goto C
	}
	goto D
bp:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+572))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ff
	ie = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = ig
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = -2147483629
	Fn1265(m, l0, b+464, l3)
	a = m.M
	goto a
}
func Fn2615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, hC, b, hD, br, l, hE, hF, hG, hH, hI, dD, hJ, hK, hL, hM int32
	var hN, dE, dF, dG, G, hO, hP, hQ, hR, bs, hS, hT, hU, hV, hW, dH int32
	var bt, dI, az, aA, hX, hY, hZ, h0, h1, aB, dJ, h2, dK, g, h3, bu int32
	var h4, n, dL, dM, h5, H, aC, h6, af, bv, aD, h7, al, h8, h9, dN int32
	var dO, bw, dP, r, s, o, v, aE, ia, ib, ic, id, ie, aF, dQ, ig int32
	var dR, h, ih, aG, aH, aI, dS, bx, aJ, by, dT, aK, aL, aM, aN, aO int32
	var dU, bz, dV, dW, dX, dY, aP, dZ, d0, d1, ii, i, ij, ik, il, d2 int32
	var im, d3, aQ, in, io, aR, bA, ip, iq, ir, d4, is, it, d5, d6, d7 int32
	var iu, iv, iw, ix, bB, bC, am, d8, iy, iz, iA, d9, ag, iB, iC, bD int32
	var ea, eb, bE, ec, ed, ee, ef, eg, eh, ei, ej, bF, bG, an, ek, iD int32
	var iE, iF, el, ah, iG, iH, bH, bI, em, en, eo, ep, eq, er, es, et int32
	var eu, ev, bJ, bK, ew, ex, ey, iI, iJ, aS, ao, iK, ez, eA, eB, iL int32
	var ap, aT, iM, iN, iO, iP, iQ, aU, eC, iR, eD, j, iS, eE, iT, iU int32
	var iV, iW, iX, iY, eF, iZ, i0, i1, i2, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, bL, bM, bN, bO, bP, eO, eP, eQ, bQ, eR, eS, bR, bS, bT, bU int32
	var bV, bW, bX, eT, eU, eV, eW, eX, eY, eZ, e0, e1, aV, bY, e2, bZ int32
	var I, J, K, L, N, O, P, Q, R, S, T, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, i3, e3, e4, e5, e6, i4, i5, aW, i6, U, ca int32
	var e7, i7, e8, cb, i8, i9, ja, jb, jc, cc, t, e9, fa, aX, fb, fc int32
	var jd, cd, je, fd, ce, fe, ff, jf, w, jg, fg, cf, jh, ji, jj, jk int32
	var cg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, x, jl, ch int32
	var jm, jn, jo, jp, ci, cj, jq, jr, js, ft, fu, fv, fw, jt, y, ck int32
	var cl, cm, ju, jv, jw, jx, cn, co, jy, jz, jA, fx, fy, fz, fA, jB int32
	var cp, z, cq, cr, jC, jD, jE, jF, cs, ct, jG, jH, jI, fB, fC, fD int32
	var fE, jJ, cu, A, cv, cw, jK, jL, jM, jN, cx, cy, jO, jP, jQ, fF int32
	var fG, fH, fI, jR, aY, u, cz, cA, jS, jT, jU, jV, cB, cC, jW, jX int32
	var jY, fJ, fK, fL, fM, jZ, aZ, B, cD, cE, j0, j1, j2, j3, cF, cG int32
	var j4, j5, j6, fN, fO, fP, fQ, j7, V, C, cH, a0, j8, j9, ka, cI int32
	var cJ, kb, kc, fR, fS, fT, fU, kd, cK, fV, ke, kf, aq, ai, cL, cM int32
	var cN, ar, aj, cO, D, a1, fW, kg, kh, ki, kj, cP, kk, p, fX, fY int32
	var kl, as, km, kn, ko, fZ, W, f0, kp, kq, kr, ks, kt, ku, f1, kv int32
	var kw, kx, a2, a3, a4, ky, X, cQ, f2, f3, kz, f4, f5, cR, cS, kA int32
	var kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, cT, cU, kL, cV, cW, cX int32
	var cY, a5, a6, kM, cZ, kN, q, f6, f7, kO, c0, a7, kP, f8, E, kQ int32
	var kR, kS, kT, kU, kV, f9, a8, a9, c1, c2, ba, bb, kW, Y, c3, ga int32
	var gb, kX, gc, gd, c4, c5, kY, kZ, k0, k1, k2, k3, at, ge, bc, gf int32
	var k4, Z, c6, gg, gh, k5, gi, gj, c7, c8, k6, k7, k8, k9, la, c9 int32
	var lb, lc, gk, gl, bd, da, be, bf, ld, aa, db, gm, gn, le, gp, gq int32
	var dc, dd, lf, lg, lh, li, lj, lk, au, gr, bg, gs, ll, ab, de, gt int32
	var gu, lm, gv, gw, df, dg, ln, lo, lp, lq, lr, dh, ls, lt, gx, gy int32
	var bh, lu, di, bi, bj, lv, ac, dj, gz, gA, lw, gB, gC, dk, dl, lx int32
	var ly, lz, lA, lB, lC, av, gD, bk, gE, lD, ad, dm, gF, gG, lE, gH int32
	var gI, dn, do, lF, lG, lH, lI, lJ, dp, lK, lL, gJ, gK, gL, gM, dq int32
	var dr, aw, ds, bl, lM, lN, lO, lP, lQ, bm, gN, lR, gO, k, lS, lT int32
	var lU, lV, lW, gP, gQ, gR, gS, gT, d, e, f, gU, lX, ak, lY, gV int32
	var lZ, dt, l4, ax, gW, l5, l6, gX, gY, gZ, F, l7, l8, l9, ma, mb int32
	var mc, g0, ay, md, du, bn, me, mf, g1, g2, mg int32
	var ae, bo, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, g3 int64
	var mu, mv, mw, mx, my, mz, mA, mB, g4, bp, bq, mC, mD, mE, mF, g5 int64
	var mG, mH, g6, g7, g8, mI, g9, ha, hb, mJ, hc, hd, he, mK, mL, mM int64
	var mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, hf, hg, dv, dw, dx, dy int64
	var hh, hi, hj, dz, hk, hl, hm, mX, mY, mZ, m0, dA, hn, ho, hp, m1 int64
	var m2, m3, m4, m5, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, nh int64
	var ni, nj, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, dB, hA, dC, hB int64
	var nk, nl, nm, nn int64
	c = 0
	ae = 0
	hC = m.G0
	b = hC - 752
	m.G0 = b
	hD = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[14])))
	if br <= -1 {
		goto P
	}
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[14]))) = br + 1
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[90]))))
	if hE == 0 {
		goto Q
	}
	Fn186(m)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bo
	hF = m.G1
	Fn249(m, b+664, hF+498772, l1, l2, l3, b+8, 9)
	a = m.M
	mh = *(*int64)(unsafe.Add(a, uint32(b)+664))
	if mh != 1 {
		goto R
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b)+696))
	hH = *(*int32)(unsafe.Add(a, uint32(b)+692))
	hI = *(*int32)(unsafe.Add(a, uint32(b)+688))
	d = hI
	e = hH
	f = hG
a:
	if d == 1 {
		du = e
		bn = f
		goto k
	}
	gU = m.G1
	lX = m.G0
	ak = lX - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(ak))) = gU + 205095
	lY = m.G2
	gV = 8
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = base.I64_extend_i32_u(lY+gV)<<32 | base.I64_extend_i32_u(ak)
	lZ = m.G1
	Fn217(m, lZ+3861, ak+gV, gU+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	g2 = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[14]))) = mg + -1
	m.G0 = b + 752
	return g1
k:
	if du != 0 {
		goto T
	}
	m.Env.PyErr_SetRaisedException(m, bn)
	a = m.M
U:
	g1 = 0
	goto l
d:
	md = m.G1
	du = ay
	bn = md + 493488
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = gW
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if l5 == 0 {
		goto V
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+452))
	m.Env.Free(m, l6)
	a = m.M
V:
	if aq == -1 {
		ay = ax
		goto d
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if gY == 0 {
		goto W
	}
	gZ = gY
	F = gX
X:
	l7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if l7 < 1 {
		goto Y
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(F+4)))
	m.Env.Free(m, l8)
	a = m.M
Y:
	l9 = *(*int32)(unsafe.Add(a, uint32(F+12)))
	if l9 < 1 {
		goto Z
	}
	ma = *(*int32)(unsafe.Add(a, uint32(F+16)))
	m.Env.Free(m, ma)
	a = m.M
Z:
	mb = *(*int32)(unsafe.Add(a, uint32(F+24)))
	if mb < 1 {
		goto aa
	}
	mc = *(*int32)(unsafe.Add(a, uint32(F+28)))
	m.Env.Free(m, mc)
	a = m.M
aa:
	g0 = gZ + -1
	if g0 != 0 {
		gZ = g0
		F = F + 40
		goto X
	}
W:
	if aq == 0 {
		ay = ax
		goto d
	}
	m.Env.Free(m, gX)
	a = m.M
	ay = ax
	goto d
g:
	dt = m.Env.Malloc(m, int32(8))
	a = m.M
	if dt == 0 {
		goto S
	}
	l4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(dt))) = l4 + 50925
	ax = dt
	gW = 53
	goto m
n:
	jl = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jl
	m1 = *(*int64)(unsafe.Add(a, uint32(b)+132))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = m1
	ch = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ch == 0 {
		goto ab
	}
	jm = m.G15
	if ch != jm {
		goto ac
	}
	ci = fo
	cj = 0
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cj
	y = ci
	ck = cj
ae:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cm == cl {
		goto af
	}
	ju = m.G15
	if cm != ju {
		goto ag
	}
	cn = cl
	co = fs
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cn
	cp = cn
	z = co
ai:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cr == cq {
		goto aj
	}
	jC = m.G15
	if cr != jC {
		goto ak
	}
	cs = cq
	ct = fq
al:
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cs
	cu = cs
	A = ct
am:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if cw == cv {
		goto an
	}
	jK = m.G15
	if cw != jK {
		goto ao
	}
	cx = cv
	cy = fn
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = cx
	aY = cx
	u = cy
aq:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if cA == cz {
		goto ar
	}
	jS = m.G15
	if cA != jS {
		goto as
	}
	cB = cz
	cC = fp
at:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = cB
	aZ = cB
	B = cC
au:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cE == cD {
		goto av
	}
	j0 = m.G15
	if cE != j0 {
		goto aw
	}
	cF = cD
	cG = fr
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = cF
	V = cF
	C = cG
ay:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = cH
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a0 == cH {
		goto az
	}
	j8 = m.G15
	if a0 != j8 {
		goto aA
	}
	cI = cH
	cJ = a0
aB:
	*(*uint16)(unsafe.Add(a, uint32(b)+412)) = uint16(cJ)
	*(*uint16)(unsafe.Add(a, uint32(b)+410)) = uint16(cI)
	kb = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+408)) = uint16(kb)
	cK = cI
	fV = cJ
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = dF
	ke = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = base.I64_extend_i32_u(ke+8)<<32 | base.I64_extend_i32_u(b+632)
	kf = m.G1
	Fn214(m, b+448, kf+30944, b+664)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aq == -1 {
		goto aD
	}
	if aY|aZ != 0 {
		goto g
	}
	if V != 0 {
		goto g
	}
	if cK != 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cM = cL * 40
	cN = ai + cM
	if cL == 0 {
		c0 = V
		a7 = ai
		goto o
	}
	ar = b + 668
	aj = 0
	cO = cL + -1
aE:
	D = ai + aj
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a1 == -2 {
		goto aF
	}
	fW = *(*int32)(unsafe.Add(a, uint32(D+36)))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = fW
	hu = *(*int64)(unsafe.Add(a, uint32(D+28)))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(D+20)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = hv
	hw = *(*int64)(unsafe.Add(a, uint32(D+12)))
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = hw
	hx = *(*int64)(unsafe.Add(a, uint32(D+4)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = hx
	*(*int32)(unsafe.Add(a, uint32(ar)+32)) = fW
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = hu
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = hv
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = hw
	*(*int64)(unsafe.Add(a, uint32(ar))) = hx
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = a1
	kg = *(*int32)(unsafe.Add(a, uint32(b)+688))
	if kg != -1 {
		goto p
	}
	kh = *(*int32)(unsafe.Add(a, uint32(b)+676))
	if kh != -1 {
		goto p
	}
	ki = int32(*(*uint16)(unsafe.Add(a, uint32(b)+700)))
	if ki&65535 == 0 {
		goto aG
	}
p:
	kj = Fn2587(m, b+664, b+448)
	a = m.M
	if kj == 0 {
		goto aH
	}
	cP = m.G1
	kk = m.G0
	p = kk - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(p))) = cP + 49723
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = cP + 495332
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 751
	fX = m.G2
	hy = 32
	fY = 8
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = base.I64_extend_i32_u(fX+28)<<(uint(hy)%64) | base.I64_extend_i32_u(p+fY)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = base.I64_extend_i32_u(fX+fY)<<(uint(hy)%64) | base.I64_extend_i32_u(p)
	kl = m.G1
	Fn217(m, kl+3518, p+16, cP+495476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cg
	fn = fh
	ho = dA
	fo = fi
	hp = hn
	fp = fj
	fq = fk
	fr = fl
	fs = fm
	x = base.B2i32(cg == -1)
	goto n
h:
	mX = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = mX
	cf = b + 464
	mY = *(*int64)(unsafe.Add(a, uint32(cf)))
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(cf)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = mZ
	m0 = *(*int64)(unsafe.Add(a, uint32(cf)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = m0
	jh = m.G1
	Fn265(m, b+136, jh+53693, 5, b+664)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(b)+160))
	jj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	jk = *(*int32)(unsafe.Add(a, uint32(b)+152))
	d = jk
	e = jj
	f = ji
	goto a
e:
	Fn2618(m, b+492)
	a = m.M
	goto h
aI:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	Fn193(m, aT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	Fn193(m, aE)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	Fn194(m, 4, bw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	fg = m.G1
	Fn217(m, fg+201954, 35, fg+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	Fn193(m, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	ff = m.G1
	jf = m.G0
	w = jf - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ff + 202213
	jg = 1
	*(*uint16)(unsafe.Add(a, uint32(w)+28)) = uint16(jg)
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = ff + 523636
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = w + 12
	Fn2771(m, w+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
P:
	jd = m.G0
	cd = jd - 16
	m.G0 = cd
	if br != -1 {
		goto aQ
	}
	je = m.G2
	fd = 8
	ce = m.G1
	*(*int64)(unsafe.Add(a, uint32(cd)+8)) = base.I64_extend_i32_u(je+fd)<<32 | base.I64_extend_i32_u(ce+525684)
	Fn217(m, ce+3861, cd+fd, ce+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if dD == 0 {
		goto aP
	}
	Fn311(m, b+664, dD)
	a = m.M
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if hJ != 0 {
		mi = *(*int64)(unsafe.Add(a, uint32(b)+696))
		*(*int64)(unsafe.Add(a, uint32(b)+528)) = mi
		mj = *(*int64)(unsafe.Add(a, uint32(b)+688))
		*(*int64)(unsafe.Add(a, uint32(b)+520)) = mj
		mk = *(*int64)(unsafe.Add(a, uint32(b)+680))
		*(*int64)(unsafe.Add(a, uint32(b)+512)) = mk
		ml = *(*int64)(unsafe.Add(a, uint32(b)+672))
		*(*int64)(unsafe.Add(a, uint32(b)+504)) = ml
		hK = m.G1
		Fn265(m, b+96, hK+53150, 6, b+504)
		a = m.M
		hL = *(*int32)(unsafe.Add(a, uint32(b)+120))
		hM = *(*int32)(unsafe.Add(a, uint32(b)+116))
		hN = *(*int32)(unsafe.Add(a, uint32(b)+112))
		d = hN
		e = hM
		f = hL
		goto a
	}
	dE = *(*int32)(unsafe.Add(a, uint32(b)+672))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(b)+668))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dF
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dG
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if G == dG {
		goto aR
	}
	hO = m.G15
	if G != hO {
		goto aS
	}
	cg = -1
	fh = l
	dA = ae
	fi = c
	hn = ae
	fj = c
	fk = c
	fl = c
	fm = c
	goto q
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = -4294967296
	fn = l
	ho = ae
	fo = c
	hp = ae
	fp = c
	fq = c
	fr = c
	fs = c
	x = 1
	goto n
aS:
	hP = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(hP)+87)))
	if hQ&16 != 0 {
		goto aT
	}
	hR = m.Env.PySequence_Check(m, G)
	a = m.M
	if hR != 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = 15
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = bs + 202308
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = bs + 202323
	hS = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = b + 492
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = b + 544
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = b + 751
	if hS != 2 {
		goto aV
	}
	hT = m.G1
	dH = hT + 604720
aW:
	bt = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < dI {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = dI + 1
aX:
	Fn274(m, b+456, G, bt)
	a = m.M
	goto h
aT:
	aX = m.Env.Malloc(m, int32(8))
	a = m.M
	if aX == 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = 28
	fb = m.G1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fb + 203225
	fc = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+484)) = uint8(fc)
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+456)) = uint8(fc)
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fb + 493472
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = r
	v = m.Env.PyObject_GetIter(m, G)
	a = m.M
	if v != 0 {
		goto aY
	}
	aE = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if aE == 0 {
		goto aZ
	}
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[2])))
	if ic == 2 {
		goto a0
	}
	Fn187(m, b+751)
	a = m.M
a0:
	id = m.G1
	ie = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[3])))
	if ib == ie {
		goto aL
	}
	aF = b + 600
	dQ = 0
	ig = m.G0
	dR = 48
	h = ig - dR
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aE
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(dQ)
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(dQ)
	ih = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+47)) = uint8(ih)
	Fn3039(m, h+36, h+47)
	a = m.M
	mu = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = mw
	mx = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(aF))) = mx
	m.G0 = h + dR
a1:
	aG = b + 600
	my = *(*int64)(unsafe.Add(a, uint32(aG)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = mz
	mA = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = mB
	goto e
a2:
	if 53687092 <= uint32(az) {
		goto aN
	}
	bw = az * 40
	if bw != 0 {
		goto a3
	}
	r = 0
	s = l
	o = 4
	goto b
r:
	H = 4
	aC = 0
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+576))
	if h6 == aC {
		r = aC
		s = l
		o = H
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+584))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+580))
	if bv == 0 {
		goto a4
	}
	aD = *(*int32)(unsafe.Add(a, uint32(af)))
	if aD == 0 {
		goto a5
	}
	m.T0[aD].(func(*base.Module, int32))(m, bv)
	a = m.M
a5:
	h7 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if h7 == 0 {
		r = aC
		s = aD
		o = H
		goto b
	}
	m.Env.Free(m, bv)
	a = m.M
	r = aC
	s = aD
	o = H
	goto b
a6:
	Fn189(m, b+560)
	a = m.M
	goto r
a7:
	mq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = mt
	bu = m.G1
	h4 = m.G0
	n = h4 - 32
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(n))) = bu + 475794
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bu + 492608
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b + 632
	dL = m.G2
	g3 = 32
	dM = 8
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(dL+28)<<(uint(g3)%64) | base.I64_extend_i32_u(n+dM)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = base.I64_extend_i32_u(dL+dM)<<(uint(g3)%64) | base.I64_extend_i32_u(n)
	h5 = m.G1
	Fn217(m, h5+3518, n+16, bu+523668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	az = m.Env.PyObject_Size(m, G)
	a = m.M
	if -1 < az {
		goto a2
	}
	aA = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if aA == 0 {
		goto a6
	}
	hX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[2])))
	if hZ == 2 {
		goto a8
	}
	Fn187(m, b+751)
	a = m.M
a8:
	h0 = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[3])))
	if hY == h1 {
		goto aO
	}
	aB = b + 560
	dJ = 0
	h2 = m.G0
	dK = 48
	g = h2 - dK
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aA
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(dJ)
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(dJ)
	h3 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+47)) = uint8(h3)
	Fn3039(m, g+36, g+47)
	a = m.M
	mm = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(aB)+24)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(aB))) = mp
	m.G0 = g + dK
	goto r
aV:
	hU = m.G1
	Fn446(m, b+664, hU+604716, b+632)
	a = m.M
	hV = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if hV != 0 {
		goto a7
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b)+668))
	dH = hW
	goto aW
a4:
	al = 0
	h8 = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[14])))
	if !(al < h9) {
		Fn224(m, af)
		a = m.M
		r = al
		s = l
		o = H
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dN {
		r = al
		s = l
		o = H
		goto b
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dO
	if dO != 0 {
		r = al
		s = l
		o = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	r = al
	s = l
	o = H
	goto b
a3:
	dP = m.Env.Malloc(m, bw)
	a = m.M
	if dP == 0 {
		goto aM
	}
	r = az
	s = l
	o = dP
	goto b
aY:
	aH = b + 672
	aI = b + 512
	dS = 0
	bx = dS
	aJ = 1
	by = s
	dT = o
	aK = dS
	aL = c
	aM = c
	aN = c
	aO = c
	dU = c
	g4 = ae
	bp = ae
	bz = c
	dV = c
	dW = c
	dX = c
	dY = c
	bq = ae
	aP = c
a9:
	Fn297(m, b+504, v)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+504))
	if dZ == 2 {
		goto ba
	}
	if dZ&1 == 0 {
		goto bb
	}
	mC = *(*int64)(unsafe.Add(a, uint32(aI)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = mC
	mD = *(*int64)(unsafe.Add(a, uint32(aI)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(aI)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(aI)))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = mF
i:
	e5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e5 {
		goto e
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = e6
	if e6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto e
aZ:
	Fn189(m, b+600)
	a = m.M
	goto a1
bc:
	hl = 32
	i4 = bY & 255
	hm = base.I64_extend_i32_u(bG)<<(uint(hl)%64) | base.I64_extend_i32_u(an)
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+492))
	if aJ+-1 != i5 {
		cc = dT
		goto s
	}
	aW = b + 492
	i6 = m.G0
	U = i6 - 16
	m.G0 = U
	ca = 4
	e7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	i7 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	e8 = e7 << 1
	if uint32(ca) < uint32(e8) {
		goto bd
	}
	cb = ca
be:
	Fn259(m, U+ca, e7, i7, cb, 4, 40)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if i8 != 1 {
		goto bf
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ja = *(*int32)(unsafe.Add(a, uint32(U)+12))
	Fn257(m, i9, ja)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	i = *(*int32)(unsafe.Add(a, uint32(b)+508))
	ij = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(ij)+87)))
	if ik&32 != 0 {
		goto bg
	}
	il = m.G14
	d2 = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < d2 {
		goto bh
	}
	im = m.G14
	*(*int32)(unsafe.Add(a, uint32(im))) = d2 + 1
bh:
	d3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d3 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = d3 + 1
bi:
	aQ = m.Env.Malloc(m, int32(8))
	a = m.M
	if aQ == 0 {
		goto aK
	}
	in = m.G14
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = in
	*(*int32)(unsafe.Add(a, uint32(aQ))) = i
	io = m.G1
	aR = 0
	b0 = aR
	b1 = by
	b2 = aR
	dz = 0
	b3 = aQ
	b4 = io + 526372
	b5 = aR
	b6 = 1
	b7 = aR
	b8 = bz
	b9 = dV
t:
	*(*uint16)(unsafe.Add(a, uint32(b)+486)) = uint16(b9)
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = b6
	i3 = b2<<8 | b5&255
	*(*uint16)(unsafe.Add(a, uint32(b)+484)) = uint16(i3)
	hk = 32
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = dz<<(uint(hk)%64) | base.I64_extend_i32_u(b7)
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = base.I64_extend_i32_u(b8)<<(uint(hk)%64) | (base.I64_extend_i32_u(b1)&16777215<<8 | base.I64_extend_i32_u(b0)&255)
	e3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e3 {
		goto i
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e4
	if e4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto i
ba:
	d0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < d0 {
		goto u
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d1
	if d1 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	ii = *(*int32)(unsafe.Add(a, uint32(b)+500))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = ii
	g5 = *(*int64)(unsafe.Add(a, uint32(b)+492))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = g5
	mG = *(*int64)(unsafe.Add(a, uint32(b)+456))
	cg = base.I32_wrap_i64(g5)
	fh = by
	dA = mG
	fi = dU
	hn = g4
	fj = bz
	fk = dW
	fl = dX
	fm = dY
	goto q
bg:
	bA = m.G1
	mH = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+636)) = mH
	ip = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = b + 751
	if ip != 2 {
		goto bj
	}
	d4 = bA + 509376
bk:
	is = *(*int32)(unsafe.Add(a, uint32(d4)))
	Fn2616(m, b+664, i, is)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if it != 1 {
		goto bl
	}
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+700)))
	d6 = 8
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+680))
	g7 = 32
	g8 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	d7 = base.I32_wrap_i64(g8)
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+702)))
	iv = *(*int32)(unsafe.Add(a, uint32(b)+696))
	iw = *(*int32)(unsafe.Add(a, uint32(b)+692))
	ix = *(*int32)(unsafe.Add(a, uint32(b)+688))
	b0 = d7
	b1 = int32(uint32(d7) >> (uint(d6) % 32))
	b2 = int32(uint32(d5) >> (uint(d6) % 32))
	dz = int64(uint64(g6) >> (uint(g7) % 64))
	b3 = iw
	b4 = iv
	b5 = d5
	b6 = ix
	b7 = base.I32_wrap_i64(g6)
	b8 = base.I32_wrap_i64(int64(uint64(g8) >> (uint(g7) % 64)))
	b9 = iu
	goto t
bj:
	iq = m.G1
	ir = Fn272(m, iq+509372, b+632)
	a = m.M
	d4 = ir
	goto bk
bl:
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(b)+676))
	am = *(*int32)(unsafe.Add(a, uint32(b)+672))
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+668))
	mI = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+636)) = mI
	iy = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = b + 751
	if iy != 2 {
		goto bm
	}
	d9 = bB + 509424
bn:
	if d8 == -2 {
		goto bo
	}
	ag = d8
bp:
	iB = *(*int32)(unsafe.Add(a, uint32(d9)))
	Fn2616(m, b+664, i, iB)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if iC != 1 {
		goto bq
	}
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+700)))
	ea = 8
	eb = int32(uint32(bD) >> (uint(ea) % 32))
	g9 = *(*int64)(unsafe.Add(a, uint32(b)+672))
	bE = base.I32_wrap_i64(g9)
	ec = int32(uint32(bE) >> (uint(ea) % 32))
	ha = 32
	ed = base.I32_wrap_i64(int64(uint64(g9) >> (uint(ha) % 64)))
	hb = *(*int64)(unsafe.Add(a, uint32(b)+680))
	ee = base.I32_wrap_i64(int64(uint64(hb) >> (uint(ha) % 64)))
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(b)+702)))
	eg = *(*int32)(unsafe.Add(a, uint32(b)+696))
	eh = *(*int32)(unsafe.Add(a, uint32(b)+692))
	ei = *(*int32)(unsafe.Add(a, uint32(b)+688))
	ej = base.I32_wrap_i64(hb)
	if 4294967293 < uint32(ag+-1) {
		I = bE
		J = ec
		K = eb
		L = eh
		N = eg
		O = bD
		P = ei
		Q = ej
		R = ed
		S = ef
		T = ee
		goto c
	}
	m.Env.Free(m, am)
	a = m.M
	I = bE
	J = ec
	K = eb
	L = eh
	N = eg
	O = bD
	P = ei
	Q = ej
	R = ed
	S = ef
	T = ee
c:
	b0 = I
	b1 = J
	b2 = K
	dz = base.I64_extend_i32_u(T)
	b3 = L
	b4 = N
	b5 = O
	b6 = P
	b7 = Q
	b8 = R
	b9 = S
	goto t
bm:
	iz = m.G1
	iA = Fn272(m, iz+509420, b+632)
	a = m.M
	d9 = iA
	goto bn
bo:
	ag = -1
	goto bp
bq:
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+676))
	an = *(*int32)(unsafe.Add(a, uint32(b)+672))
	ek = *(*int32)(unsafe.Add(a, uint32(b)+668))
	mJ = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+636)) = mJ
	iD = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = b + 751
	if iD != 2 {
		goto br
	}
	el = bF + 509392
bs:
	if ek == -2 {
		goto bt
	}
	ah = ek
bu:
	iG = *(*int32)(unsafe.Add(a, uint32(el)))
	Fn2616(m, b+664, i, iG)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if iH != 1 {
		goto bv
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(b)+700)))
	hc = *(*int64)(unsafe.Add(a, uint32(b)+672))
	bI = base.I32_wrap_i64(hc)
	hd = 32
	he = *(*int64)(unsafe.Add(a, uint32(b)+680))
	em = int32(*(*uint16)(unsafe.Add(a, uint32(b)+702)))
	en = *(*int32)(unsafe.Add(a, uint32(b)+696))
	eo = *(*int32)(unsafe.Add(a, uint32(b)+692))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+688))
	if 4294967293 < uint32(ah+-1) {
		goto bw
	}
	m.Env.Free(m, an)
	a = m.M
bw:
	eq = 8
	er = int32(uint32(bH) >> (uint(eq) % 32))
	es = int32(uint32(bI) >> (uint(eq) % 32))
	et = base.I32_wrap_i64(int64(uint64(hc) >> (uint(hd) % 64)))
	eu = base.I32_wrap_i64(int64(uint64(he) >> (uint(hd) % 64)))
	ev = base.I32_wrap_i64(he)
	if 4294967293 < uint32(ag+-1) {
		I = bI
		J = es
		K = er
		L = eo
		N = en
		O = bH
		P = ep
		Q = ev
		R = et
		S = em
		T = eu
		goto c
	}
	m.Env.Free(m, am)
	a = m.M
	I = bI
	J = es
	K = er
	L = eo
	N = en
	O = bH
	P = ep
	Q = ev
	R = et
	S = em
	T = eu
	goto c
br:
	iE = m.G1
	iF = Fn272(m, iE+509388, b+632)
	a = m.M
	el = iF
	goto bs
bt:
	ah = -1
	goto bu
bv:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(b)+672))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+676))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+668))
	mK = *(*int64)(unsafe.Add(a, uint32(bJ)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+668)) = mK
	ey = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = b + 751
	if ey != 2 {
		goto bx
	}
	aS = bJ + 509408
by:
	if ex == -2 {
		goto bz
	}
	ao = ex
bA:
	iK = *(*int32)(unsafe.Add(a, uint32(aS)))
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = ez
	eA = m.Env.PyDict_GetItemRef(m, i, iK, b+544)
	a = m.M
	if eA < ez {
		goto bB
	}
	if eA == 0 {
		goto bC
	}
	eB = 0
	iL = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(b)+544))
	if iL != ap {
		goto bD
	}
	eG = aK
	eH = aL
	eI = aM
	eJ = aN
	eK = aO
	hf = bp
	eL = 0
	eM = eB
	hg = bq
	eN = aP
bE:
	bL = eG
	bM = eH
	bN = eI
	bO = eJ
	bP = eK
	dv = hf
	eO = aS
	eP = eL
	eQ = eM
	dw = hg
	bQ = eN
bF:
	eR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eR {
		goto v
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eS
	if eS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
v:
	if eQ == 0 {
		eX = bL
		eY = bM
		eZ = bN
		e0 = bO
		e1 = bP
		hi = dv
		aV = eO
		bY = eP
		hj = dw
		e2 = bQ
		goto w
	}
	bR = bL
	bS = bM
	bT = bN
	bU = bO
	bV = bP
	dx = dv
	dy = dw
	bW = bQ
bG:
	bX = base.I32_wrap_i64(dx)
	if 4294967293 < uint32(ao+-1) {
		goto bH
	}
	m.Env.Free(m, bK)
	a = m.M
bH:
	hh = 32
	eT = int32(uint32(bX) >> 8)
	if 4294967293 < uint32(ah+-1) {
		goto bI
	}
	m.Env.Free(m, an)
	a = m.M
bI:
	eU = base.I32_wrap_i64(int64(uint64(dy) >> (uint(hh) % 64)))
	eV = base.I32_wrap_i64(int64(uint64(dx) >> (uint(hh) % 64)))
	eW = base.I32_wrap_i64(dy)
	if uint32(ag+-1) <= 4294967293 {
		goto bJ
	}
	I = bX
	J = eT
	K = bR
	L = bS
	N = bT
	O = bU
	P = bV
	Q = eW
	R = eV
	S = bW
	T = eU
	goto c
bx:
	iI = m.G1
	iJ = Fn272(m, iI+509404, b+664)
	a = m.M
	aS = iJ
	goto by
bz:
	ao = -1
	goto bA
w:
	bZ = int32(uint32(bC) >> 8)
	if ag != -2 {
		goto bc
	}
	I = bC
	J = bZ
	K = 0
	L = bK
	N = ew
	O = bY
	P = ao
	Q = an
	R = ah
	S = aV
	T = bG
	goto c
bC:
	eX = aK
	eY = aL
	eZ = aM
	e0 = aN
	e1 = aO
	hi = bp
	aV = aS
	bY = 0
	hj = bq
	e2 = aP
	goto w
bD:
	Fn814(m, b+664, ap)
	a = m.M
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+664)))
	if iX != 0 {
		goto bK
	}
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+666)))
	bL = aK
	bM = aL
	bN = aM
	bO = aN
	bP = aO
	dv = bp
	eO = iY
	eP = 1
	eQ = eB
	dw = bq
	bQ = aP
	goto bF
bB:
	aT = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if aT == 0 {
		goto bL
	}
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[2])))
	if iO == 2 {
		goto bM
	}
	Fn187(m, b+751)
	a = m.M
bM:
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[3])))
	if iN == iQ {
		goto aJ
	}
	aU = b + 672
	eC = 0
	iR = m.G0
	eD = 48
	j = iR - eD
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = aT
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(eC)
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(eC)
	iS = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+47)) = uint8(iS)
	Fn3039(m, j+36, j+47)
	a = m.M
	mL = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(aU)+24)) = mL
	mM = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = mM
	mN = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = mN
	mO = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(aU))) = mO
	m.G0 = j + eD
	mP = *(*int64)(unsafe.Add(a, uint32(aH)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = mP
	mQ = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+648)) = mQ
	mR = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+640)) = mR
	mS = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = mS
bN:
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+660)))
	mT = *(*int64)(unsafe.Add(a, uint32(b)+632))
	mU = *(*int64)(unsafe.Add(a, uint32(b)+640))
	iT = *(*int32)(unsafe.Add(a, uint32(b)+648))
	iU = *(*int32)(unsafe.Add(a, uint32(b)+652))
	iV = *(*int32)(unsafe.Add(a, uint32(b)+656))
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(b)+662)))
	bR = int32(uint32(eE) >> 8)
	bS = iU
	bT = iV
	bU = eE
	bV = iT
	dx = mT
	dy = mU
	bW = iW
	goto bG
bL:
	Fn189(m, b+632)
	a = m.M
	goto bN
bK:
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+700)))
	iZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+702)))
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+696))
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+692))
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+688))
	mV = *(*int64)(unsafe.Add(a, uint32(b)+680))
	mW = *(*int64)(unsafe.Add(a, uint32(b)+672))
	eG = int32(uint32(eF) >> 8)
	eH = i1
	eI = i0
	eJ = eF
	eK = i2
	hf = mW
	eL = ey
	eM = 1
	hg = mV
	eN = iZ
	goto bE
bJ:
	m.Env.Free(m, am)
	a = m.M
	I = bX
	J = eT
	K = bR
	L = bS
	N = bT
	O = bU
	P = bV
	Q = eW
	R = eV
	S = bW
	T = eU
	goto c
s:
	t = cc + bx
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	*(*uint16)(unsafe.Add(a, uint32(t+38))) = uint16(aV)
	*(*uint16)(unsafe.Add(a, uint32(t+36))) = uint16(i4)
	*(*int32)(unsafe.Add(a, uint32(t+32))) = ew
	*(*int32)(unsafe.Add(a, uint32(t+28))) = bK
	*(*int32)(unsafe.Add(a, uint32(t+24))) = ao
	*(*int64)(unsafe.Add(a, uint32(t+16))) = hm
	*(*int64)(unsafe.Add(a, uint32(t+8))) = base.I64_extend_i32_u(ah)<<(uint(hl)%64) | (base.I64_extend_i32_u(bZ)<<8 | base.I64_extend_i32_u(bC)&255)
	*(*int32)(unsafe.Add(a, uint32(t+4))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = aJ
	e9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e9 {
		goto x
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fa
	if fa != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	bx = bx + 40
	aJ = aJ + 1
	by = bZ
	dT = cc
	aK = eX
	aL = eY
	aM = eZ
	aN = e0
	aO = e1
	dU = an
	g4 = hm
	bp = hi
	bz = ah
	dV = aV
	dW = am
	dX = bG
	dY = ao
	bq = hj
	aP = e2
	goto a9
bO:
	jc = *(*int32)(unsafe.Add(a, uint32(b)+496))
	cc = jc
	goto s
bd:
	cb = e8
	goto be
bf:
	jb = *(*int32)(unsafe.Add(a, uint32(U)+8))
	*(*int32)(unsafe.Add(a, uint32(aW))) = cb
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = jb
	m.G0 = U + 16
	goto bO
aQ:
	fe = m.G1
	Fn217(m, fe+205296, 125, fe+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fw
	jt = *(*int32)(unsafe.Add(a, uint32(b)+176))
	y = jt
	ck = fw
	goto ae
bP:
	jq = *(*int32)(unsafe.Add(a, uint32(b)+672))
	jr = *(*int32)(unsafe.Add(a, uint32(b)+700))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jr
	m2 = *(*int64)(unsafe.Add(a, uint32(b)+692))
	*(*int64)(unsafe.Add(a, uint32(b)+524)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(b)+684))
	*(*int64)(unsafe.Add(a, uint32(b)+516)) = m3
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+676))
	*(*int64)(unsafe.Add(a, uint32(b)+508)) = m4
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = jq
	js = m.G1
	Fn265(m, b+176, js+53180, 4, b+504)
	a = m.M
	ft = *(*int32)(unsafe.Add(a, uint32(b)+200))
	fu = *(*int32)(unsafe.Add(a, uint32(b)+196))
	fv = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if x != 0 {
		d = fv
		e = fu
		f = ft
		goto a
	}
	Fn2618(m, b+48)
	a = m.M
	d = fv
	e = fu
	f = ft
	goto a
ac:
	Fn311(m, b+664, ch)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if jn != 0 {
		goto bP
	}
	jo = *(*int32)(unsafe.Add(a, uint32(b)+672))
	jp = *(*int32)(unsafe.Add(a, uint32(b)+668))
	ci = jo
	cj = jp
	goto ad
af:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fA
	jB = *(*int32)(unsafe.Add(a, uint32(b)+216))
	cp = fA
	z = jB
	goto ai
bQ:
	jy = *(*int32)(unsafe.Add(a, uint32(b)+672))
	jz = *(*int32)(unsafe.Add(a, uint32(b)+700))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jz
	m5 = *(*int64)(unsafe.Add(a, uint32(b)+692))
	*(*int64)(unsafe.Add(a, uint32(b)+524)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(b)+684))
	*(*int64)(unsafe.Add(a, uint32(b)+516)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(b)+676))
	*(*int64)(unsafe.Add(a, uint32(b)+508)) = m7
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = jy
	jA = m.G1
	Fn265(m, b+216, jA+53184, 5, b+504)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(b)+240))
	fy = *(*int32)(unsafe.Add(a, uint32(b)+236))
	fz = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if x != 0 {
		d = fz
		e = fy
		f = fx
		goto a
	}
	Fn2618(m, b+48)
	a = m.M
	d = fz
	e = fy
	f = fx
	goto a
ag:
	Fn311(m, b+664, cm)
	a = m.M
	jv = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if jv != 0 {
		goto bQ
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b)+672))
	jx = *(*int32)(unsafe.Add(a, uint32(b)+668))
	cn = jx
	co = jw
	goto ah
aj:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fE
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	cu = fE
	A = jJ
	goto am
bR:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+672))
	jH = *(*int32)(unsafe.Add(a, uint32(b)+700))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jH
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+692))
	*(*int64)(unsafe.Add(a, uint32(b)+524)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+684))
	*(*int64)(unsafe.Add(a, uint32(b)+516)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+676))
	*(*int64)(unsafe.Add(a, uint32(b)+508)) = na
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = jG
	jI = m.G1
	Fn265(m, b+256, jI+53189, 8, b+504)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(b)+280))
	fC = *(*int32)(unsafe.Add(a, uint32(b)+276))
	fD = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if x != 0 {
		d = fD
		e = fC
		f = fB
		goto a
	}
	Fn2618(m, b+48)
	a = m.M
	d = fD
	e = fC
	f = fB
	goto a
ak:
	Fn311(m, b+664, cr)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if jD != 0 {
		goto bR
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b)+672))
	jF = *(*int32)(unsafe.Add(a, uint32(b)+668))
	cs = jF
	ct = jE
	goto al
an:
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = fI
	jR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aY = fI
	u = jR
	goto aq
bS:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+672))
	jP = *(*int32)(unsafe.Add(a, uint32(b)+700))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jP
	nb = *(*int64)(unsafe.Add(a, uint32(b)+692))
	*(*int64)(unsafe.Add(a, uint32(b)+524)) = nb
	nc = *(*int64)(unsafe.Add(a, uint32(b)+684))
	*(*int64)(unsafe.Add(a, uint32(b)+516)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+676))
	*(*int64)(unsafe.Add(a, uint32(b)+508)) = nd
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = jO
	jQ = m.G1
	Fn265(m, b+296, jQ+53156, 4, b+504)
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(b)+320))
	fG = *(*int32)(unsafe.Add(a, uint32(b)+316))
	fH = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if x != 0 {
		d = fH
		e = fG
		f = fF
		goto a
	}
	Fn2618(m, b+48)
	a = m.M
	d = fH
	e = fG
	f = fF
	goto a
ao:
	Fn311(m, b+664, cw)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if jL != 0 {
		goto bS
	}
	jM = *(*int32)(unsafe.Add(a, uint32(b)+672))
	jN = *(*int32)(unsafe.Add(a, uint32(b)+668))
	cx = jN
	cy = jM
	goto ap
ar:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fM
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+336))
	aZ = fM
	B = jZ
	goto au
bT:
	jW = *(*int32)(unsafe.Add(a, uint32(b)+672))
	jX = *(*int32)(unsafe.Add(a, uint32(b)+700))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = jX
	ne = *(*int64)(unsafe.Add(a, uint32(b)+692))
	*(*int64)(unsafe.Add(a, uint32(b)+524)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+684))
	*(*int64)(unsafe.Add(a, uint32(b)+516)) = nf
	ng = *(*int64)(unsafe.Add(a, uint32(b)+676))
	*(*int64)(unsafe.Add(a, uint32(b)+508)) = ng
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = jW
	jY = m.G1
	Fn265(m, b+336, jY+53160, 8, b+504)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+360))
	fK = *(*int32)(unsafe.Add(a, uint32(b)+356))
	fL = *(*int32)(unsafe.Add(a, uint32(b)+352))
	if x != 0 {
		d = fL
		e = fK
		f = fJ
		goto a
	}
	Fn2618(m, b+48)
	a = m.M
	d = fL
	e = fK
	f = fJ
	goto a
as:
	Fn311(m, b+664, cA)
	a = m.M
	jT = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if jT != 0 {
		goto bT
	}
	jU = *(*int32)(unsafe.Add(a, uint32(b)+672))
	jV = *(*int32)(unsafe.Add(a, uint32(b)+668))
	cB = jV
	cC = jU
	goto at
av:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fQ
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	V = fQ
	C = j7
	goto ay
bU:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+672))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+700))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = j5
	nh = *(*int64)(unsafe.Add(a, uint32(b)+692))
	*(*int64)(unsafe.Add(a, uint32(b)+524)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+684))
	*(*int64)(unsafe.Add(a, uint32(b)+516)) = ni
	nj = *(*int64)(unsafe.Add(a, uint32(b)+676))
	*(*int64)(unsafe.Add(a, uint32(b)+508)) = nj
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = j4
	j6 = m.G1
	Fn265(m, b+376, j6+53168, 8, b+504)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(b)+400))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+396))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if x != 0 {
		d = fP
		e = fO
		f = fN
		goto a
	}
	Fn2618(m, b+48)
	a = m.M
	d = fP
	e = fO
	f = fN
	goto a
aw:
	Fn311(m, b+664, cE)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+664))
	if j1 != 0 {
		goto bU
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+672))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+668))
	cF = j3
	cG = j2
	goto ax
az:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = fU
	kd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+412)))
	cK = fU
	fV = kd
	goto aC
bV:
	hq = *(*int64)(unsafe.Add(a, uint32(b)+696))
	*(*int64)(unsafe.Add(a, uint32(b)+530)) = hq
	hr = *(*int64)(unsafe.Add(a, uint32(b)+688))
	*(*int64)(unsafe.Add(a, uint32(b)+522)) = hr
	hs = *(*int64)(unsafe.Add(a, uint32(b)+680))
	*(*int64)(unsafe.Add(a, uint32(b)+514)) = hs
	ht = *(*int64)(unsafe.Add(a, uint32(b)+672))
	*(*int64)(unsafe.Add(a, uint32(b)+506)) = ht
	*(*int64)(unsafe.Add(a, uint32(b)+688)) = hq
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = hr
	*(*int64)(unsafe.Add(a, uint32(b)+672)) = hs
	*(*int64)(unsafe.Add(a, uint32(b)+664)) = ht
	kc = m.G1
	Fn265(m, b+416, kc+53176, 4, b+664)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(b)+440))
	fS = *(*int32)(unsafe.Add(a, uint32(b)+436))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if x != 0 {
		d = fT
		e = fS
		f = fR
		goto a
	}
	Fn2618(m, b+48)
	a = m.M
	d = fT
	e = fS
	f = fR
	goto a
aA:
	Fn814(m, b+664, a0)
	a = m.M
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+664)))
	if j9 != 0 {
		goto bV
	}
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(b)+666)))
	cI = 1
	cJ = ka
	goto aB
f:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if ck == 0 {
		bd = c1
		goto y
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if c1 != c2 {
		goto z
	}
	ba = b + 448
	bb = 1
	kW = m.G0
	Y = kW - 16
	m.G0 = Y
	c3 = bb + c1
	if uint32(bb) <= uint32(c3) {
		goto bW
	}
	ga = 0
	Fn257(m, ga, ga)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if aq == 0 {
		a9 = a8
		goto f
	}
	m.Env.Free(m, ai)
	a = m.M
	a9 = a8
	goto f
o:
	kP = base.I32_div_u_s(cN-a7, int32(40))
	if cN == a7 {
		a8 = c0
		goto j
	}
	f8 = kP
	E = a7
bX:
	kQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if kQ < 1 {
		goto bY
	}
	kR = *(*int32)(unsafe.Add(a, uint32(E+4)))
	m.Env.Free(m, kR)
	a = m.M
bY:
	kS = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if kS < 1 {
		goto bZ
	}
	kT = *(*int32)(unsafe.Add(a, uint32(E+16)))
	m.Env.Free(m, kT)
	a = m.M
bZ:
	kU = *(*int32)(unsafe.Add(a, uint32(E+24)))
	if kU < 1 {
		goto b0
	}
	kV = *(*int32)(unsafe.Add(a, uint32(E+28)))
	m.Env.Free(m, kV)
	a = m.M
b0:
	f9 = f8 + -1
	if f9 != 0 {
		f8 = f9
		E = E + 40
		goto bX
	}
	a8 = c0
	goto j
b1:
	cZ = m.G1
	kN = m.G0
	q = kN - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(q))) = cZ + 49723
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = cZ + 495332
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 751
	f6 = m.G2
	hB = 32
	f7 = 8
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(f6+28)<<(uint(hB)%64) | base.I64_extend_i32_u(q+f7)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(f6+f7)<<(uint(hB)%64) | base.I64_extend_i32_u(q)
	kO = m.G1
	Fn217(m, kO+3518, q+16, cZ+495492)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	Fn194(m, 1, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	Fn194(m, 1, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	Fn194(m, 1, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	if aY == 0 {
		goto b7
	}
	if aZ != 0 {
		goto b8
	}
	dB = ho
	cW = -1
b9:
	if V != 0 {
		goto ca
	}
	dC = hp
	cY = -1
cb:
	if u != 0 {
		goto cc
	}
	a6 = 1
A:
	*(*uint16)(unsafe.Add(a, uint32(b)+702)) = uint16(fV)
	*(*uint16)(unsafe.Add(a, uint32(b)+700)) = uint16(cK)
	*(*int32)(unsafe.Add(a, uint32(b)+696)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+692)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+688)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+676)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = cW
	*(*int64)(unsafe.Add(a, uint32(b)+680)) = dC
	*(*int64)(unsafe.Add(a, uint32(b)+668)) = dB
	kM = Fn2587(m, b+664, b+448)
	a = m.M
	if kM != 0 {
		goto b1
	}
	if 4294967293 < uint32(cW+-1) {
		goto cd
	}
	m.Env.Free(m, base.I32_wrap_i64(dB))
	a = m.M
cd:
	if 4294967293 < uint32(cY+-1) {
		goto ce
	}
	m.Env.Free(m, base.I32_wrap_i64(dC))
	a = m.M
ce:
	if 4294967293 < uint32(u+-1) {
		a9 = V
		goto f
	}
	m.Env.Free(m, a6)
	a = m.M
	a9 = V
	goto f
aH:
	if cO == 0 {
		goto B
	}
	kx = *(*int32)(unsafe.Add(a, uint32(b)+448))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if kx != a2 {
		goto C
	}
	a3 = b + 448
	a4 = 1
	ky = m.G0
	X = ky - 16
	m.G0 = X
	cQ = a4 + a2
	if uint32(a4) <= uint32(cQ) {
		goto cf
	}
	f2 = 0
	Fn257(m, f2, f2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	as = m.Env.Malloc(m, int32(8))
	a = m.M
	if as == 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 66
	km = m.G1
	*(*int32)(unsafe.Add(a, uint32(as))) = km + 50816
	if 4294967293 < uint32(a1+-1) {
		goto cg
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b)+668))
	m.Env.Free(m, kn)
	a = m.M
cg:
	if cN == D+40 {
		goto ch
	}
	ko = base.I32_div_u_s(cM-aj+-40, int32(40))
	fZ = ko
	W = D
ci:
	f0 = W + 40
	kp = *(*int32)(unsafe.Add(a, uint32(f0)))
	if kp < 1 {
		goto cj
	}
	kq = *(*int32)(unsafe.Add(a, uint32(W+44)))
	m.Env.Free(m, kq)
	a = m.M
cj:
	kr = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if kr < 1 {
		goto ck
	}
	ks = *(*int32)(unsafe.Add(a, uint32(W+56)))
	m.Env.Free(m, ks)
	a = m.M
ck:
	kt = *(*int32)(unsafe.Add(a, uint32(W+64)))
	if kt < 1 {
		goto cl
	}
	ku = *(*int32)(unsafe.Add(a, uint32(W+68)))
	m.Env.Free(m, ku)
	a = m.M
cl:
	f1 = fZ + -1
	if f1 != 0 {
		fZ = f1
		W = f0
		goto ci
	}
ch:
	if aq == 0 {
		goto cm
	}
	m.Env.Free(m, ai)
	a = m.M
cm:
	kv = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if kv == 0 {
		ay = as
		goto d
	}
	kw = *(*int32)(unsafe.Add(a, uint32(b)+452))
	m.Env.Free(m, kw)
	a = m.M
	ay = as
	goto d
aF:
	c0 = aj
	a7 = ai + aj + 40
	goto o
B:
	if 4294967293 < uint32(a1+-1) {
		goto cn
	}
	kG = *(*int32)(unsafe.Add(a, uint32(b)+668))
	m.Env.Free(m, kG)
	a = m.M
cn:
	kH = *(*int32)(unsafe.Add(a, uint32(b)+676))
	if kH < 1 {
		goto co
	}
	kI = *(*int32)(unsafe.Add(a, uint32(b)+680))
	m.Env.Free(m, kI)
	a = m.M
co:
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+688))
	if kJ < 1 {
		goto cp
	}
	kK = *(*int32)(unsafe.Add(a, uint32(b)+692))
	m.Env.Free(m, kK)
	a = m.M
cp:
	cT = aj + 40
	if cM != cT {
		aj = cT
		cO = cO + -1
		goto aE
	}
	a8 = cT
	goto j
C:
	kE = *(*int32)(unsafe.Add(a, uint32(b)+452))
	kF = 44
	*(*uint8)(unsafe.Add(a, uint32(kE+a2))) = uint8(kF)
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = a2 + 1
	goto B
cf:
	f3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	kz = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	f4 = 8
	f5 = f3 << 1
	if uint32(cQ) < uint32(f5) {
		goto cq
	}
	cR = cQ
cr:
	if uint32(cR) < uint32(f4) {
		goto cs
	}
	cS = cR
ct:
	Fn259(m, X+4, f3, kz, cS, a4, a4)
	a = m.M
	kA = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if kA != 1 {
		goto cu
	}
	kB = *(*int32)(unsafe.Add(a, uint32(X)+8))
	kC = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Fn257(m, kB, kC)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	cR = f5
	goto cr
cs:
	cS = f4
	goto ct
cu:
	kD = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(a3))) = cS
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = kD
	m.G0 = X + 16
	goto C
b8:
	if B != 0 {
		goto cv
	}
	hz = 1
cw:
	dB = hz | base.I64_extend_i32_u(B)<<32
	cW = B
	goto b9
b7:
	cU = m.Env.Malloc(m, int32(8))
	a = m.M
	if cU == 0 {
		goto b5
	}
	kL = m.G1
	*(*int32)(unsafe.Add(a, uint32(cU))) = kL + 50882
	ax = cU
	gW = 43
	goto m
cv:
	cV = m.Env.Malloc(m, B)
	a = m.M
	if cV == 0 {
		goto b4
	}
	if B == 0 {
		goto cx
	}
	base.MemoryCopy(m, cV, aZ, B)
cx:
	hz = base.I64_extend_i32_u(cV)
	goto cw
ca:
	if C != 0 {
		goto cy
	}
	hA = 1
cz:
	dC = hA | base.I64_extend_i32_u(C)<<32
	cY = C
	goto cb
cy:
	cX = m.Env.Malloc(m, C)
	a = m.M
	if cX == 0 {
		goto b3
	}
	if C == 0 {
		goto cA
	}
	base.MemoryCopy(m, cX, V, C)
cA:
	hA = base.I64_extend_i32_u(cX)
	goto cz
cc:
	a5 = m.Env.Malloc(m, u)
	a = m.M
	if a5 == 0 {
		goto b2
	}
	if u == 0 {
		a6 = a5
		goto A
	}
	base.MemoryCopy(m, a5, aY, u)
	a6 = a5
	goto A
y:
	if cp == 0 {
		bh = bd
		goto D
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if bd != da {
		goto E
	}
	be = b + 448
	bf = 1
	ld = m.G0
	aa = ld - 16
	m.G0 = aa
	db = bf + bd
	if uint32(bf) <= uint32(db) {
		goto cB
	}
	gm = 0
	Fn257(m, gm, gm)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+452))
	k3 = 47
	*(*uint8)(unsafe.Add(a, uint32(k2+c2))) = uint8(k3)
	at = c2 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = at
	ge = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if uint32(y) <= uint32(ge-at) {
		goto cC
	}
	bc = b + 448
	gf = 1
	k4 = m.G0
	Z = k4 - 16
	m.G0 = Z
	c6 = y + at
	if uint32(y) <= uint32(c6) {
		goto cD
	}
	gg = 0
	Fn257(m, gg, gg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	goto z
bW:
	gb = *(*int32)(unsafe.Add(a, uint32(ba)))
	kX = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	gc = 8
	gd = gb << 1
	if uint32(c3) < uint32(gd) {
		goto cF
	}
	c4 = c3
cG:
	if uint32(c4) < uint32(gc) {
		goto cH
	}
	c5 = c4
cI:
	Fn259(m, Y+4, gb, kX, c5, bb, bb)
	a = m.M
	kY = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if kY != 1 {
		goto cJ
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	k0 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Fn257(m, kZ, k0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	c4 = gd
	goto cG
cH:
	c5 = gc
	goto cI
cJ:
	k1 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(ba))) = c5
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = k1
	m.G0 = Y + 16
	goto cE
F:
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = gk + y
	bd = gl
	goto y
G:
	if y == 0 {
		goto cK
	}
	lb = *(*int32)(unsafe.Add(a, uint32(b)+452))
	base.MemoryCopy(m, lb+c9, ck, y)
cK:
	lc = *(*int32)(unsafe.Add(a, uint32(b)+448))
	gk = c9
	gl = lc
	goto F
cC:
	if y == 0 {
		gk = at
		gl = ge
		goto F
	}
	c9 = at
	goto G
cL:
	la = *(*int32)(unsafe.Add(a, uint32(b)+456))
	c9 = la
	goto G
cD:
	gh = *(*int32)(unsafe.Add(a, uint32(bc)))
	k5 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	gi = 8
	gj = gh << 1
	if uint32(c6) < uint32(gj) {
		goto cM
	}
	c7 = c6
cN:
	if uint32(c7) < uint32(gi) {
		goto cO
	}
	c8 = c7
cP:
	Fn259(m, Z+4, gh, k5, c8, gf, gf)
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if k6 != 1 {
		goto cQ
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	k8 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	Fn257(m, k7, k8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	c7 = gj
	goto cN
cO:
	c8 = gi
	goto cP
cQ:
	k9 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(bc))) = c8
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = k9
	m.G0 = Z + 16
	goto cL
D:
	if cu != 0 {
		goto cR
	}
	lu = *(*int32)(unsafe.Add(a, uint32(b)+456))
	gM = lu
	dq = bh
cS:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+452))
	aw = m.Env.PyUnicode_FromStringAndSize(m, dr, gM)
	a = m.M
	if aw == 0 {
		goto cT
	}
	if dq == 0 {
		goto cU
	}
	m.Env.Free(m, dr)
	a = m.M
cU:
	ds = m.Env.PyObject_CallOneArg(m, l0, aw)
	a = m.M
	if ds != 0 {
		gP = a9
		gQ = dr
		gR = dq
		goto H
	}
	bl = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bl == 0 {
		goto cV
	}
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[2])))
	if lO == 2 {
		goto cW
	}
	Fn187(m, b+751)
	a = m.M
cW:
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[3])))
	if lN != lQ {
		goto cX
	}
	Fn193(m, bl)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	lj = *(*int32)(unsafe.Add(a, uint32(b)+452))
	lk = 63
	*(*uint8)(unsafe.Add(a, uint32(lj+da))) = uint8(lk)
	au = da + 1
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = au
	gr = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if uint32(z) <= uint32(gr-au) {
		goto cY
	}
	bg = b + 448
	gs = 1
	ll = m.G0
	ab = ll - 16
	m.G0 = ab
	de = z + au
	if uint32(z) <= uint32(de) {
		goto cZ
	}
	gt = 0
	Fn257(m, gt, gt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	goto E
cB:
	gn = *(*int32)(unsafe.Add(a, uint32(be)))
	le = *(*int32)(unsafe.Add(a, uint32(be)+4))
	gp = 8
	gq = gn << 1
	if uint32(db) < uint32(gq) {
		goto c1
	}
	dc = db
c2:
	if uint32(dc) < uint32(gp) {
		goto c3
	}
	dd = dc
c4:
	Fn259(m, aa+4, gn, le, dd, bf, bf)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if lf != 1 {
		goto c5
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	lh = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	Fn257(m, lg, lh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	dc = gq
	goto c2
c3:
	dd = gp
	goto c4
c5:
	li = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(be))) = dd
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = li
	m.G0 = aa + 16
	goto c0
I:
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = gx + z
	bh = gy
	goto D
J:
	if z == 0 {
		goto c6
	}
	ls = *(*int32)(unsafe.Add(a, uint32(b)+452))
	base.MemoryCopy(m, ls+dh, cp, z)
c6:
	lt = *(*int32)(unsafe.Add(a, uint32(b)+448))
	gx = dh
	gy = lt
	goto I
cY:
	if z == 0 {
		gx = au
		gy = gr
		goto I
	}
	dh = au
	goto J
c7:
	lr = *(*int32)(unsafe.Add(a, uint32(b)+456))
	dh = lr
	goto J
cZ:
	gu = *(*int32)(unsafe.Add(a, uint32(bg)))
	lm = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	gv = 8
	gw = gu << 1
	if uint32(de) < uint32(gw) {
		goto c8
	}
	df = de
c9:
	if uint32(df) < uint32(gv) {
		goto da
	}
	dg = df
db:
	Fn259(m, ab+4, gu, lm, dg, gs, gs)
	a = m.M
	ln = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if ln != 1 {
		goto dc
	}
	lo = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	lp = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	Fn257(m, lo, lp)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c8:
	df = gw
	goto c9
da:
	dg = gv
	goto db
dc:
	lq = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(bg))) = dg
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = lq
	m.G0 = ab + 16
	goto c7
cR:
	di = *(*int32)(unsafe.Add(a, uint32(b)+456))
	if bh != di {
		goto K
	}
	bi = b + 448
	bj = 1
	lv = m.G0
	ac = lv - 16
	m.G0 = ac
	dj = bj + bh
	if uint32(bj) <= uint32(dj) {
		goto dd
	}
	gz = 0
	Fn257(m, gz, gz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	lB = *(*int32)(unsafe.Add(a, uint32(b)+452))
	lC = 35
	*(*uint8)(unsafe.Add(a, uint32(lB+di))) = uint8(lC)
	av = di + 1
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = av
	gD = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if uint32(A) <= uint32(gD-av) {
		goto de
	}
	bk = b + 448
	gE = 1
	lD = m.G0
	ad = lD - 16
	m.G0 = ad
	dm = A + av
	if uint32(A) <= uint32(dm) {
		goto df
	}
	gF = 0
	Fn257(m, gF, gF)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	goto K
dd:
	gA = *(*int32)(unsafe.Add(a, uint32(bi)))
	lw = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	gB = 8
	gC = gA << 1
	if uint32(dj) < uint32(gC) {
		goto dh
	}
	dk = dj
di:
	if uint32(dk) < uint32(gB) {
		goto dj
	}
	dl = dk
dk:
	Fn259(m, ac+4, gA, lw, dl, bj, bj)
	a = m.M
	lx = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if lx != 1 {
		goto dl
	}
	ly = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	Fn257(m, ly, lz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	dk = gC
	goto di
dj:
	dl = gB
	goto dk
dl:
	lA = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(bi))) = dl
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = lA
	m.G0 = ac + 16
	goto dg
L:
	gL = gJ + A
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = gL
	gM = gL
	dq = gK
	goto cS
M:
	if A == 0 {
		goto dm
	}
	lK = *(*int32)(unsafe.Add(a, uint32(b)+452))
	base.MemoryCopy(m, lK+dp, cu, A)
dm:
	lL = *(*int32)(unsafe.Add(a, uint32(b)+448))
	gJ = dp
	gK = lL
	goto L
de:
	if A == 0 {
		gJ = av
		gK = gD
		goto L
	}
	dp = av
	goto M
dn:
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+456))
	dp = lJ
	goto M
df:
	gG = *(*int32)(unsafe.Add(a, uint32(bk)))
	lE = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	gH = 8
	gI = gG << 1
	if uint32(dm) < uint32(gI) {
		goto do
	}
	dn = dm
dp:
	if uint32(dn) < uint32(gH) {
		goto dq
	}
	do = dn
dr:
	Fn259(m, ad+4, gG, lE, do, gE, gE)
	a = m.M
	lF = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if lF != 1 {
		goto ds
	}
	lG = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	lH = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	Fn257(m, lG, lH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
do:
	dn = gI
	goto dp
dq:
	do = gH
	goto dr
ds:
	lI = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	*(*int32)(unsafe.Add(a, uint32(bk))) = do
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = lI
	m.G0 = ad + 16
	goto dn
H:
	gS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gS {
		goto N
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gT
	if gT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
N:
	if ds != 0 {
		g1 = ds
		goto l
	}
	d = gP
	e = gQ
	f = gR
	goto a
cT:
	lW = m.G1
	Fn167(m, lW+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	lT = *(*int32)(unsafe.Add(a, uint32(b)+736))
	lU = *(*int32)(unsafe.Add(a, uint32(b)+732))
	lV = *(*int32)(unsafe.Add(a, uint32(b)+728))
	gP = lV
	gQ = lU
	gR = lT
	goto H
cV:
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = 0
	Fn189(m, b+712)
	a = m.M
	goto O
cX:
	bm = b + 712
	gN = 0
	lR = m.G0
	gO = 48
	k = lR - gO
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = bl
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+8)) = uint8(gN)
	*(*uint8)(unsafe.Add(a, uint32(k)+36)) = uint8(gN)
	lS = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+47)) = uint8(lS)
	Fn3039(m, k+36, k+47)
	a = m.M
	nk = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(bm)+24)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(bm)+16)) = nl
	nm = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(bm)+8)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(bm))) = nn
	m.G0 = k + gO
	*(*int64)(unsafe.Add(a, uint32(b)+704)) = 1
	goto O
T:
	me = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	mf = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	Fn190(m, du, me, mf)
	a = m.M
	goto U
}
func Fn2635(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var bR, k5, C, g, E, k6, ek, k7, el, Y, k8, k9, em, Z, fQ, G int32
	var cQ, la, en, cR, lb, lc, cS, ld, h, le, lf, lg, lh, li, lj, lk int32
	var H, cT, ll, eo, cU, lm, ln, cV, lo, i, lp, lq, lr, ls, lt, lu int32
	var lv, fR, fS, aa, lw, I, cW, lx, ep, cX, ly, lz, cY, lA, j, lB int32
	var lC, lD, lE, lF, lG, lH, fT, lI, fU, eq, cZ, fV, fW, fX, ad, c0 int32
	var b, bS, lJ, bT, bU, c1, er, fY, lK, lL, fZ, ae, lM, lN, es, lO int32
	var lP, f0, af, lQ, lR, P, Q, bV, f1, et, eu, f2, ce, c2, ev, lS int32
	var lT, f3, ag, lU, lV, ew, lW, lX, f4, ah, lY, lZ, ex, l3, l4, f5 int32
	var ai, l5, l6, f6, ey, l7, l8, f7, aj, l9, ma, cf, mb, J, mc, md int32
	var c3, ez, c4, me, mf, c5, mg, k, mh, mi, mj, mk, ml, mm, mn, mo int32
	var mp, c6, mq, l, mr, ms, mt, mu, mv, mw, mx, c7, my, c8, mz, n int32
	var mA, mB, mC, mD, mE, mF, mG, f8, mH, mI, f9, ak, mJ, mK, ga, gb int32
	var eA, cg, gc, eB, mL, mM, mN, gd, al, mO, mP, ch, ge, eC, mQ, gf int32
	var mR, mS, gg, am, mT, mU, mV, mW, gh, an, mX, mY, gi, mZ, ao, m0 int32
	var eD, eE, gj, m1, m2, gk, ap, m3, m4, m5, m6, gl, aq, m7, m8, m9 int32
	var na, gm, ar, nb, nc, gn, gp, nd, ne, gq, as, nf, ng, gr, gs, nh int32
	var ni, gt, at, nj, nk, gu, gv, nl, nm, gw, au, nn, no, ab, gx, eF int32
	var eG, np, ci, c9, c, bW, nq, bX, bY, da, eH, gy, nr, ns, gz, av int32
	var nt, nu, eI, nv, nw, gA, aw, nx, ny, R, S, bZ, gB, eJ, eK, gC int32
	var cj, db, eL, nz, nA, gD, ax, nB, nC, eM, nD, nE, gE, ay, nF, nG int32
	var eN, nH, nI, gF, az, nJ, nK, gG, eO, nL, nM, gH, aA, nN, nO, ck int32
	var nP, K, nQ, gI, dc, eP, dd, nR, nS, de, nT, o, nU, nV, nW, nX int32
	var nY, nZ, n0, n1, df, n2, p, n3, n4, n5, n6, n7, n8, n9, dg, oa int32
	var dh, ob, q, oc, od, oe, of, og, oh, oi, gJ, oj, ok, gK, aB, ol int32
	var om, gL, cl, gM, eQ, on, oo, op, gN, aC, oq, or, cm, gO, eR, os int32
	var gP, ot, ou, gQ, aD, ov, ow, ox, oy, gR, aE, oz, oA, gS, oB, aF int32
	var oC, eS, eT, gT, oD, oE, gU, aG, oF, oG, oH, oI, gV, aH, oJ, oK int32
	var oL, oM, gW, aI, oN, oO, L, di, oP, eU, dj, oQ, oR, dk, oS, r int32
	var oT, oU, oV, oW, oX, oY, oZ, gX, o0, o1, gY, aJ, o2, o3, gZ, cn int32
	var g0, eV, o4, o5, o6, g1, aK, o7, o8, co, g2, o9, g3, pa, pb, g4 int32
	var aL, pc, pd, pe, pf, g5, aM, pg, ph, g6, pi, aN, pj, ac, g7, N int32
	var dl, pk, eW, dm, pl, pm, dn, pn, s, po, pp, pq, pr, ps, pt, pu int32
	var g8, pv, pw, g9, aO, px, py, ha, cp, hb, eX, pz, pA, pB, hc, aP int32
	var pC, pD, cq, hd, pE, he, eY, eZ, e0, e1, e2, pF, do, dp, dq, dr int32
	var cr, ds, d, b0, pG, b1, b2, dt, e3, hf, pH, pI, hg, aQ, pJ, pK int32
	var e4, pL, pM, hh, aR, pN, pO, T, U, b3, hi, e5, e6, hj, cs, du int32
	var e7, pP, pQ, hk, aS, pR, pS, e8, pT, pU, hl, aT, pV, pW, e9, pX int32
	var pY, hm, aU, pZ, p0, hn, fa, p1, p2, ho, aV, p3, p4, ct, p5, O int32
	var p6, dv, fb, dw, p7, p8, dx, p9, t, qa, qb, qc, qd, qe, qf, qg int32
	var qh, dy, qi, u, qj, qk, ql, qm, qn, qo, qp, dz, qq, dA, qr, v int32
	var qs, qt, qu, qv, qw, qx, qy, hp, qz, qA, hq, aW, qB, qC, hr, cu int32
	var hs, fc, qD, qE, qF, ht, aX, qG, qH, cv, hu, fd, qI, hv, hw, qJ int32
	var aY, qK, qL, qM, hx, aZ, qN, qO, qP, qQ, hy, a0, qR, qS, dB, dC int32
	var dD, dE, hz, fe, ff, hA, qT, qU, hB, a1, qV, qW, qX, qY, hC, a2 int32
	var qZ, q0, q1, q2, hD, a3, q3, q4, hE, q5, a4, q6, q7, q8, hF, a5 int32
	var q9, ra, rb, rc, hG, a6, rd, re, fg, fh, fi, fj, rf, cw, hH, fk int32
	var rg, rh, ri, hI, a7, rj, rk, cx, hJ, rl, hK, rm, rn, hL, a8, ro int32
	var rp, rq, rr, hM, a9, rs, rt, hN, ru, ba, rv, cy, hO, fl, rw, rx int32
	var ry, hP, bb, rz, rA, cz, hQ, rB, hR, hS, hT, hU, hV, rC, hW, fm int32
	var dF, hX, hY, rD, rE, V, hZ, b4, h0, h1, h2, e, b5, rF, b6, b7 int32
	var dG, fn, h3, rG, rH, h4, bc, rI, rJ, fo, rK, rL, h5, bd, rM, rN int32
	var W, X, b8, h6, fp, fq, h7, cA, dH, fr, rO, rP, h8, be, rQ, rR int32
	var fs, rS, rT, h9, bf, rU, rV, ft, rW, rX, ia, bg, rY, rZ, ib, fu int32
	var r0, r1, ic, bh, r2, r3, cB, r4, D, r5, r6, fv, dI, r7, r8, dJ int32
	var r9, w, sa, sb, sc, sd, se, sf, sg, sh, si, id, sj, dK, sk, x int32
	var sl, sm, sn, so, sp, sq, sr, dL, ss, dM, st, y, su, sv, sw, sx int32
	var sy, sz, sA, ie, sB, sC, ig, bi, sD, sE, ih, cC, dN, ii, fw, sF int32
	var sG, sH, ij, bj, sI, sJ, cD, ik, il, dO, sK, im, in, sL, bk, sM int32
	var sN, sO, io, bl, sP, sQ, sR, sS, ip, bm, sT, sU, fx, fy, iq, sV int32
	var sW, ir, bn, sX, sY, sZ, s0, is, bo, s1, s2, s3, s4, it, bp, s5 int32
	var s6, iu, s7, bq, s8, s9, ta, iv, br, tb, tc, td, te, iw, bs, tf int32
	var tg, cE, ix, fz, th, ti, tj, iy, bt, tk, tl, b9, iz, tm, iA, iB int32
	var iC, fA, fB, fC, fD, fE, tn, bM, bN, cF, bO, bP, bQ, f, to, ca int32
	var cb, dP, tp, tq, iD, bu, tr, ts, fF, iE, iF, tt, tu, iG, bv, tv int32
	var tw, fG, tx, ty, tz, iH, bw, tA, tB, bx, by, cc, dQ, iI, fH, fI int32
	var iJ, cG, dR, fJ, tC, tD, iK, bz, tE, tF, fK, tG, tH, iL, bA, tI int32
	var tJ, fL, tK, tL, iM, bB, tM, tN, iN, fM, dS, tO, tP, tQ, iO, bC int32
	var tR, tS, tT, tU, iP, bD, tV, tW, tX, dT, tY, z, tZ, t0, t1, t2 int32
	var t3, t4, t5, dU, t6, dV, t7, A, t8, t9, ua, ub, uc, ud, ue, F int32
	var uf, dW, fN, dX, ug, uh, dY, ui, B, uj, uk, ul, um, un, uo, up int32
	var iQ, uq, ur, iR, bE, us, ut, iS, cH, iT, fO, uu, uv, uw, iU, bF int32
	var ux, uy, cd, iV, dZ, uz, iW, fP, iX, cI, cJ, cK, cL, iY, uA, uB int32
	var iZ, bG, uC, uD, uE, uF, i0, bH, uG, uH, i1, uI, bI, uJ, i2, uK int32
	var bJ, uL, uM, uN, i3, bK, uO, uP, uQ, uR, i4, bL, uS, uT, cM, cN int32
	var cO, cP int32
	var d0, i5, i6, d1, i7, i8, d2, i9, ja, jb, jc, jd, je, jf, jg, d3 int64
	var jh, ji, d4, jj, jk, d5, jl, jm, jn, jo, jp, jq, jr, js, jt, ju int64
	var jv, jw, jx, jy, jz, jA, jB, jC, d6, jD, jE, d7, jF, jG, d8, jH int64
	var jI, jJ, jK, jL, jM, jN, jO, jP, d9, jQ, jR, jS, jT, jU, jV, ea int64
	var jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, eb, j6, j7, ec, j8, j9 int64
	var ed, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, uU, kl, km, kn int64
	var ko, uV, kp, kq, kr, ks, kt, ku, ee, kv, kw, ef, kx, ky, eg, kz int64
	var kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP int64
	var kQ, kR, kS, eh, kT, kU, ei, kV, kW, ej, kX, kY, kZ, k0, k1, k2 int64
	var k3, k4 int64
	bR = 0
	k5 = m.G0
	C = k5 - 16
	m.G0 = C
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if uint32(E) < uint32(g) {
		goto M
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+324)))
	if k6 == 0 {
		goto N
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+17)))
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if k7 != 0 {
		em = ek
		goto q
	}
	el = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if el == 0 {
		goto O
	}
	if ek&1 != 0 {
		fS = el
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+316))
	k8 = *(*int32)(unsafe.Add(a, uint32(l1)+312))
	if uint32(Y+-1) < uint32(k8) {
		goto P
	}
	hS = 0
	hT = bR
	hU = bR
Q:
	hV = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	rC = *(*int32)(unsafe.Add(a, uint32(hV)+8))
	hW = (rC + -1) & -8
	fm = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(hV)+16))
	m.T0[hX].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, C, el+hW+8, fm, dF, g, E)
	a = m.M
	hY = *(*int32)(unsafe.Add(a, uint32(C)))
	switch hY {
	default:
	case 1:
		goto R
	case 2:
		goto S
	}
T:
	*(*int32)(unsafe.Add(a, uint32(l0))) = hY
a:
	m.G0 = C + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cP
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cN
	*(*int32)(unsafe.Add(a, uint32(l0))) = cM
	goto a
U:
	uQ = m.G1
	uR = m.G0
	i4 = 32
	bL = uR - i4
	m.G0 = bL
	*(*int32)(unsafe.Add(a, uint32(bL)+12)) = cQ
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = cE
	uS = m.G2
	k4 = base.I64_extend_i32_u(uS+i4) << 32
	*(*int64)(unsafe.Add(a, uint32(bL)+24)) = k4 | base.I64_extend_i32_u(bL+8)
	*(*int64)(unsafe.Add(a, uint32(bL)+16)) = k4 | base.I64_extend_i32_u(bL+12)
	uT = m.G1
	Fn217(m, uT+1375, bL+16, uQ+529192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	uM = m.G1
	uN = m.G0
	i3 = 32
	bK = uN - i3
	m.G0 = bK
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = iz
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = b9
	uO = m.G2
	k3 = base.I64_extend_i32_u(uO+i3) << 32
	*(*int64)(unsafe.Add(a, uint32(bK)+24)) = k3 | base.I64_extend_i32_u(bK+8)
	*(*int64)(unsafe.Add(a, uint32(bK)+16)) = k3 | base.I64_extend_i32_u(bK+12)
	uP = m.G1
	Fn217(m, uP+1375, bK+16, uM+533060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
W:
	i2 = m.G1
	uK = m.G0
	bJ = uK - 32
	m.G0 = bJ
	*(*int32)(unsafe.Add(a, uint32(bJ)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = i2 + 206488
	uL = 1
	*(*uint16)(unsafe.Add(a, uint32(bJ)+28)) = uint16(uL)
	*(*int32)(unsafe.Add(a, uint32(bJ)+24)) = i2 + 527376
	*(*int32)(unsafe.Add(a, uint32(bJ)+20)) = bJ + 12
	Fn2771(m, bJ+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b9
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = iB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
s:
	if uint32(g) < uint32(E) {
		goto Y
	}
	cM = fA
	cN = fB
	cO = fC
	cP = g
	goto b
t:
	if uint32(cQ) <= uint32(cE) {
		goto U
	}
	ix = *(*int32)(unsafe.Add(a, uint32(en+cE<<2)))
	if ix <= -1 {
		goto Z
	}
	fz = cE + 1
	if uint32(cQ) <= uint32(fz) {
		goto aa
	}
	th = *(*int32)(unsafe.Add(a, uint32(en+fz<<2)))
	b9 = th
ab:
	iz = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(iz) <= uint32(b9) {
		goto V
	}
	tm = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	iA = *(*int32)(unsafe.Add(a, uint32(tm+b9<<2)))
	if uint32(g) < uint32(iA) {
		goto W
	}
	iB = g - iA
	iC = 1
	if em&iC != 0 {
		goto X
	}
	fA = iC
	fB = iB
	fC = b9
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = hZ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h2
	*(*int32)(unsafe.Add(a, uint32(l0))) = h0
	goto a
ac:
	td = m.G1
	te = m.G0
	iw = 32
	bs = te - iw
	m.G0 = bs
	*(*int32)(unsafe.Add(a, uint32(bs)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = cy
	tf = m.G2
	kJ = base.I64_extend_i32_u(tf+iw) << 32
	*(*int64)(unsafe.Add(a, uint32(bs)+24)) = kJ | base.I64_extend_i32_u(bs+8)
	*(*int64)(unsafe.Add(a, uint32(bs)+16)) = kJ | base.I64_extend_i32_u(bs+12)
	tg = m.G1
	Fn217(m, tg+1375, bs+16, td+529192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	s9 = m.G1
	ta = m.G0
	iv = 32
	br = ta - iv
	m.G0 = br
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = hQ
	*(*int32)(unsafe.Add(a, uint32(br)+8)) = cz
	tb = m.G2
	kI = base.I64_extend_i32_u(tb+iv) << 32
	*(*int64)(unsafe.Add(a, uint32(br)+24)) = kI | base.I64_extend_i32_u(br+8)
	*(*int64)(unsafe.Add(a, uint32(br)+16)) = kI | base.I64_extend_i32_u(br+12)
	tc = m.G1
	Fn217(m, tc+1375, br+16, s9+533060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	iu = m.G1
	s7 = m.G0
	bq = s7 - 32
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = iu + 206488
	s8 = 1
	*(*uint16)(unsafe.Add(a, uint32(bq)+28)) = uint16(s8)
	*(*int32)(unsafe.Add(a, uint32(bq)+24)) = iu + 527376
	*(*int32)(unsafe.Add(a, uint32(bq)+20)) = bq + 12
	Fn2771(m, bq+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if uint32(cT) <= uint32(cy) {
		goto ac
	}
	hO = *(*int32)(unsafe.Add(a, uint32(eo+cy<<2)))
	if hO <= -1 {
		goto af
	}
	fl = cy + 1
	if uint32(cT) <= uint32(fl) {
		goto ag
	}
	rw = *(*int32)(unsafe.Add(a, uint32(eo+fl<<2)))
	cz = rw
ah:
	hQ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(hQ) <= uint32(cz) {
		goto ad
	}
	rB = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	hR = *(*int32)(unsafe.Add(a, uint32(rB+cz<<2)))
	if uint32(g) < uint32(hR) {
		goto ae
	}
	hS = 1
	hT = cz
	hU = g - hR
	goto Q
w:
	if uint32(cW) <= uint32(cw) {
		goto ai
	}
	hH = *(*int32)(unsafe.Add(a, uint32(ep+cw<<2)))
	if hH <= -1 {
		goto aj
	}
	fk = cw + 1
	if uint32(cW) <= uint32(fk) {
		goto ak
	}
	rg = *(*int32)(unsafe.Add(a, uint32(ep+fk<<2)))
	cx = rg
al:
	hJ = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(hJ) <= uint32(cx) {
		goto am
	}
	rl = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	hK = *(*int32)(unsafe.Add(a, uint32(rl+cx<<2)))
	if uint32(g) < uint32(hK) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cx
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g - hK
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(l0))) = fW
	goto a
ao:
	rf = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = rf
	uU = *(*int64)(unsafe.Add(a, uint32(C)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = uU
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
ap:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+316))
	g7 = *(*int32)(unsafe.Add(a, uint32(l1)+312))
	if uint32(ac+-1) < uint32(g7) {
		goto aq
	}
	eY = bR
	eZ = bR
	e0 = 0
ar:
	if uint32(E) <= uint32(g) {
		fg = g
		fh = eY
		fi = eZ
		fj = e0
		goto h
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(g) < uint32(e1) {
		goto as
	}
	e2 = g
at:
	pF = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	do = g
	dp = ac
	dq = eY
	dr = eZ
	cr = g
	ds = e0
au:
	if cr == e2 {
		goto av
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(dp) < uint32(d) {
		goto aw
	}
	hA = dp
ax:
	qT = m.G1
	qU = m.G0
	hB = 32
	a1 = qU - hB
	m.G0 = a1
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = hA
	qV = m.G2
	kg = base.I64_extend_i32_u(qV+hB) << 32
	*(*int64)(unsafe.Add(a, uint32(a1)+24)) = kg | base.I64_extend_i32_u(a1+8)
	*(*int64)(unsafe.Add(a, uint32(a1)+16)) = kg | base.I64_extend_i32_u(a1+12)
	qW = m.G1
	Fn217(m, qW+1375, a1+16, qT+532900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+316))
	gx = *(*int32)(unsafe.Add(a, uint32(l1)+312))
	if uint32(ab+-1) < uint32(gx) {
		goto ay
	}
	if uint32(E) <= uint32(g) {
		goto A
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(g) < uint32(eF) {
		goto az
	}
	eG = g
aA:
	np = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ci = g
	c9 = ab
aB:
	if ci == eG {
		goto aC
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(c9) < uint32(c) {
		goto aD
	}
	gT = c9
aE:
	oD = m.G1
	oE = m.G0
	gU = 32
	aG = oE - gU
	m.G0 = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = gT
	oF = m.G2
	jN = base.I64_extend_i32_u(oF+gU) << 32
	*(*int64)(unsafe.Add(a, uint32(aG)+24)) = jN | base.I64_extend_i32_u(aG+8)
	*(*int64)(unsafe.Add(a, uint32(aG)+16)) = jN | base.I64_extend_i32_u(aG+12)
	oG = m.G1
	Fn217(m, oG+1375, aG+16, oD+532900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if ek&1 == 0 {
		goto ap
	}
	goto z
M:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
aF:
	gv = 0
	nl = m.G1
	nm = m.G0
	gw = 32
	au = nm - gw
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = gv
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = gv
	nn = m.G2
	jw = base.I64_extend_i32_u(nn+gw) << 32
	*(*int64)(unsafe.Add(a, uint32(au)+24)) = jw | base.I64_extend_i32_u(au+8)
	*(*int64)(unsafe.Add(a, uint32(au)+16)) = jw | base.I64_extend_i32_u(au+12)
	no = m.G1
	Fn217(m, no+1375, au+16, nl+529176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	gu = 2
	cE = cR + int32(uint32(cR)>>(uint(gu)%32)) + base.B2i32(cR&3 != 0) + gu
	goto t
aH:
	gs = 0
	nh = m.G1
	ni = m.G0
	gt = 32
	at = ni - gt
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = gs
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = gs
	nj = m.G2
	jv = base.I64_extend_i32_u(nj+gt) << 32
	*(*int64)(unsafe.Add(a, uint32(at)+24)) = jv | base.I64_extend_i32_u(at+8)
	*(*int64)(unsafe.Add(a, uint32(at)+16)) = jv | base.I64_extend_i32_u(at+12)
	nk = m.G1
	Fn217(m, nk+1375, at+16, nh+529176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	gr = 2
	cy = cU + int32(uint32(cU)>>(uint(gr)%32)) + base.B2i32(cU&3 != 0) + gr
	goto v
r:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+316))
	lw = *(*int32)(unsafe.Add(a, uint32(l1)+312))
	if uint32(lw) <= uint32(aa+-1) {
		goto aJ
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(I) < uint32(aa) {
		goto aK
	}
	if I == aa {
		goto aL
	}
	cW = I - aa
	lx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ep = lx + aa<<2
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	if cX != 255 {
		goto aM
	}
	ly = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cw = ly + 2
	goto w
aN:
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if fR == 0 {
		goto z
	}
	fS = fR
	goto r
P:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(H) < uint32(Y) {
		goto aO
	}
	if H == Y {
		goto aH
	}
	cT = H - Y
	ll = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eo = ll + Y<<2
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	if cU != 255 {
		goto aI
	}
	lm = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cy = lm + 2
	goto v
q:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+320))
	fQ = *(*int32)(unsafe.Add(a, uint32(l1)+312))
	if uint32(Z+-1) < uint32(fQ) {
		goto aP
	}
	fA = 0
	fB = bR
	fC = bR
	goto s
N:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+16)))
	if k9 == 0 {
		goto aN
	}
	em = 1
	goto q
aP:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(G) < uint32(Z) {
		goto aQ
	}
	if G == Z {
		goto aF
	}
	cQ = G - Z
	la = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	en = la + Z<<2
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	if cR != 255 {
		goto aG
	}
	lb = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cE = lb + 2
	goto t
aQ:
	lc = m.G1
	cS = lc + 533076
	ld = m.G0
	h = ld - 32
	m.G0 = h
	if uint32(G) < uint32(Z) {
		goto aR
	}
	if uint32(G) < uint32(G) {
		goto aS
	}
	le = m.G2
	d0 = base.I64_extend_i32_u(le+32) << 32
	if uint32(Z) <= uint32(G) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = d0 | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = d0 | base.I64_extend_i32_u(h+8)
	lf = m.G1
	Fn217(m, lf+1206, h+16, cS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = d0 | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = d0 | base.I64_extend_i32_u(h+8)
	lk = m.G1
	Fn217(m, lk+1881, h+16, cS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	li = m.G2
	i6 = base.I64_extend_i32_u(li+32) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = i6 | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = i6 | base.I64_extend_i32_u(h+8)
	lj = m.G1
	Fn217(m, lj+1881, h+16, cS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	lg = m.G2
	i5 = base.I64_extend_i32_u(lg+32) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = i5 | base.I64_extend_i32_u(h+12)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = i5 | base.I64_extend_i32_u(h+8)
	lh = m.G1
	Fn217(m, lh+1824, h+16, cS)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	ln = m.G1
	cV = ln + 533076
	lo = m.G0
	i = lo - 32
	m.G0 = i
	if uint32(H) < uint32(Y) {
		goto aU
	}
	if uint32(H) < uint32(H) {
		goto aV
	}
	lp = m.G2
	d1 = base.I64_extend_i32_u(lp+32) << 32
	if uint32(Y) <= uint32(H) {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = d1 | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = d1 | base.I64_extend_i32_u(i+8)
	lq = m.G1
	Fn217(m, lq+1206, i+16, cV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = d1 | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = d1 | base.I64_extend_i32_u(i+8)
	lv = m.G1
	Fn217(m, lv+1881, i+16, cV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	lt = m.G2
	i8 = base.I64_extend_i32_u(lt+32) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = i8 | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = i8 | base.I64_extend_i32_u(i+8)
	lu = m.G1
	Fn217(m, lu+1881, i+16, cV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	lr = m.G2
	i7 = base.I64_extend_i32_u(lr+32) << 32
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = i7 | base.I64_extend_i32_u(i+12)
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = i7 | base.I64_extend_i32_u(i+8)
	ls = m.G1
	Fn217(m, ls+1824, i+16, cV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	gp = 0
	nd = m.G1
	ne = m.G0
	gq = 32
	as = ne - gq
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = gp
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = gp
	nf = m.G2
	ju = base.I64_extend_i32_u(nf+gq) << 32
	*(*int64)(unsafe.Add(a, uint32(as)+24)) = ju | base.I64_extend_i32_u(as+8)
	*(*int64)(unsafe.Add(a, uint32(as)+16)) = ju | base.I64_extend_i32_u(as+12)
	ng = m.G1
	Fn217(m, ng+1375, as+16, nd+529176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	gn = 2
	cw = cX + int32(uint32(cX)>>(uint(gn)%32)) + base.B2i32(cX&3 != 0) + gn
	goto w
aJ:
	fT = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	lI = *(*int32)(unsafe.Add(a, uint32(fT)+8))
	fU = fS + (lI+-1)&-8 + 8
	eq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(fT)+16))
	m.T0[fV].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, C, fU, eq, cZ, g, E)
	a = m.M
	fW = *(*int32)(unsafe.Add(a, uint32(C)))
	switch fW {
	default:
		goto x
	case 1:
		goto ao
	case 2:
		goto aX
	}
aK:
	lz = m.G1
	cY = lz + 533076
	lA = m.G0
	j = lA - 32
	m.G0 = j
	if uint32(I) < uint32(aa) {
		goto aY
	}
	if uint32(I) < uint32(I) {
		goto aZ
	}
	lB = m.G2
	d2 = base.I64_extend_i32_u(lB+32) << 32
	if uint32(aa) <= uint32(I) {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = d2 | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = d2 | base.I64_extend_i32_u(j+8)
	lC = m.G1
	Fn217(m, lC+1206, j+16, cY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = d2 | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = d2 | base.I64_extend_i32_u(j+8)
	lH = m.G1
	Fn217(m, lH+1881, j+16, cY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	lF = m.G2
	ja = base.I64_extend_i32_u(lF+32) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ja | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ja | base.I64_extend_i32_u(j+8)
	lG = m.G1
	Fn217(m, lG+1881, j+16, cY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	lD = m.G2
	i9 = base.I64_extend_i32_u(lD+32) << 32
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = i9 | base.I64_extend_i32_u(j+12)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = i9 | base.I64_extend_i32_u(j+8)
	lE = m.G1
	Fn217(m, lE+1824, j+16, cY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	fX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if uint32(E) <= uint32(fX) {
		goto y
	}
	ad = fX
	c0 = aa
a1:
	if uint32(cZ) <= uint32(ad) {
		goto a2
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(c0) < uint32(b) {
		goto a3
	}
	gj = c0
a4:
	m1 = m.G1
	m2 = m.G0
	gk = 32
	ap = m2 - gk
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = gj
	m3 = m.G2
	jr = base.I64_extend_i32_u(m3+gk) << 32
	*(*int64)(unsafe.Add(a, uint32(ap)+24)) = jr | base.I64_extend_i32_u(ap+8)
	*(*int64)(unsafe.Add(a, uint32(ap)+16)) = jr | base.I64_extend_i32_u(ap+12)
	m4 = m.G1
	Fn217(m, m4+1375, ap+16, m1+532900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	m9 = m.G1
	na = m.G0
	gm = 32
	ar = na - gm
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ad
	nb = m.G2
	jt = base.I64_extend_i32_u(nb+gm) << 32
	*(*int64)(unsafe.Add(a, uint32(ar)+24)) = jt | base.I64_extend_i32_u(ar+8)
	*(*int64)(unsafe.Add(a, uint32(ar)+16)) = jt | base.I64_extend_i32_u(ar+12)
	nc = m.G1
	Fn217(m, nc+1375, ar+16, m9+518724)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	m5 = m.G1
	m6 = m.G0
	gl = 32
	aq = m6 - gl
	m.G0 = aq
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = eD
	m7 = m.G2
	js = base.I64_extend_i32_u(m7+gl) << 32
	*(*int64)(unsafe.Add(a, uint32(aq)+24)) = js | base.I64_extend_i32_u(aq+8)
	*(*int64)(unsafe.Add(a, uint32(aq)+16)) = js | base.I64_extend_i32_u(aq+12)
	m8 = m.G1
	Fn217(m, m8+1375, aq+16, m5+533012)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	bS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(eq+ad))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1+44+lJ))))
	bU = c0
a6:
	c1 = *(*int32)(unsafe.Add(a, uint32(bS+bU<<2)))
	switch c1&255 + -254 {
	case 0:
		goto a7
	case 1:
		goto a8
	default:
	}
	P = bU + 2
	if uint32(b) < uint32(P) {
		goto a9
	}
	Q = int32(uint32(c1)>>2)&63 + base.B2i32(c1&3 != 0)
	bV = b - P
	if uint32(bV) < uint32(Q) {
		goto ba
	}
	f1 = 2
	et = Q << (uint(f1) % 32)
	eu = bS + P<<(uint(f1)%32)
	f2 = -1
bb:
	if et == 0 {
		goto i
	}
	ce = f2 + 1
	c2 = *(*int32)(unsafe.Add(a, uint32(eu)))
	if bT == c2&255 {
		goto bc
	}
	if bT == int32(uint32(c2)>>8)&255 {
		goto bd
	}
	if bT == int32(uint32(c2)>>16)&255 {
		goto be
	}
	if bT != int32(uint32(c2)>>24) {
		et = et + -4
		eu = eu + 4
		f2 = ce
		goto bb
	}
	ev = Q + P + ce<<2 + 3
	if uint32(ev) < uint32(b) {
		cf = ev
		goto c
	}
	lS = m.G1
	lT = m.G0
	f3 = 32
	ag = lT - f3
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ev
	lU = m.G2
	jd = base.I64_extend_i32_u(lU+f3) << 32
	*(*int64)(unsafe.Add(a, uint32(ag)+24)) = jd | base.I64_extend_i32_u(ag+8)
	*(*int64)(unsafe.Add(a, uint32(ag)+16)) = jd | base.I64_extend_i32_u(ag+12)
	lV = m.G1
	Fn217(m, lV+1375, ag+16, lS+532948)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	gj = eE
	goto a4
i:
	eD = bU + 1
	if uint32(b) <= uint32(eD) {
		goto a5
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bS+eD<<2)))
	if uint32(eE) < uint32(b) {
		bU = eE
		goto a6
	}
	goto bf
B:
	if uint32(c3) <= uint32(cg) {
		goto bg
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ez+cg<<2)))
	if gc <= -1 {
		goto bh
	}
	eB = cg + 1
	if uint32(c3) <= uint32(eB) {
		goto bi
	}
	mL = *(*int32)(unsafe.Add(a, uint32(ez+eB<<2)))
	ch = mL
bj:
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(ge) <= uint32(ch) {
		goto bk
	}
	eC = ad + 1
	mQ = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gf = *(*int32)(unsafe.Add(a, uint32(mQ+ch<<2)))
	if uint32(eC) < uint32(gf) {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ch
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eC
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eC - gf
	goto a
C:
	if uint32(eA) < uint32(E) {
		ad = eA
		c0 = J
		goto a1
	}
	goto y
D:
	eA = ad + 1
	goto C
bm:
	gb = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if uint32(ad) < uint32(gb) {
		eA = gb
		goto C
	}
	goto D
bn:
	ga = 2
	cg = c4 + int32(uint32(c4)>>(uint(ga)%32)) + base.B2i32(c4&3 != 0) + ga
	goto B
bo:
	f8 = 0
	mH = m.G1
	mI = m.G0
	f9 = 32
	ak = mI - f9
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = f8
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = f8
	mJ = m.G2
	jn = base.I64_extend_i32_u(mJ+f9) << 32
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = jn | base.I64_extend_i32_u(ak+8)
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = jn | base.I64_extend_i32_u(ak+12)
	mK = m.G1
	Fn217(m, mK+1375, ak+16, mH+529176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	c7 = 0
	my = m.G1
	c8 = my + 533028
	mz = m.G0
	n = mz - 32
	m.G0 = n
	if uint32(bV) < uint32(c7) {
		goto bp
	}
	if uint32(bV) < uint32(Q) {
		goto bq
	}
	mA = m.G2
	d5 = base.I64_extend_i32_u(mA+32) << 32
	if uint32(c7) <= uint32(Q) {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Q
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = d5 | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = d5 | base.I64_extend_i32_u(n+8)
	mB = m.G1
	Fn217(m, mB+1206, n+16, c8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	mp = m.G1
	c6 = mp + 533044
	mq = m.G0
	l = mq - 32
	m.G0 = l
	if uint32(b) < uint32(P) {
		goto bs
	}
	if uint32(b) < uint32(b) {
		goto bt
	}
	mr = m.G2
	d4 = base.I64_extend_i32_u(mr+32) << 32
	if uint32(P) <= uint32(b) {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = d4 | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = d4 | base.I64_extend_i32_u(l+8)
	ms = m.G1
	Fn217(m, ms+1206, l+16, c6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
E:
	mc = *(*int32)(unsafe.Add(a, uint32(l1)+308))
	if uint32(mc) < uint32(J) {
		goto D
	}
	if J == 0 {
		goto bv
	}
	md = *(*int32)(unsafe.Add(a, uint32(l1)+312))
	if uint32(md) < uint32(J) {
		goto bw
	}
	if uint32(b) < uint32(J) {
		goto bx
	}
	if b == J {
		goto bo
	}
	c3 = b - J
	ez = bS + J<<2
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if c4 != 255 {
		goto bn
	}
	me = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cg = me + 2
	goto B
c:
	mb = *(*int32)(unsafe.Add(a, uint32(bS+cf<<2)))
	J = mb
	goto E
a7:
	if bT != int32(uint32(c1)>>8)&255 {
		goto i
	}
	es = bU + 2
	if uint32(es) < uint32(b) {
		cf = es
		goto c
	}
	lO = m.G1
	lP = m.G0
	f0 = 32
	af = lP - f0
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = es
	lQ = m.G2
	jc = base.I64_extend_i32_u(lQ+f0) << 32
	*(*int64)(unsafe.Add(a, uint32(af)+24)) = jc | base.I64_extend_i32_u(af+8)
	*(*int64)(unsafe.Add(a, uint32(af)+16)) = jc | base.I64_extend_i32_u(af+12)
	lR = m.G1
	Fn217(m, lR+1375, af+16, lO+532932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	er = bT + 2 + bU
	if uint32(b) <= uint32(er) {
		goto by
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bS+er<<2)))
	if fY != 1 {
		J = fY
		goto E
	}
	goto i
by:
	lK = m.G1
	lL = m.G0
	fZ = 32
	ae = lL - fZ
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = er
	lM = m.G2
	jb = base.I64_extend_i32_u(lM+fZ) << 32
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = jb | base.I64_extend_i32_u(ae+8)
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = jb | base.I64_extend_i32_u(ae+12)
	lN = m.G1
	Fn217(m, lN+1375, ae+16, lK+532916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	f6 = 2
	ey = Q + P + ce<<(uint(f6)%32) + f6
	if uint32(ey) < uint32(b) {
		cf = ey
		goto c
	}
	l7 = m.G1
	l8 = m.G0
	f7 = 32
	aj = l8 - f7
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ey
	l9 = m.G2
	jg = base.I64_extend_i32_u(l9+f7) << 32
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = jg | base.I64_extend_i32_u(aj+8)
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = jg | base.I64_extend_i32_u(aj+12)
	ma = m.G1
	Fn217(m, ma+1375, aj+16, l7+532964)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	ex = Q + P + ce<<2 + 1
	if uint32(ex) < uint32(b) {
		cf = ex
		goto c
	}
	l3 = m.G1
	l4 = m.G0
	f5 = 32
	ai = l4 - f5
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ex
	l5 = m.G2
	jf = base.I64_extend_i32_u(l5+f5) << 32
	*(*int64)(unsafe.Add(a, uint32(ai)+24)) = jf | base.I64_extend_i32_u(ai+8)
	*(*int64)(unsafe.Add(a, uint32(ai)+16)) = jf | base.I64_extend_i32_u(ai+12)
	l6 = m.G1
	Fn217(m, l6+1375, ai+16, l3+532980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	ew = ce<<2 + (Q + P)
	if uint32(ew) < uint32(b) {
		cf = ew
		goto c
	}
	lW = m.G1
	lX = m.G0
	f4 = 32
	ah = lX - f4
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ew
	lY = m.G2
	je = base.I64_extend_i32_u(lY+f4) << 32
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = je | base.I64_extend_i32_u(ah+8)
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = je | base.I64_extend_i32_u(ah+12)
	lZ = m.G1
	Fn217(m, lZ+1375, ah+16, lW+532996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	m.T0[fV].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, C, fU, eq, cZ, ad, E)
	a = m.M
	mo = *(*int32)(unsafe.Add(a, uint32(C)))
	if mo != 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
bx:
	mf = m.G1
	c5 = mf + 533076
	mg = m.G0
	k = mg - 32
	m.G0 = k
	if uint32(b) < uint32(J) {
		goto bz
	}
	if uint32(b) < uint32(b) {
		goto bA
	}
	mh = m.G2
	d3 = base.I64_extend_i32_u(mh+32) << 32
	if uint32(J) <= uint32(b) {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = d3 | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = d3 | base.I64_extend_i32_u(k+8)
	mi = m.G1
	Fn217(m, mi+1206, k+16, c5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
bB:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = d3 | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = d3 | base.I64_extend_i32_u(k+8)
	mn = m.G1
	Fn217(m, mn+1881, k+16, c5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	ml = m.G2
	ji = base.I64_extend_i32_u(ml+32) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ji | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ji | base.I64_extend_i32_u(k+8)
	mm = m.G1
	Fn217(m, mm+1881, k+16, c5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	mj = m.G2
	jh = base.I64_extend_i32_u(mj+32) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = jh | base.I64_extend_i32_u(k+12)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = jh | base.I64_extend_i32_u(k+8)
	mk = m.G1
	Fn217(m, mk+1824, k+16, c5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = d4 | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = d4 | base.I64_extend_i32_u(l+8)
	mx = m.G1
	Fn217(m, mx+1881, l+16, c6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	mv = m.G2
	jk = base.I64_extend_i32_u(mv+32) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = jk | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = jk | base.I64_extend_i32_u(l+8)
	mw = m.G1
	Fn217(m, mw+1881, l+16, c6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	mt = m.G2
	jj = base.I64_extend_i32_u(mt+32) << 32
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = jj | base.I64_extend_i32_u(l+12)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = jj | base.I64_extend_i32_u(l+8)
	mu = m.G1
	Fn217(m, mu+1824, l+16, c6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
br:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bV
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = d5 | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = d5 | base.I64_extend_i32_u(n+8)
	mG = m.G1
	Fn217(m, mG+1881, n+16, c8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bV
	mE = m.G2
	jm = base.I64_extend_i32_u(mE+32) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = jm | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = jm | base.I64_extend_i32_u(n+8)
	mF = m.G1
	Fn217(m, mF+1881, n+16, c8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bV
	mC = m.G2
	jl = base.I64_extend_i32_u(mC+32) << 32
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = jl | base.I64_extend_i32_u(n+12)
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = jl | base.I64_extend_i32_u(n+8)
	mD = m.G1
	Fn217(m, mD+1824, n+16, c8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	gi = m.G1
	mZ = m.G0
	ao = mZ - 32
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = gi + 206488
	m0 = 1
	*(*uint16)(unsafe.Add(a, uint32(ao)+28)) = uint16(m0)
	*(*int32)(unsafe.Add(a, uint32(ao)+24)) = gi + 527376
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = ao + 12
	Fn2771(m, ao+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	mV = m.G1
	mW = m.G0
	gh = 32
	an = mW - gh
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = ge
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = ch
	mX = m.G2
	jq = base.I64_extend_i32_u(mX+gh) << 32
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = jq | base.I64_extend_i32_u(an+8)
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = jq | base.I64_extend_i32_u(an+12)
	mY = m.G1
	Fn217(m, mY+1375, an+16, mV+533060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	mR = m.G1
	mS = m.G0
	gg = 32
	am = mS - gg
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = c3
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = cg
	mT = m.G2
	jp = base.I64_extend_i32_u(mT+gg) << 32
	*(*int64)(unsafe.Add(a, uint32(am)+24)) = jp | base.I64_extend_i32_u(am+8)
	*(*int64)(unsafe.Add(a, uint32(am)+16)) = jp | base.I64_extend_i32_u(am+12)
	mU = m.G1
	Fn217(m, mU+1375, am+16, mR+529192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	ch = gc & 2147483647
	goto bj
bi:
	mM = m.G1
	mN = m.G0
	gd = 32
	al = mN - gd
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = c3
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = eB
	mO = m.G2
	jo = base.I64_extend_i32_u(mO+gd) << 32
	*(*int64)(unsafe.Add(a, uint32(al)+24)) = jo | base.I64_extend_i32_u(al+8)
	*(*int64)(unsafe.Add(a, uint32(al)+16)) = jo | base.I64_extend_i32_u(al+12)
	mP = m.G1
	Fn217(m, mP+1375, al+16, mM+529208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(L) < uint32(ab) {
		goto bC
	}
	if L == ab {
		goto bD
	}
	di = L - ab
	oP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eU = oP + ab<<2
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	if dj != 255 {
		goto bE
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cn = oQ + 2
bF:
	if uint32(di) <= uint32(cn) {
		goto bG
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(eU+cn<<2)))
	if g0 <= -1 {
		goto bH
	}
	eV = cn + 1
	if uint32(di) <= uint32(eV) {
		goto bI
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(eU+eV<<2)))
	co = o4
bJ:
	g2 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(g2) <= uint32(co) {
		goto bK
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	g3 = *(*int32)(unsafe.Add(a, uint32(o9+co<<2)))
	if uint32(g) < uint32(g3) {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = co
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g - g3
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
az:
	eG = eF
	goto aA
aC:
	oL = m.G1
	oM = m.G0
	gW = 32
	aI = oM - gW
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = eF
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = eG
	oN = m.G2
	jP = base.I64_extend_i32_u(oN+gW) << 32
	*(*int64)(unsafe.Add(a, uint32(aI)+24)) = jP | base.I64_extend_i32_u(aI+8)
	*(*int64)(unsafe.Add(a, uint32(aI)+16)) = jP | base.I64_extend_i32_u(aI+12)
	oO = m.G1
	Fn217(m, oO+1375, aI+16, oL+518724)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bM:
	oH = m.G1
	oI = m.G0
	gV = 32
	aH = oI - gV
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = eS
	oJ = m.G2
	jO = base.I64_extend_i32_u(oJ+gV) << 32
	*(*int64)(unsafe.Add(a, uint32(aH)+24)) = jO | base.I64_extend_i32_u(aH+8)
	*(*int64)(unsafe.Add(a, uint32(aH)+16)) = jO | base.I64_extend_i32_u(aH+12)
	oK = m.G1
	Fn217(m, oK+1375, aH+16, oH+533012)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(np+ci))))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l1+44+nq))))
	bY = c9
bN:
	da = *(*int32)(unsafe.Add(a, uint32(bW+bY<<2)))
	switch da&255 + -254 {
	case 0:
		goto bO
	case 1:
		goto bP
	default:
	}
	R = bY + 2
	if uint32(c) < uint32(R) {
		goto bQ
	}
	S = int32(uint32(da)>>2)&63 + base.B2i32(da&3 != 0)
	bZ = c - R
	if uint32(bZ) < uint32(S) {
		goto bR
	}
	gB = 2
	eJ = S << (uint(gB) % 32)
	eK = bW + R<<(uint(gB)%32)
	gC = -1
bS:
	if eJ == 0 {
		goto j
	}
	cj = gC + 1
	db = *(*int32)(unsafe.Add(a, uint32(eK)))
	if bX == db&255 {
		goto bT
	}
	if bX == int32(uint32(db)>>8)&255 {
		goto bU
	}
	if bX == int32(uint32(db)>>16)&255 {
		goto bV
	}
	if bX != int32(uint32(db)>>24) {
		eJ = eJ + -4
		eK = eK + 4
		gC = cj
		goto bS
	}
	eL = S + R + cj<<2 + 3
	if uint32(eL) < uint32(c) {
		ck = eL
		goto d
	}
	nz = m.G1
	nA = m.G0
	gD = 32
	ax = nA - gD
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = eL
	nB = m.G2
	jz = base.I64_extend_i32_u(nB+gD) << 32
	*(*int64)(unsafe.Add(a, uint32(ax)+24)) = jz | base.I64_extend_i32_u(ax+8)
	*(*int64)(unsafe.Add(a, uint32(ax)+16)) = jz | base.I64_extend_i32_u(ax+12)
	nC = m.G1
	Fn217(m, nC+1375, ax+16, nz+532948)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	gT = eT
	goto aE
j:
	eS = bY + 1
	if uint32(c) <= uint32(eS) {
		goto bM
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bW+eS<<2)))
	if uint32(eT) < uint32(c) {
		bY = eT
		goto bN
	}
	goto bW
F:
	if uint32(dc) <= uint32(cl) {
		goto bX
	}
	gM = *(*int32)(unsafe.Add(a, uint32(eP+cl<<2)))
	if gM <= -1 {
		goto bY
	}
	eQ = cl + 1
	if uint32(dc) <= uint32(eQ) {
		goto bZ
	}
	on = *(*int32)(unsafe.Add(a, uint32(eP+eQ<<2)))
	cm = on
b0:
	gO = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(gO) <= uint32(cm) {
		goto b1
	}
	eR = ci + 1
	os = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	gP = *(*int32)(unsafe.Add(a, uint32(os+cm<<2)))
	if uint32(eR) < uint32(gP) {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = eR
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eR - gP
	goto a
b3:
	gL = 2
	cl = dd + int32(uint32(dd)>>(uint(gL)%32)) + base.B2i32(dd&3 != 0) + gL
	goto F
b4:
	gJ = 0
	oj = m.G1
	ok = m.G0
	gK = 32
	aB = ok - gK
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = gJ
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = gJ
	ol = m.G2
	jJ = base.I64_extend_i32_u(ol+gK) << 32
	*(*int64)(unsafe.Add(a, uint32(aB)+24)) = jJ | base.I64_extend_i32_u(aB+8)
	*(*int64)(unsafe.Add(a, uint32(aB)+16)) = jJ | base.I64_extend_i32_u(aB+12)
	om = m.G1
	Fn217(m, om+1375, aB+16, oj+529176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	dg = 0
	oa = m.G1
	dh = oa + 533028
	ob = m.G0
	q = ob - 32
	m.G0 = q
	if uint32(bZ) < uint32(dg) {
		goto b5
	}
	if uint32(bZ) < uint32(S) {
		goto b6
	}
	oc = m.G2
	d8 = base.I64_extend_i32_u(oc+32) << 32
	if uint32(dg) <= uint32(S) {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dg
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = S
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = d8 | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = d8 | base.I64_extend_i32_u(q+8)
	od = m.G1
	Fn217(m, od+1206, q+16, dh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	n1 = m.G1
	df = n1 + 533044
	n2 = m.G0
	p = n2 - 32
	m.G0 = p
	if uint32(c) < uint32(R) {
		goto b8
	}
	if uint32(c) < uint32(c) {
		goto b9
	}
	n3 = m.G2
	d7 = base.I64_extend_i32_u(n3+32) << 32
	if uint32(R) <= uint32(c) {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = d7 | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = d7 | base.I64_extend_i32_u(p+8)
	n4 = m.G1
	Fn217(m, n4+1206, p+16, df)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	nQ = *(*int32)(unsafe.Add(a, uint32(l1)+308))
	if uint32(nQ) < uint32(K) {
		goto cb
	}
	if K == 0 {
		goto cc
	}
	if uint32(K) <= uint32(gx) {
		goto cd
	}
cb:
	gI = ci + 1
	if gI != E {
		ci = gI
		c9 = K
		goto aB
	}
	goto A
d:
	nP = *(*int32)(unsafe.Add(a, uint32(bW+ck<<2)))
	K = nP
	goto G
bO:
	if bX != int32(uint32(da)>>8)&255 {
		goto j
	}
	eI = bY + 2
	if uint32(eI) < uint32(c) {
		ck = eI
		goto d
	}
	nv = m.G1
	nw = m.G0
	gA = 32
	aw = nw - gA
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = eI
	nx = m.G2
	jy = base.I64_extend_i32_u(nx+gA) << 32
	*(*int64)(unsafe.Add(a, uint32(aw)+24)) = jy | base.I64_extend_i32_u(aw+8)
	*(*int64)(unsafe.Add(a, uint32(aw)+16)) = jy | base.I64_extend_i32_u(aw+12)
	ny = m.G1
	Fn217(m, ny+1375, aw+16, nv+532932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	eH = bX + 2 + bY
	if uint32(c) <= uint32(eH) {
		goto ce
	}
	gy = *(*int32)(unsafe.Add(a, uint32(bW+eH<<2)))
	if gy != 1 {
		K = gy
		goto G
	}
	goto j
ce:
	nr = m.G1
	ns = m.G0
	gz = 32
	av = ns - gz
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = eH
	nt = m.G2
	jx = base.I64_extend_i32_u(nt+gz) << 32
	*(*int64)(unsafe.Add(a, uint32(av)+24)) = jx | base.I64_extend_i32_u(av+8)
	*(*int64)(unsafe.Add(a, uint32(av)+16)) = jx | base.I64_extend_i32_u(av+12)
	nu = m.G1
	Fn217(m, nu+1375, av+16, nr+532916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	gG = 2
	eO = S + R + cj<<(uint(gG)%32) + gG
	if uint32(eO) < uint32(c) {
		ck = eO
		goto d
	}
	nL = m.G1
	nM = m.G0
	gH = 32
	aA = nM - gH
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = eO
	nN = m.G2
	jC = base.I64_extend_i32_u(nN+gH) << 32
	*(*int64)(unsafe.Add(a, uint32(aA)+24)) = jC | base.I64_extend_i32_u(aA+8)
	*(*int64)(unsafe.Add(a, uint32(aA)+16)) = jC | base.I64_extend_i32_u(aA+12)
	nO = m.G1
	Fn217(m, nO+1375, aA+16, nL+532964)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	eN = S + R + cj<<2 + 1
	if uint32(eN) < uint32(c) {
		ck = eN
		goto d
	}
	nH = m.G1
	nI = m.G0
	gF = 32
	az = nI - gF
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = eN
	nJ = m.G2
	jB = base.I64_extend_i32_u(nJ+gF) << 32
	*(*int64)(unsafe.Add(a, uint32(az)+24)) = jB | base.I64_extend_i32_u(az+8)
	*(*int64)(unsafe.Add(a, uint32(az)+16)) = jB | base.I64_extend_i32_u(az+12)
	nK = m.G1
	Fn217(m, nK+1375, az+16, nH+532980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	eM = cj<<2 + (S + R)
	if uint32(eM) < uint32(c) {
		ck = eM
		goto d
	}
	nD = m.G1
	nE = m.G0
	gE = 32
	ay = nE - gE
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = eM
	nF = m.G2
	jA = base.I64_extend_i32_u(nF+gE) << 32
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = jA | base.I64_extend_i32_u(ay+8)
	*(*int64)(unsafe.Add(a, uint32(ay)+16)) = jA | base.I64_extend_i32_u(ay+12)
	nG = m.G1
	Fn217(m, nG+1375, ay+16, nD+532996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	if uint32(c) < uint32(K) {
		goto cf
	}
	if c == K {
		goto b4
	}
	dc = c - K
	eP = bW + K<<2
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(eP))))
	if dd != 255 {
		goto b3
	}
	nR = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cl = nR + 2
	goto F
cc:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
cf:
	nS = m.G1
	de = nS + 533076
	nT = m.G0
	o = nT - 32
	m.G0 = o
	if uint32(c) < uint32(K) {
		goto cg
	}
	if uint32(c) < uint32(c) {
		goto ch
	}
	nU = m.G2
	d6 = base.I64_extend_i32_u(nU+32) << 32
	if uint32(K) <= uint32(c) {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = d6 | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = d6 | base.I64_extend_i32_u(o+8)
	nV = m.G1
	Fn217(m, nV+1206, o+16, de)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = d6 | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = d6 | base.I64_extend_i32_u(o+8)
	n0 = m.G1
	Fn217(m, n0+1881, o+16, de)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	nY = m.G2
	jE = base.I64_extend_i32_u(nY+32) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = jE | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = jE | base.I64_extend_i32_u(o+8)
	nZ = m.G1
	Fn217(m, nZ+1881, o+16, de)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = c
	nW = m.G2
	jD = base.I64_extend_i32_u(nW+32) << 32
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = jD | base.I64_extend_i32_u(o+12)
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = jD | base.I64_extend_i32_u(o+8)
	nX = m.G1
	Fn217(m, nX+1824, o+16, de)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = d7 | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = d7 | base.I64_extend_i32_u(p+8)
	n9 = m.G1
	Fn217(m, n9+1881, p+16, df)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c
	n7 = m.G2
	jG = base.I64_extend_i32_u(n7+32) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = jG | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = jG | base.I64_extend_i32_u(p+8)
	n8 = m.G1
	Fn217(m, n8+1881, p+16, df)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c
	n5 = m.G2
	jF = base.I64_extend_i32_u(n5+32) << 32
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = jF | base.I64_extend_i32_u(p+12)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = jF | base.I64_extend_i32_u(p+8)
	n6 = m.G1
	Fn217(m, n6+1824, p+16, df)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bZ
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = d8 | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = d8 | base.I64_extend_i32_u(q+8)
	oi = m.G1
	Fn217(m, oi+1881, q+16, dh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bZ
	og = m.G2
	jI = base.I64_extend_i32_u(og+32) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = jI | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = jI | base.I64_extend_i32_u(q+8)
	oh = m.G1
	Fn217(m, oh+1881, q+16, dh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = dg
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bZ
	oe = m.G2
	jH = base.I64_extend_i32_u(oe+32) << 32
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = jH | base.I64_extend_i32_u(q+12)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = jH | base.I64_extend_i32_u(q+8)
	of = m.G1
	Fn217(m, of+1824, q+16, dh)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	gS = m.G1
	oB = m.G0
	aF = oB - 32
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = gS + 206488
	oC = 1
	*(*uint16)(unsafe.Add(a, uint32(aF)+28)) = uint16(oC)
	*(*int32)(unsafe.Add(a, uint32(aF)+24)) = gS + 527376
	*(*int32)(unsafe.Add(a, uint32(aF)+20)) = aF + 12
	Fn2771(m, aF+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	ox = m.G1
	oy = m.G0
	gR = 32
	aE = oy - gR
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = gO
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = cm
	oz = m.G2
	jM = base.I64_extend_i32_u(oz+gR) << 32
	*(*int64)(unsafe.Add(a, uint32(aE)+24)) = jM | base.I64_extend_i32_u(aE+8)
	*(*int64)(unsafe.Add(a, uint32(aE)+16)) = jM | base.I64_extend_i32_u(aE+12)
	oA = m.G1
	Fn217(m, oA+1375, aE+16, ox+533060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	ot = m.G1
	ou = m.G0
	gQ = 32
	aD = ou - gQ
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = dc
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = cl
	ov = m.G2
	jL = base.I64_extend_i32_u(ov+gQ) << 32
	*(*int64)(unsafe.Add(a, uint32(aD)+24)) = jL | base.I64_extend_i32_u(aD+8)
	*(*int64)(unsafe.Add(a, uint32(aD)+16)) = jL | base.I64_extend_i32_u(aD+12)
	ow = m.G1
	Fn217(m, ow+1375, aD+16, ot+529192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	cm = gM & 2147483647
	goto b0
bZ:
	oo = m.G1
	op = m.G0
	gN = 32
	aC = op - gN
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = dc
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = eQ
	oq = m.G2
	jK = base.I64_extend_i32_u(oq+gN) << 32
	*(*int64)(unsafe.Add(a, uint32(aC)+24)) = jK | base.I64_extend_i32_u(aC+8)
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = jK | base.I64_extend_i32_u(aC+12)
	or = m.G1
	Fn217(m, or+1375, aC+16, oo+529208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	gZ = 2
	cn = dj + int32(uint32(dj)>>(uint(gZ)%32)) + base.B2i32(dj&3 != 0) + gZ
	goto bF
bD:
	gX = 0
	o0 = m.G1
	o1 = m.G0
	gY = 32
	aJ = o1 - gY
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = gX
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = gX
	o2 = m.G2
	jS = base.I64_extend_i32_u(o2+gY) << 32
	*(*int64)(unsafe.Add(a, uint32(aJ)+24)) = jS | base.I64_extend_i32_u(aJ+8)
	*(*int64)(unsafe.Add(a, uint32(aJ)+16)) = jS | base.I64_extend_i32_u(aJ+12)
	o3 = m.G1
	Fn217(m, o3+1375, aJ+16, o0+529176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	oR = m.G1
	dk = oR + 533076
	oS = m.G0
	r = oS - 32
	m.G0 = r
	if uint32(L) < uint32(ab) {
		goto cj
	}
	if uint32(L) < uint32(L) {
		goto ck
	}
	oT = m.G2
	d9 = base.I64_extend_i32_u(oT+32) << 32
	if uint32(ab) <= uint32(L) {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = L
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = d9 | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = d9 | base.I64_extend_i32_u(r+8)
	oU = m.G1
	Fn217(m, oU+1206, r+16, dk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = L
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = d9 | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = d9 | base.I64_extend_i32_u(r+8)
	oZ = m.G1
	Fn217(m, oZ+1881, r+16, dk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = L
	oX = m.G2
	jR = base.I64_extend_i32_u(oX+32) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = jR | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = jR | base.I64_extend_i32_u(r+8)
	oY = m.G1
	Fn217(m, oY+1881, r+16, dk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = L
	oV = m.G2
	jQ = base.I64_extend_i32_u(oV+32) << 32
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = jQ | base.I64_extend_i32_u(r+12)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = jQ | base.I64_extend_i32_u(r+8)
	oW = m.G1
	Fn217(m, oW+1824, r+16, dk)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	g6 = m.G1
	pi = m.G0
	aN = pi - 32
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = g6 + 206488
	pj = 1
	*(*uint16)(unsafe.Add(a, uint32(aN)+28)) = uint16(pj)
	*(*int32)(unsafe.Add(a, uint32(aN)+24)) = g6 + 527376
	*(*int32)(unsafe.Add(a, uint32(aN)+20)) = aN + 12
	Fn2771(m, aN+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	pe = m.G1
	pf = m.G0
	g5 = 32
	aM = pf - g5
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = g2
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = co
	pg = m.G2
	jV = base.I64_extend_i32_u(pg+g5) << 32
	*(*int64)(unsafe.Add(a, uint32(aM)+24)) = jV | base.I64_extend_i32_u(aM+8)
	*(*int64)(unsafe.Add(a, uint32(aM)+16)) = jV | base.I64_extend_i32_u(aM+12)
	ph = m.G1
	Fn217(m, ph+1375, aM+16, pe+533060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	pa = m.G1
	pb = m.G0
	g4 = 32
	aL = pb - g4
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = di
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = cn
	pc = m.G2
	jU = base.I64_extend_i32_u(pc+g4) << 32
	*(*int64)(unsafe.Add(a, uint32(aL)+24)) = jU | base.I64_extend_i32_u(aL+8)
	*(*int64)(unsafe.Add(a, uint32(aL)+16)) = jU | base.I64_extend_i32_u(aL+12)
	pd = m.G1
	Fn217(m, pd+1375, aL+16, pa+529192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	co = g0 & 2147483647
	goto bJ
bI:
	o5 = m.G1
	o6 = m.G0
	g1 = 32
	aK = o6 - g1
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = di
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = eV
	o7 = m.G2
	jT = base.I64_extend_i32_u(o7+g1) << 32
	*(*int64)(unsafe.Add(a, uint32(aK)+24)) = jT | base.I64_extend_i32_u(aK+8)
	*(*int64)(unsafe.Add(a, uint32(aK)+16)) = jT | base.I64_extend_i32_u(aK+12)
	o8 = m.G1
	Fn217(m, o8+1375, aK+16, o5+529208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fi
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = fg
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fh
	*(*int32)(unsafe.Add(a, uint32(l0))) = fj
	goto a
cm:
	rb = m.G1
	rc = m.G0
	hG = 32
	a6 = rc - hG
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = cp
	rd = m.G2
	kk = base.I64_extend_i32_u(rd+hG) << 32
	*(*int64)(unsafe.Add(a, uint32(a6)+24)) = kk | base.I64_extend_i32_u(a6+8)
	*(*int64)(unsafe.Add(a, uint32(a6)+16)) = kk | base.I64_extend_i32_u(a6+12)
	re = m.G1
	Fn217(m, re+1375, a6+16, rb+529192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	q7 = m.G1
	q8 = m.G0
	hF = 32
	a5 = q8 - hF
	m.G0 = a5
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = hd
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = cq
	q9 = m.G2
	kj = base.I64_extend_i32_u(q9+hF) << 32
	*(*int64)(unsafe.Add(a, uint32(a5)+24)) = kj | base.I64_extend_i32_u(a5+8)
	*(*int64)(unsafe.Add(a, uint32(a5)+16)) = kj | base.I64_extend_i32_u(a5+12)
	ra = m.G1
	Fn217(m, ra+1375, a5+16, q7+533060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
co:
	hE = m.G1
	q5 = m.G0
	a4 = q5 - 32
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = hE + 206488
	q6 = 1
	*(*uint16)(unsafe.Add(a, uint32(a4)+28)) = uint16(q6)
	*(*int32)(unsafe.Add(a, uint32(a4)+24)) = hE + 527376
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = a4 + 12
	Fn2771(m, a4+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(N) < uint32(ac) {
		goto cp
	}
	if N == ac {
		goto cq
	}
	dl = N - ac
	pk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eW = pk + ac<<2
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(eW))))
	if dm != 255 {
		goto cr
	}
	pl = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cp = pl + 2
cs:
	if uint32(dl) <= uint32(cp) {
		goto cm
	}
	hb = *(*int32)(unsafe.Add(a, uint32(eW+cp<<2)))
	if hb <= -1 {
		goto ct
	}
	eX = cp + 1
	if uint32(dl) <= uint32(eX) {
		goto cu
	}
	pz = *(*int32)(unsafe.Add(a, uint32(eW+eX<<2)))
	cq = pz
cv:
	hd = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(hd) <= uint32(cq) {
		goto cn
	}
	pE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	he = *(*int32)(unsafe.Add(a, uint32(pE+cq<<2)))
	if uint32(g) < uint32(he) {
		goto co
	}
	eY = g - he
	eZ = cq
	e0 = 1
	goto ar
cr:
	ha = 2
	cp = dm + int32(uint32(dm)>>(uint(ha)%32)) + base.B2i32(dm&3 != 0) + ha
	goto cs
cq:
	g8 = 0
	pv = m.G1
	pw = m.G0
	g9 = 32
	aO = pw - g9
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = g8
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = g8
	px = m.G2
	jY = base.I64_extend_i32_u(px+g9) << 32
	*(*int64)(unsafe.Add(a, uint32(aO)+24)) = jY | base.I64_extend_i32_u(aO+8)
	*(*int64)(unsafe.Add(a, uint32(aO)+16)) = jY | base.I64_extend_i32_u(aO+12)
	py = m.G1
	Fn217(m, py+1375, aO+16, pv+529176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	pm = m.G1
	dn = pm + 533076
	pn = m.G0
	s = pn - 32
	m.G0 = s
	if uint32(N) < uint32(ac) {
		goto cw
	}
	if uint32(N) < uint32(N) {
		goto cx
	}
	po = m.G2
	ea = base.I64_extend_i32_u(po+32) << 32
	if uint32(ac) <= uint32(N) {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = N
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = ea | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = ea | base.I64_extend_i32_u(s+8)
	pp = m.G1
	Fn217(m, pp+1206, s+16, dn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = N
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = ea | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = ea | base.I64_extend_i32_u(s+8)
	pu = m.G1
	Fn217(m, pu+1881, s+16, dn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = N
	ps = m.G2
	jX = base.I64_extend_i32_u(ps+32) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = jX | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = jX | base.I64_extend_i32_u(s+8)
	pt = m.G1
	Fn217(m, pt+1881, s+16, dn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = N
	pq = m.G2
	jW = base.I64_extend_i32_u(pq+32) << 32
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = jW | base.I64_extend_i32_u(s+12)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = jW | base.I64_extend_i32_u(s+8)
	pr = m.G1
	Fn217(m, pr+1824, s+16, dn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	cq = hb & 2147483647
	goto cv
cu:
	pA = m.G1
	pB = m.G0
	hc = 32
	aP = pB - hc
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = dl
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = eX
	pC = m.G2
	jZ = base.I64_extend_i32_u(pC+hc) << 32
	*(*int64)(unsafe.Add(a, uint32(aP)+24)) = jZ | base.I64_extend_i32_u(aP+8)
	*(*int64)(unsafe.Add(a, uint32(aP)+16)) = jZ | base.I64_extend_i32_u(aP+12)
	pD = m.G1
	Fn217(m, pD+1375, aP+16, pA+529208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	e2 = e1
	goto at
av:
	q1 = m.G1
	q2 = m.G0
	hD = 32
	a3 = q2 - hD
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = e1
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = e2
	q3 = m.G2
	ki = base.I64_extend_i32_u(q3+hD) << 32
	*(*int64)(unsafe.Add(a, uint32(a3)+24)) = ki | base.I64_extend_i32_u(a3+8)
	*(*int64)(unsafe.Add(a, uint32(a3)+16)) = ki | base.I64_extend_i32_u(a3+12)
	q4 = m.G1
	Fn217(m, q4+1375, a3+16, q1+518724)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	qX = m.G1
	qY = m.G0
	hC = 32
	a2 = qY - hC
	m.G0 = a2
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = fe
	qZ = m.G2
	kh = base.I64_extend_i32_u(qZ+hC) << 32
	*(*int64)(unsafe.Add(a, uint32(a2)+24)) = kh | base.I64_extend_i32_u(a2+8)
	*(*int64)(unsafe.Add(a, uint32(a2)+16)) = kh | base.I64_extend_i32_u(a2+12)
	q0 = m.G1
	Fn217(m, q0+1375, a2+16, qX+533012)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(pF+cr))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+44+pG))))
	b2 = dp
cA:
	dt = *(*int32)(unsafe.Add(a, uint32(b0+b2<<2)))
	switch dt&255 + -254 {
	case 0:
		goto cB
	case 1:
		goto cC
	default:
	}
	T = b2 + 2
	if uint32(d) < uint32(T) {
		goto cD
	}
	U = int32(uint32(dt)>>2)&63 + base.B2i32(dt&3 != 0)
	b3 = d - T
	if uint32(b3) < uint32(U) {
		goto cE
	}
	hi = 2
	e5 = U << (uint(hi) % 32)
	e6 = b0 + T<<(uint(hi)%32)
	hj = -1
cF:
	if e5 == 0 {
		goto k
	}
	cs = hj + 1
	du = *(*int32)(unsafe.Add(a, uint32(e6)))
	if b1 == du&255 {
		goto cG
	}
	if b1 == int32(uint32(du)>>8)&255 {
		goto cH
	}
	if b1 == int32(uint32(du)>>16)&255 {
		goto cI
	}
	if b1 != int32(uint32(du)>>24) {
		e5 = e5 + -4
		e6 = e6 + 4
		hj = cs
		goto cF
	}
	e7 = U + T + cs<<2 + 3
	if uint32(e7) < uint32(d) {
		ct = e7
		goto e
	}
	pP = m.G1
	pQ = m.G0
	hk = 32
	aS = pQ - hk
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = e7
	pR = m.G2
	j2 = base.I64_extend_i32_u(pR+hk) << 32
	*(*int64)(unsafe.Add(a, uint32(aS)+24)) = j2 | base.I64_extend_i32_u(aS+8)
	*(*int64)(unsafe.Add(a, uint32(aS)+16)) = j2 | base.I64_extend_i32_u(aS+12)
	pS = m.G1
	Fn217(m, pS+1375, aS+16, pP+532948)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	hA = ff
	goto ax
k:
	fe = b2 + 1
	if uint32(d) <= uint32(fe) {
		goto cz
	}
	ff = *(*int32)(unsafe.Add(a, uint32(b0+fe<<2)))
	if uint32(ff) < uint32(d) {
		b2 = ff
		goto cA
	}
	goto cJ
l:
	hz = cr + 1
	if hz != E {
		do = dB
		dp = O
		dq = dC
		dr = dD
		cr = hz
		ds = dE
		goto au
	}
	fg = dB
	fh = dC
	fi = dD
	fj = dE
	goto h
H:
	if uint32(dv) <= uint32(cu) {
		goto cK
	}
	hs = *(*int32)(unsafe.Add(a, uint32(fb+cu<<2)))
	if hs <= -1 {
		goto cL
	}
	fc = cu + 1
	if uint32(dv) <= uint32(fc) {
		goto cM
	}
	qD = *(*int32)(unsafe.Add(a, uint32(fb+fc<<2)))
	cv = qD
cN:
	hu = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(hu) <= uint32(cv) {
		goto cO
	}
	fd = cr + 1
	qI = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	hv = *(*int32)(unsafe.Add(a, uint32(qI+cv<<2)))
	if uint32(fd) < uint32(hv) {
		goto cP
	}
	dB = fd
	dC = fd - hv
	dD = cv
	dE = 1
	goto l
cQ:
	hr = 2
	cu = dw + int32(uint32(dw)>>(uint(hr)%32)) + base.B2i32(dw&3 != 0) + hr
	goto H
cR:
	hp = 0
	qz = m.G1
	qA = m.G0
	hq = 32
	aW = qA - hq
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = hp
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = hp
	qB = m.G2
	kc = base.I64_extend_i32_u(qB+hq) << 32
	*(*int64)(unsafe.Add(a, uint32(aW)+24)) = kc | base.I64_extend_i32_u(aW+8)
	*(*int64)(unsafe.Add(a, uint32(aW)+16)) = kc | base.I64_extend_i32_u(aW+12)
	qC = m.G1
	Fn217(m, qC+1375, aW+16, qz+529176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	dz = 0
	qq = m.G1
	dA = qq + 533028
	qr = m.G0
	v = qr - 32
	m.G0 = v
	if uint32(b3) < uint32(dz) {
		goto cS
	}
	if uint32(b3) < uint32(U) {
		goto cT
	}
	qs = m.G2
	ed = base.I64_extend_i32_u(qs+32) << 32
	if uint32(dz) <= uint32(U) {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = U
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ed | base.I64_extend_i32_u(v+12)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ed | base.I64_extend_i32_u(v+8)
	qt = m.G1
	Fn217(m, qt+1206, v+16, dA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	qh = m.G1
	dy = qh + 533044
	qi = m.G0
	u = qi - 32
	m.G0 = u
	if uint32(d) < uint32(T) {
		goto cV
	}
	if uint32(d) < uint32(d) {
		goto cW
	}
	qj = m.G2
	ec = base.I64_extend_i32_u(qj+32) << 32
	if uint32(T) <= uint32(d) {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = ec | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = ec | base.I64_extend_i32_u(u+8)
	qk = m.G1
	Fn217(m, qk+1206, u+16, dy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	p6 = *(*int32)(unsafe.Add(a, uint32(l1)+308))
	if uint32(p6) < uint32(O) {
		dB = do
		dC = dq
		dD = dr
		dE = ds
		goto l
	}
	if O == 0 {
		fg = do
		fh = dq
		fi = dr
		fj = ds
		goto h
	}
	if uint32(g7) < uint32(O) {
		dB = do
		dC = dq
		dD = dr
		dE = ds
		goto l
	}
	if uint32(d) < uint32(O) {
		goto cY
	}
	if d == O {
		goto cR
	}
	dv = d - O
	fb = b0 + O<<2
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if dw != 255 {
		goto cQ
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cu = p7 + 2
	goto H
e:
	p5 = *(*int32)(unsafe.Add(a, uint32(b0+ct<<2)))
	O = p5
	goto I
cB:
	if b1 != int32(uint32(dt)>>8)&255 {
		goto k
	}
	e4 = b2 + 2
	if uint32(e4) < uint32(d) {
		ct = e4
		goto e
	}
	pL = m.G1
	pM = m.G0
	hh = 32
	aR = pM - hh
	m.G0 = aR
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = e4
	pN = m.G2
	j1 = base.I64_extend_i32_u(pN+hh) << 32
	*(*int64)(unsafe.Add(a, uint32(aR)+24)) = j1 | base.I64_extend_i32_u(aR+8)
	*(*int64)(unsafe.Add(a, uint32(aR)+16)) = j1 | base.I64_extend_i32_u(aR+12)
	pO = m.G1
	Fn217(m, pO+1375, aR+16, pL+532932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	e3 = b1 + 2 + b2
	if uint32(d) <= uint32(e3) {
		goto cZ
	}
	hf = *(*int32)(unsafe.Add(a, uint32(b0+e3<<2)))
	if hf != 1 {
		O = hf
		goto I
	}
	goto k
cZ:
	pH = m.G1
	pI = m.G0
	hg = 32
	aQ = pI - hg
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = e3
	pJ = m.G2
	j0 = base.I64_extend_i32_u(pJ+hg) << 32
	*(*int64)(unsafe.Add(a, uint32(aQ)+24)) = j0 | base.I64_extend_i32_u(aQ+8)
	*(*int64)(unsafe.Add(a, uint32(aQ)+16)) = j0 | base.I64_extend_i32_u(aQ+12)
	pK = m.G1
	Fn217(m, pK+1375, aQ+16, pH+532916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	hn = 2
	fa = U + T + cs<<(uint(hn)%32) + hn
	if uint32(fa) < uint32(d) {
		ct = fa
		goto e
	}
	p1 = m.G1
	p2 = m.G0
	ho = 32
	aV = p2 - ho
	m.G0 = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = fa
	p3 = m.G2
	j5 = base.I64_extend_i32_u(p3+ho) << 32
	*(*int64)(unsafe.Add(a, uint32(aV)+24)) = j5 | base.I64_extend_i32_u(aV+8)
	*(*int64)(unsafe.Add(a, uint32(aV)+16)) = j5 | base.I64_extend_i32_u(aV+12)
	p4 = m.G1
	Fn217(m, p4+1375, aV+16, p1+532964)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	e9 = U + T + cs<<2 + 1
	if uint32(e9) < uint32(d) {
		ct = e9
		goto e
	}
	pX = m.G1
	pY = m.G0
	hm = 32
	aU = pY - hm
	m.G0 = aU
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = e9
	pZ = m.G2
	j4 = base.I64_extend_i32_u(pZ+hm) << 32
	*(*int64)(unsafe.Add(a, uint32(aU)+24)) = j4 | base.I64_extend_i32_u(aU+8)
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = j4 | base.I64_extend_i32_u(aU+12)
	p0 = m.G1
	Fn217(m, p0+1375, aU+16, pX+532980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	e8 = cs<<2 + (U + T)
	if uint32(e8) < uint32(d) {
		ct = e8
		goto e
	}
	pT = m.G1
	pU = m.G0
	hl = 32
	aT = pU - hl
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = e8
	pV = m.G2
	j3 = base.I64_extend_i32_u(pV+hl) << 32
	*(*int64)(unsafe.Add(a, uint32(aT)+24)) = j3 | base.I64_extend_i32_u(aT+8)
	*(*int64)(unsafe.Add(a, uint32(aT)+16)) = j3 | base.I64_extend_i32_u(aT+12)
	pW = m.G1
	Fn217(m, pW+1375, aT+16, pT+532996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	p8 = m.G1
	dx = p8 + 533076
	p9 = m.G0
	t = p9 - 32
	m.G0 = t
	if uint32(d) < uint32(O) {
		goto c0
	}
	if uint32(d) < uint32(d) {
		goto c1
	}
	qa = m.G2
	eb = base.I64_extend_i32_u(qa+32) << 32
	if uint32(O) <= uint32(d) {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = eb | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = eb | base.I64_extend_i32_u(t+8)
	qb = m.G1
	Fn217(m, qb+1206, t+16, dx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = eb | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = eb | base.I64_extend_i32_u(t+8)
	qg = m.G1
	Fn217(m, qg+1881, t+16, dx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = d
	qe = m.G2
	j7 = base.I64_extend_i32_u(qe+32) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = j7 | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = j7 | base.I64_extend_i32_u(t+8)
	qf = m.G1
	Fn217(m, qf+1881, t+16, dx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c0:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = d
	qc = m.G2
	j6 = base.I64_extend_i32_u(qc+32) << 32
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = j6 | base.I64_extend_i32_u(t+12)
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = j6 | base.I64_extend_i32_u(t+8)
	qd = m.G1
	Fn217(m, qd+1824, t+16, dx)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = ec | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = ec | base.I64_extend_i32_u(u+8)
	qp = m.G1
	Fn217(m, qp+1881, u+16, dy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	qn = m.G2
	j9 = base.I64_extend_i32_u(qn+32) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = j9 | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = j9 | base.I64_extend_i32_u(u+8)
	qo = m.G1
	Fn217(m, qo+1881, u+16, dy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	ql = m.G2
	j8 = base.I64_extend_i32_u(ql+32) << 32
	*(*int64)(unsafe.Add(a, uint32(u)+24)) = j8 | base.I64_extend_i32_u(u+12)
	*(*int64)(unsafe.Add(a, uint32(u)+16)) = j8 | base.I64_extend_i32_u(u+8)
	qm = m.G1
	Fn217(m, qm+1824, u+16, dy)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = b3
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ed | base.I64_extend_i32_u(v+12)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ed | base.I64_extend_i32_u(v+8)
	qy = m.G1
	Fn217(m, qy+1881, v+16, dA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = b3
	qw = m.G2
	kb = base.I64_extend_i32_u(qw+32) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = kb | base.I64_extend_i32_u(v+12)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = kb | base.I64_extend_i32_u(v+8)
	qx = m.G1
	Fn217(m, qx+1881, v+16, dA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = b3
	qu = m.G2
	ka = base.I64_extend_i32_u(qu+32) << 32
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = ka | base.I64_extend_i32_u(v+12)
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = ka | base.I64_extend_i32_u(v+8)
	qv = m.G1
	Fn217(m, qv+1824, v+16, dA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	qP = m.G1
	qQ = m.G0
	hy = 32
	a0 = qQ - hy
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = hu
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = cv
	qR = m.G2
	kf = base.I64_extend_i32_u(qR+hy) << 32
	*(*int64)(unsafe.Add(a, uint32(a0)+24)) = kf | base.I64_extend_i32_u(a0+8)
	*(*int64)(unsafe.Add(a, uint32(a0)+16)) = kf | base.I64_extend_i32_u(a0+12)
	qS = m.G1
	Fn217(m, qS+1375, a0+16, qP+533060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	qL = m.G1
	qM = m.G0
	hx = 32
	aZ = qM - hx
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = dv
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = cu
	qN = m.G2
	ke = base.I64_extend_i32_u(qN+hx) << 32
	*(*int64)(unsafe.Add(a, uint32(aZ)+24)) = ke | base.I64_extend_i32_u(aZ+8)
	*(*int64)(unsafe.Add(a, uint32(aZ)+16)) = ke | base.I64_extend_i32_u(aZ+12)
	qO = m.G1
	Fn217(m, qO+1375, aZ+16, qL+529192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cL:
	cv = hs & 2147483647
	goto cN
cM:
	qE = m.G1
	qF = m.G0
	ht = 32
	aX = qF - ht
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = dv
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = fc
	qG = m.G2
	kd = base.I64_extend_i32_u(qG+ht) << 32
	*(*int64)(unsafe.Add(a, uint32(aX)+24)) = kd | base.I64_extend_i32_u(aX+8)
	*(*int64)(unsafe.Add(a, uint32(aX)+16)) = kd | base.I64_extend_i32_u(aX+12)
	qH = m.G1
	Fn217(m, qH+1375, aX+16, qE+529208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cP:
	hw = m.G1
	qJ = m.G0
	aY = qJ - 32
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = hw + 206488
	qK = 1
	*(*uint16)(unsafe.Add(a, uint32(aY)+28)) = uint16(qK)
	*(*int32)(unsafe.Add(a, uint32(aY)+24)) = hw + 527376
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = aY + 12
	Fn2771(m, aY+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
an:
	hN = m.G1
	ru = m.G0
	ba = ru - 32
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = hN + 206488
	rv = 1
	*(*uint16)(unsafe.Add(a, uint32(ba)+28)) = uint16(rv)
	*(*int32)(unsafe.Add(a, uint32(ba)+24)) = hN + 527376
	*(*int32)(unsafe.Add(a, uint32(ba)+20)) = ba + 12
	Fn2771(m, ba+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
am:
	rq = m.G1
	rr = m.G0
	hM = 32
	a9 = rr - hM
	m.G0 = a9
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = hJ
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = cx
	rs = m.G2
	kn = base.I64_extend_i32_u(rs+hM) << 32
	*(*int64)(unsafe.Add(a, uint32(a9)+24)) = kn | base.I64_extend_i32_u(a9+8)
	*(*int64)(unsafe.Add(a, uint32(a9)+16)) = kn | base.I64_extend_i32_u(a9+12)
	rt = m.G1
	Fn217(m, rt+1375, a9+16, rq+533060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	rm = m.G1
	rn = m.G0
	hL = 32
	a8 = rn - hL
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = cw
	ro = m.G2
	km = base.I64_extend_i32_u(ro+hL) << 32
	*(*int64)(unsafe.Add(a, uint32(a8)+24)) = km | base.I64_extend_i32_u(a8+8)
	*(*int64)(unsafe.Add(a, uint32(a8)+16)) = km | base.I64_extend_i32_u(a8+12)
	rp = m.G1
	Fn217(m, rp+1375, a8+16, rm+529192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cx = hH & 2147483647
	goto al
ak:
	rh = m.G1
	ri = m.G0
	hI = 32
	a7 = ri - hI
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = cW
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = fk
	rj = m.G2
	kl = base.I64_extend_i32_u(rj+hI) << 32
	*(*int64)(unsafe.Add(a, uint32(a7)+24)) = kl | base.I64_extend_i32_u(a7+8)
	*(*int64)(unsafe.Add(a, uint32(a7)+16)) = kl | base.I64_extend_i32_u(a7+12)
	rk = m.G1
	Fn217(m, rk+1375, a7+16, rh+529208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cz = hO & 2147483647
	goto ah
ag:
	rx = m.G1
	ry = m.G0
	hP = 32
	bb = ry - hP
	m.G0 = bb
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = fl
	rz = m.G2
	ko = base.I64_extend_i32_u(rz+hP) << 32
	*(*int64)(unsafe.Add(a, uint32(bb)+24)) = ko | base.I64_extend_i32_u(bb+8)
	*(*int64)(unsafe.Add(a, uint32(bb)+16)) = ko | base.I64_extend_i32_u(bb+12)
	rA = m.G1
	Fn217(m, rA+1375, bb+16, rx+529208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	V = rD
	hZ = g
	b4 = Y
	h0 = hS
	h1 = hT
	h2 = hU
m:
	if uint32(E) <= uint32(V) {
		goto u
	}
	if uint32(dF) <= uint32(V) {
		goto c4
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(b4) < uint32(e) {
		goto c5
	}
	iq = b4
c6:
	sV = m.G1
	sW = m.G0
	ir = 32
	bn = sW - ir
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(bn)+8)) = iq
	sX = m.G2
	kF = base.I64_extend_i32_u(sX+ir) << 32
	*(*int64)(unsafe.Add(a, uint32(bn)+24)) = kF | base.I64_extend_i32_u(bn+8)
	*(*int64)(unsafe.Add(a, uint32(bn)+16)) = kF | base.I64_extend_i32_u(bn+12)
	sY = m.G1
	Fn217(m, sY+1375, bn+16, sV+532900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	rE = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = rE
	uV = *(*int64)(unsafe.Add(a, uint32(C)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = uV
	goto T
S:
	rD = *(*int32)(unsafe.Add(a, uint32(C)+4))
	goto c3
c4:
	s3 = m.G1
	s4 = m.G0
	it = 32
	bp = s4 - it
	m.G0 = bp
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = dF
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = V
	s5 = m.G2
	kH = base.I64_extend_i32_u(s5+it) << 32
	*(*int64)(unsafe.Add(a, uint32(bp)+24)) = kH | base.I64_extend_i32_u(bp+8)
	*(*int64)(unsafe.Add(a, uint32(bp)+16)) = kH | base.I64_extend_i32_u(bp+12)
	s6 = m.G1
	Fn217(m, s6+1375, bp+16, s3+518724)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	sZ = m.G1
	s0 = m.G0
	is = 32
	bo = s0 - is
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = fx
	s1 = m.G2
	kG = base.I64_extend_i32_u(s1+is) << 32
	*(*int64)(unsafe.Add(a, uint32(bo)+24)) = kG | base.I64_extend_i32_u(bo+8)
	*(*int64)(unsafe.Add(a, uint32(bo)+16)) = kG | base.I64_extend_i32_u(bo+12)
	s2 = m.G1
	Fn217(m, s2+1375, bo+16, sZ+533012)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	rF = int32(*(*uint8)(unsafe.Add(a, uint32(fm+V))))
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1+44+rF))))
	b7 = b4
c8:
	dG = *(*int32)(unsafe.Add(a, uint32(b5+b7<<2)))
	switch dG&255 + -254 {
	case 0:
		goto c9
	case 1:
		goto da
	default:
	}
	W = b7 + 2
	if uint32(e) < uint32(W) {
		goto db
	}
	X = int32(uint32(dG)>>2)&63 + base.B2i32(dG&3 != 0)
	b8 = e - W
	if uint32(b8) < uint32(X) {
		goto dc
	}
	h6 = 2
	fp = X << (uint(h6) % 32)
	fq = b5 + W<<(uint(h6)%32)
	h7 = -1
dd:
	if fp == 0 {
		goto n
	}
	cA = h7 + 1
	dH = *(*int32)(unsafe.Add(a, uint32(fq)))
	if b6 == dH&255 {
		goto de
	}
	if b6 == int32(uint32(dH)>>8)&255 {
		goto df
	}
	if b6 == int32(uint32(dH)>>16)&255 {
		goto dg
	}
	if b6 != int32(uint32(dH)>>24) {
		fp = fp + -4
		fq = fq + 4
		h7 = cA
		goto dd
	}
	fr = X + W + cA<<2 + 3
	if uint32(fr) < uint32(e) {
		cB = fr
		goto f
	}
	rO = m.G1
	rP = m.G0
	h8 = 32
	be = rP - h8
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = fr
	rQ = m.G2
	kr = base.I64_extend_i32_u(rQ+h8) << 32
	*(*int64)(unsafe.Add(a, uint32(be)+24)) = kr | base.I64_extend_i32_u(be+8)
	*(*int64)(unsafe.Add(a, uint32(be)+16)) = kr | base.I64_extend_i32_u(be+12)
	rR = m.G1
	Fn217(m, rR+1375, be+16, rO+532948)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	iq = fy
	goto c6
n:
	fx = b7 + 1
	if uint32(e) <= uint32(fx) {
		goto c7
	}
	fy = *(*int32)(unsafe.Add(a, uint32(b5+fx<<2)))
	if uint32(fy) < uint32(e) {
		b7 = fy
		goto c8
	}
	goto dh
J:
	dN = e - D
	if uint32(dN) <= uint32(cC) {
		goto di
	}
	ii = *(*int32)(unsafe.Add(a, uint32(fv+cC<<2)))
	if ii <= -1 {
		goto dj
	}
	fw = cC + 1
	if uint32(dN) <= uint32(fw) {
		goto dk
	}
	sF = *(*int32)(unsafe.Add(a, uint32(fv+fw<<2)))
	cD = sF
dl:
	ik = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(ik) <= uint32(cD) {
		goto dm
	}
	il = 1
	dO = V + il
	sK = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	im = *(*int32)(unsafe.Add(a, uint32(sK+cD<<2)))
	if uint32(im) <= uint32(dO) {
		V = dO
		hZ = dO
		b4 = D
		h0 = il
		h1 = cD
		h2 = dO - im
		goto m
	}
	in = m.G1
	sL = m.G0
	bk = sL - 32
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = in + 206488
	sM = 1
	*(*uint16)(unsafe.Add(a, uint32(bk)+28)) = uint16(sM)
	*(*int32)(unsafe.Add(a, uint32(bk)+24)) = in + 527376
	*(*int32)(unsafe.Add(a, uint32(bk)+20)) = bk + 12
	Fn2771(m, bk+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	ih = 2
	cC = dI + int32(uint32(dI)>>(uint(ih)%32)) + base.B2i32(dI&3 != 0) + ih
	goto J
do:
	ie = 0
	sB = m.G1
	sC = m.G0
	ig = 32
	bi = sC - ig
	m.G0 = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = ie
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = ie
	sD = m.G2
	kB = base.I64_extend_i32_u(sD+ig) << 32
	*(*int64)(unsafe.Add(a, uint32(bi)+24)) = kB | base.I64_extend_i32_u(bi+8)
	*(*int64)(unsafe.Add(a, uint32(bi)+16)) = kB | base.I64_extend_i32_u(bi+12)
	sE = m.G1
	Fn217(m, sE+1375, bi+16, sB+529176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
K:
	V = V + 1
	b4 = D
	goto m
dc:
	dL = 0
	ss = m.G1
	dM = ss + 533028
	st = m.G0
	y = st - 32
	m.G0 = y
	if uint32(b8) < uint32(dL) {
		goto dp
	}
	if uint32(b8) < uint32(X) {
		goto dq
	}
	su = m.G2
	eg = base.I64_extend_i32_u(su+32) << 32
	if uint32(dL) <= uint32(X) {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = X
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = eg | base.I64_extend_i32_u(y+12)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = eg | base.I64_extend_i32_u(y+8)
	sv = m.G1
	Fn217(m, sv+1206, y+16, dM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
db:
	sj = m.G1
	dK = sj + 533044
	sk = m.G0
	x = sk - 32
	m.G0 = x
	if uint32(e) < uint32(W) {
		goto ds
	}
	if uint32(e) < uint32(e) {
		goto dt
	}
	sl = m.G2
	ef = base.I64_extend_i32_u(sl+32) << 32
	if uint32(W) <= uint32(e) {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = ef | base.I64_extend_i32_u(x+12)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = ef | base.I64_extend_i32_u(x+8)
	sm = m.G1
	Fn217(m, sm+1206, x+16, dK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	r5 = *(*int32)(unsafe.Add(a, uint32(l1)+308))
	if uint32(r5) < uint32(D) {
		goto K
	}
	if D == 0 {
		goto u
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(l1)+312))
	if uint32(r6) < uint32(D) {
		goto dv
	}
	if uint32(e) < uint32(D) {
		goto dw
	}
	if e == D {
		goto do
	}
	fv = b5 + D<<2
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	if dI != 255 {
		goto dn
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cC = r7 + 2
	goto J
f:
	r4 = *(*int32)(unsafe.Add(a, uint32(b5+cB<<2)))
	D = r4
	goto L
c9:
	if b6 != int32(uint32(dG)>>8)&255 {
		goto n
	}
	fo = b7 + 2
	if uint32(fo) < uint32(e) {
		cB = fo
		goto f
	}
	rK = m.G1
	rL = m.G0
	h5 = 32
	bd = rL - h5
	m.G0 = bd
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = fo
	rM = m.G2
	kq = base.I64_extend_i32_u(rM+h5) << 32
	*(*int64)(unsafe.Add(a, uint32(bd)+24)) = kq | base.I64_extend_i32_u(bd+8)
	*(*int64)(unsafe.Add(a, uint32(bd)+16)) = kq | base.I64_extend_i32_u(bd+12)
	rN = m.G1
	Fn217(m, rN+1375, bd+16, rK+532932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
da:
	fn = b6 + 2 + b7
	if uint32(e) <= uint32(fn) {
		goto dx
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b5+fn<<2)))
	if h3 != 1 {
		D = h3
		goto L
	}
	goto n
dx:
	rG = m.G1
	rH = m.G0
	h4 = 32
	bc = rH - h4
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(bc)+8)) = fn
	rI = m.G2
	kp = base.I64_extend_i32_u(rI+h4) << 32
	*(*int64)(unsafe.Add(a, uint32(bc)+24)) = kp | base.I64_extend_i32_u(bc+8)
	*(*int64)(unsafe.Add(a, uint32(bc)+16)) = kp | base.I64_extend_i32_u(bc+12)
	rJ = m.G1
	Fn217(m, rJ+1375, bc+16, rG+532916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	ib = 2
	fu = X + W + cA<<(uint(ib)%32) + ib
	if uint32(fu) < uint32(e) {
		cB = fu
		goto f
	}
	r0 = m.G1
	r1 = m.G0
	ic = 32
	bh = r1 - ic
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = fu
	r2 = m.G2
	ku = base.I64_extend_i32_u(r2+ic) << 32
	*(*int64)(unsafe.Add(a, uint32(bh)+24)) = ku | base.I64_extend_i32_u(bh+8)
	*(*int64)(unsafe.Add(a, uint32(bh)+16)) = ku | base.I64_extend_i32_u(bh+12)
	r3 = m.G1
	Fn217(m, r3+1375, bh+16, r0+532964)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
df:
	ft = X + W + cA<<2 + 1
	if uint32(ft) < uint32(e) {
		cB = ft
		goto f
	}
	rW = m.G1
	rX = m.G0
	ia = 32
	bg = rX - ia
	m.G0 = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(bg)+8)) = ft
	rY = m.G2
	kt = base.I64_extend_i32_u(rY+ia) << 32
	*(*int64)(unsafe.Add(a, uint32(bg)+24)) = kt | base.I64_extend_i32_u(bg+8)
	*(*int64)(unsafe.Add(a, uint32(bg)+16)) = kt | base.I64_extend_i32_u(bg+12)
	rZ = m.G1
	Fn217(m, rZ+1375, bg+16, rW+532980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
de:
	fs = cA<<2 + (X + W)
	if uint32(fs) < uint32(e) {
		cB = fs
		goto f
	}
	rS = m.G1
	rT = m.G0
	h9 = 32
	bf = rT - h9
	m.G0 = bf
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = fs
	rU = m.G2
	ks = base.I64_extend_i32_u(rU+h9) << 32
	*(*int64)(unsafe.Add(a, uint32(bf)+24)) = ks | base.I64_extend_i32_u(bf+8)
	*(*int64)(unsafe.Add(a, uint32(bf)+16)) = ks | base.I64_extend_i32_u(bf+12)
	rV = m.G1
	Fn217(m, rV+1375, bf+16, rS+532996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	sh = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.T0[hX].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, C, sh+hW+8, fm, dF, V, E)
	a = m.M
	si = *(*int32)(unsafe.Add(a, uint32(C)))
	if si != 0 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
dw:
	r8 = m.G1
	dJ = r8 + 533076
	r9 = m.G0
	w = r9 - 32
	m.G0 = w
	if uint32(e) < uint32(D) {
		goto dz
	}
	if uint32(e) < uint32(e) {
		goto dA
	}
	sa = m.G2
	ee = base.I64_extend_i32_u(sa+32) << 32
	if uint32(D) <= uint32(e) {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = ee | base.I64_extend_i32_u(w+12)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = ee | base.I64_extend_i32_u(w+8)
	sb = m.G1
	Fn217(m, sb+1206, w+16, dJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dB:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = ee | base.I64_extend_i32_u(w+12)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = ee | base.I64_extend_i32_u(w+8)
	sg = m.G1
	Fn217(m, sg+1881, w+16, dJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = e
	se = m.G2
	kw = base.I64_extend_i32_u(se+32) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = kw | base.I64_extend_i32_u(w+12)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = kw | base.I64_extend_i32_u(w+8)
	sf = m.G1
	Fn217(m, sf+1881, w+16, dJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = e
	sc = m.G2
	kv = base.I64_extend_i32_u(sc+32) << 32
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = kv | base.I64_extend_i32_u(w+12)
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = kv | base.I64_extend_i32_u(w+8)
	sd = m.G1
	Fn217(m, sd+1824, w+16, dJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	id = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if uint32(id) <= uint32(V) {
		goto K
	}
	V = id
	b4 = D
	goto m
du:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = ef | base.I64_extend_i32_u(x+12)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = ef | base.I64_extend_i32_u(x+8)
	sr = m.G1
	Fn217(m, sr+1881, x+16, dK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = e
	sp = m.G2
	ky = base.I64_extend_i32_u(sp+32) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = ky | base.I64_extend_i32_u(x+12)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = ky | base.I64_extend_i32_u(x+8)
	sq = m.G1
	Fn217(m, sq+1881, x+16, dK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ds:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = e
	sn = m.G2
	kx = base.I64_extend_i32_u(sn+32) << 32
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = kx | base.I64_extend_i32_u(x+12)
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = kx | base.I64_extend_i32_u(x+8)
	so = m.G1
	Fn217(m, so+1824, x+16, dK)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = b8
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = eg | base.I64_extend_i32_u(y+12)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = eg | base.I64_extend_i32_u(y+8)
	sA = m.G1
	Fn217(m, sA+1881, y+16, dM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = b8
	sy = m.G2
	kA = base.I64_extend_i32_u(sy+32) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = kA | base.I64_extend_i32_u(y+12)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = kA | base.I64_extend_i32_u(y+8)
	sz = m.G1
	Fn217(m, sz+1881, y+16, dM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = dL
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = b8
	sw = m.G2
	kz = base.I64_extend_i32_u(sw+32) << 32
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = kz | base.I64_extend_i32_u(y+12)
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = kz | base.I64_extend_i32_u(y+8)
	sx = m.G1
	Fn217(m, sx+1824, y+16, dM)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	sR = m.G1
	sS = m.G0
	ip = 32
	bm = sS - ip
	m.G0 = bm
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = ik
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = cD
	sT = m.G2
	kE = base.I64_extend_i32_u(sT+ip) << 32
	*(*int64)(unsafe.Add(a, uint32(bm)+24)) = kE | base.I64_extend_i32_u(bm+8)
	*(*int64)(unsafe.Add(a, uint32(bm)+16)) = kE | base.I64_extend_i32_u(bm+12)
	sU = m.G1
	Fn217(m, sU+1375, bm+16, sR+533060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
di:
	sN = m.G1
	sO = m.G0
	io = 32
	bl = sO - io
	m.G0 = bl
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = dN
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = cC
	sP = m.G2
	kD = base.I64_extend_i32_u(sP+io) << 32
	*(*int64)(unsafe.Add(a, uint32(bl)+24)) = kD | base.I64_extend_i32_u(bl+8)
	*(*int64)(unsafe.Add(a, uint32(bl)+16)) = kD | base.I64_extend_i32_u(bl+12)
	sQ = m.G1
	Fn217(m, sQ+1375, bl+16, sN+529192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dj:
	cD = ii & 2147483647
	goto dl
dk:
	sG = m.G1
	sH = m.G0
	ij = 32
	bj = sH - ij
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = dN
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = fw
	sI = m.G2
	kC = base.I64_extend_i32_u(sI+ij) << 32
	*(*int64)(unsafe.Add(a, uint32(bj)+24)) = kC | base.I64_extend_i32_u(bj+8)
	*(*int64)(unsafe.Add(a, uint32(bj)+16)) = kC | base.I64_extend_i32_u(bj+12)
	sJ = m.G1
	Fn217(m, sJ+1375, bj+16, sG+529208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	b9 = ix & 2147483647
	goto ab
aa:
	ti = m.G1
	tj = m.G0
	iy = 32
	bt = tj - iy
	m.G0 = bt
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = cQ
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = fz
	tk = m.G2
	kK = base.I64_extend_i32_u(tk+iy) << 32
	*(*int64)(unsafe.Add(a, uint32(bt)+24)) = kK | base.I64_extend_i32_u(bt+8)
	*(*int64)(unsafe.Add(a, uint32(bt)+16)) = kK | base.I64_extend_i32_u(bt+12)
	tl = m.G1
	Fn217(m, tl+1375, bt+16, ti+529208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	fD = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(g) < uint32(fD) {
		goto dC
	}
	fE = g
dD:
	tn = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	bM = Z
	bN = fA
	cF = g
	bO = fB
	bP = fC
	bQ = g
dE:
	if cF == fE {
		goto dF
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(f) <= uint32(bM) {
		goto dG
	}
	to = int32(*(*uint8)(unsafe.Add(a, uint32(tn+cF))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1+44+to))))
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(cb+bM<<2)))
	switch dP&255 + -254 {
	case 0:
		goto dH
	case 1:
		goto dI
	default:
	}
	bx = bM + 2
	if uint32(f) < uint32(bx) {
		goto dJ
	}
	by = int32(uint32(dP)>>2)&63 + base.B2i32(dP&3 != 0)
	cc = f - bx
	if uint32(cc) < uint32(by) {
		goto dK
	}
	dQ = by + bx
	iI = 2
	fH = by << (uint(iI) % 32)
	fI = cb + bx<<(uint(iI)%32)
	iJ = -1
dL:
	if fH == 0 {
		cM = bN
		cN = bO
		cO = bP
		cP = bQ
		goto b
	}
	cG = iJ + 1
	dR = *(*int32)(unsafe.Add(a, uint32(fI)))
	if ca == dR&255 {
		goto dM
	}
	if ca == int32(uint32(dR)>>8)&255 {
		goto dN
	}
	if ca == int32(uint32(dR)>>16)&255 {
		goto dO
	}
	if ca != int32(uint32(dR)>>24) {
		fH = fH + -4
		fI = fI + 4
		iJ = cG
		goto dL
	}
	fJ = dQ + cG<<2 + 3
	if uint32(fJ) < uint32(f) {
		dS = fJ
		goto g
	}
	tC = m.G1
	tD = m.G0
	iK = 32
	bz = tD - iK
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = fJ
	tE = m.G2
	kO = base.I64_extend_i32_u(tE+iK) << 32
	*(*int64)(unsafe.Add(a, uint32(bz)+24)) = kO | base.I64_extend_i32_u(bz+8)
	*(*int64)(unsafe.Add(a, uint32(bz)+16)) = kO | base.I64_extend_i32_u(bz+12)
	tF = m.G1
	Fn217(m, tF+1375, bz+16, tC+532948)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	fE = fD
	goto dD
dP:
	i1 = m.G1
	uI = m.G0
	bI = uI - 32
	m.G0 = bI
	*(*int32)(unsafe.Add(a, uint32(bI)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = i1 + 206488
	uJ = 1
	*(*uint16)(unsafe.Add(a, uint32(bI)+28)) = uint16(uJ)
	*(*int32)(unsafe.Add(a, uint32(bI)+24)) = i1 + 527376
	*(*int32)(unsafe.Add(a, uint32(bI)+20)) = bI + 12
	Fn2771(m, bI+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	uE = m.G1
	uF = m.G0
	i0 = 32
	bH = uF - i0
	m.G0 = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = iV
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = cd
	uG = m.G2
	k2 = base.I64_extend_i32_u(uG+i0) << 32
	*(*int64)(unsafe.Add(a, uint32(bH)+24)) = k2 | base.I64_extend_i32_u(bH+8)
	*(*int64)(unsafe.Add(a, uint32(bH)+16)) = k2 | base.I64_extend_i32_u(bH+12)
	uH = m.G1
	Fn217(m, uH+1375, bH+16, uE+533060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	uA = m.G1
	uB = m.G0
	iZ = 32
	bG = uB - iZ
	m.G0 = bG
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = dW
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = cH
	uC = m.G2
	k1 = base.I64_extend_i32_u(uC+iZ) << 32
	*(*int64)(unsafe.Add(a, uint32(bG)+24)) = k1 | base.I64_extend_i32_u(bG+8)
	*(*int64)(unsafe.Add(a, uint32(bG)+16)) = k1 | base.I64_extend_i32_u(bG+12)
	uD = m.G1
	Fn217(m, uD+1375, bG+16, uA+529192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cd
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dZ
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fP
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
o:
	uf = *(*int32)(unsafe.Add(a, uint32(l1)+308))
	if uint32(uf) < uint32(F) {
		cI = bN
		cJ = bO
		cK = bP
		cL = bQ
		goto p
	}
	if F == 0 {
		cM = bN
		cN = bO
		cO = bP
		cP = bQ
		goto b
	}
	if uint32(fQ) < uint32(F) {
		cI = bN
		cJ = bO
		cK = bP
		cL = bQ
		goto p
	}
	if uint32(f) < uint32(F) {
		goto dT
	}
	if f == F {
		goto dU
	}
	dW = f - F
	fN = cb + F<<2
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	if dX != 255 {
		goto dV
	}
	ug = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	cH = ug + 2
dW:
	if uint32(dW) <= uint32(cH) {
		goto dR
	}
	iT = *(*int32)(unsafe.Add(a, uint32(fN+cH<<2)))
	if iT <= -1 {
		goto dX
	}
	fO = cH + 1
	if uint32(dW) <= uint32(fO) {
		goto dY
	}
	uu = *(*int32)(unsafe.Add(a, uint32(fN+fO<<2)))
	cd = uu
dZ:
	iV = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(iV) <= uint32(cd) {
		goto dQ
	}
	dZ = cF + 1
	uz = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	iW = *(*int32)(unsafe.Add(a, uint32(uz+cd<<2)))
	if uint32(dZ) < uint32(iW) {
		goto dP
	}
	fP = dZ - iW
	if uint32(g) < uint32(fP) {
		cI = bN
		cJ = bO
		cK = bP
		cL = bQ
		goto p
	}
	iX = 1
	if em&iX != 0 {
		goto d0
	}
	cI = iX
	cJ = fP
	cK = cd
	cL = dZ
p:
	iY = cF + 1
	if iY == E {
		cM = cI
		cN = cJ
		cO = cK
		cP = cL
		goto b
	}
	bM = F
	bN = cI
	cF = iY
	bO = cJ
	bP = cK
	bQ = cL
	goto dE
dK:
	dU = 0
	t6 = m.G1
	dV = t6 + 533028
	t7 = m.G0
	A = t7 - 32
	m.G0 = A
	if uint32(cc) < uint32(dU) {
		goto d1
	}
	if uint32(cc) < uint32(by) {
		goto d2
	}
	t8 = m.G2
	ei = base.I64_extend_i32_u(t8+32) << 32
	if uint32(dU) <= uint32(by) {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = by
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = ei | base.I64_extend_i32_u(A+12)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = ei | base.I64_extend_i32_u(A+8)
	t9 = m.G1
	Fn217(m, t9+1206, A+16, dV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dJ:
	tX = m.G1
	dT = tX + 533044
	tY = m.G0
	z = tY - 32
	m.G0 = z
	if uint32(f) < uint32(bx) {
		goto d4
	}
	if uint32(f) < uint32(f) {
		goto d5
	}
	tZ = m.G2
	eh = base.I64_extend_i32_u(tZ+32) << 32
	if uint32(bx) <= uint32(f) {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = eh | base.I64_extend_i32_u(z+12)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = eh | base.I64_extend_i32_u(z+8)
	t0 = m.G1
	Fn217(m, t0+1206, z+16, dT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	tT = m.G1
	tU = m.G0
	iP = 32
	bD = tU - iP
	m.G0 = bD
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = fD
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = fE
	tV = m.G2
	kS = base.I64_extend_i32_u(tV+iP) << 32
	*(*int64)(unsafe.Add(a, uint32(bD)+24)) = kS | base.I64_extend_i32_u(bD+8)
	*(*int64)(unsafe.Add(a, uint32(bD)+16)) = kS | base.I64_extend_i32_u(bD+12)
	tW = m.G1
	Fn217(m, tW+1375, bD+16, tT+518724)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	if ca != int32(uint32(dP)>>8)&255 {
		cM = bN
		cN = bO
		cO = bP
		cP = bQ
		goto b
	}
	fG = bM + 2
	if uint32(f) <= uint32(fG) {
		goto d7
	}
	tx = *(*int32)(unsafe.Add(a, uint32(cb+fG<<2)))
	F = tx
	goto o
dI:
	fF = bM + ca + 2
	if uint32(f) <= uint32(fF) {
		goto d8
	}
	iE = *(*int32)(unsafe.Add(a, uint32(cb+fF<<2)))
	if iE == 1 {
		goto d9
	}
	iF = iE
ea:
	F = iF
	goto o
dG:
	tp = m.G1
	tq = m.G0
	iD = 32
	bu = tq - iD
	m.G0 = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = bM
	tr = m.G2
	kL = base.I64_extend_i32_u(tr+iD) << 32
	*(*int64)(unsafe.Add(a, uint32(bu)+24)) = kL | base.I64_extend_i32_u(bu+8)
	*(*int64)(unsafe.Add(a, uint32(bu)+16)) = kL | base.I64_extend_i32_u(bu+12)
	ts = m.G1
	Fn217(m, ts+1375, bu+16, tp+532900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	tt = m.G1
	tu = m.G0
	iG = 32
	bv = tu - iG
	m.G0 = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = fF
	tv = m.G2
	kM = base.I64_extend_i32_u(tv+iG) << 32
	*(*int64)(unsafe.Add(a, uint32(bv)+24)) = kM | base.I64_extend_i32_u(bv+8)
	*(*int64)(unsafe.Add(a, uint32(bv)+16)) = kM | base.I64_extend_i32_u(bv+12)
	tw = m.G1
	Fn217(m, tw+1375, bv+16, tt+532916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	iF = 0
	goto ea
d7:
	ty = m.G1
	tz = m.G0
	iH = 32
	bw = tz - iH
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = fG
	tA = m.G2
	kN = base.I64_extend_i32_u(tA+iH) << 32
	*(*int64)(unsafe.Add(a, uint32(bw)+24)) = kN | base.I64_extend_i32_u(bw+8)
	*(*int64)(unsafe.Add(a, uint32(bw)+16)) = kN | base.I64_extend_i32_u(bw+12)
	tB = m.G1
	Fn217(m, tB+1375, bw+16, ty+532932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	tP = m.G1
	tQ = m.G0
	iO = 32
	bC = tQ - iO
	m.G0 = bC
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = fM
	tR = m.G2
	kR = base.I64_extend_i32_u(tR+iO) << 32
	*(*int64)(unsafe.Add(a, uint32(bC)+24)) = kR | base.I64_extend_i32_u(bC+8)
	*(*int64)(unsafe.Add(a, uint32(bC)+16)) = kR | base.I64_extend_i32_u(bC+12)
	tS = m.G1
	Fn217(m, tS+1375, bC+16, tP+532964)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	tO = *(*int32)(unsafe.Add(a, uint32(cb+dS<<2)))
	F = tO
	goto o
dO:
	iN = 2
	fM = dQ + cG<<(uint(iN)%32) + iN
	if uint32(f) <= uint32(fM) {
		goto eb
	}
	dS = fM
	goto g
dN:
	fL = dQ + cG<<2 + 1
	if uint32(fL) < uint32(f) {
		dS = fL
		goto g
	}
	tK = m.G1
	tL = m.G0
	iM = 32
	bB = tL - iM
	m.G0 = bB
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = fL
	tM = m.G2
	kQ = base.I64_extend_i32_u(tM+iM) << 32
	*(*int64)(unsafe.Add(a, uint32(bB)+24)) = kQ | base.I64_extend_i32_u(bB+8)
	*(*int64)(unsafe.Add(a, uint32(bB)+16)) = kQ | base.I64_extend_i32_u(bB+12)
	tN = m.G1
	Fn217(m, tN+1375, bB+16, tK+532980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	fK = cG<<2 + dQ
	if uint32(fK) < uint32(f) {
		dS = fK
		goto g
	}
	tG = m.G1
	tH = m.G0
	iL = 32
	bA = tH - iL
	m.G0 = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = fK
	tI = m.G2
	kP = base.I64_extend_i32_u(tI+iL) << 32
	*(*int64)(unsafe.Add(a, uint32(bA)+24)) = kP | base.I64_extend_i32_u(bA+8)
	*(*int64)(unsafe.Add(a, uint32(bA)+16)) = kP | base.I64_extend_i32_u(bA+12)
	tJ = m.G1
	Fn217(m, tJ+1375, bA+16, tG+532996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = eh | base.I64_extend_i32_u(z+12)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = eh | base.I64_extend_i32_u(z+8)
	t5 = m.G1
	Fn217(m, t5+1881, z+16, dT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = f
	t3 = m.G2
	kU = base.I64_extend_i32_u(t3+32) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = kU | base.I64_extend_i32_u(z+12)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = kU | base.I64_extend_i32_u(z+8)
	t4 = m.G1
	Fn217(m, t4+1881, z+16, dT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = f
	t1 = m.G2
	kT = base.I64_extend_i32_u(t1+32) << 32
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = kT | base.I64_extend_i32_u(z+12)
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = kT | base.I64_extend_i32_u(z+8)
	t2 = m.G1
	Fn217(m, t2+1824, z+16, dT)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d3:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cc
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = ei | base.I64_extend_i32_u(A+12)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = ei | base.I64_extend_i32_u(A+8)
	ue = m.G1
	Fn217(m, ue+1881, A+16, dV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cc
	uc = m.G2
	kW = base.I64_extend_i32_u(uc+32) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = kW | base.I64_extend_i32_u(A+12)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = kW | base.I64_extend_i32_u(A+8)
	ud = m.G1
	Fn217(m, ud+1881, A+16, dV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = dU
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = cc
	ua = m.G2
	kV = base.I64_extend_i32_u(ua+32) << 32
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = kV | base.I64_extend_i32_u(A+12)
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = kV | base.I64_extend_i32_u(A+8)
	ub = m.G1
	Fn217(m, ub+1824, A+16, dV)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	goto dS
dV:
	iS = 2
	cH = dX + int32(uint32(dX)>>(uint(iS)%32)) + base.B2i32(dX&3 != 0) + iS
	goto dW
dU:
	iQ = 0
	uq = m.G1
	ur = m.G0
	iR = 32
	bE = ur - iR
	m.G0 = bE
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = iQ
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = iQ
	us = m.G2
	kZ = base.I64_extend_i32_u(us+iR) << 32
	*(*int64)(unsafe.Add(a, uint32(bE)+24)) = kZ | base.I64_extend_i32_u(bE+8)
	*(*int64)(unsafe.Add(a, uint32(bE)+16)) = kZ | base.I64_extend_i32_u(bE+12)
	ut = m.G1
	Fn217(m, ut+1375, bE+16, uq+529176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dT:
	uh = m.G1
	dY = uh + 533076
	ui = m.G0
	B = ui - 32
	m.G0 = B
	if uint32(f) < uint32(F) {
		goto ec
	}
	if uint32(f) < uint32(f) {
		goto ed
	}
	uj = m.G2
	ej = base.I64_extend_i32_u(uj+32) << 32
	if uint32(F) <= uint32(f) {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = ej | base.I64_extend_i32_u(B+12)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = ej | base.I64_extend_i32_u(B+8)
	uk = m.G1
	Fn217(m, uk+1206, B+16, dY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ee:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = ej | base.I64_extend_i32_u(B+12)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = ej | base.I64_extend_i32_u(B+8)
	up = m.G1
	Fn217(m, up+1881, B+16, dY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f
	un = m.G2
	kY = base.I64_extend_i32_u(un+32) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = kY | base.I64_extend_i32_u(B+12)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = kY | base.I64_extend_i32_u(B+8)
	uo = m.G1
	Fn217(m, uo+1881, B+16, dY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ec:
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = f
	ul = m.G2
	kX = base.I64_extend_i32_u(ul+32) << 32
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = kX | base.I64_extend_i32_u(B+12)
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = kX | base.I64_extend_i32_u(B+8)
	um = m.G1
	Fn217(m, um+1824, B+16, dY)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	cd = iT & 2147483647
	goto dZ
dY:
	uv = m.G1
	uw = m.G0
	iU = 32
	bF = uw - iU
	m.G0 = bF
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = dW
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = fO
	ux = m.G2
	k0 = base.I64_extend_i32_u(ux+iU) << 32
	*(*int64)(unsafe.Add(a, uint32(bF)+24)) = k0 | base.I64_extend_i32_u(bF+8)
	*(*int64)(unsafe.Add(a, uint32(bF)+16)) = k0 | base.I64_extend_i32_u(bF+12)
	uy = m.G1
	Fn217(m, uy+1375, bF+16, uv+529208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3433(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1324)))
	return a & 1
}
